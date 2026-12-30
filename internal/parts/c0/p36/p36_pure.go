//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p35"
	"unsafe"
)

func Fn1771(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, jY, b, dp, jZ, ch, j0, bd, dq, dr, j1, j2, j3, ds, ae, ci int32
	var dt, du, dv, j4, dw, j5, dx, j6, j7, cj, dy, dz, j8, ck, j9, be int32
	var dA, dB, ka, kb, kc, dC, af, dD, dE, dF, kd, dG, ke, dH, kf, kg int32
	var ag, dI, dJ, dK, kh, dL, ki, dM, kj, kk, ah, dN, dO, dP, dQ, kl int32
	var cl, km, bf, dR, dS, kn, ko, kp, dT, F, kq, dU, kr, dV, ks, kt int32
	var aD, dW, dX, bQ, cm, ku, kv, kw, dY, dZ, kx, ky, G, d0, d1, d2 int32
	var d3, cn, d4, kz, co, kA, bg, d5, d6, kB, kC, kD, d7, ai, kE, d8 int32
	var kF, d9, kG, kH, aE, ea, eb, bR, cp, kI, kJ, kK, ec, ed, kL, kM int32
	var aF, ee, ef, eg, eh, ei, ej, bS, cq, kN, kO, kP, ek, el, kQ, kR int32
	var aG, em, en, eo, ep, eq, bT, kS, er, es, et, aH, eu, kT, cr, kU int32
	var bh, ev, ew, kV, kW, kX, ex, aj, ey, ez, eA, kY, eB, kZ, cs, k0 int32
	var bi, eC, eD, k1, k2, k3, eE, ak, k4, eF, k5, eG, k6, k7, aI, eH int32
	var eI, bU, ct, k8, k9, la, eJ, eK, lb, lc, w, eL, eM, eN, eO, ld int32
	var le, eP, eQ, eR, lf, cu, cv, eS, eT, lg, cw, lh, bj, eU, eV, li int32
	var lj, lk, eW, al, eX, eY, eZ, ll, e0, lm, cx, ln, bk, e1, e2, lo int32
	var lp, lq, e3, am, lr, e4, ls, e5, lt, lu, aJ, e6, e7, bV, cy, lv int32
	var lw, lx, e8, e9, ly, lz, q, fa, fb, fc, fd, lA, lB, lC, fe, ff int32
	var fg, lD, cz, cA, fh, fi, lE, cB, lF, bl, fj, fk, lG, lH, lI, fl int32
	var an, fm, fn, fo, fp, lJ, cC, lK, bm, fq, fr, lL, lM, lN, fs, ao int32
	var lO, ft, lP, fu, lQ, lR, aK, fv, fw, bW, cD, lS, lT, lU, fx, fy int32
	var lV, lW, ap, fz, fA, fB, fC, bX, cE, fD, fE, lX, lY, aL, fF, fG int32
	var fH, lZ, fI, l1, fJ, l2, l3, R, fK, fL, l4, l5, aM, fM, fN, fO int32
	var fP, fQ, l6, fR, l7, fS, l8, l9, H, ma, fT, mb, fU, mc, md, aq int32
	var fV, fW, fX, me, mf, fY, fZ, f0, mg, f1, mh, f2, mi, mj, r, mk int32
	var f3, ml, f4, mm, mn, s, bY, f5, f6, cF, aN, f7, mo, f8, cG, f9 int32
	var ga, gb, gc, gd, ge, cH, gf, gg, gh, gi, gj, mp, mq, aO, gk, gl int32
	var gm, cI, mr, gn, ms, gp, mt, mu, x, mv, mw, I, mx, my, S, mz int32
	var mA, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, mB, gC, mC int32
	var gD, mD, mE, T, mF, mG, aP, gE, gF, gG, gH, gI, mH, gJ, mI, gK int32
	var mJ, mK, J, mL, gL, mM, gM, mN, mO, f, gN, gO, gP, cJ, gQ, gR int32
	var cK, gS, mP, mQ, K, cL, gT, gU, mR, mS, gV, gW, mT, mU, gX, mV int32
	var mW, gY, bZ, gZ, g0, mX, g1, mY, g2, mZ, m0, U, g3, cM, m1, m2 int32
	var aQ, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, L, he, hf, hg, hh int32
	var hi, hj, hk, d, m3, m4, aR, hl, hm, hn, m5, ho, m6, hp, m7, m8 int32
	var y, m9, na, N, nb, nc, V, nd, ne, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, nf, hC, ng, hD, nh, ni, z, nj, nk, O, nl int32
	var nm, W, nn, no, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var np, hQ, nq, hR, nr, ns, X, nt, nu, aS, hS, hT, hU, hV, hW, nv int32
	var nw, P, nx, hX, ny, hY, nz, nA, aT, bn, nB, nC, cN, cO, hZ, h0 int32
	var h1, h2, cP, h3, h4, bo, e, h5, h6, h7, h8, cQ, h9, ia, cR, ib int32
	var nD, nE, cS, A, ic, id, nF, nG, ie, ig, nH, nI, ih, ii, ij, ik int32
	var il, nJ, nK, Q, im, nL, in, nM, io, nN, nO, aU, ip, nP, nQ, cT int32
	var cU, iq, ir, is, it, bp, iu, cV, iv, l, iw, ix, iy, iz, iA, bq int32
	var nR, nS, iB, nT, nU, nV, iC, nW, iD, nX, nY, ar, nZ, n0, aV, iE int32
	var iF, iG, iH, iI, iJ, b0, iK, cW, iL, iM, iN, cX, cY, cZ, b1, iO int32
	var n, o, n1, c0, iP, n2, n3, iQ, n4, n5, n6, c, c1, iR, iS, n7 int32
	var n8, n9, oa, iT, ob, c2, iU, iV, c3, oc, iW, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, b2, as, oo, op, aW, iX, iY, iZ, i0, i1 int32
	var i2, c4, i3, i4, oq, i5, b3, or, os, ot, i6, aX, ou, ov, aY, i7 int32
	var i8, ow, br, i9, ja, jb, jc, ox, oy, bs, jd, je, b4, jf, jg, jh int32
	var b5, b6, ji, jj, jk, jl, c5, c6, c7, c8, b7, b8, b9, ca, cb, c9 int32
	var aZ, a0, jm, jn, jo, jp, jq, da, jr, js, cc, jt, Y, Z, db, dc int32
	var dd, de, bt, bu, ju, jv, jw, jx, jy, jz, cd, ce, jA, aa, ab, ac int32
	var ad, cf, bv, at, bw, bx, by, bz, bA, bB, jB, jC, df, dg, dh, di int32
	var dj, dk, dl, dm, au, av, aw, ax, ay, az, aA, aB, jD, jE, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, jF, jG, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, jH, jI, jJ, jK, dn, p int32
	var jL, t, u, v, jM, g, h, i, j, k, jN, aC, B, C, D, E int32
	var cg, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	do = 0
	jY = m.G0
	b = jY - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = do
	dp = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[0])))
	ch = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, ch, j0)
	a = m.M
	if bd == do {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dq {
		ae = bd
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq + 1
	ae = bd
N:
	ci = 0
	dt = m.Env.PyObject_IsInstance(m, l0, ae)
	a = m.M
	if dt != -1 {
		goto bX
	}
	aa = ae
	ab = ci
	ac = 71
	ad = 0
e:
	cf = 0
	bv = cf
	at = aa
	bw = ab
	bx = ac
	by = ad
	bz = cf
	bA = cf
	bB = cf
i:
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	df = bw
	dg = bB
	dh = bx
	di = by
	dj = bv
	dk = bz
	dl = bA
bY:
	dm = 0
	if dk == dm {
		bC = dm
		bD = df
		bE = dg
		bF = dh
		bG = di
		bH = dj
		bI = dl
		goto s
	}
	au = dm
	av = df
	aw = dg
	ax = dh
	ay = di
	az = dj
	aA = dk
	aB = dl
j:
	jD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jD {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jE
	if jE != 0 {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bC = au
	bD = av
	bE = aw
	bF = ax
	bG = ay
	bH = az
	bI = aB
s:
	if bI == 0 {
		a1 = bC
		a2 = bD
		a3 = bE
		a4 = bF
		a5 = bG
		a6 = bH
		goto k
	}
	bJ = bC
	bK = bD
	bL = bE
	bM = bF
	bN = bG
	bO = bH
	bP = bI
P:
	jF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jF {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jG
	if jG != 0 {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a1 = bJ
	a2 = bK
	a3 = bL
	a4 = bM
	a5 = bN
	a6 = bO
k:
	if a1 == 0 {
		g = a2
		h = a3
		i = a4
		j = a5
		k = a6
		goto a
	}
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
t:
	jH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jH {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jI
	if jI != 0 {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	g = a8
	h = a9
	i = ba
	j = bb
	k = bc
a:
	jN = m.G1
	Fn1639(m, jN+47373, i, jN+787)
	a = m.M
	aC = 0
	B = g
	C = h
	D = j
	E = k
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cg == 0 {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jO {
		goto u
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jP
	if jP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jQ {
		goto v
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jR
	if jR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jS {
		goto w
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jT
	if jT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jU {
		goto x
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jV
	if jV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jW {
		goto y
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jX
	if jX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	m.G0 = b + 16
	return aC
c:
	jM = 0
	g = t
	h = jM
	i = u
	j = v
	k = jM
	goto a
b:
	jL = 0
	t = jL
	u = p
	v = jL
	goto c
Q:
	p = 71
	goto b
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bZ
	}
	j1 = m.G11
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, dr, j2)
	a = m.M
	if j3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ds = Fn1646(m, ch)
	a = m.M
	if ds == 0 {
		goto Q
	}
	ae = ds
	goto N
R:
	dn = 0
	aC = jJ
	B = jK
	C = dn
	D = dn
	E = dn
	goto g
l:
	p = 73
	goto b
bX:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if dt == 0 {
		goto b0
	}
	j4 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[3])))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if dx == 0 {
		goto b1
	}
	j6 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l0, dw)
	a = m.M
	cj = j6
b2:
	dy = 0
	if cj != 0 {
		jJ = cj
		jK = dy
		goto R
	}
	t = dy
	u = 72
	v = 0
	goto c
b0:
	dz = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[0])))
	ck = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[2])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, j8, ck, j9)
	a = m.M
	if be == 0 {
		goto b3
	}
	dA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dA {
		af = be
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dA + 1
	af = be
T:
	dD = m.Env.PyObject_IsInstance(m, l0, af)
	a = m.M
	if dD != -1 {
		goto b4
	}
	aa = af
	ab = ci
	ac = 73
	ad = 0
	goto e
b1:
	j7 = m.Env.PyObject_GetAttr(m, l0, dw)
	a = m.M
	cj = j7
	goto b2
b3:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b5
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, dB, kb)
	a = m.M
	if kc == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dC = Fn1646(m, ck)
	a = m.M
	if dC == 0 {
		goto l
	}
	af = dC
	goto T
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if dD == 0 {
		goto V
	}
	kd = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[4])))
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if dH == 0 {
		goto b6
	}
	kf = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, l0, dG)
	a = m.M
	ag = kf
b7:
	if ag == 0 {
		goto l
	}
	dI = m.Env.PyObject_Size(m, ag)
	a = m.M
	if dI == -1 {
		jz = ag
		goto W
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	kh = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[5])))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if dM == 0 {
		goto b8
	}
	kj = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, l0, dL)
	a = m.M
	ah = kj
b9:
	if ah == 0 {
		goto l
	}
	dN = m.Env.PyObject_Size(m, ah)
	a = m.M
	if dN == -1 {
		jz = ah
		goto W
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		goto Y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dP
	if dP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	if dI != dN {
		goto V
	}
	dQ = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[0])))
	cl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[6])))
	km = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cl, km)
	a = m.M
	if bf == 0 {
		goto ca
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dR {
		F = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dR + 1
	F = bf
Z:
	kq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[4])))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dV == 0 {
		goto cb
	}
	ks = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, l0, dU)
	a = m.M
	aD = ks
cc:
	if aD == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dW = b + 4
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[7])))
	cm = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[8])))
	if cm != ku {
		goto ce
	}
	dY = 24
cf:
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ+dY)))
	if dZ == 0 {
		goto aa
	}
	kx = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bQ, dW, -2147483646, 0)
	a = m.M
	G = kx
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ac:
	cn = 0
	if G != 0 {
		goto ch
	}
	t = cn
	u = 75
	v = 0
	goto c
m:
	jA = 0
	aa = cd
	ab = jA
	ac = ce
	ad = jA
	goto e
W:
	cd = jz
	ce = 73
	goto m
ad:
	p = 75
	goto b
ae:
	ju = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ju {
		goto af
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jv
	if jv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	jw = 76
	if bu == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	t = cn
	u = jw
	v = 0
	goto c
A:
	bu = 0
	goto ae
ag:
	p = 78
	goto b
B:
	p = 79
	goto b
C:
	bt = 0
	au = dc
	av = bt
	aw = bt
	ax = dd
	ay = bt
	az = bt
	aA = de
	aB = bt
	goto j
d:
	db = 0
	aC = Y
	B = db
	C = Z
	D = db
	E = db
	goto g
ah:
	Y = jt
	Z = 0
	goto d
ai:
	Y = cv
	Z = eS
	goto d
aj:
	p = 80
	goto b
ak:
	cc = 0
	a7 = jr
	a8 = cc
	a9 = cc
	ba = js
	bb = cc
	bc = cc
	goto t
D:
	p = 81
	goto b
al:
	Y = cA
	Z = fh
	goto d
am:
	p = 82
	goto b
an:
	da = 0
	bJ = da
	bK = jn
	bL = da
	bM = jo
	bN = jp
	bO = da
	bP = jq
	goto P
h:
	jm = 0
	jn = jm
	jo = aZ
	jp = jm
	jq = a0
	goto an
E:
	p = 83
	goto b
ao:
	p = 85
	goto b
n:
	c9 = 0
	bv = c9
	at = b7
	bw = b8
	bx = b9
	by = ca
	bz = c9
	bA = cb
	bB = c9
	goto i
F:
	b7 = c5
	b8 = 0
	b9 = c6
	ca = c7
	cb = c8
	goto n
ap:
	p = 86
	goto b
aq:
	jl = 0
	b7 = ji
	b8 = jl
	b9 = jj
	ca = jl
	cb = jk
	goto n
o:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[9])))
	aR = Fn1635(m, m4)
	a = m.M
	if aR != 0 {
		goto ci
	}
	t = d
	u = 100
	v = cI
	goto c
ar:
	d = 0
	goto o
as:
	hk = 0
	aC = hi
	B = f
	C = hk
	D = hj
	E = hk
	goto g
cd:
	he = 75
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto at
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	if hh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = 0
	u = he
	v = hf
	goto c
V:
	eu = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[0])))
	cr = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[10])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cr, kU)
	a = m.M
	if bh == 0 {
		goto cj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ev {
		aj = bh
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ev + 1
	aj = bh
au:
	ey = m.Env.PyObject_IsInstance(m, l0, aj)
	a = m.M
	if ey != -1 {
		goto ck
	}
	aa = aj
	ab = ci
	ac = 78
	ad = 0
	goto e
b6:
	kg = m.Env.PyObject_GetAttr(m, l0, dG)
	a = m.M
	ag = kg
	goto b7
b8:
	kk = m.Env.PyObject_GetAttr(m, l0, dL)
	a = m.M
	ah = kk
	goto b9
ca:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto cl
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, dS, ko)
	a = m.M
	if kp == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dT = Fn1646(m, cl)
	a = m.M
	if dT == 0 {
		goto ad
	}
	F = dT
	goto Z
cb:
	kt = m.Env.PyObject_GetAttr(m, l0, dU)
	a = m.M
	aD = kt
	goto cc
aa:
	ky = m.Env.PyObject_VectorcallDict(m, bQ, dW, int32(-2147483646), int32(0))
	a = m.M
	G = ky
	goto cg
ce:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+85)))
	if kv&8 == 0 {
		goto aa
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	dY = kw
	goto cf
ch:
	d4 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[0])))
	co = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[6])))
	kA = *(*int32)(unsafe.Add(a, uint32(co)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kz, co, kA)
	a = m.M
	if bg == 0 {
		goto cm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		ai = bg
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
	ai = bg
av:
	kE = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[5])))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if d9 == 0 {
		goto cn
	}
	kG = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, l0, d8)
	a = m.M
	aE = kG
co:
	if aE == 0 {
		bu = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ea = b + 4
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[7])))
	cp = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	if cp != kI {
		goto cp
	}
	ec = 24
cq:
	ed = *(*int32)(unsafe.Add(a, uint32(bR+ec)))
	if ed == 0 {
		goto aw
	}
	kL = m.T0[ed].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, ea, -2147483646, 0)
	a = m.M
	aF = kL
cr:
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto ay
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	if aF == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ei = b + 4
	ej = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[11])))
	cq = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[8])))
	if cq != kN {
		goto cs
	}
	ek = 24
ct:
	el = *(*int32)(unsafe.Add(a, uint32(bS+ek)))
	if el == 0 {
		goto az
	}
	kQ = m.T0[el].(func(*base.Module, int32, int32, int32, int32) int32)(m, bS, ei, -2147483646, 0)
	a = m.M
	aG = kQ
cu:
	em = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	eq = 74
	if aG == 0 {
		p = eq
		goto b
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	kS = m.G9
	er = Fn1637(m, kS, b+4, -2147483647, bT)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	aH = 0
	if er != 0 {
		aC = er
		B = bT
		C = aH
		D = aH
		E = aH
		goto g
	}
	g = bT
	h = aH
	i = eq
	j = aH
	k = aH
	goto a
cm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cv
	}
	kB = m.G11
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d6, kC)
	a = m.M
	if kD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	d7 = Fn1646(m, co)
	a = m.M
	if d7 == 0 {
		goto A
	}
	ai = d7
	goto av
cn:
	kH = m.Env.PyObject_GetAttr(m, l0, d8)
	a = m.M
	aE = kH
	goto co
aw:
	kM = m.Env.PyObject_VectorcallDict(m, bR, ea, int32(-2147483646), int32(0))
	a = m.M
	aF = kM
	goto cr
cp:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+85)))
	if kJ&8 == 0 {
		goto aw
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	ec = kK
	goto cq
az:
	kR = m.Env.PyObject_VectorcallDict(m, bS, ei, int32(-2147483646), int32(0))
	a = m.M
	aG = kR
	goto cu
cs:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kO&8 == 0 {
		goto az
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	ek = kP
	goto ct
cj:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, ew, kW)
	a = m.M
	if kX == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn1646(m, cr)
	a = m.M
	if ex == 0 {
		goto ag
	}
	aj = ex
	goto au
ck:
	ez = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	kY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[0])))
	if ey == 0 {
		goto cx
	}
	kZ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[6])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cs, k0)
	a = m.M
	if bi == 0 {
		goto cy
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eC {
		ak = bi
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eC + 1
	ak = bi
aE:
	k4 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[12])))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if eG == 0 {
		goto cz
	}
	k6 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	aI = k6
cA:
	if aI != 0 {
		goto cB
	}
	dc = 0
	dd = 79
	de = ak
	goto C
cx:
	lg = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[13])))
	lh = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cw, lh)
	a = m.M
	if bj == 0 {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eU {
		al = bj
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU + 1
	al = bj
aF:
	eX = m.Env.PyObject_IsInstance(m, l0, al)
	a = m.M
	if eX != -1 {
		goto cD
	}
	jr = al
	js = 80
	goto ak
cy:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cE
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	eE = Fn1646(m, cs)
	a = m.M
	if eE == 0 {
		goto B
	}
	ak = eE
	goto aE
cz:
	k7 = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	aI = k7
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	eH = b + 4
	eI = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[7])))
	ct = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[8])))
	if ct != k8 {
		goto cF
	}
	eJ = 24
cG:
	eK = *(*int32)(unsafe.Add(a, uint32(bU+eJ)))
	if eK == 0 {
		goto aG
	}
	lb = m.T0[eK].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, eH, -2147483646, 0)
	a = m.M
	w = lb
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aI:
	if w == 0 {
		goto B
	}
	ld = *(*int32)(unsafe.Add(a, uint32(w)+4))
	le = m.G21
	if ld != le {
		goto cI
	}
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eP {
		jt = w
		goto ah
	}
	eQ = eP + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eQ
	cu = eQ
	cv = w
cJ:
	eS = 0
	if 1073741823 < cu {
		goto ai
	}
	eT = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = cv
	Z = eS
	goto d
aG:
	lc = m.Env.PyObject_VectorcallDict(m, bU, eH, int32(-2147483646), int32(0))
	a = m.M
	w = lc
	goto cH
cF:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if k9&8 == 0 {
		goto aG
	}
	la = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eJ = la
	goto cG
cI:
	eR = m.Env.PySequence_Tuple(m, w)
	a = m.M
	if eR == 0 {
		cd = w
		ce = 79
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = lf
	cv = eR
	goto cJ
cC:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto cK
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eV, lj)
	a = m.M
	if lk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eW = Fn1646(m, cw)
	a = m.M
	if eW == 0 {
		goto aj
	}
	al = eW
	goto aF
cD:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	ll = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[0])))
	if eX == 0 {
		goto cL
	}
	lm = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[6])))
	ln = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cx, ln)
	a = m.M
	if bk == 0 {
		goto cM
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		am = bk
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e1 + 1
	am = bk
aK:
	lr = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[12])))
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if e5 == 0 {
		goto cN
	}
	lt = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	aJ = lt
cO:
	if aJ != 0 {
		goto cP
	}
	dc = 0
	dd = 81
	de = am
	goto C
cL:
	lE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[14])))
	lF = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cB, lF)
	a = m.M
	if bl == 0 {
		goto cQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fj {
		an = bl
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj + 1
	an = bl
aL:
	fm = m.Env.PyObject_IsInstance(m, l0, an)
	a = m.M
	if fm != -1 {
		goto cR
	}
	aZ = 82
	a0 = an
	goto h
cM:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	lo = m.G11
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e2, lp)
	a = m.M
	if lq == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn1646(m, cx)
	a = m.M
	if e3 == 0 {
		goto D
	}
	am = e3
	goto aK
cN:
	lu = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	aJ = lu
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e6 = b + 4
	e7 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[7])))
	cy = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[8])))
	if cy != lv {
		goto cT
	}
	e8 = 24
cU:
	e9 = *(*int32)(unsafe.Add(a, uint32(bV+e8)))
	if e9 == 0 {
		goto aM
	}
	ly = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bV, e6, -2147483646, 0)
	a = m.M
	q = ly
cV:
	fa = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto aO
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	if q == 0 {
		goto D
	}
	lA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lB = m.G20
	if lA != lB {
		goto aP
	}
	lC = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if lC == 0 {
		goto aP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		jt = q
		goto ah
	}
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	cz = ff
	cA = q
cW:
	fh = 0
	if 1073741823 < cz {
		goto al
	}
	fi = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = cA
	Z = fh
	goto d
aM:
	lz = m.Env.PyObject_VectorcallDict(m, bV, e6, int32(-2147483646), int32(0))
	a = m.M
	q = lz
	goto cV
cT:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if lw&8 == 0 {
		goto aM
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	e8 = lx
	goto cU
aP:
	fg = m.Env.PySequence_List(m, q)
	a = m.M
	if fg == 0 {
		jr = q
		js = 81
		goto ak
	}
	lD = *(*int32)(unsafe.Add(a, uint32(q)))
	cz = lD
	cA = fg
	goto cW
cQ:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cX
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, fk, lH)
	a = m.M
	if lI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fl = Fn1646(m, cB)
	a = m.M
	if fl == 0 {
		goto am
	}
	an = fl
	goto aL
cR:
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fn {
		goto aQ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	if fo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	if fm == 0 {
		goto cY
	}
	fp = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[0])))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[6])))
	lK = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, cC, lK)
	a = m.M
	if bm == 0 {
		goto cZ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fq {
		ao = bm
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fq + 1
	ao = bm
aR:
	lO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[12])))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fu == 0 {
		goto c0
	}
	lQ = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, l0, ft)
	a = m.M
	aK = lQ
c1:
	if aK != 0 {
		goto c2
	}
	dc = 0
	dd = 83
	de = ao
	goto C
cY:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[15])))
	aL = Fn1635(m, lY)
	a = m.M
	if aL == 0 {
		goto ao
	}
	fF = m.Env.PyObject_IsInstance(m, l0, aL)
	a = m.M
	if fF != -1 {
		goto c3
	}
	cd = aL
	ce = 85
	goto m
cZ:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c4
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, fr, lM)
	a = m.M
	if lN == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fs = Fn1646(m, cC)
	a = m.M
	if fs == 0 {
		goto E
	}
	ao = fs
	goto aR
c0:
	lR = m.Env.PyObject_GetAttr(m, l0, ft)
	a = m.M
	aK = lR
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fv = b + 4
	fw = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[7])))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[8])))
	if cD != lS {
		goto c5
	}
	fx = 24
c6:
	fy = *(*int32)(unsafe.Add(a, uint32(bW+fx)))
	if fy == 0 {
		goto aS
	}
	lV = m.T0[fy].(func(*base.Module, int32, int32, int32, int32) int32)(m, bW, fv, -2147483646, 0)
	a = m.M
	ap = lV
c7:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto aT
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	fB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	if ap == 0 {
		goto E
	}
	bX = m.Env.PySet_New(m, ap)
	a = m.M
	if bX != 0 {
		goto c8
	}
	aZ = 83
	a0 = ap
	goto h
aS:
	lW = m.Env.PyObject_VectorcallDict(m, bW, fv, int32(-2147483646), int32(0))
	a = m.M
	ap = lW
	goto c7
c5:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+85)))
	if lT&8 == 0 {
		goto aS
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	fx = lU
	goto c6
c8:
	cE = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		Y = bX
		Z = cE
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		Y = bX
		Z = cE
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Y = bX
	Z = cE
	goto d
c3:
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if fF == 0 {
		goto f
	}
	lZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[16])))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fJ == 0 {
		goto c9
	}
	l2 = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, l0, fI)
	a = m.M
	R = l2
da:
	if R == 0 {
		goto ao
	}
	fK = 85
	fL = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[17])))
	aM = Fn1635(m, l5)
	a = m.M
	if aM != 0 {
		goto db
	}
	aa = R
	ab = 0
	ac = fK
	ad = fL
	goto e
f:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[18])))
	aO = Fn1635(m, mq)
	a = m.M
	if aO != 0 {
		goto dc
	}
	p = 90
	goto b
c9:
	l3 = m.Env.PyObject_GetAttr(m, l0, fI)
	a = m.M
	R = l3
	goto da
db:
	fM = m.Env.PyObject_IsInstance(m, R, aM)
	a = m.M
	if fM == -1 {
		c5 = R
		c6 = fK
		c7 = fL
		c8 = aM
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		goto aW
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fO
	if fO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fP {
		goto aX
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fQ
	if fQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	if fM == 0 {
		goto f
	}
	l6 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[16])))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fS == 0 {
		goto dd
	}
	l8 = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l0, fR)
	a = m.M
	H = l8
de:
	if H == 0 {
		goto ap
	}
	ma = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[19])))
	mb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fU == 0 {
		goto df
	}
	mc = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, H, fT)
	a = m.M
	aq = mc
dg:
	if aq != 0 {
		goto dh
	}
	aZ = 86
	a0 = H
	goto h
dd:
	l9 = m.Env.PyObject_GetAttr(m, l0, fR)
	a = m.M
	H = l9
	goto de
df:
	md = m.Env.PyObject_GetAttr(m, H, fT)
	a = m.M
	aq = md
	goto dg
dh:
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fV {
		goto aY
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fW
	if fW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	fX = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[20])))
	fY = Fn1638(m, aq, mf)
	a = m.M
	if !(fX <= fY) {
		aa = aq
		ab = fX
		ac = 86
		ad = 0
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aZ:
	if fY == 0 {
		goto f
	}
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[21])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f2 == 0 {
		goto di
	}
	mi = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, l0, f1)
	a = m.M
	r = mi
dj:
	if r == 0 {
		goto ap
	}
	mk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[22])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if f4 == 0 {
		goto dk
	}
	mm = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l0, f3)
	a = m.M
	s = mm
dl:
	bY = 86
	if s == 0 {
		cd = r
		ce = bY
		goto m
	}
	f5 = 0
	f6 = Fn1772(m, r, s)
	a = m.M
	if f6 < f5 {
		c5 = r
		c6 = bY
		c7 = f5
		c8 = s
		goto F
	}
	if f6 == 0 {
		goto dm
	}
	cF = 0
	aN = m.Env.PyList_New(m, cF)
	a = m.M
	if aN == cF {
		c5 = r
		c6 = bY
		c7 = cF
		c8 = s
		goto F
	}
	f7 = 0
	mo = m.Env.PyObject_RichCompare(m, s, aN, int32(2))
	a = m.M
	f8 = Fn1759(m, mo)
	a = m.M
	if f7 <= f8 {
		goto dn
	}
	cG = 0
	bv = cG
	at = r
	bw = cG
	bx = bY
	by = f7
	bz = aN
	bA = s
	bB = cG
	goto i
di:
	mj = m.Env.PyObject_GetAttr(m, l0, f1)
	a = m.M
	r = mj
	goto dj
dk:
	mn = m.Env.PyObject_GetAttr(m, l0, f3)
	a = m.M
	s = mn
	goto dl
dm:
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto a0
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gi {
		goto f
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
dn:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a2:
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	if f8 == 0 {
		goto f
	}
	cH = 0
	gf = m.Env.PySet_New(m, cH)
	a = m.M
	if gf != 0 {
		jJ = gf
		jK = cH
		goto R
	}
	t = cH
	u = 88
	v = 0
	goto c
dc:
	gk = m.Env.PyObject_IsInstance(m, l0, aO)
	a = m.M
	if gk == -1 {
		aZ = 90
		a0 = aO
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	cI = 0
	if gk == cI {
		d = cI
		goto o
	}
	mr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[23])))
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gp == 0 {
		goto do
	}
	mt = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l0, gn)
	a = m.M
	x = mt
dp:
	if x != 0 {
		goto dq
	}
	p = 91
	goto b
do:
	mu = m.Env.PyObject_GetAttr(m, l0, gn)
	a = m.M
	x = mu
	goto dp
dq:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[24])))
	I = Fn1635(m, mw)
	a = m.M
	if I == 0 {
		aZ = 91
		a0 = x
		goto h
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[25])))
	S = Fn1635(m, my)
	a = m.M
	if S == 0 {
		ji = I
		jj = 91
		jk = x
		goto aq
	}
	mz = m.Env.PyObject_IsInstance(m, x, I)
	a = m.M
	if mz != 0 {
		goto dr
	}
	mA = m.Env.PyObject_IsInstance(m, x, S)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto a5
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto a6
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	if mA == 0 {
		goto ar
	}
G:
	mB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[26])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if gD == 0 {
		goto ds
	}
	mD = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	T = mD
dt:
	if T != 0 {
		goto du
	}
	p = 92
	goto b
dr:
	gw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a8:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gy {
		goto a9
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gz
	if gz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto G
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto G
ds:
	mE = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	T = mE
	goto dt
du:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	aP = Fn1635(m, mG)
	a = m.M
	if aP == 0 {
		aZ = 92
		a0 = T
		goto h
	}
	gE = m.Env.PyObject_IsInstance(m, T, aP)
	a = m.M
	if gE == -1 {
		ji = aP
		jj = 92
		jk = T
		goto aq
	}
	gF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bb:
	if gE == 0 {
		goto ar
	}
	mH = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[26])))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gK == 0 {
		goto dv
	}
	mJ = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, l0, gJ)
	a = m.M
	J = mJ
dw:
	if J != 0 {
		goto dx
	}
	p = 93
	goto b
dv:
	mK = m.Env.PyObject_GetAttr(m, l0, gJ)
	a = m.M
	J = mK
	goto dw
dx:
	mL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if gM == 0 {
		goto dy
	}
	mN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, J, gL)
	a = m.M
	f = mN
dz:
	if f != 0 {
		goto dA
	}
	gN = 0
	aa = J
	ab = gN
	ac = 93
	ad = gN
	goto e
dy:
	mO = m.Env.PyObject_GetAttr(m, J, gL)
	a = m.M
	f = mO
	goto dz
dA:
	gO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		gR = cJ
		goto dB
	}
	gQ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gQ
	gR = gQ
dB:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gS {
		K = cK
		cL = gR
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gS + 1
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = mQ
	cL = mP
dC:
	if 1073741823 < cL {
		goto bd
	}
	gT = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	gU = 0
	mR = m.G36
	mS = m.Env.PyObject_RichCompare(m, K, mR, int32(2))
	a = m.M
	gV = Fn1759(m, mS)
	a = m.M
	if gV < gU {
		goto H
	}
	if gV != 0 {
		bZ = gU
		goto be
	}
	gW = 0
	mT = m.G35
	mU = m.Env.PyObject_RichCompare(m, K, mT, int32(2))
	a = m.M
	gX = Fn1759(m, mU)
	a = m.M
	if gX < gW {
		goto H
	}
	if gX != 0 {
		bZ = gW
		goto be
	}
	mV = m.G52
	mW = m.Env.PyObject_RichCompare(m, K, mV, int32(2))
	a = m.M
	gY = Fn1759(m, mW)
	a = m.M
	if gY < 0 {
		goto H
	}
	bZ = base.B2i32(gY == 0)
be:
	gZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
H:
	hd = 93
	L = 0
	if K == L {
		g = f
		h = L
		i = hd
		j = L
		k = L
		goto a
	}
	bv = L
	at = K
	bw = f
	bx = hd
	by = L
	bz = L
	bA = L
	bB = L
	goto i
bg:
	mX = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[23])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if g2 == 0 {
		goto dD
	}
	mZ = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	U = mZ
dE:
	if U != 0 {
		goto dF
	}
	t = f
	u = 95
	v = 0
	goto c
bf:
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
dD:
	m0 = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	U = m0
	goto dE
dF:
	g3 = 95
	cM = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[24])))
	aQ = Fn1635(m, m2)
	a = m.M
	if aQ == cM {
		aa = U
		ab = f
		ac = g3
		ad = cM
		goto e
	}
	g4 = m.Env.PyObject_IsInstance(m, U, aQ)
	a = m.M
	if g4 == -1 {
		b7 = U
		b8 = f
		b9 = g3
		ca = cM
		cb = aQ
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bi:
	if g4 == 0 {
		goto dG
	}
	g9 = 0
	ha = m.Env.PyNumber_Positive(m, f)
	a = m.M
	if ha != 0 {
		hi = ha
		hj = g9
		goto as
	}
	t = f
	u = 96
	v = g9
	goto c
dG:
	hb = 0
	hc = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if hc != 0 {
		hi = hc
		hj = hb
		goto as
	}
	t = f
	u = 98
	v = hb
	goto c
at:
	t = 0
	u = he
	v = hf
	goto c
ci:
	hl = m.Env.PyObject_IsInstance(m, l0, aR)
	a = m.M
	if hl != -1 {
		goto dH
	}
	b5 = 100
	b6 = aR
I:
	jn = d
	jo = b5
	jp = 0
	jq = b6
	goto an
dH:
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hm {
		goto bj
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn
	if hn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	if hl == 0 {
		goto p
	}
	m5 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[23])))
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hp == 0 {
		goto dI
	}
	m7 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l0, ho)
	a = m.M
	y = m7
dJ:
	if y != 0 {
		goto dK
	}
	b1 = 101
J:
	t = d
	u = b1
	v = 0
	goto c
q:
	n1 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[27])))
	iP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iP {
		iQ = c0
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iP + 1
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[27])))
	iQ = n3
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[28])))
	n6 = m.G5
	c = Fn1775(m, l0, n5, n6)
	a = m.M
	if c != 0 {
		goto dM
	}
	g = d
	h = 0
	i = 112
	j = n
	k = o
	goto a
bk:
	n = iO
	o = 0
	goto q
p:
	iO = 0
	goto bk
dI:
	m8 = m.Env.PyObject_GetAttr(m, l0, ho)
	a = m.M
	y = m8
	goto dJ
dK:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[29])))
	N = Fn1635(m, na)
	a = m.M
	if N == 0 {
		b5 = 101
		b6 = y
		goto I
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[30])))
	V = Fn1635(m, nc)
	a = m.M
	if V != 0 {
		goto dN
	}
	cX = N
	cY = 101
	cZ = y
bl:
	b7 = cX
	b8 = d
	b9 = cY
	ca = 0
	cb = cZ
	goto n
dN:
	nd = m.Env.PyObject_IsInstance(m, y, N)
	a = m.M
	if nd != 0 {
		goto dO
	}
	ne = m.Env.PyObject_IsInstance(m, y, V)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hq {
		goto bm
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hr
	if hr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	if ne == 0 {
		goto p
	}
K:
	nf = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[31])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hD == 0 {
		goto dP
	}
	nh = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	z = nh
dQ:
	if z != 0 {
		goto dR
	}
	b1 = 102
	goto J
dO:
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	hy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hy {
		goto bq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hz
	if hz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bq:
	hA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hA {
		goto K
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hB
	if hB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto K
dP:
	ni = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	z = ni
	goto dQ
dR:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	O = Fn1635(m, nk)
	a = m.M
	if O == 0 {
		b5 = 102
		b6 = z
		goto I
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[18])))
	W = Fn1635(m, nm)
	a = m.M
	if W == 0 {
		cX = O
		cY = 102
		cZ = z
		goto bl
	}
	nn = m.Env.PyObject_IsInstance(m, z, O)
	a = m.M
	if nn != 0 {
		goto dS
	}
	no = m.Env.PyObject_IsInstance(m, z, W)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
br:
	hG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hG {
		goto bs
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hH
	if hH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bt:
	if no == 0 {
		goto p
	}
L:
	np = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[32])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if hR == 0 {
		goto dT
	}
	nr = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l0, hQ)
	a = m.M
	X = nr
dU:
	if X != 0 {
		goto dV
	}
	b1 = 103
	goto J
dS:
	hK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hK {
		goto bu
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hL
	if hL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bu:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bv
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bv:
	hO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hO {
		goto L
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hP
	if hP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto L
dT:
	ns = m.Env.PyObject_GetAttr(m, l0, hQ)
	a = m.M
	X = ns
	goto dU
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	aS = Fn1635(m, nu)
	a = m.M
	if aS == 0 {
		b5 = 103
		b6 = X
		goto I
	}
	hS = m.Env.PyObject_IsInstance(m, X, aS)
	a = m.M
	if hS == -1 {
		cX = aS
		cY = 103
		cZ = X
		goto bl
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bw:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto bx
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hW
	if hW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	if hS == 0 {
		goto p
	}
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[6])))
	P = Fn1635(m, nw)
	a = m.M
	if P == 0 {
		goto by
	}
	nx = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[31])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hY == 0 {
		goto dW
	}
	nz = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l0, hX)
	a = m.M
	aT = nz
dX:
	if aT != 0 {
		goto dY
	}
	bn = 0
	au = bn
	av = d
	aw = bn
	ax = 104
	ay = bn
	az = bn
	aA = P
	aB = bn
	goto j
by:
	b1 = 104
	goto J
dW:
	nA = m.Env.PyObject_GetAttr(m, l0, hX)
	a = m.M
	aT = nA
	goto dX
dY:
	nB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nC = m.G43
	if nB == nC {
		goto dZ
	}
	cP = 0
	h3 = b + 4
	h4 = -2147483647
	bo = P
d0:
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	e = Fn1637(m, bo, h3, h4, 0)
	a = m.M
	Fn1613(m, cP)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto bz
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto bA
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bA:
	if e == 0 {
		goto by
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		ia = cQ
		goto d1
	}
	h9 = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h9
	ia = h9
d1:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ib {
		cS = ia
		A = cR
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ib + 1
	nD = *(*int32)(unsafe.Add(a, uint32(e)))
	nE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = nD
	A = nE
d2:
	if 1073741823 < cS {
		goto bB
	}
	ic = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bB:
	id = 0
	nF = m.G36
	nG = m.Env.PyObject_RichCompare(m, A, nF, int32(2))
	a = m.M
	ie = Fn1759(m, nG)
	a = m.M
	if ie < id {
		iM = id
		goto bC
	}
	if ie != 0 {
		goto d3
	}
	ig = 0
	nH = m.G35
	nI = m.Env.PyObject_RichCompare(m, A, nH, int32(2))
	a = m.M
	ih = Fn1759(m, nI)
	a = m.M
	if ih < ig {
		iM = ig
		goto bC
	}
	ii = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ii {
		goto bD
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ij
	if ij != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bD:
	if ih == 0 {
		iO = e
		goto bk
	}
M:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[6])))
	Q = Fn1635(m, nK)
	a = m.M
	if Q != 0 {
		goto d4
	}
	im = 0
	g = d
	h = im
	i = 105
	j = e
	k = im
	goto a
dZ:
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hZ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hZ + 1
d5:
	h0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h0 + 1
d6:
	h1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h1 {
		goto bE
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h2
	if h2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bE:
	cP = cO
	h3 = b
	h4 = 2
	bo = cN
	goto d0
bC:
	iN = 0
	df = d
	dg = iN
	dh = 104
	di = e
	dj = iM
	dk = A
	dl = iN
	goto bY
d3:
	ik = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ik {
		goto M
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = il
	if il != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto M
d4:
	nL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[32])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if io == 0 {
		goto d7
	}
	nN = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	aU = nN
d8:
	if aU != 0 {
		goto d9
	}
	ip = 0
	a7 = Q
	a8 = d
	a9 = ip
	ba = 105
	bb = e
	bc = ip
	goto t
d7:
	nO = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	aU = nO
	goto d8
d9:
	nP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nQ = m.G43
	if nP == nQ {
		goto ea
	}
	bp = Q
	iu = b + 4
	cV = 0
	iv = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	l = Fn1637(m, bp, iu, iv, 0)
	a = m.M
	Fn1613(m, cV)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iw {
		goto bF
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ix
	if ix != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bF:
	iy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iy {
		goto bG
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iz
	if iz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bG:
	iA = 0
	if l != 0 {
		goto ec
	}
	g = d
	h = iA
	i = 105
	j = e
	k = 0
	goto a
ea:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iq + 1
ed:
	ir = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ir + 1
ee:
	is = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < is {
		goto bH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = it
	if it != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	bp = cT
	iu = b
	cV = cU
	iv = 2
	goto eb
ec:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq < 1073741824 {
		goto ef
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nS = m.G52
	if nR != nS {
		n = e
		o = l
		goto q
	}
bI:
	nV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[23])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if iD == 0 {
		goto eg
	}
	nX = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, l0, iC)
	a = m.M
	ar = nX
eh:
	if ar != 0 {
		goto ei
	}
	g = d
	h = iA
	i = 107
	j = e
	k = l
	goto a
ef:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq + 1
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	nT = m.G52
	if iB != nT {
		n = e
		o = l
		goto q
	}
	goto bI
bJ:
	nU = m.G52
	if iB != nU {
		n = e
		o = l
		goto q
	}
	goto bI
eg:
	nY = m.Env.PyObject_GetAttr(m, l0, iC)
	a = m.M
	ar = nY
	goto eh
ei:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[29])))
	aV = Fn1635(m, n0)
	a = m.M
	if aV != 0 {
		goto ej
	}
	iF = 0
ek:
	au = iF
	av = d
	aw = 0
	ax = 107
	ay = e
	az = l
	aA = ar
	aB = 0
	goto j
el:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iI {
		goto bL
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iJ
	if iJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bL:
	if iE == 0 {
		goto em
	}
	b0 = 0
	iK = Fn1773(m, e, l, b0)
	a = m.M
	if iK == b0 {
		goto en
	}
	aC = iK
	B = d
	C = b0
	D = e
	E = l
	goto g
ej:
	iE = m.Env.PyObject_IsInstance(m, ar, aV)
	a = m.M
	if iE != -1 {
		goto el
	}
	iF = aV
	goto ek
em:
	cW = 0
	iL = Fn1774(m, e, l)
	a = m.M
	if iL == cW {
		goto eo
	}
	aC = iL
	B = d
	C = cW
	D = e
	E = l
	goto g
en:
	g = d
	h = b0
	i = 108
	j = e
	k = l
	goto a
eo:
	g = d
	h = cW
	i = 110
	j = e
	k = l
	goto a
dM:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		iS = c1
		goto ep
	}
	iR = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = iR
	iS = iR
ep:
	n7 = m.G31
	if c == n7 {
		goto bM
	}
	n8 = m.G30
	if c == n8 {
		goto bM
	}
	n9 = m.G5
	if c != n9 {
		goto eq
	}
bM:
	oa = m.G31
	c2 = iS
	iU = base.B2i32(c != oa)
er:
	if 1073741823 < c2 {
		goto bN
	}
	iV = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iV
	if iV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	if iU != 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G17
	if c3 != oc {
		goto es
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		as = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
	as = c
bO:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[33])))
	aW = m.Env.PyUnicode_Concat(m, op, as)
	a = m.M
	if aW != 0 {
		goto et
	}
	a7 = as
	a8 = d
	a9 = c
	ba = 113
	bb = n
	bc = o
	goto t
eq:
	iT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(0 <= iT) {
		a1 = c
		a2 = d
		a3 = c
		a4 = 112
		a5 = n
		a6 = o
		goto k
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = ob
	iU = base.B2i32(iT == 0)
	goto er
r:
	oq = m.G1
	i5 = 114
	b3 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if b3 != 0 {
		goto eu
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
es:
	od = m.G36
	if c3 != od {
		goto ev
	}
	oe = m.G36
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b2 = og
bP:
	if b2 != 0 {
		as = b2
		goto bO
	}
	g = d
	h = c
	i = 113
	j = n
	k = o
	goto a
ev:
	oh = m.G35
	if c3 == oh {
		oi = m.G35
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b2 = ok
		goto bP
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[34])))
	on = m.Env.PyObject_Format(m, c, om)
	a = m.M
	b2 = on
	goto bP
et:
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iX {
		goto bQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iY
	if iY != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	iZ = Fn1776(m, b+12, aW)
	a = m.M
	if iZ == 0 {
		i0 = 0
		au = i0
		av = d
		aw = c
		ax = 113
		ay = n
		az = o
		aA = aW
		aB = i0
		goto j
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i1 {
		goto bR
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i2
	if i2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iZ
	i3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < i3 {
		goto r
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = i4
	if i4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto r
eu:
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[34])))
	os = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ot = m.G17
	if os == ot {
		aX = b3
		goto bS
	}
	i6 = Fn1777(m, b3, or)
	a = m.M
	if i6 != 0 {
		aX = i6
		goto bS
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
bS:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[35])))
	aY = m.Env.PyUnicode_Concat(m, ov, aX)
	a = m.M
	if aY == 0 {
		bJ = 0
		bK = d
		bL = c
		bM = 114
		bN = n
		bO = o
		bP = aX
		goto P
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bT:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = m.Env.PyUnicode_Concat(m, ow, aY)
	a = m.M
	if br == 0 {
		i9 = 0
		bv = o
		at = aY
		bw = d
		bx = 114
		by = n
		bz = i9
		bA = i9
		bB = c
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ja {
		goto bU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jb
	if jb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bU:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	ox = m.G25
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	bs = Fn1637(m, oy, b+4, -2147483647, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jd {
		goto bV
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = je
	if je != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bV:
	b4 = 114
	if bs == 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jf = 0
	Fn1672(m, bs, jf, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(jg <= 1073741823) {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jh
	if jh != 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	g = d
	h = c
	i = b4
	j = n
	k = o
	goto a
z:
	t = cn
	u = jw
	v = 0
	goto c
}
func Fn2271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, j2, b, bu, cw, cx, dO, cy, dP, cz, dQ, cA, dR, cB, dS, cC int32
	var dT, cD, dU, cE, j3, j4, dV, j5, bv, dW, Y, dX, j6, bw, dY, Z int32
	var j7, cF, j8, cG, j9, cH, ka, cI, kb, bx, dZ, d0, by, d1, cJ, cK int32
	var cL, d2, cM, d3, cN, d4, cO, d5, cP, d6, kc, bz, d7, cQ, kd, bA int32
	var d8, aO, ke, d9, ea, kf, kg, kh, z, A, c, e, eb, d, ec, ed int32
	var U, bB, ee, ki, cR, kj, aP, ef, eg, kk, kl, km, eh, aa, bC, kn int32
	var ko, ei, ej, ek, el, em, en, eo, kp, ep, eq, kq, kr, ks, er, kt int32
	var es, cS, et, ku, cT, kv, aQ, eu, ev, kw, kx, ky, ew, E, kz, ex int32
	var kA, ey, kB, kC, ab, cU, ez, eA, eB, eC, eD, eE, eF, kD, cV, kE int32
	var aR, eG, eH, kF, kG, kH, eI, F, kI, eJ, kJ, eK, kK, kL, ac, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, kM, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, kN, e2, kO, cW, kP, aS, e3, e4, e5, e6, e7, kQ, kR, kS, e8 int32
	var G, kT, e9, kU, fa, kV, kW, ad, fb, fc, cX, fd, fe, ff, fg, kX int32
	var bD, kY, B, fh, fi, kZ, k0, k1, fj, H, k2, fk, k3, fl, k4, k5 int32
	var aT, fm, fn, fo, fp, fq, fr, k6, k7, k8, fs, I, k9, ft, la, fu int32
	var lb, lc, ae, fv, fw, fx, cY, fy, fz, fA, fB, ld, cZ, le, aU, fC int32
	var fD, lf, lg, lh, fE, J, li, fF, lj, fG, lk, ll, aV, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, f, lm, ln, c0, fP, lo, lp, bE, lq, fQ, fR int32
	var fS, aW, aX, lr, ls, af, lt, lu, lv, lw, c1, lx, ly, lz, lA, lB int32
	var fT, lC, fU, K, lD, lE, lF, lG, lH, c2, fV, fW, fX, lI, ag, aY int32
	var lJ, lK, aZ, lL, lM, lN, lO, fY, L, lP, lQ, lR, lS, lT, c3, fZ int32
	var f0, f1, lU, c4, f2, lV, lW, bF, f3, f4, aA, lX, c5, ah, lY, f5 int32
	var c6, f6, c7, f7, lZ, ai, aj, ak, l4, l5, f8, f9, l6, ga, gb, c8 int32
	var bG, gc, al, gd, ge, gf, gg, gh, gi, l7, gj, l8, l9, ma, mb, mc int32
	var bH, gk, gl, gm, md, gn, me, mf, mg, c9, gp, mh, mi, bI, gq, gr int32
	var bJ, bK, g, gs, mj, da, mk, a0, gt, gu, ml, mm, mn, gv, N, mo int32
	var gw, mp, gx, mq, mr, am, gy, gz, gA, gB, gC, gD, gE, ms, db, mt int32
	var a1, gF, gG, mu, mv, mw, gH, O, mx, gI, my, gJ, mz, mA, bL, gK int32
	var gL, j, mB, gM, mC, dc, mD, a2, gN, gO, mE, mF, mG, gP, dd, gQ int32
	var mH, v, mI, mJ, mK, mL, gR, gS, gT, gU, gV, gW, mM, de, mN, a3 int32
	var gX, gY, mO, mP, mQ, gZ, P, mR, g0, mS, g1, mT, mU, C, g2, g3 int32
	var g4, g5, bM, g6, mV, mW, g7, g8, h, mX, mY, g9, ha, mZ, m0, bN int32
	var hb, hc, hd, he, l, m1, m2, hf, hg, hh, hi, hj, df, hk, hl, m3 int32
	var hm, a4, dg, m4, k, hn, ho, hp, hq, V, m5, dh, an, m6, hr, di int32
	var hs, dj, ht, m7, bO, o, p, hu, m8, dk, m9, a5, hv, hw, na, nb int32
	var nc, hx, D, nd, hy, ne, hz, nf, ng, Q, bP, hA, nh, ni, dl, dm int32
	var hB, hC, hD, hE, a6, aB, hF, hG, hH, bQ, hI, hJ, hK, hL, hM, hN int32
	var hO, nj, dn, nk, a7, hP, hQ, nl, nm, nn, hR, hS, hT, w, no, np int32
	var nq, nr, hU, hV, hW, hX, hY, ns, do, nt, a8, hZ, h0, nu, nv, nw int32
	var h1, R, nx, h2, ny, h3, nz, nA, ao, h4, h5, h6, h7, h8, ap, h9 int32
	var ia, ib, ic, S, id, ie, ig, nB, dp, ih, nC, nD, ii, ij, ik, bR int32
	var bS, il, im, in, a9, io, ip, T, iq, ir, is, nE, dq, it, nF, nG int32
	var iu, iv, iw, ix, W, iy, bT, iz, iA, iB, iC, iD, iE, bU, bV, iF int32
	var iG, dr, ds, n, ba, nH, aq, X, nI, iH, nJ, nK, nL, nM, nN, dt int32
	var iI, du, iJ, nO, iK, dv, iL, nP, nQ, dw, nR, bW, iM, bX, iN, iO int32
	var iP, bY, iQ, iR, iS, iT, iU, iV, nS, nT, dx, dy, iW, iX, iY, iZ int32
	var i0, bZ, i1, i2, i3, i4, i5, i6, i7, aC, aD, bb, bc, bd, i8, i9 int32
	var ja, jb, jc, jd, je, b0, b1, b2, jf, dz, dA, dB, dC, dD, be, bf int32
	var bg, bh, bi, bj, jg, b3, b4, b5, aE, b6, b7, b8, b9, ca, jh, ji int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, jj, jk, bk, bl, bm, cb, bn, bo, ar, bp, jl, jm, jn, dM, as int32
	var at, au, av, aw, ax, ay, jo, jp, cc, cd, ce, cf, az, cg, jq, jr int32
	var q, r, s, js, t, u, i, x, y, jt, ju, jv, jw, jx, jy, ch int32
	var jz, jA, ci, jB, jC, cj, jD, jE, ck, jF, jG, cl, jH, jI, cm, jJ int32
	var jK, cn, jL, jM, bq, co, nU, nV, nW, cp, jN, jO, cq, jP, jQ, cr int32
	var jR, jS, cs, jT, jU, ct, jV, jW, cu, jX, jY, cv, jZ, j0, j1, br int32
	var bs int32
	var dN, nX, nY, nZ, n0 int64
	var n1 float64
	_, _, _ = ke, kh, nW
	bt = 0
	j2 = m.G0
	b = j2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	bu = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n0
	if l3 == bt {
		goto an
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto u
	}
	if cw == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto bN
	default:
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 39818
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 24710
	ke = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bP
	}
	d9 = aO + 5792
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	if l2 < 5 {
		goto bR
	}
	ea = 7
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	kf = m.G10
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, aO+98279, b)
	a = m.M
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto v
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jP {
		goto v
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jQ
	if jQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto w
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jR {
		goto w
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jS
	if jS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jT {
		goto x
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jU
	if jU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto y
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jV {
		goto y
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jW
	if jW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jX {
		goto z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jY
	if jY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cv == 0 {
		goto A
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jZ {
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j0
	if j0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	j1 = m.G1
	Fn1958(m, j1+39798, 102, j1+1003)
	a = m.M
	br = 0
	bs = b
n:
	m.G0 = bs + 128
	return br
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jN {
		goto m
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jO
	if jO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 39818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 24710
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, co+98279, b+32)
	a = m.M
	goto u
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bT:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ec + 1
bU:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
bV:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[40])))
	cR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[41])))
	kj = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cR, kj)
	a = m.M
	if aP == 0 {
		goto bW
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		aa = aP
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef + 1
	aa = aP
av:
	bC = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[42])))
	ei = m.Env.PyObject_HasAttrWithError(m, aa, ko)
	a = m.M
	if ei != -1 {
		goto bX
	}
	dz = d
	dA = c
	dB = aa
	dC = bC
	dD = 105
aw:
	be = dz
	bf = dA
	bg = dB
	bh = dC
	bi = dD
	bj = 0
o:
	jg = 0
	b3 = jg
	b4 = be
	b5 = bf
	aE = bg
	b6 = e
	b7 = bh
	b8 = bi
	b9 = bj
	ca = jg
B:
	jh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ax:
	dE = b3
	dF = b6
	dG = b7
	dH = b8
	dI = b4
	dJ = b9
	dK = ca
	dL = b5
bY:
	if dE == 0 {
		bk = b
		bl = dF
		bm = dG
		cb = dH
		bn = dI
		bo = dJ
		ar = dK
		bp = dL
		goto C
	}
	aF = dE
	aG = b
	aH = dF
	aI = dG
	aJ = dH
	aK = dI
	aL = dJ
	aM = dK
	aN = dL
D:
	jj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jj {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jk
	if jk != 0 {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bk = aG
	bl = aH
	bm = aI
	cb = aJ
	bn = aK
	bo = aL
	ar = aM
	bp = aN
C:
	if ar == 0 {
		goto E
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jl {
		goto E
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jm
	if jm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	jn = m.G1
	Fn1958(m, jn+39798, cb, jn+1003)
	a = m.M
	dM = 0
	if bm == dM {
		cc = dM
		cd = bk
		ce = bl
		cf = bn
		az = bo
		cg = bp
		goto F
	}
	as = dM
	at = bk
	au = bl
	av = bm
	aw = bn
	ax = bo
	ay = bp
p:
	jo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jo {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jp
	if jp != 0 {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cc = as
	cd = at
	ce = au
	cf = aw
	az = ax
	cg = ay
F:
	if az == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	t = cc
	u = cg
	i = cd
	x = ce
	y = cf
e:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	if u == 0 {
		goto H
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jv {
		goto H
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jw
	if jw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		goto az
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if ch == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if ci == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if cj == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if ck == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if cl == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if cm == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if cn == 0 {
		br = t
		bs = i
		goto n
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jL {
		br = t
		bs = i
		goto n
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jM
	if jM != 0 {
		br = t
		bs = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	br = t
	bs = i
	goto n
an:
	switch l2 + -5 {
	case 0:
		cJ = bt
		cK = 0
		goto aA
	case 1:
		d0 = bt
		goto aB
	case 2:
		goto bZ
	default:
		goto bO
	}
ao:
	cE = 0
	j3 = m.G1
	j4 = Fn2256(m, l3, l1+l2<<2, b+64, cE, b+96, l2, cw, j3+39818, cE)
	a = m.M
	if j4 < cE {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dV != 0 {
		Y = dV
		goto b0
	}
	j5 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[43])))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	Y = bv
b0:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		Z = dX
		goto b2
	}
	j6 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[43])))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dY + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	Z = bw
b2:
	if 4 < uint32(l2) {
		z = Z
		A = Y
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if j7 != 0 {
		goto b4
	}
	bq = l2
	goto g
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dU + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	goto ao
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dT {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dT + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	goto ap
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dS {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dS + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	goto aq
as:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	goto ar
at:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	goto as
au:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dP + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	goto at
bN:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dO + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	goto au
b4:
	cF = l2 + 1
	if cF == 5 {
		z = Z
		A = Y
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if j8 == 0 {
		bq = cF
		goto g
	}
	cG = l2 + 2
	if cG == 5 {
		z = Z
		A = Y
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b+96+cG<<2)))
	if j9 == 0 {
		bq = cG
		goto g
	}
	cH = l2 + 3
	if cH == 5 {
		z = Z
		A = Y
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b+96+cH<<2)))
	if ka == 0 {
		bq = cH
		goto g
	}
	cI = l2 + 4
	if cI == 5 {
		z = Z
		A = Y
		goto d
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b+96+cI<<2)))
	if kb == 0 {
		bq = cI
		goto g
	}
	z = Z
	A = Y
	goto d
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d2 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d4 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d5 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d6 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	if cK != 0 {
		cQ = cK
		goto ch
	}
	kc = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[43])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d7 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d7 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	cQ = bz
ch:
	if cJ != 0 {
		z = cJ
		A = cQ
		goto d
	}
	kd = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[43])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	z = bA
	A = cQ
	goto d
aB:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	cJ = d0
	cK = by
	goto aA
bZ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dZ + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	d0 = bx
	goto aB
bP:
	d9 = aO + 6863
	goto bQ
bR:
	ea = 5
	goto bS
b:
	js = m.G1
	Fn1958(m, js+39798, r, js+1003)
	a = m.M
	t = 0
	u = q
	i = b
	x = e
	y = s
	goto e
aC:
	q = c
	r = 105
	s = d
	goto b
bW:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto cm
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, eg, kl)
	a = m.M
	if km == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eh = Fn1978(m, cR)
	a = m.M
	if eh == 0 {
		goto aC
	}
	aa = eh
	goto av
bX:
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	if ei != 0 {
		goto cn
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em <= 1073741823 {
		goto co
	}
	t = el
	u = c
	i = b
	x = e
	y = d
	goto e
cn:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
cp:
	kp = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[43])))
	if d == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kq = m.G36
	if eq != kq {
		goto cq
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = (kr ^ -1) & 1
aE:
	if cS == 0 {
		goto O
	}
	et = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[40])))
	cT = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[41])))
	kv = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cT, kv)
	a = m.M
	if aQ == 0 {
		goto cr
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		E = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
	E = aQ
aF:
	kz = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[44])))
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if ey == 0 {
		goto cs
	}
	kB = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, E, ex)
	a = m.M
	ab = kB
ct:
	cU = 108
	if ab != 0 {
		goto cu
	}
	eV = E
	eW = bC
	eX = 0
cv:
	b3 = eV
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eW
	b8 = cU
	b9 = eX
	ca = 0
	goto B
co:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	t = en
	u = c
	i = b
	x = e
	y = d
	goto e
aG:
	q = c
	r = 112
	s = d
	goto b
P:
	kT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[45])))
	kU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fa == 0 {
		goto cw
	}
	kV = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, G, e9)
	a = m.M
	ad = kV
cx:
	if ad != 0 {
		goto cy
	}
	dz = d
	dA = c
	dB = G
	dC = bC
	dD = 112
	goto aw
cz:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cA
	}
	kQ = m.G11
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, e7, kR)
	a = m.M
	if kS == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	e8 = Fn1978(m, cW)
	a = m.M
	if e8 == 0 {
		goto aG
	}
	G = e8
	goto P
Q:
	e4 = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if e5 <= 1073741823 {
		goto cB
	}
	t = e4
	u = c
	i = b
	x = e
	y = d
	goto e
aH:
	e2 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[40])))
	cW = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[41])))
	kP = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cW, kP)
	a = m.M
	if aS == 0 {
		goto cz
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		G = aS
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3 + 1
	G = aS
	goto P
O:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aI:
	kN = m.G5
	if e == kN {
		goto Q
	}
	goto aH
cq:
	ks = m.G35
	if eq == ks {
		n1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cS = base.F64_ne(n1, float64(0))
		goto aE
	}
	er = 0
	kt = m.Env.PyObject_RichCompare(m, d, ep, int32(3))
	a = m.M
	es = Fn2269(m, kt)
	a = m.M
	if er <= es {
		cS = es
		goto aE
	}
	be = d
	bf = c
	bg = d
	bh = 0
	bi = 108
	bj = er
	goto o
aJ:
	be = d
	bf = c
	bg = d
	bh = eY
	bi = eZ
	bj = 0
	goto o
aK:
	eY = bC
	eZ = 108
	goto aJ
cr:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cC
	}
	kw = m.G11
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, ev, kx)
	a = m.M
	if ky == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	ew = Fn1978(m, cT)
	a = m.M
	if ew == 0 {
		goto aK
	}
	E = ew
	goto aF
cs:
	kC = m.Env.PyObject_GetAttr(m, E, ex)
	a = m.M
	ab = kC
	goto ct
cu:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto aL
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	eB = 0
	eC = Fn2272(m, d, ab)
	a = m.M
	if eC < eB {
		eT = ab
		goto aM
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	if eC == 0 {
		goto O
	}
	eF = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[40])))
	cV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[41])))
	kE = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cV, kE)
	a = m.M
	if aR == 0 {
		goto cD
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		F = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	F = aR
aO:
	kI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[46])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eK == 0 {
		goto cE
	}
	kK = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, F, eJ)
	a = m.M
	ac = kK
cF:
	if ac == 0 {
		eT = F
		goto aM
	}
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	eN = 0
	eO = Fn2272(m, d, ac)
	a = m.M
	if eN <= eO {
		goto cG
	}
	eV = ac
	eW = 0
	eX = eN
	goto cv
aM:
	eU = 0
	b3 = eU
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eU
	b8 = cU
	b9 = eB
	ca = eT
	goto B
aQ:
	eY = 0
	eZ = cU
	goto aJ
cD:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cH
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eH, kG)
	a = m.M
	if kH == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	eI = Fn1978(m, cV)
	a = m.M
	if eI == 0 {
		goto aQ
	}
	F = eI
	goto aO
cE:
	kL = m.Env.PyObject_GetAttr(m, F, eJ)
	a = m.M
	ac = kL
	goto cF
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aR
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto aS
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	kM = m.G5
	if e == kM {
		goto Q
	}
	if eO == 0 {
		goto aH
	}
	goto Q
cB:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e6))) = e5 + 1
	t = e6
	u = c
	i = b
	x = e
	y = d
	goto e
cw:
	kW = m.Env.PyObject_GetAttr(m, G, e9)
	a = m.M
	ad = kW
	goto cx
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	cX = 0
	fd = Fn2264(m, U, ad)
	a = m.M
	if cX <= fd {
		goto cI
	}
	b0 = ad
	b1 = 112
	b2 = cX
R:
	jf = 0
	aF = b0
	aG = b
	aH = e
	aI = jf
	aJ = b1
	aK = d
	aL = jf
	aM = b2
	aN = c
	goto D
cI:
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	fg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[40])))
	bD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[41])))
	kY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, kX, bD, kY)
	a = m.M
	if fd == 0 {
		goto cJ
	}
	if B == 0 {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fh {
		H = B
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fh + 1
	H = B
aV:
	k2 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[44])))
	k3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fl == 0 {
		goto cL
	}
	k4 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, H, fk)
	a = m.M
	aT = k4
cM:
	if aT != 0 {
		goto cN
	}
	b0 = H
	b1 = 113
	b2 = cX
	goto R
aW:
	q = c
	r = 113
	s = d
	goto b
h:
	lm = m.G5
	if c != lm {
		goto cO
	}
	ln = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[43])))
	fP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fP {
		bE = c0
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fP + 1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[43])))
	bE = lp
cP:
	lq = m.G5
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < fQ {
		g = bE
		goto c
	}
	fR = m.G5
	fS = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	if fS == 0 {
		bJ = fR
		bK = bE
		goto q
	}
	g = bE
c:
	gs = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[40])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[41])))
	mk = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mj, da, mk)
	a = m.M
	if a0 == 0 {
		goto cQ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		N = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gt + 1
	N = a0
aX:
	mo = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[47])))
	mp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gx == 0 {
		goto cR
	}
	mq = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, N, gw)
	a = m.M
	am = mq
cS:
	if am != 0 {
		goto cT
	}
	jd = N
	je = 132
cU:
	dz = f
	dA = g
	dB = jd
	dC = 0
	dD = je
	goto aw
aY:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = fO
	goto h
cJ:
	if B == 0 {
		goto cV
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fq {
		I = B
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fq + 1
	I = B
aZ:
	k9 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[48])))
	la = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if fu == 0 {
		goto cW
	}
	lb = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, I, ft)
	a = m.M
	ae = lb
cX:
	if ae != 0 {
		goto cY
	}
	fv = 0
	be = d
	bf = c
	bg = I
	bh = fv
	bi = 114
	bj = fv
	goto o
cK:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cZ
	}
	kZ = m.G11
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, fi, k0)
	a = m.M
	if k1 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fj = Fn1978(m, bD)
	a = m.M
	if fj == 0 {
		goto aW
	}
	H = fj
	goto aV
cL:
	k5 = m.Env.PyObject_GetAttr(m, H, fk)
	a = m.M
	aT = k5
	goto cM
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto a0
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		f = aT
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fp
	if fp != 0 {
		f = aT
		goto h
	}
	fO = aT
	goto aY
a1:
	q = c
	r = 114
	s = d
	goto b
cV:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c0
	}
	k6 = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, fr, k7)
	a = m.M
	if k8 == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fs = Fn1978(m, bD)
	a = m.M
	if fs == 0 {
		goto a1
	}
	I = fs
	goto aZ
cW:
	lc = m.Env.PyObject_GetAttr(m, I, ft)
	a = m.M
	ae = lc
	goto cX
cY:
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	cY = 0
	fy = Fn2264(m, U, ae)
	a = m.M
	if !(cY <= fy) {
		b0 = ae
		b1 = 114
		b2 = cY
		goto R
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto a3
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	if fy == 0 {
		goto c1
	}
	fB = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[40])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[41])))
	le = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cZ, le)
	a = m.M
	if aU == 0 {
		goto c2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		J = aU
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fC + 1
	J = aU
a4:
	li = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[46])))
	lj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fG == 0 {
		goto c3
	}
	lk = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	aV = lk
c4:
	if aV != 0 {
		goto c5
	}
	b0 = J
	b1 = 115
	b2 = cY
	goto R
a5:
	q = c
	r = 115
	s = d
	goto b
c1:
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM <= 1073741823 {
		goto c6
	}
	t = fL
	u = c
	i = b
	x = e
	y = d
	goto e
c2:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c7
	}
	lf = m.G11
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, fD, lg)
	a = m.M
	if lh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fE = Fn1978(m, cZ)
	a = m.M
	if fE == 0 {
		goto a5
	}
	J = fE
	goto a4
c3:
	ll = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	aV = ll
	goto c4
c5:
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		goto a6
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		f = aV
		goto h
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK == 0 {
		fO = aV
		goto aY
	}
	f = aV
	goto h
c6:
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	t = fN
	u = c
	i = b
	x = e
	y = d
	goto e
q:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	g = bK
	goto c
cO:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if aX&134217728 == 0 {
		ag = aW
		aY = aX
		goto r
	}
	lr = m.G35
	ls = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[49])))
	if aW == lr {
		goto S
	}
	lt = m.G5
	if af == lt {
		goto S
	}
	lu = m.G36
	if aW != lu {
		goto c8
	}
	if c == af {
		goto i
	}
S:
	fU = 121
	K = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	if K == 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	lD = m.G31
	if K == lD {
		goto a7
	}
	lE = m.G30
	if K == lE {
		goto a7
	}
	lF = m.G5
	if K != lF {
		goto c9
	}
a7:
	lG = m.G31
	c2 = base.B2i32(K == lG)
da:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a8:
	if c2 < 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	if c2 != 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	ag = fX
	aY = lI
r:
	if aY&268435456 == 0 {
		goto a9
	}
	lJ = m.G35
	lK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[50])))
	if ag == lJ {
		goto T
	}
	lL = m.G5
	if aZ == lL {
		goto T
	}
	lM = m.G36
	if ag != lM {
		goto db
	}
	if c == aZ {
		goto ba
	}
T:
	fY = 123
	L = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if L == 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	lP = m.G31
	if L == lP {
		goto bb
	}
	lQ = m.G30
	if L == lQ {
		goto bb
	}
	lR = m.G5
	if L != lR {
		goto dc
	}
bb:
	lS = m.G31
	c3 = base.B2i32(L == lS)
dd:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bc
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	if c3 < 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	f1 = c3
de:
	if f1 == 0 {
		goto a9
	}
ba:
	lU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[43])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f2 {
		bF = c4
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f2 + 1
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[43])))
	bF = lW
df:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		g = bF
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 == 0 {
		bJ = c
		bK = bF
		goto q
	}
	g = bF
	goto c
i:
	mg = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[43])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gp {
		bI = c9
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gp + 1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[43])))
	bI = mi
dg:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		g = bI
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		g = bI
		goto c
	}
	bJ = c
	bK = bI
	goto q
c8:
	lv = m.G37
	if aW != lv {
		goto S
	}
	if c == af {
		goto i
	}
	lw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lx = m.G37
	if c1 != lw {
		ag = lx
		aY = aX
		goto r
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	lA = m.G37
	if lz != ly {
		ag = lA
		aY = aX
		goto r
	}
	if c1 == 1 {
		goto i
	}
	lB = m.G37
	fT = 16
	lC = m.Env.Memcmp(m, c+fT, af+fT, c1)
	a = m.M
	if lC != 0 {
		ag = lB
		aY = aX
		goto r
	}
	goto i
c9:
	lH = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c2 = lH
	goto da
a9:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	c5 = lX
dh:
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ah == 0 {
		goto di
	}
	lY = m.G5
	if ah != lY {
		goto dj
	}
di:
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if f5 != 0 {
		c5 = f5
		goto dh
	}
	c6 = 0
	ai = c6
	aj = c6
	ak = c6
dk:
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l5 = m.G36
	if l4 != l5 {
		goto dl
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f8 <= 1073741823 {
		goto dm
	}
	al = c
U:
	if ai == 0 {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ge
	if ge != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	if ak == 0 {
		goto W
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto W
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if aj == 0 {
		g = al
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gh {
		g = al
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gi
	if gi == 0 {
		bJ = aj
		bK = al
		goto q
	}
	g = al
	goto c
db:
	lN = m.G17
	if ag != lN {
		goto T
	}
	if c == aZ {
		goto ba
	}
	lO = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	f1 = base.B2i32(lO != 0)
	goto de
dc:
	lT = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c3 = lT
	goto dd
dj:
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = f6 + 1
dn:
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f7 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f7 + 1
do:
	lZ = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = c7
	aj = lZ
	ak = ah
	goto dk
bd:
	l8 = m.G25
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.G10
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = Fn2012(m, gj, mb, l9)
	a = m.M
	if mc == 0 {
		goto dp
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+88)) = gk
	if bH == gk {
		goto X
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gl {
		goto X
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	md = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < gn {
		goto dq
	}
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(me))) = gn + 1
dq:
	Fn1960(m, aA, ai, ak, aj)
	a = m.M
	mf = m.G5
	t = mf
	u = c
	i = b
	x = e
	y = f
	goto e
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	gj = l7
	goto bd
be:
	if 1073741823 < c8 {
		al = bG
		goto U
	}
	gc = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		al = bG
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = bG
	goto U
dm:
	gb = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	c8 = gb
	bG = c
	goto be
dl:
	f9 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if f9 != 0 {
		l6 = *(*int32)(unsafe.Add(a, uint32(c)))
		c8 = l6
		bG = f9
		goto be
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if ga != 0 {
		goto dr
	}
	gj = 0
	goto bd
dp:
	Fn1960(m, aA, ai, ak, aj)
	a = m.M
	q = c
	r = 128
	s = f
	goto b
bf:
	q = g
	r = 132
	s = f
	goto b
cQ:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto ds
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gu, mm)
	a = m.M
	if mn == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	gv = Fn1978(m, da)
	a = m.M
	if gv == 0 {
		goto bf
	}
	N = gv
	goto aX
cR:
	mr = m.Env.PyObject_GetAttr(m, N, gw)
	a = m.M
	am = mr
	goto cS
cT:
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gy {
		goto bg
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gz
	if gz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bg:
	gA = 0
	gB = Fn2264(m, bB, am)
	a = m.M
	if gA <= gB {
		goto dt
	}
	ja = am
	jb = 132
du:
	jc = 0
	aF = ja
	aG = b
	aH = e
	aI = jc
	aJ = jb
	aK = f
	aL = jc
	aM = gA
	aN = g
	goto D
dt:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto bh
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bh:
	if gB == 0 {
		goto dv
	}
	gE = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[40])))
	db = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[41])))
	mt = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ms, db, mt)
	a = m.M
	if a1 == 0 {
		goto dw
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gF {
		O = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gF + 1
	O = a1
bi:
	mx = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[51])))
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gJ == 0 {
		goto dx
	}
	mz = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, O, gI)
	a = m.M
	bL = mz
dy:
	if bL != 0 {
		goto dz
	}
	ja = O
	jb = 133
	goto du
bj:
	q = g
	r = 133
	s = f
	goto b
j:
	i8 = m.G1
	Fn1958(m, i8+39798, bb, i8+1003)
	a = m.M
	i9 = 0
	as = i9
	at = b
	au = bc
	av = bd
	aw = f
	ax = i9
	ay = g
	goto p
k:
	mX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+87)))
	if mY&8 != 0 {
		goto dA
	}
	l = e
Y:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[52])))
	hf = m.Env.PySequence_Contains(m, l, m2)
	a = m.M
	if 0 <= hf {
		goto dB
	}
	bb = 141
	bc = l
	bd = h
	goto j
Z:
	mI = m.G31
	if v == mI {
		goto bk
	}
	mJ = m.G30
	if v == mJ {
		goto bk
	}
	mK = m.G5
	if v != mK {
		goto dC
	}
bk:
	mL = m.G31
	gT = base.B2i32(v == mL)
dD:
	gU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gU {
		goto bl
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gV
	if gV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bl:
	if gT == 0 {
		h = j
		goto k
	}
	gW = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[40])))
	de = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[41])))
	mN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mM, de, mN)
	a = m.M
	if a3 == 0 {
		goto dE
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gX {
		P = a3
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gX + 1
	P = a3
bm:
	mR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[53])))
	mS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if g1 == 0 {
		goto dF
	}
	mT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, P, g0)
	a = m.M
	C = mT
dG:
	if C != 0 {
		goto dH
	}
	g2 = 0
	aF = P
	aG = b
	aH = e
	aI = j
	aJ = 135
	aK = f
	aL = g2
	aM = g2
	aN = g
	goto D
bn:
	bb = 134
	bc = e
	bd = j
	goto j
dv:
	dd = m.Env.PyList_New(m, int32(1))
	a = m.M
	if dd != 0 {
		goto dI
	}
	q = g
	r = 137
	s = f
	goto b
dw:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto dJ
	}
	mu = m.G11
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, gG, mv)
	a = m.M
	if mw == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gH = Fn1978(m, db)
	a = m.M
	if gH == 0 {
		goto bj
	}
	O = gH
	goto bi
dx:
	mA = m.Env.PyObject_GetAttr(m, O, gI)
	a = m.M
	bL = mA
	goto dy
dz:
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bo:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		jd = bL
		je = 133
		goto cU
	}
	mB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mB))) = bL
	gM = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
	dc = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[54])))
	mD = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dc, mD)
	a = m.M
	if a2 == 0 {
		goto dK
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gN {
		v = a2
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gN + 1
	v = a2
	goto Z
dK:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto dL
	}
	mE = m.G11
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gO, mF)
	a = m.M
	if mG == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gP = Fn1978(m, dc)
	a = m.M
	if gP != 0 {
		v = gP
		goto Z
	}
	goto bn
dI:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gQ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gQ + 1
dM:
	mH = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(mH))) = bB
	h = dd
	goto k
dC:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gR <= gS {
		gT = gS
		goto dD
	}
	dE = v
	dF = e
	dG = j
	dH = 134
	dI = f
	dJ = gR
	dK = 0
	dL = g
	goto bY
dE:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto bp
	}
	mO = m.G11
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gY, mP)
	a = m.M
	if mQ != 0 {
		goto dN
	}
	bb = 135
	bc = e
	bd = j
	goto j
bp:
	gZ = Fn1978(m, de)
	a = m.M
	if gZ != 0 {
		P = gZ
		goto bm
	}
	bb = 135
	bc = e
	bd = j
	goto j
dN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dF:
	mU = m.Env.PyObject_GetAttr(m, P, g0)
	a = m.M
	C = mU
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g3 {
		goto bq
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g4
	if g4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bq:
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g5 <= bM {
		goto br
	}
	if bM <= g5>>1 {
		goto br
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g6 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = g6 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bM + 1
	mV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mV+bM<<2))) = C
dP:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		h = j
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		h = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = j
	goto k
br:
	mW = m.Env.PyList_Append(m, j, C)
	a = m.M
	if mW != -1 {
		goto dP
	}
	be = f
	bf = g
	bg = C
	bh = j
	bi = 135
	bj = 0
	goto o
dA:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g9 + 1
dQ:
	ha = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bN = m.Env.PyObject_VectorcallMethod(m, m0, b+64, int32(-2147483646), int32(0))
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hb {
		goto bs
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hc
	if hc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bs:
	if bN == 0 {
		bb = 140
		bc = e
		bd = h
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		l = bN
		goto Y
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = he
	if he != 0 {
		l = bN
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = bN
	goto Y
dB:
	if hf != 1 {
		goto dR
	}
	hg = 0
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		aC = hh
		aD = hg
		goto f
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	as = hj
	at = b
	au = l
	av = h
	aw = f
	ax = hg
	ay = g
	goto p
f:
	as = aC
	at = b
	au = l
	av = h
	aw = f
	ax = aD
	ay = g
	goto p
dR:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		hl = df
		goto dS
	}
	hk = df + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hk
	hl = hk
dS:
	m3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= m3 {
		goto dT
	}
	dx = hl
	dy = 0
dU:
	if 1073741823 < dx {
		goto bt
	}
	iW = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bt:
	iX = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < iY {
		aC = iX
		aD = dy
		goto f
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = iY + 1
	as = iZ
	at = b
	au = l
	av = h
	aw = f
	ax = dy
	ay = g
	goto p
s:
	i0 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = bO
	if bZ == 0 {
		goto aa
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < i1 {
		goto aa
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i2
	if i2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto ab
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	i5 = 0
	if p == i5 {
		goto ac
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto ac
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	b3 = i5
	b4 = f
	b5 = g
	aE = h
	b6 = l
	b7 = h
	b8 = n
	b9 = k
	ca = 0
	goto B
dT:
	hm = 0
	a4 = hm
	dg = hm
dV:
	m4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(m4+dg<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hn + 1
dW:
	if a4 == 0 {
		goto ad
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ad
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ad:
	hq = dg + 1
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	dh = m5
dX:
	an = *(*int32)(unsafe.Add(a, uint32(dh)))
	if an == 0 {
		goto dY
	}
	m6 = m.G5
	if an != m6 {
		goto dZ
	}
dY:
	hr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hr != 0 {
		dh = hr
		goto dX
	}
	di = 0
	bO = di
	o = di
	p = di
d0:
	hu = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[40])))
	dk = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[41])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, m8, dk, m9)
	a = m.M
	if a5 == 0 {
		goto d1
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hv {
		D = a5
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv + 1
	D = a5
bu:
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[42])))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto d2
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, D, hy)
	a = m.M
	Q = nf
d3:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto d4
	}
	if 1073741823 < bP {
		goto bv
	}
	hA = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	nh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ni = m.G43
	if nh == ni {
		goto d5
	}
	a6 = Q
	aB = 0
	hF = -2147483646
	hG = b + 68
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	hH = 0
	bQ = Fn1968(m, a6, hG, hF, hH)
	a = m.M
	if aB == hH {
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hI {
		goto ae
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hJ
	if hJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hK {
		goto bw
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hL
	if hL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	if bQ != 0 {
		goto d7
	}
	n = 148
a:
	ba = *(*int32)(unsafe.Add(a, uint32(V)+88))
	nH = m.G63
	if ba == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	X = *(*int32)(unsafe.Add(a, uint32(nH)))
	if aq != X {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = 0
	bX = ba
d9:
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iN {
		goto af
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO
	if iO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	iP = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bO
	if bY == 0 {
		goto ag
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iQ {
		goto ag
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iR
	if iR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iS {
		goto ah
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iT
	if iT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	nS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hq < nS {
		a4 = k
		dg = hq
		goto dV
	}
	nT = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = nT
	dy = k
	goto dU
dZ:
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hs + 1
ea:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ht {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ht + 1
eb:
	m7 = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	bO = an
	o = dj
	p = m7
	goto d0
d1:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto bx
	}
	na = m.G11
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_GivenExceptionMatches(m, hw, nb)
	a = m.M
	if nc != 0 {
		goto ec
	}
	n = 148
	goto a
bx:
	hx = Fn1978(m, dk)
	a = m.M
	if hx != 0 {
		D = hx
		goto bu
	}
	n = 148
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
d2:
	ng = m.Env.PyObject_GetAttr(m, D, hy)
	a = m.M
	Q = ng
	goto d3
aj:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	n = ds
	goto a
ak:
	no = m.G31
	if w == no {
		goto by
	}
	np = m.G30
	if w == np {
		goto by
	}
	nq = m.G5
	if w != nq {
		goto ed
	}
by:
	nr = m.G31
	hV = base.B2i32(w == nr)
ee:
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto bz
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bz:
	if hV == 0 {
		goto bA
	}
	hY = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[40])))
	do = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[41])))
	nt = *(*int32)(unsafe.Add(a, uint32(do)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ns, do, nt)
	a = m.M
	if a8 == 0 {
		goto ef
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hZ {
		R = a8
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hZ + 1
	R = a8
bB:
	nx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[53])))
	ny = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if h3 == 0 {
		goto eg
	}
	nz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, R, h2)
	a = m.M
	ao = nz
eh:
	if ao == 0 {
		in = R
		goto bC
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bD
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	h6 = Fn2264(m, k, ao)
	a = m.M
	if 0 <= h6 {
		goto ei
	}
	bR = ao
	bS = 150
ej:
	il = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < il {
		n = bS
		goto a
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = im
	if im == 0 {
		dr = bR
		ds = bS
		goto aj
	}
	n = bS
	goto a
d4:
	if bP <= 1073741823 {
		goto ek
	}
	n = 148
	goto a
d5:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
el:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
em:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bE
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bE:
	a6 = dl
	aB = dm
	hF = 3
	hG = b + 64
	goto d6
d7:
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hM {
		goto bF
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hN
	if hN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bF:
	hO = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[40])))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[54])))
	nk = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dn, nk)
	a = m.M
	if a7 == 0 {
		goto en
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hP {
		w = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hP + 1
	w = a7
	goto ak
en:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto bG
	}
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, hQ, nm)
	a = m.M
	if nn != 0 {
		goto eo
	}
	n = 150
	goto a
bG:
	hR = Fn1978(m, dn)
	a = m.M
	if hR != 0 {
		w = hR
		goto ak
	}
	n = 150
	goto a
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
ek:
	hS = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hS
	hT = 148
	if hS != 0 {
		n = hT
		goto a
	}
	dr = D
	ds = hT
	goto aj
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iF {
		n = bV
		goto a
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iG
	if iG != 0 {
		n = bV
		goto a
	}
	dr = bU
	ds = bV
	goto aj
l:
	iy = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bO
	if bT == 0 {
		goto al
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iz {
		goto al
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iA
	if iA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
al:
	if o == 0 {
		goto am
	}
	iB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iB {
		goto am
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iC
	if iC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	if p == 0 {
		aC = W
		aD = k
		goto f
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iD {
		aC = W
		aD = k
		goto f
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iE
	if iE != 0 {
		aC = W
		aD = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aC = W
	aD = k
	goto f
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	W = ix
	goto l
bA:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 != 0 {
		goto ep
	}
	n = 153
	goto a
bC:
	bU = in
	bV = 150
	goto bH
ed:
	hU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if hU < 0 {
		in = w
		goto bC
	}
	hV = hU
	goto ee
ef:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto bJ
	}
	nu = m.G11
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, h0, nv)
	a = m.M
	if nw != 0 {
		goto eq
	}
	n = 150
	goto a
bJ:
	h1 = Fn1978(m, do)
	a = m.M
	if h1 != 0 {
		R = h1
		goto bB
	}
	n = 150
	goto a
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eg:
	nA = m.Env.PyObject_GetAttr(m, R, h2)
	a = m.M
	ao = nA
	goto eh
ei:
	h7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h7 {
		goto bK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h8
	if h8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bK:
	if h6 == 0 {
		goto bA
	}
	ap = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ap == 0 {
		n = 151
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h9 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h9 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ia + 1
es:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = g
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ib {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ib + 1
et:
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = A
	ic = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ic {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ic + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = z
	S = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if S == 0 {
		bR = ap
		bS = 151
		goto ej
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < id {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = id + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ig {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ig + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = f
	nB = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[50])))
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ih {
		ii = dp
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ih + 1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[50])))
	ii = nD
ey:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ij {
		W = S
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ik
	if ik != 0 {
		W = S
		goto l
	}
	ix = S
	goto bI
ep:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = io + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = l
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = g
	T = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if T == 0 {
		bU = a9
		bV = 153
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iq + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	ir = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ir {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ir + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = U
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = is + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = f
	nE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[50])))
	it = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < it {
		iu = dq
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = it + 1
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[50])))
	iu = nG
eE:
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		W = T
		goto l
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iw
	if iw != 0 {
		W = T
		goto l
	}
	ix = T
	goto bI
d8:
	nI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if iH&67108864 == 0 {
		goto eF
	}
	nJ = Fn1976(m, aq, X)
	a = m.M
	dw = nJ
bL:
	if dw == 0 {
		goto s
	}
	nR = *(*int32)(unsafe.Add(a, uint32(V)+88))
	bW = nR
bM:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = iM
	if bW == iM {
		goto af
	}
	bX = bW
	goto d9
eF:
	nK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+84))
	if -1 < nL {
		goto t
	}
	if -1 < iH {
		goto t
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if nM&1073741824 == 0 {
		goto t
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if nN&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto eG
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if iI < 1 {
		goto s
	}
	du = dt + 16
	iJ = iI
eH:
	nO = *(*int32)(unsafe.Add(a, uint32(du)))
	if nO == X {
		bW = ba
		goto bM
	}
	iK = iJ + -1
	if iK == 0 {
		goto s
	}
	du = du + 4
	iJ = iK
	goto eH
t:
	nQ = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = nQ
	goto bL
eG:
	dv = aq
eI:
	if dv == 0 {
		goto eJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if iL != X {
		dv = iL
		goto eI
	}
	bW = ba
	goto bM
eJ:
	nP = m.G14
	dw = base.B2i32(X == nP)
	goto bL
}
func Fn5592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, jl, b, df, jm, ca, jn, aN, dg, dh, jo, jp, jq, di, cb, Q int32
	var jr, dj, js, dk, jt, ju, n, cc, dl, dm, jv, jw, bn, bo, dn, do int32
	var dp, dq, dr, aO, aj, ds, dt, o, du, dv, dw, dx, dy, dz, jx, jy int32
	var jz, jA, dA, dB, dC, dD, dE, dF, dG, dH, jB, cd, jC, aP, dI, dJ int32
	var jD, jE, jF, dK, ce, R, jG, dL, jH, dM, jI, jJ, p, cf, dN, dO int32
	var jK, jL, bp, bq, dP, dQ, dR, dS, dT, aQ, ak, dU, dV, q, dW, dX int32
	var dY, dZ, d0, d1, jM, jN, jO, jP, d2, d3, d4, d5, d6, aR, jQ, jR int32
	var jS, jT, al, d7, br, d8, d9, ea, jU, jV, eb, aS, ec, ed, ee, ef int32
	var eg, cg, jW, jX, aT, eh, ei, ej, ek, aU, bs, jY, ch, S, jZ, el int32
	var ci, em, cj, en, j0, am, B, C, eo, ep, j1, ck, j2, aV, eq, er int32
	var j3, j4, j5, cl, T, j6, es, j7, et, j8, j9, r, eu, ev, ew, ka int32
	var ex, kb, ey, kc, kd, j, ez, eA, ke, kf, an, eB, cm, eC, eD, eE int32
	var kg, kh, ao, ap, eF, eG, cn, co, eH, eI, G, U, bt, bu, eJ, aW int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, ki, cp, kj, aX, e2, e3, kk, kl, km, e4, cq, V, kn, e5 int32
	var ko, e6, kp, kq, s, e7, e8, e9, kr, ks, aq, ar, fa, fb, cr, cs int32
	var fc, fd, H, bv, W, bw, kt, fe, as, ff, fg, fh, fi, fj, fk, ku int32
	var fl, kv, fm, kw, kx, X, fn, ky, fo, fp, bx, kz, ct, Y, kA, fq int32
	var cu, fr, cv, fs, kB, at, cw, au, ft, fu, kC, cx, kD, aY, fv, fw int32
	var kE, kF, kG, cy, Z, kH, fx, kI, fy, kJ, kK, t, cz, fz, fA, fB int32
	var kL, cA, kM, aZ, fC, fD, kN, kO, kP, cB, a0, kQ, kR, av, aw, fE int32
	var fF, cC, cD, fG, fH, I, aa, by, bz, fI, a1, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, cE, fS, kS, cF, kT, a2, fT, fU, kU, kV, kW, cG int32
	var ab, kX, fV, kY, fW, kZ, k0, u, fX, fY, fZ, k1, k2, ax, ay, f0 int32
	var f1, cH, cI, f2, f3, ac, J, bA, bB, k3, f4, a3, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, v, bC, gg, gh, gi, bD, gj, gk, gl int32
	var bE, gm, gn, gp, bF, gq, gr, gs, bG, gt, gu, gv, gw, k4, K, w int32
	var k5, gx, k6, k7, k8, k9, la, gy, cJ, gz, cK, cL, gA, gB, cM, gC int32
	var lb, a4, gD, lc, cN, gE, L, gF, ld, gG, le, gH, lf, lg, ad, gI int32
	var cO, lh, gJ, gK, li, gL, lj, gM, lk, ll, k, gN, lm, ln, lo, lp int32
	var gO, gP, gQ, gR, gS, a5, lq, lr, N, ls, lt, gT, lu, gU, lv, lw int32
	var x, gV, gW, gX, lx, ly, az, aA, gY, gZ, cP, cQ, g0, g1, ae, a6 int32
	var bH, bI, lz, lA, g2, a7, g3, g4, g5, lB, g6, g7, g8, g9, ha, aB int32
	var lC, hb, lD, hc, lE, lF, lG, lH, lI, hd, he, bJ, lJ, lK, lL, hf int32
	var D, hg, hh, lM, lN, O, lO, hi, lP, hj, lQ, lR, E, hk, hl, lS int32
	var lT, a8, a9, hm, hn, cR, cS, ho, hp, af, ba, bK, bL, lU, lV, bM int32
	var hq, hr, cT, bN, cU, hs, ht, lW, lX, lY, lZ, l4, l5, aC, l6, hu int32
	var hv, l7, l8, l9, hw, hx, hy, hz, ma, hA, mb, mc, md, me, mf, mg int32
	var hB, mh, hC, mi, mj, y, bO, mk, ml, P, mm, hD, mn, hE, mo, mp int32
	var ag, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cV, mq, hO, mr, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, bb, mC, mD, mE, mF, bP, ah, hP int32
	var mG, mH, cW, mI, hQ, bc, hR, hS, aD, mJ, mK, aE, hT, hU, bQ, hV int32
	var hW, g, h, bR, z, mL, mM, hX, hY, mN, mO, mP, mQ, mR, mS, aF int32
	var aG, hZ, bS, h0, h1, h2, h3, h4, h5, aH, bT, h6, h7, h8, bU, h9 int32
	var ia, ib, bV, ic, id, ie, bW, ig, ih, ii, bX, ij, ik, cX, il, mT int32
	var f, mU, ai, mV, l, mW, mX, mY, bd, cY, cZ, im, in, c0, c1, io int32
	var c2, mZ, c3, ip, m0, iq, c4, ir, c5, c6, is, it, c7, iu, m1, i int32
	var bY, m2, m3, iv, iw, A, c8, ix, c9, m4, m5, iy, be, iz, m6, m7 int32
	var bf, iA, iB, da, iC, iD, bg, iE, F, bh, m8, iF, iG, db, iH, bi int32
	var iI, dc, iJ, dd, aI, aJ, iK, iL, iM, bZ, iN, iO, iP, iQ, iR, iS int32
	var aK, b0, b1, m9, na, b2, iT, iU, iV, iW, iX, iY, aL, bj, iZ, b3 int32
	var i0, i1, i2, i3, bk, i4, i5, c, d, b4, i6, i7, bl, bm, b5, i8 int32
	var i9, b6, ja, jb, b7, jc, jd, b8, je, jf, b9, jg, jh, ji, de, aM int32
	var jj, jk int32
	_ = na
	e = 0
	jl = m.G0
	b = jl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	df = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[57])))
	ca = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	jn = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jm, ca, jn)
	a = m.M
	if aN == e {
		goto bi
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Q = aN
bk:
	jr = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[59])))
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if dk == 0 {
		goto bl
	}
	jt = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, Q, dj)
	a = m.M
	n = jt
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cc = 97
	if n != 0 {
		goto bn
	}
	c = 0
	d = cc
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b4 == 0 {
		goto l
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto l
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
l:
	bl = d
	bm = c
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b5 == 0 {
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i8 {
		goto m
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i9
	if i9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b6 == 0 {
		goto n
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		goto n
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto o
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jc {
		goto o
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jd
	if jd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 == 0 {
		goto p
	}
	je = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < je {
		goto p
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jf
	if jf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == 0 {
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jg {
		goto q
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jh
	if jh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
q:
	ji = m.G1
	Fn5456(m, ji+34162, bl, ji+939)
	a = m.M
	de = 0
	aM = bm
af:
	if aM == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	m.G0 = b + 96
	return de
bi:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ag
	}
	jo = m.G11
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dh, jp)
	a = m.M
	if jq != 0 {
		goto bo
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	c = di
	d = 97
	goto a
ag:
	cb = Fn5459(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if cb != 0 {
		Q = cb
		goto bk
	}
	c = 0
	d = 97
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bl:
	ju = m.Env.PyObject_GetAttr(m, Q, dj)
	a = m.M
	n = ju
	goto bm
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jw = m.G43
	if jv == jw {
		goto bp
	}
	dr = b + 20
	aO = n
	aj = 0
	ds = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	dt = 0
	o = Fn5445(m, aO, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if aj == dt {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	if o == dz {
		c = dw
		d = cc
		goto a
	}
	jx = m.G31
	if o == jx {
		goto aj
	}
	jy = m.G30
	if o == jy {
		goto aj
	}
	jz = m.G5
	if o != jz {
		goto br
	}
aj:
	jA = m.G31
	dC = base.B2i32(o == jA)
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	if dC != 0 {
		goto al
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[57])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[58])))
	jC = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cd, jC)
	a = m.M
	if aP == dG {
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	R = aP
bv:
	jG = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[60])))
	jH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dM == 0 {
		goto bw
	}
	jI = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, R, dL)
	a = m.M
	p = jI
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cf = 98
	if p != 0 {
		goto by
	}
	c = 0
	d = cf
	goto a
bp:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dn {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dn + 1
bz:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	dr = b + 16
	aO = bo
	aj = bn
	ds = 2
	goto bq
br:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dB < dA {
		c = dA
		d = cc
		goto a
	}
	dC = dB
	goto bs
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eb = 0
	aS = m.Env.PyObject_VectorcallMethod(m, jV, b+16, int32(-2147483646), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto an
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ed
	if ed != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aS != 0 {
		goto bD
	}
	c = eb
	d = 101
	goto a
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	al = Fn5445(m, jT, b+20, -2147483647, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	Fn5428(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	d7 = 99
	if al == aR {
		bl = d7
		bm = dF
		goto h
	}
	br = 0
	Fn5446(m, al, br, br, br)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = d7
	bm = br
	goto h
bt:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ap
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dJ, jE)
	a = m.M
	if jF != 0 {
		goto bE
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	c = dK
	d = 98
	goto a
ap:
	ce = Fn5459(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	if ce != 0 {
		R = ce
		goto bv
	}
	c = 0
	d = 98
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bw:
	jJ = m.Env.PyObject_GetAttr(m, R, dL)
	a = m.M
	p = jJ
	goto bx
by:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G43
	if jK == jL {
		goto bF
	}
	dT = b + 20
	aQ = p
	ak = 0
	dU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	dV = 0
	q = Fn5445(m, aQ, dT, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if ak == dV {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d1
	if q == d1 {
		c = dY
		d = cf
		goto a
	}
	jM = m.G31
	if q == jM {
		goto as
	}
	jN = m.G30
	if q == jN {
		goto as
	}
	jO = m.G5
	if q != jO {
		goto bH
	}
as:
	jP = m.G31
	d4 = base.B2i32(q == jP)
bI:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if d4 == 0 {
		goto bB
	}
	goto al
bF:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dP {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dP + 1
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	dT = b + 16
	aQ = bq
	ak = bp
	dU = 2
	goto bG
bH:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if d3 < d2 {
		c = d2
		d = cf
		goto a
	}
	d4 = d3
	goto bI
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aT = m.Env.PyObject_VectorcallMethod(m, jX, b+16, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aT == 0 {
		c = cg
		d = 102
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ej {
		goto ax
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek
	if ek != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ax:
	aU = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	ch = jY
bM:
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	if S == 0 {
		goto bN
	}
	jZ = m.G5
	if S != jZ {
		goto bO
	}
bN:
	el = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if el != 0 {
		ch = el
		goto bM
	}
	ci = 0
	am = ci
	B = ci
	C = ci
bP:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	ep = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[57])))
	ck = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[64])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, j1, ck, j2)
	a = m.M
	if aV == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	T = aV
bS:
	j6 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[65])))
	j7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	et = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if et == 0 {
		goto bT
	}
	j8 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, T, es)
	a = m.M
	r = j8
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if r == 0 {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	ka = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[66])))
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ey == ew {
		goto bV
	}
	kc = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, l0, ex)
	a = m.M
	j = kc
bW:
	if j == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ez + 1
bX:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eA
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	an = m.Env.PyObject_VectorcallMethod(m, kf, b+16, int32(-2147483647), eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if eB < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
u:
	if an == 0 {
		goto e
	}
	kg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kh = m.G43
	if kg == kh {
		goto bZ
	}
	G = 0
	U = r
	bt = aU
	bu = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eJ = 0
	aW = Fn5445(m, U, bt, bu, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	if G == eJ {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eQ
	if aW == eQ {
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eR {
		goto aB
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eS
	if eS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	if B == eT {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto y
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eY {
		goto z
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[57])))
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[68])))
	kj = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cp, kj)
	a = m.M
	if aX == e0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	V = aX
b2:
	kn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[69])))
	ko = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if e6 == 0 {
		goto b3
	}
	kp = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, V, e5)
	a = m.M
	s = kp
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	e7 = 112
	if s != 0 {
		goto b5
	}
	c = 0
	d = e7
	goto a
bO:
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = em + 1
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < en {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = en + 1
b7:
	j0 = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = S
	B = cj
	C = j0
	goto bP
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT == 0 {
		goto A
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == h8 {
		goto B
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h9 {
		goto B
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia
	if ia != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ib
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bV == ib {
		goto C
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto C
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = id
	if id != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bW == ie {
		goto D
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ig {
		goto D
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ih
	if ih != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ii
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bX == ii {
		goto E
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto E
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
E:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	il = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	if il == cX {
		f = cX
		goto b8
	}
	mT = *(*int32)(unsafe.Add(a, uint32(il)+4))
	f = mT
b8:
	mU = m.G25
	ai = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = m.G63
	if f == ai {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(mV)))
	if f == l {
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+84))
	if -1 < mX {
		goto aC
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if mY&64 == 0 {
		goto aC
	}
	if ai == 0 {
		goto b9
	}
	bd = 1
	if f == ai {
		i = bd
		goto c
	}
	if f == l {
		i = bd
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY != 0 {
		goto ca
	}
	cZ = f
cb:
	if cZ == 0 {
		goto cc
	}
	im = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if im != ai {
		cZ = im
		goto cb
	}
	i = bd
c:
	bY = i
F:
	iv = bY
cd:
	if iv != 0 {
		goto i
	}
	bj = 108
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = am
	if b3 == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bk = 0
	if C == bk {
		c = bk
		d = bj
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		c = bk
		d = bj
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		c = bk
		d = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = bk
	d = bj
	goto a
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aD
	}
	j3 = m.G11
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, er, j4)
	a = m.M
	if j5 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto e
aD:
	cl = Fn5459(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	if cl == 0 {
		goto e
	}
	T = cl
	goto bS
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bT:
	j9 = m.Env.PyObject_GetAttr(m, T, es)
	a = m.M
	r = j9
	goto bU
bV:
	kd = m.Env.PyObject_GetAttr(m, l0, ex)
	a = m.M
	j = kd
	goto bW
bY:
	cm = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eD = cm
ch:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto u
cg:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC
	goto ch
bZ:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eF + 1
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	cn = 2
	co = b + 16
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = ao
	U = ap
	bt = co
	bu = cn
	goto v
b0:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aE
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e3, kl)
	a = m.M
	if km != 0 {
		goto ck
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	bl = 112
	bm = e4
	goto h
aE:
	cq = Fn5459(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cq != 0 {
		V = cq
		goto b2
	}
	bl = 112
	bm = 0
	goto h
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b3:
	kq = m.Env.PyObject_GetAttr(m, V, e5)
	a = m.M
	s = kq
	goto b4
b5:
	e8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ks = m.G43
	if kr == ks {
		goto cl
	}
	H = 0
	bv = -2147483644
	W = s
	bw = b + 16 | 4
I:
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fe = 0
	as = Fn5445(m, W, bw, bv, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if H == fe {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk
	if as == fk {
		c = fh
		d = e7
		goto a
	}
	ku = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[70])))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fm == 0 {
		goto cm
	}
	kw = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	X = kw
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	fn = 113
	if X == 0 {
		aH = fn
		goto f
	}
	ky = m.Env.PyObject_SetItem(m, X, l1, as)
	a = m.M
	if ky < 0 {
		aH = fn
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	ct = kz
co:
	Y = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Y == 0 {
		goto cp
	}
	kA = m.G5
	if Y != kA {
		goto cq
	}
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if fq != 0 {
		ct = fq
		goto co
	}
	cu = 0
	at = cu
	cw = cu
	au = cu
cr:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[64])))
	kD = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cx, kD)
	a = m.M
	if aY == ft {
		goto cs
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	Z = aY
cu:
	kH = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[64])))
	kI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if fy == 0 {
		goto cv
	}
	kJ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, Z, fx)
	a = m.M
	t = kJ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	cz = 119
	if t == 0 {
		v = cz
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	fB = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[57])))
	cA = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[71])))
	kM = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cA, kM)
	a = m.M
	if aZ == 0 {
		goto cx
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = aZ
cz:
	kQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G43
	if kQ == kR {
		goto cA
	}
	I = 0
	aa = t
	by = -2147483646
	bz = aU
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	fI = 0
	a1 = Fn5445(m, aa, bz, by, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if I == fI {
		goto L
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto L
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fL {
		goto aJ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	if a1 == fP {
		v = cz
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	fS = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[57])))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[64])))
	kT = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cF, kT)
	a = m.M
	if a2 == cE {
		goto cB
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	ab = a2
cD:
	kX = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[72])))
	kY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fW == 0 {
		goto cE
	}
	kZ = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, ab, fV)
	a = m.M
	u = kZ
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fX = 122
	if u == 0 {
		v = fX
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aM
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cG
	}
	ac = u
	J = 0
	bA = -2147483646
	bB = aU
M:
	k3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	f4 = 0
	a3 = Fn5445(m, ac, bB, bA, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	if J == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	if a3 == f9 {
		v = fX
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn5428(m, at)
	a = m.M
	Fn5428(m, cw)
	a = m.M
	Fn5428(m, au)
	a = m.M
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		de = gc
		aM = as
		goto af
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	de = ge
	aM = as
	goto af
cl:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa + 1
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fb + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	cr = 5
	cs = b + 16
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = aq
	bv = cr
	W = ar
	bw = cs
	goto I
cm:
	kx = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	X = kx
	goto cn
f:
	c = as
	d = aH
	goto a
cq:
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr + 1
cJ:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fs + 1
cK:
	kB = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	at = cv
	cw = Y
	au = kB
	goto cr
d:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
O:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == gi {
		goto P
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gj {
		goto P
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gk
	if gk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
P:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gl
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE == gl {
		goto Q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gp
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == gp {
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto R
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
R:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == gs {
		goto S
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gt {
		goto S
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gu
	if gu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
S:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	k4 = m.G63
	if gw == gv {
		aG = v
		goto aP
	}
	K = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k4)))
	if K == w {
		goto cL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if gx&67108864 == 0 {
		goto cM
	}
	k6 = Fn5582(m, K, w)
	a = m.M
	cN = k6
aQ:
	if cN == 0 {
		aG = v
		goto aP
	}
cL:
	gE = m.G1
	Fn5456(m, gE+34162, v, gE+939)
	a = m.M
	Fn5593(m, bx, b+80, b+84, b+92)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gF + 1
cN:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[70])))
	le = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if gH == 0 {
		goto cO
	}
	lf = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	ad = lf
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	gI = 124
	if ad != 0 {
		goto cQ
	}
	g = 0
	h = gI
b:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	Fn5428(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	Fn5428(m, z)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5428(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	mM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5428(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Fn5594(m, bR, b+36, b+40, b+44)
	a = m.M
	Fn5593(m, bR, b+60, b+56, b+52)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hX {
		goto aR
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hY
	if hY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5585(m, bR, mN, mO, mP)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5484(m, bR, mQ, mR, mS)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	aG = h
aP:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cw
	if bS == 0 {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h0 {
		goto T
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h1
	if h1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	if at == 0 {
		goto U
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h2 {
		goto U
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h3
	if h3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if au == 0 {
		aH = aG
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		aH = aG
		goto f
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		aH = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aH = aG
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	v = gf
	goto d
aT:
	gf = 119
	goto aS
cs:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cR
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fw, kF)
	a = m.M
	if kG == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	cy = Fn5459(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if cy != 0 {
		Z = cy
		goto cu
	}
	v = 119
	goto d
cv:
	kK = m.Env.PyObject_GetAttr(m, Z, fx)
	a = m.M
	t = kK
	goto cw
cx:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cS
	}
	kN = m.G11
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fD, kO)
	a = m.M
	if kP == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	cB = Fn5459(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB == 0 {
		v = cz
		goto d
	}
	a0 = cB
	goto cz
cA:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fE {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fE + 1
cT:
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fF + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	cC = 3
	cD = b + 16
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = av
	aa = aw
	by = cC
	bz = cD
	goto K
cB:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aU
	}
	kU = m.G11
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, fU, kV)
	a = m.M
	if kW != 0 {
		goto cV
	}
	gf = 122
	goto aS
aU:
	cG = Fn5459(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if cG != 0 {
		ab = cG
		goto cD
	}
	v = 122
	goto d
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cE:
	k0 = m.Env.PyObject_GetAttr(m, ab, fV)
	a = m.M
	u = k0
	goto cF
cG:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f0 + 1
cW:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f1 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	cH = 3
	cI = b + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f2 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f3
	if f3 != 0 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = ay
	J = ax
	bA = cH
	bB = cI
	goto M
cM:
	k7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto j
	}
	if -1 < gx {
		goto j
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if k9&1073741824 == 0 {
		goto j
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if la&64 == 0 {
		goto j
	}
	gy = 1
	if K == w {
		a4 = gy
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if cJ == 0 {
		goto cY
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= gz {
		goto cZ
	}
	gD = 0
c0:
	cN = gD
	goto aQ
j:
	lc = m.Env.PyErr_GivenExceptionMatches(m, K, w)
	a = m.M
	cN = lc
	goto aQ
g:
	gD = a4
	goto c0
cY:
	cM = K
c1:
	if cM == 0 {
		goto c2
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if gC != w {
		cM = gC
		goto c1
	}
	a4 = gy
	goto g
cZ:
	cK = cJ + 16
	cL = gz + -1
c3:
	gA = *(*int32)(unsafe.Add(a, uint32(cK)))
	gB = base.B2i32(gA == w)
	if gA == w {
		a4 = gB
		goto g
	}
	if cL != 0 {
		cK = cK + 4
		cL = cL + -1
		goto c3
	}
	a4 = gB
	goto g
c2:
	lb = m.G14
	a4 = base.B2i32(w == lb)
	goto g
cO:
	lg = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	ad = lg
	goto cP
cQ:
	cO = 0
	lh = m.Env.PyObject_DelItem(m, ad, l1)
	a = m.M
	if lh < cO {
		g = cO
		h = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aV:
	li = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[70])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gM == 0 {
		goto c4
	}
	lk = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l0, gL)
	a = m.M
	k = lk
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	gN = 125
	if k == 0 {
		g = cO
		h = gN
		goto b
	}
	lm = m.G31
	if k == lm {
		goto aW
	}
	ln = m.G30
	if k == ln {
		goto aW
	}
	lo = m.G5
	if k != lo {
		goto c6
	}
aW:
	lp = m.G31
	gQ = base.B2i32(k == lp)
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gR {
		goto aX
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gS
	if gS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if gQ != 0 {
		goto V
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5583(m, a5, b+52, b+56, b+60)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[64])))
	N = Fn5443(m, lr)
	a = m.M
	if N != 0 {
		goto c8
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g6 = 0
	g7 = ls
c9:
	g8 = 0
	g9 = g6
	ha = g7
da:
	Fn5428(m, g9)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	Fn5428(m, g8)
	a = m.M
	Fn5428(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	lC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5428(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	hb = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	if hb == aB {
		hc = aB
		goto db
	}
	lD = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	hc = lD
db:
	lE = m.G63
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.G25
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = Fn5492(m, hc, lH, lF)
	a = m.M
	if lI != 0 {
		goto dc
	}
	hu = aB
	hv = 127
dd:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5585(m, a5, l7, l8, l9)
	a = m.M
	g = hu
	h = hv
	goto b
c4:
	ll = m.Env.PyObject_GetAttr(m, l0, gL)
	a = m.M
	k = ll
	goto c5
c6:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gP < gO {
		g = gO
		h = gN
		goto b
	}
	gQ = gP
	goto c7
V:
	mg = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[73])))
	mh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hC == 0 {
		goto de
	}
	mi = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, L, hB)
	a = m.M
	y = mi
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	bO = 131
	if y != 0 {
		goto dg
	}
	g = 0
	h = bO
	goto b
dh:
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5428(m, ma)
	a = m.M
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hA
	mb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5428(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	mc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5428(m, mc)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+52))
	me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5585(m, a5, md, me, mf)
	a = m.M
	goto V
dc:
	hf = m.G1
	Fn5456(m, hf+34162, 127, hf+939)
	a = m.M
	Fn5593(m, a5, b+88, b+48, b+76)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hg + 1
di:
	hh = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[74])))
	O = Fn5443(m, lN)
	a = m.M
	if O == hh {
		cT = hh
		goto a0
	}
	lO = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[75])))
	lP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if hj == 0 {
		goto dj
	}
	lQ = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, O, hi)
	a = m.M
	E = lQ
dk:
	if E != 0 {
		goto dl
	}
	cT = O
a0:
	bN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn5428(m, cU)
	a = m.M
	Fn5428(m, cT)
	a = m.M
	Fn5428(m, cU)
	a = m.M
	Fn5594(m, bN, b+44, b+40, b+36)
	a = m.M
	Fn5593(m, bN, b+64, b+68, b+72)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hs {
		goto a1
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ht
	if ht != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5585(m, bN, lW, lX, lY)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5484(m, bN, lZ, l4, l5)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hu = l6
	hv = 129
	goto dd
dm:
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto a2
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5428(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5428(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	lL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5428(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	goto V
c8:
	lt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[65])))
	lu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gU == 0 {
		goto dn
	}
	lv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, N, gT)
	a = m.M
	x = lv
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x != 0 {
		goto dp
	}
	gV = 0
	g8 = N
	g9 = gV
	ha = gV
	goto da
dn:
	lw = m.Env.PyObject_GetAttr(m, N, gT)
	a = m.M
	x = lw
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a3:
	lx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ly = m.G43
	if lx == ly {
		goto dq
	}
	ae = x
	a6 = 0
	bH = -2147483647
	bI = aU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lA
	g2 = 0
	a7 = Fn5445(m, ae, bI, bH, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn5428(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g5
	if a7 != 0 {
		goto dm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g6 = lB
	g7 = g5
	goto c9
dq:
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gY + 1
dr:
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gZ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cP = 2
	cQ = b + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	if g1 != 0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = aA
	a6 = az
	bH = cP
	bI = cQ
	goto W
dj:
	lR = m.Env.PyObject_GetAttr(m, O, hi)
	a = m.M
	E = lR
	goto dk
dl:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto a5
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	lS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lT = m.G43
	if lS == lT {
		goto dt
	}
	af = E
	ba = 0
	bK = -2147483646
	bL = aU
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lV
	bM = Fn5445(m, af, bL, bK, 0)
	a = m.M
	Fn5428(m, ba)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a6:
	if bM != 0 {
		goto dh
	}
	cT = 0
	goto a0
dt:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn + 1
dv:
	cR = 3
	cS = b + 16
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ho {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hp
	if hp != 0 {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	af = a8
	ba = a9
	bK = cR
	bL = cS
	goto X
de:
	mj = m.Env.PyObject_GetAttr(m, L, hB)
	a = m.M
	y = mj
	goto df
dg:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[73])))
	P = Fn5443(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	if P == 0 {
		g = y
		h = bO
		goto b
	}
	mm = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[78])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if hE == 0 {
		goto dw
	}
	mo = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, P, hD)
	a = m.M
	ag = mo
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	if ag == 0 {
		g = y
		h = bO
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = Fn5595(m, y, ag)
	a = m.M
	if hI < hH {
		g = y
		h = bO
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto a8
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	if hI == hN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mq = m.G17
	if cV != mq {
		goto dz
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hO {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hO + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ah = l1
dB:
	hP = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	cW = 132
	mI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bc = Fn5589(m, b+16, mI+21, hQ<<25>>31+int32(uint32(hQ)>>2)&7)
	a = m.M
	if bc != 0 {
		goto dC
	}
	g = 0
	h = cW
	goto b
dw:
	mp = m.Env.PyObject_GetAttr(m, P, hD)
	a = m.M
	ag = mp
	goto dx
dy:
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5484(m, mC, mD, mE, mF)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	g = bP
	h = 134
	goto b
dz:
	mr = m.G36
	if cV != mr {
		goto dD
	}
	ms = m.G36
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+44))
	mu = m.T0[mt].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bb = mu
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	if bb != 0 {
		ah = bb
		goto dB
	}
	g = 0
	h = 132
	goto b
dD:
	mv = m.G35
	if cV == mv {
		mw = m.G35
		mx = *(*int32)(unsafe.Add(a, uint32(mw)+44))
		my = m.T0[mx].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		bb = my
		goto ba
	}
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[81])))
	mB = m.Env.PyObject_Format(m, l1, mA)
	a = m.M
	bb = mB
	goto ba
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		goto bb
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	mJ = m.G6
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	aE = Fn5445(m, mK, b+12, -2147483647, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn5428(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	if aE == 0 {
		g = aD
		h = cW
		goto b
	}
	bQ = 0
	Fn5446(m, aE, bQ, bQ, bQ)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = bQ
	h = cW
	goto b
i:
	iw = m.G1
	Fn5456(m, iw+34162, 108, iw+939)
	a = m.M
	Fn5593(m, bs, b+92, b+88, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		c9 = c8
		goto dE
	}
	ix = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	c9 = ix
dE:
	m4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m5 = m.G17
	if m4 != m5 {
		goto dF
	}
	if 1073741823 < c9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c9 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	be = A
dH:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	m6 = m.G6
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	bf = Fn5445(m, m7, b+20, -2147483647, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iA {
		goto be
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iB
	if iB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
be:
	if bf == 0 {
		goto k
	}
	da = 0
	Fn5446(m, bf, da, da, da)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	F = *(*int32)(unsafe.Add(a, uint32(iE)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(iE))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if F == bh {
		goto dI
	}
	m8 = m.G5
	if F != m8 {
		goto dJ
	}
dI:
	if F == 0 {
		goto Y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iF {
		goto Y
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iG
	if iG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	iJ = 0
	dd = bh
	aI = iJ
	aJ = iJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	Fn5593(m, bg, b+72, b+68, b+64)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iK {
		goto bf
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iL
	if iL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = dd
	if bZ == 0 {
		goto Z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iN {
		goto Z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iO
	if iO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	if aI == 0 {
		goto aa
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iP {
		goto aa
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iQ
	if iQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	if aJ == 0 {
		goto ab
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iR {
		goto ab
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iS
	if iS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b1 == 0 {
		goto bg
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if m9 == aK {
		goto bg
	}
	na = m.Env.PyException_SetTraceback(m, b1, aK)
	a = m.M
bg:
	b2 = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = b1
	if b2 == 0 {
		goto ac
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iT {
		goto ac
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iU
	if iU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ac:
	if b0 == 0 {
		goto ad
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iV {
		goto ad
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iW
	if iW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iX {
		goto ae
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iY
	if iY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	bj = 110
	goto ce
aC:
	m2 = m.Env.PyErr_GivenExceptionMatches(m, f, ai)
	a = m.M
	if m2 != 0 {
		goto i
	}
	m3 = m.Env.PyErr_GivenExceptionMatches(m, f, l)
	a = m.M
	iv = m3
	goto cd
b9:
	iq = 1
	if f == l {
		i = iq
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c4 == 0 {
		goto dL
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if 1 <= ir {
		goto dM
	}
	bY = 0
	goto F
cc:
	mZ = m.G14
	if ai == mZ {
		i = bd
		goto c
	}
	c3 = f
dN:
	if c3 == 0 {
		goto dO
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if ip != l {
		c3 = ip
		goto dN
	}
	i = bd
	goto c
ca:
	in = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if !(1 <= in) {
		bY = 0
		goto F
	}
	c0 = cY + 16
	c1 = in + -1
dP:
	io = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = base.B2i32(io == ai) | base.B2i32(io == l)
	if c2 != 0 {
		i = c2
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dP
	}
	i = c2
	goto c
dO:
	m0 = m.G14
	bY = base.B2i32(l == m0)
	goto F
dL:
	c7 = f
dQ:
	if c7 == 0 {
		goto dR
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if iu != l {
		c7 = iu
		goto dQ
	}
	i = iq
	goto c
dM:
	c5 = c4 + 16
	c6 = ir + -1
dS:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	it = base.B2i32(is == l)
	if is == l {
		i = it
		goto c
	}
	if c6 != 0 {
		c5 = c5 + 4
		c6 = c6 + -1
		goto dS
	}
	i = it
	goto c
dR:
	m1 = m.G14
	i = base.B2i32(l == m1)
	goto c
dF:
	iy = m.Env.PyObject_Str(m, A)
	a = m.M
	if iy == 0 {
		goto k
	}
	be = iy
	goto dH
dJ:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iH + 1
dT:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bi != 0 {
		goto dU
	}
	dc = 0
bh:
	dd = F
	aI = db
	aJ = dc
	goto dK
dU:
	iI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iI {
		dc = bi
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iI + 1
	dc = bi
	goto bh
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d6, kE, b, kF, c0, c1, d7, c2, kG, kH, al, b1, kI, kJ, kK, b2 int32
	var d8, c, c3, kL, d9, kM, ea, kN, b3, kO, kP, kQ, eb, ec, kR, d int32
	var ed, kS, ee, kT, ef, kU, kV, am, eg, eh, kW, kX, ei, kY, ej, kZ int32
	var k0, b4, k1, c4, ek, k2, k3, g, el, k4, c5, k5, bl, em, en, k6 int32
	var k7, k8, eo, c6, an, k9, ep, la, eq, lb, lc, B, l, er, es, ld int32
	var le, b5, c7, et, eu, ev, ew, bm, aV, ex, ey, c8, N, ez, eA, eB int32
	var eC, Y, lf, eD, eE, ao, lg, eF, eG, lh, li, eH, f, lj, eI, eJ int32
	var ap, eK, eL, eM, b6, lk, eN, aq, ll, b7, c9, eO, eP, eQ, eR, aW int32
	var bn, eS, eT, da, e, eU, eV, eW, eX, eY, eZ, e0, b8, db, bo, lm int32
	var dc, ar, ln, e1, dd, e2, de, e3, lo, b9, C, D, df, e4, lp, dg int32
	var lq, bp, e5, e6, lr, ls, lt, e7, dh, lu, lv, e8, e9, Z, lw, fa int32
	var lx, fb, ly, lz, aX, fc, lA, lB, aY, aZ, fd, fe, di, dj, ff, fg int32
	var aa, as, ca, cb, fh, h, fi, fj, fk, fl, fm, fn, dk, cc, cd, E int32
	var lC, fo, lD, fp, lE, lF, t, a0, lG, lH, lI, lJ, fq, fr, fs, ft int32
	var fu, dl, dm, dn, fv, fw, u, lK, lL, do, fx, fy, dp, lM, dq, bq int32
	var fz, fA, ce, fB, fC, cf, lN, fD, lO, fE, lP, lQ, v, fF, lR, lS int32
	var lT, lU, fG, fH, fI, fJ, fK, fL, fM, fN, lV, dr, lW, br, fO, fP int32
	var lX, lY, lZ, fQ, O, l4, l5, a1, bs, fR, fS, ds, dt, fT, fU, at int32
	var cg, ch, ci, fV, l6, cj, fW, fX, fY, fZ, f0, f1, f2, l7, du, l8 int32
	var bt, f3, f4, l9, ma, mb, f5, dv, ab, mc, f6, md, f7, me, mf, au int32
	var f8, mg, mh, a2, bu, f9, ga, dw, dx, gb, gc, ac, av, ck, cl, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, mi, w, dy, gn, mj, dz, mk int32
	var bv, gp, gq, ml, mm, mn, gr, dA, ad, mo, gs, mp, gt, mq, mr, aw int32
	var dB, dC, ms, gu, mt, gv, mu, mv, a3, cm, mw, mx, a4, a5, gw, gx int32
	var dD, dE, gy, gz, ae, cn, ax, co, gA, n, gB, gC, gD, gE, gF, gG int32
	var gH, gI, dF, cp, cq, gJ, x, my, mz, dG, gK, gL, dH, mA, dI, bw int32
	var gM, gN, gO, gP, gQ, dJ, gR, mB, dK, mC, bx, gS, gT, mD, mE, mF int32
	var gU, i, cr, P, dL, dM, mG, gV, mH, gW, mI, mJ, Q, mK, gX, mL int32
	var gY, mM, mN, af, gZ, mO, g0, mP, g1, mQ, mR, ay, mS, mT, cs, dN int32
	var g2, g3, g4, g5, g6, g7, a6, g8, mU, az, g9, mV, ct, ha, hb, hc int32
	var hd, dO, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, R, by int32
	var hq, hr, hs, ht, hu, hv, hw, mW, dP, mX, bz, hx, hy, mY, mZ, m0 int32
	var hz, y, m1, hA, m2, hB, m3, m4, S, hC, dQ, m5, hD, m6, hE, m7 int32
	var m8, ag, hF, hG, hH, m9, hI, na, hJ, nb, nc, aA, nd, ne, bA, bB int32
	var hK, hL, dR, dS, hM, hN, T, ah, cu, cv, nf, bC, hO, ng, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, dT, hX, hY, hZ, h0, h1, bD, ai, h2, h3 int32
	var nh, dU, ni, bE, h4, h5, nj, nk, nl, h6, dV, aj, nm, h7, nn, h8 int32
	var no, np, z, dW, nq, h9, nr, ia, ns, nt, F, ib, nu, ic, nv, id int32
	var nw, nx, U, ie, cw, ny, nz, aB, ig, ih, nA, ii, nB, ij, nC, nD int32
	var aC, nE, nF, cx, dX, ik, il, im, in, cy, io, ip, bF, nG, ak, iq int32
	var bG, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var a7, iG, iH, iI, iJ, iK, iL, iM, iN, iO, dY, nH, nI, bH, iP, iQ int32
	var cz, cA, dZ, cB, cC, cD, cE, cF, iR, iS, iT, iU, iV, iW, iX, nJ int32
	var iY, nK, iZ, nL, nM, nN, i0, nO, nP, nQ, nR, aD, i1, i2, i3, i4 int32
	var bI, bJ, bK, bL, bM, bN, bO, i5, i6, d0, bP, bQ, cG, i7, i8, i9 int32
	var ja, jb, jc, bR, bS, bT, bU, bV, bW, bX, jd, cH, cI, bY, je, jf int32
	var jg, jh, ji, jj, jk, d1, jl, j, k, V, o, G, p, q, r, s int32
	var H, I, J, aE, K, L, cJ, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, cK, jB, jC, cL, jD, jE, jF, a8, a9, ba int32
	var bb, nS, jG, nT, nU, nV, jH, nW, nX, nY, nZ, A, jI, jJ, jK, jL int32
	var n0, n1, n2, n3, n4, d2, jM, jN, n5, d3, jO, cM, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, cN, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, W, X, bZ, d4, d5, bc, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, cO, ke, kf, cP, kg, kh, cQ, ki, kj, kk, cR, cS int32
	var cT, cU, cV, cW, cX, cY, bd, be, bf, bg, bh, bi, bj, bk, kl, km int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, ky, kz, kA, cZ, kB, kC, kD, b0 int32
	var n6 int64
	_, _ = kK, kQ
	d6 = 0
	kE = m.G0
	b = kE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d6
	kF = m.G1
	n6 = *(*int64)(unsafe.Add(a, uint32(kF)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n6
	if l3 == d6 {
		goto aj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 < 0 {
		goto c
	}
	if c0 == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 21846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3 + 98896
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, b3+98279, b)
	a = m.M
c:
	kD = m.G1
	Fn7465(m, kD+21824, 1106, kD+1473)
	a = m.M
	b0 = 0
g:
	m.G0 = b + 128
	return b0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ed = 0
	if d != 0 {
		goto bv
	}
	d4 = ed
	d5 = 1108
am:
	bc = 0
	aF = bc
	aG = bc
	aH = d4
	aI = d5
	aJ = bc
	aK = bc
	aL = bc
	aM = bc
d:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cO == 0 {
		goto k
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ke {
		goto k
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kf
	if kf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
k:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cP == 0 {
		goto l
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kg {
		goto l
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kh
	if kh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cQ == 0 {
		goto m
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ki {
		goto m
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kj
	if kj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
m:
	kk = m.G1
	Fn7465(m, kk+21824, aI, kk+1473)
	a = m.M
	cR = 0
	cS = aF
	cT = aG
	cU = aH
	cV = aJ
	cW = aK
	cX = aL
	cY = aM
an:
	if d == 0 {
		aN = cR
		aO = cS
		aP = cT
		aQ = cU
		aR = cV
		aS = cW
		aT = cX
		aU = cY
		goto n
	}
	bd = cR
	be = cS
	bf = cT
	bg = cU
	bh = cV
	bi = cW
	bj = cX
	bk = cY
o:
	kl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kl {
		aN = bd
		aO = be
		aP = bf
		aQ = bg
		aR = bh
		aS = bi
		aT = bj
		aU = bk
		goto n
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = km
	if km != 0 {
		aN = bd
		aO = be
		aP = bf
		aQ = bg
		aR = bh
		aS = bi
		aT = bj
		aU = bk
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aN = bd
	aO = be
	aP = bf
	aQ = bg
	aR = bh
	aS = bi
	aT = bj
	aU = bk
n:
	if aP == 0 {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kn {
		goto p
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ko
	if ko != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aR == 0 {
		goto q
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kp {
		goto q
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kq
	if kq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if aO == 0 {
		goto r
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kr {
		goto r
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ks
	if ks != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	if aT == 0 {
		goto s
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kt {
		goto s
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ku
	if ku != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aS == 0 {
		goto t
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kv {
		goto t
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kw
	if kw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kx {
		goto u
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ky
	if ky != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kz {
		goto v
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kA
	if kA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ == 0 {
		b0 = aN
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kB {
		b0 = aN
		goto g
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kC
	if kC != 0 {
		b0 = aN
		goto g
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	b0 = aN
	goto g
bw:
	kR = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	d = kR
	goto al
bx:
	if al == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto c
w:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	kL = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[83])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if ea == c3 {
		goto bw
	}
	kN = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	d = kN
	goto al
aj:
	if l2 != 1 {
		goto bu
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	c = b2
	goto w
ak:
	c2 = 0
	kG = m.G1
	kH = Fn7598(m, l3, l1+l2<<2, b+64, c2, b+60, l2, c0, kG+21846, c2)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if kH < c2 {
		goto bx
	}
	if l2 != 0 {
		c = al
		goto w
	}
	if al != 0 {
		c = al
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 21846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 98896
	kI = m.G10
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, b1+98279, b+32)
	a = m.M
	goto c
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < d7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = d7 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	goto ak
bv:
	kS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[84])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if ef == 0 {
		goto bA
	}
	kU = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	am = kU
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am != 0 {
		goto bC
	}
	d4 = ed
	d5 = 1109
	goto am
bA:
	kV = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	am = kV
	goto bB
bC:
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto ao
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eh
	if eh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kW = m.G5
	if am == kW {
		goto bD
	}
	kX = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[84])))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ej == 0 {
		goto bE
	}
	kZ = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, c, ei)
	a = m.M
	b4 = kZ
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if b4 != 0 {
		goto bG
	}
	d4 = 0
	d5 = 1110
	goto am
x:
	el = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[85])))
	c5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[86])))
	k5 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, k4, c5, k5)
	a = m.M
	if bl == 0 {
		goto bH
	}
	em = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < em {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = em + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	an = bl
bJ:
	k9 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[87])))
	la = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if eq == 0 {
		goto bK
	}
	lb = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, an, ep)
	a = m.M
	B = lb
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	l = 1113
	if B != 0 {
		goto bM
	}
	W = 0
	X = l
b:
	bZ = 0
	aF = bZ
	aG = g
	aH = W
	aI = X
	aJ = bZ
	aK = bZ
	aL = bZ
	aM = bZ
	goto d
bD:
	k1 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[88])))
	ek = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ek {
		g = c4
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ek + 1
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[88])))
	g = k3
	goto x
bE:
	k0 = m.Env.PyObject_GetAttr(m, c, ei)
	a = m.M
	b4 = k0
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = b4
	goto x
bH:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ap
	}
	k6 = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, en, k7)
	a = m.M
	if k8 != 0 {
		goto bN
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	W = eo
	X = 1113
	goto b
ap:
	c6 = Fn7466(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	if c6 != 0 {
		an = c6
		goto bJ
	}
	W = 0
	X = 1113
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bK:
	lc = m.Env.PyObject_GetAttr(m, an, ep)
	a = m.M
	B = lc
	goto bL
bM:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(B)+4))
	le = m.G43
	if ld == le {
		goto bO
	}
	bm = B
	aV = 0
	ex = b + 68
	ey = -2147483648
bP:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	N = Fn7449(m, bm, ex, ey, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	if aV == c8 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	eB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ar:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	if N == Y {
		W = Y
		X = l
		goto b
	}
	lf = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[89])))
	ao = m.Env.X_PyType_Lookup(m, eD, eE)
	a = m.M
	if ao == 0 {
		goto bQ
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lg)+136))
	if eF != 0 {
		goto bR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eG {
		f = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG + 1
	f = ao
as:
	lj = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[90])))
	ap = m.Env.X_PyType_Lookup(m, eI, eJ)
	a = m.M
	if ap == 0 {
		goto bS
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+136))
	if eL != 0 {
		goto bT
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eM {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eM + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eN = eK
	aq = ap
bV:
	ll = m.G43
	if eN == ll {
		goto bW
	}
	aW = 0
	bn = aq
	eS = b + 68
	eT = -2147483648
bX:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	e = Fn7449(m, bn, eS, eT, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	if aW == da {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eW {
		goto at
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eX
	if eX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	if e == eY {
		goto A
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eZ {
		goto au
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e0
	if e0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	b8 = b + 68
	db = b + 64 | 4
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	dc = lm
bY:
	ar = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ar == 0 {
		goto bZ
	}
	ln = m.G5
	if ar != ln {
		goto b0
	}
bZ:
	e1 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if e1 != 0 {
		dc = e1
		goto bY
	}
	dd = 0
	b9 = dd
	C = dd
	D = dd
b1:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	e4 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[85])))
	dg = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[91])))
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dg, lq)
	a = m.M
	if bp == df {
		goto b2
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = e5 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Z = bp
b4:
	lw = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[92])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if fb == 0 {
		goto b5
	}
	ly = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	aX = ly
b6:
	fc = 1114
	if aX != 0 {
		goto b7
	}
	cc = 0
	cd = fc
B:
	E = 0
	o = E
	G = cc
	p = E
	q = E
	r = E
	s = E
	H = E
	I = E
	J = E
	aE = cd
	K = E
	L = E
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cJ == 0 {
		goto C
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jm {
		goto C
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jn
	if jn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
C:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jo
	if H == jo {
		goto D
	}
	jp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jp {
		goto D
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jq
	if jq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	if L == 0 {
		goto E
	}
	jr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jr {
		goto E
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = js
	if js != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	jt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jt {
		goto F
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ju
	if ju != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		goto G
	}
	jv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jv {
		goto G
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jw
	if jw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cK == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
J:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cL == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
K:
	jF = m.G1
	Fn7465(m, jF+21824, aE, jF+1473)
	a = m.M
	Fn7610(m, bo, b+124, b+120, b+116)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bb == 0 {
		goto L
	}
	nS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(nS)+64))
	if jG != 0 {
		goto b8
	}
	nT = m.Env.PyObject_Call(m, f, bb, int32(0))
	a = m.M
	A = nT
av:
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jI {
		goto aw
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jJ
	if jJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	jK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jK {
		goto ax
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jL
	if jL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ax:
	if A == 0 {
		goto L
	}
	n0 = m.G31
	if A == n0 {
		goto ay
	}
	n1 = m.G30
	if A == n1 {
		goto ay
	}
	n2 = m.G5
	if A != n2 {
		goto b9
	}
ay:
	n3 = m.G31
	d2 = base.B2i32(A == n3)
ca:
	jM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jM {
		goto az
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jN
	if jN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	if d2 < 0 {
		goto L
	}
	if d2 != 0 {
		goto cb
	}
	n5 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7494(m, n5, a8, a9, ba)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
L:
	jO = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = b9
	if cM == 0 {
		goto M
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jP {
		goto M
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jQ
	if jQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
M:
	if C == 0 {
		goto N
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		goto N
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if D == 0 {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jU
	if jU != 0 {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aF = o
	aG = g
	aH = p
	aI = l
	aJ = e
	aK = q
	aL = r
	aM = s
	goto d
bO:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	et = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < et {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = et + 1
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eu + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto aA
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	bm = b5
	aV = c7
	ex = b + 64
	ey = 1
	goto bP
bR:
	eH = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, ao, N, eD)
	a = m.M
	if eH == 0 {
		W = Y
		X = l
		goto b
	}
	f = eH
	goto as
bQ:
	lh = m.G4
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetObject(m, li, eE)
	a = m.M
	W = Y
	X = l
	goto b
ce:
	lC = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[93])))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fp == 0 {
		goto cf
	}
	lE = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, c, fo)
	a = m.M
	t = lE
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	a0 = 1115
	if t == 0 {
		j = dk
		k = a0
		goto a
	}
	lG = m.G31
	if t == lG {
		goto aB
	}
	lH = m.G30
	if t == lH {
		goto aB
	}
	lI = m.G5
	if t != lI {
		goto ch
	}
aB:
	lJ = m.G31
	fs = base.B2i32(t == lJ)
ci:
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if fs == dl {
		cf = dl
		goto O
	}
	dm = 0
	dn = m.Env.PyObject_Size(m, h)
	a = m.M
	if dn == -1 {
		j = dm
		k = a0
		goto a
	}
	fv = 10001
	if fv < dn {
		goto cj
	}
	fw = fv
ck:
	u = m.Env.PyLong_FromSsize_t(m, fw+-2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		j = dm
		k = a0
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lL = m.G17
	if lK != lL {
		goto cl
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		fy = do
		goto cm
	}
	fx = do + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fx
	fy = fx
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	dq = fy
	bq = u
cn:
	if 1073741823 < dq {
		goto aD
	}
	fz = dq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	ce = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if ce == -1 {
		j = fA
		k = a0
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fB {
		cf = ce
		goto O
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC
	if fC != 0 {
		cf = ce
		goto O
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	cf = ce
O:
	lN = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[94])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if fE == 0 {
		goto co
	}
	lP = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	v = lP
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	fF = 1116
	if v == 0 {
		jl = fF
		goto aE
	}
	lR = m.G31
	if v == lR {
		goto aF
	}
	lS = m.G30
	if v == lS {
		goto aF
	}
	lT = m.G5
	if v != lT {
		goto cq
	}
aF:
	lU = m.G31
	fI = base.B2i32(v == lU)
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fL
	if fI == fL {
		goto cs
	}
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	fN = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[85])))
	dr = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[95])))
	lW = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lV, dr, lW)
	a = m.M
	if br == fM {
		goto ct
	}
	fO = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fO {
		O = br
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fO + 1
	O = br
aH:
	l4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l5 = m.G43
	if l4 == l5 {
		goto cu
	}
	at = O
	cg = 0
	ch = -2147483647
	ci = b8
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	fV = 0
	l6 = Fn7449(m, at, ci, ch, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	cj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cj == fV {
		goto Q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fW {
		goto Q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fX
	if fX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Q:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fZ {
		goto aI
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f0
	if f0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aI:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f1 != 0 {
		w = f1
		goto aJ
	}
	j = fY
	k = 1117
a:
	V = 0
	o = h
	G = j
	p = V
	q = V
	r = V
	s = V
	H = V
	I = V
	J = V
	aE = k
	K = V
	L = V
	goto e
A:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		W = Y
		X = l
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		W = Y
		X = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	W = Y
	X = l
	goto b
bS:
	lu = m.G4
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetObject(m, lv, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto A
bT:
	b6 = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, ap, N, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	if b6 == 0 {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eN = lk
	aq = b6
	goto bV
bW:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eO {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eO + 1
cv:
	eP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eP {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eP + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eQ {
		goto aK
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eR
	if eR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aK:
	aW = c9
	bn = b7
	eS = b + 64
	eT = 1
	goto bX
b0:
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2 + 1
cx:
	de = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < e3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = e3 + 1
cy:
	lo = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	b9 = ar
	C = de
	D = lo
	goto b1
b2:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aL
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, e6, ls)
	a = m.M
	if lt != 0 {
		goto cz
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e7
	cc = e7
	cd = 1114
	goto B
aL:
	dh = Fn7466(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	if dh != 0 {
		Z = dh
		goto b4
	}
	cc = 0
	cd = 1114
	goto B
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
b5:
	lz = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	aX = lz
	goto b6
b7:
	lA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lB = m.G43
	if lA == lB {
		goto cA
	}
	aa = 0
	as = Z
	ca = b8
	cb = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	fh = 0
	h = Fn7449(m, as, ca, cb, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	if aa == fh {
		goto S
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fi {
		goto S
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fj
	if fj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto aN
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aN:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	if h != 0 {
		goto ce
	}
	cc = dk
	cd = fc
	goto B
cA:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	di = 3
	dj = b + 64
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		aa = aY
		as = aZ
		ca = dj
		cb = di
		goto R
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg
	if fg != 0 {
		aa = aY
		as = aZ
		ca = dj
		cb = di
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aa = aY
	as = aZ
	ca = dj
	cb = di
	goto R
cf:
	lF = m.Env.PyObject_GetAttr(m, c, fo)
	a = m.M
	t = lF
	goto cg
ch:
	fq = 0
	fr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fr < fq {
		j = fq
		k = a0
		goto a
	}
	fs = fr
	goto ci
cj:
	fw = dn
	goto ck
cl:
	dp = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if dp == 0 {
		j = dm
		k = a0
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(u)))
	dq = lM
	bq = dp
	goto cn
co:
	lQ = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	v = lQ
	goto cp
aE:
	j = 0
	k = jl
	goto a
cq:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fH < fG {
		j = fG
		k = fF
		goto a
	}
	fI = fH
	goto cr
aO:
	j = 0
	k = 1117
	goto a
aJ:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dy
	gn = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[85])))
	dz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[96])))
	mk = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mj, dz, mk)
	a = m.M
	if bv == dy {
		goto cD
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gp {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gp + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	ad = bv
cF:
	mo = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[97])))
	mp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gt == 0 {
		goto cG
	}
	mq = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, d, gs)
	a = m.M
	aw = mq
cH:
	dB = 1120
	dC = 0
	if aw == dC {
		cH = dC
		cI = dB
		goto h
	}
	ms = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[98])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gv == 0 {
		goto cI
	}
	mu = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, gu)
	a = m.M
	a3 = mu
cJ:
	if a3 != 0 {
		goto cK
	}
	cm = 0
	je = dC
	jf = cm
	jg = aw
	jh = cm
	ji = dB
	jj = cm
	jk = cm
cL:
	d1 = 0
	o = h
	G = je
	p = d1
	q = d1
	r = w
	s = d1
	H = jf
	I = jg
	J = jh
	aE = ji
	K = jj
	L = jk
	goto e
cs:
	f2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[85])))
	du = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[99])))
	l8 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, l7, du, l8)
	a = m.M
	if bt == 0 {
		goto cM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f3 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	ab = bt
cO:
	mc = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[100])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if f7 == 0 {
		goto cP
	}
	me = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, c, f6)
	a = m.M
	au = me
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	f8 = 1119
	if au == 0 {
		jl = f8
		goto aE
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mh = m.G43
	if mg == mh {
		goto cR
	}
	ac = 0
	av = ab
	ck = -2147483647
	cl = b8
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	gd = 0
	ge = Fn7449(m, av, cl, ck, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	if ac == gd {
		goto U
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gf {
		goto U
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gg
	if gg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	gh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gh {
		goto aP
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gi
	if gi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aP:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gk {
		goto aQ
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gl
	if gl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aQ:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gm
	if ge == gm {
		j = gj
		k = f8
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w = mi
	goto aJ
ct:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto cS
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fP, lY)
	a = m.M
	if lZ == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	fQ = Fn7466(m, dr)
	a = m.M
	if fQ == 0 {
		goto aO
	}
	O = fQ
	goto aH
cu:
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fR + 1
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fS + 1
cU:
	ds = 2
	dt = b + 64
	fT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fT {
		at = bs
		cg = a1
		ch = ds
		ci = dt
		goto P
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fU
	if fU != 0 {
		at = bs
		cg = a1
		ch = ds
		ci = dt
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	at = bs
	cg = a1
	ch = ds
	ci = dt
	goto P
cM:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto aR
	}
	l9 = m.G11
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, f4, ma)
	a = m.M
	if mb != 0 {
		goto cV
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f5
	j = f5
	k = 1119
	goto a
aR:
	dv = Fn7466(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dv
	if dv != 0 {
		ab = dv
		goto cO
	}
	j = 0
	k = 1119
	goto a
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cP:
	mf = m.Env.PyObject_GetAttr(m, c, f6)
	a = m.M
	au = mf
	goto cQ
cR:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = f9 + 1
cW:
	ga = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ga {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ga + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	dw = 2
	dx = b + 64
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		ac = bu
		av = a2
		ck = dw
		cl = dx
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		ac = bu
		av = a2
		ck = dw
		cl = dx
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = bu
	av = a2
	ck = dw
	cl = dx
	goto T
h:
	bY = 0
	je = cH
	jf = bY
	jg = bY
	jh = bY
	ji = cI
	jj = bY
	jk = bY
	goto cL
cD:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto aS
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gq, mm)
	a = m.M
	if mn != 0 {
		goto cY
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gr
	cH = gr
	cI = 1120
	goto h
aS:
	dA = Fn7466(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dA
	if dA != 0 {
		ad = dA
		goto cF
	}
	cH = 0
	cI = 1120
	goto h
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cG:
	mr = m.Env.PyObject_GetAttr(m, d, gs)
	a = m.M
	aw = mr
	goto cH
cI:
	mv = m.Env.PyObject_GetAttr(m, c, gu)
	a = m.M
	a3 = mv
	goto cJ
cK:
	mw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mx = m.G43
	if mw == mx {
		goto cZ
	}
	ae = 0
	cn = -2147483646
	ax = ad
	co = b8
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	gA = 0
	n = Fn7449(m, ax, co, cn, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if ae == gA {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gF {
		goto aU
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gG
	if gG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aU:
	gH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gH {
		goto aV
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI
	if gI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if n == dF {
		cH = dF
		cI = dB
		goto h
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = 1121
	gJ = m.Env.PyObject_Size(m, n)
	a = m.M
	if gJ == -1 {
		bP = cp
		bQ = cq
		goto f
	}
	x = m.Env.PyLong_FromSsize_t(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x == 0 {
		bP = cp
		bQ = cq
		goto f
	}
	my = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mz = m.G17
	if my != mz {
		goto c0
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		gL = dG
		goto c1
	}
	gK = dG + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gK
	gL = gK
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	dI = gL
	bw = x
c2:
	if 1073741823 < dI {
		goto aW
	}
	gM = dI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if gO == -1 {
		bP = gN
		bQ = cq
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gP {
		goto aX
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gQ
	if gQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	gR = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[85])))
	dK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[101])))
	mC = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dK, mC)
	a = m.M
	if bx == dJ {
		goto c3
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gS {
		i = bx
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gS + 1
	i = bx
aY:
	cr = 0
	P = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if P != 0 {
		goto c4
	}
	dL = 0
	i7 = cr
	i8 = i
	i9 = dL
	ja = 1124
	jb = dL
	jc = dL
c5:
	bR = i7
	bS = i8
	bT = 0
	bU = i9
	bV = ja
	bW = jb
	bX = jc
i:
	jd = 0
	o = h
	G = bR
	p = jd
	q = n
	r = w
	s = jd
	H = bS
	I = bT
	J = bU
	aE = bV
	K = bW
	L = bX
	goto e
cZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gw {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gw + 1
c6:
	gx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gx {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	dD = 3
	dE = b + 64
	gy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gy {
		ae = a4
		cn = dD
		ax = a5
		co = dE
		goto V
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz
	if gz != 0 {
		ae = a4
		cn = dD
		ax = a5
		co = dE
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = a4
	cn = dD
	ax = a5
	co = dE
	goto V
f:
	cG = 0
	i7 = bP
	i8 = cG
	i9 = cG
	ja = bQ
	jb = cG
	jc = cG
	goto c5
c0:
	dH = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	if dH == 0 {
		bP = cp
		bQ = cq
		goto f
	}
	mA = *(*int32)(unsafe.Add(a, uint32(x)))
	dI = mA
	bw = dH
	goto c2
aZ:
	bP = 0
	bQ = 1122
	goto f
c3:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto c8
	}
	mD = m.G11
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, gT, mE)
	a = m.M
	if mF == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gU = Fn7466(m, dK)
	a = m.M
	if gU == 0 {
		goto aZ
	}
	i = gU
	goto aY
c4:
	dM = m.Env.PyLong_FromSsize_t(m, gO+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if dM != 0 {
		goto c9
	}
	i6 = 1125
da:
	d0 = 0
	bR = cr
	bS = i
	bT = P
	bU = d0
	bV = i6
	bW = d0
	bX = d0
	goto i
c9:
	mG = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[102])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if gW == 0 {
		goto db
	}
	mI = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, gV)
	a = m.M
	Q = mI
dc:
	if Q != 0 {
		goto dd
	}
	i6 = 1126
	goto da
db:
	mJ = m.Env.PyObject_GetAttr(m, c, gV)
	a = m.M
	Q = mJ
	goto dc
dd:
	mK = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[103])))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if gY == 0 {
		goto de
	}
	mM = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, c, gX)
	a = m.M
	af = mM
df:
	if af != 0 {
		goto dg
	}
	gZ = 0
	bR = cr
	bS = i
	bT = P
	bU = gZ
	bV = 1127
	bW = gZ
	bX = Q
	goto i
de:
	mN = m.Env.PyObject_GetAttr(m, c, gX)
	a = m.M
	af = mN
	goto df
dg:
	mO = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[94])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if g1 == 0 {
		goto dh
	}
	mQ = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	ay = mQ
di:
	if ay != 0 {
		goto dj
	}
	bR = cr
	bS = i
	bT = P
	bU = af
	bV = 1128
	bW = 0
	bX = Q
	goto i
dh:
	mR = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	ay = mR
	goto di
dj:
	mS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mT = m.G43
	if mS == mT {
		goto dk
	}
	g6 = 0
	g7 = -2147483648
	a6 = i
	g8 = db
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	mU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[104])))
	if az == 0 {
		hq = a6
		hr = P
		hs = af
		ht = ay
		hu = Q
		goto dm
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g9 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = g9 + 1
dn:
	mV = m.Env.PyObject_Vectorcall(m, a6, g8, g7, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mV
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ct == 0 {
		goto X
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ha {
		goto X
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hb
	if hb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a0:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	he = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < he {
		goto a1
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hf
	if hf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto a2
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	hi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hi {
		goto a3
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hj
	if hj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	hk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hk {
		goto a4
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hl
	if hl != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	hm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hm {
		goto a5
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hn
	if hn != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	ho = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ho {
		goto a6
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hp
	if hp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a6:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R != 0 {
		goto do
	}
	by = 0
	hq = by
	hr = by
	hs = by
	ht = by
	hu = by
dm:
	bR = 0
	bS = hq
	bT = hr
	bU = hs
	bV = 1122
	bW = ht
	bX = hu
	goto i
dk:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < g2 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = g2 + 1
dp:
	g3 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < g3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = g3 + 1
dq:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g4 {
		goto a7
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g5
	if g5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	g6 = cs
	g7 = 1
	a6 = dN
	g8 = b + 64
	goto dl
do:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hv
	hw = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[85])))
	dP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[105])))
	mX = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dP, mX)
	a = m.M
	if bz == hv {
		goto dr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hx {
		y = bz
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx + 1
	y = bz
a8:
	m1 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[106])))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hB == 0 {
		goto ds
	}
	m3 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	S = m3
dt:
	hC = 0
	dQ = 1130
	if S != 0 {
		goto du
	}
	hF = dQ
	hG = 0
dv:
	hH = 0
	bJ = y
	bK = hH
	bL = hH
	bM = hF
	bN = hG
	bO = hC
j:
	i5 = 0
	o = h
	G = bJ
	p = i5
	q = n
	r = w
	s = R
	H = bK
	I = i5
	J = bL
	aE = bM
	K = bN
	L = bO
	goto e
a9:
	bI = 0
	bJ = bI
	bK = bI
	bL = bI
	bM = 1130
	bN = bI
	bO = bI
	goto j
dr:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto dw
	}
	mY = m.G11
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, hy, mZ)
	a = m.M
	if m0 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hz = Fn7466(m, dP)
	a = m.M
	if hz == 0 {
		goto a9
	}
	y = hz
	goto a8
ds:
	m4 = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	S = m4
	goto dt
dx:
	m9 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[107])))
	na = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hJ == 0 {
		goto dy
	}
	nb = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, d, hI)
	a = m.M
	aA = nb
dz:
	if aA != 0 {
		goto dA
	}
	bJ = y
	bK = 0
	bL = ag
	bM = 1132
	bN = S
	bO = hC
	goto j
du:
	m5 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[108])))
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hE == 0 {
		goto dB
	}
	m7 = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, d, hD)
	a = m.M
	ag = m7
dC:
	if ag != 0 {
		goto dx
	}
	hF = 1131
	hG = S
	goto dv
dB:
	m8 = m.Env.PyObject_GetAttr(m, d, hD)
	a = m.M
	ag = m8
	goto dC
dy:
	nc = m.Env.PyObject_GetAttr(m, d, hI)
	a = m.M
	aA = nc
	goto dz
dA:
	nd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ne = m.G43
	if nd == ne {
		goto dD
	}
	T = 0
	ah = y
	cu = db
	cv = -2147483648
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	nf = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	if bC != 0 {
		goto dE
	}
	bJ = ah
	bK = T
	bL = ag
	bM = dQ
	bN = S
	bO = aA
	goto j
dD:
	bA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hK {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hK + 1
dF:
	hL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hL {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hL + 1
dG:
	dR = 1
	dS = b + 64
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		T = bB
		ah = bA
		cu = dS
		cv = dR
		goto Y
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hN
	if hN != 0 {
		T = bB
		ah = bA
		cu = dS
		cv = dR
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	T = bB
	ah = bA
	cu = dS
	cv = dR
	goto Y
dE:
	hO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO + 1
dH:
	ng = m.Env.PyObject_Vectorcall(m, ah, cu, cv, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ng
	if T == 0 {
		goto Z
	}
	hP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hP {
		goto Z
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hQ
	if hQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hR {
		goto ba
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hS
	if hS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ba:
	hT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hT {
		goto bb
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hU
	if hU != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	hV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hV {
		goto bc
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hW
	if hW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bc:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < hX {
		goto bd
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = hY
	if hY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bd:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h0 {
		goto be
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h1
	if h1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
be:
	bD = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == bD {
		bJ = hZ
		bK = bD
		bL = bD
		bM = dQ
		bN = bD
		bO = bD
		goto j
	}
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h2
	h3 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[85])))
	dU = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[110])))
	ni = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nh, dU, ni)
	a = m.M
	if bE == h2 {
		goto dI
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h4 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h4 + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	aj = bE
dK:
	nm = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[100])))
	nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if h8 == 0 {
		goto dL
	}
	no = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, c, h7)
	a = m.M
	z = no
dM:
	dW = 0
	if z != 0 {
		goto dN
	}
	cz = dW
	cA = 1135
aa:
	dZ = 0
	cB = cz
	cC = dZ
	cD = cA
	cE = dZ
	cF = dZ
ab:
	iR = cB
	iS = 0
	iT = cC
	iU = cD
	iV = cE
	iW = cF
dO:
	o = h
	G = iR
	p = ai
	q = n
	r = w
	s = R
	H = iS
	I = 0
	J = iT
	aE = iU
	K = iV
	L = iW
	goto e
dP:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iX
	Fn7607(m, bo, C, b9, D)
	a = m.M
	nJ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[111])))
	nK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(nK)+64))
	if iZ != 0 {
		goto dQ
	}
	nL = m.Env.PyObject_Call(m, f, iY, int32(0))
	a = m.M
	aD = nL
ac:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i1 {
		goto bf
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	if i2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	if aD == 0 {
		aF = h
		aG = g
		aH = ai
		aI = l
		aJ = e
		aK = n
		aL = w
		aM = R
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i3 {
		bd = bH
		be = h
		bf = g
		bg = ai
		bh = e
		bi = n
		bj = w
		bk = R
		goto o
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i4
	if i4 != 0 {
		bd = bH
		be = h
		bf = g
		bg = ai
		bh = e
		bi = n
		bj = w
		bk = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = bH
	be = h
	bf = g
	bg = ai
	bh = e
	bi = n
	bj = w
	bk = R
	goto o
dI:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bg
	}
	nj = m.G11
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, h5, nk)
	a = m.M
	if nl != 0 {
		goto dR
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	cz = h6
	cA = 1134
	goto aa
bg:
	dV = Fn7466(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	if dV != 0 {
		aj = dV
		goto dK
	}
	cz = 0
	cA = 1134
	goto aa
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dL:
	np = m.Env.PyObject_GetAttr(m, c, h7)
	a = m.M
	z = np
	goto dM
dN:
	nq = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[102])))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ia == 0 {
		goto dS
	}
	ns = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, c, h9)
	a = m.M
	F = ns
dT:
	if F != 0 {
		goto dU
	}
	ib = 0
	cB = dW
	cC = ib
	cD = 1136
	cE = ib
	cF = z
	goto ab
dS:
	nt = m.Env.PyObject_GetAttr(m, c, h9)
	a = m.M
	F = nt
	goto dT
dU:
	nu = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[98])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if id == 0 {
		goto dV
	}
	nw = m.T0[id].(func(*base.Module, int32, int32) int32)(m, c, ic)
	a = m.M
	U = nw
dW:
	if U != 0 {
		goto dX
	}
	cB = dW
	cC = F
	cD = 1138
	cE = 0
	cF = z
	goto ab
dV:
	nx = m.Env.PyObject_GetAttr(m, c, ic)
	a = m.M
	U = nx
	goto dW
dX:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
dY:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aB = m.Env.PyObject_VectorcallMethod(m, nz, b+64, int32(-2147483647), cw)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	if aB == 0 {
		cB = cw
		cC = F
		cD = 1139
		cE = U
		cF = z
		goto ab
	}
	nA = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[97])))
	nB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if ij == 0 {
		goto dZ
	}
	nC = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, d, ii)
	a = m.M
	aC = nC
d0:
	if aC != 0 {
		goto d1
	}
	iR = cw
	iS = aB
	iT = F
	iU = 1140
	iV = U
	iW = z
	goto dO
dZ:
	nD = m.Env.PyObject_GetAttr(m, d, ii)
	a = m.M
	aC = nD
	goto d0
d1:
	nE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nF = m.G43
	if nE == nF {
		goto d2
	}
	cy = 0
	io = -2147483647
	ip = db
	bF = aj
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	nG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	if ak == 0 {
		iG = cy
		iH = aB
		iI = aC
		iJ = F
		iK = U
		iL = z
		goto d4
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq + 1
d5:
	bG = m.Env.PyObject_Vectorcall(m, bF, ip, io, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	Fn7424(m, cy)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ir {
		goto bi
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = is
	if is != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bi:
	it = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	iv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iv {
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iw
	if iw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	ix = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ix {
		goto bl
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iy
	if iy != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	iz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iz {
		goto bm
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iA
	if iA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bm:
	iB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iB {
		goto bn
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iC
	if iC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bo:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	if bG != 0 {
		goto d6
	}
	iG = iD
	iH = a7
	iI = a7
	iJ = a7
	iK = a7
	iL = a7
d4:
	o = h
	G = iG
	p = ai
	q = n
	r = w
	s = R
	H = iH
	I = iI
	J = iJ
	aE = 1134
	K = iK
	L = iL
	goto e
d2:
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ik {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ik + 1
d7:
	il = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < il {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = il + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	im = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	cy = dX
	io = 2
	ip = b + 64
	bF = cx
	goto d3
d6:
	iM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iM {
		goto bq
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iN
	if iN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bq:
	iO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iO {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iO + 1
d9:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nI, b+64, int32(-2147483647), dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto br
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bH != 0 {
		goto dP
	}
	cz = dY
	cA = 1143
	goto aa
dQ:
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+15237)
	a = m.M
	if nN != 0 {
		aD = iX
		goto ac
	}
	i0 = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, f, iY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i0 != 0 {
		aD = i0
		goto ac
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto ea
	}
	nP = m.G1
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+46857)
	a = m.M
ea:
	aD = 0
	goto ac
cb:
	if a8 == 0 {
		goto ad
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jV {
		goto ad
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jW
	if jW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ad:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jX
	if a9 == jX {
		goto ae
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jY {
		goto ae
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jZ
	if jZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ae:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j0
	if ba == j0 {
		goto af
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j1 {
		goto af
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j2
	if j2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	j3 = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = b9
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j4
	if cN == j4 {
		goto ag
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j5 {
		goto ag
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j6
	if j6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ag:
	if C == 0 {
		goto ah
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < j7 {
		goto ah
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = j8
	if j8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if D == 0 {
		goto ai
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	kb = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < kc {
		cR = kb
		cS = o
		cT = g
		cU = p
		cV = e
		cW = q
		cX = r
		cY = s
		goto an
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = kc + 1
	cR = kd
	cS = o
	cT = g
	cU = p
	cV = e
	cW = q
	cX = r
	cY = s
	goto an
b8:
	nU = m.G1
	nV = m.Env.Py_EnterRecursiveCall(m, nU+15237)
	a = m.M
	if nV != 0 {
		goto bs
	}
	jH = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, f, bb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jH != 0 {
		A = jH
		goto av
	}
	nW = m.Env.PyErr_Occurred(m)
	a = m.M
	if nW != 0 {
		goto bs
	}
	nX = m.G1
	nY = m.G12
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+46857)
	a = m.M
bs:
	A = 0
	goto av
b9:
	n4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	d2 = n4
	goto ca
}
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dD, jQ, b, jR, cr, cs, dE, ct, jS, jT, af, bH, jU, jV, jW, bI int32
	var dF, q, dG, dH, jX, cu, jY, aO, dI, bJ, jZ, j0, j1, dJ, dK, dL int32
	var j2, j3, j4, dM, L, j5, j6, cv, cw, dN, dO, dP, dQ, dR, aP, as int32
	var dS, dT, c, dU, dV, dW, dX, dY, j7, cx, j8, aQ, dZ, d0, j9, ka int32
	var kb, d1, N, kc, kd, cy, cz, d2, d3, d4, d5, d6, aR, at, d7, j int32
	var d8, d9, ea, eb, ec, ke, kf, ed, ee, bK, ef, kg, eg, cA, eh, ei int32
	var aS, kh, ki, kj, kk, cB, ej, ek, el, kl, km, kn, bL, em, cC, en int32
	var eo, cD, ep, aT, aU, eq, er, r, es, et, eu, ko, cE, ag, aV, ev int32
	var kp, kq, ew, ex, ey, ez, eA, f, d, eB, eC, kr, ks, kt, ku, eD int32
	var eE, eF, aW, l, kv, eG, kw, kx, ky, kz, aX, cF, eH, eI, kA, eJ int32
	var kB, kC, kD, kE, kF, eK, kG, eL, kH, aY, eM, kI, eN, bM, eO, eP int32
	var kJ, kK, S, kL, eQ, kM, eR, kN, kO, A, cG, eS, eT, kP, au, eU int32
	var kQ, kR, eV, T, eW, eX, eY, kS, kT, eZ, kU, kV, kW, kX, kY, kZ int32
	var cH, cI, e0, e1, e2, e3, cJ, e4, aZ, e5, a0, e6, e7, e8, e9, bN int32
	var fa, fb, fc, k0, k1, fd, bO, fe, k2, k3, k4, k5, ff, bP, fg, fh int32
	var fi, k6, cK, k7, a1, fj, fk, k8, k9, la, fl, s, lb, fm, lc, fn int32
	var cL, ld, le, cM, fo, lf, lg, lh, li, fp, fq, C, fr, fs, lj, lk int32
	var ft, bQ, fu, ll, fv, lm, ln, lo, cN, bR, fw, fx, fy, fz, fA, fB int32
	var fC, lp, lq, lr, ls, lt, lu, lv, g, fD, fE, lw, lx, ly, lz, fF int32
	var fG, cO, n, lA, fH, cP, lB, lC, lD, lE, a2, cQ, fI, fJ, lF, fK int32
	var lG, lH, lI, lJ, lK, fL, lL, fM, lM, a3, fN, lN, fO, a4, fP, fQ int32
	var fR, lO, cR, lP, a5, fS, fT, lQ, lR, lS, fU, t, lT, fV, lU, fW int32
	var cS, lV, lW, cT, fX, lX, lY, lZ, l4, fY, fZ, D, f0, f1, l5, l6 int32
	var f2, bS, f3, l7, f4, l8, l9, ma, cU, bT, f5, f6, f7, f8, f9, ga int32
	var gb, mb, mc, md, me, mf, mg, mh, cV, bU, gc, gd, mi, cW, mj, a6 int32
	var ge, gf, mk, ml, mm, gg, O, mn, mo, cX, cY, gh, gi, gj, gk, a7 int32
	var gl, av, gm, k, gn, gp, gq, gr, gs, mp, mq, gt, gu, bV, gv, mr int32
	var gw, cZ, gx, gy, a8, ms, mt, mu, mv, c0, gz, gA, gB, mw, mx, my int32
	var bW, gC, c1, gD, c2, gE, gF, a9, ba, gG, gH, u, gI, gJ, mz, c3 int32
	var ah, bb, gK, mA, mB, gL, gM, gN, gO, gP, h, e, gQ, gR, gS, gT int32
	var mC, mD, gU, bX, gV, mE, mF, mG, mH, gW, bY, gX, gY, mI, mJ, mK int32
	var mL, gZ, g0, mM, g1, mN, g2, mO, mP, P, mQ, mR, U, mS, g3, mT int32
	var g4, mU, mV, Q, g5, g6, mW, mX, c4, c5, g7, g8, g9, ha, bc, hb int32
	var c6, hc, mY, mZ, aw, hd, he, m0, hf, hg, hh, hi, hj, c7, o, m1 int32
	var hk, m2, m3, m4, m5, bd, c8, hl, hm, m6, hn, m7, m8, m9, na, nb int32
	var ho, nc, hp, nd, be, hq, hr, ne, hs, bZ, ht, hu, nf, ng, V, nh int32
	var hv, ni, hw, nj, nk, B, hx, hy, nl, ax, hz, nm, nn, c9, W, hA int32
	var hB, hC, hD, no, np, hE, nq, nr, ns, nt, nu, nv, da, db, hF, hG int32
	var hH, hI, hJ, dc, hK, bf, bg, hL, hM, hN, hO, b0, hP, hQ, hR, hS int32
	var nw, dd, nx, bh, hT, hU, ny, nz, nA, hV, R, nB, hW, nC, hX, de int32
	var nD, nE, df, hY, nF, nG, nH, nI, hZ, h0, E, h1, h2, nJ, nK, h3 int32
	var b1, h4, nL, h5, nM, nN, nO, dg, b2, h6, h7, h8, h9, ia, ib, ic int32
	var nP, nQ, nR, nS, nT, nU, nV, i, id, ie, nW, nX, nY, nZ, ig, ih int32
	var dh, ai, ii, n0, di, n1, bi, ij, ik, n2, n3, n4, il, aj, im, in int32
	var io, ip, iq, ir, is, n5, n6, X, n7, n8, dj, dk, it, iu, iv, iw int32
	var ix, bj, dl, iy, p, iz, iA, iB, n9, oa, iC, iD, b3, iE, ob, iF int32
	var dm, iG, iH, bk, oc, od, oe, of, dn, iI, iJ, iK, og, oh, oi, b4 int32
	var iL, do, iM, iN, iO, dp, bl, bm, iP, iQ, v, iR, iS, oj, dq, ak int32
	var bn, iT, ok, ol, iU, iV, iW, iX, iY, al, ay, iZ, i0, i1, i2, om int32
	var am, b5, b6, i3, i4, i5, i6, i7, on, i8, i9, oo, op, oq, dr, ds int32
	var dt, ja, b7, b8, du, dv, dw, dx, jb, dy, dz, dA, dB, w, jc, jd int32
	var je, or, jf, jg, os, ot, ou, jh, F, G, H, I, J, ji, an, bo int32
	var bp, bq, br, bs, bt, jj, jk, ao, ap, aq, jl, K, jm, jn, jo, jp int32
	var jq, jr, ov, js, jt, ow, ox, oy, ju, bu, bv, bw, bx, by, bz, dC int32
	var Y, Z, aa, ab, ac, ad, ae, jv, jw, bA, bB, bC, bD, bE, bF, b9 int32
	var ca, cb, cc, cd, ce, jx, jy, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jz, jA, aJ, aK, aL, aM, cf, cg, ch, ci, jB, jC, cj, ck, cl int32
	var jD, x, y, z, jE, jF, jG, cm, cn, aN, jH, jI, jJ, jK, co, cp int32
	var jL, jM, ar, cq, jN, jO, jP, bG int32
	var oz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jW, j1, kk, kn, kX, lt, mf, mv, my, nt, nT, of, oi, oq, ou, oy
	dD = 0
	jQ = m.G0
	b = jQ - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dD
	jR = m.G1
	oz = *(*int64)(unsafe.Add(a, uint32(jR)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oz
	if l3 == dD {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr < 0 {
		goto f
	}
	if cr == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ + 36670
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ + 98896
	jZ = m.G10
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bJ+98279, b+224)
	a = m.M
f:
	jP = m.G1
	Fn7966(m, jP+36643, 1975, jP+1698)
	a = m.M
	bG = 0
l:
	m.G0 = b + 288
	return bG
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq == 0 {
		bG = ar
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jN {
		bG = ar
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jO
	if jO != 0 {
		bG = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bG = ar
	goto l
W:
	jL = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jL {
		ar = cp
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jM
	if jM != 0 {
		ar = cp
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	ar = cp
	goto m
E:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto X
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aN == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if cm == 0 {
		ar = cn
		goto m
	}
	co = cm
	cp = cn
	goto W
Y:
	cm = jF
	cn = 0
	aN = jG
	goto E
a:
	jE = m.G1
	Fn7966(m, jE+36643, y, jE+1698)
	a = m.M
	jF = x
	jG = z
	goto Y
G:
	x = q
	y = 1980
	z = 0
	goto a
n:
	jD = m.G1
	Fn7966(m, jD+36643, cl, jD+1698)
	a = m.M
	jF = cj
	jG = ck
	goto Y
Z:
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	cj = cf
	ck = cg
	cl = ch
	goto n
h:
	if aM == 0 {
		cj = aJ
		ck = aK
		cl = aL
		goto n
	}
	cf = aJ
	cg = aK
	ch = aL
	ci = aM
	goto Z
o:
	jz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jz {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jA
	if jA != 0 {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aJ = aE
	aK = aG
	aL = aH
	aM = aI
	goto h
i:
	if aA == 0 {
		aJ = az
		aK = aB
		aL = aC
		aM = aD
		goto h
	}
	aE = az
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	goto o
aa:
	jx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jx {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jy
	if jy != 0 {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	az = b9
	aA = ca
	aB = cb
	aC = cc
	aD = cd
	goto i
p:
	if bF == 0 {
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		goto i
	}
	b9 = bA
	ca = bB
	cb = bC
	cc = bD
	cd = bE
	ce = bF
	goto aa
g:
	jv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jv {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw
	if jw != 0 {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	bD = ab
	bE = ac
	bF = ad
	goto p
q:
	dC = 0
	if bz == dC {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = dC
		bF = by
		goto p
	}
	Y = bu
	Z = bv
	aa = bw
	ab = bx
	ac = dC
	ad = by
	ae = bz
	goto g
ab:
	jq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jq {
		goto ac
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jr
	if jr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	ov = Fn8220(m)
	a = m.M
	if ov != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jp
	js = m.G1
	if ag != 0 {
		goto bR
	}
	jt = 24710
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = js + jt
	ow = m.G25
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_Format(m, ox, js+49421, b+208)
	a = m.M
bQ:
	ju = 0
	bu = q
	bv = ju
	bw = 0
	bx = 1980
	by = ju
	bz = ag
	goto q
ad:
	aE = f
	aF = jm
	aG = d
	aH = jn
	aI = jo
	goto o
c:
	x = f
	y = K
	z = d
	goto a
ae:
	K = 1984
	goto c
af:
	K = 1985
	goto c
ag:
	jm = C
	jn = 1985
	jo = jl
	goto ad
ah:
	x = g
	y = 1988
	z = d
	goto a
e:
	aE = g
	aF = ao
	aG = d
	aH = ap
	aI = aq
	goto o
j:
	jj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jj {
		goto ai
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jk
	if jk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	bu = bo
	bv = bp
	bw = bq
	bx = bs
	by = bt
	bz = br
	goto q
d:
	ji = 0
	an = F
	bo = G
	bp = ji
	bq = H
	br = I
	bs = J
	bt = ji
	goto j
bT:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = m.G20
	if k0 != k1 {
		goto bU
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fd <= bO {
		goto aj
	}
	if bO <= fd>>1 {
		goto aj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k2+bO<<2))) = d
r:
	fi = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[116])))
	cK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[118])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, k6, cK, k7)
	a = m.M
	if a1 == 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		s = a1
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj + 1
	s = a1
ak:
	lb = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[119])))
	lc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if fn == 0 {
		goto bX
	}
	cL = 1985
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+15237)
	a = m.M
	if le == 0 {
		goto bY
	}
	F = s
	G = f
	H = d
	I = 0
	J = cL
	goto d
al:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[120])))
	S = Fn7955(m, kK)
	a = m.M
	if S != 0 {
		goto bZ
	}
	K = 1982
	goto c
s:
	eO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if bM == 0 {
		goto bT
	}
	goto al
b0:
	eM = 0
	kI = m.Env.PyObject_RichCompare(m, l, eG, int32(3))
	a = m.M
	eN = Fn8148(m, kI)
	a = m.M
	if eM <= eN {
		bM = eN
		goto s
	}
	F = l
	G = f
	H = d
	I = eM
	J = 1981
	goto d
H:
	bM = 1
	goto s
k:
	if aY == 58 {
		bM = aW
		goto s
	}
	goto H
b1:
	if cF == 0 {
		goto b2
	}
	if aX&64 != 0 {
		goto b3
	}
	eK = 28
b4:
	eL = l + eK
b5:
	kH = *(*int32)(unsafe.Add(a, uint32(eL)))
	aY = kH
	goto k
b6:
	kE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(kE))))
	aY = kF
	goto k
b7:
	if cF == 0 {
		goto b8
	}
	if aX&64 != 0 {
		goto b9
	}
	eJ = 28
ca:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l+eJ))))
	aY = kB
	goto k
an:
	K = 1981
	goto c
ao:
	if eF == 0 {
		goto al
	}
	aW = 0
	l = Fn8133(m, f, aW, aW)
	a = m.M
	if l == aW {
		goto an
	}
	kv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[121])))
	if l == eG {
		bM = aW
		goto s
	}
	kw = m.G5
	if l == kw {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G17
	if kx != ky {
		goto b0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kz != 1 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cF = aX & 32
	eH = int32(uint32(aX)>>2) & 7
	if eH == 1 {
		goto b7
	}
	if eH != 2 {
		goto b1
	}
	if cF == 0 {
		goto b6
	}
	if aX&64 != 0 {
		goto cb
	}
	eI = 28
cc:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l+eI))))
	aY = kA
	goto k
I:
	eE = m.G1
	Fn7966(m, eE+36643, 1979, eE+1698)
	a = m.M
	co = q
	cp = 0
	goto W
J:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G43
	if j5 == j6 {
		goto cd
	}
	dR = b + 284
	aP = L
	as = 0
	dS = -2147483648
ce:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
	c = Fn7958(m, aP, dR, dS)
	a = m.M
	if as == dT {
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	if c == 0 {
		goto I
	}
	dY = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[116])))
	cx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[122])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cx, j8)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		N = aQ
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ + 1
	N = aQ
aq:
	kc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kd = m.G43
	if kc == kd {
		goto cg
	}
	d6 = b + 284
	aR = N
	at = 0
	d7 = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = at
	j = Fn7958(m, aR, d6, d7)
	a = m.M
	if at == 0 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	if j == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = m.G21
	if ec == ke {
		goto ci
	}
	kf = m.G20
	if ec != kf {
		goto cj
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ed != 2 {
		aS = ed
		goto as
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ef {
		eg = ee
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + 1
	kg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = kg
ck:
	cA = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if eh <= 1073741823 {
		eo = eh
		cD = cA
		ep = bK
		goto at
	}
	aT = cA
	aU = bK
au:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		f = aT
		d = aU
		goto t
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er == 0 {
		ey = j
		ez = aT
		eA = aU
		goto av
	}
	f = aT
	d = aU
t:
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	kr = m.G31
	if f == kr {
		goto ax
	}
	ks = m.G30
	if f == ks {
		goto ax
	}
	kt = m.G5
	if f != kt {
		goto cl
	}
ax:
	ku = m.G31
	eF = base.B2i32(f == ku)
	goto ao
cm:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cn
	}
	j2 = m.G11
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dL, j3)
	a = m.M
	if j4 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dM = Fn7969(m, cu)
	a = m.M
	if dM == 0 {
		goto I
	}
	L = dM
	goto J
co:
	if af == 0 {
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dJ {
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dK
	if dK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dG + 1
cp:
	dH = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[116])))
	cu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[117])))
	jY = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cu, jY)
	a = m.M
	if aO == 0 {
		goto cm
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		L = aO
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dI + 1
	L = aO
	goto J
U:
	if l2 != 1 {
		goto bP
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dF {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dF + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bI
	q = bI
	goto M
V:
	ct = 0
	jS = m.G1
	jT = Fn8112(m, l3, l1+l2<<2, b+280, ct, b+276, l2, cr, jS+36670, ct)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if jT < ct {
		goto co
	}
	if l2 != 0 {
		q = af
		goto M
	}
	if af != 0 {
		q = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH + 36670
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bH + 98896
	jU = m.G10
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, bH+98279, b+256)
	a = m.M
	goto f
bO:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dE + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cs
	goto V
cd:
	cv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dN + 1
cs:
	dO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dO {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dO + 1
ct:
	dP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ay:
	dR = b + 280
	aP = cv
	as = cw
	dS = 1
	goto ce
cf:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto cu
	}
	j9 = m.G11
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, d0, ka)
	a = m.M
	if kb == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	d1 = Fn7969(m, cx)
	a = m.M
	if d1 == 0 {
		goto G
	}
	N = d1
	goto aq
cg:
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
cv:
	d3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d3 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d3 + 1
cw:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	d6 = b + 280
	aR = cy
	at = cz
	d7 = 2
	goto ch
av:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	f = ez
	d = eA
	goto t
cx:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	ko = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ko)+112))
	ag = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ag != 0 {
		goto cy
	}
	jp = 0
	goto ab
aB:
	es = 0
	F = j
	G = q
	H = es
	I = es
	J = 1980
	goto d
cj:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto cx
	}
	goto aB
at:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eo + 1
	aT = cD
	aU = ep
	goto au
cz:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	em = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < em {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = em + 1
cA:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	en = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= en {
		aT = cC
		aU = bL
		goto au
	}
	eo = en
	cD = cC
	ep = bL
	goto at
as:
	if aS < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	kh = m.G1
	ki = m.G25
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, kh+98363, b+176)
	a = m.M
	goto aB
ci:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ei == 2 {
		goto cz
	}
	aS = ei
	goto as
cB:
	cB = 0
	ej = 1980
	if !(cB <= aS) {
		F = j
		G = q
		H = cB
		I = 0
		J = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	ek = m.G1
	if aS == 1 {
		goto cC
	}
	el = 24710
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ek + el
	kl = m.G25
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_Format(m, km, ek+49421, b+192)
	a = m.M
	F = j
	G = q
	H = cB
	I = 0
	J = ej
	goto d
cC:
	el = 98896
	goto cD
cy:
	aV = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aV == 0 {
		jp = 1
		goto ab
	}
	ev = 0
	kp = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kq = Fn8223(m, kp, 2)
	a = m.M
	if !(ev <= kq) {
		Y = q
		Z = r
		aa = 0
		ab = 1980
		ac = ev
		ad = aV
		ae = ag
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ew {
		f = aV
		d = ag
		goto t
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	if ex != 0 {
		f = aV
		d = ag
		goto t
	}
	ey = r
	ez = aV
	eA = ag
	goto av
cl:
	eD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eD {
		eF = eD
		goto ao
	}
	goto an
cb:
	eI = 20
	goto cc
b8:
	kC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	aY = kD
	goto k
b9:
	eJ = 20
	goto ca
b2:
	kG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eL = kG
	goto b5
b3:
	eK = 20
	goto b4
bZ:
	kL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[123])))
	kM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if eR == 0 {
		goto cE
	}
	kN = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, S, eQ)
	a = m.M
	A = kN
cF:
	if A != 0 {
		goto cG
	}
	cG = 0
	Y = f
	Z = cG
	aa = d
	ab = 1982
	ac = cG
	ad = cG
	ae = S
	goto g
cE:
	kO = m.Env.PyObject_GetAttr(m, S, eQ)
	a = m.M
	A = kO
	goto cF
cG:
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	kP = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[124])))
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = au
	eV = 0
	T = m.Env.PyObject_VectorcallMethod(m, kR, b+280, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	if T == 0 {
		jm = A
		jn = 1983
		jo = eV
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kS = m.G17
	if eY == kS {
		goto cI
	}
	kT = m.G5
	if T != kT {
		eZ = m.G1
		kU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eZ + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
		kV = m.G10
		kW = *(*int32)(unsafe.Add(a, uint32(kV)))
		kX = m.Env.PyErr_Format(m, kW, eZ+24481, b)
		a = m.M
		bu = f
		bv = A
		bw = d
		bx = 1983
		by = 0
		bz = T
		goto q
	}
cI:
	kY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kZ = m.G43
	if kY == kZ {
		goto cJ
	}
	cJ = 0
	e4 = b + 284
	aZ = A
	e5 = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = T
	a0 = Fn7958(m, aZ, e4, e5)
	a = m.M
	Fn7932(m, cJ)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	bN = 1982
	if a0 == 0 {
		K = bN
		goto c
	}
	fa = 0
	Fn8001(m, a0, fa, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		K = bN
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		K = bN
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	K = bN
	goto c
cJ:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < e0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = e0 + 1
cL:
	e1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < e1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = e1 + 1
cM:
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cJ = cI
	e4 = b + 280
	aZ = cH
	e5 = 2
	goto cK
bU:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	ff = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k5, b+280, int32(-2147483646), ff)
	a = m.M
	if bP == ff {
		goto ae
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto r
aj:
	k3 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= k3 {
		goto r
	}
	goto ae
bW:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cN
	}
	k8 = m.G11
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fk, k9)
	a = m.M
	if la == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fl = Fn7969(m, cK)
	a = m.M
	if fl == 0 {
		goto af
	}
	s = fl
	goto ak
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = m.G20
	if lj != lk {
		goto cO
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ft <= bQ {
		goto aJ
	}
	if bQ <= ft>>1 {
		goto aJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ll+bQ<<2))) = C
u:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+56))
	if fB == 0 {
		goto cQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if fC != 0 {
		goto cR
	}
cQ:
	lp = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lp
	lq = m.G1
	lr = m.G10
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+67404, b+16)
	a = m.M
	K = 1986
	goto c
bX:
	fp = 0
	fq = m.Env.PyObject_Call(m, s, fm, fp)
	a = m.M
	if fq != 0 {
		C = fq
		goto aH
	}
	F = s
	G = f
	H = d
	I = fp
	J = 1985
	goto d
bY:
	cM = 0
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, s, fm, cM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fo != 0 {
		C = fo
		goto aH
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		F = s
		G = f
		H = d
		I = cM
		J = cL
		goto d
	}
	lg = m.G1
	lh = m.G12
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+46857)
	a = m.M
	F = s
	G = f
	H = d
	I = cM
	J = cL
	goto d
cO:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cN = 0
	bR = m.Env.PyObject_VectorcallMethod(m, lo, b+280, int32(-2147483646), cN)
	a = m.M
	if bR == cN {
		jl = cN
		goto ag
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto u
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fx
	if fx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto u
aJ:
	fv = 0
	lm = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fv <= lm {
		goto u
	}
	jl = fv
	goto ag
cR:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[127])))
	g = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, lv)
	a = m.M
	if g == 0 {
		K = 1986
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	lw = m.G31
	if g == lw {
		goto aM
	}
	lx = m.G30
	if g == lx {
		goto aM
	}
	ly = m.G5
	if g != ly {
		goto cS
	}
aM:
	lz = m.G31
	fG = base.B2i32(g == lz)
cT:
	if fG == 0 {
		goto aN
	}
	cO = 0
	n = Fn8133(m, g, cO, cO)
	a = m.M
	if n == cO {
		goto aO
	}
	lA = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[128])))
	if n != fH {
		goto cU
	}
cV:
	a4 = 1
v:
	fP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	if a4 == 0 {
		goto aN
	}
	fR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[116])))
	cR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[118])))
	lP = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lO, cR, lP)
	a = m.M
	if a5 == 0 {
		goto cW
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fS {
		t = a5
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS + 1
	t = a5
aQ:
	lT = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[129])))
	lU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lU)+64))
	if fW == 0 {
		goto cX
	}
	cS = 1988
	lV = m.G1
	lW = m.Env.Py_EnterRecursiveCall(m, lV+15237)
	a = m.M
	if lW == 0 {
		goto cY
	}
	ao = t
	ap = cS
	aq = 0
	goto e
aR:
	F = D
	G = g
	H = d
	I = jh
	J = 1988
	goto d
aN:
	gd = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[116])))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[130])))
	mj = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cW, mj)
	a = m.M
	if a6 == 0 {
		goto cZ
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ge {
		O = a6
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge + 1
	O = a6
aS:
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G43
	if mn == mo {
		goto c0
	}
	a7 = O
	gl = b + 284
	av = 0
	gm = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = av
	k = Fn7958(m, a7, gl, gm)
	a = m.M
	if av == 0 {
		goto N
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gn {
		goto N
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gp
	if gp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	gq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aT:
	if k == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mp = m.G21
	if gs == mp {
		goto c2
	}
	mq = m.G20
	if gs != mq {
		goto c3
	}
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gt != 2 {
		a8 = gt
		goto aU
	}
	gu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gv {
		gw = gu
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gv + 1
	mr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = mr
c4:
	cZ = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gx <= 1073741823 {
		c2 = cZ
		gE = gx
		gF = bV
		goto aV
	}
	a9 = cZ
	ba = bV
aW:
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		h = a9
		e = ba
		goto w
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH == 0 {
		gN = a9
		gO = k
		gP = ba
		goto aX
	}
	h = a9
	e = ba
w:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto aY
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		goto aZ
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aZ:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mD = m.G20
	if mC != mD {
		goto c5
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU <= bX {
		goto a0
	}
	if bX <= gU>>1 {
		goto a0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gV + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX + 1
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+bX<<2))) = e
x:
	mI = m.G31
	if h == mI {
		goto a1
	}
	mJ = m.G30
	if h == mJ {
		goto a1
	}
	mK = m.G5
	if h != mK {
		goto c7
	}
a1:
	mL = m.G31
	g0 = base.B2i32(h == mL)
c8:
	if g0 != 0 {
		goto c9
	}
	mM = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[131])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if g2 == 0 {
		goto da
	}
	mO = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	P = mO
db:
	if P != 0 {
		goto dc
	}
	w = 1993
b:
	x = h
	y = w
	z = e
	goto a
cU:
	cP = 0
	lB = m.G5
	if n == lB {
		a4 = cP
		goto v
	}
	lC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lD = m.G17
	if lC != lD {
		goto dd
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lE != 1 {
		a4 = cP
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cQ = a2 & 32
	fI = int32(uint32(a2)>>2) & 7
	if fI == 1 {
		goto de
	}
	if fI != 2 {
		goto df
	}
	if cQ == 0 {
		goto dg
	}
	if a2&64 != 0 {
		goto dh
	}
	fJ = 28
di:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(n+fJ))))
	a3 = lF
y:
	if a3 == 59 {
		goto cV
	}
	a4 = cP
	goto v
aO:
	x = g
	y = 1987
	z = d
	goto a
cS:
	fF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fF < 0 {
		goto aO
	}
	fG = fF
	goto cT
dd:
	fN = 0
	lN = m.Env.PyObject_RichCompare(m, n, fH, int32(2))
	a = m.M
	fO = Fn8148(m, lN)
	a = m.M
	if fN <= fO {
		a4 = fO
		goto v
	}
	az = g
	aA = n
	aB = d
	aC = 1987
	aD = fN
	goto i
df:
	if cQ == 0 {
		goto dj
	}
	if a2&64 != 0 {
		goto dk
	}
	fL = 28
dl:
	fM = n + fL
dm:
	lM = *(*int32)(unsafe.Add(a, uint32(fM)))
	a3 = lM
	goto y
dg:
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	a3 = lK
	goto y
de:
	if cQ == 0 {
		goto dn
	}
	if a2&64 != 0 {
		goto do
	}
	fK = 28
dp:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(n+fK))))
	a3 = lG
	goto y
dh:
	fJ = 20
	goto di
dn:
	lH = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	a3 = lI
	goto y
do:
	fK = 20
	goto dp
dj:
	lL = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fM = lL
	goto dm
dk:
	fL = 20
	goto dl
cW:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto dq
	}
	lQ = m.G11
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_GivenExceptionMatches(m, fT, lR)
	a = m.M
	if lS == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	fU = Fn7969(m, cR)
	a = m.M
	if fU == 0 {
		goto ah
	}
	t = fU
	goto aQ
a2:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto a3
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l6 = m.G20
	if l5 != l6 {
		goto dr
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f2 <= bS {
		goto a4
	}
	if bS <= f2>>1 {
		goto a4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l7+bS<<2))) = D
z:
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a5:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if ga == 0 {
		goto dt
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 0 {
		goto du
	}
dt:
	mb = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mb
	mc = m.G1
	md = m.G10
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_Format(m, me, mc+67404, b+160)
	a = m.M
dv:
	x = g
	y = 1989
	z = d
	goto a
cX:
	fY = 0
	fZ = m.Env.PyObject_Call(m, t, fV, fY)
	a = m.M
	if fZ != 0 {
		D = fZ
		goto a2
	}
	ao = t
	ap = 1988
	aq = fY
	goto e
cY:
	cT = 0
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, t, fV, cT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		D = fX
		goto a2
	}
	lX = m.Env.PyErr_Occurred(m)
	a = m.M
	if lX != 0 {
		ao = t
		ap = cS
		aq = cT
		goto e
	}
	lY = m.G1
	lZ = m.G12
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	m.Env.PyErr_SetString(m, l4, lY+46857)
	a = m.M
	ao = t
	ap = cS
	aq = cT
	goto e
dr:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cU = 0
	bT = m.Env.PyObject_VectorcallMethod(m, ma, b+280, int32(-2147483646), cU)
	a = m.M
	if bT == cU {
		jh = cU
		goto aR
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f5 {
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f6
	if f6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto z
a4:
	f4 = 0
	l8 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if f4 <= l8 {
		goto z
	}
	jh = f4
	goto aR
dw:
	bU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bU != 0 {
		goto dx
	}
	F = cV
	G = g
	H = d
	I = 0
	J = 1989
	goto d
du:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[127])))
	cV = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, g, mh)
	a = m.M
	if cV != 0 {
		goto dw
	}
	goto dv
dx:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = c
	cm = g
	cn = bU
	aN = d
	goto E
O:
	x = g
	y = 1990
	z = d
	goto a
cZ:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto dz
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gf, ml)
	a = m.M
	if mm == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gg = Fn7969(m, cW)
	a = m.M
	if gg == 0 {
		goto O
	}
	O = gg
	goto aS
c0:
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gh {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gh + 1
dA:
	gi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gi {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gi + 1
dB:
	gj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gj {
		goto a6
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gk
	if gk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a6:
	a7 = cX
	gl = b + 280
	av = cY
	gm = 2
	goto c1
a7:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	or = Fn8220(m)
	a = m.M
	if or != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jc
	jf = m.G1
	if ah != 0 {
		goto dD
	}
	jg = 24710
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf + jg
	os = m.G25
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jf+49421, b+144)
	a = m.M
dC:
	bu = g
	bv = 0
	bw = d
	bx = 1990
	by = 0
	bz = ah
	goto q
aX:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	h = gN
	e = gP
	goto w
dF:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	mz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(mz)+112))
	ah = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ah != 0 {
		goto dG
	}
	jc = 0
	goto a7
ba:
	ao = k
	ap = 1990
	aq = 0
	goto e
c3:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto dF
	}
	goto ba
aV:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gE + 1
	a9 = c2
	ba = gF
	goto aW
dH:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
dI:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gD {
		a9 = c1
		ba = bW
		goto aW
	}
	c2 = c1
	gE = gD
	gF = bW
	goto aV
aU:
	if a8 < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ms = m.G1
	mt = m.G25
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_Format(m, mu, ms+98363, b+112)
	a = m.M
	goto ba
c2:
	gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gy == 2 {
		goto dH
	}
	a8 = gy
	goto aU
dJ:
	c0 = 0
	gz = 1990
	if a8 < c0 {
		ao = k
		ap = gz
		aq = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	gA = m.G1
	if a8 == 1 {
		goto dK
	}
	gB = 24710
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gA + gB
	mw = m.G25
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_Format(m, mx, gA+49421, b+128)
	a = m.M
	ao = k
	ap = gz
	aq = c0
	goto e
dK:
	gB = 98896
	goto dL
dG:
	bb = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bb == 0 {
		jc = 1
		goto a7
	}
	gK = 0
	mA = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mB = Fn8223(m, mA, 2)
	a = m.M
	if !(gK <= mB) {
		an = bb
		bo = g
		bp = gK
		bq = d
		br = ah
		bs = 1990
		bt = u
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		h = bb
		e = ah
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		h = bb
		e = ah
		goto w
	}
	gN = bb
	gO = u
	gP = ah
	goto aX
bb:
	w = 1991
	goto b
c5:
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	gW = 0
	bY = m.Env.PyObject_VectorcallMethod(m, mH, b+280, int32(-2147483646), gW)
	a = m.M
	if bY == gW {
		goto bb
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gX {
		goto x
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gY
	if gY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto x
a0:
	mF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= mF {
		goto x
	}
	goto bb
c7:
	gZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto c8
	}
	w = 1992
	goto b
bc:
	aE = h
	aF = P
	aG = e
	aH = 1993
	aI = 0
	goto o
P:
	Y = h
	Z = dy
	aa = e
	ab = dz
	ac = dA
	ad = 0
	ae = dB
	goto g
bd:
	w = 1998
	goto b
Q:
	jb = 0
	an = du
	bo = dv
	bp = jb
	bq = e
	br = jb
	bs = dw
	bt = dx
	goto j
A:
	hS = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[116])))
	dd = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	nx = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nw, dd, nx)
	a = m.M
	if bh == 0 {
		goto dM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hT {
		R = bh
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hT + 1
	R = bh
be:
	nB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[129])))
	nC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nC)+64))
	if hX == 0 {
		goto dN
	}
	de = 1998
	nD = m.G1
	nE = m.Env.Py_EnterRecursiveCall(m, nD+15237)
	a = m.M
	if nE == 0 {
		goto dO
	}
	b7 = de
	b8 = 0
R:
	du = R
	dv = h
	dw = b7
	dx = b8
	goto Q
c9:
	c7 = 0
	o = Fn8133(m, h, c7, c7)
	a = m.M
	if o != 0 {
		goto dP
	}
	w = 1995
	goto b
da:
	mP = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	P = mP
	goto db
dc:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[120])))
	U = Fn7955(m, mR)
	a = m.M
	if U == 0 {
		goto bc
	}
	mS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[132])))
	mT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g4 == 0 {
		goto dQ
	}
	mU = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, U, g3)
	a = m.M
	Q = mU
dR:
	if Q != 0 {
		goto dS
	}
	b9 = h
	ca = P
	cb = e
	cc = 1993
	cd = 0
	ce = U
	goto aa
dQ:
	mV = m.Env.PyObject_GetAttr(m, U, g3)
	a = m.M
	Q = mV
	goto dR
dS:
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bf
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	mW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mX = m.G43
	if mW == mX {
		goto dT
	}
	bc = Q
	hb = b + 284
	c6 = 0
	hc = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c6
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mZ
	aw = Fn7958(m, bc, hb, hc)
	a = m.M
	Fn7932(m, c6)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bg:
	if aw == 0 {
		goto bc
	}
	m0 = Fn8211(m, P, aw)
	a = m.M
	if m0 != -1 {
		goto dV
	}
	hf = 0
	an = aw
	bo = h
	bp = P
	bq = e
	br = hf
	bs = 1993
	bt = hf
	goto j
dT:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < g7 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = g7 + 1
dW:
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = g8 + 1
dX:
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g9 {
		goto bh
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ha
	if ha != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	bc = c4
	hb = b + 280
	c6 = c5
	hc = 2
	goto dU
dV:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto bi
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bi:
	hi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto A
dP:
	m1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[128])))
	if o == hk {
		bZ = c7
		goto S
	}
	m2 = m.G5
	if o != m2 {
		goto dY
	}
	bZ = 1
S:
	ht = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bj:
	if bZ == 0 {
		goto A
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[120])))
	V = Fn7955(m, ng)
	a = m.M
	if V != 0 {
		goto dZ
	}
	w = 1996
	goto b
dY:
	m3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m4 = m.G17
	if m3 != m4 {
		goto d0
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if m5 != 1 {
		goto d1
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c8 = bd & 32
	hl = int32(uint32(bd)>>2) & 7
	if hl == 1 {
		goto d2
	}
	if hl != 2 {
		goto d3
	}
	if c8 == 0 {
		goto d4
	}
	if bd&64 != 0 {
		goto d5
	}
	hm = 28
d6:
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+hm))))
	be = m6
B:
	if be == 59 {
		hq = 2
		goto d7
	}
d1:
	hq = 3
d7:
	bZ = base.B2i32(3 == hq)
	goto S
d0:
	hr = 0
	ne = m.Env.PyObject_RichCompare(m, o, hk, int32(3))
	a = m.M
	hs = Fn8148(m, ne)
	a = m.M
	if hr <= hs {
		bZ = hs
		goto S
	}
	du = o
	dv = h
	dw = 1995
	dx = hr
	goto Q
d3:
	if c8 == 0 {
		goto d8
	}
	if bd&64 != 0 {
		goto d9
	}
	ho = 28
ea:
	hp = o + ho
eb:
	nd = *(*int32)(unsafe.Add(a, uint32(hp)))
	be = nd
	goto B
d4:
	na = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(na))))
	be = nb
	goto B
d2:
	if c8 == 0 {
		goto ec
	}
	if bd&64 != 0 {
		goto ed
	}
	hn = 28
ee:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+hn))))
	be = m7
	goto B
d5:
	hm = 20
	goto d6
ec:
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(m8))))
	be = m9
	goto B
ed:
	hn = 20
	goto ee
d8:
	nc = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hp = nc
	goto eb
d9:
	ho = 20
	goto ea
dZ:
	nh = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[123])))
	ni = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hw == 0 {
		goto ef
	}
	nj = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, V, hv)
	a = m.M
	B = nj
eg:
	if B != 0 {
		goto eh
	}
	cf = h
	cg = e
	ch = 1996
	ci = V
	goto Z
ef:
	nk = m.Env.PyObject_GetAttr(m, V, hv)
	a = m.M
	B = nk
	goto eg
eh:
	hx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hx {
		goto bk
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hy
	if hy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	nl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[134])))
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
	c9 = 0
	W = m.Env.PyObject_VectorcallMethod(m, nn, b+280, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hA {
		goto bl
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hB
	if hB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bl:
	hC = 1997
	if W == 0 {
		dy = c9
		dz = hC
		dA = 0
		dB = B
		goto P
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	no = m.G17
	if hD == no {
		goto ej
	}
	np = m.G5
	if W != np {
		hE = m.G1
		nq = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = nq
		nr = m.G10
		ns = *(*int32)(unsafe.Add(a, uint32(nr)))
		nt = m.Env.PyErr_Format(m, ns, hE+24481, b+96)
		a = m.M
		dy = c9
		dz = hC
		dA = W
		dB = B
		goto P
	}
ej:
	nu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nv = m.G43
	if nu == nv {
		goto ek
	}
	hJ = b + 284
	dc = 0
	hK = -2147483647
	bf = B
el:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = W
	bg = Fn7958(m, bf, hJ, hK)
	a = m.M
	Fn7932(m, dc)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bm
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bm:
	hN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hN {
		goto bn
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hO
	if hO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bn:
	b0 = 1996
	if bg == 0 {
		w = b0
		goto b
	}
	hP = 0
	Fn8001(m, bg, hP, hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hQ {
		w = b0
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hR
	if hR != 0 {
		w = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	w = b0
	goto b
ek:
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
em:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
en:
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hH {
		goto bo
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	if hI != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	hJ = b + 280
	dc = db
	hK = 2
	bf = da
	goto el
dM:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto eo
	}
	ny = m.G11
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, hU, nz)
	a = m.M
	if nA == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eo:
	hV = Fn7969(m, dd)
	a = m.M
	if hV == 0 {
		goto bd
	}
	R = hV
	goto be
bp:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bq
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bq:
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nK = m.G20
	if nJ != nK {
		goto ep
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h3 <= b1 {
		goto br
	}
	if b1 <= h3>>1 {
		goto br
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h4 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h4 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	nL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nL+b1<<2))) = E
C:
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bs:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	if ib == 0 {
		goto er
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic != 0 {
		goto es
	}
er:
	nP = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nP
	nQ = m.G1
	nR = m.G10
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+67404, b+32)
	a = m.M
	w = 1999
	goto b
dN:
	hZ = 0
	h0 = m.Env.PyObject_Call(m, R, hW, hZ)
	a = m.M
	if h0 != 0 {
		E = h0
		goto bp
	}
	b7 = 1998
	b8 = hZ
	goto R
dO:
	df = 0
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, R, hW, df)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		E = hY
		goto bp
	}
	nF = m.Env.PyErr_Occurred(m)
	a = m.M
	if nF != 0 {
		b7 = de
		b8 = df
		goto R
	}
	nG = m.G1
	nH = m.G12
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+46857)
	a = m.M
	b7 = de
	b8 = df
	goto R
bt:
	dy = 0
	dz = 1998
	dA = ja
	dB = E
	goto P
ep:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	dg = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, nO, b+280, int32(-2147483646), dg)
	a = m.M
	if b2 == dg {
		ja = dg
		goto bt
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h6 {
		goto C
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h7
	if h7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto C
br:
	h5 = 0
	nM = m.Env.PyList_Append(m, c, E)
	a = m.M
	if h5 <= nM {
		goto C
	}
	ja = h5
	goto bt
es:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[127])))
	i = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, nV)
	a = m.M
	if i == 0 {
		w = 1999
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < id {
		goto bu
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ie
	if ie != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	nW = m.G31
	if i == nW {
		goto bv
	}
	nX = m.G30
	if i == nX {
		goto bv
	}
	nY = m.G5
	if i != nY {
		goto et
	}
bv:
	nZ = m.G31
	ih = base.B2i32(i == nZ)
eu:
	if ih != 0 {
		goto ev
	}
	am = i
	b5 = e
bw:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b6 != 0 {
		goto ew
	}
	x = am
	y = 2003
	z = b5
	goto a
bx:
	x = i
	y = 2000
	z = e
	goto a
et:
	ig = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ig < 0 {
		goto bx
	}
	ih = ig
	goto eu
by:
	dt = 0
	Y = i
	Z = dt
	aa = e
	ab = 2000
	ac = dt
	ad = dt
	ae = ai
	goto g
T:
	du = p
	dv = i
	dw = dr
	dx = ds
	goto Q
bz:
	i6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i6 {
		goto bA
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i7
	if i7 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	on = Fn8220(m)
	a = m.M
	if on != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i5
	i8 = m.G1
	if ak != 0 {
		goto ey
	}
	i9 = 24710
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i8 + i9
	oo = m.G25
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, i8+49421, b+80)
	a = m.M
ex:
	aJ = i
	aK = e
	aL = 2001
	aM = ak
	goto h
eA:
	x = ay
	y = 2002
	z = al
	goto a
ev:
	dh = 0
	ai = Fn8133(m, i, dh, dh)
	a = m.M
	if ai == dh {
		goto bx
	}
	ii = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[116])))
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[135])))
	n1 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, n0, di, n1)
	a = m.M
	if bi == 0 {
		goto eB
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		aj = bi
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
	aj = bi
bB:
	im = 0
	in = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if im <= in {
		goto eC
	}
	an = aj
	bo = i
	bp = 0
	bq = e
	br = ai
	bs = 2000
	bt = im
	goto j
eB:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto eD
	}
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, ik, n3)
	a = m.M
	if n4 == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	il = Fn7969(m, di)
	a = m.M
	if il == 0 {
		goto by
	}
	aj = il
	goto bB
eC:
	io = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	iq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iq {
		goto bD
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ir
	if ir != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	if in != 1 {
		am = i
		b5 = e
		goto bw
	}
	is = 2001
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[136])))
	X = Fn7955(m, n6)
	a = m.M
	if X == 0 {
		x = i
		y = is
		z = e
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n8 = m.G43
	if n7 == n8 {
		goto eE
	}
	ix = b + 284
	bj = X
	dl = 0
	iy = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	p = Fn7958(m, bj, ix, iy)
	a = m.M
	Fn7932(m, dl)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iz {
		goto bE
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iA
	if iA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	if p != 0 {
		goto eG
	}
	x = i
	y = is
	z = e
	goto a
eE:
	dj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < it {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = it + 1
eH:
	iu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iu {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iu + 1
eI:
	iv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iv {
		goto bF
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iw
	if iw != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	ix = b + 280
	bj = dj
	dl = dk
	iy = 2
	goto eF
eG:
	iB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n9 = m.G21
	if iB == n9 {
		goto eJ
	}
	oa = m.G20
	if iB != oa {
		goto eK
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iC != 2 {
		bk = iC
		goto bG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iE {
		iF = iD
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE + 1
	ob = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iF = ob
eL:
	dm = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if iG <= 1073741823 {
		iN = iG
		iO = b3
		dp = dm
		goto bH
	}
	bl = b3
	bm = dm
bI:
	iP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iP {
		al = bl
		ay = bm
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iQ
	if iQ == 0 {
		iW = p
		iX = bl
		iY = bm
		goto bJ
	}
	al = bl
	ay = bm
D:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		goto bK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bL:
	om = Fn8211(m, c, al)
	a = m.M
	if om == -1 {
		goto eA
	}
	am = ay
	b5 = al
	goto bw
bJ:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	al = iX
	ay = iY
	goto D
eM:
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bM:
	oj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	ak = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ak != 0 {
		goto eN
	}
	i5 = 0
	goto bz
bN:
	dr = 2001
	ds = 0
	goto T
eK:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v != 0 {
		goto eM
	}
	goto bN
bH:
	*(*int32)(unsafe.Add(a, uint32(dp))) = iN + 1
	bl = iO
	bm = dp
	goto bI
eO:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iL {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = iL + 1
eP:
	do = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= iM {
		bl = b4
		bm = do
		goto bI
	}
	iN = iM
	iO = b4
	dp = do
	goto bH
bG:
	if bk < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	oc = m.G1
	od = m.G25
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+98363, b+48)
	a = m.M
	goto bN
eJ:
	iH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH == 2 {
		goto eO
	}
	bk = iH
	goto bG
eQ:
	dn = 0
	iI = 2001
	if bk < dn {
		dr = iI
		ds = dn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	iJ = m.G1
	if bk == 1 {
		goto eR
	}
	iK = 24710
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ + iK
	og = m.G25
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, iJ+49421, b+64)
	a = m.M
	dr = iI
	ds = dn
	goto T
eR:
	iK = 98896
	goto eS
eN:
	bn = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn == 0 {
		i5 = 1
		goto bz
	}
	iT = 0
	ok = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ol = Fn8223(m, ok, 2)
	a = m.M
	if !(iT <= ol) {
		Y = i
		Z = v
		aa = e
		ab = 2001
		ac = ak
		ad = iT
		ae = bn
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iU {
		al = ak
		ay = bn
		goto D
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iV
	if iV != 0 {
		al = ak
		ay = bn
		goto D
	}
	iW = v
	iX = ak
	iY = bn
	goto bJ
ew:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i3 + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = c
	i4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i4 + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = am
	cm = am
	cn = b6
	aN = b5
	goto E
ey:
	i9 = 98896
	goto ez
dD:
	jg = 98896
	goto dE
bR:
	jt = 98896
	goto bS
}
func Fn8625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bL, b, af, A, ag, K, ah, L, ai, N, aj, O, bM, bN, P int32
	var ak, Q, al, R, am, B, bO, bP, bQ, S, bR, bS, an, ao, T, U int32
	var bT, V, W, r, s, bU, bV, bW, bX, ap, f, bY, bZ, aq, b0, ar int32
	var b1, X, b2, u, as, at, b3, b4, b5, au, j, b6, b7, Y, Z, av int32
	var aw, ax, ay, v, az, t, aA, aB, e, aC, aD, aE, aF, aG, b8, b9 int32
	var ca, cb, aH, aI, aJ, aK, aL, cc, aa, cd, w, aM, aN, ce, cf, cg int32
	var aO, aP, aQ, aR, aS, k, ch, aT, ci, aU, cj, ck, c, aV, aW, aX int32
	var cl, ab, cm, x, aY, aZ, cn, co, cp, a0, l, cq, a1, cr, a2, cs int32
	var ct, g, a3, a4, cu, cv, ac, ad, a5, a6, a7, a8, n, h, a9, ba int32
	var cw, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, C, bl, bm, bn int32
	var bo, i, o, bp, bq, br, bs, bt, bu, bv, bw, d, bx, p, D, by int32
	var bz, E, bA, bB, F, bC, bD, y, G, cx, cy, cz, H, bE, bF, I int32
	var bG, bH, J, bI, bJ, bK, z int32
	var cA, cB int64
	_, _ = bQ, cz
	ae = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ae {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 35739
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+98279, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bK = m.G1
	Fn8517(m, bK+35712, 298, bK+2022)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 35739
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+98279, b+32)
	a = m.M
	goto e
P:
	y = s + 2
	goto c
Q:
	y = s + 3
	goto c
R:
	y = l2 + U
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
	p = f
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		z = p
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		z = p
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		z = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = p
	goto g
r:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto T
	}
	T = b + 64 + l2<<2
	U = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		goto R
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto U
	}
	W = l2 + V
T:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 64 + W<<2
	s = W
V:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if bU == 0 {
		y = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bV != 0 {
		goto W
	}
	y = s + 1
	goto c
M:
	S = 0
	bR = m.G1
	bS = Fn8592(m, l3, ag, b+80, S, b+64, l2, A, bR+35739, S)
	a = m.M
	if bS < S {
		goto e
	}
	goto r
o:
	if l2 != 3 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bM = m.G1
	bN = Fn8592(m, l3, ag, b+80, O, b+64, l2, A, bM+35739, O)
	a = m.M
	if bN < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto r
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto q
W:
	bW = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bW == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bX == 0 {
		goto Q
	}
	ap = s + 4
	if ap != 3 {
		r = r + 16
		s = ap
		goto V
	}
	goto h
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, X, b2)
	a = m.M
	if u == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		j = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	j = u
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G43
	if b6 == b7 {
		goto ae
	}
	v = j
	az = b + 84
	t = 0
	aA = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aB = 0
	e = Fn8511(m, v, az, aA, aB)
	a = m.M
	if t == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aG = 304
	if e == 0 {
		d = aG
		goto a
	}
	b8 = m.G31
	if e == b8 {
		goto u
	}
	b9 = m.G30
	if e == b9 {
		goto u
	}
	ca = m.G5
	if e != ca {
		goto ag
	}
u:
	cb = m.G31
	aI = base.B2i32(e == cb)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aI == 0 {
		goto ai
	}
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[139])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141])))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, aa, cd)
	a = m.M
	if w == 0 {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
w:
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[142])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aU == 0 {
		goto ak
	}
	cj = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	c = cj
al:
	if c == 0 {
		C = k
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[139])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[143])))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ab, cm)
	a = m.M
	if x == 0 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		l = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	l = x
z:
	cq = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[144])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a2 == 0 {
		goto an
	}
	cs = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	g = cs
ao:
	if g == 0 {
		C = l
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G43
	if cu == cv {
		goto ap
	}
	n = c
	h = 0
	a9 = b + 80 | 4
	ba = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cw = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[145])))
	if q == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
as:
	bc = m.Env.PyObject_Vectorcall(m, n, a9, ba, q)
	a = m.M
	if h == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if bc != 0 {
		p = bc
		goto d
	}
	d = 305
a:
	bx = m.G1
	Fn8517(m, bx+35712, d, bx+2022)
	a = m.M
	p = 0
	goto d
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto E
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto at
	}
	d = 304
	goto a
E:
	au = Fn8519(m, X)
	a = m.M
	if au != 0 {
		j = au
		goto s
	}
	d = 304
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
au:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	v = Y
	az = b + 80
	t = Z
	aA = 2
	goto af
aw:
	d = 305
	goto a
G:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = aG
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 304
	if aR == 0 {
		bv = aS
		bw = e
		goto G
	}
	d = aS
	goto a
ag:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aH < 0 {
		goto ax
	}
	aI = aH
	goto ah
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
	p = f
	goto d
aj:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ce = m.G11
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aN, cf)
	a = m.M
	if cg != 0 {
		goto ay
	}
	d = 305
	goto a
H:
	aO = Fn8519(m, aa)
	a = m.M
	if aO != 0 {
		k = aO
		goto w
	}
	d = 305
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	ck = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	c = ck
	goto al
b:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	br = 305
	if i == 0 {
		d = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		d = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 305
	if bt != 0 {
		d = bu
		goto a
	}
	bv = bu
	bw = i
	goto G
ar:
	if h == 0 {
		i = g
		o = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		i = g
		o = n
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		i = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	o = n
	goto b
x:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto aw
	}
	i = 0
	o = c
	goto b
am:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto K
	}
	cn = m.G11
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aZ, co)
	a = m.M
	if cp != 0 {
		goto az
	}
	i = 0
	o = c
	goto b
K:
	a0 = Fn8519(m, ab)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	i = 0
	o = c
	goto b
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
an:
	ct = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	g = ct
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	n = ac
	h = ad
	a9 = b + 80
	ba = 2
	goto aq
}
