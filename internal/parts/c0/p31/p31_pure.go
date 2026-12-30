//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p30"
	"unsafe"
)

func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kH, b, et, kI, dl, dm, eu, dn, ev, do, kJ, kK, ew, kL, ex, kM int32
	var ey, dp, kN, cG, kO, kP, kQ, cH, ez, eA, cI, eB, dq, dr, eC, kR int32
	var eD, kS, eE, al, d, eF, kT, eG, kU, ds, kV, bE, eH, aD, kW, eI int32
	var eJ, eK, kX, kY, kZ, cJ, eL, eM, eN, eO, k0, k1, k2, eP, O, k3 int32
	var k4, dt, du, eQ, eR, eS, eT, bF, eU, aE, eV, eW, cK, eX, eY, eZ int32
	var e0, k5, e1, k6, e2, k7, c, e3, k8, am, e4, k9, la, e, e5, e6 int32
	var e7, e8, e9, U, lb, lc, ld, le, fa, fb, fc, lf, fd, fe, lg, lh int32
	var li, lj, ff, fg, fh, fi, lk, dv, ll, bG, fj, fk, fl, lm, ln, lo int32
	var fm, fn, fo, bH, lp, lq, H, fp, fq, lr, fr, fs, ls, lt, lu, ft int32
	var lv, fu, lw, bI, fv, fw, fx, lx, dw, ly, bJ, fy, fz, fA, lz, lA int32
	var lB, dx, fB, lC, fC, lD, fD, lE, lF, an, fE, lG, lH, fF, fG, fH int32
	var fI, lI, lJ, bK, aF, fJ, lK, lL, fK, fL, fM, fN, fO, fP, lM, fQ int32
	var lN, fR, lO, lP, ao, dy, o, fS, fT, lQ, fU, lR, lS, lT, lU, bL int32
	var dz, fV, fW, lV, fX, lW, lX, lY, lZ, l4, fY, l5, fZ, l6, bM, f0 int32
	var f1, l7, f2, aG, cL, f3, f4, l8, f5, l9, f6, ma, mb, V, f7, f8 int32
	var f9, mc, md, me, mf, mg, mh, mi, P, ga, gb, mj, gc, mk, gd, ml int32
	var mm, ap, cM, cN, ge, gf, gg, mn, mo, aH, gh, gi, gj, gk, gl, gm int32
	var mp, mq, t, mr, gn, ms, gp, mt, mu, W, cO, dA, bN, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, mv, gz, mw, gA, mx, my, aq, gB, gC, gD int32
	var aI, aJ, gE, gF, gG, gH, gI, mz, mA, bO, ar, gJ, gK, mB, mC, dB int32
	var dC, gL, gM, gN, gO, dD, bP, gP, gQ, cP, gR, gS, gT, gU, gV, bQ int32
	var gW, s, gX, bR, aK, bS, bT, bU, dE, dF, dG, dH, aL, gY, mD, mE int32
	var X, mF, mG, dI, dJ, gZ, g0, g1, g2, bV, dK, g3, g4, h, g5, g6 int32
	var dL, mH, g7, mI, g8, mJ, mK, j, bW, mL, g9, mM, ha, mN, mO, k int32
	var hb, hc, hd, bX, mP, he, mQ, hf, mR, mS, i, cQ, hg, dM, mT, mU int32
	var aM, hh, hi, hj, hk, aN, hl, hm, hn, ho, mV, mW, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, g, Q, hC, mX, dN, mY, bY int32
	var hD, hE, mZ, m0, m1, hF, R, m2, m3, dO, dP, hG, hH, hI, hJ, bZ int32
	var aO, hK, hL, f, hM, hN, hO, hP, hQ, hR, hS, m4, m5, m6, hT, m7 int32
	var m8, S, m9, na, hU, hV, aP, hW, nb, cR, dQ, dR, hX, Y, hY, hZ int32
	var h0, h1, n, nc, nd, ne, h2, h3, nf, h4, h5, ng, nh, ni, h6, nj int32
	var h7, h8, nk, nl, nm, nn, l, h9, ia, ib, ic, no, np, id, dS, nq int32
	var ie, ig, nr, ns, nt, nu, nv, nw, nx, ny, ih, ii, nz, I, ij, ik int32
	var il, im, nA, nB, nC, q, in, io, ip, nD, nE, iq, dT, ir, is, it int32
	var iu, nF, nG, nH, nI, nJ, nK, nL, nM, b0, nN, cS, dU, iv, Z, K int32
	var iw, ix, nO, nP, nQ, nR, iy, iz, iA, iB, iC, iD, nS, nT, aQ, dV int32
	var iE, iF, iG, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, u, dW, iH int32
	var n4, n5, J, n6, n7, iI, iJ, iK, n8, cT, dX, iL, L, n9, oa, ob int32
	var iM, oc, od, T, oe, of, iN, iO, iP, iQ, og, aR, iR, oh, cU, dY int32
	var dZ, iS, aa, b1, oi, oj, d0, d1, iT, iU, iV, iW, b2, d2, iX, iY int32
	var cV, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, aS, b3, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, ab int32
	var ac, r, ad, ae, af, ag, jr, d3, ok, ol, p, js, jt, ju, jv, jw int32
	var om, on, b4, jx, oo, op, aT, jy, jz, jA, jB, jC, oq, or, aU, jD int32
	var jE, jF, jG, jH, jI, os, jJ, ot, jK, ou, ov, jL, jM, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, jN, jO, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, jP, jQ, jR, jS, ef, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, b5, b6, ah, b7, b8, b9, ca, cb, cc, cd, ce, cf, j8 int32
	var j9, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, ka, kb, bh, bi, bj, bk, bl, bm int32
	var ai, cs, bn, bo, bp, kc, kd, ke, ct, er, es, bq, kf, v, w, br int32
	var x, y, z, A, B, C, D, E, F, G, kg, dh, di, bs, bt, aj int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, kh, ki, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, ak, aC, N, kx, ky, dj, kz, kA, dk, kB, kC, cE int32
	var cF int32
	var ow, ox, oy, kD, kE, oz, oA, kF, kG int64
	var oB, oC, oD, oE float64
	_, _, _, _ = kQ, kW, kZ, mg
	kH = m.G0
	b = kH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	et = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kI
	ow = *(*int64)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ow
	if l3 == 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dl < 0 {
		goto x
	}
	if dl == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 117648
	kW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bz
	}
	eI = aD + 6360
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	if l2 < 1 {
		goto bB
	}
	eJ = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	if l2 < 1 {
		goto bD
	}
	eK = aD + 30796
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	kX = m.G10
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, aD+124823, b)
	a = m.M
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
y:
	eN = m.G1
	Fn389(m, eN+117629, 3337, eN+2451)
	a = m.M
	cE = 0
	cF = b
n:
	m.G0 = cF + 96
	return cE
f:
	kx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kx {
		goto ac
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ky
	if ky != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if dj == 0 {
		goto z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kz {
		goto z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kA
	if kA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(N)+76))
	if dk == 0 {
		cE = ak
		cF = N
		goto n
	}
	kB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kB {
		cE = ak
		cF = N
		goto n
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = kC
	if kC != 0 {
		cE = ak
		cF = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	cE = ak
	cF = N
	goto n
ad:
	if cz == 0 {
		goto A
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kj {
		goto A
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kk
	if kk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
A:
	if cy == 0 {
		goto B
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kl {
		goto B
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = km
	if km != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
B:
	if cC == 0 {
		goto C
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kn {
		goto C
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ko
	if ko != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	if cB == 0 {
		goto D
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kp {
		goto D
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kq
	if kq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	if cA == 0 {
		goto E
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kr {
		goto E
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ks
	if ks != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
E:
	if cD == 0 {
		goto F
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kt {
		goto F
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ku
	if ku != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
F:
	if cx == 0 {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kv {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kw
	if kw != 0 {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	ak = cu
	aC = cv
	N = cw
	goto f
e:
	kh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kh {
		goto ae
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ki
	if ki != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	cu = bA
	cv = bu
	cw = bv
	cx = bw
	cy = bx
	cz = by
	cA = bz
	cB = bB
	cC = bC
	cD = bD
	goto ad
af:
	bt = 0
	aj = e
	bu = c
	bv = b
	bw = bt
	bx = bt
	by = 0
	bz = bt
	bA = e
	bB = bt
	bC = bt
	bD = bt
	goto e
o:
	bs = 0
	aj = e
	bu = c
	bv = b
	bw = bs
	bx = bs
	by = dh
	bz = bs
	bA = di
	bB = bs
	bC = bs
	bD = bs
	goto e
a:
	kg = m.G1
	Fn389(m, kg+117629, D, kg+2451)
	a = m.M
	aj = x
	bu = y
	bv = b
	bw = z
	bx = A
	by = B
	bz = C
	bA = 0
	bB = E
	bC = F
	bD = G
	goto e
b:
	br = 0
	x = e
	y = c
	z = v
	A = br
	B = br
	C = br
	D = w
	E = br
	F = br
	G = br
	goto a
ag:
	v = kf
	w = 3354
	goto b
G:
	bq = 0
	aj = e
	bu = c
	bv = b
	bw = er
	bx = bq
	by = bq
	bz = bq
	bA = es
	bB = bq
	bC = bq
	bD = bq
	goto e
ah:
	v = 0
	w = 3362
	goto b
g:
	if ai == 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kc {
		goto H
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	ke = m.G1
	Fn389(m, ke+117629, cs, ke+2451)
	a = m.M
	ct = 0
	if bh == ct {
		cu = ct
		cv = bi
		cw = bj
		cx = ct
		cy = bk
		cz = bl
		cA = bm
		cB = bn
		cC = bo
		cD = bp
		goto ad
	}
	aj = bh
	bu = bi
	bv = bj
	bw = ct
	bx = bk
	by = bl
	bz = bm
	bA = ct
	bB = bn
	bC = bo
	bD = bp
	goto e
I:
	ka = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ka {
		bh = cg
		bi = ch
		bj = ci
		bk = cj
		bl = ck
		bm = cl
		ai = cm
		cs = cn
		bn = co
		bo = cp
		bp = cq
		goto g
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kb
	if kb != 0 {
		bh = cg
		bi = ch
		bj = ci
		bk = cj
		bl = ck
		bm = cl
		ai = cm
		cs = cn
		bn = co
		bo = cp
		bp = cq
		goto g
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	bh = cg
	bi = ch
	bj = ci
	bk = cj
	bl = ck
	bm = cl
	ai = cm
	cs = cn
	bn = co
	bo = cp
	bp = cq
	goto g
ai:
	if eq == 0 {
		bh = eg
		bi = eh
		bj = b
		bk = ei
		bl = ej
		bm = ek
		ai = el
		cs = em
		bn = en
		bo = eo
		bp = ep
		goto g
	}
	cg = eg
	ch = eh
	ci = b
	cj = ei
	ck = ej
	cl = ek
	cm = el
	cn = em
	co = en
	cp = eo
	cq = ep
	cr = eq
	goto I
h:
	if ah == 0 {
		goto J
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j8 {
		goto J
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j9
	if j9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	eg = b5
	eh = b6
	ei = ce
	ej = b7
	ek = b8
	el = b9
	em = ca
	en = cc
	eo = cd
	ep = cb
	eq = cf
	goto ai
aj:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	b5 = jV
	b6 = jW
	ah = jX
	b7 = jZ
	b8 = j0
	b9 = j1
	ca = j2
	cb = j3
	cc = j4
	cd = j5
	ce = j6
	cf = j7
	goto h
ak:
	jT = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jT {
		b5 = e
		b6 = c
		ah = c6
		b7 = c8
		b8 = c9
		b9 = da
		ca = db
		cb = dc
		cc = dd
		cd = de
		ce = df
		cf = dg
		goto h
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jU
	if jU != 0 {
		b5 = e
		b6 = c
		ah = c6
		b7 = c8
		b8 = c9
		b9 = da
		ca = db
		cb = dc
		cc = dd
		cd = de
		ce = df
		cf = dg
		goto h
	}
	jV = e
	jW = c
	jX = c6
	jY = c7
	jZ = c8
	j0 = c9
	j1 = da
	j2 = db
	j3 = dc
	j4 = dd
	j5 = de
	j6 = df
	j7 = dg
	goto aj
c:
	c6 = as
	c7 = at
	c8 = au
	c9 = av
	da = 0
	db = aw
	dc = ax
	dd = ay
	de = az
	df = aA
	dg = aB
	goto ak
al:
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3375
	E = i
	F = k
	G = Q
	goto a
K:
	cg = e
	ch = c
	ci = b
	cj = j
	ck = h
	cl = g
	cm = 0
	cn = 3377
	co = i
	cp = k
	cq = f
	cr = ef
	goto I
am:
	x = e
	y = c
	z = jS
	A = j
	B = h
	C = g
	D = 3377
	E = i
	F = k
	G = f
	goto a
p:
	jP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jP {
		b5 = a5
		b6 = a6
		ah = a7
		b7 = a9
		b8 = ba
		b9 = bb
		ca = bc
		cb = bd
		cc = be
		cd = bf
		ce = bg
		cf = 0
		goto h
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jQ
	jR = 0
	if jQ != 0 {
		b5 = a5
		b6 = a6
		ah = a7
		b7 = a9
		b8 = ba
		b9 = bb
		ca = bc
		cb = bd
		cc = be
		cd = bf
		ce = bg
		cf = jR
		goto h
	}
	jV = a5
	jW = a6
	jX = a7
	jY = a8
	jZ = a9
	j0 = ba
	j1 = bb
	j2 = bc
	j3 = bd
	j4 = be
	j5 = bf
	j6 = bg
	j7 = jR
	goto aj
L:
	a5 = d5
	a6 = c
	a7 = d6
	a8 = d4
	a9 = d8
	ba = d9
	bb = ea
	bc = eb
	bd = ec
	be = ed
	bf = ee
	bg = d7
	goto p
i:
	if aV != 0 {
		goto bF
	}
	bh = aW
	bi = c
	bj = b
	bk = aX
	bl = aY
	bm = aZ
	ai = a0
	cs = a1
	bn = a3
	bo = a4
	bp = a2
	goto g
an:
	if fd == 0 {
		goto bG
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fe + 1
	goto af
M:
	fc = m.G1
	Fn389(m, fc+117629, 3341, fc+2451)
	a = m.M
	lf = m.G5
	ak = 0
	aC = lf
	N = b
	goto f
q:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	k8 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[2])))
	if am == 0 {
		e9 = d
		goto bI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e4 + 1
bJ:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[3])))
	e = m.Env.PyObject_VectorcallMethod(m, la, b+80, int32(-2147483647), am)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto ao
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	if e6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto ap
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	if e != 0 {
		goto bK
	}
	e9 = 0
bI:
	U = 0
	aV = e9
	aW = U
	aX = U
	aY = U
	aZ = U
	a0 = U
	a1 = 3344
	a2 = U
	a3 = U
	a4 = U
	goto i
N:
	k3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k4 = m.G43
	if k3 == k4 {
		goto bL
	}
	bF = O
	eU = b + 84
	aE = 0
	eV = -2147483648
bM:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	cK = Fn400(m, bF, eU, eV)
	a = m.M
	if aE == eW {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	if cK == 0 {
		goto M
	}
	k5 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < e1 {
		c = cK
		goto q
	}
	k6 = m.G5
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = e2
	if e2 != 0 {
		c = cK
		goto q
	}
	k7 = m.G5
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	c = cK
	goto q
bN:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto bO
	}
	k0 = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, eO, k1)
	a = m.M
	if k2 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	eP = Fn411(m, ds)
	a = m.M
	if eP == 0 {
		goto M
	}
	O = eP
	goto N
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eF + 1
bP:
	kT = m.G5
	if al != kT {
		c = al
		goto q
	}
	eG = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[4])))
	ds = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[5])))
	kV = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, kU, ds, kV)
	a = m.M
	if bE == 0 {
		goto bN
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eH {
		O = bE
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eH + 1
	O = bE
	goto N
Z:
	switch l2 + -1 {
	case 0:
		dq = 0
		goto ar
	case 1:
		goto bQ
	default:
		goto by
	}
x:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH == 0 {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto m
aa:
	do = 0
	kJ = m.G1
	kK = Fn526(m, l3, l1+l2<<2, b+80, do, b+72, l2, dl, kJ+117648, do)
	a = m.M
	if kK < do {
		goto x
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ew != 0 {
		dp = ew
		goto bR
	}
	kL = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < ex {
		goto bS
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = ex + 1
bS:
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ey
	dp = ey
bR:
	if l2 != 0 {
		al = dp
		goto r
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if kN != 0 {
		al = dp
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 117648
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 125401
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, cG+124823, b+48)
	a = m.M
	goto x
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ev {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ev + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	goto aa
bx:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < eu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = eu + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	goto ab
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eC + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	if dq != 0 {
		al = dq
		goto r
	}
	kR = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < eD {
		goto bW
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = eD + 1
bW:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	al = eE
	goto r
bQ:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eB {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eB + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	dq = cI
	goto ar
bz:
	eI = aD + 7330
	goto bA
bB:
	eJ = 1
	goto bC
bD:
	eK = aD + 125401
	goto bE
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(O)+8))
	du = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eQ + 1
bY:
	eR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	bF = dt
	eU = b + 80
	aE = du
	eV = 1
	goto bM
bK:
	lb = m.G31
	if e == lb {
		goto at
	}
	lc = m.G30
	if e == lc {
		goto at
	}
	ld = m.G5
	if e != ld {
		goto b0
	}
at:
	le = m.G31
	fd = base.B2i32(e == le)
	goto an
b0:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fa <= fb {
		fd = fb
		goto an
	}
	v = fa
	w = 3345
	goto b
bG:
	lg = m.G31
	if d == lg {
		goto au
	}
	lh = m.G30
	if d == lh {
		goto au
	}
	li = m.G5
	if d != li {
		goto b1
	}
au:
	lj = m.G31
	fh = base.B2i32(d == lj)
b2:
	if fh != 0 {
		goto b3
	}
	fi = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[4])))
	dv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[6])))
	ll = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dv, ll)
	a = m.M
	if bG == 0 {
		goto b4
	}
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fk {
		dh = fj
		di = bG
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fk + 1
	dh = fj
	di = bG
	goto o
b1:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ff <= fg {
		fh = fg
		goto b2
	}
	v = ff
	w = 3349
	goto b
b3:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
b5:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	H = m.Env.PyObject_VectorcallMethod(m, lq, b+80, int32(-2147483647), bH)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto av
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	if H != 0 {
		goto b6
	}
	v = bH
	w = 3353
	goto b
b4:
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		goto aw
	}
	lm = m.G11
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, fl, ln)
	a = m.M
	if lo != 0 {
		goto b7
	}
	v = 0
	w = 3350
	goto b
aw:
	fm = 0
	fn = Fn411(m, dv)
	a = m.M
	if fn != 0 {
		er = fm
		es = fn
		goto G
	}
	v = fm
	w = 3350
	goto b
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
b6:
	lr = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[8])))
	if H != fr {
		goto b8
	}
	bI = 1
s:
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fv {
		goto ax
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fw
	if fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	if bI == 0 {
		goto b9
	}
	fx = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[4])))
	dw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[9])))
	ly = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, lx, dw, ly)
	a = m.M
	if bJ == 0 {
		goto ca
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fz {
		dh = fy
		di = bJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fz + 1
	dh = fy
	di = bJ
	goto o
ay:
	jN = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jN {
		aV = cW
		aW = e
		aX = cX
		aY = cY
		aZ = cZ
		a0 = c0
		a1 = c1
		a2 = c2
		a3 = c3
		a4 = c4
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jO
	if jO != 0 {
		aV = cW
		aW = e
		aX = cX
		aY = cY
		aZ = cZ
		a0 = c0
		a1 = c1
		a2 = c2
		a3 = c3
		a4 = c4
		goto i
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	aV = cW
	aW = e
	aX = cX
	aY = cY
	aZ = cZ
	a0 = c0
	a1 = c1
	a2 = c2
	a3 = c3
	a4 = c4
	goto i
t:
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jr {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jr + 1
cb:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), d3)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto az
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jt
	if jt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if p != 0 {
		goto cc
	}
	x = r
	y = c
	z = d3
	A = ac
	B = ag
	C = ad
	D = 3382
	E = ae
	F = af
	G = ab
	goto a
aA:
	ab = jn
	ac = jk
	r = jq
	ad = jm
	ae = jo
	af = jp
	ag = jl
	goto t
aB:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	jk = jd
	jl = je
	jm = jf
	jn = jg
	jo = jh
	jp = ji
	jq = jj
	goto aA
cd:
	hz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hz {
		goto aC
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hA
	if hA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	hB = b + 80 | 4
	g = hp
	Q = 0
P:
	hC = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[4])))
	dN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[11])))
	mY = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, mX, dN, mY)
	a = m.M
	if bY == 0 {
		goto ce
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		R = bY
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hD + 1
	R = bY
aD:
	m2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m3 = m.G43
	if m2 == m3 {
		goto cf
	}
	bZ = R
	aO = 0
	hK = -2147483645
	hL = hB
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	f = Fn400(m, bZ, hL, hK)
	a = m.M
	if aO == 0 {
		goto Q
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hM {
		goto Q
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hN
	if hN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	hO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hO {
		goto aE
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hP
	if hP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aE:
	hQ = 0
	if f != 0 {
		goto ch
	}
	x = e
	y = c
	z = hQ
	A = j
	B = h
	C = g
	D = 3375
	E = i
	F = k
	G = Q
	goto a
aF:
	hy = 0
	a5 = e
	a6 = c
	a7 = hy
	a8 = hq
	a9 = hr
	ba = hs
	bb = hy
	bc = ht
	bd = hu
	be = hv
	bf = hw
	bg = hx
	goto p
ci:
	mP = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[12])))
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hf == 0 {
		goto cj
	}
	mR = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	i = mR
ck:
	if i != 0 {
		goto cl
	}
	cQ = 0
	x = e
	y = c
	z = cQ
	A = j
	B = h
	C = cQ
	D = 3369
	E = cQ
	F = k
	G = cQ
	goto a
aG:
	bX = 0
	hq = hb
	hr = hc
	hs = bX
	ht = hd
	hu = bX
	hv = bX
	hw = bX
	hx = bX
	goto aF
aH:
	gY = 3367
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[13])))
	X = Fn383(m, mE)
	a = m.M
	if X != 0 {
		goto cm
	}
	v = 0
	w = gY
	goto b
R:
	aL = 0
	cW = dE
	cX = aL
	cY = aL
	cZ = aL
	c0 = dF
	c1 = dG
	c2 = aL
	c3 = aL
	c4 = aL
	c5 = dH
	goto ay
j:
	dE = 0
	dF = bS
	dG = bT
	dH = bU
	goto R
b8:
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ls = m.G36
	if fs != ls {
		goto cn
	}
	lt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if lt&-6 != 8 {
		bI = 0
		goto s
	}
	lw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bI = base.B2i32(lw == 1)
	goto s
cn:
	lu = m.G35
	if fs == lu {
		oB = *(*float64)(unsafe.Add(a, uint32(H)+8))
		bI = base.F64_eq(oB, float64(1))
		goto s
	}
	ft = 0
	lv = m.Env.PyObject_RichCompare(m, H, fr, int32(2))
	a = m.M
	fu = Fn424(m, lv)
	a = m.M
	if ft <= fu {
		bI = fu
		goto s
	}
	bS = ft
	bT = 3353
	bU = H
	goto j
b9:
	lC = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[14])))
	lD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fD == 0 {
		goto co
	}
	lE = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	an = lE
cp:
	if an != 0 {
		goto cq
	}
	v = bH
	w = 3357
	goto b
ca:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cr
	}
	lz = m.G11
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, fA, lA)
	a = m.M
	if lB == 0 {
		kf = bH
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	dx = 0
	fB = Fn411(m, dw)
	a = m.M
	if fB == dx {
		kf = dx
		goto ag
	}
	er = dx
	es = fB
	goto G
co:
	lF = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	an = lF
	goto cp
cq:
	fE = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[8])))
	fF = Fn548(m, an, lH, 1)
	a = m.M
	if !(fE <= fF) {
		bS = fE
		bT = 3357
		bU = an
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if fF == 0 {
		goto cs
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fI + 1
ct:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[15])))
	bK = Fn383(m, lJ)
	a = m.M
	if bK != 0 {
		goto cu
	}
	aF = 0
	gq = c
	gr = aF
	gs = aF
	gt = 3358
	gu = aF
	gv = aF
	gw = aF
	gx = aF
cv:
	gy = 0
	as = gy
	at = gq
	au = gr
	av = gs
	aw = gt
	ax = gu
	ay = gv
	az = gw
	aA = gx
	aB = gy
	goto c
aJ:
	v = 0
	w = 3364
	goto b
cw:
	mv = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[16])))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if gA == 0 {
		goto cx
	}
	mx = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	aq = mx
cy:
	if aq == 0 {
		goto aK
	}
	gB = m.Env.PyObject_Size(m, aq)
	a = m.M
	if gB == -1 {
		gX = aq
		goto aL
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gC {
		goto aM
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gD
	if gD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	aI = m.Env.PyLong_FromSsize_t(m, gB)
	a = m.M
	if aI == 0 {
		goto aK
	}
	aJ = Fn627(m, W, aI)
	a = m.M
	if aJ == 0 {
		gX = aI
		goto aL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto aN
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aN:
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	gI = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[8])))
	bO = Fn394(m, aJ, mA, 1, gI)
	a = m.M
	if bO != 0 {
		goto cz
	}
	ar = 0
	c6 = ar
	c7 = t
	c8 = gI
	c9 = ar
	da = aJ
	db = cO
	dc = ar
	dd = ar
	de = ar
	df = ar
	dg = ar
	goto ak
cs:
	lM = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[16])))
	lN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fR == 0 {
		goto cA
	}
	lO = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, d, fQ)
	a = m.M
	ao = lO
cB:
	if ao == 0 {
		goto ah
	}
	dy = 0
	o = Fn540(m, ao, dy, dy)
	a = m.M
	if o != 0 {
		goto cC
	}
	bS = dy
	bT = 3362
	bU = ao
	goto j
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	fJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	fK = m.Env.PyObject_VectorcallMethod(m, lL, b+80, int32(-2147483645), int32(0))
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aP
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	fN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fN {
		goto aQ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fO
	if fO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aQ:
	fP = 0
	if fK != 0 {
		er = fP
		es = fK
		goto G
	}
	v = fP
	w = 3358
	goto b
cA:
	lP = m.Env.PyObject_GetAttr(m, d, fQ)
	a = m.M
	ao = lP
	goto cB
cC:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	lQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[19])))
	if o != fU {
		goto cD
	}
	cL = 1
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto aS
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f4
	if f4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aS:
	if cL == 0 {
		goto aH
	}
	l8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[16])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if f6 == 0 {
		goto cE
	}
	ma = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, d, f5)
	a = m.M
	V = ma
cF:
	if V == 0 {
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if f8 == 0 {
		goto cG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	if f9 != 0 {
		goto cH
	}
cG:
	mc = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mc
	md = m.G1
	me = m.G10
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_Format(m, mf, md+82676, b+32)
	a = m.M
cI:
	hb = V
	hc = 0
	hd = 3362
	goto aG
cD:
	lR = m.G5
	if o == lR {
		cL = 0
		goto S
	}
	lS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lT = m.G17
	if lS != lT {
		goto cJ
	}
	lU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lU != 1 {
		goto cK
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dz = bL & 32
	fV = int32(uint32(bL)>>2) & 7
	if fV == 1 {
		goto cL
	}
	if fV != 2 {
		goto cM
	}
	if dz == 0 {
		goto cN
	}
	if bL&64 != 0 {
		goto cO
	}
	fW = 28
cP:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(o+fW))))
	bM = lV
u:
	if bM == 49 {
		f0 = 1
		goto cQ
	}
cK:
	f0 = 0
cQ:
	cL = f0
	goto S
cJ:
	f1 = 0
	l7 = m.Env.PyObject_RichCompare(m, o, fU, int32(2))
	a = m.M
	f2 = Fn424(m, l7)
	a = m.M
	if f1 <= f2 {
		cL = f2
		goto S
	}
	aG = 0
	aV = o
	aW = e
	aX = aG
	aY = aG
	aZ = aG
	a0 = f1
	a1 = 3362
	a2 = aG
	a3 = aG
	a4 = aG
	goto i
cM:
	if dz == 0 {
		goto cR
	}
	if bL&64 != 0 {
		goto cS
	}
	fY = 28
cT:
	fZ = o + fY
cU:
	l6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bM = l6
	goto u
cN:
	lZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(lZ))))
	bM = l4
	goto u
cL:
	if dz == 0 {
		goto cV
	}
	if bL&64 != 0 {
		goto cW
	}
	fX = 28
cX:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(o+fX))))
	bM = lW
	goto u
cO:
	fW = 20
	goto cP
cV:
	lX = *(*int32)(unsafe.Add(a, uint32(o)+28))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	bM = lY
	goto u
cW:
	fX = 20
	goto cX
cR:
	l5 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fZ = l5
	goto cU
cS:
	fY = 20
	goto cT
cE:
	mb = m.Env.PyObject_GetAttr(m, d, f5)
	a = m.M
	V = mb
	goto cF
cY:
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	mj = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[16])))
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if gd == 0 {
		goto cZ
	}
	ml = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, d, gc)
	a = m.M
	ap = ml
c0:
	cM = 0
	cN = 3362
	if ap == cM {
		bS = cM
		bT = cN
		bU = P
		goto j
	}
	ge = m.Env.PyObject_Size(m, ap)
	a = m.M
	if ge != -1 {
		goto c1
	}
	dE = ap
	dF = cM
	dG = cN
	dH = P
	goto R
cH:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[20])))
	P = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, V, mi)
	a = m.M
	if P != 0 {
		goto cY
	}
	goto cI
cZ:
	mm = m.Env.PyObject_GetAttr(m, d, gc)
	a = m.M
	ap = mm
	goto c0
c1:
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[21])))
	aH = Fn727(m, mo, ge+-1)
	a = m.M
	if aH == 0 {
		bS = cM
		bT = cN
		bU = P
		goto j
	}
	gh = 0
	gi = Fn757(m, P, aH)
	a = m.M
	if !(gh <= gi) {
		dE = aH
		dF = gh
		dG = cN
		dH = P
		goto R
	}
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gj {
		goto aV
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gk
	if gk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gl {
		goto aW
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gm
	if gm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	if gi == 0 {
		goto aH
	}
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[22])))
	t = Fn383(m, mq)
	a = m.M
	if t == 0 {
		goto aJ
	}
	mr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[23])))
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gp == 0 {
		goto c2
	}
	mt = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, d, gn)
	a = m.M
	W = mt
c3:
	cO = 3364
	dA = 0
	if W != 0 {
		goto cw
	}
	bN = 0
	gq = t
	gr = dA
	gs = bN
	gt = cO
	gu = bN
	gv = bN
	gw = bN
	gx = bN
	goto cv
c2:
	mu = m.Env.PyObject_GetAttr(m, d, gn)
	a = m.M
	W = mu
	goto c3
cx:
	my = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	aq = my
	goto cy
aK:
	aK = 0
	as = W
	at = t
	au = dA
	av = aK
	aw = cO
	ax = aK
	ay = aK
	az = aK
	aA = aK
	aB = aK
	goto c
aL:
	bR = 0
	as = W
	at = t
	au = dA
	av = bR
	aw = cO
	ax = bR
	ay = bR
	az = bR
	aA = bR
	aB = gX
	goto c
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	mB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mC = m.G43
	if mB == mC {
		goto c4
	}
	dD = 0
	bP = t
	gP = b + 84
	gQ = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	cP = Fn400(m, bP, gP, gQ)
	a = m.M
	Fn369(m, dD)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		goto aY
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gS
	if gS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aY:
	gT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gT {
		goto aZ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aZ:
	if cP == 0 {
		goto aJ
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if gV <= 1073741823 {
		goto c6
	}
	bQ = 0
	ab = 0
	ac = bQ
	r = cP
	ad = bQ
	ae = bQ
	af = bQ
	ag = bQ
	goto t
c4:
	dB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gL {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gL + 1
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gM + 1
c8:
	gN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gN {
		goto a0
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gO
	if gO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	dD = dC
	bP = dB
	gP = b + 80
	gQ = 2
	goto c5
c6:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gW
	s = 0
	if gW == s {
		jd = s
		je = s
		jf = s
		jg = s
		jh = s
		ji = s
		jj = cP
		goto aB
	}
	ab = s
	ac = s
	r = cP
	ad = s
	ae = s
	af = s
	ag = s
	goto t
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mG = m.G43
	if mF == mG {
		goto c9
	}
	bV = X
	dK = 0
	g3 = b + 84
	g4 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	h = Fn400(m, bV, g3, g4)
	a = m.M
	Fn369(m, dK)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a1:
	dL = 0
	if h == dL {
		v = dL
		w = gY
		goto b
	}
	mH = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[24])))
	mI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if g8 == 0 {
		goto db
	}
	mJ = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, h, g7)
	a = m.M
	j = mJ
dc:
	if j != 0 {
		goto dd
	}
	bW = 0
	x = e
	y = c
	z = dL
	A = bW
	B = h
	C = bW
	D = 3368
	E = bW
	F = bW
	G = bW
	goto a
c9:
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gZ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gZ + 1
de:
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g0 + 1
df:
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	bV = dI
	dK = dJ
	g3 = b + 80
	g4 = 2
	goto da
db:
	mK = m.Env.PyObject_GetAttr(m, h, g7)
	a = m.M
	j = mK
	goto dc
dd:
	mL = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[25])))
	mM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ha == 0 {
		goto dg
	}
	mN = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, h, g9)
	a = m.M
	k = mN
dh:
	if k != 0 {
		goto ci
	}
	hb = j
	hc = h
	hd = 3368
	goto aG
dg:
	mO = m.Env.PyObject_GetAttr(m, h, g9)
	a = m.M
	k = mO
	goto dh
cj:
	mS = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	i = mS
	goto ck
cl:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hg + 1
di:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aM = m.Env.PyObject_VectorcallMethod(m, mU, b+80, int32(-2147483647), dM)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		goto a3
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hi
	if hi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	if aM == 0 {
		hj = 0
		x = e
		y = c
		z = dM
		A = j
		B = h
		C = hj
		D = 3373
		E = i
		F = k
		G = hj
		goto a
	}
	hk = 0
	aN = Fn395(m, i, aM, hk)
	a = m.M
	if aN == 0 {
		hl = 0
		cg = e
		ch = c
		ci = b
		cj = j
		ck = h
		cl = hk
		cm = hl
		cn = 3373
		co = i
		cp = k
		cq = hl
		cr = aM
		goto I
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hm {
		goto a4
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hn
	if hn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	ho = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[27])))
	hp = Fn549(m, aN, mW, 2, ho)
	a = m.M
	if hp != 0 {
		goto cd
	}
	hq = aN
	hr = h
	hs = ho
	ht = 3373
	hu = 0
	hv = i
	hw = k
	hx = j
	goto aF
ce:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dj
	}
	mZ = m.G11
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = m.Env.PyErr_GivenExceptionMatches(m, hE, m0)
	a = m.M
	if m1 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	hF = Fn411(m, dN)
	a = m.M
	if hF == 0 {
		goto al
	}
	R = hF
	goto aD
cf:
	dO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hG + 1
dk:
	hH = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hH + 1
dl:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		goto a5
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	bZ = dO
	aO = dP
	hK = 4
	hL = b + 80
	goto cg
ch:
	if Q == 0 {
		goto T
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hR {
		goto T
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hS
	if hS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m5 = m.G36
	if m4 != m5 {
		goto dm
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if m6&2 != 0 {
		goto dn
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hT {
		aP = f
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hT + 1
	aP = f
a6:
	hW = m.Env.PyObject_Str(m, aP)
	a = m.M
	if hW == 0 {
		ef = aP
		goto K
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aP)))
	cR = hW
	dQ = nb
	dR = aP
do:
	if 1073741823 < dQ {
		Y = cR
		goto U
	}
	hX = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = hX
	if hX != 0 {
		Y = cR
		goto U
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	Y = cR
U:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if hY != -1 {
		goto dp
	}
	hZ = 0
	as = hZ
	at = Y
	au = h
	av = g
	aw = 3377
	ax = f
	ay = i
	az = k
	aA = j
	aB = hZ
	goto c
a7:
	if S == 0 {
		jS = hQ
		goto am
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	na = m.G17
	if m9 != na {
		aP = S
		goto a6
	}
	hU = *(*int32)(unsafe.Add(a, uint32(S)))
	if hU <= 1073741823 {
		goto dq
	}
	Y = S
	goto U
dm:
	m8 = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	S = m8
	goto a7
dn:
	m7 = Fn598(m, f)
	a = m.M
	S = m7
	goto a7
dq:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = hV
	cR = S
	dQ = hV
	dR = S
	goto do
dp:
	h0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h0 {
		goto a8
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h1
	if h1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	n = m.Env.PyLong_FromSsize_t(m, hY)
	a = m.M
	if n == 0 {
		jS = 0
		goto am
	}
	nc = m.G5
	if n == nc {
		goto dr
	}
	nd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ne = m.G36
	if nd != ne {
		goto V
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(h2) {
		goto ds
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(h3) {
		goto a9
	}
	nf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h4 = nf * (1 - h3&3)
	if h4 != 0 {
		goto dt
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h5 {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h5 + 1
	l = n
d:
	if l != 0 {
		goto du
	}
	h9 = 0
	as = h9
	at = n
	au = h
	av = g
	aw = 3377
	ax = f
	ay = i
	az = k
	aA = j
	aB = h9
	goto c
dr:
	nm = m.G5
	nn = m.Env.PyNumber_Subtract(m, nm, i)
	a = m.M
	l = nn
	goto d
V:
	nl = Fn422(m, n, i, 0)
	a = m.M
	l = nl
	goto d
a9:
	nj = m.G36
	h7 = *(*int32)(unsafe.Add(a, uint32(nj)+48))
	if h7 == 0 {
		goto V
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	if h8 == 0 {
		goto V
	}
	nk = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, n, i)
	a = m.M
	l = nk
	goto d
ds:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ni&1 == 0 {
		goto a9
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h6 {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h6 + 1
	l = n
	goto d
dt:
	ng = *(*int32)(unsafe.Add(a, uint32(n)+12))
	nh = m.Env.PyLong_FromSsize_t(m, ng*(1-h2&3)-h4)
	a = m.M
	l = nh
	goto d
du:
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	ic = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G36
	np = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[8])))
	if ic != no {
		goto dv
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dS&1 == 0 {
		goto dw
	}
	nq = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	I = nq
k:
	if I == 0 {
		ef = l
		goto K
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	il = 3377
	im = 0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[28])))
	nC = m.G5
	q = m.Env.PyNumber_Power(m, nB, I, nC)
	a = m.M
	if q != 0 {
		goto dx
	}
	as = im
	at = I
	au = h
	av = g
	aw = il
	ax = f
	ay = i
	az = k
	aA = j
	aB = 0
	goto c
dy:
	ih = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ie != 0 {
		goto dz
	}
	ii = ih
dA:
	nz = m.Env.PyLong_FromLong(m, ii+-1)
	a = m.M
	I = nz
	goto k
dv:
	nw = m.G35
	if ic != nw {
		goto dB
	}
	oC = *(*float64)(unsafe.Add(a, uint32(l)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(-1)))
	a = m.M
	I = nx
	goto k
dw:
	ie = dS & 2
	ig = int32(uint32(dS) >> 3)
	if ig == 1 {
		goto dy
	}
	if ig != 2 {
		goto dC
	}
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	kD = ox<<30 | oy
	if ie != 0 {
		goto dD
	}
	kE = kD
dE:
	nr = m.Env.PyLong_FromLongLong(m, kE+-1)
	a = m.M
	I = nr
	goto k
dC:
	ns = m.G36
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, l, id)
	a = m.M
	I = nv
	goto k
dD:
	kE = 0 - kD
	goto dE
dB:
	ny = m.Env.PyNumber_Subtract(m, l, id)
	a = m.M
	I = ny
	goto k
dz:
	ii = 0 - ih
	goto dA
dx:
	in = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < in {
		goto bc
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = io
	if io != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	ip = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nD = m.G36
	nE = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[29])))
	if ip != nD {
		goto dF
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dT&1 == 0 {
		goto dG
	}
	ir = *(*int32)(unsafe.Add(a, uint32(q)))
	if ir <= 1073741823 {
		goto dH
	}
	Z = q
W:
	K = m.Env.PyNumber_Remainder(m, f, Z)
	a = m.M
	if K != 0 {
		goto dI
	}
	as = im
	at = Z
	au = h
	av = g
	aw = il
	ax = f
	ay = i
	az = k
	aA = j
	aB = 0
	goto c
bd:
	if 1073741823 < dU {
		Z = cS
		goto W
	}
	iv = dU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iv
	if iv != 0 {
		Z = cS
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Z = cS
	goto W
v:
	if b0 == 0 {
		ef = q
		goto K
	}
	nN = *(*int32)(unsafe.Add(a, uint32(q)))
	cS = b0
	dU = nN
	goto bd
dF:
	nK = m.G35
	if ip != nK {
		goto dJ
	}
	oD = *(*float64)(unsafe.Add(a, uint32(q)+8))
	nL = m.Env.PyFloat_FromDouble(m, base.F64_mul(oD, float64(5)))
	a = m.M
	b0 = nL
	goto v
dG:
	if dT&-8 != 8 {
		goto dK
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dT&2 != 0 {
		goto dL
	}
	iu = it
dM:
	nF = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(iu)*5)
	a = m.M
	b0 = nF
	goto v
dH:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = is
	cS = q
	dU = is
	goto bd
dK:
	nG = m.G36
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+48))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	nJ = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, iq, q)
	a = m.M
	b0 = nJ
	goto v
dL:
	iu = 0 - it
	goto dM
dJ:
	nM = m.Env.PyNumber_Multiply(m, iq, q)
	a = m.M
	b0 = nM
	goto v
dI:
	iw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iw {
		goto be
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ix
	if ix != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	nO = m.G31
	if K == nO {
		goto bf
	}
	nP = m.G30
	if K == nP {
		goto bf
	}
	nQ = m.G5
	if K != nQ {
		goto dN
	}
bf:
	nR = m.G31
	iA = base.B2i32(K == nR)
dO:
	iB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iB {
		goto bg
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iC
	if iC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	if iA != 0 {
		goto dP
	}
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nS = m.G36
	nT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[30])))
	if iD != nS {
		goto dQ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dV&1 == 0 {
		goto dR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iE {
		b3 = aQ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iE + 1
	b3 = aQ
bh:
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jb {
		g = b3
		Q = f
		goto P
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jc
	if jc != 0 {
		g = b3
		Q = f
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = b3
	Q = f
	goto P
dN:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if iy <= iz {
		iA = iz
		goto dO
	}
	eg = e
	eh = c
	ei = j
	ej = h
	ek = g
	el = iy
	em = 3377
	en = i
	eo = k
	ep = f
	eq = K
	goto ai
l:
	if aS != 0 {
		b3 = aS
		goto bh
	}
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3379
	E = i
	F = k
	G = f
	goto a
bi:
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3380
	E = i
	F = k
	G = f
	goto a
bj:
	cW = u
	cX = j
	cY = h
	cZ = g
	c0 = i9
	c1 = 3380
	c2 = f
	c3 = i
	c4 = k
	c5 = ja
	goto ay
w:
	b1 = m.Env.PyNumber_Negative(m, g)
	a = m.M
	if b1 == 0 {
		d4 = u
		d5 = e
		d6 = aa
		d7 = j
		d8 = h
		d9 = g
		ea = L
		eb = dW
		ec = f
		ed = i
		ee = k
		goto L
	}
	oi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oj = m.G43
	if oi == oj {
		goto dS
	}
	b2 = u
	d2 = 0
	iX = -2147483645
	iY = hB
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	cV = Fn400(m, b2, iY, iX)
	a = m.M
	Fn369(m, d2)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i1 {
		goto bl
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i2
	if i2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bm:
	i5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bn:
	if cV == 0 {
		goto bi
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i7 {
		jk = j
		jl = h
		jm = g
		jn = f
		jo = i
		jp = k
		jq = cV
		goto aA
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i8
	if i8 != 0 {
		ab = f
		ac = j
		r = cV
		ad = g
		ae = i
		af = k
		ag = h
		goto t
	}
	jd = j
	je = h
	jf = g
	jg = f
	jh = i
	ji = k
	jj = cV
	goto aB
bo:
	if 1073741823 < dZ {
		aa = cU
		goto w
	}
	iS = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = iS
	if iS != 0 {
		aa = cU
		goto w
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	aa = cU
	goto w
X:
	iR = m.Env.PyObject_Str(m, aR)
	a = m.M
	if iR == 0 {
		i9 = L
		ja = aR
		goto bj
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aR)))
	cU = iR
	dY = aR
	dZ = oh
	goto bo
dU:
	iP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if iF != 0 {
		goto dV
	}
	iQ = iP
dW:
	og = m.Env.PyLong_FromLong(m, iQ+3)
	a = m.M
	aS = og
	goto l
dP:
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[31])))
	u = Fn383(m, n3)
	a = m.M
	if u == 0 {
		goto bi
	}
	dW = 3380
	iH = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[32])))
	J = Fn615(m, f, n5)
	a = m.M
	if J != 0 {
		goto dX
	}
	a5 = e
	a6 = c
	a7 = iH
	a8 = u
	a9 = h
	ba = g
	bb = 0
	bc = dW
	bd = f
	be = i
	bf = k
	bg = j
	goto p
dQ:
	nZ = m.G35
	if iD != nZ {
		goto dY
	}
	oE = *(*float64)(unsafe.Add(a, uint32(g)+8))
	n0 = m.Env.PyFloat_FromDouble(m, base.F64_add(oE, float64(3)))
	a = m.M
	aS = n0
	goto l
dR:
	iF = dV & 2
	iG = int32(uint32(dV) >> 3)
	if iG == 1 {
		goto dU
	}
	if iG != 2 {
		goto dZ
	}
	oz = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	oA = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	kF = oz<<30 | oA
	if iF != 0 {
		goto d0
	}
	kG = kF
d1:
	nU = m.Env.PyLong_FromLongLong(m, kG+3)
	a = m.M
	aS = nU
	goto l
dZ:
	nV = m.G36
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+48))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	aS = nY
	goto l
d0:
	kG = 0 - kF
	goto d1
dY:
	n1 = m.Env.PyNumber_InPlaceAdd(m, g, aQ)
	a = m.M
	aS = n1
	goto l
dX:
	n6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n7 = m.G36
	if n6 != n7 {
		goto d2
	}
	iI = *(*int32)(unsafe.Add(a, uint32(J)))
	if iI <= 1073741823 {
		goto d3
	}
	L = J
Y:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oa = m.G36
	if n9 != oa {
		goto d4
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ob&2 != 0 {
		goto d5
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		aR = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iM + 1
	aR = f
	goto X
bp:
	if 1073741823 < dX {
		L = cT
		goto Y
	}
	iL = dX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iL
	if iL != 0 {
		L = cT
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	L = cT
	goto Y
d2:
	iK = m.Env.PyNumber_Long(m, J)
	a = m.M
	if iK != 0 {
		goto d6
	}
	i9 = 0
	ja = J
	goto bj
d3:
	iJ = iI + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iJ
	cT = J
	dX = iJ
	goto bp
d6:
	n8 = *(*int32)(unsafe.Add(a, uint32(J)))
	cT = iK
	dX = n8
	goto bp
bq:
	if T == 0 {
		d4 = u
		d5 = e
		d6 = iH
		d7 = j
		d8 = h
		d9 = g
		ea = L
		eb = dW
		ec = f
		ed = i
		ee = k
		goto L
	}
	oe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	of = m.G17
	if oe != of {
		aR = T
		goto X
	}
	iN = *(*int32)(unsafe.Add(a, uint32(T)))
	if iN <= 1073741823 {
		goto d7
	}
	aa = T
	goto w
d4:
	od = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	T = od
	goto bq
d5:
	oc = Fn598(m, f)
	a = m.M
	T = oc
	goto bq
d7:
	iO = iN + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = iO
	cU = T
	dY = T
	dZ = iO
	goto bo
dV:
	iQ = 0 - iP
	goto dW
dS:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < iT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = iT + 1
d8:
	iU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iU {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iU + 1
d9:
	iV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
br:
	b2 = d0
	d2 = d1
	iX = 4
	iY = b + 80
	goto dT
cc:
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bs
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bs:
	jw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jw {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jw + 1
ea:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[33])))
	b4 = Fn383(m, on)
	a = m.M
	if b4 == 0 {
		jx = 0
		a5 = r
		a6 = p
		a7 = jx
		a8 = p
		a9 = ag
		ba = ad
		bb = jx
		bc = 3383
		bd = ab
		be = ae
		bf = af
		bg = ac
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aT = m.Env.PyObject_VectorcallMethod(m, op, b+80, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bt:
	jA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jA {
		goto bu
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jB
	if jB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bu:
	if aT != 0 {
		goto eb
	}
	jF = 0
	jG = 3383
ec:
	x = r
	y = p
	z = jF
	A = ac
	B = ag
	C = ad
	D = jG
	E = ae
	F = af
	G = ab
	goto a
ed:
	jH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bv:
	os = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[35])))
	ot = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(ot)+76))
	if jK == 0 {
		goto ee
	}
	ou = m.T0[jK].(func(*base.Module, int32, int32, int32) int32)(m, p, jJ, aT)
	a = m.M
	jL = ou
ef:
	if 0 <= jL {
		goto eg
	}
	x = aU
	y = p
	z = aT
	A = ac
	B = ag
	C = ad
	D = 3385
	E = ae
	F = af
	G = ab
	goto a
eb:
	jC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jC {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jC + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	aU = m.Env.PyObject_VectorcallMethod(m, or, b+80, int32(-2147483646), int32(0))
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jD {
		goto bw
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jE
	if jE != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bw:
	if aU != 0 {
		goto ed
	}
	jF = aT
	jG = 3384
	goto ec
ee:
	ov = m.Env.PyObject_SetAttr(m, p, jJ, aT)
	a = m.M
	jL = ov
	goto ef
eg:
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM + 1
ei:
	aj = aU
	bu = p
	bv = b
	bw = aT
	bx = ac
	by = ag
	bz = ad
	bA = aU
	bB = ae
	bC = af
	bD = ab
	goto e
bF:
	d4 = aV
	d5 = aW
	d6 = 0
	d7 = aX
	d8 = aY
	d9 = aZ
	ea = a0
	eb = a1
	ec = a2
	ed = a3
	ee = a4
	goto L
}
func Fn2010(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, jv, b, jw, dw, jx, jy, jz, dx, dy, bc, D, dz, dA, dB, dC int32
	var dD, dE, bU, jA, jB, jC, jD, bV, dF, bW, dG, jE, bX, jF, dH, jG int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, l, az, dQ, dR, bY, jH, jI, ab int32
	var bd, T, jJ, jK, dS, dT, jL, dU, dV, bZ, aA, jM, jN, b0, be, b1 int32
	var b2, bf, bg, b3, b4, bh, b5, jO, jP, dW, dX, bi, jQ, bj, dY, dZ int32
	var jR, d0, d1, b6, bk, d2, d3, d4, b7, d5, d6, d7, d8, d9, ea, b8 int32
	var bl, jS, jT, jU, eb, ec, jV, ed, jW, ee, jX, ef, jY, eg, aB, eh int32
	var ei, ej, ek, jZ, j0, b9, j1, j2, j3, el, ca, em, en, eo, ep, eq int32
	var j4, cb, j5, j6, j7, cc, er, j8, es, j9, ka, kb, et, cd, kc, kd int32
	var ke, kf, ce, kg, kh, eu, ev, ki, kj, w, cf, ew, kk, ex, kl, ey int32
	var km, ez, kn, eA, ko, eB, kp, eC, s, kq, ac, kr, ks, bm, eD, eE int32
	var eF, kt, ku, kv, cg, eG, eH, U, kw, kx, bn, eI, eJ, eK, ky, kz int32
	var kA, ch, eL, eM, V, kB, kC, bo, eN, eO, eP, kD, kE, kF, ci, eQ int32
	var eR, aC, bp, kG, kH, kI, kJ, bq, cj, ck, eS, eT, br, eU, ad, kK int32
	var kL, kM, eV, eW, kN, ae, kO, kP, kQ, eX, eY, kR, af, kS, kT, kU int32
	var eZ, e0, cl, cm, e1, e2, bs, e3, kV, bt, kW, bu, cn, kX, e4, ag int32
	var e5, kY, kZ, k0, e6, e7, co, cp, e8, e9, bv, fa, k1, bw, k2, bx int32
	var cq, k3, fb, ah, fc, k4, k5, k6, fd, fe, cr, cs, ff, fg, by, fh int32
	var k7, W, k8, bz, ct, k9, fi, ai, fj, la, lb, lc, fk, fl, fm, cu int32
	var fn, fo, bA, bB, ld, le, lf, lg, bC, cv, cw, fp, fq, bD, fr, aj int32
	var lh, li, lj, fs, ft, lk, ak, ll, lm, ln, fu, fv, lo, al, lp, lq int32
	var lr, fw, fx, cx, cy, fy, fz, fA, cz, ls, aD, lt, lu, bE, cA, lv int32
	var fB, am, fC, lw, lx, ly, fD, fE, fF, cB, fG, fH, lz, lA, aE, lB int32
	var fI, lC, fJ, lD, lE, X, p, fK, cC, fL, fM, cD, lF, lG, lH, fN int32
	var fO, fP, cE, fQ, lI, fR, E, fS, fT, fU, cF, fV, lJ, lK, lL, cG int32
	var fW, fX, fY, cH, fZ, lM, lN, lO, cI, f0, f1, f2, f3, f4, cJ, lP int32
	var F, f5, f6, f7, cK, f8, lQ, lR, lS, cL, f9, ga, gb, cM, gc, lT int32
	var lU, lV, cN, gd, ge, gf, gg, gh, aF, lW, lX, aG, an, gi, lY, lZ int32
	var l1, gj, gk, bF, l2, l3, l4, l5, gl, l6, l7, l8, bG, l9, ma, mb int32
	var mc, gm, md, me, mf, mg, gn, mh, mi, mj, mk, ml, mm, mn, t, gp int32
	var mo, mp, mq, mr, gq, gr, gs, gt, gu, cO, cP, ms, mt, mu, Y, mv int32
	var gv, cQ, gw, mw, mx, my, cR, gx, gy, gz, gA, gB, cS, mz, mA, mB int32
	var mC, cT, mD, mE, ao, cU, mF, mG, mH, ap, mI, gC, gD, gE, gF, gG int32
	var gH, mJ, mK, mL, gI, gJ, cV, mM, mN, cW, bH, mO, mP, aq, cX, gK int32
	var gL, gM, h, gN, mQ, mR, mS, gO, gP, aH, mT, mU, G, bI, mV, gQ int32
	var mW, gR, mX, mY, ar, gS, gT, bJ, mZ, as, m0, gU, gV, cY, gW, m1 int32
	var m2, m3, gX, gY, at, gZ, cZ, g0, m4, m5, m6, g1, g2, u, x, g3 int32
	var g4, m7, m8, m9, c0, na, nb, nc, nd, g, g5, ne, nf, ng, g6, nh int32
	var ni, nj, g7, nk, nl, nm, g8, nn, no, np, g9, nq, nr, ns, aI, nt int32
	var nu, nv, nw, c1, nx, ha, hb, ny, hc, hd, he, hf, hg, hh, hi, hj int32
	var nz, nA, nB, nC, c2, hk, hl, hm, c3, hn, au, bK, ho, nD, nE, nF int32
	var hp, c4, nG, nH, nI, nJ, aJ, nK, nL, nM, nN, H, nO, c5, hq, c6 int32
	var hr, hs, ht, nP, nQ, hu, nR, hv, hw, hx, y, hy, nS, nT, nU, aK int32
	var nV, nW, nX, nY, c7, nZ, n0, aL, hz, hA, n1, n2, n3, n4, c8, hB int32
	var hC, hD, c9, hE, av, bL, hF, n5, n6, n7, hG, da, n8, n9, oa, ob int32
	var aM, oc, od, oe, of, I, og, db, hH, dc, hI, hJ, hK, oh, oi, hL int32
	var oj, hM, hN, hO, z, hP, ok, ol, om, aN, on, oo, op, oq, dd, or int32
	var os, aO, hQ, hR, ot, ou, ov, ow, de, hS, hT, hU, df, hV, aP, dg int32
	var hW, ox, oy, oz, aQ, hX, oA, oB, oC, oD, J, oE, dh, hY, di, hZ int32
	var h0, h1, oF, oG, h2, oH, h3, h4, h5, A, h6, oI, oJ, oK, aR, oL int32
	var oM, oN, oO, dj, oP, oQ, aS, h7, h8, oR, oS, oT, oU, dk, h9, ia int32
	var ib, dl, ic, f, dm, id, oV, oW, oX, aT, ie, oY, oZ, o0, o1, K int32
	var o2, dn, ig, do, ih, ii, ij, o3, o4, ik, o5, il, im, bM, o6, o7 int32
	var aw, L, v, in, io, o8, o9, pa, ip, iq, pb, pc, pd, ir, is, pe int32
	var pf, pg, dp, aU, ph, pi, pj, pk, Z, pl, aV, it, pm, ax, pn, iu int32
	var iv, iw, ix, iy, iz, po, pp, pq, iA, iB, aW, q, iC, pr, ps, pt int32
	var iD, pu, pv, pw, aX, iE, px, py, pz, pA, B, pB, pC, dq, iF, aY int32
	var dr, iG, pD, pE, pF, iH, iI, N, bN, iJ, iK, pG, pH, pI, aZ, iL int32
	var pJ, pK, pL, pM, O, pN, a0, iM, pO, pP, iN, pQ, iO, iP, a1, r int32
	var iQ, pR, pS, pT, iR, pU, pV, pW, a2, iS, pX, pY, pZ, p0, P, p1 int32
	var a3, ds, iT, p2, p3, p4, iU, iV, C, a4, iW, iX, p5, p6, p7, iY int32
	var iZ, p8, p9, qa, a5, i0, qb, qc, qd, qe, Q, qf, a6, i1, qg, qh int32
	var i2, qi, i3, i4, ay, i5, qj, qk, ql, i6, i7, n, o, i8, i9, i int32
	var j, bO, bP, k, ja, jb, qm, qn, qo, dt, jc, jd, je, jf, jg, aa int32
	var jh, c, d, e, bQ, ji, jj, a7, a8, a9, bR, jk, jl, ba, R, bb int32
	var bS, jm, jn, jo, jp, qp, jq, qq, qr, du, jr, bT, qs, js, jt, qt int32
	var qu, qv, qw, qx, qy, ju, dv int32
	var qz, qA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jE, nx, nO, nZ, og, or, oE, oP, o2, pl, pB, pN, p1, qf
	S = 0
	jv = m.G0
	b = jv - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	jw = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[37])))
	if dw == S {
		goto aS
	}
	if dw == l0 {
		dv = S
		goto z
	}
	jx = m.G1
	jy = m.G6
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.Env.PyErr_SetString(m, jz, jx+122568)
	a = m.M
	dv = -1
z:
	m.G0 = b + 272
	return dv
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dx + 1
aT:
	dy = m.G1
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[37]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[38]))) = bc
	D = 1
	if bc == 0 {
		aa = D
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dz + 1
aU:
	dA = m.G1
	dB = m.Env.PyImport_AddModuleRef(m, dA+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39]))) = dB
	if dB == 0 {
		aa = D
		goto f
	}
	dC = m.G1
	dD = m.Env.PyImport_AddModuleRef(m, dC+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40]))) = dD
	if dD == 0 {
		aa = D
		goto f
	}
	dE = 0
	bU = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	jB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[39])))
	jC = m.Env.PyObject_SetAttrString(m, jA, bU+106005, jB)
	a = m.M
	if dE <= jC {
		goto aV
	}
	c = dE
	d = D
	e = 0
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ji {
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jj
	if jj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	a7 = d
	a8 = c
	a9 = e
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR == 0 {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jk {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jl
	if jl != 0 {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	ba = a7
	R = a8
	bb = a9
h:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bS == 0 {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jm {
		goto l
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jn
	if jn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
l:
	if R == 0 {
		goto m
	}
	jo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jo {
		goto m
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jp
	if jp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	qp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[37])))
	if jq == 0 {
		goto aX
	}
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[38])))
	if bb^1|base.B2i32(qr == 0) != 0 {
		bT = jq
		goto aY
	}
	du = m.G1
	Fn2025(m, du+43622, ba, du+2220)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	if jr == 0 {
		goto e
	}
	bT = jr
aY:
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[37]))) = 0
	js = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < js {
		goto e
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jt
	if jt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
e:
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[37])))
	if qy != 0 {
		goto aZ
	}
	ju = -1
a0:
	dv = ju
	goto z
f:
	jh = 0
	c = jh
	d = aa
	e = jh
	goto a
aV:
	jD = m.G7
	bV = *(*int32)(unsafe.Add(a, uint32(jD)))
	if bV&-65536 == 51314688 {
		goto a1
	}
	dF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bV)>>(uint(dF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW + 43627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + 61814
	dG = b + 64
	jE = m.Env.PyOS_snprintf(m, dG, int32(200), bW+92658, b+dF)
	a = m.M
	bX = 0
	jF = m.Env.PyErr_WarnEx(m, bX, dG, int32(1))
	a = m.M
	if jF < bX {
		jg = bX
		goto A
	}
a1:
	dH = 0
	jG = m.G1
	dI = m.Env.PyTuple_New(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[41]))) = dI
	if dI != 0 {
		goto a2
	}
	c = dH
	d = D
	e = 0
	goto a
A:
	c = jg
	d = 1
	e = 0
	goto a
a2:
	dJ = 0
	dK = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, dK+125401, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[42]))) = dL
	if dL == 0 {
		c = dJ
		d = D
		e = 0
		goto a
	}
	dM = 0
	dN = m.G1
	dO = m.Env.PyUnicode_FromStringAndSize(m, dN+125401, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[43]))) = dO
	if dO == 0 {
		c = dM
		d = D
		e = 0
		goto a
	}
	dP = 0
	l = m.Env.PyBytes_FromStringAndSize(m, dP, int32(2131))
	a = m.M
	if l == 0 {
		c = dP
		d = D
		e = 0
		goto a
	}
	az = l + 16
	dQ = 0
	dR = dQ
	bY = dQ
a3:
	jH = m.G1
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+284816+bY))))
	ab = dR
	bd = jI | 65280
	T = bY + 1
a4:
	if bd&1 == 0 {
		goto a5
	}
	jJ = m.G1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+284816+T))))
	*(*uint8)(unsafe.Add(a, uint32(az+ab))) = uint8(jK)
	dS = 1
	bf = ab + dS
	bg = T + dS
a6:
	if 2131 <= uint32(bf) {
		goto a7
	}
	if bd&512 == 0 {
		dR = bf
		bY = bg
		goto a3
	}
	ab = bf
	bd = int32(uint32(bd) >> 1)
	T = bg
	goto a4
a7:
	if bg != 1611 {
		goto a8
	}
	b3 = 0
	b4 = b3
	bh = b3
	b5 = b3
a9:
	jO = m.G1
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+284224+bh))))
	dW = jP & 127
	dX = 0
	bi = m.Env.PyUnicode_DecodeUTF8(m, az+b4, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	if bi == dX {
		bj = bi
		goto B
	}
	if uint32(b5) < 29 {
		bj = bi
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bj = jQ
B:
	if bj != 0 {
		goto ba
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	jg = 0
	goto A
a5:
	dT = T + 2
	jL = m.G1
	dU = jL + 284816 + T
	dV = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	bZ = dV & 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(dU+1))))
	if dV <= -1 {
		goto bb
	}
	b0 = dT
	be = aA
	b1 = bZ
D:
	b2 = be + 3
	if b2 == 0 {
		goto bc
	}
	base.MemoryCopy(m, az+ab, az+(ab-(b1+be))+-3, b2)
bc:
	bf = b2 + ab
	bg = b0
	goto a6
bb:
	if !(base.I32_extend8_s(aA) < 0) {
		b0 = dT
		be = aA & 31
		b1 = aA<<2&384 + bZ
		goto D
	}
	jM = m.G1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM+284816+T+2))))
	b0 = T + 3
	be = jN
	b1 = aA<<7&16256 + bZ
	goto D
E:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aa = jf
	goto f
a8:
	qm = m.G1
	qn = m.G6
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	m.Env.PyErr_SetString(m, qo, qm+90949)
	a = m.M
	dt = 1
	jc = *(*int32)(unsafe.Add(a, uint32(l)))
	if jc <= 1073741823 {
		goto bd
	}
	c = 0
	d = dt
	e = 0
	goto a
be:
	b6 = d0
	bk = -52
bf:
	d2 = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+284752+bk+52))))
	d4 = m.Env.PyBytes_FromStringAndSize(m, az+b6, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2+932180+bk+748))) = d4
	if d4 != 0 {
		goto bg
	}
	b7 = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d5 <= 1073741823 {
		goto bh
	}
	c = 0
	d = b7
	e = 0
	goto a
ba:
	jR = m.G1
	*(*int32)(unsafe.Add(a, uint32(jR+932180+bh+180))) = bj
	d0 = b4 + dW
	d1 = b5 + 1
	if d1 != 129 {
		b4 = d0
		bh = bh + 4
		b5 = d1
		goto a9
	}
	goto be
bi:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	b8 = 180
bj:
	bl = 1
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS+932180+b8)))
	jU = m.Env.PyObject_Hash(m, jT)
	a = m.M
	if jU == -1 {
		aa = bl
		goto f
	}
	eb = b8 + 4
	if eb != 748 {
		b8 = eb
		goto bj
	}
	ec = 0
	jV = m.G1
	ed = m.Env.PyLong_FromLong(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[44]))) = ed
	if ed != 0 {
		goto bk
	}
	c = ec
	d = bl
	e = 0
	goto a
bg:
	d8 = bk + 4
	if d8 != 0 {
		b6 = b6 + d3
		bk = d8
		goto bf
	}
	goto bi
bh:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	d7 = 0
	if d6 == d7 {
		jf = b7
		goto E
	}
	c = d7
	d = b7
	e = 0
	goto a
bk:
	jW = m.G1
	ee = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[45]))) = ee
	if ee == 0 {
		aa = bl
		goto f
	}
	jX = m.G1
	ef = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[46]))) = ef
	if ef == 0 {
		aa = bl
		goto f
	}
	jY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jY
	eg = 1
	aB = m.Env.PyTuple_Pack(m, eg, b)
	a = m.M
	if aB == 0 {
		goto bl
	}
	eh = m.G1
	ei = Fn2011(m, 0, eh+683360, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[47]))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ej {
		b9 = ei
		goto bm
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek
	if ek != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bn:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[47])))
	b9 = j0
bm:
	if b9 != 0 {
		el = b9
		goto bo
	}
bl:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 != 0 {
		jb = eg
		goto G
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[47])))
	el = j3
bo:
	ca = 0
	em = m.G1
	en = Fn2011(m, el, em+683448, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[48]))) = en
	if en == ca {
		goto bp
	}
	eo = m.G1
	ep = 0
	eq = Fn2011(m, ep, eo+683468, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[49]))) = eq
	if eq != 0 {
		goto bq
	}
bp:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		k = ca
		goto b
	}
bq:
	cb = 0
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		k = cb
		goto b
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 != 0 {
		k = cb
		goto b
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 != 0 {
		k = cb
		goto b
	}
	cc = m.G1
	er = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[47])))
	es = Fn2011(m, j8, cc+684048, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[50]))) = es
	if es != 0 {
		goto br
	}
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 != 0 {
		k = er
		goto b
	}
br:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[51])))
	if kb == 0 {
		goto bs
	}
	et = 0
	cd = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	kd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[52])))
	ke = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[53])))
	kf = m.Env.PyObject_SetAttr(m, kc, kd, ke)
	a = m.M
	if kf < et {
		k = et
		goto b
	}
bs:
	ce = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ce == 0 {
		goto H
	}
	kg = m.G1
	kh = m.Env.PyDict_GetItemString(m, ce, kg+43627)
	a = m.M
	if kh != 0 {
		goto bt
	}
	eu = 0
	ev = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[37])))
	kj = m.Env.PyDict_SetItemString(m, ce, ev+43627, ki)
	a = m.M
	if kj < eu {
		k = eu
		goto b
	}
bt:
	w = m.G1
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = w + 932868
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))) = w + 932776
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59]))) = w + 932740
	ew = 0
	kk = Fn2012(m)
	a = m.M
	if kk < ew {
		k = ew
		goto b
	}
	ex = 0
	kl = Fn2013(m)
	a = m.M
	if kl < ex {
		k = ex
		goto b
	}
	ey = 0
	km = Fn2014(m)
	a = m.M
	if km < ey {
		k = ey
		goto b
	}
	ez = 0
	kn = Fn2015(m)
	a = m.M
	if kn < ez {
		k = ez
		goto b
	}
	eA = 0
	ko = Fn2016(m)
	a = m.M
	if ko < eA {
		k = eA
		goto b
	}
	eB = 0
	kp = Fn2017(m)
	a = m.M
	if kp < eB {
		k = eB
		goto b
	}
	eC = 0
	s = 1
	kq = Fn2018(m)
	a = m.M
	if eC <= kq {
		goto bu
	}
	c = eC
	d = 1
	e = s
	goto a
G:
	c = 0
	d = jb
	e = 1
	goto a
b:
	ja = 1
	c = k
	d = ja
	e = ja
	goto a
H:
	jb = 1
	goto G
bu:
	ac = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[60])))
	bm = Fn2019(m, ks, ac, ac, ac, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	eD = 3
	if bm == ac {
		c = ac
		d = eD
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	eE = 0
	eF = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[38])))
	ku = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[60])))
	kv = m.Env.PyDict_SetItem(m, kt, ku, bm)
	a = m.M
	if kv < eE {
		c = eE
		d = eD
		e = s
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eG {
		goto I
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eH
	if eH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[61])))
	bn = Fn2019(m, kx, U, U, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	eI = 4
	if bn == U {
		c = U
		d = eI
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	eJ = 0
	eK = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[38])))
	kz = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[61])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, bn)
	a = m.M
	if kA < eJ {
		c = eJ
		d = eI
		e = s
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
J:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[62])))
	bo = Fn2019(m, kC, V, V, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	eN = 5
	if bo == V {
		c = V
		d = eN
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	eO = 0
	eP = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[38])))
	kE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[62])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, bo)
	a = m.M
	if kF < eO {
		c = eO
		d = eN
		e = s
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto K
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eR
	if eR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	bp = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[66])))
	bq = Fn2019(m, kJ, b+64, 3, aC, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	cj = 6
	if bq == aC {
		c = aC
		d = cj
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	ck = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[65])))
	eT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
	br = 0
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
	ad = Fn2020(m, bq, eU)
	a = m.M
	if ad == br {
		bP = br
		goto i
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[38])))
	kM = m.Env.PyDict_SetItem(m, kL, eU, ad)
	a = m.M
	if 0 <= kM {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	c = br
	d = cj
	e = s
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	c = br
	d = cj
	e = s
	goto a
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = Fn2020(m, kN, eT)
	a = m.M
	if ae == 0 {
		goto M
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[38])))
	kQ = m.Env.PyDict_SetItem(m, kP, eT, ae)
	a = m.M
	if kQ < 0 {
		bP = ae
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
N:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = Fn2020(m, kR, eS)
	a = m.M
	if af == 0 {
		goto M
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[38])))
	kU = m.Env.PyDict_SetItem(m, kT, eS, af)
	a = m.M
	if kU < 0 {
		bP = af
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741824 <= e1 {
		goto P
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = e2
	if e2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	e3 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kV
	bt = 1
	kW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[68])))
	bu = Fn2019(m, kW, b+64, bt, bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	cn = 7
	if bu == bs {
		c = cl
		d = cn
		e = bt
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	kX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[67])))
	ag = Fn2020(m, bu, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		c = cl
		d = cn
		e = bt
		goto a
	}
	e5 = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[38])))
	k0 = m.Env.PyDict_SetItem(m, kZ, e4, ag)
	a = m.M
	if k0 < e5 {
		c = e5
		d = cn
		e = bt
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e6 {
		goto Q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e7
	if e7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto R
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = e9
	if e9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
R:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	fa = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k1
	bw = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[70])))
	bx = Fn2019(m, k2, b+64, bw, bv, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	cq = 8
	if bx == bv {
		c = co
		d = cq
		e = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	k3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[69])))
	ah = Fn2020(m, bx, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == 0 {
		c = co
		d = cq
		e = bw
		goto a
	}
	fc = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[38])))
	k6 = m.Env.PyDict_SetItem(m, k5, fb, ah)
	a = m.M
	if k6 < fc {
		c = fc
		d = cq
		e = bw
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto S
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ff = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ff {
		goto T
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fg
	if fg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
T:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	fh = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k7
	W = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[72])))
	bz = Fn2019(m, k8, b+64, W, by, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	ct = 9
	if bz == by {
		c = cr
		d = ct
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	k9 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[71])))
	ai = Fn2020(m, bz, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if ai == 0 {
		c = cr
		d = ct
		e = W
		goto a
	}
	fj = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[38])))
	lc = m.Env.PyDict_SetItem(m, lb, fi, ai)
	a = m.M
	if lc < fj {
		c = fj
		d = ct
		e = W
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fn {
		goto V
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fo
	if fo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
V:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[76])))
	bC = Fn2019(m, lg, b+64, 3, bA, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	cv = 10
	if bC == bA {
		c = fm
		d = cv
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	cw = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[75])))
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	bD = 0
	fr = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[73])))
	aj = Fn2020(m, bC, fr)
	a = m.M
	if aj == bD {
		bO = bD
		goto j
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[38])))
	lj = m.Env.PyDict_SetItem(m, li, fr, aj)
	a = m.M
	if 0 <= lj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	c = bD
	d = cv
	e = W
	goto a
M:
	bP = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	c = bD
	d = cv
	e = W
	goto a
bw:
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		goto W
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ft
	if ft != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = Fn2020(m, lk, fq)
	a = m.M
	if ak == 0 {
		goto X
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[38])))
	ln = m.Env.PyDict_SetItem(m, lm, fq, ak)
	a = m.M
	if ln < 0 {
		bO = ak
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto Y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fv
	if fv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = Fn2020(m, lo, fp)
	a = m.M
	if al == 0 {
		goto X
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[38])))
	lr = m.Env.PyDict_SetItem(m, lq, fp, al)
	a = m.M
	if lr < 0 {
		bO = al
		goto j
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto Z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fy = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= fy {
		goto aa
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fz
	if fz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aa:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	cz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	aD = 1
	lt = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[78])))
	lu = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[79])))
	bE = Fn2019(m, lt, b+64, aD, lu, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	cA = 12
	if bE == fA {
		c = cx
		d = cA
		e = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	lv = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[77])))
	am = Fn2020(m, bE, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am == 0 {
		c = cx
		d = cA
		e = aD
		goto a
	}
	fC = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[38])))
	ly = m.Env.PyDict_SetItem(m, lx, fB, am)
	a = m.M
	if ly < fC {
		c = fC
		d = cA
		e = aD
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fD {
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[61])))
	aE = Fn2021(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aE != 0 {
		goto bx
	}
	i = 14
	j = fF
c:
	a7 = i
	a8 = j
	a9 = 1
	goto aW
X:
	bO = 0
	goto j
bx:
	lB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[80])))
	lC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if fJ == 0 {
		goto by
	}
	lD = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, aE, fI)
	a = m.M
	X = lD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	p = 1
	fK = 14
	if X == 0 {
		n = fK
		o = p
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ad:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[81])))
	lH = m.Env.PyObject_RichCompare(m, X, lG, int32(5))
	a = m.M
	fN = Fn2022(m, lH)
	a = m.M
	if fN < cD {
		c = cD
		d = fK
		e = p
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto ae
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if fN == cE {
		goto bA
	}
	fQ = m.G1
	qz = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qz
	lI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[76])))
	fR = 0
	E = Fn2019(m, lI, b+64, 2, fR, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	if E != 0 {
		goto bB
	}
	c = cE
	d = 15
	e = p
	goto a
by:
	lE = m.Env.PyObject_GetAttr(m, aE, fI)
	a = m.M
	X = lE
	goto bz
af:
	c = i9
	d = 15
	e = 1
	goto a
ag:
	c = i8
	d = 17
	e = 1
	goto a
d:
	c = 0
	d = n
	e = o
	goto a
g:
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2023(m, aF, b+60, b+48, b+44)
	a = m.M
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[83])))
	aG = 0
	an = Fn2019(m, lX, aG, aG, aG, aG)
	a = m.M
	if an == aG {
		goto ah
	}
	gi = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[38])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[83])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, an)
	a = m.M
	if l1 < 0 {
		goto ah
	}
	gj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gj {
		goto ai
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gk
	if gk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2009(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2009(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2009(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
bC:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[73])))
	t = Fn2021(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	gp = 25
	if t == 0 {
		n = gp
		o = p
		goto d
	}
	mo = m.G31
	if t == mo {
		goto aj
	}
	mp = m.G30
	if t == mp {
		goto aj
	}
	mq = m.G5
	if t != mq {
		goto bD
	}
aj:
	mr = m.G31
	gs = base.B2i32(t == mr)
bE:
	gt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gt {
		goto ak
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gu
	if gu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	if gs == cO {
		goto al
	}
	cP = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[85])))
	mu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[86])))
	Y = Fn2019(m, mt, b+64, 1, mu, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if Y != 0 {
		goto bF
	}
	c = cO
	d = 26
	e = 1
	goto a
am:
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	goto g
bA:
	f4 = m.G1
	qA = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qA
	cJ = 0
	lP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[87])))
	F = Fn2019(m, lP, b+64, 2, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	if F != 0 {
		goto bG
	}
	c = cJ
	d = 17
	e = p
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[88])))
	fU = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[82])))
	cF = Fn2020(m, E, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if cF == 0 {
		i = 15
		j = 0
		goto c
	}
	fV = 0
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[38])))
	lL = m.Env.PyDict_SetItem(m, lK, fU, cF)
	a = m.M
	if lL < fV {
		i9 = fV
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fW {
		goto an
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fX
	if fX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
an:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	cH = Fn2020(m, E, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	if cH == 0 {
		i = 15
		j = fY
		goto c
	}
	fZ = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[38])))
	lO = m.Env.PyDict_SetItem(m, lN, fT, cH)
	a = m.M
	if lO < fZ {
		i9 = fZ
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto g
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 == 0 {
		gh = E
		goto am
	}
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[88])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[82])))
	cK = Fn2020(m, F, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	if cK == 0 {
		i = 17
		j = 0
		goto c
	}
	f8 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[38])))
	lS = m.Env.PyDict_SetItem(m, lR, f7, cK)
	a = m.M
	if lS < f8 {
		i8 = f8
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f9 {
		goto ap
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ga
	if ga != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ap:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	cM = Fn2020(m, F, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	if cM == 0 {
		i = 17
		j = gb
		goto c
	}
	gc = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[38])))
	lV = m.Env.PyDict_SetItem(m, lU, f6, cM)
	a = m.M
	if lV < gc {
		i8 = gc
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gg
	if gg != 0 {
		goto g
	}
	gh = F
	goto am
ah:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2009(m, l5)
	a = m.M
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	Fn2009(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	l6 = m.G66
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn2024(m, aF, l7)
	a = m.M
	if l8 != 0 {
		goto bH
	}
	gm = 21
bI:
	md = *(*int32)(unsafe.Add(a, uint32(b)+60))
	me = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2027(m, aF, md, me, mf)
	a = m.M
	n = gm
	o = p
	goto d
bJ:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2009(m, mg)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2009(m, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	mi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2009(m, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2027(m, aF, mj, mk, ml)
	a = m.M
	goto bC
bH:
	bG = m.G1
	Fn2025(m, bG+43627, 21, bG+2220)
	a = m.M
	Fn2026(m, aF, b+52, b+56, b+40)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[38])))
	ma = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
	mb = m.G5
	mc = m.Env.PyDict_SetItem(m, l9, ma, mb)
	a = m.M
	if 0 <= mc {
		goto bJ
	}
	gm = 23
	goto bI
bD:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gr < gq {
		c = gq
		d = gp
		e = p
		goto a
	}
	gs = gr
	goto bE
al:
	gB = 0
	cS = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[38])))
	mA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	mB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[90])))
	mC = m.Env.PyDict_SetItem(m, mz, mA, mB)
	a = m.M
	if gB <= mC {
		goto bK
	}
	c = gB
	d = 29
	e = p
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	mv = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[84])))
	cQ = Fn2020(m, Y, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	if cQ == 0 {
		i = 26
		j = 0
		goto c
	}
	gw = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[38])))
	my = m.Env.PyDict_SetItem(m, mx, gv, cQ)
	a = m.M
	if !(gw <= my) {
		c = gw
		d = 26
		e = 1
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto al
bK:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[75])))
	ao = Fn2021(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	cU = 31
	if ao == cT {
		c = cT
		d = cU
		e = p
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mF
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	ap = Fn2028(m, ao, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	mI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2009(m, mI)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gD {
		goto at
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gE
	if gE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	if ap == gF {
		c = gC
		d = cU
		e = p
		goto a
	}
	gG = 0
	gH = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[38])))
	mK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[91])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, ap)
	a = m.M
	if mL < gG {
		c = gG
		d = cU
		e = p
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[82])))
	cW = Fn2021(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	if cW == 0 {
		ba = 32
		R = cV
		bb = 1
		goto h
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	aq = Fn2028(m, cW, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn2009(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	cX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gK {
		goto av
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gL
	if gL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if aq == 0 {
		i = 32
		j = bH
		goto c
	}
	gM = 0
	h = 1
	gN = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[38])))
	mR = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[92])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, aq)
	a = m.M
	if !(gM <= mS) {
		c = gM
		d = 32
		e = h
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aw
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[62])))
	G = Fn2021(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	bI = 34
	if G == aH {
		c = aH
		d = bI
		e = h
		goto a
	}
	mV = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[93])))
	mW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if gR == 0 {
		goto bL
	}
	mX = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, G, gQ)
	a = m.M
	ar = mX
bM:
	if ar == 0 {
		c = aH
		d = bI
		e = h
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto ax
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	as = Fn2028(m, ar, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2009(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	gU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gU {
		goto ay
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gV
	if gV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	if as == 0 {
		c = bJ
		d = bI
		e = h
		goto a
	}
	cY = 0
	gW = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[38])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[94])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, as)
	a = m.M
	if m3 < cY {
		c = cY
		d = bI
		e = h
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	at = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	gZ = 35
	if at == 0 {
		c = cY
		d = gZ
		e = h
		goto a
	}
	cZ = 0
	g0 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[38])))
	m5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[95])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, at)
	a = m.M
	if m6 < cZ {
		c = cZ
		d = gZ
		e = h
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	u = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	x = 38
	if u == 0 {
		c = cZ
		d = x
		e = h
		goto a
	}
	g3 = 0
	g4 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[96])))
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[97])))
	m9 = m.Env.PyDict_SetItem(m, u, m7, m8)
	a = m.M
	if m9 < g3 {
		c = g3
		d = x
		e = h
		goto a
	}
	c0 = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[98])))
	nc = m.G5
	nd = m.Env.PyDict_SetItem(m, u, nb, nc)
	a = m.M
	if nd < c0 {
		c = c0
		d = x
		e = h
		goto a
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		c = c0
		d = x
		e = h
		goto a
	}
	g5 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[99])))
	nf = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[100])))
	ng = m.Env.PyDict_SetItem(m, g, ne, nf)
	a = m.M
	if 0 <= ng {
		goto bN
	}
	c = g
	d = x
	e = h
	goto a
bL:
	mY = m.Env.PyObject_GetAttr(m, G, gQ)
	a = m.M
	ar = mY
	goto bM
bN:
	g6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[96])))
	ni = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[101])))
	nj = m.Env.PyDict_SetItem(m, g, nh, ni)
	a = m.M
	if !(0 <= nj) {
		c = g
		d = x
		e = h
		goto a
	}
	g7 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[98])))
	nl = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[102])))
	nm = m.Env.PyDict_SetItem(m, g, nk, nl)
	a = m.M
	if !(0 <= nm) {
		c = g
		d = x
		e = h
		goto a
	}
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[103])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[104])))
	np = m.Env.PyDict_SetItem(m, g, nn, no)
	a = m.M
	if !(0 <= np) {
		c = g
		d = x
		e = h
		goto a
	}
	g9 = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[105])))
	nr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[91])))
	ns = m.Env.PyDict_SetItem(m, g, nq, nr)
	a = m.M
	if !(0 <= ns) {
		c = g
		d = x
		e = h
		goto a
	}
	aI = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	nu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[107])))
	nv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[38])))
	nw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
	c1 = Fn2029(m, aI+683152, 0, nt, nu, nv, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	if c1 == 0 {
		i = 38
		j = g
		goto c
	}
	nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ha)+68)) = u
	hb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hb {
		hc = ha
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hb + 1
	ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = ny
bO:
	*(*int32)(unsafe.Add(a, uint32(hc)+76)) = g
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hd + 1
bP:
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		goto aB
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hh {
		goto aC
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hi
	if hi != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hj = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[38])))
	nA = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[106])))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = hg
		d = 38
		e = 1
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hk {
		goto aD
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hl
	if hl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aD:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	c3 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	if c3 == 0 {
		i = 88
		j = hm
		goto c
	}
	hn = 0
	au = 1
	bK = 88
	ho = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[109])))
	nE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[110])))
	nF = m.Env.PyDict_SetItem(m, c3, nD, nE)
	a = m.M
	if nF < hn {
		c = hn
		d = bK
		e = au
		goto a
	}
	hp = m.G1
	c4 = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nH = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[105])))
	nI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	nJ = m.Env.PyDict_SetItem(m, nG, nH, nI)
	a = m.M
	if nJ < c4 {
		c = c4
		d = bK
		e = au
		goto a
	}
	aJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112])))
	nL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	nM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38])))
	nN = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	H = Fn2029(m, aJ+683168, 8, nK, nL, nM, nN)
	a = m.M
	if H == 0 {
		c = c4
		d = bK
		e = au
		goto a
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = c5
	hq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hq + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hr = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
n:
	ht = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[38])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[112])))
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hu
	nR = m.Env.PyDict_SetItem(m, nP, nQ, H)
	a = m.M
	if !(hu <= nR) {
		c = H
		d = bK
		e = au
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		goto aE
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	hx = 102
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		n = hx
		o = au
		goto d
	}
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[105])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[111])))
	nU = m.Env.PyDict_SetItem(m, y, nS, nT)
	a = m.M
	if !(0 <= nU) {
		c = y
		d = hx
		e = au
		goto a
	}
	aK = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[114])))
	nW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[107])))
	nX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	nY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[115])))
	c7 = Fn2029(m, aK+683184, 8, nV, nW, nX, nY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	if c7 == 0 {
		i = 102
		j = y
		goto c
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(n0)+76)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	if aL == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	hz = 0
	hA = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[38])))
	n2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[114])))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n4 = m.Env.PyDict_SetItem(m, n1, n2, n3)
	a = m.M
	if !(hz <= n4) {
		c = hz
		d = 102
		e = 1
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hB {
		goto aF
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hC
	if hC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aF:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	c9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c9
	if c9 == 0 {
		i = 114
		j = hD
		goto c
	}
	hE = 0
	av = 1
	bL = 114
	hF = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[116])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[110])))
	n7 = m.Env.PyDict_SetItem(m, c9, n5, n6)
	a = m.M
	if n7 < hE {
		c = hE
		d = bL
		e = av
		goto a
	}
	hG = m.G1
	da = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n9 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[105])))
	oa = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[111])))
	ob = m.Env.PyDict_SetItem(m, n8, n9, oa)
	a = m.M
	if ob < da {
		c = da
		d = bL
		e = av
		goto a
	}
	aM = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	od = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[107])))
	oe = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[38])))
	of = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[118])))
	I = Fn2029(m, aM+683200, 8, oc, od, oe, of)
	a = m.M
	if I == 0 {
		c = da
		d = bL
		e = av
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = db
	hH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hH + 1
	dc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hI = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hI {
		goto p
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hJ
	if hJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
p:
	hK = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[38])))
	oi = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[117])))
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hL
	oj = m.Env.PyDict_SetItem(m, oh, oi, I)
	a = m.M
	if !(hL <= oj) {
		c = I
		d = bL
		e = av
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto aG
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	hO = 128
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		n = hO
		o = av
		goto d
	}
	hP = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[105])))
	ol = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[110])))
	om = m.Env.PyDict_SetItem(m, z, ok, ol)
	a = m.M
	if !(0 <= om) {
		c = z
		d = hO
		e = av
		goto a
	}
	aN = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[119])))
	oo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
	op = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[38])))
	oq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	dd = Fn2029(m, aN+683216, 0, on, oo, op, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if dd == 0 {
		i = 128
		j = z
		goto c
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(os)+76)) = z
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	if aO == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	hQ = 0
	hR = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[38])))
	ou = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[119])))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ow = m.Env.PyDict_SetItem(m, ot, ou, ov)
	a = m.M
	if !(hQ <= ow) {
		c = hQ
		d = 128
		e = 1
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hS {
		goto aH
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hT
	if hT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aH:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	df = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df
	if df == 0 {
		i = 140
		j = hU
		goto c
	}
	hV = 0
	aP = 1
	dg = 140
	hW = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[105])))
	oy = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[121])))
	oz = m.Env.PyDict_SetItem(m, df, ox, oy)
	a = m.M
	if oz < hV {
		c = hV
		d = dg
		e = aP
		goto a
	}
	aQ = m.G1
	hX = 0
	oA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	oB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	oC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[38])))
	oD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
	J = Fn2029(m, aQ+683232, hX, oA, oB, oC, oD)
	a = m.M
	if J == hX {
		n = dg
		o = aP
		goto d
	}
	oE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = dh
	hY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hY {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hY + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hZ {
		goto r
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = h0
	if h0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
r:
	h1 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[38])))
	oG = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[122])))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h2
	oH = m.Env.PyDict_SetItem(m, oF, oG, J)
	a = m.M
	if oH < h2 {
		c = J
		d = dg
		e = aP
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h3 {
		goto aI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h4
	if h4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	h5 = 145
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		n = h5
		o = aP
		goto d
	}
	h6 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[105])))
	oJ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[121])))
	oK = m.Env.PyDict_SetItem(m, A, oI, oJ)
	a = m.M
	if !(0 <= oK) {
		c = A
		d = h5
		e = aP
		goto a
	}
	aR = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[124])))
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	oN = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[38])))
	oO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[125])))
	dj = Fn2029(m, aR+683248, 0, oL, oM, oN, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	if dj == 0 {
		i = 145
		j = A
		goto c
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(oQ)+76)) = A
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
	if aS == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	h7 = 0
	h8 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[38])))
	oS = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[124])))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oU = m.Env.PyDict_SetItem(m, oR, oS, oT)
	a = m.M
	if !(h7 <= oU) {
		c = h7
		d = 145
		e = 1
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < h9 {
		goto aJ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ia
	if ia != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aJ:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ib
	dl = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	if dl == 0 {
		i = 166
		j = ib
		goto c
	}
	ic = 0
	f = 1
	dm = 166
	id = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[105])))
	oW = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[126])))
	oX = m.Env.PyDict_SetItem(m, dl, oV, oW)
	a = m.M
	if oX < ic {
		c = ic
		d = dm
		e = f
		goto a
	}
	aT = m.G1
	ie = 0
	oY = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[127])))
	oZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	o0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[38])))
	o1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[128])))
	K = Fn2029(m, aT+683264, ie, oY, oZ, o0, o1)
	a = m.M
	if K == ie {
		n = dm
		o = f
		goto d
	}
	o2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = dn
	ig = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ig {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ig + 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ih = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
t:
	ij = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[38])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[127])))
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	o5 = m.Env.PyDict_SetItem(m, o3, o4, K)
	a = m.M
	if o5 < ik {
		c = K
		d = dm
		e = f
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[67])))
	aw = Fn2021(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	L = 182
	if aw == bM {
		c = bM
		d = L
		e = f
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v == 0 {
		c = bM
		d = L
		e = f
		goto a
	}
	in = 0
	io = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[129])))
	o9 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[130])))
	pa = m.Env.PyDict_SetItem(m, v, o8, o9)
	a = m.M
	if pa < in {
		c = in
		d = L
		e = f
		goto a
	}
	ip = 0
	iq = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[131])))
	pc = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[132])))
	pd = m.Env.PyDict_SetItem(m, v, pb, pc)
	a = m.M
	if pd < ip {
		c = ip
		d = L
		e = f
		goto a
	}
	ir = 0
	is = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[105])))
	pf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[133])))
	pg = m.Env.PyDict_SetItem(m, v, pe, pf)
	a = m.M
	if pg < ir {
		c = ir
		d = L
		e = f
		goto a
	}
	dp = 0
	aU = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
	pi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[107])))
	pj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[38])))
	pk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	Z = Fn2029(m, aU+683280, dp, ph, pi, pj, pk)
	a = m.M
	if Z == dp {
		c = dp
		d = L
		e = f
		goto a
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = v
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
	if aV == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = it
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	ax = Fn2028(m, aw, b+68, -2147483647)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2009(m, pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aM:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iy
	if ax == iy {
		n = L
		o = f
		goto d
	}
	iz = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[38])))
	pp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[134])))
	pq = m.Env.PyDict_SetItem(m, po, pp, ax)
	a = m.M
	if pq < 0 {
		c = ax
		d = L
		e = f
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iA {
		goto aN
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iB
	if iB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	aW = 195
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		n = aW
		o = f
		goto d
	}
	iC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[136])))
	ps = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[137])))
	pt = m.Env.PyDict_SetItem(m, q, pr, ps)
	a = m.M
	if pt < 0 {
		c = q
		d = aW
		e = f
		goto a
	}
	iD = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[105])))
	pv = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[130])))
	pw = m.Env.PyDict_SetItem(m, q, pu, pv)
	a = m.M
	if pw < 0 {
		c = q
		d = aW
		e = f
		goto a
	}
	aX = m.G1
	iE = 0
	px = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[138])))
	py = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	pz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38])))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[139])))
	B = Fn2029(m, aX+683296, iE, px, py, pz, pA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if B == iE {
		c = q
		d = aW
		e = f
		goto a
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	pC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = dq
	iF = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iF {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iF + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
	if aY == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	dr = 0
	iG = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[38])))
	pE = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[138])))
	pF = m.Env.PyDict_SetItem(m, pD, pE, B)
	a = m.M
	if pF < dr {
		c = dr
		d = aW
		e = f
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iH {
		goto aO
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iI
	if iI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	N = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	bN = 215
	if N == 0 {
		c = dr
		d = bN
		e = f
		goto a
	}
	iJ = 0
	iK = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[105])))
	pH = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[137])))
	pI = m.Env.PyDict_SetItem(m, N, pG, pH)
	a = m.M
	if pI < iJ {
		c = iJ
		d = bN
		e = f
		goto a
	}
	aZ = m.G1
	iL = 0
	pJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[141])))
	pK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[107])))
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
	pM = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[142])))
	O = Fn2029(m, aZ+683312, iL, pJ, pK, pL, pM)
	a = m.M
	if O == iL {
		n = bN
		o = f
		goto d
	}
	pN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	if a0 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	iM = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[38])))
	pP = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[141])))
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iN
	pQ = m.Env.PyDict_SetItem(m, pO, pP, O)
	a = m.M
	if pQ < iN {
		c = O
		d = bN
		e = f
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto aP
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iP
	if iP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	a1 = 234
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = a1
		o = f
		goto d
	}
	iQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[136])))
	pS = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[137])))
	pT = m.Env.PyDict_SetItem(m, r, pR, pS)
	a = m.M
	if pT < 0 {
		c = r
		d = a1
		e = f
		goto a
	}
	iR = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[105])))
	pV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[143])))
	pW = m.Env.PyDict_SetItem(m, r, pU, pV)
	a = m.M
	if pW < 0 {
		c = r
		d = a1
		e = f
		goto a
	}
	a2 = m.G1
	iS = 0
	pX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	pY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	pZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	p0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	P = Fn2029(m, a2+683328, iS, pX, pY, pZ, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if P == iS {
		c = r
		d = a1
		e = f
		goto a
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = r
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
	if a3 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	ds = 0
	iT = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[38])))
	p3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[144])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, P)
	a = m.M
	if p4 < ds {
		c = ds
		d = a1
		e = f
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iU {
		goto aQ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iV
	if iV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	a4 = 242
	if C == 0 {
		c = ds
		d = a4
		e = f
		goto a
	}
	iW = 0
	iX = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[131])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[143])))
	p7 = m.Env.PyDict_SetItem(m, C, p5, p6)
	a = m.M
	if p7 < iW {
		c = iW
		d = a4
		e = f
		goto a
	}
	iY = 0
	iZ = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[105])))
	p9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[111])))
	qa = m.Env.PyDict_SetItem(m, C, p8, p9)
	a = m.M
	if qa < iY {
		c = iY
		d = a4
		e = f
		goto a
	}
	a5 = m.G1
	i0 = 0
	qb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[146])))
	qc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	qd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	qe = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[147])))
	Q = Fn2029(m, a5+683344, i0, qb, qc, qd, qe)
	a = m.M
	if Q == i0 {
		n = a4
		o = f
		goto d
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	i1 = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[38])))
	qh = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[146])))
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i2
	qi = m.Env.PyDict_SetItem(m, qg, qh, Q)
	a = m.M
	if qi < i2 {
		c = Q
		d = a4
		e = f
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i3 {
		goto aR
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i4
	if i4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		goto H
	}
	i5 = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[38])))
	qk = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[148])))
	ql = m.Env.PyDict_SetItem(m, qj, qk, ay)
	a = m.M
	if ql < 0 {
		k = ay
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
bd:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jd
	je = 0
	if jd == je {
		jf = dt
		goto E
	}
	c = je
	d = dt
	e = 0
	goto a
aX:
	qt = m.Env.PyErr_Occurred(m)
	a = m.M
	if qt != 0 {
		goto e
	}
	qu = m.G1
	qv = m.G3
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	m.Env.PyErr_SetString(m, qw, qu+43622)
	a = m.M
	goto e
aZ:
	ju = 0
	goto a0
}
func Fn9081(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, jN, b, dD, jO, jP, dE, r, bR, jQ, jR, e, dF, jS, dG, jT int32
	var dH, jU, jV, aD, bh, jW, ao, dI, jX, jY, c, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, bi, dR, dS, dT, dU, dV, dW, ac, dX, bj, jZ, j0, j1 int32
	var j2, ap, dY, j3, j4, bk, dZ, d0, d1, d2, d3, d4, j5, d5, j6, d6 int32
	var j7, j8, ad, aE, cE, V, d7, d8, j9, ka, kb, d9, ea, kc, kd, ke int32
	var cF, eb, kf, kg, kh, ki, ec, kj, ed, kk, kl, cG, km, kn, ko, kp int32
	var ee, cH, bS, ef, eg, eh, ei, ej, ek, el, kq, bT, kr, ks, kt, aq int32
	var em, ku, kv, bl, en, eo, ep, eq, er, es, kw, et, kx, eu, ky, kz int32
	var aF, bm, cI, ar, ev, ew, kA, kB, kC, cJ, ex, kD, kE, kF, kG, kH int32
	var bn, ey, ez, eA, eB, eC, eD, kI, eE, kJ, eF, kK, kL, aG, a5, cK int32
	var ae, eG, kM, kN, kO, kP, eH, eI, kQ, kR, kS, cL, eJ, kT, kU, kV int32
	var kW, kX, bo, eK, eL, eM, eN, eO, eP, eQ, kY, kZ, bU, k0, k1, k2 int32
	var as, eR, k3, k4, bp, eS, eT, eU, eV, k5, eW, k6, eX, k7, k8, aH int32
	var eY, cM, W, eZ, k9, la, lb, lc, e0, e1, ld, le, lf, e2, e3, lg int32
	var lh, li, cN, e4, lj, lk, ll, bq, br, lm, ln, bs, e5, e6, e7, e8 int32
	var e9, fa, fb, lo, bV, lp, lq, lr, at, fc, ls, lt, bt, fd, fe, ff int32
	var fg, fh, bW, lu, lv, d, fi, fj, lw, fk, lx, fl, ly, lz, q, fm int32
	var lA, fn, lB, lC, lD, lE, bu, cO, fo, fp, lF, fq, lG, lH, lI, lJ int32
	var lK, fr, lL, fs, lM, bv, ft, fu, lN, fv, bX, fw, fx, fy, lO, cP int32
	var fz, lP, lQ, bw, lR, fA, lS, fB, lT, lU, af, cQ, cR, lV, fC, lW int32
	var fD, lX, lY, ag, fE, fF, fG, cS, lZ, l1, cT, fH, fI, l2, fJ, l3 int32
	var fK, l4, l5, P, fL, l6, fM, l7, fN, l8, l9, aI, a6, bY, fO, ma int32
	var mb, aJ, fP, fQ, fR, mc, md, J, me, mf, ah, mg, mh, bZ, cU, fS int32
	var fT, fU, fV, bx, fW, cV, fX, fY, Q, fZ, f0, f1, f2, f3, b0, f4 int32
	var cW, mi, mj, cX, b1, f5, cY, cZ, c0, by, ai, f6, f7, f8, f9, mk int32
	var ml, mm, mn, mo, c1, ga, gb, mp, c2, mq, mr, ms, K, b2, mt, mu int32
	var mv, mw, mx, bz, gc, gd, ge, R, gf, gg, gh, gi, gj, gk, c3, my int32
	var mz, mA, L, G, H, mB, gl, mC, mD, gm, mE, gn, mF, mG, S, mH int32
	var gp, mI, mJ, mK, mL, gq, gr, mM, gs, gt, gu, aK, mN, bA, gv, mO int32
	var gw, mP, gx, mQ, mR, aj, c4, mS, gy, mT, gz, mU, mV, aL, c5, gA int32
	var gB, gC, mW, mX, a7, gD, gE, mY, a8, mZ, m0, s, gF, gG, gH, gI int32
	var m1, m2, gJ, gK, b3, gL, m3, gM, b4, gN, gO, bB, m4, m5, m6, m7 int32
	var c6, gP, gQ, m8, m9, na, bC, gR, bD, gS, c7, c8, gT, gU, gV, O int32
	var gW, gX, c9, nb, da, a9, bE, gY, gZ, g0, g1, nc, g2, g3, nd, ne int32
	var nf, b5, ng, nh, au, av, db, ni, nj, nk, nl, nm, g4, g5, aw, ax int32
	var bF, nn, no, np, bG, nq, ay, g6, g7, g8, nr, ns, b6, g9, ha, nt int32
	var b7, nu, nv, nw, nx, ny, hb, nz, nA, nB, nC, hc, hd, nD, he, nE int32
	var hf, nF, X, Y, T, hg, nG, nH, ak, bH, hh, nI, nJ, nK, Z, nL int32
	var hi, nM, hj, nN, nO, al, nP, hk, nQ, hl, nR, nS, az, nT, hm, nU int32
	var hn, nV, nW, aM, nX, nY, b8, b9, ho, hp, hq, hr, bI, hs, ht, dc int32
	var nZ, aN, hu, aa, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ca, cb int32
	var cc, cd, ce, cf, dd, hF, n0, n1, aO, n2, n3, h, bJ, hG, hH, bK int32
	var n4, n5, U, n6, hI, n7, hJ, n8, n9, am, hK, oa, hL, ob, hM, oc int32
	var od, aP, hN, oe, of, bL, bM, hO, hP, de, df, hQ, hR, cg, ba, aA int32
	var ch, og, aQ, hS, bb, hT, hU, hV, hW, hX, hY, dg, hZ, h0, h1, h2 int32
	var oh, h3, oi, h4, oj, ok, aB, h5, h6, h7, ol, h8, om, h9, on, oo int32
	var aR, dh, di, dj, dk, ia, op, oq, dl, dm, ib, ic, id, ie, bc, ig int32
	var ci, ih, or, aS, ii, bN, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, cj, iw, ix, iy, iz, iA, iB, ck, os, ot, bO, iC, iD int32
	var iE, iF, iG, iH, iI, dn, do, bP, aT, bd, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, ou, ov, ow, ox, cl, cm, cn, ab, iT, iU, be, bf int32
	var bg, N, dp, dq, I, f, g, bQ, iV, iW, iX, iY, iZ, i0, i1, an int32
	var i2, i3, t, i, u, v, w, x, j, k, l, n, o, p, y, z int32
	var A, B, C, D, E, F, co, i4, i5, i6, i7, cp, i8, i9, cq, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, jp, jq, cD, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	_, _, _, _, _ = m7, na, nf, nB, nK
	aC = 0
	jN = m.G0
	b = jN - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD + 1
bd:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[149])))
	dE = 0
	r = Fn8862(m, jP, dE, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	if r != 0 {
		goto be
	}
	i2 = aC
	i3 = 664
bf:
	t = 0
	i = i2
	u = t
	v = i3
	w = t
	x = t
	j = t
	k = t
	l = t
	n = t
	o = t
	p = t
	y = l0
	z = t
	A = t
	B = t
	C = t
	D = t
	E = t
	F = t
b:
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if co == 0 {
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i4 {
		goto i
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i5
	if i5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto j
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i8 {
		goto k
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i9
	if i9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
k:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cq == 0 {
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ja {
		goto l
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jb
	if jb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jc {
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jd
	if jd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < je {
		goto n
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jf
	if jf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jg {
		goto o
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jh
	if jh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ji {
		goto p
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jj
	if jj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jk {
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jl
	if jl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		goto r
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	jo = m.G1
	Fn8873(m, jo+52123, v, jo+775)
	a = m.M
	dr = 0
	ds = u
	dt = w
	du = x
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
	dA = D
	dB = E
	dC = F
bg:
	if r == 0 {
		cD = dr
		aU = ds
		aV = dt
		aW = du
		aX = dv
		aY = dw
		aZ = dx
		a0 = dy
		a1 = dz
		a2 = dA
		a3 = dB
		a4 = dC
		goto s
	}
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	cz = dz
	cA = dA
	cB = dB
	cC = dC
bh:
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jp {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	if jq != 0 {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cD = cr
	aU = cs
	aV = ct
	aW = cu
	aX = cv
	aY = cw
	aZ = cx
	a0 = cy
	a1 = cz
	a2 = cA
	a3 = cB
	a4 = cC
s:
	if aV == 0 {
		goto t
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jr {
		goto t
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = js
	if js != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jt {
		goto u
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ju
	if ju != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jv {
		goto v
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jw
	if jw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a3 == 0 {
		goto w
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jx {
		goto w
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jy
	if jy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto x
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto y
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto y
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto z
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jF {
		goto A
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jG
	if jG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jH {
		goto B
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jI
	if jI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if aY == 0 {
		goto C
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jJ {
		goto C
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jK
	if jK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	m.G0 = b + 144
	return cD
be:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[150])))
	e = Fn8862(m, jR, bR, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e == 0 {
		i2 = bR
		i3 = 665
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dF + 1
bi:
	jS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[151])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dH == 0 {
		goto bj
	}
	jU = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, r, dG)
	a = m.M
	aD = jU
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD != 0 {
		goto bl
	}
	bh = 0
	dR = bh
	dS = bh
	dT = bh
	dU = bh
	dV = bh
	dW = r
bm:
	ac = 0
	i = 0
	u = ac
	v = 667
	w = e
	x = ac
	j = dR
	k = dS
	l = dT
	n = dU
	o = dV
	p = dW
	y = l0
	z = ac
	A = ac
	B = ac
	C = ac
	D = ac
	E = ac
	F = ac
	goto b
bj:
	jV = m.Env.PyObject_GetAttr(m, r, dG)
	a = m.M
	aD = jV
	goto bk
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j2
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if ap == 0 {
		goto bp
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
bq:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[159])))
	bk = m.Env.PyObject_VectorcallMethod(m, j4, b+80, int32(-2147483646), ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bk != 0 {
		goto br
	}
bp:
	f = 0
	g = 668
a:
	bQ = 0
	iV = f
	iW = g
	iX = bQ
	iY = bQ
	iZ = bQ
	i0 = bQ
	i1 = bQ
bs:
	an = 0
	i = iV
	u = c
	v = iW
	w = e
	x = an
	j = iX
	k = iY
	l = iZ
	n = i0
	o = i1
	p = an
	y = l0
	z = an
	A = an
	B = an
	C = an
	D = an
	E = an
	F = an
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	jW = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	if ao == 0 {
		dQ = r
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI + 1
bu:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[153])))
	c = m.Env.PyObject_VectorcallMethod(m, jY, b+80, int32(-2147483647), ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto Q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto bn
	}
	dQ = dN
bt:
	bi = 0
	dR = bi
	dS = bi
	dT = bi
	dU = bi
	dV = bi
	dW = dQ
	goto bm
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
S:
	j5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[159])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if d6 == 0 {
		goto bv
	}
	j7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	ad = j7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	aE = 670
	cE = 0
	if ad == cE {
		f = cE
		g = aE
		goto a
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		f = cE
		g = aE
		goto a
	}
	d7 = 0
	d8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[160])))
	ka = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[161])))
	kb = m.Env.PyDict_SetItem(m, V, j9, ka)
	a = m.M
	if kb < d7 {
		f = d7
		g = aE
		goto a
	}
	d9 = 0
	ea = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[162])))
	kd = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[163])))
	ke = m.Env.PyDict_SetItem(m, V, kc, kd)
	a = m.M
	if ke < d9 {
		f = d9
		g = aE
		goto a
	}
	cF = 0
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[164])))
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[165])))
	kh = m.Env.PyDict_SetItem(m, V, kf, kg)
	a = m.M
	if kh < cF {
		f = cF
		g = aE
		goto a
	}
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[166])))
	kj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kj)+64))
	if ed == 0 {
		goto bx
	}
	kk = m.G1
	kl = m.Env.Py_EnterRecursiveCall(m, kk+19531)
	a = m.M
	if kl != 0 {
		goto E
	}
	cG = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, ad, ec, V)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	bS = cG
bz:
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ej = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ej {
		goto V
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ek
	if ek != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kq = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	bT = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kt
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		goto bB
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
bC:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[159])))
	bl = m.Env.PyObject_VectorcallMethod(m, kv, b+80, int32(-2147483646), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto W
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bl != 0 {
		goto bD
	}
bB:
	f = 0
	g = 673
	goto a
bv:
	j8 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	ad = j8
	goto bw
bx:
	cH = m.Env.PyObject_Call(m, ad, ec, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	if cH == 0 {
		f = cF
		g = aE
		goto a
	}
	bS = cH
	goto bz
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	f = ee
	g = aE
	goto a
by:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		goto E
	}
	kn = m.G1
	ko = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+56327)
	a = m.M
	goto E
bD:
	er = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < er {
		goto Y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = es
	if es != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	kw = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[159])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eu == 0 {
		goto bE
	}
	ky = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	aF = ky
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	bm = 675
	cI = 0
	if aF == cI {
		f = cI
		g = bm
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	if ar == 0 {
		f = cI
		g = bm
		goto a
	}
	ev = 0
	ew = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[171])))
	kB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[172])))
	kC = m.Env.PyDict_SetItem(m, ar, kA, kB)
	a = m.M
	if kC < ev {
		f = ev
		g = bm
		goto a
	}
	cJ = 0
	ex = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[164])))
	kE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[173])))
	kF = m.Env.PyDict_SetItem(m, ar, kD, kE)
	a = m.M
	if kF < cJ {
		f = cJ
		g = bm
		goto a
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[174])))
	bn = Fn8907(m, aF, kH, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	if bn == 0 {
		f = cJ
		g = bm
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	kI = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[159])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eF == 0 {
		goto bG
	}
	kK = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	aG = kK
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	a5 = 678
	cK = 0
	if aG == cK {
		f = cK
		g = a5
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	if ae == 0 {
		f = cK
		g = a5
		goto a
	}
	eG = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[175])))
	kO = m.G36
	kP = m.Env.PyDict_SetItem(m, ae, kN, kO)
	a = m.M
	if kP < eG {
		f = eG
		g = a5
		goto a
	}
	eH = 0
	eI = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	kR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[176])))
	kS = m.Env.PyDict_SetItem(m, ae, kQ, kR)
	a = m.M
	if kS < eH {
		f = eH
		g = a5
		goto a
	}
	cL = 0
	eJ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[164])))
	kU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[177])))
	kV = m.Env.PyDict_SetItem(m, ae, kT, kU)
	a = m.M
	if kV < cL {
		f = cL
		g = a5
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[178])))
	bo = Fn8907(m, aG, kX, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	if bo == 0 {
		f = cL
		g = a5
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eK {
		goto ac
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eL
	if eL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eM {
		goto ad
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eN
	if eN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kY
	kZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kZ
	bU = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k2
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if as == 0 {
		goto bJ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eR + 1
bK:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[159])))
	bp = m.Env.PyObject_VectorcallMethod(m, k4, b+80, int32(-2147483646), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn8847(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eS {
		goto af
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bp != 0 {
		goto bL
	}
bJ:
	f = 0
	g = 680
	goto a
bE:
	kz = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	aF = kz
	goto bF
bG:
	kL = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	aG = kL
	goto bH
bL:
	eU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ag:
	k5 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[159])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eX == 0 {
		goto bM
	}
	k7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	aH = k7
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	eY = 684
	cM = 0
	if aH == cM {
		f = cM
		g = eY
		goto a
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W == 0 {
		bq = cM
		goto e
	}
	eZ = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[175])))
	lb = m.G36
	lc = m.Env.PyDict_SetItem(m, W, la, lb)
	a = m.M
	if lc < eZ {
		bq = eZ
		goto e
	}
	e0 = 0
	e1 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[160])))
	le = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[183])))
	lf = m.Env.PyDict_SetItem(m, W, ld, le)
	a = m.M
	if lf < e0 {
		bq = e0
		goto e
	}
	e2 = 0
	e3 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[184])))
	lh = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[185])))
	li = m.Env.PyDict_SetItem(m, W, lg, lh)
	a = m.M
	if li < e2 {
		bq = e2
		goto e
	}
	cN = 0
	e4 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[164])))
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[186])))
	ll = m.Env.PyDict_SetItem(m, W, lj, lk)
	a = m.M
	if cN <= ll {
		goto bO
	}
	bq = cN
e:
	br = 0
	iV = bq
	iW = 685
	iX = br
	iY = br
	iZ = br
	i0 = br
	i1 = br
	goto bs
bM:
	k8 = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	aH = k8
	goto bN
bO:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[187])))
	bs = Fn8907(m, aH, ln, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	if bs == 0 {
		f = cN
		g = eY
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fb + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	lo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lo
	bV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lr
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	if at == 0 {
		goto bQ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fc + 1
bR:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[159])))
	bt = m.Env.PyObject_VectorcallMethod(m, lt, b+80, int32(-2147483646), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn8847(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if bt != 0 {
		goto bS
	}
bQ:
	f = 0
	g = 687
	goto a
bS:
	ff = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
al:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bW = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[190])))
	d = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	Fn8847(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	if d == 0 {
		f = bW
		g = 689
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fi {
		goto am
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj
	if fj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
am:
	lw = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[154])))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if fl == 0 {
		goto bU
	}
	ly = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	q = ly
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	fm = 691
	if q == 0 {
		dp = bW
		dq = fm
		goto F
	}
	lA = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[156])))
	if q != fn {
		goto bW
	}
	bX = 1
G:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	if bX == fy {
		goto bX
	}
	lO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[191])))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		bw = cP
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[191])))
	bw = lQ
bY:
	lR = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[192])))
	lS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fB == 0 {
		goto bZ
	}
	lT = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, e, fA)
	a = m.M
	af = lT
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	cQ = 693
	cR = 0
	if af == cR {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	lV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[193])))
	lW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fD == 0 {
		goto b1
	}
	lX = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, af, fC)
	a = m.M
	ag = lX
b2:
	if ag == 0 {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		goto ao
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fG + 1
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[194])))
	cT = m.Env.PyObject_VectorcallMethod(m, l1, b+80, int32(-2147483647), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	Fn8847(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	fH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if cT != 0 {
		goto b4
	}
	iT = cQ
	iU = bw
b5:
	be = 0
	bf = iT
	bg = iU
d:
	N = 0
	i = be
	u = c
	v = bf
	w = e
	x = N
	j = N
	k = N
	l = N
	n = N
	o = N
	p = N
	y = d
	z = N
	A = N
	B = N
	C = N
	D = N
	E = N
	F = bg
	goto b
bU:
	lz = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	q = lz
	goto bV
F:
	I = 0
	i = dp
	u = c
	v = dq
	w = e
	x = I
	j = I
	k = I
	l = I
	n = I
	o = I
	p = I
	y = d
	z = I
	A = I
	B = I
	C = I
	D = I
	E = I
	F = I
	goto b
bW:
	lB = m.G5
	if q == lB {
		bX = 0
		goto G
	}
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G17
	if lC != lD {
		goto b6
	}
	lE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lE != 1 {
		goto b7
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cO = bu & 32
	fo = int32(uint32(bu)>>2) & 7
	if fo == 1 {
		goto b8
	}
	if fo != 2 {
		goto b9
	}
	if cO == 0 {
		goto ca
	}
	if bu&64 != 0 {
		goto cb
	}
	fp = 28
cc:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(q+fp))))
	bv = lF
f:
	if bv == 45 {
		ft = 1
		goto cd
	}
b7:
	ft = 0
cd:
	bX = ft
	goto G
b6:
	fu = 0
	lN = m.Env.PyObject_RichCompare(m, q, fn, int32(2))
	a = m.M
	fv = Fn8994(m, lN)
	a = m.M
	if fv < fu {
		dp = fu
		dq = fm
		goto F
	}
	bX = fv
	goto G
b9:
	if cO == 0 {
		goto ce
	}
	if bu&64 != 0 {
		goto cf
	}
	fr = 28
cg:
	fs = q + fr
ch:
	lM = *(*int32)(unsafe.Add(a, uint32(fs)))
	bv = lM
	goto f
ca:
	lJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	bv = lK
	goto f
b8:
	if cO == 0 {
		goto ci
	}
	if bu&64 != 0 {
		goto cj
	}
	fq = 28
ck:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(q+fq))))
	bv = lG
	goto f
cb:
	fp = 20
	goto cc
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	bv = lI
	goto f
cj:
	fq = 20
	goto ck
ce:
	lL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	fs = lL
	goto ch
cf:
	fr = 20
	goto cg
H:
	mB = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < gl {
		goto cl
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = gl + 1
cl:
	mD = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[195])))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gn == 0 {
		goto cm
	}
	mF = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, gm)
	a = m.M
	S = mF
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	mH = m.G5
	gp = 701
	if S != 0 {
		goto co
	}
	cl = 0
	cm = gp
	cn = mH
I:
	ab = 0
	i = cl
	u = c
	v = cm
	w = e
	x = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	y = d
	z = ab
	A = ab
	B = ab
	C = cn
	D = L
	E = G
	F = H
	goto b
cp:
	Fn8847(m, cY)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Fn8847(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	Fn8847(m, c0)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9028(m, b0, my, mz, mA)
	a = m.M
	L = Q
	G = c3
	H = P
	goto H
b4:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
	L = gk
	G = cT
	H = bw
	goto H
bX:
	l2 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[154])))
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if fK == 0 {
		goto cq
	}
	l4 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	P = l4
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	if P != 0 {
		goto cs
	}
	dp = 0
	dq = 695
	goto F
bZ:
	lU = m.Env.PyObject_GetAttr(m, e, fA)
	a = m.M
	af = lU
	goto b0
b1:
	lY = m.Env.PyObject_GetAttr(m, af, fC)
	a = m.M
	ag = lY
	goto b2
cq:
	l5 = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	P = l5
	goto cr
cs:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fL
	l6 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[154])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fN == fL {
		goto ct
	}
	l8 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, d, fM)
	a = m.M
	aI = l8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	a6 = 696
	if aI == 0 {
		iT = a6
		iU = P
		goto b5
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	fO = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = Fn8871(m, mb, b+84, -2147483646, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	fP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fR
	if aJ == fR {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[198])))
	J = Fn9083(m, aJ, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	if J == 0 {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[199])))
	ah = Fn9083(m, aJ, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	if ah == 0 {
		goto ar
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mh = m.G43
	if mg == mh {
		goto cv
	}
	bx = ah
	fW = -2147483648
	cV = 0
	fX = b + 84
cw:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	Q = Fn8871(m, bx, fX, fW, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn8847(m, cV)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto as
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	if Q == f1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f2 {
		goto at
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f3
	if f3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
at:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9033(m, b0, b+124, b+120, b+116)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
cx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[194])))
	cX = m.Env.PyObject_VectorcallMethod(m, mj, b+80, int32(-2147483647), cW)
	a = m.M
	Fn8847(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	if cX != 0 {
		goto cy
	}
	b1 = 0
	Fn8847(m, b1)
	a = m.M
	Fn8847(m, b1)
	a = m.M
	Fn8847(m, b1)
	a = m.M
	f5 = m.G1
	Fn8873(m, f5+52123, 697, f5+775)
	a = m.M
	Fn9027(m, b0, b+132, b+140, b+128)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	by = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if by == b1 {
		goto J
	}
	ai = Fn8907(m, J, by, 0)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
av:
	if ai == 0 {
		goto J
	}
	mk = m.G31
	if ai == mk {
		goto aw
	}
	ml = m.G30
	if ai == ml {
		goto aw
	}
	mm = m.G5
	if ai != mm {
		goto cz
	}
aw:
	mn = m.G31
	c1 = base.B2i32(ai == mn)
cA:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		goto ax
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	if c1 < 0 {
		goto J
	}
	if c1 != 0 {
		goto cp
	}
	mp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8896(m, mp, cY, cZ, c0)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
J:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9028(m, b0, mq, mr, ms)
	a = m.M
	K = 0
	i = K
	u = c
	v = a6
	w = e
	x = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	y = d
	z = K
	A = K
	B = K
	C = K
	D = Q
	E = K
	F = P
	goto b
ct:
	l9 = m.Env.PyObject_GetAttr(m, d, fM)
	a = m.M
	aI = l9
	goto cu
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gh {
		goto ay
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gi
	if gi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gj
	be = gj
	bf = a6
	bg = P
	goto d
cv:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fS {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fS + 1
cB:
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	fU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	bx = bZ
	fW = 1
	cV = cU
	fX = b + 80
	goto cw
cy:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	mt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8847(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	mu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8847(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8847(m, mv)
	a = m.M
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[200])))
	bz = Fn8907(m, J, mx, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	if bz != 0 {
		goto cD
	}
	R = 0
	i = ge
	u = c
	v = a6
	w = e
	x = R
	j = R
	k = R
	l = R
	n = R
	o = R
	p = R
	y = d
	z = R
	A = R
	B = R
	C = R
	D = Q
	E = cX
	F = P
	goto b
cz:
	mo = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	c1 = mo
	goto cA
cD:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	L = Q
	G = cX
	H = P
	goto H
cm:
	mG = m.Env.PyObject_GetAttr(m, d, gm)
	a = m.M
	S = mG
	goto cn
co:
	mI = m.G31
	if S == mI {
		goto aC
	}
	mJ = m.G30
	if S == mJ {
		goto aC
	}
	mK = m.G5
	if S != mK {
		goto cE
	}
aC:
	mL = m.G31
	gs = base.B2i32(S == mL)
cF:
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		goto aD
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	mN = m.G5
	if gs == aK {
		X = aK
		Y = aK
		T = mN
		goto aE
	}
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9033(m, bA, b+136, b+116, b+120)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gv
	mO = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[195])))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gx == gv {
		goto cG
	}
	mQ = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, d, gw)
	a = m.M
	aj = mQ
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	c4 = 0
	if aj == c4 {
		au = c4
		av = c4
		goto c
	}
	mS = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[201])))
	mT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gz == 0 {
		goto cI
	}
	mU = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aj, gy)
	a = m.M
	aL = mU
cJ:
	c5 = 0
	if aL == c5 {
		au = c5
		av = c5
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	gC = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[202])))
	a7 = Fn8907(m, aL, mX, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	if a7 != 0 {
		goto cK
	}
	au = aL
	av = gC
c:
	Fn8847(m, av)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	Fn8847(m, au)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8847(m, ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	nj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8847(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn9026(m, bA, nl)
	a = m.M
	if nm != 0 {
		goto cL
	}
	iS = 703
cM:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9028(m, bA, ou, ov, ow)
	a = m.M
	ox = m.G5
	cl = 0
	cm = iS
	cn = ox
	goto I
cE:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	mM = m.G5
	if gr < gq {
		cl = gq
		cm = gp
		cn = mM
		goto I
	}
	gs = gr
	goto cF
aE:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hg
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[203])))
	ak = Fn8869(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	bH = 710
	if ak == hg {
		goto aG
	}
	if G != 0 {
		goto cN
	}
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hh + 84662
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hh+11197, b)
	a = m.M
	Z = 0
	i = Z
	u = c
	v = bH
	w = e
	x = X
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	y = d
	z = Z
	A = Z
	B = Y
	C = T
	D = L
	E = Z
	F = H
	goto b
cG:
	mR = m.Env.PyObject_GetAttr(m, d, gw)
	a = m.M
	aj = mR
	goto cH
cO:
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hc + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = ax
	hd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hd {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hd + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = aw
	nD = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < he {
		goto aH
	}
	nE = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = hf
	if hf != 0 {
		goto aH
	}
	nF = m.G5
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	X = aw
	Y = ax
	T = bG
	goto aE
cL:
	g6 = m.G1
	Fn8873(m, g6+52123, 703, g6+775)
	a = m.M
	Fn9027(m, bA, b+128, b+140, b+132)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g7 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g8 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[205])))
	b6 = m.Env.PyObject_VectorcallMethod(m, ns, b+80, int32(-2147483646), int32(0))
	a = m.M
	Fn8847(m, c)
	a = m.M
	if b6 != 0 {
		goto cS
	}
	iS = 705
	goto cM
g:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	nn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8847(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	no = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8847(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	np = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8847(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	nq = m.G5
	if bG != 0 {
		goto cO
	}
	ay = 0
	i = bF
	u = c
	v = 708
	w = e
	x = aw
	j = ay
	k = ay
	l = ay
	n = ay
	o = ay
	p = ay
	y = d
	z = ay
	A = ay
	B = ax
	C = nq
	D = L
	E = G
	F = H
	goto b
cT:
	g4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g4 {
		aw = bE
		ax = a9
		goto g
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g5
	if g5 != 0 {
		aw = bE
		ax = a9
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aw = bE
	ax = a9
	goto g
cI:
	mV = m.Env.PyObject_GetAttr(m, aj, gy)
	a = m.M
	aL = mV
	goto cJ
cK:
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gD {
		goto aI
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gE
	if gE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aI:
	mY = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mY
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	s = Fn8871(m, m0, b+84, -2147483646, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	Fn8847(m, a8)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gF {
		goto aJ
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gG
	if gG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gH
	if s == gH {
		b5 = a8
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m1 = m.G21
	if gI == m1 {
		goto cU
	}
	m2 = m.G20
	if gI != m2 {
		goto cV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gJ != 2 {
		bB = gJ
		goto aK
	}
	gK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gL {
		gM = gK
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gL + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gM = m3
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gN + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	c7 = b4
	c8 = b3
aL:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aw = c7
	ax = c8
	goto g
cY:
	ng = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	nh = Fn8996(m, ng)
	a = m.M
	if 0 <= nh {
		goto cT
	}
	au = O
	av = bE
	goto c
h:
	au = 0
	av = b5
	goto c
cV:
	gV = 0
	O = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if O == gV {
		au = gV
		av = a8
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c9
	nb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	da = *(*int32)(unsafe.Add(a, uint32(nb)+112))
	a9 = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	if a9 == c9 {
		gY = c9
		goto cZ
	}
	bE = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bE != 0 {
		goto cY
	}
	gY = 1
cZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	g1 = 0
	nc = Fn8997(m)
	a = m.M
	if nc != 0 {
		b5 = g1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g2 = m.G1
	if a9 != 0 {
		goto c0
	}
	g3 = 30796
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g2 + g3
	nd = m.G25
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, g2+60307, b+64)
	a = m.M
	b5 = g1
	goto h
c2:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	gR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gR {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR + 1
c3:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		c7 = bD
		c8 = bC
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS + 1
	c7 = bD
	c8 = bC
	goto aL
aK:
	if bB < 3 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	m4 = m.G1
	m5 = m.G25
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+124907, b+32)
	a = m.M
	au = 0
	av = a8
	goto c
cU:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gO == 2 {
		goto c2
	}
	bB = gO
	goto aK
c4:
	c6 = 0
	if bB < c6 {
		b5 = c6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	gP = m.G1
	if bB != 0 {
		goto c5
	}
	gQ = 30796
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP + gQ
	m8 = m.G25
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, gP+60307, b+48)
	a = m.M
	au = 0
	av = c6
	goto c
c5:
	gQ = 125401
	goto c6
c0:
	g3 = 125401
	goto c1
cS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		goto aP
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ha
	if ha != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8847(m, nt)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	nu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8847(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	nv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8847(m, nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9028(m, bA, nw, nx, ny)
	a = m.M
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hb + 35365
	nz = m.G27
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, hb+11197, b+16)
	a = m.M
	nC = m.G5
	cl = b7
	cm = 708
	cn = nC
	goto I
aQ:
	iR = 0
	i = iJ
	u = c
	v = iK
	w = e
	x = X
	j = iL
	k = iM
	l = iN
	n = iO
	o = iP
	p = iQ
	y = d
	z = iR
	A = iR
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
aG:
	bd = 0
	iJ = bd
	iK = bH
	iL = aK
	iM = bd
	iN = bd
	iO = bd
	iP = bd
	iQ = bd
	goto aQ
cN:
	nL = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[207])))
	nM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hj == 0 {
		goto c7
	}
	nN = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, d, hi)
	a = m.M
	al = nN
c8:
	if al == 0 {
		goto aG
	}
	nP = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[208])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hl == 0 {
		goto c9
	}
	nR = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, d, hk)
	a = m.M
	az = nR
da:
	if az != 0 {
		goto db
	}
	cb = 0
	cc = bH
	cd = aK
	ce = al
K:
	cf = 0
	iJ = cb
	iK = cc
	iL = cd
	iM = cf
	iN = cf
	iO = cf
	iP = cf
	iQ = ce
	goto aQ
c7:
	nO = m.Env.PyObject_GetAttr(m, d, hi)
	a = m.M
	al = nO
	goto c8
c9:
	nS = m.Env.PyObject_GetAttr(m, d, hk)
	a = m.M
	az = nS
	goto da
dc:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	hF = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[210])))
	aO = Fn8862(m, n1, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO == dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[209])))
	h = Fn9018(m, aO, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	if h == 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	hG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hG {
		goto aS
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH
	if hH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[211])))
	U = Fn8869(m, n5)
	a = m.M
	if U != 0 {
		goto dd
	}
	dn = 0
	do = bK
aT:
	bP = 0
	i = dn
	u = c
	v = 713
	w = e
	x = X
	j = do
	k = bP
	l = bP
	n = bP
	o = bP
	p = bP
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
db:
	nT = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[212])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if hn == 0 {
		goto de
	}
	nV = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, d, hm)
	a = m.M
	aM = nV
df:
	if aM != 0 {
		goto dg
	}
	cb = az
	cc = 711
	cd = aK
	ce = al
	goto K
de:
	nW = m.Env.PyObject_GetAttr(m, d, hm)
	a = m.M
	aM = nW
	goto df
dg:
	nX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nY = m.G43
	if nX == nY {
		goto dh
	}
	bI = ak
	hs = b + 80 | 4
	ht = -2147483645
	dc = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	nZ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[213])))
	if aN != 0 {
		goto dj
	}
	cb = az
	cc = bH
	cd = aM
	ce = al
	goto K
dh:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ho {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ho + 1
dk:
	hp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hp {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hp + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	bI = b9
	hs = b + 80
	ht = 4
	dc = b8
	goto di
dj:
	hu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hu {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hu + 1
dm:
	aa = m.Env.PyObject_Vectorcall(m, bI, hs, ht, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	Fn8847(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto aV
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		goto aX
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	hB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hB {
		goto aY
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	hD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aZ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	if aa != 0 {
		goto dc
	}
	cb = ca
	cc = bH
	cd = ca
	ce = ca
	goto K
aR:
	aT = 0
	i = dd
	u = c
	v = 712
	w = e
	x = X
	j = aT
	k = aT
	l = aT
	n = aT
	o = aT
	p = aT
	y = d
	z = aT
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dd:
	n6 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[214])))
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if hJ == 0 {
		goto dn
	}
	n8 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, d, hI)
	a = m.M
	am = n8
do:
	if am == 0 {
		dn = U
		do = bK
		goto aT
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hK + 1
dp:
	oa = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[215])))
	ob = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hM == 0 {
		goto dq
	}
	oc = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, e, hL)
	a = m.M
	aP = oc
dr:
	hN = 714
	if aP != 0 {
		goto ds
	}
	dh = hN
	di = bK
	dj = 0
	dk = h
a0:
	ia = 0
	i = U
	u = c
	v = dh
	w = e
	x = X
	j = di
	k = dj
	l = dk
	n = ia
	o = ia
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dn:
	n9 = m.Env.PyObject_GetAttr(m, d, hI)
	a = m.M
	am = n9
	goto do
dq:
	od = m.Env.PyObject_GetAttr(m, e, hL)
	a = m.M
	aP = od
	goto dr
dt:
	op = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oq = m.G43
	if op == oq {
		goto du
	}
	bc = U
	ig = b + 80 | 4
	ci = 0
	ih = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	or = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[216])))
	if aS == 0 {
		iw = bc
		ix = ci
		iy = aB
		iz = aR
		iA = am
		goto dw
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ii {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ii + 1
dx:
	bN = m.Env.PyObject_Vectorcall(m, bc, ig, ih, aS)
	a = m.M
	Fn8847(m, ci)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ij {
		goto a1
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ik
	if ik != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	il = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < il {
		goto a2
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = im
	if im != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto a3
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = io
	if io != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a3:
	ip = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ip {
		goto a4
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iq
	if iq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto a5
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a5:
	it = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < it {
		goto a6
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu
	if iu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	iv = 0
	if bN != 0 {
		goto dy
	}
	cj = 0
	iw = iv
	ix = cj
	iy = cj
	iz = cj
	iA = cj
dw:
	iB = 0
	i = iw
	u = c
	v = 713
	w = e
	x = X
	j = ix
	k = iB
	l = iy
	n = iB
	o = iz
	p = iA
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
ds:
	oe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	of = m.G43
	if oe == of {
		goto dz
	}
	cg = b + 84
	ba = 0
	aA = h
	ch = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	og = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[217])))
	if aQ == 0 {
		hZ = ba
		h0 = aA
		h1 = aP
		goto dA
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS + 1
dB:
	bb = m.Env.PyObject_Vectorcall(m, aA, cg, ch, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	Fn8847(m, ba)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	hV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hV {
		goto a8
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hW
	if hW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a8:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a9:
	if bb != 0 {
		goto dC
	}
	dg = 0
	hZ = dg
	h0 = dg
	h1 = dg
dA:
	h2 = 0
	i = U
	u = c
	v = hN
	w = e
	x = X
	j = h2
	k = hZ
	l = h0
	n = h1
	o = h2
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dz:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hO + 1
dD:
	hP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hP {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP + 1
dE:
	de = 1
	df = b + 80
	hQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hQ {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cg = df
	ba = bM
	aA = bL
	ch = de
	goto M
dC:
	oh = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[218])))
	oi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if h4 == 0 {
		goto dF
	}
	oj = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, h3)
	a = m.M
	aB = oj
dG:
	h5 = 715
	h6 = 0
	if aB != 0 {
		goto dH
	}
	h7 = 0
	dh = h5
	di = h6
	dj = h7
	dk = h7
	goto a0
dF:
	ok = m.Env.PyObject_GetAttr(m, d, h3)
	a = m.M
	aB = ok
	goto dG
dH:
	ol = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[219])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if h9 == 0 {
		goto dI
	}
	on = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, d, h8)
	a = m.M
	aR = on
dJ:
	if aR != 0 {
		goto dt
	}
	dh = h5
	di = h6
	dj = 0
	dk = aB
	goto a0
dI:
	oo = m.Env.PyObject_GetAttr(m, d, h8)
	a = m.M
	aR = oo
	goto dJ
du:
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ib {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ib + 1
dK:
	ic = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ic {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic + 1
dL:
	id = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	bc = dl
	ig = b + 80
	ci = dm
	ih = 2
	goto dv
dy:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = Fn8871(m, ot, b+84, -2147483647, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	Fn8847(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	iC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bb:
	if bO == 0 {
		dn = iv
		do = 0
		goto aT
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iG = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < iH {
		cr = iG
		cs = c
		ct = e
		cu = X
		cv = d
		cw = h
		cx = aa
		cy = Y
		cz = T
		cA = L
		cB = G
		cC = H
		goto bh
	}
	iI = m.G5
	*(*int32)(unsafe.Add(a, uint32(iI))) = iH + 1
	dr = iI
	ds = c
	dt = e
	du = X
	dv = d
	dw = h
	dx = aa
	dy = Y
	dz = T
	dA = L
	dB = G
	dC = H
	goto bg
}
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jQ, c, ak, jR, bc, bT, bU, cS, bV, cT, bW, cU, bX, cV, bY, cW int32
	var bZ, cX, b0, cY, b1, cZ, b2, c0, b3, c1, jS, jT, c2, jU, c3, jV int32
	var c4, N, c5, jW, c6, jX, c7, O, c8, jY, c9, jZ, da, P, db, j0 int32
	var dc, j1, dd, Q, de, j2, df, j3, dg, R, j4, b4, j5, b5, j6, b6 int32
	var j7, b7, j8, r, bd, dh, di, be, dj, dk, dl, bf, dm, dn, do, dp int32
	var bg, dq, dr, ds, dt, du, bh, dv, b8, b9, ca, cb, cc, cd, dw, ce int32
	var dx, cf, dy, cg, dz, ch, dA, j9, dB, ka, dC, ci, kb, dD, kc, dE int32
	var cj, kd, dF, ke, dG, ck, kf, dH, kg, dI, cl, kh, dJ, ki, dK, aw int32
	var kj, dL, dM, kk, kl, km, d, f, s, t, u, e, dN, dO, kn, dP int32
	var b, dQ, dR, dS, ko, cm, kp, ax, dT, kq, dU, dV, kr, ks, kt, cn int32
	var ku, ay, co, dW, kv, kw, dX, kx, ky, dY, kz, kA, az, dZ, d0, d1 int32
	var kB, d2, kC, d3, kD, kE, al, d4, kF, S, d5, d6, kG, d7, kH, d8 int32
	var kI, kJ, d9, ea, eb, kK, ec, kL, ed, kM, kN, T, U, ee, ef, kO int32
	var eg, kP, eh, kQ, kR, ei, cp, ej, ek, kS, el, kT, cq, kU, aA, em int32
	var en, kV, kW, kX, kY, kZ, eo, k0, k1, ep, cr, k2, eq, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, bi, V, le, lf, aB, er, es, lg int32
	var lh, aC, et, eu, ev, ew, ex, ey, w, li, ez, lj, eA, lk, ll, cs int32
	var lm, eB, eC, ln, eD, lo, eE, lp, l, lq, eF, lr, ct, ls, aD, eG int32
	var eH, lt, lu, lv, lw, lx, eI, ly, lz, eJ, cu, lA, eK, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, bj, W, lM, lN, aE, eL, eM, lO int32
	var lP, aF, eN, eO, eP, eQ, eR, eS, x, lQ, eT, lR, eU, lS, lT, aG int32
	var lU, eV, eW, lV, eX, lW, eY, lX, o, lY, lZ, l4, l5, eZ, e0, e1 int32
	var l6, cv, l7, aH, e2, e3, l8, l9, ma, e4, y, mb, mc, cw, cx, e5 int32
	var e6, e7, e8, aI, e9, am, fa, bk, fb, fc, fd, fe, ff, fg, p, md int32
	var fh, me, fi, mf, mg, fj, mh, mi, mj, mk, fk, fl, ml, mm, mn, mo int32
	var fm, fn, mp, fo, mq, fp, mr, ms, fq, mt, fr, mu, fs, mv, mw, mx int32
	var my, ft, mz, fu, mA, fv, mB, mC, fw, z, fx, fy, mD, mE, mF, mG int32
	var fz, mH, fA, mI, mJ, fB, fC, fD, fE, fF, mK, mL, E, mM, fG, mN int32
	var fH, mO, mP, A, fI, fJ, mQ, mR, cy, cz, fK, fL, fM, fN, aJ, fO int32
	var cA, fP, X, fQ, fR, mS, fS, mT, fT, mU, mV, fU, fV, fW, fX, fY int32
	var fZ, f0, mW, f1, mX, mY, f2, mZ, f3, m0, f4, m1, m2, f5, m3, f6 int32
	var m4, f7, m5, m6, f8, f9, m7, m8, bl, ga, gb, gc, gd, m9, ge, na int32
	var gf, nb, nc, nd, ne, gg, nf, gh, ng, gi, nh, ni, nj, nk, gj, nl int32
	var gk, nm, gl, nn, no, np, nq, gm, nr, gn, ns, gp, nt, nu, gq, nv int32
	var gr, nw, gs, nx, ny, gt, nz, nA, F, nB, gu, nC, gv, nD, nE, B int32
	var gw, gx, nF, nG, cB, cC, gy, gz, gA, gB, cD, gC, aK, gD, Y, gE int32
	var gF, nH, gG, nI, gH, nJ, nK, gI, gJ, gK, gL, nL, nM, G, nN, gM int32
	var nO, gN, nP, nQ, C, gO, gP, nR, nS, cE, cF, gQ, gR, gS, gT, aL int32
	var gU, cG, gV, Z, gW, gX, nT, gY, nU, gZ, nV, nW, g0, cH, g1, g2 int32
	var nX, nY, H, nZ, g3, n0, g4, n1, n2, I, g5, g6, n3, g7, n4, g8 int32
	var n5, n6, g9, ha, hb, hc, hd, he, n7, hf, n8, n9, hg, oa, ob, oc int32
	var od, hh, hi, oe, of, q, og, hj, oh, hk, oi, oj, J, hl, hm, ok int32
	var hn, ol, ho, om, on, hp, hq, hr, hs, oo, ht, op, hu, oq, or, K int32
	var cI, hv, hw, os, hx, ot, hy, ou, ov, hz, hA, hB, hC, ow, hD, ox int32
	var hE, oy, oz, n, hF, oA, hG, oB, hH, oC, oD, v, cJ, oE, hI, oF int32
	var hJ, oG, oH, D, hK, oI, hL, oJ, hM, oK, oL, L, oM, hN, oN, hO int32
	var oO, oP, aa, oQ, ab, hP, oR, oS, ac, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, oT, h4, oU, h5, oV, oW, h6, h7, h8 int32
	var oX, h9, oY, ia, oZ, o0, o1, o2, ib, o3, ic, o4, id, o5, o6, o7 int32
	var o8, ie, o9, ig, pa, ih, pb, pc, pd, pe, ii, ij, ik, il, pf, im int32
	var pg, ph, in, io, ip, iq, pi, ir, pj, pk, is, it, iu, pl, pm, bm int32
	var iv, iw, ix, iy, pn, iz, po, iA, pp, pq, pr, ps, iB, pt, iC, pu int32
	var iD, pv, pw, px, py, iE, iF, iG, iH, pz, iI, pA, pB, iJ, iK, iL int32
	var iM, pC, iN, pD, pE, iO, iP, iQ, pF, pG, bn, iR, iS, iT, iU, iV int32
	var iW, pH, pI, bo, iX, iY, iZ, i0, i1, i2, i3, i4, aM, aN, an, ao int32
	var ap, i5, cK, cL, cM, cN, cO, g, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aq, jm, jn, bp, bq, br, bs, bt, bu, cP, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, jo, jp, aX, aY, aZ, a0, a1, a2, a3, a4, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, jq, jr, ad, ae, af, ag, ah, ai, aj, js int32
	var jt, ju, jv, jw, jx, ar, as, at, au, av, jy, jz, a5, a6, a7, a8 int32
	var a9, h, i, j, k, jA, jB, bM, bN, bO, jC, jD, jE, jF, jG, jH int32
	var cQ, bP, jI, jJ, jK, ba, bQ, pJ, pK, pL, bR, cR, bS, jL, jM, jN int32
	var jO, jP int32
	var bb, pM, pN, pO, pP, pQ int64
	_, _, _ = kj, km, pL
	jQ = m.G0
	c = jQ - 160
	m.G0 = c
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bb
	ak = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jR
	pM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pQ
	if l3 == 0 {
		goto x
	}
	bc = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < bc {
		bR = bc
		goto k
	}
	if bT == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 10:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 104311
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 30796
	kj = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bh
	}
	dL = aw + 6360
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dL
	if l2 < 5 {
		goto bj
	}
	dM = 10
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dM
	kk = m.G10
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, aw+124823, c)
	a = m.M
	bR = 0
k:
	cR = bR
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(c+112+cR)))
	if bS == 0 {
		goto l
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jL {
		goto l
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jM
	if jM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
l:
	jN = cR + 4
	if jN != 40 {
		cR = jN
		goto bl
	}
	jO = m.G1
	Fn11358(m, jO+103068, 270, jO+2301)
	a = m.M
	jP = 0
bm:
	m.G0 = c + 160
	return jP
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 5
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ + 104311
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bQ + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bQ + 30796
	pJ = m.G10
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_Format(m, pK, bQ+124823, c+32)
	a = m.M
	bR = bc
	goto k
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ + 1
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + 1
bp:
	dS = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[227])))
	cm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[228])))
	kp = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cm, kp)
	a = m.M
	if ax == 0 {
		goto bq
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dT < 1073741824 {
		goto br
	}
	kq = m.G5
	if ax == kq {
		goto m
	}
I:
	kB = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[229])))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if d3 == 0 {
		goto bs
	}
	kD = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, b, d2)
	a = m.M
	al = kD
bt:
	d4 = 278
	if al == 0 {
		h = d
		i = f
		j = e
		k = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	kF = m.G38
	S = Fn11369(m, kF, c+68, -2147483647)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	if S == 0 {
		h = d
		i = f
		j = e
		k = d4
		goto b
	}
	kG = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[230])))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if d8 == 0 {
		goto bu
	}
	kI = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, b, d7, S)
	a = m.M
	d9 = kI
bv:
	if 0 <= d9 {
		goto bw
	}
	ar = S
	as = d
	at = f
	au = e
	av = 278
n:
	jy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jy {
		h = as
		i = at
		j = au
		k = av
		goto b
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jz
	if jz != 0 {
		h = as
		i = at
		j = au
		k = av
		goto b
	}
	a5 = ar
	a6 = as
	a7 = at
	a8 = au
	a9 = av
g:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a6
	i = a7
	j = a8
	k = a9
b:
	jA = m.G1
	Fn11358(m, jA+103068, k, jA+2301)
	a = m.M
	jB = 0
	bM = h
	bN = i
	bO = j
bx:
	jC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jC {
		goto K
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jD
	if jD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	jE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jE {
		goto L
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jF
	if jF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
L:
	jG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jG {
		goto M
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jH
	if jH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
M:
	cQ = 0
by:
	bP = *(*int32)(unsafe.Add(a, uint32(c+112+cQ)))
	if bP == 0 {
		goto o
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jI {
		goto o
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jJ
	if jJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
o:
	jK = cQ + 4
	if jK != 40 {
		cQ = jK
		goto by
	}
	jP = jB
	goto bm
x:
	r = 0
	switch l2 + -5 {
	case 0:
		b8 = r
		b9 = r
		ca = r
		cb = r
		cc = r
		goto N
	case 1:
		dr = r
		ds = r
		dt = r
		du = r
		goto O
	case 2:
		dn = r
		do = r
		dp = r
		goto P
	case 3:
		dk = r
		dl = r
		goto Q
	case 4:
		di = r
		goto R
	case 5:
		goto bz
	default:
		goto bg
	}
y:
	jS = m.G1
	jT = Fn11429(m, l3, l1+l2<<2, c+64, c+112, l2, bT, jS+104311)
	a = m.M
	if jT < 0 {
		bR = bc
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if c2 != 0 {
		N = c2
		goto bA
	}
	jU = m.G30
	c3 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < c3 {
		goto bB
	}
	jV = m.G30
	*(*int32)(unsafe.Add(a, uint32(jV))) = c3 + 1
bB:
	c4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c4
	N = c4
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if c5 != 0 {
		O = c5
		goto bC
	}
	jW = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < c6 {
		goto bD
	}
	jX = m.G5
	*(*int32)(unsafe.Add(a, uint32(jX))) = c6 + 1
bD:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c7
	O = c7
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if c8 != 0 {
		P = c8
		goto bE
	}
	jY = m.G31
	c9 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < c9 {
		goto bF
	}
	jZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(jZ))) = c9 + 1
bF:
	da = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = da
	P = da
bE:
	db = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if db != 0 {
		Q = db
		goto bG
	}
	j0 = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < dc {
		goto bH
	}
	j1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j1))) = dc + 1
bH:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dd
	Q = dd
bG:
	de = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if de != 0 {
		R = de
		goto bI
	}
	j2 = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < df {
		goto bJ
	}
	j3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j3))) = df + 1
bJ:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dg
	R = dg
bI:
	if 4 < uint32(l2) {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c+112+l2<<2)))
	if j4 != 0 {
		goto bK
	}
	ba = l2
	goto e
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c1 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b3
	goto y
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c0 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b2
	goto z
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cZ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cZ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b1
	goto A
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cY + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b0
	goto B
D:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cX + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bZ
	goto C
E:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bY
	goto D
F:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cV {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cV + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bX
	goto E
G:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cU + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bW
	goto F
H:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cT + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bV
	goto G
bf:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cS {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cS + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bU
	goto H
bK:
	b4 = l2 + 1
	if b4 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c+112+b4<<2)))
	if j5 == 0 {
		ba = b4
		goto e
	}
	b5 = l2 + 2
	if b5 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c+112+b5<<2)))
	if j6 == 0 {
		ba = b5
		goto e
	}
	b6 = l2 + 3
	if b6 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c+112+b6<<2)))
	if j7 == 0 {
		ba = b6
		goto e
	}
	b7 = l2 + 4
	if b7 == 5 {
		d = R
		f = Q
		s = N
		t = O
		u = P
		goto c
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c+112+b7<<2)))
	if j8 == 0 {
		ba = b7
		goto e
	}
	d = R
	f = Q
	s = N
	t = O
	u = P
	goto c
N:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dw {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dw + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dy {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dy + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dz {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dz + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dA {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dA + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ch
	if ca != 0 {
		ci = ca
		goto b0
	}
	j9 = m.G30
	dB = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < dB {
		goto b1
	}
	ka = m.G30
	*(*int32)(unsafe.Add(a, uint32(ka))) = dB + 1
b1:
	dC = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dC
	ci = dC
b0:
	if cb != 0 {
		cj = cb
		goto b2
	}
	kb = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < dD {
		goto b3
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = dD + 1
b3:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dE
	cj = dE
b2:
	if cc != 0 {
		ck = cc
		goto b4
	}
	kd = m.G31
	dF = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < dF {
		goto b5
	}
	ke = m.G31
	*(*int32)(unsafe.Add(a, uint32(ke))) = dF + 1
b5:
	dG = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dG
	ck = dG
b4:
	if b9 != 0 {
		cl = b9
		goto b6
	}
	kf = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < dH {
		goto b7
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = dH + 1
b7:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dI
	cl = dI
b6:
	if b8 != 0 {
		d = b8
		f = cl
		s = ci
		t = cj
		u = ck
		goto c
	}
	kh = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < dJ {
		goto b8
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = dJ + 1
b8:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dK
	d = dK
	f = cl
	s = ci
	t = cj
	u = ck
	goto c
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bh
	b8 = dr
	b9 = dt
	ca = bh
	cb = ds
	cc = du
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dq + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bg
	dr = dn
	ds = bg
	dt = dp
	du = do
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dm + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bf
	dn = dk
	do = bf
	dp = dl
	goto P
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dj {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dj + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = be
	dk = di
	dl = be
	goto Q
bz:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bd
	di = bd
	goto R
bh:
	dL = aw + 7330
	goto bi
bj:
	dM = 5
	goto bk
m:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ky
	dY = 276
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	az = Fn11369(m, kA, c+68, -2147483647)
	a = m.M
	if az == dX {
		h = d
		i = f
		j = e
		k = dY
		goto b
	}
	Fn11430(m, az)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		h = d
		i = f
		j = e
		k = dY
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	d1 = 276
	if d0 == 0 {
		a5 = az
		a6 = d
		a7 = f
		a8 = e
		a9 = d1
		goto g
	}
	h = d
	i = f
	j = e
	k = d1
	goto b
S:
	if 1073741823 < co {
		goto T
	}
	dW = co + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	kv = m.G5
	if ay != kv {
		goto I
	}
	goto m
bq:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto U
	}
	kr = m.G11
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, dV, ks)
	a = m.M
	if kt != 0 {
		goto ce
	}
	h = d
	i = f
	j = e
	k = 275
	goto b
br:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	ay = ax
	co = dU
	goto S
U:
	cn = Fn11374(m, cm)
	a = m.M
	if cn != 0 {
		goto cf
	}
	h = d
	i = f
	j = e
	k = 275
	goto b
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
cf:
	ku = *(*int32)(unsafe.Add(a, uint32(cn)))
	ay = cn
	co = ku
	goto S
T:
	kw = m.G5
	if ay != kw {
		goto I
	}
	goto m
bs:
	kE = m.Env.PyObject_GetAttr(m, b, d2)
	a = m.M
	al = kE
	goto bt
bu:
	kJ = m.Env.PyObject_SetAttr(m, b, d7, S)
	a = m.M
	d9 = kJ
	goto bv
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	kK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[230])))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if ed == 0 {
		goto cg
	}
	kM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, b, ec)
	a = m.M
	T = kM
ch:
	if T != 0 {
		goto ci
	}
	h = d
	i = f
	j = e
	k = 279
	goto b
cg:
	kN = m.Env.PyObject_GetAttr(m, b, ec)
	a = m.M
	T = kN
	goto ch
ci:
	U = m.Env.PyMemoryView_FromObject(m, T)
	a = m.M
	if U == 0 {
		ar = T
		as = d
		at = f
		au = e
		av = 279
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	kO = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[232])))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(kP)+76))
	if eh == 0 {
		goto cj
	}
	kQ = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, b, eg, U)
	a = m.M
	ei = kQ
ck:
	cp = 0
	if cp <= ei {
		goto cl
	}
	bp = U
	bq = d
	br = f
	bs = e
	bt = 279
	bu = cp
p:
	cP = 0
	bv = cP
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = cP
	bB = cP
	bC = bt
	bD = bu
cm:
	jo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jo {
		aX = bv
		aY = bx
		aZ = by
		a0 = bz
		a1 = bA
		a2 = bB
		a3 = bC
		a4 = bD
		goto q
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jp
	if jp != 0 {
		aX = bv
		aY = bx
		aZ = by
		a0 = bz
		a1 = bA
		a2 = bB
		a3 = bC
		a4 = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aX = bv
	aY = bx
	aZ = by
	a0 = bz
	a1 = bA
	a2 = bB
	a3 = bC
	a4 = bD
q:
	if a4 == 0 {
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		ah = a1
		ai = a2
		aj = a3
		goto r
	}
	bE = aX
	bF = aY
	bG = aZ
	bH = a0
	bI = a1
	bJ = a2
	bK = a3
	bL = a4
cn:
	jq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jq {
		ad = bE
		ae = bF
		af = bG
		ag = bH
		ah = bI
		ai = bJ
		aj = bK
		goto r
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jr
	if jr != 0 {
		ad = bE
		ae = bF
		af = bG
		ag = bH
		ah = bI
		ai = bJ
		aj = bK
		goto r
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	ad = bE
	ae = bF
	af = bG
	ag = bH
	ah = bI
	ai = bJ
	aj = bK
r:
	if ah == 0 {
		goto s
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < js {
		goto s
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jt
	if jt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ai == 0 {
		goto t
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ju {
		goto t
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jv
	if jv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if ad == 0 {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jw {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx
	if jx != 0 {
		h = ae
		i = af
		j = ag
		k = aj
		goto b
	}
	a5 = ad
	a6 = ae
	a7 = af
	a8 = ag
	a9 = aj
	goto g
cj:
	kR = m.Env.PyObject_SetAttr(m, b, eg, U)
	a = m.M
	ei = kR
	goto ck
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	kS = m.G5
	if f != kS {
		goto co
	}
	el = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[227])))
	cq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[233])))
	kU = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cq, kU)
	a = m.M
	if aA == 0 {
		goto cp
	}
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		w = aA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = em + 1
	w = aA
Y:
	li = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[234])))
	lj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eA == 0 {
		goto cq
	}
	lk = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, w, ez)
	a = m.M
	cs = lk
cr:
	lm = m.G5
	if cs != 0 {
		goto cs
	}
	bp = w
	bq = d
	br = lm
	bs = e
	bt = 282
	bu = cp
	goto p
h:
	jm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jm {
		goto Z
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jn
	if jn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	if aP == 0 {
		aX = aO
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		goto q
	}
	bv = aO
	bw = aP
	bx = aQ
	by = aR
	bz = aS
	bA = aT
	bB = aU
	bC = aV
	bD = aW
	goto cm
aa:
	jl = 0
	aO = jd
	aP = je
	aQ = jf
	aR = jg
	aS = jh
	aT = jl
	aU = jl
	aV = ji
	aW = jj
	aq = jk
	goto h
ab:
	jc = 0
	jd = jc
	je = i6
	jf = i7
	jg = i8
	jh = i9
	ji = ja
	jj = jc
	jk = jb
	goto aa
ac:
	lq = m.G5
	if d != lq {
		goto ct
	}
	eF = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[227])))
	ct = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[233])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, lr, ct, ls)
	a = m.M
	if aD == 0 {
		goto cu
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		x = aD
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG + 1
	x = aD
ad:
	lQ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[235])))
	lR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if eU == 0 {
		goto cv
	}
	lS = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, x, eT)
	a = m.M
	aG = lS
cw:
	lU = m.G5
	if aG != 0 {
		goto cx
	}
	ar = x
	as = lU
	at = l
	au = e
	av = 288
	goto n
co:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[236])))
	ep = Fn11472(m, f, k1)
	a = m.M
	if 0 <= ep {
		goto cy
	}
	h = d
	i = f
	j = e
	k = 283
	goto b
cp:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ae
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.G5
	kY = m.Env.PyErr_GivenExceptionMatches(m, en, kW)
	a = m.M
	if kY != 0 {
		goto cz
	}
	h = d
	i = kX
	j = e
	k = 282
	goto b
ae:
	kZ = m.G5
	eo = Fn11374(m, cq)
	a = m.M
	if eo != 0 {
		w = eo
		goto Y
	}
	h = d
	i = kZ
	j = e
	k = 282
	goto b
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
cy:
	if ep == 0 {
		l = f
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k2 = m.G17
	if cr != k2 {
		goto cA
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		V = f
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
	V = f
af:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[237])))
	aB = m.Env.PyUnicode_Concat(m, lf, V)
	a = m.M
	if aB != 0 {
		goto cB
	}
	i6 = 0
	i7 = d
	i8 = f
	i9 = e
	ja = 285
	jb = V
	goto ab
cA:
	k3 = m.G36
	if cr != k3 {
		goto cC
	}
	k4 = m.G36
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
	k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bi = k6
ag:
	if bi != 0 {
		V = bi
		goto af
	}
	h = d
	i = f
	j = e
	k = 286
	goto b
cC:
	k7 = m.G35
	if cr == k7 {
		k8 = m.G35
		k9 = *(*int32)(unsafe.Add(a, uint32(k8)+44))
		la = m.T0[k9].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bi = la
		goto ag
	}
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[238])))
	ld = m.Env.PyObject_Format(m, f, lc)
	a = m.M
	bi = ld
	goto ag
cB:
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aB
	lg = m.G25
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	aC = Fn11369(m, lh, c+68, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto ai
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	ev = 284
	if aC == 0 {
		h = d
		i = f
		j = e
		k = ev
		goto b
	}
	Fn11430(m, aC)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		h = d
		i = f
		j = e
		k = ev
		goto b
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex
	ey = 284
	if ex == 0 {
		a5 = aC
		a6 = d
		a7 = f
		a8 = e
		a9 = ey
		goto g
	}
	h = d
	i = f
	j = e
	k = ey
	goto b
cq:
	ll = m.Env.PyObject_GetAttr(m, w, ez)
	a = m.M
	cs = ll
	goto cr
cs:
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto aj
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	ln = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < eD {
		goto ak
	}
	lo = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = eE
	if eE != 0 {
		goto ak
	}
	lp = m.G5
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
ak:
	l = cs
	goto ac
i:
	lY = m.G31
	if e == lY {
		goto al
	}
	lZ = m.G30
	if e == lZ {
		goto al
	}
	l4 = m.G5
	if e != l4 {
		goto cD
	}
al:
	l5 = m.G31
	e0 = base.B2i32(e == l5)
cE:
	if e0 == 0 {
		goto cF
	}
	p = e
u:
	md = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[239])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(me)+76))
	if fi == 0 {
		goto cG
	}
	mf = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, b, fh, s)
	a = m.M
	fj = mf
cH:
	if 0 <= fj {
		goto cI
	}
	g = 298
a:
	h = o
	i = l
	j = p
	k = g
	goto b
ct:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[236])))
	eJ = Fn11472(m, d, lz)
	a = m.M
	if 0 <= eJ {
		goto cJ
	}
	h = d
	i = l
	j = e
	k = 289
	goto b
cu:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto am
	}
	lt = m.G11
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.G5
	lw = m.Env.PyErr_GivenExceptionMatches(m, eH, lu)
	a = m.M
	if lw != 0 {
		goto cK
	}
	h = lv
	i = l
	j = e
	k = 288
	goto b
am:
	lx = m.G5
	eI = Fn11374(m, ct)
	a = m.M
	if eI != 0 {
		x = eI
		goto ad
	}
	h = lx
	i = l
	j = e
	k = 288
	goto b
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
cJ:
	if eJ == 0 {
		o = d
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lA = m.G17
	if cu != lA {
		goto cL
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		W = d
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + 1
	W = d
an:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[240])))
	aE = m.Env.PyUnicode_Concat(m, lN, W)
	a = m.M
	if aE != 0 {
		goto cM
	}
	bp = W
	bq = d
	br = l
	bs = e
	bt = 291
	bu = 0
	goto p
cL:
	lB = m.G36
	if cu != lB {
		goto cN
	}
	lC = m.G36
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
	lE = m.T0[lD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bj = lE
ao:
	if bj != 0 {
		W = bj
		goto an
	}
	h = d
	i = l
	j = e
	k = 292
	goto b
cN:
	lF = m.G35
	if cu == lF {
		lG = m.G35
		lH = *(*int32)(unsafe.Add(a, uint32(lG)+44))
		lI = m.T0[lH].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bj = lI
		goto ao
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[238])))
	lL = m.Env.PyObject_Format(m, d, lK)
	a = m.M
	bj = lL
	goto ao
cM:
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eL {
		goto ap
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eM
	if eM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	lO = m.G25
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aF = Fn11369(m, lP, c+68, -2147483647)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	eP = 290
	if aF == 0 {
		h = d
		i = l
		j = e
		k = eP
		goto b
	}
	Fn11430(m, aF)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eQ {
		h = d
		i = l
		j = e
		k = eP
		goto b
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eR
	eS = 290
	if eR == 0 {
		a5 = aF
		a6 = d
		a7 = l
		a8 = e
		a9 = eS
		goto g
	}
	h = d
	i = l
	j = e
	k = eS
	goto b
cv:
	lT = m.Env.PyObject_GetAttr(m, x, eT)
	a = m.M
	aG = lT
	goto cw
cx:
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto ar
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	lV = m.G5
	eX = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < eX {
		o = aG
		goto i
	}
	lW = m.G5
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = eY
	if eY != 0 {
		o = aG
		goto i
	}
	lX = m.G5
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
	o = aG
	goto i
cD:
	eZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= eZ {
		e0 = eZ
		goto cE
	}
	h = o
	i = l
	j = e
	k = 294
	goto b
v:
	h = o
	i = l
	j = e
	k = 295
	goto b
cF:
	e1 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[227])))
	cv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[241])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, l6, cv, l7)
	a = m.M
	if aH == 0 {
		goto cO
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e2 {
		y = aH
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2 + 1
	y = aH
as:
	mb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mc = m.G43
	if mb == mc {
		goto cP
	}
	aI = y
	e9 = c + 68
	am = 0
	fa = -2147483646
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	bk = Fn11369(m, aI, e9, fa)
	a = m.M
	if am == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fb {
		goto w
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fc
	if fc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fd {
		goto at
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	if fe != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	if bk == 0 {
		goto v
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		p = bk
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		p = bk
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = bk
	goto u
cO:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cR
	}
	l8 = m.G11
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, e3, l9)
	a = m.M
	if ma == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	e4 = Fn11374(m, cv)
	a = m.M
	if e4 == 0 {
		goto v
	}
	y = e4
	goto as
cP:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e5 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e5 + 1
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e6 + 1
cT:
	e7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	aI = cw
	e9 = c + 64
	am = cx
	fa = 3
	goto cQ
cG:
	mg = m.Env.PyObject_SetAttr(m, b, fh, s)
	a = m.M
	fj = mg
	goto cH
cI:
	mh = m.G31
	if t == mh {
		goto av
	}
	mi = m.G30
	if t == mi {
		goto av
	}
	mj = m.G5
	if t != mj {
		goto cU
	}
av:
	mk = m.G31
	fl = base.B2i32(t == mk)
cV:
	if fl == 0 {
		goto aw
	}
	ml = m.G31
	if s == ml {
		goto ax
	}
	mm = m.G30
	if s == mm {
		goto ax
	}
	mn = m.G5
	if s != mn {
		goto cW
	}
ax:
	mo = m.G31
	fn = base.B2i32(s == mo)
cX:
	if fn != 0 {
		goto aw
	}
	mp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[242])))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mq)+76))
	if fp == 0 {
		goto cY
	}
	mr = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, b, fo, t)
	a = m.M
	fq = mr
cZ:
	if 0 <= fq {
		goto ay
	}
	g = 300
	goto a
az:
	g = 299
	goto a
cU:
	fk = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fk < 0 {
		goto az
	}
	fl = fk
	goto cV
ay:
	mz = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[243])))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+76))
	if fv == 0 {
		goto c0
	}
	mB = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, b, fu, p)
	a = m.M
	fw = mB
c1:
	if 0 <= fw {
		goto c2
	}
	g = 303
	goto a
aw:
	mt = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[242])))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(mu)+76))
	if fs == 0 {
		goto c3
	}
	mv = m.G5
	mw = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, b, fr, mv)
	a = m.M
	ft = mw
c4:
	if 0 <= ft {
		goto ay
	}
	g = 302
	goto a
cW:
	fm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fm < 0 {
		goto az
	}
	fn = fm
	goto cX
cY:
	ms = m.Env.PyObject_SetAttr(m, b, fo, t)
	a = m.M
	fq = ms
	goto cZ
c3:
	mx = m.G5
	my = m.Env.PyObject_SetAttr(m, b, fr, mx)
	a = m.M
	ft = my
	goto c4
c0:
	mC = m.Env.PyObject_SetAttr(m, b, fu, p)
	a = m.M
	fw = mC
	goto c1
c2:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 306
		goto a
	}
	fx = 0
	fy = 306
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[244])))
	mF = m.Env.PyDict_SetItem(m, z, mE, p)
	a = m.M
	if mF < fx {
		an = fx
		ao = fy
		ap = z
		goto d
	}
	mG = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[245])))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if fA == 0 {
		goto c5
	}
	mI = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, b, fz, z)
	a = m.M
	fB = mI
c6:
	fC = 0
	if fC <= fB {
		goto c7
	}
	fD = 0
	cK = fC
	cL = fD
	cM = fD
	cN = fy
	cO = z
aA:
	bE = cK
	bF = o
	bG = l
	bH = p
	bI = cL
	bJ = cM
	bK = cN
	bL = cO
	goto cn
d:
	i5 = 0
	cK = i5
	cL = an
	cM = i5
	cN = ao
	cO = ap
	goto aA
c5:
	mJ = m.Env.PyObject_SetAttr(m, b, fz, z)
	a = m.M
	fB = mJ
	goto c6
c7:
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		goto aB
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fF
	if fF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[246])))
	E = Fn11362(m, mL)
	a = m.M
	if E == 0 {
		goto aC
	}
	mM = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[247])))
	mN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if fH == 0 {
		goto c8
	}
	mO = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	A = mO
c9:
	if A != 0 {
		goto da
	}
	i6 = 0
	i7 = o
	i8 = l
	i9 = p
	ja = 309
	jb = E
	goto ab
aC:
	g = 309
	goto a
c8:
	mP = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	A = mP
	goto c9
da:
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto aD
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	mQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mR = m.G43
	if mQ == mR {
		goto db
	}
	aJ = A
	fO = c + 68
	cA = 0
	fP = -2147483648
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cA
	X = Fn11369(m, aJ, fO, fP)
	a = m.M
	Fn11346(m, cA)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fQ {
		goto aE
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fR
	if fR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	if X == 0 {
		goto aC
	}
	mS = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[248])))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(mT)+76))
	if fT == 0 {
		goto dd
	}
	mU = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, b, fS, X)
	a = m.M
	fU = mU
de:
	fV = 0
	if fV <= fU {
		goto df
	}
	an = fV
	ao = 309
	ap = X
	goto d
db:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fK + 1
dg:
	fL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fL {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fL + 1
dh:
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	aJ = cy
	fO = c + 64
	cA = cz
	fP = 1
	goto dc
dd:
	mV = m.Env.PyObject_SetAttr(m, b, fS, X)
	a = m.M
	fU = mV
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fW {
		goto aG
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fX
	if fX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[236])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[249])))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(mW)+76))
	if f1 == 0 {
		goto di
	}
	mX = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, b, f0, fZ)
	a = m.M
	f2 = mX
dj:
	if 0 <= f2 {
		goto dk
	}
	g = 310
	goto a
di:
	mY = m.Env.PyObject_SetAttr(m, b, f0, fZ)
	a = m.M
	f2 = mY
	goto dj
dk:
	mZ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[250])))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if f4 == 0 {
		goto dl
	}
	m1 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, b, f3, dO)
	a = m.M
	f5 = m1
dm:
	if 0 <= f5 {
		goto dn
	}
	g = 312
	goto a
dl:
	m2 = m.Env.PyObject_SetAttr(m, b, f3, dO)
	a = m.M
	f5 = m2
	goto dm
dn:
	m3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[251])))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if f7 == 0 {
		goto do
	}
	m5 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, b, f6, dP)
	a = m.M
	f8 = m5
dp:
	if 0 <= f8 {
		goto dq
	}
	g = 313
	goto a
do:
	m6 = m.Env.PyObject_SetAttr(m, b, f6, dP)
	a = m.M
	f8 = m6
	goto dp
dq:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f9 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kn
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bl = m.Env.PyObject_VectorcallMethod(m, m8, c+64, int32(-2147483646), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ga {
		goto aH
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gb
	if gb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	if bl == 0 {
		g = 314
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	m9 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[253])))
	na = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(na)+76))
	if gf == 0 {
		goto ds
	}
	nb = m.G5
	nc = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, b, ge, nb)
	a = m.M
	gg = nc
dt:
	if 0 <= gg {
		goto du
	}
	g = 315
	goto a
ds:
	nd = m.G5
	ne = m.Env.PyObject_SetAttr(m, b, ge, nd)
	a = m.M
	gg = ne
	goto dt
du:
	nf = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[254])))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if gi == 0 {
		goto dv
	}
	nh = m.G30
	ni = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, b, gh, nh)
	a = m.M
	gj = ni
dw:
	if 0 <= gj {
		goto dx
	}
	g = 316
	goto a
dv:
	nj = m.G30
	nk = m.Env.PyObject_SetAttr(m, b, gh, nj)
	a = m.M
	gj = nk
	goto dw
dx:
	nl = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[255])))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nm)+76))
	if gl == 0 {
		goto dy
	}
	nn = m.G5
	no = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, b, gk, nn)
	a = m.M
	gm = no
dz:
	if 0 <= gm {
		goto dA
	}
	g = 318
	goto a
dy:
	np = m.G5
	nq = m.Env.PyObject_SetAttr(m, b, gk, np)
	a = m.M
	gm = nq
	goto dz
dA:
	nr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[256])))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ns)+76))
	if gp == 0 {
		goto dB
	}
	nt = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, b, gn, l)
	a = m.M
	gq = nt
dC:
	if 0 <= gq {
		goto dD
	}
	g = 319
	goto a
dB:
	nu = m.Env.PyObject_SetAttr(m, b, gn, l)
	a = m.M
	gq = nu
	goto dC
dD:
	nv = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[257])))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if gs == 0 {
		goto dE
	}
	nx = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, b, gr, o)
	a = m.M
	gt = nx
dF:
	if 0 <= gt {
		goto dG
	}
	g = 320
	goto a
dE:
	ny = m.Env.PyObject_SetAttr(m, b, gr, o)
	a = m.M
	gt = ny
	goto dF
dG:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[228])))
	F = Fn11362(m, nA)
	a = m.M
	if F == 0 {
		goto aJ
	}
	nB = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[258])))
	nC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gv == 0 {
		goto dH
	}
	nD = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, F, gu)
	a = m.M
	B = nD
dI:
	if B != 0 {
		goto dJ
	}
	aM = F
	aN = 322
j:
	ar = aM
	as = o
	at = l
	au = p
	av = aN
	goto n
aJ:
	g = 322
	goto a
dH:
	nE = m.Env.PyObject_GetAttr(m, F, gu)
	a = m.M
	B = nE
	goto dI
dJ:
	gw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gw {
		goto aK
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gx
	if gx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	nF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nG = m.G43
	if nF == nG {
		goto dK
	}
	cD = 0
	gC = c + 68
	aK = B
	gD = -2147483648
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cD
	Y = Fn11369(m, aK, gC, gD)
	a = m.M
	Fn11346(m, cD)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gE {
		goto aL
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gF
	if gF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	if Y == 0 {
		goto aJ
	}
	nH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[259])))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gH == 0 {
		goto dM
	}
	nJ = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, b, gG, Y)
	a = m.M
	gI = nJ
dN:
	gJ = 0
	if gJ <= gI {
		goto dO
	}
	an = gJ
	ao = 322
	ap = Y
	goto d
dK:
	cB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gy {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gy + 1
dP:
	gz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gz + 1
dQ:
	gA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gA {
		goto aM
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	cD = cC
	gC = c + 64
	aK = cB
	gD = 1
	goto dL
dM:
	nK = m.Env.PyObject_SetAttr(m, b, gG, Y)
	a = m.M
	gI = nK
	goto dN
dO:
	gK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gK {
		goto aN
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gL
	if gL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aN:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[228])))
	G = Fn11362(m, nM)
	a = m.M
	if G == 0 {
		goto aO
	}
	nN = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[258])))
	nO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gN == 0 {
		goto dR
	}
	nP = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, G, gM)
	a = m.M
	C = nP
dS:
	if C != 0 {
		goto dT
	}
	bp = G
	bq = o
	br = l
	bs = p
	bt = 323
	bu = 0
	goto p
aO:
	g = 323
	goto a
dR:
	nQ = m.Env.PyObject_GetAttr(m, G, gM)
	a = m.M
	C = nQ
	goto dS
dT:
	gO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gO {
		goto aP
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gP
	if gP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	nR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nS = m.G43
	if nR == nS {
		goto dU
	}
	aL = C
	gU = c + 68
	cG = 0
	gV = -2147483648
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cG
	Z = Fn11369(m, aL, gU, gV)
	a = m.M
	Fn11346(m, cG)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	if Z == 0 {
		goto aO
	}
	nT = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[260])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(nU)+76))
	if gZ == 0 {
		goto dW
	}
	nV = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, b, gY, Z)
	a = m.M
	g0 = nV
dX:
	cH = 0
	if cH <= g0 {
		goto dY
	}
	an = cH
	ao = 323
	ap = Z
	goto d
dU:
	cE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gQ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gQ + 1
dZ:
	gR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gR {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gR + 1
d0:
	gS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gS {
		goto aR
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gT
	if gT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	aL = cE
	gU = c + 64
	cG = cF
	gV = 1
	goto dV
dW:
	nW = m.Env.PyObject_SetAttr(m, b, gY, Z)
	a = m.M
	g0 = nW
	goto dX
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto aS
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g2
	if g2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aS:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[261])))
	H = Fn11362(m, nY)
	a = m.M
	if H == 0 {
		g = 324
		goto a
	}
	nZ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[262])))
	n0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if g4 == 0 {
		goto d1
	}
	n1 = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, H, g3)
	a = m.M
	I = n1
d2:
	if I != 0 {
		goto d3
	}
	an = cH
	ao = 324
	ap = H
	goto d
d1:
	n2 = m.Env.PyObject_GetAttr(m, H, g3)
	a = m.M
	I = n2
	goto d2
d3:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto aT
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aT:
	n3 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[263])))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(n4)+76))
	if g8 == 0 {
		goto d4
	}
	n5 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, b, g7, I)
	a = m.M
	g9 = n5
d5:
	if 0 <= g9 {
		goto d6
	}
	aM = I
	aN = 324
	goto j
d4:
	n6 = m.Env.PyObject_SetAttr(m, b, g7, I)
	a = m.M
	g9 = n6
	goto d5
d6:
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto aU
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[236])))
	he = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[264])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if hf == 0 {
		goto d7
	}
	n8 = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, b, he, hd)
	a = m.M
	hg = n8
d8:
	if 0 <= hg {
		goto d9
	}
	g = 325
	goto a
d7:
	n9 = m.Env.PyObject_SetAttr(m, b, he, hd)
	a = m.M
	hg = n9
	goto d8
d9:
	oa = m.G31
	if u == oa {
		goto aV
	}
	ob = m.G30
	if u == ob {
		goto aV
	}
	oc = m.G5
	if u != oc {
		goto ea
	}
aV:
	od = m.G31
	hi = base.B2i32(u == od)
eb:
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[265])))
	q = Fn11362(m, of)
	a = m.M
	if hi == 0 {
		goto ec
	}
	if q != 0 {
		goto ed
	}
	g = 327
	goto a
ea:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= hh {
		hi = hh
		goto eb
	}
	g = 326
	goto a
f:
	ow = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[243])))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if hE == 0 {
		goto ee
	}
	oy = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, b, hD)
	a = m.M
	n = oy
ef:
	if n == 0 {
		goto aW
	}
	hF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hF {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hF + 1
eg:
	oA = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[259])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hH == 0 {
		goto eh
	}
	oC = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, b, hG)
	a = m.M
	v = oC
ei:
	cJ = 0
	if v != 0 {
		goto ej
	}
	hK = 0
ek:
	jd = cJ
	je = hK
	jf = o
	jg = l
	jh = p
	ji = 331
	jj = n
	jk = n
	goto aa
aX:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	goto f
ec:
	if q != 0 {
		goto el
	}
	g = 329
	goto a
ed:
	og = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[266])))
	oh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hk == 0 {
		goto em
	}
	oi = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, q, hj)
	a = m.M
	J = oi
en:
	if J != 0 {
		goto eo
	}
	aM = q
	aN = 327
	goto j
em:
	oj = m.Env.PyObject_GetAttr(m, q, hj)
	a = m.M
	J = oj
	goto en
eo:
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	ok = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[267])))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if ho == 0 {
		goto ep
	}
	om = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, b, hn, J)
	a = m.M
	hp = om
eq:
	hq = 0
	if hq <= hp {
		goto er
	}
	an = hq
	ao = 327
	ap = J
	goto d
ep:
	on = m.Env.PyObject_SetAttr(m, b, hn, J)
	a = m.M
	hp = on
	goto eq
er:
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto f
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs == 0 {
		hC = J
		goto aX
	}
	goto f
el:
	oo = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[268])))
	op = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hu == 0 {
		goto es
	}
	oq = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, q, ht)
	a = m.M
	K = oq
et:
	if K != 0 {
		goto eu
	}
	cI = 0
	cK = cI
	cL = cI
	cM = cI
	cN = 329
	cO = q
	goto aA
es:
	or = m.Env.PyObject_GetAttr(m, q, ht)
	a = m.M
	K = or
	goto et
eu:
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hv {
		goto aZ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	if hw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aZ:
	os = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[267])))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ot)+76))
	if hy == 0 {
		goto ev
	}
	ou = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, b, hx, K)
	a = m.M
	hz = ou
ew:
	if 0 <= hz {
		goto ex
	}
	aM = K
	aN = 329
	goto j
ev:
	ov = m.Env.PyObject_SetAttr(m, b, hx, K)
	a = m.M
	hz = ov
	goto ew
ex:
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hA {
		goto f
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hB
	if hB != 0 {
		goto f
	}
	hC = K
	goto aX
ee:
	oz = m.Env.PyObject_GetAttr(m, b, hD)
	a = m.M
	n = oz
	goto ef
aW:
	h = o
	i = l
	j = p
	k = 330
	goto b
eh:
	oD = m.Env.PyObject_GetAttr(m, b, hG)
	a = m.M
	v = oD
	goto ei
ey:
	oI = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[239])))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if hM == 0 {
		goto ez
	}
	oK = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, b, hL)
	a = m.M
	L = oK
eA:
	if L != 0 {
		goto eB
	}
	aO = cJ
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = 0
	aV = 332
	aW = n
	aq = n
	goto h
ej:
	oE = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[260])))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if hJ == 0 {
		goto eC
	}
	oG = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, b, hI)
	a = m.M
	D = oG
eD:
	if D != 0 {
		goto ey
	}
	hK = v
	goto ek
eC:
	oH = m.Env.PyObject_GetAttr(m, b, hI)
	a = m.M
	D = oH
	goto eD
ez:
	oL = m.Env.PyObject_GetAttr(m, b, hL)
	a = m.M
	L = oL
	goto eA
eB:
	oM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[242])))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hO == 0 {
		goto eE
	}
	oO = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, b, hN)
	a = m.M
	aa = oO
eF:
	if aa != 0 {
		goto eG
	}
	aO = cJ
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = L
	aV = 333
	aW = n
	aq = n
	goto h
eE:
	oP = m.Env.PyObject_GetAttr(m, b, hN)
	a = m.M
	aa = oP
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	oQ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[269])))
	if ab == 0 {
		goto eH
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hP + 1
eI:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[270])))
	ac = m.Env.PyObject_VectorcallMethod(m, oS, c+64, int32(-2147483645), ab)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hQ {
		goto a0
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hR
	if hR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto a1
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a1:
	hU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	hW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hW {
		goto a3
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hX
	if hX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	hY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a4:
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h0 {
		goto a5
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h1
	if h1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	h2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h2 {
		goto a6
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h3
	if h3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a6:
	if ac == 0 {
		goto aW
	}
	oT = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[271])))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(oU)+76))
	if h5 == 0 {
		goto eJ
	}
	oV = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, b, h4, ac)
	a = m.M
	h6 = oV
eK:
	if 0 <= h6 {
		goto eL
	}
	aM = ac
	aN = 330
	goto j
a7:
	jB = i4
	bM = o
	bN = l
	bO = p
	goto bx
eH:
	aO = aa
	aP = v
	aQ = o
	aR = l
	aS = p
	aT = D
	aU = L
	aV = 330
	aW = n
	aq = n
	goto h
eJ:
	oW = m.Env.PyObject_SetAttr(m, b, h4, ac)
	a = m.M
	h6 = oW
	goto eK
eL:
	h7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	oX = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[272])))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oY)+76))
	if ia == 0 {
		goto eM
	}
	oZ = m.G30
	o0 = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, b, h9, oZ)
	a = m.M
	ib = o0
eN:
	if 0 <= ib {
		goto eO
	}
	g = 337
	goto a
eM:
	o1 = m.G30
	o2 = m.Env.PyObject_SetAttr(m, b, h9, o1)
	a = m.M
	ib = o2
	goto eN
eO:
	o3 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[273])))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	id = *(*int32)(unsafe.Add(a, uint32(o4)+76))
	if id == 0 {
		goto eP
	}
	o5 = m.G30
	o6 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, b, ic, o5)
	a = m.M
	ie = o6
eQ:
	if 0 <= ie {
		goto eR
	}
	g = 339
	goto a
eP:
	o7 = m.G30
	o8 = m.Env.PyObject_SetAttr(m, b, ic, o7)
	a = m.M
	ie = o8
	goto eQ
eR:
	o9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[274])))
	pa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pa)+76))
	if ih == 0 {
		goto eS
	}
	pb = m.G30
	pc = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, b, ig, pb)
	a = m.M
	ii = pc
eT:
	if 0 <= ii {
		goto eU
	}
	g = 341
	goto a
eS:
	pd = m.G30
	pe = m.Env.PyObject_SetAttr(m, b, ig, pd)
	a = m.M
	ii = pe
	goto eT
eU:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[236])))
	il = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[275])))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if im == 0 {
		goto eV
	}
	pg = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, b, il, ik)
	a = m.M
	in = pg
eW:
	if 0 <= in {
		goto eX
	}
	g = 342
	goto a
eV:
	ph = m.Env.PyObject_SetAttr(m, b, il, ik)
	a = m.M
	in = ph
	goto eW
eX:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[236])))
	iq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[276])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(pi)+76))
	if ir == 0 {
		goto eY
	}
	pj = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, b, iq, ip)
	a = m.M
	is = pj
eZ:
	if 0 <= is {
		goto e0
	}
	g = 343
	goto a
eY:
	pk = m.Env.PyObject_SetAttr(m, b, iq, ip)
	a = m.M
	is = pk
	goto eZ
e0:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < it {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = it + 1
e1:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iu
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bm = m.Env.PyObject_VectorcallMethod(m, pm, c+64, int32(-2147483647), iu)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a9:
	if bm == 0 {
		g = 344
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ix {
		goto ba
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iy
	if iy != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ba:
	pn = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[278])))
	po = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(po)+76))
	if iA == 0 {
		goto e2
	}
	pp = m.G30
	pq = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, b, iz, pp)
	a = m.M
	iB = pq
e3:
	if 0 <= iB {
		goto e4
	}
	g = 345
	goto a
e2:
	pr = m.G30
	ps = m.Env.PyObject_SetAttr(m, b, iz, pr)
	a = m.M
	iB = ps
	goto e3
e4:
	pt = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[279])))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(pu)+76))
	if iD == 0 {
		goto e5
	}
	pv = m.G30
	pw = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, b, iC, pv)
	a = m.M
	iE = pw
e6:
	if 0 <= iE {
		goto e7
	}
	g = 347
	goto a
e5:
	px = m.G30
	py = m.Env.PyObject_SetAttr(m, b, iC, px)
	a = m.M
	iE = py
	goto e6
e7:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[236])))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[280])))
	pz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pz)+76))
	if iI == 0 {
		goto e8
	}
	pA = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, b, iH, iG)
	a = m.M
	iJ = pA
e9:
	if 0 <= iJ {
		goto fa
	}
	g = 348
	goto a
e8:
	pB = m.Env.PyObject_SetAttr(m, b, iH, iG)
	a = m.M
	iJ = pB
	goto e9
fa:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[236])))
	iM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[281])))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(pC)+76))
	if iN == 0 {
		goto fb
	}
	pD = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, b, iM, iL)
	a = m.M
	iO = pD
fc:
	if 0 <= iO {
		goto fd
	}
	g = 349
	goto a
fb:
	pE = m.Env.PyObject_SetAttr(m, b, iM, iL)
	a = m.M
	iO = pE
	goto fc
fd:
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iP {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iP + 1
fe:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iQ
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bn = m.Env.PyObject_VectorcallMethod(m, pG, c+64, int32(-2147483647), iQ)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iR {
		goto bb
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iS
	if iS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bb:
	if bn == 0 {
		g = 350
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iV {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iV + 1
ff:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iW
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bo = m.Env.PyObject_VectorcallMethod(m, pI, c+64, int32(-2147483647), iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iX {
		goto bd
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iY
	if iY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bd:
	if bo == 0 {
		g = 351
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iZ {
		goto be
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i0
	if i0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	i1 = m.G5
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < i2 {
		i4 = i1
		goto a7
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = i2 + 1
	i4 = i3
	goto a7
}
func Fn12883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var I, ka, b, dT, dU, dV, dW, cj, kb, kc, q, dX, dY, kd, dZ, ke int32
	var kf, d0, bf, d1, d2, d3, d4, d5, u, kg, kh, y, d6, d7, ki, kj int32
	var kk, kl, d8, d9, ea, eb, ec, km, kn, ed, bg, ee, ef, eg, eh, ei int32
	var ej, ko, kp, kq, kr, ek, el, em, en, ks, bh, kt, ku, kv, eo, kw int32
	var ep, eq, kx, ky, kz, kA, er, es, kB, et, eu, kC, ev, kD, ew, kE int32
	var ex, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ck, kP, ey, ez, kQ int32
	var eA, eB, kR, kS, kT, eC, kU, eD, eE, kV, kW, eF, kX, kY, kZ, eG int32
	var eH, k0, eI, k1, eJ, k2, eK, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, z, cl, e, eL, eM, ld, J, le, eN, lf, cm, lg, eO, K, lh int32
	var li, lj, lk, ll, bi, eP, eQ, lm, aF, cn, eR, co, eS, eT, eU, eV int32
	var aG, eW, cp, cq, cr, ln, lo, cs, eX, lp, lq, aH, eY, lr, ls, aI int32
	var eZ, bj, e0, e1, lt, lu, e2, bk, e3, e4, e5, e6, e7, lv, lw, e8 int32
	var bl, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var c, fo, lx, ct, ly, aJ, fp, fq, lz, lA, lB, fr, L, lC, fs, lD int32
	var ft, lE, lF, f, X, fu, fv, lG, lH, lI, fw, cu, fx, fy, fz, fA int32
	var lJ, lK, lL, lM, lN, lO, fB, cv, fC, lP, aK, lQ, bm, cw, fD, j int32
	var fE, lR, lS, aL, cx, fF, fG, fH, lT, lU, lV, lW, lX, lY, lZ, l9 int32
	var fI, fJ, ma, ao, fK, fL, cy, fM, h, d, aM, mb, fN, mc, md, cz int32
	var me, fO, N, mf, mg, mh, mi, mj, bn, fP, fQ, mk, fR, ml, aN, cA int32
	var fS, cB, fT, fU, fV, fW, aO, fX, cC, cD, cE, mm, mn, cF, fY, mo int32
	var cG, mp, fZ, O, mq, mr, ms, mt, mu, bo, f0, f1, mv, mw, mx, f2 int32
	var my, mz, f3, mA, mB, mC, mD, mE, f4, mF, mG, mH, mI, P, mJ, mK int32
	var mL, mM, mN, bp, f5, f6, cH, cI, S, mO, mP, aP, f7, bq, Y, mQ int32
	var r, f8, mR, g, cJ, f9, cK, ga, gb, cL, gc, gd, A, aQ, ge, gf int32
	var v, mS, cM, Z, mT, gg, cN, gh, cO, gi, mU, br, aa, ab, gj, gk int32
	var mV, cP, mW, aR, gl, gm, mX, mY, mZ, gn, B, m0, gp, m1, gq, m2 int32
	var m3, C, bs, gr, m4, m5, ap, aq, gs, gt, cQ, cR, gu, gv, T, ac int32
	var bt, bu, gw, s, gx, gy, gz, gA, gB, m6, gC, gD, m7, m8, m9, gE int32
	var na, gF, gG, bv, gH, gI, gJ, gK, bw, gL, gM, gN, bx, gO, gP, cS int32
	var gQ, nb, k, nc, ad, nd, w, ne, nf, ng, aS, cT, cU, gR, gS, cV int32
	var cW, gT, cX, nh, cY, gU, ni, gV, cZ, gW, c0, c1, gX, gY, c2, gZ int32
	var nj, t, by, nk, nl, g0, g1, nm, g2, g3, nn, no, bz, g4, g5, g6 int32
	var np, g7, nq, g8, nr, ns, ar, g9, c3, nt, nu, ha, bA, hb, hc, hd int32
	var he, nv, c4, nw, nx, ny, nz, hf, i, hg, c5, nA, nB, hh, nC, hi int32
	var nD, nE, Q, bB, c6, c7, nF, nG, U, hj, nH, hk, nI, hl, nJ, nK int32
	var ae, hm, hn, ho, hp, hq, hr, hs, ht, c8, nL, nM, nN, nO, nP, V int32
	var nQ, hu, nR, hv, nS, nT, as, hw, hx, hy, hz, aT, nU, nV, nW, nX int32
	var D, hA, hB, c9, nY, hC, hD, nZ, hE, n0, n1, n2, n3, hF, hG, x int32
	var l, n4, n5, hH, da, n6, n7, W, n8, hI, n9, hJ, oa, ob, R, hK int32
	var hL, hM, oc, od, aU, aV, hN, hO, db, dc, hP, hQ, bC, af, aW, bD int32
	var oe, of, at, hR, hS, hT, hU, og, oh, bE, hV, hW, hX, hY, oi, oj int32
	var bF, hZ, h0, h1, h2, ok, ol, bG, h3, h4, h5, h6, om, on, bH, h7 int32
	var h8, h9, ia, ib, aX, ic, id, oo, op, ie, oq, ig, or, os, ot, ou int32
	var ov, ih, ii, ij, ik, ow, ox, oy, oz, il, oA, oB, oC, im, E, in int32
	var io, oD, oE, bI, ip, iq, ir, oF, oG, bJ, is, it, iu, iv, oH, dd int32
	var iw, bK, ix, iy, iz, oI, oJ, oK, oL, oM, oN, aY, de, bL, df, dg int32
	var dh, oO, iA, iB, iC, bM, bN, bO, bP, bQ, bR, bS, bT, bU, iD, au int32
	var av, aw, ax, ay, bV, bW, bX, bY, bZ, b0, az, b1, ag, iE, iF, oP int32
	var oQ, oR, oS, oT, oU, di, dj, dk, dl, dm, dn, do, aZ, dp, dq, dr int32
	var ds, iG, oV, oW, iH, a0, iI, iJ, iK, iL, iM, dt, oX, oY, a1, iN int32
	var iO, ah, iP, iQ, iR, ai, iS, iT, iU, oZ, iV, du, o0, o1, a2, iW int32
	var iX, iY, o2, iZ, o3, i0, o4, o5, aj, i1, o6, o7, dv, a3, i2, i3 int32
	var dw, dx, i4, i5, i6, i7, i8, i9, a4, a5, dy, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, b2, b3, jo, a6, a7, a8, a9 int32
	var ba, bb, bc, jp, b4, jq, jr, js, jt, ju, jv, F, G, H, jw, jx int32
	var n, o, p, dz, dA, dB, dC, dD, dE, dF, dG, jy, jz, jA, jB, jC int32
	var bd, jD, jE, jF, jG, be, b5, jH, jI, b6, jJ, jK, b7, jL, jM, jN int32
	var jO, jP, dH, dI, dJ, dK, dL, dM, dN, dO, dP, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, jQ, jR, ch, ak, aA, al, aB, ci, am, an, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var o8, o9, j4, dQ, pa, j5, dR, pb, aC, pc, pd, pe, aD, aE, pf float64
	var pg, ph, j6, dS, j7, pi, pj, j8, j9 int64
	_, _, _ = kN, lb, n3
	I = 0
	ka = m.G0
	b = ka - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	dT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < dT {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = dT + 1
by:
	dU = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < dU {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dU + 1
bz:
	dV = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < dV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dW + 1
bB:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	q = m.Env.PyObject_VectorcallMethod(m, kc, b+48, int32(-2147483647), cj)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if q != 0 {
		goto bC
	}
	n = l7
	o = cj
	p = 380
b:
	dz = l5
	dA = n
	dB = l8
	dC = b
	dD = o
	dE = q
	dF = 0
	dG = p
am:
	jy = 0
	jz = jy
	jA = dz
	jB = dA
	jC = dB
	bd = dC
	jD = dD
	jE = dE
	jF = dF
	jG = dG
	be = jy
bD:
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)+124))
	if b5 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)+120))
	if b6 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)+116))
	if b7 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jN {
		goto G
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jO
	if jO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	jP = m.G1
	Fn12702(m, jP+53820, jG, jP+903)
	a = m.M
	dH = 0
	dI = jz
	dJ = jA
	dK = jB
	dL = jC
	dM = bd
	dN = jD
	dO = jE
	dP = jF
bE:
	if dO == 0 {
		ch = dH
		ak = dI
		aA = dJ
		al = dK
		aB = dL
		ci = dM
		am = dN
		an = dP
		goto H
	}
	b8 = dH
	b9 = dI
	ca = dJ
	cb = dK
	cc = dL
	cd = dM
	ce = dN
	cf = dO
	cg = dP
bF:
	jQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jQ {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jR
	if jR != 0 {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ch = b8
	ak = b9
	aA = ca
	al = cb
	aB = cc
	ci = cd
	am = ce
	an = cg
H:
	if am == 0 {
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jS {
		goto I
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jT
	if jT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto J
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jV
	if jV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	jY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jY {
		goto an
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jZ
	if jZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	if al == 0 {
		goto L
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j0 {
		goto L
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j1
	if j1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j2 {
		goto ao
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j3
	if j3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	m.G0 = ci + 128
	return ch
bC:
	kd = m.G5
	if l2 == kd {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	d0 = 0
	bf = m.Env.PyObject_VectorcallMethod(m, kf, b+48, int32(-2147483646), d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bf != 0 {
		goto bH
	}
	n = l7
	o = d0
	p = 386
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d5 + 1
bI:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	y = m.Env.PyObject_VectorcallMethod(m, kh, b+48, int32(-2147483647), u)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d6 {
		goto aq
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d7
	if d7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if y != 0 {
		goto bJ
	}
	n = l7
	o = u
	p = 387
	goto b
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto q
bJ:
	ki = m.G31
	if y == ki {
		goto ar
	}
	kj = m.G30
	if y == kj {
		goto ar
	}
	kk = m.G5
	if y != kk {
		goto bK
	}
ar:
	kl = m.G31
	d9 = base.B2i32(y == kl)
bL:
	ea = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if d9 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ec + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ed = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kn, b+48, int32(-2147483645), ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bg != 0 {
		goto bO
	}
	n = l7
	o = ed
	p = 388
	goto b
e:
	jw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jw {
		n = F
		o = u
		p = H
		goto b
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jx
	if jx != 0 {
		n = F
		o = u
		p = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = u
	p = H
	goto b
bK:
	d8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= d8 {
		d9 = d8
		goto bL
	}
	F = l7
	G = y
	H = 387
	goto e
M:
	n = l7
	o = u
	p = 391
	goto b
au:
	fo = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[288])))
	ct = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[289])))
	ly = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, lx, ct, ly)
	a = m.M
	if aJ == 0 {
		goto bP
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fp {
		L = aJ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fp + 1
	L = aJ
av:
	lC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[290])))
	lD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if ft == 0 {
		goto bQ
	}
	lE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, L, fs)
	a = m.M
	f = lE
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	X = 398
	if f == 0 {
		F = c
		G = L
		H = X
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fu {
		goto aw
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fv
	if fv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lH = m.G36
	lI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[291])))
	if lG != lH {
		goto bS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cu&1 == 0 {
		goto bT
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if fx <= 1073741823 {
		goto bU
	}
	j = f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lR = m.G36
	lS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[292])))
	if fE != lR {
		goto bV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx&1 == 0 {
		goto bW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
bY:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto ax
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		h = cy
		goto bZ
	}
	fM = cy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	h = fM
bZ:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mb = m.G35
	if aM != mb {
		goto b0
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mc = m.G35
	if fN != mc {
		goto b1
	}
	pd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	pe = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(pd, pe) != 0 {
		r = d
		goto d
	}
	g = h
a:
	if 1073741823 < g {
		cK = c
		goto ay
	}
	cJ = c
	f9 = g
b2:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f9 + 1
	cK = cJ
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	if aQ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(v)+92))
	cM = mS
b3:
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	if Z == 0 {
		goto b4
	}
	mT = m.G5
	if Z != mT {
		goto b5
	}
b4:
	gg = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gg != 0 {
		cM = gg
		goto b3
	}
	cN = 0
	br = cN
	aa = cN
	ab = cN
b6:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gj
	gk = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[288])))
	cP = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[293])))
	mW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cP, mW)
	a = m.M
	if aR == gj {
		goto b7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gl {
		B = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gl + 1
	B = aR
aC:
	m0 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[294])))
	m1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if gq == 0 {
		goto b8
	}
	m2 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, B, gp)
	a = m.M
	C = m2
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto ca
	}
	if 1073741823 < bs {
		goto aD
	}
	gr = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aD:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G43
	if m4 == m5 {
		goto cb
	}
	T = 0
	ac = C
	bt = -2147483644
	bu = b + 48 | 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	gw = 0
	s = Fn12691(m, ac, bu, bt, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if T == gw {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto aE
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gB
	if s == gB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	m6 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[295])))
	if s == gC {
		goto cd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m7 = m.G36
	if gD != m7 {
		goto ce
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = m8 & 1
aF:
	if ds == 0 {
		goto cf
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iG {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iG + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	iH = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, oW, b+48, int32(-2147483645), iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto ch
	}
	b2 = 440
	b3 = iH
R:
	jo = 0
	a6 = jo
	a7 = l5
	a8 = l8
	a9 = s
	ba = jo
	bb = b2
	bc = b3
r:
	jp = *(*int32)(unsafe.Add(a, uint32(v)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = br
	if b4 == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jq {
		goto S
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jr
	if jr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
S:
	if aa == 0 {
		goto T
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < js {
		goto T
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jt
	if jt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if ab == 0 {
		goto U
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ju {
		goto U
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jv
	if jv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	jz = a6
	jA = a7
	jB = A
	jC = a8
	bd = b
	jD = a9
	jE = q
	jF = ba
	jG = bb
	be = bc
	goto bD
m:
	c = e
	goto au
aH:
	fn = 0
	b8 = fk
	b9 = fn
	ca = l5
	cb = fl
	cc = l8
	cd = b
	ce = fm
	cf = q
	cg = fn
	goto bF
ci:
	fk = fd
	fl = e
	fm = 0
	goto aH
aI:
	fk = fi
	fl = fj
	fm = 0
	goto aH
aJ:
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = ff + 1
	fi = fh
	fj = fg
	goto aI
bM:
	ko = m.G31
	if l6 == ko {
		goto aK
	}
	kp = m.G30
	if l6 == kp {
		goto aK
	}
	kq = m.G5
	if l6 != kq {
		goto cj
	}
aK:
	kr = m.G31
	em = base.B2i32(l6 == kr)
ck:
	if em == 0 {
		c = l7
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ks = m.G35
	if en != ks {
		goto cl
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kt = m.G35
	if bh != kt {
		goto cm
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	o9 = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	ku = m.Env.PyFloat_FromDouble(m, base.F64_sub(o8, o9))
	a = m.M
	z = ku
f:
	if z == 0 {
		goto M
	}
	e = z
s:
	eL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
aL:
	ld = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[295])))
	le = m.G5
	if J == le {
		goto aM
	}
	if e == J {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lf = m.G35
	if eN != lf {
		goto cn
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 15 < uint32(cm) {
		goto co
	}
	lg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if base.F64_le(aC, base.F64_convert_i32_s(lg*(1-cm&3))) != 0 {
		goto g
	}
	goto m
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eg {
		goto aN
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eh
	if eh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aN:
	ei = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej < 1073741824 {
		ff = ej
		fg = l7
		goto aJ
	}
	fi = ei
	fj = l7
	goto aI
cj:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if ek <= el {
		em = el
		goto ck
	}
	dz = l5
	dA = l7
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = ek
	dG = 390
	goto am
V:
	*(*int32)(unsafe.Add(a, uint32(l6))) = cl + 1
	e = l6
	goto s
cl:
	kO = m.G36
	if en != kO {
		goto cp
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kP = m.G36
	if ck != kP {
		goto cq
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(ey) {
		goto cr
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(ez) {
		goto aO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	eA = kQ * (1 - ez&3)
	if eA != 0 {
		goto cs
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741824 <= eB {
		e = l6
		goto s
	}
	cl = eB
	goto V
cm:
	kv = m.G36
	if bh != kv {
		goto ct
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(eo) {
		goto cu
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	ep = kw * (1 - eo&3)
	if ep != 0 {
		goto cv
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eq < 1073741824 {
		cl = eq
		goto V
	}
	e = l6
	goto s
ct:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if kz&1 == 0 {
		goto W
	}
	kA = m.G35
	er = *(*int32)(unsafe.Add(a, uint32(kA)+48))
	if er == 0 {
		goto W
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto W
	}
	kB = m.T0[es].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kB
	goto f
X:
	pa = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	ky = m.Env.PyFloat_FromDouble(m, base.F64_sub(pa, dQ))
	a = m.M
	z = ky
	goto f
cv:
	dQ = base.F64_convert_i32_s(ep)
	goto X
cu:
	j4 = m.Env.PyLong_AsDouble(m, l8)
	a = m.M
	if base.F64_ne(j4, float64(-1)) != 0 {
		dQ = j4
		goto X
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		dQ = float64(-1)
		goto X
	}
	goto M
W:
	et = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if et == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto t
	}
	kC = m.G41
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if kC != ev {
		z = ev
		goto f
	}
	kD = m.G41
	ew = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ew {
		goto t
	}
	kE = m.G41
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ex
	if ex != 0 {
		goto t
	}
	kF = m.G41
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	kG = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kH
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	kL = m.G10
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+125184, b+16)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cp:
	lc = m.Env.PyNumber_Subtract(m, l6, l8)
	a = m.M
	z = lc
	goto f
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if eG == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto u
	}
	k0 = m.G41
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if k0 != eI {
		z = eI
		goto f
	}
	k1 = m.G41
	eJ = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < eJ {
		goto u
	}
	k2 = m.G41
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = eK
	if eK != 0 {
		goto u
	}
	k3 = m.G41
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	k4 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	k9 = m.G10
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+125184, b+32)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cq:
	kW = m.G35
	if ck != kW {
		goto Y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(eF) {
		goto cw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	dR = base.F64_convert_i32_s(kX * (1 - eF&3))
aP:
	pb = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_sub(dR, pb))
	a = m.M
	z = kZ
	goto f
aO:
	kU = m.G36
	eD = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if eD == 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto Y
	}
	kV = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kV
	goto f
cr:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if kT&1 == 0 {
		goto aO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eC < 1073741824 {
		cl = eC
		goto V
	}
	e = l6
	goto s
cs:
	kR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	kS = m.Env.PyLong_FromSsize_t(m, kR*(1-ey&3)-eA)
	a = m.M
	z = kS
	goto f
cw:
	j5 = m.Env.PyLong_AsDouble(m, l6)
	a = m.M
	if base.F64_ne(j5, float64(-1)) != 0 {
		dR = j5
		goto aP
	}
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY != 0 {
		goto M
	}
	dR = float64(-1)
	goto aP
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e1 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	e2 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, lu, b+48, int32(-2147483645), e2)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto aQ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4
	if e4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bk != 0 {
		goto cy
	}
	n = e
	o = e2
	p = 393
	goto b
aR:
	if e0 == 0 {
		goto m
	}
	goto g
v:
	e0 = base.B2i32(bj < 1)
	goto aR
Z:
	if aI == 0 {
		goto g
	}
	if aF&2 != 0 {
		goto cz
	}
	eZ = aI
cA:
	bj = eZ
	goto v
cB:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aI = lr - ls
	goto Z
w:
	eY = 0
	if eY <= aH {
		e0 = aH
		goto aR
	}
	dz = l5
	dA = e
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = eY
	dG = 392
	goto am
aM:
	lp = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	lq = Fn12820(m, lp)
	a = m.M
	aH = lq
	goto w
cn:
	lm = m.G36
	if eN != lm {
		goto aM
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aF != cn {
		goto cC
	}
	aG = int32(uint32(aF) >> 3)
cD:
	if aG == 0 {
		goto g
	}
	if aG == 1 {
		goto cB
	}
	eW = aG<<2 + 8
	cp = aG
	cq = e + eW
	cr = J + eW
cE:
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	lo = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = ln - lo
	if uint32(cp) < 2 {
		aI = cs
		goto Z
	}
	eX = -4
	if cs == 0 {
		cp = cp + -1
		cq = cq + eX
		cr = cr + eX
		goto cE
	}
	aI = cs
	goto Z
co:
	if uint64(base.I64_reinterpret_f64(aC)<<1) < 18437736874454810624 {
		goto cF
	}
	if base.F64_le(aC, float64(0)) == 0 {
		goto m
	}
	goto g
cF:
	eO = cm & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto cG
	}
	if 1 < uint32(eO) {
		goto m
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto g
	}
cH:
	K = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	if K != 0 {
		goto cI
	}
	n = e
	o = u
	p = 392
	goto b
cG:
	if eO == 0 {
		goto g
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto m
	}
	goto cH
cI:
	lh = m.G31
	if K == lh {
		goto aS
	}
	li = m.G30
	if K == li {
		goto aS
	}
	lj = m.G5
	if K != lj {
		goto cJ
	}
aS:
	lk = m.G31
	bi = base.B2i32(K == lk)
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		aH = bi
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		aH = bi
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aH = bi
	goto w
cJ:
	ll = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bi = ll
	goto cK
cC:
	eR = 3
	co = aF & eR
	eS = cn & eR
	if !(uint32(co) <= uint32(eS)) {
		bj = -1
		goto v
	}
	if !(uint32(eS) <= uint32(co)) {
		bj = 1
		goto v
	}
	eT = 3
	eU = int32(uint32(aF) >> (uint(eT) % 32))
	eV = (eU - int32(uint32(cn)>>(uint(eT)%32))) * (1 - co)
	if eV != 0 {
		bj = eV
		goto v
	}
	aG = eU
	goto cD
cz:
	eZ = 0 - aI
	goto cA
cy:
	e5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e5 {
		goto aT
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6
	if e6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	e8 = 0
	bl = m.Env.PyObject_VectorcallMethod(m, lw, b+48, int32(-2147483646), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e9 {
		goto aU
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fa
	if fa != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bl == 0 {
		n = e
		o = e8
		p = 394
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aV:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741824 <= fe {
		goto ci
	}
	ff = fe
	fg = e
	goto aJ
aa:
	n = c
	o = u
	p = 398
	goto b
bP:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cM
	}
	lz = m.G11
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, fq, lA)
	a = m.M
	if lB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fr = Fn12705(m, ct)
	a = m.M
	if fr == 0 {
		goto aa
	}
	L = fr
	goto av
bQ:
	lF = m.Env.PyObject_GetAttr(m, L, fs)
	a = m.M
	f = lF
	goto bR
aW:
	if 1073741823 < cw {
		j = bm
		goto N
	}
	fD = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		j = bm
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = bm
	goto N
x:
	if aK == 0 {
		goto aa
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = aK
	cw = lQ
	goto aW
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fz != 0 {
		goto cO
	}
	cv = fB
cP:
	fC = base.I32_div_s(cv, int32(2))
	lP = m.Env.PyLong_FromLong(m, fC-base.B2i32(cv < fC<<1))
	a = m.M
	aK = lP
	goto x
bS:
	lO = m.Env.PyNumber_FloorDivide(m, f, fw)
	a = m.M
	aK = lO
	goto x
bT:
	fz = cu & 2
	fA = int32(uint32(cu) >> 3)
	if fA == 1 {
		goto cN
	}
	if fA != 2 {
		goto cQ
	}
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	j6 = pg<<30 | ph
	if fz != 0 {
		goto cR
	}
	dS = j6
cS:
	j7 = base.I64_div_s(dS, int64(2))
	lJ = m.Env.PyLong_FromLongLong(m, j7-base.I64_extend_i32_u(base.B2i32(dS < j7<<1)))
	a = m.M
	aK = lJ
	goto x
bU:
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	bm = f
	cw = fy
	goto aW
cQ:
	lK = m.G36
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+48))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+116))
	lN = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, f, fw)
	a = m.M
	aK = lN
	goto x
cR:
	dS = 0 - j6
	goto cS
cO:
	cv = 0 - fB
	goto cP
n:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if ao == 0 {
		F = c
		G = j
		H = X
		goto e
	}
	goto bY
cT:
	fI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fG != 0 {
		goto cU
	}
	fJ = fI
cV:
	ma = m.Env.PyLong_FromLong(m, fJ+1)
	a = m.M
	ao = ma
	goto n
bV:
	lY = m.G35
	if fE != lY {
		goto cW
	}
	pc = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lZ = m.Env.PyFloat_FromDouble(m, base.F64_add(pc, float64(1)))
	a = m.M
	ao = lZ
	goto n
bW:
	fG = cx & 2
	fH = int32(uint32(cx) >> 3)
	if fH == 1 {
		goto cT
	}
	if fH != 2 {
		goto cX
	}
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	j8 = pi<<30 | pj
	if fG != 0 {
		goto cY
	}
	j9 = j8
cZ:
	lT = m.Env.PyLong_FromLongLong(m, j9+1)
	a = m.M
	ao = lT
	goto n
cX:
	lU = m.G36
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+48))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, j, aL)
	a = m.M
	ao = lX
	goto n
cY:
	j9 = 0 - j8
	goto cZ
cW:
	l9 = m.Env.PyNumber_Add(m, j, aL)
	a = m.M
	ao = l9
	goto n
cU:
	fJ = 0 - fI
	goto cV
c0:
	mR = *(*int32)(unsafe.Add(a, uint32(c)))
	g = mR
	goto a
d:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f8 < 1073741824 {
		cJ = r
		f9 = f8
		goto b2
	}
	cK = r
	goto ay
i:
	if Y == 0 {
		goto c0
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = mQ
	goto d
y:
	Y = int32(uint32(bq) >> 31)
	goto i
ab:
	if aP == 0 {
		g = h
		goto a
	}
	if aN&2 != 0 {
		goto c1
	}
	f7 = aP
c2:
	bq = f7
	goto y
c3:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = mO - mP
	goto ab
aX:
	Y = int32(uint32(f2) >> 31)
	goto i
j:
	if 0 <= S {
		Y = S
		goto i
	}
	F = c
	G = c
	H = X
	goto e
ac:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	S = cI
	goto j
k:
	P = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if P != 0 {
		goto c4
	}
	F = c
	G = c
	H = X
	goto e
b0:
	mk = m.G36
	if aM != mk {
		goto c5
	}
	if d == c {
		g = h
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ml = m.G36
	if fR != ml {
		goto c6
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != cA {
		goto c7
	}
	aO = int32(uint32(aN) >> 3)
c8:
	if aO == 0 {
		g = h
		goto a
	}
	if aO == 1 {
		goto c3
	}
	fX = aO<<2 + 8
	cC = aO
	cD = d + fX
	cE = c + fX
c9:
	mm = *(*int32)(unsafe.Add(a, uint32(cD)))
	mn = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = mm - mn
	if uint32(cC) < 2 {
		aP = cF
		goto ab
	}
	fY = -4
	if cF == 0 {
		cC = cC + -1
		cD = cD + fY
		cE = cE + fY
		goto c9
	}
	aP = cF
	goto ab
b1:
	md = m.G36
	if fN != md {
		goto k
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cz) {
		goto da
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(aD, base.F64_convert_i32_s(me*(1-cz&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
da:
	if uint64(base.I64_reinterpret_f64(aD)<<1) < 18437736874454810624 {
		goto db
	}
	if base.F64_lt(aD, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
db:
	fO = cz & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(fO) {
		g = h
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		r = d
		goto d
	}
dd:
	N = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if N != 0 {
		goto de
	}
	F = c
	G = c
	H = X
	goto e
dc:
	if fO == 0 {
		r = d
		goto d
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		g = h
		goto a
	}
	goto dd
de:
	mf = m.G31
	if N == mf {
		goto aY
	}
	mg = m.G30
	if N == mg {
		goto aY
	}
	mh = m.G5
	if N != mh {
		goto df
	}
aY:
	mi = m.G31
	bn = base.B2i32(N == mi)
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		S = bn
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ == 0 {
		cH = N
		cI = bn
		goto ac
	}
	S = bn
	goto j
df:
	mj = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bn = mj
	goto dg
c5:
	mv = m.G17
	if aM != mv {
		goto dh
	}
	if d == c {
		g = h
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mx = m.G17
	if mw != mx {
		goto k
	}
	f2 = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if f2 != -1 {
		goto aX
	}
	my = m.Env.PyErr_Occurred(m)
	a = m.M
	if my == 0 {
		goto aX
	}
	F = c
	G = c
	H = X
	goto e
c6:
	mo = m.G35
	if fR != mo {
		goto k
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto di
	}
	mp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(aE, base.F64_convert_i32_s(mp*(1-cG&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
c7:
	fS = 3
	cB = aN & fS
	fT = cA & fS
	if !(uint32(cB) <= uint32(fT)) {
		bq = -1
		goto y
	}
	if !(uint32(fT) <= uint32(cB)) {
		bq = 1
		goto y
	}
	fU = 3
	fV = int32(uint32(aN) >> (uint(fU) % 32))
	fW = (fV - int32(uint32(cA)>>(uint(fU)%32))) * (1 - cB)
	if fW != 0 {
		bq = fW
		goto y
	}
	aO = fV
	goto c8
di:
	if uint64(base.I64_reinterpret_f64(aE)<<1) < 18437736874454810624 {
		goto dj
	}
	if base.F64_gt(aE, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
dj:
	fZ = cG & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto dk
	}
	if 1 < uint32(fZ) {
		r = d
		goto d
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		g = h
		goto a
	}
dl:
	O = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if O != 0 {
		goto dm
	}
	F = c
	G = c
	H = X
	goto e
dk:
	if fZ == 0 {
		g = h
		goto a
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) != 0 {
		r = d
		goto d
	}
	goto dl
dm:
	mq = m.G31
	if O == mq {
		goto aZ
	}
	mr = m.G30
	if O == mr {
		goto aZ
	}
	ms = m.G5
	if O != ms {
		goto dn
	}
aZ:
	mt = m.G31
	bo = base.B2i32(O == mt)
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		S = bo
		goto j
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 == 0 {
		cH = O
		cI = bo
		goto ac
	}
	S = bo
	goto j
dn:
	mu = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	bo = mu
	goto do
dh:
	mz = m.G37
	if aM != mz {
		goto dp
	}
	if d == c {
		g = h
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G37
	if f3 != mA {
		goto dq
	}
	mB = Fn12884(m, d, c)
	a = m.M
	Y = mB
	goto i
dp:
	mE = m.G38
	if aM != mE {
		goto k
	}
	if d == c {
		g = h
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G38
	if f4 != mF {
		goto dr
	}
	mG = Fn12886(m, d, c)
	a = m.M
	Y = mG
	goto i
dq:
	mC = m.G38
	if f3 != mC {
		goto k
	}
	mD = Fn12885(m, d, c)
	a = m.M
	Y = mD
	goto i
dr:
	mH = m.G37
	if f4 != mH {
		goto k
	}
	mI = Fn12887(m, d, c)
	a = m.M
	Y = mI
	goto i
c4:
	mJ = m.G31
	if P == mJ {
		goto a0
	}
	mK = m.G30
	if P == mK {
		goto a0
	}
	mL = m.G5
	if P != mL {
		goto ds
	}
a0:
	mM = m.G31
	bp = base.B2i32(P == mM)
dt:
	f5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f5 {
		S = bp
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f6
	if f6 != 0 {
		S = bp
		goto j
	}
	cH = P
	cI = bp
	goto ac
ds:
	mN = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	bp = mN
	goto dt
c1:
	f7 = 0 - aP
	goto c2
b5:
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh + 1
du:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gi + 1
dv:
	mU = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	br = Z
	aa = cO
	ab = mU
	goto b6
a1:
	a6 = jj
	a7 = ah
	a8 = jk
	a9 = s
	ba = jl
	bb = jm
	bc = jn
	goto r
a2:
	jf = m.G5
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < jg {
		ji = jf
		goto dw
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = jg + 1
	ji = jh
dw:
	dH = ji
	dI = ja
	dJ = jb
	dK = A
	dL = jc
	dM = b
	dN = jd
	dO = q
	dP = je
	goto bE
o:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	Fn12674(m, aa)
	a = m.M
	Fn12674(m, br)
	a = m.M
	Fn12674(m, ab)
	a = m.M
	ja = dy
	jb = a4
	jc = a5
	jd = s
	je = dy
	goto a2
a3:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	a4 = i8
	a5 = i9
	goto o
cf:
	ah = Fn12890(m, l5, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	iP = 0
	if ah != 0 {
		goto dx
	}
	b2 = 443
	b3 = iP
	goto R
h:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == gK {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gN
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if gQ == cS {
		k = cS
		goto dy
	}
	nb = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	k = nb
dy:
	nc = m.G80
	ad = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = m.G79
	if k == ad {
		goto af
	}
	w = *(*int32)(unsafe.Add(a, uint32(nd)))
	if k == w {
		goto af
	}
	ne = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+84))
	if -1 < nf {
		goto a4
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ng&64 == 0 {
		goto a4
	}
	if ad == 0 {
		goto dz
	}
	aS = 1
	if k == ad {
		t = aS
		goto c
	}
	if k == w {
		t = aS
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cT != 0 {
		goto dA
	}
	cU = k
dB:
	if cU == 0 {
		goto dC
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cU)+128))
	if gR != ad {
		cU = gR
		goto dB
	}
	t = aS
c:
	by = t
ag:
	g0 = by
dD:
	if g0 == 0 {
		goto dE
	}
af:
	g1 = m.G1
	Fn12702(m, g1+53820, 401, g1+903)
	a = m.M
	Fn12840(m, v, b+124, b+120, b+116)
	a = m.M
	nm = m.G5
	if l2 != nm {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g2 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g2 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	g3 = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[297])))
	bz = m.Env.PyObject_VectorcallMethod(m, no, b+48, int32(-2147483645), g3)
	a = m.M
	Fn12674(m, l0)
	a = m.M
	if bz != 0 {
		goto dG
	}
	dp = 404
	dq = g3
a5:
	dr = 0
	a6 = dr
	a7 = l5
	a8 = l8
	a9 = dr
	ba = dr
	bb = dp
	bc = dq
	goto r
b7:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dH
	}
	mX = m.G11
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gm, mY)
	a = m.M
	if mZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gn = Fn12705(m, cP)
	a = m.M
	if gn == 0 {
		goto h
	}
	B = gn
	goto aC
b8:
	m3 = m.Env.PyObject_GetAttr(m, B, gp)
	a = m.M
	C = m3
	goto b9
a6:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	goto h
cc:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bv == 0 {
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		goto h
	}
	gJ = bv
	goto a6
ca:
	if 1073741823 < bs {
		goto h
	}
	gG = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gG
	if gG == 0 {
		gJ = B
		goto a6
	}
	goto h
cb:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gs {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gs + 1
dI:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	cQ = 5
	cR = b + 48
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	T = ap
	ac = aq
	bt = cQ
	bu = cR
	goto P
ce:
	m9 = m.G35
	if gD == m9 {
		pf = *(*float64)(unsafe.Add(a, uint32(s)+8))
		ds = base.F64_eq(pf, float64(0))
		goto aF
	}
	gE = 0
	na = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gF = Fn12820(m, na)
	a = m.M
	if gE <= gF {
		ds = gF
		goto aF
	}
	b2 = 438
	b3 = gE
	goto R
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	a6 = dk
	a7 = l5
	a8 = l8
	a9 = aZ
	ba = dn
	bb = do
	bc = aZ
	goto r
A:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	Fn12674(m, bX)
	a = m.M
	Fn12674(m, bW)
	a = m.M
	Fn12674(m, bY)
	a = m.M
	Fn12674(m, ag)
	a = m.M
	Fn12841(m, b1, b+100, b+96, b+92)
	a = m.M
	Fn12840(m, b1, b+112, b+108, b+104)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12832(m, b1, oP, oQ, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12730(m, b1, oS, oT, oU)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	dj = b + 96
	dk = bV
	dl = b + 92
	dm = b + 100
	dn = bZ
	do = b0
	goto ah
l:
	bV = au
	bW = av
	bX = aw
	bY = ax
	bZ = 0
	b0 = ay
	az = i
	goto A
B:
	iD = 0
	bV = iD
	bW = bQ
	bX = iD
	bY = bR
	bZ = bS
	b0 = bT
	az = bU
	goto A
C:
	bQ = 0
	bR = bM
	bS = bN
	bT = bO
	bU = bP
	goto B
a8:
	iC = 0
	bV = at
	bW = iC
	bX = iC
	bY = iA
	bZ = x
	b0 = iB
	az = l
	goto A
ai:
	Fn12674(m, df)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dh
	oO = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn12674(m, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	Fn12832(m, v, aa, br, ab)
	a = m.M
	ja = de
	jb = l5
	jc = l8
	jd = dh
	je = dg
	goto a2
dE:
	nx = m.G67
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = Fn12831(m, v, ny)
	a = m.M
	if nz == 0 {
		goto dK
	}
	hf = m.G1
	Fn12702(m, hf+53820, 401, hf+903)
	a = m.M
	Fn12840(m, v, b+116, b+120, b+124)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hg + 1
dL:
	c5 = 0
	nA = m.G5
	if l2 != nA {
		goto dM
	}
	x = 0
	l = i
aj:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[295])))
	hH = Fn12889(m, l8, n5)
	a = m.M
	if 0 <= hH {
		goto dN
	}
	bQ = c5
	bR = 0
	bS = x
	bT = 420
	bU = l
	goto B
a4:
	nk = m.Env.PyErr_GivenExceptionMatches(m, k, ad)
	a = m.M
	if nk != 0 {
		goto af
	}
	nl = m.Env.PyErr_GivenExceptionMatches(m, k, w)
	a = m.M
	g0 = nl
	goto dD
dz:
	gV = 1
	if k == w {
		t = gV
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cZ == 0 {
		goto dO
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if 1 <= gW {
		goto dP
	}
	by = 0
	goto ag
dC:
	nh = m.G14
	if ad == nh {
		t = aS
		goto c
	}
	cY = k
dQ:
	if cY == 0 {
		goto dR
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if gU != w {
		cY = gU
		goto dQ
	}
	t = aS
	goto c
dA:
	gS = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if !(1 <= gS) {
		by = 0
		goto ag
	}
	cV = cT + 16
	cW = gS + -1
dS:
	gT = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = base.B2i32(gT == ad) | base.B2i32(gT == w)
	if cX != 0 {
		t = cX
		goto c
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dS
	}
	t = cX
	goto c
dR:
	ni = m.G14
	by = base.B2i32(w == ni)
	goto ag
dO:
	c2 = k
dT:
	if c2 == 0 {
		goto dU
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if gZ != w {
		c2 = gZ
		goto dT
	}
	t = gV
	goto c
dP:
	c0 = cZ + 16
	c1 = gW + -1
dV:
	gX = *(*int32)(unsafe.Add(a, uint32(c0)))
	gY = base.B2i32(gX == w)
	if gX == w {
		t = gY
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dV
	}
	t = gY
	goto c
dU:
	nj = m.G14
	t = base.B2i32(w == nj)
	goto c
z:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g6 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6 + 1
dW:
	np = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[298])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if g8 == 0 {
		goto dX
	}
	nr = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l0, g7)
	a = m.M
	ar = nr
dY:
	g9 = 405
	if ar != 0 {
		goto dZ
	}
	c3 = 0
	a6 = c3
	a7 = l5
	a8 = l8
	a9 = c3
	ba = c3
	bb = g9
	bc = l0
	goto r
dG:
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto z
dX:
	ns = m.Env.PyObject_GetAttr(m, l0, g7)
	a = m.M
	ar = ns
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	ha = 0
	bA = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), ha)
	a = m.M
	Fn12674(m, l0)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hb {
		goto a9
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hc
	if hc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	if bA == 0 {
		dp = g9
		dq = ha
		goto a5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hd {
		goto ba
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = he
	if he != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ba:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12674(m, nv)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	nw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = c4
	bL = b + 116
	df = nw
	dg = c4
	goto ai
dK:
	ie = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if ie != 0 {
		goto d0
	}
	ig = 0
d1:
	or = m.G76
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.G75
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = Fn12738(m, ig, ou, os)
	a = m.M
	if ov == 0 {
		goto d2
	}
	ih = m.G1
	Fn12702(m, ih+53820, 401, ih+903)
	a = m.M
	ii = b + 124
	ij = b + 120
	ik = b + 116
	Fn12840(m, v, ii, ij, ik)
	a = m.M
	ow = m.Env.PyThreadState_Get(m)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12730(m, ow, ox, oy, oz)
	a = m.M
	il = 0
	dj = ij
	dk = il
	dl = ik
	dm = ii
	dn = il
	do = 433
	goto ah
dM:
	nB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[300])))
	nC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hi == 0 {
		goto d3
	}
	nD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, i, hh)
	a = m.M
	Q = nD
d4:
	bB = 410
	c6 = 0
	if Q != 0 {
		goto d5
	}
	c7 = 0
	au = c6
	av = c7
	aw = c7
	ax = c7
	ay = bB
	goto l
d3:
	nE = m.Env.PyObject_GetAttr(m, i, hh)
	a = m.M
	Q = nE
	goto d4
d5:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[300])))
	U = Fn12689(m, nG)
	a = m.M
	if U == 0 {
		hj = 0
		au = c6
		av = hj
		aw = Q
		ax = hj
		ay = bB
		goto l
	}
	nH = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[301])))
	nI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hl == 0 {
		goto d6
	}
	nJ = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, U, hk)
	a = m.M
	ae = nJ
d7:
	if ae != 0 {
		goto d8
	}
	au = c6
	av = 0
	aw = Q
	ax = U
	ay = bB
	goto l
d6:
	nK = m.Env.PyObject_GetAttr(m, U, hk)
	a = m.M
	ae = nK
	goto d7
d8:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto bb
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	ho = 0
	hp = Fn12842(m, Q, ae)
	a = m.M
	if !(ho <= hp) {
		au = 0
		av = ae
		aw = Q
		ax = ho
		ay = bB
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bc:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	c8 = 0
	if hp == c8 {
		x = c8
		l = i
		goto aj
	}
	nL = m.G77
	nM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(nL)))
	if nM == nN {
		x = c8
		l = i
		goto aj
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[300])))
	V = Fn12689(m, nP)
	a = m.M
	if V != 0 {
		goto d9
	}
	hw = 0
ea:
	hx = 0
	au = hx
	av = hx
	aw = 0
	ax = hw
	ay = 417
	goto l
eb:
	hy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	nW = m.G77
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	D = Fn12691(m, nX, b+52, -2147483646, aT)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bf
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bf:
	if D != 0 {
		goto ec
	}
	c9 = 0
	au = c9
	av = c9
	aw = c9
	ax = aT
	ay = 416
	goto l
d9:
	nQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[301])))
	nR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if hv == 0 {
		goto ed
	}
	nS = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, V, hu)
	a = m.M
	as = nS
ee:
	if as != 0 {
		goto eb
	}
	hw = V
	goto ea
ed:
	nT = m.Env.PyObject_GetAttr(m, V, hu)
	a = m.M
	as = nT
	goto ee
ec:
	nY = Fn12888(m, D, i)
	a = m.M
	if nY == -1 {
		bM = aT
		bN = D
		bO = 418
		bP = i
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hC {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hC + 1
ef:
	hD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+87)))
	if nZ&64 == 0 {
		hE = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 50467
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G10
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, hE+30561, b)
		a = m.M
		bQ = D
		bR = aT
		bS = D
		bT = 419
		bU = i
		goto B
	}
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bg:
	x = D
	l = D
	goto aj
dN:
	if hH == 0 {
		goto eg
	}
	da = 425
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[303])))
	W = Fn12689(m, n7)
	a = m.M
	if W != 0 {
		goto eh
	}
	bQ = c5
	bR = 0
	bS = x
	bT = da
	bU = l
	goto B
p:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bh
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12674(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = aX
	bL = b + 124
	df = op
	dg = x
	goto ai
bi:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	aX = ia
	goto p
eg:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h1 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	h2 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[287])))
	bG = m.Env.PyObject_VectorcallMethod(m, ol, b+48, int32(-2147483645), h2)
	a = m.M
	Fn12674(m, l0)
	a = m.M
	if bG != 0 {
		goto ej
	}
	bM = h2
	bN = x
	bO = 430
	bP = l
	goto C
eh:
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[304])))
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if hJ == 0 {
		goto ek
	}
	oa = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, W, hI)
	a = m.M
	R = oa
el:
	if R != 0 {
		goto em
	}
	hK = 0
	bV = hK
	bW = c5
	bX = W
	bY = hK
	bZ = x
	b0 = da
	az = l
	goto A
ek:
	ob = m.Env.PyObject_GetAttr(m, W, hI)
	a = m.M
	R = ob
	goto el
em:
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	oc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	od = m.G43
	if oc == od {
		goto en
	}
	bC = -2147483647
	af = R
	aW = 0
	bD = b + 52
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = of
	at = Fn12691(m, af, bD, bC, 0)
	a = m.M
	Fn12674(m, aW)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	if at != 0 {
		goto eo
	}
	bM = 0
	bN = x
	bO = da
	bP = l
	goto C
en:
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hO + 1
eq:
	db = 2
	dc = b + 48
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bC = db
	af = aU
	aW = aV
	bD = dc
	goto ak
eo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	hU = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[287])))
	bE = m.Env.PyObject_VectorcallMethod(m, oh, b+48, int32(-2147483645), hU)
	a = m.M
	Fn12674(m, l0)
	a = m.M
	if bE == 0 {
		iA = hU
		iB = 427
		goto a8
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hX {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hX + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	hY = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[306])))
	bF = m.Env.PyObject_VectorcallMethod(m, oj, b+48, int32(-2147483646), hY)
	a = m.M
	Fn12674(m, l1)
	a = m.M
	if bF == 0 {
		iA = hY
		iB = 428
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hZ {
		aX = at
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h0
	if h0 == 0 {
		ia = at
		ib = bF
		goto bi
	}
	aX = at
	goto p
ej:
	h3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h5 + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	h6 = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[306])))
	bH = m.Env.PyObject_VectorcallMethod(m, on, b+48, int32(-2147483646), h6)
	a = m.M
	Fn12674(m, l1)
	a = m.M
	if bH == 0 {
		bM = h6
		bN = x
		bO = 431
		bP = l
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h7 {
		aX = 0
		goto p
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h8
	h9 = 0
	if h8 != 0 {
		aX = h9
		goto p
	}
	ia = h9
	ib = bH
	goto bi
d0:
	oq = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = oq
	goto d1
d2:
	oA = m.G70
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = Fn12831(m, v, oB)
	a = m.M
	if oC == 0 {
		dp = 401
		dq = 0
		goto a5
	}
	im = m.G1
	Fn12702(m, im+53820, 401, im+903)
	a = m.M
	Fn12840(m, v, b+116, b+120, b+124)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	in = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < in {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = in + 1
eu:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[287])))
	bI = m.Env.PyObject_VectorcallMethod(m, oE, b+48, int32(-2147483645), int32(0))
	a = m.M
	Fn12674(m, l0)
	a = m.M
	if bI != 0 {
		goto ew
	}
	iw = 435
ex:
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ix
	Fn12674(m, ix)
	a = m.M
	Fn12841(m, bK, b+104, b+108, b+112)
	a = m.M
	Fn12840(m, bK, b+92, b+96, b+100)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12832(m, bK, oI, oJ, oK)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12730(m, bK, oL, oM, oN)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	dj = b + 108
	dk = aY
	dl = b + 112
	dm = b + 104
	dn = aY
	do = iw
	goto ah
ew:
	ip = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ip {
		goto bo
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iq
	if iq != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ir {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ir + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[306])))
	bJ = m.Env.PyObject_VectorcallMethod(m, oG, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn12674(m, l1)
	a = m.M
	if bJ == 0 {
		iw = 436
		goto ex
	}
	is = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < is {
		goto bp
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = it
	if it != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bp:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto bq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bq:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12674(m, oH)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = dd
	bL = b + 124
	df = E
	dg = dd
	goto ai
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iM + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	dt = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[296])))
	a1 = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483646), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	Fn12674(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	if a1 == 0 {
		b2 = 441
		b3 = dt
		goto R
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iN {
		a4 = l5
		a5 = l8
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iO
	if iO == 0 {
		i7 = a1
		i8 = l5
		i9 = l8
		goto a3
	}
	a4 = l5
	a5 = l8
	goto o
dx:
	iQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iQ {
		goto bs
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iR
	if iR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bs:
	ai = Fn12890(m, l8, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai == 0 {
		iS = 0
		jj = iS
		jk = l8
		jl = iS
		jm = 444
		jn = iP
		goto a1
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < iT {
		goto bt
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = iU
	if iU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oZ = m.G5
	if l2 != oZ {
		goto bu
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	du = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[297])))
	a2 = m.Env.PyObject_VectorcallMethod(m, o1, b+48, int32(-2147483645), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	Fn12674(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	if a2 != 0 {
		goto eB
	}
	dw = 446
	dx = du
bv:
	i4 = 0
	jj = i4
	jk = ai
	jl = i4
	jm = dw
	jn = dx
	goto a1
eC:
	i5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i5 <= 1073741823 {
		goto eD
	}
	a4 = ah
	a5 = ai
	goto o
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iY {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY + 1
eE:
	o2 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[298])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if i0 == 0 {
		goto eF
	}
	o4 = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l0, iZ)
	a = m.M
	aj = o4
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i1 = 447
	if aj != 0 {
		goto eH
	}
	dw = i1
	dx = 0
	goto bv
eB:
	iW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iW {
		goto bw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iX
	if iX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto bu
eF:
	o5 = m.Env.PyObject_GetAttr(m, l0, iZ)
	a = m.M
	aj = o5
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	dv = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, o7, b+48, int32(-2147483637), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	Fn12674(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a3 != 0 {
		goto eC
	}
	dw = i1
	dx = dv
	goto bv
eD:
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i6
	if i6 != 0 {
		a4 = ah
		a5 = ai
		goto o
	}
	i7 = a3
	i8 = ah
	i9 = ai
	goto a3
}
