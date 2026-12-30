//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p32"
	"unsafe"
)

func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eq, nj, b, fG, nk, er, nl, bN, fH, fI, nm, nn, no, fJ, aJ, fK int32
	var fL, fM, np, fN, nq, fO, nr, ns, bA, bO, nt, nu, fP, fQ, fR, nv int32
	var es, nw, bP, fS, fT, nx, ny, nz, fU, J, nA, fV, nB, fW, nC, nD int32
	var E, aj, fX, fY, nE, fZ, nF, f0, nG, nH, aK, nI, nJ, c3, et, f1 int32
	var f2, f3, f4, f5, f6, bQ, aL, nK, ak, f7, c4, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, r, nL, gk, nM, gl, nN, nO, c5, gm int32
	var eu, bR, nP, gn, nQ, gp, nR, nS, c6, ev, nT, gq, nU, gr, nV, nW int32
	var c7, n, c8, gs, nX, ew, nY, bS, gt, nZ, gu, gv, n0, n1, n2, ex int32
	var n3, bT, ey, gw, gx, gy, gz, gA, n4, ez, n5, bU, gB, gC, n6, n7 int32
	var n8, gD, eA, al, n9, oa, c9, da, gE, gF, gG, gH, gI, bV, gJ, bB int32
	var eB, gK, gL, gM, gN, gO, gP, bW, ob, gQ, oc, od, am, oe, gR, of int32
	var gS, og, oh, K, gT, eC, oi, gU, oj, gV, ok, ol, F, o, gW, gX int32
	var gY, om, eD, on, bX, gZ, g0, oo, op, oq, g1, eE, aM, or, g2, os int32
	var g3, ot, ou, aN, g4, g5, g6, eF, g7, g8, g9, ha, hb, ov, eG, hc int32
	var ow, p, aO, ox, L, oy, oz, oA, oB, oC, eH, hd, he, eI, oD, N int32
	var oE, oF, oG, oH, oI, eJ, hf, hg, hh, hi, oJ, oK, hj, hk, oL, oM int32
	var hl, hm, j, oN, oO, hn, ho, hp, db, oP, c, hq, hr, hs, oQ, eK int32
	var oR, bY, ht, hu, oS, oT, oU, eL, eM, hv, e, hw, hx, f, hy, hz int32
	var hA, hB, eN, oV, oW, k, aP, an, ao, w, x, l, eO, oX, oY, oZ int32
	var O, P, hC, dc, o0, o1, g, hD, hE, o2, o3, hF, hG, bZ, hH, o4 int32
	var hI, eP, hJ, hK, b0, o5, o6, o7, o8, eQ, hL, hM, o9, pa, pb, b1 int32
	var hN, eR, hO, eS, hP, hQ, eT, eU, hR, hS, s, hT, hU, eV, pc, eW int32
	var bC, b2, hV, hW, hX, eX, pd, hY, pe, pf, eY, hZ, h0, y, Q, pg int32
	var b3, h1, h2, ph, h3, bD, pi, pj, h, b4, h4, pk, pl, h5, h6, eZ int32
	var h7, pm, h8, e0, h9, ia, b5, pn, po, pp, pq, e1, ib, ic, pr, ps int32
	var pt, dd, id, e2, ie, e3, ig, ih, t, ii, ij, e4, pu, e5, aQ, ik int32
	var il, im, in, io, pv, ip, pw, px, e6, iq, ir, bE, de, is, it, py int32
	var b6, iu, iv, pz, iw, e7, ix, iy, df, pA, pB, ap, e8, pC, iz, pD int32
	var iA, pE, pF, R, iB, iC, pG, pH, bF, b7, iD, iE, e9, fa, iF, iG int32
	var dg, aR, dh, di, fb, pI, iH, iI, dj, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, b8, iU, pJ, z, iV, pK, pL, iW, iX, pM, pN, iY int32
	var iZ, pO, pP, i0, i1, i2, pQ, i3, pR, i4, pS, i5, i6, i, fc, u int32
	var i7, pT, pU, i8, i9, dk, bG, pV, ja, aS, pW, S, jb, jc, b9, pX int32
	var pY, aT, jd, je, pZ, p0, aq, p1, jf, p2, jg, p3, p4, G, jh, ji int32
	var p5, p6, dl, fd, jj, jk, jl, jm, dm, jn, jo, ca, p7, ar, jp, fe int32
	var jq, jr, js, jt, ju, jv, jw, dn, jx, p8, cb, jy, jz, jA, p9, qa int32
	var qb, jB, jC, qc, qd, qe, H, A, B, ff, fg, T, as, U, qf, qg int32
	var jD, cc, qh, fh, jE, fi, jF, jG, fj, fk, jH, jI, qi, qj, qk, aU int32
	var jJ, jK, I, bH, jL, fl, ql, qm, at, qn, jM, qo, jN, qp, qq, aV int32
	var jO, jP, do, qr, qs, jQ, jR, qt, qu, au, qv, jS, qw, jT, qx, qy int32
	var aW, jU, jV, fm, qz, qA, jW, jX, fn, qB, qC, av, qD, jY, qE, jZ int32
	var qF, qG, aX, j0, j1, fo, qH, qI, j2, j3, qJ, q, j4, j5, j6, qK int32
	var qL, cd, ce, j7, j8, fp, fq, j9, ka, cf, aY, dp, dq, fr, kb, kc int32
	var kd, dr, ke, aw, bI, fs, ft, aZ, a0, cg, ds, kf, bJ, qM, qN, d int32
	var kg, qO, qP, kh, ki, dt, kj, qQ, kk, fu, kl, km, ch, qR, qS, qT int32
	var qU, fv, kn, ko, qV, qW, qX, ci, kp, fw, kq, cj, kr, ks, v, kt int32
	var ku, qY, fx, bK, kv, kw, qZ, q0, kx, ky, kz, kA, a1, kB, du, q1 int32
	var dv, kC, kD, q2, kE, fy, kF, kG, kH, fz, q3, kI, kJ, q4, q5, q6 int32
	var ax, ay, kK, kL, kM, kN, kO, kP, kQ, kR, ck, fA, dw, a2, a3, fB int32
	var dx, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, a4, q7, lg, q8, lh, q9, ra int32
	var V, li, lj, lk, rb, rc, fC, fD, ll, lm, ln, lo, a5, lp, bL, lq int32
	var rd, cl, lr, re, ls, lt, fE, lu, lv, lw, lx, ly, lz, lA, lB, dy int32
	var rf, lC, rg, rh, lD, lE, lF, lG, lH, lI, lJ, lK, lL, C, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, az, aA int32
	var aB, aC, aD, aE, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int32
	var lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, ms, mt, cm, cn int32
	var co, cp, cq, aF, cr, cs, ct, cu, cv, cw, cx, cy, cz, mu, mv, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bM, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, mw, mx, D, my, bm int32
	var bn, bo, mz, eg, eh, ei, ej, ek, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, aG, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, el int32
	var mO, mP, em, mQ, mR, mS, fF, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, mT, mU, c0, c1, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, c2, bz, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, en, eo, ep, nh int32
	var ni, aH, aI int32
	_, _, _, _, _, _, _, _, _ = o8, pb, pq, pt, qb, qe, qU, qX, q6
	eq = 0
	nj = m.G0
	b = nj - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eq
	fG = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	nl = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, er, nl)
	a = m.M
	if bN == eq {
		goto bB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fH {
		aJ = bN
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fH + 1
	aJ = bN
X:
	fK = m.Env.PyObject_IsInstance(m, l1, aJ)
	a = m.M
	if fK != -1 {
		goto bC
	}
	aB = aJ
	aC = 398
	aD = 0
c:
	aE = 0
	lM = aB
	lN = aC
	lO = aD
	lP = aE
	lQ = aE
	lR = aE
	lS = aE
	lT = aE
	lU = aE
	lV = aE
	lW = aE
bD:
	lX = 0
	lY = lM
	lZ = lN
	l2 = lO
	l3 = lP
	l4 = lQ
	l5 = lR
	l6 = lS
	l7 = lT
	l8 = lU
	l9 = lV
	ma = lW
	mb = lX
	mc = lX
bE:
	md = lY
	me = lZ
	mf = l2
	mg = l3
	mh = l4
	mi = l5
	mj = l6
	mk = l7
	ml = l8
	mm = l9
	mn = ma
	mo = mb
	mp = mc
	mq = 0
bF:
	mr = 0
	a6 = md
	a7 = mr
	a8 = me
	a9 = mf
	ba = mg
	bb = mh
	bc = mr
	bd = mi
	be = mj
	bf = mk
	bg = ml
	bh = mm
	bi = mn
	bj = mo
	bk = mp
	bl = mq
k:
	ms = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ms {
		cm = a7
		cn = a8
		co = a9
		cp = ba
		cq = bb
		aF = bc
		cr = bd
		cs = be
		ct = bf
		cu = bg
		cv = bh
		cw = bi
		cx = bj
		cy = bk
		cz = bl
		goto l
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mt
	if mt != 0 {
		cm = a7
		cn = a8
		co = a9
		cp = ba
		cq = bb
		aF = bc
		cr = bd
		cs = be
		ct = bf
		cu = bg
		cv = bh
		cw = bi
		cx = bj
		cy = bk
		cz = bl
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	cm = a7
	cn = a8
	co = a9
	cp = ba
	cq = bb
	aF = bc
	cr = bd
	cs = be
	ct = bf
	cu = bg
	cv = bh
	cw = bi
	cx = bj
	cy = bk
	cz = bl
l:
	if aF == 0 {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mu {
		goto u
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mv
	if mv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	dP = cs
	dQ = cm
	dR = cn
	dS = co
	dT = cp
	dU = cq
	dV = ct
	dW = cu
	dX = cv
	dY = cw
	dZ = cx
	d0 = cy
	d1 = cz
	d2 = cr
Y:
	if dQ == 0 {
		goto bG
	}
	bM = dQ
	d3 = dR
	d4 = dS
	d5 = dT
	d6 = dU
	d7 = dW
	d8 = dX
	d9 = d2
	ea = dP
	eb = dV
	ec = dZ
	ed = d0
	ee = d1
	ef = dY
v:
	mw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mw {
		goto Z
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mx
	if mx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
Z:
	aG = d3
	W = d4
	X = d5
	Y = d6
	Z = d7
	aa = d8
	ab = d9
	ac = ea
	ad = eb
	ae = ef
	af = ec
	ag = ed
	ah = ee
	ai = 0
d:
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if el == 0 {
		goto w
	}
	mO = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mO {
		goto w
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mP
	if mP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
w:
	em = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if em == 0 {
		goto x
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mQ {
		goto x
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mR
	if mR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
x:
	mS = m.G1
	Fn1375(m, mS+6909, aG, mS+2201)
	a = m.M
	fF = 0
	if W == fF {
		c0 = fF
		c1 = b
		bp = X
		bq = Y
		br = Z
		bs = aa
		bt = ab
		bu = ac
		bv = ad
		bw = ae
		bx = af
		by = ag
		c2 = ah
		bz = ai
		goto y
	}
	cL = fF
	cM = b
	cN = W
	cO = X
	cP = Y
	cQ = Z
	cR = aa
	cS = ab
	cT = ac
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	cZ = ai
aa:
	mT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mT {
		c0 = cL
		c1 = cM
		bp = cO
		bq = cP
		br = cQ
		bs = cR
		bt = cS
		bu = cT
		bv = cU
		bw = cV
		bx = cW
		by = cX
		c2 = cY
		bz = cZ
		goto y
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mU
	if mU != 0 {
		c0 = cL
		c1 = cM
		bp = cO
		bq = cP
		br = cQ
		bs = cR
		bt = cS
		bu = cT
		bv = cU
		bw = cV
		bx = cW
		by = cX
		c2 = cY
		bz = cZ
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	c0 = cL
	c1 = cM
	bp = cO
	bq = cP
	br = cQ
	bs = cR
	bt = cS
	bu = cT
	bv = cU
	bw = cV
	bx = cW
	by = cX
	c2 = cY
	bz = cZ
y:
	if bp == 0 {
		goto z
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mV {
		goto z
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mW
	if mW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bq == 0 {
		goto A
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mX {
		goto A
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mY
	if mY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	if br == 0 {
		goto B
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mZ {
		goto B
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = m0
	if m0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
B:
	if bs == 0 {
		goto C
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < m1 {
		goto C
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = m2
	if m2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	if bt == 0 {
		goto D
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < m3 {
		goto D
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = m4
	if m4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < m5 {
		goto E
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = m6
	if m6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m7 {
		goto F
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m8
	if m8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if bw == 0 {
		goto G
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m9 {
		goto G
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = na
	if na != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
G:
	if bx == 0 {
		goto H
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nb {
		goto H
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nc
	if nc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
H:
	if by == 0 {
		goto I
	}
	nd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nd {
		goto I
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ne
	if ne != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	if bz == 0 {
		goto J
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nf {
		goto J
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ng
	if ng != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
J:
	if c2 == 0 {
		aH = c0
		aI = c1
		goto e
	}
	en = c0
	eo = c1
	ep = c2
bH:
	nh = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nh {
		aH = en
		aI = eo
		goto e
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ni
	if ni != 0 {
		aH = en
		aI = eo
		goto e
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	aH = en
	aI = eo
e:
	m.G0 = aI + 176
	return aH
ab:
	mN = 0
	aG = mB
	W = mC
	X = mD
	Y = mE
	Z = mF
	aa = mG
	ab = mH
	ac = mI
	ad = mJ
	ae = mK
	af = mL
	ag = mM
	ah = mN
	ai = mN
	goto d
j:
	mA = 0
	mB = cB
	mC = cC
	mD = cD
	mE = cE
	mF = cF
	mG = cG
	mH = cH
	mI = cI
	mJ = cJ
	mK = cK
	mL = mA
	mM = mA
	goto ab
m:
	cA = 0
	cB = eg
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = cA
	cH = cA
	cI = cA
	cJ = cA
	cK = cA
	goto j
f:
	mz = 0
	eg = bm
	eh = bn
	ei = bo
	ej = mz
	ek = mz
	goto m
a:
	my = 0
	bm = D
	bn = my
	bo = my
	goto f
ac:
	D = 398
	goto a
bB:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto bI
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fI, nn)
	a = m.M
	if no == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	fJ = Fn1378(m, er)
	a = m.M
	if fJ == 0 {
		goto ac
	}
	aJ = fJ
	goto X
ad:
	bm = 400
	bn = bO
	bo = 0
	goto f
bG:
	aG = dR
	W = dS
	X = dT
	Y = dU
	Z = dW
	aa = dX
	ab = d2
	ac = dP
	ad = dV
	ae = dY
	af = dZ
	ag = d0
	ah = d1
	ai = 0
	goto d
bC:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ae:
	if fK == 0 {
		goto bJ
	}
	np = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[2])))
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if fO == 0 {
		goto bK
	}
	nr = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l1, fN)
	a = m.M
	bA = nr
bL:
	bO = 0
	if bA != 0 {
		goto bM
	}
	bm = 399
	bn = bO
	bo = 0
	goto f
b:
	bm = az
	bn = aA
	bo = 0
	goto f
af:
	D = 402
	goto a
K:
	if dz == 0 {
		cm = dA
		cn = dB
		co = dC
		cp = dD
		cq = dE
		aF = dF
		cr = dG
		cs = dH
		ct = dI
		cu = dJ
		cv = dK
		cw = dL
		cx = dM
		cy = dN
		cz = dO
		goto l
	}
	a6 = dz
	a7 = dA
	a8 = dB
	a9 = dC
	ba = dD
	bb = dE
	bc = dF
	bd = dG
	be = dH
	bf = dI
	bg = dJ
	bh = dK
	bi = dL
	bj = dM
	bk = dN
	bl = dO
	goto k
ag:
	C = 0
	dz = lH
	dA = lI
	dB = lJ
	dC = C
	dD = C
	dE = C
	dF = lK
	dG = C
	dH = C
	dI = C
	dJ = C
	dK = C
	dL = C
	dM = C
	dN = C
	dO = lL
	goto K
ah:
	lH = lD
	lI = lE
	lJ = lF
	lK = lG
	lL = 0
	goto ag
ai:
	q7 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[3])))
	q8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if lh == 0 {
		goto bN
	}
	q9 = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, a4, lg)
	a = m.M
	V = q9
bO:
	li = 411
	if V == 0 {
		D = li
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lj {
		goto aj
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lk
	if lk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	rb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	rc = m.G43
	if rb == rc {
		goto bP
	}
	a5 = 0
	lp = b + 148
	bL = V
	lq = -2147483648
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	rd = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	if cl != 0 {
		goto bR
	}
	lA = a5
	lB = bL
bS:
	lD = lA
	lE = lB
	lF = 411
	lG = 0
	goto ah
ak:
	lf = 0
	bM = k3
	d3 = k4
	d4 = k5
	d5 = k6
	d6 = k7
	d7 = k8
	d8 = k9
	d9 = la
	ea = lb
	eb = lc
	ec = ld
	ed = lf
	ee = lf
	ef = le
	goto v
L:
	k3 = k
	k4 = hD
	k5 = c
	k6 = e
	k7 = f
	k8 = O
	k9 = P
	la = w
	lb = x
	lc = l
	ld = dc
	le = 0
	goto ak
al:
	k3 = kS
	k4 = kT
	k5 = kU
	k6 = kV
	k7 = kW
	k8 = kX
	k9 = kY
	la = kZ
	lb = k0
	lc = k1
	ld = 0
	le = k2
	goto ak
n:
	kS = k
	kT = hD
	kU = c
	kV = e
	kW = f
	kX = O
	kY = P
	kZ = w
	k0 = x
	k1 = l
	k2 = dx
	goto al
g:
	fB = 0
	dP = y
	dQ = k
	dR = a2
	dS = c
	dT = e
	dU = f
	dV = l
	dW = O
	dX = P
	dY = fB
	dZ = fB
	d0 = fB
	d1 = a3
	d2 = Q
	goto Y
am:
	dw = 0
	dz = aQ
	dA = k
	dB = 421
	dC = c
	dD = e
	dE = f
	dF = io
	dG = Q
	dH = y
	dI = l
	dJ = O
	dK = P
	dL = dw
	dM = dw
	dN = dw
	dO = dw
	goto K
M:
	lD = z
	lE = fA
	lF = 426
	lG = 0
	goto ah
an:
	fg = 0
	T = fg
	as = fg
	U = fg
bT:
	if ff != 0 {
		goto bU
	}
	qf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qg = m.G20
	jD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if qf != qg {
		goto bV
	}
	if jD <= cc {
		goto o
	}
	qh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(qh+cc<<2)))
	jE = *(*int32)(unsafe.Add(a, uint32(fh)))
	if jE < 1073741824 {
		jG = jE
		fj = fh
		goto ao
	}
	fk = fh
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc + 1
	ds = fk
bW:
	Fn1344(m, as)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kf {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kf + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bJ = 0
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[5])))
	d = m.Env.PyObject_VectorcallMethod(m, qN, b+144, int32(-2147483646), bJ)
	a = m.M
	Fn1344(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bJ
	if d != 0 {
		goto bY
	}
	ax = 0
	ay = bJ
h:
	kK = 0
	kL = ax
	kM = 430
	kN = ay
	kO = T
	kP = kK
	kQ = U
	kR = kK
bZ:
	ck = 0
	dz = B
	dA = kL
	dB = kM
	dC = i
	dD = ck
	dE = ck
	dF = kN
	dG = ck
	dH = kO
	dI = kP
	dJ = ck
	dK = ck
	dL = u
	dM = ds
	dN = kQ
	dO = kR
	goto K
aq:
	A = 0
	aG = 438
	W = b9
	X = A
	Y = A
	Z = A
	aa = A
	ab = A
	ac = A
	ad = A
	ae = A
	af = A
	ag = A
	ah = aT
	ai = A
	goto d
N:
	H = 0
	bM = fe
	d3 = 438
	d4 = jx
	d5 = H
	d6 = H
	d7 = H
	d8 = H
	d9 = H
	ea = H
	eb = H
	ec = H
	ed = H
	ee = aT
	ef = H
	goto v
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	jB = m.G1
	if aQ != 0 {
		goto b1
	}
	jC = 24710
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB + jC
	qc = m.G25
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, jB+49421, b+32)
	a = m.M
	goto am
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hV
	jz = m.G1
	if bC != 0 {
		goto b4
	}
	jA = 24710
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jz + jA
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, jz+49421, b+80)
	a = m.M
	dx = eX
	goto n
b6:
	iU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iU {
		z = db
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iU + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(am)))
	z = pJ
b7:
	iV = 0
	pK = m.G20
	pL = m.Env.PyObject_RichCompare(m, z, pK, int32(2))
	a = m.M
	iW = Fn1530(m, pL)
	a = m.M
	if iW < iV {
		fA = iV
		goto M
	}
	if iW != 0 {
		goto ar
	}
	iX = 0
	pM = m.G21
	pN = m.Env.PyObject_RichCompare(m, z, pM, int32(2))
	a = m.M
	iY = Fn1530(m, pN)
	a = m.M
	if iY < iX {
		fA = iX
		goto M
	}
	if iY != 0 {
		goto ar
	}
	iZ = 0
	pO = m.G56
	pP = m.Env.PyObject_RichCompare(m, z, pO, int32(2))
	a = m.M
	i0 = Fn1530(m, pP)
	a = m.M
	if i0 < iZ {
		fA = iZ
		goto M
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto as
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	if i0 != 0 {
		goto p
	}
	pQ = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[6])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if i4 == 0 {
		goto b8
	}
	pS = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, l0, i3)
	a = m.M
	S = pS
b9:
	jb = 437
	if S == 0 {
		D = jb
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jc {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jc + 1
ca:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[7])))
	aT = m.Env.PyObject_VectorcallMethod(m, pY, b+144, int32(-2147483647), b9)
	a = m.M
	Fn1344(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	jd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jd {
		goto at
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = je
	if je != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	if aT == 0 {
		az = jb
		aA = b9
		goto b
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[8])))
	aq = Fn1362(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	if aq == 0 {
		goto aq
	}
	p1 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[9])))
	p2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jg == 0 {
		goto cb
	}
	p3 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, aq, jf)
	a = m.M
	G = p3
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	if G == 0 {
		goto aq
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jh {
		goto au
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ji
	if ji != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	p5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	p6 = m.G43
	if p5 == p6 {
		goto cd
	}
	dm = 0
	jn = b + 148
	jo = -2147483648
	ca = G
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dm
	p7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ar
	if ar == 0 {
		jv = dm
		goto cf
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jp {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = jp + 1
cg:
	fe = m.Env.PyObject_Vectorcall(m, ca, jn, jo, ar)
	a = m.M
	Fn1344(m, dm)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jq {
		goto av
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jr
	if jr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
av:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jt {
		goto aw
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ju
	if ju != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fe != 0 {
		goto ch
	}
	jv = js
cf:
	jw = 0
	lH = jv
	lI = jw
	lJ = 438
	lK = jw
	lL = aT
	goto ag
ci:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = fb
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iT + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = c
	b8 = 0
	cL = dj
	cM = b
	cN = c
	cO = e
	cP = f
	cQ = an
	cR = ao
	cS = w
	cT = x
	cU = l
	cV = b8
	cW = b8
	cX = b8
	cY = b8
	cZ = b8
	goto aa
ax:
	kS = iJ
	kT = iK
	kU = iL
	kV = iM
	kW = iN
	kX = iO
	kY = iP
	kZ = iQ
	k0 = iR
	k1 = iS
	k2 = 0
	goto al
bJ:
	gs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[0])))
	ew = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[11])))
	nY = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, nX, ew, nY)
	a = m.M
	if bS == 0 {
		goto ck
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if gt < 1073741824 {
		goto cl
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if nZ == bS {
		goto O
	}
	am = l1 + 4
ay:
	oe = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[6])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if gS == 0 {
		goto cm
	}
	og = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, l0, gR)
	a = m.M
	K = og
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	gT = 407
	eC = 0
	if K == eC {
		az = gT
		aA = eC
		goto b
	}
	oi = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[12])))
	oj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if gV == 0 {
		goto co
	}
	ok = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = ok
cp:
	o = 0
	if F == o {
		aG = gT
		W = eC
		X = o
		Y = o
		Z = o
		aa = o
		ab = o
		ac = o
		ad = o
		ae = o
		af = o
		ag = o
		ah = o
		ai = o
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto az
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	gY = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[0])))
	eD = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[13])))
	on = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, om, eD, on)
	a = m.M
	if bX == 0 {
		goto cq
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gZ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gZ + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	aM = bX
cs:
	or = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[14])))
	os = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if g3 == 0 {
		goto ct
	}
	ot = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, aM, g2)
	a = m.M
	aN = ot
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	g4 = 407
	if aN != 0 {
		goto cv
	}
	aB = F
	aC = g4
	aD = 0
	goto c
bK:
	ns = m.Env.PyObject_GetAttr(m, l1, fN)
	a = m.M
	bA = ns
	goto bL
bM:
	nt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+84))
	fP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fP {
		goto aA
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fQ
	if fQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aA:
	if nu&268435456 == 0 {
		goto cw
	}
	fR = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[0])))
	es = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[8])))
	nw = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nv, es, nw)
	a = m.M
	if bP == 0 {
		goto cx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fS {
		J = bP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fS + 1
	J = bP
aB:
	nA = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[9])))
	nB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if fW == 0 {
		goto cy
	}
	nC = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, J, fV)
	a = m.M
	E = nC
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	if E != 0 {
		goto cA
	}
	aj = 0
	iJ = J
	iK = 400
	iL = aj
	iM = aj
	iN = aj
	iO = aj
	iP = aj
	iQ = aj
	iR = aj
	iS = aj
	goto ax
cw:
	nP = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[2])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if gp == 0 {
		goto cB
	}
	nR = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l1, gn)
	a = m.M
	c6 = nR
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c6
	ev = 401
	if c6 == 0 {
		az = ev
		aA = bO
		goto b
	}
	nT = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[15])))
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if gr == 0 {
		goto cD
	}
	nV = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l1, gq)
	a = m.M
	c7 = nV
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	if c7 == 0 {
		az = ev
		aA = bO
		goto b
	}
	n = 0
	c8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c8 == n {
		aG = ev
		W = bO
		X = n
		Y = n
		Z = n
		aa = n
		ab = n
		ac = n
		ad = n
		ae = n
		af = n
		ag = n
		ah = n
		ai = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = c6
	aH = c8
	aI = b
	goto e
cx:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cF
	}
	nx = m.G11
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fT, ny)
	a = m.M
	if nz == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fU = Fn1378(m, es)
	a = m.M
	if fU == 0 {
		goto ad
	}
	J = fU
	goto aB
cy:
	nD = m.Env.PyObject_GetAttr(m, J, fV)
	a = m.M
	E = nD
	goto cz
cA:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aC
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	nE = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[2])))
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if f0 == 0 {
		goto cG
	}
	nG = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, l1, fZ)
	a = m.M
	aK = nG
cH:
	if aK != 0 {
		goto cI
	}
	D = 400
	goto a
cG:
	nH = m.Env.PyObject_GetAttr(m, l1, fZ)
	a = m.M
	aK = nH
	goto cH
cI:
	nI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nJ = m.G43
	if nI == nJ {
		goto cJ
	}
	f5 = -2147483648
	f6 = b + 148
	bQ = E
	aL = 0
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	nK = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	if ak == 0 {
		gi = aK
		gj = aL
		goto cL
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f7 + 1
cM:
	c4 = m.Env.PyObject_Vectorcall(m, bQ, f6, f5, ak)
	a = m.M
	if aL == 0 {
		goto P
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto P
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	ga = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ga {
		goto aD
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gb
	if gb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aD:
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto aE
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aF:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gh
	if c4 != 0 {
		goto cN
	}
	gi = ge
	gj = gh
cL:
	r = 0
	cm = gi
	cn = 400
	co = r
	cp = r
	cq = r
	aF = gj
	cr = r
	cs = r
	ct = r
	cu = r
	cv = r
	cw = r
	cx = r
	cy = r
	cz = r
	goto l
cJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f2 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = f2 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f3 {
		goto aG
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	if f4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	f5 = 1
	f6 = b + 144
	bQ = c3
	aL = et
	goto cK
cN:
	nL = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[15])))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gl == 0 {
		goto cQ
	}
	nN = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l1, gk)
	a = m.M
	c5 = nN
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	gm = 400
	eu = 0
	if c5 == eu {
		aB = c4
		aC = gm
		aD = eu
		goto c
	}
	bR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	if bR == 0 {
		aB = c4
		aC = gm
		aD = eu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = c4
	aH = bR
	aI = b
	goto e
cQ:
	nO = m.Env.PyObject_GetAttr(m, l1, gk)
	a = m.M
	c5 = nO
	goto cR
cB:
	nS = m.Env.PyObject_GetAttr(m, l1, gn)
	a = m.M
	c6 = nS
	goto cC
cD:
	nW = m.Env.PyObject_GetAttr(m, l1, gq)
	a = m.M
	c7 = nW
	goto cE
O:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gz
	gA = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[0])))
	ez = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[16])))
	n5 = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, n4, ez, n5)
	a = m.M
	if bU == gz {
		goto cS
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gB + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	al = bU
cU:
	n9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oa = m.G43
	if n9 == oa {
		goto cV
	}
	gI = b + 148
	bV = al
	gJ = -2147483647
	bB = 0
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	eB = Fn1367(m, bV, gI, gJ)
	a = m.M
	if bB == 0 {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Q:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gN {
		goto aH
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gO
	if gO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if eB != 0 {
		goto cX
	}
	gP = gM
cY:
	bm = 403
	bn = gP
	bo = 0
	goto f
aI:
	gw = l1 + 4
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < ey {
		goto aJ
	}
	gy = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gy
	if gy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	if gx == bT {
		goto O
	}
	am = gw
	goto ay
ck:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cZ
	}
	n0 = m.G11
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, gv, n1)
	a = m.M
	if n2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	ex = Fn1378(m, ew)
	a = m.M
	if ex == 0 {
		goto af
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	bT = ex
	ey = n3
	goto aI
cl:
	gu = gt + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gu
	bT = bS
	ey = gu
	goto aI
aJ:
	if gx != bT {
		am = gw
		goto ay
	}
	goto O
cX:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	if bW != 0 {
		goto c0
	}
	aB = eB
	aC = 403
	aD = 0
	goto c
cS:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto aK
	}
	n6 = m.G11
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gC, n7)
	a = m.M
	if n8 != 0 {
		goto c1
	}
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	gP = gD
	goto cY
aK:
	eA = Fn1378(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	if eA != 0 {
		al = eA
		goto cU
	}
	D = 403
	goto a
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cV:
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gE + 1
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gF + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	gG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gG {
		goto aL
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gH
	if gH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	gI = b + 144
	bV = da
	gJ = 2
	bB = c9
	goto cW
c0:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = eB
	ob = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < gQ {
		goto c4
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gQ + 1
c4:
	od = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = od
	aH = bW
	aI = b
	goto e
cm:
	oh = m.Env.PyObject_GetAttr(m, l0, gR)
	a = m.M
	K = oh
	goto cn
co:
	ol = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = ol
	goto cp
cq:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto aM
	}
	oo = m.G11
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, g0, op)
	a = m.M
	if oq != 0 {
		goto c5
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	aB = F
	aC = 407
	aD = g1
	goto c
aM:
	eE = Fn1378(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	if eE != 0 {
		aM = eE
		goto cs
	}
	aB = F
	aC = 407
	aD = 0
	goto c
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
ct:
	ou = m.Env.PyObject_GetAttr(m, aM, g2)
	a = m.M
	aN = ou
	goto cu
cv:
	g5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g5 {
		goto aN
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g6
	if g6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aN:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eF
	g7 = Fn1510(m, F, aN)
	a = m.M
	if g7 < eF {
		aB = F
		aC = g4
		aD = eF
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g8 {
		goto aO
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g9
	if g9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto aP
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hb
	if hb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ov = m.G5
	if l1 == ov {
		goto q
	}
	if g7 != 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(am)))
	hc = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hc {
		p = eG
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hc + 1
	ow = *(*int32)(unsafe.Add(a, uint32(am)))
	p = ow
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	aO = 409
	ox = m.G17
	L = m.Env.PyObject_RichCompare(m, p, ox, int32(2))
	a = m.M
	if L == 0 {
		D = aO
		goto a
	}
	oy = m.G31
	if L == oy {
		goto aQ
	}
	oz = m.G30
	if L == oz {
		goto aQ
	}
	oA = m.G5
	if L != oA {
		goto c7
	}
aQ:
	oB = m.G31
	eH = base.B2i32(L == oB)
c8:
	hd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hd {
		goto aR
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = he
	if he != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	eI = 0
	if eH < eI {
		az = aO
		aA = eI
		goto b
	}
	if eH != 0 {
		goto r
	}
	oD = m.G36
	N = m.Env.PyObject_RichCompare(m, p, oD, int32(2))
	a = m.M
	if N == 0 {
		az = aO
		aA = eI
		goto b
	}
	oE = m.G31
	if N == oE {
		goto aS
	}
	oF = m.G30
	if N == oF {
		goto aS
	}
	oG = m.G5
	if N != oG {
		goto c9
	}
aS:
	oH = m.G31
	eJ = base.B2i32(N == oH)
da:
	hf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hf {
		goto aT
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hg
	if hg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	hh = 0
	if eJ < hh {
		az = aO
		aA = hh
		goto b
	}
	if eJ != 0 {
		goto r
	}
	hi = 0
	oJ = m.G35
	oK = m.Env.PyObject_RichCompare(m, p, oJ, int32(2))
	a = m.M
	hj = Fn1530(m, oK)
	a = m.M
	if hj < hi {
		az = aO
		aA = hi
		goto b
	}
	if hj != 0 {
		goto r
	}
	hk = 0
	oL = m.G59
	oM = m.Env.PyObject_RichCompare(m, p, oL, int32(2))
	a = m.M
	hl = Fn1530(m, oM)
	a = m.M
	if hk <= hl {
		goto db
	}
	hm = 0
	hy = aO
	hz = hm
	hA = hm
	hB = hk
dc:
	eg = hy
	eh = hz
	ei = hA
	ej = 0
	ek = hB
	goto m
dd:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[17])))
	k = Fn1524(m, l1, eN, oW, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto de
	}
	eg = 416
	eh = c
	ei = e
	ej = f
	ek = eN
	goto m
df:
	hv = 0
	e = m.Env.PyList_New(m, hv)
	a = m.M
	if e != 0 {
		goto dg
	}
	hw = 0
	eg = 414
	eh = c
	ei = hw
	ej = hv
	ek = hw
	goto m
q:
	hs = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[0])))
	eK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[8])))
	oR = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, oQ, eK, oR)
	a = m.M
	if bY == 0 {
		goto dh
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ht {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ht + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	a4 = bY
	goto ai
c7:
	oC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	eH = oC
	goto c8
r:
	hq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto q
c9:
	oI = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	eJ = oI
	goto da
db:
	if hl != 0 {
		goto r
	}
	j = 0
	oN = m.G52
	oO = m.Env.PyObject_RichCompare(m, p, oN, int32(2))
	a = m.M
	hn = Fn1530(m, oO)
	a = m.M
	if hn < j {
		aG = aO
		W = j
		X = j
		Y = j
		Z = j
		aa = j
		ab = j
		ac = j
		ad = j
		ae = j
		af = j
		ag = j
		ah = j
		ai = j
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto aV
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if hn != 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	oP = m.G9
	if db != oP {
		goto b6
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto df
	}
	D = 413
	goto a
dh:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto aW
	}
	oS = m.G11
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, hu, oT)
	a = m.M
	if oU != 0 {
		goto dj
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eL
	bm = 411
	bn = eL
	bo = eL
	goto f
aW:
	eM = Fn1378(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	if eM != 0 {
		a4 = eM
		goto ai
	}
	D = 411
	goto a
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dg:
	hx = 0
	f = m.Env.PyList_New(m, hx)
	a = m.M
	if f != 0 {
		goto dd
	}
	hy = 415
	hz = c
	hA = e
	hB = hx
	goto dc
de:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	an = aP
	ao = aP
	w = aP
	x = aP
	l = aP
dk:
	eO = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oZ = Fn1514(m, k, oX, b+164, b+172, b+168, oY)
	a = m.M
	switch oZ + 1 {
	case 0:
		bM = k
		d3 = 416
		d4 = c
		d5 = e
		d6 = f
		d7 = an
		d8 = ao
		d9 = w
		ea = x
		eb = l
		ec = eO
		ed = eO
		ee = eO
		ef = aP
		goto v
	case 1:
		goto dl
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn1344(m, an)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn1344(m, ao)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	dc = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[5])))
	g = m.Env.PyObject_VectorcallMethod(m, o1, b+144, int32(-2147483646), dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	Fn1344(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dc
	hD = 417
	if g == dc {
		goto L
	}
	hE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o2 = m.G21
	if hE == o2 {
		goto dn
	}
	o3 = m.G20
	if hE != o3 {
		goto do
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hF != 2 {
		b0 = hF
		goto aX
	}
	hG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hH {
		hI = hG
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hH + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hI = o4
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	eP = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if hJ <= 1073741823 {
		eS = eP
		hP = hJ
		hQ = bZ
		goto aY
	}
	eT = eP
	eU = bZ
aZ:
	hR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hR {
		goto a0
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hS
	if hS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	y = eT
	Q = eU
R:
	Fn1344(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn1344(m, x)
	a = m.M
	pg = m.G5
	if y == pg {
		goto a1
	}
	b3 = Fn1554(m, c, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	if b3 != 0 {
		goto dq
	}
	a2 = 419
	a3 = 0
	goto g
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto a2
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[8])))
	ap = Fn1362(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	e8 = 425
	if ap == df {
		cB = e8
		cC = c
		cD = e
		cE = f
		cF = an
		cG = ao
		cH = w
		cI = x
		cJ = l
		cK = df
		goto j
	}
	pC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[18])))
	pD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iA == 0 {
		goto dr
	}
	pE = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, ap, iz)
	a = m.M
	R = pE
ds:
	if R == 0 {
		cB = e8
		cC = c
		cD = e
		cE = f
		cF = an
		cG = ao
		cH = w
		cI = x
		cJ = l
		cK = df
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iB {
		goto a3
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iC
	if iC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pH = m.G43
	if pG == pH {
		goto dt
	}
	dg = -2147483646
	aR = R
	dh = 0
	di = b + 148
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dh
	fb = Fn1367(m, aR, di, dg)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn1344(m, pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iH {
		goto a4
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iI
	if iI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	if fb != 0 {
		goto du
	}
	cB = e8
	cC = c
	cD = e
	cE = f
	cF = an
	cG = ao
	cH = w
	cI = x
	cJ = l
	cK = 0
	goto j
dv:
	e7 = 0
	dP = de
	dQ = k
	dR = iw
	dS = c
	dT = e
	dU = f
	dV = bE
	dW = O
	dX = P
	dY = e7
	dZ = e7
	d0 = e7
	d1 = bD
	d2 = Q
	goto Y
do:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		goto L
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto a5
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eV
	pc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	bC = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	if bC == eV {
		hV = eV
		goto dw
	}
	b2 = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if b2 != 0 {
		goto dx
	}
	hV = 1
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hW {
		goto a6
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hX
	if hX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	eX = 0
	pd = Fn1525(m)
	a = m.M
	if pd == eX {
		goto b3
	}
	dx = eX
	goto n
aY:
	*(*int32)(unsafe.Add(a, uint32(eS))) = hP + 1
	eT = eS
	eU = hQ
	goto aZ
dy:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	hN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hN + 1
dz:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741824 <= hO {
		eT = eR
		eU = b1
		goto aZ
	}
	eS = eR
	hP = hO
	hQ = b1
	goto aY
aX:
	if b0 < 3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	o5 = m.G1
	o6 = m.G25
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, o5+98363, b+48)
	a = m.M
	goto L
dn:
	hK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hK == 2 {
		goto dy
	}
	b0 = hK
	goto aX
dA:
	eQ = 0
	if b0 < eQ {
		dx = eQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	hL = m.G1
	if b0 == 1 {
		goto dB
	}
	hM = 24710
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL + hM
	o9 = m.G25
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, hL+49421, b+64)
	a = m.M
	dx = eQ
	goto n
dB:
	hM = 98896
	goto dC
dx:
	hY = 0
	pe = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pf = Fn1531(m, pe)
	a = m.M
	if !(hY <= pf) {
		eY = 0
		a6 = b2
		a7 = k
		a8 = 417
		a9 = c
		ba = e
		bb = f
		bc = s
		bd = w
		be = x
		bf = l
		bg = O
		bh = P
		bi = hY
		bj = eY
		bk = eY
		bl = eY
		goto k
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hZ {
		y = b2
		Q = bC
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h0
	if h0 != 0 {
		y = b2
		Q = bC
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = b2
	Q = bC
	goto R
a1:
	ph = Fn1550(m, e, Q)
	a = m.M
	if ph != -1 {
		goto dD
	}
	a2 = 420
	a3 = 0
	goto g
dq:
	h1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < h1 {
		goto a7
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h2
	if h2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a1
dD:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bD = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[5])))
	h = m.Env.PyObject_VectorcallMethod(m, pj, b+144, int32(-2147483646), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	Fn1344(m, l0)
	a = m.M
	b4 = 421
	if h == bD {
		a2 = b4
		a3 = bD
		goto g
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pk = m.G21
	if h4 == pk {
		goto dF
	}
	pl = m.G20
	if h4 != pl {
		goto dG
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h5 != 2 {
		b5 = h5
		goto a8
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < h7 {
		h8 = h6
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = h7 + 1
	pm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h8 = pm
dH:
	e0 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < h9 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = h9 + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	e3 = eZ
a9:
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ig {
		goto ba
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ih
	if ih != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bE = e3
T:
	Fn1344(m, l)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+172))
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto bb
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	py = m.G5
	if de == py {
		goto bc
	}
	b6 = Fn1554(m, c, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	if b6 != 0 {
		goto dJ
	}
	iw = 423
dK:
	goto dv
dG:
	t = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if t == 0 {
		a2 = b4
		a3 = bD
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ii {
		goto bd
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	if ij != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e4
	pu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(pu)+112))
	aQ = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aQ == e4 {
		il = e4
		goto dL
	}
	ik = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ik
	if ik != 0 {
		goto dM
	}
	il = 1
dL:
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
be:
	io = 0
	pv = Fn1525(m)
	a = m.M
	if pv == io {
		goto b0
	}
	goto am
dN:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	id = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < id {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = id + 1
dO:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	ie = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ie {
		e3 = dd
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = ie + 1
	e3 = dd
	goto a9
a8:
	if b5 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	pn = m.G1
	po = m.G25
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+98363, b)
	a = m.M
	a2 = b4
	a3 = bD
	goto g
dF:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ia == 2 {
		goto dN
	}
	b5 = ia
	goto a8
dP:
	e1 = 0
	if b5 < e1 {
		a2 = b4
		a3 = e1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	ib = m.G1
	if b5 == 1 {
		goto dQ
	}
	ic = 24710
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ib + ic
	pr = m.G25
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_Format(m, ps, ib+49421, b+16)
	a = m.M
	a2 = b4
	a3 = e1
	goto g
dQ:
	ic = 98896
	goto dR
dM:
	ip = 0
	pw = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	px = Fn1531(m, pw)
	a = m.M
	if !(ip <= px) {
		e6 = 0
		a6 = aQ
		a7 = k
		a8 = 421
		a9 = c
		ba = e
		bb = f
		bc = t
		bd = Q
		be = y
		bf = l
		bg = O
		bh = P
		bi = ip
		bj = e6
		bk = e6
		bl = e6
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iq {
		bE = aQ
		goto T
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ir
	if ir != 0 {
		bE = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bE = aQ
	goto T
bc:
	pz = Fn1550(m, f, bE)
	a = m.M
	if pz != -1 {
		an = O
		ao = P
		w = Q
		x = de
		l = bE
		goto dk
	}
	iw = 424
	goto dK
dJ:
	iu = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iu {
		goto bf
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iv
	if iv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto bc
dr:
	pF = m.Env.PyObject_GetAttr(m, ap, iz)
	a = m.M
	R = pF
	goto ds
dt:
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iD {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iD + 1
dS:
	iE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iE {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = iE + 1
dT:
	e9 = 3
	fa = b + 144
	iF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iF {
		dg = e9
		aR = b7
		dh = bF
		di = fa
		goto S
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iG
	if iG != 0 {
		dg = e9
		aR = b7
		dh = bF
		di = fa
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dg = e9
	aR = b7
	dh = bF
	di = fa
	goto S
du:
	dj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dj != 0 {
		goto ci
	}
	iJ = fb
	iK = 425
	iL = c
	iM = e
	iN = f
	iO = an
	iP = ao
	iQ = w
	iR = x
	iS = l
	goto ax
b8:
	pW = m.Env.PyObject_GetAttr(m, l0, i3)
	a = m.M
	S = pW
	goto b9
p:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto dU
	}
	D = 427
	goto a
ar:
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto p
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto p
dU:
	fc = 0
	u = m.Env.PyList_New(m, fc)
	a = m.M
	if u == 0 {
		bm = 428
		bn = i
		bo = fc
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(am)))
	pT = m.G20
	if i7 == pT {
		goto dV
	}
	pU = m.G21
	if i7 != pU {
		goto dW
	}
dV:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i8 + 1
dX:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i9
	B = l1
	ff = i9
	goto an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	dk = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if dk == 0 {
		bG = 0
		cB = 429
		cC = i
		cD = fc
		cE = bG
		cF = bG
		cG = bG
		cH = bG
		cI = bG
		cJ = bG
		cK = u
		goto j
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(pV)+112))
	if ja != 0 {
		B = dk
		ff = ja
		goto an
	}
	aS = 0
	lM = dk
	lN = 429
	lO = i
	lP = aS
	lQ = aS
	lR = aS
	lS = aS
	lT = aS
	lU = aS
	lV = aS
	lW = u
	goto bD
cb:
	p4 = m.Env.PyObject_GetAttr(m, aq, jf)
	a = m.M
	G = p4
	goto cc
cd:
	dl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jj {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = jj + 1
dY:
	jk = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jk {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jk + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	jl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bg:
	dm = fd
	jn = b + 144
	jo = 1
	ca = dl
	goto ce
ch:
	dn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	jx = 0
	if dn == jx {
		goto N
	}
	p8 = m.Env.PyDict_SetItem(m, dn, aT, l1)
	a = m.M
	if p8 < 0 {
		goto N
	}
	cb = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
	if cb == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = fe
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	en = cb
	eo = b
	ep = aT
	goto bH
b4:
	jA = 98896
	goto b5
b1:
	jC = 98896
	goto b2
bh:
	kG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kG {
		goto bi
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kH
	if kH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bi:
	fz = 0
	q3 = Fn1525(m)
	a = m.M
	if q3 == fz {
		goto d0
	}
	ax = fz
	ay = 0
	goto h
bj:
	fy = 0
	kL = fy
	kM = kE
	kN = bJ
	kO = du
	kP = fy
	kQ = a1
	kR = fy
	goto bZ
d1:
	kE = 433
	goto bj
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jJ {
		goto bk
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jK
	if jK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto d2
	}
	bH = 0
	mB = 434
	mC = i
	mD = bH
	mE = bH
	mF = bH
	mG = bH
	mH = bH
	mI = T
	mJ = bH
	mK = u
	mL = as
	mM = U
	goto ab
bU:
	jH = m.T0[ff].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if jH != 0 {
		ds = jH
		goto bW
	}
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto o
	}
	qi = m.G22
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = Fn1397(m, jI, qj)
	a = m.M
	if qk != 0 {
		goto d3
	}
	aU = 0
	md = B
	me = 429
	mf = i
	mg = aU
	mh = aU
	mi = aU
	mj = T
	mk = aU
	ml = aU
	mm = aU
	mn = u
	mo = as
	mp = U
	mq = aU
	goto bF
ao:
	*(*int32)(unsafe.Add(a, uint32(fj))) = jG + 1
	fk = fj
	goto ap
bV:
	if jD <= cc {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B+16+cc<<2)))
	jF = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < jF {
		fk = fi
		goto ap
	}
	jG = jF
	fj = fi
	goto ao
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d2:
	jL = 434
	fl = 0
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[8])))
	at = Fn1362(m, qm)
	a = m.M
	if at == fl {
		a0 = fl
		goto i
	}
	qn = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[19])))
	qo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if jN == 0 {
		goto d4
	}
	qp = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, at, jM)
	a = m.M
	aV = qp
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	if aV == 0 {
		fs = at
		ft = fl
		goto U
	}
	jO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jO {
		goto bl
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jP
	if jP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bl:
	do = 0
	qr = m.G20
	qs = m.Env.PyDict_SetItem(m, I, qr, aV)
	a = m.M
	if qs < do {
		a0 = do
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jQ {
		goto bm
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jR
	if jR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bm:
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[8])))
	au = Fn1362(m, qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	if au == 0 {
		a0 = do
		goto i
	}
	qv = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[20])))
	qw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if jT == 0 {
		goto d6
	}
	qx = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, au, jS)
	a = m.M
	aW = qx
d7:
	if aW == 0 {
		a0 = do
		goto i
	}
	jU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bn:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fm
	qz = m.G21
	qA = m.Env.PyDict_SetItem(m, I, qz, aW)
	a = m.M
	if qA < fm {
		fs = aW
		ft = fm
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jW {
		goto bo
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jX
	if jX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bo:
	fn = 0
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[8])))
	av = Fn1362(m, qC)
	a = m.M
	if av == fn {
		a0 = fn
		goto i
	}
	qD = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[21])))
	qE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if jZ == 0 {
		goto d8
	}
	qF = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, av, jY)
	a = m.M
	aX = qF
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aX == 0 {
		fs = av
		ft = fn
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j0 {
		goto bp
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j1
	if j1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bp:
	fo = 0
	qH = m.G56
	qI = m.Env.PyDict_SetItem(m, I, qH, aX)
	a = m.M
	if qI < fo {
		a0 = fo
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < j2 {
		goto bq
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = j3
	if j3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bq:
	qJ = *(*int32)(unsafe.Add(a, uint32(am)))
	q = Fn1374(m, I, qJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	if q == 0 {
		a0 = fo
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j4 {
		goto br
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j5
	if j5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
br:
	j6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j6 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j6 + 1
ea:
	qK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qL = m.G43
	if qK == qL {
		goto eb
	}
	cf = 0
	aY = q
	dp = -2147483647
	dq = b + 148
V:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	fr = Fn1367(m, aY, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fr
	Fn1344(m, cf)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kb {
		goto bs
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kc
	if kc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bs:
	kd = 0
	if fr == kd {
		goto bt
	}
	dr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dr == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = fr
	ke = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ke {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ke + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(dr)+20)) = i
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	cL = dr
	cM = b
	cN = i
	cO = aw
	cP = aw
	cQ = aw
	cR = aw
	cS = aw
	cT = T
	cU = aw
	cV = u
	cW = as
	cX = U
	cY = aw
	cZ = q
	goto aa
i:
	cg = 0
	lY = I
	lZ = jL
	l2 = i
	l3 = a0
	l4 = cg
	l5 = cg
	l6 = T
	l7 = cg
	l8 = cg
	l9 = cg
	ma = u
	mb = as
	mc = U
	goto bE
d4:
	qq = m.Env.PyObject_GetAttr(m, at, jM)
	a = m.M
	aV = qq
	goto d5
U:
	aZ = 0
	a6 = I
	a7 = fs
	a8 = jL
	a9 = i
	ba = ft
	bb = aZ
	bc = aZ
	bd = aZ
	be = T
	bf = aZ
	bg = aZ
	bh = aZ
	bi = u
	bj = as
	bk = U
	bl = aZ
	goto k
d6:
	qy = m.Env.PyObject_GetAttr(m, au, jS)
	a = m.M
	aW = qy
	goto d7
d8:
	qG = m.Env.PyObject_GetAttr(m, av, jY)
	a = m.M
	aX = qG
	goto d9
eb:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < j7 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = j7 + 1
ed:
	j8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j8 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = j8 + 1
ee:
	fp = 2
	fq = b + 144
	j9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j9 {
		cf = ce
		aY = cd
		dp = fp
		dq = fq
		goto V
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ka
	if ka != 0 {
		cf = ce
		aY = cd
		dp = fp
		dq = fq
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cf = ce
	aY = cd
	dp = fp
	dq = fq
	goto V
bt:
	bI = 0
	aG = 435
	W = i
	X = kd
	Y = bI
	Z = bI
	aa = bI
	ab = bI
	ac = T
	ad = bI
	ae = u
	af = as
	ag = U
	ah = bI
	ai = q
	goto d
bY:
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G21
	if kg == qO {
		goto ef
	}
	qP = m.G20
	if kg != qP {
		goto eg
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kh != 2 {
		ch = kh
		goto bu
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kj {
		kk = ki
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = kj + 1
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kk = qQ
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	fu = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < kl {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = kl + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	cj = dt
bv:
	kr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kr {
		a1 = cj
		goto s
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ks
	if ks == 0 {
		kz = d
		kA = cj
		goto bw
	}
	a1 = cj
s:
	Fn1344(m, U)
	a = m.M
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kB
	du = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn1344(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kB
	q1 = m.G5
	if du == q1 {
		goto t
	}
	dv = Fn1554(m, i, du)
	a = m.M
	if dv != 0 {
		goto ej
	}
	kE = 432
	goto bj
bw:
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
	a1 = kA
	goto s
eg:
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ax = d
		ay = bJ
		goto h
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kt {
		goto bx
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ku
	if ku != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	qY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(qY)+112))
	bK = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	if bK != 0 {
		goto ek
	}
	kF = 0
	goto bh
el:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	kp = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kp {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kp + 1
em:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	kq = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kq {
		cj = ci
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kq + 1
	cj = ci
	goto bv
bu:
	if ch < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	qR = m.G1
	qS = m.G25
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, qR+98363, b+96)
	a = m.M
	ax = d
	ay = bJ
	goto h
ef:
	km = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if km == 2 {
		goto el
	}
	ch = km
	goto bu
en:
	fv = 0
	if ch < fv {
		ax = d
		ay = fv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	kn = m.G1
	if ch == 1 {
		goto eo
	}
	ko = 24710
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kn + ko
	qV = m.G25
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_Format(m, qW, kn+49421, b+112)
	a = m.M
	ax = d
	ay = fv
	goto h
eo:
	ko = 98896
	goto ep
ek:
	kv = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kv
	if kv == 0 {
		kF = 1
		goto bh
	}
	kw = 0
	qZ = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	q0 = Fn1531(m, qZ)
	a = m.M
	if !(kw <= q0) {
		ax = kw
		ay = v
		goto h
	}
	kx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kx {
		a1 = bK
		goto s
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ky
	if ky != 0 {
		a1 = bK
		goto s
	}
	kz = v
	kA = bK
	goto bw
t:
	q2 = Fn1550(m, u, a1)
	a = m.M
	if q2 != -1 {
		T = du
		as = ds
		U = a1
		goto bT
	}
	goto d1
ej:
	kC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kC {
		goto t
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = kD
	if kD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto t
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kF
	kI = m.G1
	if bK != 0 {
		goto eq
	}
	kJ = 24710
er:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kI + kJ
	q4 = m.G25
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, kI+49421, b+128)
	a = m.M
	ax = fz
	ay = 0
	goto h
eq:
	kJ = 98896
	goto er
bN:
	ra = m.Env.PyObject_GetAttr(m, a4, lg)
	a = m.M
	V = ra
	goto bO
bP:
	fC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ll {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = ll + 1
es:
	lm = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lm {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lm + 1
et:
	ln = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ln {
		goto by
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lo
	if lo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	a5 = fD
	lp = b + 144
	bL = fC
	lq = 1
	goto bQ
eu:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dy == 0 {
		D = li
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = lz
	rf = m.G5
	lC = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < lC {
		goto ev
	}
	rg = m.G5
	*(*int32)(unsafe.Add(a, uint32(rg))) = lC + 1
ev:
	rh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = rh
	aH = dy
	aI = b
	goto e
bR:
	lr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lr {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lr + 1
ew:
	re = m.Env.PyObject_Vectorcall(m, bL, lp, lq, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = re
	if a5 == 0 {
		goto W
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ls {
		goto W
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lt
	if lt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lu {
		goto bz
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = lv
	if lv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bz:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lx {
		goto bA
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ly
	if ly != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bA:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lz != 0 {
		goto eu
	}
	lA = 0
	lB = lw
	goto bS
}
func Fn6437(m *base.Module, l0 int32) int32 {
	a := m.M
	var iq, d, ir, cz, is, it, iu, cA, cB, bD, b2, cC, cD, cE, cF, cG int32
	var cH, b3, iv, iw, ix, iy, b4, b5, cI, iz, cJ, b6, iA, cK, iB, cL int32
	var cM, cN, cO, cP, cQ, cR, b7, z, a1, cS, cT, b8, iC, iD, aI, bE int32
	var al, iE, iF, cU, cV, iG, cW, cX, b9, a2, iH, iI, ca, bF, cb, cc int32
	var bG, bH, cd, ce, bI, cf, iJ, iK, cY, cZ, bJ, iL, bK, c0, c1, iM int32
	var c2, c3, cg, bL, c4, c5, c6, ch, ci, c7, c8, c9, da, db, cj, iN int32
	var iO, iP, dc, dd, iQ, a3, a4, de, df, dg, dh, di, iR, dj, iS, iT int32
	var iU, iV, dk, a5, dl, dm, dn, do, iW, iX, dp, iY, iZ, i0, i1, ck int32
	var i2, i3, i4, i5, cl, i6, i7, dq, i8, i9, ja, jb, jc, jd, je, K int32
	var jf, jg, bM, aJ, dr, ds, jh, ji, jj, dt, du, a6, jk, jl, aK, dv int32
	var jm, jn, jo, dw, dx, a7, jp, jq, aL, dy, jr, js, jt, dz, dA, bN int32
	var ju, jv, cm, jw, v, bO, dB, dC, dD, L, dE, aM, dF, jx, jy, jz int32
	var dG, dH, aN, dI, jA, jB, jC, dJ, dK, aO, dL, jD, jE, jF, dM, dN int32
	var aP, dO, jG, jH, jI, dP, dQ, dR, dS, a8, jJ, jK, jL, jM, w, bP int32
	var dT, dU, dV, am, jN, aQ, dW, dX, jO, jP, jQ, dY, dZ, aR, d0, jR int32
	var jS, jT, d1, d2, aS, d3, jU, jV, jW, d4, d5, aT, d6, jX, jY, jZ int32
	var d7, d8, d9, ea, B, j0, j1, j2, j3, j4, j5, j6, j7, aU, eb, ec int32
	var j8, j9, ka, ed, ee, kb, bQ, ef, eg, kc, kd, C, eh, ke, kf, ei int32
	var kg, kh, ki, kj, bR, ej, kk, kl, km, ek, el, kn, ko, aV, em, u int32
	var en, eo, ep, t, eq, er, es, y, et, a9, cn, eu, kp, kq, s, ev int32
	var kr, ks, ew, ex, ey, A, ez, ba, kt, ku, kv, kw, D, kx, ky, kz int32
	var kA, kB, eA, kC, kD, eB, eC, eD, eE, bb, kE, kF, kG, kH, E, kI int32
	var kJ, kK, kL, kM, eF, kN, kO, eG, eH, eI, kP, kQ, N, kR, eJ, eK int32
	var eL, eM, kS, kT, kU, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bc, kV int32
	var kW, kX, kY, an, kZ, eW, k0, k1, k2, eX, eY, eZ, bd, k3, k4, k5 int32
	var k6, ao, k7, e0, k8, k9, la, e1, e2, e3, be, lb, lc, ld, le, ap int32
	var lf, e4, lg, lh, li, e5, e6, e7, bf, lj, lk, ll, lm, aq, ln, e8 int32
	var lo, lp, lq, e9, fa, lr, ls, O, lt, fb, lu, fc, lv, lw, aW, fd int32
	var fe, aX, ff, fg, fh, fi, lx, ly, lz, fj, fk, co, bS, lA, fl, lB int32
	var lC, b, fm, c, n, fn, lD, lE, P, lF, fo, lG, fp, lH, lI, ar int32
	var fq, fr, fs, lJ, lK, lL, ft, fu, fv, lM, lN, Q, lO, fw, lP, fx int32
	var lQ, lR, as, fy, fz, fA, lS, lT, lU, fB, fC, fD, lV, lW, R, lX int32
	var fE, lY, fF, lZ, l1, at, fG, fH, fI, l2, l3, l4, fJ, fK, fL, l5 int32
	var l6, S, l7, fM, l8, fN, l9, ma, au, fO, fP, fQ, mb, mc, md, fR int32
	var fS, fT, me, mf, T, mg, fU, mh, fV, mi, mj, av, fW, fX, fY, mk int32
	var ml, mm, fZ, f0, f1, mn, mo, U, mp, f2, mq, f3, mr, ms, aw, f4 int32
	var f5, f6, mt, mu, mv, f7, f8, mw, mx, my, f9, mz, mA, ga, gb, gc int32
	var gd, bg, mB, mC, mD, mE, F, mF, mG, mH, cp, ge, gf, mI, mJ, mK int32
	var gg, gh, gi, bh, mL, mM, mN, mO, V, mP, mQ, mR, mS, gj, mT, mU int32
	var gk, gl, gm, gn, gp, bi, mV, mW, mX, mY, W, mZ, m0, m1, m2, gq int32
	var m3, m4, gr, gs, gt, gu, gv, bj, m5, m6, m7, m8, X, m9, na, nb int32
	var nc, gw, nd, ne, gx, gy, gz, gA, gB, bk, nf, ng, nh, ni, Y, nj int32
	var nk, nl, nm, gC, nn, no, gD, gE, gF, gG, gH, bl, np, nq, nr, ns int32
	var x, nt, bm, nu, nv, gI, nw, nx, gJ, ny, nz, nA, Z, nB, gK, nC int32
	var gL, nD, nE, cq, gM, gN, nF, nG, nH, nI, nJ, gO, nK, nL, gP, gQ int32
	var gR, gS, gT, bn, nM, nN, nO, nP, aY, nQ, cr, nR, nS, ax, gU, gV int32
	var nT, nU, nV, gW, nW, nX, gX, gY, gZ, g0, g1, bo, nY, nZ, n0, n1 int32
	var aZ, n2, cs, n3, n4, ay, g2, g3, n5, n6, n7, g4, n8, n9, g5, g6 int32
	var g7, g8, g9, bp, oa, ob, oc, od, aa, oe, of, og, oh, ha, oi, oj int32
	var hb, hc, hd, he, hf, bq, ok, ol, om, on, ab, oo, op, oq, or, hg int32
	var os, ot, hh, hi, hj, hk, hl, br, ou, ov, ow, ox, G, oy, oz, ct int32
	var hm, oA, oB, oC, hn, oD, oE, ho, hp, hq, hr, hs, bs, oF, oG, oH int32
	var oI, ac, oJ, oK, oL, oM, ht, oN, oO, hu, hv, hw, hx, hy, bt, oP int32
	var oQ, oR, oS, ad, oT, oU, oV, oW, hz, oX, oY, hA, hB, hC, hD, hE int32
	var bu, oZ, o0, o1, o2, ae, o3, o4, o5, o6, hF, o7, o8, hG, hH, hI int32
	var hJ, hK, bv, o9, pa, pb, pc, af, pd, pe, pf, pg, hL, ph, pi, hM int32
	var hN, hO, hP, hQ, pj, pk, pl, ag, pm, hR, hS, hT, hU, pn, po, pp int32
	var hV, hW, hX, hY, hZ, a0, h0, h1, pq, pr, ps, h2, h3, az, aA, aB int32
	var aC, aD, aE, aF, ah, ai, aj, ak, h4, H, I, J, cu, e, f, g int32
	var h, i, j, h5, h6, bT, bU, bV, bW, bX, h7, h8, bw, bx, by, bz int32
	var o, p, q, r, h9, ia, bA, bB, bC, bY, bZ, b0, ib, ic, aG, aH int32
	var id, ie, ig, pt, pu, pv, cv, cw, ih, ii, ij, ik, k, l, pw, il int32
	var px, py, cx, im, b1, pz, in, io, pA, pB, pC, pD, pE, pF, ip, cy int32
	var pG, pH, pI, pJ, pK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iz, kj, kx, ky, kI, kJ, kR, kZ, k7, lf, ln, mF, mG, mP, mZ, m9
	_, _, _, _, _, _, _, _, _, _, _, _ = nj, nt, nQ, n2, oe, oo, oy, oJ, oT, o3, pd, pm
	iq = m.G0
	d = iq - 272
	m.G0 = d
	ir = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[22])))
	if cz == 0 {
		goto aM
	}
	if cz != l0 {
		goto aN
	}
	cy = 0
o:
	m.G0 = d + 272
	return cy
aM:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
aO:
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[22]))) = l0
	bD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[23]))) = bD
	b2 = 0
	if bD != 0 {
		goto aP
	}
	k = b2
	l = 1
b:
	pw = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[22])))
	if il == 0 {
		goto aQ
	}
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[23])))
	if k^1|base.B2i32(py == 0) != 0 {
		b1 = il
		goto aR
	}
	cx = m.G1
	Fn6457(m, cx+19667, l, cx+2252)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[22])))
	if im == 0 {
		goto e
	}
	b1 = im
aR:
	pz = m.G1
	*(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[22]))) = 0
	in = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < in {
		goto e
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = io
	if io != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
e:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[22])))
	if pF != 0 {
		goto aS
	}
	ip = -1
aT:
	cy = ip
	goto o
aN:
	is = m.G1
	it = m.G6
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.Env.PyErr_SetString(m, iu, is+94377)
	a = m.M
	cy = -1
	goto o
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	cD = m.G1
	cE = m.Env.PyImport_AddModuleRef(m, cD+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[24]))) = cE
	if cE == 0 {
		k = b2
		l = 1
		goto b
	}
	cF = m.G1
	cG = m.Env.PyImport_AddModuleRef(m, cF+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25]))) = cG
	if cG == 0 {
		k = b2
		l = 1
		goto b
	}
	cH = 0
	b3 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[22])))
	iw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[24])))
	ix = m.Env.PyObject_SetAttrString(m, iv, b3+83040, iw)
	a = m.M
	if !(cH <= ix) {
		k = cH
		l = 1
		goto b
	}
	iy = m.G7
	b4 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if b4&-65536 == 51314688 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = int32(uint32(b4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = int32(uint32(b4)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 64424509443
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b5 + 19672
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b5 + 50801
	cI = d + 64
	iz = m.Env.PyOS_snprintf(m, cI, int32(200), b5+74492, d+32)
	a = m.M
	cJ = 1
	b6 = 0
	iA = m.Env.PyErr_WarnEx(m, b6, cI, cJ)
	a = m.M
	if iA < b6 {
		k = b6
		l = cJ
		goto b
	}
aV:
	cK = 0
	iB = m.G1
	cL = m.Env.PyTuple_New(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[26]))) = cL
	if cL == 0 {
		k = cK
		l = 1
		goto b
	}
	cM = 0
	cN = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, cN+98896, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[27]))) = cO
	if cO == 0 {
		k = cM
		l = 1
		goto b
	}
	cP = 0
	cQ = m.G1
	cR = m.Env.PyUnicode_FromStringAndSize(m, cQ+98896, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28]))) = cR
	if cR == 0 {
		k = cP
		l = 1
		goto b
	}
	b7 = 0
	z = m.Env.PyBytes_FromStringAndSize(m, b7, int32(2855))
	a = m.M
	if z == b7 {
		k = b7
		l = 1
		goto b
	}
	a1 = z + 16
	cS = 0
	cT = cS
	b8 = cS
aW:
	iC = m.G1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+437264+b8))))
	aI = cT
	bE = iD | 65280
	al = b8 + 1
aX:
	if bE&1 == 0 {
		goto aY
	}
	iE = m.G1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE+437264+al))))
	*(*uint8)(unsafe.Add(a, uint32(a1+aI))) = uint8(iF)
	cU = 1
	bG = aI + cU
	bH = al + cU
aZ:
	if 2855 <= uint32(bG) {
		goto a0
	}
	if bE&512 == 0 {
		cT = bG
		b8 = bH
		goto aW
	}
	aI = bG
	bE = int32(uint32(bE) >> 1)
	al = bH
	goto aX
a0:
	if bH != 2042 {
		goto a1
	}
	cd = 0
	ce = cd
	bI = cd
	cf = cd
a2:
	iJ = m.G1
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(iJ+436608+bI))))
	cY = iK & 511
	cZ = 0
	bJ = m.Env.PyUnicode_DecodeUTF8(m, a1+ce, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bJ
	if bJ == cZ {
		bK = bJ
		goto p
	}
	if uint32(cf) < 21 {
		bK = bJ
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bK = iL
p:
	if bK != 0 {
		goto a3
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c1
	if c1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	k = 0
	l = 1
	goto b
aY:
	cV = al + 2
	iG = m.G1
	cW = iG + 437264 + al
	cX = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	b9 = cX & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cW+1))))
	if cX <= -1 {
		goto a4
	}
	ca = cV
	bF = a2
	cb = b9
q:
	cc = bF + 3
	if cc == 0 {
		goto a5
	}
	base.MemoryCopy(m, a1+aI, a1+(aI-(cb+bF))+-3, cc)
a5:
	bG = cc + aI
	bH = ca
	goto aZ
a4:
	if !(base.I32_extend8_s(a2) < 0) {
		ca = cV
		bF = a2 & 31
		cb = a2<<2&384 + b9
		goto q
	}
	iH = m.G1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+437264+al+2))))
	ca = al + 3
	bF = iI
	cb = a2<<7&16256 + b9
	goto q
r:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = ij
	l = ik
	goto b
a1:
	pt = m.G1
	pu = m.G6
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	m.Env.PyErr_SetString(m, pv, pt+73750)
	a = m.M
	cv = 1
	cw = 0
	ih = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ih {
		k = cw
		l = cv
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ii
	if ii != 0 {
		k = cw
		l = cv
		goto b
	}
	ij = cw
	ik = cv
	goto r
a6:
	cg = c2
	bL = -84
a7:
	c4 = m.G1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+437168+bL+84))))
	c6 = m.Env.PyBytes_FromStringAndSize(m, a1+cg, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4+823572+bL+856))) = c6
	if c6 != 0 {
		goto a8
	}
	ch = 1
	ci = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		k = ci
		l = ch
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 == 0 {
		ij = ci
		ik = ch
		goto r
	}
	k = ci
	l = ch
	goto b
a3:
	iM = m.G1
	*(*int32)(unsafe.Add(a, uint32(iM+823572+bI+212))) = bK
	c2 = ce + cY
	c3 = cf + 1
	if c3 != 140 {
		ce = c2
		bI = bI + 4
		cf = c3
		goto a2
	}
	goto a6
a9:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	cj = 212
ba:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN+823572+cj)))
	iP = m.Env.PyObject_Hash(m, iO)
	a = m.M
	if iP == -1 {
		goto k
	}
	dc = cj + 4
	if dc != 856 {
		cj = dc
		goto ba
	}
	dd = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dd == 0 {
		goto j
	}
	iQ = m.G1
	a3 = m.Env.PyUnicode_FromStringAndSize(m, iQ+89535, int32(9))
	a = m.M
	if a3 == 0 {
		goto j
	}
	a4 = m.Env.PyObject_GetItem(m, dd, a3)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a4 == 0 {
		goto j
	}
	dg = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dh {
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = di
	if di != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	if dg == -1 {
		goto j
	}
	iR = m.G1
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[29]))) = dg
bb:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU != 0 {
		goto d
	}
	iV = m.G8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iV
	dk = 1
	a5 = m.Env.PyTuple_Pack(m, dk, d+16)
	a = m.M
	if a5 == 0 {
		goto bc
	}
	dl = m.G1
	dm = Fn6438(m, 0, dl+714592, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[30]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dn {
		dp = dm
		goto bd
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = do
	if do != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
be:
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[30])))
	dp = iX
bd:
	if dp != 0 {
		goto v
	}
bc:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto v
	}
	k = dk
	l = 1
	goto b
a8:
	c9 = bL + 4
	if c9 != 0 {
		cg = cg + c5
		bL = c9
		goto a7
	}
	goto a9
j:
	dj = 1
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[29]))) = dj
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto bb
	}
	k = dj
	l = 1
	goto b
d:
	ig = 1
	k = ig
	l = ig
	goto b
v:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ != 0 {
		goto d
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[31])))
	if i1 == 0 {
		goto bf
	}
	ck = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[22])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[32])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[33])))
	i5 = m.Env.PyObject_SetAttr(m, i2, i3, i4)
	a = m.M
	if i5 < 0 {
		goto d
	}
bf:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	i6 = m.G1
	i7 = m.Env.PyDict_GetItemString(m, cl, i6+19672)
	a = m.M
	if i7 != 0 {
		goto bg
	}
	dq = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[22])))
	i9 = m.Env.PyDict_SetItemString(m, cl, dq+19672, i8)
	a = m.M
	if i9 < 0 {
		goto d
	}
bg:
	ja = Fn6439(m)
	a = m.M
	if ja < 0 {
		goto d
	}
	jb = Fn6440(m)
	a = m.M
	if jb < 0 {
		goto d
	}
	jc = Fn6441(m)
	a = m.M
	if jc < 0 {
		goto d
	}
	jd = Fn6442(m)
	a = m.M
	if jd < 0 {
		goto d
	}
	je = Fn6443(m)
	a = m.M
	if je < 0 {
		goto d
	}
	K = 1
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[34])))
	bM = 0
	aJ = Fn6444(m, jg, bM, bM, bM, bM)
	a = m.M
	if aJ == 0 {
		k = K
		l = 3
		goto b
	}
	dr = 0
	ds = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[23])))
	ji = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[34])))
	jj = m.Env.PyDict_SetItem(m, jh, ji, aJ)
	a = m.M
	if dr <= jj {
		goto bh
	}
	H = aJ
	I = 3
	J = dr
f:
	cu = 0
	e = H
	f = I
	g = J
	h = cu
	i = cu
	j = cu
a:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if h == 0 {
		bw = f
		bx = g
		by = i
		bz = j
		goto l
	}
	bT = f
	bU = g
	bV = h
	bW = i
	bX = j
bi:
	h7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h7 {
		bw = bT
		bx = bU
		by = bW
		bz = bX
		goto l
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h8
	if h8 != 0 {
		bw = bT
		bx = bU
		by = bW
		bz = bX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bw = bT
	bx = bU
	by = bW
	bz = bX
l:
	if by == 0 {
		bA = bw
		bB = bx
		bC = bz
		goto m
	}
	o = bw
	p = bx
	q = by
	r = bz
c:
	h9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h9 {
		bA = o
		bB = p
		bC = r
		goto m
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ia
	if ia != 0 {
		bA = o
		bB = p
		bC = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bA = o
	bB = p
	bC = r
m:
	if bC == 0 {
		aG = bA
		aH = bB
		goto n
	}
	bY = bA
	bZ = bB
	b0 = bC
bj:
	ib = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ib {
		aG = bY
		aH = bZ
		goto n
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ic
	if ic != 0 {
		aG = bY
		aH = bZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aG = bY
	aH = bZ
n:
	if aH == 0 {
		k = K
		l = aG
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < id {
		k = K
		l = aG
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ie
	if ie != 0 {
		k = K
		l = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	k = K
	l = aG
	goto b
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	a6 = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[35])))
	aK = Fn6444(m, jl, a6, a6, a6, a6)
	a = m.M
	if aK == 0 {
		k = K
		l = 4
		goto b
	}
	dv = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[23])))
	jn = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[35])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aK)
	a = m.M
	if !(0 <= jo) {
		H = aK
		I = 4
		J = a6
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	a7 = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[36])))
	aL = Fn6444(m, jq, a7, a7, a7, a7)
	a = m.M
	if aL == 0 {
		k = K
		l = 5
		goto b
	}
	dy = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[23])))
	js = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[36])))
	jt = m.Env.PyDict_SetItem(m, jr, js, aL)
	a = m.M
	if !(0 <= jt) {
		H = aL
		I = 5
		J = a7
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dz {
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dA
	if dA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	bN = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ju
	pG = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = pG
	jv = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jv
	cm = 0
	jw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	v = Fn6444(m, jw, d+64, 4, cm, cm)
	a = m.M
	if v == 0 {
		k = K
		l = 8
		goto b
	}
	bO = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	dC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[40])))
	dD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[38])))
	L = 8
	dE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[37])))
	aM = Fn6445(m, v, dE)
	a = m.M
	if aM == 0 {
		H = v
		I = L
		J = cm
		goto f
	}
	dF = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[23])))
	jz = m.Env.PyDict_SetItem(m, jy, dE, aM)
	a = m.M
	if jz < dF {
		ah = v
		ai = L
		aj = dF
		ak = aM
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	aN = Fn6445(m, v, dD)
	a = m.M
	if aN == 0 {
		aE = v
		aF = L
		goto h
	}
	dI = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[23])))
	jC = m.Env.PyDict_SetItem(m, jB, dD, aN)
	a = m.M
	if jC < dI {
		ah = v
		ai = L
		aj = dI
		ak = aN
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	aO = Fn6445(m, v, dC)
	a = m.M
	if aO == 0 {
		aE = v
		aF = L
		goto h
	}
	dL = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[23])))
	jF = m.Env.PyDict_SetItem(m, jE, dC, aO)
	a = m.M
	if jF < dL {
		ah = v
		ai = L
		aj = dL
		ak = aO
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	aP = Fn6445(m, v, dB)
	a = m.M
	if aP == 0 {
		aE = v
		aF = L
		goto h
	}
	dO = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[23])))
	jI = m.Env.PyDict_SetItem(m, jH, dB, aP)
	a = m.M
	if jI < dO {
		ah = v
		ai = L
		aj = dO
		ak = aP
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dP {
		goto D
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dQ
	if dQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a8 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = jK
	pH = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = pH
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[45])))
	w = Fn6444(m, jL, d+64, 4, jM, 1)
	a = m.M
	if w != 0 {
		goto bk
	}
	k = 1
	l = 12
	goto b
g:
	h4 = 0
	e = ah
	f = ai
	g = aj
	h = ak
	i = h4
	j = h4
	goto a
h:
	H = aE
	I = aF
	J = 0
	goto f
bk:
	bP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[46])))
	dU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[43])))
	dV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[42])))
	am = 12
	jN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	aQ = Fn6445(m, w, jN)
	a = m.M
	if aQ == 0 {
		aE = w
		aF = am
		goto h
	}
	dW = 0
	dX = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
	jP = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[47])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aQ)
	a = m.M
	if !(dW <= jQ) {
		ah = w
		ai = 13
		aj = dW
		ak = aQ
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
F:
	aR = Fn6445(m, w, dV)
	a = m.M
	if aR == 0 {
		aE = w
		aF = am
		goto h
	}
	d0 = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[23])))
	jT = m.Env.PyDict_SetItem(m, jS, dV, aR)
	a = m.M
	if jT < d0 {
		ah = w
		ai = am
		aj = d0
		ak = aR
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	aS = Fn6445(m, w, dU)
	a = m.M
	if aS == 0 {
		aE = w
		aF = am
		goto h
	}
	d3 = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[23])))
	jW = m.Env.PyDict_SetItem(m, jV, dU, aS)
	a = m.M
	if jW < d3 {
		ah = w
		ai = am
		aj = d3
		ak = aS
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		goto H
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	aT = Fn6445(m, w, dT)
	a = m.M
	if aT == 0 {
		aE = w
		aF = am
		goto h
	}
	d6 = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[23])))
	jZ = m.Env.PyDict_SetItem(m, jY, dT, aT)
	a = m.M
	if jZ < d6 {
		ah = w
		ai = am
		aj = d6
		ak = aT
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	B = m.G1
	pI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = pI
	j0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j3
	pJ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = pJ
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j7
	pK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = pK
	aU = Fn6446(m, d+64, 14)
	a = m.M
	if aU == 0 {
		k = 1
		l = 18
		goto b
	}
	eb = 0
	ec = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[23])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
	ka = m.Env.PyDict_SetItem(m, j8, j9, aU)
	a = m.M
	if !(eb <= ka) {
		H = aU
		I = 18
		J = eb
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	kb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[53])))
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ef {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ef + 1
bl:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eg
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bQ
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[54])))
	C = m.Env.PyObject_VectorcallMethod(m, kd, d+64, int32(-2147483647), eg)
	a = m.M
	Fn6436(m, bQ)
	a = m.M
	if C == 0 {
		k = 1
		l = 33
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ke = m.G17
	if eh == ke {
		goto bm
	}
	kf = m.G5
	if C != kf {
		ei = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(eh)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = ei + 24846
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = kg
		kh = m.G10
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, ei+24481, d)
		a = m.M
		H = C
		I = 33
		J = 0
		goto f
	}
bm:
	bR = 0
	ej = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[23])))
	kl = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[55])))
	km = m.Env.PyDict_SetItem(m, kk, kl, C)
	a = m.M
	if !(bR <= km) {
		H = C
		I = 27
		J = bR
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto L
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[37])))
	aV = Fn6447(m, ko)
	a = m.M
	if aV == 0 {
		k = 1
		l = 35
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	em = 35
	u = m.Env.PyTuple_FromArray(m, d+64, int32(1))
	a = m.M
	if u == 0 {
		H = aV
		I = em
		J = bR
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ep + 1
bn:
	t = Fn6448(m, u)
	a = m.M
	if t == 0 {
		eq = 0
		e = u
		f = em
		g = bR
		h = u
		i = eq
		j = eq
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	y = Fn6449(m, t)
	a = m.M
	if y == 0 {
		et = 0
		bT = 35
		bU = et
		bV = u
		bW = t
		bX = et
		goto bi
	}
	a9 = 35
	cn = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[51])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[56])))
	kq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[57])))
	s = Fn6450(m, y, t, eu, eu, kp, kq)
	a = m.M
	if s != 0 {
		goto bo
	}
	az = y
	aA = a9
	aB = 0
	aC = u
	aD = t
i:
	e = az
	f = aA
	g = aB
	h = aC
	i = aD
	j = 0
	goto a
bo:
	if t == u {
		goto bp
	}
	ev = 0
	kr = m.G1
	ks = m.Env.PyDict_SetItemString(m, s, kr+83216, u)
	a = m.M
	if ks < ev {
		e = y
		f = a9
		g = ev
		h = u
		i = t
		j = s
		goto a
	}
bp:
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto O
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	ey = 0
	A = m.Env.PyList_New(m, ey)
	a = m.M
	if A == 0 {
		e = y
		f = a9
		g = ey
		h = 0
		i = t
		j = s
		goto a
	}
	ez = 0
	ba = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	ku = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	kv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	kw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59])))
	D = Fn6451(m, ba+714256, ez, kt, ku, kv, kw)
	a = m.M
	if D == 0 {
		e = y
		f = 41
		g = ez
		h = A
		i = t
		j = s
		goto a
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	ky = m.Env.PyList_Append(m, A, D)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kA = m.G9
	kB = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[60])))
	if kz != kA {
		goto bq
	}
	kC = m.Env.PyDict_SetItem(m, s, eA, D)
	a = m.M
	eB = kC
br:
	if 0 <= eB {
		goto bs
	}
	e = y
	f = 41
	g = D
	h = A
	i = t
	j = s
	goto a
bq:
	kD = m.Env.PyObject_SetItem(m, s, eA, D)
	a = m.M
	eB = kD
	goto br
bs:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto P
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	eE = 0
	bb = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[61])))
	kF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[56])))
	kG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	kH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[62])))
	E = Fn6451(m, bb+714272, eE, kE, kF, kG, kH)
	a = m.M
	if E == 0 {
		e = y
		f = 51
		g = eE
		h = A
		i = t
		j = s
		goto a
	}
	kI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kJ = m.Env.PyList_Append(m, A, E)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G9
	kM = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[63])))
	if kK != kL {
		goto bt
	}
	kN = m.Env.PyDict_SetItem(m, s, eF, E)
	a = m.M
	eG = kN
bu:
	if 0 <= eG {
		goto bv
	}
	e = y
	f = 51
	g = E
	h = A
	i = t
	j = s
	goto a
bt:
	kO = m.Env.PyObject_SetItem(m, s, eF, E)
	a = m.M
	eG = kO
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		goto Q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[51])))
	N = Fn6452(m, y, kQ, t, s)
	a = m.M
	if N == 0 {
		e = y
		f = a9
		g = 0
		h = A
		i = t
		j = s
		goto a
	}
	kR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Fn6453(m, A, N)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto R
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	eL = 0
	eM = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[23])))
	kT = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[51])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, N)
	a = m.M
	if kU < eL {
		e = y
		f = a9
		g = N
		h = eL
		i = t
		j = s
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	eP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eP {
		goto T
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eQ
	if eQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto U
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto V
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	eV = 0
	bc = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	kW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[56])))
	kX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	kY = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[64])))
	an = Fn6451(m, bc+714288, eV, kV, kW, kX, kY)
	a = m.M
	if an == 0 {
		k = 1
		l = 63
		goto b
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	eW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[23])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[41])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, an)
	a = m.M
	if !(0 <= k2) {
		o = 63
		p = eV
		q = an
		r = 0
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eX {
		goto W
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eY
	if eY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	eZ = 0
	bd = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[49])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	ao = Fn6451(m, bd+714304, eZ, k3, k4, k5, k6)
	a = m.M
	if ao == 0 {
		k = 1
		l = 69
		goto b
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	e0 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	k9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[49])))
	la = m.Env.PyDict_SetItem(m, k8, k9, ao)
	a = m.M
	if !(0 <= la) {
		o = 69
		p = eZ
		q = ao
		r = 0
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto X
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	e3 = 0
	be = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[48])))
	lc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	ld = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[23])))
	le = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[66])))
	ap = Fn6451(m, be+714320, e3, lb, lc, ld, le)
	a = m.M
	if ap == 0 {
		k = 1
		l = 81
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	e4 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[23])))
	lh = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[48])))
	li = m.Env.PyDict_SetItem(m, lg, lh, ap)
	a = m.M
	if !(0 <= li) {
		o = 81
		p = e3
		q = ap
		r = 0
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	e7 = 0
	bf = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[67])))
	lk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	ll = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	lm = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[68])))
	aq = Fn6451(m, bf+714336, e7, lj, lk, ll, lm)
	a = m.M
	if aq == 0 {
		k = 1
		l = 87
		goto b
	}
	ln = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	e8 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[23])))
	lp = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[67])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aq)
	a = m.M
	if !(0 <= lq) {
		o = 87
		p = e7
		q = aq
		r = 0
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[35])))
	O = Fn6447(m, ls)
	a = m.M
	if O == 0 {
		goto aa
	}
	lt = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[69])))
	lu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if fc == 0 {
		goto bw
	}
	lv = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, O, fb)
	a = m.M
	aW = lv
bx:
	if aW != 0 {
		goto by
	}
	bY = 94
	bZ = 0
	b0 = O
	goto bj
aa:
	k = 1
	l = 94
	goto b
bw:
	lw = m.Env.PyObject_GetAttr(m, O, fb)
	a = m.M
	aW = lw
	goto bx
by:
	fd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fd {
		goto ab
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fe
	if fe != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	aX = Fn6454(m, aW, d+68, -2147483648, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	if aX == 0 {
		goto aa
	}
	fh = 0
	fi = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[23])))
	ly = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[70])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aX)
	a = m.M
	if !(fh <= lz) {
		o = 94
		p = fh
		q = aX
		r = 0
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fj {
		goto ad
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fk
	if fk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	co = 0
	bS = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[26])))
	fl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[50])))
	lB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	lC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	b = Fn6450(m, co, lA, fl, fl, lB, lC)
	a = m.M
	if b == 0 {
		k = 1
		l = 96
		goto b
	}
	fm = 96
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		o = fm
		p = 0
		q = b
		r = co
		goto c
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		o = 110
		p = c
		q = b
		r = co
		goto c
	}
	fn = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[36])))
	P = Fn6447(m, lE)
	a = m.M
	if P == 0 {
		az = n
		aA = 110
		aB = c
		aC = fn
		aD = b
		goto i
	}
	lF = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[72])))
	lG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fp == 0 {
		goto bz
	}
	lH = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	ar = lH
bA:
	if ar != 0 {
		goto bB
	}
	e = n
	f = 110
	g = c
	h = fn
	i = b
	j = P
	goto a
bz:
	lI = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	ar = lI
	goto bA
bB:
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto ae
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	fs = 0
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[73])))
	lL = m.Env.PyDict_SetItem(m, n, ar, lK)
	a = m.M
	if !(fs <= lL) {
		e = n
		f = 110
		g = c
		h = ar
		i = b
		j = fs
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto af
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	fv = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[36])))
	Q = Fn6447(m, lN)
	a = m.M
	if Q == 0 {
		e = n
		f = 111
		g = c
		h = 0
		i = b
		j = fv
		goto a
	}
	lO = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[74])))
	lP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fx == 0 {
		goto bC
	}
	lQ = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, Q, fw)
	a = m.M
	as = lQ
bD:
	if as != 0 {
		goto bE
	}
	e = n
	f = 111
	g = c
	h = Q
	i = b
	j = fv
	goto a
bC:
	lR = m.Env.PyObject_GetAttr(m, Q, fw)
	a = m.M
	as = lR
	goto bD
bE:
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto ag
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	fA = 0
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[75])))
	lU = m.Env.PyDict_SetItem(m, n, as, lT)
	a = m.M
	if !(fA <= lU) {
		e = n
		f = 110
		g = c
		h = fA
		i = b
		j = as
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fB {
		goto ah
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fC
	if fC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	fD = 0
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[36])))
	R = Fn6447(m, lW)
	a = m.M
	if R == 0 {
		az = n
		aA = 112
		aB = c
		aC = fD
		aD = b
		goto i
	}
	lX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[76])))
	lY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if fF == 0 {
		goto bF
	}
	lZ = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, R, fE)
	a = m.M
	at = lZ
bG:
	if at != 0 {
		goto bH
	}
	e = n
	f = 112
	g = c
	h = fD
	i = b
	j = R
	goto a
bF:
	l1 = m.Env.PyObject_GetAttr(m, R, fE)
	a = m.M
	at = l1
	goto bG
bH:
	fG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	fI = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[77])))
	l4 = m.Env.PyDict_SetItem(m, n, at, l3)
	a = m.M
	if !(fI <= l4) {
		e = n
		f = 110
		g = c
		h = at
		i = b
		j = fI
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	fL = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[36])))
	S = Fn6447(m, l6)
	a = m.M
	if S == 0 {
		e = n
		f = 113
		g = c
		h = 0
		i = b
		j = fL
		goto a
	}
	l7 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[78])))
	l8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if fN == 0 {
		goto bI
	}
	l9 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, S, fM)
	a = m.M
	au = l9
bJ:
	if au != 0 {
		goto bK
	}
	e = n
	f = 113
	g = c
	h = S
	i = b
	j = fL
	goto a
bI:
	ma = m.Env.PyObject_GetAttr(m, S, fM)
	a = m.M
	au = ma
	goto bJ
bK:
	fO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	fQ = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[79])))
	md = m.Env.PyDict_SetItem(m, n, au, mc)
	a = m.M
	if !(fQ <= md) {
		e = n
		f = 110
		g = c
		h = fQ
		i = b
		j = au
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto al
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fS
	if fS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	fT = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[36])))
	T = Fn6447(m, mf)
	a = m.M
	if T == 0 {
		az = n
		aA = 114
		aB = c
		aC = fT
		aD = b
		goto i
	}
	mg = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[80])))
	mh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if fV == 0 {
		goto bL
	}
	mi = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, T, fU)
	a = m.M
	av = mi
bM:
	if av != 0 {
		goto bN
	}
	e = n
	f = 114
	g = c
	h = fT
	i = b
	j = T
	goto a
bL:
	mj = m.Env.PyObject_GetAttr(m, T, fU)
	a = m.M
	av = mj
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fW {
		goto am
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fX
	if fX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	fY = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[81])))
	mm = m.Env.PyDict_SetItem(m, n, av, ml)
	a = m.M
	if !(fY <= mm) {
		e = n
		f = 110
		g = c
		h = av
		i = b
		j = fY
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fZ {
		goto an
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f0
	if f0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	f1 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[36])))
	U = Fn6447(m, mo)
	a = m.M
	if U == 0 {
		e = n
		f = 115
		g = c
		h = 0
		i = b
		j = f1
		goto a
	}
	mp = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[82])))
	mq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if f3 == 0 {
		goto bO
	}
	mr = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, U, f2)
	a = m.M
	aw = mr
bP:
	if aw != 0 {
		goto bQ
	}
	e = n
	f = 115
	g = c
	h = U
	i = b
	j = f1
	goto a
bO:
	ms = m.Env.PyObject_GetAttr(m, U, f2)
	a = m.M
	aw = ms
	goto bP
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f4 {
		goto ao
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f5
	if f5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	f6 = 0
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[83])))
	mv = m.Env.PyDict_SetItem(m, n, aw, mu)
	a = m.M
	if !(f6 <= mv) {
		e = n
		f = 110
		g = c
		h = f6
		i = b
		j = aw
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f7 {
		goto ap
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f8
	if f8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mx = m.G9
	my = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[84])))
	if mw != mx {
		goto bR
	}
	mz = m.Env.PyDict_SetItem(m, b, f9, n)
	a = m.M
	ga = mz
bS:
	gb = 0
	if gb <= ga {
		goto bT
	}
	e = n
	f = 109
	g = c
	h = 0
	i = b
	j = gb
	goto a
bR:
	mA = m.Env.PyObject_SetItem(m, b, f9, n)
	a = m.M
	ga = mA
	goto bS
bT:
	gc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gc {
		goto aq
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gd
	if gd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	bg = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[85])))
	mC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[56])))
	mD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	mE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[86])))
	F = Fn6451(m, bg+714352, 1, mB, mC, mD, mE)
	a = m.M
	if F == 0 {
		o = 118
		p = c
		q = b
		r = 0
		goto c
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	mG = m.Env.PyList_Append(m, c, F)
	a = m.M
	mH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cp
	ge = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ge {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ge + 1
bU:
	gf = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[88])))
	mK = Fn6455(m, b, mJ, F)
	a = m.M
	if !(gf <= mK) {
		e = F
		f = 118
		g = c
		h = 0
		i = b
		j = gf
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gg {
		goto ar
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gh
	if gh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	gi = 0
	bh = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	mM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	mN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	mO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	V = Fn6451(m, bh+714368, gi, mL, mM, mN, mO)
	a = m.M
	if V == 0 {
		o = 145
		p = c
		q = b
		r = gi
		goto c
	}
	mP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mR = m.G9
	mS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[91])))
	if mQ != mR {
		goto bV
	}
	mT = m.Env.PyDict_SetItem(m, b, gj, V)
	a = m.M
	gk = mT
bW:
	gl = 0
	if gl <= gk {
		goto bX
	}
	e = V
	f = 145
	g = c
	h = 0
	i = b
	j = gl
	goto a
bV:
	mU = m.Env.PyObject_SetItem(m, b, gj, V)
	a = m.M
	gk = mU
	goto bW
bX:
	gm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gm {
		goto as
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gn
	if gn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	gp = 0
	bi = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	mW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	mX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[23])))
	mY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	W = Fn6451(m, bi+714384, gp, mV, mW, mX, mY)
	a = m.M
	if W == 0 {
		o = 148
		p = c
		q = b
		r = gp
		goto c
	}
	mZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m1 = m.G9
	m2 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[94])))
	if m0 != m1 {
		goto bY
	}
	m3 = m.Env.PyDict_SetItem(m, b, gq, W)
	a = m.M
	gr = m3
bZ:
	gs = 0
	if gs <= gr {
		goto b0
	}
	e = W
	f = 148
	g = c
	h = 0
	i = b
	j = gs
	goto a
bY:
	m4 = m.Env.PyObject_SetItem(m, b, gq, W)
	a = m.M
	gr = m4
	goto bZ
b0:
	gt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	gv = 0
	bj = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
	X = Fn6451(m, bj+714400, gv, m5, m6, m7, m8)
	a = m.M
	if X == 0 {
		o = 151
		p = c
		q = b
		r = gv
		goto c
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nb = m.G9
	nc = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[97])))
	if na != nb {
		goto b1
	}
	nd = m.Env.PyDict_SetItem(m, b, gw, X)
	a = m.M
	gx = nd
b2:
	gy = 0
	if gy <= gx {
		goto b3
	}
	e = X
	f = 151
	g = c
	h = 0
	i = b
	j = gy
	goto a
b1:
	ne = m.Env.PyObject_SetItem(m, b, gw, X)
	a = m.M
	gx = ne
	goto b2
b3:
	gz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gz {
		goto au
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gA
	if gA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	gB = 0
	bk = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[98])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[56])))
	nh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[23])))
	ni = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[99])))
	Y = Fn6451(m, bk+714416, gB, nf, ng, nh, ni)
	a = m.M
	if Y == 0 {
		o = 155
		p = c
		q = b
		r = gB
		goto c
	}
	nj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nl = m.G9
	nm = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[100])))
	if nk != nl {
		goto b4
	}
	nn = m.Env.PyDict_SetItem(m, b, gC, Y)
	a = m.M
	gD = nn
b5:
	gE = 0
	if gE <= gD {
		goto b6
	}
	e = Y
	f = 155
	g = c
	h = 0
	i = b
	j = gE
	goto a
b4:
	no = m.Env.PyObject_SetItem(m, b, gC, Y)
	a = m.M
	gD = no
	goto b5
b6:
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	gH = 0
	bl = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	nq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
	nr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	ns = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[102])))
	x = Fn6451(m, bl+714432, gH, np, nq, nr, ns)
	a = m.M
	if x == 0 {
		o = 160
		p = c
		q = b
		r = gH
		goto c
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bm = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[103])))
	gI = m.Env.PyObject_CallObject(m, nv, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = gI
	if gI == 0 {
		az = x
		aA = 160
		aB = c
		aC = bm
		aD = b
		goto i
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[38])))
	gJ = Fn6447(m, nx)
	a = m.M
	if gJ == 0 {
		az = x
		aA = 161
		aB = c
		aC = bm
		aD = b
		goto i
	}
	ny = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(ny)+8)) = gJ
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[36])))
	Z = Fn6447(m, nA)
	a = m.M
	if Z == 0 {
		az = x
		aA = 162
		aB = c
		aC = bm
		aD = b
		goto i
	}
	nB = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[104])))
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gL == 0 {
		goto b7
	}
	nD = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, Z, gK)
	a = m.M
	cq = nD
b8:
	if cq != 0 {
		goto b9
	}
	e = x
	f = 162
	g = c
	h = bm
	i = b
	j = Z
	goto a
b7:
	nE = m.Env.PyObject_GetAttr(m, Z, gK)
	a = m.M
	cq = nE
	goto b8
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gM {
		goto aw
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gN
	if gN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	nF = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(nF)+12)) = cq
	nG = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = nG + 3660
	nH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nI = m.G9
	nJ = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[105])))
	if nH != nI {
		goto ca
	}
	nK = m.Env.PyDict_SetItem(m, b, gO, x)
	a = m.M
	gP = nK
cb:
	gQ = 0
	if gQ <= gP {
		goto cc
	}
	e = x
	f = 160
	g = c
	h = 0
	i = b
	j = gQ
	goto a
ca:
	nL = m.Env.PyObject_SetItem(m, b, gO, x)
	a = m.M
	gP = nL
	goto cb
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gR {
		goto ax
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gS
	if gS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	gT = 0
	bn = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	aY = Fn6451(m, bn+714448, gT, nM, nN, nO, nP)
	a = m.M
	if aY == 0 {
		o = 172
		p = c
		q = b
		r = gT
		goto c
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aY
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cr
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[108])))
	ax = Fn6454(m, nS, d+68, -2147483647, cr)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gU {
		goto ay
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gV
	if gV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ay:
	if ax == 0 {
		o = 172
		p = c
		q = b
		r = cr
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[109])))
	if nT != nU {
		goto cd
	}
	nW = m.Env.PyDict_SetItem(m, b, gW, ax)
	a = m.M
	gX = nW
ce:
	gY = 0
	if gY <= gX {
		goto cf
	}
	e = ax
	f = 172
	g = c
	h = 0
	i = b
	j = gY
	goto a
cd:
	nX = m.Env.PyObject_SetItem(m, b, gW, ax)
	a = m.M
	gX = nX
	goto ce
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gZ {
		goto az
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g0
	if g0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	g1 = 0
	bo = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[110])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[23])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	aZ = Fn6451(m, bo+714464, g1, nY, nZ, n0, n1)
	a = m.M
	if aZ == 0 {
		o = 176
		p = c
		q = b
		r = g1
		goto c
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aZ
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cs
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[108])))
	ay = Fn6454(m, n4, d+68, -2147483647, cs)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g2 {
		goto aA
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g3
	if g3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aA:
	if ay == 0 {
		o = 176
		p = c
		q = b
		r = cs
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[112])))
	if n5 != n6 {
		goto cg
	}
	n8 = m.Env.PyDict_SetItem(m, b, g4, ay)
	a = m.M
	g5 = n8
ch:
	g6 = 0
	if g6 <= g5 {
		goto ci
	}
	e = ay
	f = 176
	g = c
	h = 0
	i = b
	j = g6
	goto a
cg:
	n9 = m.Env.PyObject_SetItem(m, b, g4, ay)
	a = m.M
	g5 = n9
	goto ch
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	g9 = 0
	bp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	ob = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56])))
	oc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[23])))
	od = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	aa = Fn6451(m, bp+714480, g9, oa, ob, oc, od)
	a = m.M
	if aa == 0 {
		o = 180
		p = c
		q = b
		r = g9
		goto c
	}
	oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	og = m.G9
	oh = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[115])))
	if of != og {
		goto cj
	}
	oi = m.Env.PyDict_SetItem(m, b, ha, aa)
	a = m.M
	hb = oi
ck:
	hc = 0
	if hc <= hb {
		goto cl
	}
	e = aa
	f = 180
	g = c
	h = 0
	i = b
	j = hc
	goto a
cj:
	oj = m.Env.PyObject_SetItem(m, b, ha, aa)
	a = m.M
	hb = oj
	goto ck
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	hf = 0
	bq = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[116])))
	ol = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[56])))
	om = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[23])))
	on = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	ab = Fn6451(m, bq+714496, hf, ok, ol, om, on)
	a = m.M
	if ab == 0 {
		o = 187
		p = c
		q = b
		r = hf
		goto c
	}
	oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oq = m.G9
	or = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[118])))
	if op != oq {
		goto cm
	}
	os = m.Env.PyDict_SetItem(m, b, hg, ab)
	a = m.M
	hh = os
cn:
	hi = 0
	if hi <= hh {
		goto co
	}
	e = ab
	f = 187
	g = c
	h = 0
	i = b
	j = hi
	goto a
cm:
	ot = m.Env.PyObject_SetItem(m, b, hg, ab)
	a = m.M
	hh = ot
	goto cn
co:
	hj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hj {
		goto aD
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hk
	if hk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	hl = 0
	br = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[119])))
	ov = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56])))
	ow = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[23])))
	ox = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
	G = Fn6451(m, br+714512, hl, ou, ov, ow, ox)
	a = m.M
	if G == 0 {
		o = 195
		p = c
		q = b
		r = hl
		goto c
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	oz = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = ct
	hm = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hm + 1
cp:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G9
	oC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[122])))
	if oA != oB {
		goto cq
	}
	oD = m.Env.PyDict_SetItem(m, b, hn, G)
	a = m.M
	ho = oD
cr:
	hp = 0
	if hp <= ho {
		goto cs
	}
	e = G
	f = 195
	g = c
	h = 0
	i = b
	j = hp
	goto a
cq:
	oE = m.Env.PyObject_SetItem(m, b, hn, G)
	a = m.M
	ho = oE
	goto cr
cs:
	hq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	hs = 0
	bs = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[123])))
	oG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[56])))
	oH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[23])))
	oI = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124])))
	ac = Fn6451(m, bs+714528, hs, oF, oG, oH, oI)
	a = m.M
	if ac == 0 {
		o = 203
		p = c
		q = b
		r = hs
		goto c
	}
	oJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oL = m.G9
	oM = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[125])))
	if oK != oL {
		goto ct
	}
	oN = m.Env.PyDict_SetItem(m, b, ht, ac)
	a = m.M
	hu = oN
cu:
	hv = 0
	if hv <= hu {
		goto cv
	}
	e = ac
	f = 203
	g = c
	h = 0
	i = b
	j = hv
	goto a
ct:
	oO = m.Env.PyObject_SetItem(m, b, ht, ac)
	a = m.M
	hu = oO
	goto cu
cv:
	hw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	hy = 0
	bt = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[126])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
	oR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[23])))
	oS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[127])))
	ad = Fn6451(m, bt+714544, hy, oP, oQ, oR, oS)
	a = m.M
	if ad == 0 {
		o = 225
		p = c
		q = b
		r = hy
		goto c
	}
	oT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oV = m.G9
	oW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[128])))
	if oU != oV {
		goto cw
	}
	oX = m.Env.PyDict_SetItem(m, b, hz, ad)
	a = m.M
	hA = oX
cx:
	hB = 0
	if hB <= hA {
		goto cy
	}
	e = ad
	f = 225
	g = c
	h = 0
	i = b
	j = hB
	goto a
cw:
	oY = m.Env.PyObject_SetItem(m, b, hz, ad)
	a = m.M
	hA = oY
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hC {
		goto aG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hD
	if hD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	hE = 0
	bu = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[23])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[130])))
	ae = Fn6451(m, bu+714560, hE, oZ, o0, o1, o2)
	a = m.M
	if ae == 0 {
		o = 231
		p = c
		q = b
		r = hE
		goto c
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o5 = m.G9
	o6 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[131])))
	if o4 != o5 {
		goto cz
	}
	o7 = m.Env.PyDict_SetItem(m, b, hF, ae)
	a = m.M
	hG = o7
cA:
	hH = 0
	if hH <= hG {
		goto cB
	}
	e = ae
	f = 231
	g = c
	h = 0
	i = b
	j = hH
	goto a
cz:
	o8 = m.Env.PyObject_SetItem(m, b, hF, ae)
	a = m.M
	hG = o8
	goto cA
cB:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hI {
		goto aH
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hJ
	if hJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aH:
	hK = 0
	bv = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[132])))
	pa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[56])))
	pb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[23])))
	pc = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[133])))
	af = Fn6451(m, bv+714576, hK, o9, pa, pb, pc)
	a = m.M
	if af == 0 {
		o = 246
		p = c
		q = b
		r = hK
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[134])))
	if pe != pf {
		goto cC
	}
	ph = m.Env.PyDict_SetItem(m, b, hL, af)
	a = m.M
	hM = ph
cD:
	hN = 0
	if hN <= hM {
		goto cE
	}
	e = af
	f = 246
	g = c
	h = 0
	i = b
	j = hN
	goto a
cC:
	pi = m.Env.PyObject_SetItem(m, b, hL, af)
	a = m.M
	hM = pi
	goto cD
cE:
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aI:
	hQ = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[26])))
	pk = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[50])))
	pl = m.G8
	ag = Fn6452(m, pl, pk, pj, b)
	a = m.M
	if ag == 0 {
		o = fm
		p = c
		q = b
		r = 0
		goto c
	}
	pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn6453(m, c, ag)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hR {
		goto aJ
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hS
	if hS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	hT = 0
	hU = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[23])))
	po = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[50])))
	pp = m.Env.PyDict_SetItem(m, pn, po, ag)
	a = m.M
	if !(hT <= pp) {
		hV = 0
		e = ag
		f = 96
		g = hT
		h = hV
		i = b
		j = hV
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hW {
		goto aK
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hX
	if hX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aK:
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto d
	}
	h0 = 0
	h1 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[23])))
	pr = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[135])))
	ps = m.Env.PyDict_SetItem(m, pq, pr, a0)
	a = m.M
	if !(h0 <= ps) {
		o = 1
		p = h0
		q = a0
		r = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h2 {
		goto e
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h3
	if h3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto e
aQ:
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA != 0 {
		goto e
	}
	pB = m.G1
	pC = m.G3
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	m.Env.PyErr_SetString(m, pD, pB+19667)
	a = m.M
	goto e
aS:
	ip = 0
	goto aT
}
func Fn8336(m *base.Module, l0 int32) int32 {
	a := m.M
	var dh, j8, b, di, dj, j9, b5, ka, aN, dk, dl, kb, kc, kd, dm, b6 int32
	var ab, ke, kf, br, b7, dn, do, dp, dq, aO, at, dr, ds, dt, c, du int32
	var dv, dw, dx, dy, b8, aP, kg, kh, ki, kj, dz, dA, dB, kk, dC, kl int32
	var dD, km, kn, q, aQ, am, dE, ko, b9, kp, aR, dF, dG, kq, kr, ks int32
	var dH, O, kt, dI, ku, dJ, kv, kw, F, dK, dL, kx, ky, bs, ca, dM int32
	var dN, dO, dP, dQ, au, aS, dR, kz, kA, G, dS, dT, dU, dV, cb, kB int32
	var kC, dW, bt, dX, kD, dY, kE, kF, kG, cc, bu, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aT, ac, kH, cd, an, kI, d7, ce, d8, cf, d9, kJ, ao int32
	var r, s, ea, eb, kK, cg, kL, aU, ec, ed, kM, kN, kO, ch, ci, cj int32
	var ad, kP, kQ, bv, bw, ee, ef, eg, eh, aV, ei, av, ej, j, ek, el int32
	var bx, em, en, eo, kR, kS, ep, eq, by, er, kT, es, bz, et, eu, aW int32
	var kU, kV, kW, kX, ck, ev, ew, kY, kZ, k0, cl, aX, ex, aY, ey, cm int32
	var cn, ez, eA, eB, t, eC, eD, co, k1, cp, ae, aZ, eE, eF, eG, eH int32
	var k2, eI, eJ, k3, k4, k5, k6, k7, eK, eL, k, af, eM, eN, k8, k9 int32
	var eO, bA, eP, la, eQ, lb, lc, ld, cq, bB, eR, eS, le, eT, lf, eU int32
	var lg, lh, z, bC, eV, cr, li, lj, A, eW, cs, eX, eY, eZ, e0, e1 int32
	var lk, ll, ap, e2, ct, e3, e4, e5, cu, lm, e6, ln, e7, lo, lp, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, a0, a1, cv, B, C int32
	var bD, fk, fl, fm, fn, bE, fo, fp, fq, fr, ag, cw, fs, aw, ft, ax int32
	var fu, P, g, fv, lq, cx, lr, a2, fw, fx, ls, lt, lu, fy, Q, lv int32
	var fz, lw, fA, lx, ly, h, fB, fC, fD, lz, lA, lB, lC, fE, lD, fF int32
	var cy, fG, cz, cA, fH, fI, cB, fJ, lE, a3, fK, cC, cD, fL, lF, fM int32
	var cE, ay, lG, lH, lI, bF, cF, fN, cG, fO, lJ, fP, cH, fQ, lK, fR int32
	var a4, cI, lL, bG, fS, fT, lM, lN, bH, fU, fV, fW, fX, fY, fZ, ah int32
	var cJ, f0, lO, f1, lP, lQ, i, f2, lR, cK, lS, a5, f3, f4, lT, lU int32
	var lV, f5, R, lW, f6, lX, f7, lY, lZ, D, f8, f9, l1, az, ga, l2 int32
	var l3, cL, ai, gb, gc, gd, ge, l4, l5, gf, l6, l7, l8, l9, ma, mb int32
	var cM, cN, gg, gh, gi, gj, gk, aA, a6, gl, H, gm, gn, gp, gq, gr int32
	var gs, mc, md, gt, bI, gu, me, gv, mf, mg, mh, gw, bJ, gx, gy, gz int32
	var gA, gB, gC, gD, bK, gE, gF, gG, bL, gH, gI, gJ, bM, gK, gL, gM int32
	var bN, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, I, n, mi, mj int32
	var mk, ml, gY, gZ, cO, g0, d, o, mm, mn, mo, mp, g1, g2, g3, mq int32
	var g4, mr, g5, ms, mt, cP, a7, aq, g6, g7, mu, cQ, mv, a8, g8, g9 int32
	var mw, mx, my, ha, S, mz, hb, mA, hc, mB, mC, T, hd, he, hf, mD int32
	var mE, bO, cR, hg, hh, hi, hj, hk, a9, hl, hm, mF, mG, mH, bP, hn int32
	var ho, hp, hq, U, J, mI, mJ, hr, bQ, hs, mK, ht, mL, mM, mN, cS int32
	var bR, hu, hv, hw, hx, hy, hz, aB, aC, bS, hA, mO, cT, mP, ba, hB int32
	var hC, mQ, mR, mS, hD, cU, bb, bT, hE, hF, hG, hH, hI, hJ, hK, mT int32
	var cV, mU, bc, hL, hM, mV, mW, mX, hN, K, cW, cX, cY, hO, mY, mZ int32
	var m0, bU, cZ, hP, hQ, hR, hS, hT, hU, bd, hV, m1, m2, m3, bV, hW int32
	var hX, c0, hY, hZ, h0, h1, c1, V, m4, m5, h2, bW, h3, m6, h4, m7 int32
	var m8, m9, h5, bX, h6, h7, h8, h9, ia, ib, ic, id, ie, na, nb, nc int32
	var nd, ne, ig, nf, ng, c2, ih, ii, ij, nh, c3, ni, be, ik, il, nj int32
	var nk, nl, im, c4, in, io, aj, nm, nn, bY, c5, ip, iq, ir, is, it int32
	var bf, aD, iu, l, iv, iw, ix, iy, bg, ak, iz, no, np, iA, iB, bh int32
	var iC, nq, iD, c6, iE, iF, bi, nr, ns, nt, nu, c7, iG, iH, nv, nw int32
	var nx, bj, iI, c8, iJ, iK, iL, c9, bk, bl, iM, u, iN, iO, da, ny int32
	var db, aE, bm, iP, iQ, iR, dc, nz, iS, iT, nA, nB, nC, iU, nD, nE int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, p, bn, W, i5, i6, i7 int32
	var i8, i9, nF, nG, ja, bZ, jb, nH, jc, nI, nJ, nK, jd, b0, je, jf int32
	var jg, jh, dd, e, f, ji, jj, jk, jl, jm, jn, de, jo, df, dg, jp int32
	var jq, jr, js, jt, aF, aG, aH, aI, aJ, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b1, jC, jD, jE, jF, jG, jH, ar, as, jI, jJ, jK, jL, jM, jN int32
	var L, v, w, E, x, N, X, y, b2, jO, jP, jQ, jR, b3, jS, jT int32
	var jU, jV, b4, jW, jX, jY, jZ, j0, j1, j2, nL, aK, aL, bo, bp, aM int32
	var j3, Y, Z, aa, j4, j5, al, bq, j6, j7 int32
	_, _, _, _, _, _, _, _, _ = kX, k0, k5, lN, l9, ne, nu, nx, nC
	dh = 0
	j8 = m.G0
	b = j8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bA:
	dj = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[136])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[137])))
	ka = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b5, ka)
	a = m.M
	if aN == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = aN
bD:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kf = m.G43
	if ke == kf {
		goto bE
	}
	aO = ab
	at = 0
	dr = -2147483648
	ds = b + 124
bF:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	c = Fn7958(m, aO, ds, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if at == dt {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	if c != 0 {
		goto bG
	}
	b8 = dy
al:
	aP = 0
	L = l0
	v = aP
	w = b8
	E = aP
	x = aP
	N = aP
	X = 2794
	y = aP
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == 0 {
		goto v
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jO {
		goto v
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jP
	if jP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 == 0 {
		goto z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jW {
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jX
	if jX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jY {
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	if jZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	j2 = m.G1
	Fn7966(m, j2+35646, X, j2+1698)
	a = m.M
	if E != 0 {
		goto bH
	}
	Y = L
	Z = 0
	aa = N
g:
	if aa == 0 {
		al = Y
		bq = Z
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		al = Y
		bq = Z
		goto l
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		al = Y
		bq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	al = Y
	bq = Z
l:
	if al == 0 {
		goto C
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto C
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	m.G0 = b + 144
	return bq
m:
	if 1073741823 < bo {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	j3 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3
	if j3 != 0 {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kg = m.G31
	if l0 == kg {
		goto am
	}
	kh = m.G30
	if l0 == kh {
		goto am
	}
	ki = m.G5
	if l0 != ki {
		goto bI
	}
am:
	kj = m.G31
	dB = base.B2i32(l0 == kj)
bJ:
	if dB != 0 {
		goto bK
	}
	kk = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[138])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dD == 0 {
		goto bL
	}
	km = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	q = km
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	aQ = 0
	am = 2796
	if q == aQ {
		ar = aQ
		as = am
		goto d
	}
	dE = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[136])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	kp = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ko, b9, kp)
	a = m.M
	if aR == 0 {
		goto bN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		O = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF + 1
	O = aR
an:
	kt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[140])))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if dJ == 0 {
		goto bO
	}
	kv = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	F = kv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	if F != 0 {
		goto bQ
	}
	jJ = O
	jK = aQ
	jL = am
	jM = 0
bR:
	jN = 0
	L = l0
	v = jJ
	w = jK
	E = c
	x = jN
	N = jN
	X = jL
	y = jM
	goto b
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ao
	}
	kb = m.G11
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dl, kc)
	a = m.M
	if kd != 0 {
		goto bS
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	b8 = dm
	goto al
ao:
	b6 = Fn7969(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if b6 != 0 {
		ab = b6
		goto bD
	}
	b8 = 0
	goto al
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bE:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dn + 1
bT:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	aO = br
	at = b7
	dr = 1
	ds = b + 120
	goto bF
d:
	jI = 0
	jJ = jI
	jK = ar
	jL = as
	jM = jI
	goto bR
bI:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bJ
	}
	ar = dz
	as = 2795
	goto d
bK:
	aT = b + 124
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cd = kH
bV:
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto bW
	}
	kI = m.G5
	if an != kI {
		goto bX
	}
bW:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d7 != 0 {
		cd = d7
		goto bV
	}
	ce = 0
	ao = ce
	r = ce
	s = ce
bY:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[136])))
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[141])))
	kL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cg, kL)
	a = m.M
	if aU == ea {
		goto bZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ad = aU
b1:
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kQ = m.G43
	if kP == kQ {
		goto b2
	}
	aV = ad
	ei = -2147483647
	av = 0
	ej = aT
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	j = Fn7958(m, aV, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if av == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	if j == 0 {
		cl = bx
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G21
	if eo == kR {
		goto b4
	}
	kS = m.G20
	if eo != kS {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != 2 {
		aW = ep
		goto ar
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		es = eq
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = kT
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = et + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	cm = by
	cn = bz
as:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = cm
	af = cn
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eM {
		goto au
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	if eN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = m.G20
	if k8 != k9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eO <= bA {
		goto av
	}
	if bA <= eO>>1 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bA<<2))) = k
n:
	le = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[142])))
	lf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eU == 0 {
		goto ca
	}
	lg = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, k, eT)
	a = m.M
	z = lg
cb:
	bC = 2806
	if z != 0 {
		goto cc
	}
	a0 = 0
	a1 = bC
o:
	cv = 0
	ju = cv
	jv = a0
	jw = cv
	jx = k
	jy = a1
	jz = cv
	jA = af
cd:
	jB = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ao
	if b1 == 0 {
		goto G
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jC {
		goto G
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jD
	if jD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jE {
		goto H
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jF
	if jF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto I
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	L = jA
	v = ju
	w = jv
	E = c
	x = jw
	N = jx
	X = jy
	y = jz
	goto b
bL:
	kn = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	q = kn
	goto bM
bN:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ce
	}
	kq = m.G11
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, dG, kr)
	a = m.M
	if ks == 0 {
		ar = aQ
		as = am
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dH = Fn7969(m, b9)
	a = m.M
	if dH == 0 {
		ar = aQ
		as = am
		goto d
	}
	O = dH
	goto an
bO:
	kw = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	F = kw
	goto bP
bQ:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ky = m.G43
	if kx == ky {
		goto cf
	}
	dQ = b + 124
	au = 0
	aS = F
	dR = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kA
	G = Fn7958(m, aS, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if au == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	if G == cb {
		ar = cb
		as = am
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G20
	if kB != kC {
		goto ch
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dW <= bt {
		goto ay
	}
	if bt <= dW>>1 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + 1
	kD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(kD+bt<<2))) = G
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= 1073741823 {
		goto cj
	}
	al = l0
	bq = c
	goto l
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
ck:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dN + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	dQ = b + 120
	au = ca
	aS = bs
	dR = 2
	goto cg
ch:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, kG, b+120, int32(-2147483646), cc)
	a = m.M
	if bu == cc {
		ar = cc
		as = am
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto p
ay:
	dY = 0
	kE = m.Env.PyList_Append(m, q, G)
	a = m.M
	if kE < dY {
		ar = dY
		as = am
		goto d
	}
	goto p
cj:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aK = l0
	aL = c
	bo = d6
	bp = c
	aM = 0
	goto m
bX:
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d8 + 1
cm:
	cf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cn:
	kJ = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	r = cf
	s = kJ
	goto bY
f:
	ju = aF
	jv = aG
	jw = aH
	jx = 0
	jy = aI
	jz = aJ
	jA = l0
	goto cd
aC:
	aF = jq
	aG = jr
	aH = 0
	aI = js
	aJ = jt
	goto f
K:
	jp = 0
	jq = jp
	jr = df
	js = dg
	jt = jp
	goto aC
aD:
	df = 0
	dg = 2801
	goto K
L:
	jo = 0
	aF = jo
	aG = de
	aH = i
	aI = 2802
	aJ = jo
	goto f
e:
	mi = m.G31
	if n == mi {
		goto aE
	}
	mj = m.G30
	if n == mj {
		goto aE
	}
	mk = m.G5
	if n != mk {
		goto co
	}
aE:
	ml = m.G31
	g0 = base.B2i32(n == ml)
cp:
	if g0 == 0 {
		goto cq
	}
	d = n
	o = I
h:
	mm = m.G31
	if d == mm {
		goto aF
	}
	mn = m.G30
	if d == mn {
		goto aF
	}
	mo = m.G5
	if d != mo {
		goto cr
	}
aF:
	mp = m.G31
	g3 = base.B2i32(d == mp)
cs:
	if g3 == 0 {
		goto ct
	}
	mq = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[138])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if g5 == 0 {
		goto cu
	}
	ms = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	cP = ms
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	a7 = 0
	aq = 2810
	if cP == a7 {
		e = a7
		f = aq
		goto a
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g6
	g7 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[136])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[139])))
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cQ, mv)
	a = m.M
	if a8 == g6 {
		goto cw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g8 {
		S = a8
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g8 + 1
	S = a8
aG:
	mz = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[145])))
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if hc == 0 {
		goto cx
	}
	mB = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	T = mB
cy:
	if T != 0 {
		goto cz
	}
	hd = 0
	L = d
	v = S
	w = a7
	E = c
	x = hd
	N = o
	X = aq
	y = hd
	goto b
aH:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = gW
	n = gX
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD == 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fk {
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fl
	if fl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if C == 0 {
		goto P
	}
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		goto P
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ag != 0 {
		goto cA
	}
	fs = 0
	P = fs
	g = fs
Q:
	fv = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[136])))
	cx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[139])))
	lr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cx, lr)
	a = m.M
	if a2 == 0 {
		goto cB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		Q = a2
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw + 1
	Q = a2
aI:
	lv = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[146])))
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fA == 0 {
		goto cC
	}
	lx = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, Q, fz)
	a = m.M
	h = lx
cD:
	if h != 0 {
		goto cE
	}
	fB = 0
	jq = Q
	jr = fB
	js = 2801
	jt = fB
	goto aC
bZ:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aJ
	}
	kM = m.G11
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, ed, kN)
	a = m.M
	if kO != 0 {
		goto cF
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
	goto c
aJ:
	ci = Fn7969(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = 0
	if ci == cj {
		B = cj
		C = cj
		goto c
	}
	ad = ci
	goto b1
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ee {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee + 1
cG:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	aV = bw
	ei = 2
	av = bv
	ej = b + 120
	goto b3
b5:
	eB = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == eB {
		B = eB
		C = bx
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	k1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	ae = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ae == co {
		eE = co
		goto cI
	}
	aZ = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		goto cJ
	}
	eE = 1
cI:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	eH = 0
	k2 = Fn8220(m)
	a = m.M
	if k2 != 0 {
		B = eH
		C = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eI = m.G1
	if ae != 0 {
		goto cK
	}
	eJ = 24710
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI + eJ
	k3 = m.G25
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, eI+49421, b+112)
	a = m.M
	B = eH
	C = ae
	goto c
cM:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
cN:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		cm = aX
		cn = aY
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey + 1
	cm = aX
	cn = aY
	goto as
E:
	B = 0
	C = cl
	goto c
ar:
	if aW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	kU = m.G1
	kV = m.G25
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+98363, b+80)
	a = m.M
	B = 0
	C = bx
	goto c
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eu == 2 {
		goto cM
	}
	aW = eu
	goto ar
cO:
	ck = 0
	if aW < ck {
		cl = ck
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	ev = m.G1
	if aW == 1 {
		goto cP
	}
	ew = 24710
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev + ew
	kY = m.G25
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, ev+49421, b+96)
	a = m.M
	cl = ck
	goto E
cP:
	ew = 98896
	goto cQ
cJ:
	k6 = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k7 = Fn8223(m, k6, 2)
	a = m.M
	if 0 <= k7 {
		goto cR
	}
	B = t
	C = ae
	goto c
cK:
	eJ = 98896
	goto cL
cR:
	eK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eK {
		k = ae
		af = aZ
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eL
	if eL != 0 {
		k = ae
		af = aZ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = ae
	af = aZ
	goto F
aN:
	a0 = fj
	a1 = 2805
	goto o
b8:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cq = 0
	bB = m.Env.PyObject_VectorcallMethod(m, ld, b+120, int32(-2147483646), cq)
	a = m.M
	if bB == cq {
		fj = cq
		goto aN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto n
av:
	eQ = 0
	lb = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eQ <= lb {
		goto n
	}
	fj = eQ
	goto aN
ca:
	lh = m.Env.PyObject_GetAttr(m, k, eT)
	a = m.M
	z = lh
	goto cb
cc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eV + 1
cS:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	A = m.Env.PyObject_VectorcallMethod(m, lj, b+120, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto R
	}
	cs = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		eY = cs
		goto cT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
cT:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if A == 0 {
		a0 = cr
		a1 = bC
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e0 + 1
cU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ap = m.Env.PyObject_VectorcallMethod(m, ll, b+120, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e2 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
S:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if ap == cu {
		a0 = cu
		a1 = bC
		goto o
	}
	lm = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[149])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if e7 == 0 {
		goto cW
	}
	lo = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, c, e6, ap)
	a = m.M
	e8 = lo
cX:
	e9 = 0
	if e8 < e9 {
		a0 = e9
		a1 = bC
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if r == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	if s == 0 {
		I = k
		n = af
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		I = k
		n = af
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi == 0 {
		gW = k
		gX = af
		goto aH
	}
	I = k
	n = af
	goto e
cV:
	ct = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e4 = ct
cZ:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto S
cY:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3
	goto cZ
cW:
	lp = m.Env.PyObject_SetAttr(m, c, e6, ap)
	a = m.M
	e8 = lp
	goto cX
cA:
	aw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax == 0 {
		P = 0
		g = aw
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fu {
		P = ax
		g = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu + 1
	P = ax
	g = aw
	goto Q
cB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c1
	}
	ls = m.G11
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fx, lt)
	a = m.M
	if lu == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fy = Fn7969(m, cx)
	a = m.M
	if fy == 0 {
		goto aD
	}
	Q = fy
	goto aI
cC:
	ly = m.Env.PyObject_GetAttr(m, Q, fz)
	a = m.M
	h = ly
	goto cD
cE:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	if g == h {
		bG = 1
		goto V
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto W
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lB&64 == 0 {
		goto W
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lC)+84))
	if -1 < fE {
		goto aQ
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lD&64 == 0 {
		goto aQ
	}
	fF = 1
	if g == h {
		a3 = fF
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto c2
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fG {
		goto c3
	}
	fK = 0
c4:
	bG = fK
V:
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if ag == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if lM == P {
		goto aS
	}
	lN = m.Env.PyException_SetTraceback(m, ag, P)
	a = m.M
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ag
	if bH == 0 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if P == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	if bG != 0 {
		goto c5
	}
	df = ah
	dg = 2800
	goto K
W:
	lL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bG = lL
	goto V
aQ:
	if fE&67108864 == 0 {
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
aT:
	bG = cI
	goto V
i:
	fK = a3
	goto c4
c2:
	cB = g
c7:
	if cB == 0 {
		goto c8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fJ != h {
		cB = fJ
		goto c7
	}
	a3 = fF
	goto i
c3:
	cz = cy + 16
	cA = fG + -1
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	fI = base.B2i32(fH == h)
	if fH == h {
		a3 = fI
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	a3 = fI
	goto i
c8:
	lE = m.G14
	a3 = base.B2i32(h == lE)
	goto i
c6:
	cD = h + 16
	fL = cC
da:
	lF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g == lF {
		goto db
	}
	fM = fL + -1
	if fM != 0 {
		cD = cD + 4
		fL = fM
		goto da
	}
	cE = 0
dc:
	ay = *(*int32)(unsafe.Add(a, uint32(h+16+cE<<2)))
	lG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if -1 < lH {
		goto j
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lI&64 == 0 {
		goto j
	}
	bF = 1
	if g == ay {
		a4 = bF
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cF == 0 {
		goto dd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fN < 1 {
		goto j
	}
	cG = cF + 16
	fO = fN
de:
	lJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lJ == ay {
		a4 = bF
		goto k
	}
	fP = fO + -1
	if fP == 0 {
		goto j
	}
	cG = cG + 4
	fO = fP
	goto de
db:
	cI = 1
	goto aT
k:
	cI = a4
	goto aT
df:
	a4 = 0
	goto k
j:
	fR = cE + 1
	if fR != cC {
		cE = fR
		goto dc
	}
	goto df
dd:
	cH = g
dg:
	if cH == 0 {
		goto dh
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if fQ != ay {
		cH = fQ
		goto dg
	}
	a4 = bF
	goto k
dh:
	lK = m.G14
	if ay == lK {
		a4 = bF
		goto k
	}
	goto j
c5:
	cJ = m.G1
	Fn7966(m, cJ+35646, 2800, cJ+1698)
	a = m.M
	Fn8126(m, ac, b+140, b+132, b+136)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[138])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if f1 == 0 {
		goto di
	}
	lP = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	i = lP
dj:
	if i != 0 {
		goto dk
	}
	df = ah
	dg = 2802
	goto K
di:
	lQ = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	i = lQ
	goto dj
dk:
	f2 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[136])))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[139])))
	lS = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cK, lS)
	a = m.M
	if a5 == 0 {
		goto dl
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		R = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f3 + 1
	R = a5
aU:
	lW = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[145])))
	lX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if f7 == 0 {
		goto dm
	}
	lY = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, R, f6)
	a = m.M
	D = lY
dn:
	if D != 0 {
		goto do
	}
	aF = 0
	aG = ah
	aH = i
	aI = 2802
	aJ = R
	goto f
dl:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dp
	}
	lT = m.G11
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, f4, lU)
	a = m.M
	if lV == 0 {
		de = ah
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	f5 = Fn7969(m, cK)
	a = m.M
	if f5 == 0 {
		de = ah
		goto L
	}
	R = f5
	goto aU
dm:
	lZ = m.Env.PyObject_GetAttr(m, R, f6)
	a = m.M
	D = lZ
	goto dn
do:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	l1 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[150])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ga {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ga + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cL = 0
	ai = m.Env.PyObject_VectorcallMethod(m, l3, b+120, int32(-2147483646), cL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	gd = 2803
	if ai == 0 {
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = 0
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l4 = m.G17
	if ge == l4 {
		goto dr
	}
	l5 = m.G5
	if ai != l5 {
		gf = m.G1
		l6 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
		l7 = m.G10
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
		l9 = m.Env.PyErr_Format(m, l8, gf+24481, b+64)
		a = m.M
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = ai
		goto f
	}
dr:
	ma = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mb = m.G43
	if ma == mb {
		goto ds
	}
	gk = -2147483647
	aA = 0
	a6 = D
	gl = aT
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	H = Fn7958(m, a6, gl, gk)
	a = m.M
	if aA == 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto aY
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	if H != 0 {
		goto du
	}
	de = 0
	goto L
ds:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gg {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg + 1
dv:
	gh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gh + 1
dw:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gk = 2
	aA = cN
	a6 = cM
	gl = b + 120
	goto dt
du:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G20
	if mc != md {
		goto dx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gt <= bI {
		goto a0
	}
	if bI <= gt>>1 {
		goto a0
	}
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gu + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(me+bI<<2))) = H
q:
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a2
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto ab
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gG {
		goto ac
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == gJ {
		goto ad
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		goto ad
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = ao
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gN
	if bN == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ae:
	if r == 0 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gS = 0
	if s != 0 {
		goto dz
	}
	I = gS
	n = l0
	goto e
dA:
	gy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto q
a3:
	aF = H
	aG = gx
	aH = i
	aI = 2802
	aJ = 0
	goto f
dx:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	gw = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, mh, b+120, int32(-2147483646), gw)
	a = m.M
	if bJ != 0 {
		goto dA
	}
	gx = gw
	goto a3
a0:
	gv = 0
	mf = m.Env.PyList_Append(m, i, H)
	a = m.M
	if mf < gv {
		gx = gv
		goto a3
	}
	goto q
dz:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(gT <= 1073741823) {
		I = gS
		n = l0
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	gV = 0
	if gU != 0 {
		I = gV
		n = l0
		goto e
	}
	gW = gV
	gX = l0
	goto aH
co:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto cp
	}
	cO = 0
	L = n
	v = cO
	w = gY
	E = c
	x = cO
	N = I
	X = 2807
	y = cO
	goto b
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm <= 1073741823 {
		goto dB
	}
	Y = n
	Z = c
	aa = I
	goto g
a4:
	jl = 0
	L = d
	v = jl
	w = ji
	E = c
	x = jl
	N = o
	X = jj
	y = jk
	goto b
a:
	ji = e
	jj = f
	jk = 0
	goto a4
dC:
	e = bT
	f = 2813
	goto a
cr:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto cs
	}
	e = g1
	f = 2809
	goto a
a5:
	goto dC
a6:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nn = m.G43
	if nm == nn {
		goto dD
	}
	it = -2147483647
	bf = aj
	aD = 0
	iu = aT
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn7958(m, bf, iu, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	if aD == 0 {
		goto ag
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iv {
		goto ag
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iw
	if iw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto a7
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	ak = 2816
	if l == bg {
		e = bg
		f = ak
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G21
	if iz == no {
		goto dF
	}
	np = m.G20
	if iz != np {
		goto dG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iA != 2 {
		bi = iA
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		iD = iB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iD = nq
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if iE <= 1073741823 {
		iK = bh
		iL = iE
		c9 = c6
		goto a9
	}
	bk = bh
	bl = c6
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if iM <= 1073741823 {
		goto dI
	}
	p = bk
	bn = b + 136
	W = bl
r:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = i5
	if o == i5 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto ah
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G20
	if nF != nG {
		goto dJ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ja <= bZ {
		goto bc
	}
	if bZ <= ja>>1 {
		goto bc
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bZ + 1
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nH+bZ<<2))) = p
dL:
	d = W
	o = p
	goto h
ct:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in <= 1073741823 {
		goto dM
	}
	Y = d
	Z = c
	aa = o
	goto g
cu:
	mt = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	cP = mt
	goto cv
cw:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dN
	}
	mw = m.G11
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, g9, mx)
	a = m.M
	if my == 0 {
		e = a7
		f = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	ha = Fn7969(m, cQ)
	a = m.M
	if ha == 0 {
		e = a7
		f = aq
		goto a
	}
	S = ha
	goto aG
cx:
	mC = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	T = mC
	goto cy
cz:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mE = m.G43
	if mD == mE {
		goto dO
	}
	hk = 0
	a9 = T
	hl = -2147483647
	hm = aT
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mG
	mH = Fn7958(m, a9, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hp {
		goto be
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hq
	if hq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
be:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		goto dQ
	}
	e = 0
	f = aq
	goto a
dO:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hg {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg + 1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
dS:
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	hk = bO
	a9 = cR
	hl = 2
	hm = b + 120
	goto dP
dQ:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mJ = m.G20
	if mI != mJ {
		goto dT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr <= bQ {
		goto bg
	}
	if bQ <= hr>>1 {
		goto bg
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(mK+bQ<<2))) = U
s:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto bh
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto bi
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bi:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = Fn8133(m, d, aB, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bS = 2812
	if aC == aB {
		e = aB
		f = bS
		goto a
	}
	hA = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[136])))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[153])))
	mP = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mO, cT, mP)
	a = m.M
	if ba == 0 {
		goto dV
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hB {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hB + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = ba
dX:
	bT = 0
	hE = m.Env.PySequence_Contains(m, bb, aC)
	a = m.M
	if hE < bT {
		e = bT
		f = bS
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if hE != 1 {
		goto dY
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hJ
	hK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[136])))
	cV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[154])))
	mU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mT, cV, mU)
	a = m.M
	if bc == hJ {
		goto dZ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		K = bc
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hL + 1
	K = bc
bl:
	cW = 0
	cX = Fn8133(m, d, cW, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = 2813
	if cX != 0 {
		goto d0
	}
	hO = 0
	L = d
	v = hO
	w = cW
	E = c
	x = K
	N = o
	X = cY
	y = hO
	goto b
dT:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cS = 0
	bR = m.Env.PyObject_VectorcallMethod(m, mN, b+120, int32(-2147483646), cS)
	a = m.M
	if bR == cS {
		e = cS
		f = aq
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hv
	if hv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto s
bg:
	ht = 0
	mL = m.Env.PyList_Append(m, J, U)
	a = m.M
	if mL < ht {
		e = ht
		f = aq
		goto a
	}
	goto s
dV:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto bm
	}
	mQ = m.G11
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_GivenExceptionMatches(m, hC, mR)
	a = m.M
	if mS != 0 {
		goto d1
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hD
	e = hD
	f = bS
	goto a
bm:
	cU = Fn7969(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if cU == 0 {
		e = aB
		f = bS
		goto a
	}
	bb = cU
	goto dX
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dY:
	ij = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[136])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[155])))
	ni = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, c3, ni)
	a = m.M
	if be == 0 {
		goto d2
	}
	ik = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ik {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ik + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	aj = be
	goto a6
dZ:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto d4
	}
	mV = m.G11
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, hM, mW)
	a = m.M
	if mX == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	hN = Fn7969(m, cV)
	a = m.M
	if hN == 0 {
		goto a5
	}
	K = hN
	goto bl
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mZ = m.G43
	if mY == mZ {
		goto d5
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = m0
	hU = -2147483646
	bd = K
	hV = aT
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = Fn7958(m, bd, hV, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = m3
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bV == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hW {
		goto aj
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hX
	if hX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hY {
		goto bn
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hZ
	if hZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		goto bo
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = h1
	if h1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	c1 = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == c1 {
		e = c1
		f = cY
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m5 = m.G20
	if m4 != m5 {
		goto d7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 <= bW {
		goto bp
	}
	if bW <= h2>>1 {
		goto bp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h3 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m6+bW<<2))) = V
t:
	h9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h9 {
		goto bq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ia
	if ia != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+56))
	if id == ib {
		goto d9
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if ie != 0 {
		goto ea
	}
d9:
	na = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = na
	nb = m.G1
	nc = m.G10
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, nb+67404, b)
	a = m.M
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	e = ig
	f = 2814
	goto a
d5:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP + 1
eb:
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hQ + 1
ec:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto br
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
br:
	hT = bU
	hU = 3
	bd = cZ
	hV = b + 120
	goto d6
ed:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto t
bs:
	ji = 0
	jj = cY
	jk = h6
	goto a4
d7:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h5 = 0
	bX = m.Env.PyObject_VectorcallMethod(m, m9, b+120, int32(-2147483646), h5)
	a = m.M
	if bX != 0 {
		goto ed
	}
	h6 = h5
	goto bs
bp:
	h4 = 0
	m7 = m.Env.PyList_Append(m, c, V)
	a = m.M
	if m7 < h4 {
		h6 = h4
		goto bs
	}
	goto t
ea:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[157])))
	c2 = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	if c2 == 0 {
		e = c1
		f = 2814
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bt
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = c2
	goto h
d2:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bu
	}
	nj = m.G11
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, il, nk)
	a = m.M
	if nl != 0 {
		goto ee
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = im
	e = im
	f = 2816
	goto a
bu:
	c4 = Fn7969(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 != 0 {
		aj = c4
		goto a6
	}
	e = bT
	f = 2816
	goto a
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dM:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	aK = d
	aL = c
	bo = io
	bp = c
	aM = o
	goto m
dD:
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ip {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ip + 1
ef:
	iq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ir = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ir {
		goto bv
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = is
	if is != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	it = 2
	bf = bY
	aD = c5
	iu = b + 120
	goto dE
bw:
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	p = i2
	bn = i3
	W = i4
	goto r
dI:
	iZ = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iZ
	i0 = b + 136
	if iZ != 0 {
		p = bk
		bn = i0
		W = bl
		goto r
	}
	i1 = l
	i2 = bk
	i3 = i0
	i4 = bl
	goto bw
dG:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		e = bg
		f = ak
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iN {
		goto bx
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iO
	if iO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bx:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	ny = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	aE = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == da {
		iP = da
		goto eh
	}
	bm = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bm != 0 {
		goto ei
	}
	iP = 1
eh:
	iQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iQ {
		goto by
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	if iR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	nz = Fn8220(m)
	a = m.M
	if nz != 0 {
		e = dc
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	iS = m.G1
	if aE != 0 {
		goto ej
	}
	iT = 24710
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS + iT
	nA = m.G25
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, iS+49421, b+48)
	a = m.M
	e = dc
	f = ak
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
	bk = iK
	bl = c9
	goto ba
el:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	iI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iI + 1
em:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= iJ {
		bk = bj
		bl = c8
		goto ba
	}
	iK = bj
	iL = iJ
	c9 = c8
	goto a9
a8:
	if bi < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	nr = m.G1
	ns = m.G25
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+98363, b+16)
	a = m.M
	e = bg
	f = ak
	goto a
dF:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iF == 2 {
		goto el
	}
	bi = iF
	goto a8
en:
	c7 = 0
	if bi < c7 {
		e = c7
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	iG = m.G1
	if bi == 1 {
		goto eo
	}
	iH = 24710
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG + iH
	nv = m.G25
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, iG+49421, b+32)
	a = m.M
	e = c7
	f = ak
	goto a
eo:
	iH = 98896
	goto ep
ei:
	iU = 0
	nD = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nE = Fn8223(m, nD, 2)
	a = m.M
	if iU <= nE {
		goto eq
	}
	iV = 0
	L = d
	v = iV
	w = iU
	E = c
	x = bm
	N = o
	X = ak
	y = iV
	goto b
ej:
	iT = 98896
	goto ek
eq:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(iW <= 1073741823) {
		p = aE
		bn = b + 132
		W = bm
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	iY = b + 132
	if iX == 0 {
		i1 = u
		i2 = aE
		i3 = iY
		i4 = bm
		goto bw
	}
	p = aE
	bn = iY
	W = bm
	goto r
bz:
	dd = 0
	L = W
	v = dd
	w = jg
	E = c
	x = dd
	N = p
	X = jh
	y = dd
	goto b
dJ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	jd = 0
	b0 = m.Env.PyObject_VectorcallMethod(m, nK, b+120, int32(-2147483646), jd)
	a = m.M
	if b0 != 0 {
		goto er
	}
	jg = jd
	jh = 2817
	goto bz
bc:
	jc = 0
	nI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if jc <= nI {
		d = W
		o = p
		goto h
	}
	jg = jc
	jh = 2817
	goto bz
er:
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		d = W
		o = p
		goto h
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		d = W
		o = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto dL
dB:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	aK = n
	aL = c
	bo = jn
	bp = c
	aM = I
	goto m
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = L
	aL = 0
	bo = nL
	bp = E
	aM = N
	goto m
}
func Fn8829(m *base.Module, l0 int32) int32 {
	a := m.M
	var jb, b, jc, c7, jd, je, jf, c8, c9, bE, b7, da, db, dc, dd, de int32
	var df, b8, jg, jh, ji, jj, b9, ca, dg, jk, dh, cb, jl, di, jm, dj int32
	var dk, dl, dm, dn, do, dp, cc, p, cd, aQ, dq, dr, ce, jn, jo, aC int32
	var bF, ah, jp, jq, ds, dt, jr, du, dv, cf, aR, js, jt, cg, bG, ch int32
	var ci, bH, bI, cj, ck, bJ, cl, ju, jv, dw, dx, bK, jw, bL, dy, dz int32
	var jx, dA, dB, cm, bM, dC, jy, dD, dE, cn, co, dF, dG, dH, dI, dJ int32
	var cp, cq, jz, jA, jB, dK, bN, jC, dL, jD, dM, jE, jF, dN, aS, dO int32
	var dP, dQ, dR, jG, jH, dS, jI, jJ, jK, jL, cr, jM, jN, jO, jP, cs int32
	var jQ, jR, dT, jS, jT, jU, jV, jW, jX, jY, jZ, j0, ct, aD, dU, dV int32
	var j1, j2, j3, dW, dX, bO, cu, j4, j5, aE, dY, j6, j7, j8, dZ, d0 int32
	var cv, j9, ka, aF, d1, kb, kc, kd, d2, d3, cw, ke, kf, aG, d4, kg int32
	var kh, ki, d5, d6, bP, kj, kk, aH, d7, kl, km, kn, d8, d9, ea, ko int32
	var u, kp, ai, eb, kq, ec, aI, ed, kr, ks, kt, ee, ef, eg, eh, ei int32
	var ku, kv, f, ej, cx, aT, kw, kx, ky, kz, L, kA, kB, kC, kD, ek int32
	var kE, kF, el, em, en, eo, ep, cy, aU, kG, kH, kI, kJ, N, kK, kL int32
	var kM, kN, eq, kO, kP, er, es, et, eu, ev, cz, aV, kQ, kR, kS, kT int32
	var O, kU, kV, kW, kX, ew, kY, kZ, ex, ey, ez, eA, eB, cA, aW, k0 int32
	var k1, k2, k3, P, k4, k5, k6, k7, eC, k8, k9, eD, eE, eF, eG, eH int32
	var cB, aX, la, lb, lc, ld, Q, le, lf, lg, lh, eI, li, lj, eJ, eK int32
	var eL, eM, eN, cC, aY, lk, ll, lm, ln, R, lo, lp, lq, lr, eO, ls int32
	var lt, eP, eQ, eR, eS, eT, eU, lu, lv, aj, eV, lw, eW, eX, lx, ly int32
	var lz, eY, eZ, e0, e1, e2, lA, lB, aZ, aJ, e3, e4, e5, e6, lC, lD int32
	var lE, e7, e8, a0, lF, lG, lH, lI, S, lJ, lK, cD, e9, fa, fb, lL int32
	var lM, lN, fc, fd, lO, lP, T, lQ, fe, lR, ff, lS, lT, ak, cE, fg int32
	var fh, lU, lV, a1, lW, lX, bQ, fi, fj, fk, fl, fm, fn, fo, a2, lY int32
	var lZ, l1, l2, al, l3, fp, l4, l5, l6, fq, fr, fs, l7, l8, l, l9 int32
	var ft, fu, ma, a3, mb, fv, fw, cF, mc, v, fx, fy, md, me, mf, fz int32
	var fA, mg, mh, mi, fB, fC, fD, mj, mk, U, ml, fE, mm, fF, mn, mo int32
	var r, fG, fH, fI, mp, mq, aK, mr, ms, a4, mt, mu, cG, cH, fJ, fK int32
	var fL, fM, a5, fN, cI, fO, bR, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var mv, fY, fZ, f0, f1, cJ, mw, f2, mx, my, f3, cK, a6, mz, mA, mB int32
	var mC, am, mD, f4, f5, mE, mF, mG, f6, f7, mH, mI, k, f8, mJ, f9 int32
	var mK, mL, mM, mN, a7, mO, ga, cL, gb, mP, w, gc, gd, mQ, mR, mS int32
	var ge, gf, mT, mU, mV, gg, gh, gi, aL, cM, mW, mX, V, mY, gj, mZ int32
	var gk, m0, m1, q, cN, gl, gm, m2, m3, aM, gn, m4, m5, aN, gp, gq int32
	var gr, m6, m7, a8, m8, m9, cO, cP, gs, gt, gu, gv, gw, gx, a9, cQ int32
	var bS, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, na, gI, gJ, gK, gL int32
	var cR, nb, gM, nc, nd, gN, o, ba, ne, nf, ng, nh, an, ni, gO, gP int32
	var nj, nk, nl, gQ, gR, nm, nn, W, no, gS, np, gT, nq, nr, ao, gU int32
	var gV, ns, nt, bb, nu, nv, bT, gW, gX, gY, gZ, g0, g1, g2, bc, nw int32
	var nx, ny, nz, ap, nA, g3, nB, nC, nD, g4, g5, g6, bd, nE, nF, nG int32
	var nH, aq, nI, g7, nJ, nK, nL, g8, g9, ha, be, nM, nN, nO, nP, ar int32
	var nQ, hb, nR, nS, nT, hc, hd, bf, nU, nV, nW, nX, X, nY, nZ, cS int32
	var he, hf, hg, n0, n1, n2, hh, hi, n3, n4, Y, n5, hj, n6, hk, n7 int32
	var n8, as, hl, hm, n9, oa, bg, ob, bU, hn, ho, hp, hq, hr, hs, bh int32
	var oc, od, oe, of, Z, og, oh, cT, ht, hu, hv, oi, oj, ok, hw, hx int32
	var ol, om, aa, on, hy, oo, hz, op, oq, x, hA, hB, hC, or, os, ab int32
	var ot, hD, ou, hE, ov, ow, E, hF, hG, ox, hH, oy, hI, oz, oA, at int32
	var hJ, hK, hL, oB, oC, bi, bV, hM, hN, hO, hP, hQ, hR, hS, hT, bj int32
	var oD, oE, oF, oG, ac, oH, oI, cU, hU, hV, hW, oJ, oK, oL, hX, hY int32
	var hZ, oM, n, bk, cV, y, h0, h1, oN, oO, oP, h2, h3, oQ, oR, oS int32
	var h4, h5, oT, oU, ad, oV, h6, oW, h7, oX, oY, s, h8, h9, oZ, o0 int32
	var aO, o1, o2, bl, o3, o4, cW, cX, ia, ib, ic, id, ie, cY, ig, bm int32
	var bW, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cZ, o5 int32
	var iu, o6, o7, iv, aP, iw, o8, o9, pa, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bX, bY, bZ, iO, b0, b1 int32
	var b2, b3, b4, b5, pb, pc, pd, pe, pf, iP, au, av, aw, g, h, i int32
	var j, iQ, z, t, A, B, C, D, iR, iS, bn, bo, bp, bq, br, iT int32
	var iU, bs, bt, bu, bv, c0, F, G, H, I, J, iV, iW, ax, ay, az int32
	var aA, bw, bx, by, bz, bA, iX, iY, aB, bB, bC, bD, iZ, i0, ae, af int32
	var ag, c1, i1, i2, i3, pg, ph, pi, c2, c3, i4, i5, d, c, e, pj int32
	var i6, pk, pl, c4, i7, b6, pm, i8, i9, pn, po, pp, pq, K, pr, ps int32
	var ja, c5, c6 int32
	var pt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jk, kA, kK, kU, k4, le, lo, lw, lJ, l3, mD, mN, ni, nA, nI, nQ
	_, _, _, _ = nY, og, oH, pf
	jb = m.G0
	b = jb - 288
	m.G0 = b
	jc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[158])))
	if c7 == 0 {
		goto a3
	}
	if c7 != l0 {
		goto a4
	}
	c5 = 0
	c6 = b
t:
	m.G0 = c6 + 288
	return c5
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8 + 1
a5:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[158]))) = l0
	bE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[159]))) = bE
	b7 = 0
	if bE != 0 {
		goto a6
	}
	d = b7
	c = b
	e = 1
a:
	pj = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[158])))
	if i6 == 0 {
		goto a7
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[159])))
	if d^1|base.B2i32(pl == 0) != 0 {
		b6 = i6
		goto a8
	}
	c4 = m.G1
	Fn8843(m, c4+34801, e, c4+1735)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[158])))
	if i7 == 0 {
		K = c
		goto e
	}
	b6 = i7
a8:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[158]))) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		K = c
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		K = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = c
e:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[158])))
	if ps != 0 {
		goto a9
	}
	ja = -1
ba:
	c5 = ja
	c6 = K
	goto t
a4:
	jd = m.G1
	je = m.G6
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+96188)
	a = m.M
	c5 = -1
	c6 = b
	goto t
a6:
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = da + 1
bb:
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[160]))) = dc
	if dc == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	dd = m.G1
	de = m.Env.PyImport_AddModuleRef(m, dd+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[161]))) = de
	if de == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	df = 0
	b8 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[158])))
	jh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[160])))
	ji = m.Env.PyObject_SetAttrString(m, jg, b8+83040, jh)
	a = m.M
	if !(df <= ji) {
		d = df
		c = b
		e = 1
		goto a
	}
	jj = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if b9&-65536 == 51314688 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+68))) = int32(uint32(b9)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 34806
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 50801
	dg = b + 80
	jk = m.Env.PyOS_snprintf(m, dg, int32(200), ca+74492, b+48)
	a = m.M
	dh = 1
	cb = 0
	jl = m.Env.PyErr_WarnEx(m, cb, dg, dh)
	a = m.M
	if jl < cb {
		d = cb
		c = b
		e = dh
		goto a
	}
bc:
	di = 0
	jm = m.G1
	dj = m.Env.PyTuple_New(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[162]))) = dj
	if dj == 0 {
		d = di
		c = b
		e = 1
		goto a
	}
	dk = 0
	dl = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, dl+98896, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[163]))) = dm
	if dm == 0 {
		d = dk
		c = b
		e = 1
		goto a
	}
	dn = 0
	do = m.G1
	dp = m.Env.PyUnicode_FromStringAndSize(m, do+98896, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[164]))) = dp
	if dp == 0 {
		d = dn
		c = b
		e = 1
		goto a
	}
	cc = 0
	p = m.Env.PyBytes_FromStringAndSize(m, cc, int32(3672))
	a = m.M
	if p == cc {
		d = cc
		c = b
		e = 1
		goto a
	}
	cd = b + 84
	aQ = p + 16
	dq = 0
	dr = dq
	ce = dq
bd:
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+554112+ce))))
	aC = dr
	bF = jo | 65280
	ah = ce + 1
be:
	if bF&1 == 0 {
		goto bf
	}
	jp = m.G1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+554112+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aC))) = uint8(jq)
	ds = 1
	bH = aC + ds
	bI = ah + ds
bg:
	if 3672 <= uint32(bH) {
		goto bh
	}
	if bF&512 == 0 {
		dr = bH
		ce = bI
		goto bd
	}
	aC = bH
	bF = int32(uint32(bF) >> 1)
	ah = bI
	goto be
bh:
	if bI != 2632 {
		goto bi
	}
	cj = 0
	ck = cj
	bJ = cj
	cl = cj
bj:
	ju = m.G1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+553328+bJ))))
	dw = jv & 63
	dx = 0
	bK = m.Env.PyUnicode_DecodeUTF8(m, aQ+ck, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	if bK == dx {
		bL = bK
		goto u
	}
	if uint32(cl) < 28 {
		bL = bK
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = jw
u:
	if bL != 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	d = 0
	c = b
	e = 1
	goto a
bf:
	dt = ah + 2
	jr = m.G1
	du = jr + 554112 + ah
	dv = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	cf = dv & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(du+1))))
	if dv <= -1 {
		goto bl
	}
	cg = dt
	bG = aR
	ch = cf
w:
	ci = bG + 3
	if ci == 0 {
		goto bm
	}
	base.MemoryCopy(m, aQ+aC, aQ+(aC-(ch+bG))+-3, ci)
bm:
	bH = ci + aC
	bI = cg
	goto bg
bl:
	if !(base.I32_extend8_s(aR) < 0) {
		cg = dt
		bG = aR & 31
		ch = aR<<2&384 + cf
		goto w
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+554112+ah+2))))
	cg = ah + 3
	bG = jt
	ch = aR<<7&16256 + cf
	goto w
bi:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+73750)
	a = m.M
	c2 = 0
	c3 = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		d = c2
		c = b
		e = c3
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		d = c2
		c = b
		e = c3
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c2
	c = b
	e = c3
	goto a
bn:
	cm = dA
	bM = -76
bo:
	dC = m.G1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dC+554032+bM+76))))
	dD = jy & 511
	dE = m.Env.PyBytes_FromStringAndSize(m, aQ+cm, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC+845236+bM+988))) = dE
	if dE != 0 {
		goto bp
	}
	cn = 0
	co = 1
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		d = cn
		c = b
		e = co
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		d = cn
		c = b
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = cn
	c = b
	e = co
	goto a
bk:
	jx = m.G1
	*(*int32)(unsafe.Add(a, uint32(jx+845236+bJ+220))) = bL
	dA = ck + dw
	dB = cl + 1
	if dB != 173 {
		ck = dA
		bJ = bJ + 4
		cl = dB
		goto bj
	}
	goto bn
bq:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cp = 220
br:
	cq = 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz+845236+cp)))
	jB = m.Env.PyObject_Hash(m, jA)
	a = m.M
	if jB == -1 {
		goto bs
	}
	dK = cp + 4
	if dK != 988 {
		cp = dK
		goto br
	}
	bN = 0
	jC = m.G1
	dL = m.Env.PyLong_FromLong(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[165]))) = dL
	if dL == bN {
		d = bN
		c = b
		e = cq
		goto a
	}
	jD = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[166]))) = dM
	if dM == 0 {
		d = bN
		c = b
		e = cq
		goto a
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		goto c
	}
	jF = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	dN = 1
	aS = m.Env.PyTuple_Pack(m, dN, b+32)
	a = m.M
	if aS == 0 {
		goto bt
	}
	dO = m.G1
	dP = Fn8830(m, 0, dO+751276, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[167]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		dS = dP
		goto bu
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[167])))
	dS = jH
bu:
	if dS != 0 {
		goto y
	}
bt:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto y
	}
	d = 1
	c = b
	e = dN
	goto a
bp:
	dH = bM + 4
	if dH != 0 {
		cm = cm + dD
		bM = dH
		goto bo
	}
	goto bq
c:
	i3 = 1
	d = i3
	c = b
	e = i3
	goto a
h:
	c1 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i1 {
		d = c1
		c = ae
		e = af
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2
	if i2 != 0 {
		d = c1
		c = ae
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = c1
	c = ae
	e = af
	goto a
j:
	if aB == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	if bD != 0 {
		ae = bB
		af = bC
		ag = bD
		goto h
	}
	d = 1
	c = bB
	e = bC
	goto a
o:
	iX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iX {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iY
	if iY != 0 {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aB = bw
	bB = bx
	bC = by
	bD = bA
	goto j
i:
	if az == 0 {
		aB = ax
		bB = b
		bC = ay
		bD = aA
		goto j
	}
	bw = ax
	bx = b
	by = ay
	bz = az
	bA = aA
	goto o
f:
	iV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iV {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iW
	if iW != 0 {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ax = F
	ay = G
	az = I
	aA = J
	goto i
k:
	c0 = 0
	if bt == c0 {
		ax = c0
		ay = bs
		az = bu
		aA = bv
		goto i
	}
	F = c0
	G = bs
	H = bt
	I = bu
	J = bv
	goto f
p:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bs = bn
	bt = bp
	bu = bq
	bv = br
	goto k
d:
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if A == 0 {
		bs = z
		bt = B
		bu = C
		bv = D
		goto k
	}
	bn = z
	bo = A
	bp = B
	bq = C
	br = D
	goto p
b:
	iQ = 0
	z = g
	t = h
	A = i
	B = j
	C = iQ
	D = iQ
	goto d
g:
	g = au
	h = av
	i = aw
	j = 0
	goto b
l:
	pb = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pb
	pc = m.G1
	pd = m.G10
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+24481, b)
	a = m.M
	iP = 0
	z = b1
	t = b2
	A = iP
	B = iP
	C = b4
	D = b5
	goto d
A:
	iO = 0
	ax = iO
	ay = 75
	az = l
	aA = iO
	goto i
m:
	bw = 0
	bx = b
	by = bX
	bz = bY
	bA = bZ
	goto o
B:
	iN = 0
	F = iN
	G = iK
	H = iL
	I = iM
	J = iN
	goto f
C:
	iK = iI
	iL = iJ
	iM = 0
	goto B
D:
	iH = 0
	F = iH
	G = iE
	H = iF
	I = iH
	J = iG
	goto f
E:
	iD = 0
	z = iz
	t = iA
	A = iB
	B = iD
	C = iD
	D = iC
	goto d
bs:
	d = 0
	c = b
	e = cq
	goto a
y:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto c
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[168])))
	if jL == 0 {
		goto bw
	}
	cr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[158])))
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[169])))
	jO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[170])))
	jP = m.Env.PyObject_SetAttr(m, jM, jN, jO)
	a = m.M
	if jP < 0 {
		goto c
	}
bw:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto c
	}
	jQ = m.G1
	jR = m.Env.PyDict_GetItemString(m, cs, jQ+34806)
	a = m.M
	if jR != 0 {
		goto bx
	}
	dT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[158])))
	jT = m.Env.PyDict_SetItemString(m, cs, dT+34806, jS)
	a = m.M
	if jT < 0 {
		goto c
	}
bx:
	jU = Fn8831(m)
	a = m.M
	if jU < 0 {
		goto c
	}
	jV = Fn8832(m)
	a = m.M
	if jV < 0 {
		goto c
	}
	jW = Fn8833(m)
	a = m.M
	if jW < 0 {
		goto c
	}
	jX = Fn8834(m)
	a = m.M
	if jX < 0 {
		goto c
	}
	jY = Fn8835(m)
	a = m.M
	if jY < 0 {
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[171])))
	ct = 0
	aD = Fn8836(m, j0, ct, ct)
	a = m.M
	if aD == ct {
		goto c
	}
	dU = 0
	dV = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[159])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[171])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aD)
	a = m.M
	if !(dU <= j3) {
		g = 1
		h = aD
		i = dU
		j = 0
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	bO = 1
	cu = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[172])))
	aE = Fn8836(m, j5, cu, cu)
	a = m.M
	if aE == 0 {
		d = bO
		c = b
		e = 2
		goto a
	}
	dY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[159])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[173])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, aE)
	a = m.M
	if !(0 <= j8) {
		g = 2
		h = aE
		i = cu
		j = 0
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	cv = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[174])))
	aF = Fn8836(m, ka, cv, cv)
	a = m.M
	if aF == 0 {
		d = bO
		c = b
		e = 3
		goto a
	}
	d1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[159])))
	kc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[173])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, aF)
	a = m.M
	if !(0 <= kd) {
		g = 3
		h = aF
		i = cv
		j = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	cw = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[175])))
	aG = Fn8836(m, kf, cw, cw)
	a = m.M
	if aG == 0 {
		d = bO
		c = b
		e = 4
		goto a
	}
	d4 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[159])))
	kh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[173])))
	ki = m.Env.PyDict_SetItem(m, kg, kh, aG)
	a = m.M
	if !(0 <= ki) {
		g = 4
		h = aG
		i = cw
		j = 0
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	bP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[176])))
	aH = Fn8836(m, kk, bP, bP)
	a = m.M
	if aH == 0 {
		d = bO
		c = b
		e = 5
		goto a
	}
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[159])))
	km = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[176])))
	kn = m.Env.PyDict_SetItem(m, kl, km, aH)
	a = m.M
	if !(0 <= kn) {
		g = 5
		h = aH
		i = bP
		j = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	ea = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	u = 1
	kp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[173])))
	ai = Fn8836(m, kp, b+80, u)
	a = m.M
	if ai == 0 {
		d = u
		c = b
		e = 6
		goto a
	}
	eb = 6
	kq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[177])))
	aI = Fn8837(m, ai, ec)
	a = m.M
	if aI == 0 {
		au = eb
		av = ai
		aw = bP
		goto g
	}
	ed = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[159])))
	kt = m.Env.PyDict_SetItem(m, ks, ec, aI)
	a = m.M
	if !(ed <= kt) {
		g = eb
		h = ai
		i = aI
		j = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	ei = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[178])))
	kv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[179])))
	f = Fn8838(m, ku, kv)
	a = m.M
	if f == 0 {
		d = u
		c = b
		e = 8
		goto a
	}
	ej = 10
	cx = 0
	aT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[180])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[179])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[159])))
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[181])))
	L = Fn8839(m, aT+751008, kw, cx, kx, ky, kz)
	a = m.M
	if L == cx {
		au = ej
		av = f
		aw = cx
		goto g
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kC = m.G9
	kD = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[182])))
	if kB != kC {
		goto by
	}
	kE = m.Env.PyDict_SetItem(m, f, ek, L)
	a = m.M
	el = kE
bz:
	em = 0
	if em <= el {
		goto bA
	}
	g = ej
	h = f
	i = L
	j = em
	goto b
by:
	kF = m.Env.PyObject_SetItem(m, f, ek, L)
	a = m.M
	el = kF
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	ep = 14
	cy = 0
	aU = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[183])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[179])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[159])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[184])))
	N = Fn8839(m, aU+751024, kG, cy, kH, kI, kJ)
	a = m.M
	if N == cy {
		au = ep
		av = f
		aw = cy
		goto g
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kM = m.G9
	kN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[185])))
	if kL != kM {
		goto bB
	}
	kO = m.Env.PyDict_SetItem(m, f, eq, N)
	a = m.M
	er = kO
bC:
	es = 0
	if es <= er {
		goto bD
	}
	g = ep
	h = f
	i = N
	j = es
	goto b
bB:
	kP = m.Env.PyObject_SetItem(m, f, eq, N)
	a = m.M
	er = kP
	goto bC
bD:
	et = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < et {
		goto N
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eu
	if eu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = 17
	cz = 0
	aV = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[186])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[179])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[187])))
	O = Fn8839(m, aV+751040, kQ, cz, kR, kS, kT)
	a = m.M
	if O == cz {
		au = ev
		av = f
		aw = cz
		goto g
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G9
	kX = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[188])))
	if kV != kW {
		goto bE
	}
	kY = m.Env.PyDict_SetItem(m, f, ew, O)
	a = m.M
	ex = kY
bF:
	ey = 0
	if ey <= ex {
		goto bG
	}
	g = ev
	h = f
	i = O
	j = ey
	goto b
bE:
	kZ = m.Env.PyObject_SetItem(m, f, ew, O)
	a = m.M
	ex = kZ
	goto bF
bG:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	eB = 28
	cA = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[189])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[179])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[159])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[190])))
	P = Fn8839(m, aW+751056, k0, cA, k1, k2, k3)
	a = m.M
	if P == cA {
		au = eB
		av = f
		aw = cA
		goto g
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k6 = m.G9
	k7 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[191])))
	if k5 != k6 {
		goto bH
	}
	k8 = m.Env.PyDict_SetItem(m, f, eC, P)
	a = m.M
	eD = k8
bI:
	eE = 0
	if eE <= eD {
		goto bJ
	}
	g = eB
	h = f
	i = P
	j = eE
	goto b
bH:
	k9 = m.Env.PyObject_SetItem(m, f, eC, P)
	a = m.M
	eD = k9
	goto bI
bJ:
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	eH = 31
	cB = 0
	aX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	lc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[159])))
	ld = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[193])))
	Q = Fn8839(m, aX+751072, la, cB, lb, lc, ld)
	a = m.M
	if Q == cB {
		au = eH
		av = f
		aw = cB
		goto g
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lg = m.G9
	lh = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[194])))
	if lf != lg {
		goto bK
	}
	li = m.Env.PyDict_SetItem(m, f, eI, Q)
	a = m.M
	eJ = li
bL:
	eK = 0
	if eK <= eJ {
		goto bM
	}
	g = eH
	h = f
	i = Q
	j = eK
	goto b
bK:
	lj = m.Env.PyObject_SetItem(m, f, eI, Q)
	a = m.M
	eJ = lj
	goto bL
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eL {
		goto Q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eM
	if eM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	eN = 40
	cC = 0
	aY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[195])))
	ll = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[179])))
	lm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	ln = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[196])))
	R = Fn8839(m, aY+751088, lk, cC, ll, lm, ln)
	a = m.M
	if R == cC {
		au = eN
		av = f
		aw = cC
		goto g
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lq = m.G9
	lr = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[197])))
	if lp != lq {
		goto bN
	}
	ls = m.Env.PyDict_SetItem(m, f, eO, R)
	a = m.M
	eP = ls
bO:
	eQ = 0
	if eQ <= eP {
		goto bP
	}
	g = eN
	h = f
	i = R
	j = eQ
	goto b
bN:
	lt = m.Env.PyObject_SetItem(m, f, eO, R)
	a = m.M
	eP = lt
	goto bO
bP:
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	eT = 8
	eU = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[178])))
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[162])))
	aj = Fn8840(m, lu, lv, f)
	a = m.M
	if aj == 0 {
		eV = 0
		g = eT
		h = f
		i = eV
		j = eV
		goto b
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	eW = 0
	eX = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[159])))
	ly = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[178])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aj)
	a = m.M
	if lz < eW {
		g = eT
		h = f
		i = aj
		j = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	e2 = 62
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[178])))
	aZ = Fn8841(m, lB)
	a = m.M
	if aZ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aJ = Fn8842(m, aZ, b+84, -2147483648)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	if aJ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	e5 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[159])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[198])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aJ)
	a = m.M
	if !(e5 <= lE) {
		g = 62
		h = aJ
		i = e5
		j = 0
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	a0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	lG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[179])))
	lH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[159])))
	lI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	S = Fn8839(m, a0+751104, lF, 0, lG, lH, lI)
	a = m.M
	if S == 0 {
		d = u
		c = b
		e = 65
		goto a
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lK = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cD
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e9 + 1
bQ:
	fa = 0
	fb = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[159])))
	lM = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[199])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, S)
	a = m.M
	if !(fa <= lN) {
		g = 65
		h = S
		i = fa
		j = 0
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[198])))
	T = Fn8841(m, lP)
	a = m.M
	if T == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	lQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[185])))
	lR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if ff == 0 {
		goto bR
	}
	lS = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, T, fe)
	a = m.M
	ak = lS
bS:
	if ak != 0 {
		goto bT
	}
	cE = 0
	bn = 69
	bo = T
	bp = cE
	bq = cE
	br = cE
	goto p
bR:
	lT = m.Env.PyObject_GetAttr(m, T, fe)
	a = m.M
	ak = lT
	goto bS
bT:
	fg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[199])))
	a1 = Fn8841(m, lV)
	a = m.M
	if a1 == 0 {
		bX = 69
		bY = ak
		bZ = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	bQ = Fn8842(m, ak, b+84, -2147483646)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	fk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fk {
		goto Z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl
	if fl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	if bQ == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fm {
		goto aa
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fn
	if fn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	fo = 0
	a2 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[203])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[179])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[204])))
	al = Fn8839(m, a2+751120, lY, fo, lZ, l1, l2)
	a = m.M
	if al == 0 {
		d = u
		c = b
		e = 72
		goto a
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	fp = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[159])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[203])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, al)
	a = m.M
	if !(0 <= l6) {
		g = 72
		h = al
		i = fo
		j = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fq {
		goto ab
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fr
	if fr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	fs = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[205])))
	l = m.Env.PyUnicode_Split(m, l8, fs, int32(-1))
	a = m.M
	if l == 0 {
		d = u
		c = b
		e = 74
		goto a
	}
	l9 = m.G1
	ft = 74
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ma = m.G20
	if fu != ma {
		b0 = fu
		b1 = ft
		b2 = l
		b3 = l9 + 6782
		b4 = fs
		b5 = 0
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
	if a3 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mb < 1 {
		goto ac
	}
	fv = 0
	fw = fv
	cF = fv
bU:
	mc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(mc+cF)))
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fx + 1
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	md = m.G17
	if fy == md {
		goto ad
	}
	me = m.G1
	mf = m.G5
	if v == mf {
		goto ad
	}
	b0 = fy
	b1 = ft
	b2 = v
	b3 = me + 24846
	b4 = l
	b5 = 0
	goto l
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fY {
		goto ae
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fZ
	if fZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[206])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[158])))
	mw = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if f2 == 0 {
		goto bW
	}
	mx = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, cJ, f1, 0)
	a = m.M
	f3 = mx
bX:
	cK = 1
	if 0 <= f3 {
		goto bY
	}
	d = cK
	c = b
	e = 76
	goto a
ad:
	fz = 0
	fA = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[159])))
	mh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[206])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, v)
	a = m.M
	if !(fz <= mi) {
		fB = 0
		z = 74
		t = v
		A = fz
		B = fB
		C = l
		D = fB
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[198])))
	U = Fn8841(m, mk)
	a = m.M
	if U == 0 {
		goto A
	}
	ml = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[185])))
	mm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if fF == 0 {
		goto bZ
	}
	mn = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, U, fE)
	a = m.M
	r = mn
b0:
	if r != 0 {
		goto b1
	}
	fG = 0
	F = fG
	G = 75
	H = U
	I = l
	J = fG
	goto f
bZ:
	mo = m.Env.PyObject_GetAttr(m, U, fE)
	a = m.M
	r = mo
	goto b0
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fH {
		goto ag
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[206])))
	aK = Fn8841(m, mq)
	a = m.M
	if aK == 0 {
		ax = r
		ay = 75
		az = l
		aA = 0
		goto i
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[203])))
	a4 = Fn8841(m, ms)
	a = m.M
	if a4 == 0 {
		F = r
		G = 75
		H = aK
		I = l
		J = 0
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mu = m.G43
	if mt == mu {
		goto b2
	}
	a5 = r
	fN = -2147483646
	cI = 0
	fO = cd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	bR = Fn8842(m, a5, fO, fN)
	a = m.M
	Fn8828(m, cI)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto ah
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fT {
		goto aj
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU
	if fU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aj:
	if bR == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	fX = fw + 1
	mv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fX < mv {
		fw = fX
		cF = cF + 4
		goto bU
	}
	goto ac
b2:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fK + 1
b5:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	a5 = cG
	fN = 3
	cI = cH
	fO = b + 80
	goto b3
bW:
	my = m.Env.PyObject_SetAttr(m, cJ, f1, int32(0))
	a = m.M
	f3 = my
	goto bX
bY:
	a6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[207])))
	mA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[179])))
	mB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[159])))
	mC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[208])))
	am = Fn8839(m, a6+751136, mz, 0, mA, mB, mC)
	a = m.M
	if am == 0 {
		d = cK
		c = b
		e = 79
		goto a
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	f4 = 0
	f5 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[159])))
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[207])))
	mG = m.Env.PyDict_SetItem(m, mE, mF, am)
	a = m.M
	if !(f4 <= mG) {
		bX = 79
		bY = am
		bZ = f4
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto am
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[209])))
	k = m.Env.PyUnicode_Split(m, mI, int32(0), int32(-1))
	a = m.M
	if k == 0 {
		d = cK
		c = b
		e = 81
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mJ = m.G20
	if f8 != mJ {
		f9 = m.G1
		mK = *(*int32)(unsafe.Add(a, uint32(f8)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f9 + 6782
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK
		mL = m.G10
		mM = *(*int32)(unsafe.Add(a, uint32(mL)))
		mN = m.Env.PyErr_Format(m, mM, f9+24481, b+16)
		a = m.M
		bX = 81
		bY = k
		bZ = 0
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	if a7 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if mO < 1 {
		goto an
	}
	ga = 0
	cL = ga
	gb = ga
b6:
	mP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(mP+cL)))
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
b7:
	gd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mQ = m.G17
	if gd == mQ {
		goto ao
	}
	mR = m.G1
	mS = m.G5
	if w == mS {
		goto ao
	}
	b0 = gd
	b1 = 81
	b2 = k
	b3 = mR + 24846
	b4 = w
	b5 = 0
	goto l
an:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto ap
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[210])))
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[158])))
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gM == 0 {
		goto b8
	}
	nc = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, cR, gL, 0)
	a = m.M
	gN = nc
b9:
	o = 1
	if 0 <= gN {
		goto ca
	}
	d = o
	c = b
	e = 83
	goto a
ao:
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[159])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[210])))
	mV = m.Env.PyDict_SetItem(m, mT, mU, w)
	a = m.M
	if !(ge <= mV) {
		gg = 0
		z = 81
		t = k
		A = ge
		B = gg
		C = w
		D = gg
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto aq
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	aL = 82
	cM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[198])))
	V = Fn8841(m, mX)
	a = m.M
	if V == 0 {
		iz = aL
		iA = k
		iB = 0
		iC = cM
		goto E
	}
	mY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[185])))
	mZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gk == 0 {
		goto cb
	}
	m0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, V, gj)
	a = m.M
	q = m0
cc:
	if q != 0 {
		goto cd
	}
	cN = 0
	z = aL
	t = k
	A = cN
	B = cN
	C = cN
	D = V
	goto d
cb:
	m1 = m.Env.PyObject_GetAttr(m, V, gj)
	a = m.M
	q = m1
	goto cc
cd:
	gl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gl {
		goto ar
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gm
	if gm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[210])))
	aM = Fn8841(m, m3)
	a = m.M
	if aM == 0 {
		gn = 0
		z = aL
		t = k
		A = gn
		B = q
		C = gn
		D = cM
		goto d
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[211])))
	aN = m.Env.PyNumber_Add(m, m5, aM)
	a = m.M
	if aN == 0 {
		gp = 0
		z = aL
		t = k
		A = gp
		B = q
		C = gp
		D = aM
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto as
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gr
	if gr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[207])))
	a8 = Fn8841(m, m7)
	a = m.M
	if a8 == 0 {
		z = aL
		t = k
		A = aN
		B = q
		C = 0
		D = cM
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m9 = m.G43
	if m8 == m9 {
		goto ce
	}
	gw = -2147483646
	gx = cd
	a9 = q
	cQ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bS = Fn8842(m, a9, gx, gw)
	a = m.M
	Fn8828(m, cQ)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gy {
		goto at
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz
	if gz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
at:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	if bS != 0 {
		goto cg
	}
	gE = 0
	g = aL
	h = k
	i = gE
	j = gE
	goto b
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gs {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gs + 1
ch:
	gt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gt {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gt + 1
ci:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	gw = 3
	gx = b + 80
	a9 = cO
	cQ = cP
	goto cf
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	gH = gb + 1
	na = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gH < na {
		cL = cL + 4
		gb = gH
		goto b6
	}
	goto an
b8:
	nd = m.Env.PyObject_SetAttr(m, cR, gL, int32(0))
	a = m.M
	gN = nd
	goto b9
ca:
	ba = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[212])))
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	ng = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[159])))
	nh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[213])))
	an = Fn8839(m, ba+751152, ne, 0, nf, ng, nh)
	a = m.M
	if an == 0 {
		d = o
		c = b
		e = 86
		goto a
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = 0
	gP = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[159])))
	nk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[212])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, an)
	a = m.M
	if !(gO <= nl) {
		g = 86
		h = an
		i = gO
		j = 0
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[198])))
	W = Fn8841(m, nn)
	a = m.M
	if W == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	no = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[185])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gT == 0 {
		goto cj
	}
	nq = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, W, gS)
	a = m.M
	ao = nq
ck:
	if ao != 0 {
		goto cl
	}
	iI = 94
	iJ = W
	goto C
cj:
	nr = m.Env.PyObject_GetAttr(m, W, gS)
	a = m.M
	ao = nr
	goto ck
cl:
	gU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gU {
		goto az
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gV
	if gV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[212])))
	bb = Fn8841(m, nt)
	a = m.M
	if bb == 0 {
		ae = b
		af = 95
		ag = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bT = Fn8842(m, ao, b+84, -2147483646)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aA
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto aB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	if bT == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	g2 = 0
	bc = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[215])))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[179])))
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[159])))
	nz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[216])))
	ap = Fn8839(m, bc+751168, nw, g2, nx, ny, nz)
	a = m.M
	if ap == 0 {
		d = o
		c = b
		e = 98
		goto a
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	g3 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[159])))
	nC = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[215])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, ap)
	a = m.M
	if !(0 <= nD) {
		g = 98
		h = ap
		i = g2
		j = 0
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	g6 = 0
	bd = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[217])))
	nF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	nG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[159])))
	nH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[218])))
	aq = Fn8839(m, bd+751184, nE, g6, nF, nG, nH)
	a = m.M
	if aq == 0 {
		d = o
		c = b
		e = 115
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	g7 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[159])))
	nK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[217])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, aq)
	a = m.M
	if !(0 <= nL) {
		g = 115
		h = aq
		i = g6
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g8 {
		goto aE
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g9
	if g9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	ha = 0
	be = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[219])))
	nN = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[179])))
	nO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[159])))
	nP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[220])))
	ar = Fn8839(m, be+751200, nM, ha, nN, nO, nP)
	a = m.M
	if ar == 0 {
		d = o
		c = b
		e = 132
		goto a
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hb = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[159])))
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[219])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, ar)
	a = m.M
	if !(0 <= nT) {
		g = 132
		h = ar
		i = ha
		j = 0
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[221])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[179])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[159])))
	nX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[222])))
	X = Fn8839(m, bf+751216, nU, 0, nV, nW, nX)
	a = m.M
	if X == 0 {
		d = o
		c = b
		e = 172
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cS
	he = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < he {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = he + 1
cm:
	hf = 0
	hg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[159])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[221])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, X)
	a = m.M
	if !(hf <= n2) {
		g = 172
		h = X
		i = hf
		j = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto aG
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[198])))
	Y = Fn8841(m, n4)
	a = m.M
	if Y == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	n5 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[191])))
	n6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hk == 0 {
		goto cn
	}
	n7 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, Y, hj)
	a = m.M
	as = n7
co:
	if as != 0 {
		goto cp
	}
	iI = 184
	iJ = Y
	goto C
cn:
	n8 = m.Env.PyObject_GetAttr(m, Y, hj)
	a = m.M
	as = n8
	goto co
cp:
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto aH
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hm
	if hm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[221])))
	bg = Fn8841(m, oa)
	a = m.M
	if bg == 0 {
		bX = 184
		bY = as
		bZ = 0
		goto m
	}
	ob = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bU = Fn8842(m, as, b+84, -2147483646)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		goto aI
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ho
	if ho != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	hp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hp {
		goto aJ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hq
	if hq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	if bU == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto aK
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aK:
	bh = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[224])))
	od = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[179])))
	oe = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[159])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[225])))
	Z = Fn8839(m, bh+751232, oc, 0, od, oe, of)
	a = m.M
	if Z == 0 {
		d = o
		c = b
		e = 187
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oh = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cT
	ht = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ht {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ht + 1
cq:
	hu = 0
	hv = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[159])))
	oj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[224])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, Z)
	a = m.M
	if !(hu <= ok) {
		g = 187
		h = Z
		i = hu
		j = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hw {
		goto aL
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hx
	if hx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[198])))
	aa = Fn8841(m, om)
	a = m.M
	if aa == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	on = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[191])))
	oo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hz == 0 {
		goto cr
	}
	op = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	x = op
cs:
	hA = 0
	if x != 0 {
		goto ct
	}
	iK = 217
	iL = aa
	iM = hA
	goto B
cr:
	oq = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	x = oq
	goto cs
ct:
	hB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hB {
		goto aM
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hC
	if hC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[173])))
	ab = Fn8841(m, os)
	a = m.M
	if ab == 0 {
		ae = b
		af = 217
		ag = x
		goto h
	}
	ot = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[214])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hE == 0 {
		goto cu
	}
	ov = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, ab, hD)
	a = m.M
	E = ov
cv:
	if E != 0 {
		goto cw
	}
	F = 0
	G = 217
	H = ab
	I = hA
	J = x
	goto f
cu:
	ow = m.Env.PyObject_GetAttr(m, ab, hD)
	a = m.M
	E = ow
	goto cv
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hF {
		goto aN
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hG
	if hG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	ox = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[227])))
	oy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hI == 0 {
		goto cx
	}
	oz = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, E, hH)
	a = m.M
	at = oz
cy:
	if at != 0 {
		goto cz
	}
	hJ = 0
	bn = 217
	bo = E
	bp = hJ
	bq = hJ
	br = x
	goto p
cx:
	oA = m.Env.PyObject_GetAttr(m, E, hH)
	a = m.M
	at = oA
	goto cy
cz:
	hK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[224])))
	bi = Fn8841(m, oC)
	a = m.M
	if bi == 0 {
		iE = 217
		iF = at
		iG = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bV = Fn8842(m, x, b+84, -2147483646)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto aP
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto aQ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto aR
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hR
	if hR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	if bV == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	bj = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[228])))
	oE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[179])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[159])))
	oG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[229])))
	ac = Fn8839(m, bj+751248, oD, 0, oE, oF, oG)
	a = m.M
	if ac == 0 {
		d = o
		c = b
		e = 220
		goto a
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oI = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	hU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU + 1
cA:
	hV = 0
	hW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[159])))
	oK = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[228])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, ac)
	a = m.M
	if !(hV <= oL) {
		g = 220
		h = ac
		i = hV
		j = 0
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hX {
		goto aT
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hY
	if hY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	hZ = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oM
	pt = *(*int64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pt
	n = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if n == 0 {
		d = o
		c = b
		e = 240
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	cV = 16
cB:
	y = *(*int32)(unsafe.Add(a, uint32(n+cV)))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
cC:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oN = m.G8
	if h1 == oN {
		goto aU
	}
	oO = m.G1
	oP = m.G5
	if y == oP {
		goto aU
	}
	b0 = h1
	b1 = 240
	b2 = y
	b3 = oO + 63397
	b4 = 0
	b5 = n
	goto l
cD:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aV
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[233])))
	cZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[158])))
	o5 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+76))
	if iu == 0 {
		goto cE
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, cZ, it, 0)
	a = m.M
	iv = o6
cF:
	if 0 <= iv {
		goto cG
	}
	d = 1
	c = b
	e = 242
	goto a
aU:
	h2 = 0
	h3 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[159])))
	oR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[233])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, y)
	a = m.M
	if !(h2 <= oS) {
		iz = 240
		iA = y
		iB = h2
		iC = n
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h4 {
		goto aW
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h5
	if h5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[198])))
	ad = Fn8841(m, oU)
	a = m.M
	if ad == 0 {
		ae = b
		af = 241
		ag = n
		goto h
	}
	oV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[191])))
	oW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h7 == 0 {
		goto cH
	}
	oX = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, h6)
	a = m.M
	s = oX
cI:
	if s != 0 {
		goto cJ
	}
	iE = 241
	iF = ad
	iG = n
	goto D
cH:
	oY = m.Env.PyObject_GetAttr(m, ad, h6)
	a = m.M
	s = oY
	goto cI
cJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aX
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[233])))
	aO = Fn8841(m, o0)
	a = m.M
	if aO == 0 {
		bw = 0
		bx = b
		by = 241
		bz = s
		bA = n
		goto o
	}
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[228])))
	bl = Fn8841(m, o2)
	a = m.M
	if bl == 0 {
		F = 0
		G = 241
		H = aO
		I = s
		J = n
		goto f
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o4 = m.G43
	if o3 == o4 {
		goto cK
	}
	ie = -2147483646
	cY = 0
	ig = cd
	bm = s
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	bW = Fn8842(m, bm, ig, ie)
	a = m.M
	Fn8828(m, cY)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	ij = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ij {
		goto aZ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ik
	if ik != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		goto a0
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = im
	if im != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if bW != 0 {
		goto cM
	}
	ae = b
	af = 241
	ag = n
	goto h
cK:
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ia {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ia + 1
cN:
	ib = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ib {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ib + 1
cO:
	ic = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	ie = 3
	cY = cX
	ig = b + 80
	bm = cW
	goto cL
cM:
	in = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < in {
		goto a2
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = io
	if io != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a2:
	ip = cV + 4
	if ip != 28 {
		cV = ip
		goto cB
	}
	goto cD
cE:
	o7 = m.Env.PyObject_SetAttr(m, cZ, it, int32(0))
	a = m.M
	iv = o7
	goto cF
cG:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto c
	}
	iw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[159])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[234])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, aP)
	a = m.M
	if !(0 <= pa) {
		ae = b
		af = 1
		ag = aP
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ix {
		K = b
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iy
	if iy != 0 {
		K = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	K = b
	goto e
a7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		K = c
		goto e
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+34801)
	a = m.M
	K = c
	goto e
a9:
	ja = 0
	goto ba
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lq, b, eo, lr, bJ, ep, cV, eq, cW, er, ls, lt, cX, es, cY, et int32
	var bK, lu, lv, lw, lx, ly, eu, cZ, c0, ev, lz, ew, ex, c1, aR, aS int32
	var lA, lB, lC, lD, ey, lE, aH, i, c2, ez, lF, lG, bL, aT, c3, aU int32
	var lH, c4, eA, lI, lJ, c5, eB, lK, lL, eC, eD, eE, bM, lM, eF, eG int32
	var bN, bO, c6, j, bP, bk, t, p, f, v, u, q, c, r, g, w int32
	var o, E, l, aI, e, z, y, s, lN, lO, eH, lP, c7, eI, c8, eJ int32
	var c9, eK, da, eL, eM, lQ, lR, lS, eN, eO, eP, eQ, lT, lU, lV, lW int32
	var eR, eS, lX, eT, lY, eU, lZ, l4, as, l5, eV, l6, eW, l7, l8, ae int32
	var eX, eY, eZ, l9, e0, ma, e1, mb, mc, Y, e2, e3, md, me, db, Z int32
	var e4, dc, e5, e6, e7, mf, mg, e8, e9, fa, mh, dd, bQ, fb, I, mi int32
	var fc, mj, mk, de, fd, ml, mm, mn, mo, df, fe, bR, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, aV, aW, fp, fq, d, C, fr, fs, ft, fu int32
	var fv, fw, mp, mq, aX, dg, fx, fy, fz, mr, ms, mt, mu, mv, mw, mx int32
	var my, fA, fB, mz, aY, h, fC, fD, fE, bS, aJ, mA, fF, fG, fH, fI int32
	var fJ, fK, mB, mC, mD, fL, mE, fM, fN, mF, fO, fP, fQ, mG, fR, mH int32
	var fS, mI, mJ, at, aZ, bl, mK, fT, mL, fU, mM, mN, J, fV, fW, mO int32
	var fX, mP, fY, mQ, mR, aa, fZ, mS, mT, ab, f0, dh, f1, f2, f3, mU int32
	var mV, f4, f5, f6, mW, bT, di, f7, af, mX, f8, mY, mZ, f9, m0, m1 int32
	var m2, m3, ga, gb, bU, gc, gd, ge, gf, gg, gh, m4, a0, gi, gj, bV int32
	var gk, gl, gm, gn, n, k, gp, gq, m5, m6, ag, gr, gs, gt, au, m7 int32
	var m8, m9, na, gu, gv, gw, gx, gy, nb, gz, gA, nc, nd, ne, gB, nf int32
	var gC, gD, gE, ng, nh, A, gF, gG, gH, gI, ni, gJ, gK, nj, nk, nl int32
	var gL, nm, gM, dj, nn, no, gN, gO, np, nq, gP, gQ, nr, dk, ns, bm int32
	var gR, gS, nt, nu, nv, gT, av, nw, gU, nx, gV, ny, nz, aw, gW, gX int32
	var gY, nA, nB, dl, dm, gZ, g0, g1, g2, bn, a1, g3, g4, nC, nD, aK int32
	var g5, g6, g7, g8, bW, g9, ha, nE, hb, nF, hc, nG, nH, F, hd, he int32
	var nI, hf, nJ, hg, nK, nL, a2, nM, nN, bX, hh, hi, hj, hk, hl, hm int32
	var hn, ho, nO, nP, hp, nQ, nR, hq, dn, nS, hr, bo, nT, bp, hs, ht int32
	var hu, hv, bq, hw, nU, hx, hy, nV, nW, nX, nY, nZ, bY, bZ, hz, hA int32
	var hB, b0, b1, hC, hD, hE, hF, do, dp, dq, dr, ds, dt, du, b2, hG int32
	var B, n0, n1, hH, n2, dv, n3, br, hI, hJ, n4, n5, n6, hK, ax, n7 int32
	var hL, n8, hM, n9, oa, ay, hN, hO, hP, ob, oc, dw, dx, hQ, hR, hS int32
	var hT, a3, bs, hU, hV, x, hW, hX, hY, hZ, a4, h0, h1, od, oe, of int32
	var og, h2, h3, h4, oh, dy, h5, oi, h6, az, h7, oj, ok, ol, om, on int32
	var b3, h8, h9, oo, b4, dz, ia, ib, ic, id, ie, bt, ig, ih, dA, dB int32
	var dC, op, oq, ii, ij, or, os, bu, ik, ot, ou, ah, il, im, ov, in int32
	var ow, io, ox, oy, ac, ip, iq, oz, oA, ir, b5, is, dD, it, iu, iv int32
	var iw, ix, oB, iy, oC, iz, iA, iB, oD, iC, oE, oF, dE, iD, oG, dF int32
	var oH, bv, iE, iF, oI, oJ, oK, iG, aA, oL, iH, oM, iI, oN, oO, aB int32
	var iJ, iK, iL, oP, oQ, dG, dH, iM, iN, iO, iP, bw, a5, iQ, iR, aL int32
	var iS, iT, iU, iV, b6, iW, iX, oR, iY, oS, iZ, oT, oU, G, i0, i1 int32
	var oV, i2, oW, i3, oX, oY, a6, oZ, o0, b7, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, b8, b9, je, jf, jg, o1, o2, a7, jh, ji, dI, jj int32
	var jk, jl, jm, dJ, o3, jn, bx, jo, by, jp, jq, o4, ca, jr, js, jt int32
	var ju, aF, o5, jv, o6, jw, o7, o8, ad, jx, o9, pa, cb, jy, dK, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, pb, pc, pd, pe, pf, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, cc, jQ, jR, jS, jT, jU, jV, bz, bA, bB, bC int32
	var jW, jX, pg, dL, ph, bD, jY, jZ, pi, pj, pk, j0, aC, pl, j1, pm int32
	var j2, pn, po, aD, j3, j4, j5, pp, pq, dM, dN, j6, j7, j8, j9, a8 int32
	var bE, ka, kb, aM, kc, kd, ke, kf, cd, kg, kh, pr, ki, ps, kj, pt int32
	var pu, H, kk, kl, pv, km, pw, kn, px, py, a9, pz, pA, ce, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, cf, kx, pB, dO, dP, dQ, dR, pC, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, kM, aE, ba, bb, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, kN int32
	var K, L, N, O, P, Q, D, R, S, T, U, V, W, X, kO, kP int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, kQ, kR, cG, cH int32
	var cI, aN, cJ, aO, cK, cL, cM, cN, cO, aP, cP, aQ, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, ee, ef, eg, eh, ei, ej, ek, el, em, en, k0, bc int32
	var bd, aG, be, bf, bg, bh, bi, bj, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, cQ, lf, lg, cR, lh, li, bF, cS, pD, pE int32
	var pF, cT, lj, lk, cU, ll, lm, ln, bG, bH int32
	var pG, pH, pI, lo, lp int64
	var pJ, pK, pL, bI float64
	_, _, _, _ = lw, nZ, pf, pF
	lq = m.G0
	b = lq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	eo = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	if l3 == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto k
	}
	if bJ == 0 {
		goto ag
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto ah
	case 2:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 19912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 24710
	lu = m.G10
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+98279, b+32)
	a = m.M
l:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU == 0 {
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto w
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
w:
	ln = m.G1
	Fn9098(m, ln+19884, 472, ln+1671)
	a = m.M
	bG = b
	bH = 0
m:
	m.G0 = bG + 112
	return bH
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == 0 {
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto l
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 19912
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 24710
	pD = m.G10
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+98279, b+64)
	a = m.M
	goto k
bR:
	bF = aR + 2
	goto h
bS:
	bF = aR + 3
	goto h
n:
	lE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[237])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[237])))
	bL = lG
bT:
	aT = 0
	c3 = m.Env.PyList_New(m, aT)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	aU = 0
	ee = aU
	ef = aU
	eg = b
	eh = bL
	ei = aT
	ej = 475
	ek = aU
	el = aU
	em = aU
	en = aU
ai:
	k0 = m.G1
	Fn9098(m, k0+19884, ej, k0+1671)
	a = m.M
	bc = ee
	bd = ef
	aG = eg
	be = eh
	bf = ei
	bg = ek
	bh = el
	bi = em
	bj = en
aj:
	if be == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bj == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if bc == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto B
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if bh == 0 {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lb {
		goto C
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lc
	if lc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
C:
	if bg == 0 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ld {
		goto D
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = le
	if le != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if cQ == 0 {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lf {
		goto E
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lg
	if lg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if cR == 0 {
		bG = aG
		bH = bf
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lh {
		bG = aG
		bH = bf
		goto m
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = li
	if li != 0 {
		bG = aG
		bH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bG = aG
	bH = bf
	goto m
ak:
	eu = (2 - l2) & 3
	if eu == 0 {
		c1 = l2
		goto bV
	}
	cZ = l2
	c0 = b + 88 + l2<<2
	ev = eu
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lz == 0 {
		bF = cZ
		goto h
	}
	ew = cZ + 1
	ex = ev + -1
	if ex != 0 {
		cZ = ew
		c0 = c0 + 4
		ev = ex
		goto bW
	}
	c1 = ew
bV:
	if uint32(l2+1) < 3 {
		goto n
	}
	aR = c1
	aS = b + 88 + c1<<2
bX:
	lA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lA == 0 {
		bF = aR
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if lB != 0 {
		goto bY
	}
	bF = aR + 1
	goto h
bO:
	lx = m.G1
	ly = Fn9184(m, l3, ep, b+96, b+88, l2, bJ, lx+19912)
	a = m.M
	if ly < 0 {
		goto k
	}
	goto ak
ag:
	if l2 != 2 {
		goto bQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < es {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = es + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = er + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ls = m.G1
	lt = Fn9184(m, l3, ep, b+96, b+88, l2, bJ, ls+19912)
	a = m.M
	if lt < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ak
bP:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eq + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	goto ah
bY:
	lC = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lC == 0 {
		goto bR
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if lD == 0 {
		goto bS
	}
	ey = aR + 4
	if ey != 2 {
		aR = ey
		aS = aS + 16
		goto bX
	}
	goto n
bU:
	lH = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[238])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[238])))
	c5 = lJ
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lK = m.G20
	if eB == lK {
		goto b4
	}
	lL = m.G21
	if eB != lL {
		goto b5
	}
b4:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		bO = eC
		c6 = eC
		j = aH
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD + 1
	eE = 0
	bO = eE
	c6 = eE
	j = aH
al:
	bP = b + 100
	bk = 0
	p = bk
	v = bL
	q = bk
	r = c5
	w = c3
	E = bk
	aI = bk
	z = bk
	s = c6
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
a:
	if bO != 0 {
		goto b6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lO = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lN != lO {
		goto b7
	}
	if eH <= y {
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(lP+y<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eI < 1073741824 {
		c9 = c7
		eK = eI
		goto am
	}
	da = c7
an:
	d = da
	C = y + 1
b8:
	if t == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b9:
	if u == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto G
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = m.G36
	mq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[239])))
	if fw != mp {
		goto ca
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dg&1 == 0 {
		goto cb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		h = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx + 1
	h = aX
ao:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fE = 478
	bS = 0
	aJ = Fn9201(m, d, bS, bS)
	a = m.M
	if aJ == bS {
		ba = bS
		bb = fE
		goto e
	}
	mA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[240])))
	if aJ != fF {
		goto cc
	}
	fI = 0
cd:
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	mB = m.G5
	mC = m.G30
	mD = m.G31
	fL = base.B2i32(f == mD) | (base.B2i32(f == mC) | base.B2i32(f == mB))
	if fI != 0 {
		goto ce
	}
	if fL == 0 {
		goto cf
	}
	mE = m.G31
	jW = base.B2i32(f == mE)
cg:
	if jW != 0 {
		goto ch
	}
	jX = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[241])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[242])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bD == 0 {
		goto ci
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jY {
		aC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY + 1
	aC = bD
ar:
	pl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[243])))
	pm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if j2 == 0 {
		goto cj
	}
	pn = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aC, j1)
	a = m.M
	aD = pn
ck:
	j3 = 483
	if aD != 0 {
		goto cl
	}
	ky = 0
	kz = j3
	kA = aC
cm:
	kB = ky
	kC = f
	kD = kz
	kE = g
	kF = kA
cn:
	kG = kB
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
co:
	kL = 0
	K = d
	L = kL
	N = c
	O = kG
	P = kH
	Q = kL
	D = h
	R = kI
	S = o
	T = e
	U = kJ
	V = j
	W = l
	X = kK
b:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto as
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	d1 = K
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
	d8 = T
	d9 = U
	ea = X
	eb = V
	ec = W
	ed = L
cp:
	if eb == 0 {
		cG = d1
		cH = d2
		cI = b
		aN = d3
		cJ = d4
		aO = d5
		cK = aT
		cL = d6
		cM = d7
		cN = d8
		cO = d9
		aP = ea
		cP = ec
		aQ = ed
		goto H
	}
	cr = d1
	cs = d2
	ct = b
	cu = d3
	cv = d4
	cw = d5
	cx = aT
	cy = d6
	cz = d7
	cA = d8
	cB = d9
	cC = ea
	cD = eb
	cE = ec
	cF = ed
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kQ {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kR
	if kR != 0 {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cG = cr
	cH = cs
	cI = ct
	aN = cu
	cJ = cv
	aO = cw
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	aP = cC
	cP = cE
	aQ = cF
H:
	if aN == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto I
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kU {
		goto J
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kV
	if kV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kW {
		goto K
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kX
	if kX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aO == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	ee = cG
	ef = cH
	eg = cI
	eh = cJ
	ei = cK
	ej = cL
	ek = cM
	el = cP
	em = cN
	en = cO
	goto ai
p:
	kN = 0
	K = cg
	L = ch
	N = ci
	O = cj
	P = ck
	Q = kN
	D = cl
	R = cm
	S = o
	T = cn
	U = co
	V = cp
	W = cq
	X = kN
	goto b
c:
	cg = ai
	ch = 0
	ci = aj
	cj = ak
	ck = al
	cl = am
	cm = an
	cn = ao
	co = ap
	cp = aq
	cq = ar
	goto p
e:
	ai = d
	aj = c
	ak = ba
	al = f
	am = h
	an = bb
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
at:
	kM = 476
	aE = 0
	if dV == aE {
		d1 = dS
		d2 = dT
		d3 = aE
		d4 = dU
		d5 = aE
		d6 = kM
		d7 = dX
		d8 = dY
		d9 = dW
		ea = aE
		eb = dZ
		ec = d0
		ed = aE
		goto cp
	}
	K = dS
	L = aE
	N = dT
	O = aE
	P = dU
	Q = aE
	D = dV
	R = kM
	S = dX
	T = dY
	U = dW
	V = dZ
	W = d0
	X = aE
	goto b
b5:
	bM = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if bM != 0 {
		goto cr
	}
	eG = 0
cs:
	bN = 0
	dS = bN
	dT = bN
	dU = bL
	dV = c5
	dW = c3
	dX = 0
	dY = bN
	dZ = eG
	d0 = bN
	goto at
cr:
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lM)+112))
	if eF != 0 {
		bO = eF
		c6 = -1
		j = bM
		goto al
	}
	eG = bM
	goto cs
au:
	ba = 0
	bb = 483
	goto e
av:
	ai = d
	aj = c
	ak = cd
	al = f
	am = h
	an = kk
	ao = aM
	ap = g
	aq = j
	ar = l
	goto c
ct:
	ba = 0
	bb = 486
	goto e
o:
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	lT = m.G31
	if f == lT {
		goto ay
	}
	lU = m.G30
	if f == lU {
		goto ay
	}
	lV = m.G5
	if f != lV {
		goto cu
	}
ay:
	lW = m.G31
	eS = base.B2i32(f == lW)
cv:
	if eS == 0 {
		goto q
	}
	lX = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[244])))
	lY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if eU == 0 {
		goto cw
	}
	lZ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, i, eT)
	a = m.M
	as = lZ
cx:
	if as != 0 {
		goto cy
	}
	fq = 529
cz:
	ee = t
	ef = u
	eg = b
	eh = f
	ei = aT
	ej = fq
	ek = o
	el = l
	em = e
	en = g
	goto ai
b6:
	eL = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eL != 0 {
		d = eL
		C = y
		goto b8
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto o
	}
	lQ = m.G22
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = Fn9121(m, eM, lR)
	a = m.M
	if lS != 0 {
		goto cA
	}
	dS = t
	dT = u
	dU = f
	dV = c
	dW = g
	dX = o
	dY = e
	dZ = j
	d0 = l
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c9))) = eK + 1
	da = c9
	goto an
b7:
	if eH <= y {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j+16+y<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eJ {
		da = c8
		goto an
	}
	c9 = c8
	eK = eJ
	goto am
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cu:
	eR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eR {
		eS = eR
		goto cv
	}
	fq = 528
	goto cz
f:
	fp = 0
	cr = t
	cs = u
	ct = b
	cu = fp
	cv = f
	cw = aV
	cx = aT
	cy = 529
	cz = o
	cA = e
	cB = g
	cC = aW
	cD = ae
	cE = l
	cF = fp
	goto cq
q:
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		fo = fl
		goto cB
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	fo = fn
cB:
	bc = t
	bd = u
	aG = b
	be = f
	bf = fo
	bg = o
	bh = l
	bi = e
	bj = g
	goto aj
cw:
	l4 = m.Env.PyObject_GetAttr(m, i, eT)
	a = m.M
	as = l4
	goto cx
cy:
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[245])))
	l6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if eW == 0 {
		goto cC
	}
	l7 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, as, eV)
	a = m.M
	ae = l7
cD:
	if ae != 0 {
		goto cE
	}
	eX = 0
	ai = t
	aj = u
	ak = eX
	al = f
	am = as
	an = 529
	ao = e
	ap = g
	aq = eX
	ar = l
	goto c
cC:
	l8 = m.Env.PyObject_GetAttr(m, as, eV)
	a = m.M
	ae = l8
	goto cD
cE:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	l9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[246])))
	ma = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e1 == 0 {
		goto cF
	}
	mb = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = mb
cG:
	if Y != 0 {
		goto cH
	}
	e2 = 0
	aV = e2
	aW = e2
	goto f
cF:
	mc = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = mc
	goto cG
cH:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	db = 0
	Z = m.Env.PyObject_VectorcallMethod(m, me, b+96, int32(-2147483646), db)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto M
	}
	dc = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		e6 = dc
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5
cJ:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if Z == 0 {
		aV = db
		aW = 0
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G21
	if mf != mg {
		goto cK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e8 <= 1073741823 {
		goto cL
	}
	I = Z
N:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	if fc == 0 {
		goto cM
	}
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+15237)
	a = m.M
	if mk != 0 {
		aV = db
		aW = I
		goto f
	}
	de = 0
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, de)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		bR = fd
		goto aA
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		aV = de
		aW = I
		goto f
	}
	mm = m.G1
	mn = m.G12
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+46857)
	a = m.M
	aV = de
	aW = I
	goto f
aB:
	if 1073741823 < dd {
		I = bQ
		goto N
	}
	fb = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		I = bQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = bQ
	goto N
cK:
	fa = m.Env.PySequence_Tuple(m, Z)
	a = m.M
	if fa != 0 {
		goto cN
	}
	ai = t
	aj = u
	ak = 0
	al = f
	am = Z
	an = 529
	ao = e
	ap = g
	aq = ae
	ar = l
	goto c
cL:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	dd = e9
	bQ = Z
	goto aB
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = mh
	bQ = fa
	goto aB
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto q
cM:
	df = 0
	fe = m.Env.PyObject_Call(m, ae, I, df)
	a = m.M
	if fe == df {
		aV = df
		aW = I
		goto f
	}
	bR = fe
	goto aA
i:
	if aY != 0 {
		h = aY
		goto ao
	}
	ai = d
	aj = c
	ak = 0
	al = f
	am = c
	an = 476
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
cO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy != 0 {
		goto cP
	}
	fB = fA
cQ:
	mz = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	aY = mz
	goto i
ca:
	mw = m.G35
	if fw != mw {
		goto cR
	}
	pJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mx = m.Env.PyFloat_FromDouble(m, base.F64_add(pJ, float64(1)))
	a = m.M
	aY = mx
	goto i
cb:
	fy = dg & 2
	fz = int32(uint32(dg) >> 3)
	if fz == 1 {
		goto cO
	}
	if fz != 2 {
		goto cS
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lo = pH<<30 | pI
	if fy != 0 {
		goto cT
	}
	lp = lo
cU:
	mr = m.Env.PyLong_FromLongLong(m, lp+1)
	a = m.M
	aY = mr
	goto i
cS:
	ms = m.G36
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	aY = mv
	goto i
cT:
	lp = 0 - lo
	goto cU
cR:
	my = m.Env.PyNumber_Add(m, c, aX)
	a = m.M
	aY = my
	goto i
cP:
	fB = 0 - fA
	goto cQ
cc:
	fG = 0
	fH = m.Env.PyUnicode_Contains(m, fF, aJ)
	a = m.M
	if !(fG <= fH) {
		cg = d
		ch = fG
		ci = c
		cj = aJ
		ck = f
		cl = h
		cm = fE
		cn = e
		co = g
		cp = j
		cq = l
		goto p
	}
	fI = base.B2i32(fH != 1)
	goto cd
aE:
	pC = m.Env.PyList_Append(m, g, d)
	a = m.M
	if pC != -1 {
		p = d
		q = c
		r = h
		s = C
		t = p
		u = q
		c = r
		y = s
		goto a
	}
	goto ct
O:
	p = d
	v = dO
	q = c
	r = h
	w = dP
	E = dQ
	z = dR
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	e = z
	y = s
	goto a
ce:
	if fL == 0 {
		goto cV
	}
	mF = m.G31
	fQ = base.B2i32(f == mF)
cW:
	if fQ != 0 {
		goto cX
	}
	n = g
	k = f
P:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp + 1
cY:
	gq = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ag = m.Env.PyObject_VectorcallMethod(m, m6, b+96, int32(-2147483646), int32(0))
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gt = 492
	au = 0
	if ag == au {
		cc = gt
		goto r
	}
	m7 = m.G31
	if ag == m7 {
		goto aG
	}
	m8 = m.G30
	if ag == m8 {
		goto aG
	}
	m9 = m.G5
	if ag != m9 {
		goto cZ
	}
aG:
	na = m.G31
	gw = base.B2i32(ag == na)
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	if gw == 0 {
		goto c1
	}
	nb = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[238])))
	if c == gz {
		goto aI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G36
	if gA != nc {
		goto c2
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = nd & 1
aJ:
	if du != 0 {
		goto aI
	}
	b2 = 500
	hG = m.Env.PyObject_Size(m, aH)
	a = m.M
	if hG == -1 {
		cc = b2
		goto r
	}
	B = m.Env.PyLong_FromSsize_t(m, hG+-1)
	a = m.M
	if B == 0 {
		cc = b2
		goto r
	}
	n0 = m.G5
	if B != n0 {
		goto c3
	}
	n1 = m.G5
	if c != n1 {
		goto aK
	}
	ah = 1
d:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	if ah == 0 {
		goto c4
	}
	ov = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[250])))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if io == 0 {
		goto c5
	}
	ox = m.T0[io].(func(*base.Module, int32, int32) int32)(m, i, in)
	a = m.M
	ac = ox
c6:
	ip = 504
	if ac == 0 {
		cc = ip
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ir = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, oA, b+96, int32(-2147483646), ir)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < is {
		goto Q
	}
	dD = is + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		iu = dD
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto Q
	}
	iu = it
c8:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if b5 == 0 {
		b8 = ir
		b9 = ip
		goto s
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	oB = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < iy {
		goto c9
	}
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(oC))) = iy + 1
c9:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	oD = m.G5
	if 1073741823 < iB {
		dE = oD
		goto aO
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	oE = m.G5
	if iC != 0 {
		dE = oE
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	oF = m.G5
	dE = oF
aO:
	bc = d
	bd = c
	aG = b
	be = k
	bf = dE
	bg = o
	bh = l
	bi = e
	bj = n
	goto aj
cf:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		jW = fN
		goto cg
	}
	ba = fM
	bb = 479
	goto e
cV:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cW
	}
	ba = fO
	bb = 488
	goto e
j:
	kG = 0
	kH = bz
	kI = bA
	kJ = bB
	kK = bC
	goto co
aP:
	jV = 0
	K = d
	L = jQ
	N = c
	O = jV
	P = jR
	Q = jV
	D = h
	R = jS
	S = o
	T = e
	U = jT
	V = j
	W = l
	X = jU
	goto b
aQ:
	jQ = J
	jR = f
	jS = aZ
	jT = g
	jU = bl
	goto aP
R:
	K = d
	L = J
	N = c
	O = 0
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
cX:
	mG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[244])))
	mH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if fS == 0 {
		goto da
	}
	mI = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	at = mI
db:
	aZ = 489
	bl = 0
	if at != 0 {
		goto dc
	}
	bz = f
	bA = aZ
	bB = g
	bC = bl
	goto j
da:
	mJ = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	at = mJ
	goto db
dc:
	mK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[245])))
	mL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fU == 0 {
		goto dd
	}
	mM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, at, fT)
	a = m.M
	J = mM
de:
	if J == 0 {
		ky = at
		kz = aZ
		kA = bl
		goto cm
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[246])))
	mP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fY == 0 {
		goto df
	}
	mQ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, i, fX)
	a = m.M
	aa = mQ
dg:
	if aa == 0 {
		goto aQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fZ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = m.Env.PyObject_VectorcallMethod(m, mT, b+96, int32(-2147483646), int32(0))
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f0 {
		goto S
	}
	dh = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		f2 = dh
		goto di
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1
di:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if ab == 0 {
		goto aQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mV = m.G21
	if mU != mV {
		goto dj
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f4 <= 1073741823 {
		goto dk
	}
	af = ab
T:
	mX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if f8 == 0 {
		goto dl
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+15237)
	a = m.M
	if mZ != 0 {
		goto R
	}
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, J, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f9 != 0 {
		bU = f9
		goto aS
	}
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 != 0 {
		goto R
	}
	m1 = m.G1
	m2 = m.G12
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m.Env.PyErr_SetString(m, m3, m1+46857)
	a = m.M
	goto R
dd:
	mN = m.Env.PyObject_GetAttr(m, at, fT)
	a = m.M
	J = mN
	goto de
df:
	mR = m.Env.PyObject_GetAttr(m, i, fX)
	a = m.M
	aa = mR
	goto dg
aT:
	if 1073741823 < di {
		af = bT
		goto T
	}
	f7 = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f7
	if f7 != 0 {
		af = bT
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	af = bT
	goto T
dj:
	f6 = m.Env.PySequence_Tuple(m, ab)
	a = m.M
	if f6 != 0 {
		goto dm
	}
	K = d
	L = J
	N = c
	O = ab
	P = f
	Q = 0
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
dk:
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	bT = ab
	di = f5
	goto aT
dm:
	mW = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = f6
	di = mW
	goto aT
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aW:
	m4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[237])))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gi + 1
dn:
	gj = 0
	bV = m.Env.PyList_New(m, gj)
	a = m.M
	if bV != 0 {
		goto do
	}
	cg = d
	ch = gj
	ci = c
	cj = a0
	ck = f
	cl = h
	cm = 490
	cn = e
	co = g
	cp = j
	cq = l
	goto p
dl:
	ga = 0
	gb = m.Env.PyObject_Call(m, J, af, ga)
	a = m.M
	if gb != 0 {
		bU = gb
		goto aS
	}
	K = d
	L = J
	N = c
	O = ga
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = 0
	goto b
do:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		n = bV
		k = a0
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		n = bV
		k = a0
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = bV
	k = a0
	goto P
r:
	bz = k
	bA = cc
	bB = n
	bC = au
	goto j
aY:
	jP = 0
	K = d
	L = jP
	N = c
	O = jL
	P = k
	Q = jM
	D = h
	R = jN
	S = o
	T = e
	U = n
	V = j
	W = jO
	X = jP
	goto b
aZ:
	jL = jI
	jM = jJ
	jN = jK
	jO = l
	goto aY
cZ:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if gv < gu {
		jI = gu
		jJ = ag
		jK = gt
		goto aZ
	}
	gw = gv
	goto c0
a0:
	bz = k
	bA = 495
	bB = n
	bC = au
	goto j
t:
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a1:
	ai = aF
	aj = c
	ak = a4
	al = k
	am = h
	an = 498
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a2:
	pb = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pb
	pc = m.G1
	pd = m.G10
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+67404, b+16)
	a = m.M
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a3:
	p = jE
	v = k
	q = c
	r = h
	w = n
	E = jF
	aI = jG
	z = jH
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
	goto a
a4:
	if je != 0 {
		goto dp
	}
	aF = d
U:
	o5 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[244])))
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jw == 0 {
		goto dq
	}
	o7 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, i, jv)
	a = m.M
	ad = o7
dr:
	if ad == 0 {
		goto a1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jx {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	cb = m.Env.PyObject_VectorcallMethod(m, pa, b+96, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto V
	}
	dK = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		jA = dK
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jz {
		goto V
	}
	jA = jz
dt:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if cb == 0 {
		goto a1
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	jE = aF
	jF = o
	jG = x
	jH = e
	goto a3
s:
	ai = d
	aj = c
	ak = b8
	al = k
	am = h
	an = b9
	ao = e
	ap = n
	aq = j
	ar = l
	goto c
a5:
	bz = k
	bA = 508
	bB = n
	bC = au
	goto j
a6:
	ai = d
	aj = c
	ak = b6
	al = k
	am = h
	an = i0
	ao = aL
	ap = n
	aq = j
	ar = l
	goto c
a7:
	jE = d
	jF = jc
	jG = l
	jH = jd
	goto a3
g:
	ah = 0
	goto d
du:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ah = base.B2i32(ot-ou == 0)
	goto d
u:
	ik = 0
	if bu < ik {
		jI = ik
		jJ = B
		jK = b2
		goto aZ
	}
	ah = bu
	goto d
aK:
	or = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	os = Fn9209(m, or)
	a = m.M
	bu = os
	goto u
c3:
	if c == B {
		ah = 1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G35
	if h4 != oh {
		goto dv
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(dy) {
		goto dw
	}
	h5 = 1
	oi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_eq(bI, base.F64_convert_i32_s(oi*(h5-dy&3))) != 0 {
		ah = h5
		goto d
	}
	goto g
aI:
	hH = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[241])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[253])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dv, n3)
	a = m.M
	if br == 0 {
		goto dx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hI {
		ax = br
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hI + 1
	ax = br
a8:
	n7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[254])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hM == 0 {
		goto dy
	}
	n9 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ax, hL)
	a = m.M
	ay = n9
dz:
	hN = 495
	if ay != 0 {
		goto dA
	}
	jQ = ax
	jR = k
	jS = hN
	jT = n
	jU = au
	goto aP
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dB:
	gE = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	A = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if A != 0 {
		goto dC
	}
	bz = k
	bA = 514
	bB = n
	bC = au
	goto j
c2:
	ne = m.G35
	if gA == ne {
		pK = *(*float64)(unsafe.Add(a, uint32(c)+8))
		du = base.F64_eq(pK, float64(0))
		goto aJ
	}
	gB = 0
	nf = m.Env.PyObject_RichCompare(m, c, gz, int32(2))
	a = m.M
	gC = Fn9209(m, nf)
	a = m.M
	if gB <= gC {
		du = gC
		goto aJ
	}
	b8 = gB
	b9 = 493
	goto s
dC:
	if o == 0 {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gH {
		goto W
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	if gI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ni = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[238])))
	if A == gJ {
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nj = m.G36
	if gK != nj {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dj = nk & 1
bb:
	if dj != 0 {
		goto ba
	}
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[257])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[238])))
	gP = Fn9228(m, A, nq)
	a = m.M
	if gN <= gP {
		goto dE
	}
	b0 = gN
	b1 = gO
X:
	hC = b0
	hD = b1
	hE = e
dF:
	hF = 0
	do = hF
	dp = hC
	dq = k
	dr = hD
	ds = hE
	dt = hF
bd:
	K = d
	L = do
	N = c
	O = dp
	P = dq
	Q = 0
	D = h
	R = dr
	S = A
	T = ds
	U = n
	V = j
	W = l
	X = dt
	goto b
be:
	do = 0
	dp = hz
	dq = hA
	dr = hB
	ds = e
	dt = au
	goto bd
v:
	hz = 0
	hA = bY
	hB = bZ
	goto be
bf:
	bY = k
	bZ = 520
	goto v
bg:
	hC = bW
	hD = hd
	hE = aK
	goto dF
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if dn == 0 {
		goto bh
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if nS == 0 {
		goto bh
	}
	hr = m.G5
	bo = m.Env.PySlice_New(m, hr, A, hr)
	a = m.M
	if bo == 0 {
		goto bi
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bp = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	if bp == 0 {
		goto bi
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hu {
		goto bk
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	if hv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	bq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bq != 0 {
		goto dG
	}
	bY = bp
	bZ = 526
	goto v
dE:
	if gP != 0 {
		goto bc
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[258])))
	hp = 0
	nQ = m.G23
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	Fn9132(m, nR, nP, hp)
	a = m.M
	b0 = hp
	b1 = gO
	goto X
ba:
	gQ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[241])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[242])))
	ns = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dk, ns)
	a = m.M
	if bm == 0 {
		goto dH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gR {
		av = bm
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gR + 1
	av = bm
bl:
	nw = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[259])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gV == 0 {
		goto dI
	}
	ny = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, av, gU)
	a = m.M
	aw = ny
dJ:
	gW = 520
	if aw != 0 {
		goto dK
	}
	hz = av
	hA = k
	hB = gW
	goto be
dD:
	nl = m.G35
	if gK == nl {
		pL = *(*float64)(unsafe.Add(a, uint32(A)+8))
		dj = base.F64_eq(pL, float64(0))
		goto bb
	}
	gL = 0
	nm = m.Env.PyObject_RichCompare(m, A, gJ, int32(2))
	a = m.M
	gM = Fn9209(m, nm)
	a = m.M
	if gL <= gM {
		dj = gM
		goto bb
	}
	b0 = gL
	b1 = 519
	goto X
dH:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dL
	}
	nt = m.G11
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gS, nu)
	a = m.M
	if nv == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gT = Fn9101(m, dk)
	a = m.M
	if gT == 0 {
		goto bf
	}
	av = gT
	goto bl
dI:
	nz = m.Env.PyObject_GetAttr(m, av, gU)
	a = m.M
	aw = nz
	goto dJ
dK:
	gX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nB = m.G43
	if nA == nB {
		goto dM
	}
	bn = aw
	a1 = 0
	g3 = -2147483647
	g4 = bP
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	aK = Fn9090(m, bn, g4, g3)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto bn
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	bW = 0
	if aK == bW {
		b0 = bW
		b1 = gW
		goto X
	}
	if e == 0 {
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	nE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[246])))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if hc == 0 {
		goto dO
	}
	nG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, i, hb)
	a = m.M
	F = nG
dP:
	hd = 521
	if F == 0 {
		goto bg
	}
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = he + 1
dQ:
	nI = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[244])))
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if hg == 0 {
		goto dR
	}
	nK = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, i, hf)
	a = m.M
	a2 = nK
dS:
	if a2 != 0 {
		goto dT
	}
	do = F
	dp = bW
	dq = k
	dr = hd
	ds = aK
	dt = F
	goto bd
dM:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gZ {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gZ + 1
dU:
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g0 + 1
dV:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		goto bo
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	bn = dl
	a1 = dm
	g3 = 2
	g4 = b + 96
	goto dN
dO:
	nH = m.Env.PyObject_GetAttr(m, i, hb)
	a = m.M
	F = nH
	goto dP
dR:
	nL = m.Env.PyObject_GetAttr(m, i, hf)
	a = m.M
	a2 = nL
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	bX = m.Env.PyObject_VectorcallMethod(m, nN, b+96, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto bp
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hj {
		goto bq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hk
	if hk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		goto br
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	if bX == 0 {
		goto bg
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hn {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ho
	if ho != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	jc = A
	jd = aK
	goto a7
bi:
	bY = k
	bZ = 525
	goto v
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	nW = m.G1
	nX = m.G10
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_Format(m, nY, nW+67404, b)
	a = m.M
	bY = k
	bZ = 525
	goto v
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dW:
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = d
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dO = bp
	dP = bq
	dQ = A
	dR = e
	goto O
dx:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto dX
	}
	n4 = m.G11
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hJ, n5)
	a = m.M
	if n6 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hK = Fn9101(m, dv)
	a = m.M
	if hK == 0 {
		goto a0
	}
	ax = hK
	goto a8
dy:
	oa = m.Env.PyObject_GetAttr(m, ax, hL)
	a = m.M
	ay = oa
	goto dz
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	ob = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oc = m.G43
	if ob == oc {
		goto dY
	}
	a3 = 0
	bs = ay
	hU = -2147483647
	hV = bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	x = Fn9090(m, bs, hV, hU)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hW {
		goto aa
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hX
	if hX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hY {
		goto bt
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ
	if hZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bt:
	a4 = 0
	if x == a4 {
		b8 = a4
		b9 = hN
		goto s
	}
	if l == 0 {
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h0 {
		goto ab
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h1
	if h1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	od = m.G31
	if x == od {
		goto bu
	}
	oe = m.G30
	if x == oe {
		goto bu
	}
	of = m.G5
	if x != of {
		goto d0
	}
bu:
	og = m.G31
	je = base.B2i32(x == og)
	goto a4
dY:
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ + 1
d1:
	hR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hR + 1
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hS {
		goto bv
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	if hT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	a3 = dx
	bs = dw
	hU = 2
	hV = b + 96
	goto dZ
d0:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if h2 <= h3 {
		je = h3
		goto a4
	}
	cg = d
	ch = h2
	ci = c
	cj = 0
	ck = k
	cl = h
	cm = 496
	cn = e
	co = n
	cp = j
	cq = x
	goto p
dv:
	oo = m.G36
	if h4 != oo {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b4 != dz {
		goto d3
	}
	bt = int32(uint32(b4) >> 3)
d4:
	if bt == 0 {
		ah = 1
		goto d
	}
	if bt == 1 {
		goto du
	}
	ig = bt << 2
	ih = 8
	dA = c + ig + ih
	dB = bt
	dC = B + ig + ih
d5:
	op = *(*int32)(unsafe.Add(a, uint32(dA)))
	oq = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = op - oq
	if uint32(dB) < 2 {
		goto d6
	}
	ij = -4
	if ii == 0 {
		dA = dA + ij
		dB = dB + -1
		dC = dC + ij
		goto d5
	}
d6:
	ah = base.B2i32(ii == 0)
	goto d
dw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bI)<<1) {
		goto g
	}
	h6 = dy & 3
	if base.F64_ge(bI, float64(0)) == 0 {
		goto d7
	}
	if 1 < uint32(h6) {
		goto g
	}
	if base.F64_lt(bI, float64(1.073741824e+09)) != 0 {
		goto g
	}
d8:
	az = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	if az != 0 {
		goto d9
	}
	h7 = 0
	K = d
	L = h7
	N = c
	O = h7
	P = k
	Q = B
	D = h
	R = b2
	S = o
	T = e
	U = n
	V = j
	W = l
	X = au
	goto b
d7:
	if h6 == 0 {
		goto g
	}
	if base.F64_gt(bI, float64(-1.073741824e+09)) != 0 {
		goto g
	}
	goto d8
d9:
	oj = m.G31
	if az == oj {
		goto bw
	}
	ok = m.G30
	if az == ok {
		goto bw
	}
	ol = m.G5
	if az != ol {
		goto ea
	}
bw:
	om = m.G31
	b3 = base.B2i32(az == om)
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		bu = b3
		goto u
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		bu = b3
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bu = b3
	goto u
ea:
	on = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	b3 = on
	goto eb
d3:
	ia = 3
	ib = b4 & ia
	if ib != dz&ia {
		ah = 0
		goto d
	}
	ic = 0
	id = 3
	ie = int32(uint32(b4) >> (uint(id) % 32))
	if base.B2i32(ie-int32(uint32(dz)>>(uint(id)%32)) != ic)&base.B2i32(ib != 1) != 0 {
		ah = ic
		goto d
	}
	bt = ie
	goto d4
c4:
	iD = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[241])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[242])))
	oH = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oG, dF, oH)
	a = m.M
	if bv == 0 {
		goto ec
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iE {
		aA = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE + 1
	aA = bv
bx:
	oL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[262])))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iI == 0 {
		goto ed
	}
	oN = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aA, iH)
	a = m.M
	aB = oN
ee:
	iJ = 508
	if aB != 0 {
		goto ef
	}
	kB = aA
	kC = k
	kD = iJ
	kE = n
	kF = au
	goto cn
c5:
	oy = m.Env.PyObject_GetAttr(m, i, in)
	a = m.M
	ac = oy
	goto c6
ec:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto eg
	}
	oI = m.G11
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, iF, oJ)
	a = m.M
	if oK == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iG = Fn9101(m, dF)
	a = m.M
	if iG == 0 {
		goto a5
	}
	aA = iG
	goto bx
ed:
	oO = m.Env.PyObject_GetAttr(m, aA, iH)
	a = m.M
	aB = oO
	goto ee
ef:
	iK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iK {
		goto by
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iL
	if iL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	oP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oQ = m.G43
	if oP == oQ {
		goto eh
	}
	bw = aB
	a5 = 0
	iQ = -2147483647
	iR = bP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	aL = Fn9090(m, bw, iR, iQ)
	a = m.M
	if a5 == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iS {
		goto ac
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iT
	if iT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ac:
	iU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iU {
		goto bz
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iV
	if iV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bz:
	b6 = 0
	if aL == b6 {
		b8 = b6
		b9 = iJ
		goto s
	}
	if e == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	oR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[246])))
	oS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iZ == 0 {
		goto ej
	}
	oT = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, i, iY)
	a = m.M
	G = oT
ek:
	i0 = 509
	if G == 0 {
		goto a6
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i1 + 1
el:
	oV = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[244])))
	oW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i3 == 0 {
		goto em
	}
	oX = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i, i2)
	a = m.M
	a6 = oX
en:
	if a6 != 0 {
		goto eo
	}
	K = d
	L = G
	N = c
	O = b6
	P = k
	Q = 0
	D = h
	R = i0
	S = o
	T = aL
	U = n
	V = j
	W = l
	X = G
	goto b
eh:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iN + 1
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	bw = dG
	a5 = dH
	iQ = 2
	iR = b + 96
	goto ei
ej:
	oU = m.Env.PyObject_GetAttr(m, i, iY)
	a = m.M
	G = oU
	goto ek
em:
	oY = m.Env.PyObject_GetAttr(m, i, i2)
	a = m.M
	a6 = oY
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	b7 = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483645), int32(0))
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		goto bB
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i6 {
		goto bC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i7
	if i7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bC:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	if b7 == 0 {
		goto a6
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	jc = o
	jd = aL
	goto a7
dp:
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
er:
	jg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a7 = m.Env.PyObject_VectorcallMethod(m, o2, b+96, int32(-2147483646), int32(0))
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jh {
		goto bE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ji
	if ji != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bE:
	dI = 497
	if a7 == 0 {
		goto t
	}
	jj = m.Env.PyObject_Size(m, a7)
	a = m.M
	if jj == -1 {
		jL = a4
		jM = a7
		jN = dI
		jO = x
		goto aY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jk {
		goto bF
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jl
	if jl != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jm)+56))
	if dJ == 0 {
		goto a2
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if o3 == 0 {
		goto a2
	}
	jn = 0
	bx = m.Env.PyLong_FromSsize_t(m, jn-jj)
	a = m.M
	if bx == jn {
		goto t
	}
	jo = m.G5
	by = m.Env.PySlice_New(m, jo, bx, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jp {
		goto bG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jq
	if jq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	if by == 0 {
		goto t
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ca = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jr {
		goto bH
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = js
	if js != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	if ca == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		aF = ca
		goto U
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		aF = ca
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = ca
	goto U
dq:
	o8 = m.Env.PyObject_GetAttr(m, i, jv)
	a = m.M
	ad = o8
	goto dr
ch:
	kw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kw <= cf {
		goto aE
	}
	if cf <= kw>>1 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kx {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kx + 1
es:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+cf<<2))) = d
	dO = f
	dP = g
	dQ = o
	dR = e
	goto O
ci:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto et
	}
	pi = m.G11
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, jZ, pj)
	a = m.M
	if pk == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	j0 = Fn9101(m, dL)
	a = m.M
	if j0 == 0 {
		goto au
	}
	aC = j0
	goto ar
cj:
	po = m.Env.PyObject_GetAttr(m, aC, j1)
	a = m.M
	aD = po
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j4 {
		goto bI
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j5
	if j5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bI:
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G43
	if pp == pq {
		goto eu
	}
	a8 = 0
	bE = aD
	ka = -2147483647
	kb = bP
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	aM = Fn9090(m, bE, kb, ka)
	a = m.M
	if a8 == 0 {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kc {
		goto ae
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kd
	if kd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ae:
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ke {
		goto bJ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kf
	if kf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bJ:
	cd = 0
	if aM == cd {
		ba = cd
		bb = j3
		goto e
	}
	if e == 0 {
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto af
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kh
	if kh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	pr = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[246])))
	ps = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if kj == 0 {
		goto ew
	}
	pt = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, i, ki)
	a = m.M
	H = pt
ex:
	kk = 484
	if H == 0 {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kl {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kl + 1
ey:
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[244])))
	pw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto ez
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, i, km)
	a = m.M
	a9 = px
eA:
	if a9 != 0 {
		goto eB
	}
	K = d
	L = H
	N = c
	O = cd
	P = f
	Q = H
	D = h
	R = kk
	S = o
	T = aM
	U = g
	V = j
	W = l
	X = 0
	goto b
eu:
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < j6 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = j6 + 1
eC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = j7 + 1
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	a8 = dN
	bE = dM
	ka = 2
	kb = b + 96
	goto ev
ew:
	pu = m.Env.PyObject_GetAttr(m, i, ki)
	a = m.M
	H = pu
	goto ex
ez:
	py = m.Env.PyObject_GetAttr(m, i, km)
	a = m.M
	a9 = py
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	ce = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483645), int32(0))
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ko {
		goto bL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kp
	if kp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bM
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bM:
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ks {
		goto bN
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kt
	if kt != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bN:
	if ce == 0 {
		goto av
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ku {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kv
	if kv != 0 {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	dO = f
	dP = g
	dQ = o
	dR = aM
	goto O
}
