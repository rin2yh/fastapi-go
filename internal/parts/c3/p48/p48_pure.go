//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p47"
	"unsafe"
)

func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c8, km, b, c9, da, db, eq, dc, er, dd, es, kn, et, ko, eu, kp int32
	var ev, kq, ew, bD, ex, kr, ey, ks, ez, bE, eA, kt, bF, eB, bG, ku int32
	var de, kv, bH, eC, df, dg, eD, dh, eE, kw, eF, kx, eG, eH, ky, eI int32
	var kz, kA, kB, bI, eJ, kC, aX, kD, eK, eL, kE, kF, kG, q, i, c int32
	var z, di, eM, eN, eO, kH, eP, kI, eQ, kJ, kK, d, ay, eR, kL, kM int32
	var eS, kN, dj, kO, aY, eT, eU, kP, kQ, kR, eV, kS, dk, kT, bJ, kU int32
	var dl, ab, kV, eW, dm, eX, dn, eY, kW, az, A, B, eZ, e0, kX, do int32
	var kY, aZ, e1, e2, kZ, k0, k1, dp, H, k2, k3, bK, bL, e3, e4, e5 int32
	var e6, a0, aA, e7, e8, k, e9, fa, fb, fc, k4, k5, k6, fd, fe, ff int32
	var k7, dq, bM, fg, ac, k8, fh, k9, fi, la, fj, fk, fl, fm, fn, fo int32
	var fp, bN, fq, fr, I, bO, fs, ft, dr, fu, lb, bP, ad, J, lc, fv int32
	var ld, le, lf, lg, lh, ds, fw, fx, dt, li, fy, du, fz, lj, lk, dv int32
	var fA, ll, lm, ln, lo, lp, lq, bQ, fB, fC, fD, lr, dw, bR, ls, lt int32
	var lu, fE, aB, lv, lw, a1, fF, fG, fH, lx, ly, a2, fI, fJ, bS, a3 int32
	var lz, fK, fL, ae, af, aC, aD, aE, fM, bT, fN, fO, fP, fQ, lA, fR int32
	var fS, lB, fT, lC, lD, lE, bU, lF, lG, lH, lI, aF, bV, aG, fU, fV int32
	var bW, fW, e, fX, bX, lJ, lK, lL, lM, aH, bY, aI, fY, fZ, r, dx int32
	var f0, lN, lO, lP, lQ, dy, lR, lS, f1, lT, lU, g, f2, f3, f4, lV int32
	var a4, lW, f5, lX, lY, lZ, l4, l5, dz, f6, bZ, l6, l7, l8, l9, aJ int32
	var b0, aK, f7, f8, f9, ga, ma, dA, mb, a5, gb, gc, mc, md, me, gd int32
	var dB, K, mf, mg, b1, b2, ge, gf, gg, gh, aL, gi, gj, a6, v, gk int32
	var gl, dC, gm, gn, gp, gq, mh, mi, mj, mk, gr, gs, gt, gu, gv, b3 int32
	var ml, mm, mn, mo, aM, b4, aN, gw, gx, gy, mp, dD, mq, a7, gz, gA int32
	var mr, ms, mt, gB, dE, f, gC, gD, gE, gF, mu, dF, mv, a8, gG, gH int32
	var mw, mx, my, gI, C, mz, mA, b5, dG, gJ, gK, gL, gM, gN, gO, gP int32
	var a9, mB, mC, b6, gQ, gR, b7, gS, gT, dH, w, gU, mD, mE, gV, gW int32
	var gX, b8, mF, gY, dI, mG, dJ, b9, ca, cb, gZ, h, cc, ba, g0, ag int32
	var s, mH, mI, g1, mJ, dK, g2, dL, g3, g4, dM, cd, dN, g5, mK, mL int32
	var mM, g6, g7, g8, g9, mN, ha, ce, hb, dO, hc, aO, hd, he, hf, hg int32
	var hh, mO, mP, bb, bc, hi, hj, dP, dQ, hk, hl, L, cf, ah, cg, hm int32
	var aP, hn, ho, hp, hq, ch, aQ, hr, hs, bd, ht, mQ, mR, mS, aR, be int32
	var hu, hv, dR, dS, hw, hx, ai, ci, cj, ck, mT, mU, mV, cl, hy, hz int32
	var hA, hB, hC, hD, hE, hF, dT, aj, hG, hH, hI, hJ, mW, mX, mY, mZ int32
	var D, hK, hL, bf, m0, dU, m1, dV, hM, hN, cm, hO, hP, ak, al, am int32
	var an, ao, dW, hQ, hR, cn, co, cp, aS, bg, x, y, hS, hT, hU, cq int32
	var aT, bh, bi, l, n, o, dX, hV, hW, hX, hY, hZ, h0, h1, dY, N int32
	var O, P, Q, R, S, T, U, V, W, ap, cr, h2, m2, h3, m3, dZ int32
	var m4, bj, h4, h5, m5, m6, m7, h6, m8, d0, m9, X, na, nb, cs, d1 int32
	var h7, h8, h9, ia, aU, ib, ic, bk, nc, j, id, ie, ig, ih, bl, nd int32
	var ii, ne, nf, ij, ik, il, ct, ng, nh, im, ni, nj, d2, cu, cv, cw int32
	var in, cx, cy, bm, io, E, aq, t, nk, nl, ip, nm, d3, iq, d4, ir int32
	var is, d5, d6, it, iu, nn, no, np, iv, iw, d7, ix, iy, nq, iz, nr int32
	var ns, cz, iA, cA, iB, iC, iD, iE, nt, nu, bn, bo, iF, iG, d8, d9 int32
	var iH, iI, ar, Y, cB, cC, iJ, u, iK, iL, iM, iN, ea, F, iO, nv int32
	var nw, nx, ny, nz, nA, nB, Z, iP, iQ, iR, iS, as, nC, nD, cD, eb int32
	var iT, iU, iV, iW, bp, iX, aV, iY, aa, iZ, i0, i1, i2, i3, i4, cE int32
	var i5, i6, i7, i8, nE, nF, nG, nH, G, i9, ja, bq, nI, ec, nJ, nK int32
	var jb, jc, nL, jd, je, ed, ee, br, bs, bt, bu, jf, nM, ef, jg, nN int32
	var nO, eg, eh, ei, jh, cF, cG, cH, cI, cJ, cK, cL, cM, ji, jj, jk int32
	var jl, jm, jn, jo, bv, bw, bx, by, jp, jq, bz, jr, js, jt, ju, cN int32
	var jv, jw, jx, jy, jz, jA, cO, jB, jC, cP, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, ej, ek, el, em, en, eo, cQ, cR, cS, cT, cU, cV, cW int32
	var jM, jN, p, at, aW, au, av, aw, ax, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, cX, jY, jZ, cY, j0, j1, cZ, j2, j3, c0, j4, j5, c1 int32
	var j6, j7, j8, c2, nP, nQ, nR, c3, j9, ka, c4, kb, kc, c5, kd, ke int32
	var c6, kf, kg, c7, kh, ki, kj, bA, bB int32
	var kk, nS, nT, nU int64
	var ep, nV, kl, bC, nW, nX, nY, nZ float64
	_, _, _ = kD, kG, nR
	c8 = 0
	km = m.G0
	b = km - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	kk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kk
	c9 = m.G1
	nS = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nU
	if l3 == c8 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da < 0 {
		goto t
	}
	if da == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 20969
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 21920
	kD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bB
	}
	eK = aX + 5130
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	if l2 < 2 {
		goto bD
	}
	eL = 3
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	kE = m.G12
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, aX+104287, b)
	a = m.M
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c4 == 0 {
		goto u
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c5 == 0 {
		goto v
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kd {
		goto v
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ke
	if ke != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == 0 {
		goto w
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kf {
		goto w
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kg
	if kg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
w:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 == 0 {
		goto x
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kh {
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ki
	if ki != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
x:
	kj = m.G1
	Fn3622(m, kj+20955, 460, kj+2194)
	a = m.M
	bA = b
	bB = 0
j:
	m.G0 = bA + 128
	return bB
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j9 {
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ka
	if ka != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 20969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2 + 21920
	nP = m.G12
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, c2+104287, b+32)
	a = m.M
	goto t
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
bG:
	kH = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[3])))
	kI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eQ == 0 {
		goto bH
	}
	kJ = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, di, eP)
	a = m.M
	d = kJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ay = 0
	if d != 0 {
		goto bJ
	}
	l = ay
	n = i
	o = 467
a:
	dX = 0
	hV = l
	hW = dX
	hX = dX
	hY = n
	hZ = c
	h0 = dX
	h1 = o
bK:
	dY = 0
	N = hV
	O = dY
	P = hW
	Q = hX
	R = hY
	S = hZ
	T = h0
	U = h1
	V = dY
	W = dY
c:
	bv = N
	bw = O
	bx = P
	by = Q
	jp = R
	jq = S
	bz = T
	jr = U
	js = 0
	jt = V
	ju = W
bL:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cN == 0 {
		goto y
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jv {
		goto y
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jw
	if jw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if bw == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cO == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cP == 0 {
		goto C
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jD {
		goto C
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jE
	if jE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
C:
	if by == 0 {
		goto D
	}
	jF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jF {
		goto D
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jG
	if jG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	if bx == 0 {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	jL = m.G1
	Fn3622(m, jL+20955, jr, jL+2194)
	a = m.M
	ej = 0
	ek = jp
	el = jq
	em = js
	en = jt
	eo = ju
bM:
	if d == 0 {
		p = b
		at = ej
		aW = ek
		au = el
		av = em
		aw = en
		ax = eo
		goto G
	}
	cQ = b
	cR = ej
	cS = ek
	cT = el
	cU = em
	cV = en
	cW = eo
bN:
	jM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jM {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jN
	if jN != 0 {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = cQ
	at = cR
	aW = cS
	au = cT
	av = cU
	aw = cV
	ax = cW
G:
	if av == 0 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto H
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	if ax == 0 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jQ {
		goto I
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jR
	if jR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
I:
	if aw == 0 {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	jU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jU {
		goto aA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jV
	if jV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aA:
	if au == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if cX == 0 {
		goto L
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jY {
		goto L
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jZ
	if jZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if cY == 0 {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < j0 {
		goto M
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = j1
	if j1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cZ == 0 {
		goto N
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < j2 {
		goto N
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j3
	if j3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if c0 == 0 {
		goto O
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < j4 {
		goto O
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = j5
	if j5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if c1 == 0 {
		bA = p
		bB = at
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < j6 {
		bA = p
		bB = at
		goto j
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = j7
	if j7 != 0 {
		bA = p
		bB = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	bA = p
	bB = at
	goto j
av:
	switch l2 + -2 {
	case 0:
		df = c8
		goto aB
	case 1:
		goto bO
	default:
		goto bA
	}
aw:
	kn = m.G1
	et = 0
	ko = Fn3708(m, l3, l1+l2<<2, b+64, b+96, l2, da, kn+20969, et)
	a = m.M
	if ko < et {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eu != 0 {
		bD = eu
		goto bP
	}
	kp = m.G5
	ev = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < ev {
		goto bQ
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(kq))) = ev + 1
bQ:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	bD = ew
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ex != 0 {
		bE = ex
		goto bR
	}
	kr = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < ey {
		goto bS
	}
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(ks))) = ey + 1
bS:
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ez
	bE = ez
bR:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eA != 0 {
		bG = eA
		goto bT
	}
	kt = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[4])))
	eB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eB + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = bF
bT:
	if 1 < uint32(l2) {
		q = bD
		i = bE
		c = bG
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ku == 0 {
		j8 = l2
		goto az
	}
	de = l2 + 1
	if de == 2 {
		q = bD
		i = bE
		c = bG
		goto k
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+96+de<<2)))
	if kv == 0 {
		j8 = de
		goto az
	}
	q = bD
	i = bE
	c = bG
	goto k
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = es + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	goto aw
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < er {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = er + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	goto ax
bz:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eq + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	goto ay
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eD {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eD + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	if df != 0 {
		eH = df
		goto b0
	}
	kw = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eF {
		goto b1
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eF + 1
b1:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eG
	eH = eG
b0:
	ky = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < eI {
		goto b2
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = eI + 1
b2:
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kA
	kB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[4])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eJ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	kC = m.G5
	q = eH
	i = kC
	c = bI
	goto k
bO:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	df = bH
	goto aB
bB:
	eK = aX + 5883
	goto bC
bD:
	eL = 2
	goto bE
bH:
	kK = m.Env.PyObject_GetAttr(m, di, eP)
	a = m.M
	d = kK
	goto bI
P:
	cr = 0
	h2 = m.Env.PyList_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h2
	m2 = m.G5
	if h2 == cr {
		cK = cr
		cL = m2
		goto l
	}
	h3 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[5])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[6])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, m3, dZ, m4)
	a = m.M
	if bj == 0 {
		goto b5
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	X = bj
b7:
	na = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nb = m.G21
	if na == nb {
		goto b8
	}
	aU = 0
	ib = b + 68
	ic = -2147483646
	bk = X
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	j = Fn3608(m, bk, ib, ic)
	a = m.M
	if aU == 0 {
		goto Q
	}
	id = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < id {
		goto Q
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ie
	if ie != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	ig = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ig {
		goto aC
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ih
	if ih != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aC:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	nd = m.G5
	if j == bl {
		cK = bl
		cL = nd
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ne = m.G32
	if ii == ne {
		goto ca
	}
	nf = m.G31
	if ii != nf {
		goto cb
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	ij = *(*int32)(unsafe.Add(a, uint32(j)))
	if ij <= 1073741823 {
		goto cc
	}
	cx = j
	cy = 0
	bm = 0
R:
	io = b + 68
	E = cx
	aq = cy
	t = 0
cd:
	if bm != 0 {
		goto ce
	}
	nk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nl = m.G32
	ip = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if nk != nl {
		goto cf
	}
	if ip <= aq {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(nm+aq<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iq < 1073741824 {
		is = iq
		d5 = d3
		goto aD
	}
	d6 = d3
aE:
	iA = aq + 1
	cA = d6
cg:
	if t == 0 {
		goto S
	}
	iB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iB {
		goto S
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iC
	if iC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iD + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iE + 1
ci:
	nt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nu = m.G21
	if nt == nu {
		goto cj
	}
	ar = d
	Y = 0
	cB = io
	cC = -2147483648
T:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Fn3608(m, ar, cB, cC)
	a = m.M
	if Y == iJ {
		goto U
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iK {
		goto U
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iL
	if iL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	iM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iM {
		goto aF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iN
	if iN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	ea = 0
	if u != 0 {
		goto ck
	}
	ed = ea
	ee = 0
aG:
	br = 0
	bs = ed
	bt = ee
	bu = cA
aH:
	jf = *(*int32)(unsafe.Add(a, uint32(bu)))
	nM = m.G5
	ef = 0
	if 1073741823 < jf {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nM
		goto V
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jg
	nN = m.G5
	if jg != 0 {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nN
		goto V
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	nO = m.G5
	cF = br
	cG = bs
	cH = ef
	cI = bt
	cJ = nO
V:
	ji = cF
	jj = cG
	jk = cH
	jl = cI
	jm = cJ
	jn = 0
cl:
	jo = 0
	bv = ji
	bw = jj
	bx = jk
	by = jl
	jp = jm
	jq = c
	bz = jn
	jr = 473
	js = ap
	jt = jo
	ju = jo
	goto bL
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eR = m.Env.PyObject_Size(m, z)
	a = m.M
	if eR == -1 {
		l = ay
		n = i
		o = 468
		goto a
	}
	ep = base.F64_convert_i32_s(eR)
	kL = m.G5
	if i != kL {
		goto cm
	}
	kM = m.G5
	if q != kM {
		goto cn
	}
	eS = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[5])))
	dj = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[7])))
	kO = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kN, dj, kO)
	a = m.M
	if aY == 0 {
		goto co
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eT {
		ap = aY
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT + 1
	ap = aY
	goto P
e:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	l = aT
	n = bh
	o = bi
	goto a
f:
	fX = m.Env.PyObject_Size(m, e)
	a = m.M
	if fX != -1 {
		goto cp
	}
	l = ay
	n = e
	o = 485
	goto a
n:
	fW = 0
	hV = fR
	hW = fW
	hX = fW
	hY = bW
	hZ = aC
	h0 = aD
	h1 = aE
	goto bK
cm:
	lE = m.G5
	if q == lE {
		e = i
		goto f
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lG
	lH = m.G12
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	aF = Fn3608(m, lI, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bV = 484
	if aF == bU {
		l = bU
		n = i
		o = bV
		goto a
	}
	aG = 0
	Fn3655(m, aF, aG, aG, aG)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aT = aG
	bh = i
	bi = bV
	goto e
cn:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dl = kU
cq:
	ab = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ab == 0 {
		goto cr
	}
	kV = m.G5
	if ab != kV {
		goto cs
	}
cr:
	eW = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if eW != 0 {
		dl = eW
		goto cq
	}
	dm = 0
	az = dm
	A = dm
	B = dm
ct:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[5])))
	do = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[9])))
	kY = *(*int32)(unsafe.Add(a, uint32(do)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kX, do, kY)
	a = m.M
	if aZ == eZ {
		goto cu
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	H = aZ
cw:
	k2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k3 = m.G21
	if k2 == k3 {
		goto cx
	}
	a0 = H
	aA = 0
	e7 = b + 68
	e8 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	k = Fn3608(m, a0, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if aA == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		goto aI
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aI:
	if k == 0 {
		goto o
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = m.G32
	if k4 != k5 {
		goto aJ
	}
	k6 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if k6 == 0 {
		goto aJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if fd <= 1073741823 {
		goto cz
	}
	ac = k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k8 = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fh {
		goto aK
	}
	k9 = m.G5
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fi
	if fi != 0 {
		goto aK
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aK:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fj
	if B == fj {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if az == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if A == 0 {
		e = ac
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		e = ac
		goto f
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fp
	if fp != 0 {
		e = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = ac
	goto f
co:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aL
	}
	kP = m.G16
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_GivenExceptionMatches(m, eU, kQ)
	a = m.M
	if kR != 0 {
		goto cA
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	kS = m.G5
	l = eV
	n = kS
	o = 471
	goto a
aL:
	dk = Fn3625(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	kT = m.G5
	if dk != 0 {
		ap = dk
		goto P
	}
	l = ay
	n = kT
	o = 471
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cs:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eX + 1
cB:
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < eY {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = eY + 1
cC:
	kW = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	az = ab
	A = kW
	B = dn
	goto ct
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == I {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lb = m.G12
	bP = 475
	if fu == dr {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	J = *(*int32)(unsafe.Add(a, uint32(lb)))
	if ad == J {
		goto ac
	}
	lc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(lc)+84))
	if fv&67108864 == 0 {
		goto cD
	}
	ld = Fn3717(m, ad, J)
	a = m.M
	dv = ld
aM:
	if dv == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
ac:
	fA = m.G1
	Fn3622(m, fA+20955, 475, fA+2194)
	a = m.M
	Fn3718(m, bJ, b+116, b+124, b+120)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&1 != 0 {
		goto cE
	}
	ln = m.Env.PyThreadState_Get(m)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3645(m, ln, lo, lp, lq)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	aC = c
	aD = bQ
	aE = 478
g:
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = az
	if bT == 0 {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	if B == 0 {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	lA = m.G5
	fR = 0
	if A == fR {
		bW = lA
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	lB = m.G5
	if 1073741823 < fS {
		bW = lB
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	lC = m.G5
	if fT != 0 {
		bW = lC
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	lD = m.G5
	bW = lD
	goto n
cu:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cF
	}
	kZ = m.G16
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, e2, k0)
	a = m.M
	if k1 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	dp = Fn3625(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if dp == 0 {
		goto o
	}
	H = dp
	goto cw
cx:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e3 + 1
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto aN
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	a0 = bL
	aA = bK
	e7 = b + 64
	e8 = 2
	goto cy
aO:
	if 1073741823 < dq {
		ac = bM
		goto X
	}
	fg = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		ac = bM
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ac = bM
	goto X
aJ:
	ff = m.Env.PySequence_List(m, k)
	a = m.M
	if ff == 0 {
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = k7
	bM = ff
	goto aO
cz:
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fe
	dq = fe
	bM = k
	goto aO
cD:
	le = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+84))
	if -1 < lf {
		goto p
	}
	if -1 < fv {
		goto p
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if lg&1073741824 == 0 {
		goto p
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if lh&64 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if ds == 0 {
		goto cI
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if fw < 1 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fw
	dt = ds + 16
cJ:
	li = *(*int32)(unsafe.Add(a, uint32(dt)))
	if li == J {
		goto ac
	}
	fy = fx + -1
	if fy == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fy
	dt = dt + 4
	goto cJ
p:
	lk = m.Env.PyErr_GivenExceptionMatches(m, ad, J)
	a = m.M
	dv = lk
	goto aM
cI:
	du = ad
cK:
	if du == 0 {
		goto cL
	}
	fz = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if fz != J {
		du = fz
		goto cK
	}
	goto ac
cL:
	lj = m.G18
	dv = base.B2i32(J == lj)
	goto aM
cE:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fB + 1
cM:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	lr = m.G1
	dw = 481
	bR = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bR == 0 {
		ae = I
		af = dw
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[10])))
	lt = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lu = m.G27
	if lt == lu {
		aB = bR
		goto cN
	}
	fE = Fn3731(m, bR, ls)
	a = m.M
	if fE == 0 {
		ae = I
		af = dw
		goto d
	}
	aB = fE
cN:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[11])))
	a1 = m.Env.PyUnicode_Concat(m, lw, aB)
	a = m.M
	if a1 != 0 {
		goto cO
	}
	ae = aB
	af = dw
d:
	aC = q
	aD = ae
	aE = af
	goto g
cO:
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	lx = m.G12
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	a2 = Fn3608(m, ly, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto aR
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aR:
	bS = 480
	if a2 == 0 {
		ae = fH
		af = bS
		goto d
	}
	a3 = 0
	lz = m.G5
	Fn3655(m, a2, a3, a3, lz)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fK {
		ae = a3
		af = bS
		goto d
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fL
	if fL != 0 {
		ae = a3
		af = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ae = a3
	af = bS
	goto d
cp:
	if base.F64_eq(base.F64_convert_i32_s(fX), ep) != 0 {
		goto cP
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = m.G22
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	aH = Fn3608(m, lM, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	bY = 486
	if aH == bX {
		l = bX
		n = e
		o = bY
		goto a
	}
	aI = 0
	Fn3655(m, aH, aI, aI, aI)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fZ
	if fZ != 0 {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	l = aI
	n = e
	o = bY
	goto a
cP:
	r = Fn3715(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dx = 487
	if r == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lN = m.G29
	lO = m.G1
	if f0 != lN {
		goto cQ
	}
	nV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bC = nV
q:
	lU = m.Env.PyFloat_FromDouble(m, base.F64_add(bC, float64(0)))
	a = m.M
	g = lU
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f2 {
		goto aS
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f3
	if f3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	lV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[13])))
	lW = m.G5
	if a4 == lW {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lX = m.G29
	if f5 != lX {
		goto cS
	}
	nW = *(*float64)(unsafe.Add(a, uint32(g)+8))
	nX = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	if base.F64_le(nW, nX) != 0 {
		goto af
	}
cT:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[5])))
	dA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[14])))
	mb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ma, dA, mb)
	a = m.M
	if a5 == f9 {
		goto cU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gb + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	K = a5
cW:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mg = m.G21
	if mf == mg {
		goto cX
	}
	aL = 0
	gi = b + 68
	gj = -2147483647
	a6 = K
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	v = Fn3608(m, a6, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	if aL == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	gm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gm {
		goto aU
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gn
	if gn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aU:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gp
	gq = 490
	if v == gp {
		x = dC
		y = gq
		goto b
	}
	mh = m.G9
	if v == mh {
		goto aV
	}
	mi = m.G10
	if v == mi {
		goto aV
	}
	mj = m.G5
	if v != mj {
		goto cZ
	}
aV:
	mk = m.G9
	gt = base.B2i32(v == mk)
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if gt != 0 {
		goto c1
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	mn = m.G22
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aM = Fn3608(m, mo, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	b4 = 491
	if aM == b3 {
		x = b3
		y = b4
		goto b
	}
	aN = 0
	Fn3655(m, aM, aN, aN, aN)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gw {
		aS = aN
		bg = b4
		goto h
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gx
	if gx != 0 {
		aS = aN
		bg = b4
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	x = aN
	y = b4
b:
	hS = x
	hT = 0
	hU = y
c2:
	cq = 0
	N = hS
	O = cq
	P = hT
	Q = cq
	R = e
	S = c
	T = cq
	U = hU
	V = cq
	W = g
	goto c
cQ:
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[13])))
	lQ = m.G28
	if f0 != lQ {
		goto c3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dy&1 != 0 {
		bC = float64(0)
		goto q
	}
	if 15 < uint32(dy) {
		goto c4
	}
	lR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = base.F64_convert_i32_s(lR * (1 - dy&2))
	goto q
c3:
	lT = m.Env.PyNumber_Add(m, r, lP)
	a = m.M
	g = lT
	goto cR
c4:
	kl = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(kl, float64(-1)) != 0 {
		bC = kl
		goto q
	}
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		bC = float64(-1)
		goto q
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f1
	l = f1
	n = e
	o = dx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	x = aS
	y = bg
	goto b
af:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l7
	l8 = m.G22
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aJ = Fn3608(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	b0 = 489
	if aJ == bZ {
		x = bZ
		y = b0
		goto b
	}
	aK = 0
	Fn3655(m, aJ, aK, aK, aK)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f7 {
		aS = aK
		bg = b0
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f8
	if f8 != 0 {
		aS = aK
		bg = b0
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aS = aK
	bg = b0
	goto h
aX:
	f6 = 0
	if f6 <= dz {
		goto c5
	}
	x = f6
	y = 488
	goto b
aT:
	l4 = m.Env.PyObject_RichCompare(m, g, a4, int32(1))
	a = m.M
	l5 = Fn3714(m, l4)
	a = m.M
	dz = l5
	goto aX
cS:
	lY = m.G28
	if f5 != lY {
		goto aT
	}
	if g == a4 {
		goto af
	}
	lZ = Fn3780(m, g, a4)
	a = m.M
	dz = lZ
	goto aX
c5:
	if dz == 0 {
		goto cT
	}
	goto af
cU:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto aY
	}
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, gc, md)
	a = m.M
	if me != 0 {
		goto c6
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	x = gd
	y = 490
	goto b
aY:
	dB = Fn3625(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB != 0 {
		K = dB
		goto cW
	}
	x = 0
	y = 490
	goto b
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ge {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ge + 1
c7:
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	gg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	aL = b1
	gi = b + 64
	gj = 2
	a6 = b2
	goto cY
cZ:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gr <= gs {
		gt = gs
		goto c0
	}
	hS = 0
	hT = gr
	hU = gq
	goto c2
c1:
	gy = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[5])))
	dD = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[17])))
	mq = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dD, mq)
	a = m.M
	if a7 == 0 {
		goto c9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gz {
		f = a7
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz + 1
	f = a7
a0:
	gC = 0
	gD = m.Env.PyList_New(m, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	if gD != 0 {
		goto da
	}
	cn = gC
	co = 494
ah:
	cp = 0
	N = cn
	O = cp
	P = cp
	Q = cp
	R = e
	S = c
	T = cp
	U = co
	V = f
	W = g
	goto c
c9:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto a1
	}
	mr = m.G16
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gA, ms)
	a = m.M
	if mt != 0 {
		goto db
	}
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gB
	x = gB
	y = 492
	goto b
a1:
	dE = Fn3625(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	if dE != 0 {
		f = dE
		goto a0
	}
	x = dC
	y = 492
	goto b
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
da:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gE
	gF = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[5])))
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[6])))
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, dF, mv)
	a = m.M
	if a8 == gE {
		goto dc
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gG {
		C = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gG + 1
	C = a8
a2:
	mz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mA = m.G21
	if mz == mA {
		goto dd
	}
	gN = 0
	gO = b + 68
	gP = -2147483646
	a9 = C
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	mC = Fn3608(m, a9, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mC
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto ai
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gQ {
		goto ai
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gR
	if gR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	gS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a3:
	dH = 495
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		cn = b7
		co = dH
		goto ah
	}
	gU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mD = m.G32
	if gU == mD {
		goto df
	}
	mE = m.G31
	if gU != mE {
		goto dg
	}
df:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if gV <= 1073741823 {
		goto dh
	}
	h = w
	cc = 0
	ba = 0
aj:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	ag = cc
	s = g0
di:
	if ba != 0 {
		goto dj
	}
	mH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mI = m.G32
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mH != mI {
		goto dk
	}
	if g1 <= ag {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(mJ+ag<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if g2 < 1073741824 {
		g4 = g2
		dM = dK
		goto a4
	}
	cd = dK
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	hc = ag + 1
	aO = cd
dl:
	if s == 0 {
		goto ak
	}
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
dm:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
dn:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mP = m.G21
	if mO == mP {
		goto do
	}
	L = 0
	cf = -2147483648
	ah = d
	cg = b + 68
al:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	aP = Fn3608(m, ah, cg, cf)
	a = m.M
	if L == hm {
		goto am
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	hp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hp {
		goto a6
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hq
	if hq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	ch = 494
	if aP != 0 {
		goto dp
	}
	ht = 0
dq:
	ak = f
	al = 0
	am = ht
	an = ch
	ao = aO
s:
	dW = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hQ {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hR
	if hR != 0 {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = ak
	O = h
	P = al
	Q = am
	R = e
	S = c
	T = dW
	U = an
	V = f
	W = g
	goto c
a7:
	cn = 0
	co = 495
	goto ah
dc:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto dr
	}
	mw = m.G16
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gH, mx)
	a = m.M
	if my == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gI = Fn3625(m, dF)
	a = m.M
	if gI == 0 {
		goto a7
	}
	C = gI
	goto a2
dd:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	dG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gJ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gJ + 1
ds:
	gK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gK + 1
dt:
	gL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gL {
		goto a8
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gM
	if gM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a8:
	gN = b5
	gO = b + 64
	gP = 3
	a9 = dG
	goto de
a9:
	if 1073741823 < dJ {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	gZ = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gZ
	if gZ != 0 {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = b9
	cc = ca
	ba = cb
	goto aj
dg:
	b8 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if b8 == 0 {
		cn = b7
		co = dH
		goto ah
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mF)+112))
	if gY != 0 {
		goto du
	}
	dI = 0
	N = b7
	O = b8
	P = dI
	Q = dI
	R = e
	S = c
	T = dI
	U = dH
	V = f
	W = g
	goto c
dh:
	gW = gV + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	gX = 0
	dJ = gW
	b9 = w
	ca = gX
	cb = gX
	goto a9
du:
	mG = *(*int32)(unsafe.Add(a, uint32(w)))
	dJ = mG
	b9 = b8
	ca = -1
	cb = gY
	goto a9
dv:
	hP = 0
	ak = hP
	al = hP
	am = dT
	an = ch
	ao = aO
	goto s
dw:
	ce = 0
	hb = 495
	if s != 0 {
		ak = ce
		al = ce
		am = ce
		an = hb
		ao = s
		goto s
	}
	dO = 0
	N = dO
	O = h
	P = dO
	Q = ce
	R = e
	S = c
	T = dO
	U = hb
	V = f
	W = g
	goto c
r:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if s == 0 {
		goto an
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ha
	ej = mN
	ek = e
	el = c
	em = ha
	en = f
	eo = g
	goto bM
dj:
	dN = m.T0[ba].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dN
	if dN != 0 {
		hc = ag
		aO = dN
		goto dl
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto r
	}
	mK = m.G23
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = Fn3644(m, g5, mL)
	a = m.M
	if mM == 0 {
		goto dw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(dM))) = g4 + 1
	cd = dM
	goto a5
dk:
	if g1 <= ag {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h+16+ag<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < g3 {
		cd = dL
		goto a5
	}
	g4 = g3
	dM = dL
	goto a4
do:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hi {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi + 1
dx:
	hj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hj + 1
dy:
	dP = 1
	dQ = b + 64
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hl
	if hl != 0 {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = bc
	cf = dP
	ah = bb
	cg = dQ
	goto al
dz:
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mR = m.G21
	if mQ == mR {
		goto dA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = f
	ci = mS
	cj = -2147483644
	ck = b + 64 | 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mU
	mV = Fn3608(m, ai, ck, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mV
	cl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cl == 0 {
		goto ap
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hE {
		goto bd
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hF
	if hF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	dT = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == dT {
		goto be
	}
	hG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+52))
	hI = *(*int32)(unsafe.Add(a, uint32(hG)+56))
	if hI == 0 {
		goto bf
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if hJ == 0 {
		goto bf
	}
	mW = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	D = mW
bg:
	if D == 0 {
		goto be
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bh
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if m0 <= dU {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dU + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(m1+dU<<2))) = D
	cm = 0
aq:
	hO = 0
	if cm == hO {
		ag = hc
		s = aO
		goto di
	}
	ak = D
	al = hO
	am = dT
	an = ch
	ao = aO
	goto s
dp:
	aQ = Fn3749(m, aP, g, 0)
	a = m.M
	if aQ == 0 {
		ak = f
		al = aP
		am = 0
		an = ch
		ao = aO
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		goto bi
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	bd = m.Env.PyFloat_FromDouble(m, base.F64_add(ep, float64(-1)))
	a = m.M
	if bd != 0 {
		goto dz
	}
	ht = aQ
	goto dq
dA:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hu {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hu + 1
dC:
	hv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hv {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hv + 1
dD:
	dR = 5
	dS = b + 64
	hw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hw {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hx
	if hx != 0 {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = be
	ci = aR
	cj = dR
	ck = dS
	goto ao
be:
	goto dv
bf:
	if hH == 0 {
		goto dE
	}
	mX = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	if mX != 0 {
		mY = Fn3770(m, z, aj)
		a = m.M
		D = mY
		goto bg
	}
dE:
	mZ = Fn3771(m, z, aj)
	a = m.M
	D = mZ
	goto bg
dB:
	dV = m.Env.PyList_Append(m, bf, D)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hM {
		cm = dV
		goto aq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hN
	if hN != 0 {
		cm = dV
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cm = dV
	goto aq
l:
	cM = 0
	ji = cK
	jj = cM
	jk = cM
	jl = cM
	jm = cL
	jn = cM
	goto cl
b5:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bj
	}
	m5 = m.G16
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, h5, m6)
	a = m.M
	if m7 != 0 {
		goto dF
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	m8 = m.G5
	cK = h6
	cL = m8
	goto l
bj:
	d0 = Fn3625(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	m9 = m.G5
	if d0 == 0 {
		cK = cr
		cL = m9
		goto l
	}
	X = d0
	goto b7
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
b8:
	cs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < h7 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = h7 + 1
dG:
	h8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < h8 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = h8 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	h9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h9 {
		goto bk
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ia
	if ia != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bk:
	aU = d1
	ib = b + 64
	ic = 3
	bk = cs
	goto b9
ar:
	jh = 0
	cF = eg
	cG = eh
	cH = jh
	cI = jh
	cJ = ei
	goto V
bl:
	if 1073741823 < d2 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	in = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = in
	if in != 0 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cx = cu
	cy = cv
	bm = cw
	goto R
cb:
	ct = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	ng = m.G5
	if ct == 0 {
		eg = bl
		eh = j
		ei = ng
		goto ar
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	im = *(*int32)(unsafe.Add(a, uint32(nh)+112))
	ni = m.G5
	if im == 0 {
		eg = bl
		eh = j
		ei = ni
		goto ar
	}
	nj = *(*int32)(unsafe.Add(a, uint32(j)))
	d2 = nj
	cu = ct
	cv = -1
	cw = im
	goto bl
cc:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ik
	il = 0
	d2 = ik
	cu = j
	cv = il
	cw = il
	goto bl
bm:
	ed = jd
	ee = je
	goto aG
dI:
	ed = 0
	ee = cE
	goto aG
dJ:
	ns = m.G5
	cz = 0
	if t != 0 {
		br = cz
		bs = cz
		bt = cz
		bu = t
		goto aH
	}
	eg = 0
	eh = cz
	ei = ns
	goto ar
m:
	iv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iv {
		goto bn
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iw
	if iw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	if t == d7 {
		goto as
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ix {
		goto as
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iy
	if iy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iz
	nr = m.G5
	cQ = b
	cR = nq
	cS = nr
	cT = c
	cU = ap
	cV = iz
	cW = d7
	goto bN
ce:
	it = m.T0[bm].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if it != 0 {
		iA = aq
		cA = it
		goto cg
	}
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto m
	}
	nn = m.G23
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn3644(m, iu, no)
	a = m.M
	if np == 0 {
		goto dJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aD:
	*(*int32)(unsafe.Add(a, uint32(d5))) = is + 1
	d6 = d5
	goto aE
cf:
	if ip <= aq {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(E+aq<<2+16)))
	ir = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ir {
		d6 = d4
		goto aE
	}
	is = ir
	d5 = d4
	goto aD
cj:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iF + 1
dK:
	iG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iG + 1
dL:
	d8 = 1
	d9 = b + 64
	iH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iH {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iI
	if iI != 0 {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bn
	Y = bo
	cB = d9
	cC = d8
	goto T
ck:
	F = m.Env.PyFloat_FromDouble(m, ep)
	a = m.M
	if F == 0 {
		jd = ea
		je = u
		goto bm
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nv = m.G29
	if iO != nv {
		goto dM
	}
	nw = m.G5
	if F == nw {
		goto dN
	}
	nY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nZ = *(*float64)(unsafe.Add(a, uint32(u)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_mul(nY, nZ))
	a = m.M
	Z = nx
at:
	if Z != 0 {
		goto dO
	}
	br = F
	bs = ea
	bt = u
	bu = cA
	goto aH
dM:
	nz = m.G28
	if iO != nz {
		goto dP
	}
	nA = Fn3786(m, u, F)
	a = m.M
	Z = nA
	goto at
dN:
	ny = Fn3785(m, u)
	a = m.M
	Z = ny
	goto at
dP:
	nB = m.Env.PyNumber_Multiply(m, u, F)
	a = m.M
	Z = nB
	goto at
dO:
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		goto bo
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iQ
	if iQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iR {
		goto bp
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iS
	if iS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nD = m.G21
	if nC == nD {
		goto dQ
	}
	bp = as
	iX = -2147483647
	aV = 0
	iY = io
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aa = Fn3608(m, bp, iY, iX)
	a = m.M
	if aV == 0 {
		goto au
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto bq
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i3 {
		goto br
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i4
	if i4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	if aa == cE {
		goto bs
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+52))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+56))
	if i7 == 0 {
		goto bt
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 == 0 {
		goto bt
	}
	nE = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, z, aa)
	a = m.M
	G = nE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		jd = aa
		je = cE
		goto bm
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto bv
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bv:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nI = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if nI <= ec {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ec + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nJ+ec<<2))) = G
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	E = nL
	aq = iA
	t = cA
	goto cd
dQ:
	cD = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iT + 1
dT:
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = iU + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	iV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iV {
		goto bx
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iW
	if iW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bx:
	bp = cD
	iX = 2
	aV = eb
	iY = b + 64
	goto dR
bs:
	goto dI
bt:
	if i6 == 0 {
		goto dV
	}
	nF = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	if nF != 0 {
		nG = Fn3770(m, z, aa)
		a = m.M
		G = nG
		goto bu
	}
dV:
	nH = Fn3771(m, z, aa)
	a = m.M
	G = nH
	goto bu
dS:
	nK = m.Env.PyList_Append(m, bq, G)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jb {
		goto by
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jc
	if jc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
by:
	if nK != 0 {
		goto bs
	}
	goto bw
	goto bw
}
func Fn6739(m *base.Module, l0 int32) int32 {
	a := m.M
	var iB, c, iC, c2, iD, iE, iF, c3, c4, bG, cc, c5, c6, c7, c8, c9 int32
	var da, cd, iG, iH, iI, iJ, ce, db, cf, dc, iK, dd, cg, iL, de, iM int32
	var df, dg, dh, di, dj, dk, dl, ch, z, aX, dm, dn, ci, iN, iO, aH int32
	var bH, am, iP, iQ, do, dp, iR, dq, dr, cj, aY, iS, iT, ck, bI, cl int32
	var cm, bJ, bK, cn, co, bL, cp, iU, iV, ds, dt, bM, iW, bN, du, dv int32
	var iX, dw, dx, cq, bO, dy, iY, dz, dA, cr, cs, dB, dC, dD, dE, dF int32
	var ct, cu, iZ, i0, i1, dG, bP, i2, dH, i3, dI, i4, i5, dJ, aZ, dK int32
	var dL, dM, dN, i6, i7, cv, i8, i9, ja, dO, dP, dQ, dR, dS, dT, dU int32
	var jb, jc, dV, jd, a0, a1, dW, dX, dY, dZ, d0, je, d1, jf, jg, jh int32
	var ji, jj, cw, jk, jl, jm, jn, cx, jo, jp, d2, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, d3, jA, aI, jB, an, d4, jC, d5, aJ, d6, jD int32
	var jE, jF, d7, d8, d9, ea, eb, jG, jH, ao, ec, jI, ed, aK, ee, jJ int32
	var jK, jL, ef, eg, eh, ei, ej, jM, jN, ap, ek, jO, el, aL, em, jP int32
	var jQ, jR, en, eo, ep, eq, er, jS, jT, aq, es, jU, et, aM, eu, jV int32
	var jW, jX, ev, ew, ex, ey, a2, jY, jZ, j0, j1, k, a3, ez, eA, eB int32
	var eC, N, eD, aN, eE, j2, j3, j4, eF, eG, aO, eH, j5, j6, j7, eI int32
	var eJ, aP, eK, j8, j9, ka, eL, eM, aQ, eN, kb, kc, kd, eO, eP, aR int32
	var eQ, ke, kf, kg, eR, eS, eT, eU, cy, kh, ki, kj, kk, cz, kl, km int32
	var kn, ko, eV, cA, kp, eW, kq, I, kr, ks, eX, eY, eZ, kt, ku, e0 int32
	var cB, e1, kv, kw, e2, kx, ar, ky, e3, e4, kz, kA, kB, e5, e6, e7 int32
	var e8, e9, kC, kD, a4, aS, fa, fb, bQ, fc, kE, kF, kG, fd, fe, kH int32
	var kI, aT, ff, l, fg, fh, fi, o, cC, fj, fk, E, fl, a5, fm, fn int32
	var kJ, q, fo, fp, kK, kL, fq, fr, cD, J, fs, U, ft, fu, kM, kN int32
	var kO, fv, a6, kP, kQ, kR, kS, O, kT, kU, a7, kV, kW, kX, fw, kY int32
	var kZ, fx, fy, fz, fA, k0, k1, ak, cE, cF, cG, k2, fB, fC, fD, fE int32
	var k3, k4, k5, fF, fG, fH, fI, fJ, fK, fL, fM, k6, k7, n, fN, F int32
	var bR, fO, fP, P, fQ, bS, fR, fS, k8, V, fT, fU, k9, la, fV, fW int32
	var lb, lc, as, ld, fX, fY, le, lf, lg, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, bT, lh, f8, li, lj, j, G, f9, bU, ga, lk, ll, lm, gb int32
	var gc, ln, lo, lp, gd, ge, lq, lr, ls, cH, a8, lt, lu, lv, lw, W int32
	var lx, a9, ly, lz, lA, gf, lB, lC, gg, gh, gi, gj, aU, r, gk, gl int32
	var lD, lE, lF, gm, gn, lG, lH, lI, gp, gq, lJ, lK, lL, cI, gr, lM int32
	var lN, lO, ba, lP, lQ, lR, lS, X, lT, bb, lU, lV, lW, gs, lX, lY int32
	var gt, gu, gv, gw, gx, lZ, l1, l2, at, l3, gy, gz, l4, l5, l6, gA int32
	var gB, gC, gD, cJ, cK, l7, gE, l8, b, H, gF, bV, gG, l9, ma, mb int32
	var gH, gI, mc, md, me, gJ, gK, mf, mg, mh, cL, bc, mi, mj, mk, ml int32
	var Y, mm, bd, mn, mo, mp, gL, mq, mr, gM, gN, gO, gP, Z, gQ, gR int32
	var gS, ms, mt, mu, cM, be, mv, mw, mx, my, au, mz, bf, gT, mA, mB int32
	var av, gU, gV, gW, mC, mD, mE, gX, mF, mG, gY, gZ, g0, g1, aa, g2 int32
	var g3, g4, mH, mI, mJ, cN, bg, mK, mL, mM, mN, aw, mO, bh, g5, mP int32
	var mQ, ax, g6, g7, g8, mR, mS, mT, g9, mU, mV, ha, hb, hc, hd, ab int32
	var he, hf, hg, mW, mX, mY, hh, bi, mZ, m0, m1, m2, ay, m3, bj, hi int32
	var m4, m5, az, hj, hk, hl, m6, m7, m8, hm, m9, na, hn, ho, hp, hq int32
	var aV, s, hr, hs, nb, nc, nd, ht, hu, ne, nf, ng, hv, hw, nh, ni int32
	var nj, cO, hx, nk, nl, nm, bk, nn, no, np, nq, ac, nr, bl, ns, nt int32
	var nu, hy, nv, nw, hz, hA, hB, hC, ad, cP, hD, hE, nx, ny, nz, bm int32
	var nA, nB, nC, nD, ae, nE, bn, nF, nG, nH, hF, nI, nJ, hG, hH, hI int32
	var hJ, bW, K, hK, hL, nK, nL, nM, cQ, hM, nN, nO, nP, bo, nQ, nR int32
	var nS, nT, af, nU, bp, nV, nW, nX, hN, nY, nZ, hO, hP, hQ, hR, hS int32
	var n0, n1, n2, aA, n3, hT, hU, n4, n5, n6, hV, hW, hX, hY, L, hZ int32
	var cR, h0, n7, n8, n9, h1, h2, oa, ob, oc, h3, bq, od, oe, of, og int32
	var al, oh, br, h4, h5, oi, oj, ok, h6, h7, aW, h8, h9, ol, om, on int32
	var ia, ib, bX, bY, bZ, b0, b1, b2, b3, b4, ic, ag, ah, id, A, B int32
	var C, D, Q, R, S, T, cS, ai, aj, aB, aC, aD, ie, cT, cU, cV int32
	var cW, cX, ig, t, p, u, v, w, x, y, ih, ii, b5, b6, b7, b8 int32
	var b9, ca, ij, ik, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, il, im int32
	var bC, bD, bE, bF, f, g, h, i, in, io, aE, aF, aG, ip, iq, ir int32
	var is, it, oo, op, oq, cY, cZ, iu, iv, d, e, or, iw, os, ot, c0 int32
	var ix, cb, ou, iy, iz, ov, ow, ox, oy, oz, oA, iA, c1 int32
	var oB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iK, ky, kT, kU, k2, ld, lx, lT, l3, mm, mz, mO, m3, nr, nE, nU
	_, _ = n3, oh
	iB = m.G0
	c = iB - 256
	m.G0 = c
	iC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[19])))
	if c2 == 0 {
		goto aO
	}
	if c2 != l0 {
		goto aP
	}
	c1 = 0
F:
	m.G0 = c + 256
	return c1
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
aQ:
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[19]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[20]))) = bG
	cc = 0
	if bG != 0 {
		goto aR
	}
	d = cc
	e = 1
a:
	or = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[19])))
	if iw == 0 {
		goto aS
	}
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[20])))
	if d^1|base.B2i32(ot == 0) != 0 {
		cb = iw
		goto aT
	}
	c0 = m.G1
	Fn6759(m, c0+8598, e, c0+880)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[19])))
	if ix == 0 {
		goto i
	}
	cb = ix
aT:
	ou = m.G1
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[19]))) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iz
	if iz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
i:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[19])))
	if oA != 0 {
		goto aU
	}
	iA = -1
aV:
	c1 = iA
	goto F
aP:
	iD = m.G1
	iE = m.G6
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+98945)
	a = m.M
	c1 = -1
	goto F
aR:
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c5 + 1
aW:
	c6 = m.G1
	c7 = m.Env.PyImport_AddModuleRef(m, c6+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[21]))) = c7
	if c7 == 0 {
		d = cc
		e = 1
		goto a
	}
	c8 = m.G1
	c9 = m.Env.PyImport_AddModuleRef(m, c8+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[22]))) = c9
	if c9 == 0 {
		d = cc
		e = 1
		goto a
	}
	da = 0
	cd = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[19])))
	iH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21])))
	iI = m.Env.PyObject_SetAttrString(m, iG, cd+84169, iH)
	a = m.M
	if !(da <= iI) {
		d = da
		e = 1
		goto a
	}
	iJ = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if ce&-65536 == 51314688 {
		goto aX
	}
	db = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(ce)>>(uint(db)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cf + 8603
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf + 46433
	dc = c + 48
	iK = m.Env.PyOS_snprintf(m, dc, int32(200), cf+68343, c+db)
	a = m.M
	dd = 1
	cg = 0
	iL = m.Env.PyErr_WarnEx(m, cg, dc, dd)
	a = m.M
	if iL < cg {
		d = cg
		e = dd
		goto a
	}
aX:
	de = 0
	iM = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[23]))) = df
	if df == 0 {
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+104833, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[24]))) = di
	if di == 0 {
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+104833, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[25]))) = dl
	if dl == 0 {
		d = dj
		e = 1
		goto a
	}
	ch = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ch, int32(1733))
	a = m.M
	if z == ch {
		d = ch
		e = 1
		goto a
	}
	aX = z + 16
	dm = 0
	dn = dm
	ci = dm
aY:
	iN = m.G1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+447280+ci))))
	aH = dn
	bH = iO | 65280
	am = ci + 1
aZ:
	if bH&1 == 0 {
		goto a0
	}
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+447280+am))))
	*(*uint8)(unsafe.Add(a, uint32(aX+aH))) = uint8(iQ)
	do = 1
	bJ = aH + do
	bK = am + do
a1:
	if 1733 <= uint32(bJ) {
		goto a2
	}
	if bH&512 == 0 {
		dn = bJ
		ci = bK
		goto aY
	}
	aH = bJ
	bH = int32(uint32(bH) >> 1)
	am = bK
	goto aZ
a2:
	if bK != 1079 {
		goto a3
	}
	cn = 0
	co = cn
	bL = cn
	cp = cn
a4:
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+446800+bL))))
	ds = iV & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, aX+co, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	if bM == dt {
		bN = bM
		goto G
	}
	if uint32(cp) < 15 {
		bN = bM
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = iW
G:
	if bN != 0 {
		goto a5
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	d = 0
	e = 1
	goto a
a0:
	dp = am + 2
	iR = m.G1
	dq = iR + 447280 + am
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	cj = dr & 255
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a6
	}
	ck = dp
	bI = aY
	cl = cj
I:
	cm = bI + 3
	if cm == 0 {
		goto a7
	}
	base.MemoryCopy(m, aX+aH, aX+(aH-(cl+bI))+-3, cm)
a7:
	bJ = cm + aH
	bK = ck
	goto a1
a6:
	if !(base.I32_extend8_s(aY) < 0) {
		ck = dp
		bI = aY & 31
		cl = aY<<2&384 + cj
		goto I
	}
	iS = m.G1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+447280+am+2))))
	ck = am + 3
	bI = iT
	cl = aY<<7&16256 + cj
	goto I
a3:
	oo = m.G1
	op = m.G6
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	m.Env.PyErr_SetString(m, oq, oo+67512)
	a = m.M
	cY = 0
	cZ = 1
	iu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iu {
		d = cY
		e = cZ
		goto a
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iv
	if iv != 0 {
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = cY
	e = cZ
	goto a
a8:
	cq = dw
	bO = -44
a9:
	dy = m.G1
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dy+447232+bO+44))))
	dz = iY & 127
	dA = m.Env.PyBytes_FromStringAndSize(m, aX+cq, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+933124+bO+644))) = dA
	if dA != 0 {
		goto ba
	}
	cr = 0
	cs = 1
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dB {
		d = cr
		e = cs
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		d = cr
		e = cs
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = cr
	e = cs
	goto a
a5:
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(iX+933124+bL+176))) = bN
	dw = co + ds
	dx = cp + 1
	if dx != 106 {
		co = dw
		bL = bL + 4
		cp = dx
		goto a4
	}
	goto a8
bb:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	ct = 176
bc:
	cu = 1
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+933124+ct)))
	i1 = m.Env.PyObject_Hash(m, i0)
	a = m.M
	if i1 == -1 {
		goto bd
	}
	dG = ct + 4
	if dG != 644 {
		ct = dG
		goto bc
	}
	bP = 0
	i2 = m.G1
	dH = m.Env.PyLong_FromLong(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[26]))) = dH
	if dH == bP {
		d = bP
		e = cu
		goto a
	}
	i3 = m.G1
	dI = m.Env.PyLong_FromLong(m, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[27]))) = dI
	if dI == 0 {
		d = bP
		e = cu
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto c
	}
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = i5
	dJ = 1
	aZ = m.Env.PyTuple_Pack(m, dJ, c)
	a = m.M
	if aZ == 0 {
		goto be
	}
	dK = m.G1
	dL = Fn6740(m, 0, dK+777056, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[28]))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dM {
		cv = dL
		goto bf
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dN
	if dN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[28])))
	cv = i7
bf:
	if cv != 0 {
		dO = cv
		goto K
	}
be:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto bh
	}
	d = 1
	e = dJ
	goto a
ba:
	dD = bO + 4
	if dD != 0 {
		cq = cq + dz
		bO = dD
		goto a9
	}
	goto bb
c:
	it = 1
	d = it
	e = it
	goto a
L:
	jh = m.Env.PyErr_Occurred(m)
	a = m.M
	if jh != 0 {
		goto c
	}
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[29])))
	if jj == 0 {
		goto bi
	}
	cw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
	jl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	jm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	jn = m.Env.PyObject_SetAttr(m, jk, jl, jm)
	a = m.M
	if jn < 0 {
		goto c
	}
bi:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto c
	}
	jo = m.G1
	jp = m.Env.PyDict_GetItemString(m, cx, jo+8603)
	a = m.M
	if jp != 0 {
		goto bj
	}
	d2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[19])))
	jr = m.Env.PyDict_SetItemString(m, cx, d2+8603, jq)
	a = m.M
	if jr < 0 {
		goto c
	}
bj:
	js = Fn6741(m)
	a = m.M
	if js < 0 {
		goto c
	}
	jt = Fn6742(m)
	a = m.M
	if jt < 0 {
		goto c
	}
	ju = Fn6743(m)
	a = m.M
	if ju < 0 {
		goto c
	}
	jv = Fn6744(m)
	a = m.M
	if jv < 0 {
		goto c
	}
	jw = Fn6745(m)
	a = m.M
	if jw < 0 {
		goto c
	}
	jx = Fn6746(m)
	a = m.M
	if jx < 0 {
		goto c
	}
	jy = Fn6747(m)
	a = m.M
	if jy < 0 {
		goto c
	}
	jz = Fn6748(m)
	a = m.M
	if jz < 0 {
		goto c
	}
	d3 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jA
	aI = 1
	jB = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[33])))
	an = Fn6749(m, jB, c+48, aI)
	a = m.M
	if an != 0 {
		goto bk
	}
	d = aI
	e = 3
	goto a
bd:
	d = 0
	e = cu
	goto a
K:
	dP = m.G1
	dQ = 0
	dR = Fn6740(m, dO, dP+777144, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[34]))) = dR
	if dR == dQ {
		goto bl
	}
	dS = m.G1
	dT = 0
	dU = Fn6740(m, dT, dS+777164, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[35]))) = dU
	if dU != 0 {
		goto bm
	}
bl:
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto c
	}
bm:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto c
	}
	dV = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dV == 0 {
		goto k
	}
	jd = m.G1
	a0 = m.Env.PyUnicode_FromStringAndSize(m, jd+94257, int32(9))
	a = m.M
	if a0 == 0 {
		goto k
	}
	a1 = m.Env.PyObject_GetItem(m, dV, a0)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	if a1 == 0 {
		goto k
	}
	dY = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if dY == -1 {
		goto k
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[36]))) = dY
	goto L
bh:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[28])))
	dO = ja
	goto K
k:
	d1 = 1
	jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[36]))) = d1
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto L
	}
	d = 1
	e = d1
	goto a
bk:
	d4 = 3
	jC = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[32])))
	aJ = Fn6750(m, an, d5)
	a = m.M
	if aJ == 0 {
		ai = d4
		aj = an
		goto g
	}
	d6 = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[20])))
	jF = m.Env.PyDict_SetItem(m, jE, d5, aJ)
	a = m.M
	if jF < d6 {
		Q = d4
		R = an
		S = aJ
		T = d6
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto O
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	eb = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[38])))
	ao = Fn6749(m, jH, c+48, 1)
	a = m.M
	if ao != 0 {
		goto bn
	}
	d = 1
	e = 5
	goto a
l:
	if aG == 0 {
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ip {
		goto p
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iq
	if iq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	if aF == 0 {
		d = aI
		e = aE
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ir {
		d = aI
		e = aE
		goto a
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = is
	if is != 0 {
		d = aI
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aI
	e = aE
	goto a
b:
	in = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < in {
		aE = f
		aF = h
		aG = i
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = io
	if io != 0 {
		aE = f
		aF = h
		aG = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = f
	aF = h
	aG = i
	goto l
m:
	if bD == 0 {
		aE = bC
		aF = bE
		aG = bF
		goto l
	}
	f = bC
	g = bD
	h = bE
	i = bF
	goto b
q:
	il = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < il {
		bC = bx
		bD = by
		bE = bz
		bF = bB
		goto m
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = im
	if im != 0 {
		bC = bx
		bD = by
		bE = bz
		bF = bB
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	bC = bx
	bD = by
	bE = bz
	bF = bB
	goto m
n:
	if bv == 0 {
		bC = bs
		bD = bt
		bE = bu
		bF = bw
		goto m
	}
	bx = bs
	by = bt
	bz = bu
	bA = bv
	bB = bw
	goto q
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ij {
		bs = b5
		bt = b7
		bu = b8
		bv = b9
		bw = ca
		goto n
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik
	if ik != 0 {
		bs = b5
		bt = b7
		bu = b8
		bv = b9
		bw = ca
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bs = b5
	bt = b7
	bu = b8
	bv = b9
	bw = ca
	goto n
d:
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		goto R
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if u == 0 {
		bs = t
		bt = v
		bu = w
		bv = x
		bw = y
		goto n
	}
	b5 = t
	b6 = u
	b7 = v
	b8 = w
	b9 = x
	ca = y
	goto Q
r:
	ig = 0
	t = cT
	p = cU
	u = ig
	v = cV
	w = cW
	x = ig
	y = cX
	goto d
j:
	ie = 0
	cT = aB
	cU = aC
	cV = ie
	cW = aD
	cX = ie
	goto r
g:
	aB = ai
	aC = aj
	aD = 0
	goto j
f:
	cS = 0
	t = Q
	p = R
	u = S
	v = cS
	w = T
	x = cS
	y = cS
	goto d
bn:
	ec = 5
	jI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[37])))
	aK = Fn6750(m, ao, ed)
	a = m.M
	if aK == 0 {
		ai = ec
		aj = ao
		goto g
	}
	ee = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[20])))
	jL = m.Env.PyDict_SetItem(m, jK, ed, aK)
	a = m.M
	if jL < ee {
		Q = ec
		R = ao
		S = aK
		T = ee
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto T
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	ej = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[40])))
	ap = Fn6749(m, jN, c+48, 1)
	a = m.M
	if ap == 0 {
		d = 1
		e = 6
		goto a
	}
	ek = 6
	jO = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[39])))
	aL = Fn6750(m, ap, el)
	a = m.M
	if aL == 0 {
		ai = ek
		aj = ap
		goto g
	}
	em = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[20])))
	jR = m.Env.PyDict_SetItem(m, jQ, el, aL)
	a = m.M
	if jR < em {
		Q = ek
		R = ap
		S = aL
		T = em
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
V:
	er = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[42])))
	aq = Fn6749(m, jT, c+48, 1)
	a = m.M
	if aq == 0 {
		d = 1
		e = 7
		goto a
	}
	es = 7
	jU = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[41])))
	aM = Fn6750(m, aq, et)
	a = m.M
	if aM == 0 {
		ai = es
		aj = aq
		goto g
	}
	eu = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[20])))
	jX = m.Env.PyDict_SetItem(m, jW, et, aM)
	a = m.M
	if jX < eu {
		Q = es
		R = aq
		S = aM
		T = eu
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	a2 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j0
	oB = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = oB
	j1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	k = Fn6749(m, j1, c+48, 5)
	a = m.M
	if k == 0 {
		d = 1
		e = 8
		goto a
	}
	a3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[46])))
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[45])))
	eC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[44])))
	N = 8
	eD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	aN = Fn6750(m, k, eD)
	a = m.M
	if aN == 0 {
		ai = N
		aj = k
		goto g
	}
	eE = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[20])))
	j4 = m.Env.PyDict_SetItem(m, j3, eD, aN)
	a = m.M
	if j4 < eE {
		Q = N
		R = k
		S = aN
		T = eE
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	aO = Fn6750(m, k, eC)
	a = m.M
	if aO == 0 {
		ai = N
		aj = k
		goto g
	}
	eH = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[20])))
	j7 = m.Env.PyDict_SetItem(m, j6, eC, aO)
	a = m.M
	if j7 < eH {
		Q = N
		R = k
		S = aO
		T = eH
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eJ
	if eJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	aP = Fn6750(m, k, eB)
	a = m.M
	if aP == 0 {
		ai = N
		aj = k
		goto g
	}
	eK = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[20])))
	ka = m.Env.PyDict_SetItem(m, j9, eB, aP)
	a = m.M
	if ka < eK {
		Q = N
		R = k
		S = aP
		T = eK
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	aQ = Fn6750(m, k, eA)
	a = m.M
	if aQ == 0 {
		ai = N
		aj = k
		goto g
	}
	eN = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[20])))
	kd = m.Env.PyDict_SetItem(m, kc, eA, aQ)
	a = m.M
	if kd < eN {
		Q = N
		R = k
		S = aQ
		T = eN
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	aR = Fn6750(m, k, ez)
	a = m.M
	if aR == 0 {
		ai = N
		aj = k
		goto g
	}
	eQ = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[20])))
	kg = m.Env.PyDict_SetItem(m, kf, ez, aR)
	a = m.M
	if kg < eQ {
		Q = N
		R = k
		S = aR
		T = eQ
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	cy = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	ki = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[49])))
	kj = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[50])))
	kk = m.Env.PyDict_SetItem(m, kh, ki, kj)
	a = m.M
	if !(0 <= kk) {
		d = 1
		e = 10
		goto a
	}
	cz = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	km = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[51])))
	kn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[52])))
	ko = m.Env.PyDict_SetItem(m, kl, km, kn)
	a = m.M
	if !(0 <= ko) {
		d = 1
		e = 11
		goto a
	}
	eV = 0
	cA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[23])))
	eW = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[53])))
	kq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[54])))
	I = Fn6751(m, eV, kp, eW, eW, kq, eV)
	a = m.M
	if I == 0 {
		d = 1
		e = 14
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ks = m.G11
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[23])))
	eZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	if kr != ks {
		goto bo
	}
	kt = m.Env.PyDict_SetItem(m, I, eZ, eY)
	a = m.M
	e0 = kt
bp:
	cB = 0
	if cB <= e0 {
		goto bq
	}
	aB = 15
	aC = I
	aD = cB
	goto j
bo:
	ku = m.Env.PyObject_SetItem(m, I, eZ, eY)
	a = m.M
	e0 = ku
	goto bp
bq:
	e1 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[23])))
	kw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	e2 = 14
	kx = m.G8
	ar = Fn6752(m, kx, kw, kv, I)
	a = m.M
	if ar == 0 {
		aB = e2
		aC = I
		aD = cB
		goto j
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	e3 = 0
	e4 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[20])))
	kA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[53])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, ar)
	a = m.M
	if kB < e3 {
		Q = e2
		R = I
		S = ar
		T = e3
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e5 {
		goto ae
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e6
	if e6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	e9 = 18
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[53])))
	a4 = Fn6753(m, kD)
	a = m.M
	if a4 == 0 {
		d = 1
		e = e9
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aS = Fn6754(m, a4, c+52, -2147483648)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto ag
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fb
	if fb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	if aS == 0 {
		d = 1
		e = e9
		goto a
	}
	bQ = 0
	fc = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[20])))
	kF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[56])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aS)
	a = m.M
	if !(bQ <= kG) {
		aB = 18
		aC = aS
		aD = bQ
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fd {
		goto ah
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fe
	if fe != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[39])))
	aT = Fn6753(m, kI)
	a = m.M
	if aT == 0 {
		d = 1
		e = 21
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	ff = 21
	l = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if l == 0 {
		aB = ff
		aC = aT
		aD = bQ
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto ai
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fi {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fi + 1
br:
	o = Fn6755(m, l)
	a = m.M
	if o == 0 {
		cC = 0
		t = ff
		p = l
		u = cC
		v = cC
		w = bQ
		x = l
		y = cC
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fj {
		goto aj
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	E = Fn6756(m, o)
	a = m.M
	if E != 0 {
		goto bs
	}
	b1 = 21
	b2 = o
	b3 = 0
	b4 = l
s:
	ic = 0
	b5 = b1
	b6 = b2
	b7 = b3
	b8 = ic
	b9 = b4
	ca = ic
	goto Q
e:
	cT = A
	cU = B
	cV = C
	cW = D
	cX = 0
	goto r
h:
	id = 0
	f = ag
	g = ah
	h = id
	i = id
	goto b
bs:
	fl = 0
	a5 = 21
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[57])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[54])))
	q = Fn6751(m, E, o, fn, fn, kJ, fl)
	a = m.M
	if q == 0 {
		fo = 0
		t = a5
		p = E
		u = o
		v = fo
		w = fl
		x = l
		y = fo
		goto d
	}
	if o == l {
		goto bt
	}
	fp = 0
	kK = m.G1
	kL = m.Env.PyDict_SetItemString(m, q, kK+84701, l)
	a = m.M
	if kL < fp {
		cE = a5
		cF = fp
		cG = l
		goto t
	}
bt:
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ak
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cD = 0
	J = m.Env.PyList_New(m, cD)
	a = m.M
	if J != 0 {
		goto bu
	}
	fs = 0
	t = a5
	p = E
	u = o
	v = q
	w = cD
	x = fs
	y = fs
	goto d
bv:
	k2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	Fn6758(m, J, ak)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	fD = 0
	fE = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[20])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[57])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, ak)
	a = m.M
	if fD <= k5 {
		goto bw
	}
	t = a5
	p = E
	u = o
	v = q
	w = ak
	x = 0
	y = fD
	goto d
t:
	t = cE
	p = E
	u = o
	v = q
	w = cF
	x = cG
	y = 0
	goto d
bu:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cE = 22
		cF = cD
		cG = J
		goto t
	}
	ft = 0
	fu = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[58])))
	kN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[59])))
	kO = m.Env.PyDict_SetItem(m, U, kM, kN)
	a = m.M
	if !(ft <= kO) {
		t = 22
		p = E
		u = o
		v = q
		w = ft
		x = J
		y = U
		goto d
	}
	fv = 0
	a6 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[60])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[54])))
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[61])))
	O = Fn6757(m, a6+776880, fv, kP, kQ, kR, kS)
	a = m.M
	if O == 0 {
		t = 22
		p = E
		u = o
		v = q
		w = fv
		x = J
		y = U
		goto d
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kU = m.Env.PyList_Append(m, J, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = U
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	if a7 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	kV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kW = m.G11
	kX = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[62])))
	if kV != kW {
		goto bx
	}
	kY = m.Env.PyDict_SetItem(m, q, fw, O)
	a = m.M
	fx = kY
by:
	fy = 0
	if fy <= fx {
		goto bz
	}
	t = 22
	p = E
	u = o
	v = q
	w = O
	x = J
	y = fy
	goto d
bx:
	kZ = m.Env.PyObject_SetItem(m, q, fw, O)
	a = m.M
	fx = kZ
	goto by
bz:
	fz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[57])))
	ak = Fn6752(m, E, k1, o, q)
	a = m.M
	if ak != 0 {
		goto bv
	}
	cE = a5
	cF = 0
	cG = J
	goto t
bw:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		goto an
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	fH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fH {
		goto ao
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fI
	if fI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto aq
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	k6 = m.G16
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k7
	n = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if n == 0 {
		d = 1
		e = 26
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fN + 1
bA:
	F = Fn6755(m, n)
	a = m.M
	if F == 0 {
		bR = 0
		t = 26
		p = n
		u = n
		v = bR
		w = bR
		x = bR
		y = bR
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto ar
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	P = Fn6756(m, F)
	a = m.M
	if P == 0 {
		b1 = 26
		b2 = n
		b3 = F
		b4 = 0
		goto s
	}
	fQ = 0
	bS = 26
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[63])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[54])))
	V = Fn6751(m, P, F, fS, fS, k8, fQ)
	a = m.M
	if V == 0 {
		fT = 0
		t = bS
		p = P
		u = n
		v = F
		w = fT
		x = fT
		y = fQ
		goto d
	}
	if F == n {
		goto bB
	}
	fU = 0
	k9 = m.G1
	la = m.Env.PyDict_SetItemString(m, V, k9+84701, n)
	a = m.M
	if !(fU <= la) {
		t = bS
		p = P
		u = n
		v = F
		w = V
		x = 0
		y = fU
		goto d
	}
bB:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto as
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[63])))
	as = Fn6752(m, P, lc, F, V)
	a = m.M
	if as == 0 {
		A = bS
		B = P
		C = F
		D = V
		goto e
	}
	ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	fX = 0
	fY = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[20])))
	lf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[63])))
	lg = m.Env.PyDict_SetItem(m, le, lf, as)
	a = m.M
	if !(fX <= lg) {
		t = bS
		p = P
		u = as
		v = F
		w = V
		x = 0
		y = fX
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fZ {
		goto at
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f0
	if f0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	f7 = 0
	bT = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[23])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	li = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[54])))
	lj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[65])))
	j = Fn6751(m, f7, lh, f8, f8, li, lj)
	a = m.M
	if j == 0 {
		d = 1
		e = 30
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 33
		g = j
		h = 0
		i = f7
		goto b
	}
	f9 = 0
	bU = 33
	ga = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[66])))
	ll = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[43])))
	lm = m.Env.PyDict_SetItem(m, G, lk, ll)
	a = m.M
	if lm < f9 {
		A = bU
		B = G
		C = j
		D = f9
		goto e
	}
	gb = 0
	gc = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[67])))
	lo = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[68])))
	lp = m.Env.PyDict_SetItem(m, G, ln, lo)
	a = m.M
	if lp < gb {
		A = bU
		B = G
		C = j
		D = gb
		goto e
	}
	gd = 0
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[58])))
	lr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[59])))
	ls = m.Env.PyDict_SetItem(m, G, lq, lr)
	a = m.M
	if ls < gd {
		A = bU
		B = G
		C = j
		D = gd
		goto e
	}
	cH = 0
	a8 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[69])))
	lu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	lv = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	lw = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[70])))
	W = Fn6757(m, a8+776896, cH, lt, lu, lv, lw)
	a = m.M
	if W == cH {
		bX = bU
		bY = G
		bZ = j
		b0 = cH
		goto o
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	if a9 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	ly = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lz = m.G11
	lA = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[62])))
	if ly != lz {
		goto bC
	}
	lB = m.Env.PyDict_SetItem(m, j, gf, W)
	a = m.M
	gg = lB
bD:
	gh = 0
	if gh <= gg {
		goto bE
	}
	f = 33
	g = j
	h = W
	i = gh
	goto b
o:
	cT = bX
	cU = bY
	cV = bZ
	cW = 0
	cX = b0
	goto r
bC:
	lC = m.Env.PyObject_SetItem(m, j, gf, W)
	a = m.M
	gg = lC
	goto bD
bE:
	gi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	aU = 37
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		ag = aU
		ah = j
		goto h
	}
	gk = 0
	gl = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[71])))
	lE = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	lF = m.Env.PyDict_SetItem(m, r, lD, lE)
	a = m.M
	if lF < gk {
		f = aU
		g = j
		h = r
		i = gk
		goto b
	}
	gm = 0
	gn = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[72])))
	lH = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[45])))
	lI = m.Env.PyDict_SetItem(m, r, lG, lH)
	a = m.M
	if lI < gm {
		f = aU
		g = j
		h = r
		i = gm
		goto b
	}
	gp = 0
	gq = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[73])))
	lK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[48])))
	lL = m.Env.PyDict_SetItem(m, r, lJ, lK)
	a = m.M
	if lL < gp {
		f = aU
		g = j
		h = r
		i = gp
		goto b
	}
	cI = 0
	gr = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[58])))
	lN = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[59])))
	lO = m.Env.PyDict_SetItem(m, r, lM, lN)
	a = m.M
	if lO < cI {
		f = aU
		g = j
		h = r
		i = cI
		goto b
	}
	ba = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[74])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[54])))
	lR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	lS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[75])))
	X = Fn6757(m, ba+776912, 8, lP, lQ, lR, lS)
	a = m.M
	if X == 0 {
		f = aU
		g = j
		h = r
		i = cI
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = r
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	if bb == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lV = m.G11
	lW = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[76])))
	if lU != lV {
		goto bF
	}
	lX = m.Env.PyDict_SetItem(m, j, gs, X)
	a = m.M
	gt = lX
bG:
	gu = 0
	if gu <= gt {
		goto bH
	}
	A = 37
	B = X
	C = j
	D = gu
	goto e
bF:
	lY = m.Env.PyObject_SetItem(m, j, gs, X)
	a = m.M
	gt = lY
	goto bG
bH:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	gx = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[23])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[64])))
	l2 = m.G8
	at = Fn6752(m, l2, l1, lZ, j)
	a = m.M
	if at == 0 {
		ag = 30
		ah = j
		goto h
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	gy = 0
	gz = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[20])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[64])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, at)
	a = m.M
	if !(gy <= l6) {
		A = 30
		B = at
		C = j
		D = gy
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto az
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	gC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gC {
		goto aA
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	cJ = 0
	cK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[23])))
	gE = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[54])))
	b = Fn6751(m, cJ, l7, gE, gE, l8, cJ)
	a = m.M
	if b == 0 {
		d = 1
		e = 45
		goto a
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		f = 46
		g = b
		h = 0
		i = cJ
		goto b
	}
	gF = 0
	bV = 46
	gG = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[66])))
	ma = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[43])))
	mb = m.Env.PyDict_SetItem(m, H, l9, ma)
	a = m.M
	if mb < gF {
		A = bV
		B = H
		C = b
		D = gF
		goto e
	}
	gH = 0
	gI = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[67])))
	md = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[68])))
	me = m.Env.PyDict_SetItem(m, H, mc, md)
	a = m.M
	if me < gH {
		A = bV
		B = H
		C = b
		D = gH
		goto e
	}
	gJ = 0
	gK = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[58])))
	mg = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[59])))
	mh = m.Env.PyDict_SetItem(m, H, mf, mg)
	a = m.M
	if mh < gJ {
		A = bV
		B = H
		C = b
		D = gJ
		goto e
	}
	cL = 0
	bc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78])))
	mj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[54])))
	mk = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	ml = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	Y = Fn6757(m, bc+776928, cL, mi, mj, mk, ml)
	a = m.M
	if Y == cL {
		bX = bV
		bY = H
		bZ = b
		b0 = cL
		goto o
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd + 1
	if bd == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G11
	mp = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[62])))
	if mn != mo {
		goto bI
	}
	mq = m.Env.PyDict_SetItem(m, b, gL, Y)
	a = m.M
	gM = mq
bJ:
	gN = 0
	if gN <= gM {
		goto bK
	}
	f = 46
	g = b
	h = Y
	i = gN
	goto b
bI:
	mr = m.Env.PyObject_SetItem(m, b, gL, Y)
	a = m.M
	gM = mr
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ag = 56
		ah = b
		goto h
	}
	gQ = 0
	gR = 56
	gS = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[58])))
	mt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	mu = m.Env.PyDict_SetItem(m, Z, ms, mt)
	a = m.M
	if mu < gQ {
		b1 = gR
		b2 = Z
		b3 = b
		b4 = gQ
		goto s
	}
	cM = 0
	be = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	mw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[54])))
	mx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	my = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	au = Fn6757(m, be+776944, cM, mv, mw, mx, my)
	a = m.M
	if au == cM {
		b1 = gR
		b2 = Z
		b3 = b
		b4 = cM
		goto s
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = Z
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
	if bf == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gT
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = Fn6754(m, mB, c+52, -2147483647)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto aC
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	gW = 56
	if av == 0 {
		f = gW
		g = b
		h = 0
		i = gT
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = m.G11
	mE = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[71])))
	if mC != mD {
		goto bL
	}
	mF = m.Env.PyDict_SetItem(m, b, gX, av)
	a = m.M
	gY = mF
bM:
	gZ = 0
	if gY < gZ {
		f = gW
		g = b
		h = av
		i = gZ
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa != 0 {
		goto bN
	}
	ag = 61
	ah = b
	goto h
bL:
	mG = m.Env.PyObject_SetItem(m, b, gX, av)
	a = m.M
	gY = mG
	goto bM
bN:
	g2 = 0
	g3 = 61
	g4 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[58])))
	mI = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[45])))
	mJ = m.Env.PyDict_SetItem(m, aa, mH, mI)
	a = m.M
	if mJ < g2 {
		A = g3
		B = aa
		C = b
		D = g2
		goto e
	}
	cN = 0
	bg = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	mL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[54])))
	mM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	mN = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	aw = Fn6757(m, bg+776960, cN, mK, mL, mM, mN)
	a = m.M
	if aw == cN {
		A = g3
		B = aa
		C = b
		D = cN
		goto e
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = aa
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	if bh == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g5
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	ax = Fn6754(m, mQ, c+52, -2147483647)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	g8 = 61
	if ax == 0 {
		f = g8
		g = b
		h = 0
		i = g5
		goto b
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mS = m.G11
	mT = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[72])))
	if mR != mS {
		goto bO
	}
	mU = m.Env.PyDict_SetItem(m, b, g9, ax)
	a = m.M
	ha = mU
bP:
	hb = 0
	if ha < hb {
		f = g8
		g = b
		h = ax
		i = hb
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab != 0 {
		goto bQ
	}
	ag = 66
	ah = b
	goto h
bO:
	mV = m.Env.PyObject_SetItem(m, b, g9, ax)
	a = m.M
	ha = mV
	goto bP
bQ:
	he = 0
	hf = 66
	hg = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[58])))
	mX = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[48])))
	mY = m.Env.PyDict_SetItem(m, ab, mW, mX)
	a = m.M
	if !(he <= mY) {
		bx = hf
		by = b
		bz = he
		bA = ab
		bB = 0
		goto q
	}
	hh = 0
	bi = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[85])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[54])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[20])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
	ay = Fn6757(m, bi+776976, hh, mZ, m0, m1, m2)
	a = m.M
	if ay == 0 {
		bx = hf
		by = b
		bz = hh
		bA = ab
		bB = 0
		goto q
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ab
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj + 1
	if bj == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hi
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	az = Fn6754(m, m5, c+52, -2147483647)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	hl = 66
	if az == 0 {
		f = hl
		g = b
		h = 0
		i = hi
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G11
	m8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[73])))
	if m6 != m7 {
		goto bR
	}
	m9 = m.Env.PyDict_SetItem(m, b, hm, az)
	a = m.M
	hn = m9
bS:
	ho = 0
	if hn < ho {
		f = hl
		g = b
		h = az
		i = ho
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hp {
		goto aH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hq
	if hq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	aV = 71
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		ag = aV
		ah = b
		goto h
	}
	hr = 0
	hs = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[71])))
	nc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[46])))
	nd = m.Env.PyDict_SetItem(m, s, nb, nc)
	a = m.M
	if nd < hr {
		f = aV
		g = b
		h = s
		i = hr
		goto b
	}
	ht = 0
	hu = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[72])))
	nf = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[45])))
	ng = m.Env.PyDict_SetItem(m, s, ne, nf)
	a = m.M
	if ng < ht {
		f = aV
		g = b
		h = s
		i = ht
		goto b
	}
	hv = 0
	hw = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[73])))
	ni = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[48])))
	nj = m.Env.PyDict_SetItem(m, s, nh, ni)
	a = m.M
	if nj < hv {
		f = aV
		g = b
		h = s
		i = hv
		goto b
	}
	cO = 0
	hx = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[58])))
	nl = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[59])))
	nm = m.Env.PyDict_SetItem(m, s, nk, nl)
	a = m.M
	if nm < cO {
		f = aV
		g = b
		h = s
		i = cO
		goto b
	}
	bk = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[87])))
	no = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	np = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[20])))
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[88])))
	ac = Fn6757(m, bk+776992, 8, nn, no, np, nq)
	a = m.M
	if ac == 0 {
		f = aV
		g = b
		h = s
		i = cO
		goto b
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = s
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bl + 1
	if bl == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G11
	nu = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[76])))
	if ns != nt {
		goto bT
	}
	nv = m.Env.PyDict_SetItem(m, b, hy, ac)
	a = m.M
	hz = nv
bU:
	hA = 0
	if hA <= hz {
		goto bV
	}
	A = 71
	B = ac
	C = b
	D = hA
	goto e
bR:
	na = m.Env.PyObject_SetItem(m, b, hm, az)
	a = m.M
	hn = na
	goto bS
bT:
	nw = m.Env.PyObject_SetItem(m, b, hy, ac)
	a = m.M
	hz = nw
	goto bU
bV:
	hB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		ag = 104
		ah = b
		goto h
	}
	cP = 0
	hD = 104
	hE = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[58])))
	ny = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[44])))
	nz = m.Env.PyDict_SetItem(m, ad, nx, ny)
	a = m.M
	if nz < cP {
		bX = hD
		bY = ad
		bZ = b
		b0 = cP
		goto o
	}
	bm = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	nB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[54])))
	nC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	nD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[90])))
	ae = Fn6757(m, bm+777008, 8, nA, nB, nC, nD)
	a = m.M
	if ae == 0 {
		bX = hD
		bY = ad
		bZ = b
		b0 = cP
		goto o
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn + 1
	if bn == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G11
	nH = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[91])))
	if nF != nG {
		goto bW
	}
	nI = m.Env.PyDict_SetItem(m, b, hF, ae)
	a = m.M
	hG = nI
bX:
	hH = 0
	if hH <= hG {
		goto bY
	}
	f = 104
	g = b
	h = ae
	i = hH
	goto b
bW:
	nJ = m.Env.PyObject_SetItem(m, b, hF, ae)
	a = m.M
	hG = nJ
	goto bX
bY:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hI {
		goto aJ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hJ
	if hJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aJ:
	bW = 115
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		ag = bW
		ah = b
		goto h
	}
	hK = 0
	hL = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[92])))
	nL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[44])))
	nM = m.Env.PyDict_SetItem(m, K, nK, nL)
	a = m.M
	if nM < hK {
		f = bW
		g = b
		h = K
		i = hK
		goto b
	}
	cQ = 0
	hM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[58])))
	nO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[59])))
	nP = m.Env.PyDict_SetItem(m, K, nN, nO)
	a = m.M
	if nP < cQ {
		f = bW
		g = b
		h = K
		i = cQ
		goto b
	}
	bo = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[93])))
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[54])))
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[94])))
	af = Fn6757(m, bo+777024, 8, nQ, nR, nS, nT)
	a = m.M
	if af == 0 {
		f = bW
		g = b
		h = K
		i = cQ
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = K
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
	if bp == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G11
	nX = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[95])))
	if nV != nW {
		goto bZ
	}
	nY = m.Env.PyDict_SetItem(m, b, hN, af)
	a = m.M
	hO = nY
b0:
	hP = 0
	if hP <= hO {
		goto b1
	}
	A = 115
	B = af
	C = b
	D = hP
	goto e
bZ:
	nZ = m.Env.PyObject_SetItem(m, b, hN, af)
	a = m.M
	hO = nZ
	goto b0
b1:
	hQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hQ {
		goto aK
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hR
	if hR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	hS = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[23])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[77])))
	n2 = m.G8
	aA = Fn6752(m, n2, n1, n0, b)
	a = m.M
	if aA == 0 {
		ag = 45
		ah = b
		goto h
	}
	n3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hT = 0
	hU = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[20])))
	n5 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[77])))
	n6 = m.Env.PyDict_SetItem(m, n4, n5, aA)
	a = m.M
	if !(hT <= n6) {
		A = 45
		B = aA
		C = b
		D = hT
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hV {
		goto aL
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hW
	if hW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aL:
	hX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hX {
		goto aM
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hY
	if hY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aM:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = 1
		e = 125
		goto a
	}
	hZ = 0
	cR = 125
	h0 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[71])))
	n8 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[46])))
	n9 = m.Env.PyDict_SetItem(m, L, n7, n8)
	a = m.M
	if !(hZ <= n9) {
		f = cR
		g = L
		h = 0
		i = hZ
		goto b
	}
	h1 = 0
	h2 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[58])))
	ob = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[96])))
	oc = m.Env.PyDict_SetItem(m, L, oa, ob)
	a = m.M
	if !(h1 <= oc) {
		f = cR
		g = L
		h = 0
		i = h1
		goto b
	}
	h3 = 0
	bq = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[97])))
	oe = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[54])))
	of = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	og = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	al = Fn6757(m, bq+777040, h3, od, oe, of, og)
	a = m.M
	if al == 0 {
		f = cR
		g = L
		h = h3
		i = 0
		goto b
	}
	oh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = L
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = br + 1
	if br == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	h4 = 0
	h5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[20])))
	oj = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[97])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, al)
	a = m.M
	if !(h4 <= ok) {
		aB = 125
		aC = al
		aD = h4
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h6 {
		goto aN
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h7
	if h7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto c
	}
	h8 = 0
	h9 = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[20])))
	om = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[99])))
	on = m.Env.PyDict_SetItem(m, ol, om, aW)
	a = m.M
	if !(h8 <= on) {
		aB = 1
		aC = aW
		aD = h8
		goto j
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ia {
		goto i
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ib
	if ib != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto i
aS:
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto i
	}
	ow = m.G1
	ox = m.G3
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	m.Env.PyErr_SetString(m, oy, ow+8598)
	a = m.M
	goto i
aU:
	iA = 0
	goto aV
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, kD, b, bm, cc, cd, dO, ce, dP, cf, dQ, cg, dR, ch, dS, ci int32
	var kE, kF, dT, kG, dU, kH, dV, cj, dW, kI, dX, kJ, dY, ck, dZ, kK int32
	var d0, kL, d1, cl, d2, kM, d3, kN, d4, cm, d5, kO, d6, kP, d7, cn int32
	var d8, kQ, d9, kR, ea, co, kS, bn, kT, kU, kV, bo, eb, ec, ar, bp int32
	var ed, ee, bq, ef, eg, eh, br, ei, ej, ek, el, bs, em, cp, cq, cr int32
	var cs, ct, en, kW, eo, kX, ep, eq, kY, er, kZ, es, et, k0, eu, k1 int32
	var ev, ew, k2, ex, k3, ey, ez, k4, bt, k5, eA, k6, cu, X, v, bu int32
	var bv, J, bw, k7, c, eB, eC, as, k8, eD, eE, eF, k9, la, lb, bx int32
	var eG, eH, by, eI, eJ, bz, eK, eL, bA, eM, eN, bB, eO, eP, bC, eQ int32
	var eR, eS, eT, Y, lc, eU, ld, eV, le, lf, eW, eX, eY, lg, eZ, lh int32
	var e0, li, lj, e1, cv, lk, ll, e2, lm, e3, ln, lo, cw, e4, K, lp int32
	var e5, lq, e6, lr, ls, e7, e8, e9, fa, fb, lt, lu, fc, lv, cx, lw int32
	var aO, fd, fe, lx, ly, lz, ff, w, lA, lB, cy, cz, fg, fh, fi, fj int32
	var aP, at, fk, fl, fm, Z, fn, fo, fp, fq, lC, fr, lD, fs, lE, lF int32
	var ft, fu, fv, fw, lG, cA, lH, aQ, fx, fy, lI, lJ, lK, fz, x, lL int32
	var fA, lM, fB, lN, lO, y, fC, fD, lP, lQ, cB, cC, fE, fF, fG, fH int32
	var aR, au, fI, fJ, fK, r, fL, fM, fN, fO, aS, lR, lS, lT, lU, fP int32
	var fQ, fR, fS, fT, lV, fU, lW, cD, lX, aT, fV, fW, lY, lZ, l4, fX int32
	var z, l5, fY, l6, fZ, l7, l8, s, f0, f1, f2, l9, cE, ma, aU, f3 int32
	var f4, mb, mc, md, f5, av, me, mf, cF, cG, f6, f7, f8, f9, aw, ga int32
	var gb, aV, mg, mh, gc, bD, gd, ge, gf, gg, gh, gi, cH, gj, gk, gl int32
	var mi, cI, mj, aW, gm, gn, mk, ml, mm, gp, A, mn, mo, cJ, cK, gq int32
	var gr, gs, gt, ax, aX, gu, gv, gw, aa, gx, gy, gz, gA, mp, gB, mq int32
	var gC, mr, ms, gD, gE, gF, gG, mt, cL, mu, aY, gH, gI, mv, mw, mx int32
	var gJ, B, my, gK, mz, gL, mA, mB, C, gM, gN, mC, mD, cM, cN, gO int32
	var gP, gQ, gR, aZ, ay, gS, gT, gU, t, gV, gW, gX, gY, cO, mE, mF int32
	var mG, mH, gZ, g0, g1, g2, g3, mI, mJ, L, mK, g4, mL, g5, mM, mN int32
	var u, g6, g7, mO, mP, a0, mQ, mR, cP, cQ, g8, g9, ha, hb, cR, hc int32
	var hd, a1, mS, mT, bE, he, hf, hg, hh, cS, hi, hj, hk, mU, mV, N int32
	var mW, mX, cT, cU, hl, hm, hn, ho, cV, a2, hp, hq, ab, hr, hs, mY int32
	var ht, mZ, hu, m0, m1, hv, hw, hx, hy, m2, hz, m3, hA, m4, m5, hB int32
	var hC, hD, cW, cX, m6, hE, m7, hF, m8, m9, O, na, hG, nb, hH, nc int32
	var nd, hI, hJ, hK, hL, ne, nf, ng, nh, hM, hN, hO, cY, cZ, ni, nj int32
	var q, hP, nk, nl, hQ, hR, hS, hT, hU, bF, az, aA, aB, hV, nm, hW int32
	var c0, nn, c1, bG, bH, bI, hX, d, bJ, a3, c2, h, i, j, D, no int32
	var np, hY, nq, c3, hZ, c4, h0, h1, c5, c6, h2, h3, nr, ns, nt, h4 int32
	var h5, e, bK, h6, nu, nv, h7, h8, bL, h9, nw, c7, bM, ia, nx, ib int32
	var c8, ic, id, a4, ny, nz, nA, nB, c9, ie, ig, ih, nC, nD, nE, bN int32
	var ii, bO, ij, da, ik, il, im, in, db, a5, a6, a7, io, ip, o, iq int32
	var ir, nF, nG, bP, ac, is, nH, aC, nI, a8, nJ, nK, it, iu, iv, iw int32
	var ix, iy, n, k, l, iz, iA, iB, iC, iD, iE, nL, iF, nM, iG, nN int32
	var nO, bQ, iH, dc, P, nP, nQ, iI, iJ, ad, E, iK, iL, iM, iN, nR int32
	var nS, nT, nU, nV, iO, nW, nX, iP, dd, nY, iQ, iR, ae, nZ, iS, n0 int32
	var n1, iT, n2, n3, n4, n5, iU, af, iV, iW, iX, iY, n6, iZ, n7, i0 int32
	var n8, n9, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, F, G, H, oa, ob, oc, I, od, jj, oe, jk, of int32
	var og, ag, de, df, dg, dh, di, jl, oh, oi, dj, dk, jm, jn, jo, jp int32
	var bR, aD, jq, jr, oj, ah, js, ai, jt, ju, jv, jw, jx, jy, dl, jz int32
	var jA, jB, ok, jC, ol, jD, om, on, jE, jF, jG, jH, jI, jJ, jK, dm int32
	var bS, dn, jL, jM, oo, op, oq, or, os, jN, a9, aj, ak, al, am, an int32
	var ao, ap, jO, jP, do, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, dp, j2, j3, j4, bT, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, ba, dB, dC, dD, dE, j5, j6, bU, bV, bW, aE, dF, dG, dH, dI int32
	var dJ, bb, dK, dL, dM, j7, j8, bX, bY, bZ, b0, b1, b2, b3, b4, bc int32
	var bd, be, bf, bg, bh, bi, bj, j9, ka, Q, R, S, T, U, V, W int32
	var kb, kc, kd, ke, kf, kg, f, g, kh, aF, aG, aH, aI, aJ, ki, aK int32
	var p, aL, aM, aN, kj, kk, kl, km, kn, ko, b5, kp, kq, b6, kr, ks int32
	var b7, kt, ku, b8, kv, kw, b9, kx, ky, ca, kz, kA, cb, kB, kC, bk int32
	var bl int32
	var dN, ot, ou, ov, ow int64
	_, _, _, _, _, _ = kV, k8, lb, nB, nE, os
	aq = 0
	kD = m.G0
	b = kD - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	bm = m.G1
	ot = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ow
	if l3 == aq {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto p
	}
	if cc == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 80351
	k8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto by
	}
	eD = as + 5130
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bA
	}
	eE = 5
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bC
	}
	eF = as + 21920
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	k9 = m.G12
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, as+104287, b)
	a = m.M
f:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bx == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if by == 0 {
		goto r
	}
	eI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eI {
		goto r
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eJ
	if eJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bz == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bA == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bB == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
u:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bC == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	eS = m.G1
	Fn8478(m, eS+75888, 601, eS+2303)
	a = m.M
	bk = b
	bl = 0
g:
	m.G0 = bk + 176
	return bl
w:
	if aN == 0 {
		goto x
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kj {
		goto x
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kk
	if kk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kl {
		goto y
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = km
	if km != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kn {
		goto z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ko
	if ko != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if b5 == 0 {
		goto A
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kp {
		goto A
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kq
	if kq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if b6 == 0 {
		goto B
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kr {
		goto B
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ks
	if ks != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	if b7 == 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kt {
		goto C
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ku
	if ku != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if b8 == 0 {
		goto D
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kv {
		goto D
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kw
	if kw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+160))
	if b9 == 0 {
		goto E
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kx {
		goto E
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ky
	if ky != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if ca == 0 {
		goto F
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kz {
		goto F
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kA
	if kA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if cb == 0 {
		bk = p
		bl = aM
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kB {
		bk = p
		bl = aM
		goto g
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kC
	if kC != 0 {
		bk = p
		bl = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bk = p
	bl = aM
	goto g
c:
	ki = m.G1
	Fn8478(m, ki+75888, aJ, ki+2303)
	a = m.M
	aK = aF
	p = aG
	aL = aH
	aM = 0
	aN = aI
	goto w
a:
	kh = 0
	aF = f
	aG = b
	aH = kh
	aI = kh
	aJ = g
	goto c
af:
	lc = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[104])))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ld)+76))
	if eV == 0 {
		goto bE
	}
	le = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, Y)
	a = m.M
	eW = le
bF:
	if 0 <= eW {
		goto bG
	}
	az = Y
	aA = 0
	aB = 613
e:
	hV = 0
	de = hV
	df = hV
	dg = az
	dh = aA
	di = aB
ag:
	jl = 0
	aj = de
	ak = df
	al = dg
	am = dh
	an = jl
	ao = jl
	ap = di
d:
	dy = aj
	dz = 0
	dA = ak
	ba = al
	dB = am
	dC = an
	dD = ao
	dE = ap
ah:
	j5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j5 {
		goto ai
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j6
	if j6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ai:
	bX = dy
	bY = dz
	bZ = dA
	b0 = dB
	b1 = dC
	b2 = dD
	b3 = dE
	b4 = 0
aj:
	if b2 == 0 {
		Q = bX
		R = bY
		S = bZ
		T = b0
		U = b1
		V = b3
		W = b4
		goto h
	}
	bc = bX
	bd = bY
	be = bZ
	bf = b0
	bg = b1
	bh = b2
	bi = b3
	bj = b4
ak:
	j9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < j9 {
		Q = bc
		R = bd
		S = be
		T = bf
		U = bg
		V = bi
		W = bj
		goto h
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ka
	if ka != 0 {
		Q = bc
		R = bd
		S = be
		T = bf
		U = bg
		V = bi
		W = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	Q = bc
	R = bd
	S = be
	T = bf
	U = bg
	V = bi
	W = bj
h:
	if U == 0 {
		goto G
	}
	kb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kb {
		goto G
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kc
	if kc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		goto H
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if W == 0 {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	kf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kf {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kg
	if kg != 0 {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = Q
	aG = b
	aH = S
	aI = T
	aJ = V
	goto c
bH:
	eT = m.Env.PySequence_List(m, bu)
	a = m.M
	if eT != 0 {
		Y = eT
		goto af
	}
	f = 0
	g = 613
	goto a
I:
	k7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu != k7 {
		goto bH
	}
	eB = 0
	eC = m.Env.PyList_New(m, eB)
	a = m.M
	if eC != 0 {
		Y = eC
		goto af
	}
	f = eB
	g = 613
	goto a
Z:
	ar = 0
	switch l2 + -1 {
	case 0:
		cp = ar
		cq = aq
		cr = ar
		cs = ar
		goto al
	case 1:
		ej = aq
		ek = ar
		el = ar
		goto am
	case 2:
		eg = aq
		eh = ar
		goto an
	case 3:
		ee = aq
		goto ao
	case 4:
		goto bI
	default:
		goto bx
	}
p:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eb {
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ec
	if ec != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto f
aa:
	ci = 0
	kE = m.G1
	kF = Fn8676(m, l3, l1+l2<<2, b+112, ci, b+144, l2, cc, kE+80351, ci)
	a = m.M
	if kF < ci {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		cj = dT
		goto bJ
	}
	kG = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < dU {
		goto bK
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = dU + 1
bK:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	cj = dV
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW != 0 {
		ck = dW
		goto bL
	}
	kI = m.G9
	dX = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < dX {
		goto bM
	}
	kJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dX + 1
bM:
	dY = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	ck = dY
bL:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dZ != 0 {
		cl = dZ
		goto bN
	}
	kK = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < d0 {
		goto bO
	}
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(kL))) = d0 + 1
bO:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	cl = d1
bN:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d2 != 0 {
		cm = d2
		goto bP
	}
	kM = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < d3 {
		goto bQ
	}
	kN = m.G5
	*(*int32)(unsafe.Add(a, uint32(kN))) = d3 + 1
bQ:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	cm = d4
bP:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 != 0 {
		cn = d5
		goto bR
	}
	kO = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < d6 {
		goto bS
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = d6 + 1
bS:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	cn = d7
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d8 != 0 {
		co = d8
		goto bT
	}
	kQ = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < d9 {
		goto bU
	}
	kR = m.G5
	*(*int32)(unsafe.Add(a, uint32(kR))) = d9 + 1
bU:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	co = ea
bT:
	if l2 != 0 {
		X = cl
		v = cm
		bu = cj
		bv = ck
		J = cn
		bw = co
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if kS != 0 {
		X = cl
		v = cm
		bu = cj
		bv = ck
		J = cn
		bw = co
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn + 104833
	kT = m.G12
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, bn+104287, b+80)
	a = m.M
	goto p
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ch
	goto aa
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dR + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	goto ab
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dQ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dQ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	goto ac
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dP {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dP + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto ad
bw:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	goto ae
al:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < en {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = en + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	if cr != 0 {
		eq = cr
		goto b1
	}
	kW = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < eo {
		goto b2
	}
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(kX))) = eo + 1
b2:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ep
	eq = ep
b1:
	if cs != 0 {
		et = cs
		goto b3
	}
	kY = m.G9
	er = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < er {
		goto b4
	}
	kZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(kZ))) = er + 1
b4:
	es = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = es
	et = es
b3:
	if cp != 0 {
		ew = cp
		goto b5
	}
	k0 = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < eu {
		goto b6
	}
	k1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k1))) = eu + 1
b6:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ev
	ew = ev
b5:
	if cq != 0 {
		ez = cq
		goto b7
	}
	k2 = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < ex {
		goto b8
	}
	k3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k3))) = ex + 1
b8:
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = ey
b7:
	k4 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(k4)))
	if bt < 1073741824 {
		goto b9
	}
	k5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k5
ap:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cu
	X = ew
	v = ez
	bu = eq
	bv = et
	J = cu
	bw = cu
	goto I
am:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < em {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = em + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	cp = ek
	cq = ej
	cr = bs
	cs = el
	goto al
an:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ei {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ei + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	ej = eg
	ek = eh
	el = br
	goto am
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ef {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ef + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	eg = ee
	eh = bq
	goto an
bI:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ed {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ed + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	ee = bp
	goto ao
b9:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eA
	if bt == 1073741823 {
		goto ap
	}
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k6))) = bt + 2
	goto ap
by:
	eD = as + 5883
	goto bz
bA:
	eE = 1
	goto bB
bC:
	eF = as + 104833
	goto bD
bE:
	lf = m.Env.PyObject_SetAttr(m, c, eU, Y)
	a = m.M
	eW = lf
	goto bF
J:
	f = 0
	g = 618
	goto a
aq:
	f = 0
	g = 620
	goto a
K:
	j7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j7 {
		goto ar
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j8
	if j8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ar:
	bX = dF
	bY = dM
	bZ = dH
	b0 = dI
	b1 = dJ
	b2 = dK
	b3 = dL
	b4 = dG
	goto aj
i:
	aE = 0
	dF = aE
	dG = bU
	dH = aE
	dI = aE
	dJ = aE
	bb = bV
	dK = aE
	dL = bW
	dM = aE
	goto K
as:
	dx = 0
	if dt == dx {
		Q = dq
		R = dr
		S = ds
		T = du
		U = dv
		V = dw
		W = dx
		goto h
	}
	dy = dq
	dz = dr
	dA = ds
	ba = dt
	dB = du
	dC = dv
	dD = dx
	dE = dw
	goto ah
at:
	bT = 0
	dq = bT
	dr = j2
	ds = bT
	dt = j3
	du = bT
	dv = bT
	dw = j4
	goto as
L:
	f = dp
	g = 621
	goto a
au:
	j1 = 0
	bc = jV
	bd = j1
	be = jW
	bf = jX
	bg = jY
	bh = jZ
	bi = j0
	bj = j1
	goto ak
av:
	jV = jQ
	jW = jR
	jX = jS
	jY = 0
	jZ = jT
	j0 = jU
	goto au
aw:
	do = 0
	jQ = do
	jR = do
	jS = do
	jT = jO
	jU = jP
	goto av
ax:
	bU = 0
	bV = s
	bW = 624
	goto i
ay:
	f = cH
	g = 626
	goto a
M:
	jL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jL {
		goto az
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jM
	if jM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	oo = Fn8710(m)
	a = m.M
	if oo != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	op = m.G1
	oq = m.G22
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, op+45284, b+64)
	a = m.M
ce:
	jN = 638
	a9 = 0
	if ac == a9 {
		bc = h
		bd = a9
		be = i
		bf = j
		bg = bS
		bh = d
		bi = jN
		bj = a9
		goto ak
	}
	dF = h
	dG = a9
	dH = i
	dI = j
	dJ = bS
	bb = ac
	dK = d
	dL = jN
	dM = a9
	goto K
j:
	aj = l
	ak = k
	al = ae
	am = n
	an = E
	ao = d
	ap = dc
	goto d
k:
	jI = m.G5
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < jJ {
		aK = F
		p = b
		aL = G
		aM = jI
		aN = H
		goto w
	}
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(jK))) = jJ + 1
	aK = F
	p = b
	aL = G
	aM = jK
	aN = H
	goto w
cf:
	oh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oi = m.G21
	if oh == oi {
		goto cg
	}
	bR = 0
	aD = I
	jq = b + 116
	jr = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	oj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[105])))
	if ah == 0 {
		jz = bR
		jA = aD
		jB = ag
		goto ci
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < js {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = js + 1
cj:
	ai = m.Env.PyObject_Vectorcall(m, aD, jq, jr, ah)
	a = m.M
	Fn8439(m, bR)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jt {
		goto aA
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ju
	if ju != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	jv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jv {
		goto aB
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jw
	if jw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	jx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jx {
		goto aC
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jy
	if jy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	if ai != 0 {
		goto ck
	}
	dl = 0
	jz = dl
	jA = dl
	jB = dl
ci:
	dq = F
	dr = jz
	ds = G
	dt = jA
	du = H
	dv = jB
	dw = 641
	goto as
l:
	oa = m.G5
	if bw == oa {
		goto k
	}
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[106])))
	I = Fn8475(m, oc)
	a = m.M
	if I != 0 {
		goto cl
	}
	aF = F
	aG = b
	aH = G
	aI = H
	aJ = 641
	goto c
m:
	c2 = 0
	h = c2
	i = c2
	j = c2
	D = bJ
N:
	if a3 != 0 {
		goto cm
	}
	no = *(*int32)(unsafe.Add(a, uint32(d)+4))
	np = m.G32
	hY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if no != np {
		goto cn
	}
	if hY <= D {
		goto n
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(nq+D<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if hZ < 1073741824 {
		h1 = hZ
		c5 = c3
		goto aD
	}
	c6 = c3
aE:
	e = c6
	bK = D + 1
co:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nu = m.G31
	if h6 == nu {
		goto cp
	}
	nv = m.G32
	if h6 != nv {
		goto cq
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h7 != 3 {
		a4 = h7
		goto aF
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h9 {
		c7 = h8
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = h9 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c7 = nw
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ia {
		ib = c7
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia + 1
	nx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ib = nx
cs:
	c8 = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(c8)))
	if ic <= 1073741823 {
		il = ic
		im = bL
		in = bM
		db = c8
		goto aG
	}
	a5 = bL
	a6 = bM
	a7 = c8
aH:
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < io {
		n = a5
		k = a6
		l = a7
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ip
	if ip == 0 {
		iv = e
		iw = a5
		ix = a6
		iy = a7
		goto aI
	}
	n = a5
	k = a6
	l = a7
o:
	if j == 0 {
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iz {
		goto O
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iA
	if iA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	iB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iB {
		goto P
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iC
	if iC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if h == 0 {
		goto Q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iD {
		goto Q
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iE
	if iE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	nL = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[107])))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if iG == 0 {
		goto ct
	}
	nN = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, c, iF)
	a = m.M
	bQ = nN
cu:
	if bQ != 0 {
		goto cv
	}
	iH = 0
	i5 = iH
	i6 = 639
	i7 = iH
cw:
	i8 = i5
	i9 = 0
	ja = i6
	jb = i7
cx:
	jc = l
	jd = i8
	je = i9
	jf = ja
	jg = jb
cy:
	bX = jc
	bY = jd
	bZ = k
	b0 = n
	b1 = je
	b2 = d
	b3 = jf
	b4 = jg
	goto aj
aJ:
	if 1073741823 < c1 {
		d = bG
		bJ = bH
		a3 = bI
		goto m
	}
	hX = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		d = bG
		bJ = bH
		a3 = bI
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = bG
	bJ = bH
	a3 = bI
	goto m
cz:
	nm = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nm)+112))
	if hW != 0 {
		goto cA
	}
	c0 = 0
	aj = c0
	ak = c0
	al = q
	am = hU
	an = c0
	ao = bF
	ap = hT
	goto d
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	lg = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[108])))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lh)+76))
	if e0 == 0 {
		goto cB
	}
	li = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, bv)
	a = m.M
	e1 = li
cC:
	cv = 0
	if cv <= e1 {
		goto cD
	}
	f = cv
	g = 614
	goto a
cB:
	lj = m.Env.PyObject_SetAttr(m, c, eZ, bv)
	a = m.M
	e1 = lj
	goto cC
cD:
	lk = m.G5
	if X != lk {
		goto cE
	}
	ll = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[109])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if e3 == 0 {
		goto cF
	}
	ln = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	cw = ln
cG:
	if cw != 0 {
		K = cw
		goto R
	}
	f = cv
	g = 615
	goto a
R:
	lp = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[110])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if e6 == 0 {
		goto cH
	}
	lr = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, c, e5, K)
	a = m.M
	e7 = lr
cI:
	e8 = 0
	if e8 <= e7 {
		goto cJ
	}
	e9 = 0
	de = e9
	df = e9
	dg = K
	dh = e8
	di = 615
	goto ag
cE:
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		K = X
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e4 + 1
	K = X
	goto R
cF:
	lo = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	cw = lo
	goto cG
cH:
	ls = m.Env.PyObject_SetAttr(m, c, e5, K)
	a = m.M
	e7 = ls
	goto cI
cJ:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	lt = m.G5
	lu = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[111])))
	if v != lt {
		goto cK
	}
	lv = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[112])))
	lw = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, fc, cx, lw)
	a = m.M
	if aO == 0 {
		goto cL
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fd {
		w = aO
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fd + 1
	w = aO
aM:
	lA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lB = m.G21
	if lA == lB {
		goto cM
	}
	aP = w
	at = 0
	fk = b + 116
	fl = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fm = 0
	Z = Fn8476(m, aP, fk, fl, fm)
	a = m.M
	if at == fm {
		goto S
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fn {
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fo
	if fo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	fp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if Z == 0 {
		goto J
	}
	lC = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[113])))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lD)+76))
	if fs == 0 {
		goto cO
	}
	lE = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, c, fr, Z)
	a = m.M
	ft = lE
cP:
	fu = 0
	if fu <= ft {
		goto cQ
	}
	az = Z
	aA = fu
	aB = 618
	goto e
b:
	m6 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[114])))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hF == 0 {
		goto cR
	}
	m8 = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	O = m8
cS:
	if O != 0 {
		goto cT
	}
	f = 0
	g = 636
	goto a
T:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto b
cK:
	lG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[115])))
	lH = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, fc, cA, lH)
	a = m.M
	if aQ == 0 {
		goto cU
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		x = aQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx + 1
	x = aQ
aO:
	lL = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[116])))
	lM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fB == 0 {
		goto cV
	}
	lN = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, x, fA)
	a = m.M
	y = lN
cW:
	if y != 0 {
		goto cX
	}
	bU = 0
	bV = x
	bW = 620
	goto i
cL:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cY
	}
	lx = m.G16
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fe, ly)
	a = m.M
	if lz == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	ff = Fn8485(m, cx)
	a = m.M
	if ff == 0 {
		goto J
	}
	w = ff
	goto aM
cM:
	cy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cZ:
	fh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fh {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fh + 1
c0:
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fi {
		goto aP
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fj
	if fj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	aP = cy
	at = cz
	fk = b + 112
	fl = 2
	goto cN
cO:
	lF = m.Env.PyObject_SetAttr(m, c, fr, Z)
	a = m.M
	ft = lF
	goto cP
cQ:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw == 0 {
		cX = Z
		goto T
	}
	goto b
cU:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto c1
	}
	lI = m.G16
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fy, lJ)
	a = m.M
	if lK == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fz = Fn8485(m, cA)
	a = m.M
	if fz == 0 {
		goto aq
	}
	x = fz
	goto aO
cV:
	lO = m.Env.PyObject_GetAttr(m, x, fA)
	a = m.M
	y = lO
	goto cW
cX:
	fC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	lP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lQ = m.G21
	if lP == lQ {
		goto c2
	}
	aR = y
	au = 0
	fI = b + 116
	fJ = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	fK = 0
	r = Fn8476(m, aR, fI, fJ, fK)
	a = m.M
	if au == fK {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fL {
		goto U
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fM
	if fM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fN {
		goto aR
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fO
	if fO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aR:
	aS = 0
	if r != 0 {
		goto c4
	}
	f = aS
	g = 620
	goto a
c2:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fE {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fE + 1
c5:
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fF {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fF + 1
c6:
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fG {
		goto aS
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fH
	if fH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aR = cB
	au = cC
	fI = b + 112
	fJ = 2
	goto c3
c4:
	lR = m.G9
	if r == lR {
		goto aT
	}
	lS = m.G10
	if r == lS {
		goto aT
	}
	lT = m.G5
	if r != lT {
		goto c7
	}
aT:
	lU = m.G9
	fR = base.B2i32(r == lU)
c8:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	lV = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[111])))
	if fR == 0 {
		goto c9
	}
	lW = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[117])))
	lX = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, fU, cD, lX)
	a = m.M
	if aT == 0 {
		goto da
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fV {
		z = aT
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV + 1
	z = aT
aV:
	l5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[118])))
	l6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if fZ == 0 {
		goto db
	}
	l7 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, z, fY)
	a = m.M
	s = l7
dc:
	if s != 0 {
		goto dd
	}
	jO = z
	jP = 621
	goto aw
c7:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto c8
	}
	j2 = fP
	j3 = r
	j4 = 620
	goto at
c9:
	mt = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[115])))
	mu = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, fU, cL, mu)
	a = m.M
	if aY == 0 {
		goto de
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gH {
		B = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gH + 1
	B = aY
aW:
	my = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[119])))
	mz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gL == 0 {
		goto df
	}
	mA = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, B, gK)
	a = m.M
	C = mA
dg:
	if C != 0 {
		goto dh
	}
	bU = 0
	bV = B
	bW = 627
	goto i
da:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto di
	}
	lY = m.G16
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, fW, lZ)
	a = m.M
	if l4 == 0 {
		dp = aS
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	fX = Fn8485(m, cD)
	a = m.M
	if fX == 0 {
		dp = aS
		goto L
	}
	z = fX
	goto aV
db:
	l8 = m.Env.PyObject_GetAttr(m, z, fY)
	a = m.M
	s = l8
	goto dc
dd:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f0 {
		goto aX
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	f2 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[111])))
	cE = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[120])))
	ma = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cE, ma)
	a = m.M
	if aU == 0 {
		goto dj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f3 {
		av = aU
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = f3 + 1
	av = aU
aY:
	me = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mf = m.G21
	if me == mf {
		goto dk
	}
	aw = 0
	ga = b + 116
	gb = -2147483646
	aV = s
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	gc = 0
	bD = Fn8476(m, aV, ga, gb, gc)
	a = m.M
	if aw == gc {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ge
	if ge != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	gf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gf {
		goto aZ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gg
	if gg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	gh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gh {
		goto a0
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gi
	if gi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a0:
	cH = 0
	if bD == cH {
		dp = cH
		goto L
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gj {
		goto a1
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gk
	if gk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a1:
	gl = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[111])))
	cI = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[122])))
	mj = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cI, mj)
	a = m.M
	if aW == 0 {
		goto dm
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gm {
		A = aW
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gm + 1
	A = aW
a2:
	mn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mo = m.G21
	if mn == mo {
		goto dn
	}
	ax = 0
	aX = A
	gu = b + 116
	gv = -2147483647
do:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	gw = 0
	aa = Fn8476(m, aX, gu, gv, gw)
	a = m.M
	if ax == gw {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gx {
		goto W
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gy
	if gy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
W:
	gz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gz {
		goto a3
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gA
	if gA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a3:
	if aa != 0 {
		goto dp
	}
	f = 0
	g = 626
	goto a
dj:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dq
	}
	mb = m.G16
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, f4, mc)
	a = m.M
	if md == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f5 = Fn8485(m, cE)
	a = m.M
	if f5 == 0 {
		goto ax
	}
	av = f5
	goto aY
dk:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f6 + 1
dr:
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f7 + 1
ds:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto a4
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	aw = cG
	ga = b + 112
	gb = 3
	aV = cF
	goto dl
dm:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto dt
	}
	mk = m.G16
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gn, ml)
	a = m.M
	if mm == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	gp = Fn8485(m, cI)
	a = m.M
	if gp == 0 {
		goto ay
	}
	A = gp
	goto a2
dn:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gq + 1
du:
	gr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gr {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gr + 1
dv:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a5
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a5:
	ax = cK
	aX = cJ
	gu = b + 112
	gv = 2
	goto do
dp:
	mp = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[113])))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(mq)+76))
	if gC == 0 {
		goto dw
	}
	mr = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, c, gB, aa)
	a = m.M
	gD = mr
dx:
	gE = 0
	if gE <= gD {
		goto dy
	}
	az = aa
	aA = gE
	aB = 626
	goto e
dw:
	ms = m.Env.PyObject_SetAttr(m, c, gB, aa)
	a = m.M
	gD = ms
	goto dx
dy:
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gF {
		goto b
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gG
	if gG != 0 {
		goto b
	}
	cX = aa
	goto T
X:
	f = cW
	g = 627
	goto a
de:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto dz
	}
	mv = m.G16
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gI, mw)
	a = m.M
	if mx == 0 {
		cW = aS
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gJ = Fn8485(m, cL)
	a = m.M
	if gJ == 0 {
		cW = aS
		goto X
	}
	B = gJ
	goto aW
df:
	mB = m.Env.PyObject_GetAttr(m, B, gK)
	a = m.M
	C = mB
	goto dg
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto a6
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gN
	if gN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a6:
	mC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mD = m.G21
	if mC == mD {
		goto dA
	}
	aZ = C
	ay = 0
	gS = b + 116
	gT = -2147483647
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	gU = 0
	t = Fn8476(m, aZ, gS, gT, gU)
	a = m.M
	if ay == gU {
		goto Y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gV {
		goto Y
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gW
	if gW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gX {
		goto a7
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gY
	if gY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a7:
	cO = 0
	if t == cO {
		cW = cO
		goto X
	}
	mE = m.G9
	if t == mE {
		goto a8
	}
	mF = m.G10
	if t == mF {
		goto a8
	}
	mG = m.G5
	if t != mG {
		goto dC
	}
a8:
	mH = m.G9
	g1 = base.B2i32(t == mH)
dD:
	g2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g2 {
		goto a9
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g3
	if g3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a9:
	if g1 == 0 {
		goto dE
	}
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[117])))
	L = Fn8475(m, mJ)
	a = m.M
	if L == 0 {
		hD = cO
		goto ba
	}
	mK = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[118])))
	mL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if g5 == 0 {
		goto dF
	}
	mM = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, L, g4)
	a = m.M
	u = mM
dG:
	if u != 0 {
		goto dH
	}
	jO = L
	jP = 628
	goto aw
dA:
	cM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gO {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gO + 1
dI:
	gP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gP {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gP + 1
dJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bb:
	aZ = cM
	ay = cN
	gS = b + 112
	gT = 2
	goto dB
dC:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto dD
	}
	j2 = gZ
	j3 = t
	j4 = 627
	goto at
ba:
	f = hD
	g = 628
	goto a
dE:
	m2 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[113])))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(m3)+76))
	if hA == 0 {
		goto dK
	}
	m4 = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, c, hz, v)
	a = m.M
	hB = m4
dL:
	hC = 0
	if hC <= hB {
		goto b
	}
	f = hC
	g = 634
	goto a
dF:
	mN = m.Env.PyObject_GetAttr(m, L, g4)
	a = m.M
	u = mN
	goto dG
dH:
	g6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[120])))
	a0 = Fn8475(m, mP)
	a = m.M
	if a0 == 0 {
		bU = 0
		bV = u
		bW = 630
		goto i
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mR = m.G21
	if mQ == mR {
		goto dM
	}
	cR = 0
	hc = b + 116
	hd = -2147483646
	a1 = u
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	bE = Fn8476(m, a1, hc, hd, 0)
	a = m.M
	Fn8439(m, cR)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bd:
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	cS = 0
	if bE == cS {
		hD = cS
		goto ba
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bf:
	hk = 632
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[124])))
	N = Fn8475(m, mV)
	a = m.M
	if N == 0 {
		f = cS
		g = hk
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mX = m.G21
	if mW == mX {
		goto dO
	}
	cV = 0
	a2 = N
	hp = b + 116
	hq = -2147483647
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cV
	ab = Fn8476(m, a2, hp, hq, 0)
	a = m.M
	Fn8439(m, cV)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hr {
		goto bg
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hs
	if hs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	if ab != 0 {
		goto dQ
	}
	f = 0
	g = hk
	goto a
dM:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < g8 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = g8 + 1
dR:
	g9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < g9 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = g9 + 1
dS:
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	cR = cQ
	hc = b + 112
	hd = 3
	a1 = cP
	goto dN
dO:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hl {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hl + 1
dT:
	hm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hm {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hm + 1
dU:
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bi:
	cV = cU
	a2 = cT
	hp = b + 112
	hq = 2
	goto dP
dQ:
	mY = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[113])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(mZ)+76))
	if hu == 0 {
		goto dV
	}
	m0 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, c, ht, ab)
	a = m.M
	hv = m0
dW:
	hw = 0
	if hw <= hv {
		goto dX
	}
	az = ab
	aA = hw
	aB = 632
	goto e
dV:
	m1 = m.Env.PyObject_SetAttr(m, c, ht, ab)
	a = m.M
	hv = m1
	goto dW
dX:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto b
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy == 0 {
		cX = ab
		goto T
	}
	goto b
dK:
	m5 = m.Env.PyObject_SetAttr(m, c, hz, v)
	a = m.M
	hB = m5
	goto dL
cR:
	m9 = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	O = m9
	goto cS
cT:
	na = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[107])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if hH == 0 {
		goto dY
	}
	nc = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, c, hG, O)
	a = m.M
	hI = nc
dZ:
	hJ = 0
	if hJ <= hI {
		goto d0
	}
	az = O
	aA = hJ
	aB = 636
	goto e
dY:
	nd = m.Env.PyObject_SetAttr(m, c, hG, O)
	a = m.M
	hI = nd
	goto dZ
d0:
	hK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hK {
		goto bj
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hL
	if hL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bj:
	ne = m.G9
	if J == ne {
		goto bk
	}
	nf = m.G10
	if J == nf {
		goto bk
	}
	ng = m.G5
	if J != ng {
		goto d1
	}
bk:
	nh = m.G9
	hO = base.B2i32(J == nh)
d2:
	if hO != 0 {
		goto d3
	}
	cY = 0
	F = cY
	G = cY
	H = cY
	goto l
d1:
	hM = 0
	hN = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if hM <= hN {
		hO = hN
		goto d2
	}
	f = hM
	g = 637
	goto a
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[125])))
	q = Fn8476(m, nj, b+116, -2147483647, cZ)
	a = m.M
	if q == 0 {
		f = cZ
		g = 638
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nk = m.G32
	if hP == nk {
		goto d4
	}
	nl = m.G31
	if hP != nl {
		goto d5
	}
d4:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if hQ <= 1073741823 {
		goto d6
	}
	d = q
	bJ = 0
	a3 = 0
	goto m
d5:
	hT = 638
	hU = 0
	bF = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bF != 0 {
		goto cz
	}
	az = q
	aA = hU
	aB = hT
	goto e
d6:
	hR = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hR
	hS = 0
	c1 = hR
	bG = q
	bH = hS
	bI = hS
	goto aJ
cA:
	nn = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = nn
	bG = bF
	bH = -1
	bI = hW
	goto aJ
n:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h4 {
		F = h
		G = i
		H = j
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h5
	if h5 != 0 {
		F = h
		G = i
		H = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = h
	G = i
	H = j
	goto l
cm:
	h2 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if h2 != 0 {
		e = h2
		bK = D
		goto co
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto n
	}
	nr = m.G23
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = Fn8514(m, h3, ns)
	a = m.M
	if nt != 0 {
		goto d7
	}
	jQ = h
	jR = i
	jS = j
	jT = d
	jU = 638
	goto av
aD:
	*(*int32)(unsafe.Add(a, uint32(c5))) = h1 + 1
	c6 = c5
	goto aE
cn:
	if hY <= D {
		goto n
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < h0 {
		c6 = c4
		goto aE
	}
	h1 = h0
	c5 = c4
	goto aD
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aI:
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	n = iw
	k = ix
	l = iy
	goto o
d8:
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iq {
		goto bl
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ir
	if ir != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(nG)+112))
	ac = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ac != 0 {
		goto d9
	}
	is = 0
	dm = nF + 21920
	bS = is
	dn = is
	goto M
bm:
	aj = h
	ak = i
	al = e
	am = j
	an = 0
	ao = d
	ap = 638
	goto d
cq:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto d8
	}
	goto bm
aG:
	*(*int32)(unsafe.Add(a, uint32(db))) = il + 1
	a5 = im
	a6 = in
	a7 = db
	goto aH
ea:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ii {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ii + 1
eb:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ij + 1
ec:
	da = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ik = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= ik {
		a5 = bN
		a6 = bO
		a7 = da
		goto aH
	}
	il = ik
	im = bN
	in = bO
	db = da
	goto aG
aF:
	if a4 < 4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	ny = m.G1
	nz = m.G22
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+104371, b+32)
	a = m.M
	goto bm
cp:
	id = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if id == 3 {
		goto ea
	}
	a4 = id
	goto aF
ed:
	c9 = 0
	ie = 638
	if a4 < c9 {
		aj = h
		ak = i
		al = e
		am = j
		an = c9
		ao = d
		ap = ie
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	ig = m.G1
	if a4 == 1 {
		goto ee
	}
	ih = 21920
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig + ih
	nC = m.G22
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, ig+45284, b+48)
	a = m.M
	aj = h
	ak = i
	al = e
	am = j
	an = c9
	ao = d
	ap = ie
	goto d
ee:
	ih = 104833
	goto ef
d9:
	nH = m.G1
	aC = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aC == 0 {
		dm = nH + 104833
		bS = 0
		dn = 1
		goto M
	}
	nI = m.G1
	a8 = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a8 == 0 {
		dm = nI + 21920
		bS = aC
		dn = 2
		goto M
	}
	nJ = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	nK = Fn8709(m, nJ, 3)
	a = m.M
	if !(0 <= nK) {
		dF = h
		dG = o
		dH = i
		dI = j
		dJ = aC
		bb = ac
		dK = d
		dL = 638
		dM = a8
		goto K
	}
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		n = ac
		k = aC
		l = a8
		goto o
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu != 0 {
		n = ac
		k = aC
		l = a8
		goto o
	}
	iv = o
	iw = ac
	ix = aC
	iy = a8
	goto aI
ct:
	nO = m.Env.PyObject_GetAttr(m, c, iF)
	a = m.M
	bQ = nO
	goto cu
eg:
	jh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jh {
		h = l
		i = k
		j = n
		D = bK
		goto N
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ji
	if ji != 0 {
		h = l
		i = k
		j = n
		D = bK
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = l
	i = k
	j = n
	D = bK
	goto N
cv:
	dc = 639
	P = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if P == 0 {
		aj = l
		ak = k
		al = bQ
		am = n
		an = 0
		ao = d
		ap = dc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bQ
	nP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nQ = m.G31
	if nP != nQ {
		goto eh
	}
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		ad = k
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iI + 1
	ad = k
bn:
	E = m.Env.PyNumber_Add(m, P, ad)
	a = m.M
	if E != 0 {
		goto ei
	}
	dy = l
	dz = P
	dA = k
	ba = ad
	dB = n
	dC = 0
	dD = d
	dE = dc
	goto ah
bo:
	i5 = i3
	i6 = 639
	i7 = i4
	goto cw
eh:
	iJ = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if iJ != 0 {
		ad = iJ
		goto bn
	}
	i3 = P
	i4 = 0
	goto bo
ei:
	iK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iK {
		goto bp
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iL
	if iL != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bp:
	iM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iM {
		goto bq
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iN
	if iN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bq:
	nR = m.G5
	if l == nR {
		nS = m.G1
		nT = m.G12
		nU = *(*int32)(unsafe.Add(a, uint32(nT)))
		m.Env.PyErr_SetString(m, nU, nS+56954)
		a = m.M
		nV = m.G5
		iO = 0
		jc = nV
		jd = iO
		je = E
		jf = 639
		jg = iO
		goto cy
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nX = m.G11
	if nW != nX {
		goto ej
	}
	iP = m.Env.PyDict_Copy(m, l)
	a = m.M
	if iP != 0 {
		ae = iP
		goto br
	}
	iR = 0
ek:
	i8 = 0
	i9 = E
	ja = 639
	jb = iR
	goto cx
br:
	nZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nZ)+64))
	if iS == 0 {
		goto el
	}
	n0 = m.G1
	n1 = m.Env.Py_EnterRecursiveCall(m, n0+11065)
	a = m.M
	if n1 != 0 {
		goto j
	}
	iT = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, n, E, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iT != 0 {
		af = iT
		goto bs
	}
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		goto j
	}
	n3 = m.G1
	n4 = m.G19
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	m.Env.PyErr_SetString(m, n5, n3+43629)
	a = m.M
	goto j
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	nY = m.G11
	iQ = Fn8476(m, nY, b+116, -2147483647, dd)
	a = m.M
	if iQ != 0 {
		ae = iQ
		goto br
	}
	iR = dd
	goto ek
bs:
	iV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iV {
		goto bt
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	iX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iX {
		goto bu
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iY
	if iY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	n6 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[107])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if i0 == 0 {
		goto em
	}
	n8 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, c, iZ, af)
	a = m.M
	i1 = n8
en:
	i2 = 0
	if i2 <= i1 {
		goto eg
	}
	i3 = af
	i4 = i2
	goto bo
el:
	iU = m.Env.PyObject_Call(m, n, E, ae)
	a = m.M
	if iU == 0 {
		goto j
	}
	af = iU
	goto bs
em:
	n9 = m.Env.PyObject_SetAttr(m, c, iZ, af)
	a = m.M
	i1 = n9
	goto en
cl:
	od = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[107])))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if jk == 0 {
		goto eo
	}
	of = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, c, jj)
	a = m.M
	ag = of
ep:
	if ag != 0 {
		goto cf
	}
	de = F
	df = G
	dg = I
	dh = H
	di = 641
	goto ag
eo:
	og = m.Env.PyObject_GetAttr(m, c, jj)
	a = m.M
	ag = og
	goto ep
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jm {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jm + 1
eq:
	jn = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jn {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jn + 1
er:
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jo {
		goto bv
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jp
	if jp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bv:
	bR = dk
	aD = dj
	jq = b + 112
	jr = 2
	goto ch
ck:
	ok = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[107])))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if jD == 0 {
		goto es
	}
	om = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, c, jC, ai)
	a = m.M
	jE = om
et:
	jF = 0
	if jF <= jE {
		goto eu
	}
	jV = F
	jW = G
	jX = H
	jY = jF
	jZ = ai
	j0 = 641
	goto au
es:
	on = m.Env.PyObject_SetAttr(m, c, jC, ai)
	a = m.M
	jE = on
	goto et
eu:
	jG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jG {
		goto k
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jH
	if jH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto k
}
func Fn9904(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, c, hT, cm, hU, hV, hW, cn, co, bj, bA, cp, cq, cr, cs, ct int32
	var cu, bB, hX, hY, hZ, h0, bC, bD, cv, h1, cw, bE, h2, cx, h3, cy int32
	var cz, cA, cB, cC, cD, cE, bF, l, aP, cF, cG, bG, h4, h5, ay, bk int32
	var am, h6, h7, cH, cI, h8, cJ, cK, bH, aQ, h9, ia, bI, bl, bJ, bK int32
	var bm, bn, bL, bM, bo, bN, ib, ic, cL, cM, bp, id, bq, cN, cO, ie int32
	var cP, cQ, bO, br, cR, ig, cS, cT, bP, bQ, cU, cV, cW, cX, cY, bR int32
	var cZ, ih, ii, ij, c0, D, ik, c1, az, il, c2, im, c3, in, c4, io int32
	var c5, ip, c6, iq, ir, c7, aR, c8, c9, da, db, is, it, dc, iu, iv int32
	var bS, iw, dd, ix, iy, iz, bT, iA, iB, iC, iD, bU, iE, iF, de, iG int32
	var iH, iI, iJ, iK, iL, iM, i, iN, iO, aA, df, dg, iP, iQ, iR, dh int32
	var di, aB, iS, iT, iU, iV, iW, iX, aC, dj, dk, iY, iZ, i0, dl, dm int32
	var bV, i1, i2, i3, i4, bW, i5, i6, i7, b, i8, dn, i9, ja, jb, aS int32
	var jc, bX, aD, jd, je, jf, aT, jg, jh, aU, do, dp, dq, dr, ji, ds int32
	var jj, jk, dt, an, du, jl, dv, jm, dw, dx, jn, jo, jp, dy, jq, jr int32
	var dz, dA, dB, dC, js, jt, dD, dE, dF, ju, jv, dG, dH, jw, jx, dI int32
	var dJ, dK, jy, jz, dL, aV, aE, jA, jB, E, jC, dM, jD, dN, jE, jF int32
	var ao, dO, dP, jG, jH, aW, F, dQ, dR, dS, dT, bY, jI, bZ, jJ, dU int32
	var jK, jL, jM, jN, G, dV, dW, jO, jP, jQ, dX, jR, jS, dY, bs, dZ int32
	var d0, jT, jU, d1, jV, jW, d2, H, d3, d4, d5, jX, jY, jZ, j0, j1 int32
	var b0, j2, j3, aF, d6, d7, j4, j5, ap, d8, d9, ea, j6, j7, j8, eb int32
	var j9, ka, ec, ed, ee, ef, bt, kb, kc, I, kd, eg, ke, eh, kf, kg int32
	var j, ei, ej, aq, k, kh, ki, ek, kj, kk, el, aG, em, kl, km, kn int32
	var en, eo, ko, kp, ep, kq, kr, eq, aH, er, ks, kt, ku, es, et, kv int32
	var kw, eu, kx, ky, ev, aI, ew, kz, kA, kB, ex, ey, kC, kD, ez, kE int32
	var kF, eA, aJ, eB, kG, kH, kI, eC, eD, kJ, kK, ar, eE, eF, eG, eH int32
	var kL, kM, J, kN, eI, kO, eJ, kP, kQ, aK, eK, eL, as, eM, eN, eO int32
	var eP, eQ, eR, eS, kR, kS, kT, eT, kU, kV, eU, eV, bu, eW, eX, kW int32
	var kX, kY, eY, b1, kZ, k0, k1, eZ, k2, k3, k4, k5, k6, k7, e0, b2 int32
	var k8, k9, la, e1, lb, lc, ld, le, lf, lg, e2, b3, lh, li, lj, e3 int32
	var lk, ll, lm, aL, aX, ln, lo, K, lp, e4, lq, e5, lr, ls, L, e6 int32
	var e7, e8, lt, lu, e9, lv, lw, fa, fb, N, lx, b4, ly, fc, lz, lA int32
	var lB, lC, aM, b5, fd, fe, at, ff, fg, fh, fi, lD, lE, lF, fj, lG int32
	var lH, fk, fl, fm, fn, lI, lJ, lK, fo, b6, lL, lM, lN, fp, lO, lP int32
	var lQ, bv, b7, lR, lS, O, lT, fq, lU, fr, lV, lW, aN, fs, ft, fu int32
	var lX, lY, au, fv, fw, lZ, l1, l2, fx, l3, l4, fy, fz, fA, fB, aY int32
	var o, fC, l5, l6, l7, l8, b8, fD, l9, ma, mb, aZ, mc, md, me, mf int32
	var s, mg, mh, b9, fE, a0, mi, mj, mk, fF, ml, mm, fG, fH, fI, fJ int32
	var fK, a1, mn, mo, mp, mq, P, mr, ms, mt, mu, fL, mv, mw, fM, fN int32
	var fO, fP, fQ, a2, mx, my, mz, mA, Q, mB, mC, mD, mE, fR, mF, mG int32
	var fS, fT, fU, fV, fW, a3, mH, mI, mJ, mK, R, mL, mM, mN, mO, fX int32
	var mP, mQ, fY, fZ, f0, f1, f2, a4, mR, mS, mT, mU, S, mV, mW, mX int32
	var mY, f3, mZ, m0, f4, f5, f6, f7, f8, a5, m1, m2, m3, m4, T, m5 int32
	var m6, m7, m8, f9, m9, na, ga, gb, gc, gd, ge, a6, nb, nc, nd, ne int32
	var U, nf, ng, nh, ni, gf, nj, nk, gg, gh, gi, gj, gk, a7, nl, nm int32
	var nn, no, V, np, nq, nr, ns, gl, nt, nu, gm, gn, gp, gq, gr, a8 int32
	var nv, nw, nx, ny, W, nz, nA, nB, nC, gs, nD, nE, gt, gu, gv, gw int32
	var gx, gy, nF, nG, av, nH, gz, gA, nI, nJ, nK, gB, gC, gD, gE, a9 int32
	var nL, nM, nN, nO, X, nP, nQ, ca, gF, gG, gH, nR, nS, nT, gI, gJ int32
	var ba, nU, nV, nW, nX, Y, nY, nZ, cb, gK, gL, gM, n0, n1, n2, gN int32
	var gO, bb, n3, n4, n5, n6, aw, n7, gP, gQ, n8, n9, oa, gR, gS, bc int32
	var ob, oc, od, oe, ax, of, gT, gU, og, oh, oi, gV, gW, bd, oj, ok int32
	var ol, om, Z, on, oo, cc, gX, gY, gZ, op, oq, or, g0, g1, os, ot int32
	var aO, g2, ou, ov, g3, g4, g5, cd, ow, ox, be, oy, oz, bf, g6, g7 int32
	var oA, oB, bw, g8, g9, ha, hb, aa, hc, hd, he, oC, oD, oE, hf, hg int32
	var oF, oG, oH, hh, hi, ab, ac, ad, ae, af, hj, p, q, r, ce, cf int32
	var bx, t, u, v, by, n, f, g, h, hk, cg, ch, hl, bg, bh, bi int32
	var ag, ah, ai, aj, ak, hm, hn, ho, hp, hq, hr, hs, w, al, x, y int32
	var z, A, B, C, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, oI, oJ, oK, ci, cj, hI, hJ, hK, hL, hM, d, e, oL int32
	var hN, oM, oN, ck, hO, bz, oO, hP, hQ, oP, oQ, oR, oS, oT, oU, hR int32
	var cl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, j1, k4, ld, lm, lQ, mg, mr, mB, mL, mV, m5, nf, np, nz, nH
	_, _, _, _, _ = nP, nY, n7, of, on
	hS = m.G0
	c = hS - 336
	m.G0 = c
	hT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[126])))
	if cm == 0 {
		goto aJ
	}
	if cm != l0 {
		goto aK
	}
	cl = 0
u:
	m.G0 = c + 336
	return cl
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cn + 1
aL:
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[126]))) = l0
	bj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[127]))) = bj
	bA = 0
	if bj != 0 {
		goto aM
	}
	d = bA
	e = 1
a:
	oL = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[126])))
	if hN == 0 {
		goto aN
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[127])))
	if d^1|base.B2i32(oN == 0) != 0 {
		bz = hN
		goto aO
	}
	ck = m.G1
	Fn9920(m, ck+35308, e, ck+1941)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[126])))
	if hO == 0 {
		goto g
	}
	bz = hO
aO:
	oO = m.G1
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[126]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hP {
		goto g
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hQ
	if hQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
g:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[126])))
	if oU != 0 {
		goto aP
	}
	hR = -1
aQ:
	cl = hR
	goto u
aK:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+101398)
	a = m.M
	cl = -1
	goto u
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cp + 1
aR:
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[128]))) = cr
	if cr == 0 {
		d = bA
		e = 1
		goto a
	}
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[129]))) = ct
	if ct == 0 {
		d = bA
		e = 1
		goto a
	}
	cu = 0
	bB = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bB+84169, hY)
	a = m.M
	if !(cu <= hZ) {
		d = cu
		e = 1
		goto a
	}
	h0 = m.G7
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bC&-65536 == 51314688 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = int32(uint32(bC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+116))) = int32(uint32(bC)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 64424509443
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bD + 35313
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bD + 46433
	cv = c + 128
	h1 = m.Env.PyOS_snprintf(m, cv, int32(200), bD+68343, c+96)
	a = m.M
	cw = 1
	bE = 0
	h2 = m.Env.PyErr_WarnEx(m, bE, cv, cw)
	a = m.M
	if h2 < bE {
		d = bE
		e = cw
		goto a
	}
aS:
	cx = 0
	h3 = m.G1
	cy = m.Env.PyTuple_New(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[130]))) = cy
	if cy == 0 {
		d = cx
		e = 1
		goto a
	}
	cz = 0
	cA = m.G1
	cB = m.Env.PyBytes_FromStringAndSize(m, cA+104833, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[131]))) = cB
	if cB == 0 {
		d = cz
		e = 1
		goto a
	}
	cC = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+104833, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[132]))) = cE
	if cE == 0 {
		d = cC
		e = 1
		goto a
	}
	bF = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bF, int32(6338))
	a = m.M
	if l == bF {
		d = bF
		e = 1
		goto a
	}
	aP = l + 16
	cF = 0
	cG = cF
	bG = cF
aT:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+524832+bG))))
	ay = cG
	bk = h5 | 65280
	am = bG + 1
aU:
	if bk&1 == 0 {
		goto aV
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+524832+am))))
	*(*uint8)(unsafe.Add(a, uint32(aP+ay))) = uint8(h7)
	cH = 1
	bm = ay + cH
	bn = am + cH
aW:
	if 6338 <= uint32(bm) {
		goto aX
	}
	if bk&512 == 0 {
		cG = bm
		bG = bn
		goto aT
	}
	ay = bm
	bk = int32(uint32(bk) >> 1)
	am = bn
	goto aU
aX:
	if bn != 4183 {
		goto aY
	}
	bL = 0
	bM = bL
	bo = bL
	bN = bL
aZ:
	ib = m.G1
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib+524144+bo))))
	cL = ic & 4095
	cM = 0
	bp = m.Env.PyUnicode_DecodeUTF8(m, aP+bM, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bp
	if bp == cM {
		bq = bp
		goto v
	}
	if uint32(bN) < 28 {
		bq = bp
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, c+128)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bq = id
v:
	if bq != 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	hM = 1
a1:
	d = 0
	e = hM
	goto a
aV:
	cI = am + 2
	h8 = m.G1
	cJ = h8 + 524832 + am
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bH = cK & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto a2
	}
	bI = cI
	bl = aQ
	bJ = bH
x:
	bK = bl + 3
	if bK == 0 {
		goto a3
	}
	base.MemoryCopy(m, aP+ay, aP+(ay-(bJ+bl))+-3, bK)
a3:
	bm = bK + ay
	bn = bI
	goto aW
a2:
	if !(base.I32_extend8_s(aQ) < 0) {
		bI = cI
		bl = aQ & 31
		bJ = aQ<<2&384 + bH
		goto x
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+524832+am+2))))
	bI = am + 3
	bl = ia
	bJ = aQ<<7&16256 + bH
	goto x
y:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = hK
	e = hL
	goto a
aY:
	oI = m.G1
	oJ = m.G6
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.Env.PyErr_SetString(m, oK, oI+67512)
	a = m.M
	ci = 1
	cj = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hI {
		d = cj
		e = ci
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		d = cj
		e = ci
		goto a
	}
	hK = cj
	hL = ci
	goto y
a4:
	bO = cP
	br = -60
a5:
	cR = m.G1
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(cR+524768+br+60))))
	cS = ig & 1023
	cT = m.Env.PyBytes_FromStringAndSize(m, aP+bO, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+959428+br+876))) = cT
	if cT != 0 {
		goto a6
	}
	bP = 1
	bQ = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		d = bQ
		e = bP
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV == 0 {
		hK = bQ
		hL = bP
		goto y
	}
	d = bQ
	e = bP
	goto a
a0:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+959428+bo+192))) = bq
	cP = bM + cL
	cQ = bN + 1
	if cQ != 156 {
		bM = cP
		bo = bo + 4
		bN = cQ
		goto aZ
	}
	goto a4
a7:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bR = 192
a8:
	cZ = 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih+959428+bR)))
	ij = m.Env.PyObject_Hash(m, ii)
	a = m.M
	if ij == -1 {
		hM = cZ
		goto a1
	}
	c0 = bR + 4
	if c0 != 876 {
		bR = c0
		goto a8
	}
	D = 0
	ik = m.G1
	c1 = m.Env.PyLong_FromLong(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[133]))) = c1
	if c1 == D {
		d = D
		e = cZ
		goto a
	}
	az = 1
	il = m.G1
	c2 = m.Env.PyLong_FromLong(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[134]))) = c2
	if c2 == 0 {
		d = D
		e = az
		goto a
	}
	im = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[135]))) = c3
	if c3 == 0 {
		d = D
		e = az
		goto a
	}
	in = m.G1
	c4 = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[136]))) = c4
	if c4 == 0 {
		d = D
		e = az
		goto a
	}
	io = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[137]))) = c5
	if c5 == 0 {
		d = D
		e = az
		goto a
	}
	ip = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[138]))) = c6
	if c6 == 0 {
		d = D
		e = az
		goto a
	}
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq != 0 {
		goto c
	}
	ir = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ir
	c7 = 1
	aR = m.Env.PyTuple_Pack(m, c7, c+80)
	a = m.M
	if aR == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn9905(m, 0, c8+832032, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[139]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[139])))
	dc = it
ba:
	if dc != 0 {
		goto A
	}
a9:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto A
	}
	d = c7
	e = 1
	goto a
a6:
	cW = br + 4
	if cW != 0 {
		bO = bO + cS
		br = cW
		goto a5
	}
	goto a7
c:
	hH = 1
	d = hH
	e = hH
	goto a
A:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv != 0 {
		goto c
	}
	bS = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[139])))
	dd = Fn9905(m, iw, bS+832120, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[140]))) = dd
	if dd != 0 {
		goto bc
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto c
	}
bc:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[141])))
	if iz == 0 {
		goto bd
	}
	bT = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[126])))
	iB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[142])))
	iC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[143])))
	iD = m.Env.PyObject_SetAttr(m, iA, iB, iC)
	a = m.M
	if iD < 0 {
		goto c
	}
bd:
	bU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bU == 0 {
		goto c
	}
	iE = m.G1
	iF = m.Env.PyDict_GetItemString(m, bU, iE+35313)
	a = m.M
	if iF != 0 {
		goto be
	}
	de = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[126])))
	iH = m.Env.PyDict_SetItemString(m, bU, de+35313, iG)
	a = m.M
	if iH < 0 {
		goto c
	}
be:
	iI = Fn9906(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn9907(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn9908(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn9909(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn9910(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	i = 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[144])))
	aA = Fn9911(m, iO)
	a = m.M
	if aA == 0 {
		d = i
		e = 8
		goto a
	}
	df = 0
	dg = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[127])))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[144])))
	iR = m.Env.PyDict_SetItem(m, iP, iQ, aA)
	a = m.M
	if df <= iR {
		goto bf
	}
	f = 8
	g = aA
	h = df
b:
	hk = 0
	ag = f
	ah = g
	ai = h
	aj = hk
	ak = hk
h:
	hm = ag
	hn = ah
	ho = 0
	hp = ai
	hq = aj
	hr = ak
bg:
	hs = 0
	w = hm
	al = hn
	x = ho
	y = hp
	z = hq
	A = hs
	B = hr
	C = hs
j:
	ht = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ht {
		goto B
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hu
	if hu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if y == 0 {
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hv {
		goto l
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hw
	if hw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hx {
		goto m
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hy
	if hy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hz {
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hA
	if hA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hB {
		goto o
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hC
	if hC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hD {
		goto p
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hE
	if hE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if C == 0 {
		d = i
		e = w
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		d = i
		e = w
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		d = i
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = i
	e = w
	goto a
k:
	ag = bg
	ah = b
	ai = bh
	aj = 0
	ak = bi
	goto h
q:
	hl = 0
	ag = cg
	ah = b
	ai = hl
	aj = hl
	ak = ch
	goto h
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	aB = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = iX
	aC = Fn9912(m, c+128)
	a = m.M
	if aC == 0 {
		d = i
		e = 10
		goto a
	}
	dj = 0
	dk = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[127])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[151])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, aC)
	a = m.M
	if !(dj <= i0) {
		f = 10
		g = aC
		h = dj
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	bV = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[127])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[152])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[153])))
	i4 = m.Env.PyDict_SetItem(m, i1, i2, i3)
	a = m.M
	if !(0 <= i4) {
		d = i
		e = 15
		goto a
	}
	bW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[145])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[154])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[155])))
	b = Fn9913(m, i5, i6, i7)
	a = m.M
	if b == 0 {
		d = i
		e = 17
		goto a
	}
	i8 = m.G11
	dn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < dn {
		goto bh
	}
	i9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(i9))) = dn + 1
bh:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[156])))
	aS = 66
	jc = m.G11
	bX = 0
	aD = Fn9914(m, jb)
	a = m.M
	if aD == bX {
		bg = aS
		bh = bX
		bi = jc
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[152])))
	jf = m.G11
	aT = Fn9915(m, je)
	a = m.M
	if aT != 0 {
		goto bi
	}
	ab = aS
	ac = bX
	ad = 0
	ae = aD
	af = jf
i:
	hj = 0
	w = ab
	al = b
	x = hj
	y = ac
	z = ad
	A = ae
	B = af
	C = hj
	goto j
d:
	f = n
	g = b
	h = 0
	goto b
f:
	by = 0
	w = t
	al = b
	x = by
	y = u
	z = by
	A = by
	B = by
	C = v
	goto j
r:
	bx = 0
	w = 78
	al = b
	x = bx
	y = ce
	z = bx
	A = bx
	B = cf
	C = bx
	goto j
e:
	ag = p
	ah = b
	ai = q
	aj = r
	ak = 0
	goto h
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aD
	aU = Fn9916(m, jh, c+132, -2147483646)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto E
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	ji = m.G11
	if aU == 0 {
		cg = aS
		ch = ji
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aU
	ds = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	dt = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dt
	an = m.Env.PyObject_VectorcallMethod(m, jk, c+128, int32(-2147483645), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		goto G
	}
	jl = m.G11
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = dv
	if dv != 0 {
		goto G
	}
	jm = m.G11
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
G:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
H:
	if an == 0 {
		n = aS
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jo = m.G11
	jp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[159])))
	if jn != jo {
		goto bj
	}
	jq = m.Env.PyDict_SetItem(m, b, dy, an)
	a = m.M
	dz = jq
bk:
	dA = 0
	if dz < dA {
		bg = aS
		bh = an
		bi = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	js = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jt = m.G11
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[160])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[161])))
	if js != jt {
		goto bl
	}
	ju = m.Env.PyDict_SetItem(m, b, dF, dE)
	a = m.M
	dG = ju
bm:
	dH = 0
	if dH <= dG {
		goto bn
	}
	f = 74
	g = b
	h = dH
	goto b
bj:
	jr = m.Env.PyObject_SetItem(m, b, dy, an)
	a = m.M
	dz = jr
	goto bk
bl:
	jv = m.Env.PyObject_SetItem(m, b, dF, dE)
	a = m.M
	dG = jv
	goto bm
bn:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jx = m.G11
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[162])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[163])))
	if jw != jx {
		goto bo
	}
	jy = m.Env.PyDict_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jy
bp:
	aV = 0
	if aV <= dL {
		goto bq
	}
	f = 75
	g = b
	h = aV
	goto b
bo:
	jz = m.Env.PyObject_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jz
	goto bp
bq:
	aE = 76
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[144])))
	E = Fn9915(m, jB)
	a = m.M
	if E == 0 {
		f = aE
		g = b
		h = aV
		goto b
	}
	jC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[164])))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dN == 0 {
		goto br
	}
	jE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, E, dM)
	a = m.M
	ao = jE
bs:
	if ao == 0 {
		bg = aE
		bh = aV
		bi = E
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[152])))
	aW = Fn9915(m, jH)
	a = m.M
	if aW == 0 {
		t = aE
		u = aV
		v = ao
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aW
	F = Fn9916(m, ao, c+132, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
K:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	bY = 0
	if F == bY {
		cg = aE
		ch = bY
		goto q
	}
	jI = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[165])))
	jJ = m.G5
	if bZ == jJ {
		goto bt
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(dU)+84))
	jL = m.G27
	if dU == jL {
		goto M
	}
	if jK&268435456 == 0 {
		goto M
	}
bt:
	jM = m.Env.PyNumber_Remainder(m, bZ, F)
	a = m.M
	G = jM
bu:
	if G == 0 {
		bg = aE
		bh = F
		bi = bY
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jP = m.G11
	jQ = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[166])))
	if jO != jP {
		goto bv
	}
	jR = m.Env.PyDict_SetItem(m, b, dX, G)
	a = m.M
	dY = jR
bw:
	bs = 0
	if dY < bs {
		t = aE
		u = bs
		v = G
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[166])))
	d1 = m.Env.PyObject_GetItem(m, b, jU)
	a = m.M
	if d1 != 0 {
		H = d1
		goto P
	}
	jV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[166])))
	d2 = Fn9915(m, jW)
	a = m.M
	if d2 != 0 {
		H = d2
		goto P
	}
	f = 77
	g = b
	h = 0
	goto b
br:
	jF = m.Env.PyObject_GetAttr(m, E, dM)
	a = m.M
	ao = jF
	goto bs
M:
	jN = m.Env.PyUnicode_Format(m, bZ, F)
	a = m.M
	G = jN
	goto bu
bv:
	jS = m.Env.PyObject_SetItem(m, b, dX, G)
	a = m.M
	dY = jS
	goto bw
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d4 == 0 {
		goto bx
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 != 0 {
		goto by
	}
bx:
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = jX
	jY = m.G1
	jZ = m.G12
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, jY+61493, c)
	a = m.M
	t = 77
	u = bs
	v = H
	goto f
by:
	b0 = 77
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[167])))
	aF = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, j3)
	a = m.M
	if aF == 0 {
		t = b0
		u = bs
		v = H
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[168])))
	ap = m.Env.PyNumber_Add(m, j5, aF)
	a = m.M
	if ap == 0 {
		d8 = 0
		ag = b0
		ah = b
		ai = aF
		aj = d8
		ak = d8
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
R:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G11
	j8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[169])))
	if j6 != j7 {
		goto bz
	}
	j9 = m.Env.PyDict_SetItem(m, b, eb, ap)
	a = m.M
	ec = j9
bA:
	ed = 0
	if ec < ed {
		t = b0
		u = ed
		v = ap
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	bt = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[144])))
	I = Fn9915(m, kc)
	a = m.M
	if I != 0 {
		goto bB
	}
	ce = bt
	cf = 0
	goto r
bz:
	ka = m.Env.PyObject_SetItem(m, b, eb, ap)
	a = m.M
	ec = ka
	goto bA
bB:
	kd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[170])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eh == 0 {
		goto bC
	}
	kf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, I, eg)
	a = m.M
	j = kf
bD:
	if j == 0 {
		ce = bt
		cf = I
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	aq = 93
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = aq
		q = bt
		r = j
		goto e
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[161])))
	ek = m.Env.PyObject_GetItem(m, b, ki)
	a = m.M
	if ek != 0 {
		aG = ek
		goto bE
	}
	kj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[161])))
	el = Fn9915(m, kk)
	a = m.M
	if el == 0 {
		ag = aq
		ah = b
		ai = bt
		aj = j
		ak = k
		goto h
	}
	aG = el
bE:
	em = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[171])))
	kn = m.Env.PyDict_SetItem(m, k, km, aG)
	a = m.M
	if kn < em {
		ab = aq
		ac = em
		ad = j
		ae = aG
		af = k
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[163])))
	ep = m.Env.PyObject_GetItem(m, b, kp)
	a = m.M
	if ep != 0 {
		aH = ep
		goto bF
	}
	kq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[163])))
	eq = Fn9915(m, kr)
	a = m.M
	if eq == 0 {
		goto V
	}
	aH = eq
bF:
	er = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[172])))
	ku = m.Env.PyDict_SetItem(m, k, kt, aH)
	a = m.M
	if ku < er {
		ab = aq
		ac = er
		ad = j
		ae = aH
		af = k
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[166])))
	eu = m.Env.PyObject_GetItem(m, b, kw)
	a = m.M
	if eu != 0 {
		aI = eu
		goto bG
	}
	kx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[166])))
	ev = Fn9915(m, ky)
	a = m.M
	if ev == 0 {
		goto X
	}
	aI = ev
bG:
	ew = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[173])))
	kB = m.Env.PyDict_SetItem(m, k, kA, aI)
	a = m.M
	if kB < ew {
		ab = aq
		ac = ew
		ad = j
		ae = aI
		af = k
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Y:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[169])))
	ez = m.Env.PyObject_GetItem(m, b, kD)
	a = m.M
	if ez != 0 {
		aJ = ez
		goto bH
	}
	kE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[169])))
	eA = Fn9915(m, kF)
	a = m.M
	if eA == 0 {
		goto X
	}
	aJ = eA
bH:
	eB = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[174])))
	kI = m.Env.PyDict_SetItem(m, k, kH, aJ)
	a = m.M
	if kI < eB {
		ab = aq
		ac = eB
		ad = j
		ae = aJ
		af = k
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto Z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[175])))
	ar = m.Env.PyUnicode_Format(m, kK, k)
	a = m.M
	if ar == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aa
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	eG = 95
	eH = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[144])))
	J = Fn9915(m, kM)
	a = m.M
	if J != 0 {
		goto bI
	}
	ab = eG
	ac = eH
	ad = j
	ae = ar
	af = 0
	goto i
bC:
	kg = m.Env.PyObject_GetAttr(m, I, eg)
	a = m.M
	j = kg
	goto bD
V:
	ag = aq
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
X:
	ag = 94
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
bI:
	kN = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[176])))
	kO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if eJ == 0 {
		goto bJ
	}
	kP = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, J, eI)
	a = m.M
	aK = kP
bK:
	if aK == 0 {
		ab = eG
		ac = eH
		ad = j
		ae = ar
		af = J
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eK {
		goto ab
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eL
	if eL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ar
	as = Fn9916(m, j, c+132, -2147483646)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ac
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		goto ad
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if as != 0 {
		goto bL
	}
	eS = 0
	ce = eS
	cf = eS
	goto r
bJ:
	kQ = m.Env.PyObject_GetAttr(m, J, eI)
	a = m.M
	aK = kQ
	goto bK
bL:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kS = m.G11
	kT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[177])))
	if kR != kS {
		goto bM
	}
	kU = m.Env.PyDict_SetItem(m, b, eT, as)
	a = m.M
	eU = kU
bN:
	eV = 0
	if eV <= eU {
		goto bO
	}
	bu = 0
	w = 78
	al = b
	x = bu
	y = eV
	z = bu
	A = bu
	B = bu
	C = as
	goto j
bM:
	kV = m.Env.PyObject_SetItem(m, b, eT, as)
	a = m.M
	eU = kV
	goto bN
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto af
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[161])))
	kY = m.Env.PyObject_DelItem(m, b, kX)
	a = m.M
	if -1 < kY {
		goto bP
	}
	eY = 96
	b1 = 0
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_ExceptionMatches(m, k0)
	a = m.M
	if k1 == b1 {
		f = eY
		g = b
		h = b1
		goto b
	}
	eZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ + 10164
	k2 = m.G13
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eZ+67462, c+16)
	a = m.M
	f = eY
	g = b
	h = b1
	goto b
bP:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[163])))
	k7 = m.Env.PyObject_DelItem(m, b, k6)
	a = m.M
	if -1 < k7 {
		goto bQ
	}
	e0 = 96
	b2 = 0
	k8 = m.G34
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_ExceptionMatches(m, k9)
	a = m.M
	if la == b2 {
		f = e0
		g = b
		h = b2
		goto b
	}
	e1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1 + 31233
	lb = m.G13
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, e1+67462, c+32)
	a = m.M
	f = e0
	g = b
	h = b2
	goto b
bQ:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[169])))
	lg = m.Env.PyObject_DelItem(m, b, lf)
	a = m.M
	if -1 < lg {
		goto bR
	}
	e2 = 96
	b3 = 0
	lh = m.G34
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_ExceptionMatches(m, li)
	a = m.M
	if lj == b3 {
		f = e2
		g = b
		h = b3
		goto b
	}
	e3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3 + 63479
	lk = m.G13
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, e3+67462, c+48)
	a = m.M
	f = e2
	g = b
	h = b3
	goto b
bR:
	aL = 102
	aX = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[144])))
	K = Fn9915(m, lo)
	a = m.M
	if K == aX {
		f = aL
		g = b
		h = aX
		goto b
	}
	lp = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[170])))
	lq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if e5 == 0 {
		goto bS
	}
	lr = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, K, e4)
	a = m.M
	L = lr
bT:
	if L != 0 {
		goto bU
	}
	e6 = 0
	hm = aL
	hn = b
	ho = K
	hp = aX
	hq = e6
	hr = e6
	goto bg
bS:
	ls = m.Env.PyObject_GetAttr(m, K, e4)
	a = m.M
	L = ls
	goto bT
bU:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto ag
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[166])))
	e9 = m.Env.PyObject_GetItem(m, b, lu)
	a = m.M
	if e9 != 0 {
		N = e9
		goto ah
	}
	lv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[166])))
	fa = Fn9915(m, lw)
	a = m.M
	if fa != 0 {
		N = fa
		goto ah
	}
	fb = 0
	ab = aL
	ac = aX
	ad = fb
	ae = L
	af = fb
	goto i
ah:
	lx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[178])))
	ly = m.G5
	if b4 == ly {
		goto bV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	lA = m.G27
	if fc == lA {
		goto ai
	}
	if lz&268435456 == 0 {
		goto ai
	}
bV:
	lB = m.Env.PyNumber_Remainder(m, b4, N)
	a = m.M
	aM = lB
bW:
	if aM != 0 {
		goto bX
	}
	b5 = 0
	w = aL
	al = b
	x = N
	y = aX
	z = b5
	A = L
	B = b5
	C = b5
	goto j
ai:
	lC = m.Env.PyUnicode_Format(m, b4, N)
	a = m.M
	aM = lC
	goto bW
bX:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aM
	at = Fn9916(m, L, c+132, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if at == 0 {
		n = aL
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G11
	lF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[179])))
	if lD != lE {
		goto bY
	}
	lG = m.Env.PyDict_SetItem(m, b, fj, at)
	a = m.M
	fk = lG
bZ:
	fl = 0
	if fk < fl {
		t = aL
		u = fl
		v = at
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[166])))
	lK = m.Env.PyObject_DelItem(m, b, lJ)
	a = m.M
	if -1 < lK {
		goto b0
	}
	fo = 103
	b6 = 0
	lL = m.G34
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_ExceptionMatches(m, lM)
	a = m.M
	if lN == b6 {
		f = fo
		g = b
		h = b6
		goto b
	}
	fp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fp + 63614
	lO = m.G13
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, fp+67462, c+64)
	a = m.M
	f = fo
	g = b
	h = b6
	goto b
bY:
	lH = m.Env.PyObject_SetItem(m, b, fj, at)
	a = m.M
	fk = lH
	goto bZ
b0:
	bv = 107
	b7 = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[144])))
	O = Fn9915(m, lS)
	a = m.M
	if O == b7 {
		cg = bv
		ch = b7
		goto q
	}
	lT = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[170])))
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fr == 0 {
		goto b1
	}
	lV = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, O, fq)
	a = m.M
	aN = lV
b2:
	if aN == 0 {
		bg = bv
		bh = O
		bi = b7
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fu
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lY
	au = Fn9916(m, aN, c+132, -2147483647)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	if au == 0 {
		f = bv
		g = b
		h = fu
		goto b
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G11
	l2 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[181])))
	if lZ != l1 {
		goto b3
	}
	l3 = m.Env.PyDict_SetItem(m, b, fx, au)
	a = m.M
	fy = l3
b4:
	fz = 0
	if fy < fz {
		t = bv
		u = fz
		v = au
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	aY = 112
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		n = aY
		goto d
	}
	fC = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[182])))
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, o, l6, l7)
	a = m.M
	if l8 < fC {
		t = aY
		u = fC
		v = o
		goto f
	}
	b8 = 0
	fD = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[183])))
	ma = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[184])))
	mb = m.Env.PyDict_SetItem(m, o, l9, ma)
	a = m.M
	if mb < b8 {
		t = aY
		u = b8
		v = o
		goto f
	}
	aZ = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	md = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	me = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[127])))
	mf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[186])))
	s = Fn9917(m, aZ+831808, mc, md, me, mf)
	a = m.M
	if s == 0 {
		t = aY
		u = b8
		v = o
		goto f
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	mh = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = b9
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fE + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	if a0 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mj = m.G11
	mk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[188])))
	if mi != mj {
		goto b6
	}
	ml = m.Env.PyDict_SetItem(m, b, fF, s)
	a = m.M
	fG = ml
b7:
	fH = 0
	if fG < fH {
		p = aY
		q = fH
		r = s
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aq
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	fK = 143
	a1 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[189])))
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[154])))
	mp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	mq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[190])))
	P = Fn9917(m, a1+831824, mn, mo, mp, mq)
	a = m.M
	if P == 0 {
		n = fK
		goto d
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G11
	mu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[191])))
	if ms != mt {
		goto b8
	}
	mv = m.Env.PyDict_SetItem(m, b, fL, P)
	a = m.M
	fM = mv
b9:
	fN = 0
	if fM < fN {
		p = fK
		q = fN
		r = P
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto ar
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	fQ = 157
	a2 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[192])))
	my = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[154])))
	mz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[127])))
	mA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[193])))
	Q = Fn9917(m, a2+831840, mx, my, mz, mA)
	a = m.M
	if Q == 0 {
		n = fQ
		goto d
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = m.G11
	mE = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[194])))
	if mC != mD {
		goto ca
	}
	mF = m.Env.PyDict_SetItem(m, b, fR, Q)
	a = m.M
	fS = mF
cb:
	fT = 0
	if fS < fT {
		p = fQ
		q = fT
		r = Q
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	fW = 179
	a3 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[195])))
	mI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[154])))
	mJ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
	mK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[196])))
	R = Fn9917(m, a3+831856, mH, mI, mJ, mK)
	a = m.M
	if R == 0 {
		n = fW
		goto d
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mN = m.G11
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[197])))
	if mM != mN {
		goto cc
	}
	mP = m.Env.PyDict_SetItem(m, b, fX, R)
	a = m.M
	fY = mP
cd:
	fZ = 0
	if fY < fZ {
		p = fW
		q = fZ
		r = R
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	f2 = 197
	a4 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[198])))
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[154])))
	mT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[127])))
	mU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[199])))
	S = Fn9917(m, a4+831872, mR, mS, mT, mU)
	a = m.M
	if S == 0 {
		n = f2
		goto d
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mX = m.G11
	mY = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[200])))
	if mW != mX {
		goto ce
	}
	mZ = m.Env.PyDict_SetItem(m, b, f3, S)
	a = m.M
	f4 = mZ
cf:
	f5 = 0
	if f4 < f5 {
		p = f2
		q = f5
		r = S
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	f8 = 238
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[201])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[154])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[127])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[202])))
	T = Fn9917(m, a5+831888, m1, m2, m3, m4)
	a = m.M
	if T == 0 {
		n = f8
		goto d
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G11
	m8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[203])))
	if m6 != m7 {
		goto cg
	}
	m9 = m.Env.PyDict_SetItem(m, b, f9, T)
	a = m.M
	ga = m9
ch:
	gb = 0
	if ga < gb {
		p = f8
		q = gb
		r = T
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto av
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
av:
	ge = 341
	a6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[204])))
	nc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
	nd = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[127])))
	ne = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[205])))
	U = Fn9917(m, a6+831904, nb, nc, nd, ne)
	a = m.M
	if U == 0 {
		n = ge
		goto d
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nh = m.G11
	ni = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[206])))
	if ng != nh {
		goto ci
	}
	nj = m.Env.PyDict_SetItem(m, b, gf, U)
	a = m.M
	gg = nj
cj:
	gh = 0
	if gg < gh {
		p = ge
		q = gh
		r = U
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	gk = 347
	a7 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[207])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[154])))
	nn = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[127])))
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[208])))
	V = Fn9917(m, a7+831920, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		n = gk
		goto d
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nr = m.G11
	ns = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[146])))
	if nq != nr {
		goto ck
	}
	nt = m.Env.PyDict_SetItem(m, b, gl, V)
	a = m.M
	gm = nt
cl:
	gn = 0
	if gm < gn {
		p = gk
		q = gn
		r = V
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		goto ax
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	gr = 361
	a8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[209])))
	nw = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[154])))
	nx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[127])))
	ny = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[210])))
	W = Fn9917(m, a8+831936, nv, nw, nx, ny)
	a = m.M
	if W == 0 {
		n = gr
		goto d
	}
	nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G11
	nC = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[147])))
	if nA != nB {
		goto cm
	}
	nD = m.Env.PyDict_SetItem(m, b, gs, W)
	a = m.M
	gt = nD
cn:
	gu = 0
	if gt < gu {
		p = gr
		q = gu
		r = W
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	gx = 17
	gy = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[145])))
	nG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[130])))
	av = Fn9918(m, nF, nG, b)
	a = m.M
	if av == 0 {
		n = gx
		goto d
	}
	nH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	gz = 0
	gA = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[127])))
	nJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[145])))
	nK = m.Env.PyDict_SetItem(m, nI, nJ, av)
	a = m.M
	if nK < gz {
		p = gx
		q = gz
		r = av
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gD {
		goto aA
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	if gE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aA:
	a9 = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[146])))
	nM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[154])))
	nN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[127])))
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[211])))
	X = Fn9917(m, a9+831952, nL, nM, nN, nO)
	a = m.M
	if X != 0 {
		goto co
	}
	d = i
	e = 373
	goto a
b1:
	lW = m.Env.PyObject_GetAttr(m, O, fq)
	a = m.M
	aN = lW
	goto b2
b3:
	l4 = m.Env.PyObject_SetItem(m, b, fx, au)
	a = m.M
	fy = l4
	goto b4
b6:
	mm = m.Env.PyObject_SetItem(m, b, fF, s)
	a = m.M
	fG = mm
	goto b7
b8:
	mw = m.Env.PyObject_SetItem(m, b, fL, P)
	a = m.M
	fM = mw
	goto b9
ca:
	mG = m.Env.PyObject_SetItem(m, b, fR, Q)
	a = m.M
	fS = mG
	goto cb
cc:
	mQ = m.Env.PyObject_SetItem(m, b, fX, R)
	a = m.M
	fY = mQ
	goto cd
ce:
	m0 = m.Env.PyObject_SetItem(m, b, f3, S)
	a = m.M
	f4 = m0
	goto cf
cg:
	na = m.Env.PyObject_SetItem(m, b, f9, T)
	a = m.M
	ga = na
	goto ch
ci:
	nk = m.Env.PyObject_SetItem(m, b, gf, U)
	a = m.M
	gg = nk
	goto cj
ck:
	nu = m.Env.PyObject_SetItem(m, b, gl, V)
	a = m.M
	gm = nu
	goto cl
cm:
	nE = m.Env.PyObject_SetItem(m, b, gs, W)
	a = m.M
	gt = nE
	goto cn
co:
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ca
	gF = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gF {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gF + 1
cp:
	gG = 0
	gH = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[127])))
	nS = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[146])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, X)
	a = m.M
	if !(gG <= nT) {
		f = 373
		g = X
		h = gG
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto aB
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	ba = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[147])))
	nV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[154])))
	nW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[127])))
	nX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[213])))
	Y = Fn9917(m, ba+831968, nU, nV, nW, nX)
	a = m.M
	if Y == 0 {
		d = i
		e = 386
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cb
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gK + 1
cq:
	gL = 0
	gM = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[127])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[147])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, Y)
	a = m.M
	if !(gL <= n2) {
		f = 386
		g = Y
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[150])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[154])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[127])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[214])))
	aw = Fn9917(m, bb+831984, n3, n4, n5, n6)
	a = m.M
	if aw == 0 {
		d = i
		e = 398
		goto a
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gP = 0
	gQ = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[127])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[150])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aw)
	a = m.M
	if !(gP <= oa) {
		f = 398
		g = aw
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gR {
		goto aD
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gS
	if gS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	bc = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[148])))
	oc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154])))
	od = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[127])))
	oe = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[215])))
	ax = Fn9917(m, bc+832000, ob, oc, od, oe)
	a = m.M
	if ax == 0 {
		d = i
		e = 416
		goto a
	}
	of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gT = 0
	gU = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[127])))
	oh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[148])))
	oi = m.Env.PyDict_SetItem(m, og, oh, ax)
	a = m.M
	if !(gT <= oi) {
		f = 416
		g = ax
		h = gT
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto aE
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	bd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	ok = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	om = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[216])))
	Z = Fn9917(m, bd+832016, oj, ok, ol, om)
	a = m.M
	if Z == 0 {
		d = i
		e = 447
		goto a
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cc
	gX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gX + 1
cr:
	gY = 0
	gZ = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[127])))
	oq = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[149])))
	or = m.Env.PyDict_SetItem(m, op, oq, Z)
	a = m.M
	if !(gY <= or) {
		f = 447
		g = Z
		h = gY
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[142])))
	aO = Fn9915(m, ot)
	a = m.M
	if aO == 0 {
		d = i
		e = 472
		goto a
	}
	g2 = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[143])))
	g3 = Fn9919(m, aO, ov)
	a = m.M
	if !(g2 <= g3) {
		f = 472
		g = aO
		h = g2
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g4 {
		goto aG
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = g5
	if g5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aG:
	if g3 == 0 {
		goto t
	}
	cd = 475
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[148])))
	be = Fn9915(m, ox)
	a = m.M
	if be == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = oz
	bf = Fn9916(m, be, c+132, -2147483647)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g6 {
		goto aH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g7
	if g7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aH:
	if bf == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bf
	bw = Fn9916(m, oB, c+132, -2147483647)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aI
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aI:
	if bw == 0 {
		d = i
		e = cd
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	hc = 0
	hd = 1
	he = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[220])))
	oD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[221])))
	oE = m.Env.PyDict_SetItem(m, aa, oC, oD)
	a = m.M
	if oE < hc {
		f = hd
		g = aa
		h = hc
		goto b
	}
	hf = 0
	hg = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[127])))
	oG = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[222])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aa)
	a = m.M
	if oH < hf {
		f = hd
		g = aa
		h = hf
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
aN:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto g
	}
	oQ = m.G1
	oR = m.G3
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	m.Env.PyErr_SetString(m, oS, oQ+35308)
	a = m.M
	goto g
aP:
	hR = 0
	goto aQ
}
func Fn11851(m *base.Module, l0 int32) int32 {
	a := m.M
	var cV, lf, b, lg, eL, lh, eM, li, lj, N, q, lk, eN, ll, eO, lm int32
	var ln, cW, dk, lo, lp, lq, lr, eP, dl, R, dm, eQ, cX, eR, eS, eT int32
	var eU, eV, dn, ls, lt, c, eW, eX, do, eY, eZ, aI, lu, dp, aJ, lv int32
	var e0, dq, e1, dr, e2, lw, aK, u, v, e3, e4, lx, ds, ly, b1, e5 int32
	var e6, lz, lA, lB, e7, dt, e8, be, b2, e9, fa, fb, fc, lC, lD, cY int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, lE int32
	var du, lF, b3, fs, ft, lG, lH, lI, fu, bf, lJ, lK, d, fv, fw, fx int32
	var fy, fz, fA, dv, fB, fC, r, fD, lL, dw, lM, b4, fE, fF, lN, lO int32
	var lP, fG, s, lQ, lR, fH, lS, cZ, dx, fI, fJ, fK, fL, fM, b5, fN int32
	var dy, dz, dA, lT, lU, dB, fO, lV, lW, lX, lY, dC, fP, lZ, l1, dD int32
	var aL, fQ, fR, fS, fT, fU, fV, fW, l2, l3, l4, l5, l6, l7, l8, ah int32
	var fX, fY, l9, dE, ma, b6, fZ, f0, mb, mc, md, dF, f1, bg, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, me, mf, mg, mh, mi, dG, mj, mk int32
	var p, gc, ml, aM, mm, mn, dH, mo, mp, mq, dI, mr, ms, mt, dJ, gd int32
	var mu, ge, S, mv, mw, mx, my, mz, dK, gf, gg, gh, aN, gi, gj, gk int32
	var gl, mA, dL, mB, b7, gm, gn, mC, mD, mE, gp, T, mF, gq, mG, gr int32
	var mH, mI, y, gs, gt, gu, mJ, dM, mK, b8, gv, gw, mL, mM, mN, gx int32
	var bh, mO, mP, c0, dN, gy, gz, gA, gB, gC, bi, gD, b9, aO, gE, gF int32
	var gG, gH, gI, gJ, dO, t, gK, gL, dP, mQ, mR, mS, mT, mU, aP, gM int32
	var aQ, bj, gN, gO, gP, mV, gQ, gR, dQ, mW, mX, O, mY, mZ, bk, bl int32
	var gS, ca, cb, gT, gU, m0, m1, bm, cc, gV, gW, dR, dS, gX, gY, aR int32
	var cd, c1, c2, dT, gZ, g0, g1, g2, aS, g3, m2, dU, m3, ce, g4, g5 int32
	var m4, m5, m6, dV, dW, g6, bn, g7, dX, ai, g8, g9, ha, m7, dY, m8 int32
	var cf, hb, hc, m9, na, nb, hd, dZ, bo, he, z, c3, hf, hg, hh, hi int32
	var c4, bp, hj, hk, hl, hm, d0, hn, nc, ho, hp, d1, U, hq, cg, e int32
	var hr, hs, nd, ne, ht, c5, hu, hv, hw, hx, hy, hz, nf, d2, ng, ch int32
	var hA, hB, nh, ni, nj, hC, aj, hD, nk, d3, nl, ci, hE, hF, nm, nn int32
	var no, hG, d4, hH, hI, d5, bq, hJ, cj, c6, hK, hL, hM, hN, hO, np int32
	var nq, f, hP, hQ, hR, hS, hT, hU, hV, hW, nr, d6, ns, ck, hX, hY int32
	var nt, nu, nv, d7, br, cl, nw, nx, g, hZ, h0, h1, h2, h3, h4, ny int32
	var nz, h5, nA, nB, bs, h6, bt, h7, h8, bu, h, h9, ia, d8, ib, ic int32
	var aT, nC, nD, aU, id, ie, d9, ig, ih, ii, ij, ea, nE, ik, nF, eb int32
	var nG, nH, nI, ak, nJ, il, nK, im, nL, nM, A, c7, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, nN, nO, cm, cn, nP, nQ, c8, ec, ix, iy int32
	var iz, iA, ed, iB, co, iC, w, iD, iE, iF, iG, ee, nR, nS, nT, ef int32
	var iH, eg, nU, c9, o, iI, iJ, nV, nW, aV, x, da, iK, iL, iM, nX int32
	var nY, aW, iN, aX, iO, iP, nZ, n0, aY, iQ, iR, eh, bv, iS, iT, iU int32
	var bw, iV, iW, bx, al, iX, iY, iZ, i0, n1, i1, by, n2, i2, i3, ei int32
	var n3, n4, P, cp, n5, n6, bz, cq, i4, i5, ej, ek, i6, i7, aZ, db int32
	var dc, cr, i8, i9, ja, jb, jc, jd, n7, je, n8, dd, n9, el, em, en int32
	var jf, jg, jh, ji, jj, eo, ep, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, cs, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, ct, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var de, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb int32
	var kc, kd, ke, cu, kf, eq, er, es, et, eu, ev, am, ew, ex, ey, ez int32
	var bA, eA, eB, eC, a0, an, bB, kg, kh, ki, kj, kk, kl, eD, oa, a1 int32
	var ao, ob, km, oc, od, oe, of, og, eE, kn, ko, eF, oh, kp, eG, kq int32
	var oi, oj, eH, kr, ks, df, kt, ku, ok, kv, ol, kw, dg, kx, ky, kz int32
	var kA, om, kB, kC, on, kD, oo, op, dh, bC, kE, di, kF, kG, kH, kI int32
	var kJ, eI, kK, kL, kM, kN, i, j, k, l, n, dj, V, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, kO, kP, eJ, W, X, Y, Z, aa int32
	var ab, Q, ac, ad, ae, af, ag, kQ, kR, eK, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, kS, kT, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var kU, kV, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, kW, kX, B, C, D, E int32
	var F, G, H, I, J, K, L, kY, cT, aA, cU, aB, aC, aD, aE, aF int32
	var aG, aH, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le int32
	_, _ = l6, mi
	cV = 0
	lf = m.G0
	b = lf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	lg = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[223])))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if eM == cV {
		goto bL
	}
	li = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, l0, eL)
	a = m.M
	N = li
bM:
	q = 0
	if N != 0 {
		goto bN
	}
	fz = 352
	fA = 0
bO:
	dv = 0
	i = dv
	j = fz
	k = fA
	l = dv
	n = dv
a:
	dj = 0
	B = b
	C = i
	D = q
	E = j
	F = k
	G = l
	H = n
	I = dj
	J = dj
	K = dj
	L = dj
b:
	kY = m.G1
	Fn11626(m, kY+69650, E, kY+2932)
	a = m.M
	cT = B
	aA = C
	cU = D
	aB = F
	aC = G
	aD = H
	aE = I
	aF = J
	aG = K
	aH = L
j:
	if aB == 0 {
		goto q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kZ {
		goto q
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k0
	if k0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k1 {
		goto r
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k2
	if k2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if aC == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aG == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	m.G0 = cT + 64
	return cU
bL:
	lj = m.Env.PyObject_GetAttr(m, l0, eL)
	a = m.M
	N = lj
	goto bM
y:
	kW = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kW {
		B = cH
		C = cJ
		D = cK
		E = cL
		F = cM
		G = cN
		H = cO
		I = cP
		J = cQ
		K = cR
		L = cS
		goto b
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kX
	if kX != 0 {
		B = cH
		C = cJ
		D = cK
		E = cL
		F = cM
		G = cN
		H = cO
		I = cP
		J = cQ
		K = cR
		L = cS
		goto b
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	B = cH
	C = cJ
	D = cK
	E = cL
	F = cM
	G = cN
	H = cO
	I = cP
	J = cQ
	K = cR
	L = cS
	goto b
k:
	if cw == 0 {
		B = cv
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		goto b
	}
	cH = cv
	cI = cw
	cJ = cx
	cK = cy
	cL = cz
	cM = cA
	cN = cB
	cO = cC
	cP = cD
	cQ = cE
	cR = cF
	cS = cG
	goto y
l:
	kU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kU {
		cv = bO
		cw = bP
		cx = bQ
		cy = bR
		cz = bS
		cA = bT
		cB = bU
		cC = bV
		cD = bW
		cE = bY
		cF = bZ
		cG = b0
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kV
	if kV != 0 {
		cv = bO
		cw = bP
		cx = bQ
		cy = bR
		cz = bS
		cA = bT
		cB = bU
		cC = bV
		cD = bW
		cE = bY
		cF = bZ
		cG = b0
		goto k
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	cv = bO
	cw = bP
	cx = bQ
	cy = bR
	cz = bS
	cA = bT
	cB = bU
	cC = bV
	cD = bW
	cE = bY
	cF = bZ
	cG = b0
	goto k
g:
	if bK == 0 {
		cv = b
		cw = bD
		cx = bE
		cy = q
		cz = bF
		cA = bG
		cB = bH
		cC = bI
		cD = bJ
		cE = bL
		cF = bM
		cG = bN
		goto k
	}
	bO = b
	bP = bD
	bQ = bE
	bR = q
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bJ
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	goto l
h:
	kS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kS {
		bD = a2
		bE = a3
		bF = a4
		bG = a5
		bH = a6
		bI = a7
		bJ = a8
		bK = a9
		bL = ba
		bM = bb
		bN = bc
		goto g
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kT
	if kT != 0 {
		bD = a2
		bE = a3
		bF = a4
		bG = a5
		bH = a6
		bI = a7
		bJ = a8
		bK = a9
		bL = ba
		bM = bb
		bN = bc
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bD = a2
	bE = a3
	bF = a4
	bG = a5
	bH = a6
	bI = a7
	bJ = a8
	bK = a9
	bL = ba
	bM = bb
	bN = bc
	goto g
c:
	kQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kQ {
		goto U
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kR
	if kR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	eK = 0
	if ag == eK {
		bD = eK
		bE = W
		bF = X
		bG = Y
		bH = Z
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = ae
		bN = af
		goto g
	}
	a2 = eK
	a3 = W
	a4 = X
	a5 = Y
	a6 = Z
	a7 = aa
	a8 = ab
	a9 = ac
	ba = ad
	bb = ae
	bc = af
	bd = ag
	goto h
d:
	kO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kO {
		goto V
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kP
	if kP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	eJ = 0
	if av == eJ {
		bD = eJ
		bE = ap
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = aw
		bL = ax
		bM = ay
		bN = az
		goto g
	}
	W = ap
	X = aq
	Y = ar
	Z = as
	aa = at
	ab = au
	Q = av
	ac = aw
	ad = ax
	ae = ay
	af = az
	ag = eJ
	goto c
i:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kl
	eD = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	oa = m.G55
	if eD == kl {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(oa)))
	if a1 != ao {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = 0
	df = eD
bQ:
	kt = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kt {
		goto z
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ku
	if ku != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
z:
	ok = m.G5
	kv = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < kv {
		goto bR
	}
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(ol))) = kv + 1
bR:
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = aK
	if dg == 0 {
		goto A
	}
	kx = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kx {
		goto A
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ky
	if ky != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
A:
	if u == 0 {
		goto B
	}
	kz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kz {
		goto B
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kA
	if kA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	om = m.G5
	kB = 0
	if v == kB {
		dh = om
		goto C
	}
	kC = *(*int32)(unsafe.Add(a, uint32(v)))
	on = m.G5
	if 1073741823 < kC {
		dh = on
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kD
	oo = m.G5
	if kD != 0 {
		dh = oo
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	op = m.G5
	dh = op
C:
	bC = 0
	cT = b
	aA = bC
	cU = dh
	aB = c
	aC = bC
	aD = bC
	aE = kB
	aF = bC
	aG = bC
	aH = bC
	goto j
D:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kg {
		goto W
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kh
	if kh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
W:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	if bB == ki {
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kj {
		goto i
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kk
	if kk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto i
X:
	an = 0
	bO = b
	bP = an
	bQ = an
	bR = q
	bS = 362
	bT = c
	bU = an
	bV = an
	bW = an
	bX = l0
	bY = an
	bZ = an
	b0 = an
	goto l
Y:
	i = d
	j = 363
	k = c
	l = fB
	n = 0
	goto a
E:
	a0 = 0
	W = d
	X = eA
	Y = c
	Z = a0
	aa = a0
	ab = eB
	Q = eC
	ac = a0
	ad = a0
	ae = a0
	af = a0
	ag = a0
	goto c
Z:
	eA = 363
	eB = 0
	eC = r
	goto E
F:
	bA = 0
	V = ew
	ap = d
	aq = ex
	ar = c
	as = bA
	at = bA
	au = ey
	av = ez
	aw = bA
	ax = bA
	ay = bA
	az = bA
	goto d
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(eu))) = am
	V = eq
	ap = er
	aq = es
	ar = et
	as = am
	at = ev
	au = am
	av = am
	aw = am
	ax = am
	ay = am
	az = am
	goto d
bS:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fB
	fC = m.Env.PyObject_Size(m, d)
	a = m.M
	if fC == -1 {
		goto Y
	}
	r = m.Env.PyLong_FromSsize_t(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r == 0 {
		goto Y
	}
	fD = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[224])))
	dw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[225])))
	lM = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dw, lM)
	a = m.M
	if b4 == 0 {
		goto bT
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		s = b4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
	s = b4
aa:
	lQ = m.G5
	if r != lQ {
		goto bU
	}
	lR = m.G5
	if s != lR {
		goto ab
	}
	aL = 1
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto ac
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto ad
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	if fT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if aL == 0 {
		goto H
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+56))
	if fV == 0 {
		goto bV
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if fW != 0 {
		goto bW
	}
bV:
	l2 = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	l3 = m.G1
	l4 = m.G12
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+61493, b)
	a = m.M
bX:
	fX = 0
	i = d
	j = 364
	k = c
	l = fX
	n = fX
	goto a
bN:
	lk = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[226])))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ll)+64))
	if eO == 0 {
		goto bY
	}
	lm = m.G1
	ln = m.Env.Py_EnterRecursiveCall(m, lm+11065)
	a = m.M
	if ln == 0 {
		goto bZ
	}
	dm = 0
ae:
	eQ = 0
	eq = N
	er = eQ
	es = 352
	et = eQ
	eu = b + 56
	ev = dm
	goto G
af:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eV + 1
b0:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	c = m.Env.PyObject_VectorcallMethod(m, lt, b+32, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ai:
	if c != 0 {
		goto b1
	}
	do = 0
	i = dn
	j = 353
	k = do
	l = do
	n = do
	goto a
bY:
	eP = 0
	dl = m.Env.PyObject_Call(m, N, eN, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	if dl != 0 {
		cX = dl
		goto af
	}
	R = 0
	V = N
	ap = R
	aq = 352
	ar = R
	as = R
	at = R
	au = eP
	av = R
	aw = R
	ax = R
	ay = R
	az = R
	goto d
bZ:
	cW = 0
	dk = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, N, eN, cW)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dk != cW {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
		cX = dk
		goto af
	}
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo != 0 {
		dm = cW
		goto ae
	}
	lp = m.G1
	lq = m.G19
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	m.Env.PyErr_SetString(m, lr, lp+43629)
	a = m.M
	dm = cW
	goto ae
b1:
	eY = b + 36
	eZ = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	dp = lu
b2:
	aJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aJ == 0 {
		goto b3
	}
	lv = m.G5
	if aJ != lv {
		goto b4
	}
b3:
	e0 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if e0 != 0 {
		dp = e0
		goto b2
	}
	dq = 0
	aK = dq
	u = dq
	v = dq
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
b6:
	e4 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[224])))
	ds = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[225])))
	ly = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, lx, ds, ly)
	a = m.M
	if b1 == 0 {
		goto b7
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e5 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	be = b1
b9:
	b2 = m.Env.PyNumber_Negative(m, be)
	a = m.M
	if b2 != 0 {
		goto ca
	}
	bB = be
	goto D
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e1 + 1
cb:
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < e2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = e2 + 1
cc:
	lw = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	aK = aJ
	u = dr
	v = lw
	goto b5
b7:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aj
	}
	lz = m.G16
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, e6, lA)
	a = m.M
	if lB != 0 {
		goto cd
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	bB = e7
	goto D
aj:
	dt = Fn11645(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	e8 = 0
	if dt == e8 {
		bB = e8
		goto D
	}
	be = dt
	goto b9
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ca:
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto ak
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ak:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2
	fc = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cY = m.Env.PyObject_VectorcallMethod(m, lD, b+32, int32(-2147483645), fb)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fd {
		goto al
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe
	if fe != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
al:
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ff {
		goto am
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fg
	if fg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
am:
	if cY == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fh {
		goto an
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = fi
	if fi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
an:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fj
	if u == fj {
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if aK == 0 {
		goto J
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto J
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	if v == 0 {
		goto K
	}
	fo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fq {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq + 1
ce:
	fr = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[224])))
	du = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[225])))
	lF = *(*int32)(unsafe.Add(a, uint32(du)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, lE, du, lF)
	a = m.M
	if b3 == 0 {
		goto cf
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fs {
		bf = b3
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fs + 1
	bf = b3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, lK, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	if d != 0 {
		goto bS
	}
	fz = 362
	fA = c
	goto bO
cf:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cg
	}
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, ft, lH)
	a = m.M
	if lI == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fu = Fn11645(m, du)
	a = m.M
	if fu == 0 {
		goto X
	}
	bf = fu
	goto ao
bT:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto ch
	}
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fF, lO)
	a = m.M
	if lP == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	fG = Fn11645(m, dw)
	a = m.M
	if fG == 0 {
		goto Z
	}
	s = fG
	goto aa
L:
	aL = base.B2i32(dD == 0)
	goto e
ci:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	l1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dD = lZ - l1
	goto L
ar:
	fP = 0
	if fP <= dC {
		aL = dC
		goto e
	}
	ew = s
	ex = 363
	ey = fP
	ez = r
	goto F
ab:
	lX = m.Env.PyObject_RichCompare(m, r, s, int32(2))
	a = m.M
	lY = Fn11800(m, lX)
	a = m.M
	dC = lY
	goto ar
bU:
	if r == s {
		aL = 1
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G28
	if fH != lS {
		goto cj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cZ != dx {
		goto ck
	}
	b5 = int32(uint32(cZ) >> 3)
cl:
	if b5 == 0 {
		aL = 1
		goto e
	}
	if b5 == 1 {
		goto ci
	}
	fN = b5<<2 + 8
	dy = r + fN
	dz = b5
	dA = s + fN
cm:
	lT = *(*int32)(unsafe.Add(a, uint32(dy)))
	lU = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = lT - lU
	if uint32(dz) < 2 {
		dD = dB
		goto L
	}
	fO = -4
	if dB == 0 {
		dy = dy + fO
		dz = dz + -1
		dA = dA + fO
		goto cm
	}
	dD = dB
	goto L
cj:
	lV = m.G29
	if fH != lV {
		goto ab
	}
	lW = Fn11811(m, r, s)
	a = m.M
	dC = lW
	goto ar
ck:
	fI = 3
	fJ = cZ & fI
	if fJ != dx&fI {
		aL = 0
		goto e
	}
	fK = 0
	fL = 3
	fM = int32(uint32(cZ) >> (uint(fL) % 32))
	if base.B2i32(fM-int32(uint32(dx)>>(uint(fL)%32)) != fK)&base.B2i32(fJ != 1) != 0 {
		aL = fK
		goto e
	}
	b5 = fM
	goto cl
as:
	kf = 0
	i = d
	j = 367
	k = c
	l = kf
	n = kf
	goto a
at:
	cu = 0
	bO = b
	bP = kb
	bQ = d
	bR = q
	bS = kc
	bT = c
	bU = cu
	bV = cu
	bW = kd
	bX = ke
	bY = cu
	bZ = cu
	b0 = cu
	goto l
au:
	kb = 0
	kc = j8
	kd = j9
	ke = ka
	goto at
av:
	j8 = j6
	j9 = 0
	ka = j7
	goto au
aw:
	j5 = 0
	a2 = j5
	a3 = d
	a4 = jX
	a5 = c
	a6 = jY
	a7 = jZ
	a8 = j5
	a9 = j0
	ba = j1
	bb = j2
	bc = j3
	bd = j4
	goto h
ax:
	de = 0
	jX = jT
	jY = jU
	jZ = jV
	j0 = de
	j1 = de
	j2 = de
	j3 = de
	j4 = jW
	goto aw
ay:
	jT = jQ
	jU = jR
	jV = 0
	jW = jS
	goto ax
az:
	jQ = 367
	jR = 0
	jS = y
	goto ay
aA:
	i = d
	j = jO
	k = c
	l = 0
	n = jP
	goto a
H:
	g3 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[224])))
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[230])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dU, m3)
	a = m.M
	if ce == 0 {
		goto cn
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = g4 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	bn = ce
cp:
	g7 = 382
	dX = 0
	ai = Fn11825(m, c, bn, dX)
	a = m.M
	if ai == dX {
		jQ = g7
		jR = dX
		jS = bn
		goto ay
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto aB
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aB:
	ha = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[224])))
	dY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[225])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dY, m8)
	a = m.M
	if cf == 0 {
		goto cq
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	bo = cf
cs:
	he = 0
	z = Fn11825(m, ai, bo, he)
	a = m.M
	if z != 0 {
		goto ct
	}
	c3 = 0
	jX = g7
	jY = he
	jZ = c3
	j0 = ai
	j1 = c3
	j2 = c3
	j3 = c3
	j4 = bo
	goto aw
cu:
	fY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[224])))
	dE = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[231])))
	ma = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, l9, dE, ma)
	a = m.M
	if b6 == 0 {
		goto cv
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fZ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fZ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	bg = b6
cx:
	f2 = 0
	f3 = Fn11801(m, ah, bg)
	a = m.M
	if f2 <= f3 {
		goto cy
	}
	ew = ah
	ex = 364
	ey = f2
	ez = bg
	goto F
bW:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[232])))
	ah = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, d, l8)
	a = m.M
	if ah != 0 {
		goto cu
	}
	goto bX
cv:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto aC
	}
	mb = m.G16
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, f0, mc)
	a = m.M
	if md != 0 {
		goto cz
	}
	eq = ah
	er = d
	es = 364
	et = c
	eu = b + 56
	ev = 0
	goto G
aC:
	dF = Fn11645(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF != 0 {
		bg = dF
		goto cx
	}
	f1 = 0
	ew = ah
	ex = 364
	ey = f1
	ez = f1
	goto F
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f4 {
		goto aD
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f5
	if f5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	f6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f6 {
		goto aE
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f7
	if f7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aE:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f8
	if f3 == f8 {
		goto H
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if ga == 0 {
		goto cA
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 0 {
		goto cB
	}
cA:
	me = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = me
	mf = m.G1
	mg = m.G12
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+61493, b+16)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	i = d
	j = 365
	k = c
	l = dG
	n = dG
	goto a
cB:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[233])))
	p = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p == 0 {
		gc = 0
		i = d
		j = 365
		k = c
		l = gc
		n = gc
		goto a
	}
	ml = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[234])))
	mm = m.G5
	if aM != mm {
		goto cC
	}
	mn = m.G5
	if p != mn {
		goto n
	}
	aN = 1
f:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto aF
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	if aN == gk {
		goto H
	}
	gl = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[224])))
	dL = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[235])))
	mB = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, mA, dL, mB)
	a = m.M
	if b7 == 0 {
		goto cD
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gm {
		T = b7
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gm + 1
	T = b7
aG:
	mF = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[236])))
	mG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gr == 0 {
		goto cE
	}
	mH = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, T, gq)
	a = m.M
	y = mH
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y != 0 {
		goto cG
	}
	j6 = 367
	j7 = T
	goto av
n:
	ge = 365
	S = m.Env.PyObject_RichCompare(m, p, aM, int32(2))
	a = m.M
	if S != 0 {
		goto cH
	}
	eA = ge
	eB = 0
	eC = p
	goto E
cC:
	dH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mo = m.G29
	if dH == mo {
		goto n
	}
	mp = m.G28
	if dH != mp {
		goto cI
	}
	if p != aM {
		goto n
	}
	aN = 1
	goto f
cI:
	mq = m.G35
	if dH != mq {
		goto n
	}
	if p == aM {
		aN = 1
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if dI != mr {
		goto aH
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if ms != mt {
		goto aH
	}
	dJ = 1
	if dI == dJ {
		aN = dJ
		goto f
	}
	gd = 16
	mu = m.Env.Memcmp(m, p+gd, aM+gd, dI)
	a = m.M
	if mu == 0 {
		aN = dJ
		goto f
	}
aH:
	aN = 0
	goto f
cH:
	mv = m.G9
	if S == mv {
		goto aI
	}
	mw = m.G10
	if S == mw {
		goto aI
	}
	mx = m.G5
	if S != mx {
		goto cJ
	}
aI:
	my = m.G9
	dK = base.B2i32(S == my)
cK:
	gf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gf {
		goto aJ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gg
	if gg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	gh = 0
	if dK < gh {
		eA = ge
		eB = gh
		eC = p
		goto E
	}
	aN = dK
	goto f
cJ:
	mz = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dK = mz
	goto cK
cD:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cL
	}
	mC = m.G16
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, gn, mD)
	a = m.M
	if mE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gp = Fn11645(m, dL)
	a = m.M
	if gp == 0 {
		goto as
	}
	T = gp
	goto aG
cE:
	mI = m.Env.PyObject_GetAttr(m, T, gq)
	a = m.M
	y = mI
	goto cF
cG:
	gs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	gu = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[224])))
	dM = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[237])))
	mK = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dM, mK)
	a = m.M
	if b8 == 0 {
		goto cM
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gv {
		bh = b8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gv + 1
	bh = b8
aL:
	mO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G21
	if mO == mP {
		goto cN
	}
	gC = -2147483646
	bi = 0
	gD = eY
	b9 = y
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	aO = Fn11635(m, b9, gD, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if bi == 0 {
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
M:
	gG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aN:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	if aO != 0 {
		goto cP
	}
	jO = 367
	jP = dO
	goto aA
cM:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto cQ
	}
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gw, mM)
	a = m.M
	if mN == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gx = Fn11645(m, dM)
	a = m.M
	if gx == 0 {
		goto az
	}
	bh = gx
	goto aL
cN:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gy + 1
cR:
	gz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gz {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gz + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto aO
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	gC = 3
	bi = dN
	gD = b + 32
	b9 = c0
	goto cO
cP:
	t = m.Env.PySequence_List(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t == 0 {
		i = d
		j = 368
		k = c
		l = aO
		n = dO
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aP:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[238])))
	mS = Fn11852(m, t, mR)
	a = m.M
	if mS == -1 {
		i = d
		j = 371
		k = c
		l = t
		n = dP
		goto a
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[225])))
	aP = Fn11624(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	if aP == 0 {
		i = d
		j = 372
		k = c
		l = t
		n = dP
		goto a
	}
	gM = 0
	aQ = Fn11825(m, c, aP, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		bj = 0
		W = d
		X = 372
		Y = c
		Z = t
		aa = bj
		ab = gM
		Q = aP
		ac = bj
		ad = bj
		ae = bj
		af = bj
		ag = bj
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gN {
		goto aQ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gO
	if gO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aQ:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gP
	mV = Fn11852(m, t, aQ)
	a = m.M
	if mV == -1 {
		jT = 372
		jU = t
		jV = gP
		jW = aQ
		goto ax
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto aR
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gR
	if gR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[239])))
	O = Fn11624(m, mX)
	a = m.M
	if O == 0 {
		i = d
		j = 375
		k = c
		l = t
		n = dQ
		goto a
	}
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[225])))
	bk = Fn11624(m, mZ)
	a = m.M
	if bk == 0 {
		bl = 0
		bO = b
		bP = bl
		bQ = d
		bR = q
		bS = 375
		bT = c
		bU = t
		bV = bl
		bW = bl
		bX = O
		bY = bl
		bZ = bl
		b0 = bl
		goto l
	}
	gS = 0
	ca = Fn11825(m, c, bk, gS)
	a = m.M
	if ca == 0 {
		cb = 0
		V = bk
		ap = d
		aq = 375
		ar = c
		as = t
		at = cb
		au = gS
		av = cb
		aw = O
		ax = cb
		ay = cb
		az = cb
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aS:
	m0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m1 = m.G21
	if m0 == m1 {
		goto cT
	}
	aR = O
	cd = 0
	c1 = -2147483645
	c2 = eZ
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	dT = Fn11635(m, aR, c2, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	Fn11604(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		goto aT
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g0
	if g0 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aT:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto aU
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aU:
	if dT != 0 {
		goto cU
	}
	i = d
	j = 375
	k = c
	l = t
	n = 0
	goto a
cT:
	bm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	cc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gV {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV + 1
cV:
	gW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gW {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gW + 1
cW:
	dR = 4
	dS = b + 32
	gX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gX {
		aR = cc
		cd = bm
		c1 = dR
		c2 = dS
		goto N
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gY
	if gY != 0 {
		aR = cc
		cd = bm
		c1 = dR
		c2 = dS
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aR = cc
	cd = bm
	c1 = dR
	c2 = dS
	goto N
cU:
	aS = 0
	Fn11604(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cT = b
	aA = d
	cU = dT
	aB = c
	aC = t
	aD = aS
	aE = aS
	aF = aS
	aG = aS
	aH = aS
	goto j
cn:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto aV
	}
	m4 = m.G16
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, g5, m5)
	a = m.M
	if m6 != 0 {
		goto cX
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	i = d
	j = 382
	k = c
	l = dV
	n = dV
	goto a
aV:
	dW = Fn11645(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if dW != 0 {
		bn = dW
		goto cp
	}
	g6 = 0
	i = d
	j = 382
	k = c
	l = g6
	n = g6
	goto a
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cq:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aW
	}
	m9 = m.G16
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, hc, na)
	a = m.M
	if nb != 0 {
		goto cY
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	j8 = 382
	j9 = hd
	ka = ai
	goto au
aW:
	dZ = Fn11645(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ != 0 {
		bo = dZ
		goto cs
	}
	j6 = 382
	j7 = ai
	goto av
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ct:
	hf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hf {
		goto aX
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hg
	if hg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	hh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hh {
		goto aY
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hi
	if hi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aY:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	bp = m.Env.PyLong_FromLong(m, c4)
	a = m.M
	if bp == c4 {
		jN = c4
		goto aZ
	}
	hj = 0
	hk = Fn11853(m, bp, z)
	a = m.M
	if hj <= hk {
		goto cZ
	}
	kb = z
	kc = 382
	kd = hj
	ke = bp
	goto at
aZ:
	ct = 0
	cH = b
	cI = z
	cJ = d
	cK = q
	cL = 382
	cM = c
	cN = jN
	cO = ct
	cP = ct
	cQ = ct
	cR = ct
	cS = ct
	goto y
cZ:
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hl {
		goto a0
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hm
	if hm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	if hk == 0 {
		goto c0
	}
	d0 = 0
	hn = m.Env.PyLong_FromLong(m, d0)
	a = m.M
	if hn == d0 {
		jN = d0
		goto aZ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(z)))
	d1 = nc
	U = hn
c1:
	if 1073741823 < d1 {
		goto a1
	}
	hq = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		e = U
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cg + 1
	if cg == 1073741823 {
		e = U
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		e = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = U
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	hs = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ht = 0
	c5 = m.Env.PyObject_VectorcallMethod(m, ne, b+32, int32(-2147483645), ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hu {
		goto a2
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hv
	if hv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if c5 != 0 {
		goto c3
	}
	i = d
	j = 383
	k = c
	l = ht
	n = e
	goto a
c0:
	ho = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(ho <= 1073741823) {
		e = z
		goto o
	}
	hp = ho + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hp
	d1 = hp
	U = z
	goto c1
c3:
	hw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hw {
		goto a3
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hx
	if hx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hy + 1
c4:
	hz = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[224])))
	d2 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[230])))
	ng = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, nf, d2, ng)
	a = m.M
	if ch == 0 {
		goto c5
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hA {
		aj = ch
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hA + 1
	aj = ch
a4:
	hD = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[224])))
	d3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[225])))
	nl = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, nk, d3, nl)
	a = m.M
	if ci == 0 {
		goto c6
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hE + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	bq = ci
c8:
	hJ = 0
	cj = Fn11827(m, aj, bq, hJ)
	a = m.M
	if cj != 0 {
		goto c9
	}
	c6 = 0
	W = d
	X = 384
	Y = c
	Z = c6
	aa = e
	ab = hJ
	Q = bq
	ac = aj
	ad = c6
	ae = c6
	af = c6
	ag = l0
	goto c
a5:
	jM = 0
	a2 = jM
	a3 = d
	a4 = jG
	a5 = c
	a6 = jH
	a7 = e
	a8 = jM
	a9 = jI
	ba = jJ
	bb = jK
	bc = jL
	bd = l0
	goto h
a6:
	cs = 0
	jG = 384
	jH = cs
	jI = cs
	jJ = cs
	jK = cs
	jL = cs
	goto a5
c5:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto da
	}
	nh = m.G16
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_GivenExceptionMatches(m, hB, ni)
	a = m.M
	if nj == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	hC = Fn11645(m, d2)
	a = m.M
	if hC == 0 {
		goto a6
	}
	aj = hC
	goto a4
c6:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto a7
	}
	nm = m.G16
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, hF, nn)
	a = m.M
	if no != 0 {
		goto db
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	hH = 384
	hI = hG
dc:
	d5 = 0
	jG = hH
	jH = hI
	jI = aj
	jJ = d5
	jK = d5
	jL = d5
	goto a5
a7:
	d4 = Fn11645(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	if d4 != 0 {
		bq = d4
		goto c8
	}
	hH = 384
	hI = 0
	goto dc
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c9:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a8:
	hM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hM {
		goto a9
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hN
	if hN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = m.Env.PyObject_VectorcallMethod(m, nq, b+32, int32(-2147483646), hO)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hR {
		goto bb
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hS
	if hS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bb:
	if f == 0 {
		jO = 384
		jP = e
		goto aA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hV + 1
dd:
	hW = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[224])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[231])))
	ns = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, nr, d6, ns)
	a = m.M
	if ck == 0 {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hX {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hX + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = ck
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = m.Env.PyObject_VectorcallMethod(m, nx, b+32, int32(-2147483646), int32(0))
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hZ {
		goto bd
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h0
	if h0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	h1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h1 {
		goto be
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = h2
	if h2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
be:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	if g != 0 {
		goto dh
	}
	i = f
	j = 385
	k = c
	l = h3
	n = e
	goto a
bf:
	jF = 0
	B = b
	C = f
	D = q
	E = jC
	F = c
	G = jD
	H = e
	I = g
	J = jF
	K = jF
	L = jE
	goto b
bg:
	jC = jB
	jD = h4
	jE = 0
	goto bf
bh:
	jA = 0
	cH = b
	cI = jw
	cJ = f
	cK = q
	cL = jx
	cM = c
	cN = jy
	cO = e
	cP = g
	cQ = jA
	cR = jA
	cS = jz
	goto y
bi:
	jv = 0
	a2 = jv
	a3 = f
	a4 = jp
	a5 = c
	a6 = jq
	a7 = e
	a8 = g
	a9 = jv
	ba = jr
	bb = js
	bc = jt
	bd = ju
	goto h
bj:
	jo = 0
	jp = jk
	jq = jl
	jr = jo
	js = jo
	jt = jm
	ju = jn
	goto bi
O:
	jC = eo
	jD = ep
	jE = h
	goto bf
bk:
	cT = b
	aA = f
	cU = jg
	aB = c
	aC = 0
	aD = e
	aE = g
	aF = jh
	aG = ji
	aH = jj
	goto j
bl:
	eo = 392
	ep = jf
	goto O
P:
	W = f
	X = el
	Y = c
	Z = o
	aa = e
	ab = g
	Q = aX
	ac = em
	ad = 0
	ae = x
	af = h
	ag = en
	goto c
bm:
	B = b
	C = f
	D = q
	E = 399
	F = c
	G = o
	H = e
	I = g
	J = al
	K = x
	L = h
	goto b
di:
	n7 = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < je {
		goto dj
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = je + 1
dj:
	dd = 0
	Fn11604(m, dd)
	a = m.M
	n9 = m.G5
	jg = n9
	jh = dd
	ji = dd
	jj = dd
	goto bk
dk:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto bn
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iw
	if iw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[237])))
	cm = Fn11624(m, nO)
	a = m.M
	if cm != 0 {
		goto dl
	}
	cn = 0
	W = f
	X = 392
	Y = c
	Z = cn
	aa = e
	ab = g
	Q = A
	ac = cn
	ad = cn
	ae = cn
	af = h
	ag = cn
	goto c
bo:
	V = in
	ap = f
	aq = io
	ar = c
	as = 0
	at = e
	au = ip
	av = iq
	aw = ir
	ax = is
	ay = it
	az = iu
	goto d
de:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto bp
	}
	nt = m.G16
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, hY, nu)
	a = m.M
	if nv != 0 {
		goto dm
	}
	eq = f
	er = f
	es = 385
	et = c
	eu = b + 52
	ev = e
	goto G
bp:
	d7 = Fn11645(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	if d7 != 0 {
		cl = d7
		goto dg
	}
	br = 0
	in = f
	io = 385
	ip = br
	iq = br
	ir = br
	is = br
	it = br
	iu = br
	goto bo
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	h4 = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[240])))
	h5 = Fn11854(m, g, nz)
	a = m.M
	if !(h4 <= h5) {
		jB = 386
		goto bg
	}
	if h5 == 0 {
		goto di
	}
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[225])))
	bs = Fn11624(m, nB)
	a = m.M
	if bs == 0 {
		jB = 388
		goto bg
	}
	h6 = 0
	bt = Fn11827(m, g, bs, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		jw = bs
		jx = 388
		jy = h6
		jz = 0
		goto bh
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h7 {
		goto bq
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h8
	if h8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bq:
	bu = 0
	h = Fn11789(m, f, bu, bu, b+60, b+52, bu, bu, bu)
	a = m.M
	if h == 0 {
		jk = 388
		jl = bu
		jm = 0
		jn = bt
		goto bj
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h9 {
		goto br
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ia
	if ia != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
br:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	ib = 389
	ic = m.Env.PyObject_Size(m, h)
	a = m.M
	if ic == -1 {
		eo = ib
		ep = d8
		goto O
	}
	aT = m.Env.PyLong_FromSsize_t(m, ic)
	a = m.M
	if aT == 0 {
		eo = ib
		ep = d8
		goto O
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[225])))
	aU = Fn11624(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	if aU == 0 {
		jw = aT
		jx = 389
		jy = 0
		jz = h
		goto bh
	}
	id = 0
	ie = Fn11838(m, aT, aU)
	a = m.M
	if !(id <= ie) {
		d9 = 0
		a2 = aT
		a3 = f
		a4 = 389
		a5 = c
		a6 = id
		a7 = e
		a8 = g
		a9 = d9
		ba = d9
		bb = d9
		bc = h
		bd = aU
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ig {
		goto bs
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ih
	if ih != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ii = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ii {
		goto bt
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ij
	if ij != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bt:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	if ie == ea {
		goto dn
	}
	nE = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < ik {
		goto do
	}
	nF = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF))) = ik + 1
do:
	eb = 0
	Fn11604(m, eb)
	a = m.M
	nG = m.G5
	jg = nG
	jh = eb
	ji = eb
	jj = h
	goto bk
dn:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[235])))
	ak = Fn11624(m, nI)
	a = m.M
	if ak == 0 {
		jf = ea
		goto bl
	}
	nJ = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[236])))
	nK = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	im = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if im == 0 {
		goto dp
	}
	nL = m.T0[im].(func(*base.Module, int32, int32) int32)(m, ak, il)
	a = m.M
	A = nL
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A != 0 {
		goto dk
	}
	c7 = 0
	in = ak
	io = 392
	ip = g
	iq = c7
	ir = c7
	is = c7
	it = c7
	iu = h
	goto bo
dp:
	nM = m.Env.PyObject_GetAttr(m, ak, il)
	a = m.M
	A = nM
	goto dq
dl:
	nP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nQ = m.G21
	if nP == nQ {
		goto dr
	}
	ed = 0
	iB = -2147483646
	co = A
	iC = eY
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm
	w = Fn11635(m, co, iC, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	Fn11604(m, ed)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iD {
		goto bu
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iE
	if iE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bu:
	iF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iF {
		goto bv
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iG
	if iG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bv:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	if w == ee {
		jf = ee
		goto bl
	}
	nR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nS = m.G32
	if nR != nS {
		goto bw
	}
	nT = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if nT == 0 {
		goto bw
	}
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if ef <= 1073741823 {
		goto dt
	}
	c9 = ef
	o = w
bx:
	if 1073741823 < c9 {
		goto by
	}
	iI = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iI
	if iI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
by:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[242])))
	aV = Fn11624(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	if aV != 0 {
		goto du
	}
	B = b
	C = f
	D = q
	E = 393
	F = c
	G = o
	H = e
	I = g
	J = 0
	K = iJ
	L = h
	goto b
dr:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ix {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ix + 1
dv:
	iy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iy {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iy + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	iz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iz {
		goto bz
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iA
	if iA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	ed = ec
	iB = 3
	co = c8
	iC = b + 32
	goto ds
bw:
	eg = m.Env.PySequence_List(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	if eg != 0 {
		goto dx
	}
	jk = 392
	jl = 0
	jm = h
	jn = w
	goto bj
dt:
	iH = ef + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = iH
	c9 = iH
	o = w
	goto bx
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(w)))
	c9 = nU
	o = eg
	goto bx
du:
	x = Fn11809(m, o, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	if x == 0 {
		da = 0
		W = f
		X = 393
		Y = c
		Z = o
		aa = e
		ab = g
		Q = aV
		ac = da
		ad = da
		ae = da
		af = h
		ag = da
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iK {
		goto bA
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iL
	if iL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bA:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[225])))
	aW = Fn11624(m, nY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	if aW == 0 {
		B = b
		C = f
		D = q
		E = 394
		F = c
		G = o
		H = e
		I = g
		J = iM
		K = x
		L = h
		goto b
	}
	iN = 0
	aX = Fn11827(m, g, aW, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if aX == 0 {
		jp = 394
		jq = o
		jr = iN
		js = x
		jt = h
		ju = aW
		goto bi
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iO {
		goto bB
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iP
	if iP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bB:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[225])))
	aY = Fn11624(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	iQ = 394
	if aY == 0 {
		iR = 0
		el = iQ
		em = iR
		en = iR
		goto P
	}
	eh = 0
	bv = Fn11827(m, g, aY, eh)
	a = m.M
	if bv == eh {
		el = iQ
		em = eh
		en = aY
		goto P
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iS {
		goto bC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iT
	if iT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bC:
	iU = 0
	bw = Fn11827(m, bv, x, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	if bw == 0 {
		V = bv
		ap = f
		aq = 394
		ar = c
		as = o
		at = e
		au = g
		av = aX
		aw = iU
		ax = 0
		ay = x
		az = h
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iV {
		goto bD
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iW
	if iW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	bx = 0
	al = Fn11789(m, f, bx, bx, b+56, b+52, bx, bx, bx)
	a = m.M
	if al == 0 {
		el = 394
		em = bx
		en = bw
		goto P
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iX {
		goto bE
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iY
	if iY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iZ {
		goto bF
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = i0
	if i0 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n1 = Fn11852(m, o, al)
	a = m.M
	if n1 == -1 {
		B = b
		C = f
		D = q
		E = 395
		F = c
		G = o
		H = e
		I = g
		J = al
		K = x
		L = h
		goto b
	}
	i1 = 0
	by = Fn11827(m, e, g, i1)
	a = m.M
	if by == 0 {
		B = b
		C = f
		D = q
		E = 396
		F = c
		G = o
		H = e
		I = g
		J = al
		K = x
		L = h
		goto b
	}
	n2 = Fn11852(m, o, by)
	a = m.M
	if n2 == -1 {
		V = by
		ap = f
		aq = 396
		ar = c
		as = o
		at = e
		au = g
		av = i1
		aw = 0
		ax = al
		ay = x
		az = h
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < i2 {
		goto bG
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = i3
	if i3 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bG:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[239])))
	P = Fn11624(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if P == ei {
		goto bm
	}
	cp = Fn11827(m, e, g, 0)
	a = m.M
	if cp == 0 {
		W = f
		X = 399
		Y = c
		Z = o
		aa = e
		ab = g
		Q = P
		ac = 0
		ad = al
		ae = x
		af = h
		ag = ei
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n6 = m.G21
	if n5 == n6 {
		goto dy
	}
	aZ = P
	db = -2147483645
	dc = eZ
	cr = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	i8 = Fn11635(m, aZ, dc, db)
	a = m.M
	Fn11604(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i9 {
		goto bH
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ja
	if ja != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bH:
	jb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jb {
		goto bI
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jc
	if jc != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bI:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jd
	if i8 == jd {
		goto bm
	}
	Fn11604(m, 0)
	a = m.M
	cT = b
	aA = f
	cU = i8
	aB = c
	aC = o
	aD = e
	aE = g
	aF = al
	aG = x
	aH = h
	goto j
dy:
	bz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i4 + 1
dz:
	i5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < i5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = i5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	ej = 4
	ek = b + 32
	i6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i6 {
		aZ = bz
		db = ej
		dc = ek
		cr = cq
		goto Q
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i7
	if i7 != 0 {
		aZ = bz
		db = ej
		dc = ek
		cr = cq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aZ = bz
	db = ej
	dc = ek
	cr = cq
	goto Q
m:
	kE = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	di = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = aK
	if di == 0 {
		goto R
	}
	kF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kF {
		goto R
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kG
	if kG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	kH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kH {
		goto S
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kI
	if kI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	kJ = 359
	eI = 0
	if v == eI {
		goto T
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kK {
		goto T
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kL
	if kL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	kM = 0
	i = eI
	j = kJ
	k = c
	l = kM
	n = kM
	goto a
bP:
	ob = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	km = *(*int32)(unsafe.Add(a, uint32(ob)+84))
	if km&67108864 == 0 {
		goto dB
	}
	oc = Fn11646(m, a1, ao)
	a = m.M
	eH = oc
bJ:
	if eH == 0 {
		goto m
	}
bK:
	kr = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = ks
	if kr == ks {
		goto z
	}
	df = kr
	goto bQ
dB:
	od = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+84))
	if -1 < oe {
		goto p
	}
	if -1 < km {
		goto p
	}
	of = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if of&1073741824 == 0 {
		goto p
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if og&64 == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if eE == 0 {
		goto dC
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if kn < 1 {
		goto m
	}
	ko = kn
	eF = eE + 16
dD:
	oh = *(*int32)(unsafe.Add(a, uint32(eF)))
	if oh == ao {
		goto bK
	}
	kp = ko + -1
	if kp == 0 {
		goto m
	}
	ko = kp
	eF = eF + 4
	goto dD
p:
	oj = m.Env.PyErr_GivenExceptionMatches(m, a1, ao)
	a = m.M
	eH = oj
	goto bJ
dC:
	eG = a1
dE:
	if eG == 0 {
		goto dF
	}
	kq = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if kq != ao {
		eG = kq
		goto dE
	}
	goto bK
dF:
	oi = m.G18
	eH = base.B2i32(ao == oi)
	goto bJ
T:
	kN = 0
	i = eI
	j = kJ
	k = c
	l = kN
	n = kN
	goto a
}
func Fn11905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, dP, b, dQ, av, aw, aZ, dR, dS, v, aj, dT, dU, dV, ak, a0 int32
	var i, a1, dW, ax, dX, H, a2, al, dY, dZ, d0, a3, a4, a5, d1, d2 int32
	var d3, a6, a7, j, d4, d5, ay, az, a8, a9, ba, bb, B, I, bc, bd int32
	var am, be, bf, bg, bh, bi, bj, bk, d6, aA, d7, J, bl, bm, d8, d9 int32
	var ea, bn, w, bo, bp, bq, br, bs, bt, bu, eb, aB, ec, K, bv, bw int32
	var ed, ee, ef, bx, x, by, bz, bA, eg, bB, eh, aC, ei, L, bC, bD int32
	var ej, ek, el, bE, em, aD, en, N, bF, bG, eo, ep, eq, bH, y, bI int32
	var bJ, bK, er, bL, es, aE, et, O, bM, bN, eu, ev, ew, bO, ex, aF int32
	var ey, P, bP, bQ, ez, eA, eB, bR, z, bS, bT, bU, bV, eC, aG, eD int32
	var Q, bW, bX, eE, eF, eG, bY, eH, eI, C, bZ, b0, b1, eJ, eK, s int32
	var eL, b2, eM, b3, eN, eO, k, b4, b5, eP, eQ, aH, aI, b6, b7, b8 int32
	var b9, R, aJ, ca, cb, cc, cd, ce, eR, eS, t, eT, cf, eU, cg, eV int32
	var eW, l, ch, ci, eX, eY, aK, aL, cj, ck, cl, cm, S, aM, cn, co int32
	var d, cp, cq, eZ, e0, e1, e2, cr, cs, e3, e4, e5, f, e6, aN, aO int32
	var an, e7, e8, e9, ct, u, aP, fa, fb, fc, cu, fd, fe, cv, cw, cx int32
	var cy, cz, T, cA, cB, cC, cD, ff, fg, U, cE, cF, cG, aQ, cH, cI int32
	var cJ, fh, fi, V, cK, cL, fj, fk, W, cM, cN, cO, aR, cP, cQ, cR int32
	var n, fl, fm, aS, aT, cS, cT, cU, cV, X, D, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, o, fn, c4, fo, c5, fp, fq, p, c6, E, Y, Z, aa int32
	var c7, c8, ao, ap, aq, c9, da, db, dc, fr, fs, aU, aV, dd, de, df int32
	var dg, F, ab, dh, di, dj, dk, dl, dm, dn, do, q, ft, dp, fu, dq int32
	var fv, fw, r, ac, ad, ae, dr, ds, dt, du, fx, fy, aW, aX, dv, dw int32
	var dx, dy, af, G, dz, dA, fz, fA, dB, dC, dD, dE, dF, ar, as, at int32
	var g, e, dG, ag, dH, dI, ah, A, dJ, dK, dL, c, dM, h, au, dN int32
	var dO, ai int32
	var fB int64
	_, _ = dV, d0
	aY = 0
	dP = m.G0
	b = dP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	dQ = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(dQ)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fB
	if l3 == aY {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto d
	}
	if av == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 30142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 104833
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, al+104287, b)
	a = m.M
d:
	a7 = m.G1
	Fn11626(m, a7+30134, 881, a7+2932)
	a = m.M
	ai = 0
e:
	m.G0 = b + 96
	return ai
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == 0 {
		ai = h
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		ai = h
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		ai = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ai = h
	goto e
a:
	dM = m.G1
	Fn11626(m, dM+30134, c, dM+2932)
	a = m.M
	h = 0
	goto c
h:
	c = 882
	goto a
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d5 = m.G21
	if d4 == d5 {
		goto am
	}
	B = 0
	I = j
	bc = b + 68
	bd = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	am = Fn11635(m, I, bc, bd)
	a = m.M
	if B == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if am == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	bk = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[224])))
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[245])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aA, d7)
	a = m.M
	if J == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		w = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl + 1
	w = J
t:
	bo = Fn11801(m, i, w)
	a = m.M
	if 0 <= bo {
		goto ap
	}
	ah = 883
	A = w
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	dL = m.G1
	Fn11626(m, dL+30134, ah, dL+2932)
	a = m.M
	h = 0
	goto c
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ar
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, a5, d2)
	a = m.M
	if d3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a6 = Fn11645(m, ax)
	a = m.M
	if a6 != 0 {
		j = a6
		goto i
	}
	goto h
as:
	if v == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
k:
	a1 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[224])))
	ax = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[244])))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ax, dX)
	a = m.M
	if H == 0 {
		goto aq
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		j = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
	j = H
	goto i
p:
	if l2 != 1 {
		goto al
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	i = ak
	goto k
q:
	dR = m.G1
	dS = Fn11780(m, l3, l1+l2<<2, b+64, b+52, l2, av, dR+30142)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dS < 0 {
		goto as
	}
	if l2 != 0 {
		i = v
		goto k
	}
	if v != 0 {
		i = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 30142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104833
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aj+104287, b+32)
	a = m.M
	goto d
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	goto q
am:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
aw:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto v
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	B = az
	I = ay
	bc = b + 64
	bd = 2
	goto an
ao:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto w
	}
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bm, d9)
	a = m.M
	if ea != 0 {
		goto ax
	}
	c = 883
	goto a
w:
	bn = Fn11645(m, aA)
	a = m.M
	if bn != 0 {
		w = bn
		goto t
	}
	c = 883
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if bo == 0 {
		goto ay
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		h = br
		goto c
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	h = bt
	goto c
ay:
	bu = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[224])))
	aB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[246])))
	ec = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aB, ec)
	a = m.M
	if K == 0 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		x = K
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
	x = K
y:
	by = Fn11801(m, i, x)
	a = m.M
	if 0 <= by {
		goto aA
	}
	ah = 885
	A = x
	goto f
az:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto z
	}
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bw, ee)
	a = m.M
	if ef != 0 {
		goto aB
	}
	c = 885
	goto a
z:
	bx = Fn11645(m, aB)
	a = m.M
	if bx != 0 {
		x = bx
		goto y
	}
	c = 885
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	eg = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[224])))
	if by == 0 {
		goto aC
	}
	eh = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[254])))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, bB, aC, ei)
	a = m.M
	if L == 0 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		q = L
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	q = L
B:
	ft = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[255])))
	fu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if dq == 0 {
		goto aE
	}
	fv = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, q, dp)
	a = m.M
	r = fv
aF:
	if r != 0 {
		goto aG
	}
	ac = 886
	ad = q
	ae = 0
C:
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		g = ac
		e = ae
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ds
	if ds == 0 {
		ar = ac
		as = ad
		at = ae
		goto g
	}
	g = ac
	e = ae
b:
	dG = m.G1
	Fn11626(m, dG+30134, g, dG+2932)
	a = m.M
	ag = 0
	if e == ag {
		h = ag
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dH {
		h = ag
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	if dI != 0 {
		h = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = ag
	goto c
g:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	g = ar
	e = at
	goto b
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fy = m.G21
	if fx == fy {
		goto aH
	}
	af = r
	G = 0
	dz = b + 68
	dA = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	dB = Fn11635(m, af, dz, dA)
	a = m.M
	if G == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	if dB != 0 {
		h = dB
		goto c
	}
	c = 886
	goto a
aC:
	em = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[247])))
	en = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, bB, aD, en)
	a = m.M
	if N == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		y = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
	y = N
F:
	bI = Fn11801(m, i, y)
	a = m.M
	if 0 <= bI {
		goto aK
	}
	ah = 887
	A = y
	goto f
aD:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto G
	}
	ej = m.G16
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bD, ek)
	a = m.M
	if el != 0 {
		goto aL
	}
	c = 886
	goto a
G:
	bE = Fn11645(m, aC)
	a = m.M
	if bE != 0 {
		q = bE
		goto B
	}
	c = 886
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aJ:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto H
	}
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bG, ep)
	a = m.M
	if eq != 0 {
		goto aM
	}
	c = 887
	goto a
H:
	bH = Fn11645(m, aD)
	a = m.M
	if bH != 0 {
		y = bH
		goto F
	}
	c = 887
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	er = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[224])))
	if bI == 0 {
		goto aN
	}
	es = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[257])))
	et = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, bL, aE, et)
	a = m.M
	if O == 0 {
		goto aO
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		o = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bM + 1
	o = O
J:
	fn = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[258])))
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c5 == 0 {
		goto aP
	}
	fp = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, o, c4)
	a = m.M
	p = fp
aQ:
	if p != 0 {
		goto aR
	}
	c6 = 0
	E = o
	Y = 888
	Z = c6
	aa = c6
m:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto K
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if Z == 0 {
		g = Y
		e = aa
		goto b
	}
	ao = Y
	ap = Z
	aq = aa
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		g = ao
		e = aq
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = da
	if da == 0 {
		ar = ao
		as = ap
		at = aq
		goto g
	}
	g = ao
	e = aq
	goto b
aR:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fs = m.G21
	if fr == fs {
		goto aT
	}
	F = 0
	ab = p
	dh = b + 68
	di = -2147483648
aU:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dk = Fn11635(m, ab, dh, di)
	a = m.M
	if F == dj {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	if dk != 0 {
		h = dk
		goto c
	}
	c = 888
	goto a
aN:
	ex = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[248])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bL, aF, ey)
	a = m.M
	if P == 0 {
		goto aV
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		z = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bP + 1
	z = P
N:
	bS = Fn11801(m, i, z)
	a = m.M
	if 0 <= bS {
		goto aW
	}
	ah = 889
	A = z
	goto f
aO:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto O
	}
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bN, ev)
	a = m.M
	if ew != 0 {
		goto aX
	}
	c = 888
	goto a
O:
	bO = Fn11645(m, aE)
	a = m.M
	if bO != 0 {
		o = bO
		goto J
	}
	c = 888
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aV:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto P
	}
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bQ, eA)
	a = m.M
	if eB != 0 {
		goto aY
	}
	c = 889
	goto a
P:
	bR = Fn11645(m, aF)
	a = m.M
	if bR != 0 {
		z = bR
		goto N
	}
	c = 889
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if bS == 0 {
		goto aZ
	}
	bV = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[224])))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[259])))
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aG, eD)
	a = m.M
	if Q == 0 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		n = Q
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW + 1
	n = Q
R:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fm = m.G21
	if fl == fm {
		goto a1
	}
	X = n
	D = 0
	cW = b + 68
	cX = -2147483648
a2:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cZ = Fn11635(m, X, cW, cX)
	a = m.M
	if D == cY {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if cZ != 0 {
		h = cZ
		goto c
	}
	c = 890
	goto a
aZ:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[249])))
	C = Fn11624(m, eI)
	a = m.M
	if C != 0 {
		goto a3
	}
	c = 891
	goto a
a0:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto T
	}
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bX, eF)
	a = m.M
	if eG != 0 {
		goto a4
	}
	c = 890
	goto a
T:
	bY = Fn11645(m, aG)
	a = m.M
	if bY != 0 {
		n = bY
		goto R
	}
	c = 890
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a3:
	bZ = Fn11801(m, i, C)
	a = m.M
	if !(0 <= bZ) {
		ah = 891
		A = C
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if bZ == 0 {
		goto a5
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[260])))
	s = Fn11624(m, eK)
	a = m.M
	if s != 0 {
		goto a6
	}
	c = 892
	goto a
a5:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[250])))
	t = Fn11624(m, eS)
	a = m.M
	if t != 0 {
		goto a7
	}
	c = 894
	goto a
a6:
	eL = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[261])))
	eM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b3 == 0 {
		goto a8
	}
	eN = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, s, b2)
	a = m.M
	k = eN
a9:
	if k != 0 {
		goto ba
	}
	ac = 892
	ad = s
	ae = 0
	goto C
a8:
	eO = m.Env.PyObject_GetAttr(m, s, b2)
	a = m.M
	k = eO
	goto a9
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	eP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eQ = m.G21
	if eP == eQ {
		goto bb
	}
	R = k
	aJ = 0
	ca = b + 68
	cb = -2147483648
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	cc = Fn11635(m, R, ca, cb)
	a = m.M
	Fn11604(m, aJ)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if cc != 0 {
		h = cc
		goto c
	}
	c = 892
	goto a
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b6 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b6 + 1
bd:
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b7 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b7 + 1
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto X
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	R = aH
	aJ = aI
	ca = b + 64
	cb = 1
	goto bc
a7:
	eT = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[251])))
	eU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cg == 0 {
		goto bf
	}
	eV = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, t, cf)
	a = m.M
	l = eV
bg:
	if l != 0 {
		goto bh
	}
	ao = 894
	ap = t
	aq = 0
	goto aS
bf:
	eW = m.Env.PyObject_GetAttr(m, t, cf)
	a = m.M
	l = eW
	goto bg
bh:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G21
	if eX == eY {
		goto bi
	}
	S = l
	aM = 0
	cn = b + 68
	co = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	d = Fn11635(m, S, cn, co)
	a = m.M
	Fn11604(m, aM)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if d != 0 {
		goto bk
	}
	c = 894
	goto a
bi:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	S = aK
	aM = aL
	cn = b + 64
	co = 2
	goto bj
bk:
	eZ = m.G9
	if d == eZ {
		goto ab
	}
	e0 = m.G10
	if d == e0 {
		goto ab
	}
	e1 = m.G5
	if d != e1 {
		goto bn
	}
ab:
	e2 = m.G9
	cs = base.B2i32(d == e2)
bo:
	e3 = m.G1
	e4 = Fn11879(m, i)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[252])))
	f = Fn11862(m, e4, e5)
	a = m.M
	if cs == 0 {
		goto bp
	}
	if f != 0 {
		goto bq
	}
	g = 896
	e = d
	goto b
bn:
	cr = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cr {
		cs = cr
		goto bo
	}
	g = 895
	e = d
	goto b
bp:
	if f != 0 {
		goto br
	}
	g = 898
	e = d
	goto b
bq:
	e6 = m.G1
	aN = 0
	aO = 896
	an = m.Env.PyObject_Str(m, d)
	a = m.M
	if an == aN {
		E = f
		Y = aO
		Z = aN
		aa = d
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[262])))
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e9 = m.G27
	if e8 == e9 {
		u = an
		goto bs
	}
	ct = Fn11862(m, an, e7)
	a = m.M
	if ct == 0 {
		E = f
		Y = aO
		Z = aN
		aa = d
		goto m
	}
	u = ct
bs:
	aP = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	fd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cw = 25
	cx = 31
	cy = 2
	cz = 7
	T = Fn11863(m, b+64, 5, fd+fe+20, cv<<(uint(cw)%32)>>(uint(cx)%32)+int32(uint32(cv)>>(uint(cy)%32))&cz|(cu<<(uint(cw)%32)>>(uint(cx)%32)+int32(uint32(cu)>>(uint(cy)%32))&cz))
	a = m.M
	if T == 0 {
		E = f
		Y = aO
		Z = u
		aa = d
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	ff = m.G60
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	U = Fn11635(m, fg, b+60, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	cG = 896
	if U == 0 {
		g = cG
		e = d
		goto b
	}
	aQ = 0
	Fn11676(m, U, aQ, aQ, aQ)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		g = cG
		e = d
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cI
	cJ = 896
	if cI == 0 {
		ar = cJ
		as = U
		at = d
		goto g
	}
	g = cJ
	e = d
	goto b
br:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[253])))
	V = m.Env.PyUnicode_Concat(m, fi, f)
	a = m.M
	if V == 0 {
		ac = 898
		ad = f
		ae = d
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	fj = m.G60
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	W = Fn11635(m, fk, b+68, -2147483647)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	cO = 898
	if W == 0 {
		g = cO
		e = d
		goto b
	}
	aR = 0
	Fn11676(m, W, aR, aR, aR)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cP {
		g = cO
		e = d
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ
	cR = 898
	if cQ != 0 {
		g = cR
		e = d
		goto b
	}
	ar = cR
	as = W
	at = d
	goto g
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cS + 1
bt:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cT + 1
bu:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	X = aS
	D = aT
	cW = b + 64
	cX = 1
	goto a2
aP:
	fq = m.Env.PyObject_GetAttr(m, o, c4)
	a = m.M
	p = fq
	goto aQ
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dd + 1
bv:
	de = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = de + 1
bw:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	F = aV
	ab = aU
	dh = b + 64
	di = 1
	goto aU
aE:
	fw = m.Env.PyObject_GetAttr(m, q, dp)
	a = m.M
	r = fw
	goto aF
aH:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dv + 1
bx:
	dw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dw + 1
by:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	af = aW
	G = aX
	dz = b + 64
	dA = 2
	goto aI
}
