//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p40"
	"unsafe"
)

func Fn638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 91932
	kW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bz
	}
	eI = aD + 5792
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
	eK = aD + 24710
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	kX = m.G10
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, aD+98279, b)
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
	Fn393(m, eN+91913, 3337, eN+1936)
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
	Fn393(m, kg+91913, D, kg+1936)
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
	Fn393(m, ke+91913, cs, ke+1936)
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
	Fn393(m, fc+91913, 3341, fc+1936)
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
	cK = Fn404(m, bF, eU, eV)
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
	eP = Fn415(m, ds)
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
	kK = Fn529(m, l3, l1+l2<<2, b+80, do, b+72, l2, dl, kJ+91932, do)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 91932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 98896
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, cG+98279, b+48)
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
	eI = aD + 6863
	goto bA
bB:
	eJ = 1
	goto bC
bD:
	eK = aD + 98896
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
	fn = Fn415(m, dv)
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
	f = Fn404(m, bZ, hL, hK)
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
	X = Fn387(m, mE)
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
	fu = Fn428(m, lv)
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
	fB = Fn415(m, dw)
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
	fF = Fn551(m, an, lH, 1)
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
	bK = Fn387(m, lJ)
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
	aJ = Fn630(m, W, aI)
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
	bO = Fn398(m, aJ, mA, 1, gI)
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
	o = Fn543(m, ao, dy, dy)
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
	mg = m.Env.PyErr_Format(m, mf, md+67404, b+32)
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
	f2 = Fn428(m, l7)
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
	aH = Fn730(m, mo, ge+-1)
	a = m.M
	if aH == 0 {
		bS = cM
		bT = cN
		bU = P
		goto j
	}
	gh = 0
	gi = Fn760(m, P, aH)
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
	t = Fn387(m, mq)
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
	cP = Fn404(m, bP, gP, gQ)
	a = m.M
	Fn373(m, dD)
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
	h = Fn404(m, bV, g3, g4)
	a = m.M
	Fn373(m, dK)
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
	aN = Fn399(m, i, aM, hk)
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
	hp = Fn552(m, aN, mW, 2, ho)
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
	hF = Fn415(m, dN)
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
	m7 = Fn601(m, f)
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
	nl = Fn426(m, n, i, 0)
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
	cV = Fn404(m, b2, iY, iX)
	a = m.M
	Fn373(m, d2)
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
	u = Fn387(m, n3)
	a = m.M
	if u == 0 {
		goto bi
	}
	dW = 3380
	iH = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[32])))
	J = Fn618(m, f, n5)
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
	oc = Fn601(m, f)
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
	b4 = Fn387(m, on)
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
func Fn1852(m *base.Module, l0 int32) int32 {
	a := m.M
	var hp, b, hq, b7, hr, hs, ht, b8, b9, a8, bl, ca, cb, cc, cd, ce int32
	var cf, bm, hu, hv, hw, hx, bn, cg, bo, ch, hy, ci, bp, hz, cj, hA int32
	var ck, cl, cm, cn, co, cp, cq, bq, r, a1, cr, cs, br, hB, hC, aC int32
	var a9, ai, hD, hE, ct, cu, hF, cv, cw, bs, a2, hG, hH, bt, ba, bu int32
	var bv, bb, bc, bw, bd, bx, by, hI, hJ, cx, cy, be, hK, bf, cz, cA int32
	var hL, cB, cC, hM, cD, bg, bz, bA, cE, cF, bB, bC, bD, hN, hO, hP int32
	var cG, hQ, cH, hR, cI, hS, cJ, a3, cK, cL, cM, cN, hT, hU, cO, hV int32
	var hW, hX, hY, bE, hZ, h0, h1, h2, bF, h3, h4, cP, h5, h6, s, bG int32
	var h7, h8, h9, a4, ia, ib, bh, aD, cQ, cR, ic, id, ie, cS, cT, bH int32
	var ig, ih, cU, ii, aE, cV, ij, cW, cX, bI, ik, il, cY, im, aF, cZ int32
	var in, c0, c1, bJ, io, ip, c2, iq, aG, c3, ir, c4, c5, bK, is, it int32
	var c6, iu, aH, c7, iv, c8, c9, bL, iw, ix, da, iy, aI, db, iz, dc int32
	var dd, bM, iA, iB, de, iC, aJ, df, iD, dg, dh, bN, iE, iF, di, iG int32
	var aK, dj, iH, dk, dl, bO, iI, iJ, dm, iK, aL, dn, iL, do, dp, bP int32
	var iM, iN, dq, iO, aM, dr, iP, ds, dt, bQ, iQ, iR, du, iS, aN, dv int32
	var iT, dw, dx, bR, iU, iV, dy, iW, aO, dz, iX, dA, dB, bS, iY, iZ int32
	var dC, i0, aP, dD, i1, dE, dF, bT, i2, i3, dG, i4, aQ, dH, i5, dI int32
	var dJ, bU, i6, i7, dK, i8, aR, dL, i9, dM, dN, bV, ja, jb, dO, jc int32
	var aS, dP, jd, dQ, dR, bW, je, jf, dS, jg, aT, dT, jh, dU, dV, bX int32
	var ji, jj, dW, jk, aU, bY, jl, dX, dY, jm, jn, v, jo, dZ, jp, d0 int32
	var jq, jr, t, d1, d2, js, jt, w, ju, d3, jv, d4, jw, jx, aj, d5 int32
	var d6, d7, x, d8, d9, ea, eb, ec, jy, jz, y, jA, ed, jB, ee, jC int32
	var jD, ak, ef, eg, z, eh, ei, ej, ek, jE, jF, A, jG, el, jH, em int32
	var jI, jJ, al, en, eo, B, ep, eq, er, es, jK, jL, C, jM, et, jN int32
	var eu, jO, jP, am, ev, ew, ex, D, ey, ez, eA, eB, eC, jQ, jR, E int32
	var jS, eD, jT, eE, jU, jV, an, eF, eG, F, eH, eI, eJ, eK, jW, jX int32
	var G, jY, eL, jZ, eM, j0, j1, ao, eN, eO, H, eP, eQ, eR, eS, j2 int32
	var j3, I, j4, eT, j5, eU, j6, j7, ap, eV, eW, eX, J, eY, eZ, e0 int32
	var e1, e2, j8, j9, K, ka, e3, kb, e4, kc, kd, aq, e5, e6, L, e7 int32
	var e8, e9, fa, ke, kf, N, kg, fb, kh, fc, ki, kj, ar, fd, fe, O int32
	var ff, fg, fh, fi, kk, kl, P, km, fj, kn, fk, ko, kp, as, fl, fm int32
	var fn, Q, fo, fp, fq, fr, fs, kq, kr, R, ks, ft, kt, fu, ku, kv int32
	var at, fv, fw, S, fx, fy, fz, fA, kw, kx, T, ky, fB, kz, fC, kA int32
	var kB, au, fD, fE, U, fF, fG, fH, fI, kC, kD, V, kE, fJ, kF, fK int32
	var kG, kH, av, fL, fM, fN, W, fO, fP, fQ, fR, fS, kI, kJ, X, kK int32
	var fT, kL, fU, kM, kN, aw, fV, fW, Y, fX, fY, fZ, f0, kO, kP, Z int32
	var kQ, f1, kR, f2, kS, kT, ax, f3, f4, f5, aa, f6, f7, f8, f9, kU int32
	var kV, ab, kW, ga, kX, gb, kY, kZ, ay, gc, gd, ge, aV, gf, gg, gh int32
	var gi, bZ, gj, k0, k1, k2, gk, gl, k3, k4, ac, k5, gm, k6, gn, k7 int32
	var k8, az, gp, gq, k9, la, gr, gs, gt, b0, lb, lc, gu, ld, aW, le int32
	var gv, gw, lf, lg, ad, lh, li, ae, lj, gx, lk, gy, ll, lm, aA, gz int32
	var gA, aX, gB, gC, gD, gE, gF, gG, ln, lo, lp, gH, gI, b1, lq, lr int32
	var gJ, ls, aY, bi, lt, gK, gL, lu, lv, af, b2, lw, lx, ag, ly, gM int32
	var lz, gN, lA, lB, aB, gO, gP, aZ, gQ, gR, gS, gT, gU, gV, lC, lD int32
	var lE, gW, gX, gY, u, gZ, g0, lF, lG, lH, bj, lI, lJ, lK, lL, ah int32
	var lM, a5, g1, lN, lO, lP, g2, g3, a0, g4, lQ, lR, lS, g5, g6, g7 int32
	var g8, e, f, g, h, l, n, o, g9, ha, i, j, k, hb, hc, a6 int32
	var a7, p, q, hd, he, hf, lT, lU, lV, b3, b4, hg, hh, hi, hj, c int32
	var d, lW, hk, lX, lY, b5, hl, bk, lZ, hm, hn, l1, l2, l3, l4, l5 int32
	var l6, ho, b6 int32
	_, _ = hy, lM
	hp = m.G0
	b = hp - 256
	m.G0 = b
	hq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[37])))
	if b7 == 0 {
		goto aU
	}
	if b7 != l0 {
		goto aV
	}
	b6 = 0
k:
	m.G0 = b + 256
	return b6
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
aW:
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[38]))) = a8
	bl = 0
	if a8 != 0 {
		goto aX
	}
	c = bl
	d = 1
a:
	lW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[37])))
	if hk == 0 {
		goto aY
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[38])))
	if c^1|base.B2i32(lY == 0) != 0 {
		bk = hk
		goto aZ
	}
	b5 = m.G1
	Fn1863(m, b5+39361, d, b5+2330)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	if hl == 0 {
		goto f
	}
	bk = hl
aZ:
	lZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[37]))) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hm {
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hn
	if hn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[37])))
	if l6 != 0 {
		goto a0
	}
	ho = -1
a1:
	b6 = ho
	goto k
aV:
	hr = m.G1
	hs = m.G6
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+96682)
	a = m.M
	b6 = -1
	goto k
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
a2:
	cb = m.G1
	cc = m.Env.PyImport_AddModuleRef(m, cb+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[39]))) = cc
	if cc == 0 {
		c = bl
		d = 1
		goto a
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40]))) = ce
	if ce == 0 {
		c = bl
		d = 1
		goto a
	}
	cf = 0
	bm = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	hv = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
	hw = m.Env.PyObject_SetAttrString(m, hu, bm+83040, hv)
	a = m.M
	if !(cf <= hw) {
		c = cf
		d = 1
		goto a
	}
	hx = m.G7
	bn = *(*int32)(unsafe.Add(a, uint32(hx)))
	if bn&-65536 == 51314688 {
		goto a3
	}
	cg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bn)>>(uint(cg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo + 39366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo + 50801
	ch = b + 48
	hy = m.Env.PyOS_snprintf(m, ch, int32(200), bo+74492, b+cg)
	a = m.M
	ci = 1
	bp = 0
	hz = m.Env.PyErr_WarnEx(m, bp, ch, ci)
	a = m.M
	if hz < bp {
		c = bp
		d = ci
		goto a
	}
a3:
	cj = 0
	hA = m.G1
	ck = m.Env.PyTuple_New(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[41]))) = ck
	if ck == 0 {
		c = cj
		d = 1
		goto a
	}
	cl = 0
	cm = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, cm+98896, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42]))) = cn
	if cn == 0 {
		c = cl
		d = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyUnicode_FromStringAndSize(m, cp+98896, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[43]))) = cq
	if cq == 0 {
		c = co
		d = 1
		goto a
	}
	bq = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bq, int32(1031))
	a = m.M
	if r == bq {
		c = bq
		d = 1
		goto a
	}
	a1 = r + 16
	cr = 0
	cs = cr
	br = cr
a4:
	hB = m.G1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB+265472+br))))
	aC = cs
	a9 = hC | 65280
	ai = br + 1
a5:
	if a9&1 == 0 {
		goto a6
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+265472+ai))))
	*(*uint8)(unsafe.Add(a, uint32(a1+aC))) = uint8(hE)
	ct = 1
	bb = aC + ct
	bc = ai + ct
a7:
	if 1031 <= uint32(bb) {
		goto a8
	}
	if a9&512 == 0 {
		cs = bb
		br = bc
		goto a4
	}
	aC = bb
	a9 = int32(uint32(a9) >> 1)
	ai = bc
	goto a5
a8:
	if bc != 652 {
		goto a9
	}
	bw = 0
	bd = bw
	bx = bw
	by = bw
ba:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+265152+bd))))
	cx = hJ & 31
	cy = 0
	be = m.Env.PyUnicode_DecodeUTF8(m, a1+bx, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	if be == cy {
		bf = be
		goto l
	}
	if uint32(by) < 24 {
		bf = be
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = hK
l:
	if bf != 0 {
		goto bb
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	c = 0
	d = 1
	goto a
a6:
	cu = ai + 2
	hF = m.G1
	cv = hF + 265472 + ai
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	bs = cw & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	if cw <= -1 {
		goto bc
	}
	bt = cu
	ba = a2
	bu = bs
n:
	bv = ba + 3
	if bv == 0 {
		goto bd
	}
	base.MemoryCopy(m, a1+aC, a1+(aC-(bu+ba))+-3, bv)
bd:
	bb = bv + aC
	bc = bt
	goto a7
bc:
	if !(base.I32_extend8_s(a2) < 0) {
		bt = cu
		ba = a2 & 31
		bu = a2<<2&384 + bs
		goto n
	}
	hG = m.G1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG+265472+ai+2))))
	bt = ai + 3
	ba = hH
	bu = a2<<7&16256 + bs
	goto n
o:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = hi
	d = hj
	goto a
a9:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+73750)
	a = m.M
	b3 = 1
	b4 = 0
	hg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hg {
		c = b4
		d = b3
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hh
	if hh != 0 {
		c = b4
		d = b3
		goto a
	}
	hi = b4
	hj = b3
	goto o
be:
	hM = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, a1+cB, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[44]))) = cD
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if cD != 0 {
		goto bf
	}
	bz = 1
	bA = 0
	if 1073741823 < bg {
		c = bA
		d = bz
		goto a
	}
	cE = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE == 0 {
		hi = bA
		hj = bz
		goto o
	}
	c = bA
	d = bz
	goto a
bb:
	hL = m.G1
	*(*int32)(unsafe.Add(a, uint32(hL+787508+bd+96))) = bf
	cB = bx + cx
	cC = by + 1
	if cC != 78 {
		bd = bd + 4
		bx = cB
		by = cC
		goto ba
	}
	goto be
bf:
	if 1073741823 < bg {
		goto p
	}
	cF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bB = 96
bg:
	bC = 1
	bD = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN+787508+bB)))
	hP = m.Env.PyObject_Hash(m, hO)
	a = m.M
	if hP == -1 {
		c = bD
		d = bC
		goto a
	}
	cG = bB + 4
	if cG != 412 {
		bB = cG
		goto bg
	}
	hQ = m.G1
	cH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[45]))) = cH
	if cH == 0 {
		c = bD
		d = bC
		goto a
	}
	hR = m.G1
	cI = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[46]))) = cI
	if cI == 0 {
		c = bD
		d = bC
		goto a
	}
	hS = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hS
	cJ = 1
	a3 = m.Env.PyTuple_Pack(m, cJ, b)
	a = m.M
	if a3 == 0 {
		goto bh
	}
	cK = m.G1
	cL = Fn1853(m, 0, cK+638016, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[47]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cM {
		cO = cL
		goto bi
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cN
	if cN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[47])))
	cO = hU
bi:
	if cO != 0 {
		goto bk
	}
bh:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		c = cJ
		d = 1
		goto a
	}
bk:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto g
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[48])))
	if hY == 0 {
		goto bl
	}
	bE = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[50])))
	h2 = m.Env.PyObject_SetAttr(m, hZ, h0, h1)
	a = m.M
	if h2 < 0 {
		goto g
	}
bl:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto g
	}
	h3 = m.G1
	h4 = m.Env.PyDict_GetItemString(m, bF, h3+39366)
	a = m.M
	if h4 != 0 {
		goto bm
	}
	cP = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[37])))
	h6 = m.Env.PyDict_SetItemString(m, bF, cP+39366, h5)
	a = m.M
	if h6 < 0 {
		goto g
	}
bm:
	s = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54]))) = s + 787900
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55]))) = s + 787836
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))) = s + 787820
	h7 = Fn1854(m)
	a = m.M
	if h7 < 0 {
		goto g
	}
	h8 = Fn1855(m)
	a = m.M
	if h8 < 0 {
		goto g
	}
	h9 = Fn1856(m)
	a = m.M
	if h9 < 0 {
		goto g
	}
	a4 = 1
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[57])))
	bh = 0
	aD = Fn1857(m, ib, bh, bh, bh, bh)
	a = m.M
	if aD != 0 {
		goto bn
	}
	c = a4
	d = 5
	goto a
g:
	hf = 1
	c = hf
	d = hf
	goto a
bn:
	cQ = 0
	cR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[38])))
	id = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[57])))
	ie = m.Env.PyDict_SetItem(m, ic, id, aD)
	a = m.M
	if cQ <= ie {
		goto bo
	}
	e = aD
	f = 5
	g = cQ
b:
	h = e
	l = f
	n = 0
	o = g
c:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g9 {
		goto q
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ha
	if ha != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if o == 0 {
		a6 = l
		a7 = n
		goto i
	}
	i = l
	j = n
	k = o
d:
	hb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hb {
		a6 = i
		a7 = j
		goto i
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hc
	if hc != 0 {
		a6 = i
		a7 = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a6 = i
	a7 = j
i:
	if a7 == 0 {
		c = a4
		d = a6
		goto a
	}
	p = a6
	q = a7
e:
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		c = a4
		d = p
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		c = a4
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = a4
	d = p
	goto a
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	bH = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[59])))
	cU = 1
	ii = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	aE = Fn1857(m, ih, b+48, cU, ii, cU)
	a = m.M
	if aE == 0 {
		c = 1
		d = 8
		goto a
	}
	cV = 0
	ij = Fn1858(m, aE)
	a = m.M
	if !(cV <= ij) {
		e = aE
		f = 8
		g = cV
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	bI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	cY = 1
	im = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[62])))
	aF = Fn1857(m, il, b+48, cY, im, cY)
	a = m.M
	if aF == 0 {
		c = 1
		d = 9
		goto a
	}
	cZ = 0
	in = Fn1858(m, aF)
	a = m.M
	if !(cZ <= in) {
		e = aF
		f = 9
		g = cZ
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c0 {
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c1
	if c1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	bJ = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[63])))
	c2 = 1
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[64])))
	aG = Fn1857(m, ip, b+48, c2, iq, c2)
	a = m.M
	if aG == 0 {
		c = 1
		d = 10
		goto a
	}
	c3 = 0
	ir = Fn1858(m, aG)
	a = m.M
	if !(c3 <= ir) {
		e = aG
		f = 10
		g = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	bK = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[65])))
	c6 = 1
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[66])))
	aH = Fn1857(m, it, b+48, c6, iu, c6)
	a = m.M
	if aH == 0 {
		c = 1
		d = 11
		goto a
	}
	c7 = 0
	iv = Fn1858(m, aH)
	a = m.M
	if !(c7 <= iv) {
		e = aH
		f = 11
		g = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	bL = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	da = 1
	iy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68])))
	aI = Fn1857(m, ix, b+48, da, iy, da)
	a = m.M
	if aI == 0 {
		c = 1
		d = 12
		goto a
	}
	db = 0
	iz = Fn1858(m, aI)
	a = m.M
	if !(db <= iz) {
		e = aI
		f = 12
		g = db
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	bM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[69])))
	de = 1
	iC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[70])))
	aJ = Fn1857(m, iB, b+48, de, iC, de)
	a = m.M
	if aJ == 0 {
		c = 1
		d = 13
		goto a
	}
	df = 0
	iD = Fn1858(m, aJ)
	a = m.M
	if !(df <= iD) {
		e = aJ
		f = 13
		g = df
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	bN = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[71])))
	di = 1
	iG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[72])))
	aK = Fn1857(m, iF, b+48, di, iG, di)
	a = m.M
	if aK == 0 {
		c = 1
		d = 14
		goto a
	}
	dj = 0
	iH = Fn1858(m, aK)
	a = m.M
	if !(dj <= iH) {
		e = aK
		f = 14
		g = dj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dl
	if dl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	bO = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[73])))
	dm = 1
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[74])))
	aL = Fn1857(m, iJ, b+48, dm, iK, dm)
	a = m.M
	if aL == 0 {
		c = 1
		d = 15
		goto a
	}
	dn = 0
	iL = Fn1858(m, aL)
	a = m.M
	if !(dn <= iL) {
		e = aL
		f = 15
		g = dn
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	bP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[75])))
	dq = 1
	iO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	aM = Fn1857(m, iN, b+48, dq, iO, dq)
	a = m.M
	if aM == 0 {
		c = 1
		d = 16
		goto a
	}
	dr = 0
	iP = Fn1858(m, aM)
	a = m.M
	if !(dr <= iP) {
		e = aM
		f = 16
		g = dr
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ds {
		goto A
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dt
	if dt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	bQ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	du = 1
	iS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[78])))
	aN = Fn1857(m, iR, b+48, du, iS, du)
	a = m.M
	if aN == 0 {
		c = 1
		d = 17
		goto a
	}
	dv = 0
	iT = Fn1858(m, aN)
	a = m.M
	if !(dv <= iT) {
		e = aN
		f = 17
		g = dv
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	bR = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[79])))
	dy = 1
	iW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[80])))
	aO = Fn1857(m, iV, b+48, dy, iW, dy)
	a = m.M
	if aO == 0 {
		c = 1
		d = 18
		goto a
	}
	dz = 0
	iX = Fn1858(m, aO)
	a = m.M
	if !(dz <= iX) {
		e = aO
		f = 18
		g = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	bS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[81])))
	dC = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[82])))
	aP = Fn1857(m, iZ, b+48, dC, i0, dC)
	a = m.M
	if aP == 0 {
		c = 1
		d = 19
		goto a
	}
	dD = 0
	i1 = Fn1858(m, aP)
	a = m.M
	if !(dD <= i1) {
		e = aP
		f = 19
		g = dD
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	bT = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[83])))
	dG = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[84])))
	aQ = Fn1857(m, i3, b+48, dG, i4, dG)
	a = m.M
	if aQ == 0 {
		c = 1
		d = 20
		goto a
	}
	dH = 0
	i5 = Fn1858(m, aQ)
	a = m.M
	if !(dH <= i5) {
		e = aQ
		f = 20
		g = dH
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dI {
		goto E
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dJ
	if dJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	bU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	dK = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[86])))
	aR = Fn1857(m, i7, b+48, dK, i8, dK)
	a = m.M
	if aR == 0 {
		c = 1
		d = 21
		goto a
	}
	dL = 0
	i9 = Fn1858(m, aR)
	a = m.M
	if !(dL <= i9) {
		e = aR
		f = 21
		g = dL
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
F:
	bV = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	dO = 1
	jc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	aS = Fn1857(m, jb, b+48, dO, jc, dO)
	a = m.M
	if aS == 0 {
		c = 1
		d = 22
		goto a
	}
	dP = 0
	jd = Fn1858(m, aS)
	a = m.M
	if !(dP <= jd) {
		e = aS
		f = 22
		g = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	bW = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	dS = 1
	jg = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[90])))
	aT = Fn1857(m, jf, b+48, dS, jg, dS)
	a = m.M
	if aT == 0 {
		c = 1
		d = 23
		goto a
	}
	dT = 0
	jh = Fn1858(m, aT)
	a = m.M
	if !(dT <= jh) {
		e = aT
		f = 23
		g = dT
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	bX = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	dW = 1
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[92])))
	aU = Fn1857(m, jj, b+48, dW, jk, dW)
	a = m.M
	if aU == 0 {
		c = 1
		d = 24
		goto a
	}
	bY = 0
	jl = Fn1858(m, aU)
	a = m.M
	if !(bY <= jl) {
		e = aU
		f = 24
		g = bY
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[59])))
	v = Fn1859(m, jn)
	a = m.M
	if v == 0 {
		c = 1
		d = 26
		goto a
	}
	jo = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[93])))
	jp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d0 == 0 {
		goto bp
	}
	jq = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, v, dZ)
	a = m.M
	t = jq
bq:
	if t == 0 {
		g7 = v
		g8 = bY
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[61])))
	w = Fn1859(m, jt)
	a = m.M
	if w != 0 {
		goto br
	}
	i = 27
	j = 0
	k = t
	goto d
bp:
	jr = m.Env.PyObject_GetAttr(m, v, dZ)
	a = m.M
	t = jr
	goto bq
J:
	e = g7
	f = 26
	g = g8
	goto b
br:
	ju = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[93])))
	jv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if d4 == 0 {
		goto bs
	}
	jw = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, w, d3)
	a = m.M
	aj = jw
bt:
	d5 = 27
	if aj != 0 {
		goto bu
	}
	h = w
	l = d5
	n = 0
	o = t
	goto c
bs:
	jx = m.Env.PyObject_GetAttr(m, w, d3)
	a = m.M
	aj = jx
	goto bt
bu:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	x = Fn1860(m, t, aj, 0)
	a = m.M
	if x == 0 {
		i = 26
		j = aj
		k = t
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto N
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ec = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[63])))
	y = Fn1859(m, jz)
	a = m.M
	if y == 0 {
		h = x
		l = 28
		n = 0
		o = ec
		goto c
	}
	jA = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[93])))
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if ee == 0 {
		goto bv
	}
	jC = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, y, ed)
	a = m.M
	ak = jC
bw:
	if ak != 0 {
		goto bx
	}
	h = x
	l = 28
	n = y
	o = ec
	goto c
bv:
	jD = m.Env.PyObject_GetAttr(m, y, ed)
	a = m.M
	ak = jD
	goto bw
bx:
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	z = Fn1860(m, x, ak, 0)
	a = m.M
	if z == 0 {
		e = x
		f = d5
		g = ak
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[65])))
	A = Fn1859(m, jF)
	a = m.M
	if A == 0 {
		p = 29
		q = z
		goto e
	}
	jG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[93])))
	jH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	em = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if em == 0 {
		goto by
	}
	jI = m.T0[em].(func(*base.Module, int32, int32) int32)(m, A, el)
	a = m.M
	al = jI
bz:
	if al != 0 {
		goto bA
	}
	i = 29
	j = z
	k = A
	goto d
by:
	jJ = m.Env.PyObject_GetAttr(m, A, el)
	a = m.M
	al = jJ
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	B = Fn1860(m, z, al, 0)
	a = m.M
	if B == 0 {
		h = al
		l = 28
		n = z
		o = 0
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto T
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[67])))
	C = Fn1859(m, jL)
	a = m.M
	if C == 0 {
		i = 30
		j = 0
		k = B
		goto d
	}
	jM = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[93])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eu == 0 {
		goto bB
	}
	jO = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, C, et)
	a = m.M
	am = jO
bC:
	ev = 30
	if am == 0 {
		e = C
		f = ev
		g = B
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto U
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	D = Fn1860(m, B, am, 0)
	a = m.M
	if D != 0 {
		goto bD
	}
	i = 29
	j = am
	k = B
	goto d
bB:
	jP = m.Env.PyObject_GetAttr(m, C, et)
	a = m.M
	am = jP
	goto bC
bD:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto V
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	eC = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[69])))
	E = Fn1859(m, jR)
	a = m.M
	if E == 0 {
		h = D
		l = 31
		n = 0
		o = eC
		goto c
	}
	jS = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[93])))
	jT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eE == 0 {
		goto bE
	}
	jU = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, E, eD)
	a = m.M
	an = jU
bF:
	if an != 0 {
		goto bG
	}
	h = D
	l = 31
	n = E
	o = eC
	goto c
bE:
	jV = m.Env.PyObject_GetAttr(m, E, eD)
	a = m.M
	an = jV
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	F = Fn1860(m, D, an, 0)
	a = m.M
	if F == 0 {
		e = D
		f = ev
		g = an
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[71])))
	G = Fn1859(m, jX)
	a = m.M
	if G == 0 {
		p = 32
		q = F
		goto e
	}
	jY = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[93])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eM == 0 {
		goto bH
	}
	j0 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, G, eL)
	a = m.M
	ao = j0
bI:
	if ao != 0 {
		goto bJ
	}
	i = 32
	j = F
	k = G
	goto d
bH:
	j1 = m.Env.PyObject_GetAttr(m, G, eL)
	a = m.M
	ao = j1
	goto bI
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	H = Fn1860(m, F, ao, 0)
	a = m.M
	if H == 0 {
		h = ao
		l = 31
		n = F
		o = 0
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[73])))
	I = Fn1859(m, j3)
	a = m.M
	if I == 0 {
		i = 33
		j = 0
		k = H
		goto d
	}
	j4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[93])))
	j5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eU == 0 {
		goto bK
	}
	j6 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, I, eT)
	a = m.M
	ap = j6
bL:
	eV = 33
	if ap == 0 {
		e = I
		f = eV
		g = H
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto ad
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	J = Fn1860(m, H, ap, 0)
	a = m.M
	if J != 0 {
		goto bM
	}
	i = 32
	j = ap
	k = H
	goto d
bK:
	j7 = m.Env.PyObject_GetAttr(m, I, eT)
	a = m.M
	ap = j7
	goto bL
bM:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto ae
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	e2 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[75])))
	K = Fn1859(m, j9)
	a = m.M
	if K == 0 {
		h = J
		l = 34
		n = 0
		o = e2
		goto c
	}
	ka = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[93])))
	kb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e4 == 0 {
		goto bN
	}
	kc = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, K, e3)
	a = m.M
	aq = kc
bO:
	if aq != 0 {
		goto bP
	}
	h = J
	l = 34
	n = K
	o = e2
	goto c
bN:
	kd = m.Env.PyObject_GetAttr(m, K, e3)
	a = m.M
	aq = kd
	goto bO
bP:
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	L = Fn1860(m, J, aq, 0)
	a = m.M
	if L == 0 {
		e = J
		f = eV
		g = aq
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto ah
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[77])))
	N = Fn1859(m, kf)
	a = m.M
	if N == 0 {
		p = 35
		q = L
		goto e
	}
	kg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[93])))
	kh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fc == 0 {
		goto bQ
	}
	ki = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, N, fb)
	a = m.M
	ar = ki
bR:
	if ar != 0 {
		goto bS
	}
	i = 35
	j = L
	k = N
	goto d
bQ:
	kj = m.Env.PyObject_GetAttr(m, N, fb)
	a = m.M
	ar = kj
	goto bR
bS:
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
	O = Fn1860(m, L, ar, 0)
	a = m.M
	if O == 0 {
		h = ar
		l = 34
		n = L
		o = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[79])))
	P = Fn1859(m, kl)
	a = m.M
	if P == 0 {
		i = 36
		j = 0
		k = O
		goto d
	}
	km = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[93])))
	kn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fk == 0 {
		goto bT
	}
	ko = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	as = ko
bU:
	fl = 36
	if as == 0 {
		e = P
		f = fl
		g = O
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	Q = Fn1860(m, O, as, 0)
	a = m.M
	if Q != 0 {
		goto bV
	}
	i = 35
	j = as
	k = O
	goto d
bT:
	kp = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	as = kp
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	fs = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[81])))
	R = Fn1859(m, kr)
	a = m.M
	if R == 0 {
		h = Q
		l = 37
		n = 0
		o = fs
		goto c
	}
	ks = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[93])))
	kt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fu == 0 {
		goto bW
	}
	ku = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, R, ft)
	a = m.M
	at = ku
bX:
	if at != 0 {
		goto bY
	}
	h = Q
	l = 37
	n = R
	o = fs
	goto c
bW:
	kv = m.Env.PyObject_GetAttr(m, R, ft)
	a = m.M
	at = kv
	goto bX
bY:
	fv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	S = Fn1860(m, Q, at, 0)
	a = m.M
	if S == 0 {
		e = Q
		f = fl
		g = at
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	fz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[83])))
	T = Fn1859(m, kx)
	a = m.M
	if T == 0 {
		p = 38
		q = S
		goto e
	}
	ky = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[93])))
	kz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fC == 0 {
		goto bZ
	}
	kA = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, T, fB)
	a = m.M
	au = kA
b0:
	if au != 0 {
		goto b1
	}
	i = 38
	j = S
	k = T
	goto d
bZ:
	kB = m.Env.PyObject_GetAttr(m, T, fB)
	a = m.M
	au = kB
	goto b0
b1:
	fD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	U = Fn1860(m, S, au, 0)
	a = m.M
	if U == 0 {
		h = au
		l = 37
		n = S
		o = 0
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	fH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fH {
		goto au
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fI
	if fI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[85])))
	V = Fn1859(m, kD)
	a = m.M
	if V == 0 {
		i = 39
		j = 0
		k = U
		goto d
	}
	kE = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[93])))
	kF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if fK == 0 {
		goto b2
	}
	kG = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, V, fJ)
	a = m.M
	av = kG
b3:
	fL = 39
	if av == 0 {
		e = V
		f = fL
		g = U
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto av
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	W = Fn1860(m, U, av, 0)
	a = m.M
	if W != 0 {
		goto b4
	}
	i = 38
	j = av
	k = U
	goto d
b2:
	kH = m.Env.PyObject_GetAttr(m, V, fJ)
	a = m.M
	av = kH
	goto b3
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fQ {
		goto ax
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fR
	if fR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	fS = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[89])))
	X = Fn1859(m, kJ)
	a = m.M
	if X == 0 {
		h = W
		l = 40
		n = 0
		o = fS
		goto c
	}
	kK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[93])))
	kL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fU == 0 {
		goto b5
	}
	kM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, X, fT)
	a = m.M
	aw = kM
b6:
	if aw != 0 {
		goto b7
	}
	h = W
	l = 40
	n = X
	o = fS
	goto c
b5:
	kN = m.Env.PyObject_GetAttr(m, X, fT)
	a = m.M
	aw = kN
	goto b6
b7:
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto ay
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fW
	if fW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	Y = Fn1860(m, W, aw, 0)
	a = m.M
	if Y == 0 {
		e = W
		f = fL
		g = aw
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fX {
		goto az
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fY
	if fY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fZ {
		goto aA
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f0
	if f0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[87])))
	Z = Fn1859(m, kP)
	a = m.M
	if Z == 0 {
		p = 41
		q = Y
		goto e
	}
	kQ = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[93])))
	kR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if f2 == 0 {
		goto b8
	}
	kS = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, Z, f1)
	a = m.M
	ax = kS
b9:
	f3 = 41
	if ax == 0 {
		i = f3
		j = Y
		k = Z
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f4 {
		goto aB
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f5
	if f5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	aa = Fn1860(m, Y, ax, 0)
	a = m.M
	if aa != 0 {
		goto ca
	}
	h = ax
	l = 40
	n = Y
	o = 0
	goto c
b8:
	kT = m.Env.PyObject_GetAttr(m, Z, f1)
	a = m.M
	ax = kT
	goto b9
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f8 {
		goto aD
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f9
	if f9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[91])))
	ab = Fn1859(m, kV)
	a = m.M
	if ab == 0 {
		i = 42
		j = 0
		k = aa
		goto d
	}
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[93])))
	kX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gb == 0 {
		goto cb
	}
	kY = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ab, ga)
	a = m.M
	ay = kY
cc:
	if ay != 0 {
		goto cd
	}
	e = ab
	f = 42
	g = aa
	goto b
cb:
	kZ = m.Env.PyObject_GetAttr(m, ab, ga)
	a = m.M
	ay = kZ
	goto cc
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto aE
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gd
	if gd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aE:
	ge = 0
	aV = Fn1860(m, aa, ay, ge)
	a = m.M
	if aV == ge {
		i = f3
		j = ay
		k = aa
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	gh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	bZ = 0
	gj = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[38])))
	k1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[93])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aV)
	a = m.M
	if k2 < bZ {
		g7 = aV
		g8 = bZ
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aH:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[57])))
	ac = Fn1859(m, k4)
	a = m.M
	if ac == 0 {
		c = 1
		d = 44
		goto a
	}
	k5 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[94])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gn == 0 {
		goto ce
	}
	k7 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, ac, gm)
	a = m.M
	az = k7
cf:
	if az != 0 {
		goto cg
	}
	e = ac
	f = 44
	g = bZ
	goto b
ce:
	k8 = m.Env.PyObject_GetAttr(m, ac, gm)
	a = m.M
	az = k8
	goto cf
cg:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto aI
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[95])))
	gr = Fn1861(m, az, la)
	a = m.M
	if !(0 <= gr) {
		p = 44
		q = az
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gs {
		goto aJ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gt
	if gt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aJ:
	if gr == 0 {
		goto ch
	}
	b0 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[96])))
	gu = 1
	ld = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[97])))
	aW = Fn1857(m, lc, b+48, gu, ld, gu)
	a = m.M
	if aW != 0 {
		goto ci
	}
	c = 1
	d = 45
	goto a
h:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto cj
	}
	c = 1
	d = 51
	goto a
aK:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	goto h
ch:
	b1 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[98])))
	gJ = 1
	ls = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[99])))
	aY = Fn1857(m, lr, b+48, gJ, ls, gJ)
	a = m.M
	if aY != 0 {
		goto ck
	}
	c = 1
	d = 48
	goto a
ci:
	le = Fn1858(m, aW)
	a = m.M
	if !(0 <= le) {
		p = 45
		q = aW
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[93])))
	ad = Fn1859(m, lg)
	a = m.M
	if ad == 0 {
		c = 1
		d = 46
		goto a
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[96])))
	ae = Fn1859(m, li)
	a = m.M
	if ae == 0 {
		p = 46
		q = ad
		goto e
	}
	lj = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[93])))
	lk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gy == 0 {
		goto cl
	}
	ll = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ae, gx)
	a = m.M
	aA = ll
cm:
	if aA != 0 {
		goto cn
	}
	h = ae
	l = 46
	n = ad
	o = 0
	goto c
cl:
	lm = m.Env.PyObject_GetAttr(m, ae, gx)
	a = m.M
	aA = lm
	goto cm
cn:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	aX = Fn1860(m, ad, aA, 1)
	a = m.M
	if aX == 0 {
		i = 46
		j = ad
		k = aA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gB {
		goto aN
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gC
	if gC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto aO
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	gF = 0
	gG = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[38])))
	lo = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[93])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, aX)
	a = m.M
	if !(gF <= lp) {
		e = aX
		f = 46
		g = gF
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI
	if gI == 0 {
		gY = aX
		goto aK
	}
	goto h
ck:
	bi = 0
	lt = Fn1858(m, aY)
	a = m.M
	if !(bi <= lt) {
		h = aY
		l = 48
		n = bi
		o = 0
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aP:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[93])))
	af = Fn1859(m, lv)
	a = m.M
	if af == 0 {
		c = 1
		d = 49
		goto a
	}
	b2 = 49
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[98])))
	ag = Fn1859(m, lx)
	a = m.M
	if ag == 0 {
		h = af
		l = b2
		n = bi
		o = 0
		goto c
	}
	ly = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[93])))
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gN == 0 {
		goto co
	}
	lA = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ag, gM)
	a = m.M
	aB = lA
cp:
	if aB != 0 {
		goto cq
	}
	h = af
	l = b2
	n = bi
	o = ag
	goto c
co:
	lB = m.Env.PyObject_GetAttr(m, ag, gM)
	a = m.M
	aB = lB
	goto cp
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aQ:
	aZ = Fn1860(m, af, aB, 1)
	a = m.M
	if aZ == 0 {
		h = af
		l = b2
		n = aB
		o = 0
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto aR
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	gU = 0
	gV = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[38])))
	lD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[93])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aZ)
	a = m.M
	if !(gU <= lE) {
		i = 49
		j = gU
		k = aZ
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto h
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto h
	}
	gY = aZ
	goto aK
cj:
	gZ = 51
	g0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[100])))
	lG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[101])))
	lH = m.Env.PyDict_SetItem(m, u, lF, lG)
	a = m.M
	if !(0 <= lH) {
		i = gZ
		j = 0
		k = u
		goto d
	}
	bj = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[103])))
	lK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
	lL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
	ah = Fn1862(m, lI, lJ, lK, lL)
	a = m.M
	if ah == 0 {
		i = gZ
		j = 0
		k = u
		goto d
	}
	lM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
	if a5 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	g1 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[38])))
	lO = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[102])))
	lP = m.Env.PyDict_SetItem(m, lN, lO, ah)
	a = m.M
	if !(0 <= lP) {
		p = 51
		q = ah
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto g
	}
	g4 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[38])))
	lR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[105])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, a0)
	a = m.M
	if !(0 <= lS) {
		p = 1
		q = a0
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g5 {
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g6
	if g6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto f
aY:
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto f
	}
	l2 = m.G1
	l3 = m.G3
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.Env.PyErr_SetString(m, l4, l2+39361)
	a = m.M
	goto f
a0:
	ho = 0
	goto a1
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, hl, b, c, hm, hn, a8, ch, ho, hp, hq, hr, ci, a9, hs, cj int32
	var ht, hu, hv, hw, ck, aD, cl, hx, Q, cm, hy, cn, hz, hA, t, co int32
	var cp, cq, hB, hC, hD, hE, cr, ba, hF, hG, cs, ct, cu, cv, hH, cw int32
	var bb, hI, cx, hJ, hK, R, cy, cz, hL, hM, cA, cB, bc, hN, cC, hO int32
	var hP, cD, hQ, hR, cE, hS, bd, hT, ap, cF, cG, hU, hV, hW, cH, be int32
	var S, hX, cI, hY, cJ, hZ, h0, T, cK, cL, cM, h1, cN, cO, cP, bf int32
	var cQ, h2, cR, cS, cT, cU, aE, h3, h4, h5, cV, bg, h6, cW, h7, h8 int32
	var n, cX, h9, ia, ib, ic, cY, cZ, c0, c1, c2, U, c3, bh, id, ie int32
	var aq, c4, c5, c6, c7, ig, c8, ih, ii, bi, bj, aF, bk, ij, c9, bl int32
	var ik, da, il, im, o, ad, db, in, io, ip, iq, dc, dd, de, df, ir int32
	var dg, bm, is, dh, it, iu, V, di, dj, iv, iw, dk, bn, ix, dl, iy int32
	var iz, k, bo, dm, dn, iA, iB, W, do, bp, dp, dq, dr, bq, iC, ds int32
	var br, iD, dt, iE, iF, du, dv, dw, dx, iG, bs, F, iH, dy, ar, dz int32
	var aG, dA, iI, dB, aH, bt, iJ, dC, bu, iK, dD, iL, iM, ae, dE, dF int32
	var dG, bv, dH, dI, bw, iN, iO, aI, dJ, dK, iP, G, iQ, H, af, dL int32
	var ag, dM, C, g, dN, iR, iS, I, iT, dO, iU, dP, iV, iW, h, dQ int32
	var dR, iX, iY, iZ, i0, dS, i1, dT, bx, dU, by, bz, dV, dW, bA, dX int32
	var i2, as, dY, bB, bC, dZ, i3, d0, bD, ah, i4, i5, i6, aJ, bE, d1 int32
	var bF, d2, i7, d3, bG, d4, i8, d5, at, bH, i9, aK, d6, d7, ja, jb int32
	var aL, d8, d9, ea, eb, ec, ed, aM, ee, D, ef, eg, jc, eh, bI, ei int32
	var ej, jd, ek, bJ, je, el, jf, jg, p, em, jh, ji, jj, jk, en, eo int32
	var ep, eq, bK, er, jl, es, bL, et, eu, ai, ev, bM, jm, jn, aN, ew int32
	var ex, bN, bO, au, aj, bP, ey, ez, J, jo, jp, jq, jr, js, jt, av int32
	var aO, aP, ju, jv, jw, eA, eB, bQ, eC, eD, eE, aQ, eF, eG, eH, eI int32
	var eJ, aR, eK, eL, eM, aS, jx, eN, aT, aU, eO, eP, eQ, eR, eS, eT int32
	var jy, eU, bR, jz, eV, jA, jB, jC, jD, eW, eX, jE, jF, jG, eY, bS int32
	var jH, eZ, jI, jJ, q, bT, jK, jL, jM, jN, e0, e1, e2, e3, e4, jO int32
	var jP, aV, jQ, e5, bU, jR, e6, jS, jT, X, e7, e8, jU, aw, jV, aW int32
	var jW, e9, jX, jY, ak, bV, fa, fb, ax, ay, jZ, j0, j1, fc, j2, bW int32
	var j3, fd, fe, j4, j5, j6, j7, j8, j9, Y, ka, ff, kb, kc, r, fg int32
	var kd, ke, kf, kg, fh, fi, fj, fk, fl, fm, kh, fn, bX, ki, fo, kj int32
	var kk, u, fp, fq, aX, kl, km, al, fr, fs, ft, fu, kn, ko, fv, fw int32
	var fx, fy, kp, fz, kq, bY, kr, fA, fB, ks, kt, bZ, fC, ku, kv, kw int32
	var fD, aY, fE, fF, fG, kx, ky, kz, fH, b0, kA, fI, kB, kC, l, fJ int32
	var kD, kE, kF, kG, fK, fL, fM, fN, kH, K, aZ, kI, kJ, kK, fO, kL int32
	var b1, kM, fP, fQ, kN, kO, kP, kQ, kR, kS, fR, fS, fT, az, E, kT int32
	var kU, kV, fU, kW, b2, kX, fV, fW, kY, kZ, k0, k1, k2, k3, Z, k4 int32
	var fX, k5, b3, k6, fY, fZ, k7, k8, k9, la, L, lb, f0, lc, f1, ld int32
	var le, aa, f2, f3, f4, lf, f5, f6, f7, lg, f8, b4, lh, f9, li, lj int32
	var ab, lk, ll, ga, gb, lm, gc, b5, ln, gd, lo, lp, s, lq, lr, ls int32
	var lt, ge, gf, gg, gh, gi, gj, lu, gk, b6, lv, gl, lw, lx, v, b7 int32
	var gm, a0, ly, lz, w, gn, gp, gq, lA, lB, lC, lD, gr, gs, gt, gu int32
	var gv, gw, lE, gx, b8, lF, gy, lG, lH, x, gz, gA, a1, lI, lJ, aA int32
	var gB, gC, gD, gE, gF, gG, lK, gH, b9, lL, gI, lM, lN, y, gJ, gK int32
	var a2, lO, lP, aB, gL, gM, gN, gO, gP, gQ, lQ, gR, lR, lS, lT, lU int32
	var gS, ca, lV, gT, lW, lX, N, gU, gV, gW, gX, gY, lY, cb, a3, lZ int32
	var l3, am, cc, l4, gZ, cd, l5, g0, l6, l7, an, a4, l8, l9, ao, g1 int32
	var g2, g3, g4, ce, cf, ma, g5, g6, O, P, aC, z, mb, mc, md, g7 int32
	var me, cg, mf, g8, g9, mg, mh, mi, mj, mk, ml, ac, mm, mn, ha, mo int32
	var mp, d, e, f, a5, hb, hc, A, j, B, a6, hd, he, a7, hf, hg int32
	var hh, hi, mq, hj, mr, hk int32
	_ = jb
	i = 0
	hl = m.G0
	b = hl - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hm {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
		hk = i
	}
a3:
	m.G0 = b + 64
	return hk
J:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hk = mr
	goto a3
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4548(m, l0)
	a = m.M
	goto J
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 == 0 {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hd {
		goto o
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = he
	if he != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a7 == 0 {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hf {
		goto p
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hg
	if hg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto q
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	mq = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if mq == 0 {
		goto n
	}
	hj = m.G1
	Fn4651(m)
	a = m.M
	Fn4538(m, hj+11811, B, hj+1246)
	a = m.M
	goto n
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto r
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	A = d
	j = e
	B = f
	goto b
s:
	aF = bi
	bk = bj
t:
	switch aF {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4525(m, iP)
	a = m.M
	G = 0
	Fn4525(m, G)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4525(m, iQ)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if H == G {
		C = G
		g = G
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
a6:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if ag != 0 {
		goto a7
	}
	C = 0
	g = af
u:
	dN = 126
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[106])))
	I = Fn4652(m, iS)
	a = m.M
	if I == 0 {
		av = l1
		aO = G
		aP = dN
		goto v
	}
	iT = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[107])))
	iU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dP == 0 {
		goto a8
	}
	iV = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, I, dO)
	a = m.M
	h = iV
a9:
	if h != 0 {
		goto ba
	}
	av = l1
	aO = I
	aP = dN
v:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4659(m, av, ju, jv, jw)
	a = m.M
	d = av
	e = aO
	f = aP
	goto a
k:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = m.G5
	if hQ == hR {
		goto K
	}
	cE = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[108])))
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[106])))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bd, hT)
	a = m.M
	if ap == 0 {
		goto bb
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cF {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	S = ap
bd:
	hX = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[107])))
	hY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cJ == 0 {
		goto be
	}
	hZ = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, S, cI)
	a = m.M
	T = hZ
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	if T != 0 {
		goto bg
	}
	d = l1
	e = aD
	f = 94
	goto a
L:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	if cs == cv {
		goto k
	}
	hH = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cx == 0 {
		goto bh
	}
	hJ = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, bb, cw)
	a = m.M
	R = hJ
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if R != 0 {
		goto bj
	}
	A = l1
	j = 0
	B = 91
	goto b
a2:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hF
	if l2 != 0 {
		goto bk
	}
	bi = 2
	bj = ba
	goto s
a1:
	hn = m.G5
	if l2 == hn {
		goto bl
	}
	a8 = 0
	ch = 86
	if l2 == a8 {
		d = l1
		e = a8
		f = ch
		goto a
	}
	ho = m.G1
	hp = m.G10
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+64609)
	a = m.M
	d = l1
	e = a8
	f = ch
	goto a
bl:
	hr = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[110])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hs)+76))
	if cj == 0 {
		goto bm
	}
	ht = m.G31
	hu = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, a9, ci, ht)
	a = m.M
	ck = hu
bn:
	aD = 0
	if aD <= ck {
		goto bo
	}
	d = l1
	e = aD
	f = 87
	goto a
bm:
	hv = m.G31
	hw = m.Env.PyObject_SetAttr(m, a9, ci, hv)
	a = m.M
	ck = hw
	goto bn
bo:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hx = m.G5
	if cl == hx {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		cn = cl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = hy
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	t = m.Env.PyObject_VectorcallMethod(m, hA, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	co = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cq = 90
	if t == 0 {
		d = l1
		e = 0
		f = cq
		goto a
	}
	hB = m.G31
	if t == hB {
		goto O
	}
	hC = m.G30
	if t == hC {
		goto O
	}
	hD = m.G5
	if t != hD {
		goto bq
	}
O:
	hE = m.G31
	cs = base.B2i32(t == hE)
	goto L
bq:
	cr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cr {
		cs = cr
		goto L
	}
	d = l1
	e = 0
	f = cq
	goto a
bk:
	bi = 1
	bj = ba
	goto s
bh:
	hK = m.Env.PyObject_GetAttr(m, bb, cw)
	a = m.M
	R = hK
	goto bi
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		goto P
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	if cz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hL = m.G5
	if R != hL {
		goto k
	}
	hM = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[109])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hN)+76))
	if cC == 0 {
		goto br
	}
	hO = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bc, cA, cB)
	a = m.M
	cD = hO
bs:
	if 0 <= cD {
		goto k
	}
	d = l1
	e = 0
	f = 92
	goto a
br:
	hP = m.Env.PyObject_SetAttr(m, bc, cA, cB)
	a = m.M
	cD = hP
	goto bs
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h4 = m.G5
	if h3 == h4 {
		goto e
	}
	h5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[112])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if cW == 0 {
		goto bt
	}
	h7 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, bg, cV)
	a = m.M
	n = h7
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	cX = 100
	if n == 0 {
		d = l1
		e = aD
		f = cX
		goto a
	}
	h9 = m.G31
	if n == h9 {
		goto Q
	}
	ia = m.G30
	if n == ia {
		goto Q
	}
	ib = m.G5
	if n != ib {
		goto bv
	}
Q:
	ic = m.G31
	c0 = base.B2i32(n == ic)
bw:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto R
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if c0 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c3 + 1
bx:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	aq = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if aq != 0 {
		goto by
	}
	A = l1
	j = bh
	B = 113
	goto b
K:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		aE = cS
		goto l
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	aE = cU
	goto l
T:
	A = l1
	j = cR
	B = 94
	goto b
bb:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto U
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, cG, hV)
	a = m.M
	if hW != 0 {
		goto bz
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	cR = cH
	goto T
U:
	be = Fn4580(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	if be != 0 {
		S = be
		goto bd
	}
	A = l1
	j = 0
	B = 94
	goto b
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
be:
	h0 = m.Env.PyObject_GetAttr(m, S, cI)
	a = m.M
	T = h0
	goto bf
bg:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cN = m.Env.PyObject_IsSubclass(m, h1, T)
	a = m.M
	if cN == -1 {
		cR = cM
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	if cP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	if cN == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cQ {
		aE = bf
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = h2
	goto l
e:
	ig = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < c8 {
		goto bA
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = c8 + 1
bA:
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ii
	bi = 0
	bj = i
	goto s
bt:
	h8 = m.Env.PyObject_GetAttr(m, bg, cV)
	a = m.M
	n = h8
	goto bu
bv:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cZ < cY {
		d = l1
		e = cY
		f = cX
		goto a
	}
	c0 = cZ
	goto bw
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
X:
	jQ = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[109])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e6 == 0 {
		goto bB
	}
	jS = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, bU, e5)
	a = m.M
	X = jS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	if X != 0 {
		goto bD
	}
	d = l1
	e = ad
	f = 144
	goto a
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	if e1 == e4 {
		goto X
	}
	jO = m.G23
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	aV = 0
	Fn4570(m, jP, aV, aV, aV)
	a = m.M
	d = l1
	e = aV
	f = bT
	goto a
aa:
	aF = 2
	bk = aH
	goto t
bE:
	aF = 0
	goto t
bF:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[114])))
	if jF == 0 {
		goto X
	}
	jG = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[115])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if eZ == 0 {
		goto bG
	}
	jI = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, bS, eY)
	a = m.M
	q = jI
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	bT = 142
	if q == 0 {
		d = l1
		e = ad
		f = bT
		goto a
	}
	jK = m.G31
	if q == jK {
		goto ab
	}
	jL = m.G30
	if q == jL {
		goto ab
	}
	jM = m.G5
	if q != jM {
		goto bI
	}
ab:
	jN = m.G31
	e1 = base.B2i32(q == jN)
	goto Y
f:
	jy = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[116])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+76))
	if eV == 0 {
		goto bJ
	}
	jA = m.G5
	jB = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, bR, eU, jA)
	a = m.M
	eW = jB
bK:
	eX = 0
	if eX <= eW {
		goto bE
	}
	d = l1
	e = eX
	f = 140
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto w
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto J
a5:
	Fn4525(m, bk)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	iN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4525(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	iO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4525(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	goto f
a4:
	ij = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[115])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ik = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if da == 0 {
		goto bM
	}
	il = m.T0[da].(func(*base.Module, int32, int32) int32)(m, bl, c9)
	a = m.M
	o = il
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	ad = 0
	db = 120
	if o == ad {
		d = l1
		e = ad
		f = db
		goto a
	}
	in = m.G31
	if o == in {
		goto ac
	}
	io = m.G30
	if o == io {
		goto ac
	}
	ip = m.G5
	if o != ip {
		goto bO
	}
ac:
	iq = m.G31
	dd = base.B2i32(o == iq)
bP:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if dd == 0 {
		goto bF
	}
	ir = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[116])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	is = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dh == 0 {
		goto bQ
	}
	it = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bm, dg)
	a = m.M
	V = it
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	if V != 0 {
		goto bS
	}
	d = l1
	e = ad
	f = 121
	goto a
bM:
	im = m.Env.PyObject_GetAttr(m, bl, c9)
	a = m.M
	o = im
	goto bN
bQ:
	iu = m.Env.PyObject_GetAttr(m, bm, dg)
	a = m.M
	V = iu
	goto bR
bT:
	d = l1
	e = 0
	f = db
	goto a
bO:
	dc = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dc < 0 {
		goto bT
	}
	dd = dc
	goto bP
bS:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iv = m.G5
	if V != iv {
		goto af
	}
	iw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[117])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ix = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dl == 0 {
		goto bU
	}
	iy = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, bn, dk)
	a = m.M
	k = iy
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	bo = 122
	if k != 0 {
		goto bW
	}
	d = l1
	e = 0
	f = bo
	goto a
af:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = iG
bX:
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	if F == 0 {
		goto bY
	}
	iH = m.G5
	if F != iH {
		goto bZ
	}
bY:
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if dy != 0 {
		bs = dy
		goto bX
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	dB = ar
	aH = ar
	bt = ar
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	iJ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[116])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dD == 0 {
		goto b1
	}
	iL = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, bu, dC)
	a = m.M
	ae = iL
b2:
	if ae == 0 {
		goto aa
	}
	dE = Fn4656(m, l0, ae, b+60)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto ag
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dE == 1 {
		goto bL
	}
	if dE != 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dH {
		goto ah
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dI
	if dI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aF = 1
	bk = aH
	goto t
bU:
	iz = m.Env.PyObject_GetAttr(m, bn, dk)
	a = m.M
	k = iz
	goto bV
bW:
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dm + 1
b3:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	W = m.Env.PyObject_VectorcallMethod(m, iB, b, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if do < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
x:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	if W == bq {
		d = l1
		e = bq
		f = bo
		goto a
	}
	iC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[116])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iD)+76))
	if dt == 0 {
		goto b5
	}
	iE = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, br, ds, W)
	a = m.M
	du = iE
b6:
	dv = 0
	if du < dv {
		d = l1
		e = dv
		f = bo
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto af
b4:
	bp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dq = bp
b8:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto x
b7:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		goto x
	}
	dq = dp
	goto b8
b5:
	iF = m.Env.PyObject_SetAttr(m, br, ds, W)
	a = m.M
	du = iF
	goto b6
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dz + 1
b9:
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA + 1
ca:
	iI = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	dB = F
	aH = aG
	bt = iI
	goto b0
b1:
	iM = m.Env.PyObject_GetAttr(m, bu, dC)
	a = m.M
	ae = iM
	goto b2
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		C = ag
		g = af
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM + 1
	C = ag
	g = af
	goto u
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eE
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == eE {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto ak
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eJ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == eJ {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
z:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eM)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eM))) = jx
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aS == eN {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	if aU == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	if aT == 0 {
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto f
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto m
a8:
	iW = m.Env.PyObject_GetAttr(m, I, dO)
	a = m.M
	h = iW
	goto a9
ba:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto al
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if g == h {
		aK = 1
		goto C
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+84))
	if -1 < iY {
		goto D
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iZ&64 == 0 {
		goto D
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < dS {
		goto am
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i1&64 == 0 {
		goto am
	}
	dT = 1
	if g == h {
		as = dT
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bx == 0 {
		goto cc
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= dU {
		goto cd
	}
	dY = 0
ce:
	aK = dY
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto an
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	if H == 0 {
		goto ao
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ja == C {
		goto ao
	}
	jb = m.Env.PyException_SetTraceback(m, H, C)
	a = m.M
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = H
	if aL == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto F
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aK != 0 {
		goto cf
	}
	av = l1
	aO = aM
	aP = 125
	goto v
D:
	i9 = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aK = i9
	goto C
am:
	if dS&67108864 == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bB {
		goto cg
	}
	bH = 0
ap:
	aK = bH
	goto C
g:
	dY = as
	goto ce
cc:
	bA = g
ch:
	if bA == 0 {
		goto ci
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dX != h {
		bA = dX
		goto ch
	}
	as = dT
	goto g
cd:
	by = bx + 16
	bz = dU + -1
cj:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	dW = base.B2i32(dV == h)
	if dV == h {
		as = dW
		goto g
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto cj
	}
	as = dW
	goto g
ci:
	i2 = m.G14
	as = base.B2i32(h == i2)
	goto g
cg:
	bC = h + 16
	dZ = bB
ck:
	i3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if g == i3 {
		goto cl
	}
	d0 = dZ + -1
	if d0 != 0 {
		bC = bC + 4
		dZ = d0
		goto ck
	}
	bD = 0
cm:
	ah = *(*int32)(unsafe.Add(a, uint32(h+16+bD<<2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+84))
	if -1 < i5 {
		goto h
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i6&64 == 0 {
		goto h
	}
	aJ = 1
	if g == ah {
		at = aJ
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bE == 0 {
		goto cn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if d1 < 1 {
		goto h
	}
	bF = bE + 16
	d2 = d1
co:
	i7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if i7 == ah {
		at = aJ
		goto i
	}
	d3 = d2 + -1
	if d3 == 0 {
		goto h
	}
	bF = bF + 4
	d2 = d3
	goto co
cl:
	bH = 1
	goto ap
i:
	bH = at
	goto ap
cp:
	at = 0
	goto i
h:
	d5 = bD + 1
	if d5 != bB {
		bD = d5
		goto cm
	}
	goto cp
cn:
	bG = g
cq:
	if bG == 0 {
		goto cr
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if d4 != ah {
		bG = d4
		goto cq
	}
	at = aJ
	goto i
cr:
	i8 = m.G14
	if ah == i8 {
		at = aJ
		goto i
	}
	goto h
cf:
	ee = m.G1
	Fn4538(m, ee+11782, 125, ee+1246)
	a = m.M
	Fn4653(m, l1, b+56, b+48, b+52)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ef + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		eh = D
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eg + 1
	jc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eh = jc
ct:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ei {
		goto aq
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ej
	if ej != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aq:
	jd = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[112])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	je = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	el = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if el == 0 {
		goto cu
	}
	jf = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bJ, ek)
	a = m.M
	p = jf
cv:
	em = 128
	if p != 0 {
		goto cw
	}
	bN = 0
	bO = em
ar:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	Fn4525(m, bN)
	a = m.M
	Fn4658(m, au, b+20, b+16, b+12)
	a = m.M
	Fn4653(m, au, b+32, b+28, b+24)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
as:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	jo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4659(m, au, jo, jp, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	js = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4565(m, au, jr, js, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	av = au
	aO = J
	aP = bO
	goto v
cu:
	jg = m.Env.PyObject_GetAttr(m, bJ, ek)
	a = m.M
	p = jg
	goto cv
cw:
	jh = m.G31
	if p == jh {
		goto at
	}
	ji = m.G30
	if p == ji {
		goto at
	}
	jj = m.G5
	if p != jj {
		goto cx
	}
at:
	jk = m.G31
	eo = base.B2i32(p == jk)
cy:
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	if eo != 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < er {
		es = bK
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = er + 1
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	es = jl
cz:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
av:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ev {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ev + 1
cA:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aN = m.Env.PyObject_VectorcallMethod(m, jn, b, int32(-2147483647), bM)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aN != 0 {
		goto cb
	}
	bN = bM
	bO = 138
	goto ar
cx:
	en = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if en < 0 {
		bN = p
		bO = em
		goto ar
	}
	eo = en
	goto cy
bJ:
	jC = m.G5
	jD = m.Env.PyObject_SetAttr(m, bR, eU, jC)
	a = m.M
	eW = jD
	goto bK
bG:
	jJ = m.Env.PyObject_GetAttr(m, bS, eY)
	a = m.M
	q = jJ
	goto bH
bI:
	e0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= e0 {
		e1 = e0
		goto Y
	}
	d = l1
	e = 0
	f = bT
	goto a
bB:
	jT = m.Env.PyObject_GetAttr(m, bU, e5)
	a = m.M
	X = jT
	goto bC
bD:
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e7 {
		goto ax
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e8
	if e8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	jU = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if X == jU {
		goto cB
	}
	jW = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[109])))
	if aW == 0 {
		goto cC
	}
	jX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aw, e9)
	a = m.M
	ak = jX
cD:
	if ak == 0 {
		goto H
	}
	bV = 0
	Fn4570(m, ak, bV, bV, bV)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		goto H
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4525(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn4525(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4525(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn4658(m, ax, b+12, b+16, b+20)
	a = m.M
	Fn4653(m, ax, b+36, b+40, b+44)
	a = m.M
	j1 = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < fc {
		goto cE
	}
	j2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j2))) = fc + 1
cE:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j3
	fd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ay:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4659(m, ax, j4, j5, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4565(m, ax, j7, j8, j9)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	d = ax
	e = Y
	f = 146
	goto a
cB:
	ka = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[119])))
	if aW == 0 {
		goto cF
	}
	kb = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aw, ff)
	a = m.M
	r = kb
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	fg = 150
	if r == 0 {
		d = l1
		e = ad
		f = fg
		goto a
	}
	kd = m.G31
	if r == kd {
		goto az
	}
	ke = m.G30
	if r == ke {
		goto az
	}
	kf = m.G5
	if r != kf {
		goto cH
	}
az:
	kg = m.G31
	fj = base.B2i32(r == kg)
cI:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto aA
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	if fj == fm {
		goto c
	}
	kh = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[120])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fo == 0 {
		goto cJ
	}
	kj = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, bX, fn)
	a = m.M
	u = kj
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	fp = 152
	if u != 0 {
		goto cL
	}
	A = l1
	j = 0
	B = fp
	goto b
cC:
	jY = m.Env.PyObject_GetAttr(m, aw, e9)
	a = m.M
	ak = jY
	goto cD
cF:
	kc = m.Env.PyObject_GetAttr(m, aw, ff)
	a = m.M
	r = kc
	goto cG
cH:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fi < fh {
		d = l1
		e = fh
		f = fg
		goto a
	}
	fj = fi
	goto cI
c:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ky = m.G5
	if kx == ky {
		goto aB
	}
	kz = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fI == 0 {
		goto cM
	}
	kB = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, b0, fH)
	a = m.M
	l = kB
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	fJ = 163
	if l == 0 {
		fR = fJ
		goto cO
	}
	kD = m.G31
	if l == kD {
		goto aC
	}
	kE = m.G30
	if l == kE {
		goto aC
	}
	kF = m.G5
	if l != kF {
		goto cP
	}
aC:
	kG = m.G31
	fL = base.B2i32(l == kG)
cQ:
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fM {
		goto aD
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fN
	if fN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if fL != 0 {
		goto aB
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = 0
	Fn4570(m, kH, K, K, K)
	a = m.M
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4525(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	Fn4525(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4525(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	Fn4658(m, aZ, b+44, b+40, b+36)
	a = m.M
	Fn4653(m, aZ, b+20, b+16, b+12)
	a = m.M
	kK = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < fO {
		goto cR
	}
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(kL))) = fO + 1
cR:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kM
	fP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fP {
		goto aE
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fQ
	if fQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aE:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4659(m, aZ, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4565(m, aZ, kQ, kR, kS)
	a = m.M
	fR = 165
cO:
	fS = fR
	fT = 0
cS:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4525(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn4525(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	kU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4525(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn4658(m, az, b+12, b+16, b+20)
	a = m.M
	Fn4653(m, az, b+36, b+40, b+44)
	a = m.M
	kV = m.G5
	fU = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < fU {
		goto cT
	}
	kW = m.G5
	*(*int32)(unsafe.Add(a, uint32(kW))) = fU + 1
cT:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kX
	fV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aF:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4659(m, az, kY, kZ, k0)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4565(m, az, k1, k2, k3)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	d = az
	e = Z
	f = fS
	goto a
cJ:
	kk = m.Env.PyObject_GetAttr(m, bX, fn)
	a = m.M
	u = kk
	goto cK
cL:
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fq + 1
cU:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[122])))
	al = m.Env.PyObject_VectorcallMethod(m, km, b, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	Fn4525(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	if al == ft {
		A = l1
		j = aX
		B = fp
		goto b
	}
	fu = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[123])))
	fv = Fn4662(m, al, ko)
	a = m.M
	if !(fu <= fv) {
		d = l1
		e = fu
		f = 152
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fy
	if fv == fy {
		goto cV
	}
	kp = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < fz {
		goto cW
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(kq))) = fz + 1
cW:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kr
	fA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fA {
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fB
	if fB == 0 {
		fG = bY
		goto aI
	}
	goto c
aI:
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	goto c
cV:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kt = m.G5
	if ks != kt {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ku = m.G5
	if 1073741823 < fC {
		fD = bZ
		aY = ku
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fC + 1
	kv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fD = kv
	aY = kw
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fE {
		goto c
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF
	if fF != 0 {
		goto c
	}
	fG = aY
	goto aI
aB:
	k4 = m.G5
	fX = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < fX {
		goto cY
	}
	k5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k5))) = fX + 1
cY:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k6
	fY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k8 = m.G5
	if k7 == k8 {
		goto j
	}
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[106])))
	L = Fn4652(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if L != 0 {
		goto cZ
	}
	d = l1
	e = 0
	f = 171
	goto a
cM:
	kC = m.Env.PyObject_GetAttr(m, b0, fH)
	a = m.M
	l = kC
	goto cN
cP:
	fK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fK < 0 {
		fS = fJ
		fT = l
		goto cS
	}
	fL = fK
	goto cQ
j:
	lm = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[121])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gd == 0 {
		goto c0
	}
	lo = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, b5, gc)
	a = m.M
	s = lo
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if s != 0 {
		goto c2
	}
	A = l1
	j = 0
	B = 174
	goto b
cZ:
	lb = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[107])))
	lc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if f1 == 0 {
		goto c3
	}
	ld = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, L, f0)
	a = m.M
	aa = ld
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa != 0 {
		goto c5
	}
	A = l1
	j = 0
	B = 171
	goto b
c3:
	le = m.Env.PyObject_GetAttr(m, L, f0)
	a = m.M
	aa = le
	goto c4
c5:
	f2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f2 {
		goto aK
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f4
	lf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f5 = m.Env.PyObject_IsSubclass(m, lf, aa)
	a = m.M
	if f5 == -1 {
		d = l1
		e = f4
		f = 171
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto aL
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	if f5 != 0 {
		goto j
	}
	lg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[121])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if f9 == 0 {
		goto c6
	}
	li = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, b4, f8)
	a = m.M
	ab = li
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab != 0 {
		goto c8
	}
	A = l1
	j = 0
	B = 172
	goto b
c6:
	lj = m.Env.PyObject_GetAttr(m, b4, f8)
	a = m.M
	ab = lj
	goto c7
c8:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ll = Fn4663(m, ab, lk)
	a = m.M
	if ll == -1 {
		d = l1
		e = 0
		f = 172
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ga {
		goto j
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gb
	if gb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
c0:
	lp = m.Env.PyObject_GetAttr(m, b5, gc)
	a = m.M
	s = lp
	goto c1
c2:
	lq = m.G31
	if s == lq {
		goto aM
	}
	lr = m.G30
	if s == lr {
		goto aM
	}
	ls = m.G5
	if s != ls {
		goto c9
	}
aM:
	lt = m.G31
	gg = base.B2i32(s == lt)
da:
	gh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gh {
		goto aN
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gj
	if gg == gj {
		goto db
	}
	lu = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[120])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lv = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gl == 0 {
		goto dc
	}
	lw = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, b6, gk)
	a = m.M
	v = lw
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	b7 = 178
	if v != 0 {
		goto de
	}
	d = l1
	e = 0
	f = b7
	goto a
c9:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ge <= gf {
		gg = gf
		goto da
	}
	d = l1
	e = ge
	f = 174
	goto a
db:
	mm = m.G31
	mn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < ha {
		goto df
	}
	mo = m.G31
	*(*int32)(unsafe.Add(a, uint32(mo))) = ha + 1
df:
	mp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mp
	Fn4525(m, mn)
	a = m.M
	goto n
dc:
	lx = m.Env.PyObject_GetAttr(m, b6, gk)
	a = m.M
	v = lx
	goto dd
de:
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gm + 1
dg:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[124])))
	w = m.Env.PyObject_VectorcallMethod(m, lz, b, int32(-2147483647), a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	Fn4525(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto aO
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gq
	if w == gq {
		d = l1
		e = a0
		f = b7
		goto a
	}
	lA = m.G31
	if w == lA {
		goto aP
	}
	lB = m.G30
	if w == lB {
		goto aP
	}
	lC = m.G5
	if w != lC {
		goto dh
	}
aP:
	lD = m.G31
	gt = base.B2i32(w == lD)
di:
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	if gt == gw {
		goto aR
	}
	lE = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[120])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gy == 0 {
		goto dj
	}
	lG = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, b8, gx)
	a = m.M
	x = lG
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	gz = 179
	if x != 0 {
		goto dl
	}
	d = l1
	e = 0
	f = gz
	goto a
dh:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if gs < gr {
		d = l1
		e = gr
		f = b7
		goto a
	}
	gt = gs
	goto di
aR:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lQ = m.G5
	if gQ == lQ {
		goto I
	}
	gR = 0
	lR = m.G29
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyObject_IsSubclass(m, gQ, lS)
	a = m.M
	switch lT + 1 {
	case 0:
		O = gR
		P = 190
		goto d
	case 1:
		goto I
	default:
	}
	lU = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[121])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lV = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if gT == 0 {
		goto dm
	}
	lW = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, ca, gS)
	a = m.M
	N = lW
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	gU = 191
	if N == 0 {
		O = gR
		P = gU
		goto d
	}
	gV = m.Env.PyObject_Size(m, N)
	a = m.M
	if gV != -1 {
		goto do
	}
	O = N
	P = gU
d:
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	Fn4525(m, z)
	a = m.M
	Fn4525(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	mb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4525(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	mc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4525(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	Fn4658(m, aC, b+44, b+40, b+36)
	a = m.M
	Fn4653(m, aC, b+20, b+16, b+12)
	a = m.M
	md = m.G5
	g7 = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < g7 {
		goto dp
	}
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(me))) = g7 + 1
dp:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mf
	g8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g8 {
		goto aS
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = g9
	if g9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aS:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4659(m, aC, mg, mh, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4565(m, aC, mj, mk, ml)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	d = aC
	e = ac
	f = P
	goto a
dj:
	lH = m.Env.PyObject_GetAttr(m, b8, gx)
	a = m.M
	x = lH
	goto dk
dl:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gA + 1
dq:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[122])))
	aA = m.Env.PyObject_VectorcallMethod(m, lJ, b, int32(-2147483647), a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn4525(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	gB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gB {
		goto aT
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gC
	if gC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gD
	if aA == gD {
		d = l1
		e = a1
		f = gz
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gE {
		goto aU
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gF
	if gF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	lK = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[120])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lL = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gI == gG {
		goto dr
	}
	lM = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, b9, gH)
	a = m.M
	y = lM
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	gJ = 180
	if y != 0 {
		goto dt
	}
	d = l1
	e = 0
	f = gJ
	goto a
dr:
	lN = m.Env.PyObject_GetAttr(m, b9, gH)
	a = m.M
	y = lN
	goto ds
dt:
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gK {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gK + 1
du:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[125])))
	aB = m.Env.PyObject_VectorcallMethod(m, lP, b, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn4525(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	gL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	if aB == gN {
		d = l1
		e = a2
		f = gJ
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gO {
		goto aW
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gP
	if gP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto aR
I:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	lZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[126])))
	am = Fn4652(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	cc = 195
	if am == a3 {
		O = a3
		P = cc
		goto d
	}
	l4 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[121])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if g0 == 0 {
		goto dv
	}
	l6 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, cd, gZ)
	a = m.M
	an = l6
dw:
	if an != 0 {
		goto dx
	}
	O = a3
	P = 197
	goto d
dm:
	lX = m.Env.PyObject_GetAttr(m, ca, gS)
	a = m.M
	N = lX
	goto dn
do:
	gW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gW {
		goto aX
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gY
	if gV != 1 {
		goto I
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = 0
	Fn4570(m, lY, cb, cb, cb)
	a = m.M
	O = gY
	P = 193
	goto d
dv:
	l7 = m.Env.PyObject_GetAttr(m, cd, gZ)
	a = m.M
	an = l7
	goto dw
dx:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn4564(m, am, b+4, -2147483646, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn4525(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aZ:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	if ao == ce {
		O = ce
		P = cc
		goto d
	}
	cf = 0
	ma = m.G5
	Fn4570(m, ao, cf, cf, ma)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g5 {
		goto a0
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g6
	if g6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	O = cf
	P = cc
	goto d
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c7, jd, b, bd, c8, je, jf, c9, x, da, db, dc, jg, jh, dd, de int32
	var df, dg, bX, dh, bY, ji, di, jj, bZ, be, bf, dj, bg, aF, dk, b0 int32
	var b1, r, K, L, jk, jl, dl, jm, b2, dm, b3, dn, b4, do, b5, dp int32
	var dq, jn, jo, jp, dr, ds, jq, aG, jr, js, b6, jt, ju, jv, jw, dt int32
	var G, jx, jy, jz, jA, jB, b7, du, dv, dw, jC, b8, dx, jD, jE, dy int32
	var dz, dA, H, b9, dB, dC, dD, jF, ar, ca, jG, jH, i, dE, dF, dG int32
	var dH, jI, jJ, jK, jL, dI, dJ, N, jM, jN, jO, cb, dK, jP, jQ, cc int32
	var dL, cd, dM, jR, jS, jT, jU, aH, ce, dN, dO, jV, jW, jX, jY, aI int32
	var cf, dP, dQ, jZ, dR, dS, dT, aJ, cg, dU, dV, dW, dX, j0, dY, dZ int32
	var j1, j2, s, l, d0, j3, d1, j4, j5, j6, j7, aK, ch, d2, d3, j8 int32
	var d4, j9, ka, kb, kc, kd, d5, ke, d6, kf, aL, kg, d7, aM, d8, d9 int32
	var ci, ea, eb, d, h, ec, kh, cj, ki, aN, ed, ee, kj, kk, kl, ck int32
	var aO, aP, aQ, ef, eg, ab, km, eh, kn, ei, ko, kp, C, t, ej, ek int32
	var kq, kr, as, aR, el, em, cl, en, eo, O, ac, bh, bi, ep, I, eq int32
	var er, es, et, eu, ks, ev, ew, ad, kt, ex, ey, ku, kv, ez, j, kw int32
	var eA, eB, ae, eC, eD, eE, bj, kx, af, eF, ky, bk, cm, eG, eH, eI int32
	var eJ, aS, at, eK, eL, eM, aT, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var aU, kz, cn, ag, kA, eW, co, eX, cp, eY, kB, P, o, p, eZ, e0 int32
	var kC, cq, kD, aV, e1, e2, kE, kF, kG, e3, cr, kH, kI, e4, e5, ah int32
	var kJ, e6, kK, e7, kL, kM, D, e8, e9, aW, fa, kN, cs, fb, kO, kP int32
	var fc, kQ, ct, fd, kR, kS, fe, kT, kU, bl, cu, ff, fg, fh, fi, fj int32
	var aX, fk, fl, kV, kW, kX, bm, fm, fn, cv, fo, fp, fq, fr, bn, fs int32
	var ft, au, kY, cw, ai, kZ, fu, cx, fv, cy, fw, k0, Q, y, z, fx int32
	var k1, k2, av, aY, fy, fz, cz, fA, fB, v, bo, bp, E, k3, R, fC int32
	var aZ, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, bq, br, fX, fY, fZ, f0, k4, f1, aj, S, k5 int32
	var f2, k6, k7, k8, k9, la, cA, f3, f4, cB, f5, lb, f6, cC, f7, lc int32
	var ld, cD, cE, f8, u, le, cF, ak, lf, f9, cG, ga, cH, gb, lg, bs int32
	var bt, bu, gc, lh, li, J, lj, lk, a0, a1, gd, ge, cI, gf, gg, A int32
	var bv, w, bw, ll, al, gh, bx, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, lm, gt, ln, cJ, gu, gv, cK, gw, gx, cL, gy, gz, gA, gB, am int32
	var gC, gD, gE, gF, T, gG, a2, gH, a3, gI, n, F, gJ, lo, cM, lp int32
	var a4, gK, gL, lq, lr, ls, gM, q, lt, lu, lv, lw, gN, lx, gO, cN int32
	var gP, gQ, cO, gR, ly, gS, cP, gT, lz, a5, gU, cQ, cR, gV, lA, gW int32
	var cS, aw, lB, lC, lD, by, cT, gX, cU, gY, lE, gZ, cV, g0, lF, g1 int32
	var a6, cW, lG, bz, g2, g3, lH, lI, bA, g4, g5, g6, g7, g8, g9, bB int32
	var ha, hb, hc, lJ, hd, lK, cX, he, hf, cY, hg, hh, cZ, hi, hj, lL int32
	var lM, lN, c0, bC, hk, hl, hm, lO, c1, lP, lQ, hn, ho, hp, hq, hr int32
	var hs, lR, ht, lS, hu, lT, lU, lV, hv, lW, lX, lY, lZ, ax, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, bD, hH, hI, hJ, hK, hL, hM int32
	var l5, hN, l6, hO, l7, l8, l9, hP, ma, mb, mc, md, ay, hQ, hR, hS int32
	var me, hT, mf, mg, c2, hU, bE, bF, bG, bH, hV, bI, hW, hX, hY, hZ int32
	var h0, h1, bJ, bK, bL, bM, h2, h3, h4, U, V, W, bN, h5, h6, h7 int32
	var h8, h9, ia, ib, a7, bO, ic, id, bP, ie, ig, ih, az, aA, aB, aC int32
	var mh, ii, mi, mj, mk, ij, ml, mm, mn, mo, B, ik, il, im, in, mp int32
	var mq, mr, ms, mt, c3, io, ip, mu, c4, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, bQ, iz, iA, iB, iC, iD, iE, iF, iG, X, k, an, iH, iI int32
	var mv, mw, aD, aE, iJ, iK, c5, iL, iM, bR, Y, bS, ao, mx, my, ap int32
	var iN, c6, iO, iP, iQ, iR, iS, iT, iU, iV, bT, iW, iX, iY, iZ, i0 int32
	var i1, e, c, f, g, bU, i2, i3, a8, aq, a9, ba, bV, i4, i5, bW int32
	var i6, i7, i8, Z, bb, aa, bc, i9, ja, jb, jc int32
	_ = lI
	c7 = 0
	jd = m.G0
	b = jd - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
aB:
	c8 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c9 = 0
	x = m.Env.PyObject_VectorcallMethod(m, jf, b, int32(-2147483646), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < da {
		goto aC
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	if db != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if x != 0 {
		goto bJ
	}
	a8 = l1
	aq = b
	a9 = c9
	ba = 52
l:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bV == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bW == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	i8 = m.G1
	Fn5925(m, i8+66274, ba, i8+1863)
	a = m.M
	Z = a8
	bb = aq
	aa = a9
	bc = 0
m:
	if aa == 0 {
		goto z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto z
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jb {
		goto A
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jc
	if jc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	m.G0 = bb + 32
	return bc
bI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if bd == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 2
	goto aB
bJ:
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jg = m.G20
	if dc == jg {
		goto bK
	}
	jh = m.G21
	if dc != jh {
		goto bL
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		bg = dd
		aF = dd
		goto B
	}
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	dg = 0
	bZ = df
	be = dg
	bf = dg
bM:
	if 1073741823 < bZ {
		bg = be
		aF = bf
		goto B
	}
	dj = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		bg = be
		aF = bf
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bg = be
	aF = bf
B:
	dk = 4
	b0 = b + dk
	b1 = b | dk
	r = 0
	K = bg
aD:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF != 0 {
		goto bN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if jk != jl {
		goto bO
	}
	if dl <= K {
		goto n
	}
	jm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(jm+K<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dm < 1073741824 {
		b4 = b2
		do = dm
		goto aE
	}
	b5 = b2
aF:
	H = b5
	b9 = K + 1
bP:
	if r == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		ar = H
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dD + 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = jF
bQ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[130])))
	i = m.Env.PyObject_VectorcallMethod(m, jH, b, int32(-2147483647), ca)
	a = m.M
	if ar == ca {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto bR
	}
	e = l1
	c = b
	f = H
	g = 53
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bU == 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i2 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3
	if i3 != 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a8 = e
	aq = c
	a9 = f
	ba = g
	goto l
aG:
	km = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[131])))
	kn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ei == 0 {
		goto bS
	}
	ko = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, ab, eh)
	a = m.M
	C = ko
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	t = 61
	if C == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kr = m.G43
	if kq == kr {
		goto bU
	}
	O = 0
	ac = C
	bh = b0
	bi = -2147483648
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	I = Fn5947(m, ac, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if O == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < es {
		goto aI
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = et
	if et != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eu
	if I == eu {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ks = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[132])))
	ad = m.Env.X_PyType_Lookup(m, ev, ew)
	a = m.M
	if ad == 0 {
		goto bV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kt)+136))
	if ex != 0 {
		goto bW
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		j = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ey + 1
	j = ad
aJ:
	kw = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[133])))
	ae = m.Env.X_PyType_Lookup(m, eA, eB)
	a = m.M
	if ae == 0 {
		goto bX
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+136))
	if eD != 0 {
		goto bY
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = ae
	eF = eC
b0:
	ky = m.G43
	if eF == ky {
		goto b1
	}
	aS = af
	at = 0
	eK = -2147483648
	eL = b0
b2:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aT = Fn5947(m, aS, eL, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	if at == eM {
		goto G
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto G
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR
	if aT == eR {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aL:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto aM
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eV
	if eV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cn = kz
b3:
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ag == 0 {
		goto b4
	}
	kA = m.G5
	if ag != kA {
		goto b5
	}
b4:
	eW = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if eW != 0 {
		cn = eW
		goto b3
	}
	co = 0
	P = co
	o = co
	p = co
b6:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eZ
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[134])))
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[135])))
	kD = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cq, kD)
	a = m.M
	if aV == eZ {
		goto b7
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e1 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ah = aV
b9:
	kJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[136])))
	kK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if e7 == 0 {
		goto ca
	}
	kL = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, ah, e6)
	a = m.M
	D = kL
cb:
	if D == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aO
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aO:
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if aW != 0 {
		goto cc
	}
	fa = 0
	bJ = fa
	bK = D
	bL = fa
	bM = 62
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	U = bJ
	V = bL
	W = bM
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bN == 0 {
		goto I
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h5 {
		goto I
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6
	if h6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h7
	if U == h7 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h8 {
		goto J
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h9
	if h9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if V == 0 {
		a7 = W
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ia {
		a7 = W
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ib
	if ib != 0 {
		a7 = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a7 = W
p:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO == 0 {
		goto K
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ic {
		goto K
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = id
	if id != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bP == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
L:
	ih = m.G1
	Fn5925(m, ih+66274, a7, ih+1863)
	a = m.M
	Fn5976(m, aU, b+20, b+24, b+28)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aC == 0 {
		goto M
	}
	mh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if ii != 0 {
		goto ce
	}
	mi = m.Env.PyObject_Call(m, j, aC, int32(0))
	a = m.M
	B = mi
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	im = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < im {
		goto aR
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = in
	if in != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	if B == 0 {
		goto M
	}
	mp = m.G31
	if B == mp {
		goto aS
	}
	mq = m.G30
	if B == mq {
		goto aS
	}
	mr = m.G5
	if B != mr {
		goto cf
	}
aS:
	ms = m.G31
	c3 = base.B2i32(B == ms)
cg:
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aT
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	if c3 < 0 {
		goto M
	}
	if c3 != 0 {
		goto ch
	}
	mu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5979(m, mu, az, aA, aB)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
M:
	iV = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = P
	if bT == 0 {
		goto N
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iW {
		goto N
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iX
	if iX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	iY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iY {
		goto O
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iZ
	if iZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if o == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i1
	if i1 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
P:
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	if eg != 0 {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = l1
	c = b
	f = aO
	g = aQ
	goto a
bL:
	bX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	dh = 52
	bY = 0
	if bX == bY {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	if di == 0 {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = jj
	be = -1
	bf = di
	goto bM
c:
	ec = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[134])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[135])))
	ki = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cj, ki)
	a = m.M
	if aN == 0 {
		goto ci
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	ab = aN
	goto aG
ck:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ea {
		goto aU
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eb
	if eb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = l1
	h = i
	goto c
n:
	dr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dr {
		goto aV
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ds
	if ds != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[137])))
	jr = m.G5
	if aG != jr {
		goto cl
	}
	js = m.G5
	if l3 != js {
		goto q
	}
	d = l1
	h = r
	goto c
bN:
	dp = m.T0[aF].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if dp != 0 {
		H = dp
		b9 = K
		goto bP
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto n
	}
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn5919(m, dq, jo)
	a = m.M
	if jp != 0 {
		goto cm
	}
	e = l1
	c = b
	f = r
	g = 52
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b4))) = do + 1
	b5 = b4
	goto aF
bO:
	if dl <= K {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L+K<<2+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dn {
		b5 = b3
		goto aF
	}
	b4 = b3
	do = dn
	goto aE
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aW:
	if dw == 0 {
		d = l1
		h = r
		goto c
	}
	jC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[138])))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		dy = b8
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[138])))
	dy = jE
cn:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dz {
		goto aX
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dA
	if dA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aX:
	d = dy
	h = r
	goto c
q:
	dt = 57
	G = m.Env.PyObject_RichCompare(m, l3, aG, int32(3))
	a = m.M
	if G == 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	jx = m.G31
	if G == jx {
		goto aY
	}
	jy = m.G30
	if G == jy {
		goto aY
	}
	jz = m.G5
	if G != jz {
		goto co
	}
aY:
	jA = m.G31
	b7 = base.B2i32(G == jA)
cp:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto aZ
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	if b7 < 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	dw = b7
	goto aW
cl:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jt = m.G35
	if b6 == jt {
		goto q
	}
	ju = m.G36
	if b6 != ju {
		goto cq
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	goto q
cq:
	jv = m.G17
	if b6 != jv {
		goto q
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	jw = m.Env.PyUnicode_Equal(m, l3, aG)
	a = m.M
	dw = base.B2i32(jw == 0)
	goto aW
co:
	jB = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	b7 = jB
	goto cp
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto a0
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	jI = m.G31
	if i == jI {
		goto a1
	}
	jJ = m.G30
	if i == jJ {
		goto a1
	}
	jK = m.G5
	if i != jK {
		goto cr
	}
a1:
	jL = m.G31
	dJ = base.B2i32(i == jL)
cs:
	if dJ == 0 {
		r = i
		K = b9
		goto aD
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G20
	if N != jM {
		goto ct
	}
	jN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jN == 0 {
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(jO)))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dK < 1073741824 {
		cd = cb
		dM = dK
		goto a2
	}
	l = cb
Q:
	d0 = 0
	j3 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[139])))
	if l == d1 {
		aM = d0
		goto r
	}
	j4 = m.G5
	if l != j4 {
		goto cu
	}
	aM = 1
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto a3
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	if aM == 0 {
		r = i
		K = b9
		goto aD
	}
	goto ck
cr:
	dI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto cs
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
b:
	if s != 0 {
		l = s
		goto Q
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
e:
	j2 = Fn5973(m, i, 0)
	a = m.M
	s = j2
	goto b
cv:
	jR = m.G9
	if N != jR {
		goto cw
	}
	jS = m.G9
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	aH = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aH != 0 {
		goto cx
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dM + 1
	l = cd
	goto Q
ct:
	jP = m.G21
	if N != jP {
		goto cv
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jQ == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= dL {
		l = cc
		goto Q
	}
	cd = cc
	dM = dL
	goto a2
cw:
	jV = m.G28
	if N != jV {
		goto cy
	}
	jW = m.G28
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+56))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	aI = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aI != 0 {
		goto cz
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cx:
	ce = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dN {
		s = ce
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dO
	if dO != 0 {
		s = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	s = ce
	goto b
cy:
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+84))
	dR = jZ & 96
	if dR == 32 {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dS == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto R
	}
	aJ = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aJ != 0 {
		goto cA
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cz:
	cf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		s = cf
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		s = cf
		goto b
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	s = cf
	goto b
R:
	dW = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if dW == 0 {
		goto a4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if dX == 0 {
		goto a4
	}
	j0 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	s = j0
	goto b
cA:
	cg = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		s = cg
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		s = cg
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	s = cg
	goto b
a4:
	if dR != 32 {
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dY == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto e
	}
	j1 = Fn5972(m, i, dZ, 0)
	a = m.M
	s = j1
	goto b
cu:
	j5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j6 = m.G17
	if j5 != j6 {
		goto cB
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j7 != 1 {
		goto cC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = aK & 32
	d2 = int32(uint32(aK)>>2) & 7
	if d2 == 1 {
		goto cD
	}
	if d2 != 2 {
		goto cE
	}
	if ch == 0 {
		goto cF
	}
	if aK&64 != 0 {
		goto cG
	}
	d3 = 28
cH:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+d3))))
	aL = j8
s:
	if aL == 35 {
		aM = d0
		goto r
	}
cC:
	aM = 1
	goto r
cB:
	kg = m.Env.PyObject_RichCompare(m, l, d1, int32(3))
	a = m.M
	d7 = Fn5974(m, kg)
	a = m.M
	if d7 < 0 {
		aO = i
		aP = l
		aQ = 54
		goto P
	}
	aM = d7
	goto r
cE:
	if ch == 0 {
		goto cI
	}
	if aK&64 != 0 {
		goto cJ
	}
	d5 = 28
cK:
	d6 = l + d5
cL:
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	aL = kf
	goto s
cF:
	kc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	aL = kd
	goto s
cD:
	if ch == 0 {
		goto cM
	}
	if aK&64 != 0 {
		goto cN
	}
	d4 = 28
cO:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+d4))))
	aL = j9
	goto s
cG:
	d3 = 20
	goto cH
cM:
	ka = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	aL = kb
	goto s
cN:
	d4 = 20
	goto cO
cI:
	ke = *(*int32)(unsafe.Add(a, uint32(l)+28))
	d6 = ke
	goto cL
cJ:
	d5 = 20
	goto cK
ci:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto a5
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, ee, kk)
	a = m.M
	if kl != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = d
	c = b
	f = h
	g = 61
	goto a
a5:
	ck = Fn5924(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	if ck != 0 {
		ab = ck
		goto aG
	}
	e = d
	c = b
	f = h
	g = 61
	goto a
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
bS:
	kp = m.Env.PyObject_GetAttr(m, ab, eh)
	a = m.M
	C = kp
	goto bT
bU:
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = el + 1
cQ:
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < em {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = em + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	cl = 1
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = aR
	ac = as
	bh = b
	bi = cl
	goto E
bW:
	ez = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, ad, I, ev)
	a = m.M
	if ez == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	j = ez
	goto aJ
bV:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, ew)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
d:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mw = m.G43
	if mv == mw {
		goto cT
	}
	bR = -2147483645
	Y = iH
	bS = b1
	ao = l0
S:
	mx = m.G30
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = mx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	my = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[140])))
	if ap == 0 {
		goto cU
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iN + 1
cV:
	c6 = m.Env.PyObject_Vectorcall(m, ao, bS, bR, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c6
	if Y == 0 {
		goto T
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iO {
		goto T
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iP
	if iP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iQ {
		goto a6
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iR
	if iR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iS {
		goto a7
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iT
	if iT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	if c6 != 0 {
		goto cW
	}
cU:
	e = X
	c = k
	f = an
	g = 75
	goto a
a8:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	X = d
	k = b
	an = h
	goto d
a9:
	U = 0
	V = h4
	W = 62
	goto o
aN:
	h4 = 0
	goto a9
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e4 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e5
	if e5 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
bX:
	kH = m.G4
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetObject(m, kI, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto H
bY:
	bj = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	if bj == 0 {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	af = bj
	eF = kx
	goto b0
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eG + 1
cX:
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	eI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eI {
		goto ba
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eJ
	if eJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	aS = bk
	at = cm
	eK = 1
	eL = b
	goto b2
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX + 1
cZ:
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eY {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eY + 1
c0:
	kB = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	P = ag
	o = kB
	p = cp
	goto b6
b7:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto bb
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e2, kF)
	a = m.M
	if kG != 0 {
		goto c1
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	h4 = e3
	goto a9
bb:
	cr = Fn5924(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	if cr != 0 {
		ah = cr
		goto b9
	}
	goto aN
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
ca:
	kM = m.Env.PyObject_GetAttr(m, ah, e6)
	a = m.M
	D = kM
	goto cb
cc:
	kN = m.G87
	cs = *(*int32)(unsafe.Add(a, uint32(kN)))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fb {
		fc = cs
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fb + 1
	kO = m.G87
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	fc = kP
c2:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = fc
	kQ = m.G55
	ct = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fd {
		fe = ct
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fd + 1
	kR = m.G55
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fe = kS
c3:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = fe
	kT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kU = m.G43
	if kT == kU {
		goto c4
	}
	fj = 0
	aX = D
	fk = b0
	fl = -2147483646
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kW
	kX = Fn5947(m, aX, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kX
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bm == 0 {
		goto U
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fm {
		goto U
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn
	if fn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fo {
		goto bc
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fp
	if fp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bd
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bn != 0 {
		goto c6
	}
	a7 = 62
	goto p
c4:
	bl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	cu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ff {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ff + 1
c7:
	fg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fg {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fg + 1
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto be
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	fj = bl
	aX = cu
	fk = b
	fl = 3
	goto c5
c6:
	fs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fs {
		goto bf
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ft
	if ft != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(au)+92))
	cw = kY
c9:
	ai = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ai == 0 {
		goto da
	}
	kZ = m.G5
	if ai != kZ {
		goto db
	}
da:
	fu = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if fu != 0 {
		cw = fu
		goto c9
	}
	cx = 0
	Q = cx
	y = cx
	z = cx
dc:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fx {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx + 1
dd:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k2 = m.G43
	if k1 == k2 {
		goto de
	}
	v = 0
	bo = -2147483645
	bp = b1
	E = l0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if R == 0 {
		goto df
	}
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fC + 1
dg:
	aZ = m.Env.PyObject_Vectorcall(m, E, bp, bo, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	if v == 0 {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto W
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fF {
		goto bg
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fG
	if fG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bh
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	if fI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fJ
	if aZ == fJ {
		goto dh
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto bi
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fM
	if y == fM {
		goto X
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto X
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fO
	if fO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if Q == 0 {
		goto Y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Y
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if p == 0 {
		goto Z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hn {
		goto Z
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ho
	if ho != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto aa
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	lR = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[143])))
	lS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(lS)+64))
	if hu != 0 {
		goto di
	}
	lT = m.Env.PyObject_Call(m, j, ht, int32(0))
	a = m.M
	ax = lT
bj:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto bk
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bk:
	if ax == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		X = d
		k = b
		an = h
		goto d
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = ax
	goto a8
db:
	fv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv + 1
dj:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fw + 1
dk:
	k0 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	Q = ai
	y = cy
	z = k0
	goto dc
de:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fy {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fy + 1
dl:
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fz + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	cz = 4
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fA {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	if fB != 0 {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	v = aY
	bo = cz
	bp = b
	E = av
	goto V
ac:
	hV = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = Q
	if bI == 0 {
		goto ad
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hW {
		goto ad
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hX
	if hX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ad:
	if y == 0 {
		goto ae
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		goto ae
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ
	if hZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	if z == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	if bF == 0 {
		U = bE
		V = bG
		W = bH
		goto o
	}
	bJ = bE
	bK = bF
	bL = bG
	bM = bH
	goto cd
ag:
	hU = 0
	bE = hU
	bF = bq
	bG = hU
	bH = c2
	goto ac
f:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hF
	Fn5978(m, u, bt, bs, bu)
	a = m.M
	Fn5978(m, au, y, Q, z)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = P
	if bD == hF {
		goto ah
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hH {
		goto ah
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hI
	if hI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		goto ai
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	if o == 0 {
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	l5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[143])))
	l6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l6)+64))
	if hO != 0 {
		goto dn
	}
	l7 = m.Env.PyObject_Call(m, j, hN, int32(0))
	a = m.M
	ay = l7
bl:
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hQ {
		goto bm
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hR
	if hR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bm:
	if ay == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	me = m.G5
	if 1073741823 < hS {
		Z = d
		bb = b
		aa = h
		bc = me
		goto m
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	mf = m.G5
	if hT != 0 {
		Z = d
		bb = b
		aa = h
		bc = mf
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	mg = m.G5
	Z = d
	bb = b
	aa = h
	bc = mg
	goto m
bn:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	goto f
bo:
	Fn5978(m, u, bt, bs, bu)
	a = m.M
	bE = hA
	bF = hB
	bG = hC
	bH = hD
	goto ac
u:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if br == bq {
		goto ak
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ak
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ak:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	k4 = m.G58
	f1 = 64
	if f0 == fZ {
		c2 = f1
		goto ag
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k4)))
	if aj == S {
		goto al
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if f2&67108864 == 0 {
		goto do
	}
	k6 = Fn5975(m, aj, S)
	a = m.M
	cD = k6
bp:
	cE = 0
	if cD == cE {
		bE = cE
		bF = bq
		bG = cE
		bH = f1
		goto ac
	}
al:
	f8 = m.G1
	Fn5925(m, f8+66274, 64, f8+1863)
	a = m.M
	Fn5976(m, au, b+28, b+24, b+20)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(u)+92))
	cF = le
dp:
	ak = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ak == 0 {
		goto dq
	}
	lf = m.G5
	if ak != lf {
		goto dr
	}
dq:
	f9 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if f9 != 0 {
		cF = f9
		goto dp
	}
	cG = 0
	bs = cG
	bt = cG
	bu = cG
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gc {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc + 1
dt:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[128])))
	J = m.Env.PyNumber_Add(m, d, li)
	a = m.M
	if J == 0 {
		am = l0
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lk = m.G43
	if lj == lk {
		goto du
	}
	A = l0
	bv = b1
	w = 0
	bw = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ll = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[142])))
	if al == 0 {
		goto dv
	}
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gh + 1
dw:
	bx = m.Env.PyObject_Vectorcall(m, A, bv, bw, al)
	a = m.M
	if w == 0 {
		goto an
	}
	gi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	gk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gk {
		goto bq
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gl
	if gl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gm {
		goto br
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gn
	if gn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto bs
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gq
	if gq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	if bx == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gr {
		goto bt
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gs
	if gs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bt:
	lm = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < gt {
		goto dx
	}
	ln = m.G5
	*(*int32)(unsafe.Add(a, uint32(ln))) = gt + 1
dx:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gu {
		goto bu
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gv
	if gv != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gw = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gw {
		goto bv
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gx
	if gx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gy {
		goto f
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gz
	if gz != 0 {
		goto f
	}
	hE = cL
	goto bn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto u
df:
	if v == 0 {
		goto ao
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto ao
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto u
do:
	k7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto v
	}
	if -1 < f2 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if k9&1073741824 == 0 {
		goto v
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if la&64 == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cA == 0 {
		goto dy
	}
	f3 = 64
	f4 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if f4 < 1 {
		c2 = f3
		goto ag
	}
	cB = cA + 16
	f5 = f4
dz:
	lb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if lb == S {
		goto al
	}
	f6 = f5 + -1
	if f6 == 0 {
		c2 = f3
		goto ag
	}
	cB = cB + 4
	f5 = f6
	goto dz
v:
	ld = m.Env.PyErr_GivenExceptionMatches(m, aj, S)
	a = m.M
	cD = ld
	goto bp
dy:
	cC = aj
dA:
	if cC == 0 {
		goto dB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if f7 != S {
		cC = f7
		goto dA
	}
	goto al
dB:
	lc = m.G14
	cD = base.B2i32(S == lc)
	goto bp
dr:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga + 1
dC:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gb + 1
dD:
	lg = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bs = ak
	bt = cH
	bu = lg
	goto ds
h:
	T = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	if T != 0 {
		goto dE
	}
	gG = 0
	n = gG
	F = gG
ap:
	gJ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[134])))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[144])))
	lp = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cM, lp)
	a = m.M
	if a4 == 0 {
		goto dF
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gK {
		q = a4
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK + 1
	q = a4
bw:
	if n == q {
		bz = 1
		goto w
	}
	lt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+84))
	if -1 < lu {
		goto aq
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lv&64 == 0 {
		goto aq
	}
	lw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lw)+84))
	if -1 < gN {
		goto bx
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if lx&64 == 0 {
		goto bx
	}
	gO = 1
	if n == q {
		a5 = gO
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cN == 0 {
		goto dG
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if gQ < 1 {
		a5 = gP
		goto i
	}
	cO = cN + 16
	gR = gQ
dH:
	ly = *(*int32)(unsafe.Add(a, uint32(cO)))
	if ly == q {
		goto dI
	}
	gS = gR + -1
	if gS == 0 {
		a5 = gP
		goto i
	}
	cO = cO + 4
	gR = gS
	goto dH
g:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto by
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
by:
	if J == 0 {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gE {
		goto h
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	if gF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
du:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
dJ:
	ge = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ge {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ge + 1
dK:
	cI = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gf {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gg
	if gg != 0 {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	A = a0
	bv = b
	w = a1
	bw = cI
	goto am
dv:
	if w == 0 {
		am = A
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		am = A
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		am = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	am = A
	goto g
dE:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gH + 1
dL:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if a3 == 0 {
		n = a2
		F = 0
		goto ap
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gI {
		n = a2
		F = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gI + 1
	n = a2
	F = a3
	goto ap
dF:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto dM
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gL, lr)
	a = m.M
	if ls == 0 {
		goto dN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	gM = Fn5924(m, cM)
	a = m.M
	if gM != 0 {
		q = gM
		goto bw
	}
dN:
	hA = T
	hB = n
	hC = F
	hD = 69
	goto bo
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto bz
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if T == 0 {
		goto bA
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if lH == F {
		goto bA
	}
	lI = m.Env.PyException_SetTraceback(m, T, F)
	a = m.M
bA:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = T
	if bA == 0 {
		goto ar
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g4 {
		goto ar
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g5
	if g5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ar:
	if n == 0 {
		goto as
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g6 {
		goto as
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	if g7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if F == 0 {
		goto at
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g8 {
		goto at
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g9
	if g9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if bz == 0 {
		goto dO
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+88))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = ha
	if bB == ha {
		goto au
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto au
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	lJ = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < hd {
		goto dP
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = hd + 1
dP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto bB
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf
	if hf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hi {
		goto f
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hj
	if hj == 0 {
		hE = cZ
		goto bn
	}
	goto f
aq:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, q)
	a = m.M
	bz = lG
	goto w
bx:
	if gN&67108864 == 0 {
		goto aq
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= cQ {
		goto dQ
	}
	cW = 0
bD:
	bz = cW
	goto w
bE:
	bz = gU
	goto w
i:
	gU = a5
	goto bE
dG:
	cP = n
dR:
	if cP == 0 {
		goto dS
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gT != q {
		cP = gT
		goto dR
	}
	a5 = gO
	goto i
dI:
	gU = 1
	goto bE
dS:
	lz = m.G14
	a5 = base.B2i32(q == lz)
	goto i
dQ:
	cR = q + 16
	gV = cQ
dT:
	lA = *(*int32)(unsafe.Add(a, uint32(cR)))
	if n == lA {
		goto dU
	}
	gW = gV + -1
	if gW != 0 {
		cR = cR + 4
		gV = gW
		goto dT
	}
	cS = 0
dV:
	aw = *(*int32)(unsafe.Add(a, uint32(q+16+cS<<2)))
	lB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+84))
	if -1 < lC {
		goto j
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if lD&64 == 0 {
		goto j
	}
	by = 1
	if n == aw {
		a6 = by
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cT == 0 {
		goto dW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if gX < 1 {
		goto j
	}
	cU = cT + 16
	gY = gX
dX:
	lE = *(*int32)(unsafe.Add(a, uint32(cU)))
	if lE == aw {
		a6 = by
		goto k
	}
	gZ = gY + -1
	if gZ == 0 {
		goto j
	}
	cU = cU + 4
	gY = gZ
	goto dX
dU:
	cW = 1
	goto bD
k:
	cW = a6
	goto bD
dY:
	a6 = 0
	goto k
j:
	g1 = cS + 1
	if g1 != cQ {
		cS = g1
		goto dV
	}
	goto dY
dW:
	cV = n
dZ:
	if cV == 0 {
		goto d0
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if g0 != aw {
		cV = g0
		goto dZ
	}
	a6 = by
	goto k
d0:
	lF = m.G14
	if aw == lF {
		a6 = by
		goto k
	}
	goto j
dO:
	lL = m.G58
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = Fn5977(m, u, lM)
	a = m.M
	if lN == 0 {
		c0 = 0
		hA = c0
		hB = c0
		hC = c0
		hD = 67
		goto bo
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = hk
	if bC == hk {
		goto av
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto av
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
av:
	Fn5978(m, u, bt, bs, bu)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5910(m, lO)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	lP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5910(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5910(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	Fn5978(m, au, y, Q, z)
	a = m.M
	goto t
di:
	lU = m.G1
	lV = m.Env.Py_EnterRecursiveCall(m, lU+15237)
	a = m.M
	if lV != 0 {
		goto bF
	}
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, j, ht, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hv != 0 {
		ax = hv
		goto bj
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto bF
	}
	lX = m.G1
	lY = m.G12
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.Env.PyErr_SetString(m, lZ, lX+46857)
	a = m.M
bF:
	ax = 0
	goto bj
dn:
	l8 = m.G1
	l9 = m.Env.Py_EnterRecursiveCall(m, l8+15237)
	a = m.M
	if l9 != 0 {
		goto bG
	}
	hP = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, j, hN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hP != 0 {
		ay = hP
		goto bl
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		goto bG
	}
	mb = m.G1
	mc = m.G12
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.Env.PyErr_SetString(m, md, mb+46857)
	a = m.M
bG:
	ay = 0
	goto bl
ce:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+15237)
	a = m.M
	if mk != 0 {
		goto bH
	}
	ij = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, j, aC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ij != 0 {
		B = ij
		goto aP
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto bH
	}
	mm = m.G1
	mn = m.G12
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+46857)
	a = m.M
bH:
	B = 0
	goto aP
cf:
	mt = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	c3 = mt
	goto cg
ch:
	if az == 0 {
		goto aw
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = is
	if aA == is {
		goto ax
	}
	it = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < it {
		goto ax
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iu
	if iu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iv
	if aB == iv {
		goto ay
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = P
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iz
	if bQ == iz {
		goto az
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iA {
		goto az
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iB
	if iB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
az:
	if p == 0 {
		goto aA
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	if o == 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		X = d
		k = b
		an = h
		goto d
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = o
	goto a8
cT:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ + 1
d1:
	iK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	c5 = 4
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iL {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM
	if iM != 0 {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	bR = c5
	Y = aD
	bS = k
	ao = aE
	goto S
cW:
	iU = 0
	Fn5910(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = iU
	Z = X
	bb = k
	aa = an
	bc = c6
	goto m
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, iN, b, iO, bT, bU, c0, bV, iP, iQ, ae, bf, iR, iS, iT, bg int32
	var c1, an, aF, c2, c3, iU, bW, iV, aG, c4, bh, iW, iX, iY, c5, c6 int32
	var c7, iZ, i0, i1, c8, bX, c9, R, i2, i3, bi, bY, da, db, dc, dd int32
	var ao, aH, de, df, dg, c, dh, di, dj, dk, dl, bZ, b0, aI, dm, d int32
	var e, i4, i5, i6, i7, dn, do, dp, bj, i, dq, i8, dr, i9, ja, jb int32
	var jc, aJ, b1, ds, dt, jd, du, je, jf, jg, jh, ji, dv, jj, dw, jk int32
	var aK, dx, jl, dy, bk, dz, dA, dB, jm, dC, jn, dD, jo, jp, t, dE int32
	var jq, b2, jr, aL, dF, dG, js, jt, ju, dH, G, jv, dI, jw, dJ, jx int32
	var jy, B, dK, dL, dM, jz, jA, bl, b3, dN, dO, dP, dQ, ap, aM, dR int32
	var dS, jB, jC, C, dT, dU, dV, dW, b4, jD, jE, dX, bm, dY, jF, dZ int32
	var jG, jH, jI, b5, bn, d0, d1, d2, d3, d4, d5, d6, jJ, b6, jK, aN int32
	var d7, d8, jL, jM, jN, b7, b8, S, jO, b9, af, jP, d9, ca, ea, cb int32
	var eb, jQ, ag, u, v, ec, ed, jR, cc, jS, aO, ee, ef, jT, jU, jV int32
	var eg, cd, eh, T, jW, jX, bo, bp, ei, ej, ek, el, em, aP, aq, en int32
	var n, eo, ep, eq, er, aQ, U, es, jY, jZ, et, eu, bq, ev, j0, ew int32
	var ce, ex, ey, aR, j1, j2, j3, j4, cf, ez, eA, j5, j6, j7, aS, eB int32
	var cg, eC, ch, eD, eE, y, eF, eG, ci, j8, cj, ar, eH, eI, eJ, eK int32
	var eL, j9, eM, eN, ka, kb, kc, kd, ke, eO, eP, w, eQ, eR, aT, eS int32
	var eT, kf, kg, eU, br, eV, kh, eW, ki, kj, kk, ck, bs, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, f, x, z, j, bt, e6, e7, e8, e9, bu int32
	var fa, fb, bv, fc, fd, V, cl, fe, as, ff, at, fg, H, g, fh, kl int32
	var cm, km, aU, fi, fj, kn, ko, kp, fk, I, kq, fl, kr, fm, ks, kt int32
	var k, fn, fo, ku, kv, kw, kx, fp, ky, fq, cn, fr, co, cp, fs, ft int32
	var cq, fu, kz, aV, fv, cr, cs, fw, kA, fx, ct, au, kB, kC, kD, bw int32
	var cu, fy, cv, fz, kE, fA, cw, fB, kF, fC, aW, cx, kG, bx, fD, fE int32
	var kH, kI, by, fF, fG, fH, fI, fJ, fK, aX, fL, J, fM, fN, kJ, cy int32
	var kK, aY, fO, fP, kL, kM, kN, fQ, K, kO, kP, cz, cA, fR, fS, fT int32
	var fU, aZ, fV, av, fW, ah, fX, fY, fZ, f0, cB, f1, f2, f3, kQ, cC int32
	var kR, a0, f4, f5, kS, kT, kU, f6, L, kV, kW, cD, cE, f7, f8, f9 int32
	var ga, a1, gb, aw, gc, D, gd, ge, gf, gg, a2, gh, kX, kY, gi, bz int32
	var gj, kZ, gk, k0, k1, k2, gl, bA, gm, gn, gp, gq, gr, gs, k3, gt int32
	var k4, gu, k5, k6, h, gv, k7, cF, k8, a3, gw, gx, k9, la, lb, gy int32
	var N, lc, gz, ld, gA, le, lf, A, bB, gB, gC, lg, ax, gD, lh, li int32
	var cG, W, gE, gF, gG, lj, lk, gH, ll, lm, ln, lo, lp, lq, cH, cI int32
	var gI, gJ, gK, gL, gM, a4, ay, gN, E, gO, gP, gQ, gR, gS, gT, cJ int32
	var lr, ls, gU, bC, gV, lt, gW, lu, lv, lw, gX, bD, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, cK, g7, g8, cL, g9, ha, hb, bE, hc, hd, he int32
	var bF, hf, hg, hh, hi, hj, hk, hl, az, aA, hm, hn, ho, cM, cN, cO int32
	var X, Y, Z, aa, ab, hp, cP, a5, a6, a7, hq, hr, a8, a9, bG, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, O, cQ, lx, hB, hC, cR, hD, ba int32
	var hE, cS, hF, bb, bc, hG, hH, hI, hJ, bH, hK, hL, hM, hN, hO, hP int32
	var aB, bI, bJ, ly, lz, bK, hQ, hR, hS, hT, hU, hV, bL, ai, aj, ak int32
	var hW, bM, hX, hY, hZ, h0, bd, h1, h2, al, lA, h3, lB, h4, lC, lD int32
	var h5, cT, lE, lF, lG, lH, h6, h7, cU, P, h8, h9, lI, lJ, ia, bN int32
	var ib, lK, ic, lL, lM, lN, cV, bO, id, ie, ig, ih, ii, ij, ik, il int32
	var lO, lP, lQ, lR, lS, im, lT, lU, cW, in, io, ip, iq, ir, o, p int32
	var q, l, r, s, bP, is, it, iu, iv, ac, Q, F, am, ad, bQ, iw int32
	var ix, iy, iz, bR, iA, iB, iC, lV, cX, iD, iE, cY, iF, iG, aC, aD int32
	var aE, iH, iI, iJ, iK, bS, iL, iM, be int32
	var lW int64
	_, _, _, _, _, _, _, _, _ = iT, iY, j4, j7, kc, kI, lo, lz, lS
	cZ = 0
	iN = m.G0
	b = iN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	iO = m.G1
	lW = *(*int64)(unsafe.Add(a, uint32(iO)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lW
	if l3 == cZ {
		goto aq
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto aq
	}
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 24260
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 98896
	iW = m.G10
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bh+98279, b+80)
	a = m.M
e:
	c9 = m.G1
	Fn7966(m, c9+24233, 2198, c9+1698)
	a = m.M
	be = 0
j:
	m.G0 = b + 176
	return be
s:
	if aE == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aD == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		be = aC
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		be = aC
		goto j
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		be = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	be = aC
	goto j
as:
	if 1073741823 < cX {
		goto at
	}
	iG = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iG
	if iG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
at:
	aC = iD
	aD = iE
	aE = iF
	goto s
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bQ == 0 {
		goto v
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto v
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	iy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iy {
		goto w
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iz
	if iz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto x
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iA {
		goto x
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iB
	if iB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
x:
	iC = m.G1
	Fn7966(m, iC+24233, am, iC+1698)
	a = m.M
	if Q != 0 {
		goto bF
	}
	aC = 0
	aD = ac
	aE = ad
	goto s
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	ac = p
	Q = q
	F = o
	am = r
	ad = s
	goto d
bG:
	aI = b + 172
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	d = an
	e = dm
f:
	i4 = m.G31
	if d == i4 {
		goto au
	}
	i5 = m.G30
	if d == i5 {
		goto au
	}
	i6 = m.G5
	if d != i6 {
		goto bH
	}
au:
	i7 = m.G31
	dp = base.B2i32(d == i7)
bI:
	if dp != 0 {
		goto bJ
	}
	az = d
	aA = e
k:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if hm <= 1073741823 {
		goto bK
	}
	aC = c
	aD = az
	aE = aA
	goto s
A:
	b0 = 0
	o = bZ
	p = an
	q = b0
	l = b0
	r = 2202
	s = b0
	goto a
av:
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i3 = m.G43
	if i2 == i3 {
		goto bL
	}
	ao = 0
	aH = R
	de = b + 172
	df = -2147483648
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	c = Fn7958(m, aH, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if ao == dg {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if c != 0 {
		goto bG
	}
	bZ = dl
	goto A
bN:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto ax
	}
	iZ = m.G11
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, c7, i0)
	a = m.M
	if i1 != 0 {
		goto bO
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	bZ = c8
	goto A
bP:
	if ae == 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
C:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c2 + 1
bQ:
	c3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[146])))
	bW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[147])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if aG == 0 {
		goto bN
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	R = aG
	goto av
aq:
	if l2 != 1 {
		goto bE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c1 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	an = bg
	goto C
ar:
	bV = 0
	iP = m.G1
	iQ = Fn8112(m, l3, l1+l2<<2, b+168, bV, b+140, l2, bT, iP+24260, bV)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iQ < bV {
		goto bP
	}
	if l2 != 0 {
		an = ae
		goto C
	}
	if ae != 0 {
		an = ae
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf + 24260
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf + 98896
	iR = m.G10
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, bf+98279, b+112)
	a = m.M
	goto e
bD:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	goto ar
ax:
	bX = Fn7969(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	if bX != 0 {
		R = bX
		goto av
	}
	bZ = 0
	goto A
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bL:
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = da + 1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = db + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ao = bY
	aH = bi
	de = b + 168
	df = 1
	goto bM
az:
	ir = 0
	o = ir
	p = d
	q = c
	l = ir
	r = 2208
	s = e
	goto a
aA:
	o = iq
	p = d
	q = c
	l = 0
	r = 2207
	s = e
	goto a
bW:
	o = ip
	p = d
	q = c
	l = 0
	r = 2209
	s = e
	goto a
bH:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dn <= do {
		dp = do
		goto bI
	}
	o = dn
	p = d
	q = c
	l = 0
	r = 2203
	s = e
	goto a
aB:
	lA = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[148])))
	lB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(lB)+64))
	if h4 == 0 {
		goto bX
	}
	lC = m.G1
	lD = m.Env.Py_EnterRecursiveCall(m, lC+15237)
	a = m.M
	if lD != 0 {
		goto D
	}
	h5 = 0
	cT = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, al, h3, h5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cT == h5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	P = cT
bZ:
	h8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h8 {
		goto aC
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h9
	if h9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lJ = m.G20
	if lI != lJ {
		goto b0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= bN {
		goto aD
	}
	if bN <= ia>>1 {
		goto aD
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lK+bN<<2))) = P
l:
	ig = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ig {
		goto aE
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ih
	if ih != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+56))
	if ik == ii {
		goto b2
	}
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if il != 0 {
		goto b3
	}
b2:
	lO = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = m.G1
	lQ = m.G10
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+67404, b+64)
	a = m.M
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	ac = d
	Q = c
	F = im
	am = 2211
	ad = e
	goto d
m:
	hW = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ag
	if bM == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bd = 0
	if v == bd {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h1 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h2
	if h2 != 0 {
		o = bd
		p = f
		q = c
		l = ai
		r = aj
		s = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = bd
	p = f
	q = c
	l = ai
	r = aj
	s = ak
	goto a
aF:
	ai = 0
	aj = 2216
	ak = j
	goto m
aG:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	if a5 == bG {
		goto G
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hs {
		goto G
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ht
	if ht != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	if a8 == 0 {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hu {
		goto H
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hv
	if hv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if a7 == 0 {
		goto I
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto I
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if a6 == 0 {
		goto J
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hy {
		goto J
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hz
	if hz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	hA = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	O = *(*int32)(unsafe.Add(a, uint32(hA)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(hA))) = cQ
	if O == cQ {
		goto b4
	}
	lx = m.G5
	if O != lx {
		goto b5
	}
b4:
	if O == 0 {
		goto K
	}
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hB {
		goto K
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hC
	if hC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	hF = 0
	bb = hF
	bc = hF
	hG = cQ
b6:
	Fn8126(m, a9, b+152, b+148, b+144)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hH {
		goto aH
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hI
	if hI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hG
	if bH == 0 {
		goto L
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto L
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hM {
		goto M
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hN
	if hN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bb == 0 {
		goto N
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hO {
		goto N
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hP
	if hP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
N:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == 0 {
		goto aI
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if ly == aB {
		goto aI
	}
	lz = m.Env.PyException_SetTraceback(m, bJ, aB)
	a = m.M
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bJ
	if bK == 0 {
		goto O
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto O
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hS {
		goto P
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hT
	if hT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hU {
		goto Q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV
	if hV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	ai = bL
	aj = hq
	ak = hr
	goto m
aJ:
	cP = 0
	a5 = cP
	a6 = cP
	a7 = cP
	hq = 2217
	hr = j
	a8 = hp
	goto aG
aK:
	hp = 0
	goto aJ
c:
	a5 = X
	a6 = Y
	a7 = Z
	hq = aa
	hr = ah
	a8 = ab
	goto aG
R:
	cO = 0
	X = cO
	Y = cO
	Z = cO
	aa = cM
	ab = cN
	goto c
aL:
	cM = 2218
	cN = cB
	goto R
aM:
	ho = 0
	X = ho
	Y = h
	Z = ho
	aa = 2220
	ab = a2
	goto c
bJ:
	bj = 0
	i = Fn8133(m, d, bj, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	if i == 0 {
		ac = d
		Q = c
		F = bj
		am = 2204
		ad = e
		goto d
	}
	dq = 1
	i8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[149])))
	if i == dr {
		bk = dq
		goto S
	}
	i9 = m.G5
	if i == i9 {
		goto aN
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = m.G17
	if ja != jb {
		goto b7
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jc != 1 {
		goto aN
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = aJ & 32
	ds = int32(uint32(aJ)>>2) & 7
	if ds == 1 {
		goto b8
	}
	if ds != 2 {
		goto b9
	}
	if b1 == 0 {
		goto ca
	}
	if aJ&64 != 0 {
		goto cb
	}
	dt = 28
cc:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(i+dt))))
	aK = jd
n:
	if aK == 44 {
		bk = dq
		goto S
	}
aN:
	bk = 0
S:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto aO
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	if bk == dB {
		goto cd
	}
	jm = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[150])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if dD == 0 {
		goto ce
	}
	jo = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	t = jo
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	if t != 0 {
		goto cg
	}
	ac = d
	Q = c
	F = bj
	am = 2207
	ad = e
	goto d
b7:
	dx = 0
	jl = m.Env.PyObject_RichCompare(m, i, dr, int32(2))
	a = m.M
	dy = Fn8148(m, jl)
	a = m.M
	if dx <= dy {
		bk = dy
		goto S
	}
	o = dx
	p = d
	q = c
	l = 0
	r = 2204
	s = e
	goto a
b9:
	if b1 == 0 {
		goto ch
	}
	if aJ&64 != 0 {
		goto ci
	}
	dv = 28
cj:
	dw = i + dv
ck:
	jk = *(*int32)(unsafe.Add(a, uint32(dw)))
	aK = jk
	goto n
ca:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto n
b8:
	if b1 == 0 {
		goto cl
	}
	if aJ&64 != 0 {
		goto cm
	}
	du = 28
cn:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i+du))))
	aK = je
	goto n
cb:
	dt = 20
	goto cc
cl:
	jf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	aK = jg
	goto n
cm:
	du = 20
	goto cn
ch:
	jj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dw = jj
	goto ck
ci:
	dv = 20
	goto cj
cd:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(S)+92))
	b9 = jO
co:
	af = *(*int32)(unsafe.Add(a, uint32(b9)))
	if af == 0 {
		goto cp
	}
	jP = m.G5
	if af != jP {
		goto cq
	}
cp:
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if d9 != 0 {
		b9 = d9
		goto co
	}
	ca = 0
	ag = ca
	u = ca
	v = ca
cr:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	ed = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[146])))
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[151])))
	jS = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cc, jS)
	a = m.M
	if aO == ec {
		goto cs
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	T = aO
cu:
	jW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jX = m.G43
	if jW == jX {
		goto cv
	}
	em = -2147483647
	aP = T
	aq = 0
	en = aI
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	n = Fn7958(m, aP, en, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if aq == 0 {
		goto T
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eo {
		goto T
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ep
	if ep != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto aP
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	U = 2214
	if n == aQ {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G21
	if es == jY {
		goto cx
	}
	jZ = m.G20
	if es != jZ {
		goto cy
	}
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if et != 2 {
		aR = et
		goto aQ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		ew = eu
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ev + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ew = j0
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ex {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ex + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	ch = bq
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aS
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w = ch
U:
	if e == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aT
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = m.G20
	if kf != kg {
		goto cB
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eU <= br {
		goto aU
	}
	if br <= eU>>1 {
		goto aU
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eV + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br + 1
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kh+br<<2))) = w
o:
	if u == 0 {
		goto W
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if ag == 0 {
		goto X
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e1 {
		goto X
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e2
	if e2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if v == 0 {
		d = aT
		e = w
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		d = aT
		e = w
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		d = aT
		e = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = aT
	e = w
	goto f
ce:
	jp = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	t = jp
	goto cf
cg:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[146])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[152])))
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jq, b2, jr)
	a = m.M
	if aL == 0 {
		goto cD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		G = aL
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF + 1
	G = aL
aV:
	jv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[153])))
	jw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if dJ == 0 {
		goto cE
	}
	jx = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, G, dI)
	a = m.M
	B = jx
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	dK = 2208
	if B != 0 {
		goto cG
	}
	o = G
	p = d
	q = c
	l = 0
	r = dK
	s = e
	goto a
cD:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cH
	}
	js = m.G11
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, dG, jt)
	a = m.M
	if ju == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	dH = Fn7969(m, b2)
	a = m.M
	if dH == 0 {
		goto az
	}
	G = dH
	goto aV
cE:
	jy = m.Env.PyObject_GetAttr(m, G, dI)
	a = m.M
	B = jy
	goto cF
cG:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto aW
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jA = m.G43
	if jz == jA {
		goto cI
	}
	ap = 0
	aM = B
	dR = -2147483647
	dS = aI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jC
	C = Fn7958(m, aM, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	if ap == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dV {
		goto aX
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW
	if dW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	if C != 0 {
		goto cK
	}
	o = 0
	p = d
	q = c
	l = b4
	r = dK
	s = e
	goto a
cI:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dN + 1
cL:
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dO + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto aY
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aY:
	ap = b3
	aM = bl
	dR = 2
	dS = b + 168
	goto cJ
cK:
	jD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jE = m.G20
	if jD != jE {
		goto cN
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dX <= bm {
		goto aZ
	}
	if bm <= dX>>1 {
		goto aZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	jF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+bm<<2))) = C
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto a0
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d4 {
		goto a1
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a1:
	d6 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[146])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[155])))
	jK = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, b6, jK)
	a = m.M
	if aN == 0 {
		goto cP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	al = aN
	goto aB
cN:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	b5 = 0
	bn = m.Env.PyObject_VectorcallMethod(m, jI, b+168, int32(-2147483646), b5)
	a = m.M
	if bn == b5 {
		iq = b5
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto p
aZ:
	dZ = 0
	jG = m.Env.PyList_Append(m, t, C)
	a = m.M
	if dZ <= jG {
		goto p
	}
	iq = dZ
	goto aA
cP:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto a2
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, d8, jM)
	a = m.M
	if jN != 0 {
		goto cR
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	o = b7
	p = d
	q = c
	l = b7
	r = 2210
	s = e
	goto a
a2:
	b8 = Fn7969(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	if b8 != 0 {
		al = b8
		goto aB
	}
	o = 0
	p = d
	q = c
	l = b4
	r = 2210
	s = e
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cq:
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ea + 1
cS:
	cb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eb + 1
cT:
	jQ = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = af
	u = cb
	v = jQ
	goto cr
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bu == 0 {
		goto ab
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto ab
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == 0 {
		goto ac
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fc {
		goto ac
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if fd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	V = *(*int32)(unsafe.Add(a, uint32(S)+88))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	if V != 0 {
		goto cU
	}
	fe = 0
	H = fe
	g = fe
ad:
	fh = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[146])))
	cm = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[152])))
	km = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cm, km)
	a = m.M
	if aU == 0 {
		goto cV
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		I = aU
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fi + 1
	I = aU
a3:
	kq = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[157])))
	kr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fm == 0 {
		goto cW
	}
	ks = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, I, fl)
	a = m.M
	k = ks
cX:
	if k != 0 {
		goto cY
	}
	ai = I
	aj = 2216
	ak = j
	goto m
cs:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto a4
	}
	jT = m.G11
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ef, jU)
	a = m.M
	if jV != 0 {
		goto cZ
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eg
	eh = eg
c0:
	f = d
	x = eh
	z = 2214
	j = e
	goto b
a4:
	cd = Fn7969(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	if cd != 0 {
		T = cd
		goto cu
	}
	eh = 0
	goto c0
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cv:
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ei {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ei + 1
c1:
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto a5
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a5:
	em = 2
	aP = bp
	aq = bo
	en = b + 168
	goto cw
cy:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		f = d
		x = aQ
		z = U
		j = e
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		goto a6
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a6:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	ar = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	if ar == ci {
		eI = ci
		goto c3
	}
	eH = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	if eH != 0 {
		goto c4
	}
	eI = 1
c3:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto a7
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	eL = 0
	j9 = Fn8220(m)
	a = m.M
	if j9 != 0 {
		f = d
		x = eL
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eM = m.G1
	if ar != 0 {
		goto c5
	}
	eN = 24710
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	ka = m.G25
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, eM+49421, b+48)
	a = m.M
	f = d
	x = eL
	z = U
	j = e
	goto b
c7:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB + 1
c8:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	eC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eC {
		ch = aS
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eC + 1
	ch = aS
	goto aR
aQ:
	if aR < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+98363, b+16)
	a = m.M
	f = d
	x = aQ
	z = U
	j = e
	goto b
cx:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ey == 2 {
		goto c7
	}
	aR = ey
	goto aQ
c9:
	cf = 0
	if aR < cf {
		f = d
		x = cf
		z = U
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	ez = m.G1
	if aR == 1 {
		goto da
	}
	eA = 24710
db:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, ez+49421, b+32)
	a = m.M
	f = d
	x = cf
	z = U
	j = e
	goto b
da:
	eA = 98896
	goto db
c4:
	kd = m.T0[cj].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ke = Fn8223(m, kd, 2)
	a = m.M
	if 0 <= ke {
		goto dc
	}
	f = d
	x = y
	z = U
	j = e
	goto b
c5:
	eN = 98896
	goto c6
dc:
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eO {
		w = ar
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eP
	if eP != 0 {
		w = ar
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = ar
	goto U
a8:
	f = aT
	x = e5
	z = 2215
	j = w
	goto b
cB:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	ck = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kk, b+168, int32(-2147483646), ck)
	a = m.M
	if bs == ck {
		e5 = ck
		goto a8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
aU:
	eW = 0
	ki = m.Env.PyList_Append(m, c, w)
	a = m.M
	if eW <= ki {
		goto o
	}
	e5 = eW
	goto a8
cU:
	as = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	ff = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ff {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ff + 1
dd:
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	if at == 0 {
		H = 0
		g = as
		goto ad
	}
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		H = at
		g = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fg + 1
	H = at
	g = as
	goto ad
cV:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto de
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fj, ko)
	a = m.M
	if kp == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fk = Fn7969(m, cm)
	a = m.M
	if fk == 0 {
		goto aF
	}
	I = fk
	goto a3
cW:
	kt = m.Env.PyObject_GetAttr(m, I, fl)
	a = m.M
	k = kt
	goto cX
cY:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto a9
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	if g == k {
		bx = 1
		goto ae
	}
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+84))
	if -1 < kv {
		goto af
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kw&64 == 0 {
		goto af
	}
	kx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < fp {
		goto ba
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ky&64 == 0 {
		goto ba
	}
	fq = 1
	if g == k {
		aV = fq
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cn == 0 {
		goto df
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= fr {
		goto dg
	}
	fv = 0
dh:
	bx = fv
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		goto bb
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	if V == 0 {
		goto bc
	}
	kH = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if kH == H {
		goto bc
	}
	kI = m.Env.PyException_SetTraceback(m, V, H)
	a = m.M
bc:
	by = *(*int32)(unsafe.Add(a, uint32(S)+88))
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = V
	if by == 0 {
		goto ag
	}
	fF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fF {
		goto ag
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fG
	if fG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	if g == 0 {
		goto ah
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto ah
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if H == 0 {
		goto ai
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	if bx == aX {
		ai = aX
		aj = z
		ak = j
		goto m
	}
	fL = m.G1
	Fn7966(m, fL+24233, z, fL+1698)
	a = m.M
	Fn8126(m, S, b+156, b+160, b+164)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fM + 1
di:
	fN = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[146])))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[158])))
	kK = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cy, kK)
	a = m.M
	if aY == 0 {
		goto dj
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		K = aY
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO + 1
	K = aY
bd:
	kO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kP = m.G43
	if kO == kP {
		goto dk
	}
	aZ = K
	fV = -2147483647
	av = 0
	fW = aI
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	ah = Fn7958(m, aZ, fW, fV)
	a = m.M
	if av == 0 {
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	fZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fZ {
		goto be
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f0
	if f0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
be:
	cB = 0
	if ah == cB {
		hp = cB
		goto aJ
	}
	if j == 0 {
		goto ak
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	f3 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[146])))
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[159])))
	kR = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cC, kR)
	a = m.M
	if a0 == 0 {
		goto dm
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f4 {
		L = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f4 + 1
	L = a0
bf:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kW = m.G43
	if kV == kW {
		goto dn
	}
	a1 = L
	gb = -2147483647
	aw = 0
	gc = aI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	D = Fn7958(m, a1, gc, gb)
	a = m.M
	if aw == 0 {
		goto al
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto al
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ge
	if ge != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	gf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gf {
		goto bg
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gg
	if gg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bg:
	a2 = 0
	gh = 2218
	if D == a2 {
		cM = gh
		cN = a2
		goto R
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G20
	if kX != kY {
		goto dp
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gi <= bz {
		goto bh
	}
	if bz <= gi>>1 {
		goto bh
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gj + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kZ+bz<<2))) = D
q:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto bi
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	k3 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[150])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if gu == 0 {
		goto dr
	}
	k5 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, c, gt)
	a = m.M
	h = k5
ds:
	if h != 0 {
		goto dt
	}
	cM = 2219
	cN = a2
	goto R
af:
	kG = m.Env.PyErr_GivenExceptionMatches(m, g, k)
	a = m.M
	bx = kG
	goto ae
ba:
	if fp&67108864 == 0 {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= cr {
		goto du
	}
	cx = 0
bj:
	bx = cx
	goto ae
g:
	fv = aV
	goto dh
df:
	cq = g
dv:
	if cq == 0 {
		goto dw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fu != k {
		cq = fu
		goto dv
	}
	aV = fq
	goto g
dg:
	co = cn + 16
	cp = fr + -1
dx:
	fs = *(*int32)(unsafe.Add(a, uint32(co)))
	ft = base.B2i32(fs == k)
	if fs == k {
		aV = ft
		goto g
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto dx
	}
	aV = ft
	goto g
dw:
	kz = m.G14
	aV = base.B2i32(k == kz)
	goto g
du:
	cs = k + 16
	fw = cr
dy:
	kA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if g == kA {
		goto dz
	}
	fx = fw + -1
	if fx != 0 {
		cs = cs + 4
		fw = fx
		goto dy
	}
	ct = 0
dA:
	au = *(*int32)(unsafe.Add(a, uint32(k+16+ct<<2)))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto h
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if kD&64 == 0 {
		goto h
	}
	bw = 1
	if g == au {
		aW = bw
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cu == 0 {
		goto dB
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if fy < 1 {
		goto h
	}
	cv = cu + 16
	fz = fy
dC:
	kE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if kE == au {
		aW = bw
		goto i
	}
	fA = fz + -1
	if fA == 0 {
		goto h
	}
	cv = cv + 4
	fz = fA
	goto dC
dz:
	cx = 1
	goto bj
i:
	cx = aW
	goto bj
dD:
	aW = 0
	goto i
h:
	fC = ct + 1
	if fC != cr {
		ct = fC
		goto dA
	}
	goto dD
dB:
	cw = g
dE:
	if cw == 0 {
		goto dF
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if fB != au {
		cw = fB
		goto dE
	}
	aW = bw
	goto i
dF:
	kF = m.G14
	if au == kF {
		aW = bw
		goto i
	}
	goto h
dj:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto dG
	}
	kL = m.G11
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fP, kM)
	a = m.M
	if kN == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fQ = Fn7969(m, cy)
	a = m.M
	if fQ == 0 {
		goto aK
	}
	K = fQ
	goto bd
dk:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fR {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fR + 1
dH:
	fS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fT {
		goto bk
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fU
	if fU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bk:
	aZ = cz
	fV = 2
	av = cA
	fW = b + 168
	goto dl
dm:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dJ
	}
	kS = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, f5, kT)
	a = m.M
	if kU == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	f6 = Fn7969(m, cC)
	a = m.M
	if f6 == 0 {
		goto aL
	}
	L = f6
	goto bf
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f7 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f7 + 1
dK:
	f8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < f8 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = f8 + 1
dL:
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f9 {
		goto bl
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ga
	if ga != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	a1 = cD
	gb = 2
	aw = cE
	gc = b + 168
	goto do
dM:
	gp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto q
bm:
	gn = 0
	X = gm
	Y = D
	Z = gn
	aa = gh
	ab = gn
	goto c
dp:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gl = 0
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+168, int32(-2147483646), gl)
	a = m.M
	if bA != 0 {
		goto dM
	}
	gm = gl
	goto bm
bh:
	gk = 0
	k0 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if k0 < gk {
		gm = gk
		goto bm
	}
	goto q
dr:
	k6 = m.Env.PyObject_GetAttr(m, c, gt)
	a = m.M
	h = k6
	goto ds
dt:
	gv = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[146])))
	cF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[152])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cF, k8)
	a = m.M
	if a3 == 0 {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gw {
		N = a3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw + 1
	N = a3
bn:
	lc = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[153])))
	ld = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gA == 0 {
		goto dO
	}
	le = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, N, gz)
	a = m.M
	A = le
dP:
	bB = 2220
	if A != 0 {
		goto dQ
	}
	X = N
	Y = h
	Z = 0
	aa = bB
	ab = a2
	goto c
dN:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto dR
	}
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gx, la)
	a = m.M
	if lb == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	gy = Fn7969(m, cF)
	a = m.M
	if gy == 0 {
		goto aM
	}
	N = gy
	goto bn
dO:
	lf = m.Env.PyObject_GetAttr(m, N, gz)
	a = m.M
	A = lf
	goto dP
dQ:
	gB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gB {
		goto bo
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gC
	if gC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bo:
	lg = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[160])))
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	cG = 0
	W = m.Env.PyObject_VectorcallMethod(m, li, b+168, int32(-2147483646), cG)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gE {
		goto bp
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gF
	if gF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	if W == 0 {
		X = 0
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lj = m.G17
	if gG == lj {
		goto dT
	}
	lk = m.G5
	if W != lk {
		gH = m.G1
		ll = *(*int32)(unsafe.Add(a, uint32(gG)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gH + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ll
		lm = m.G10
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		lo = m.Env.PyErr_Format(m, ln, gH+24481, b)
		a = m.M
		X = W
		Y = h
		Z = cG
		aa = bB
		ab = A
		goto c
	}
dT:
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lq = m.G43
	if lp == lq {
		goto dU
	}
	gM = -2147483647
	a4 = A
	ay = 0
	gN = aI
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	E = Fn7958(m, a4, gN, gM)
	a = m.M
	if ay == 0 {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gO {
		goto am
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP
	if gP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto bq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gS {
		goto br
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	if E != 0 {
		goto dW
	}
	cJ = 0
	X = cJ
	Y = h
	Z = cJ
	aa = bB
	ab = cJ
	goto c
dU:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gI + 1
dX:
	gJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gJ + 1
dY:
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto bs
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gL
	if gL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	gM = 2
	a4 = cH
	ay = cI
	gN = b + 168
	goto dV
dW:
	lr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ls = m.G20
	if lr != ls {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gU <= bC {
		goto bt
	}
	if bC <= gU>>1 {
		goto bt
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gV + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC + 1
	lt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lt+bC<<2))) = E
r:
	g1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g1 {
		goto bu
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g2
	if g2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g5 {
		goto bw
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g6
	if g6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g7 {
		goto bx
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = g8
	if g8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	g9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g9 {
		goto by
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ha
	if ha != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
by:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hb
	bE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bE == hb {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ag
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	if bF == hf {
		goto ao
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hg {
		goto ao
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hh
	if hh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ao:
	if u == 0 {
		goto ap
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto ap
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if v == 0 {
		az = f
		aA = ah
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		az = f
		aA = ah
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		az = f
		aA = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	az = f
	aA = ah
	goto k
d1:
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto r
bz:
	X = 0
	Y = h
	Z = E
	aa = 2219
	ab = gY
	goto c
dZ:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	gX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, lw, b+168, int32(-2147483646), gX)
	a = m.M
	if bD != 0 {
		goto d1
	}
	gY = gX
	goto bz
bt:
	gW = 0
	lu = m.Env.PyList_Append(m, h, E)
	a = m.M
	if lu < gW {
		gY = gW
		goto bz
	}
	goto r
bK:
	hn = hm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	cX = hn
	iD = c
	iE = az
	cY = c
	iF = aA
	goto as
b5:
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hD {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hD + 1
d2:
	ba = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ba != 0 {
		goto d3
	}
	cS = 0
bA:
	bb = cS
	bc = cR
	hG = O
	goto b6
d3:
	hE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hE {
		cS = ba
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hE + 1
	cS = ba
	goto bA
bX:
	h7 = 0
	cU = m.Env.PyObject_Call(m, al, h3, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	if cU != 0 {
		P = cU
		goto bZ
	}
	ac = d
	Q = c
	F = h7
	am = 2210
	ad = e
	goto d
D:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h6
	ac = d
	Q = c
	F = h6
	am = 2210
	ad = e
	goto d
bY:
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto D
	}
	lF = m.G1
	lG = m.G12
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	m.Env.PyErr_SetString(m, lH, lF+46857)
	a = m.M
	goto D
bB:
	goto bW
b0:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cV = 0
	bO = m.Env.PyObject_VectorcallMethod(m, lN, b+168, int32(-2147483646), cV)
	a = m.M
	if bO == cV {
		ip = cV
		goto bB
	}
	id = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ie
	if ie != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto l
aD:
	ic = 0
	lL = m.Env.PyList_Append(m, c, P)
	a = m.M
	if ic <= lL {
		goto l
	}
	ip = ic
	goto bB
b3:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[162])))
	cW = m.T0[il].(func(*base.Module, int32, int32) int32)(m, d, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	if cW == 0 {
		ac = d
		Q = c
		F = 0
		am = 2211
		ad = e
		goto d
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < in {
		goto bC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = io
	if io != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = cW
	goto f
bF:
	lV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = lV
	iD = 0
	iE = ac
	cY = Q
	iF = ad
	goto as
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gi, b, gj, bs, bt, cd, bu, gk, gl, Z, aW, gm, gn, gp, aX int32
	var ce, f, cf, cg, gq, bv, gr, as, ch, aY, gs, gt, gu, ci, cj, ck int32
	var gv, gw, gx, cl, D, gy, gz, bw, bx, cm, cn, co, cp, ah, at, cq int32
	var cr, cs, d, ct, cu, cv, cw, gA, gB, gC, gD, cx, cy, cz, cA, by int32
	var g, cB, gE, cC, gF, gG, gH, gI, au, bz, cD, cE, gJ, cF, gK, gL int32
	var gM, gN, gO, cG, gP, cH, gQ, av, cI, gR, cJ, aZ, cK, cL, cM, gS int32
	var bA, gT, aw, cN, cO, gU, gV, gW, cP, E, gX, cQ, gY, cR, gZ, g0 int32
	var u, bB, cS, cT, g1, ai, cU, g2, g3, cV, Q, cW, cX, cY, g4, g5 int32
	var cZ, g6, g7, g8, g9, c0, ha, hb, bC, bD, c1, c2, c3, c4, aj, ax int32
	var c5, c6, ay, c7, c8, c9, da, db, dc, a0, az, dd, de, df, dg, hc int32
	var bE, hd, aA, dh, di, he, hf, hg, dj, o, hh, dk, hi, dl, bF, hj int32
	var hk, bG, dm, hl, hm, hn, ho, dn, do, v, dp, dq, hp, hq, dr, a1 int32
	var ds, hr, dt, hs, ht, hu, du, a2, dv, dw, dx, dy, dz, dA, dB, hv int32
	var hw, hx, hy, hz, bH, hA, hB, h, dC, dD, hC, hD, hE, hF, dE, dF int32
	var dG, bI, y, dH, dI, hG, hH, z, dJ, bJ, dK, dL, dM, hI, hJ, hK int32
	var hL, dN, dO, dP, dQ, hM, hN, R, hO, dR, hP, dS, hQ, hR, w, dT int32
	var dU, hS, ak, dV, hT, hU, dW, S, dX, dY, dZ, hV, hW, d0, hX, hY int32
	var hZ, h0, d1, h1, h2, bK, bL, d2, d3, d4, d5, d6, bM, d7, aB, aC int32
	var d8, d9, ea, eb, ec, bN, bO, ed, ee, h3, bP, ef, h4, h5, eg, eh int32
	var c, e, h6, h7, h8, h9, ei, ej, ek, el, A, em, en, ia, ib, B int32
	var eo, bQ, ep, eq, er, ic, id, ie, ig, es, et, eu, ev, ew, al, aD int32
	var ex, ey, ez, eA, eB, eC, eD, ih, ii, ij, ik, il, im, in, a3, eE int32
	var eF, eG, eH, i, io, eI, bR, ip, iq, ir, is, aE, bS, eJ, eK, it int32
	var eL, iu, iv, iw, ix, iy, eM, iz, eN, iA, aF, eO, iB, eP, aG, eQ int32
	var eR, iC, eS, iD, iE, iF, iG, aH, bT, eT, eU, iH, eV, iI, iJ, iK int32
	var iL, iM, eW, iN, eX, iO, aI, iP, eY, iQ, eZ, iR, e0, iS, iT, j int32
	var e1, iU, bU, iV, aJ, e2, e3, iW, iX, iY, e4, F, iZ, e5, i0, e6 int32
	var i1, i2, G, a4, e7, e8, i3, i4, bV, bW, e9, fa, fb, fc, aK, fd int32
	var am, fe, i5, i6, x, ff, fg, fh, fi, i7, i8, fj, a5, fk, i9, fl int32
	var ja, jb, jc, fm, a6, fn, fo, fp, fq, fr, fs, jd, je, ft, fu, T int32
	var jf, fv, jg, fw, jh, ji, fx, fy, fz, fA, jj, bX, jk, aL, fB, fC int32
	var jl, jm, jn, fD, H, jo, jp, bY, bZ, fE, fF, fG, fH, aM, fI, an int32
	var fJ, jq, jr, C, fK, fL, fM, fN, js, jt, fO, a7, fP, ju, jv, jw int32
	var jx, fQ, a8, fR, fS, fT, fU, a9, fV, fW, U, V, W, X, fX, ba int32
	var bb, bc, bd, be, bf, b0, b1, b2, b3, aN, b4, b5, fY, fZ, f0, b6 int32
	var b7, b8, b9, ca, cb, bg, bh, bi, bj, bk, bl, f1, f2, aO, aP, aQ int32
	var aR, aS, bm, bn, bo, bp, bq, f3, f4, aa, ab, ac, ad, ae, af, I int32
	var J, K, L, N, O, f5, f6, p, q, r, s, t, f7, k, l, n int32
	var f8, ao, ap, aq, ar, aT, f9, ga, gb, gc, Y, ag, P, gd, ge, br int32
	var gf, gg, gh, aU, aV int32
	var jy int64
	_, _, _, _, _, _ = gp, gu, g9, hz, h0, il
	cc = 0
	gi = m.G0
	b = gi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	gj = m.G1
	jy = *(*int64)(unsafe.Add(a, uint32(gj)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jy
	if l3 == cc {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto e
	}
	if bs == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 41716
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 98896
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aY+98279, b+64)
	a = m.M
e:
	gh = m.G1
	Fn7966(m, gh+41689, 2442, gh+1698)
	a = m.M
	aU = 0
	aV = b
i:
	m.G0 = aV + 144
	return aU
h:
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(P)+124))
	if br == 0 {
		aU = Y
		aV = P
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		aU = Y
		aV = P
		goto i
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		aU = Y
		aV = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = Y
	aV = P
	goto i
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f9 {
		goto L
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ga
	if ga != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	if ao == 0 {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gb {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gc
	if gc != 0 {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = ap
	ag = aq
	P = ar
	goto h
a:
	f8 = m.G1
	Fn7966(m, f8+41689, n, f8+1698)
	a = m.M
	ao = k
	ap = 0
	aq = l
	ar = b
	aT = d
	goto t
M:
	if cA == 0 {
		goto N
	}
	by = 0
	g = Fn8133(m, f, by, by)
	a = m.M
	if g != 0 {
		goto aV
	}
	k = by
	l = f
	n = 2452
	goto a
u:
	cz = m.G1
	Fn7966(m, cz+41689, 2451, cz+1698)
	a = m.M
	Y = 0
	ag = f
	P = b
	goto h
v:
	gy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gz = m.G43
	if gy == gz {
		goto aW
	}
	ah = 0
	at = D
	cq = b + 132
	cr = -2147483648
aX:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	d = Fn7958(m, at, cq, cr)
	a = m.M
	if ah == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	cv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	if d == 0 {
		goto u
	}
	gA = m.G31
	if f == gA {
		goto P
	}
	gB = m.G30
	if f == gB {
		goto P
	}
	gC = m.G5
	if f != gC {
		goto aY
	}
P:
	gD = m.G31
	cA = base.B2i32(f == gD)
	goto M
aZ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a0
	}
	gv = m.G11
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ck, gw)
	a = m.M
	if gx == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cl = Fn7969(m, bv)
	a = m.M
	if cl == 0 {
		goto u
	}
	D = cl
	goto v
a1:
	if Z == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
x:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a2:
	cg = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[146])))
	bv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[163])))
	gr = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bv, gr)
	a = m.M
	if as == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ch {
		D = as
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ch + 1
	D = as
	goto v
I:
	if l2 != 1 {
		goto aU
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	f = aX
	goto x
J:
	bu = 0
	gk = m.G1
	gl = Fn8112(m, l3, l1+l2<<2, b+128, bu, b+124, l2, bs, gk+41716, bu)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gl < bu {
		goto a1
	}
	if l2 != 0 {
		f = Z
		goto x
	}
	if Z != 0 {
		f = Z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 41716
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 98896
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aW+98279, b+96)
	a = m.M
	goto e
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	goto J
aW:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto Q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ah = bx
	at = bw
	cq = b + 128
	cr = 1
	goto aX
aY:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cx <= cy {
		cA = cy
		goto M
	}
	k = cx
	l = f
	n = 2452
	goto a
R:
	k = 0
	l = f
	n = 2453
	goto a
b:
	f7 = m.G1
	Fn7966(m, f7+41689, t, f7+1698)
	a = m.M
	ao = p
	ap = 0
	aq = q
	ar = r
	aT = s
	goto t
d:
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		p = I
		q = K
		r = L
		s = N
		t = O
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		p = I
		q = K
		r = L
		s = N
		t = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = I
	q = K
	r = L
	s = N
	t = O
	goto b
f:
	if ab == 0 {
		p = aa
		q = ac
		r = ad
		s = ae
		t = af
		goto b
	}
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
	O = af
	goto d
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f3 {
		aa = bm
		ab = bn
		ac = bo
		ad = b
		ae = d
		af = bp
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f4
	if f4 != 0 {
		aa = bm
		ab = bn
		ac = bo
		ad = b
		ae = d
		af = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aa = bm
	ab = bn
	ac = bo
	ad = b
	ae = d
	af = bp
	goto f
j:
	if aS == 0 {
		aa = aO
		ab = aP
		ac = aQ
		ad = b
		ae = d
		af = aR
		goto f
	}
	bm = aO
	bn = aP
	bo = aQ
	bp = aR
	bq = aS
	goto S
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f1 {
		aO = bg
		aP = bh
		aQ = bi
		aR = bk
		aS = bl
		goto j
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f2
	if f2 != 0 {
		aO = bg
		aP = bh
		aQ = bi
		aR = bk
		aS = bl
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aO = bg
	aP = bh
	aQ = bi
	aR = bk
	aS = bl
	goto j
U:
	if b9 == 0 {
		aO = b6
		aP = b7
		aQ = b8
		aR = ca
		aS = cb
		goto j
	}
	bg = b6
	bh = b7
	bi = b8
	bj = b9
	bk = ca
	bl = cb
	goto T
V:
	k = 0
	l = f
	n = 2455
	goto a
W:
	k = f0
	l = f
	n = 2456
	goto a
y:
	fY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fY {
		goto X
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fZ
	if fZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	b6 = b2
	b7 = b0
	b8 = b1
	b9 = b3
	ca = b4
	cb = b5
	goto U
k:
	b0 = 0
	b1 = ba
	b2 = bb
	b3 = bc
	aN = bd
	b4 = be
	b5 = bf
	goto y
Y:
	p = aD
	q = e
	r = b
	s = d
	t = 2463
	goto b
c:
	fX = 0
	ba = U
	bb = V
	bc = fX
	bd = W
	be = X
	bf = fX
	goto k
a7:
	dg = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[146])))
	bE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[164])))
	hd = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bE, hd)
	a = m.M
	if aA == 0 {
		goto a8
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		o = aA
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh + 1
	o = aA
Z:
	hh = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[165])))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	if dl == 0 {
		goto a9
	}
	bF = 2455
	hj = m.G1
	hk = m.Env.Py_EnterRecursiveCall(m, hj+15237)
	a = m.M
	if hk == 0 {
		goto ba
	}
	U = f
	V = 0
	W = o
	X = bF
	goto c
N:
	cM = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[146])))
	bA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[152])))
	gT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bA, gT)
	a = m.M
	if aw == 0 {
		goto bb
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cN {
		E = aw
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cN + 1
	E = aw
aa:
	gX = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[157])))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if cR == 0 {
		goto bc
	}
	gZ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, E, cQ)
	a = m.M
	u = gZ
bd:
	if u != 0 {
		goto be
	}
	bB = 0
	bg = bB
	bh = bB
	bi = f
	bj = E
	bk = 2453
	bl = bB
	goto T
aV:
	cB = 0
	gE = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[166])))
	if g == cC {
		aZ = cB
		goto z
	}
	gF = m.G5
	if g == gF {
		goto ab
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G17
	if gG != gH {
		goto bf
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gI != 1 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = au & 32
	cD = int32(uint32(au)>>2) & 7
	if cD == 1 {
		goto bg
	}
	if cD != 2 {
		goto bh
	}
	if bz == 0 {
		goto bi
	}
	if au&64 != 0 {
		goto bj
	}
	cE = 28
bk:
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+cE))))
	av = gJ
l:
	if av == 42 {
		aZ = cB
		goto z
	}
ab:
	aZ = 1
z:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if aZ == 0 {
		goto a7
	}
	goto N
bf:
	cI = 0
	gR = m.Env.PyObject_RichCompare(m, g, cC, int32(3))
	a = m.M
	cJ = Fn8148(m, gR)
	a = m.M
	if cI <= cJ {
		aZ = cJ
		goto z
	}
	U = f
	V = cI
	W = g
	X = 2452
	goto c
bh:
	if bz == 0 {
		goto bl
	}
	if au&64 != 0 {
		goto bm
	}
	cG = 28
bn:
	cH = g + cG
bo:
	gQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	av = gQ
	goto l
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	av = gO
	goto l
bg:
	if bz == 0 {
		goto bp
	}
	if au&64 != 0 {
		goto bq
	}
	cF = 28
br:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(g+cF))))
	av = gK
	goto l
bj:
	cE = 20
	goto bk
bp:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	av = gM
	goto l
bq:
	cF = 20
	goto br
bl:
	gP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cH = gP
	goto bo
bm:
	cG = 20
	goto bn
bb:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bs
	}
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, cO, gV)
	a = m.M
	if gW == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cP = Fn7969(m, bA)
	a = m.M
	if cP == 0 {
		goto R
	}
	E = cP
	goto aa
bc:
	g0 = m.Env.PyObject_GetAttr(m, E, cQ)
	a = m.M
	u = g0
	goto bd
be:
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	g1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[167])))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	cV = 0
	Q = m.Env.PyObject_VectorcallMethod(m, g3, b+128, int32(-2147483646), cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if Q == 0 {
		I = cV
		J = u
		K = f
		L = b
		N = d
		O = 2453
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = m.G17
	if cY == g4 {
		goto bu
	}
	g5 = m.G5
	if Q != g5 {
		cZ = m.G1
		g6 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g6
		g7 = m.G10
		g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
		g9 = m.Env.PyErr_Format(m, g8, cZ+24481, b)
		a = m.M
		c0 = 0
		b6 = c0
		b7 = u
		b8 = f
		b9 = Q
		ca = 2453
		cb = c0
		goto U
	}
bu:
	ha = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hb = m.G43
	if ha == hb {
		goto bv
	}
	aj = 0
	ax = u
	c5 = b + 132
	c6 = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	ay = Fn7958(m, ax, c5, c6)
	a = m.M
	if aj == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto A
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	db = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	a0 = 2453
	az = 0
	if ay == az {
		k = az
		l = f
		n = a0
		goto a
	}
	dd = 0
	Fn8001(m, ay, dd, dd)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		k = az
		l = f
		n = a0
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		k = az
		l = f
		n = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = az
	l = f
	n = a0
	goto a
bv:
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c1 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1 + 1
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c2 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2 + 1
by:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	aj = bD
	ax = bC
	c5 = b + 128
	c6 = 2
	goto bw
a8:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bz
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, di, hf)
	a = m.M
	if hg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dj = Fn7969(m, bE)
	a = m.M
	if dj == 0 {
		goto V
	}
	o = dj
	goto Z
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	hp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hq = m.G20
	if hp != hq {
		goto bA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dr <= a1 {
		goto ak
	}
	if a1 <= dr>>1 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ds + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hr+a1<<2))) = v
m:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dA == 0 {
		goto bC
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB != 0 {
		goto bD
	}
bC:
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hv
	hw = m.G1
	hx = m.G10
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+67404, b+16)
	a = m.M
	f0 = 0
	goto W
a9:
	dn = 0
	do = m.Env.PyObject_Call(m, o, dk, dn)
	a = m.M
	if do != 0 {
		v = do
		goto ai
	}
	U = f
	V = dn
	W = o
	X = 2455
	goto c
ba:
	bG = 0
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, o, dk, bG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		v = dm
		goto ai
	}
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		U = f
		V = bG
		W = o
		X = bF
		goto c
	}
	hm = m.G1
	hn = m.G12
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+46857)
	a = m.M
	U = f
	V = bG
	W = o
	X = bF
	goto c
bA:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	du = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, hu, b+128, int32(-2147483646), du)
	a = m.M
	if a2 != 0 {
		goto bE
	}
	I = du
	J = v
	K = f
	L = b
	N = d
	O = 2455
	goto d
ak:
	dt = 0
	hs = m.Env.PyList_Append(m, d, v)
	a = m.M
	if dt <= hs {
		goto m
	}
	I = dt
	J = v
	K = f
	L = b
	N = d
	O = 2455
	goto d
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto m
bD:
	bH = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[162])))
	h = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, f, hB)
	a = m.M
	if h == bH {
		f0 = bH
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	hC = m.G31
	if h == hC {
		goto an
	}
	hD = m.G30
	if h == hD {
		goto an
	}
	hE = m.G5
	if h != hE {
		goto bF
	}
an:
	hF = m.G31
	dF = base.B2i32(h == hF)
bG:
	if dF == 0 {
		goto bH
	}
	dG = 2457
	bI = 0
	y = Fn8133(m, h, bI, bI)
	a = m.M
	if y == bI {
		bN = dG
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dH + 1
bI:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = m.Env.PyObject_VectorcallMethod(m, hH, b+128, int32(-2147483647), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto C
	}
	bJ = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		dL = bJ
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK
bJ:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if z == 0 {
		bN = dG
		goto B
	}
	hI = m.G31
	if z == hI {
		goto ao
	}
	hJ = m.G30
	if z == hJ {
		goto ao
	}
	hK = m.G5
	if z != hK {
		goto bK
	}
ao:
	hL = m.G31
	dO = base.B2i32(z == hL)
bL:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	if dO != 0 {
		goto bM
	}
bH:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[152])))
	R = Fn7955(m, hN)
	a = m.M
	if R != 0 {
		goto bN
	}
	k = bH
	l = h
	n = 2458
	goto a
bF:
	dE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto bG
	}
	k = 0
	l = h
	n = 2457
	goto a
bM:
	h3 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[169])))
	ef = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ef {
		eg = bP
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ef + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[169])))
	eg = h5
bO:
	eh = b + 132
	c = eg
	e = h
D:
	h6 = m.G31
	if e == h6 {
		goto aq
	}
	h7 = m.G30
	if e == h7 {
		goto aq
	}
	h8 = m.G5
	if e != h8 {
		goto bP
	}
aq:
	h9 = m.G31
	ej = base.B2i32(e == h9)
bQ:
	if ej == 0 {
		goto ar
	}
	ek = 2461
	el = 0
	A = Fn8133(m, e, el, el)
	a = m.M
	if A != 0 {
		goto bR
	}
	p = c
	q = e
	r = b
	s = d
	t = ek
	goto b
bS:
	bO = 0
	Fn8001(m, aC, bO, bO)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	k = bO
	l = h
	n = ec
	goto a
B:
	k = 0
	l = h
	n = bN
	goto a
bK:
	dN = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bL
	}
	aa = 0
	ab = z
	ac = h
	ad = b
	ae = d
	af = 2457
	goto f
bN:
	hO = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[157])))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dS == 0 {
		goto bT
	}
	hQ = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, R, dR)
	a = m.M
	w = hQ
bU:
	if w != 0 {
		goto bV
	}
	U = h
	V = 0
	W = R
	X = 2458
	goto c
bT:
	hR = m.Env.PyObject_GetAttr(m, R, dR)
	a = m.M
	w = hR
	goto bU
bV:
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	hS = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[170])))
	dV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	dW = 0
	S = m.Env.PyObject_VectorcallMethod(m, hU, b+128, int32(-2147483646), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dX {
		goto au
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dY
	if dY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if S == 0 {
		bm = dW
		bn = 0
		bo = h
		bp = 2459
		bq = w
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hV = m.G17
	if dZ == hV {
		goto bX
	}
	hW = m.G5
	if S != hW {
		d0 = m.G1
		hX = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = hX
		hY = m.G10
		hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
		h0 = m.Env.PyErr_Format(m, hZ, d0+24481, b+32)
		a = m.M
		d1 = 0
		ba = h
		bb = d1
		bc = d1
		bd = S
		be = 2459
		bf = w
		goto k
	}
bX:
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h2 = m.G43
	if h1 == h2 {
		goto bY
	}
	d6 = -2147483647
	bM = 0
	d7 = b + 132
	aB = w
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	aC = Fn7958(m, aB, d7, d6)
	a = m.M
	Fn7932(m, bM)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	ec = 2458
	if aC != 0 {
		goto bS
	}
	bN = ec
	goto B
bY:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = d2 + 1
b0:
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d3 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 + 1
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	d6 = 2
	bM = bL
	d7 = b + 128
	aB = bK
	goto bZ
b2:
	eG = 2464
	eH = 0
	i = Fn8133(m, c, eH, eH)
	a = m.M
	if i != 0 {
		goto b3
	}
	p = c
	q = e
	r = b
	s = d
	t = eG
	goto b
bP:
	ei = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ei {
		ej = ei
		goto bQ
	}
	p = c
	q = e
	r = b
	s = d
	t = 2461
	goto b
ar:
	goto b2
bR:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < em {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = em + 1
b4:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	B = m.Env.PyObject_VectorcallMethod(m, ib, b+128, int32(-2147483647), en)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto E
	}
	bQ = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		eq = bQ
		goto b5
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto E
	}
	eq = ep
b5:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if B == 0 {
		p = c
		q = e
		r = b
		s = d
		t = ek
		goto b
	}
	ic = m.G31
	if B == ic {
		goto ay
	}
	id = m.G30
	if B == id {
		goto ay
	}
	ie = m.G5
	if B != ie {
		goto b6
	}
ay:
	ig = m.G31
	et = base.B2i32(B == ig)
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	if et == 0 {
		goto ar
	}
	ew = 0
	al = Fn8133(m, e, ew, ew)
	a = m.M
	if al != 0 {
		goto b8
	}
	p = c
	q = e
	r = b
	s = d
	t = 2462
	goto b
b6:
	es = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= es {
		et = es
		goto b7
	}
	aa = c
	ab = B
	ac = e
	ad = b
	ae = d
	af = 2461
	goto f
b8:
	aD = Fn8185(m, c, al, 1)
	a = m.M
	if aD == 0 {
		I = c
		J = al
		K = e
		L = b
		N = d
		O = 2462
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto aA
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ey
	if ey != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aA:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+56))
	if eC == 0 {
		goto b9
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if eD != 0 {
		goto ca
	}
b9:
	ih = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = m.G1
	ij = m.G10
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, ii+67404, b+48)
	a = m.M
	goto Y
ca:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[162])))
	a3 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, e, in)
	a = m.M
	if a3 == 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		c = aD
		e = a3
		goto D
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		c = aD
		e = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = aD
	e = a3
	goto D
b3:
	io = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[171])))
	if i == eI {
		goto aC
	}
	bR = 0
	ip = m.G5
	if i == ip {
		aG = bR
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ir = m.G17
	if iq != ir {
		goto cb
	}
	is = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if is != 1 {
		aG = bR
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = aE & 32
	eJ = int32(uint32(aE)>>2) & 7
	if eJ == 1 {
		goto cc
	}
	if eJ != 2 {
		goto cd
	}
	if bS == 0 {
		goto ce
	}
	if aE&64 != 0 {
		goto cf
	}
	eK = 28
cg:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(i+eK))))
	aF = it
o:
	if aF == 48 {
		goto aC
	}
	aG = bR
n:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	if aG == 0 {
		goto g
	}
	iC = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[171])))
	if c == eS {
		goto g
	}
	iD = m.G5
	if c == iD {
		goto p
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = m.G17
	if iE != iF {
		goto ch
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iG != 1 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = aH & 32
	eT = int32(uint32(aH)>>2) & 7
	if eT == 1 {
		goto ci
	}
	if eT != 2 {
		goto cj
	}
	if bT == 0 {
		goto ck
	}
	if aH&64 != 0 {
		goto cl
	}
	eU = 28
cm:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(c+eU))))
	aI = iH
q:
	if aI != 48 {
		goto p
	}
g:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = m.G36
	if jd != je {
		goto cn
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		T = c
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
	T = c
aE:
	jf = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[172])))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if fw == 0 {
		goto co
	}
	jh = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, d, fv, T)
	a = m.M
	fx = jh
cp:
	if 0 <= fx {
		goto cq
	}
	I = c
	J = T
	K = e
	L = b
	N = d
	O = 2467
	goto d
aC:
	aG = 1
	goto n
cb:
	eO = 0
	iB = m.Env.PyObject_RichCompare(m, i, eI, int32(2))
	a = m.M
	eP = Fn8148(m, iB)
	a = m.M
	if eO <= eP {
		aG = eP
		goto n
	}
	ba = e
	bb = c
	bc = eO
	bd = i
	be = 2464
	bf = 0
	goto k
cd:
	if bS == 0 {
		goto cr
	}
	if aE&64 != 0 {
		goto cs
	}
	eM = 28
ct:
	eN = i + eM
cu:
	iA = *(*int32)(unsafe.Add(a, uint32(eN)))
	aF = iA
	goto o
ce:
	ix = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
	aF = iy
	goto o
cc:
	if bS == 0 {
		goto cv
	}
	if aE&64 != 0 {
		goto cw
	}
	eL = 28
cx:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(i+eL))))
	aF = iu
	goto o
cf:
	eK = 20
	goto cg
cv:
	iv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	aF = iw
	goto o
cw:
	eL = 20
	goto cx
cr:
	iz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eN = iz
	goto cu
cs:
	eM = 20
	goto ct
aF:
	U = e
	V = c
	W = j
	X = 2465
	goto c
p:
	iQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[150])))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if e0 == 0 {
		goto cy
	}
	iS = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, d, eZ)
	a = m.M
	j = iS
cz:
	if j != 0 {
		goto cA
	}
	k = c
	l = e
	n = 2465
	goto a
ch:
	iP = m.Env.PyObject_RichCompare(m, c, eS, int32(3))
	a = m.M
	eY = Fn8148(m, iP)
	a = m.M
	if 0 <= eY {
		goto cB
	}
	p = c
	q = e
	r = b
	s = d
	t = eG
	goto b
cj:
	if bT == 0 {
		goto cC
	}
	if aH&64 != 0 {
		goto cD
	}
	eW = 28
cE:
	eX = c + eW
cF:
	iO = *(*int32)(unsafe.Add(a, uint32(eX)))
	aI = iO
	goto q
ck:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(iL))))
	aI = iM
	goto q
ci:
	if bT == 0 {
		goto cG
	}
	if aH&64 != 0 {
		goto cH
	}
	eV = 28
cI:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c+eV))))
	aI = iI
	goto q
cl:
	eU = 20
	goto cm
cG:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	aI = iK
	goto q
cH:
	eV = 20
	goto cI
cC:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eX = iN
	goto cF
cD:
	eW = 20
	goto cE
cB:
	if eY == 0 {
		goto g
	}
	goto p
cy:
	iT = m.Env.PyObject_GetAttr(m, d, eZ)
	a = m.M
	j = iT
	goto cz
cA:
	e1 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[146])))
	bU = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[152])))
	iV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bU, iV)
	a = m.M
	if aJ == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e2 {
		F = aJ
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e2 + 1
	F = aJ
aG:
	iZ = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[153])))
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if e6 == 0 {
		goto cK
	}
	i1 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, F, e5)
	a = m.M
	G = i1
cL:
	a4 = 2465
	if G != 0 {
		goto cM
	}
	ba = e
	bb = c
	bc = F
	bd = j
	be = a4
	bf = 0
	goto k
cJ:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cN
	}
	iW = m.G11
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, e3, iX)
	a = m.M
	if iY == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	e4 = Fn7969(m, bU)
	a = m.M
	if e4 == 0 {
		goto aF
	}
	F = e4
	goto aG
cK:
	i2 = m.Env.PyObject_GetAttr(m, F, e5)
	a = m.M
	G = i2
	goto cL
cM:
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i4 = m.G43
	if i3 == i4 {
		goto cO
	}
	aK = G
	fd = -2147483647
	am = 0
	fe = eh
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i6
	x = Fn7958(m, aK, fe, fd)
	a = m.M
	if am == 0 {
		goto F
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto F
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	fh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fh {
		goto aI
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi
	if fi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	if x == 0 {
		U = e
		V = c
		W = j
		X = a4
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i8 = m.G20
	if i7 != i8 {
		goto cQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fj <= a5 {
		goto aJ
	}
	if a5 <= fj>>1 {
		goto aJ
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fk + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a5 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(i9+a5<<2))) = x
r:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	fr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fr {
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fs
	if fs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
cO:
	bV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e9 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e9 + 1
cS:
	fa = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fa {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fa + 1
cT:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aL:
	aK = bV
	fd = 2
	am = bW
	fe = b + 128
	goto cP
cQ:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	fm = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, jc, b+128, int32(-2147483646), fm)
	a = m.M
	if a6 != 0 {
		goto cU
	}
	b0 = x
	b1 = e
	b2 = c
	b3 = fm
	aN = j
	b4 = a4
	b5 = 0
	goto y
aJ:
	fl = 0
	ja = m.Env.PyList_Append(m, j, x)
	a = m.M
	if fl <= ja {
		goto r
	}
	b0 = x
	b1 = e
	b2 = c
	b3 = 0
	aN = j
	b4 = a4
	b5 = fl
	goto y
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fo
	if fo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto r
cn:
	fu = m.Env.PyNumber_Long(m, c)
	a = m.M
	if fu != 0 {
		T = fu
		goto aE
	}
	p = c
	q = e
	r = b
	s = d
	t = 2467
	goto b
co:
	ji = m.Env.PyObject_SetAttr(m, d, fv, T)
	a = m.M
	fx = ji
	goto cp
cq:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	fA = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[146])))
	bX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[164])))
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jj, bX, jk)
	a = m.M
	if aL == 0 {
		goto cV
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		H = aL
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB + 1
	H = aL
aN:
	jo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jp = m.G43
	if jo == jp {
		goto cW
	}
	aM = H
	fI = -2147483646
	an = 0
	fJ = eh
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jr
	C = Fn7958(m, aM, fJ, fI)
	a = m.M
	if an == 0 {
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto G
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	fM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fM {
		goto aO
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fN
	if fN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aO:
	if C == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jt = m.G20
	if js != jt {
		goto cY
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fO <= a7 {
		goto aP
	}
	if a7 <= fO>>1 {
		goto aP
	}
	fP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fP + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7 + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+a7<<2))) = C
s:
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fT {
		goto aQ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fU
	if fU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 != 0 {
		goto c0
	}
	k = c
	l = e
	n = 2469
	goto a
H:
	k = c
	l = e
	n = 2468
	goto a
cV:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c1
	}
	jl = m.G11
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fC, jm)
	a = m.M
	if jn == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fD = Fn7969(m, bX)
	a = m.M
	if fD == 0 {
		goto H
	}
	H = fD
	goto aN
cW:
	bY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fE + 1
c2:
	fF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fF + 1
c3:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto aR
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	aM = bY
	fI = 3
	an = bZ
	fJ = b + 128
	goto cX
aS:
	I = c
	J = C
	K = e
	L = b
	N = d
	O = 2468
	goto d
cY:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	fQ = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, jx, b+128, int32(-2147483646), fQ)
	a = m.M
	if a8 == fQ {
		goto aS
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto s
aP:
	jv = m.Env.PyList_Append(m, d, C)
	a = m.M
	if 0 <= jv {
		goto s
	}
	goto aS
c0:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = d
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fW {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fW + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = e
	ao = c
	ap = a9
	aq = e
	ar = b
	aT = d
	goto t
}
