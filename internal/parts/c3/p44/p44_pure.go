//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p43"
	"unsafe"
)

func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 20052
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 20997
	kD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bB
	}
	eK = aX + 4790
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	if l2 < 2 {
		goto bD
	}
	eL = 3
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, aX+99579, b)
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
	Fn3334(m, kj+20038, 460, kj+2103)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 20052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2 + 20997
	nP = m.G15
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, c2+99579, b+32)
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
	Fn3334(m, jL+20038, jr, jL+2103)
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
	ko = Fn3419(m, l3, l1+l2<<2, b+64, b+96, l2, da, kn+20052, et)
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
	eK = aX + 5543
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
	nb = m.G23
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
	j = Fn3320(m, bk, ib, ic)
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
	ne = m.G31
	if ii == ne {
		goto ca
	}
	nf = m.G32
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
	nl = m.G31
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
	nu = m.G23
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
	u = Fn3320(m, ar, cB, cC)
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
	lH = m.G15
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	aF = Fn3320(m, lI, b+68, -2147483647)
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
	Fn3367(m, aF, aG, aG, aG)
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
	k3 = m.G23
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
	k = Fn3320(m, a0, e7, e8)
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
	k5 = m.G31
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
	kP = m.G18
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
	dk = Fn3337(m, dj)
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
	lb = m.G15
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
	ld = Fn3428(m, ad, J)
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
	Fn3334(m, fA+20038, 475, fA+2103)
	a = m.M
	Fn3429(m, bJ, b+116, b+124, b+120)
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
	Fn3357(m, ln, lo, lp, lq)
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
	kZ = m.G18
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, e2, k0)
	a = m.M
	if k1 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	dp = Fn3337(m, do)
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
	lj = m.G21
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
	lu = m.G14
	if lt == lu {
		aB = bR
		goto cN
	}
	fE = Fn3442(m, bR, ls)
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
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	a2 = Fn3320(m, ly, b+68, -2147483647)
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
	Fn3367(m, a2, a3, a3, lz)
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
	lL = m.G26
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	aH = Fn3320(m, lM, b+68, -2147483647)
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
	Fn3367(m, aH, aI, aI, aI)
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
	r = Fn3426(m, e, -1, 1)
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
	lN = m.G34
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
	lX = m.G34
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
	mg = m.G23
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
	v = Fn3320(m, a6, gi, gj)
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
	mn = m.G26
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aM = Fn3320(m, mo, b+68, -2147483647)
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
	Fn3367(m, aM, aN, aN, aN)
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
	lQ = m.G12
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
	l8 = m.G26
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aJ = Fn3320(m, l9, b+68, -2147483647)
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
	Fn3367(m, aJ, aK, aK, aK)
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
	l5 = Fn3425(m, l4)
	a = m.M
	dz = l5
	goto aX
cS:
	lY = m.G12
	if f5 != lY {
		goto aT
	}
	if g == a4 {
		goto af
	}
	lZ = Fn3491(m, g, a4)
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
	mc = m.G18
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
	dB = Fn3337(m, dA)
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
	mr = m.G18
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
	dE = Fn3337(m, dD)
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
	mA = m.G23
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
	mC = Fn3320(m, a9, gO, gP)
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
	mD = m.G31
	if gU == mD {
		goto df
	}
	mE = m.G32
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
	mI = m.G31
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
	mP = m.G23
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
	aP = Fn3320(m, ah, cg, cf)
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
	mw = m.G18
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gH, mx)
	a = m.M
	if my == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gI = Fn3337(m, dF)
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
	mK = m.G27
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = Fn3356(m, g5, mL)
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
	mR = m.G23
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
	mV = Fn3320(m, ai, ck, cj)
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
	aQ = Fn3460(m, aP, g, 0)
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
		mY = Fn3481(m, z, aj)
		a = m.M
		D = mY
		goto bg
	}
dE:
	mZ = Fn3482(m, z, aj)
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
	m5 = m.G18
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
	d0 = Fn3337(m, dZ)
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
	nn = m.G27
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn3356(m, iu, no)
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
	nv = m.G34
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
	nz = m.G12
	if iO != nz {
		goto dP
	}
	nA = Fn3497(m, u, F)
	a = m.M
	Z = nA
	goto at
dN:
	ny = Fn3496(m, u)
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
	nD = m.G23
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
	aa = Fn3320(m, bp, iY, iX)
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
		nG = Fn3481(m, z, aa)
		a = m.M
		G = nG
		goto bu
	}
dV:
	nH = Fn3482(m, z, aa)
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
func Fn4643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, j7, b, dK, j8, j9, dL, dM, bv, dN, ka, dO, bw, dP, dQ, aL int32
	var kb, kc, kd, ke, ct, dR, dS, dT, kf, kg, kh, aM, dU, bx, dV, by int32
	var t, ki, cu, ao, aN, dW, kj, kk, dX, dY, i, j, cv, c, C, dZ int32
	var d0, kl, cw, km, aO, d1, d2, kn, ko, kp, d3, E, d4, kq, cx, kr int32
	var aP, d5, d6, ks, kt, ku, d7, ap, kv, kw, bz, cy, d8, d9, ea, eb int32
	var ec, ed, aQ, ee, kx, ky, u, bA, ef, eg, eh, ei, ej, ek, bB, cz int32
	var el, kz, kA, em, en, eo, bC, kB, ep, kC, cA, bD, bE, bF, eq, f int32
	var bG, aR, er, es, et, cB, eu, ev, ag, n, D, F, o, p, q, r int32
	var s, kD, kE, ew, kF, cC, ex, cD, ey, cE, ez, cF, eA, eB, kG, kH int32
	var kI, cG, eC, eD, bH, kJ, eE, eF, kK, kL, bI, eG, eH, eI, eJ, kM int32
	var cH, kN, aS, eK, eL, kO, kP, kQ, eM, cI, cJ, kR, kS, J, aT, kT int32
	var kU, aq, aU, eN, eO, cK, cL, eP, eQ, ah, aV, bJ, bK, kV, kW, aW int32
	var eR, eS, cM, bL, eT, eU, ac, eV, kX, eW, cN, kY, kZ, k0, eX, eY int32
	var k1, k2, ar, eZ, e0, e1, e2, e3, e4, as, e5, e6, e7, e8, e9, ai int32
	var k3, bM, aj, at, bN, fa, fb, fc, bO, fd, fe, ff, bP, fg, fh, fi int32
	var K, cO, k4, fj, fk, fl, cP, fm, aX, fn, cQ, fo, au, av, cR, k5 int32
	var aw, k6, cS, k7, fp, k8, cT, k9, la, lb, lc, ld, le, lf, lg, aY int32
	var lh, fq, fr, li, lj, lk, fs, ll, ft, L, lm, fu, ln, lo, fv, fw int32
	var fx, bQ, fy, fz, fA, fB, fC, fD, ax, bR, bS, lp, lq, bT, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, ay, az, cU, e, aZ, fN, fO, fP, lr int32
	var ls, fQ, fR, cV, fS, lt, cW, cX, fT, lu, cY, cZ, fU, lv, c0, c1 int32
	var fV, lw, fW, c2, fX, fY, a0, lx, ly, lz, lA, c3, fZ, f0, f1, lB int32
	var lC, lD, bU, f2, bV, f3, c4, f4, c5, f5, c6, f6, k, f7, lE, lF int32
	var aA, a1, f8, lG, ad, lH, f9, lI, ga, lJ, gb, lK, lL, gc, gd, v int32
	var w, ge, gf, gg, gh, ak, gi, gj, gk, aB, gl, gm, gn, al, gp, gq int32
	var lM, gr, lN, gs, gt, N, lO, c7, am, lP, gu, c8, gv, c9, gw, lQ int32
	var gx, gy, gz, lR, da, lS, a2, gA, gB, lT, lU, lV, lW, db, lX, ae int32
	var lY, lZ, bW, bX, gC, gD, gE, gF, gG, gH, gI, gJ, d, bY, gK, gL int32
	var dc, gM, gN, l4, l5, gO, l6, gP, l7, gQ, l8, dd, l9, a3, de, gR int32
	var gS, ma, mb, mc, bZ, md, a4, b0, gT, gU, me, mf, a5, gV, gW, gX int32
	var gY, gZ, g0, g1, mg, mh, a6, g2, g3, g4, g5, g6, mi, mj, a7, g7 int32
	var g8, g9, ha, mk, aC, ml, df, mm, hb, mn, dg, mo, mp, mq, mr, ms int32
	var mt, mu, mv, a8, mw, hc, hd, mx, my, mz, he, mA, hf, G, hg, hh int32
	var hi, hj, hk, hl, b1, mB, b2, b3, hm, hn, ho, hp, hq, hr, dh, a9 int32
	var ba, b4, hs, ht, l, b5, af, di, hu, aD, hv, aE, hw, O, g, hx int32
	var mC, dj, mD, bb, hy, hz, mE, mF, mG, hA, h, mH, mI, mJ, mK, hB int32
	var mL, hC, dk, hD, dl, dm, hE, hF, dn, hG, mM, bc, hH, do, dp, hI int32
	var mN, hJ, dq, aF, mO, mP, mQ, b6, dr, hK, ds, hL, mR, hM, dt, hN int32
	var mS, hO, bd, du, mT, b7, hP, hQ, mU, mV, b8, hR, hS, hT, hU, hV int32
	var hW, dv, hX, x, hY, hZ, h0, mW, aG, mX, dw, mY, h1, mZ, dx, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, be, m8, h2, h3, m9, na, nb, h4, nc int32
	var h5, P, h6, h7, h8, b9, h9, nd, ne, nf, ia, ib, ng, nh, ca, ic int32
	var id, ie, ig, ih, ii, cb, ij, ik, il, cc, im, in, io, cd, ip, iq int32
	var ir, ce, ni, is, cf, cg, it, iu, iv, iw, ix, iy, ch, bf, iz, Q int32
	var dy, nj, iA, iB, dz, iC, bg, iD, dA, iE, iF, bh, bi, iG, iH, iI int32
	var ci, iJ, iK, iL, iM, iN, iO, aH, cj, ck, nk, nl, cl, iP, iQ, iR int32
	var iS, iT, iU, dB, cm, iV, cn, nm, co, cp, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bj, aI, bk, i4, i5, i6, nn, no, np, nq, nr, dC, dD, dE int32
	var dF, i7, i8, i9, ja, jb, jc, jd, je, jf, dG, dH, dI, jg, jh, ji int32
	var jj, jk, jl, an, jm, jn, jo, jp, ns, jq, jr, nt, nu, nv, aJ, aK int32
	var dJ, js, jt, ju, jv, jw, H, R, S, T, U, V, y, z, A, B int32
	var W, X, Y, Z, aa, ab, cq, jx, jy, jz, jA, jB, jC, jD, jE, cr int32
	var jF, jG, cs, jH, jI, jJ, jK, jL, bl, bm, bn, bo, jM, bp, bq, br int32
	var bs, bt, bu, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6 int32
	_, _, _, _, _, _, _, _, _ = ke, kh, lq, lA, lD, mV, nl, nr, nv
	I = 0
	j7 = m.G0
	b = j7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = m.G32
	if dK == j8 {
		goto bM
	}
	j9 = m.G31
	if dK != j9 {
		goto bN
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dL != 2 {
		aL = dL
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dN {
		dO = dM
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dN + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = ka
bO:
	bw = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dP {
		i = bv
		j = bw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dP + 1
	i = bv
	j = bw
b:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	c = m.Env.PyList_New(m, cv)
	a = m.M
	if c != 0 {
		goto bP
	}
	C = 0
	R = C
	S = C
	T = i
	U = j
	V = 858
	y = cv
	z = C
	A = C
	B = C
	W = C
	X = C
	Y = C
	Z = C
	aa = C
	ab = C
a:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cq == 0 {
		goto t
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jx {
		goto t
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jy
	if jy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto u
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jB {
		goto v
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jC
	if jC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto w
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cr == 0 {
		goto x
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jF {
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jG
	if jG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == 0 {
		goto y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jH {
		goto y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jI
	if jI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jJ {
		goto z
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jK
	if jK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	jL = m.G1
	Fn4474(m, jL+37456, V, jL+858)
	a = m.M
	bl = R
	bm = S
	bn = T
	bo = U
	jM = 0
	bp = W
	bq = X
	br = Y
	bs = Z
	bt = aa
	bu = ab
bQ:
	if bn == 0 {
		goto A
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jN {
		goto A
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jO
	if jO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bo == 0 {
		goto B
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jP {
		goto B
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jQ
	if jQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
B:
	if bp == 0 {
		goto C
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jR {
		goto C
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jS
	if jS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
C:
	if bm == 0 {
		goto D
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jT {
		goto D
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU
	if jU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jV {
		goto E
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jW
	if jW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jX {
		goto F
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jY
	if jY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bs == 0 {
		goto G
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jZ {
		goto G
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j0
	if j0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if br == 0 {
		goto H
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < j1 {
		goto H
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = j2
	if j2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bq == 0 {
		goto I
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < j3 {
		goto I
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = j4
	if j4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
I:
	if bl == 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j5 {
		goto J
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j6
	if j6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	m.G0 = b + 160
	return jM
aM:
	H = 0
	R = H
	S = H
	T = H
	U = H
	V = js
	y = jt
	z = ju
	A = jv
	B = jw
	W = H
	X = H
	Y = H
	Z = H
	aa = H
	ab = H
	goto a
c:
	dJ = 0
	js = aJ
	jt = aK
	ju = dJ
	jv = dJ
	jw = dJ
	goto aM
aN:
	jn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jn {
		goto aO
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jo
	if jo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	jp = 0
	ns = Fn4577(m)
	a = m.M
	if ns != 0 {
		aJ = by
		aK = jp
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jm
	jq = m.G1
	if ao != 0 {
		goto bR
	}
	jr = 20997
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq + jr
	nt = m.G26
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, jq+42843, b+80)
	a = m.M
	aJ = by
	aK = jp
	goto c
bN:
	by = 857
	t = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if t != 0 {
		goto bT
	}
	aJ = by
	aK = 0
	goto c
bU:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU + 1
bV:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dV {
		i = aM
		j = bx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
	i = aM
	j = bx
	goto b
aL:
	if aL < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kb = m.G1
	kc = m.G26
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, kb+99663, b+48)
	a = m.M
	aJ = 857
	aK = 0
	goto c
bM:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dQ == 2 {
		goto bU
	}
	aL = dQ
	goto aL
bW:
	ct = 0
	dR = 857
	if aL < ct {
		aJ = dR
		aK = ct
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dS = m.G1
	if aL == 1 {
		goto bX
	}
	dT = 20997
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	kf = m.G26
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dS+42843, b+64)
	a = m.M
	aJ = dR
	aK = ct
	goto c
bX:
	dT = 100125
	goto bY
bT:
	ki = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	ao = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	if ao == 0 {
		jm = 0
		goto aN
	}
	aN = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aN == 0 {
		jm = 1
		goto aN
	}
	dW = 0
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kk = Fn4576(m, kj, 2)
	a = m.M
	if !(dW <= kk) {
		js = by
		jt = aN
		ju = t
		jv = dW
		jw = 0
		goto aM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		i = ao
		j = aN
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		i = ao
		j = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = ao
	j = aN
	goto b
bP:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	d0 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[19])))
	cw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[20])))
	km = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cw, km)
	a = m.M
	if aO == dZ {
		goto bZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		E = aO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	E = aO
aP:
	d4 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[19])))
	cx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[21])))
	kr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kq, cx, kr)
	a = m.M
	if aP == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		ap = aP
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d5 + 1
	ap = aP
aQ:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G23
	if kv == kw {
		goto b1
	}
	ec = 0
	ed = b + 96 | 4
	aQ = E
	ee = -2147483644
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ky
	u = Fn4480(m, aQ, ed, ee)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		goto aS
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ek
	if ek != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	bB = 859
	cz = 0
	if u != 0 {
		goto b3
	}
	dG = bB
	dH = 0
	dI = cz
aT:
	jg = 0
	jh = dG
	ji = dH
	jj = jg
	jk = dI
	jl = jg
b4:
	an = 0
	R = an
	S = an
	T = i
	U = j
	V = jh
	y = ji
	z = jj
	A = jk
	B = jl
	W = c
	X = an
	Y = an
	Z = an
	aa = an
	ab = an
	goto a
aU:
	jf = 0
	dG = 859
	dH = jf
	dI = jf
	goto aT
bZ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto b5
	}
	kn = m.G18
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, d2, ko)
	a = m.M
	if kp == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	d3 = Fn4498(m, cw)
	a = m.M
	if d3 == 0 {
		goto aU
	}
	E = d3
	goto aP
aV:
	jh = jb
	ji = jc
	jj = jd
	jk = je
	jl = 0
	goto b4
aW:
	ja = 0
	jb = 859
	jc = ja
	jd = E
	je = ja
	goto aV
b0:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b6
	}
	ks = m.G18
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, d6, kt)
	a = m.M
	if ku == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	d7 = Fn4498(m, cx)
	a = m.M
	if d7 == 0 {
		goto aW
	}
	ap = d7
	goto aQ
b1:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d8 + 1
b7:
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d9 + 1
b8:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	ec = bz
	ed = b + 96
	aQ = cy
	ee = 5
	goto b2
b3:
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kz = m.G31
	if el == kz {
		goto b9
	}
	kA = m.G32
	if el != kA {
		goto ca
	}
b9:
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	if em <= 1073741823 {
		goto cb
	}
	f = u
	bG = 0
	aR = 0
L:
	er = m.G5
	es = m.G10
	et = m.G9
	cB = base.B2i32(l3 == et)
	eu = cB | (base.B2i32(l3 == es) | base.B2i32(l3 == er))
	ev = base.B2i32(l2 == et)
	ag = 0
	n = ag
	D = ag
	F = bG
	o = ag
	p = ag
	q = ag
	r = ag
	s = ag
n:
	if aR != 0 {
		goto cc
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kE = m.G31
	ew = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kD != kE {
		goto cd
	}
	if ew <= F {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(kF+F<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ex < 1073741824 {
		cE = cC
		ez = ex
		goto aY
	}
	cF = cC
aZ:
	e = cF
	aZ = F + 1
ce:
	if D == 0 {
		goto M
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lr = m.G32
	if fP == lr {
		goto cf
	}
	ls = m.G31
	if fP != ls {
		goto cg
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fQ != 5 {
		a0 = fQ
		goto a0
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fS {
		cW = fR
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fS + 1
	lt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = lt
ch:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fT {
		cY = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fT + 1
	lu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = lu
ci:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fU {
		c0 = cY
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fU + 1
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c0 = lv
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fV {
		fW = c0
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fV + 1
	lw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fW = lw
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(fW)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fX {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fX + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	v = cV
	w = cX
e:
	if s == 0 {
		goto N
	}
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto N
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if q == 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gj
	if gj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gk
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == gk {
		goto Q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gl {
		goto Q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gm
	if gm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gn
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if o == gn {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lM = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < gr {
		goto cm
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = gr + 1
cm:
	if n == 0 {
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(N)+92))
	c7 = lO
cn:
	am = *(*int32)(unsafe.Add(a, uint32(c7)))
	if am == 0 {
		goto co
	}
	lP = m.G5
	if am != lP {
		goto cp
	}
co:
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gu != 0 {
		c7 = gu
		goto cn
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	gx = c8
cq:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
	gz = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[19])))
	da = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[23])))
	lS = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, da, lS)
	a = m.M
	if a2 == gy {
		goto cr
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gA {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	ae = a2
ct:
	lY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lZ = m.G23
	if lY == lZ {
		goto cu
	}
	gG = ae
	gH = 0
	gI = -2147483645
	gJ = b + 96 | 4
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	d = Fn4480(m, gG, gJ, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bY == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a1:
	l4 = m.G5
	if d == 0 {
		dh = l4
		goto U
	}
	l5 = m.G5
	gO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gO {
		goto a2
	}
	l6 = m.G5
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = gP
	if gP != 0 {
		goto a2
	}
	l7 = m.G5
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
a2:
	gQ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[19])))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[24])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dd, l9)
	a = m.M
	if a3 == 0 {
		goto cw
	}
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		a4 = a3
		b0 = de
		goto a3
	}
	gR = de + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	a4 = a3
	b0 = gR
a3:
	if 1073741823 < b0 {
		goto a4
	}
	gT = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if l1 == a4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gU {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gU + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a5 = m.Env.PyObject_VectorcallMethod(m, mf, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a5 != 0 {
		goto cy
	}
	a9 = d
	ba = 865
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b4 == 0 {
		goto V
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hs {
		goto V
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ht
	if ht != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
V:
	l = a9
	b5 = ba
a7:
	af = *(*int32)(unsafe.Add(a, uint32(N)+88))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if af != 0 {
		goto cz
	}
	hu = 0
	O = hu
	g = hu
W:
	hx = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[19])))
	dj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[26])))
	mD = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dj, mD)
	a = m.M
	if bb == 0 {
		goto cA
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hy {
		h = bb
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hy + 1
	h = bb
a8:
	if g == h {
		b7 = 1
		goto X
	}
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto Y
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mJ&64 == 0 {
		goto Y
	}
	mK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < hB {
		goto a9
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if mL&64 == 0 {
		goto a9
	}
	hC = 1
	if g == h {
		bc = hC
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dk == 0 {
		goto cB
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if 1 <= hD {
		goto cC
	}
	hH = 0
cD:
	b7 = hH
X:
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if af == 0 {
		goto bb
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if mU == O {
		goto bb
	}
	mV = m.Env.PyException_SetTraceback(m, af, O)
	a = m.M
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if b8 == 0 {
		goto Z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hR {
		goto Z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hS
	if hS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Z:
	if g == 0 {
		goto aa
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto aa
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	hV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hV {
		goto ab
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hW
	if hW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dv
	if b7 != 0 {
		goto cE
	}
	cm = b5
ac:
	iV = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(iV)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(iV))) = nm
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cn == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ad:
	if cp == 0 {
		goto ae
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iY {
		goto ae
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iZ
	if iZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ae:
	i0 = 0
	if co == i0 {
		goto af
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i1 {
		goto af
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i2
	if i2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
af:
	i3 = 0
	R = l
	S = e
	T = i
	U = j
	V = cm
	y = i0
	z = f
	A = i3
	B = i3
	W = c
	X = al
	Y = aB
	Z = ak
	aa = w
	ab = v
	goto a
bc:
	if 1073741823 < cA {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	eq = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = bD
	bG = bE
	aR = bF
	goto L
ca:
	bC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bC == 0 {
		dG = bB
		dH = u
		dI = cz
		goto aT
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if ep == 0 {
		jb = bB
		jc = u
		jd = bC
		je = cz
		goto aV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = kC
	bD = bC
	bE = -1
	bF = ep
	goto bc
cb:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = en
	eo = 0
	cA = en
	bD = u
	bE = eo
	bF = eo
	goto bc
bd:
	R = n
	S = e
	T = i
	U = j
	V = i7
	y = i8
	z = f
	A = i9
	B = 0
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
ag:
	i7 = dE
	i8 = dF
	i9 = 0
	goto bd
ah:
	R = n
	S = e
	T = i
	U = j
	V = 860
	y = a1
	z = f
	A = dD
	B = dC
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
g:
	i4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i4 {
		goto be
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i5
	if i5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	i6 = 0
	nn = Fn4577(m)
	a = m.M
	if nn != 0 {
		dC = i6
		dD = aI
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	no = m.G1
	np = m.G26
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, no+42843, b+32)
	a = m.M
	dC = i6
	dD = aI
	goto ah
cF:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(iz)))
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(iz))) = dy
	if Q == dy {
		goto cG
	}
	nj = m.G5
	if Q != nj {
		goto cH
	}
cG:
	if Q == 0 {
		goto ai
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto ai
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	iE = 0
	iF = dy
	bh = iE
	bi = iE
cI:
	Fn4475(m, bf, b+132, b+128, b+124)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto bf
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iF
	if ci == 0 {
		goto aj
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		goto aj
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iK
	if iK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aj:
	if bi == 0 {
		goto ak
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iL {
		goto ak
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iM
	if iM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ak:
	if bh == 0 {
		goto al
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iN {
		goto al
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iO
	if iO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ck == 0 {
		goto bg
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if nk == aH {
		goto bg
	}
	nl = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = ck
	if cl == 0 {
		goto am
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iP {
		goto am
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iQ
	if iQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
am:
	if cj == 0 {
		goto an
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iR {
		goto an
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iS
	if iS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
an:
	if aH == 0 {
		goto ao
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto ao
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	cm = ch
	goto ac
o:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto bh
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	bH = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch kJ + 1 {
	case 0:
		R = n
		S = D
		T = i
		U = j
		V = 880
		y = bH
		z = bH
		A = bH
		B = bH
		W = c
		X = o
		Y = p
		Z = q
		aa = r
		ab = s
		goto a
	case 1:
		goto cJ
	default:
	}
	if eu != 0 {
		eF = cB
		goto bi
	}
	eE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= eE {
		eF = eE
		goto bi
	}
	ai = 882
d:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bM = ai
	aj = k3
ap:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	if aj == bN {
		goto aq
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fc
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO == fc {
		goto ar
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fd {
		goto ar
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fe
	if fe != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ar:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ff
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == ff {
		goto as
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto as
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
as:
	fi = *(*int32)(unsafe.Add(a, uint32(at)+92))
	K = *(*int32)(unsafe.Add(a, uint32(fi)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(fi))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	if K == cO {
		goto cK
	}
	k4 = m.G5
	if K != k4 {
		goto cL
	}
cK:
	fj = 0
	if K == fj {
		goto at
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto at
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	fo = 0
	au = fo
	av = fo
	cR = fj
cM:
	Fn4475(m, at, b+136, b+140, b+144)
	a = m.M
	k5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[27])))
	if aw == 0 {
		goto bj
	}
	k6 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[28])))
	if cS == 4 {
		goto cN
	}
	switch cS + -128 {
	case 0:
		goto cO
	case 1:
		goto bj
	case 2:
		goto cP
	default:
	}
	switch cS + -1 {
	case 0:
		goto cQ
	default:
	case 2:
		goto cR
	}
bj:
	lg = m.G0
	aY = lg - 16
	m.G0 = aY
	lh = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[29])))
	if fq != 0 {
		fs = fq
		goto cS
	}
	fr = 0
	li = Fn4646(m)
	a = m.M
	if li < fr {
		ft = fr
		goto cT
	}
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[29])))
	fs = lk
cS:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	ll = Fn4480(m, fs, aY+12, -2147483647)
	a = m.M
	ft = ll
cT:
	m.G0 = aY + 16
	L = ft
h:
	if L != 0 {
		goto cU
	}
	Fn4476(m, at, av, cR, au)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4460(m, lm)
	a = m.M
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fu
	ln = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4460(m, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fu
	lo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4460(m, lo)
	a = m.M
	fL = 887
cV:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fM
	ay = fL
	az = fM
i:
	cU = 0
	R = n
	S = D
	T = i
	U = j
	V = ay
	y = az
	z = cU
	A = cU
	B = cU
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
cc:
	eA = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if eA != 0 {
		e = eA
		aZ = F
		goto ce
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto o
	}
	kG = m.G27
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn4550(m, eB, kH)
	a = m.M
	if kI != 0 {
		goto cW
	}
	cG = 0
	R = n
	S = D
	T = i
	U = j
	V = bB
	y = cG
	z = f
	A = cG
	B = cG
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cE))) = ez + 1
	cF = cE
	goto aZ
cd:
	if ew <= F {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ey {
		cF = cD
		goto aZ
	}
	cE = cD
	ez = ey
	goto aY
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bk:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	ai = e8
	goto d
au:
	Fn4573(m, as, 0)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if e5 <= 1073741823 {
		goto cX
	}
	ai = 883
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eV = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kX
	eW = b + 100
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	if cN != kY {
		goto cY
	}
	eX = 24
cZ:
	eY = *(*int32)(unsafe.Add(a, uint32(ac+eX)))
	if eY == 0 {
		goto bm
	}
	k1 = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, eW, -2147483646, 0)
	a = m.M
	ar = k1
c0:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e0 {
		goto bn
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e1
	if e1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto c1
	}
	bM = 884
	aj = eZ
	goto ap
cJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[26])))
	J = Fn4477(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	aT = 889
	if J == cJ {
		ay = aT
		az = cJ
		goto i
	}
	kT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kU = m.G23
	if kT == kU {
		goto c2
	}
	ah = J
	aV = 0
	bJ = b + 100
	bK = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aW = Fn4480(m, ah, bJ, bK)
	a = m.M
	Fn4460(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto bo
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cM
	if aW == cM {
		ay = aT
		az = cM
		goto i
	}
	bL = 0
	Fn4573(m, aW, bL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		ay = aT
		az = bL
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		ay = aT
		az = bL
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = aT
	az = bL
	goto i
bi:
	if eF != 0 {
		goto c3
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kK == 0 {
		goto c4
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(kL)))
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		as = bI
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
	as = bI
	goto au
c3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[19])))
	cH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	kN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cH, kN)
	a = m.M
	if aS == eI {
		goto c5
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	ac = aS
	goto bl
c4:
	eH = Fn4644(m, c)
	a = m.M
	if eH != 0 {
		as = eH
		goto au
	}
	ai = 883
	goto d
c5:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bp
	}
	kO = m.G18
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, eL, kP)
	a = m.M
	if kQ != 0 {
		goto c7
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	bM = 884
	aj = eM
	goto ap
bp:
	cI = Fn4498(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	if cI != 0 {
		ac = cI
		goto bl
	}
	bM = 884
	aj = 0
	goto ap
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
c2:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN + 1
c8:
	eO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eO {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eO + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	cK = 2
	cL = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ah = aq
	aV = aU
	bJ = cL
	bK = cK
	goto av
bm:
	k2 = m.Env.PyObject_VectorcallDict(m, ac, eW, int32(-2147483646), int32(0))
	a = m.M
	ar = k2
	goto c0
cY:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+85)))
	if kZ&8 == 0 {
		goto bm
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	eX = k0
	goto cZ
c1:
	Fn4573(m, ar, 0)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(e2 <= 1073741823) {
		ai = 884
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3
	e4 = 884
	if e3 != 0 {
		ai = e4
		goto d
	}
	e8 = e4
	e9 = ar
	goto bk
cX:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e6
	e7 = 883
	if e6 != 0 {
		ai = e7
		goto d
	}
	e8 = e7
	e9 = as
	goto bk
cL:
	cP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fm + 1
da:
	aX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aX != 0 {
		goto db
	}
	cQ = 0
bq:
	au = cQ
	av = cP
	cR = K
	goto cM
db:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		cQ = aX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fn + 1
	cQ = aX
	goto bq
cQ:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[34])))
	lf = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, le)
	a = m.M
	L = lf
	goto h
cR:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[34])))
	lc = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, lb, 0)
	a = m.M
	L = lc
	goto h
cP:
	cT = 0
	k9 = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cT, cT, cT)
	a = m.M
	L = k9
	goto h
cO:
	fp = 0
	k8 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, fp)
	a = m.M
	L = k8
	goto h
cN:
	k7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	L = k7
	goto h
cU:
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto br
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	fx = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cR
	if bQ == 0 {
		goto aw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aw:
	if av == 0 {
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		goto ax
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if au == 0 {
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		goto bs
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if lp == ax {
		goto bs
	}
	lq = m.Env.PyException_SetTraceback(m, bS, ax)
	a = m.M
bs:
	bT = *(*int32)(unsafe.Add(a, uint32(at)+88))
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = bS
	if bT == 0 {
		goto az
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fE {
		goto az
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fF
	if fF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
az:
	if bR == 0 {
		goto aA
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aA:
	if ax == 0 {
		goto aB
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fK
	fL = bM
	goto cV
cg:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto dc
	}
	f7 = 0
	i7 = 860
	i8 = f7
	i9 = f7
	goto bd
dd:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f2 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f2 + 1
de:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3 + 1
df:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f4 + 1
dg:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f5 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f5 + 1
dh:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	f6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f6 {
		v = bU
		w = bV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f6 + 1
	v = bU
	w = bV
	goto e
a0:
	if a0 < 6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	lx = m.G1
	ly = m.G26
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, lx+99663, b)
	a = m.M
	dE = 860
	dF = 0
	goto ag
cf:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fY == 5 {
		goto dd
	}
	a0 = fY
	goto a0
di:
	c3 = 0
	fZ = 860
	if a0 < c3 {
		dE = fZ
		dF = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	f0 = m.G1
	if a0 == 1 {
		goto dj
	}
	f1 = 20997
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0 + f1
	lB = m.G26
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, f0+42843, b+16)
	a = m.M
	dE = fZ
	dF = c3
	goto ag
dj:
	f1 = 100125
	goto dk
dc:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(lF)+112))
	a1 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a1 == 0 {
		f8 = 0
		bj = lE + 20997
		aI = f8
		bk = f8
		goto g
	}
	lG = m.G1
	ad = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ad == 0 {
		bj = lG + 100125
		aI = 0
		bk = 1
		goto g
	}
	lH = m.G1
	f9 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if f9 == 0 {
		bj = lH + 20997
		aI = ad
		bk = 2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f9
	lI = m.G1
	ga = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ga == 0 {
		bj = lI + 20997
		aI = ad
		bk = 3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ga
	lJ = m.G1
	gb = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if gb == 0 {
		bj = lJ + 20997
		aI = ad
		bk = 4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	lK = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	lL = Fn4576(m, lK, 5)
	a = m.M
	if lL < 0 {
		dC = k
		dD = ad
		goto ah
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		v = a1
		w = ad
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		v = a1
		w = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = a1
	w = ad
	goto e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	gv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gv {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gv + 1
dl:
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gw + 1
dm:
	lQ = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	gx = lQ
	goto cq
U:
	a9 = dh
	ba = 863
	goto p
cr:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto dn
	}
	lT = m.G18
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.G5
	lW = m.Env.PyErr_GivenExceptionMatches(m, gB, lU)
	a = m.M
	if lW == 0 {
		dh = lV
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	db = Fn4498(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	lX = m.G5
	if db == 0 {
		dh = lX
		goto U
	}
	ae = db
	goto ct
cu:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
do:
	gD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gD + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto bt
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	gG = bX
	gH = bW
	gI = 4
	gJ = b + 96
	goto cv
bu:
	l = d
	b5 = 864
	goto a7
cw:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto bv
	}
	ma = m.G18
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, gS, mb)
	a = m.M
	if mc != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bu
bv:
	bZ = Fn4498(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bZ
	if bZ == 0 {
		goto bu
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)))
	a4 = bZ
	b0 = md
	goto a3
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
a5:
	if ev|(base.B2i32(l2 == es)|base.B2i32(l2 == er)) != 0 {
		g0 = ev
		goto bw
	}
	gZ = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto bw
	}
	a9 = d
	ba = 866
	goto p
cy:
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto bx
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gY
	if gY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto a5
bw:
	if g0 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a6 = m.Env.PyObject_VectorcallMethod(m, mh, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto by
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a6 != 0 {
		goto ds
	}
	a9 = d
	ba = 867
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g6 + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a7 = m.Env.PyObject_VectorcallMethod(m, mj, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto bz
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g8
	if g8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a7 != 0 {
		goto du
	}
	a9 = d
	ba = 868
	goto p
ds:
	g4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto q
du:
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto bA
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bA:
	mk = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[27])))
	if aC == 0 {
		goto bB
	}
	ml = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[28])))
	if df == 4 {
		goto dv
	}
	switch df + -128 {
	case 0:
		goto dw
	case 1:
		goto bB
	case 2:
		goto dx
	default:
	}
	switch df + -1 {
	case 0:
		goto dy
	default:
	case 2:
		goto dz
	}
bB:
	mv = m.G0
	a8 = mv - 16
	m.G0 = a8
	mw = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[29])))
	if hc != 0 {
		he = hc
		goto dA
	}
	hd = 0
	mx = Fn4646(m)
	a = m.M
	if mx < hd {
		hf = hd
		goto dB
	}
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[29])))
	he = mz
dA:
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	mA = Fn4480(m, he, a8+12, -2147483647)
	a = m.M
	hf = mA
dB:
	m.G0 = a8 + 16
	G = hf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G != 0 {
		goto dC
	}
	l = d
	b5 = 870
	goto a7
dy:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[34])))
	mu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, mt)
	a = m.M
	G = mu
	goto j
dz:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[34])))
	mr = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, mq, 0)
	a = m.M
	G = mr
	goto j
dx:
	dg = 0
	mo = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dg, dg, dg)
	a = m.M
	G = mo
	goto j
dw:
	hb = 0
	mn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, hb, hb)
	a = m.M
	G = mn
	goto j
dv:
	mm = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	G = mm
	goto j
dC:
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hi {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hi + 1
dD:
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto bD
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bD:
	hl = *(*int32)(unsafe.Add(a, uint32(N)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(hl)))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(hl))) = mB
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b1 == 0 {
		goto aC
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aC:
	if b3 == 0 {
		goto aD
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ho {
		goto aD
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hp
	if hp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aD:
	if b2 == 0 {
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	bl = d
	bm = e
	bn = i
	bo = j
	jM = d
	bp = c
	bq = al
	br = aB
	bs = ak
	bt = w
	bu = v
	goto bQ
cz:
	aD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hv + 1
dE:
	aE = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	if aE == 0 {
		O = 0
		g = aD
		goto W
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hw {
		O = aE
		g = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hw + 1
	O = aE
	g = aD
	goto W
cA:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto bE
	}
	mE = m.G18
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, hz, mF)
	a = m.M
	if mG != 0 {
		goto dF
	}
	cm = 873
	goto ac
bE:
	hA = Fn4498(m, dj)
	a = m.M
	if hA != 0 {
		h = hA
		goto a8
	}
	cm = 873
	goto ac
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
Y:
	mT = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	b7 = mT
	goto X
a9:
	if hB&67108864 == 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= do {
		goto dG
	}
	du = 0
bF:
	b7 = du
	goto X
f:
	hH = bc
	goto cD
cB:
	dn = g
dH:
	if dn == 0 {
		goto dI
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+128))
	if hG != h {
		dn = hG
		goto dH
	}
	bc = hC
	goto f
cC:
	dl = dk + 16
	dm = hD + -1
dJ:
	hE = *(*int32)(unsafe.Add(a, uint32(dl)))
	hF = base.B2i32(hE == h)
	if hE == h {
		bc = hF
		goto f
	}
	if dm != 0 {
		dl = dl + 4
		dm = dm + -1
		goto dJ
	}
	bc = hF
	goto f
dI:
	mM = m.G21
	bc = base.B2i32(h == mM)
	goto f
dG:
	dp = h + 16
	hI = do
dK:
	mN = *(*int32)(unsafe.Add(a, uint32(dp)))
	if g == mN {
		goto dL
	}
	hJ = hI + -1
	if hJ != 0 {
		dp = dp + 4
		hI = hJ
		goto dK
	}
	dq = 0
dM:
	aF = *(*int32)(unsafe.Add(a, uint32(h+16+dq<<2)))
	mO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+84))
	if -1 < mP {
		goto k
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if mQ&64 == 0 {
		goto k
	}
	b6 = 1
	if g == aF {
		bd = b6
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dr == 0 {
		goto dN
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if hK < 1 {
		goto k
	}
	ds = dr + 16
	hL = hK
dO:
	mR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if mR == aF {
		bd = b6
		goto l
	}
	hM = hL + -1
	if hM == 0 {
		goto k
	}
	ds = ds + 4
	hL = hM
	goto dO
dL:
	du = 1
	goto bF
l:
	du = bd
	goto bF
dP:
	bd = 0
	goto l
k:
	hO = dq + 1
	if hO != do {
		dq = hO
		goto dM
	}
	goto dP
dN:
	dt = g
dQ:
	if dt == 0 {
		goto dR
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dt)+128))
	if hN != aF {
		dt = hN
		goto dQ
	}
	bd = b6
	goto l
dR:
	mS = m.G21
	if aF == mS {
		bd = b6
		goto l
	}
	goto k
cE:
	hX = m.G1
	Fn4474(m, hX+37456, b5, hX+858)
	a = m.M
	Fn4475(m, N, b+152, b+156, b+148)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hY + 1
dS:
	if eu != 0 {
		h0 = cB
		goto bG
	}
	hZ = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= hZ {
		h0 = hZ
		goto bG
	}
	ch = 874
aF:
	goto cF
bG:
	if h0 != 0 {
		goto r
	}
	mW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[27])))
	if aG == 0 {
		goto bH
	}
	mX = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[28])))
	if dw == 4 {
		goto dT
	}
	switch dw + -128 {
	case 0:
		goto dU
	case 1:
		goto bH
	case 2:
		goto dV
	default:
	}
	switch dw + -1 {
	case 0:
		goto dW
	default:
	case 2:
		goto dX
	}
bH:
	m7 = m.G0
	be = m7 - 16
	m.G0 = be
	m8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[29])))
	if h2 != 0 {
		h4 = h2
		goto dY
	}
	h3 = 0
	m9 = Fn4646(m)
	a = m.M
	if m9 < h3 {
		h5 = h3
		goto dZ
	}
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[29])))
	h4 = nb
dY:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	nc = Fn4480(m, h4, be+12, -2147483647)
	a = m.M
	h5 = nc
dZ:
	m.G0 = be + 16
	P = h5
m:
	if P != 0 {
		goto d0
	}
	ch = 875
	goto aF
r:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h8 <= b9 {
		goto bI
	}
	if b9 <= h8>>1 {
		goto bI
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h9 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	nd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+b9<<2))) = x
d2:
	nf = m.G5
	if l == nf {
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ia + 1
d3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ib
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	ca = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483647), ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bJ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bJ:
	if ca != 0 {
		goto d4
	}
	ch = 878
	goto aF
dW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[34])))
	m6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, m5)
	a = m.M
	P = m6
	goto m
dX:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[34])))
	m3 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, m2, 0)
	a = m.M
	P = m3
	goto m
dV:
	dx = 0
	m0 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dx, dx, dx)
	a = m.M
	P = m0
	goto m
dU:
	h1 = 0
	mZ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, h1)
	a = m.M
	P = mZ
	goto m
dT:
	mY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	P = mY
	goto m
d0:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto r
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
bI:
	ne = m.Env.PyList_Append(m, c, x)
	a = m.M
	if ne != -1 {
		goto d2
	}
	ch = 876
	goto aF
s:
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		goto bK
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cb == 0 {
		goto aG
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = il
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == il {
		goto aH
	}
	im = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = io
	cd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cd == io {
		goto aI
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto aI
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iq
	if iq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	ir = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(ir)))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ni
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = is
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce == is {
		goto aJ
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		goto aJ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	if cg == 0 {
		goto aK
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto aK
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aK:
	if cf == 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ix {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iy
	if iy != 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	n = l
	D = e
	F = aZ
	o = al
	p = aB
	q = ak
	r = w
	s = v
	goto n
d4:
	ie = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto s
cH:
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iC + 1
d5:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bg != 0 {
		goto d6
	}
	dA = 0
bL:
	iF = Q
	bh = dA
	bi = dz
	goto cI
d6:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		dA = bg
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iD + 1
	dA = bg
	goto bL
bR:
	jr = 100125
	goto bS
}
func Fn5403(m *base.Module) int32 {
	a := m.M
	var cR, b, a5, c, at, cS, cT, cU, cV, cW, a6, H, cX, cY, cZ, c0 int32
	var c1, c2, c3, a7, aa, c4, c5, c6, c7, c8, c9, a8, ab, da, db, dc int32
	var dd, de, df, a9, au, dg, dh, di, dj, dk, ba, I, dl, dm, dn, do int32
	var dp, dq, dr, bb, d, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, bc, av, dN, dO, dP, dQ int32
	var dR, bd, aw, dS, dT, dU, dV, dW, be, ax, dX, dY, dZ, d0, d1, bf int32
	var ay, d2, d3, d4, d5, d6, bg, az, d7, d8, d9, ea, eb, bh, aA, ec int32
	var ed, ee, ef, eg, bi, aB, eh, ei, ej, ek, el, bj, aC, em, en, eo int32
	var ep, eq, bk, aD, er, es, et, eu, ev, bl, aE, ew, ex, ey, ez, eA int32
	var bm, aF, eB, eC, eD, eE, eF, bn, e, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, bo, j, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, bp, k, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bq int32
	var q, fe, ff, fg, fh, fi, fj, fk, fl, fm, br, r, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, bs, ac, fw, fx, fy, fz, fA, fB, bt, aG, fC int32
	var fD, fE, fF, fG, bu, ad, fH, fI, fJ, fK, fL, fM, bv, y, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, bw, z, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var bx, s, f3, f4, f5, f6, f7, f8, f9, ga, gb, by, ae, gc, gd, ge int32
	var gf, gg, gh, bz, af, gi, gj, gk, gl, gm, gn, bA, aH, gp, gq, gr int32
	var gs, gt, bB, aI, gu, gv, gw, gx, gy, bC, A, gz, gA, gB, gC, gD int32
	var gE, gF, gG, bD, aJ, gH, gI, gJ, gK, gL, bE, ag, gM, gN, gO, gP int32
	var gQ, gR, bF, aK, gS, gT, gU, gV, gW, bG, B, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, bH, ah, g5, bI, g6, g7, g8, g9, bJ, f, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, bK, J, hl, hm, hn, ho, hp, hq int32
	var bL, aL, hr, hs, ht, hu, hv, bM, aM, hw, hx, hy, hz, hA, bN, aN int32
	var hB, hC, hD, hE, hF, bO, aO, hG, hH, hI, hJ, hK, bP, ai, hL, hM int32
	var hN, hO, hP, hQ, bQ, aj, hR, hS, hT, hU, hV, hW, bR, aP, hX, hY int32
	var hZ, h0, h1, bS, aQ, h2, h3, h4, h5, h6, bT, ak, h7, h8, h9, ia int32
	var ib, ic, bU, K, id, ie, ig, ih, ii, ij, ik, bV, L, il, im, in int32
	var io, ip, iq, ir, bW, C, is, it, iu, iv, iw, ix, iy, iz, bX, t int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bY, u, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, bZ, v, iS, iT, iU, iV, iW, iX, iY, iZ, i0, b0 int32
	var aR, i1, i2, i3, i4, i5, b1, N, i6, i7, i8, i9, ja, jb, jc, b2 int32
	var g, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, b3, O, jo, jp int32
	var jq, jr, js, jt, ju, b4, h, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, b5, l, jG, jH, jI, jJ, b6, b7, jK, jL, jM, jN, b8, aS int32
	var jO, jP, jQ, jR, jS, b9, P, jT, jU, jV, jW, jX, jY, jZ, ca, w int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, cb, aT, j9, ka, kb, kc, kd int32
	var cc, al, ke, kf, kg, kh, ki, kj, cd, Q, kk, kl, km, kn, ko, kp int32
	var kq, ce, aU, kr, ks, kt, ku, kv, cf, R, kw, kx, ky, kz, kA, kB int32
	var kC, cg, n, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, ch, aV, kN int32
	var kO, kP, kQ, kR, ci, S, kS, kT, kU, kV, kW, kX, kY, cj, T, kZ int32
	var k0, k1, k2, k3, k4, k5, ck, U, k6, k7, k8, k9, la, lb, lc, cl int32
	var D, ld, le, lf, lg, lh, li, lj, cm, aW, lk, ll, lm, ln, lo, cn int32
	var E, lp, lq, lr, ls, lt, lu, lv, co, F, lw, lx, ly, lz, lA, lB int32
	var lC, cp, aX, lD, lE, lF, lG, lH, cq, aY, lI, lJ, lK, lL, lM, cr int32
	var am, lN, lO, lP, lQ, lR, lS, cs, V, lT, lU, lV, lW, lX, lY, lZ int32
	var ct, i, l0, l1, l2, l3, l4, l5, l6, l7, l8, cu, o, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, cv, an, mi, mj, mk, ml, mm, mn, cw, W int32
	var mo, mp, mq, mr, ms, mt, mu, cx, aZ, mv, mw, mx, my, mz, cy, p int32
	var mA, mB, mC, mD, mE, mF, mG, mH, cz, G, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, cA, x, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cB, ao, mZ int32
	var m0, m1, m2, m3, m4, cC, ap, m5, m6, m7, m8, m9, na, cD, X, nb int32
	var nc, nd, ne, nf, ng, nh, cE, Y, ni, nj, nk, nl, nm, nn, no, cF int32
	var aq, np, nq, nr, ns, nt, nu, cG, ar, nv, nw, nx, ny, nz, nA, cH int32
	var Z, nB, nC, nD, nE, nF, nG, nH, cI, as, nI, nJ, nK, nL, nM, nN int32
	var cJ, a0, nO, nP, nQ, nR, nS, cK, a1, nT, nU, nV, nW, nX, cL, cM int32
	var cN, a3, cO, a4, cP, cQ, a2 int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6 int64
	cR = m.G0
	b = cR - 496
	m.G0 = b
	a5 = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		a2 = a5
		goto b
	}
	at = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	cV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	a6 = Fn5424(m, b+412, b+416, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[43]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	a7 = Fn5424(m, b+408, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50]))) = a7
	if a7 == 0 {
		goto a
	}
	aa = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	a8 = Fn5424(m, b+404, b+416, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55]))) = a8
	if a8 == 0 {
		goto a
	}
	ab = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	a9 = Fn5424(m, b+400, b+416, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60]))) = a9
	if a9 == 0 {
		goto a
	}
	au = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	ba = Fn5424(m, b+396, b+416, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[64]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	bb = Fn5424(m, b+392, b+416, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = bb
	if bb == 0 {
		goto a
	}
	d = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	bc = Fn5424(m, b+388, b+416, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = bc
	if bc == 0 {
		goto a
	}
	av = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	dQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[88])))
	bd = Fn5424(m, b+384, b+416, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[89]))) = bd
	if bd == 0 {
		goto a
	}
	aw = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[72])))
	dW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	be = Fn5424(m, b+380, b+416, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[92]))) = be
	if be == 0 {
		goto a
	}
	ax = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[78])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	bf = Fn5424(m, b+376, b+416, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94]))) = bf
	if bf == 0 {
		goto a
	}
	ay = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	bg = Fn5424(m, b+372, b+416, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97]))) = bg
	if bg == 0 {
		goto a
	}
	az = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[40])))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[82])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	bh = Fn5424(m, b+368, b+416, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100]))) = bh
	if bh == 0 {
		goto a
	}
	aA = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[40])))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[102])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[103])))
	bi = Fn5424(m, b+364, b+416, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[104]))) = bi
	if bi == 0 {
		goto a
	}
	aB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	el = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	bj = Fn5424(m, b+360, b+416, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[107]))) = bj
	if bj == 0 {
		goto a
	}
	aC = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[40])))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	bk = Fn5424(m, b+356, b+416, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[110]))) = bk
	if bk == 0 {
		goto a
	}
	aD = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[40])))
	eu = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[112])))
	ev = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	bl = Fn5424(m, b+352, b+416, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[113]))) = bl
	if bl == 0 {
		goto a
	}
	aE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[40])))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[80])))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[96])))
	bm = Fn5424(m, b+348, b+416, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[115]))) = bm
	if bm == 0 {
		goto a
	}
	aF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[40])))
	eE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[117])))
	eF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[118])))
	bn = Fn5424(m, b+344, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119]))) = bn
	if bn == 0 {
		goto a
	}
	e = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	bo = Fn5424(m, b+340, b+416, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	bp = Fn5424(m, b+336, b+416, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = bp
	if bp == 0 {
		goto a
	}
	k = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	bq = Fn5424(m, b+332, b+416, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))) = bq
	if bq == 0 {
		goto a
	}
	q = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	fl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	fm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	br = Fn5424(m, b+328, b+416, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	fu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	bs = Fn5424(m, b+324, b+416, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	fB = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	bt = Fn5424(m, b+320, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151]))) = bt
	if bt == 0 {
		goto a
	}
	aG = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[40])))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[153])))
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[154])))
	bu = Fn5424(m, b+316, b+416, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[155]))) = bu
	if bu == 0 {
		goto a
	}
	ad = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	fL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[157])))
	fM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[158])))
	bv = Fn5424(m, b+312, b+416, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[159]))) = bv
	if bv == 0 {
		goto a
	}
	y = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	bw = Fn5424(m, b+308, b+416, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165]))) = bw
	if bw == 0 {
		goto a
	}
	z = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	bx = Fn5424(m, b+304, b+416, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168]))) = bx
	if bx == 0 {
		goto a
	}
	s = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	by = Fn5424(m, b+300, b+416, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173]))) = by
	if by == 0 {
		goto a
	}
	ae = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	gg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	gh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	bz = Fn5424(m, b+296, b+416, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176]))) = bz
	if bz == 0 {
		goto a
	}
	af = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	gm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[157])))
	gn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[179])))
	bA = Fn5424(m, b+292, b+416, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[153])))
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[154])))
	bB = Fn5424(m, b+288, b+416, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[182]))) = bB
	if bB == 0 {
		goto a
	}
	aI = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[40])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[184])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	bC = Fn5424(m, b+284, b+416, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[186]))) = bC
	if bC == 0 {
		goto a
	}
	A = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	gG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189])))
	bD = Fn5424(m, b+280, b+416, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190]))) = bD
	if bD == 0 {
		goto a
	}
	aJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40])))
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[192])))
	gL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[193])))
	bE = Fn5424(m, b+276, b+416, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[194]))) = bE
	if bE == 0 {
		goto a
	}
	ag = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198])))
	bF = Fn5424(m, b+272, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[199]))) = bF
	if bF == 0 {
		goto a
	}
	aK = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[40])))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[201])))
	gW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[185])))
	bG = Fn5424(m, b+268, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[202]))) = bG
	if bG == 0 {
		goto a
	}
	B = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205])))
	bH = Fn5424(m, b+264, b+416, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = g5
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bI
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[208])))
	bJ = Fn5424(m, b+260, b+416, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209]))) = bJ
	if bJ == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	bK = Fn5424(m, b+256, b+416, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))) = bK
	if bK == 0 {
		goto a
	}
	J = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hm
	nY = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nY
	hn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[219])))
	hq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[220])))
	bL = Fn5424(m, b+252, b+416, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[221]))) = bL
	if bL == 0 {
		goto a
	}
	aL = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[142])))
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[223])))
	bM = Fn5424(m, b+248, b+416, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[224]))) = bM
	if bM == 0 {
		goto a
	}
	aM = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[40])))
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[226])))
	hA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[227])))
	bN = Fn5424(m, b+244, b+416, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[228]))) = bN
	if bN == 0 {
		goto a
	}
	aN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	hE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[203])))
	hF = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[230])))
	bO = Fn5424(m, b+240, b+416, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[231]))) = bO
	if bO == 0 {
		goto a
	}
	aO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[233])))
	hK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[234])))
	bP = Fn5424(m, b+236, b+416, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[235]))) = bP
	if bP == 0 {
		goto a
	}
	ai = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	hP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[237])))
	bQ = Fn5424(m, b+232, b+416, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[238]))) = bQ
	if bQ == 0 {
		goto a
	}
	aj = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[40])))
	hV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[240])))
	hW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[241])))
	bR = Fn5424(m, b+228, b+416, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[242]))) = bR
	if bR == 0 {
		goto a
	}
	aP = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[201])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[244])))
	bS = Fn5424(m, b+224, b+416, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[245]))) = bS
	if bS == 0 {
		goto a
	}
	aQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[40])))
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[192])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[193])))
	bT = Fn5424(m, b+220, b+416, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[247]))) = bT
	if bT == 0 {
		goto a
	}
	ak = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[40])))
	ib = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	ic = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[249])))
	bU = Fn5424(m, b+216, b+416, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[250]))) = bU
	if bU == 0 {
		goto a
	}
	K = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	ij = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	ik = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	bV = Fn5424(m, b+212, b+416, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253]))) = bV
	if bV == 0 {
		goto a
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = il
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = im
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = in
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	iq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	ir = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	bW = Fn5424(m, b+208, b+416, ip, iq, ir, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257]))) = bW
	if bW == 0 {
		goto a
	}
	C = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = is
	it = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	iy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[259])))
	iz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[260])))
	bX = Fn5424(m, b+204, b+416, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261]))) = bX
	if bX == 0 {
		goto a
	}
	t = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	iH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	iI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	bY = Fn5424(m, b+200, b+416, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266]))) = bY
	if bY == 0 {
		goto a
	}
	u = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[268])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	bZ = Fn5424(m, b+196, b+416, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270]))) = bZ
	if bZ == 0 {
		goto a
	}
	v = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	i0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	b0 = Fn5424(m, b+192, b+416, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[274]))) = b0
	if b0 == 0 {
		goto a
	}
	aR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[276])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[277])))
	b1 = Fn5424(m, b+188, b+416, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[278]))) = b1
	if b1 == 0 {
		goto a
	}
	N = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	jb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[280])))
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[281])))
	b2 = Fn5424(m, b+184, b+416, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[282]))) = b2
	if b2 == 0 {
		goto a
	}
	g = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	jl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	jn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jn
	b3 = Fn5424(m, b+180, b+416, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287]))) = b3
	if b3 == 0 {
		goto a
	}
	O = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	jt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[289])))
	ju = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[290])))
	b4 = Fn5424(m, b+176, b+416, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[291]))) = b4
	if b4 == 0 {
		goto a
	}
	h = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	jE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jF
	b5 = Fn5424(m, b+172, b+416, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jJ
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b7
	jK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	jL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	jM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	jN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jN
	b8 = Fn5424(m, b+168, b+416, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298]))) = b8
	if b8 == 0 {
		goto a
	}
	aS = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	jR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[153])))
	jS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[300])))
	b9 = Fn5424(m, b+164, b+416, jQ, jR, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[301]))) = b9
	if b9 == 0 {
		goto a
	}
	P = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	jY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	jZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[303])))
	ca = Fn5424(m, b+160, b+416, jX, jY, jZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[304]))) = ca
	if ca == 0 {
		goto a
	}
	w = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	j7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[309])))
	cb = Fn5424(m, b+156, b+416, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[310]))) = cb
	if cb == 0 {
		goto a
	}
	aT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40])))
	kc = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	kd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[313])))
	cc = Fn5424(m, b+152, b+416, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[314]))) = cc
	if cc == 0 {
		goto a
	}
	al = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[40])))
	ki = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[317])))
	kj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[318])))
	cd = Fn5424(m, b+148, b+416, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[319]))) = cd
	if cd == 0 {
		goto a
	}
	Q = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	kp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[323])))
	kq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[324])))
	ce = Fn5424(m, b+144, b+416, ko, kp, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[325]))) = ce
	if ce == 0 {
		goto a
	}
	aU = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	ku = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[157])))
	kv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[327])))
	cf = Fn5424(m, b+140, b+416, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[328]))) = cf
	if cf == 0 {
		goto a
	}
	R = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	kB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[83])))
	kC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	cg = Fn5424(m, b+136, b+416, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331]))) = cg
	if cg == 0 {
		goto a
	}
	n = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[334])))
	ch = Fn5424(m, b+132, b+416, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[335]))) = ch
	if ch == 0 {
		goto a
	}
	aV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[332])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[337])))
	ci = Fn5424(m, b+128, b+416, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[338]))) = ci
	if ci == 0 {
		goto a
	}
	S = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	kX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	kY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[340])))
	cj = Fn5424(m, b+124, b+416, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[341]))) = cj
	if cj == 0 {
		goto a
	}
	T = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226])))
	k5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	ck = Fn5424(m, b+120, b+416, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344]))) = ck
	if ck == 0 {
		goto a
	}
	U = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	lb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	lc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[346])))
	cl = Fn5424(m, b+116, b+416, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[347]))) = cl
	if cl == 0 {
		goto a
	}
	D = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lf
	nZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nZ
	lg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	li = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219])))
	lj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[350])))
	cm = Fn5424(m, b+112, b+416, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[351]))) = cm
	if cm == 0 {
		goto a
	}
	aW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[40])))
	ln = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[353])))
	lo = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[354])))
	cn = Fn5424(m, b+108, b+416, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[355]))) = cn
	if cn == 0 {
		goto a
	}
	E = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lr
	n0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n0
	ls = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	lv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[358])))
	co = Fn5424(m, b+104, b+416, lt, lu, lv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[359]))) = co
	if co == 0 {
		goto a
	}
	F = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ly
	n1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n1
	lz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	lB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	lC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[361])))
	cp = Fn5424(m, b+100, b+416, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[362]))) = cp
	if cp == 0 {
		goto a
	}
	aX = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	lG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[201])))
	lH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[244])))
	cq = Fn5424(m, b+96, b+416, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[364]))) = cq
	if cq == 0 {
		goto a
	}
	aY = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
	lL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[192])))
	lM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[193])))
	cr = Fn5424(m, b+92, b+416, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[366]))) = cr
	if cr == 0 {
		goto a
	}
	am = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	lR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	lS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[368])))
	cs = Fn5424(m, b+88, b+416, lQ, lR, lS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[369]))) = cs
	if cs == 0 {
		goto a
	}
	V = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	lY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	lZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[372])))
	ct = Fn5424(m, b+84, b+416, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[373]))) = ct
	if ct == 0 {
		goto a
	}
	i = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l2
	n2 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n2
	l3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l4
	n3 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = n3
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[377])))
	l6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l8
	cu = Fn5424(m, b+80, b+416, l7, l6, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[379]))) = cu
	if cu == 0 {
		goto a
	}
	o = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = md
	n4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = n4
	me = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	mg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[383])))
	cv = Fn5424(m, b+76, b+416, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[384]))) = cv
	if cv == 0 {
		goto a
	}
	an = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[386])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[387])))
	cw = Fn5424(m, b+72, b+416, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[388]))) = cw
	if cw == 0 {
		goto a
	}
	W = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	mt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[391])))
	mu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[392])))
	cx = Fn5424(m, b+68, b+416, ms, mt, mu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[393]))) = cx
	if cx == 0 {
		goto a
	}
	aZ = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	my = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[332])))
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[395])))
	cy = Fn5424(m, b+64, b+416, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[396]))) = cy
	if cy == 0 {
		goto a
	}
	p = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mC
	n5 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n5
	mD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mD
	n6 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n6
	mE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	mG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	mH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[398])))
	cz = Fn5424(m, b+60, b+416, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[399]))) = cz
	if cz == 0 {
		goto a
	}
	G = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	mO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	mP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	cA = Fn5424(m, b+56, b+416, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[403]))) = cA
	if cA == 0 {
		goto a
	}
	x = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	mX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	mY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[407])))
	cB = Fn5424(m, b+52, b+416, mW, mX, mY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[408]))) = cB
	if cB == 0 {
		goto a
	}
	ao = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[411])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[412])))
	cC = Fn5424(m, b+48, b+416, m2, m3, m4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[413]))) = cC
	if cC == 0 {
		goto a
	}
	ap = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	m9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[83])))
	na = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[416])))
	cD = Fn5424(m, b+44, b+416, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[417]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	ng = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[419])))
	nh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[420])))
	cE = Fn5424(m, b+40, b+416, nf, ng, nh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[421]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	nn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[424])))
	no = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[425])))
	cF = Fn5424(m, b+36, b+416, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[426]))) = cF
	if cF == 0 {
		goto a
	}
	aq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	nt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[428])))
	nu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[429])))
	cG = Fn5424(m, b+32, b+416, ns, nt, nu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[430]))) = cG
	if cG == 0 {
		goto a
	}
	ar = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	nz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[197])))
	nA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[432])))
	cH = Fn5424(m, b+28, b+416, ny, nz, nA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[433]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	nG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[255])))
	nH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[420])))
	cI = Fn5424(m, b+24, b+416, nF, nG, nH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[435]))) = cI
	if cI == 0 {
		goto a
	}
	as = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	nM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[259])))
	nN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[429])))
	cJ = Fn5424(m, b+20, b+416, nL, nM, nN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[437]))) = cJ
	if cJ == 0 {
		goto a
	}
	a0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[40])))
	nR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[201])))
	nS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[185])))
	cK = Fn5424(m, b+16, b+416, nQ, nR, nS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[439]))) = cK
	if cK == 0 {
		goto a
	}
	a1 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	nW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[192])))
	nX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[193])))
	cL = Fn5424(m, b+12, b+416, nV, nW, nX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[441]))) = cL
	if cL == 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		a2 = 0
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	a3 = 0
	if cN == a3 {
		cQ = a3
		goto c
	}
	a2 = a3
b:
	m.G0 = b + 496
	return a2
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = cQ
	goto b
a:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		a2 = a5
		goto b
	}
	a4 = -1
	cP = cO + a4
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		a2 = a4
		goto b
	}
	cQ = a4
	goto c
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, it, b, c, iu, iv, bE, cF, iw, ix, iy, cG, cH, iz, bF, iA int32
	var ao, cI, cJ, iB, iC, iD, cK, h, cL, iE, bG, iF, ap, cM, cN, iG int32
	var iH, iI, cO, bH, cP, cQ, bI, iJ, iK, iL, cR, iM, iN, iO, iP, aq int32
	var T, iQ, r, cS, cT, s, cU, cV, iR, bJ, iS, ar, cW, cX, iT, iU int32
	var iV, cY, t, cZ, iW, bK, iX, as, c0, c1, iY, iZ, i0, c2, U, i1 int32
	var i2, bL, c3, c4, c5, c6, c7, c8, bM, i3, i4, a8, bN, c9, da, db int32
	var dc, dd, at, de, df, i5, a9, dg, dh, di, dj, bO, dk, dl, au, dm int32
	var dn, do, i6, dp, bP, i7, dq, i8, i9, E, ba, dr, ja, bQ, jb, av int32
	var ds, dt, jc, jd, je, du, F, dv, jf, jg, bb, bc, bd, bR, dw, dx int32
	var dy, dz, dA, dB, jh, bS, ji, aw, dC, dD, jj, jk, jl, dE, bT, u int32
	var dF, jm, bU, jn, ax, dG, dH, jo, jp, jq, dI, g, jr, js, jt, dJ int32
	var ju, dK, jv, dL, bV, dM, jw, dN, jx, jy, dO, dP, jz, jA, dQ, jB int32
	var dR, dS, jC, jD, dT, dU, jE, jF, dV, jG, dW, jH, dX, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, dY, jS, jT, jU, V, dZ, bW, be, ay int32
	var az, d0, d1, G, d2, d3, jV, bX, jW, aA, d4, d5, jX, jY, jZ, d6 int32
	var W, j0, j1, aB, d7, d8, d9, ea, eb, j2, j3, bf, bY, ec, ed, ee int32
	var ef, eg, X, eh, ei, j4, ej, ek, el, em, en, eo, bZ, ep, eq, b0 int32
	var b1, j5, Y, j6, er, j7, es, j8, j9, v, et, ka, eu, b2, kb, ev int32
	var kc, kd, ew, bg, ex, ey, ke, ez, b3, kf, eA, kg, kh, H, b4, ki int32
	var eB, b5, kj, eC, kk, kl, I, eD, eE, eF, eG, eH, eI, km, kn, Z int32
	var eJ, b6, eK, eL, bh, eM, ko, kp, kq, bi, kr, ks, aa, eN, eO, eP int32
	var eQ, eR, bj, kt, b7, ku, eS, eT, kv, eU, kw, kx, eV, eW, ky, eX int32
	var eY, b8, kz, eZ, kA, kB, e0, e1, kC, e2, e3, b9, kD, e4, kE, kF int32
	var e5, e6, ca, cb, kG, kH, w, kI, kJ, cc, cd, e7, e8, e9, fa, fb int32
	var aC, ce, fc, kK, J, fd, fe, kL, ff, cf, kM, fg, kN, kO, fh, cg int32
	var fi, fj, kP, kQ, ab, fk, fl, kR, kS, kT, fm, fn, K, fo, kU, bk int32
	var kV, fp, kW, fq, kX, kY, x, kZ, fr, ch, k0, fs, k1, k2, L, k3 int32
	var k4, k5, ac, ft, fu, fv, fw, bl, fx, fy, fz, fA, ci, fB, fC, k6 int32
	var aD, fD, fE, fF, bm, fG, fH, fI, bn, fJ, fK, k7, k8, k9, aE, aF int32
	var la, lb, aG, N, ad, fL, ae, fM, aH, bo, lc, ld, aI, le, fN, fO int32
	var cj, ck, fP, cl, lf, fQ, lg, lh, j, fR, fS, li, lj, lk, ll, fT int32
	var fU, aJ, fV, fW, af, fX, ag, fY, aK, bp, lm, ln, aL, lo, fZ, f0 int32
	var bq, br, f1, f2, f3, f4, f5, f6, lp, lq, lr, ls, bs, f7, lt, lu int32
	var y, lv, lw, cm, cn, f8, f9, ga, gb, ah, gc, bt, gd, co, lx, ly int32
	var O, ge, aM, gf, gg, gh, gi, gj, gk, gl, gm, lz, z, lA, lB, cp int32
	var cq, gn, gp, gq, gr, aN, cr, gs, gt, lC, lD, lE, aO, gu, gv, gw int32
	var gx, ai, aj, gy, gz, gA, gB, gC, cs, gD, gE, lF, aP, gF, gG, gH int32
	var bu, gI, gJ, gK, bv, gL, gM, lG, lH, lI, lJ, lK, lL, gN, bw, lM int32
	var bx, by, gO, gP, gQ, gR, gS, gT, P, gU, gV, lN, ct, lO, aQ, gW int32
	var gX, lP, lQ, lR, gY, cu, aR, lS, lT, lU, aS, gZ, g0, g1, g2, bz int32
	var g3, g4, g5, lV, cv, lW, aT, g6, g7, g8, lX, lY, lZ, g9, cw, aU int32
	var l3, ha, hb, hc, hd, Q, he, hf, l4, cx, l5, aV, hg, hh, l6, l7 int32
	var l8, hi, cy, hj, l9, cz, ma, aW, hk, hl, mb, mc, md, hm, cA, aX int32
	var hn, me, mf, mg, ho, hp, hq, aY, mh, mi, mj, aZ, hr, hs, ht, hu int32
	var cB, hv, hw, hx, hy, hz, hA, mk, hB, hC, a0, a1, a2, a3, ml, mm int32
	var mn, R, q, mo, mp, mq, a4, hD, mr, ms, ak, hE, mt, mu, mv, hF int32
	var a5, hG, hH, hI, hJ, hK, mw, mx, al, hL, my, hM, hN, hO, hP, a6 int32
	var hQ, mz, mA, am, hR, mB, mC, mD, hS, a7, hT, hU, hV, hW, hX, mE int32
	var mF, an, hY, mG, mH, mI, hZ, h0, h1, A, mJ, mK, mL, mM, mN, mO int32
	var B, mP, mQ, mR, mS, S, mT, mU, bA, h2, h3, h4, cC, h5, d, e int32
	var f, h6, h7, h8, h9, cD, C, k, l, n, D, o, p, bB, ia, ib int32
	var bC, ic, id, ie, ig, bD, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var mV, ir, mW, is int32
	var cE int64
	_ = jR
	i = 0
	it = m.G0
	b = it - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iu {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	default:
		is = i
	}
bl:
	m.G0 = b + 80
	return is
j:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	is = mW
	goto bl
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6047(m, l0)
	a = m.M
	goto j
b:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bB == 0 {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ia {
		goto q
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ib
	if ib != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bC == 0 {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ic {
		goto r
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = id
	if id != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	mV = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if mV == 0 {
		goto e
	}
	ir = m.G1
	Fn6153(m)
	a = m.M
	Fn6036(m, ir+89794, D, ir+816)
	a = m.M
	goto e
P:
	cD = 0
	C = h6
	k = h7
	l = cD
	n = h8
	D = h9
	o = cD
	p = cD
	goto b
a:
	h6 = d
	h7 = 0
	h8 = e
	h9 = f
	goto P
Q:
	d = l1
	e = 0
	f = 72
	goto a
R:
	h5 = 0
	C = l1
	k = h5
	l = h
	n = h5
	D = T
	o = s
	p = r
	goto b
y:
	d = l1
	e = 0
	f = 75
	goto a
S:
	cC = 0
	C = l1
	k = cC
	l = cC
	n = h2
	D = h3
	o = cC
	p = h4
	goto b
T:
	h6 = l1
	h7 = 0
	h8 = G
	h9 = 75
	goto P
k:
	d = l1
	e = 0
	f = bA
	goto a
f:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6164(m, l1, ml, mm, mn)
	a = m.M
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	mo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6015(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	mp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6015(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Fn6015(m, a3)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6015(m, mq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	Fn6015(m, a1)
	a = m.M
	Fn6015(m, a0)
	a = m.M
	Fn6015(m, q)
	a = m.M
	Fn6165(m, R, b+48, b+44, b+40)
	a = m.M
	Fn6155(m, R, b+52, b+56, b+60)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	hD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hD + 1
bm:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[446])))
	ak = Fn6030(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	hE = 98
	if ak == 0 {
		B = hE
		goto c
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	hF = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, mv, b+16, int32(-2147483645), hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn6015(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hG {
		goto U
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hH
	if hH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hI
	if a5 == hI {
		B = hE
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hJ {
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hK
	if hK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[444])))
	al = Fn6030(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	hL = 99
	if al == 0 {
		B = hL
		goto c
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hM = m.Env.PyObject_IsInstance(m, my, al)
	a = m.M
	if hM == -1 {
		B = hL
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hN {
		goto W
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hO
	if hO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	if hM == hP {
		goto bn
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	hQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hQ + 1
bo:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[445])))
	am = Fn6030(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	hR = 100
	if am == 0 {
		B = hR
		goto c
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	hS = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, mD, b+16, int32(-2147483645), hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn6015(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hT {
		goto X
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hU
	if hU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV
	if a7 == hV {
		B = hR
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hW {
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hX
	if hX == 0 {
		h1 = a7
		goto Y
	}
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6164(m, R, mJ, mK, mL)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6064(m, R, mM, mN, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	d = R
	e = A
	f = a2
	goto a
Z:
	hC = 0
	a0 = hC
	a1 = fR
	a2 = hB
	a3 = hC
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	gU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gU + 1
bp:
	gV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[442])))
	ct = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[446])))
	lO = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lN, ct, lO)
	a = m.M
	if aQ == 0 {
		goto bq
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = aQ
bs:
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aS = m.Env.PyObject_VectorcallMethod(m, lU, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	gZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gZ {
		goto aa
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g0
	if g0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	if aS == bz {
		g7 = bz
		goto ac
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g3 {
		goto ad
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g4
	if g4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ad:
	g5 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[442])))
	cv = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[444])))
	lW = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cv, lW)
	a = m.M
	if aT == 0 {
		goto bt
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = aT
bv:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ha = m.Env.PyObject_IsInstance(m, l3, aU)
	a = m.M
	if ha == -1 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hb {
		goto af
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hc
	if hc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
af:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hd
	if ha == hd {
		goto bw
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	he = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < he {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = he + 1
bx:
	hf = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[442])))
	cx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[445])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, l4, cx, l5)
	a = m.M
	if aV == 0 {
		goto by
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hg + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aY = aV
bA:
	mh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	aZ = m.Env.PyObject_VectorcallMethod(m, mj, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	hr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ht {
		goto ah
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hu
	if hu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	if aZ == cB {
		hy = cB
		goto ai
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hv {
		goto m
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hw
	if hw != 0 {
		goto m
	}
	hx = aZ
bB:
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
m:
	hz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < hA {
		goto e
	}
	mk = m.G5
	*(*int32)(unsafe.Add(a, uint32(mk))) = hA + 1
	goto e
h:
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gN)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(gN))) = lM
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gO {
		goto z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gP
	if gP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bx == 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto g
bC:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lL
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
aj:
	if aP == 0 {
		goto B
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gF {
		goto B
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gG
	if gG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gH
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bu == gH {
		goto C
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gI {
		goto C
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gJ
	if gJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
C:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gK
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bv == gK {
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto D
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto h
bD:
	gz = Fn6152(m, l0, aO, b+76)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gA {
		goto ak
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB
	if gB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	if gz == 1 {
		goto bC
	}
	gC = 0
	if gz != 0 {
		a0 = gw
		a1 = gC
		a2 = gx
		a3 = gC
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = lF
	goto aj
d:
	gy = 0
	a0 = ai
	a1 = gy
	a2 = aj
	a3 = gy
	goto f
i:
	Fn6015(m, aF)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6015(m, la)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6015(m, lb)
	a = m.M
	Fn6015(m, aE)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if aG == N {
		aH = N
		bo = N
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	fL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL + 1
bE:
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae != 0 {
		goto bF
	}
	aH = ad
	bo = 0
E:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[448])))
	aI = Fn6030(m, ld)
	a = m.M
	if aI != 0 {
		goto bG
	}
	ai = N
	aj = 90
	goto d
bH:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k9
	Fn6057(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
am:
	if aD == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fF
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bm == fF {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
G:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto g
bI:
	ku = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[449])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kv)+76))
	if eU == 0 {
		goto bJ
	}
	kw = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, Y, eS, eT)
	a = m.M
	eV = kw
bK:
	eW = 0
	if eW <= eV {
		goto bL
	}
	d = l1
	e = eW
	f = 82
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto e
bM:
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto an
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	dy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[442])))
	bS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[443])))
	ji = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jh, bS, ji)
	a = m.M
	if aw == dA {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	u = aw
bP:
	dF = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[442])))
	bU = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[450])))
	jn = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jm, bU, jn)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		g = ax
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG + 1
	g = ax
ap:
	jr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	js = m.G12
	if jr != js {
		goto bR
	}
	jt = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = m.G12
	if dJ != ju {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dK) {
		goto bS
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = jv * (1 - dK&3)
	if dL != 0 {
		goto bT
	}
	bV = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dM < 1073741824 {
		bW = dM
		be = bV
		goto K
	}
	ay = bV
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = ay
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d2 + 1
bV:
	d3 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[442])))
	bX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[446])))
	jW = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jV, bX, jW)
	a = m.M
	if aA == 0 {
		goto bW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		W = aA
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	W = aA
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aB = m.Env.PyObject_VectorcallMethod(m, j1, b+16, int32(-2147483646), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	eb = 75
	if aB == 0 {
		bA = eb
		goto k
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j3 = m.G23
	if j2 == j3 {
		goto bX
	}
	eg = u
	X = 0
	eh = b + 20
	ei = -2147483646
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	j4 = Fn6031(m, eg, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j4
	if X == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	el = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ep = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aw:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b1 == b0 {
		d = l1
		e = b0
		f = eb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j5 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b1 == j5 {
		goto bI
	}
	j6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[452])))
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	es = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if es == 0 {
		goto bZ
	}
	j8 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, Y, er)
	a = m.M
	v = j8
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	et = 77
	if v == 0 {
		bA = et
		goto k
	}
	ka = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[452])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kb)+76))
	if ev == 0 {
		goto b1
	}
	kc = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, b2, eu, v)
	a = m.M
	ew = kc
b2:
	bg = 0
	if ew < bg {
		d = l1
		e = bg
		f = et
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	ke = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[453])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eA == 0 {
		goto b3
	}
	kg = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, b3, ez)
	a = m.M
	H = kg
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	b4 = 78
	if H == 0 {
		d = l1
		e = bg
		f = b4
		goto a
	}
	ki = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[452])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eC == 0 {
		goto b5
	}
	kk = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, b5, eB)
	a = m.M
	I = kk
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if I == 0 {
		d = l1
		e = bg
		f = b4
		goto a
	}
	eD = 0
	eE = Fn6162(m, H, I)
	a = m.M
	if eE < eD {
		d = l1
		e = eD
		f = b4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		goto ay
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	if eG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eH {
		goto az
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eI
	if eI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	if eE == 0 {
		goto b7
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[448])))
	Z = Fn6030(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	eJ = 79
	if Z == 0 {
		bA = eJ
		goto k
	}
	b6 = 0
	Fn6069(m, Z, b6, b6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = l1
	e = b6
	f = eJ
	goto a
n:
	bR = 0
	C = l1
	k = bR
	l = bb
	n = bc
	D = bd
	o = bR
	p = bR
	goto b
aB:
	T = 72
	iQ = m.G12
	r = m.Env.PyNumber_Or(m, iQ, aq)
	a = m.M
	if r != 0 {
		goto b8
	}
	bb = h
	bc = 0
	bd = T
	goto n
bk:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cE
	iM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cE
	iO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iO
	if l2 != 0 {
		aP = cR
		goto aj
	}
	ai = 0
	aj = 94
	goto d
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	if l2 != 0 {
		aD = cQ
		goto am
	}
	aE = bI
	aF = bI
	goto i
bi:
	if l2 != 0 {
		goto b9
	}
	d = l1
	e = 0
	f = 80
	goto a
bh:
	iv = m.G5
	if l2 == iv {
		goto ca
	}
	bE = 0
	cF = 71
	if l2 == bE {
		d = l1
		e = bE
		f = cF
		goto a
	}
	iw = m.G1
	ix = m.G15
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	m.Env.PyErr_SetString(m, iy, iw+54604)
	a = m.M
	d = l1
	e = bE
	f = cF
	goto a
ca:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	cH = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[442])))
	bF = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[443])))
	iA = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bF, iA)
	a = m.M
	if ao == cG {
		goto cb
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		h = ao
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI + 1
	h = ao
aC:
	cL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[442])))
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[444])))
	iF = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iE, bG, iF)
	a = m.M
	if ap == 0 {
		goto cc
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = ap
	goto aB
cb:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ce
	}
	iB = m.G18
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, cJ, iC)
	a = m.M
	if iD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	cK = Fn6039(m, bF)
	a = m.M
	if cK == 0 {
		goto Q
	}
	h = cK
	goto aC
cc:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto aD
	}
	iG = m.G18
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, cN, iH)
	a = m.M
	if iI != 0 {
		goto cf
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	bb = h
	bc = cO
	bd = 72
	goto n
aD:
	bH = Fn6039(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	if bH != 0 {
		aq = bH
		goto aB
	}
	bb = h
	bc = 0
	bd = 72
	goto n
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b9:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b7 = l2
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b7 = l2
	goto I
b8:
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto aE
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
cg:
	cV = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[442])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[445])))
	iS = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iR, bJ, iS)
	a = m.M
	if ar == 0 {
		goto ch
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		t = ar
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cW + 1
	t = ar
aF:
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[442])))
	bK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[454])))
	iX = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bK, iX)
	a = m.M
	if as == 0 {
		goto ci
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		U = as
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c0 + 1
	U = as
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	bL = m.Env.PyObject_VectorcallMethod(m, i2, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto aH
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto aI
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto aJ
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	if bL != 0 {
		goto cj
	}
	bM = 0
	C = l1
	k = bM
	l = h
	n = bM
	D = T
	o = bM
	p = r
	goto b
ch:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ck
	}
	iT = m.G18
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, cX, iU)
	a = m.M
	if iV == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	cY = Fn6039(m, bJ)
	a = m.M
	if cY == 0 {
		goto R
	}
	t = cY
	goto aF
ci:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aK
	}
	iY = m.G18
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto cl
	}
	C = l1
	k = t
	l = h
	n = 0
	D = T
	o = s
	p = r
	goto b
aK:
	c2 = Fn6039(m, bK)
	a = m.M
	if c2 != 0 {
		U = c2
		goto aG
	}
	C = l1
	k = t
	l = h
	n = 0
	D = T
	o = s
	p = r
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cj:
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i4 = m.G23
	if i3 == i4 {
		goto cm
	}
	dd = 0
	at = h
	de = b + 20
	df = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dd
	i5 = Fn6031(m, at, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == 0 {
		goto N
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aM:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto aN
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do == 0 {
		d = l1
		e = au
		f = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	i6 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[452])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dq == 0 {
		goto co
	}
	i8 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bP, dp)
	a = m.M
	E = i8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ba = 73
	if E == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	dr = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[442])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[445])))
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ja, bQ, jb)
	a = m.M
	if av == 0 {
		goto cq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		F = av
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
	F = av
aO:
	dv = 0
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = m.Env.PyObject_SetItem(m, jf, F, E)
	a = m.M
	if dv <= jg {
		goto bM
	}
	bb = F
	bc = dv
	bd = ba
	goto n
cm:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
cr:
	da = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < da {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
cs:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto aP
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	dd = a8
	at = bN
	de = b + 16
	df = 3
	goto cn
co:
	i9 = m.Env.PyObject_GetAttr(m, bP, dp)
	a = m.M
	E = i9
	goto cp
cq:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto ct
	}
	jc = m.G18
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dt, jd)
	a = m.M
	if je == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	du = Fn6039(m, bQ)
	a = m.M
	if du == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	F = du
	goto aO
bN:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto aQ
	}
	jj = m.G18
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, dD, jk)
	a = m.M
	if jl != 0 {
		goto cu
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	d = l1
	e = dE
	f = 75
	goto a
aQ:
	bT = Fn6039(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	if bT == 0 {
		goto y
	}
	u = bT
	goto bP
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
bQ:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cv
	}
	jo = m.G18
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dH, jp)
	a = m.M
	if jq == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dI = Fn6039(m, bU)
	a = m.M
	if dI == 0 {
		goto y
	}
	g = dI
	goto ap
K:
	*(*int32)(unsafe.Add(a, uint32(be))) = bW + 1
	ay = be
	goto L
aR:
	h2 = dZ
	h3 = 75
	h4 = g
	goto S
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	if V != 0 {
		az = V
		goto bU
	}
	dZ = 0
	goto aR
cw:
	jU = m.Env.PyLong_FromSsize_t(m, dO|dL)
	a = m.M
	V = jU
	goto o
bR:
	jS = m.G5
	jT = m.Env.PyNumber_Or(m, g, jS)
	a = m.M
	V = jT
	goto o
J:
	dT = *(*int32)(unsafe.Add(a, uint32(dJ)+48))
	if dT == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+60))
	if dU == 0 {
		goto p
	}
	jE = m.G35
	jF = m.G5
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, g, jF)
	a = m.M
	if jE != dV {
		V = dV
		goto o
	}
	jG = m.G35
	dW = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < dW {
		goto p
	}
	jH = m.G35
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = dX
	if dX != 0 {
		goto p
	}
	jI = m.G35
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+12))
	jL = m.G5
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jK
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+99970, b)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = dY
	goto aR
aS:
	jB = m.G12
	dR = *(*int32)(unsafe.Add(a, uint32(jB)+48))
	if dR == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+60))
	if dS == 0 {
		goto J
	}
	jC = m.G5
	jD = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, g, jC)
	a = m.M
	V = jD
	goto o
bS:
	jz = m.G5
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+8)))
	if jA&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dQ {
		ay = g
		goto L
	}
	bW = dQ
	be = g
	goto K
bT:
	jw = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	if 15 < uint32(dN) {
		goto aS
	}
	jx = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	dO = jy * (1 - dN&3)
	if dO != 0 {
		goto cw
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dP {
		ay = g
		goto L
	}
	bW = dP
	be = g
	goto K
bW:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto cx
	}
	jX = m.G18
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, d5, jY)
	a = m.M
	if jZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	d6 = Fn6039(m, bX)
	a = m.M
	if d6 == 0 {
		goto T
	}
	W = d6
	goto ar
bX:
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ed + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	eg = bf
	X = bY
	eh = b + 16
	ei = 3
	goto bY
bZ:
	j9 = m.Env.PyObject_GetAttr(m, Y, er)
	a = m.M
	v = j9
	goto b0
b1:
	kd = m.Env.PyObject_SetAttr(m, b2, eu, v)
	a = m.M
	ew = kd
	goto b2
b3:
	kh = m.Env.PyObject_GetAttr(m, b3, ez)
	a = m.M
	H = kh
	goto b4
b5:
	kl = m.Env.PyObject_GetAttr(m, b5, eB)
	a = m.M
	I = kl
	goto b6
b7:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	ko = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kq
	bi = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[455])))
	aa = m.Env.PyObject_VectorcallMethod(m, ks, b+16, int32(-2147483644), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn6015(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	eN = 80
	if aa == bi {
		d = l1
		e = bi
		f = eN
		goto a
	}
	eO = Fn6152(m, l0, aa, b+76)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aU:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eR
	if eO == 1 {
		goto cB
	}
	bj = 0
	if eO != 0 {
		C = l1
		k = bj
		l = bj
		n = eR
		D = eN
		o = bj
		p = bj
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b7 = kt
	goto I
cB:
	Fn6057(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
bJ:
	kx = m.Env.PyObject_SetAttr(m, Y, eS, eT)
	a = m.M
	eV = kx
	goto bK
bL:
	ky = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[456])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(kz)+76))
	if eZ == 0 {
		goto cC
	}
	kA = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, b8, eX, eY)
	a = m.M
	e0 = kA
cD:
	e1 = 0
	if e1 <= e0 {
		goto cE
	}
	d = l1
	e = e1
	f = 83
	goto a
cC:
	kB = m.Env.PyObject_SetAttr(m, b8, eX, eY)
	a = m.M
	e0 = kB
	goto cD
cE:
	kC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[457])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if e4 == 0 {
		goto cF
	}
	kE = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, b9, e2, e3)
	a = m.M
	e5 = kE
cG:
	e6 = 0
	if e6 <= e5 {
		goto cH
	}
	d = l1
	e = e6
	f = 84
	goto a
cF:
	kF = m.Env.PyObject_SetAttr(m, b9, e2, e3)
	a = m.M
	e5 = kF
	goto cG
cH:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = 85
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[458])))
	w = Fn6030(m, kH)
	a = m.M
	if w == ca {
		d = l1
		e = ca
		f = cb
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kJ = m.G23
	if kI == kJ {
		goto cI
	}
	fb = b + 20
	aC = w
	ce = 0
	fc = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	kK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kK
	J = Fn6031(m, aC, fb, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn6015(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	if J == 0 {
		bA = cb
		goto k
	}
	kL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[459])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kM)+76))
	if fg == 0 {
		goto cK
	}
	kN = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, cf, ff, J)
	a = m.M
	fh = kN
cL:
	cg = 0
	if fh < cg {
		d = l1
		e = cg
		f = cb
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fi {
		goto aW
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fj
	if fj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aW:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[446])))
	ab = Fn6030(m, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	fk = 86
	if ab == 0 {
		d = l1
		e = cg
		f = fk
		goto a
	}
	fl = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kT = m.Env.PyObject_SetItem(m, kR, ab, kS)
	a = m.M
	if fl <= kT {
		goto cM
	}
	h2 = 0
	h3 = fk
	h4 = fl
	goto S
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e7 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e7 + 1
cN:
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e8 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = e8 + 1
cO:
	e9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	fb = b + 16
	aC = cc
	ce = cd
	fc = 2
	goto cJ
cK:
	kO = m.Env.PyObject_SetAttr(m, cf, ff, J)
	a = m.M
	fh = kO
	goto cL
cM:
	fm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn6163(m, l1, b+60, b+56, b+52)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fo {
		bk = K
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fo + 1
	kU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = kU
cP:
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[460])))
	kW = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto cQ
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, bk, fp)
	a = m.M
	x = kX
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x != 0 {
		goto cS
	}
	aE = K
	aF = 0
	goto i
cQ:
	kY = m.Env.PyObject_GetAttr(m, bk, fp)
	a = m.M
	x = kY
	goto cR
cS:
	kZ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[461])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k0 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fs == 0 {
		goto cT
	}
	k1 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ch, fr)
	a = m.M
	L = k1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		aE = K
		aF = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k3
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ac = m.Env.PyObject_VectorcallMethod(m, k5, b+16, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn6015(m, K)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto a0
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	if ac == bl {
		aE = bl
		aF = bl
		goto i
	}
	fx = Fn6152(m, l0, ac, b+76)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	if fx == 1 {
		goto bH
	}
	if fx != 0 {
		aE = 0
		aF = fA
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fB {
		goto a2
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fC
	if fC != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = k6
	goto am
cT:
	k2 = m.Env.PyObject_GetAttr(m, ch, fr)
	a = m.M
	L = k2
	goto cU
bF:
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fM {
		aH = ad
		bo = ae
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM + 1
	aH = ad
	bo = ae
	goto E
bG:
	le = Fn6070(m, aH, aI)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fN {
		goto a3
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fO
	if fO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a3:
	Fn6064(m, l1, aH, aG, bo)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	if le == cj {
		goto cV
	}
	ck = m.G1
	Fn6036(m, ck+88922, 89, ck+816)
	a = m.M
	Fn6155(m, l1, b+72, b+68, b+64)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[462])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fQ == 0 {
		goto cW
	}
	lg = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, cl, fP)
	a = m.M
	j = lg
cX:
	fR = 0
	fS = 91
	if j == fR {
		hB = fS
		goto Z
	}
	li = m.G9
	if j == li {
		goto a4
	}
	lj = m.G10
	if j == lj {
		goto a4
	}
	lk = m.G5
	if j != lk {
		goto cY
	}
a4:
	ll = m.G9
	f4 = base.B2i32(j == ll)
cZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	if f4 == 0 {
		goto c0
	}
	lp = m.Env.PyThreadState_Get(m)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6064(m, lp, lq, lr, ls)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	ai = bs
	aj = 92
	goto d
cV:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if aJ != 0 {
		goto c1
	}
	fW = 0
	aK = fW
	bp = fW
O:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[463])))
	aL = Fn6030(m, ln)
	a = m.M
	if aL != 0 {
		goto c2
	}
	ai = 0
	aj = 95
	goto d
cW:
	lh = m.Env.PyObject_GetAttr(m, cl, fP)
	a = m.M
	j = lh
	goto cX
cY:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fT <= fU {
		f4 = fU
		goto cZ
	}
	a0 = fT
	a1 = j
	a2 = fS
	a3 = 0
	goto f
c1:
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fX + 1
c3:
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if ag == 0 {
		aK = af
		bp = 0
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fY {
		aK = af
		bp = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY + 1
	aK = af
	bp = ag
	goto O
c2:
	lo = Fn6070(m, aK, aL)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto a6
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	Fn6064(m, l1, aK, aJ, bp)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	if lo == 0 {
		ai = bq
		aj = 89
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f1
	if br == f1 {
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		goto h
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto h
c0:
	f7 = 93
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[464])))
	y = Fn6030(m, lu)
	a = m.M
	if y == 0 {
		hB = f7
		goto Z
	}
	lv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lw = m.G23
	if lv == lw {
		goto c4
	}
	ah = y
	gc = b + 20
	bt = 0
	gd = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	co = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ly
	O = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[467])))
	if O == 0 {
		gk = ah
		gl = bt
		goto c6
	}
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ge + 1
c7:
	aM = m.Env.PyObject_Vectorcall(m, ah, gc, gd, O)
	a = m.M
	Fn6015(m, bt)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gf {
		goto a7
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gg
	if gg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		goto a8
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	if aM != 0 {
		goto c8
	}
	gj = 0
	gk = gj
	gl = gj
c6:
	a0 = gk
	a1 = 0
	a2 = f7
	a3 = gl
	goto f
c4:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f8 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f8 + 1
c9:
	f9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f9 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = f9 + 1
da:
	ga = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	ah = cm
	gc = b + 16
	bt = cn
	gd = 2
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		z = aM
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = lz
db:
	lA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lB = m.G23
	if lA == lB {
		goto dc
	}
	aN = z
	cr = 0
	gs = b + 16 | 4
	gt = -2147483645
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	lC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lE
	aO = Fn6031(m, aN, gs, gt)
	a = m.M
	Fn6015(m, cr)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gu {
		goto ba
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gv
	if gv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ba:
	gw = 0
	gx = 94
	if aO != 0 {
		goto bD
	}
	ai = gw
	aj = gx
	goto d
dc:
	cp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gn + 1
de:
	gp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp + 1
df:
	gq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gq {
		goto bb
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gr
	if gr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bb:
	aN = cp
	cr = cq
	gs = b + 16
	gt = 4
	goto dd
ai:
	d = l1
	e = hy
	f = 100
	goto a
bw:
	hj = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[442])))
	cz = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[445])))
	ma = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cz, ma)
	a = m.M
	if aW == 0 {
		goto dg
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hk {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hk + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = aW
di:
	hn = 0
	me = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mg = m.Env.PyObject_SetItem(m, me, aX, mf)
	a = m.M
	if mg < hn {
		hq = hn
		goto bc
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ho {
		goto m
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hp
	if hp == 0 {
		hx = aX
		goto bB
	}
	goto m
by:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bd
	}
	l6 = m.G18
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, hh, l7)
	a = m.M
	if l8 != 0 {
		goto dj
	}
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	d = l1
	e = hi
	f = 100
	goto a
ae:
	d = l1
	e = bz
	f = 99
	goto a
bt:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto be
	}
	lX = m.G18
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, g8, lY)
	a = m.M
	if lZ != 0 {
		goto dk
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	d = l1
	e = g9
	f = 99
	goto a
ac:
	d = l1
	e = g7
	f = 98
	goto a
bq:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto bf
	}
	lP = m.G18
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, gX, lQ)
	a = m.M
	if lR != 0 {
		goto dl
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	d = l1
	e = gY
	f = 98
	goto a
bf:
	cu = Fn6039(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	if cu != 0 {
		aR = cu
		goto bs
	}
	g7 = 0
	goto ac
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
be:
	cw = Fn6039(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	if cw == 0 {
		goto ae
	}
	aU = cw
	goto bv
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
bd:
	cy = Fn6039(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	if cy != 0 {
		aY = cy
		goto bA
	}
	hy = 0
	goto ai
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
bc:
	d = l1
	e = hq
	f = 102
	goto a
dg:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto bg
	}
	mb = m.G18
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, hl, mc)
	a = m.M
	if md != 0 {
		goto dm
	}
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hm
	d = l1
	e = hm
	f = 102
	goto a
bg:
	cA = Fn6039(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	if cA != 0 {
		aX = cA
		goto di
	}
	hq = 0
	goto bc
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
c:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6164(m, R, mP, mQ, mR)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6015(m, mS)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6015(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	mU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6015(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	d = R
	e = S
	f = B
	goto a
Y:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	goto l
bn:
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[445])))
	an = Fn6030(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	hY = 102
	if an == 0 {
		B = hY
		goto c
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mI = m.Env.PyObject_SetItem(m, mG, an, mH)
	a = m.M
	if mI < 0 {
		B = hY
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto l
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto l
	}
	h1 = an
	goto Y
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, b, az, aW, dx, aX, ac, aY, d, dy, aA, dz, H, aZ, a0, dA int32
	var dB, dC, a1, n, dD, a2, dE, dF, dG, dH, a3, dI, dJ, dK, dL, a4 int32
	var dM, dN, dO, dP, a5, dQ, dR, dS, dT, a6, dU, dV, dW, dX, dY, ad int32
	var aB, a7, a8, a9, ba, bb, I, bc, bd, dZ, d0, d1, d2, ae, be, bf int32
	var bg, bh, bi, c, bj, bk, d3, d4, bl, bm, aC, bn, d5, bo, af, bp int32
	var bq, J, d6, d7, d8, d9, aD, br, bs, bt, bu, ea, eb, ec, bv, ag int32
	var bw, K, bx, L, N, by, i, bz, aE, bA, bB, aF, ed, aG, B, O int32
	var bC, bD, bE, aH, ee, bF, bG, ef, eg, eh, bH, ei, ej, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, P, l, Q, bR, ah, bS, bT, bU, ai, ek int32
	var aI, z, el, bV, aJ, bW, aK, bX, em, C, q, r, bY, bZ, en, aL int32
	var eo, R, b0, b1, ep, eq, er, b2, s, es, b3, et, b4, eu, ev, o int32
	var b5, b6, ew, ex, aj, ak, b7, b8, b9, ca, D, S, cb, cc, T, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aM, cr, ey int32
	var U, al, cs, ct, p, cu, am, cv, cw, cx, cy, cz, an, cA, cB, v int32
	var cC, ez, ao, A, w, eA, cD, eB, eC, eD, eE, eF, aN, cE, aO, cF int32
	var eG, cG, aP, cH, eH, eI, aQ, ap, eJ, aR, eK, V, cI, cJ, eL, eM int32
	var eN, cK, t, eO, cL, eP, cM, eQ, eR, u, cN, cO, cP, eS, eT, aS int32
	var aT, cQ, cR, cS, cT, E, W, cU, cV, eU, aq, cW, cX, cY, cZ, c0 int32
	var c1, c2, F, ar, as, eV, eW, at, c3, c4, c5, c6, c7, c8, au, j int32
	var k, c9, av, da, db, dc, dd, X, de, df, aU, dg, aV, e, f, g int32
	var h, aw, dh, di, x, Y, Z, y, ax, dj, dk, dl, dm, ay, dn, do int32
	var dp, dq, dr, aa, G, ds, dt, du, dv, ab int32
	var eX int64
	_, _, _, _, _, _, _, _, _ = dG, dK, dO, dS, dW, d9, ec, eh, eW
	dw = m.G0
	b = dw - 176
	m.G0 = b
	if l2 == 0 {
		goto F
	}
	az = 0
	aW = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aW < az {
		ab = az
		goto d
	}
	if aW == 0 {
		goto F
	}
	dx = m.G1
	Fn9048(m, dx+31321, l2)
	a = m.M
	ab = az
d:
	m.G0 = b + 176
	return ab
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX + 1
ad:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	aY = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[468])))
	aA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[469])))
	dz = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aA, dz)
	a = m.M
	if H == ac {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		n = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 1
	n = H
G:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != 0 {
		goto af
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 29673
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, a2+54049, b)
	a = m.M
e:
	dg = 0
	e = n
	f = dg
	g = 745
	h = dg
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	x = e
	Y = f
	Z = g
	y = h
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ax == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ay == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	dr = m.G1
	Fn8917(m, dr+31298, Z, dr+2374)
	a = m.M
	aa = 0
	G = Y
H:
	if G == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < du {
		ab = aa
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dv
	if dv != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ab = aa
	goto d
n:
	aV = 0
	e = aV
	f = aV
	g = 745
	h = aV
	goto a
ae:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ag
	}
	dA = m.G18
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, a0, dB)
	a = m.M
	if dC == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	a1 = Fn8930(m, aA)
	a = m.M
	if a1 == 0 {
		goto n
	}
	n = a1
	goto G
af:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dH == 0 {
		a3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + 3482
		dI = m.G16
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, a3+54049, b+16)
		a = m.M
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dL == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 3459
		dM = m.G16
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, a4+54049, b+32)
		a = m.M
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dP == 0 {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 17124
		dQ = m.G16
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, a5+54049, b+48)
		a = m.M
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dT == 0 {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6 + 53272
		dU = m.G16
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, a6+54049, b+64)
		a = m.M
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dY = m.G23
	if dX == dY {
		goto ah
	}
	bb = 0
	I = n
	bc = b + 128 | 4
	bd = -2147483643
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d0
	eX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ
	d2 = Fn8911(m, I, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto aj
	}
	bj = 0
	x = bj
	Y = bg
	Z = 745
	y = bj
	goto f
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bb = ad
	I = aB
	bc = b + 128
	bd = 6
	goto ai
aj:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G32
	if bk == d3 {
		goto am
	}
	d4 = m.G31
	if bk != d4 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != 2 {
		J = bl
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bn {
		bo = bm
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bn + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = d5
ao:
	af = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	L = aC
	N = af
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aq
	}
	P = L
	l = N
	Q = b + 172
g:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if ah == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	bU = b + 132
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aI = ek
ar:
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if z == 0 {
		goto as
	}
	el = m.G5
	if z != el {
		goto at
	}
as:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bV != 0 {
		aI = bV
		goto ar
	}
	aJ = 0
	C = aJ
	q = aJ
	r = aJ
au:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[468])))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[470])))
	eo = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, en, aL, eo)
	a = m.M
	if R == bY {
		goto av
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		s = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b0 + 1
	s = R
M:
	es = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[471])))
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b4 == 0 {
		goto aw
	}
	eu = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	o = eu
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o == 0 {
		p = s
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G23
	if ew == ex {
		goto ay
	}
	D = 0
	S = o
	cb = bU
	cc = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	T = Fn8911(m, S, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if D == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto O
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	if T == ch {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ck
	if q == ck {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if C == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cr {
		aa = aM
		G = l
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = ey
	G = l
	goto H
u:
	e = B
	f = 0
	g = bz
	h = aU
	goto a
Q:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	P = bO
	l = bP
	Q = bQ
	goto g
aq:
	bL = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	bM = b + 172
	if bL != 0 {
		P = L
		l = N
		Q = bM
		goto g
	}
	bN = c
	bO = L
	bP = N
	bQ = bM
	goto Q
an:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	bz = 745
	if i != 0 {
		goto aB
	}
	aE = 0
	e = aE
	f = aE
	g = bz
	h = aE
	goto a
aC:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aD:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		L = ag
		N = K
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	L = ag
	N = K
	goto L
K:
	if J < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	d6 = m.G1
	d7 = m.G26
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+99663, b+80)
	a = m.M
	goto n
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq == 2 {
		goto aC
	}
	J = bq
	goto K
aE:
	aD = 0
	br = 745
	if !(aD <= J) {
		bs = 0
		e = bs
		f = bs
		g = br
		h = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bt = m.G1
	if J == 1 {
		goto aF
	}
	bu = 20997
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + bu
	ea = m.G26
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bt+42843, b+96)
	a = m.M
	bv = 0
	e = bv
	f = bv
	g = br
	h = aD
	goto a
aF:
	bu = 100125
	goto aG
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	B = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if B == aF {
		bC = aF
		goto aH
	}
	O = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	if O != 0 {
		goto aI
	}
	bC = 1
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto S
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	ee = Fn9084(m)
	a = m.M
	if ee != 0 {
		aU = aH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bF = m.G1
	if B != 0 {
		goto aJ
	}
	bG = 20997
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF + bG
	ef = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, bF+42843, b+112)
	a = m.M
	aU = aH
	goto u
aI:
	bH = 0
	ei = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ej = Fn9083(m, ei, 2)
	a = m.M
	if ej < bH {
		aU = bH
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI <= 1073741823 {
		goto aL
	}
	P = B
	l = O
	Q = b + 164
	goto g
aJ:
	bG = 100125
	goto aK
aL:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	bK = b + 164
	if bJ == 0 {
		bN = i
		bO = B
		bP = O
		bQ = bK
		goto Q
	}
	P = B
	l = O
	Q = bK
	goto g
at:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
aN:
	em = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	C = z
	q = aK
	r = em
	goto au
c:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	am = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if am == cu {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	if p == cx {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	ez = m.G65
	ao = 747
	if cC == v {
		j = ao
		k = v
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ez)))
	if A == w {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	if cD&67108864 == 0 {
		goto aO
	}
	eB = Fn8935(m, A, w)
	a = m.M
	aQ = eB
T:
	if aQ == 0 {
		j = ao
		k = v
		goto b
	}
y:
	ap = m.G1
	Fn8917(m, ap+31298, 747, ap+2374)
	a = m.M
	Fn8918(m, ai, b+172, b+164, b+168)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[468])))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[470])))
	eK = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aR, eK)
	a = m.M
	if V == 0 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cI + 1
	t = V
U:
	eO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[472])))
	eP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cM == 0 {
		goto aQ
	}
	eQ = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, t, cL)
	a = m.M
	u = eQ
aR:
	cN = 749
	if u != 0 {
		goto aS
	}
	j = cN
	k = t
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = C
	if av == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	if dd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	X = 0
	if r == X {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = X
	f = l
	g = j
	h = k
	goto a
av:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto V
	}
	ep = m.G18
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b1, eq)
	a = m.M
	if er != 0 {
		goto aT
	}
	p = 0
	goto c
V:
	b2 = Fn8930(m, aL)
	a = m.M
	if b2 != 0 {
		s = b2
		goto M
	}
	p = 0
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aw:
	ev = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	o = ev
	goto ax
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b8 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	D = aj
	S = ak
	cb = b + 128
	cc = 2
	goto az
aA:
	U = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == U {
		p = U
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cs {
		p = U
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ct
	if ct != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = U
	goto c
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	if -1 < eD {
		goto h
	}
	if -1 < cD {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if eE&1073741824 == 0 {
		goto h
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eF&64 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aN == 0 {
		goto aW
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if cE < 1 {
		j = ao
		k = v
		goto b
	}
	aO = aN + 16
	cF = cE
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eG == w {
		goto y
	}
	cG = cF + -1
	if cG == 0 {
		j = ao
		k = v
		goto b
	}
	aO = aO + 4
	cF = cG
	goto aX
h:
	eI = m.Env.PyErr_GivenExceptionMatches(m, A, w)
	a = m.M
	aQ = eI
	goto T
aW:
	aP = A
aY:
	if aP == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cH != w {
		aP = cH
		goto aY
	}
	goto y
aZ:
	eH = m.G21
	aQ = base.B2i32(w == eH)
	goto T
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto X
	}
	eL = m.G18
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cJ, eM)
	a = m.M
	if eN != 0 {
		goto a0
	}
	j = 749
	k = v
	goto b
X:
	cK = Fn8930(m, aR)
	a = m.M
	if cK != 0 {
		t = cK
		goto U
	}
	j = 749
	k = v
	goto b
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eR = m.Env.PyObject_GetAttr(m, t, cL)
	a = m.M
	u = eR
	goto aR
aS:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eT = m.G23
	if eS == eT {
		goto a1
	}
	E = 0
	W = u
	cU = -2147483647
	cV = bU
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eU
	aq = Fn8911(m, W, cV, cU)
	a = m.M
	if E == 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto B
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if aq != 0 {
		goto a3
	}
	j = cN
	k = 0
	goto b
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cR + 1
a5:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	E = aT
	W = aS
	cU = 2
	cV = b + 128
	goto a2
a3:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	as = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if as == 0 {
		goto ac
	}
	eV = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if eV == F {
		goto ac
	}
	eW = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
ac:
	at = *(*int32)(unsafe.Add(a, uint32(c2)+88))
	*(*int32)(unsafe.Add(a, uint32(c2)+88)) = as
	if at == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if ar == 0 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if F == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	j = 750
	k = au
	goto b
}
func Fn10511(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn10512(m)
	return a
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hF, b, b7, hG, aV, b8, bj, b9, bk, ca, hH, hI, bl, cb, bm, cc int32
	var aW, hJ, hK, hL, hM, hN, cd, bn, bo, ce, hO, cf, cg, bp, aw, ax int32
	var hP, hQ, hR, hS, ch, c, d, ay, ci, hT, cj, hU, ck, hV, hW, C int32
	var cl, cm, hX, hY, hZ, h0, cn, co, cp, cq, cr, bq, h1, h2, cs, h3 int32
	var br, ct, h4, h5, h6, cu, h7, cv, h8, h9, V, cw, ia, bs, ib, aF int32
	var cx, cy, ic, id, ie, cz, bt, aG, cA, cB, cC, cD, cE, cF, cG, ig int32
	var aX, ih, cH, ii, cI, ij, N, ik, cJ, il, cK, im, in, k, cL, cM int32
	var cN, cO, cP, az, cQ, cR, cS, cT, aY, cU, cV, aA, aB, cW, cX, io int32
	var ip, aC, cY, cZ, c0, c1, bu, aH, c2, c3, c4, c5, iq, c6, ir, is int32
	var Y, bv, aZ, c7, it, bw, iu, aI, c8, c9, iv, iw, ix, da, Z, db int32
	var dc, dd, de, df, dg, dh, iy, iz, di, dj, dk, dl, iA, dm, iB, dn int32
	var iC, iD, aa, do, iE, iF, iG, H, dp, dq, iH, iI, iJ, iK, dr, ds int32
	var dt, du, dv, dw, iL, iM, dx, bx, dy, dz, iN, by, dA, iO, iP, i int32
	var iQ, dB, iR, dC, iS, iT, ab, bz, a0, dD, iU, bA, iV, aJ, dE, dF int32
	var iW, iX, iY, dG, ac, dH, dI, dJ, dK, dL, iZ, a1, i0, dM, i1, i2 int32
	var ad, i3, i4, ae, dN, dO, i5, dP, i6, dQ, i7, i8, dR, dS, dT, dU int32
	var i9, dV, ja, jb, af, bB, a2, dW, jc, bC, jd, aK, dX, dY, je, jf int32
	var jg, dZ, ag, d0, d1, d2, d3, d4, jh, d5, ji, d6, jj, jk, I, d7 int32
	var d8, d9, jl, ea, eb, bD, aL, ec, x, ed, ee, ef, bE, eg, eh, ei int32
	var ej, jm, ek, jn, el, jo, jp, z, em, en, jq, jr, O, eo, bF, ep int32
	var eq, er, bG, es, et, js, eu, jt, ev, ju, jv, P, jw, ew, jx, ex int32
	var jy, jz, l, ey, ez, jA, jB, jC, jD, eA, eB, eC, ah, eD, jE, eE int32
	var jF, eF, jG, jH, ai, a3, jI, jJ, p, eG, eH, eI, jK, jL, jM, jN int32
	var eJ, eK, aM, jO, eL, jP, eM, jQ, jR, J, a4, eN, jS, eO, jT, eP int32
	var jU, jV, K, eQ, eR, eS, eT, eU, eV, jW, eW, eX, aN, bH, eY, aj int32
	var eZ, e0, jX, jY, jZ, e1, e2, e3, e4, e5, bI, e6, e7, a5, e8, e9 int32
	var fa, a6, j0, j1, j2, bJ, bK, bL, j3, bM, j4, j5, j6, j7, j8, bN int32
	var fb, j9, fc, ka, kb, D, fd, fe, kc, kd, ff, fg, bO, fh, fi, fj int32
	var fk, fl, ke, fm, kf, kg, kh, ki, kj, Q, kk, fn, kl, fo, km, kn int32
	var R, ko, fp, kp, fq, kq, kr, n, bP, fr, fs, ks, kt, ku, kv, ft int32
	var fu, fv, ak, fw, kw, fx, kx, fy, ky, kz, al, kA, kB, q, fz, fA int32
	var kC, kD, kE, kF, fB, fC, fD, am, fE, kG, fF, kH, fG, kI, kJ, an int32
	var kK, kL, kM, aO, fH, fI, fJ, kN, aP, fK, fL, kO, ao, kP, fM, kQ int32
	var fN, kR, kS, fO, fP, fQ, fR, bQ, bR, kT, kU, kV, fS, ap, fT, kW int32
	var fU, kX, fV, kY, kZ, S, a7, k0, fW, k1, fX, k2, k3, E, fY, fZ int32
	var k4, k5, k6, k7, f0, f1, f2, f3, f4, k8, f5, k9, aQ, f6, f7, bS int32
	var T, r, f8, la, f9, lb, ga, lc, ld, gb, gc, gd, le, ge, lf, gf int32
	var lg, lh, F, gg, li, lj, lk, ll, gh, gi, gj, gk, lm, gl, ln, gm int32
	var lo, lp, A, gn, gp, gq, lq, lr, aD, gr, bT, gs, gt, gu, bU, bV int32
	var gv, gw, gx, gy, G, o, ls, gz, lt, gA, lu, lv, a8, bW, bX, gB int32
	var bY, lw, gC, aR, lx, j, gD, gE, bZ, gF, gG, gH, gI, ly, gJ, lz int32
	var gK, lA, lB, lC, lD, lE, lF, gL, lG, aq, b0, b1, gM, aE, ar, gN int32
	var gO, gP, gQ, gR, lH, gS, lI, gT, lJ, lK, gU, gV, gW, gX, lL, gY int32
	var lM, gZ, lN, lO, as, g0, lP, lQ, g1, g2, g3, g4, lR, g5, lS, g6 int32
	var lT, lU, lV, lW, g7, g8, g9, lX, lY, ha, aS, hb, hc, hd, he, hf int32
	var hg, b2, b3, b4, hh, W, X, s, t, u, v, hi, hj, at, au, av int32
	var e, f, g, h, a9, hk, hl, hm, hn, w, y, B, ba, ho, hp, bb int32
	var hq, hr, hs, lZ, b5, bc, bd, b6, ht, L, U, hu, hv, be, hw, hx int32
	var bf, hy, hz, aT, bg, l4, l5, l6, bh, hA, hB, bi, hC, hD, hE, aU int32
	var l7 int64
	_, _, _ = hL, lF, l6
	hF = m.G0
	b = hF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b7 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	l7 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l7
	if l3 == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto j
	}
	if aV == 0 {
		goto E
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto F
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 92796
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 20997
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aW+99579, b+16)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bi == 0 {
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hC {
		goto o
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hD
	if hD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	hE = m.G1
	Fn10885(m, hE+92777, 1171, hE+2805)
	a = m.M
	aU = 0
l:
	m.G0 = b + 128
	return aU
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bh == 0 {
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hA {
		goto k
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hB
	if hB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + 92796
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg + 20997
	l4 = m.G15
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, bg+99579, b+48)
	a = m.M
	goto j
bc:
	aT = aw + 2
	goto i
bd:
	aT = aw + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
be:
	hT = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[475])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ck == 0 {
		goto bf
	}
	hV = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	C = hV
bg:
	cl = 1174
	if C != 0 {
		goto bh
	}
	cm = 0
	e = cm
	f = d
	g = cm
	h = cl
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a9 == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto p
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	if g == 0 {
		w = e
		y = f
		B = h
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hm {
		w = e
		y = f
		B = h
		goto c
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hn
	if hn != 0 {
		w = e
		y = f
		B = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = e
	y = f
	B = h
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ho {
		goto q
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hp
	if hp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto r
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	hs = m.G1
	Fn10885(m, hs+92777, B, hs+2805)
	a = m.M
	if w != 0 {
		goto bi
	}
	L = 0
	U = y
h:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto G
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf == 0 {
		aU = L
		goto l
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hy {
		aU = L
		goto l
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hz
	if hz != 0 {
		aU = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aU = L
	goto l
H:
	cd = (2 - l2) & 3
	if cd == 0 {
		bp = l2
		goto bj
	}
	bn = l2
	bo = b + 80 + l2<<2
	ce = cd
bk:
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hO == 0 {
		aT = bn
		goto i
	}
	cf = bn + 1
	cg = ce + -1
	if cg != 0 {
		bn = cf
		bo = bo + 4
		ce = cg
		goto bk
	}
	bp = cf
bj:
	if uint32(l2+1) < 3 {
		goto m
	}
	aw = bp
	ax = b + 80 + bp<<2
bl:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hP == 0 {
		aT = aw
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if hQ != 0 {
		goto bm
	}
	aT = aw + 1
	goto i
a9:
	hM = m.G1
	hN = Fn11038(m, l3, b8, b+88, b+80, l2, aV, hM+92796)
	a = m.M
	if hN < 0 {
		goto j
	}
	goto H
E:
	if l2 != 2 {
		goto bb
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	goto m
F:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ca {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ca + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	hH = m.G1
	hI = Fn11038(m, l3, b8, b+88, b+80, l2, aV, hH+92796)
	a = m.M
	if hI < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto H
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	goto F
bm:
	hR = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if hR == 0 {
		goto bc
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if hS == 0 {
		goto bd
	}
	ch = aw + 4
	if ch != 2 {
		aw = ch
		ax = ax + 16
		goto bl
	}
	goto m
bf:
	hW = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	C = hW
	goto bg
I:
	if 1073741823 < b5 {
		L = bc
		U = bd
		goto h
	}
	ht = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ht
	if ht != 0 {
		L = bc
		U = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	L = bc
	U = bd
	goto h
bh:
	hX = m.G9
	if C == hX {
		goto J
	}
	hY = m.G10
	if C == hY {
		goto J
	}
	hZ = m.G5
	if C != hZ {
		goto br
	}
J:
	h0 = m.G9
	cp = base.B2i32(C == h0)
bs:
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if cp != 0 {
		goto bt
	}
	bq = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[476])))
	cs = Fn11185(m, d, h2)
	a = m.M
	if cs < bq {
		at = bq
		au = d
		av = cl
		goto g
	}
	if cs == 0 {
		goto bu
	}
bt:
	h3 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[477])))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		L = br
		U = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[477])))
	L = h5
	U = d
	goto h
g:
	e = at
	f = au
	g = 0
	h = av
	goto a
b:
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		at = s
		au = u
		av = v
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		at = s
		au = u
		av = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	at = s
	au = u
	av = v
	goto g
br:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cn <= co {
		cp = co
		goto bs
	}
	s = cn
	t = C
	u = d
	v = 1174
	goto b
bu:
	h6 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[478])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if cv == 0 {
		goto bv
	}
	h8 = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	V = h8
bw:
	if V != 0 {
		goto bx
	}
	e = bq
	f = d
	g = 0
	h = 1178
	goto a
bv:
	h9 = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	V = h9
	goto bw
bx:
	cw = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[479])))
	bs = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[480])))
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bs, ib)
	a = m.M
	if aF == 0 {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = aF
bA:
	cA = 0
	cB = Fn11059(m, V, aG)
	a = m.M
	if cB < cA {
		cI = cA
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto M
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	cE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cG
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if cB == cG {
		goto bB
	}
	ih = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[481])))
	if aX == 0 {
		goto bC
	}
	ii = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	N = ii
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	if N != 0 {
		goto bE
	}
	w = 0
	y = d
	B = 1180
	goto c
e:
	iQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[478])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dC == 0 {
		goto bF
	}
	iS = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	ab = iS
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	bz = 1193
	a0 = 0
	if ab == a0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	dD = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[479])))
	bA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[482])))
	iV = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bA, iV)
	a = m.M
	if aJ == 0 {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		ac = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE + 1
	ac = aJ
O:
	dH = Fn11059(m, ab, ac)
	a = m.M
	if 0 <= dH {
		goto bI
	}
	s = i
	t = ac
	u = d
	v = 1193
	goto b
bB:
	iq = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[478])))
	if aX == 0 {
		goto bJ
	}
	ir = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = ir
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	bv = 1183
	aZ = 0
	if Y == aZ {
		at = aZ
		au = d
		av = bv
		goto g
	}
	c7 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[479])))
	bw = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[482])))
	iu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, it, bw, iu)
	a = m.M
	if aI == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c8 {
		Z = aI
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c8 + 1
	Z = aI
P:
	db = 0
	dc = Fn11059(m, Y, Z)
	a = m.M
	if db <= dc {
		goto bM
	}
	s = db
	t = Z
	u = d
	v = 1183
	goto b
bC:
	ij = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	N = ij
	goto bD
L:
	s = cI
	t = V
	u = d
	v = 1178
	goto b
by:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto Q
	}
	ic = m.G18
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, cy, id)
	a = m.M
	if ie != 0 {
		goto bN
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	cI = cz
	goto L
Q:
	bt = Fn10904(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	if bt != 0 {
		aG = bt
		goto bA
	}
	s = 0
	t = V
	u = d
	v = 1178
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bE:
	ik = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[483])))
	il = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if cK == 0 {
		goto bO
	}
	im = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, N, cJ)
	a = m.M
	k = im
bP:
	if k != 0 {
		goto bQ
	}
	cL = 0
	e = cL
	f = d
	g = cL
	h = 1180
	goto a
bO:
	in = m.Env.PyObject_GetAttr(m, N, cJ)
	a = m.M
	k = in
	goto bP
bQ:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = m.Env.PyObject_Size(m, k)
	a = m.M
	if cP == -1 {
		w = k
		y = d
		B = 1181
		goto c
	}
	az = m.Env.PyLong_FromSsize_t(m, cP)
	a = m.M
	if az == 0 {
		e = k
		f = d
		g = cO
		h = 1181
		goto a
	}
	cQ = Fn11084(m, d, az)
	a = m.M
	if !(0 <= cQ) {
		s = k
		t = az
		u = d
		v = 1181
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	if cQ == 0 {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bR:
	aY = 1182
	cU = 0
	cV = m.Env.PyObject_Size(m, k)
	a = m.M
	if cV == -1 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aA = m.Env.PyLong_FromSsize_t(m, cV)
	a = m.M
	if aA == 0 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aB = Fn11179(m, d, aA, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB == 0 {
		e = k
		f = d
		g = aA
		h = aY
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto T
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	if cX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, ip, b+88, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	if aC == bu {
		e = k
		f = d
		g = bu
		h = aY
		goto a
	}
	aH = Fn11085(m, k, aC, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	if aH == 0 {
		s = k
		t = aC
		u = d
		v = 1182
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(c4 <= 1073741823) {
		i = aH
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		i = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aH
	goto e
bJ:
	is = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = is
	goto bK
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bS
	}
	iv = m.G18
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, c9, iw)
	a = m.M
	if ix == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	da = Fn10904(m, bw)
	a = m.M
	if da == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	Z = da
	goto P
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if dc == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	di = 0
	dj = m.Env.PyObject_VectorcallMethod(m, iz, b+88, int32(-2147483646), di)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if dj != 0 {
		i = dj
		goto e
	}
	e = 0
	f = d
	g = di
	h = 1184
	goto a
bT:
	iA = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[481])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dn == 0 {
		goto bV
	}
	iC = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	aa = iC
bW:
	if aa != 0 {
		goto bX
	}
	do = 0
	e = do
	f = d
	g = do
	h = 1188
	goto a
bV:
	iD = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	aa = iD
	goto bW
bX:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[485])))
	iG = m.G9
	H = Fn11186(m, aa, iF, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		s = 0
		t = aa
		u = d
		v = 1188
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto aa
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	iH = m.G9
	if H == iH {
		goto ab
	}
	iI = m.G10
	if H == iI {
		goto ab
	}
	iJ = m.G5
	if H != iJ {
		goto bY
	}
ab:
	iK = m.G9
	dt = base.B2i32(H == iK)
bZ:
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if dt == 0 {
		goto b0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, iM, b+88, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if bx != 0 {
		i = bx
		goto e
	}
	e = 0
	f = d
	g = dx
	h = 1189
	goto a
bY:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bZ
	}
	e = dr
	f = d
	g = 0
	h = 1188
	goto a
b0:
	iN = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[477])))
	dA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dA {
		i = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dA + 1
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[477])))
	i = iP
	goto e
bF:
	iT = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	ab = iT
	goto bG
bH:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto b2
	}
	iW = m.G18
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dF, iX)
	a = m.M
	if iY == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dG = Fn10904(m, bA)
	a = m.M
	if dG == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	ac = dG
	goto O
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		goto ae
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dJ
	if dJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto af
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if dH == 0 {
		goto b3
	}
	i0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[486])))
	if a1 == 0 {
		goto b4
	}
	i1 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	ad = i1
b5:
	if ad != 0 {
		goto b6
	}
	e = i
	f = d
	g = 0
	h = 1194
	goto a
f:
	e = O
	f = x
	g = W
	h = X
	goto a
ag:
	W = hh
	X = 1198
	goto f
t:
	w = O
	y = x
	B = b4
	goto c
u:
	s = O
	t = b2
	u = x
	v = b3
	goto b
n:
	ls = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[487])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if gA == 0 {
		goto b7
	}
	lu = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	a8 = lu
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	bW = 1216
	bX = 0
	if a8 == bX {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if bY == 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if lw == 0 {
		goto ah
	}
	gC = m.G5
	aR = m.Env.PySlice_New(m, gC, a8, gC)
	a = m.M
	if aR == 0 {
		goto ai
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	j = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, G, aR)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		goto aj
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == 0 {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gH {
		goto al
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gI
	if gI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ly = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[487])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gK == 0 {
		goto b9
	}
	lA = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, c, gJ)
	a = m.M
	aq = lA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	b0 = 1217
	b1 = 0
	if aq != 0 {
		goto cb
	}
	e = j
	f = o
	g = b1
	h = b0
	goto a
b3:
	i9 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[478])))
	if a1 == 0 {
		goto cc
	}
	ja = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	af = ja
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	bB = 1195
	a2 = 0
	if af == a2 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	dW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[479])))
	bC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[480])))
	jd = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jc, bC, jd)
	a = m.M
	if aK == 0 {
		goto ce
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dX {
		ag = aK
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX + 1
	ag = aK
am:
	d0 = Fn11059(m, af, ag)
	a = m.M
	if 0 <= d0 {
		goto cf
	}
	s = i
	t = ag
	u = d
	v = 1195
	goto b
b4:
	i2 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	ad = i2
	goto b5
b6:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[476])))
	ae = Fn11187(m, ad, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	if ae == 0 {
		s = i
		t = ad
		u = d
		v = 1194
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	i5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[475])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if dQ == 0 {
		goto cg
	}
	i7 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, ae)
	a = m.M
	dR = i7
ch:
	dS = 0
	if dS <= dR {
		goto ci
	}
	e = i
	f = d
	g = dS
	h = 1194
	goto a
cg:
	i8 = m.Env.PyObject_SetAttr(m, c, dP, ae)
	a = m.M
	dR = i8
	goto ch
ci:
	dT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dT {
		goto ao
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dU
	if dU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = i
	o = d
	goto n
cc:
	jb = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	af = jb
	goto cd
ce:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	je = m.G18
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dY, jf)
	a = m.M
	if jg == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn10904(m, bC)
	a = m.M
	if dZ == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	ag = dZ
	goto am
cf:
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	if d0 == 0 {
		goto ck
	}
	jh = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[488])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if d6 == 0 {
		goto cl
	}
	jj = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	I = jj
cm:
	if I != 0 {
		goto cn
	}
	e = i
	f = d
	g = 0
	h = 1196
	goto a
d:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	la = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[475])))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lb)+76))
	if ga == f8 {
		goto co
	}
	lc = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, r)
	a = m.M
	gb = lc
cp:
	if 0 <= gb {
		goto cq
	}
	b2 = r
	b3 = 1198
	goto u
ar:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = f7
	r = bS
	goto d
as:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if fS == 0 {
		goto cr
	}
	if 1073741823 < ap {
		goto at
	}
	fT = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	kW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[481])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fV == 0 {
		goto cs
	}
	kY = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, fU)
	a = m.M
	S = kY
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S != 0 {
		goto cu
	}
	W = 0
	X = 1200
	goto f
ck:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aM, b+116, b+112, b+108)
	a = m.M
	jO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[481])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eM == 0 {
		goto cv
	}
	jQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	J = jQ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	a4 = 0
	if J == a4 {
		bJ = a4
		bK = a4
		bL = a4
		goto au
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eN {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eN + 1
cx:
	jS = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[488])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eP == 0 {
		goto cy
	}
	jU = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	K = jU
cz:
	if K != 0 {
		goto cA
	}
	eQ = 0
	eT = eQ
	eU = eQ
cB:
	bJ = eT
	bK = eU
	bL = J
au:
	Fn10863(m, bK)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10863(m, j3)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn10863(m, bL)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10863(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	Fn10863(m, bJ)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10863(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	j6 = m.G15
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = Fn10884(m, aM, j7)
	a = m.M
	if j8 != 0 {
		goto cC
	}
	bR = 1208
av:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10887(m, aM, kT, kU, kV)
	a = m.M
	e = i
	f = d
	g = 0
	h = bR
	goto a
cl:
	jk = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	I = jk
	goto cm
cn:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	d8 = Fn11095(m, I, d)
	a = m.M
	if !(0 <= d8) {
		s = i
		t = I
		u = d
		v = 1196
		goto b
	}
	if d8 == 0 {
		goto cE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d9 + 1
cF:
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = jl
	aL = I
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	if 1073741823 < bD {
		x = aL
		goto v
	}
	ec = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		x = aL
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = aL
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ef + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto ax
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	jm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[481])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if el == 0 {
		goto cH
	}
	jo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	z = jo
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	em = 1197
	if z != 0 {
		goto cJ
	}
	e = i
	f = x
	g = 0
	h = em
	goto a
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ea < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
		x = d
		goto v
	}
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	bD = eb
	aL = d
	goto cG
cH:
	jp = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	z = jp
	goto cI
cJ:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = en + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	O = m.Env.PyObject_VectorcallMethod(m, jr, b+88, int32(-2147483645), int32(0))
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if eo < 1073741824 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	if O != 0 {
		goto cM
	}
	e = i
	f = x
	g = bG
	h = em
	goto a
cL:
	bF = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF == 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eq = bF
cO:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto x
cN:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep
	goto cO
cM:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	js = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[481])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if ev == 0 {
		goto cP
	}
	ju = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, c, eu)
	a = m.M
	P = ju
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	if P == 0 {
		hh = bG
		goto ag
	}
	jw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[490])))
	jx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if ex == 0 {
		goto cR
	}
	jy = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, P, ew)
	a = m.M
	l = jy
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto cT
	}
	b4 = 1198
	goto t
cP:
	jv = m.Env.PyObject_GetAttr(m, c, eu)
	a = m.M
	P = jv
	goto cQ
cR:
	jz = m.Env.PyObject_GetAttr(m, P, ew)
	a = m.M
	l = jz
	goto cS
cT:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jA = m.G9
	if l == jA {
		goto aA
	}
	jB = m.G10
	if l == jB {
		goto aA
	}
	jC = m.G5
	if l != jC {
		goto cU
	}
aA:
	jD = m.G9
	eC = base.B2i32(l == jD)
cV:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if eC != 0 {
		goto cW
	}
	if 1073741823 < ah {
		goto aB
	}
	eD = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	jE = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[486])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eF == 0 {
		goto cX
	}
	jG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	ai = jG
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto cZ
	}
	b4 = 1199
	goto t
cU:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eB < eA {
		hh = eA
		goto ag
	}
	eC = eB
	goto cV
cZ:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[476])))
	p = Fn11187(m, ai, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	eG = 1199
	if p != 0 {
		goto c0
	}
	W = 0
	X = eG
	goto f
cW:
	a3 = b + 124
	if 1073741823 < ah {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	if ah == 1073741823 {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		T = a3
		r = l
		goto d
	}
	f7 = a3
	bS = l
	goto ar
cX:
	jH = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	ai = jH
	goto cY
c0:
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jK = m.G9
	if p == jK {
		goto aD
	}
	jL = m.G10
	if p == jL {
		goto aD
	}
	jM = m.G5
	if p != jM {
		goto c1
	}
aD:
	jN = m.G9
	fS = base.B2i32(p == jN)
	goto as
c1:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eJ <= eK {
		fS = eK
		goto as
	}
	W = eJ
	X = eG
	goto f
cv:
	jR = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	J = jR
	goto cw
aE:
	kk = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[481])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fo == 0 {
		goto c2
	}
	km = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	R = km
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if R != 0 {
		goto c4
	}
	w = Q
	y = d
	B = 1212
	goto c
cy:
	jV = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	K = jV
	goto cz
c5:
	if eS == 0 {
		goto c6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eV + 1
c7:
	jW = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = K
	bH = jW
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if 1073741823 < bH {
		aj = aN
		goto y
	}
	eY = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	if eY != 0 {
		aj = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = aN
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	jZ = m.Env.PyObject_VectorcallMethod(m, jY, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jZ
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e8 == a5 {
		bJ = a5
		bK = e5
		bL = a5
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10863(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10863(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10863(m, j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	Q = e8
	goto aE
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
c9:
	eS = Fn11095(m, K, d)
	a = m.M
	if 0 <= eS {
		goto c5
	}
	eT = K
	eU = d
	goto cB
c6:
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(eW < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
		aj = d
		goto y
	}
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	aN = d
	bH = eX
	goto c8
cC:
	bN = m.G1
	Fn10885(m, bN+92777, 1208, bN+2805)
	a = m.M
	Fn10886(m, aM, b+120, b+124, b+104)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[481])))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if fc == 0 {
		goto da
	}
	ka = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	D = ka
db:
	fd = 1211
	if D == 0 {
		bR = fd
		goto av
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fe + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	ff = m.Env.PyObject_VectorcallMethod(m, kd, b+88, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fg {
		goto z
	}
	bO = fg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		fi = bO
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto z
	}
	fi = fh
dd:
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if ff == 0 {
		bR = fd
		goto av
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10863(m, ke)
	a = m.M
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	kf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10863(m, kf)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10863(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	kh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10887(m, aM, kh, ki, kj)
	a = m.M
	Q = ff
	goto aE
da:
	kb = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	D = kb
	goto db
c2:
	kn = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	R = kn
	goto c3
c4:
	ko = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[490])))
	kp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fq == 0 {
		goto de
	}
	kq = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, R, fp)
	a = m.M
	n = kq
df:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	bP = 1212
	if n == 0 {
		bQ = bP
		goto aL
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ks = m.G9
	if n == ks {
		goto aN
	}
	kt = m.G10
	if n == kt {
		goto aN
	}
	ku = m.G5
	if n != ku {
		goto dg
	}
aN:
	kv = m.G9
	fv = base.B2i32(n == kv)
dh:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if fv != 0 {
		goto di
	}
	if 1073741823 < ak {
		goto aO
	}
	fw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	kw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[486])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fy == 0 {
		goto dj
	}
	ky = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	al = ky
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if al != 0 {
		goto dl
	}
	bQ = 1213
aL:
	e = Q
	f = d
	g = 0
	h = bQ
	goto a
de:
	kr = m.Env.PyObject_GetAttr(m, R, fp)
	a = m.M
	n = kr
	goto df
dg:
	ft = 0
	fu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ft <= fu {
		fv = fu
		goto dh
	}
	e = Q
	f = d
	g = ft
	h = bP
	goto a
A:
	kP = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[475])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kQ)+76))
	if fN == 0 {
		goto dm
	}
	kR = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, c, fM, ao)
	a = m.M
	fO = kR
dn:
	fP = 0
	if fP <= fO {
		goto do
	}
	e = Q
	f = d
	g = fP
	h = bP
	goto a
dl:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[476])))
	q = Fn11187(m, al, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto dp
	}
	w = Q
	y = d
	B = 1213
	goto c
di:
	if ak < 1073741824 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ao = n
	goto A
dj:
	kz = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	al = kz
	goto dk
dq:
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if ak == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto B
dp:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kC = m.G9
	if q == kC {
		goto aQ
	}
	kD = m.G10
	if q == kD {
		goto aQ
	}
	kE = m.G5
	if q != kE {
		goto dr
	}
aQ:
	kF = m.G9
	fD = base.B2i32(q == kF)
ds:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if fD == 0 {
		goto dt
	}
	if 1073741823 < am {
		goto aR
	}
	fE = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	kG = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[481])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if fG == 0 {
		goto du
	}
	kI = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	an = kI
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto dw
	}
	w = Q
	y = d
	B = 1214
	goto c
dr:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fB <= fC {
		fD = fC
		goto ds
	}
	e = Q
	f = d
	g = fB
	h = 1213
	goto a
dw:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[485])))
	kM = m.G9
	aO = Fn11186(m, an, kL, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO != 0 {
		goto dx
	}
	bQ = 1214
	goto aL
dt:
	if am < 1073741824 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ao = q
	goto A
du:
	kJ = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	an = kJ
	goto dv
dy:
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if am == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto C
dx:
	fH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		aP = aO
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	kN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = kN
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = kO
	goto A
dm:
	kS = m.Env.PyObject_SetAttr(m, c, fM, ao)
	a = m.M
	fO = kS
	goto dn
do:
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aU:
	G = Q
	o = d
	goto n
cu:
	k0 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[483])))
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fX == 0 {
		goto dA
	}
	k2 = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, S, fW)
	a = m.M
	E = k2
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	if E != 0 {
		goto dC
	}
	b4 = 1200
	goto t
cr:
	a7 = b + 120
	if 1073741823 < ap {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	if ap == 1073741823 {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap == 0 {
		f7 = a7
		bS = p
		goto ar
	}
	T = a7
	r = p
	goto d
cs:
	kZ = m.Env.PyObject_GetAttr(m, c, fU)
	a = m.M
	S = kZ
	goto ct
dA:
	k3 = m.Env.PyObject_GetAttr(m, S, fW)
	a = m.M
	E = k3
	goto dB
dC:
	fY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k4 = m.G9
	if E == k4 {
		goto aW
	}
	k5 = m.G10
	if E == k5 {
		goto aW
	}
	k6 = m.G5
	if E != k6 {
		goto dD
	}
aW:
	k7 = m.G9
	f2 = base.B2i32(E == k7)
dE:
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	k8 = m.G9
	f5 = b + 124
	k9 = m.G10
	if f2 != 0 {
		goto dF
	}
	aQ = k8
dG:
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f6 {
		T = f5
		r = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6 + 1
	T = f5
	r = aQ
	goto d
dD:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dE
	}
	W = f0
	X = 1200
	goto f
dF:
	aQ = k9
	goto dG
co:
	ld = m.Env.PyObject_SetAttr(m, c, f9, r)
	a = m.M
	gb = ld
	goto cp
cq:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aY
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	le = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[475])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if gf == 0 {
		goto dH
	}
	lg = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, c, ge)
	a = m.M
	F = lg
dI:
	gg = 0
	if F != 0 {
		goto dJ
	}
	W = gg
	X = 1201
	goto f
dH:
	lh = m.Env.PyObject_GetAttr(m, c, ge)
	a = m.M
	F = lh
	goto dI
dJ:
	li = m.G9
	if F == li {
		goto aZ
	}
	lj = m.G10
	if F == lj {
		goto aZ
	}
	lk = m.G5
	if F != lk {
		goto dK
	}
aZ:
	ll = m.G9
	gi = base.B2i32(F == ll)
dL:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto a0
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	if gi != 0 {
		goto dM
	}
	G = O
	o = x
	goto n
dK:
	gh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= gh {
		gi = gh
		goto dL
	}
	b2 = F
	b3 = 1201
	goto u
dM:
	lm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[481])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gm == 0 {
		goto dN
	}
	lo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	A = lo
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	gn = 1202
	if A == 0 {
		W = gg
		X = gn
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gp + 1
dP:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aD = m.Env.PyObject_VectorcallMethod(m, lr, b+88, int32(-2147483647), gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if gr < 1073741824 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if aD == bU {
		W = bU
		X = gn
		goto f
	}
	bV = Fn11085(m, O, aD, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	if bV != 0 {
		goto dR
	}
	b2 = aD
	b3 = 1202
	goto u
dN:
	lp = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	A = lp
	goto dO
dQ:
	bT = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gt = bT
dT:
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gu
	if gu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto D
dS:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto D
	}
	gt = gs
	goto dT
dR:
	gv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gv {
		goto a1
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gw
	if gw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto a2
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = bV
	o = x
	goto n
b7:
	lv = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	a8 = lv
	goto b8
b9:
	lG = m.Env.PyObject_GetAttr(m, c, gJ)
	a = m.M
	aq = lG
	goto ca
ai:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	e = G
	f = o
	g = gL
	h = bW
	goto a
ah:
	lB = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	lC = m.G1
	lD = m.G15
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, lC+58385, b)
	a = m.M
	goto ai
cb:
	gM = m.Env.PyObject_Size(m, j)
	a = m.M
	if gM == -1 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE == 0 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	ar = Fn11179(m, aq, aE, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar == 0 {
		w = j
		y = o
		B = 1217
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a4:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gR
	lH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[487])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gT == gR {
		goto dU
	}
	lJ = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, c, gS, ar)
	a = m.M
	gU = lJ
dV:
	gV = 0
	if gV <= gU {
		goto dW
	}
	e = j
	f = o
	g = gV
	h = 1217
	goto a
dU:
	lK = m.Env.PyObject_SetAttr(m, c, gS, ar)
	a = m.M
	gU = lK
	goto dV
dW:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a5:
	lL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[487])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gZ == 0 {
		goto dX
	}
	lN = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c, gY)
	a = m.M
	as = lN
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as != 0 {
		goto dZ
	}
	w = j
	y = o
	B = 1218
	goto c
dX:
	lO = m.Env.PyObject_GetAttr(m, c, gY)
	a = m.M
	as = lO
	goto dY
dZ:
	g0 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[476])))
	g1 = Fn11185(m, as, lQ)
	a = m.M
	if !(g0 <= g1) {
		e = j
		f = o
		g = g0
		h = 1218
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	if g1 == g4 {
		goto d0
	}
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[475])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if g6 == 0 {
		goto d1
	}
	lT = m.G9
	lU = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, c, g5, lT)
	a = m.M
	g7 = lU
d2:
	g8 = 0
	if !(g8 <= g7) {
		e = j
		f = o
		g = g8
		h = 1219
		goto a
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ha = 0
	aS = m.Env.PyObject_VectorcallMethod(m, lY, b+88, int32(-2147483646), ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aS != 0 {
		goto d4
	}
	e = j
	f = o
	g = ha
	h = 1220
	goto a
d1:
	lV = m.G9
	lW = m.Env.PyObject_SetAttr(m, c, g5, lV)
	a = m.M
	g7 = lW
	goto d2
d4:
	hd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hd {
		goto a8
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = he
	if he != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(hf <= 1073741823) {
		L = j
		U = o
		goto h
	}
	hg = hf + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	b5 = hg
	bc = j
	bd = o
	b6 = j
	goto I
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = lZ
	bc = 0
	bd = y
	b6 = w
	goto I
}
