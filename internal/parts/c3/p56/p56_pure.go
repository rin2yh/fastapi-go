//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p55"
	"unsafe"
)

func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 28959
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9 + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 21592
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a9+102398, c)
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
	Fn2173(m, g2+28936, 188, g2+1168)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bB + 28959
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bB + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bB + 21592
	lg = m.G15
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_Format(m, lh, bB+102398, c+32)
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
	hu = m.G22
	if aJ != hu {
		goto aZ
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G22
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
	J = Fn2166(m, h5)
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
	Fn2149(m, bd)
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
	Fn2149(m, gI)
	a = m.M
	Fn2149(m, gP)
	a = m.M
	Fn2149(m, gM)
	a = m.M
	Fn2149(m, gO)
	a = m.M
	Fn2149(m, gQ)
	a = m.M
	gR = m.G1
	Fn2173(m, gR+28936, gJ, gR+1168)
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
	hb = Fn2300(m, l3, cB, c+56, c+72, l2, a8, ha+28959)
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
	g6 = Fn2300(m, l3, cB, c+56, c+72, l2, a8, g5+28959)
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
	ir = m.G22
	if aP != ir {
		goto bo
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = m.G22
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
	N = Fn2166(m, i7)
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
	Fn2149(m, bj)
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
	Fn2210(m, aT, ew, ew)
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
	hZ = m.G23
	if y == hZ {
		goto aj
	}
	h0 = m.G24
	if y == h0 {
		goto aj
	}
	h1 = m.G5
	if y != h1 {
		goto bx
	}
aj:
	h2 = m.G23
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
	Fn2173(m, da+28936, 189, da+1168)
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
	hS = m.G23
	if x == hS {
		goto ak
	}
	hT = m.G24
	if x == hT {
		goto ak
	}
	hU = m.G5
	if x != hU {
		goto bC
	}
ak:
	hV = m.G23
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
	hy = m.G25
	if aJ != hy {
		goto bE
	}
	if b == g {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G25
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
	hw = m.G25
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
	hE = m.G11
	if aJ != hE {
		goto bM
	}
	if b == g {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hG = m.G11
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
	hC = m.G22
	if cX != hC {
		goto q
	}
	hD = Fn2316(m, b, g)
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
	hI = m.G10
	if aJ != hI {
		goto bO
	}
	if b == g {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G10
	if c6 != hJ {
		goto bP
	}
	hK = Fn2330(m, b, g)
	a = m.M
	n = hK
	goto d
bO:
	hN = m.G26
	if aJ != hN {
		goto q
	}
	if b == g {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hO = m.G26
	if c7 != hO {
		goto bQ
	}
	hP = Fn2332(m, b, g)
	a = m.M
	n = hP
	goto d
bP:
	hL = m.G26
	if c6 != hL {
		goto q
	}
	hM = Fn2331(m, b, g)
	a = m.M
	n = hM
	goto d
bQ:
	hQ = m.G10
	if c7 != hQ {
		goto q
	}
	hR = Fn2333(m, b, g)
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
	Fn2210(m, aN, aO, aO)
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
	js = m.G22
	if aV != js {
		goto bX
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G22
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
	P = Fn2166(m, j3)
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
	Fn2149(m, bn)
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
	i1 = m.G23
	if B == i1 {
		goto av
	}
	i2 = m.G24
	if B == i2 {
		goto av
	}
	i3 = m.G5
	if B != i3 {
		goto b8
	}
av:
	i4 = m.G23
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
	iU = m.G23
	if A == iU {
		goto aw
	}
	iV = m.G24
	if A == iV {
		goto aw
	}
	iW = m.G5
	if A != iW {
		goto cc
	}
aw:
	iX = m.G23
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
	iv = m.G25
	if aP != iv {
		goto ce
	}
	be = 1
	if b == e {
		i = be
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G25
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
	it = m.G25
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
	iG = m.G11
	if aP != iG {
		goto cm
	}
	if b != e {
		goto cn
	}
	i = 1
	goto a
cf:
	iz = m.G22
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
	iB = m.G23
	if z == iB {
		goto ax
	}
	iC = m.G24
	if z == iC {
		goto ax
	}
	iD = m.G5
	if z != iD {
		goto cs
	}
ax:
	iE = m.G23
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
	iK = m.G10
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
	iI = m.G11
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
	iP = m.G26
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
	iL = m.G10
	if d3 == iL {
		iM = Fn2334(m, b, e)
		a = m.M
		i = iM
		goto a
	}
	iN = m.G26
	if d3 != iN {
		goto r
	}
	iO = Fn2335(m, b, e)
	a = m.M
	i = iO
	goto a
cx:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G26
	if d4 == iQ {
		iR = Fn2336(m, b, e)
		a = m.M
		i = iR
		goto a
	}
	iS = m.G10
	if d4 != iS {
		goto r
	}
	iT = Fn2337(m, b, e)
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
	ko = m.G22
	if a0 != ko {
		goto cG
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kp = m.G22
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
	R = Fn2166(m, k4)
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
	Fn2149(m, bu)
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
	jV = m.G23
	if D == jV {
		goto aG
	}
	jW = m.G24
	if D == jW {
		goto aG
	}
	jX = m.G5
	if D != jX {
		goto cU
	}
aG:
	jY = m.G23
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
	jB = m.G25
	if aV != jB {
		goto cW
	}
	if b == h {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jC = m.G25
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
	ju = m.G25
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
	jw = m.G23
	if C == jw {
		goto aH
	}
	jx = m.G24
	if C == jx {
		goto aH
	}
	jy = m.G5
	if C != jy {
		goto c5
	}
aH:
	jz = m.G23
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
	jH = m.G11
	if aV != jH {
		goto c7
	}
	if b == h {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G11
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
	jF = m.G22
	if eL != jF {
		goto s
	}
	jG = Fn2338(m, b, h)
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
	jL = m.G10
	if aV != jL {
		goto c9
	}
	if b == h {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jM = m.G10
	if eU != jM {
		goto da
	}
	jN = Fn2339(m, b, h)
	a = m.M
	o = jN
	goto e
c9:
	jQ = m.G26
	if aV != jQ {
		goto s
	}
	if b == h {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jR = m.G26
	if eV != jR {
		goto db
	}
	jS = Fn2341(m, b, h)
	a = m.M
	o = jS
	goto e
da:
	jO = m.G26
	if eU != jO {
		goto s
	}
	jP = Fn2340(m, b, h)
	a = m.M
	o = jP
	goto e
db:
	jT = m.G10
	if eV != jT {
		goto s
	}
	jU = Fn2342(m, b, h)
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
	Fn2210(m, aZ, fp, fp)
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
	kW = m.G23
	if G == kW {
		goto aJ
	}
	kX = m.G24
	if G == kX {
		goto aJ
	}
	kY = m.G5
	if G != kY {
		goto dh
	}
aJ:
	kZ = m.G23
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
	kx = m.G25
	if a0 != kx {
		goto dj
	}
	bq = 1
	if b == f {
		j = bq
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = m.G25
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
	kq = m.G25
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
	ks = m.G23
	if E == ks {
		goto aK
	}
	kt = m.G24
	if E == kt {
		goto aK
	}
	ku = m.G5
	if E != ku {
		goto ds
	}
aK:
	kv = m.G23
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
	kI = m.G11
	if a0 != kI {
		goto du
	}
	if b != f {
		goto dv
	}
	j = 1
	goto b
dk:
	kB = m.G22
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
	kD = m.G23
	if F == kD {
		goto aL
	}
	kE = m.G24
	if F == kE {
		goto aL
	}
	kF = m.G5
	if F != kF {
		goto dA
	}
aL:
	kG = m.G23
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
	kM = m.G10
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
	kK = m.G11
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
	kR = m.G26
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
	kN = m.G10
	if fS == kN {
		kO = Fn2343(m, b, f)
		a = m.M
		j = kO
		goto b
	}
	kP = m.G26
	if fS != kP {
		goto t
	}
	kQ = Fn2344(m, b, f)
	a = m.M
	j = kQ
	goto b
dF:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kS = m.G26
	if fT == kS {
		kT = Fn2345(m, b, f)
		a = m.M
		j = kT
		goto b
	}
	kU = m.G10
	if fT != kU {
		goto t
	}
	kV = Fn2346(m, b, f)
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
	Fn2210(m, a4, gn, gn)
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
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, b, a5, du, V, a6, as, a7, at, a8, dv, dw, au, a9, av, ba int32
	var W, dx, dy, dz, dA, dB, bb, aw, ax, bc, dC, bd, be, ay, z, A int32
	var dD, dE, dF, dG, bf, h, c, bg, dH, bh, dI, bi, dJ, dK, p, bj int32
	var bk, bl, dL, bm, dM, bn, dN, dO, d, bo, dP, X, dQ, dR, dS, bp int32
	var dT, bq, br, dU, dV, dW, dX, bs, bt, dY, bu, bv, dZ, bw, d0, bx int32
	var d1, by, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, az, ec, bz, ed int32
	var bA, bB, bC, ee, bD, bE, ef, eg, bF, eh, bG, bH, ei, ej, bI, ek int32
	var bJ, bK, bL, el, em, bM, bN, en, bO, eo, bP, ep, bQ, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, i, Y, eA, Z, aa, aA, bR, B, bS int32
	var bT, e, bU, aB, bV, bW, D, bX, eB, eC, f, bY, bZ, b0, b1, eD int32
	var b2, b3, eE, eF, eG, eH, b4, eI, b5, aC, b6, aD, eJ, b7, aE, b8 int32
	var E, eK, aF, b9, ca, cb, cc, aG, eL, cd, aH, ce, F, eM, cf, cg int32
	var ch, ci, eN, aI, cj, eO, eP, ck, j, k, cl, eQ, cm, eR, cn, eS int32
	var eT, g, co, cp, eU, aJ, eV, G, cq, cr, eW, eX, eY, cs, l, eZ int32
	var ct, e0, cu, e1, e2, n, cv, cw, cx, e3, e4, aK, aL, cy, cz, cA int32
	var cB, H, C, cC, cD, I, cE, cF, cG, cH, e5, e6, ab, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, e7, cQ, e8, cR, e9, fa, cS, cT, cU, cV, fb int32
	var fc, fd, fe, ff, aM, aN, fg, fh, fi, fj, fk, aO, aP, q, r, s int32
	var cW, aQ, aR, cX, ac, ad, cY, cZ, c0, c1, aS, ae, aT, aU, aV, aW int32
	var aX, aY, aZ, c2, c3, af, ag, ah, ai, aj, ak, al, c4, c5, J, K int32
	var L, t, N, am, c6, c7, c8, a0, O, P, Q, R, S, c9, da, u int32
	var v, w, x, db, dc, dd, de, a1, a2, df, o, y, dg, dh, an, di int32
	var dj, ao, dk, dl, T, ap, fl, fm, fn, aq, dm, dn, ar, do, dp, dq int32
	var U int32
	var fo int64
	var fp, fq, dr, a3, fr, ds, a4, fs, ft float64
	_, _, _, _, _, _ = dz, ea, ey, ff, fk, fn
	dt = m.G0
	b = dt - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a5 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	fo = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	if l3 == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto E
	}
	a6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto F
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 21592
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+102398, b+64)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dq = m.G1
	Fn3000(m, dq+49708, 132, dq+1307)
	a = m.M
	U = 0
g:
	m.G0 = b + 144
	return U
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 21592
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, ap+102398, b+96)
	a = m.M
	goto e
al:
	T = z + 2
	goto c
am:
	T = z + 3
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
an:
	dH = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bi == 0 {
		goto ao
	}
	dJ = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, h, bh)
	a = m.M
	p = dJ
ap:
	if p != 0 {
		goto aq
	}
	a1 = 139
	a2 = c
G:
	df = m.G1
	Fn3000(m, df+49708, a1, df+1307)
	a = m.M
	o = 0
	y = a2
i:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		U = o
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		U = o
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		U = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = o
	goto g
I:
	bb = (2 - l2) & 3
	if bb == 0 {
		ay = l2
		goto ar
	}
	aw = l2
	ax = b + 120 + l2<<2
	bc = bb
as:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dC == 0 {
		T = aw
		goto c
	}
	bd = aw + 1
	be = bc + -1
	if be != 0 {
		aw = bd
		ax = ax + 4
		bc = be
		goto as
	}
	ay = bd
ar:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ay
	A = b + 120 + ay<<2
at:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if dD == 0 {
		T = z
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dE != 0 {
		goto au
	}
	T = z + 1
	goto c
ai:
	dA = m.G1
	dB = Fn3046(m, l3, a6, b+128, b+120, l2, V, dA+50120)
	a = m.M
	if dB < 0 {
		goto e
	}
	goto I
E:
	if l2 != 2 {
		goto ak
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	goto h
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	dv = m.G1
	dw = Fn3046(m, l3, a6, b+128, b+120, l2, V, dv+50120)
	a = m.M
	if dw < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto I
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	goto F
au:
	dF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dF == 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dG == 0 {
		goto am
	}
	bf = z + 4
	if bf != 2 {
		z = bf
		A = A + 16
		goto at
	}
	goto h
ao:
	dK = m.Env.PyObject_GetAttr(m, h, bh)
	a = m.M
	p = dK
	goto ap
aq:
	bj = m.Env.PyObject_Size(m, p)
	a = m.M
	if bj != -1 {
		goto az
	}
	ac = p
	ad = 139
o:
	cY = ac
	cZ = c
	c0 = ad
	c1 = 0
aA:
	aS = 0
	ae = cY
	aT = cZ
	aU = 0
	aV = aS
	aW = aS
	aX = aS
	aY = c0
	aZ = c1
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c2 {
		goto J
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if aZ == 0 {
		J = aT
		K = aU
		L = aV
		t = aW
		N = aX
		am = aY
		goto p
	}
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		J = af
		K = ag
		L = ah
		t = ai
		N = aj
		am = ak
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		J = af
		K = ag
		L = ah
		t = ai
		N = aj
		am = ak
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	J = af
	K = ag
	L = ah
	t = ai
	N = aj
	am = ak
p:
	if t == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	c8 = m.G1
	Fn3000(m, c8+49708, am, c8+1307)
	a = m.M
	a0 = 0
	if K == a0 {
		u = a0
		v = J
		w = L
		x = N
		goto r
	}
	O = a0
	P = J
	Q = K
	R = L
	S = N
K:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		u = O
		v = P
		w = R
		x = S
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		u = O
		v = P
		w = R
		x = S
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	u = O
	v = P
	w = R
	x = S
r:
	if x == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if w == 0 {
		o = u
		y = v
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		o = u
		y = v
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		o = u
		y = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = u
	y = v
	goto i
az:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if bj < 1 {
		e = c
		goto M
	}
	dL = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bn == 0 {
		goto aD
	}
	dN = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	d = dN
aE:
	if d != 0 {
		goto aF
	}
	a1 = 140
	a2 = c
	goto G
M:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aG:
	aB = m.Env.PyObject_Size(m, e)
	a = m.M
	if aB == -1 {
		goto N
	}
	bV = 2
	if bV < aB {
		goto aH
	}
	bW = bV
aI:
	D = m.Env.PyLong_FromSsize_t(m, bW+-2)
	a = m.M
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	bX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	f = m.Env.PyObject_VectorcallMethod(m, eC, b+128, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if f != 0 {
		goto aJ
	}
	a1 = 144
	a2 = e
	goto G
aD:
	dO = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	d = dO
	goto aE
aF:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = m.G22
	if bo != dP {
		goto aK
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G22
	if X != dQ {
		goto aL
	}
	fp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(fp, fq))
	a = m.M
	i = dR
a:
	if i == 0 {
		goto t
	}
	Y = i
u:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = Y
	aA = eA
aM:
	if 1073741823 < aA {
		B = aa
		goto d
	}
	bR = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		B = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = aa
d:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	e = B
	goto M
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = d
	aA = Z
	goto aM
t:
	ac = d
	ad = 140
	goto o
aK:
	eb = m.G25
	if bo != eb {
		goto aN
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G25
	if az != ec {
		goto aO
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bz) {
		goto aP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = ed * (1 - bz&3)
	if bA != 0 {
		goto aQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB < 1073741824 {
		bL = bB
		goto R
	}
	Y = c
	goto u
aL:
	dS = m.G25
	if X != dS {
		goto aR
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bp) {
		goto aS
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = dT * (1 - bp&3)
	if bq != 0 {
		goto aT
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br <= 1073741823 {
		goto aU
	}
	B = d
	goto d
aR:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if dW&1 == 0 {
		goto w
	}
	dX = m.G22
	bs = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	if bs == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto w
	}
	dY = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = dY
	goto a
x:
	fr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dV = m.Env.PyFloat_FromDouble(m, base.F64_add(a3, fr))
	a = m.M
	i = dV
	goto a
aT:
	a3 = base.F64_convert_i32_s(bq)
	goto x
aS:
	dr = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dr, float64(-1)) != 0 {
		a3 = dr
		goto x
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		a3 = float64(-1)
		goto x
	}
	goto t
aU:
	Z = br + 1
	goto v
w:
	bu = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if bu == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto j
	}
	dZ = m.G42
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if dZ != bw {
		i = bw
		goto a
	}
	d0 = m.G42
	bx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bx {
		goto j
	}
	d1 = m.G42
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = by
	if by != 0 {
		goto j
	}
	d2 = m.G42
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d4
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, d7+102789, b+32)
	a = m.M
	ac = d
	ad = 140
	goto o
aN:
	ez = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	i = ez
	goto a
y:
	bM = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if bM == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto k
	}
	en = m.G42
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if en != bO {
		i = bO
		goto a
	}
	eo = m.G42
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto k
	}
	ep = m.G42
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto k
	}
	eq = m.G42
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+102789, b+48)
	a = m.M
	ac = d
	ad = 140
	goto o
z:
	fs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	em = m.Env.PyFloat_FromDouble(m, base.F64_add(a4, fs))
	a = m.M
	i = em
	goto a
aV:
	a4 = base.F64_convert_i32_s(bJ)
	goto z
aW:
	ds = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(ds, float64(-1)) != 0 {
		a4 = ds
		goto z
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		goto t
	}
	a4 = float64(-1)
	goto z
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
	Y = c
	goto u
aO:
	ej = m.G22
	if az != ej {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bI) {
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = ek * (1 - bI&3)
	if bJ != 0 {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bK {
		Y = c
		goto u
	}
	bL = bK
	goto R
S:
	eh = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	if bG == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto y
	}
	ei = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = ei
	goto a
aP:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eg&1 == 0 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF <= 1073741823 {
		goto aX
	}
	B = d
	goto d
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto S
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = ee * (1 - bC&3)
	if bD != 0 {
		goto aY
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto aZ
	}
	B = d
	goto d
aY:
	ef = m.Env.PyLong_FromSsize_t(m, bD+bA)
	a = m.M
	i = ef
	goto a
aZ:
	Z = bE + 1
	goto v
aX:
	Z = bF + 1
	goto v
N:
	cY = e
	cZ = e
	c0 = 144
	c1 = 0
	goto aA
aH:
	bW = aB
	goto aI
aJ:
	eD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[18])))
	if f == b2 {
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G25
	if b3 != eE {
		goto a0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eF&-6 != 10 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = base.B2i32(eG != 1)
U:
	if aC == 0 {
		goto T
	}
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+56))
	if aD == 0 {
		goto V
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if eJ == 0 {
		goto V
	}
	b7 = 146
	aE = 0
	b8 = m.G5
	E = m.Env.PySlice_New(m, b8, f, b8)
	a = m.M
	if E == aE {
		aM = b7
		aN = aE
		goto A
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aF = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cb = 0
	if aF == cb {
		q = cb
		r = b7
		s = aE
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+56))
	if aG == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if eL == 0 {
		goto X
	}
	cd = 146
	aH = 0
	ce = m.G5
	F = m.Env.PySlice_New(m, f, ce, ce)
	a = m.M
	if F == aH {
		aQ = aH
		aR = cd
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if cf == 0 {
		aQ = aH
		aR = cd
		goto B
	}
	j = cf
	k = aF
a2:
	cl = m.Env.PyObject_Size(m, k)
	a = m.M
	if cl != -1 {
		goto a3
	}
	q = j
	r = 152
	s = k
b:
	cW = m.G1
	Fn3000(m, cW+49708, r, cW+1307)
	a = m.M
	O = 0
	P = e
	Q = f
	R = q
	S = s
	goto K
B:
	cX = 0
	af = e
	ag = f
	ah = cX
	ai = aQ
	aj = cX
	ak = aR
	al = aF
	goto aC
Z:
	q = j
	r = 153
	s = k
	goto b
C:
	ae = g
	aT = e
	aU = f
	aV = j
	aW = aO
	aX = k
	aY = aP
	aZ = g
	goto aB
aa:
	aO = 0
	aP = 153
	goto C
X:
	fg = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fg
	fh = m.G1
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+60018, b+16)
	a = m.M
	aQ = 0
	aR = 146
	goto B
A:
	q = 0
	r = aM
	s = aN
	goto b
V:
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = m.G1
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+60018, b)
	a = m.M
	aM = 146
	aN = 0
	goto A
T:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
a4:
	eN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[19])))
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cj {
		ck = aI
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj + 1
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[19])))
	ck = eP
a5:
	j = ck
	k = e
	goto a2
a0:
	eH = m.G22
	if b3 == eH {
		ft = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aC = base.F64_ne(ft, float64(-1))
		goto U
	}
	b4 = 0
	eI = m.Env.PyObject_RichCompare(m, f, b2, int32(3))
	a = m.M
	b5 = Fn3057(m, eI)
	a = m.M
	if b4 <= b5 {
		aC = b5
		goto U
	}
	aM = 145
	aN = b4
	goto A
a3:
	if cl < 1 {
		goto l
	}
	eQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[20])))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cn == 0 {
		goto a6
	}
	eS = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, h, cm)
	a = m.M
	g = eS
a7:
	if g == 0 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = co + 1
a8:
	cp = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[21])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[22])))
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aJ, eV)
	a = m.M
	if G == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		l = G
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cq + 1
	l = G
ab:
	eZ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[23])))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cu == 0 {
		goto ba
	}
	e1 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	n = e1
bb:
	cv = 153
	if n == 0 {
		aO = l
		aP = cv
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G28
	if e3 == e4 {
		goto bc
	}
	H = n
	C = 0
	cC = b + 132
	cD = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	I = Fn3005(m, H, cC, cD)
	a = m.M
	if C == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	if I != 0 {
		goto be
	}
	aO = 0
	aP = cv
	goto C
l:
	e7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[15])))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cR == 0 {
		goto bf
	}
	e9 = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, h, cQ, j)
	a = m.M
	cS = e9
bg:
	if 0 <= cS {
		goto bh
	}
	q = j
	r = 156
	s = k
	goto b
a6:
	eT = m.Env.PyObject_GetAttr(m, h, cm)
	a = m.M
	g = eT
	goto a7
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bi
	}
	eW = m.G17
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cr, eX)
	a = m.M
	if eY == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cs = Fn3002(m, aJ)
	a = m.M
	if cs == 0 {
		goto aa
	}
	l = cs
	goto ab
ba:
	e2 = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	n = e2
	goto bb
bc:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cz + 1
bk:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	H = aK
	C = aL
	cC = b + 128
	cD = 2
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, e6, b+128, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if ab == 0 {
		goto Z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto l
bf:
	fa = m.Env.PyObject_SetAttr(m, h, cQ, j)
	a = m.M
	cS = fa
	goto bg
bh:
	cT = 157
	cU = m.Env.PyObject_Size(m, e)
	a = m.M
	if cU == -1 {
		q = j
		r = cT
		s = k
		goto b
	}
	cV = m.Env.PyLong_FromSsize_t(m, cU)
	a = m.M
	if cV == 0 {
		q = j
		r = cT
		s = k
		goto b
	}
	O = cV
	P = e
	Q = f
	R = j
	S = k
	goto K
}
func Fn4258(m *base.Module, l0 int32) int32 {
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
	b7 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[25])))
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
	m.Env.PyErr_SetString(m, gt, gr+96723)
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
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[25]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[26]))) = aR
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
	cc = m.Env.PyImport_AddModuleRef(m, cb+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[27]))) = cc
	if cc == 0 {
		w = z
		goto e
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[28]))) = ce
	if ce == 0 {
		w = z
		goto e
	}
	cf = 0
	bg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
	gw = m.Env.PyObject_SetAttrString(m, gu, bg+82552, gv)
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
	gj = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[25])))
	if gj == 0 {
		goto ay
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[26])))
	if l^1|base.B2i32(lb == 0) != 0 {
		bf = gj
		goto az
	}
	b4 = m.G1
	Fn4278(m, b4+3575, k, b4+752)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[25])))
	if gk == 0 {
		x = b
		goto f
	}
	bf = gk
az:
	lc = m.G1
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[25]))) = 0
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi + 3580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 45249
	ch = b + 64
	gy = m.Env.PyOS_snprintf(m, ch, int32(200), bi+66868, b+cg)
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
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[29]))) = cj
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
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+102944, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30]))) = cm
	if cm == 0 {
		c = ck
		d = z
		e = 0
		goto a
	}
	cn = 0
	co = m.G1
	cp = m.Env.PyUnicode_FromStringAndSize(m, co+102944, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[31]))) = cp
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
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+364784+bk))))
	Y = cs
	aS = gC | 65280
	L = bk + 1
aF:
	if aS&1 == 0 {
		goto aG
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+364784+L))))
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
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+364000+aW))))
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
	cv = gF + 364784 + L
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
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+364784+L+2))))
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
	m.Env.PyErr_SetString(m, k8, k6+66037)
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
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+364704+aZ+68))))
	cE = gM & 2047
	cF = m.Env.PyBytes_FromStringAndSize(m, an+bs, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD+900276+aZ+976))) = cF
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
	*(*int32)(unsafe.Add(a, uint32(gL+900276+aW+212))) = aY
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN+900276+bu)))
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
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[32]))) = cO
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
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[33]))) = cP
	if cP == 0 {
		w = bv
		goto e
	}
	a0 = 1
	gS = m.G1
	cQ = m.Env.PyLong_FromLong(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[34]))) = cQ
	if cQ == 0 {
		w = a0
		goto e
	}
	gT = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[35]))) = cR
	if cR == 0 {
		w = a0
		goto e
	}
	gU = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[36]))) = cS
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
	cV = Fn4259(m, 0, cU+734112, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37]))) = cV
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[37])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[37])))
	c0 = Fn4259(m, g1, bx+734200, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[38]))) = c0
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[39])))
	if g4 == 0 {
		goto a0
	}
	c1 = 0
	by = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	g6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[40])))
	g7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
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
	ha = m.Env.PyDict_GetItemString(m, bz, g9+3580)
	a = m.M
	if ha != 0 {
		goto a1
	}
	c2 = 0
	c3 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[25])))
	hc = m.Env.PyDict_SetItemString(m, bz, c3+3580, hb)
	a = m.M
	if hc < c2 {
		q = c2
		goto d
	}
a1:
	c4 = 0
	hd = Fn4260(m)
	a = m.M
	if hd < c4 {
		q = c4
		goto d
	}
	c5 = 0
	he = Fn4261(m)
	a = m.M
	if he < c5 {
		q = c5
		goto d
	}
	c6 = 0
	hf = Fn4262(m)
	a = m.M
	if hf < c6 {
		q = c6
		goto d
	}
	c7 = 0
	hg = Fn4263(m)
	a = m.M
	if hg < c7 {
		q = c7
		goto d
	}
	c8 = 0
	c9 = 1
	hh = Fn4264(m)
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[42])))
	N = Fn4265(m, hj, bA, bA)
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
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[26])))
	hl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[42])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hn
	dg = 1
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[44])))
	O = Fn4265(m, ho, b+64, dg)
	a = m.M
	if O == 0 {
		c = de
		d = 11
		e = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	hp = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[43])))
	Z = Fn4266(m, O, dh)
	a = m.M
	if Z == 0 {
		aK = 0
		aL = 11
		aM = O
		aN = 1
		goto n
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[26])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hw
	aa = Fn4267(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	if aa == 0 {
		k = 13
		l = 1
		goto c
	}
	bB = 0
	dm = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[26])))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[49])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[45])))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[50])))
	f = Fn4268(m, dq, dq, hA)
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
	hB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	hE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	r = Fn4269(m, aq+733872, hB, hC, hD, hE)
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
	bC = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[53])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[54])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	P = Fn4269(m, ar+733888, hM, hN, hO, hP)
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[57])))
	Q = Fn4270(m, hS, b+68, -2147483647)
	a = m.M
	Fn4257(m, bF)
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
	dA = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[58])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[26])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	A = Fn4269(m, as+733904, hY, hZ, h0, h1)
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
	dF = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[61])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[26])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	s = Fn4269(m, at+733920, h8, h9, ia, ib)
	a = m.M
	if s == 0 {
		h = dJ
		i = g
		goto b
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	id = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[64])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[65])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	il = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[26])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	B = Fn4269(m, au+733936, ik, il, im, in)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[68])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	iv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	iw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	ix = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	C = Fn4269(m, av+733952, iu, iv, iw, ix)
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
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[71])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[72])))
	iF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[73])))
	D = Fn4269(m, aw+733968, iE, iF, iG, iH)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[74])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	iP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[45])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	iR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[76])))
	E = Fn4269(m, ax+733984, iO, iP, iQ, iR)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[77])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[78])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[45])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	t = Fn4269(m, ay+734000, iY, iZ, i0, i1)
	a = m.M
	if t == 0 {
		h = d9
		i = g
		goto b
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i3 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[80])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[81])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[82])))
	ja = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	jb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	jc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[83])))
	F = Fn4269(m, az+734016, i9, ja, jb, jc)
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
	eg = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[84])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[85])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[45])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	jm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[86])))
	G = Fn4269(m, aA+734032, jj, jk, jl, jm)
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
	el = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[87])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[45])))
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[29])))
	R = Fn4271(m, jt, ju, f)
	a = m.M
	if R == 0 {
		h = ep
		i = g
		goto b
	}
	jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	er = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[26])))
	jx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[45])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26])))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[88])))
	H = Fn4269(m, aB+734048, jz, jA, jB, jC)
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
	k3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[26])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[89])))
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
	Fn4257(m, bY)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	Fn4257(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn4257(m, b0)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4281(m, a4, k0, k1, k2)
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
	bI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bI
	ew = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ew {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ew + 1
bv:
	ex = 0
	ey = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[26])))
	jG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[46])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[45])))
	jK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[26])))
	jL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[91])))
	S = Fn4269(m, aC+734064, jI, jJ, jK, jL)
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
	jN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[26])))
	jO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[48])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[47])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	jS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[26])))
	jT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	T = Fn4269(m, aD+734080, jQ, jR, jS, jT)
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
	jV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[26])))
	jW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[47])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	U = Fn4269(m, aE+734096, jY, jZ, j0, j1)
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
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[26])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[93])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[40])))
	ab = Fn4272(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		k = 345
		l = 1
		goto c
	}
	eN = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[41])))
	eO = Fn4273(m, ab, j9)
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[42])))
	I = Fn4272(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if I == 0 {
		k = 346
		l = 1
		goto c
	}
	kc = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[95])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[93])))
	ac = Fn4272(m, kh)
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[42])))
	J = Fn4272(m, kl)
	a = m.M
	if J == bP {
		c = bP
		d = a3
		e = bJ
		goto a
	}
	km = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[95])))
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[45])))
	aF = Fn4272(m, kj)
	a = m.M
	if aF == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = Fn4270(m, aF, b+68, -2147483648)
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
	a2 = Fn4270(m, ac, b+68, -2147483647)
	a = m.M
	Fn4257(m, bN)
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
	ae = Fn4274(m, W, o)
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
	kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[26])))
	kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[96])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[96])))
	af = Fn4272(m, ku)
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	p = Fn4270(m, kw, b+68, -2147483647)
	a = m.M
	Fn4257(m, bR)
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[98])))
	n = Fn4275(m, p, ky)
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[99])))
	ah = Fn4275(m, p, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	if ah == fk {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = Fn4270(m, ah, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	fl = 0
	Fn4257(m, fl)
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
	Fn4276(m, a4, b+48, b+44, b+40)
	a = m.M
	fr = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[26])))
	kC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[100])))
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
	Fn4257(m, bT)
	a = m.M
	bX = 0
	Fn4257(m, bX)
	a = m.M
	Fn4257(m, bU)
	a = m.M
	Fn4257(m, bW)
	a = m.M
	Fn4257(m, bX)
	a = m.M
	Fn4257(m, bS)
	a = m.M
	fQ = m.G1
	Fn4278(m, fQ+3580, bV, fQ+752)
	a = m.M
	Fn4279(m, a4, b+60, b+56, b+52)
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
	v = Fn4277(m, n, aJ)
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
	kR = m.G23
	if v == kR {
		goto ai
	}
	kS = m.G24
	if v == kS {
		goto ai
	}
	kT = m.G5
	if v != kT {
		goto bG
	}
ai:
	kU = m.G23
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
	Fn4280(m, kW, bY, bZ, b0)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
l:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4281(m, a4, kX, kY, kZ)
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[93])))
	u = Fn4272(m, kF)
	a = m.M
	if u == 0 {
		a7 = a5
		a8 = ai
		a9 = 0
		goto k
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[45])))
	X = Fn4272(m, kH)
	a = m.M
	if X == 0 {
		a7 = a5
		a8 = ai
		a9 = u
		goto k
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[100])))
	aj = Fn4272(m, kJ)
	a = m.M
	if aj == 0 {
		fM = X
		fN = a5
		fO = ai
		fP = u
		goto bF
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[96])))
	aG = Fn4272(m, kL)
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
	ak = Fn4270(m, X, b+68, -2147483646)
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
	aH = Fn4270(m, u, b+68, -2147483647)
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
	Fn4257(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4257(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4257(m, kO)
	a = m.M
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[101])))
	aI = Fn4277(m, n, kQ)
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
	m.Env.PyErr_SetString(m, lg, le+3575)
	a = m.M
	x = b
	goto f
aA:
	gn = 0
	goto aB
}
func Fn4410(m *base.Module) int32 {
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
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bS
	ky = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ky
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[106])))
	aB = Fn4443(m, b+536, b+544, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[107]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bY
	kz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kz
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	aC = Fn4443(m, b+528, b+544, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113]))) = aC
	if aC == 0 {
		goto a
	}
	ak = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	kA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kA
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[116])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
	aD = Fn4443(m, b+520, b+544, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[118]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b7
	kB = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kB
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104])))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	aE = Fn4443(m, b+512, b+544, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122]))) = aE
	if aE == 0 {
		goto a
	}
	H = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ce
	kC = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kC
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	aF = Fn4443(m, b+504, b+544, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130]))) = aF
	if aF == 0 {
		goto a
	}
	al = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ci
	kD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kD
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[104])))
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134])))
	aG = Fn4443(m, b+496, b+544, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[135]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	kE = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kE
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[104])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	aH = Fn4443(m, b+488, b+544, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140]))) = aH
	if aH == 0 {
		goto a
	}
	X = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cs
	kF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kF
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[104])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[142])))
	aI = Fn4443(m, b+480, b+544, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[143]))) = aI
	if aI == 0 {
		goto a
	}
	Y = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cx
	kG = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kG
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	aJ = Fn4443(m, b+472, b+544, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[146]))) = aJ
	if aJ == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cE
	kH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kI
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	aK = Fn4443(m, b+464, b+544, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151]))) = aK
	if aK == 0 {
		goto a
	}
	I = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cL
	kJ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kJ
	cM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	aL = Fn4443(m, b+456, b+544, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[154]))) = aL
	if aL == 0 {
		goto a
	}
	am = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cP
	kK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kK
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[157])))
	cS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	aM = Fn4443(m, b+448, b+544, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[159]))) = aM
	if aM == 0 {
		goto a
	}
	an = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cT
	kL = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kL
	cU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[162])))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[163])))
	aN = Fn4443(m, b+440, b+544, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[164]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c2
	kM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kM
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	aO = Fn4443(m, b+432, b+544, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c7
	kN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kN
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[176])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177])))
	aP = Fn4443(m, b+424, b+544, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[178]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	kO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kO
	aQ = Fn4443(m, b+416, b+544, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	kP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kP
	aR = Fn4443(m, b+408, b+544, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189]))) = aR
	if aR == 0 {
		goto a
	}
	s = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dB
	kQ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = kQ
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	kR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kR
	aS = Fn4443(m, b+400, b+544, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198]))) = aS
	if aS == 0 {
		goto a
	}
	z = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dL
	kS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kS
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	aT = Fn4443(m, b+392, b+544, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204]))) = aT
	if aT == 0 {
		goto a
	}
	aa = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dQ
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kT
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[208])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[209])))
	aU = Fn4443(m, b+384, b+544, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[210]))) = aU
	if aU == 0 {
		goto a
	}
	ao = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dU
	kU = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kU
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[212])))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	aV = Fn4443(m, b+376, b+544, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[214]))) = aV
	if aV == 0 {
		goto a
	}
	ap = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	kV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kV
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[216])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[217])))
	aW = Fn4443(m, b+368, b+544, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[218]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eb
	kW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kW
	ec = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	aX = Fn4443(m, b+360, b+544, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ei
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aY
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ej
	kX = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[229])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230])))
	aZ = Fn4443(m, b+352, b+544, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = er
	es = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = es
	et = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[233])))
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	kY = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kY
	a0 = Fn4443(m, b+344, b+544, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ey
	kZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[233])))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[238])))
	a1 = Fn4443(m, b+336, b+544, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[239]))) = a1
	if a1 == 0 {
		goto a
	}
	l = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eE
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = a2
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eF
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aw
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eJ
	k0 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k0
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	a3 = Fn4443(m, b+328, b+544, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246]))) = a3
	if a3 == 0 {
		goto a
	}
	P = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eP
	k1 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[104])))
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[248])))
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	a4 = Fn4443(m, b+320, b+544, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	k2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k2
	a5 = Fn4443(m, b+312, b+544, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256]))) = a5
	if a5 == 0 {
		goto a
	}
	ac = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	k3 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k3
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[259])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[260])))
	a7 = Fn4443(m, b+304, b+544, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[261]))) = a7
	if a7 == 0 {
		goto a
	}
	d = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fh
	k4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = k4
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	k5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k5
	a8 = Fn4443(m, b+296, b+544, fs, fr, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280]))) = a8
	if a8 == 0 {
		goto a
	}
	n = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fB
	k6 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k6
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[283])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[284])))
	a9 = Fn4443(m, b+288, b+544, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[285]))) = a9
	if a9 == 0 {
		goto a
	}
	aq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fF
	k7 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k7
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[287])))
	fI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[288])))
	ba = Fn4443(m, b+280, b+544, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[289]))) = ba
	if ba == 0 {
		goto a
	}
	ar = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fJ
	k8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k8
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[287])))
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[291])))
	bb = Fn4443(m, b+272, b+544, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[292]))) = bb
	if bb == 0 {
		goto a
	}
	j = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fR
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bc
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fS
	k9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = base.I64_rotl(k9, int64(32))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = fV
	la = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = la
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	bd = Fn4443(m, b+264, b+544, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301]))) = bd
	if bd == 0 {
		goto a
	}
	q = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[305])))
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[306])))
	lb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lb
	be = Fn4443(m, b+256, b+544, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308]))) = be
	if be == 0 {
		goto a
	}
	i = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gk
	lc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = lc
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gm
	ld = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ld
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	bf = Fn4443(m, b+248, b+544, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318]))) = bf
	if bf == 0 {
		goto a
	}
	v = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gt
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = as
	gu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = as
	gv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	gw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gw
	le = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	gx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	gy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[323])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[324])))
	bg = Fn4443(m, b+240, b+544, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[325]))) = bg
	if bg == 0 {
		goto a
	}
	ad = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gB
	lf = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lf
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[104])))
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[328])))
	gE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[329])))
	bh = Fn4443(m, b+232, b+544, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[330]))) = bh
	if bh == 0 {
		goto a
	}
	C = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gJ
	lg = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[333])))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[334])))
	bi = Fn4443(m, b+224, b+544, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[335]))) = bi
	if bi == 0 {
		goto a
	}
	ae = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gO
	lh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lh
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[337])))
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[338])))
	bj = Fn4443(m, b+216, b+544, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[339]))) = bj
	if bj == 0 {
		goto a
	}
	Q = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gU
	li = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = li
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[342])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[343])))
	bk = Fn4443(m, b+208, b+544, gV, gW, gX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[344]))) = bk
	if bk == 0 {
		goto a
	}
	R = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	lj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lj
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	g2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[348])))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[349])))
	bl = Fn4443(m, b+200, b+544, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[350]))) = bl
	if bl == 0 {
		goto a
	}
	S = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g6
	lk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lk
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	g8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[353])))
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[349])))
	bm = Fn4443(m, b+192, b+544, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[354]))) = bm
	if bm == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hi
	ll = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ll
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hn
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bn
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	lm = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lm
	bo = Fn4443(m, b+184, b+544, hs, hr, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ln
	bp = Fn4443(m, b+176, b+544, hO, hN, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384]))) = bp
	if bp == 0 {
		goto a
	}
	T = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hR
	lo = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	hS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	hT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[388])))
	hU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[389])))
	bq = Fn4443(m, b+168, b+544, hS, hT, hU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[390]))) = bq
	if bq == 0 {
		goto a
	}
	D = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hZ
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[396])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[397])))
	br = Fn4443(m, b+160, b+544, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[398]))) = br
	if br == 0 {
		goto a
	}
	at = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h3
	lq = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[400])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[401])))
	bs = Fn4443(m, b+152, b+544, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[402]))) = bs
	if bs == 0 {
		goto a
	}
	g = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	lr = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	bt = Fn4443(m, b+144, b+544, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[414]))) = bt
	if bt == 0 {
		goto a
	}
	U = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iv
	ls = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	iw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	ix = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[417])))
	iy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[418])))
	bu = Fn4443(m, b+136, b+544, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[419]))) = bu
	if bu == 0 {
		goto a
	}
	r = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	lt = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lt
	iF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[423])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[424])))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	lu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lu
	bv = Fn4443(m, b+128, b+544, iI, iH, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[426]))) = bv
	if bv == 0 {
		goto a
	}
	E = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	lv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lv
	iO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[428])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[429])))
	bw = Fn4443(m, b+120, b+544, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[430]))) = bw
	if bw == 0 {
		goto a
	}
	au = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iR
	lw = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lw
	iS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	iT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[432])))
	iU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[433])))
	bx = Fn4443(m, b+112, b+544, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[434]))) = bx
	if bx == 0 {
		goto a
	}
	af = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iW
	lx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lx
	iX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[437])))
	iZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[438])))
	by = Fn4443(m, b+104, b+544, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[439]))) = by
	if by == 0 {
		goto a
	}
	J = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i3
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ly
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[443])))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[444])))
	bz = Fn4443(m, b+96, b+544, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[445]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jb
	lz = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lz
	jc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	jd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[450])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[451])))
	bA = Fn4443(m, b+88, b+544, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[452]))) = bA
	if bA == 0 {
		goto a
	}
	K = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ji
	lA = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lA
	jj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[455])))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[456])))
	bB = Fn4443(m, b+80, b+544, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[457]))) = bB
	if bB == 0 {
		goto a
	}
	w = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jo
	lB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lB
	jp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	jt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[458])))
	ju = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[459])))
	lC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lC
	bC = Fn4443(m, b+72, b+544, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[461]))) = bC
	if bC == 0 {
		goto a
	}
	G = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jz
	lD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lD
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[466])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[467])))
	bD = Fn4443(m, b+64, b+544, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[468]))) = bD
	if bD == 0 {
		goto a
	}
	L = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jG
	lE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lE
	jH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	jI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[466])))
	jJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[470])))
	bE = Fn4443(m, b+56, b+544, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[471]))) = bE
	if bE == 0 {
		goto a
	}
	x = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	jS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[475])))
	jT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[476])))
	lF = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lF
	bF = Fn4443(m, b+48, b+544, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[478]))) = bF
	if bF == 0 {
		goto a
	}
	N = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jX
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lG
	jY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[484])))
	j0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[485])))
	bG = Fn4443(m, b+40, b+544, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[486]))) = bG
	if bG == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j2
	lH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lH
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[488])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[489])))
	bH = Fn4443(m, b+32, b+544, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[490]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j7
	lI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lI
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[493])))
	ka = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[494])))
	bI = Fn4443(m, b+24, b+544, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[495]))) = bI
	if bI == 0 {
		goto a
	}
	h = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = kp
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bJ
	kq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[506])))
	kr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[507])))
	ks = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	lJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lJ
	bK = Fn4443(m, b+16, b+544, ks, kr, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[509]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ku
	lK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lK
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	kw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[512])))
	kx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[513])))
	bL = Fn4443(m, b+8, b+544, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[514]))) = bL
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
func Fn4709(m *base.Module, l0 int32) int32 {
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
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[515])))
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
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[515]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[516]))) = bm
	bD = 0
	if bm != 0 {
		goto aN
	}
	c = bD
	d = 1
a:
	kT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[515])))
	if gI == 0 {
		goto aO
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[516])))
	if c^1|base.B2i32(kV == 0) != 0 {
		bC = gI
		goto aP
	}
	b4 = m.G1
	Fn4721(m, b4+43046, d, b4+2237)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[515])))
	if gJ == 0 {
		goto d
	}
	bC = gJ
aP:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[515]))) = 0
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[515])))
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
	m.Env.PyErr_SetString(m, gR, gP+100464)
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
	cb = m.Env.PyImport_AddModuleRef(m, ca+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[517]))) = cb
	if cb == 0 {
		c = bD
		d = 1
		goto a
	}
	cc = m.G1
	cd = m.Env.PyImport_AddModuleRef(m, cc+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[518]))) = cd
	if cd == 0 {
		c = bD
		d = 1
		goto a
	}
	ce = 0
	bE = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[515])))
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[517])))
	gU = m.Env.PyObject_SetAttrString(m, gS, bE+82552, gT)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG + 43051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + 45249
	cg = b + 48
	gW = m.Env.PyOS_snprintf(m, cg, int32(200), bG+66868, b+cf)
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
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[519]))) = cj
	if cj == 0 {
		c = ci
		d = 1
		goto a
	}
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+102944, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[520]))) = cm
	if cm == 0 {
		c = ck
		d = 1
		goto a
	}
	bI = 0
	cn = m.G1
	co = m.Env.PyUnicode_FromStringAndSize(m, cn+102944, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[521]))) = co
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
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp+395360+bn))))
	cq = gZ & 63
	cr = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, cp+395728+bK, cq, cr)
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
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+395664+bq+56))))
	cu = g2 & 63
	cv = m.Env.PyBytes_FromStringAndSize(m, bN+395728+bM, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN+904724+bq+508))) = cv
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+904724+bP)))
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
	cB = Fn4710(m, 0, cA+740672, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[522]))) = cB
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[522])))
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
	*(*int32)(unsafe.Add(a, uint32(g1+904724+bn+156))) = bp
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
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[522])))
	cF = Fn4710(m, hb, bQ+740760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[523]))) = cF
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[524])))
	if he == 0 {
		goto a3
	}
	bR = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[515])))
	hg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[525])))
	hh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[526])))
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
	hk = m.Env.PyDict_GetItemString(m, bS, hj+43051)
	a = m.M
	if hk != 0 {
		goto a4
	}
	cG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[515])))
	hm = m.Env.PyDict_SetItemString(m, bS, cG+43051, hl)
	a = m.M
	if hm < 0 {
		goto c
	}
a4:
	i = m.G1
	bT = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[527]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[528]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[529]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[530]))) = i + 905160
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[531]))) = i + 905096
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[532]))) = i + 905080
	hn = Fn4711(m)
	a = m.M
	if hn < 0 {
		goto c
	}
	ho = Fn4712(m)
	a = m.M
	if ho < 0 {
		goto c
	}
	hp = Fn4713(m)
	a = m.M
	if hp < 0 {
		goto c
	}
	hq = Fn4714(m)
	a = m.M
	if hq < 0 {
		goto c
	}
	br = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[533])))
	S = Fn4715(m, hs, br, br)
	a = m.M
	if S == br {
		goto c
	}
	cH = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[516])))
	hu = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[533])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	cL = 1
	hx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[533])))
	T = Fn4715(m, hx, b+48, cL)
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
	hy = Fn4716(m, T)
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
	hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	G = 1
	hA = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[536])))
	H = Fn4715(m, hA, b+48, G)
	a = m.M
	if H == 0 {
		c = G
		d = 3
		goto a
	}
	cP = 3
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[535])))
	U = Fn4717(m, H, hC)
	a = m.M
	if U == 0 {
		e = H
		f = bU
		g = cP
		goto b
	}
	cQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[516])))
	hE = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[537])))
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
	j = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[516])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		cW = j
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[516])))
	cW = hI
a6:
	cX = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[538])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[537])))
	k = Fn4718(m, hN)
	a = m.M
	if k == 0 {
		c = G
		d = 7
		goto a
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[539])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[538])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[515])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[540])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[515])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[516])))
	kR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[541])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[542])))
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
	aj = Fn4720(m, ah, b+52, -2147483647)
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
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[525])))
	V = Fn4718(m, hT)
	a = m.M
	if V == 0 {
		bY = 8
		bZ = 0
		b0 = l
		goto t
	}
	c4 = 0
	aP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[543])))
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[544])))
	hW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[516])))
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[545])))
	W = Fn4719(m, aP+740480, hU, c4, hV, hW, hX)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bs = Fn4720(m, l, b+48|4, -2147483645)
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[537])))
	n = Fn4718(m, h2)
	a = m.M
	if n == 0 {
		c = G
		d = 14
		goto a
	}
	h3 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[539])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[525])))
	X = Fn4718(m, h8)
	a = m.M
	if X == 0 {
		bV = o
		bW = 15
		bX = 0
		goto H
	}
	di = 0
	aQ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[543])))
	ia = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[544])))
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[516])))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[547])))
	Y = Fn4719(m, aQ+740496, h9, di, ia, ib, ic)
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bt = Fn4720(m, o, b+48|4, -2147483645)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[538])))
	Z = Fn4718(m, ii)
	a = m.M
	if Z == 0 {
		c = G
		d = 18
		goto a
	}
	dr = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[549])))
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[537])))
	p = Fn4718(m, im)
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
	iA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[550])))
	iB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[544])))
	iC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[516])))
	iD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[551])))
	I = Fn4719(m, aS+740528, iA, dK, iB, iC, iD)
	a = m.M
	if I != 0 {
		goto bp
	}
	c = h
	d = 24
	goto a
bo:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[539])))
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[525])))
	aa = Fn4718(m, is)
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
	it = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[543])))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[544])))
	iv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[516])))
	iw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[552])))
	ab = Fn4719(m, aR+740512, it, dB, iu, iv, iw)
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
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bu = Fn4720(m, q, b+48|4, -2147483645)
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
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[516])))
	iG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[550])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[554])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[544])))
	iK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[516])))
	iL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[555])))
	J = Fn4719(m, aT+740544, iI, dO, iJ, iK, iL)
	a = m.M
	if J == 0 {
		c = h
		d = 36
		goto a
	}
	iM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dP = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[516])))
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[554])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[540])))
	iR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[544])))
	iS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[516])))
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[556])))
	K = Fn4719(m, aU+740560, iQ, dS, iR, iS, iT)
	a = m.M
	if K == 0 {
		c = h
		d = 50
		goto a
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dT = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[516])))
	iW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[540])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[540])))
	L = Fn4718(m, iZ)
	a = m.M
	if L == 0 {
		c = h
		d = 56
		goto a
	}
	dW = 0
	dX = 56
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[533])))
	r = Fn4718(m, i1)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[544])))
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
	ad = Fn4720(m, L, b+52, -2147483647)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[544])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[516])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[557])))
	ae = Fn4719(m, bv+740576, d8, d7, d8, i6, i7)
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
	af = Fn4720(m, ad, b+52, -2147483647)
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
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[516])))
	ja = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[544])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[540])))
	N = Fn4718(m, jd)
	a = m.M
	if N == 0 {
		c = h
		d = 62
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[533])))
	s = Fn4718(m, jf)
	a = m.M
	if s == 0 {
		bk = 62
		bl = N
		goto q
	}
	jg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[558])))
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
	ah = Fn4720(m, N, b+52, -2147483647)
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
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[558])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[544])))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[516])))
	jn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[559])))
	ai = Fn4719(m, aV+740592, jk, eq, jl, jm, jn)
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
	jp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[516])))
	jq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[558])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[538])))
	ak = Fn4718(m, jt)
	a = m.M
	if ak == 0 {
		c = h
		d = 68
		goto a
	}
	eA = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[549])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[540])))
	O = Fn4718(m, jx)
	a = m.M
	if O != 0 {
		goto bz
	}
	c = aW
	d = 69
	goto a
n:
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[538])))
	ap = Fn4718(m, jN)
	a = m.M
	if ap != 0 {
		goto bA
	}
	c = aW
	d = 75
	goto a
bz:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[533])))
	t = Fn4718(m, jz)
	a = m.M
	if t == 0 {
		bf = 69
		bg = O
		bh = 0
		goto r
	}
	jA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[549])))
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
	am = Fn4720(m, O, b+52, -2147483647)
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
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[549])))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[544])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[516])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[560])))
	an = Fn4719(m, aX+740608, jE, 0, jF, jG, jH)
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
	ao = Fn4720(m, am, b+52, -2147483647)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[516])))
	jK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[549])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[561])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[540])))
	P = Fn4718(m, jR)
	a = m.M
	if P != 0 {
		goto bE
	}
	c = aY
	d = 76
	goto a
o:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[538])))
	au = Fn4718(m, j7)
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[533])))
	u = Fn4718(m, jT)
	a = m.M
	if u == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = 0
		goto f
	}
	jU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[561])))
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
	ar = Fn4720(m, P, b+52, -2147483647)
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
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[561])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[544])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[516])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[562])))
	as = Fn4719(m, aZ+740624, jY, e8, jZ, j0, j1)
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
	at = Fn4720(m, ar, b+52, -2147483647)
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
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[516])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[561])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[563])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[540])))
	Q = Fn4718(m, kb)
	a = m.M
	if Q != 0 {
		goto bJ
	}
	c = a0
	d = 82
	goto a
p:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[538])))
	az = Fn4718(m, kr)
	a = m.M
	if az != 0 {
		goto bK
	}
	c = a0
	d = 88
	goto a
bJ:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[533])))
	v = Fn4718(m, kd)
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
	fm = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[563])))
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
	aw = Fn4720(m, Q, b+52, -2147483647)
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
	ki = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[563])))
	kj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[544])))
	kk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[516])))
	kl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[564])))
	ax = Fn4719(m, a1+740640, ki, fv, kj, kk, kl)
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
	ay = Fn4720(m, aw, b+52, -2147483647)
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
	kn = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[516])))
	ko = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[563])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[542])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[540])))
	R = Fn4718(m, kv)
	a = m.M
	if R == 0 {
		c = bw
		d = 89
		goto a
	}
	fI = 89
	fJ = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[533])))
	w = Fn4718(m, kx)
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
	aB = Fn4720(m, R, b+52, -2147483647)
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
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[542])))
	kD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[544])))
	kE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[516])))
	kF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[565])))
	aC = Fn4719(m, a2+740656, kC, fT, kD, kE, kF)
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
	aD = Fn4720(m, aB, b+52, -2147483647)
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
	kH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[516])))
	kI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[542])))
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
	m.Env.PyErr_SetString(m, k0, kY+43046)
	a = m.M
	goto d
aQ:
	gM = 0
	goto aR
}
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	mS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[569])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 21592
	jP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	er = a8 + 4913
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
	jS = m.Env.PyErr_Format(m, jR, a8+102398, b)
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
	Fn8113(m, jq+73411, 387, jq+2298)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD + 21592
	mP = m.G15
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, cD+102398, b+128)
	a = m.M
	goto v
j:
	jT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[570])))
	if jU == 0 {
		goto k
	}
	et = 0
	c0 = 397
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[571])))
	eu = Fn8346(m, q, jW)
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
	jX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[573])))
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
	jZ = m.G23
	if x == jZ {
		goto af
	}
	j0 = m.G24
	if x == j0 {
		goto af
	}
	j1 = m.G5
	if x != j1 {
		goto bh
	}
af:
	j2 = m.G23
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[574])))
	eF = 0
	j5 = m.G44
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	Fn8148(m, j6, j4, eF)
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
	Fn8113(m, iQ+73411, G, iQ+2298)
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
	jt = Fn8310(m, l3, l1+l2<<2, b+160, cR, b+192, l2, cL, js+78734, cR)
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
	er = a8 + 5666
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
	mK = Fn8344(m)
	a = m.M
	if mK != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	mL = m.G1
	mM = m.G35
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, mL+44210, b+112)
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
	hp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[575])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[576])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[577])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[570])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[578])))
	eG = 0
	kd = m.G44
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	Fn8148(m, ke, kc, eG)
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
	eM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[579])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[580])))
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[581])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[576])))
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
	kS = m.G12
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
	kX = m.G29
	if fK == kX {
		goto b5
	}
	kY = m.G12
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
	gi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[576])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[582])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[582])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[580])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[583])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[584])))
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
	ks = m.G17
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eY, kt)
	a = m.M
	if ku == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eZ = Fn8120(m, c1)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[582])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[576])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[585])))
	u = Fn8111(m, kM, b+164, -2147483647, c5)
	a = m.M
	if u == 0 {
		J = c5
		K = 406
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G12
	if fu == kN {
		goto cA
	}
	kO = m.G29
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
	kU = m.G30
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn8149(m, fH, kV)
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
	dK = k8 + 21592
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
	k2 = m.G35
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+102482, b+80)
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
	fU = 21592
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fT + fU
	k5 = m.G35
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, fT+44210, b+96)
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
	fU = 102944
	goto cL
cF:
	la = m.G1
	aA = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aA == 0 {
		dK = la + 102944
		dL = 1
		dM = f5
		goto M
	}
	lb = m.G1
	bk = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bk == 0 {
		dK = lb + 21592
		dL = 2
		dM = aA
		goto M
	}
	lc = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ld = Fn8343(m, lc, 3)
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
	lj = m.G29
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
	m.Env.PyErr_SetString(m, ln, ll+55479)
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
	lu = m.Env.Py_EnterRecursiveCall(m, lt+10679)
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
	m.Env.PyErr_SetString(m, ly, lw+42561)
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
	gu = Fn8111(m, lr, b+164, -2147483647, dl)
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
	gJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[576])))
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
	lG = m.G17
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
	gX = Fn8120(m, dm)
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
	ah = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[586])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[587])))
	z = Fn8110(m, lZ)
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
	hs = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[579])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[588])))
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
	i = Fn8111(m, bo, hB, hC, 0)
	a = m.M
	Fn8074(m, dA)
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
	mc = m.G29
	if hH == mc {
		goto db
	}
	md = m.G12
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
	ia = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[589])))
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
	mF = Fn8344(m)
	a = m.M
	if mF != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	mG = m.G1
	mH = m.G35
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, mG+44210, b+64)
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
	dI = mn + 21592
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
	mh = m.G35
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+102482, b+32)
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
	hR = 21592
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ + hR
	mk = m.G35
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, hQ+44210, b+48)
	a = m.M
	bu = d
	bv = e
	bw = f
	bx = hP
	by = i
	bz = dD
	goto g
dp:
	hR = 102944
	goto dq
dk:
	mp = m.G1
	aD = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aD == 0 {
		dH = 0
		dI = mp + 102944
		dJ = 1
		goto V
	}
	mq = m.G1
	bt = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bt == 0 {
		dH = aD
		dI = mq + 21592
		dJ = 2
		goto V
	}
	h3 = 0
	mr = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ms = Fn8343(m, mr, 3)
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
	ih = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[590])))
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
	io = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[591])))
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
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k2 = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[592])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 3510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 102944
	hR = m.G15
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, bf+102398, b)
	a = m.M
c:
	hF = m.G1
	Fn9135(m, hF+3500, 384, hF+2760)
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
	Fn9135(m, hu+3500, h, hu+2760)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[599])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[600])))
	dS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dS {
		aJ = b4
		goto ab
	}
	dV = dR + 941652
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
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[601])))
	if dY == iJ {
		goto bj
	}
	iL = m.G33
	if dY != iL {
		goto bk
	}
bj:
	iM = Fn9125(m, c, dZ)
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
	Fn9135(m, dN+3500, 387, dN+2760)
	a = m.M
	O = 0
	goto d
bo:
	cJ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[595])))
	bT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[596])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	Y = Fn9127(m, aD, cR, cS)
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[593])))
	n = Fn9120(m, hO, aB, aB)
	a = m.M
	if n == aB {
		goto bn
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[594])))
	cG = 0
	p = Fn9120(m, hQ, cG, cG)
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
	hJ = Fn9191(m, l3, l1+l2<<2, b+64, b+60, l2, bR, hI+3510)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 3510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 102944
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bd+102398, b+32)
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
	hW = m.G17
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, cL, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cM = Fn9137(m, bT)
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[598])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[595])))
	bW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[596])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	aa = Fn9127(m, aF, c8, c9)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[603])))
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
	h8 = m.G17
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c2, h9)
	a = m.M
	if ia == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn9137(m, bW)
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
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[595])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[596])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ir
	ac = Fn9127(m, aH, dp, dq)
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[605])))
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
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dj, im)
	a = m.M
	if in == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dk = Fn9137(m, bZ)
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[606])))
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[607])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[608])))
	if dJ == iz {
		goto bP
	}
	iB = m.G33
	if dJ != iB {
		goto bQ
	}
bP:
	iC = Fn9125(m, c, dK)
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
	iE = m.G23
	if q == iE {
		goto at
	}
	iF = m.G24
	if q == iF {
		goto at
	}
	iG = m.G5
	if q != iG {
		goto bT
	}
at:
	iH = m.G23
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[609])))
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		aJ = b5
		goto ab
	}
	dV = dT + 940356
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[609])))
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
	iO = m.G23
	if r == iO {
		goto au
	}
	iP = m.G24
	if r == iP {
		goto au
	}
	iQ = m.G5
	if r != iQ {
		goto bW
	}
au:
	iR = m.G23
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
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[610])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= d9 {
		bh = b6
		goto aw
	}
	ec = d9
	ed = d8 + 940860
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
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[609])))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eb {
		bh = b7
		goto aw
	}
	ec = eb
	ed = ea + 940356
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[611])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[595])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[612])))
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
	i3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[595])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[613])))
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
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[614])))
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
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, en, i1)
	a = m.M
	if i2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eo = Fn9137(m, b8)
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
	i5 = m.G17
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, er, i6)
	a = m.M
	if i7 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	es = Fn9137(m, b9)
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
	jc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[595])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[615])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	aO = Fn9127(m, aN, eG, eH)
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
	jl = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[618])))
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
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eA, jf)
	a = m.M
	if jg == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eB = Fn9137(m, cb)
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
	ah = Fn9127(m, aQ, eX, eY)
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[619])))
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
	js = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[595])))
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[620])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[621])))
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
	ju = m.G17
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e9, jv)
	a = m.M
	if jw == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fa = Fn9137(m, ch)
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[620])))
	D = Fn9123(m, jA)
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
	j4 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[622])))
	j5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[623])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[621])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[624])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[613])))
	E = Fn9123(m, jI)
	a = m.M
	if E == 0 {
		f = j
		g = fq
		h = 410
		goto a
	}
	jJ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[614])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[612])))
	F = Fn9123(m, jO)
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
	aT = Fn9127(m, aS, fB, fC)
	a = m.M
	Fn9112(m, cl)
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
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[625])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[626])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[626])))
	if fO == jW {
		goto cC
	}
	jY = m.G33
	if fO != jY {
		goto cD
	}
cC:
	jZ = Fn9125(m, c, fP)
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[627])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[628])))
	ak = Fn9123(m, j8)
	a = m.M
	if ak == 0 {
		f = d
		g = 0
		h = 413
		goto a
	}
	fU = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[629])))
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
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[613])))
	G = Fn9123(m, kd)
	a = m.M
	if G == 0 {
		goto T
	}
	ke = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[614])))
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[612])))
	u = Fn9123(m, kj)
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[620])))
	H = Fn9123(m, kl)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[630])))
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
	aV = Fn9127(m, aU, gb, gc)
	a = m.M
	Fn9112(m, cp)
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[631])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[632])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[613])))
	I = Fn9123(m, ky)
	a = m.M
	if I == 0 {
		goto U
	}
	kz = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[614])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[633])))
	if gw == kD {
		goto cW
	}
	kF = m.G33
	if gw != kF {
		goto cX
	}
cW:
	kG = Fn9125(m, c, gx)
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
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[618])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[613])))
	J = Fn9123(m, kM)
	a = m.M
	if J == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kN = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[614])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[636])))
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
	kT = m.G23
	if v == kT {
		goto bd
	}
	kU = m.G24
	if v == kU {
		goto bd
	}
	kV = m.G5
	if v != kV {
		goto c5
	}
bd:
	kW = m.G23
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[609])))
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
