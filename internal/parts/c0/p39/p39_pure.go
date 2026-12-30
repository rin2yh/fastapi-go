//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p38"
	"unsafe"
)

func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, jE, c, dF, cB, cC, dG, cD, dH, cE, dI, cF, jF, jG, dJ, jH int32
	var dK, jI, dL, cG, dM, jJ, dN, jK, dO, cH, jL, bX, jM, jN, jO, bY int32
	var dP, dQ, bZ, dR, dS, b0, dT, cI, cJ, cK, dU, jP, dV, jQ, dW, cL int32
	var jR, dX, jS, dY, g, ab, d, dZ, s, d0, aP, jT, d1, d2, d3, jU int32
	var jV, jW, b1, d4, d5, b2, d6, d7, d8, jX, cM, d9, jY, jZ, ea, eb int32
	var j0, cN, ec, j1, j2, j3, ed, ee, j4, ef, j5, eg, j6, j7, z, eh int32
	var ei, ej, ek, el, em, j8, j9, ka, kb, f, en, eo, ep, eq, kc, er int32
	var kd, es, ke, kf, u, kg, kh, ki, kj, et, eu, ev, ew, ex, kk, b3 int32
	var kl, b4, km, kn, k, ko, ey, cO, kp, kq, kr, ks, bu, cP, ez, eA int32
	var kt, eB, ku, kv, kw, kx, ky, eC, kz, eD, kA, bv, eE, kB, eF, kC int32
	var kD, ac, kE, eG, kF, eH, kG, kH, ap, eI, eJ, eK, aQ, b, eL, eM int32
	var eN, eO, kI, eP, kJ, eQ, kK, kL, aq, eR, kM, kN, eS, eT, eU, eV int32
	var kO, kP, eW, eX, kQ, kR, kS, kT, eY, eZ, e0, kU, cQ, e1, kV, kW int32
	var kX, e2, kY, e3, kZ, k0, l, cR, k1, e4, cS, k2, k3, k4, k5, bw int32
	var cT, e5, e6, k6, e7, k7, k8, k9, la, lb, e8, lc, e9, ld, bx, fa int32
	var le, fb, by, fc, fd, lf, ad, b5, lg, cU, fe, ff, fg, lh, li, lj int32
	var lk, ll, lm, ln, lo, lp, cV, lq, fh, fi, lr, ls, lt, lu, lv, lw int32
	var lx, ly, fj, fk, lz, fl, fm, lA, j, lB, lC, lD, fn, cW, fo, fp int32
	var fq, fr, lE, lF, lG, lH, lI, lJ, fs, ft, fu, fv, lK, bz, lL, cX int32
	var b6, fw, p, fx, lM, lN, aR, cY, fy, fz, fA, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, fB, fC, lW, aS, bA, fD, fE, aT, o, lX, lY, lZ, fF int32
	var cZ, fG, fH, fI, fJ, l4, l5, l6, l7, l8, l9, fK, fL, fM, fN, ma int32
	var bB, mb, c0, b7, fO, q, fP, mc, md, fQ, c1, me, fR, fS, mf, mg int32
	var mh, mi, mj, mk, ml, mm, fT, fU, mn, A, fV, fW, c2, fX, fY, fZ int32
	var f0, e, b8, mo, mp, f1, mq, c3, f2, mr, ms, B, aU, mt, mu, aV int32
	var f3, f4, mv, mw, ar, f5, f6, mx, f7, my, f8, mz, mA, as, f9, ga int32
	var b9, gb, gc, gd, ge, mB, gf, mC, gg, mD, mE, at, gh, gi, gj, aW int32
	var gk, gl, gm, gn, mF, ca, mG, cb, mH, mI, C, mJ, gp, mK, gq, mL int32
	var mM, au, gr, gs, gt, aX, c4, aY, gu, gv, mN, mO, aZ, gw, gx, gy int32
	var c5, c6, gz, gA, gB, gC, mP, c7, gD, mQ, mR, mS, mT, D, gE, c8 int32
	var mU, gF, gG, bC, mV, E, gH, gI, gJ, gK, mW, gL, mX, gM, mY, mZ int32
	var w, gN, c9, m0, gO, da, gP, bD, m1, a0, gQ, gR, gS, gT, m2, m3 int32
	var cc, gU, gV, h, i, bE, gW, m4, db, gX, m5, m6, m7, gY, m8, dc int32
	var m9, bF, gZ, g0, na, nb, nc, nd, ne, g1, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, F, np, nq, dd, de, g2, g3, g4, g5, g6, bG, a1 int32
	var g7, g8, g9, ha, hb, hc, hd, nr, ns, he, nt, hf, nu, r, t, nv int32
	var df, hg, nw, nx, hh, hi, ny, dg, hj, nz, nA, nB, hk, hl, nC, hm int32
	var nD, hn, nE, nF, G, ho, hp, hq, hr, hs, ht, nG, nH, nI, nJ, x int32
	var hu, hv, hw, hx, dh, di, ae, nK, dj, nL, hy, nM, nN, nO, nP, av int32
	var hz, hA, cd, hB, hC, hD, hE, y, v, a2, a3, hF, hG, hH, ce, hI int32
	var hJ, cf, cg, ch, ci, hK, hL, dk, dl, hM, hN, hO, hP, hQ, hR, dm int32
	var hS, hT, hU, hV, hW, hX, hY, cj, ck, cl, hZ, dn, do, dp, dq, dr int32
	var a4, a5, a6, a7, h0, bH, h1, h2, ds, nQ, nR, h3, cm, nS, h4, nT int32
	var h5, nU, nV, n, nW, h6, dt, nX, nY, nZ, n0, bI, du, h7, h8, n1 int32
	var h9, n2, n3, n4, n5, n6, ia, n7, ib, n8, bJ, ic, n9, id, bK, ie int32
	var ig, oa, ob, aw, oc, ih, od, ii, oe, of, ax, ij, ik, bL, il, cn int32
	var im, in, io, ip, co, iq, ir, dv, is, it, og, oh, ay, oi, iu, oj int32
	var iv, ok, ol, az, iw, ix, cp, cq, cr, cs, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, dw, ct, iJ, iK, iL, iM, iN, cu, iO, iP, dx int32
	var iQ, iR, H, af, ag, ah, ai, aj, ak, al, am, an, iS, iT, dy, I int32
	var J, K, L, N, O, P, Q, R, S, iU, iV, iW, iX, iY, bM, bN int32
	var cv, dz, dA, dB, cw, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, iZ, i0, bO, bP, bQ, bR, cx, bS, bT int32
	var bU, i1, i2, bq, dC, dD, br, bs, bt, dE, aA, aB, aC, aD, aE, aF int32
	var aG, i3, T, U, V, W, X, Y, Z, aa, i4, i5, aH, aI, aJ, aK int32
	var aL, aM, aN, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, aO, ao, jg int32
	var jh, cy, ji, jj, cz, jk, jl, cA, jm, jn, bV int32
	var om, on, oo, op, jo, jp, oq, or, jq, jr, os, ot, js, jt, ju, jv int64
	var ou, ov, jw, jx, ow, ox, jy, jz, jA, jB, oy, oz, jC, jD int64
	var oA, oB, oC, oD float64
	_, _, _, _, _ = jO, jT, jW, nj, no
	bW = 0
	jE = m.G0
	c = jE - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	dF = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = on
	if l3 == bW {
		goto aa
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB < 0 {
		goto E
	}
	if cB == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 106553
	jT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bn
	}
	d1 = aP + 6360
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d1
	if l2 < 1 {
		goto bp
	}
	d2 = 3
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d2
	if l2 < 1 {
		goto br
	}
	d3 = aP + 30796
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d3
	jU = m.G10
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, aP+124823, c)
	a = m.M
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if b1 == 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d4 {
		goto F
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = d5
	if d5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if b2 == 0 {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	d8 = m.G1
	Fn389(m, d8+106424, 1076, d8+2451)
	a = m.M
	bV = 0
s:
	m.G0 = c + 128
	return bV
k:
	jg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jg {
		goto ae
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jh
	if jh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cy == 0 {
		goto H
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ji {
		goto H
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jj
	if jj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cz == 0 {
		goto I
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jk {
		goto I
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jl
	if jl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if cA == 0 {
		bV = ao
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jm {
		bV = ao
		goto s
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jn
	if jn != 0 {
		bV = ao
		goto s
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bV = ao
	goto s
bt:
	jX = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[2])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d9 {
		ea = cM
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d9 + 1
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[2])))
	ea = jZ
bu:
	eb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ea
	j0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[3])))
	ec = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ec {
		ed = cN
		ee = eb
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ec + 1
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[3])))
	j3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ed = j2
	ee = j3
bv:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = ed
	j4 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[4])))
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eg == 0 {
		goto bw
	}
	j6 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, d, ef)
	a = m.M
	z = j6
bx:
	eh = 1082
	ei = 0
	if z != 0 {
		goto by
	}
	cp = s
	cq = ei
	cr = eh
	cs = 0
J:
	iy = cp
	iz = cq
	iA = cr
	iB = cs
	iC = 0
bz:
	iD = iy
	iE = iz
	iF = 0
	iG = iA
	iH = iB
	iI = iC
bA:
	dw = 0
	H = iD
	af = dw
	ag = dw
	ah = g
	ai = iE
	aj = iF
	ak = iG
	al = iH
	am = dw
	an = iI
e:
	iS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iS {
		goto af
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iT
	if iT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	dy = 0
	if ag == dy {
		a8 = af
		a9 = ah
		ba = dy
		bb = ai
		bc = aj
		bd = ak
		be = al
		bf = am
		bg = an
		goto t
	}
	I = af
	J = ag
	K = ah
	L = dy
	N = ai
	O = aj
	P = ak
	Q = al
	R = am
	S = an
f:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		a8 = I
		a9 = K
		ba = L
		bb = N
		bc = O
		bd = P
		be = Q
		bf = R
		bg = S
		goto t
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		a8 = I
		a9 = K
		ba = L
		bb = N
		bc = O
		bd = P
		be = Q
		bf = R
		bg = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a8 = I
	a9 = K
	ba = L
	bb = N
	bc = O
	bd = P
	be = Q
	bf = R
	bg = S
t:
	if a8 == 0 {
		bO = a9
		bP = ba
		bQ = bb
		bR = bc
		cx = bd
		bS = be
		bT = bf
		bU = bg
		goto K
	}
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = be
	bo = bf
	bp = bg
L:
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iZ {
		bO = bi
		bP = bj
		bQ = bk
		bR = bl
		cx = bm
		bS = bn
		bT = bo
		bU = bp
		goto K
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i0
	if i0 != 0 {
		bO = bi
		bP = bj
		bQ = bk
		bR = bl
		cx = bm
		bS = bn
		bT = bo
		bU = bp
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bO = bi
	bP = bj
	bQ = bk
	bR = bl
	cx = bm
	bS = bn
	bT = bo
	bU = bp
K:
	i1 = m.G1
	Fn389(m, i1+106424, cx, i1+2451)
	a = m.M
	i2 = 0
	if bS != 0 {
		T = bO
		U = bP
		V = bQ
		W = bR
		X = i2
		Y = bS
		Z = bT
		aa = bU
		goto c
	}
	aH = bO
	aI = bP
	aJ = bQ
	aK = bR
	aL = i2
	aM = bT
	aN = bU
M:
	if aJ == 0 {
		goto N
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i6 {
		goto N
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i7
	if i7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if aM == 0 {
		goto O
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i8 {
		goto O
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i9
	if i9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
O:
	if aN == 0 {
		goto P
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ja {
		goto P
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jb
	if jb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	if aK == 0 {
		goto Q
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jc {
		goto Q
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jd
	if jd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if aI == 0 {
		aO = aH
		ao = aL
		goto k
	}
	je = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < je {
		aO = aH
		ao = aL
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jf
	if jf != 0 {
		aO = aH
		ao = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aO = aH
	ao = aL
	goto k
u:
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dZ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ + 1
bB:
	s = m.Env.PyList_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto bt
	}
	d0 = m.G1
	Fn389(m, d0+106424, 1082, d0+2451)
	a = m.M
	aO = g
	ao = 0
	goto k
aa:
	switch l2 + -1 {
	case 0:
		cI = bW
		cJ = 0
		goto ag
	case 1:
		dS = bW
		goto ah
	case 2:
		goto bC
	default:
		goto bm
	}
E:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bY == 0 {
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dP {
		goto r
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = dQ
	if dQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto r
ab:
	cF = 0
	jF = m.G1
	jG = Fn526(m, l3, l1+l2<<2, c+96, cF, c+112, l2, cB, jF+106553, cF)
	a = m.M
	if jG < cF {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if dJ != 0 {
		cG = dJ
		goto bD
	}
	jH = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dK {
		goto bE
	}
	jI = m.G30
	*(*int32)(unsafe.Add(a, uint32(jI))) = dK + 1
bE:
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dL
	cG = dL
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if dM != 0 {
		cH = dM
		goto bF
	}
	jJ = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dN {
		goto bG
	}
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(jK))) = dN + 1
bG:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dO
	cH = dO
bF:
	if l2 != 0 {
		g = cH
		ab = cG
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if jL != 0 {
		g = cH
		ab = cG
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bX + 106553
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bX + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bX + 125401
	jM = m.G10
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, bX+124823, c+64)
	a = m.M
	goto E
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dI {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dI + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cE
	goto ab
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cD
	goto ac
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cC
	goto ad
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dU + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cK
	if cJ != 0 {
		cL = cJ
		goto bL
	}
	jP = m.G30
	dV = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < dV {
		goto bM
	}
	jQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dV + 1
bM:
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dW
	cL = dW
bL:
	if cI != 0 {
		g = cI
		ab = cL
		goto u
	}
	jR = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < dX {
		goto bN
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = dX + 1
bN:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dY
	g = dY
	ab = cL
	goto u
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dT + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b0
	cI = dS
	cJ = b0
	goto ag
bC:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dR {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dR + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bZ
	dS = bZ
	goto ah
bn:
	d1 = aP + 7330
	goto bo
bp:
	d2 = 1
	goto bq
br:
	d3 = aP + 125401
	goto bs
bw:
	j7 = m.Env.PyObject_GetAttr(m, d, ef)
	a = m.M
	z = j7
	goto bx
c:
	i4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i4 {
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Z
		aN = aa
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i5
	if i5 != 0 {
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Z
		aN = aa
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Z
	aN = aa
	goto M
d:
	i3 = m.G1
	Fn389(m, i3+106424, aA, i3+2451)
	a = m.M
	T = aB
	U = aC
	V = aD
	W = aE
	X = 0
	Y = f
	Z = aF
	aa = aG
	goto c
g:
	dE = 0
	aA = br
	aB = g
	aC = dE
	aD = bs
	aE = dE
	aF = dE
	aG = bt
	goto d
R:
	br = dC
	bs = dD
	bt = 0
	goto g
h:
	dC = bq
	dD = 0
	goto R
S:
	cw = 0
	a8 = dz
	a9 = g
	ba = cw
	bb = cw
	bc = cw
	bd = dA
	be = f
	bf = dB
	bg = cw
	goto t
l:
	cv = 0
	T = g
	U = cv
	V = bM
	W = cv
	X = bN
	Y = f
	Z = cv
	aa = cv
	goto c
ai:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	bM = iX
	bN = iY
	goto l
bQ:
	iO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iO {
		goto aj
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iP
	if iP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	dx = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iQ {
		bM = dx
		bN = ct
		goto l
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iR
	if iR != 0 {
		bM = dx
		bN = ct
		goto l
	}
	iW = az
	iX = dx
	iY = ct
	goto ai
ak:
	cu = 0
	H = iJ
	af = cu
	ag = iK
	ah = g
	ai = iL
	aj = cu
	ak = iM
	al = iN
	am = cu
	an = cu
	goto e
bR:
	ct = Fn592(m, ay, az, 0)
	a = m.M
	if ct != 0 {
		goto bQ
	}
	iJ = ay
	iK = az
	iL = ix
	iM = iw
	iN = f
	goto ak
by:
	ej = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+52))
	el = *(*int32)(unsafe.Add(a, uint32(ej)+56))
	if el == 0 {
		goto al
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if em == 0 {
		goto al
	}
	j8 = m.T0[em].(func(*base.Module, int32, int32) int32)(m, s, z)
	a = m.M
	f = j8
am:
	if f != 0 {
		goto bS
	}
	iJ = s
	iK = z
	iL = ei
	iM = eh
	iN = 0
	goto ak
al:
	if ek == 0 {
		goto bT
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if j9 != 0 {
		ka = Fn536(m, s, z)
		a = m.M
		f = ka
		goto am
	}
bT:
	kb = Fn537(m, s, z)
	a = m.M
	f = kb
	goto am
bS:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		goto an
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto ao
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	kc = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[5])))
	kd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if es == 0 {
		goto bU
	}
	ke = m.T0[es].(func(*base.Module, int32, int32) int32)(m, d, er)
	a = m.M
	u = ke
bV:
	if u != 0 {
		goto bW
	}
	bq = 1083
	goto h
bU:
	kf = m.Env.PyObject_GetAttr(m, d, er)
	a = m.M
	u = kf
	goto bV
bW:
	kg = m.G31
	if u == kg {
		goto ap
	}
	kh = m.G30
	if u == kh {
		goto ap
	}
	ki = m.G5
	if u != ki {
		goto bX
	}
ap:
	kj = m.G31
	ev = base.B2i32(u == kj)
bY:
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	kk = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[6])))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if ev == 0 {
		goto bZ
	}
	if b4 == 0 {
		goto b0
	}
	km = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	k = km
b1:
	if k != 0 {
		goto b2
	}
	bq = 1084
	goto h
bX:
	et = 0
	eu = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if et <= eu {
		ev = eu
		goto bY
	}
	dz = u
	dA = 1083
	dB = et
	goto S
b3:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[7])))
	ay = m.Env.PyNumber_Add(m, f, oh)
	a = m.M
	if ay != 0 {
		goto b4
	}
	bq = 1089
	goto h
b5:
	iq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iq {
		goto ar
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ir
	if ir != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	dv = 0
	is = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < is {
		bM = dv
		bN = cn
		goto l
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = it
	if it != 0 {
		bM = dv
		bN = cn
		goto l
	}
	iW = ax
	iX = dv
	iY = cn
	goto ai
as:
	co = 0
	I = im
	J = in
	K = g
	L = co
	N = co
	O = co
	P = io
	Q = f
	R = ip
	S = co
	goto f
b6:
	il = 0
	cn = Fn592(m, aw, ax, il)
	a = m.M
	if cn != 0 {
		goto b5
	}
	im = aw
	in = ax
	io = 1087
	ip = il
	goto as
at:
	bL = 0
	bh = ij
	bi = g
	bj = bL
	bk = bL
	bl = bL
	bm = ik
	bn = f
	bo = bL
	bp = bL
	goto L
m:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto au
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if bH == 0 {
		goto b7
	}
	ds = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[8])))
	h3 = m.Env.PyNumber_Add(m, f, nR)
	a = m.M
	if h3 == ds {
		goto b8
	}
	cm = 0
	T = g
	U = cm
	V = ds
	W = cm
	X = h3
	Y = f
	Z = cm
	aa = cm
	goto c
av:
	bH = 1
	goto m
bZ:
	if b4 == 0 {
		goto b9
	}
	kC = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	ac = kC
ca:
	if ac != 0 {
		goto cb
	}
	bq = 1092
	goto h
b0:
	kn = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	k = kn
	goto b1
b2:
	ko = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[9])))
	if k == ey {
		goto av
	}
	cO = 0
	kp = m.G5
	if k == kp {
		bH = cO
		goto m
	}
	kq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kr = m.G17
	if kq != kr {
		goto cc
	}
	ks = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ks != 1 {
		bH = cO
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = bu & 32
	ez = int32(uint32(bu)>>2) & 7
	if ez == 1 {
		goto cd
	}
	if ez != 2 {
		goto ce
	}
	if cP == 0 {
		goto cf
	}
	if bu&64 != 0 {
		goto cg
	}
	eA = 28
ch:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(k+eA))))
	bv = kt
v:
	if bv == 70 {
		goto av
	}
	bH = cO
	goto m
cc:
	eE = 0
	kB = m.Env.PyObject_RichCompare(m, k, ey, int32(2))
	a = m.M
	eF = Fn424(m, kB)
	a = m.M
	if eE <= eF {
		bH = eF
		goto m
	}
	dz = k
	dA = 1084
	dB = eE
	goto S
ce:
	if cP == 0 {
		goto ci
	}
	if bu&64 != 0 {
		goto cj
	}
	eC = 28
ck:
	eD = k + eC
cl:
	kA = *(*int32)(unsafe.Add(a, uint32(eD)))
	bv = kA
	goto v
cf:
	kx = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(kx))))
	bv = ky
	goto v
cd:
	if cP == 0 {
		goto cm
	}
	if bu&64 != 0 {
		goto cn
	}
	eB = 28
co:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(k+eB))))
	bv = ku
	goto v
cg:
	eA = 20
	goto ch
cm:
	kv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	bv = kw
	goto v
cn:
	eB = 20
	goto co
ci:
	kz = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eD = kz
	goto cl
cj:
	eC = 20
	goto ck
b9:
	kD = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	ac = kD
	goto ca
cb:
	kE = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[10])))
	kF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if eH == 0 {
		goto cp
	}
	kG = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, d, eG)
	a = m.M
	ap = kG
cq:
	if ap == 0 {
		goto aw
	}
	eI = m.Env.PyObject_Size(m, ap)
	a = m.M
	if eI == -1 {
		h0 = ap
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ay:
	aQ = m.Env.PyLong_FromSsize_t(m, eI)
	a = m.M
	if aQ == 0 {
		goto aw
	}
	b = Fn627(m, ac, aQ)
	a = m.M
	if b == 0 {
		h0 = aQ
		goto ax
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto az
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto aA
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	kI = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[6])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eQ == 0 {
		goto cr
	}
	kK = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	aq = kK
cs:
	if aq != 0 {
		goto ct
	}
	dC = 1097
	dD = b
	goto R
cp:
	kH = m.Env.PyObject_GetAttr(m, d, eG)
	a = m.M
	ap = kH
	goto cq
aw:
	ij = ac
	ik = 1092
	goto at
ax:
	im = ac
	in = h0
	io = 1092
	ip = 0
	goto as
cr:
	kL = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	aq = kL
	goto cs
ct:
	eR = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[11])))
	eS = Fn560(m, aq, kN)
	a = m.M
	if !(eR <= eS) {
		iy = aq
		iz = b
		iA = 1097
		iB = f
		iC = eR
		goto bz
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	if eS == 0 {
		goto aC
	}
	eV = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[12])))
	eW = Fn403(m, b, kP)
	a = m.M
	if eV <= eW {
		goto cu
	}
	br = 1097
	bs = b
	bt = eV
	goto g
i:
	aA = a4
	aB = a5
	aC = 0
	aD = b
	aE = a6
	aF = e
	aG = a7
	goto d
T:
	H = dn
	af = do
	ag = 0
	ah = g
	ai = b
	aj = dp
	ak = dq
	al = f
	am = e
	an = dr
	goto e
w:
	hZ = 0
	dn = cj
	do = hZ
	dp = hZ
	dq = ck
	dr = cl
	goto T
aD:
	hY = 0
	bh = hV
	bi = g
	bj = hY
	bk = b
	bl = hY
	bm = hW
	bn = f
	bo = e
	bp = hX
	goto L
aE:
	hV = hT
	hW = hU
	hX = 0
	goto aD
U:
	hS = 0
	a4 = dm
	a5 = g
	a6 = hS
	a7 = hS
	goto i
aF:
	hT = C
	hU = 1114
	goto aE
aG:
	hR = 0
	I = hM
	J = hN
	K = g
	L = hO
	N = b
	O = hR
	P = hP
	Q = f
	R = hQ
	S = hR
	goto f
a:
	b8 = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[11])))
	f1 = Fn560(m, e, mp)
	a = m.M
	if b8 <= f1 {
		goto cv
	}
	a4 = 1110
	a5 = g
	a6 = b8
	a7 = 0
	goto i
aC:
	kQ = m.G31
	if ab == kQ {
		goto aH
	}
	kR = m.G30
	if ab == kR {
		goto aH
	}
	kS = m.G5
	if ab != kS {
		goto cw
	}
aH:
	kT = m.G31
	e0 = base.B2i32(ab == kT)
cx:
	if e0 != 0 {
		goto cy
	}
	kU = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[13])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < e1 {
		e = cQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e1 + 1
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[13])))
	e = kW
	goto a
cu:
	if eW == 0 {
		goto aC
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eX {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 1
	e = b
	goto a
cw:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto cx
	}
	br = 1100
	bs = b
	bt = eY
	goto g
cy:
	kX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[10])))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if e3 == 0 {
		goto cz
	}
	kZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, d, e2)
	a = m.M
	l = kZ
cA:
	cR = 0
	if l != 0 {
		goto cB
	}
	br = 1103
	bs = b
	bt = cR
	goto g
cz:
	k0 = m.Env.PyObject_GetAttr(m, d, e2)
	a = m.M
	l = k0
	goto cA
cB:
	k1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[14])))
	if l == e4 {
		goto aI
	}
	cS = 0
	k2 = m.G5
	if l == k2 {
		by = cS
		goto x
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	k4 = m.G17
	if k3 != k4 {
		goto cC
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k5 != 1 {
		by = cS
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cT = bw & 32
	e5 = int32(uint32(bw)>>2) & 7
	if e5 == 1 {
		goto cD
	}
	if e5 != 2 {
		goto cE
	}
	if cT == 0 {
		goto cF
	}
	if bw&64 != 0 {
		goto cG
	}
	e6 = 28
cH:
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(l+e6))))
	bx = k6
y:
	if bx == 48 {
		goto aI
	}
	by = cS
x:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	lf = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[13])))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by == 0 {
		goto cI
	}
	lg = m.G36
	if b5 != lg {
		goto cJ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cU&1 == 0 {
		goto cK
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		o = ad
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fe + 1
	o = ad
aK:
	lX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lY = m.G36
	lZ = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[15])))
	if lX != lY {
		goto cL
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cZ&1 == 0 {
		goto cM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if fG <= 1073741823 {
		goto cN
	}
	q = o
V:
	fP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mc = m.G36
	md = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[13])))
	if fP != mc {
		goto cO
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if c1&1 == 0 {
		goto cP
	}
	me = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = me
n:
	if A != 0 {
		goto cQ
	}
	fV = q
	fW = 1105
cR:
	c2 = 0
	hM = c2
	hN = fV
	hO = c2
	hP = fW
	hQ = c2
	goto aG
aI:
	by = 1
	goto x
cC:
	fa = 0
	le = m.Env.PyObject_RichCompare(m, l, e4, int32(2))
	a = m.M
	fb = Fn424(m, le)
	a = m.M
	if fa <= fb {
		by = fb
		goto x
	}
	iD = l
	iE = b
	iF = fa
	iG = 1103
	iH = f
	iI = 0
	goto bA
cE:
	if cT == 0 {
		goto cS
	}
	if bw&64 != 0 {
		goto cT
	}
	e8 = 28
cU:
	e9 = l + e8
cV:
	ld = *(*int32)(unsafe.Add(a, uint32(e9)))
	bx = ld
	goto y
cF:
	la = *(*int32)(unsafe.Add(a, uint32(l)+28))
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(la))))
	bx = lb
	goto y
cD:
	if cT == 0 {
		goto cW
	}
	if bw&64 != 0 {
		goto cX
	}
	e7 = 28
cY:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+e7))))
	bx = k7
	goto y
cG:
	e6 = 20
	goto cH
cW:
	k8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	bx = k9
	goto y
cX:
	e7 = 20
	goto cY
cS:
	lc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	e9 = lc
	goto cV
cT:
	e8 = 20
	goto cU
aL:
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	e = f0
	goto a
cQ:
	fX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fX {
		e = A
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fY
	if fY != 0 {
		e = A
		goto a
	}
	fZ = q
	f0 = A
	goto aL
o:
	if aT != 0 {
		o = aT
		goto aK
	}
	br = 1105
	bs = b
	bt = cR
	goto g
j:
	if j != 0 {
		goto cZ
	}
	br = 1108
	bs = b
	bt = cR
	goto g
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fh != 0 {
		goto c1
	}
	fm = fl
c2:
	lA = m.Env.PyLong_FromLong(m, fm+-1)
	a = m.M
	j = lA
	goto j
c3:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ff != 0 {
		goto c4
	}
	fk = fj
c5:
	lz = m.Env.PyLong_FromLong(m, fk+1)
	a = m.M
	aT = lz
	goto o
cI:
	lp = m.G36
	if b5 != lp {
		goto c6
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cV&1 == 0 {
		goto c7
	}
	lq = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = lq
	goto j
cJ:
	lm = m.G35
	if b5 != lm {
		goto c8
	}
	oA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ln = m.Env.PyFloat_FromDouble(m, base.F64_add(oA, float64(1)))
	a = m.M
	aT = ln
	goto o
cK:
	ff = cU & 2
	fg = int32(uint32(cU) >> 3)
	if fg == 1 {
		goto c3
	}
	if fg != 2 {
		goto c9
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	jo = oo<<30 | op
	if ff != 0 {
		goto da
	}
	jp = jo
db:
	lh = m.Env.PyLong_FromLongLong(m, jp+1)
	a = m.M
	aT = lh
	goto o
c9:
	li = m.G36
	lj = *(*int32)(unsafe.Add(a, uint32(li)+48))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	aT = ll
	goto o
da:
	jp = 0 - jo
	goto db
c8:
	lo = m.Env.PyNumber_Add(m, b, ad)
	a = m.M
	aT = lo
	goto o
c6:
	lw = m.G35
	if b5 != lw {
		goto dc
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lx = m.Env.PyFloat_FromDouble(m, base.F64_add(oB, float64(-1)))
	a = m.M
	j = lx
	goto j
c7:
	fh = cV & 2
	fi = int32(uint32(cV) >> 3)
	if fi == 1 {
		goto c0
	}
	if fi != 2 {
		goto dd
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	jq = oq<<30 | or
	if fh != 0 {
		goto de
	}
	jr = jq
df:
	lr = m.Env.PyLong_FromLongLong(m, jr+-1)
	a = m.M
	j = lr
	goto j
dd:
	ls = m.G36
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+48))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	lv = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	j = lv
	goto j
de:
	jr = 0 - jq
	goto df
dc:
	ly = m.Env.PyNumber_Subtract(m, b, ad)
	a = m.M
	j = ly
	goto j
c4:
	fk = 0 - fj
	goto c5
c1:
	fm = 0 - fl
	goto c2
cZ:
	lB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lC = m.G36
	lD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[15])))
	if lB != lC {
		goto dg
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cW&1 == 0 {
		goto dh
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if fo <= 1073741823 {
		goto di
	}
	p = j
W:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lM = m.G36
	lN = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[13])))
	if fx != lM {
		goto dj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cY&1 == 0 {
		goto dk
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fy {
		bA = aR
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy + 1
	bA = aR
aM:
	fD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fD {
		e = bA
		goto a
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fE
	if fE != 0 {
		e = bA
		goto a
	}
	fZ = p
	f0 = bA
	goto aL
aN:
	if 1073741823 < cX {
		p = b6
		goto W
	}
	fw = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fw
	if fw != 0 {
		p = b6
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = b6
	goto W
z:
	if bz != 0 {
		goto dl
	}
	cp = j
	cq = b
	cr = 1108
	cs = f
	goto J
dm:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fq != 0 {
		goto dn
	}
	ft = fs
do:
	fu = 3
	fv = base.I32_rem_s(ft, fu)
	lK = m.Env.PyLong_FromLong(m, fv>>31&fu+fv)
	a = m.M
	bz = lK
	goto z
dg:
	lJ = m.Env.PyNumber_Remainder(m, j, fn)
	a = m.M
	bz = lJ
	goto z
dh:
	fq = cW & 2
	fr = int32(uint32(cW) >> 3)
	if fr == 1 {
		goto dm
	}
	if fr != 2 {
		goto dp
	}
	os = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	js = os<<30 | ot
	if fq != 0 {
		goto dq
	}
	jt = js
dr:
	ju = 3
	jv = base.I64_rem_s(jt, ju)
	lE = m.Env.PyLong_FromLongLong(m, jv>>63&ju+jv)
	a = m.M
	bz = lE
	goto z
di:
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	cX = fp
	b6 = j
	goto aN
dp:
	lF = m.G36
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+48))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+12))
	lI = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, j, fn)
	a = m.M
	bz = lI
	goto z
dq:
	jt = 0 - js
	goto dr
dn:
	ft = 0 - fs
	goto do
dl:
	lL = *(*int32)(unsafe.Add(a, uint32(j)))
	cX = lL
	b6 = bz
	goto aN
p:
	if aS != 0 {
		bA = aS
		goto aM
	}
	fV = p
	fW = 1108
	goto cR
ds:
	fB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fz != 0 {
		goto dt
	}
	fC = fB
du:
	lW = m.Env.PyLong_FromLong(m, fC+1)
	a = m.M
	aS = lW
	goto p
dj:
	lT = m.G35
	if fx != lT {
		goto dv
	}
	oC = *(*float64)(unsafe.Add(a, uint32(p)+8))
	lU = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(1)))
	a = m.M
	aS = lU
	goto p
dk:
	fz = cY & 2
	fA = int32(uint32(cY) >> 3)
	if fA == 1 {
		goto ds
	}
	if fA != 2 {
		goto dw
	}
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	jw = ou<<30 | ov
	if fz != 0 {
		goto dx
	}
	jx = jw
dy:
	lO = m.Env.PyLong_FromLongLong(m, jx+1)
	a = m.M
	aS = lO
	goto p
dw:
	lP = m.G36
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+48))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.T0[lR].(func(*base.Module, int32, int32) int32)(m, p, aR)
	a = m.M
	aS = lS
	goto p
dx:
	jx = 0 - jw
	goto dy
dv:
	lV = m.Env.PyNumber_Add(m, p, aR)
	a = m.M
	aS = lV
	goto p
dt:
	fC = 0 - fB
	goto du
aO:
	if 1073741823 < c0 {
		q = b7
		goto V
	}
	fO = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		q = b7
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = b7
	goto V
A:
	if bB != 0 {
		goto dz
	}
	cp = o
	cq = b
	cr = 1105
	cs = f
	goto J
dA:
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fI != 0 {
		goto dB
	}
	fL = fK
dC:
	fM = 3
	fN = base.I32_rem_s(fL, fM)
	ma = m.Env.PyLong_FromLong(m, fN>>31&fM+fN)
	a = m.M
	bB = ma
	goto A
cL:
	l9 = m.Env.PyNumber_Remainder(m, o, fF)
	a = m.M
	bB = l9
	goto A
cM:
	fI = cZ & 2
	fJ = int32(uint32(cZ) >> 3)
	if fJ == 1 {
		goto dA
	}
	if fJ != 2 {
		goto dD
	}
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	jy = ow<<30 | ox
	if fI != 0 {
		goto dE
	}
	jz = jy
dF:
	jA = 3
	jB = base.I64_rem_s(jz, jA)
	l4 = m.Env.PyLong_FromLongLong(m, jB>>63&jA+jB)
	a = m.M
	bB = l4
	goto A
cN:
	fH = fG + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	c0 = fH
	b7 = o
	goto aO
dD:
	l5 = m.G36
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	l8 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, o, fF)
	a = m.M
	bB = l8
	goto A
dE:
	jz = 0 - jy
	goto dF
dB:
	fL = 0 - fK
	goto dC
dz:
	mb = *(*int32)(unsafe.Add(a, uint32(o)))
	c0 = mb
	b7 = bB
	goto aO
dG:
	fT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fR != 0 {
		goto dH
	}
	fU = fT
dI:
	mn = m.Env.PyLong_FromLong(m, fU+-1)
	a = m.M
	A = mn
	goto n
cO:
	mk = m.G35
	if fP != mk {
		goto dJ
	}
	oD = *(*float64)(unsafe.Add(a, uint32(q)+8))
	ml = m.Env.PyFloat_FromDouble(m, base.F64_add(oD, float64(-1)))
	a = m.M
	A = ml
	goto n
cP:
	fR = c1 & 2
	fS = int32(uint32(c1) >> 3)
	if fS == 1 {
		goto dG
	}
	if fS != 2 {
		goto dK
	}
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	oz = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	jC = oy<<30 | oz
	if fR != 0 {
		goto dL
	}
	jD = jC
dM:
	mf = m.Env.PyLong_FromLongLong(m, jD+-1)
	a = m.M
	A = mf
	goto n
dK:
	mg = m.G36
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+48))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	mj = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, q, fQ)
	a = m.M
	A = mj
	goto n
dL:
	jD = 0 - jC
	goto dM
dJ:
	mm = m.Env.PyNumber_Subtract(m, q, fQ)
	a = m.M
	A = mm
	goto n
dH:
	fU = 0 - fT
	goto dI
cv:
	if f1 == 0 {
		goto dN
	}
	mq = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[14])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f2 {
		B = c3
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = f2 + 1
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[14])))
	B = ms
dO:
	aU = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if aU != 0 {
		goto dP
	}
	a4 = 1112
	a5 = g
	a6 = b8
	a7 = B
	goto i
X:
	hM = C
	hN = dk
	hO = dl
	hP = 1114
	hQ = e
	goto aG
aP:
	hL = 0
	dn = D
	do = hL
	dp = gF
	dq = 1117
	dr = hL
	goto T
B:
	hK = 0
	I = cf
	J = cg
	K = g
	L = hK
	N = b
	O = hK
	P = ch
	Q = f
	R = e
	S = ci
	goto f
q:
	a2 = Fn592(m, f, i, 0)
	a = m.M
	if a2 != 0 {
		goto dQ
	}
	aA = 1126
	aB = y
	aC = v
	aD = b
	aE = h
	aF = e
	aG = i
	goto d
aQ:
	t = m.Env.PyList_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto dR
	}
	aA = 1124
	aB = r
	aC = bE
	aD = b
	aE = h
	aF = e
	aG = i
	goto d
Y:
	np = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nq = m.G43
	if np == nq {
		goto dS
	}
	g6 = c + 100
	bG = F
	a1 = 0
	g7 = -2147483648
dT:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g8
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a1
	g9 = Fn400(m, bG, g6, g7)
	a = m.M
	if a1 == g8 {
		goto Z
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ha {
		goto Z
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hb
	if hb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	hc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hc {
		goto aR
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hd
	if hd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aR:
	nr = m.G5
	if g9 != 0 {
		goto dU
	}
	a4 = 1123
	a5 = nr
	a6 = h
	a7 = i
	goto i
aS:
	nk = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nk
	nl = m.G1
	nm = m.G10
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, nl+82676, c+48)
	a = m.M
	cf = 0
	cg = w
	ch = 1118
	ci = E
	goto B
aT:
	nf = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nf
	ng = m.G1
	nh = m.G10
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+82676, c+32)
	a = m.M
	cj = D
	ck = 1117
	cl = 0
	goto w
b:
	bE = 0
	gW = Fn393(m, b, e)
	a = m.M
	if bE <= gW {
		goto dV
	}
	aA = 1119
	aB = g
	aC = bE
	aD = b
	aE = h
	aF = e
	aG = i
	goto d
dN:
	mB = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[10])))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if gg == 0 {
		goto dW
	}
	mD = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, d, gf)
	a = m.M
	at = mD
dX:
	if at != 0 {
		goto dY
	}
	a4 = 1113
	a5 = g
	a6 = b8
	a7 = 0
	goto i
dP:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[14])))
	aV = m.Env.PyNumber_Multiply(m, mu, aU)
	a = m.M
	if aV == 0 {
		cj = aU
		ck = 1112
		cl = B
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f3 {
		goto aU
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f4
	if f4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aU:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[16])))
	ar = m.Env.PyNumber_Add(m, mw, aV)
	a = m.M
	if ar == 0 {
		cf = 0
		cg = aV
		ch = 1112
		ci = B
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f5 {
		goto aV
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f6
	if f6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aV:
	mx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[10])))
	my = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if f8 == 0 {
		goto dZ
	}
	mz = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	as = mz
d0:
	f9 = 1112
	if as == 0 {
		cj = ar
		ck = f9
		cl = B
		goto w
	}
	ga = 0
	b9 = Fn592(m, ar, as, ga)
	a = m.M
	if b9 != 0 {
		goto d1
	}
	H = ar
	af = ga
	ag = as
	ah = g
	ai = b
	aj = 0
	ak = f9
	al = f
	am = e
	an = B
	goto e
dZ:
	mA = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	as = mA
	goto d0
d1:
	gb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aW:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		h = b9
		i = B
		goto b
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ge
	if ge != 0 {
		h = b9
		i = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	h = b9
	i = B
	goto b
dW:
	mE = m.Env.PyObject_GetAttr(m, d, gf)
	a = m.M
	at = mE
	goto dX
dY:
	gh = m.Env.PyObject_Size(m, at)
	a = m.M
	if gh == -1 {
		hT = at
		hU = 1113
		goto aE
	}
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto aX
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	aW = m.Env.PyLong_FromSsize_t(m, gh)
	a = m.M
	if aW == 0 {
		dm = 1113
		goto U
	}
	gk = 0
	gl = Fn597(m, e, aW)
	a = m.M
	if !(gk <= gl) {
		hV = aW
		hW = 1113
		hX = gk
		goto aD
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gm {
		goto aY
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gn
	if gn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aY:
	mF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[10])))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gl == 0 {
		goto d2
	}
	if cb == 0 {
		goto d3
	}
	mH = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	C = mH
d4:
	if C != 0 {
		goto d5
	}
	dm = 1114
	goto U
d2:
	if cb == 0 {
		goto d6
	}
	mS = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	D = mS
d7:
	if D != 0 {
		goto d8
	}
	dm = 1117
	goto U
d3:
	mI = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	C = mI
	goto d4
d5:
	mJ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[10])))
	mK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if gq == 0 {
		goto d9
	}
	mL = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, d, gp)
	a = m.M
	au = mL
ea:
	if au == 0 {
		goto aF
	}
	gr = m.Env.PyObject_Size(m, au)
	a = m.M
	if gr != -1 {
		goto eb
	}
	dk = au
	dl = 0
	goto X
d9:
	mM = m.Env.PyObject_GetAttr(m, d, gp)
	a = m.M
	au = mM
	goto ea
eb:
	gs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aZ:
	aX = m.Env.PyLong_FromSsize_t(m, gr)
	a = m.M
	if aX == 0 {
		goto aF
	}
	c4 = 0
	aY = Fn628(m, e, aX, c4)
	a = m.M
	if aY == c4 {
		dk = aX
		dl = c4
		goto X
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gu {
		goto a0
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gv
	if gv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[14])))
	aZ = m.Env.PyNumber_Multiply(m, mO, aY)
	a = m.M
	if aZ == 0 {
		gw = 0
		dn = aY
		do = C
		dp = gw
		dq = 1114
		dr = gw
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gx {
		goto a1
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gy
	if gy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	c5 = 0
	c6 = Fn592(m, C, aZ, c5)
	a = m.M
	if c6 == c5 {
		dk = aZ
		dl = c5
		goto X
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto a2
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a2:
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gB {
		goto a3
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gC
	if gC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a3:
	mP = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[2])))
	gD = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gD {
		h = c7
		i = c6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gD + 1
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[2])))
	h = mR
	i = c6
	goto b
d6:
	mT = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	D = mT
	goto d7
d8:
	gE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gE)+56))
	if c8 == 0 {
		goto aT
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if mU == 0 {
		goto aT
	}
	gF = 0
	gG = m.G5
	bC = m.Env.PySlice_New(m, gG, e, gG)
	a = m.M
	if bC == gF {
		goto aP
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	E = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, D, bC)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gH {
		goto a4
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gI
	if gI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a4:
	if E == 0 {
		goto aP
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gJ {
		goto a5
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gK
	if gK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a5:
	mW = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[10])))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if gM == 0 {
		goto ec
	}
	mY = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, d, gL)
	a = m.M
	w = mY
ed:
	if w != 0 {
		goto ee
	}
	a4 = 1118
	a5 = g
	a6 = 0
	a7 = E
	goto i
ec:
	mZ = m.Env.PyObject_GetAttr(m, d, gL)
	a = m.M
	w = mZ
	goto ed
ee:
	gN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gN)+56))
	if c9 == 0 {
		goto aS
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if m0 == 0 {
		goto aS
	}
	gO = 1118
	da = 0
	gP = m.G5
	bD = m.Env.PySlice_New(m, e, gP, gP)
	a = m.M
	if bD == da {
		cf = da
		cg = w
		ch = gO
		ci = E
		goto B
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	a0 = m.T0[m1].(func(*base.Module, int32, int32) int32)(m, w, bD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a6:
	if a0 == 0 {
		cf = da
		cg = w
		ch = gO
		ci = E
		goto B
	}
	gS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[16])))
	cc = m.Env.PyNumber_Add(m, m3, a0)
	a = m.M
	if cc == 0 {
		cj = a0
		ck = 1118
		cl = E
		goto w
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		h = cc
		i = E
		goto b
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		h = cc
		i = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	h = cc
	i = E
	goto b
dV:
	if gW == 0 {
		goto ef
	}
	m4 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[2])))
	gX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gX {
		y = g
		v = db
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gX + 1
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[2])))
	y = g
	v = m6
	goto q
ef:
	m7 = m.G5
	if g != m7 {
		r = g
		goto aQ
	}
	gY = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[17])))
	dc = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[18])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, m8, dc, m9)
	a = m.M
	if bF == 0 {
		goto eg
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gZ {
		F = bF
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gZ + 1
	F = bF
	goto Y
eg:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto a8
	}
	na = m.G11
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.G5
	nd = m.Env.PyErr_GivenExceptionMatches(m, g0, nb)
	a = m.M
	if nd != 0 {
		goto eh
	}
	aA = 1123
	aB = nc
	aC = bE
	aD = b
	aE = h
	aF = e
	aG = i
	goto d
a8:
	ne = m.G5
	g1 = Fn411(m, dc)
	a = m.M
	if g1 != 0 {
		F = g1
		goto Y
	}
	aA = 1123
	aB = ne
	aC = bE
	aD = b
	aE = h
	aF = e
	aG = i
	goto d
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dS:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g2 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g2 + 1
ei:
	g3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g3 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g3 + 1
ej:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	g6 = c + 96
	bG = dd
	a1 = de
	g7 = 1
	goto dT
dU:
	ns = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < he {
		goto ba
	}
	nt = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = hf
	if hf != 0 {
		goto ba
	}
	nu = m.G5
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
ba:
	r = g9
	goto aQ
dR:
	nv = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[19])))
	hg = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hg {
		hh = df
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hg + 1
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[19])))
	hh = nx
ek:
	hi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hh
	ny = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[20])))
	hj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hj {
		hk = hi
		hl = dg
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hj + 1
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[20])))
	nB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hk = nB
	hl = nA
el:
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = hl
	nC = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[21])))
	nD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if hn == 0 {
		goto em
	}
	nE = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, r, hm)
	a = m.M
	G = nE
en:
	ho = 1124
	hp = 0
	if G != 0 {
		goto eo
	}
	I = 0
	J = t
	K = r
	L = hp
	N = b
	O = h
	P = ho
	Q = f
	R = e
	S = i
	goto f
em:
	nF = m.Env.PyObject_GetAttr(m, r, hm)
	a = m.M
	G = nF
	goto en
eo:
	hq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+52))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if hs == 0 {
		goto bb
	}
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if ht == 0 {
		goto bb
	}
	nG = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, t, G)
	a = m.M
	x = nG
bc:
	if x == 0 {
		I = G
		J = t
		K = r
		L = hp
		N = b
		O = h
		P = ho
		Q = f
		R = e
		S = i
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto bd
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto be
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	dh = 0
	di = 1124
	ae = Fn395(m, b, e, dh)
	a = m.M
	if ae != 0 {
		goto ep
	}
	H = x
	af = 0
	ag = dh
	ah = r
	ai = b
	aj = h
	ak = di
	al = f
	am = e
	an = i
	goto e
bb:
	if hr == 0 {
		goto eq
	}
	nH = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	if nH != 0 {
		nI = Fn536(m, t, G)
		a = m.M
		x = nI
		goto bc
	}
eq:
	nJ = Fn537(m, t, G)
	a = m.M
	x = nJ
	goto bc
ep:
	nK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[22])))
	nL = m.G5
	if dj == nL {
		goto er
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	nN = m.G17
	if hy == nN {
		goto bf
	}
	if nM&268435456 == 0 {
		goto bf
	}
er:
	nO = m.Env.PyNumber_Remainder(m, dj, ae)
	a = m.M
	av = nO
es:
	if av == 0 {
		H = x
		af = ae
		ag = dh
		ah = r
		ai = b
		aj = h
		ak = di
		al = f
		am = e
		an = i
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto bg
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA
	if hA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bg:
	cd = m.Env.PyNumber_Add(m, x, av)
	a = m.M
	if cd != 0 {
		goto et
	}
	H = x
	af = 0
	ag = av
	ah = r
	ai = b
	aj = h
	ak = di
	al = f
	am = e
	an = i
	goto e
bf:
	nP = m.Env.PyUnicode_Format(m, dj, ae)
	a = m.M
	av = nP
	goto es
et:
	hB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hB {
		goto bh
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hC
	if hC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bh:
	hD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hD {
		y = r
		v = cd
		goto q
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hE
	if hE != 0 {
		y = r
		v = cd
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	y = r
	v = cd
	goto q
dQ:
	a3 = Fn592(m, a2, h, 0)
	a = m.M
	if a3 == 0 {
		bh = a2
		bi = y
		bj = v
		bk = b
		bl = h
		bm = 1126
		bn = f
		bo = e
		bp = i
		goto L
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto bi
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bi:
	hH = 0
	ce = Fn592(m, a3, v, hH)
	a = m.M
	if ce == 0 {
		I = hH
		J = a3
		K = y
		L = v
		N = b
		O = h
		P = 1126
		Q = f
		R = e
		S = i
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hI {
		T = y
		U = v
		V = b
		W = h
		X = ce
		Y = f
		Z = e
		aa = i
		goto c
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hJ
	if hJ != 0 {
		T = y
		U = v
		V = b
		W = h
		X = ce
		Y = f
		Z = e
		aa = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	T = y
	U = v
	V = b
	W = h
	X = ce
	Y = f
	Z = e
	aa = i
	goto c
b7:
	nS = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[6])))
	nT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if h5 == 0 {
		goto eu
	}
	nU = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, d, h4)
	a = m.M
	n = nU
ev:
	if n != 0 {
		goto ew
	}
	bq = 1086
	goto h
b8:
	dC = 1085
	dD = ds
	goto R
eu:
	nV = m.Env.PyObject_GetAttr(m, d, h4)
	a = m.M
	n = nV
	goto ev
ew:
	nW = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[23])))
	if n == h6 {
		goto bj
	}
	dt = 0
	nX = m.G5
	if n == nX {
		bK = dt
		goto C
	}
	nY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nZ = m.G17
	if nY != nZ {
		goto ex
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if n0 != 1 {
		bK = dt
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	du = bI & 32
	h7 = int32(uint32(bI)>>2) & 7
	if h7 == 1 {
		goto ey
	}
	if h7 != 2 {
		goto ez
	}
	if du == 0 {
		goto eA
	}
	if bI&64 != 0 {
		goto eB
	}
	h8 = 28
eC:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(n+h8))))
	bJ = n1
D:
	if bJ == 110 {
		goto bj
	}
	bK = dt
C:
	ie = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ie {
		goto bk
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ig
	if ig != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	if bK == 0 {
		goto b3
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[24])))
	aw = m.Env.PyNumber_Add(m, f, ob)
	a = m.M
	if aw != 0 {
		goto eD
	}
	bq = 1087
	goto h
bj:
	bK = 1
	goto C
ex:
	ic = 0
	n9 = m.Env.PyObject_RichCompare(m, n, h6, int32(2))
	a = m.M
	id = Fn424(m, n9)
	a = m.M
	if ic <= id {
		bK = id
		goto C
	}
	dz = n
	dA = 1086
	dB = ic
	goto S
ez:
	if du == 0 {
		goto eE
	}
	if bI&64 != 0 {
		goto eF
	}
	ia = 28
eG:
	ib = n + ia
eH:
	n8 = *(*int32)(unsafe.Add(a, uint32(ib)))
	bJ = n8
	goto D
eA:
	n5 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(n5))))
	bJ = n6
	goto D
ey:
	if du == 0 {
		goto eI
	}
	if bI&64 != 0 {
		goto eJ
	}
	h9 = 28
eK:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+h9))))
	bJ = n2
	goto D
eB:
	h8 = 20
	goto eC
eI:
	n3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	bJ = n4
	goto D
eJ:
	h9 = 20
	goto eK
eE:
	n7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ib = n7
	goto eH
eF:
	ia = 20
	goto eG
eD:
	oc = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[10])))
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if ii == 0 {
		goto eL
	}
	oe = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	ax = oe
eM:
	if ax != 0 {
		goto b6
	}
	ij = aw
	ik = 1087
	goto at
eL:
	of = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	ax = of
	goto eM
b4:
	oi = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[10])))
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if iv == 0 {
		goto eN
	}
	ok = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, d, iu)
	a = m.M
	az = ok
eO:
	iw = 1089
	ix = 0
	if az != 0 {
		goto bR
	}
	cp = ay
	cq = ix
	cr = iw
	cs = f
	goto J
eN:
	ol = m.Env.PyObject_GetAttr(m, d, iu)
	a = m.M
	az = ol
	goto eO
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, hB, b, c, hC, hD, cv, hE, hF, hG, hH, hI, cw, cx, hJ, bK int32
	var hK, aO, cy, cz, hL, hM, hN, bL, hO, cA, hP, hQ, cB, cC, cD, cE int32
	var cF, cG, cH, ai, hR, cI, hS, cJ, hT, hU, r, cK, cL, cM, cN, hV int32
	var hW, ba, bb, cO, cP, cQ, cR, aP, cS, cT, az, hX, s, cU, cV, cW int32
	var cX, cY, cZ, c0, hY, hZ, t, c1, c2, c3, c4, h0, h1, h2, h3, c5 int32
	var c6, c7, c8, bM, h4, bN, aj, h5, c9, bO, da, bP, db, h6, aQ, aR int32
	var aS, dc, dd, h7, bQ, h8, aT, de, df, h9, ia, ib, dg, bR, K, ic int32
	var dh, id, di, ie, ig, u, dj, dk, dl, ih, ii, aA, aB, dm, dn, bS int32
	var do, dp, L, bc, ak, bd, ij, bT, dq, dr, ds, dt, ik, il, bU, im int32
	var in, N, aU, io, du, ip, dv, iq, ir, v, dw, dx, is, dy, bV, it int32
	var dz, iu, iv, al, iw, ix, aC, aD, dA, dB, bW, dC, dD, am, be, aV int32
	var bf, w, dE, dF, dG, dH, dI, iy, iz, iA, iB, dJ, dK, dL, dM, dN int32
	var dO, iC, iD, O, bX, iE, dP, iF, dQ, iG, iH, x, dR, dS, iI, iJ int32
	var aE, aF, dT, dU, bY, dV, dW, an, aW, bg, bh, iK, aX, dX, dY, dZ int32
	var d0, d1, bZ, d2, d3, bi, iL, iM, iN, iO, iP, d4, P, d5, iQ, d6 int32
	var iR, d7, iS, iT, g, iU, iV, iW, D, d8, d9, iX, ea, iY, eb, iZ int32
	var i0, ao, ec, ed, b0, ee, ef, eg, eh, b1, i1, i2, Q, i3, ei, i4 int32
	var ej, i5, i6, R, ek, el, em, en, eo, ep, bj, i7, i8, E, eq, i9 int32
	var er, ja, es, jb, jc, ap, et, eu, b2, ev, ew, ex, ey, b3, jd, je int32
	var S, jf, ez, jg, eA, jh, ji, T, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, jj, jk, jl, bk, b4, b5, h, i, j, aY, U, jm, b6, eK, eL int32
	var jn, jo, jp, jq, jr, js, y, F, eM, eN, b7, eO, eP, eQ, jt, ju int32
	var eR, eS, jv, b8, jw, aZ, eT, eU, jx, jy, jz, b9, aq, jA, eV, jB int32
	var eW, jC, jD, z, ca, eX, eY, eZ, jE, cb, jF, a0, e0, e1, jG, jH int32
	var jI, cc, ar, jJ, e2, jK, e3, jL, jM, as, e4, e5, e6, jN, jO, bl int32
	var bm, e7, e8, e9, fa, a1, fb, aG, fc, jP, A, fd, fe, ff, fg, fh int32
	var fi, fj, fk, jQ, jR, jS, a2, fl, fm, fn, fo, jT, jU, jV, cd, at int32
	var jW, fp, ce, fq, cf, fr, jX, G, H, I, fs, ft, jY, cg, jZ, a3 int32
	var fu, fv, j0, j1, j2, ch, au, j3, fw, j4, fx, j5, j6, B, fy, fz int32
	var j7, fA, ci, j8, fB, j9, ka, av, kb, kc, bn, bo, fC, fD, fE, fF int32
	var a4, aH, fG, fH, kd, ke, kf, V, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, bp, fS, fT, fU, cj, fV, fW, k, l, n, kg, kh, fX, fY int32
	var ki, ck, kj, a5, fZ, f0, kk, kl, km, cl, aw, kn, f1, ko, f2, kp int32
	var kq, C, f3, f4, f5, kr, cm, ks, a6, f6, f7, kt, ku, kv, cn, a7 int32
	var kw, kx, bq, br, f8, f9, ga, gb, a8, aI, gc, gd, ky, kz, kA, kB int32
	var W, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, bs, gq, gr, gs int32
	var co, gt, gu, bt, gv, gw, aJ, aK, aL, gx, gy, gz, gA, gB, gC, bu int32
	var cp, gD, kC, gE, gF, gG, X, Y, Z, aa, ab, ac, ad, bv, gH, gI int32
	var ae, o, p, q, gJ, bw, gK, gL, gM, bx, gN, gO, gP, by, gQ, gR int32
	var gS, bz, gT, gU, gV, gW, kD, ax, af, kE, gX, kF, kG, kH, kI, kJ int32
	var cq, gY, cr, gZ, kK, g0, cs, g1, kL, kM, ct, g2, ay, g3, g4, kN int32
	var kO, a9, g5, g6, g7, g8, g9, ha, aM, bA, bB, kP, kQ, bC, hb, hc int32
	var hd, he, hf, hg, cu, J, hh, bD, hi, hj, hk, hl, hm, hn, d, e int32
	var bE, ho, hp, ag, ah, bF, hq, hr, bG, hs, ht, bH, hu, hv, bI, hw int32
	var hx, kR, hy, aN, bJ, kS, hz, hA int32
	_ = kQ
	f = 0
	hB = m.G0
	b = hB - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hC {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		hz = b
		hA = f
	}
a4:
	m.G0 = hz + 80
	return hA
m:
	kS = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	hz = bJ
	hA = kS
	goto a4
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3462(m, l0)
	a = m.M
	bJ = aN
	goto m
d:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bF == 0 {
		goto n
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hq {
		goto n
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hr
	if hr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
n:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bG == 0 {
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hs {
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ht
	if ht != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
o:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == 0 {
		goto p
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hu {
		goto p
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hv
	if hv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bI == 0 {
		goto q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hw {
		goto q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hx
	if hx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
q:
	kR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if kR == 0 {
		aN = b
		goto g
	}
	hy = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, hy+17888, ah, hy+1025)
	a = m.M
	aN = b
	goto g
a:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE == 0 {
		ag = d
		ah = e
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		ag = d
		ah = e
		goto d
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		ag = d
		ah = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ag = d
	ah = e
	goto d
e:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bw == gJ {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == gM {
		goto s
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gN {
		goto s
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gO
	if gO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == gP {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
t:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gS
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bz == gS {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gT {
		goto u
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU
	if gU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kD = m.G70
	if gW == gV {
		J = o
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	af = *(*int32)(unsafe.Add(a, uint32(kD)))
	if ax == af {
		goto v
	}
	kE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if gX&67108864 == 0 {
		goto a5
	}
	kF = Fn3646(m, ax, af)
	a = m.M
	ct = kF
Q:
	if ct == 0 {
		J = o
		goto h
	}
v:
	g2 = m.G1
	Fn3449(m, g2+17867, o, g2+1025)
	a = m.M
	Fn3647(m, l1, b+68, b+56, b+60)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = g3 + 1
a6:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g4
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	a9 = m.Env.PyObject_VectorcallMethod(m, kO, b, int32(-2147483647), g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g5 {
		goto R
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g6
	if g6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if a9 != 0 {
		goto a7
	}
	J = 925
h:
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = ae
	if bD == 0 {
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hi {
		goto w
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hj
	if hj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto x
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if p == 0 {
		d = l1
		e = J
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hm {
		d = l1
		e = J
		goto a
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hn
	if hn != 0 {
		d = l1
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = l1
	e = J
	goto a
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv == 0 {
		ae = aa
		o = ab
		p = ac
		q = ad
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		ae = aa
		o = ab
		p = ac
		q = ad
		goto e
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		ae = aa
		o = ab
		p = ac
		q = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	ae = aa
	o = ab
	p = ac
	q = ad
	goto e
f:
	aa = X
	ab = 923
	ac = Y
	ad = Z
	goto i
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gD {
		gE = cp
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gD + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gE = kC
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gE
	if bu == 0 {
		aN = b
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		aN = b
		goto g
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		aN = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aN = b
	goto g
y:
	if aL == 0 {
		goto z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	if aJ == 0 {
		goto A
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gz {
		goto A
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gA
	if gA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	if aK == 0 {
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gB {
		goto j
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gC
	if gC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto j
S:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kh = m.G5
	if kg == kh {
		aJ = k
		aK = l
		aL = n
		goto y
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fX
	fY = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[26])))
	ck = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[27])))
	kj = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ki, ck, kj)
	a = m.M
	if a5 == fX {
		goto a9
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fZ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	aw = a5
bb:
	kn = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[28])))
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if f2 == 0 {
		goto bc
	}
	kp = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, aw, f1)
	a = m.M
	C = kp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if C != 0 {
		goto be
	}
	ae = k
	o = 923
	p = l
	q = n
	goto e
k:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eR
	eS = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[26])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[29])))
	jw = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, jv, b8, jw)
	a = m.M
	if aZ == eR {
		goto bf
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	aq = aZ
bh:
	jA = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[29])))
	jB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto bi
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, aq, eV)
	a = m.M
	z = jC
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	ca = 916
	if z == 0 {
		d = l1
		e = ca
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	eZ = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[26])))
	cb = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[29])))
	jF = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cb, jF)
	a = m.M
	if a0 == 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e0 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	ar = a0
bm:
	jJ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[30])))
	jK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e3 == 0 {
		goto bn
	}
	jL = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, ar, e2)
	a = m.M
	as = jL
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if as == 0 {
		d = l1
		e = ca
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e4 {
		goto U
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e5
	if e5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	jN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jO = m.G43
	if jN == jO {
		goto bp
	}
	a1 = z
	fb = b + 4
	aG = e6
	fc = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	jP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jP
	A = Fn3439(m, a1, fb, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if aG == 0 {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	if A == fj {
		d = l1
		e = ca
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	fk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fk + 1
br:
	jQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jQ
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	a2 = m.Env.PyObject_VectorcallMethod(m, jS, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	fl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fl {
		goto X
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fm
	if fm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if a2 != 0 {
		goto bs
	}
	d = l1
	e = 917
	goto a
Y:
	hR = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[32])))
	hS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if cJ == 0 {
		goto bt
	}
	hT = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, ai, cI)
	a = m.M
	r = hT
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cK = 895
	if r == 0 {
		d = l1
		e = cK
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	hV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hW = m.G43
	if hV == hW {
		goto bv
	}
	aP = r
	cS = b + 4
	cT = -2147483647
	az = cN
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	hX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hX
	s = Fn3439(m, aP, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if az == 0 {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	if s == cY {
		d = l1
		e = cK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ + 1
bx:
	c0 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = m.Env.PyObject_VectorcallMethod(m, hZ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	c4 = 898
	if t == c3 {
		d = l1
		e = c4
		goto a
	}
	h0 = m.G31
	if t == h0 {
		goto ac
	}
	h1 = m.G30
	if t == h1 {
		goto ac
	}
	h2 = m.G5
	if t != h2 {
		goto by
	}
ac:
	h3 = m.G31
	c6 = base.B2i32(t == h3)
bz:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if c6 != 0 {
		goto k
	}
	bM = b + 4
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bN = h4
bA:
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aj == 0 {
		goto bB
	}
	h5 = m.G5
	if aj != h5 {
		goto bC
	}
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if c9 != 0 {
		bN = c9
		goto bA
	}
	bO = 0
	aQ = bO
	aR = bO
	aS = bO
bD:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	dd = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[26])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[35])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bQ, h8)
	a = m.M
	if aT == dc {
		goto bE
	}
	de = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < de {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = de + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	K = aT
bG:
	ic = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[36])))
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	di = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if di == 0 {
		goto bH
	}
	ie = m.T0[di].(func(*base.Module, int32, int32) int32)(m, K, dh)
	a = m.M
	u = ie
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == 0 {
		bZ = K
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	ih = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ii = m.G43
	if ih == ii {
		goto bJ
	}
	L = dl
	bc = bM
	ak = u
	bd = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	ij = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	bT = Fn3439(m, ak, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	if L == 0 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bT != 0 {
		goto bK
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+68))
	il = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d2 = ik
	d3 = il
bL:
	Fn3405(m, d3)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	Fn3405(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3405(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	iM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3405(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	iN = m.G67
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = Fn3652(m, l1, iO)
	a = m.M
	if iP != 0 {
		goto bM
	}
	Fn3653(m, l1, aR, aQ, aS)
	a = m.M
	d = l1
	e = 901
	goto a
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cH
	if l2 == cH {
		X = cE
		Y = cF
		Z = cG
		goto f
	}
	aJ = cE
	aK = cF
	aL = cG
	goto y
a2:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if l2 != 0 {
		k = cB
		l = cC
		n = cD
		goto S
	}
	aa = cB
	ab = 921
	ac = cC
	ad = cD
	goto i
a1:
	hD = m.G5
	if l2 == hD {
		goto bN
	}
	cv = 877
	if l2 == 0 {
		d = l1
		e = cv
		goto a
	}
	hE = m.G1
	hF = m.G10
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+79133)
	a = m.M
	d = l1
	e = cv
	goto a
bN:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hI = m.G5
	if hH == hI {
		goto bO
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	cx = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[26])))
	bK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[35])))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bK, hK)
	a = m.M
	if aO == cw {
		goto bP
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	ai = aO
	goto Y
bO:
	hO = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < cA {
		goto bR
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = cA + 1
bR:
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hQ
	goto k
bP:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ag
	}
	hL = m.G11
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cz, hM)
	a = m.M
	if hN != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = l1
	e = 895
	goto a
ag:
	bL = Fn3452(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	if bL != 0 {
		ai = bL
		goto Y
	}
	d = l1
	e = 895
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bt:
	hU = m.Env.PyObject_GetAttr(m, ai, cI)
	a = m.M
	r = hU
	goto bu
bv:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	aP = bb
	cS = b
	cT = 2
	az = ba
	goto bw
by:
	c5 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if c5 < 0 {
		d = l1
		e = c4
		goto a
	}
	c6 = c5
	goto bz
bC:
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
bV:
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < db {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = db + 1
bW:
	h6 = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	aQ = aj
	aR = bP
	aS = h6
	goto bD
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eO {
		goto aj
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eP
	if eP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aj:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eQ
	jt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3405(m, jt)
	a = m.M
	Fn3405(m, P)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3405(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	Fn3653(m, l1, aR, aQ, aS)
	a = m.M
	goto k
G:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto ak
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto ai
c:
	Fn3653(m, y, aR, aQ, aS)
	a = m.M
	d = y
	e = F
	goto a
D:
	d2 = bZ
	d3 = 0
	goto bL
bE:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto al
	}
	h9 = m.G11
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, df, ia)
	a = m.M
	if ib != 0 {
		goto bX
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	bZ = dg
	goto D
al:
	bR = Fn3452(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if bR != 0 {
		K = bR
		goto bG
	}
	bZ = 0
	goto D
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bH:
	ig = m.Env.PyObject_GetAttr(m, K, dh)
	a = m.M
	u = ig
	goto bI
bJ:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dm {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm + 1
bY:
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bS = 2
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		L = aA
		bc = b
		ak = aB
		bd = bS
		goto E
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		L = aA
		bc = b
		ak = aB
		bd = bS
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	L = aA
	bc = b
	ak = aB
	bd = bS
	goto E
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[36])))
	N = Fn3434(m, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aU = 911
	if N == bU {
		y = l1
		F = aU
		goto c
	}
	io = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[37])))
	ip = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dv == 0 {
		goto b0
	}
	iq = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, N, du)
	a = m.M
	v = iq
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	if v == 0 {
		y = l1
		F = aU
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	is = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[38])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	it = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dz == 0 {
		goto b2
	}
	iu = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, bV, dy)
	a = m.M
	al = iu
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	if al == 0 {
		y = l1
		F = aU
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ix = m.G43
	if iw == ix {
		goto b4
	}
	am = v
	be = bM
	aV = 0
	bf = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	w = Fn3439(m, am, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	Fn3405(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	if w == dI {
		y = l1
		F = aU
		goto c
	}
	iy = m.G31
	if w == iy {
		goto ap
	}
	iz = m.G30
	if w == iz {
		goto ap
	}
	iA = m.G5
	if w != iA {
		goto b5
	}
ap:
	iB = m.G31
	dK = base.B2i32(w == iB)
b6:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	if dK == dN {
		goto b7
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dO
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[35])))
	O = Fn3434(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	bX = 912
	if O == dO {
		y = l1
		F = bX
		goto c
	}
	iE = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[39])))
	iF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if dQ == 0 {
		goto b8
	}
	iG = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, O, dP)
	a = m.M
	x = iG
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if x == 0 {
		y = l1
		F = bX
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iJ = m.G43
	if iI == iJ {
		goto ca
	}
	an = x
	aW = 0
	bg = bM
	bh = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	iK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	aX = Fn3439(m, an, bg, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	Fn3405(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto as
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dY
	if dY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dZ
	if aX == dZ {
		y = l1
		F = bX
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
b7:
	Fn3405(m, aR)
	a = m.M
	Fn3405(m, aQ)
	a = m.M
	Fn3405(m, aS)
	a = m.M
	goto k
b0:
	ir = m.Env.PyObject_GetAttr(m, N, du)
	a = m.M
	v = ir
	goto b1
b2:
	iv = m.Env.PyObject_GetAttr(m, bV, dy)
	a = m.M
	al = iv
	goto b3
b4:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dA + 1
cb:
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bW = 2
	dC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dC {
		am = aD
		be = b
		aV = aC
		bf = bW
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dD
	if dD != 0 {
		am = aD
		be = b
		aV = aC
		bf = bW
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	am = aD
	be = b
	aV = aC
	bf = bW
	goto H
b5:
	dJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dJ < 0 {
		y = l1
		F = aU
		goto c
	}
	dK = dJ
	goto b6
b8:
	iH = m.Env.PyObject_GetAttr(m, O, dP)
	a = m.M
	x = iH
	goto b9
ca:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT + 1
cd:
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bY = 2
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		an = aF
		aW = aE
		bg = b
		bh = bY
		goto I
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		an = aF
		aW = aE
		bg = b
		bh = bY
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	an = aF
	aW = aE
	bg = b
	bh = bY
	goto I
bM:
	d4 = m.G1
	Fn3449(m, d4+17867, 901, d4+1025)
	a = m.M
	Fn3647(m, l1, b+72, b+64, b+68)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d5 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	iQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[40])))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if d7 == 0 {
		goto cg
	}
	iS = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, P, d6)
	a = m.M
	g = iS
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	if g != 0 {
		goto ci
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = iU
	i = 903
	j = 0
b:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	Fn3405(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	Fn3405(m, j)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3405(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	Fn3678(m, aY, b+40, b+36, b+32)
	a = m.M
	Fn3647(m, aY, b+52, b+48, b+44)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3653(m, aY, jn, jo, jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	js = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3479(m, aY, jq, jr, js)
	a = m.M
	y = aY
	F = i
	goto c
cg:
	iT = m.Env.PyObject_GetAttr(m, P, d6)
	a = m.M
	g = iT
	goto ch
ci:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[40])))
	D = Fn3434(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d8 = 904
	d9 = 0
	if D == 0 {
		h = 0
		i = d8
		j = d9
		goto b
	}
	iX = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[41])))
	iY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if eb == 0 {
		goto cj
	}
	iZ = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, D, ea)
	a = m.M
	ao = iZ
ck:
	if ao == 0 {
		h = D
		i = d8
		j = d9
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	ee = Fn3716(m, g, ao)
	a = m.M
	if b0 <= ee {
		goto cl
	}
	h = b0
	i = 903
	j = ao
	goto b
cj:
	i0 = m.Env.PyObject_GetAttr(m, D, ea)
	a = m.M
	ao = i0
	goto ck
cl:
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aw
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	if ee == 0 {
		goto G
	}
	eh = 905
	b1 = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[40])))
	Q = Fn3434(m, i2)
	a = m.M
	if Q == b1 {
		b4 = b1
		b5 = eh
		goto J
	}
	i3 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[42])))
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ej == 0 {
		goto cm
	}
	i5 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, Q, ei)
	a = m.M
	R = i5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if R == 0 {
		h = b1
		i = eh
		j = Q
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ax:
	em = 0
	en = Fn3716(m, g, R)
	a = m.M
	if em <= en {
		goto co
	}
	h = R
	i = 903
	j = em
	goto b
J:
	h = b4
	i = b5
	j = 0
	goto b
cm:
	i6 = m.Env.PyObject_GetAttr(m, Q, ei)
	a = m.M
	R = i6
	goto cn
co:
	eo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eo {
		goto ay
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ep
	if ep != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	if en == bj {
		goto G
	}
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[40])))
	E = Fn3434(m, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	eq = 906
	if E == 0 {
		h = 0
		i = eq
		j = bj
		goto b
	}
	i9 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[43])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if es == 0 {
		goto cp
	}
	jb = m.T0[es].(func(*base.Module, int32, int32) int32)(m, E, er)
	a = m.M
	ap = jb
cq:
	if ap == 0 {
		h = E
		i = eq
		j = bj
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	ev = Fn3716(m, g, ap)
	a = m.M
	if b2 <= ev {
		goto cr
	}
	h = b2
	i = 903
	j = ap
	goto b
cp:
	jc = m.Env.PyObject_GetAttr(m, E, er)
	a = m.M
	ap = jc
	goto cq
cr:
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto aA
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ex
	if ex != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	if ev == 0 {
		goto G
	}
	ey = 907
	b3 = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[40])))
	S = Fn3434(m, je)
	a = m.M
	if S == b3 {
		b4 = b3
		b5 = ey
		goto J
	}
	jf = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[44])))
	jg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eA == 0 {
		goto cs
	}
	jh = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, S, ez)
	a = m.M
	T = jh
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if T == 0 {
		h = b3
		i = ey
		j = S
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eB {
		goto aB
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eC
	if eC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	eD = 0
	eE = Fn3716(m, g, T)
	a = m.M
	if eD <= eE {
		goto cu
	}
	h = T
	i = 903
	j = eD
	goto b
cs:
	ji = m.Env.PyObject_GetAttr(m, S, ez)
	a = m.M
	T = ji
	goto ct
cu:
	eF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eJ
	if eE == eJ {
		goto ai
	}
	jj = m.Env.PyThreadState_Get(m)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3479(m, jj, jk, P, jl)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	b4 = bk
	b5 = 909
	goto J
bf:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aE
	}
	jx = m.G11
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eU, jy)
	a = m.M
	if jz != 0 {
		goto cv
	}
	ag = l1
	ah = 916
	goto d
aE:
	b9 = Fn3452(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	if b9 != 0 {
		aq = b9
		goto bh
	}
	ag = l1
	ah = 916
	goto d
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bi:
	jD = m.Env.PyObject_GetAttr(m, aq, eV)
	a = m.M
	z = jD
	goto bj
bk:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto aF
	}
	jG = m.G11
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, e1, jH)
	a = m.M
	if jI != 0 {
		goto cw
	}
	ag = l1
	ah = 916
	goto d
aF:
	cc = Fn3452(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	if cc != 0 {
		ar = cc
		goto bm
	}
	ag = l1
	ah = 916
	goto d
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bn:
	jM = m.Env.PyObject_GetAttr(m, ar, e2)
	a = m.M
	as = jM
	goto bo
bp:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e7 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e7 + 1
cx:
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = e8 + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	e9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	a1 = bm
	fb = b
	aG = bl
	fc = 3
	goto bq
bs:
	fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fn {
		goto aH
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fo
	if fo != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jU = m.G5
	if jT == jU {
		goto j
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cd = jV
cz:
	at = *(*int32)(unsafe.Add(a, uint32(cd)))
	if at == 0 {
		goto cA
	}
	jW = m.G5
	if at != jW {
		goto cB
	}
cA:
	fp = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if fp != 0 {
		cd = fp
		goto cz
	}
	ce = 0
	G = ce
	H = ce
	I = ce
cC:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fs
	ft = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[26])))
	cg = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[27])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cg, jZ)
	a = m.M
	if a3 == fs {
		goto cD
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fu + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	au = a3
cF:
	j3 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[28])))
	j4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if fx == 0 {
		goto cG
	}
	j5 = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, au, fw)
	a = m.M
	B = j5
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if B != 0 {
		goto cI
	}
	aa = G
	ab = 921
	ac = H
	ad = I
	goto i
cB:
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fq {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fq + 1
cJ:
	cf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fr {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fr + 1
cK:
	jX = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	G = at
	H = jX
	I = cf
	goto cC
cD:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto aI
	}
	j0 = m.G11
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, fv, j1)
	a = m.M
	if j2 != 0 {
		goto cL
	}
	ae = G
	o = 921
	p = H
	q = I
	goto e
aI:
	ch = Fn3452(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	if ch != 0 {
		au = ch
		goto cF
	}
	ae = G
	o = 921
	p = H
	q = I
	goto e
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cG:
	j6 = m.Env.PyObject_GetAttr(m, au, fw)
	a = m.M
	B = j6
	goto cH
cI:
	fy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aJ:
	j7 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[45])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j8 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fB == 0 {
		goto cM
	}
	j9 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ci, fA)
	a = m.M
	av = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	if av != 0 {
		goto cO
	}
	ae = G
	o = 921
	p = H
	q = I
	goto e
cM:
	ka = m.Env.PyObject_GetAttr(m, ci, fA)
	a = m.M
	av = ka
	goto cN
cO:
	kb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kc = m.G43
	if kb == kc {
		goto cP
	}
	a4 = B
	aH = 0
	fG = -2147483646
	fH = b | 4
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	kd = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ke
	kf = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fI + 1
cS:
	fJ = m.Env.PyObject_Vectorcall(m, a4, fH, fG, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fJ
	if aH == 0 {
		goto K
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fK {
		goto K
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fL
	if fL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fM {
		goto aK
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fN
	if fN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto aL
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto aM
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fR
	if fR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if fJ != 0 {
		goto cT
	}
cR:
	aa = G
	ab = 921
	ac = H
	ad = I
	goto i
cP:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fC {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fC + 1
cU:
	fD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fD {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fD + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto aN
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aN:
	a4 = bo
	aH = bn
	fG = 3
	fH = b
	goto cQ
cT:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fS = Fn3668(m, l0, bp, b+76)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if fS == 1 {
		goto cW
	}
	if fS != 0 {
		aa = G
		ab = 921
		ac = H
		ad = I
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k = G
	l = H
	n = I
	goto S
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	Fn3472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bJ = b
	goto m
a9:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto aQ
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, f0, kl)
	a = m.M
	if km != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	X = k
	Y = l
	Z = n
	goto f
aQ:
	cl = Fn3452(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	if cl == 0 {
		X = k
		Y = l
		Z = n
		goto f
	}
	aw = cl
	goto bb
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
bc:
	kq = m.Env.PyObject_GetAttr(m, aw, f1)
	a = m.M
	C = kq
	goto bd
be:
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aR:
	f5 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[26])))
	cm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[47])))
	ks = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cm, ks)
	a = m.M
	if a6 == 0 {
		goto cY
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = f6 + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = a6
c0:
	kw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kx = m.G43
	if kw == kx {
		goto c1
	}
	a8 = C
	aI = 0
	gc = -2147483645
	gd = b | 4
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	ky = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kz
	kA = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kA
	kB = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W == 0 {
		X = k
		Y = l
		Z = n
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ge + 1
c3:
	gf = m.Env.PyObject_Vectorcall(m, a8, gd, gc, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gf
	if aI == 0 {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gm {
		goto aU
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gn
	if gn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gp
	if gf == gp {
		X = k
		Y = l
		Z = n
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gq = Fn3668(m, l0, bs, b+76)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gr {
		goto aV
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gs
	if gs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if gq == 1 {
		goto c4
	}
	if gq != 0 {
		X = k
		Y = l
		Z = n
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gt = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aJ = k
	aK = l
	aL = n
	goto y
cY:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto aX
	}
	kt = m.G11
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, f7, ku)
	a = m.M
	if kv != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	X = k
	Y = l
	Z = n
	goto f
aX:
	cn = Fn3452(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	if cn == 0 {
		X = k
		Y = l
		Z = n
		goto f
	}
	a7 = cn
	goto c0
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
c1:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f8 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = f8 + 1
c6:
	f9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f9 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ga {
		goto aY
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gb
	if gb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aY:
	a8 = br
	aI = bq
	gc = 4
	gd = b
	goto c2
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bJ = b
	goto m
a5:
	kG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+84))
	if -1 < kH {
		goto l
	}
	if -1 < gX {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if kI&1073741824 == 0 {
		goto l
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if kJ&64 == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if cq == 0 {
		goto c8
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if gY < 1 {
		J = o
		goto h
	}
	cr = cq + 16
	gZ = gY
c9:
	kK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if kK == af {
		goto v
	}
	g0 = gZ + -1
	if g0 == 0 {
		J = o
		goto h
	}
	cr = cr + 4
	gZ = g0
	goto c9
l:
	kM = m.Env.PyErr_GivenExceptionMatches(m, ax, af)
	a = m.M
	ct = kM
	goto Q
c8:
	cs = ax
da:
	if cs == 0 {
		goto db
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if g1 != af {
		cs = g1
		goto da
	}
	goto v
db:
	kL = m.G14
	ct = base.B2i32(af == kL)
	goto Q
a7:
	g7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aZ:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	ha = m.Env.PyThreadState_Get(m)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB == g9 {
		goto a0
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if kP == aM {
		goto a0
	}
	kQ = m.Env.PyException_SetTraceback(m, bB, aM)
	a = m.M
a0:
	bC = *(*int32)(unsafe.Add(a, uint32(ha)+88))
	*(*int32)(unsafe.Add(a, uint32(ha)+88)) = bB
	if bC == 0 {
		goto N
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hb {
		goto N
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hc
	if hc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
N:
	if bA == 0 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	if aM == 0 {
		goto P
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hf {
		goto P
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hg
	if hg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	J = 926
	goto h
}
func Fn6166(m *base.Module, l0 int32) int32 {
	a := m.M
	var ia, b, ib, db, ic, id, ie, dc, dd, bD, cf, de, df, dg, dh, di int32
	var dj, cg, ig, ih, ii, ij, ch, dk, ci, dl, ik, dm, cj, il, dn, im int32
	var do, dp, dq, dr, ds, dt, du, ck, i, a3, dv, dw, cl, in, io, aL int32
	var bE, O, ip, iq, dx, dy, ir, dz, dA, cm, a4, is, it, cn, bF, co int32
	var cp, bG, bH, cq, bI, cr, cs, iu, iv, dB, dC, bJ, iw, bK, dD, dE int32
	var ix, dF, dG, iy, t, dH, iz, dI, dJ, iA, dK, iB, dL, iC, dM, iD int32
	var dN, iE, dO, iF, dP, dQ, dR, ct, iG, iH, iI, dS, iJ, dT, a5, dU int32
	var dV, dW, dX, iK, iL, dY, iM, iN, cu, iO, dZ, d0, d1, d2, d3, iP int32
	var iQ, iR, cv, iS, iT, iU, iV, cw, iW, iX, d4, iY, iZ, i0, i1, i2 int32
	var i3, d5, i4, cx, aM, i5, P, d6, i6, d7, aN, d8, i7, i8, i9, d9 int32
	var ea, eb, ec, ed, ja, cy, jb, Q, ee, jc, ef, aO, eg, jd, je, jf int32
	var eh, ei, ej, ek, el, jg, cz, jh, R, em, ji, en, aP, eo, jj, jk int32
	var jl, ep, eq, er, es, cA, jm, jn, et, jo, S, eu, jp, ev, aQ, ew int32
	var jq, jr, js, ex, ey, ez, eA, jt, ju, o, jv, jw, jx, jy, eB, eC int32
	var eD, eE, eF, cB, jz, jA, p, eG, eH, bL, eI, aR, eJ, jB, jC, jD int32
	var eK, eL, aS, eM, jE, jF, jG, eN, eO, eP, eQ, jH, jI, aT, cC, eR int32
	var h, eS, eT, eU, j, T, eV, eW, q, U, bM, cD, eX, jJ, jK, c int32
	var V, eY, jL, jM, eZ, e0, e1, jN, jO, W, u, cE, e2, e3, jP, jQ int32
	var jR, a6, jS, jT, jU, jV, X, jW, a7, Y, e4, e5, e6, e7, jX, jY int32
	var jZ, e8, j0, j1, e9, fa, fb, fc, fd, j2, j3, Z, v, fe, ff, j4 int32
	var j5, j6, cF, a8, j7, j8, j9, ka, aa, kb, a9, ab, fg, fh, fi, fj int32
	var kc, kd, ke, fk, kf, kg, fl, fm, fn, fo, fp, kh, ki, ac, w, fq int32
	var fr, kj, kk, kl, cG, ba, km, kn, ko, kp, ad, kq, bb, ae, fs, ft int32
	var fu, fv, kr, ks, kt, fw, ku, kv, fx, fy, fz, fA, fB, kw, kx, af int32
	var r, fC, fD, fE, ky, kz, kA, fF, fG, kB, kC, kD, cH, bc, kE, kF int32
	var kG, kH, ag, kI, bd, ah, fH, fI, fJ, fK, kJ, kK, kL, fL, kM, kN int32
	var fM, fN, fO, fP, cI, kO, kP, ai, x, fQ, fR, kQ, kR, kS, cJ, be int32
	var kT, kU, kV, kW, aj, kX, bf, bg, fS, fT, fU, fV, cK, kY, kZ, ak int32
	var fW, fX, k0, k1, k2, fY, k3, k4, fZ, f0, f1, f2, f3, k5, k6, al int32
	var y, f4, f5, k7, k8, k9, cL, bh, la, lb, lc, ld, am, le, bi, bj int32
	var f6, f7, f8, f9, ga, lf, lg, an, gb, gc, lh, li, lj, gd, lk, ll int32
	var ge, gf, gg, gh, cM, lm, ln, ao, z, gi, gj, lo, lp, lq, cN, bk int32
	var lr, ls, lt, lu, ap, lv, bl, bm, gk, gl, gm, gn, cO, lw, lx, aq int32
	var gp, gq, ly, lz, lA, gr, lB, lC, gs, gt, gu, gv, cP, lD, lE, ar int32
	var A, gw, gx, lF, lG, lH, cQ, bn, lI, lJ, lK, lL, as, lM, bo, bp int32
	var gy, gz, gA, gB, cR, lN, lO, at, gC, gD, lP, lQ, lR, gE, lS, lT int32
	var gF, gG, gH, gI, cS, lU, lV, au, B, gJ, gK, lW, lX, lY, cT, bq int32
	var lZ, l1, l2, l3, av, l4, br, bs, gL, gM, gN, gO, cU, l5, l6, aw int32
	var gP, gQ, l7, l8, l9, gR, ma, mb, gS, gT, gU, gV, mc, md, ax, me int32
	var gW, gX, mf, mg, mh, gY, gZ, g0, g1, g2, g3, g4, g5, aU, g6, g7 int32
	var mi, mj, mk, aV, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, f int32
	var g, bN, bO, bP, ay, az, aA, aB, cV, hj, hk, hl, hm, hn, bQ, bR int32
	var bS, bT, bU, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, cW, hy, hz int32
	var hA, hB, hC, cX, cY, cZ, c0, c1, c2, hD, k, l, n, bt, aW, aX int32
	var aY, aZ, aC, c3, c4, a0, a1, a2, C, D, s, E, F, G, H, I int32
	var J, K, L, N, hE, hF, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var hG, hH, bu, bv, bw, bx, by, bz, bA, bB, bC, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, hI, hJ, aD, aE, aF, aG, aH, aI, aJ, aK, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, c5, c6, hZ int32
	var h0, ml, mm, mn, c7, c8, h1, h2, h3, h4, d, e, mo, h5, mp, mq int32
	var c9, h6, ce, mr, h7, h8, ms, mt, mu, mv, mw, mx, h9, da int32
	var my int64
	_, _, _, _, _, _, _, _, _, _, _ = ik, jW, kb, kq, kI, kX, le, lv, lM, l4, me
	ia = m.G0
	b = ia - 256
	m.G0 = b
	ib = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[48])))
	if db == 0 {
		goto a6
	}
	if db != l0 {
		goto a7
	}
	da = 0
H:
	m.G0 = b + 256
	return da
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dc + 1
a8:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48]))) = l0
	bD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[49]))) = bD
	cf = 0
	if bD != 0 {
		goto a9
	}
	d = cf
	e = 1
a:
	mo = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[48])))
	if h5 == 0 {
		goto ba
	}
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[49])))
	if d^1|base.B2i32(mq == 0) != 0 {
		ce = h5
		goto bb
	}
	c9 = m.G1
	Fn6181(m, c9+27912, e, c9+1894)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[48])))
	if h6 == 0 {
		goto e
	}
	ce = h6
bb:
	mr = m.G1
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[48]))) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h7 {
		goto e
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h8
	if h8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
e:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[48])))
	if mx != 0 {
		goto bc
	}
	h9 = -1
bd:
	da = h9
	goto H
a7:
	ic = m.G1
	id = m.G6
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetString(m, ie, ic+121727)
	a = m.M
	da = -1
	goto H
a9:
	de = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < de {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = de + 1
be:
	df = m.G1
	dg = m.Env.PyImport_AddModuleRef(m, df+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[50]))) = dg
	if dg == 0 {
		d = cf
		e = 1
		goto a
	}
	dh = m.G1
	di = m.Env.PyImport_AddModuleRef(m, dh+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[51]))) = di
	if di == 0 {
		d = cf
		e = 1
		goto a
	}
	dj = 0
	cg = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48])))
	ih = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[50])))
	ii = m.Env.PyObject_SetAttrString(m, ig, cg+106005, ih)
	a = m.M
	if !(dj <= ii) {
		d = dj
		e = 1
		goto a
	}
	ij = m.G7
	ch = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ch&-65536 == 51314688 {
		goto bf
	}
	dk = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ch) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ch)>>(uint(dk)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci + 27917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci + 61814
	dl = b + 48
	ik = m.Env.PyOS_snprintf(m, dl, int32(200), ci+92658, b+dk)
	a = m.M
	dm = 1
	cj = 0
	il = m.Env.PyErr_WarnEx(m, cj, dl, dm)
	a = m.M
	if il < cj {
		d = cj
		e = dm
		goto a
	}
bf:
	dn = 0
	im = m.G1
	do = m.Env.PyTuple_New(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[52]))) = do
	if do == 0 {
		d = dn
		e = 1
		goto a
	}
	dp = 0
	dq = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, dq+125401, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[53]))) = dr
	if dr == 0 {
		d = dp
		e = 1
		goto a
	}
	ds = 0
	dt = m.G1
	du = m.Env.PyUnicode_FromStringAndSize(m, dt+125401, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54]))) = du
	if du == 0 {
		d = ds
		e = 1
		goto a
	}
	ck = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ck, int32(829))
	a = m.M
	if i == ck {
		d = ck
		e = 1
		goto a
	}
	a3 = i + 16
	dv = 0
	dw = dv
	cl = dv
bg:
	in = m.G1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in+381312+cl))))
	aL = dw
	bE = io | 65280
	O = cl + 1
bh:
	if bE&1 == 0 {
		goto bi
	}
	ip = m.G1
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip+381312+O))))
	*(*uint8)(unsafe.Add(a, uint32(a3+aL))) = uint8(iq)
	dx = 1
	bG = aL + dx
	bH = O + dx
bj:
	if 829 <= uint32(bG) {
		goto bk
	}
	if bE&512 == 0 {
		dw = bG
		cl = bH
		goto bg
	}
	aL = bG
	bE = int32(uint32(bE) >> 1)
	O = bH
	goto bh
bk:
	if bH != 595 {
		goto bl
	}
	cq = 0
	bI = cq
	cr = cq
	cs = cq
bm:
	iu = m.G1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu+381008+bI))))
	dB = iv & 63
	dC = 0
	bJ = m.Env.PyUnicode_DecodeUTF8(m, a3+cr, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	if bJ == dC {
		bK = bJ
		goto I
	}
	if uint32(cs) < 13 {
		bK = bJ
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bK = iw
I:
	if bK != 0 {
		goto bn
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	d = 0
	e = 1
	goto a
bi:
	dy = O + 2
	ir = m.G1
	dz = ir + 381312 + O
	dA = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	cm = dA & 255
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+1))))
	if dA <= -1 {
		goto bo
	}
	cn = dy
	bF = a4
	co = cm
J:
	cp = bF + 3
	if cp == 0 {
		goto bp
	}
	base.MemoryCopy(m, a3+aL, a3+(aL-(co+bF))+-3, cp)
bp:
	bG = cp + aL
	bH = cn
	goto bj
bo:
	if !(base.I32_extend8_s(a4) < 0) {
		cn = dy
		bF = a4 & 31
		co = a4<<2&384 + cm
		goto J
	}
	is = m.G1
	it = int32(*(*uint8)(unsafe.Add(a, uint32(is+381312+O+2))))
	cn = O + 3
	bF = it
	co = a4<<7&16256 + cm
	goto J
K:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h3
	e = h4
	goto a
bl:
	ml = m.G1
	mm = m.G6
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	m.Env.PyErr_SetString(m, mn, ml+90949)
	a = m.M
	c7 = 0
	c8 = 1
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		d = c7
		e = c8
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h2
	if h2 != 0 {
		d = c7
		e = c8
		goto a
	}
	h3 = c7
	h4 = c8
	goto K
bq:
	iy = m.G1
	t = a3 + dF
	dH = m.Env.PyBytes_FromStringAndSize(m, t, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[55]))) = dH
	if dH == 0 {
		goto f
	}
	iz = m.G1
	dI = 5
	dJ = m.Env.PyBytes_FromStringAndSize(m, t+dI, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[56]))) = dJ
	if dJ == 0 {
		goto f
	}
	iA = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, t+10, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[57]))) = dK
	if dK == 0 {
		goto f
	}
	iB = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, t+15, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[58]))) = dL
	if dL == 0 {
		goto f
	}
	iC = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, t+22, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[59]))) = dM
	if dM == 0 {
		goto f
	}
	iD = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, t+27, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[60]))) = dN
	if dN == 0 {
		goto f
	}
	iE = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, t+32, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[61]))) = dO
	if dO == 0 {
		goto f
	}
	iF = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, t+37, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[62]))) = dP
	if dP == 0 {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto L
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	ct = 128
br:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG+960692+ct)))
	iI = m.Env.PyObject_Hash(m, iH)
	a = m.M
	if iI == -1 {
		goto n
	}
	dS = ct + 4
	if dS != 452 {
		ct = dS
		goto br
	}
	iJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	dT = 1
	a5 = m.Env.PyTuple_Pack(m, dT, b)
	a = m.M
	if a5 == 0 {
		goto bs
	}
	dU = m.G1
	dV = Fn6167(m, 0, dU+768816, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63]))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dW {
		dY = dV
		goto bt
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dX
	if dX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bu:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[63])))
	dY = iL
bt:
	if dY != 0 {
		goto M
	}
bs:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto M
	}
	d = 1
	e = dT
	goto a
bn:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix+960692+bI+128))) = bK
	dF = cr + dB
	dG = cs + 1
	if dG != 73 {
		bI = bI + 4
		cr = dF
		cs = dG
		goto bm
	}
	goto bq
f:
	c5 = 0
	c6 = 1
	hZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hZ {
		d = c5
		e = c6
		goto a
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h0
	if h0 == 0 {
		h3 = c5
		h4 = c6
		goto K
	}
	d = c5
	e = c6
	goto a
M:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN != 0 {
		goto d
	}
	cu = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[63])))
	dZ = 0
	d0 = Fn6167(m, iO, cu+768904, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[64]))) = d0
	if d0 == dZ {
		goto bv
	}
	d1 = m.G1
	d2 = 0
	d3 = Fn6167(m, d2, d1+768924, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[65]))) = d3
	if d3 != 0 {
		goto bw
	}
bv:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		goto d
	}
bw:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[66])))
	if iR == 0 {
		goto bx
	}
	cv = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	iT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[67])))
	iU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[68])))
	iV = m.Env.PyObject_SetAttr(m, iS, iT, iU)
	a = m.M
	if iV < 0 {
		goto d
	}
bx:
	cw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cw == 0 {
		goto d
	}
	iW = m.G1
	iX = m.Env.PyDict_GetItemString(m, cw, iW+27917)
	a = m.M
	if iX != 0 {
		goto by
	}
	d4 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[48])))
	iZ = m.Env.PyDict_SetItemString(m, cw, d4+27917, iY)
	a = m.M
	if iZ < 0 {
		goto d
	}
by:
	i0 = Fn6168(m)
	a = m.M
	if i0 < 0 {
		goto d
	}
	i1 = Fn6169(m)
	a = m.M
	if i1 < 0 {
		goto d
	}
	i2 = Fn6170(m)
	a = m.M
	if i2 < 0 {
		goto d
	}
	i3 = Fn6171(m)
	a = m.M
	if i3 < 0 {
		goto d
	}
	d5 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i4
	cx = 0
	aM = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[70])))
	P = Fn6172(m, i5, b+48, aM, cx, cx)
	a = m.M
	if P != 0 {
		goto bz
	}
	d = aM
	e = 3
	goto a
d:
	hY = 1
	d = hY
	e = hY
	goto a
bz:
	d6 = 3
	i6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[69])))
	aN = Fn6173(m, P, d7)
	a = m.M
	if aN == 0 {
		a0 = d6
		a1 = P
		a2 = cx
		goto h
	}
	d8 = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[49])))
	i9 = m.Env.PyDict_SetItem(m, i8, d7, aN)
	a = m.M
	if i9 < d8 {
		aW = d6
		aX = P
		aY = d8
		aZ = aN
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	ed = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	cy = 0
	jb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[72])))
	Q = Fn6172(m, jb, b+48, 1, cy, cy)
	a = m.M
	if Q != 0 {
		goto bA
	}
	d = 1
	e = 4
	goto a
k:
	if aE == 0 {
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hK {
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hL
	if hL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hM {
		goto p
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hN
	if hN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aG == 0 {
		goto q
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hO {
		goto q
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hP
	if hP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hQ {
		goto r
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hR
	if hR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aJ == 0 {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hS {
		goto s
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hT
	if hT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	if aI == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	if aF == 0 {
		d = aM
		e = aD
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hW {
		d = aM
		e = aD
		goto a
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hX
	if hX != 0 {
		d = aM
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aM
	e = aD
	goto a
P:
	hI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hI {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		goto k
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hJ
	if hJ != 0 {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		goto k
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	aD = b5
	aE = b6
	aF = b7
	aG = b8
	aH = b9
	aI = cb
	aJ = cc
	aK = cd
	goto k
l:
	if bz == 0 {
		aD = bu
		aE = bv
		aF = bw
		aG = bx
		aH = by
		aI = bA
		aJ = bB
		aK = bC
		goto k
	}
	b5 = bu
	b6 = bv
	b7 = bw
	b8 = bx
	b9 = by
	ca = bz
	cb = bA
	cc = bB
	cd = bC
	goto P
Q:
	hG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hG {
		bu = bV
		bv = bW
		bw = bX
		bx = bY
		by = b0
		bz = b1
		bA = b2
		bB = b3
		bC = b4
		goto l
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hH
	if hH != 0 {
		bu = bV
		bv = bW
		bw = bX
		bx = bY
		by = b0
		bz = b1
		bA = b2
		bB = b3
		bC = b4
		goto l
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bu = bV
	bv = bW
	bw = bX
	bx = bY
	by = b0
	bz = b1
	bA = b2
	bB = b3
	bC = b4
	goto l
g:
	hE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hE {
		goto R
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hF
	if hF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if H == 0 {
		bu = D
		bv = E
		bw = F
		bx = G
		by = I
		bz = J
		bA = K
		bB = L
		bC = N
		goto l
	}
	bV = D
	bW = E
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
	b2 = K
	b3 = L
	b4 = N
	goto Q
h:
	C = 0
	D = a0
	s = a1
	E = C
	F = a2
	G = C
	H = C
	I = C
	J = C
	K = C
	L = C
	N = C
	goto g
u:
	a0 = c3
	a1 = c4
	a2 = 0
	goto h
i:
	aC = 0
	D = aW
	s = aX
	E = aC
	F = aY
	G = aC
	H = aZ
	I = aC
	J = aC
	K = aC
	L = aC
	N = aC
	goto g
bA:
	ee = 4
	jc = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[71])))
	aO = Fn6173(m, Q, ef)
	a = m.M
	if aO == 0 {
		a0 = ee
		a1 = Q
		a2 = cy
		goto h
	}
	eg = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[49])))
	jf = m.Env.PyDict_SetItem(m, je, ef, aO)
	a = m.M
	if jf < eg {
		aW = ee
		aX = Q
		aY = eg
		aZ = aO
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eh {
		goto S
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ei
	if ei != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	ej = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ej {
		goto T
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek
	if ek != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	el = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jg
	cz = 0
	jh = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	R = Fn6172(m, jh, b+48, 1, cz, cz)
	a = m.M
	if R == 0 {
		d = 1
		e = 5
		goto a
	}
	em = 5
	ji = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[73])))
	aP = Fn6173(m, R, en)
	a = m.M
	if aP == 0 {
		a0 = em
		a1 = R
		a2 = cz
		goto h
	}
	eo = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[49])))
	jl = m.Env.PyDict_SetItem(m, jk, en, aP)
	a = m.M
	if jl < eo {
		aW = em
		aX = R
		aY = eo
		aZ = aP
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto U
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		goto V
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = es
	if es != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	cA = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[76])))
	et = 1
	jo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[77])))
	S = Fn6172(m, jn, b+48, et, jo, et)
	a = m.M
	if S == 0 {
		d = 1
		e = 7
		goto a
	}
	eu = 7
	jp = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[75])))
	aQ = Fn6173(m, S, ev)
	a = m.M
	if aQ == 0 {
		c3 = eu
		c4 = S
		goto u
	}
	ew = 0
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[49])))
	js = m.Env.PyDict_SetItem(m, jr, ev, aQ)
	a = m.M
	if js < ew {
		aW = eu
		aX = S
		aY = ew
		aZ = aQ
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto X
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eA
	if eA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[73])))
	o = Fn6174(m, ju)
	a = m.M
	if o == 0 {
		d = 1
		e = 9
		goto a
	}
	jv = m.G31
	if o == jv {
		goto Y
	}
	jw = m.G30
	if o == jw {
		goto Y
	}
	jx = m.G5
	if o != jx {
		goto bB
	}
Y:
	jy = m.G31
	eD = base.B2i32(o == jy)
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eE {
		goto Z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eF
	if eF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if eD == 0 {
		goto m
	}
	cB = m.G1
	my = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	jz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[79])))
	jA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[80])))
	p = Fn6172(m, jz, b+48, 2, jA, 1)
	a = m.M
	if p != 0 {
		goto bD
	}
	d = 1
	e = 10
	goto a
bB:
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eB <= eC {
		eD = eC
		goto bC
	}
	a0 = 9
	a1 = o
	a2 = eB
	goto h
m:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[75])))
	aT = Fn6174(m, jI)
	a = m.M
	if aT != 0 {
		goto bE
	}
	d = 1
	e = 13
	goto a
bD:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[81])))
	bL = 10
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[78])))
	aR = Fn6173(m, p, eI)
	a = m.M
	if aR == 0 {
		c3 = bL
		c4 = p
		goto u
	}
	eJ = 0
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[49])))
	jD = m.Env.PyDict_SetItem(m, jC, eI, aR)
	a = m.M
	if jD < eJ {
		aW = bL
		aX = p
		aY = eJ
		aZ = aR
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aa:
	aS = Fn6173(m, p, eH)
	a = m.M
	if aS == 0 {
		c3 = bL
		c4 = p
		goto u
	}
	eM = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[49])))
	jG = m.Env.PyDict_SetItem(m, jF, eH, aS)
	a = m.M
	if jG < eM {
		aW = bL
		aX = p
		aY = eM
		aZ = aS
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		goto ab
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ab:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto m
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	cC = 0
	eR = 13
	h = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if h == cC {
		a0 = eR
		a1 = aT
		a2 = cC
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eU + 1
bF:
	j = Fn6175(m, h)
	a = m.M
	if j == 0 {
		T = 0
		D = eR
		s = h
		E = T
		F = cC
		G = T
		H = h
		I = T
		J = T
		K = T
		L = T
		N = T
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eV {
		goto ad
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eW
	if eW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	q = Fn6176(m, j)
	a = m.M
	if q == 0 {
		U = 0
		bV = 13
		bW = U
		bX = U
		bY = U
		bZ = h
		b0 = U
		b1 = j
		b2 = U
		b3 = U
		b4 = U
		goto Q
	}
	bM = 13
	cD = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[82])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[83])))
	jK = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[84])))
	c = Fn6177(m, q, j, eX, eX, jJ, jK)
	a = m.M
	if c == 0 {
		V = 0
		D = bM
		s = q
		E = V
		F = V
		G = V
		H = h
		I = V
		J = j
		K = V
		L = V
		N = V
		goto g
	}
	if j == h {
		goto bG
	}
	eY = 0
	jL = m.G1
	jM = m.Env.PyDict_SetItemString(m, c, jL+106098, h)
	a = m.M
	if jM < eY {
		k = bM
		l = eY
		n = h
		goto c
	}
bG:
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eZ {
		goto ae
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	if e0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	e1 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[69])))
	W = Fn6174(m, jO)
	a = m.M
	if W != 0 {
		goto bH
	}
	f = 16
	g = e1
b:
	bN = f
	bO = g
	bP = 0
v:
	ay = bN
	az = bO
	aA = bP
	aB = 0
j:
	bQ = ay
	bR = az
	bS = 0
	bT = aA
	bU = aB
w:
	cX = bQ
	cY = bR
	cZ = 0
	c0 = bS
	c1 = bT
	c2 = bU
af:
	hD = 0
	D = cX
	s = q
	E = c
	F = cY
	G = cZ
	H = hD
	I = c0
	J = j
	K = c1
	L = c2
	N = hD
	goto g
c:
	bt = 0
	D = k
	s = q
	E = c
	F = l
	G = bt
	H = n
	I = bt
	J = j
	K = bt
	L = bt
	N = bt
	goto g
ag:
	hC = 0
	cX = hy
	cY = hz
	cZ = hA
	c0 = hB
	c1 = hC
	c2 = hC
	goto af
ah:
	hy = 16
	hz = e2
	hA = W
	hB = u
	goto ag
ai:
	cW = 0
	D = ht
	s = q
	E = c
	F = hu
	G = cW
	H = cW
	I = cW
	J = j
	K = hv
	L = hw
	N = hx
	goto g
aj:
	ht = hp
	hu = hq
	hv = 0
	hw = hr
	hx = hs
	goto ai
ak:
	hp = 24
	hq = ho
	hr = Z
	hs = v
	goto aj
al:
	hn = 0
	bQ = hk
	bR = hl
	bS = hm
	bT = hn
	bU = hn
	goto w
am:
	hy = 35
	hz = hj
	hA = w
	hB = ac
	goto ag
x:
	hp = 46
	hq = cV
	hr = r
	hs = af
	goto aj
bH:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		cE = 0
		cX = 16
		cY = e1
		cZ = W
		c0 = cE
		c1 = cE
		c2 = cE
		goto af
	}
	e2 = 0
	e3 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[85])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[86])))
	jR = m.Env.PyDict_SetItem(m, u, jP, jQ)
	a = m.M
	if jR < e2 {
		goto ah
	}
	a6 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[87])))
	jT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	jU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[49])))
	jV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[88])))
	X = Fn6178(m, a6+768672, 8, jS, jT, jU, jV)
	a = m.M
	if X == 0 {
		goto ah
	}
	jW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = u
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
	if a7 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = Fn6179(m, W, b+52, -2147483647)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		goto an
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	e6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	if Y == 0 {
		f = 16
		g = 0
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = m.G9
	jZ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[89])))
	if jX != jY {
		goto bI
	}
	j0 = m.Env.PyDict_SetItem(m, c, e8, Y)
	a = m.M
	e9 = j0
bJ:
	fa = 0
	if fa <= e9 {
		goto bK
	}
	k = 16
	l = fa
	n = Y
	goto c
bI:
	j1 = m.Env.PyObject_SetItem(m, c, e8, Y)
	a = m.M
	e9 = j1
	goto bJ
bK:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ap
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	fd = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[69])))
	Z = Fn6174(m, j3)
	a = m.M
	if Z == 0 {
		f = 24
		g = fd
		goto b
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		ay = 24
		az = fd
		aA = 0
		aB = Z
		goto j
	}
	fe = 0
	ff = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[85])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[90])))
	j6 = m.Env.PyDict_SetItem(m, v, j4, j5)
	a = m.M
	if j6 < fe {
		ho = fe
		goto ak
	}
	cF = 0
	a8 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[91])))
	j8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[83])))
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
	ka = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[92])))
	aa = Fn6178(m, a8+768688, cF, j7, j8, j9, ka)
	a = m.M
	if aa == cF {
		ho = cF
		goto ak
	}
	kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = v
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	if a9 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = Fn6179(m, Z, b+52, -2147483647)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fi {
		goto ar
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj
	if fj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if ab == 0 {
		f = 24
		g = 0
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kd = m.G9
	ke = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[93])))
	if kc != kd {
		goto bL
	}
	kf = m.Env.PyDict_SetItem(m, c, fk, ab)
	a = m.M
	fl = kf
bM:
	fm = 0
	if fm <= fl {
		goto bN
	}
	k = 24
	l = fm
	n = ab
	goto c
bL:
	kg = m.Env.PyObject_SetItem(m, c, fk, ab)
	a = m.M
	fl = kg
	goto bM
bN:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto as
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	fp = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[69])))
	ac = Fn6174(m, ki)
	a = m.M
	if ac == 0 {
		f = 35
		g = fp
		goto b
	}
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		hk = 35
		hl = fp
		hm = ac
		goto al
	}
	fq = 0
	fr = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[85])))
	kk = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[90])))
	kl = m.Env.PyDict_SetItem(m, w, kj, kk)
	a = m.M
	if kl < fq {
		hj = fq
		goto am
	}
	cG = 0
	ba = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
	kn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[83])))
	ko = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[49])))
	kp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	ad = Fn6178(m, ba+768704, cG, km, kn, ko, kp)
	a = m.M
	if ad == cG {
		hj = cG
		goto am
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = w
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
	if bb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = Fn6179(m, ac, b+52, -2147483647)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto at
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	fu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fu {
		goto au
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fv
	if fv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	if ae == 0 {
		f = 35
		g = 0
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G9
	kt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[96])))
	if kr != ks {
		goto bO
	}
	ku = m.Env.PyDict_SetItem(m, c, fw, ae)
	a = m.M
	fx = ku
bP:
	fy = 0
	if fy <= fx {
		goto bQ
	}
	k = 35
	l = fy
	n = ae
	goto c
bO:
	kv = m.Env.PyObject_SetItem(m, c, fw, ae)
	a = m.M
	fx = kv
	goto bP
bQ:
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto av
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	fB = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[69])))
	af = Fn6174(m, kx)
	a = m.M
	if af == 0 {
		f = 46
		g = fB
		goto b
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		fC = 0
		ht = 46
		hu = fB
		hv = fC
		hw = fC
		hx = af
		goto ai
	}
	fD = 0
	fE = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[72])))
	kz = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[71])))
	kA = m.Env.PyDict_SetItem(m, r, ky, kz)
	a = m.M
	if kA < fD {
		cV = fD
		goto x
	}
	fF = 0
	fG = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[85])))
	kC = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[90])))
	kD = m.Env.PyDict_SetItem(m, r, kB, kC)
	a = m.M
	if kD < fF {
		cV = fF
		goto x
	}
	cH = 0
	bc = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[97])))
	kF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	kG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[49])))
	kH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	ag = Fn6178(m, bc+768720, cH, kE, kF, kG, kH)
	a = m.M
	if ag == cH {
		cV = cH
		goto x
	}
	kI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = r
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
	if bd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn6179(m, af, b+52, -2147483647)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fH {
		goto aw
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fI
	if fI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	fJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fJ {
		goto ax
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fK
	if fK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	if ah == 0 {
		f = 46
		g = 0
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = m.G9
	kL = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[99])))
	if kJ != kK {
		goto bR
	}
	kM = m.Env.PyDict_SetItem(m, c, fL, ah)
	a = m.M
	fM = kM
bS:
	fN = 0
	if fN <= fM {
		goto bT
	}
	k = 46
	l = fN
	n = ah
	goto c
bR:
	kN = m.Env.PyObject_SetItem(m, c, fL, ah)
	a = m.M
	fM = kN
	goto bS
bT:
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto ay
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ay:
	cI = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[69])))
	ai = Fn6174(m, kP)
	a = m.M
	if ai == cI {
		hi = cI
		goto az
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto bU
	}
	ay = 56
	az = cI
	aA = 0
	aB = ai
	goto j
az:
	f = 57
	g = hi
	goto b
bU:
	fQ = 0
	fR = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[85])))
	kR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[86])))
	kS = m.Env.PyDict_SetItem(m, x, kQ, kR)
	a = m.M
	if kS < fQ {
		hh = fQ
		goto aA
	}
	cJ = 0
	be = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	kU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	kV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[49])))
	kW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[101])))
	aj = Fn6178(m, be+768736, cJ, kT, kU, kV, kW)
	a = m.M
	if aj == cJ {
		hh = cJ
		goto aA
	}
	kX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = x
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
	if bf == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bg = Fn6179(m, ai, b+52, -2147483647)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fS {
		goto aB
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fT
	if fT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	fU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fU {
		goto aC
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	cK = 0
	if bg == cK {
		hi = cK
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	ak = Fn6179(m, kZ, b+52, -2147483647)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fW {
		goto aD
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aD:
	if ak != 0 {
		goto bV
	}
	f = 56
	g = cK
	goto b
aA:
	ay = 56
	az = hh
	aA = x
	aB = ai
	goto j
bV:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = m.G9
	k2 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[103])))
	if k0 != k1 {
		goto bW
	}
	k3 = m.Env.PyDict_SetItem(m, c, fY, ak)
	a = m.M
	fZ = k3
bX:
	f0 = 0
	if f0 <= fZ {
		goto bY
	}
	k = 56
	l = f0
	n = ak
	goto c
bW:
	k4 = m.Env.PyObject_SetItem(m, c, fY, ak)
	a = m.M
	fZ = k4
	goto bX
bY:
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f1 {
		goto aE
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f2
	if f2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	f3 = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[69])))
	al = Fn6174(m, k6)
	a = m.M
	if al == 0 {
		bN = 62
		bO = 0
		bP = f3
		goto v
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		bN = 61
		bO = al
		bP = f3
		goto v
	}
	f4 = 0
	f5 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[85])))
	k8 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[104])))
	k9 = m.Env.PyDict_SetItem(m, y, k7, k8)
	a = m.M
	if k9 < f4 {
		hg = f4
		goto aF
	}
	cL = 0
	bh = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[105])))
	lb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	lc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	ld = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	am = Fn6178(m, bh+768752, cL, la, lb, lc, ld)
	a = m.M
	if am == cL {
		hg = cL
		goto aF
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = y
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi + 1
	if bi == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bj = Fn6179(m, al, b+52, -2147483647)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto aG
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	f8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f8 {
		goto aH
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f9
	if f9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	ga = 0
	if bj != 0 {
		goto bZ
	}
	f = 62
	g = ga
	goto b
aF:
	bQ = 61
	bR = al
	bS = y
	bT = hg
	bU = 0
	goto w
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	an = Fn6179(m, lg, b+52, -2147483647)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gb {
		goto aI
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gc
	if gc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aI:
	if an == 0 {
		f = 61
		g = ga
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	li = m.G9
	lj = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[107])))
	if lh != li {
		goto b0
	}
	lk = m.Env.PyDict_SetItem(m, c, gd, an)
	a = m.M
	ge = lk
b1:
	gf = 0
	if gf <= ge {
		goto b2
	}
	k = 61
	l = gf
	n = an
	goto c
b0:
	ll = m.Env.PyObject_SetItem(m, c, gd, an)
	a = m.M
	ge = ll
	goto b1
b2:
	gg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aJ:
	cM = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[69])))
	ao = Fn6174(m, ln)
	a = m.M
	if ao == cM {
		hf = cM
		goto aK
	}
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto b3
	}
	bN = 69
	bO = cM
	bP = ao
	goto v
aK:
	f = 70
	g = hf
	goto b
b3:
	gi = 0
	gj = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[85])))
	lp = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[108])))
	lq = m.Env.PyDict_SetItem(m, z, lo, lp)
	a = m.M
	if lq < gi {
		he = gi
		goto aL
	}
	cN = 0
	bk = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[109])))
	ls = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[83])))
	lt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	lu = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[110])))
	ap = Fn6178(m, bk+768768, cN, lr, ls, lt, lu)
	a = m.M
	if ap == cN {
		he = cN
		goto aL
	}
	lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = z
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	if bl == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	bm = Fn6179(m, ao, b+52, -2147483647)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gk {
		goto aM
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gl
	if gl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	gm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gm {
		goto aN
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gn
	if gn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	cO = 0
	if bm == cO {
		hf = cO
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	aq = Fn6179(m, lx, b+52, -2147483647)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		goto aO
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aO:
	if aq != 0 {
		goto b4
	}
	f = 69
	g = cO
	goto b
aL:
	ay = 69
	az = he
	aA = ao
	aB = z
	goto j
b4:
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lz = m.G9
	lA = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[111])))
	if ly != lz {
		goto b5
	}
	lB = m.Env.PyDict_SetItem(m, c, gr, aq)
	a = m.M
	gs = lB
b6:
	gt = 0
	if gt <= gs {
		goto b7
	}
	k = 69
	l = gt
	n = aq
	goto c
b5:
	lC = m.Env.PyObject_SetItem(m, c, gr, aq)
	a = m.M
	gs = lC
	goto b6
b7:
	gu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gu {
		goto aP
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gv
	if gv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	cP = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[69])))
	ar = Fn6174(m, lE)
	a = m.M
	if ar == cP {
		hd = cP
		goto aQ
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto b8
	}
	hk = 74
	hl = cP
	hm = ar
	goto al
aQ:
	f = 75
	g = hd
	goto b
b8:
	gw = 0
	gx = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[85])))
	lG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[112])))
	lH = m.Env.PyDict_SetItem(m, A, lF, lG)
	a = m.M
	if lH < gw {
		hc = gw
		goto aR
	}
	cQ = 0
	bn = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	lK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[49])))
	lL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	as = Fn6178(m, bn+768784, cQ, lI, lJ, lK, lL)
	a = m.M
	if as == cQ {
		hc = cQ
		goto aR
	}
	lM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bp = Fn6179(m, ar, b+52, -2147483647)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto aS
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gA {
		goto aT
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gB
	if gB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aT:
	cR = 0
	if bp == cR {
		hd = cR
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	at = Fn6179(m, lO, b+52, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gC {
		goto aU
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gD
	if gD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aU:
	if at != 0 {
		goto b9
	}
	f = 74
	g = cR
	goto b
aR:
	bQ = 74
	bR = A
	bS = ar
	bT = hc
	bU = 0
	goto w
b9:
	lP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = m.G9
	lR = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[115])))
	if lP != lQ {
		goto ca
	}
	lS = m.Env.PyDict_SetItem(m, c, gE, at)
	a = m.M
	gF = lS
cb:
	gG = 0
	if gG <= gF {
		goto cc
	}
	k = 74
	l = gG
	n = at
	goto c
ca:
	lT = m.Env.PyObject_SetItem(m, c, gE, at)
	a = m.M
	gF = lT
	goto cb
cc:
	gH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gH {
		goto aV
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gI
	if gI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aV:
	cS = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[69])))
	au = Fn6174(m, lV)
	a = m.M
	if au == cS {
		hb = cS
		goto aW
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto cd
	}
	ay = 79
	az = cS
	aA = 0
	aB = au
	goto j
aW:
	f = 80
	g = hb
	goto b
cd:
	gJ = 0
	gK = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[85])))
	lX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[112])))
	lY = m.Env.PyDict_SetItem(m, B, lW, lX)
	a = m.M
	if lY < gJ {
		ha = gJ
		goto aX
	}
	cT = 0
	bq = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[116])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	av = Fn6178(m, bq+768800, cT, lZ, l1, l2, l3)
	a = m.M
	if av == cT {
		ha = cT
		goto aX
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = B
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = br + 1
	if br == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	bs = Fn6179(m, au, b+52, -2147483647)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gL {
		goto aY
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gM
	if gM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aY:
	gN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gN {
		goto aZ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gO
	if gO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aZ:
	cU = 0
	if bs == cU {
		hb = cU
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	aw = Fn6179(m, l6, b+52, -2147483647)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gP {
		goto a0
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gQ
	if gQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a0:
	if aw != 0 {
		goto ce
	}
	f = 79
	g = cU
	goto b
aX:
	ay = 79
	az = ha
	aA = B
	aB = au
	goto j
ce:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l8 = m.G9
	l9 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[118])))
	if l7 != l8 {
		goto cf
	}
	ma = m.Env.PyDict_SetItem(m, c, gR, aw)
	a = m.M
	gS = ma
cg:
	gT = 0
	if gT <= gS {
		goto ch
	}
	k = 79
	l = gT
	n = aw
	goto c
cf:
	mb = m.Env.PyObject_SetItem(m, c, gR, aw)
	a = m.M
	gS = mb
	goto cg
ch:
	gU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gU {
		goto a1
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gV
	if gV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[82])))
	ax = Fn6180(m, q, md, j, c)
	a = m.M
	if ax == 0 {
		f = bM
		g = 0
		goto b
	}
	me = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gW = 0
	gX = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[49])))
	mg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[82])))
	mh = m.Env.PyDict_SetItem(m, mf, mg, ax)
	a = m.M
	if mh < gW {
		k = bM
		l = gW
		n = ax
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gY {
		goto a2
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gZ
	if gZ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g0 {
		goto a3
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	if g1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto a4
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	g4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g4 {
		goto a5
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g5
	if g5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		goto d
	}
	g6 = 0
	g7 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[49])))
	mj = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[119])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, aU)
	a = m.M
	if !(g6 <= mk) {
		aV = 0
		b5 = 1
		b6 = aV
		b7 = g6
		b8 = aV
		b9 = aV
		ca = aU
		cb = aV
		cc = aV
		cd = aV
		goto P
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g8 {
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g9
	if g9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto e
ba:
	ms = m.Env.PyErr_Occurred(m)
	a = m.M
	if ms != 0 {
		goto e
	}
	mt = m.G1
	mu = m.G3
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+27912)
	a = m.M
	goto e
bc:
	h9 = 0
	goto bd
}
func Fn7358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, gU, b, c, gV, gW, gX, cC, cD, cE, gY, bI, gZ, ao, cF, cG int32
	var g0, g1, g2, g3, bJ, g4, aS, S, ap, cH, aq, g5, cI, g6, g7, g8 int32
	var g9, ha, cJ, cK, aT, ar, T, cL, as, hb, cM, hc, hd, he, hf, hg int32
	var cN, cO, cP, cQ, hh, hi, hj, hk, F, hl, hm, hn, ho, cR, cS, hp int32
	var cT, cU, hq, hr, hs, cV, ht, hu, y, hv, hw, aU, bK, cW, cX, cY int32
	var cZ, at, c0, U, c1, hx, n, c2, c3, c4, c5, hy, hz, aV, hA, c6 int32
	var c7, bL, c8, c9, da, hB, au, aW, aX, o, aY, db, av, bM, aZ, V int32
	var aw, dc, dd, de, hC, a0, df, dg, hD, hE, hF, p, dh, W, di, ax int32
	var hG, dj, hH, hI, hJ, hK, hL, hM, hN, X, ay, dk, dl, bN, bO, dm int32
	var dn, z, a1, G, a2, hO, k, do, dp, dq, dr, bP, hP, bQ, hQ, bR int32
	var ds, dt, du, dv, bS, hR, bT, dw, dx, Y, az, dy, dz, dA, hS, a3 int32
	var dB, dC, dD, dE, Z, dF, aA, hT, dG, hU, hV, hW, hX, hY, hZ, bU int32
	var bV, a4, dH, dI, bW, dJ, h0, aB, h1, a5, dK, dL, h2, dM, dN, dO int32
	var dP, h3, h4, dQ, dR, dS, a6, bX, bY, bZ, b0, h5, h6, h7, h8, h9 int32
	var d, e, j, b1, ia, ib, ic, id, ie, a7, ig, ih, b2, ii, ij, q int32
	var ik, il, a8, a9, dT, dU, dV, dW, aC, b3, dX, dY, im, in, H, dZ int32
	var I, d0, d1, d2, d3, d4, io, ip, A, iq, ir, r, is, it, ba, b4 int32
	var d5, d6, d7, d8, aD, d9, b5, ea, aE, eb, ec, ed, ee, ef, eg, eh int32
	var b6, b7, ei, iu, s, iv, iw, bb, bc, ej, ek, el, em, aF, b8, en int32
	var eo, ep, aa, eq, er, ix, iy, es, et, eu, ev, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, b9, ew, ex, iK, iL, bd, B, ca, cb, aG int32
	var ey, ez, eA, be, eB, eC, eD, bf, eE, eF, eG, iM, eH, iN, eI, iO int32
	var J, ab, cc, cd, ce, iP, eJ, eK, cf, cg, ch, aH, t, eL, eM, eN int32
	var eO, iQ, iR, iS, iT, iU, ci, eP, eQ, iV, cj, iW, iX, iY, iZ, i0 int32
	var eR, i1, i2, i3, i4, K, eS, eT, eU, eV, eW, eX, C, ck, i5, i6 int32
	var i7, L, bg, bh, eY, bi, i8, bj, bk, eZ, e0, e1, e2, e3, e4, ac int32
	var bl, bm, i9, ja, bn, e5, e6, e7, e8, e9, fa, ad, bo, cl, jb, jc int32
	var jd, je, ae, jf, jg, jh, af, fb, fc, fd, ji, jj, bp, jk, fe, jl int32
	var u, ff, jm, jn, bq, br, fg, fh, fi, fj, aI, fk, cm, fl, jo, jp int32
	var N, fm, D, fn, fo, fp, fq, jq, fr, jr, aJ, js, jt, v, ju, jv int32
	var bs, cn, fs, ft, fu, fv, aK, fw, fx, co, aL, fy, fz, fA, fB, fC int32
	var fD, fE, cp, cq, fF, jw, w, jx, jy, bt, bu, fG, fH, fI, fJ, fK int32
	var aM, fL, cr, fM, ag, fN, fO, jz, fP, fQ, fR, fS, cs, fT, fU, jA int32
	var aN, fV, fW, fX, bv, fY, fZ, f0, bw, f1, f2, f3, O, jB, f4, jC int32
	var f5, jD, jE, jF, jG, jH, ct, jI, f6, f7, cu, cv, cw, aO, bx, l int32
	var f8, f9, ga, gb, jJ, jK, jL, jM, jN, cx, gc, gd, ge, jO, cy, jP int32
	var jQ, jR, jS, jT, jU, gf, jV, jW, jX, jY, P, gg, gh, jZ, gi, gj int32
	var gk, gl, j0, j1, j2, j3, j4, gm, gn, j5, cz, j6, aP, gp, gq, j7 int32
	var j8, j9, ka, cA, kb, E, kc, kd, by, bz, gr, gs, gt, gu, gv, aQ int32
	var ah, gw, gx, ai, gy, gz, gA, gB, ke, gC, gD, gE, kf, bA, gF, gG int32
	var cB, gH, gI, gJ, gK, kg, g, h, i, gL, bB, bC, bD, bE, gM, gN int32
	var Q, aj, x, ak, al, bF, gO, gP, bG, gQ, gR, kh, ki, aR, bH, R int32
	var kj, am, an int32
	var gS, gT int64
	_, _ = h9, ja
	f = 0
	gU = m.G0
	b = gU - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gV {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 6:
		goto a6
	default:
		am = b
		an = f
	}
f:
	m.G0 = am + 80
	return an
d:
	kj = *(*int32)(unsafe.Add(a, uint32(R)+76))
	am = R
	an = kj
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn7081(m, aR)
	a = m.M
	R = bH
	goto d
e:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bF == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gO {
		goto n
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gP
	if gP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
n:
	bG = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if bG == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
o:
	kh = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if kh == 0 {
		aR = Q
		bH = x
		goto h
	}
	Fn7332(m, 1)
	a = m.M
	ki = m.G1
	Fn7068(m, ki+82573, ak, al)
	a = m.M
	aR = Q
	bH = x
	goto h
T:
	gM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gM {
		Q = l0
		aj = bB
		x = b
		ak = bD
		al = bE
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gN
	if gN != 0 {
		Q = l0
		aj = bB
		x = b
		ak = bD
		al = bE
		goto e
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	Q = l0
	aj = bB
	x = b
	ak = bD
	al = bE
	goto e
b:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gL == 0 {
		Q = l0
		aj = g
		x = b
		ak = h
		al = i
		goto e
	}
	bB = g
	bC = gL
	bD = h
	bE = i
	goto T
g:
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < gK {
		aR = l0
		bH = b
		goto h
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = gK + 1
	aR = l0
	bH = b
	goto h
i:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j4 != 0 {
		goto g
	}
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[120])))
	cz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[121])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cz, j6)
	a = m.M
	if aP == gm {
		goto a7
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	E = aP
a9:
	kc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kd = m.G43
	if kc == kd {
		goto ba
	}
	gv = b + 20
	aQ = E
	ah = 0
	gw = -2147483648
bb:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = Fn7060(m, aQ, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ah == gx {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto p
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ke = m.G1
	if ai != 0 {
		goto bc
	}
	g = l1
	h = 229
	i = ke + 1506
	goto b
bd:
	Fn7023(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn7023(m, cv)
	a = m.M
	Fn7023(m, cw)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7336(m, l1, j1, j2, j3)
	a = m.M
	goto i
V:
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto W
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	j0 = m.G1
	g = l1
	h = 225
	i = j0 + 1506
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto X
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jZ = m.G1
	if P != 0 {
		goto be
	}
	g = l1
	h = 225
	i = jZ + 1506
	goto b
bf:
	jT = m.G1
	jU = m.Env.Py_EnterRecursiveCall(m, jT+19531)
	a = m.M
	if jU != 0 {
		goto Y
	}
	gf = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, O, f4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gf != 0 {
		P = gf
		goto q
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto Y
	}
	jW = m.G1
	jX = m.G12
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+56327)
	a = m.M
Y:
	P = 0
	goto q
r:
	Fn7023(m, ct)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7023(m, jI)
	a = m.M
	f6 = 0
	Fn7023(m, f6)
	a = m.M
	f7 = m.G1
	Fn7068(m, f7+82551, 226, f7+1506)
	a = m.M
	Fn7331(m, l1, b+72, b+64, b+68)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
	aO = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aO == f6 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = Fn7108(m, bx, aO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto aa
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	if l == 0 {
		goto s
	}
	jJ = m.G31
	if l == jJ {
		goto ab
	}
	jK = m.G30
	if l == jK {
		goto ab
	}
	jL = m.G5
	if l != jL {
		goto bg
	}
ab:
	jM = m.G31
	cx = base.B2i32(l == jM)
bh:
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		goto ac
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	if cx < ge {
		goto s
	}
	if cx != 0 {
		goto bd
	}
	jO = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7099(m, jO, cu, cv, cw)
	a = m.M
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
s:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7336(m, l1, jP, jQ, jR)
	a = m.M
	jS = m.G1
	g = l1
	h = 225
	i = jS + 1506
	goto b
bi:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jH
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	R = b
	goto d
ad:
	if aN == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv == fX {
		goto u
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fY {
		goto u
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fZ
	if fZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bw == f0 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f1 {
		goto v
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f2
	if f2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == f3 {
		goto i
	}
	jB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[122])))
	jC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	if f5 != 0 {
		goto bf
	}
	jD = m.Env.PyObject_Call(m, O, f4, int32(0))
	a = m.M
	P = jD
	goto q
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	fd = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[123])))
	bp = Fn7360(m, ji, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		goto bj
	}
	Q = l0
	aj = l1
	x = b
	ak = 223
	al = fd + 1506
	goto e
w:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7336(m, bo, jb, jc, jd)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7023(m, je)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7023(m, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	jg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7023(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	jh = m.G1
	g = bo
	h = cl
	i = jh + 1506
	goto b
k:
	eY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(eY)))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(eY))) = i8
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bi == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eZ {
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0
	if e0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bk == 0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	if bj == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bm == 0 {
		goto af
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if i9 == ac {
		goto af
	}
	ja = m.Env.PyException_SetTraceback(m, bm, ac)
	a = m.M
af:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = bm
	if bn == 0 {
		goto A
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e5 {
		goto A
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e6
	if e6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bl == 0 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e7 {
		goto B
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e8
	if e8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e9 {
		goto C
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fa
	if fa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	g = L
	h = bg
	i = bh
	goto b
bk:
	Fn7023(m, cf)
	a = m.M
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	Fn7023(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	Fn7023(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7336(m, J, i5, i6, i7)
	a = m.M
	L = J
	bg = cd
	bh = ce
	goto k
c:
	bo = C
	cl = 225
	goto w
ag:
	eW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eW {
		C = j
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eX
	if eX != 0 {
		C = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = j
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eS {
		goto ah
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eT
	if eT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	if K == 0 {
		C = bd
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = bd
	bg = ca
	bh = cb
	goto k
bl:
	iZ = m.G1
	i0 = m.Env.Py_EnterRecursiveCall(m, iZ+19531)
	a = m.M
	if i0 != 0 {
		goto aj
	}
	eR = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, B, eH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eR != 0 {
		K = eR
		goto D
	}
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto aj
	}
	i2 = m.G1
	i3 = m.G12
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	m.Env.PyErr_SetString(m, i4, i2+56327)
	a = m.M
aj:
	K = 0
	goto D
E:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7023(m, iP)
	a = m.M
	Fn7023(m, cc)
	a = m.M
	eJ = 0
	Fn7023(m, eJ)
	a = m.M
	eK = m.G1
	Fn7068(m, eK+82551, 226, eK+1506)
	a = m.M
	Fn7331(m, J, b+68, b+64, b+72)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	aH = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aH == eJ {
		goto F
	}
	t = Fn7108(m, ab, aH, 0)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ak
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto al
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
al:
	if t == 0 {
		goto F
	}
	iQ = m.G31
	if t == iQ {
		goto am
	}
	iR = m.G30
	if t == iR {
		goto am
	}
	iS = m.G5
	if t != iS {
		goto bm
	}
am:
	iT = m.G31
	ci = base.B2i32(t == iT)
bn:
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		goto an
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	if ci < 0 {
		goto F
	}
	if ci != 0 {
		goto bk
	}
	iV = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7099(m, iV, cf, cg, ch)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
F:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7336(m, J, iW, iX, iY)
	a = m.M
	bo = J
	cl = 225
	goto w
ao:
	if aG == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eA
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be == eA {
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eB {
		goto H
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eC
	if eC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eD
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bf == eD {
		goto I
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eE {
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF
	if eF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eG
	if B == eG {
		L = bd
		bg = ca
		bh = cb
		goto k
	}
	iM = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[122])))
	iN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iN)+64))
	if eI != 0 {
		goto bl
	}
	iO = m.Env.PyObject_Call(m, B, eH, int32(0))
	a = m.M
	K = iO
	goto D
a:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	ia = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7023(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	Fn7023(m, e)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7023(m, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	Fn7359(m, j, b+56, b+44, b+40)
	a = m.M
	Fn7331(m, j, b+60, b+48, b+52)
	a = m.M
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[123])))
	a7 = Fn7360(m, id, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if a7 != 0 {
		goto bo
	}
	bo = j
	cl = 223
	goto w
J:
	h5 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	h6 = m.G1
	h7 = m.G10
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+30653, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	d = bX
	e = bY
	goto a
ap:
	bX = 219
	bY = k
	bZ = bQ
	b0 = b + 64
	goto J
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	if a4 == 0 {
		goto L
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dJ {
		aB = bW
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = h0
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bV
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h2 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[124])))
	if dM == 0 {
		goto bq
	}
	dN = m.G1
	dO = dM + -1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[124]))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(dN+966500+dO<<2+2488)))
	m.Env.X_Py_NewReference(m, dP)
	a = m.M
	a6 = dP
br:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aB
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	am = b
	an = a6
	goto f
l:
	db = l2
	av = aW
	bM = aX
	aZ = aY
m:
	switch av {
	case 0:
		goto bs
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dD {
		goto aq
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dE
	if dE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	av = 0
	goto m
ar:
	hv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hw = m.G43
	if hv == hw {
		goto bv
	}
	at = y
	c0 = b + 20
	U = 0
	c1 = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hx
	n = Fn7060(m, at, c0, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if U == 0 {
		goto N
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto N
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto as
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hy = m.G1
	if n != 0 {
		goto bx
	}
	g = l1
	h = 215
	i = hy + 1506
	goto b
by:
	aW = 2
	aX = cO
	o = cP
	aY = f
	goto l
bz:
	cV = m.G1
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, cV+34790)
	a = m.M
	g = l1
	h = cC
	i = cV + 1506
	goto b
a6:
	hs = m.G1
	if l2 != 0 {
		goto g
	}
	g = l1
	h = 229
	i = hs + 1506
	goto b
a5:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	hl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gT
	hn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hn
	cR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	cT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	cU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cU
	hq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hr
	if l2 != 0 {
		bd = l1
		B = cT
		ca = cR
		cb = cS
		aG = cU
		goto ao
	}
	J = l1
	ab = cT
	cc = F
	cd = cR
	ce = cS
	goto E
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gS
	hi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	if l2 != 0 {
		aN = cQ
		goto ad
	}
	ct = 0
	goto r
a3:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	if l2 != 0 {
		goto by
	}
	d = 221
	e = 0
	goto a
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	if l2 != 0 {
		goto bA
	}
	ar = 219
	T = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cL == T {
		d = ar
		e = T
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if as == 0 {
		d = ar
		e = T
		goto a
	}
	hb = m.G63
	cM = *(*int32)(unsafe.Add(a, uint32(hb)))
	if as == cM {
		goto bB
	}
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.G29
	if as == hd {
		d = ar
		e = T
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	if as == hf {
		d = ar
		e = T
		goto a
	}
	hg = Fn7105(m, as, cM)
	a = m.M
	if hg == 0 {
		d = ar
		e = T
		goto a
	}
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	aW = 3
	aX = f
	o = aT
	aY = cK
	goto l
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	if l2 != 0 {
		goto bC
	}
	ap = 218
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cH == 0 {
		d = ap
		e = S
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if aq == 0 {
		d = ap
		e = S
		goto a
	}
	g5 = m.G63
	cI = *(*int32)(unsafe.Add(a, uint32(g5)))
	if aq == cI {
		af = aS
		goto j
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.G29
	if aq == g7 {
		d = ap
		e = S
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if aq == g9 {
		d = ap
		e = S
		goto a
	}
	ha = Fn7105(m, aq, cI)
	a = m.M
	if ha == 0 {
		d = ap
		e = S
		goto a
	}
	af = aS
	goto j
a0:
	gW = m.G5
	if l2 == gW {
		goto bD
	}
	gX = m.G1
	cC = 207
	if l2 != 0 {
		goto bz
	}
	g = l1
	h = cC
	i = gX + 1506
	goto b
bD:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	cE = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[120])))
	bI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bI, gZ)
	a = m.M
	if ao == cD {
		goto bE
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	y = ao
	goto ar
bE:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto at
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cG, g1)
	a = m.M
	if g2 != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g3 = m.G1
	g = l1
	h = 215
	i = g3 + 1506
	goto b
at:
	bJ = Fn7071(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	g4 = m.G1
	if bJ != 0 {
		y = bJ
		goto ar
	}
	g = l1
	h = 215
	i = g4 + 1506
	goto b
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cJ + 1
bH:
	aW = 1
	aX = f
	o = aS
	aY = f
	goto l
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cN {
		bU = l2
		bV = aT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cN + 1
	bU = l2
	bV = aT
	goto K
bv:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cW {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cW + 1
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	at = aU
	c0 = b + 16
	U = bK
	c1 = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	hz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[126])))
	if aV != hA {
		goto bK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		au = n
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c6 + 1
	au = n
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	if au != 0 {
		goto bL
	}
	d = 218
	e = 0
	goto a
bK:
	c7 = 218
	bL = 0
	c8 = b + 72
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if c9 == bL {
		bX = c7
		bY = bL
		bZ = aV
		b0 = c8
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		bX = c7
		bY = bL
		bZ = aV
		b0 = c8
		goto J
	}
	hB = m.T0[da].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	au = hB
	goto av
bL:
	aW = 0
	aX = f
	o = au
	aY = f
	goto l
bM:
	av = 3
	aZ = hZ
	goto m
bN:
	db = hC
	av = 1
	goto m
bO:
	Z = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dF == Z {
		d = Y
		e = Z
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if aA == 0 {
		d = Y
		e = Z
		goto a
	}
	hT = m.G63
	dG = *(*int32)(unsafe.Add(a, uint32(hT)))
	if aA == dG {
		goto bP
	}
	hU = m.G22
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.G29
	if aA == hV {
		d = Y
		e = Z
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if aA == hX {
		d = Y
		e = Z
		goto a
	}
	hY = Fn7105(m, aA, dG)
	a = m.M
	if hY == 0 {
		d = Y
		e = Z
		goto a
	}
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	goto bM
bu:
	Y = 219
	az = Fn7349(m, bM)
	a = m.M
	if az != 0 {
		goto bQ
	}
	d = Y
	e = 0
	goto a
bR:
	hM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hN = m.G43
	if hM == hN {
		goto bS
	}
	z = 0
	a1 = -2147483647
	G = p
	a2 = b + 20
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hO
	k = Fn7060(m, G, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if z == 0 {
		goto P
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto aw
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	if k == bP {
		d = dh
		e = bP
		goto a
	}
	hP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[126])))
	if bQ != hQ {
		goto bT
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		dt = bR
		goto bU
	}
	ds = bR + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ds
	dt = ds
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bT = dt
	dw = k
bV:
	if 1073741823 < bT {
		goto ax
	}
	dx = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	av = 2
	bM = dw
	goto m
bW:
	W = 0
	di = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if di == W {
		d = V
		e = W
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if ax == 0 {
		d = V
		e = W
		goto a
	}
	hG = m.G63
	dj = *(*int32)(unsafe.Add(a, uint32(hG)))
	if ax == dj {
		af = o
		goto j
	}
	hH = m.G22
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.G29
	if ax == hI {
		d = V
		e = W
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if ax == hK {
		d = V
		e = W
		goto a
	}
	hL = Fn7105(m, ax, dj)
	a = m.M
	if hL != 0 {
		af = o
		goto j
	}
	d = V
	e = W
	goto a
bt:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db
	Fn7023(m, hD)
	a = m.M
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[125])))
	p = Fn7058(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	dh = 219
	if p != 0 {
		goto bR
	}
	d = dh
	e = 0
	goto a
bs:
	V = 218
	aw = Fn7349(m, o)
	a = m.M
	if aw == 0 {
		d = V
		e = 0
		goto a
	}
	dc = Fn7328(m, l0, aw, b+76)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dd {
		goto ay
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = de
	if de != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dc == 1 {
		goto bX
	}
	if dc != 0 {
		goto bW
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bN
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto Q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	R = b
	goto d
bS:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dk {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk + 1
bY:
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dl {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dl + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bN = 2
	bO = b + 16
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		z = ay
		a1 = bN
		G = X
		a2 = bO
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		z = ay
		a1 = bN
		G = X
		a2 = bO
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = ay
	a1 = bN
	G = X
	a2 = bO
	goto O
bT:
	du = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if du == 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto ap
	}
	bS = m.T0[dv].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	if bS == 0 {
		d = 219
		e = k
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = hR
	dw = bS
	goto bV
bQ:
	dy = Fn7328(m, l0, az, b+76)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dz {
		goto az
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dA
	if dA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dy == 1 {
		goto b0
	}
	if dy != 0 {
		goto bO
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = hS
	bV = o
	goto K
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dC
	if dC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	R = b
	goto d
bq:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[127])))
	dQ = m.Env.X_PyObject_GC_New(m, h4)
	a = m.M
	if dQ != 0 {
		a6 = dQ
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		am = b
		an = f
		goto f
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		am = b
		an = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	am = b
	an = f
	goto f
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ig = m.G1
	ih = m.G5
	if a7 == ih {
		L = j
		bg = d
		bh = ig + 1506
		goto k
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[128])))
	q = Fn7058(m, ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if q == b2 {
		C = j
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+4))
	il = m.G43
	if ik == il {
		goto b1
	}
	aC = q
	b3 = b2
	dX = b + 20
	dY = -2147483648
b2:
	im = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	in = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[129])))
	if H == 0 {
		C = j
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ + 1
b3:
	I = m.Env.PyObject_Vectorcall(m, aC, dX, dY, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	Fn7023(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto aA
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	if I == d4 {
		C = j
		goto c
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[130])))
	A = Fn7340(m, I, ip)
	a = m.M
	if A == 0 {
		C = j
		goto c
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[131])))
	r = Fn7340(m, I, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	if r == 0 {
		goto ag
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)+4))
	it = m.G43
	if is == it {
		goto b4
	}
	aD = r
	d9 = b + 20
	b5 = 0
	ea = -2147483648
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	aE = Fn7060(m, aD, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn7023(m, b5)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto aC
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	if aE == ed {
		goto ag
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto aD
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ef
	if ef != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aE
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	Fn7334(m, j, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		s = b7
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ei + 1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = iu
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	iv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iw = m.G43
	if iv == iw {
		goto b7
	}
	aF = s
	b8 = b6
	en = b + 20
	eo = -2147483648
b8:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	aa = Fn7060(m, aF, en, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	Fn7023(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aa != 0 {
		goto b9
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = j
	ab = A
	cc = iy
	cd = d
	ce = ix + 1506
	goto E
b1:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dT {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dT + 1
ca:
	dU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto aG
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dW
	if dW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	aC = a9
	b3 = a8
	dX = b + 16
	dY = 1
	goto b2
b4:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d5 + 1
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto aH
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	aD = ba
	d9 = b + 16
	b5 = b4
	ea = 1
	goto b5
b7:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ej {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ej + 1
ce:
	ek = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ek {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	el = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	aF = bc
	b8 = bb
	en = b + 16
	eo = 1
	goto b8
b9:
	es = Fn7328(m, l0, aa, b+76)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	iz = m.G1
	if es == 1 {
		goto cg
	}
	if es != 0 {
		J = j
		ab = A
		cc = ev
		cd = d
		ce = iz + 1506
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ew = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = j
	B = A
	ca = d
	cb = iK + 1506
	aG = iL
	goto ao
cg:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iD
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	iE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iE
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	iF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = iG
	iH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iH + 1506
	iI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = iJ
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	R = b
	goto d
bm:
	iU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	ci = iU
	goto bn
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jk = m.G5
	if bp == jk {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fe = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[128])))
	u = Fn7058(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ff = 225
	if u == 0 {
		g = l1
		h = ff
		i = fe + 1506
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jn = m.G43
	if jm == jn {
		goto ch
	}
	aI = u
	fk = b + 20
	cm = 0
	fl = -2147483648
ci:
	jo = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	jp = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[129])))
	if N == 0 {
		goto cj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fm + 1
ck:
	D = m.Env.PyObject_Vectorcall(m, aI, fk, fl, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	Fn7023(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if D != 0 {
		goto cl
	}
cj:
	jq = m.G1
	g = l1
	h = ff
	i = jq + 1506
	goto b
ch:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fg + 1
cm:
	fh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aN
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	aI = br
	fk = b + 16
	cm = bq
	fl = 1
	goto ci
cl:
	fr = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[130])))
	aJ = Fn7340(m, D, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	if aJ == 0 {
		bB = l1
		bC = D
		bD = 225
		bE = fr + 1506
		goto T
	}
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[131])))
	v = Fn7340(m, D, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	if v == 0 {
		goto V
	}
	ju = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jv = m.G43
	if ju == jv {
		goto co
	}
	aK = v
	fw = -2147483648
	fx = b + 20
	co = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	aL = Fn7060(m, aK, fx, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Fn7023(m, co)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	if aL == fA {
		goto V
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aP:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	Fn7334(m, l1, b+56, b+52, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fF {
		w = cq
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fF + 1
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = jw
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	jx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jy = m.G43
	if jx == jy {
		goto cr
	}
	fK = b + 20
	aM = w
	fL = -2147483648
	cr = cp
cs:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	ag = Fn7060(m, aM, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn7023(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fN {
		goto aR
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fO
	if fO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ag != 0 {
		goto ct
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ct = jz
	goto r
co:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fs {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fs + 1
cu:
	ft = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ft {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ft + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto aS
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	aK = bs
	fw = 1
	fx = b + 16
	co = cn
	goto cp
cr:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fG + 1
cw:
	fH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fH {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto aT
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	fK = b + 16
	aM = bu
	fL = 1
	cr = bt
	goto cs
ct:
	fP = Fn7328(m, l0, ag, b+76)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fS
	if fP == 1 {
		goto bi
	}
	if fP != 0 {
		ct = fS
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fT {
		goto aV
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fU
	if fU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = jA
	goto ad
bg:
	jN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	cx = jN
	goto bh
be:
	gi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gi {
		goto aW
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gj
	if gj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto i
a7:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto aX
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gq, j8)
	a = m.M
	if j9 != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ka = m.G1
	g = l1
	h = 229
	i = ka + 1506
	goto b
aX:
	cA = Fn7071(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	kb = m.G1
	if cA != 0 {
		E = cA
		goto a9
	}
	g = l1
	h = 229
	i = kb + 1506
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
ba:
	by = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gr {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gr + 1
cz:
	gs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gs {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gs + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gt {
		goto aY
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aY:
	gv = b + 16
	aQ = bz
	ah = by
	gw = 1
	goto bb
bc:
	gC = Fn7328(m, l0, ai, b+76)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gD {
		goto aZ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE
	if gE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kf = m.G1
	if gC == 1 {
		goto cB
	}
	if gC != 0 {
		Q = l0
		aj = l1
		x = b
		ak = 229
		al = kf + 1506
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gH {
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gI
	if gI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto g
cB:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	R = b
	goto d
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G36
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G36
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+125184, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G41
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+125184, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G35
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn12941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, il, b, b0, aY, db, b1, dc, b2, dd, b3, de, b4, df, b5, dg int32
	var b6, im, in, b7, dh, b8, di, b9, dj, ca, dk, cb, dl, aZ, io, ip int32
	var iq, cc, ir, is, dm, cd, dn, ce, it, do, dp, cf, S, T, iu, iv int32
	var iw, ix, dq, U, cg, ch, aw, V, dr, iy, ci, iz, ax, ds, dt, iA int32
	var iB, iC, a0, cj, H, iD, du, iE, dv, iF, iG, j, dw, dx, dy, ck int32
	var dz, dA, iH, iI, a1, cl, dB, dC, dD, dE, W, dF, dG, ay, cm, c int32
	var dH, dI, dJ, dK, X, dL, iJ, iK, dM, az, dN, dO, dP, dQ, dR, aA int32
	var aB, iL, cn, I, iM, dS, co, dT, cp, dU, iN, dV, dW, dX, iO, cq int32
	var iP, aC, dY, dZ, iQ, iR, iS, d0, n, iT, d1, iU, d2, iV, iW, k int32
	var d3, d4, iX, iY, Y, Z, d5, d6, cr, cs, d7, d8, v, J, a2, a3 int32
	var iZ, i0, d9, d, ea, eb, a4, ec, ed, ee, ef, i1, i2, eg, eh, a5 int32
	var ei, i3, ej, a6, ek, el, aD, i4, i5, i6, i7, ct, em, en, i8, i9 int32
	var ja, aE, eo, aF, ep, cu, cv, eq, er, g, es, et, cw, jb, cx, aa int32
	var aG, eu, ev, ew, ex, jc, ey, ez, jd, je, jf, jg, jh, eA, eB, aH int32
	var ab, eC, eD, ji, cy, jj, aI, eE, eF, jk, jl, jm, eG, cz, w, jn int32
	var jo, ac, ad, eH, eI, cA, cB, eJ, eK, x, a7, K, a8, eL, cC, eM int32
	var eN, eO, eP, eQ, cD, eR, a9, eS, eT, eU, ba, eV, eW, eX, bb, eY int32
	var eZ, f, bc, e0, e1, e2, e3, e4, bd, e5, e6, aJ, be, e7, e8, e9 int32
	var fa, jp, L, y, jq, fb, jr, js, jt, ju, jv, cE, fc, cF, fd, jw int32
	var fe, cG, ff, jx, jy, cH, cI, cJ, fg, jz, jA, aK, fh, jB, cK, jC int32
	var aL, fi, fj, jD, jE, jF, fk, o, jG, fl, jH, fm, jI, jJ, p, fn int32
	var fo, fp, jK, jL, aM, aN, fq, fr, cL, cM, fs, ft, z, N, bf, bg int32
	var jM, jN, fu, bh, fv, fw, fx, fy, cN, fz, fA, bi, fB, fC, fD, bj int32
	var fE, fF, fG, bk, fH, fI, fJ, bl, jO, fK, bm, bn, fL, fM, fN, fO int32
	var fP, fQ, fR, e, h, i, fS, fT, jP, cO, jQ, aO, fU, fV, jR, jS int32
	var jT, cP, O, jU, fW, jV, fX, jW, jX, q, fY, fZ, f0, jY, jZ, ae int32
	var aP, f1, f2, cQ, cR, f3, f4, P, bo, bp, bq, f5, j0, br, f6, f7 int32
	var f8, f9, bs, ga, gb, bt, gc, gd, ge, j1, af, j2, j3, gf, cS, aQ int32
	var r, gg, gh, gi, gj, j4, gk, j5, j6, gl, j7, j8, j9, ka, gm, cT int32
	var bu, gn, gp, gq, gr, gs, gt, gu, cU, gv, gw, gx, cV, ag, ah, ai int32
	var aR, A, gy, bv, kb, bw, bx, gz, gA, gB, gC, gD, gE, aj, by, bz int32
	var gF, gG, gH, gI, gJ, bA, gK, gL, gM, bB, gN, gO, gP, s, cW, kc int32
	var gQ, gR, gS, cX, gT, aS, gU, cY, gV, t, cZ, u, gW, kd, c0, ke int32
	var aT, gX, gY, kf, kg, kh, c1, Q, ki, gZ, kj, g0, kk, kl, l, g1 int32
	var g2, km, kn, ak, aU, g3, g4, c2, c3, g5, g6, B, R, bC, bD, g7 int32
	var aV, g8, g9, ha, hb, hc, hd, he, hf, bE, hg, hh, hi, hj, hk, hl int32
	var hm, al, bF, bG, ko, kp, bH, hn, ho, hp, hq, hr, hs, ht, hu, bI int32
	var hv, hw, hx, hy, hz, hA, bJ, hB, hC, hD, bK, hE, hF, hG, bL, hH int32
	var hI, c4, c5, c6, c7, c8, c9, C, D, E, F, G, bM, hJ, hK, am int32
	var an, ao, ap, aq, bN, hL, hM, bO, hN, hO, hP, ar, as, at, au, av int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, bP, hY, hZ, bQ, h0, h1, bR, h2 int32
	var h3, bS, h4, h5, bT, h6, h7, aW, bU, kq, kr, ks, bV, h8, h9, bW int32
	var ia, ib, bX, ic, id, bY, ie, ig, bZ, ih, ii, ij, aX int32
	var ik, kt, ku, kv int64
	_, _, _, _, _, _ = iq, i7, ja, jf, kp, ks
	da = 0
	il = m.G0
	b = il - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	ik = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ik
	b0 = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kv
	if l3 == da {
		goto aw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto aw
	}
	db = l1 + l2<<2
	switch l2 {
	case 0:
		goto bi
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto bj
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 13285
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 30796
	io = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, aZ+124823, b+48)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW == 0 {
		goto m
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ia {
		goto m
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ib
	if ib != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto n
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ic {
		goto n
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = id
	if id != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		goto o
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ie {
		goto o
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ig
	if ig != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ == 0 {
		goto p
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
p:
	ij = m.G1
	Fn12702(m, ij+13246, 888, ij+903)
	a = m.M
	aX = 0
g:
	m.G0 = b + 192
	return aX
e:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bV == 0 {
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h8 {
		goto f
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h9
	if h9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU + 13285
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU + 30796
	kq = m.G10
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, bU+124823, b+80)
	a = m.M
	goto e
bl:
	aW = T + 2
	goto c
bm:
	aW = T + 3
	goto c
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	dr = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[135])))
	ci = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[136])))
	iz = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iy, ci, iz)
	a = m.M
	if ax == V {
		goto bn
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ds {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	H = ax
bp:
	iD = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[137])))
	iE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dv == 0 {
		goto bq
	}
	iF = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, H, du)
	a = m.M
	j = iF
br:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	dw = 889
	if j != 0 {
		goto bs
	}
	dx = 0
	dy = dw
bt:
	ck = 0
	C = dx
	D = ck
	E = ck
	F = dy
	G = ck
b:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bM == 0 {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hJ {
		goto q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hK
	if hK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
q:
	am = C
	an = D
	ao = G
	ap = E
	aq = F
d:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bN == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hL {
		goto r
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hM
	if hM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bO == 0 {
		goto s
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hN {
		goto s
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hO
	if hO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
s:
	hP = m.G1
	Fn12702(m, hP+13246, aq, hP+903)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	av = 0
aB:
	if at == 0 {
		goto t
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hQ {
		goto t
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hR
	if hR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hS {
		goto u
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hT
	if hT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hU {
		goto v
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hV
	if hV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto w
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP == 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hY {
		goto x
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hZ
	if hZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bQ == 0 {
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h0 {
		goto y
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h1
	if h1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR == 0 {
		goto z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto A
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h4 {
		goto A
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h5
	if h5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
A:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		aX = av
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		aX = av
		goto g
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		aX = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aX = av
	goto g
aC:
	dm = (1 - l2) & 3
	if dm == 0 {
		cf = l2
		goto bu
	}
	cd = b + 144 + l2<<2
	dn = dm
	ce = l2
bv:
	it = *(*int32)(unsafe.Add(a, uint32(cd)))
	if it == 0 {
		aW = ce
		goto c
	}
	do = ce + 1
	dp = dn + -1
	if dp != 0 {
		cd = cd + 4
		dn = dp
		ce = do
		goto bv
	}
	cf = do
bu:
	if uint32(l2+-2) < 3 {
		goto h
	}
	S = b + 144 + cf<<2
	T = cf
bw:
	iu = *(*int32)(unsafe.Add(a, uint32(S)))
	if iu == 0 {
		aW = T
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if iv != 0 {
		goto bx
	}
	aW = T + 1
	goto c
bi:
	cc = 0
	ir = m.G1
	is = Fn12822(m, l3, db, b+112, cc, b+144, l2, aY, ir+13285, cc)
	a = m.M
	if is < cc {
		goto e
	}
	goto aC
aw:
	if l2 != 5 {
		goto bk
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dh {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dh + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < di {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = di + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dj + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dk {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dk + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	goto h
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dg + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = 0
	im = m.G1
	in = Fn12822(m, l3, db, b+112, b6, b+144, l2, aY, im+13285, b6)
	a = m.M
	if in < b6 {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto aC
ay:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < df {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = df + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	goto ax
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < de {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = de + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	goto ay
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dd {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dd + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	goto az
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	goto aA
bx:
	iw = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if iw == 0 {
		goto bl
	}
	ix = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if ix == 0 {
		goto bm
	}
	dq = T + 4
	if dq != 5 {
		S = S + 16
		T = dq
		goto bw
	}
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	C = c4
	D = c5
	E = c6
	F = c7
	G = c8
	goto b
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto aD
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iI = m.G43
	if iH == iI {
		goto bI
	}
	W = 0
	dF = -2147483648
	dG = b + 116
	ay = j
bJ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	c = Fn12691(m, ay, dG, dF, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	if W == cm {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dH {
		goto C
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	if dI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto aE
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	if c == X {
		C = X
		D = X
		E = X
		F = dw
		G = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dM = 0
	az = m.Env.PyObject_VectorcallMethod(m, iK, b+112, int32(-2147483646), dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if az != 0 {
		goto bL
	}
	dP = 0
	C = dM
	D = dP
	E = dP
	F = 890
	G = c
	goto b
bn:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aG
	}
	iA = m.G11
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dt, iB)
	a = m.M
	if iC != 0 {
		goto bM
	}
	a0 = 0
	c4 = a0
	c5 = a0
	c6 = a0
	c7 = 889
	c8 = a0
	c9 = b + 184
	goto B
aG:
	cj = Fn12705(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	if cj != 0 {
		H = cj
		goto bp
	}
	dx = 0
	dy = 889
	goto bt
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bq:
	iG = m.Env.PyObject_GetAttr(m, H, du)
	a = m.M
	j = iG
	goto br
bI:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dB + 1
bN:
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		goto aH
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	W = cl
	dF = 1
	dG = b + 112
	ay = a1
	goto bJ
bL:
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dQ {
		goto aI
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dR
	if dR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	aA = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cn = iL
bP:
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	if I == 0 {
		goto bQ
	}
	iM = m.G5
	if I != iM {
		goto bR
	}
bQ:
	dS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dS != 0 {
		cn = dS
		goto bP
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	dV = co
bS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dX = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[135])))
	cq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[139])))
	iP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cq, iP)
	a = m.M
	if aC == dW {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		n = aC
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY + 1
	n = aC
aJ:
	iT = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[140])))
	iU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if d2 == 0 {
		goto bU
	}
	iV = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, n, d1)
	a = m.M
	k = iV
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	if k == 0 {
		f = n
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto aK
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G43
	if iX == iY {
		goto bW
	}
	v = 0
	J = k
	a2 = aA
	a3 = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i0
	d9 = 0
	d = Fn12691(m, J, a2, a3, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if v == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	if d == ee {
		f = a4
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i1 = m.G21
	if ef == i1 {
		goto bX
	}
	i2 = m.G20
	if ef != i2 {
		goto bY
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eg != 2 {
		aD = eg
		goto aM
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ei {
		ej = eh
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ei + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ej = i3
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	cu = a5
	cv = a6
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto aO
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	if er != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aH = cu
	ab = cv
F:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eC
	eD = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[135])))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[142])))
	jj = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cy, jj)
	a = m.M
	if aI == eC {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eE + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	w = aI
b3:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G43
	if jn == jo {
		goto b4
	}
	x = 0
	a7 = -2147483647
	K = w
	a8 = aA
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	eL = 0
	cC = Fn12691(m, K, a8, a7, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	if x == eL {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto aP
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if cC != 0 {
		goto b5
	}
	cD = eO
aQ:
	ag = 0
	ah = aH
	ai = ab
	aR = 902
	A = cD
i:
	gy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gy)))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kb
	bw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bv == 0 {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	if bx == 0 {
		goto J
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gB {
		goto J
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gC
	if gC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
J:
	if bw == 0 {
		goto K
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gD {
		goto K
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gE
	if gE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bz == by {
		goto L
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gF {
		goto L
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gG
	if gG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gH
	if A == gH {
		goto M
	}
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gI {
		goto M
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gJ
	if gJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bA == 0 {
		goto N
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		goto N
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
N:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gM
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == gM {
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gN {
		goto O
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gO
	if gO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
O:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	s = *(*int32)(unsafe.Add(a, uint32(gP)))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(gP))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cW
	if s == cW {
		goto b6
	}
	kc = m.G5
	if s != kc {
		goto b7
	}
b6:
	gQ = 0
	if s == gQ {
		goto P
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto P
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	gV = 0
	t = gV
	cZ = gQ
	u = gV
b8:
	Fn12840(m, aj, b+168, b+172, b+176)
	a = m.M
	gW = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[135])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[139])))
	ke = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kd, c0, ke)
	a = m.M
	if aT == 0 {
		goto b9
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gX + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aT
	Q = aT
cb:
	ki = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[143])))
	kj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if g0 == 0 {
		goto cc
	}
	kk = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, Q, gZ)
	a = m.M
	l = kk
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	if l == 0 {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g1 {
		goto aR
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2
	if g2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kn = m.G43
	if km == kn {
		goto ce
	}
	B = 0
	R = l
	bC = -2147483647
	bD = aA
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	g7 = 0
	aV = Fn12691(m, R, bD, bC, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	if B == g7 {
		goto R
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g8 {
		goto R
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g9
	if g9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	ha = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hc
	if aV == hc {
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hd {
		goto aT
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = he
	if he != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	hf = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cZ
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hg
	if bE == hg {
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hh {
		goto S
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hi
	if hi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto T
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	hl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hl {
		goto U
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hm
	if hm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	al = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bG == 0 {
		goto aU
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if ko == al {
		goto aU
	}
	kp = m.Env.PyException_SetTraceback(m, bG, al)
	a = m.M
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bG
	if bH == 0 {
		goto V
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hn {
		goto V
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ho
	if ho != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
V:
	if bF == 0 {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
W:
	if al == 0 {
		goto X
	}
	hr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hr {
		goto X
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hs
	if hs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ht
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = aR
	c8 = c
	c9 = b + 176
	goto B
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dT + 1
cf:
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	dU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dU + 1
cg:
	iN = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	dV = iN
	goto bS
k:
	cV = 0
	ag = cV
	ah = cV
	ai = aJ
	aR = 892
	A = cV
	goto i
aV:
	gx = 0
	ag = aK
	ah = gx
	ai = aJ
	aR = 897
	A = gx
	goto i
aW:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fS
	fT = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[135])))
	cO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[139])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jP, cO, jQ)
	a = m.M
	if aO == fS {
		goto ch
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fU {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fU + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	O = aO
cj:
	jU = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[143])))
	jV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fX == 0 {
		goto ck
	}
	jW = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, O, fW)
	a = m.M
	q = jW
cl:
	fY = 904
	if q != 0 {
		goto cm
	}
	C = e
	D = h
	E = i
	F = fY
	G = c
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bc == 0 {
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Y:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e2
	if f == e2 {
		goto Z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e5 {
		goto aa
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e6
	if e6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	be = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if be == aJ {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e7 {
		goto ab
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e8
	if e8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	jp = m.G86
	if fa == e9 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	y = *(*int32)(unsafe.Add(a, uint32(jp)))
	if L == y {
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jq)+84))
	if fb&67108864 == 0 {
		goto cn
	}
	jr = Fn12829(m, L, y)
	a = m.M
	cH = jr
aX:
	if cH == 0 {
		goto k
	}
ac:
	cI = m.G1
	Fn12702(m, cI+13246, 892, cI+903)
	a = m.M
	Fn12840(m, aB, b+188, b+184, b+180)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[144])))
	fg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fg {
		aK = cJ
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fg + 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[144])))
	aK = jA
co:
	fh = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[135])))
	cK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[145])))
	jC = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cK, jC)
	a = m.M
	if aL == 0 {
		goto cp
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fi {
		o = aL
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fi + 1
	o = aL
aY:
	jG = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[146])))
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fm == 0 {
		goto cq
	}
	jI = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, o, fl)
	a = m.M
	p = jI
cr:
	fn = 897
	if p != 0 {
		goto cs
	}
	ag = aK
	ah = 0
	ai = aJ
	aR = fn
	A = o
	goto i
bT:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto aZ
	}
	iQ = m.G11
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, dZ, iR)
	a = m.M
	if iS != 0 {
		goto ct
	}
	f = 0
	goto a
aZ:
	d0 = Fn12705(m, cq)
	a = m.M
	if d0 != 0 {
		n = d0
		goto aJ
	}
	f = 0
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bU:
	iW = m.Env.PyObject_GetAttr(m, n, d1)
	a = m.M
	k = iW
	goto bV
bW:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d6 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
	cr = 3
	cs = b + 112
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		v = Y
		J = Z
		a2 = cs
		a3 = cr
		goto D
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		v = Y
		J = Z
		a2 = cs
		a3 = cr
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = Y
	J = Z
	a2 = cs
	a3 = cr
	goto D
bY:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g == 0 {
		f = a4
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto a0
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw
	jb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(jb)+112))
	aa = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	if aa == cw {
		eu = cw
		goto cw
	}
	aG = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	if aG != 0 {
		goto cx
	}
	eu = 1
cw:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto a1
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	ex = 0
	jc = Fn12861(m)
	a = m.M
	if jc != 0 {
		f = ex
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	ey = m.G1
	if aa != 0 {
		goto cy
	}
	ez = 30796
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, ey+60307, b+32)
	a = m.M
	f = ex
	goto a
cA:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
cB:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		cu = aE
		cv = aF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep + 1
	cu = aE
	cv = aF
	goto aN
aM:
	if aD < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	i4 = m.G1
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+124907, b)
	a = m.M
	f = a4
	goto a
bX:
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if el == 2 {
		goto cA
	}
	aD = el
	goto aM
cC:
	ct = 0
	if aD < ct {
		f = ct
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	em = m.G1
	if aD == 1 {
		goto cD
	}
	en = 30796
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = em + en
	i8 = m.G25
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, em+60307, b+16)
	a = m.M
	f = ct
	goto a
cD:
	en = 125401
	goto cE
cx:
	jg = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	jh = Fn12864(m, jg)
	a = m.M
	if 0 <= jh {
		goto cF
	}
	f = g
	goto a
cy:
	ez = 125401
	goto cz
cF:
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		aH = aa
		ab = aG
		goto F
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eB
	if eB != 0 {
		aH = aa
		ab = aG
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = aa
	ab = aG
	goto F
b5:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eR
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a9 == eR {
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eS {
		goto ad
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eT
	if eT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ad:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eU
	ba = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ba == eU {
		goto ae
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eV {
		goto ae
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ae:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eX
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == eX {
		goto af
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = cC
	h = aH
	i = ab
	goto aW
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto a2
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eF, jl)
	a = m.M
	if jm != 0 {
		goto cG
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eG
	cD = eG
	goto aQ
a2:
	cz = Fn12705(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	if cz != 0 {
		w = cz
		goto b3
	}
	cD = 0
	goto aQ
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
b4:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eH {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eH + 1
cH:
	eI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eI {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eI + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	cA = 2
	cB = b + 112
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eJ {
		x = ac
		a7 = cA
		K = ad
		a8 = cB
		goto G
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eK
	if eK != 0 {
		x = ac
		a7 = cA
		K = ad
		a8 = cB
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = ac
	a7 = cA
	K = ad
	a8 = cB
	goto G
cn:
	js = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+84))
	if -1 < jt {
		goto l
	}
	if -1 < fb {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if ju&1073741824 == 0 {
		goto l
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if jv&64 == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cE == 0 {
		goto cJ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if fc < 1 {
		goto k
	}
	cF = cE + 16
	fd = fc
cK:
	jw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if jw == y {
		goto ac
	}
	fe = fd + -1
	if fe == 0 {
		goto k
	}
	cF = cF + 4
	fd = fe
	goto cK
l:
	jy = m.Env.PyErr_GivenExceptionMatches(m, L, y)
	a = m.M
	cH = jy
	goto aX
cJ:
	cG = L
cL:
	if cG == 0 {
		goto cM
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cG)+128))
	if ff != y {
		cG = ff
		goto cL
	}
	goto ac
cM:
	jx = m.G14
	cH = base.B2i32(y == jx)
	goto aX
cp:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cN
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fj, jE)
	a = m.M
	if jF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fk = Fn12705(m, cK)
	a = m.M
	if fk == 0 {
		goto aV
	}
	o = fk
	goto aY
cq:
	jJ = m.Env.PyObject_GetAttr(m, o, fl)
	a = m.M
	p = jJ
	goto cr
cs:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto a3
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a3:
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G43
	if jK == jL {
		goto cO
	}
	z = 0
	N = p
	bf = aA
	bg = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jN
	fu = 0
	bh = Fn12691(m, N, bf, bg, fu)
	a = m.M
	if z == fu {
		goto ah
	}
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fv {
		goto ah
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	if bh != 0 {
		goto cP
	}
	cN = 0
	ag = aK
	ah = cN
	ai = cN
	aR = fn
	A = cN
	goto i
cO:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fq {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fq + 1
cQ:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr + 1
cR:
	cL = 3
	cM = b + 112
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		z = aN
		N = aM
		bf = cM
		bg = cL
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ft
	if ft != 0 {
		z = aN
		N = aM
		bf = cM
		bg = cL
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = aN
	N = aM
	bf = cM
	bg = cL
	goto ag
cP:
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto a5
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a5:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bi == 0 {
		goto ai
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	bj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bj == fD {
		goto aj
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fE {
		goto aj
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF
	if fF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bk == fG {
		goto ak
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fH {
		goto ak
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fI
	if fI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(fJ)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jO
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fK
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bl == fK {
		goto al
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	if bn == 0 {
		goto am
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		goto am
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
am:
	fP = 0
	if bm == fP {
		goto an
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	e = aK
	h = 0
	i = fP
	goto aW
ch:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto a6
	}
	jR = m.G11
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fV, jS)
	a = m.M
	if jT != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
cT:
	am = e
	an = h
	ao = c
	ap = i
	aq = 904
	goto d
a6:
	cP = Fn12705(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cP
	if cP != 0 {
		O = cP
		goto cj
	}
	goto cT
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
ck:
	jX = m.Env.PyObject_GetAttr(m, O, fW)
	a = m.M
	q = jX
	goto cl
cm:
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fZ {
		goto a7
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f0
	if f0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jZ = m.G43
	if jY == jZ {
		goto cU
	}
	P = q
	bo = -2147483647
	bp = aA
	bq = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	f5 = 0
	j0 = Fn12691(m, P, bp, bo, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j0
	br = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if br == f5 {
		goto ap
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bs != 0 {
		goto cV
	}
	C = e
	D = h
	E = i
	F = fY
	G = c
	goto b
cU:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f1 + 1
cW:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2 + 1
cX:
	cQ = 2
	cR = b + 112
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		P = aP
		bo = cQ
		bp = cR
		bq = ae
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		P = aP
		bo = cQ
		bp = cR
		bq = ae
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	P = aP
	bo = cQ
	bp = cR
	bq = ae
	goto ao
cV:
	ga = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a9:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bt
	gc = 905
	if bt == 0 {
		C = e
		D = h
		E = i
		F = gc
		G = c
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = aw
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ge {
		af = bt
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ge + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	af = j1
cZ:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = e
	j2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j3 = m.G21
	if j2 != j3 {
		goto c0
	}
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gf + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	aQ = U
c2:
	r = m.Env.PyNumber_Add(m, af, aQ)
	a = m.M
	if r != 0 {
		goto c3
	}
	C = e
	D = h
	E = i
	F = gc
	G = c
	goto b
c0:
	cS = m.Env.PySequence_Tuple(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	if cS != 0 {
		aQ = cS
		goto c2
	}
	am = e
	an = h
	ao = c
	ap = i
	aq = 905
	goto d
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto bb
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	j4 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j4)+64))
	if gk == 0 {
		goto c4
	}
	j5 = m.G1
	j6 = m.Env.Py_EnterRecursiveCall(m, j5+19531)
	a = m.M
	if j6 != 0 {
		goto bc
	}
	gl = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, cg, r, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gl != 0 {
		bu = gl
		goto bd
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 != 0 {
		goto bc
	}
	j8 = m.G1
	j9 = m.G12
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+56327)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
c5:
	cU = 905
	gv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gv {
		am = e
		an = h
		ao = c
		ap = i
		aq = cU
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gw
	if gw != 0 {
		am = e
		an = h
		ao = c
		ap = i
		aq = cU
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	am = e
	an = h
	ao = c
	ap = i
	aq = cU
	goto d
bd:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto be
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
be:
	gq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gs = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < gt {
		ar = e
		as = h
		at = c
		au = i
		av = gs
		goto aB
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = gt + 1
	ar = e
	as = h
	at = c
	au = i
	av = gu
	goto aB
c4:
	gm = 0
	cT = m.Env.PyObject_Call(m, cg, r, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT == gm {
		goto c5
	}
	bu = cT
	goto bd
b7:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gT + 1
c6:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aS != 0 {
		goto c7
	}
	cY = 0
bg:
	t = cY
	cZ = s
	u = cX
	goto b8
c7:
	gU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gU {
		cY = aS
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU + 1
	cY = aS
	goto bg
j:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = cZ
	if bI == 0 {
		goto aq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hv {
		goto aq
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hw
	if hw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aq:
	if u == 0 {
		goto ar
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hx {
		goto ar
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hy
	if hy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if t == 0 {
		goto as
	}
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		goto as
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ == 0 {
		goto at
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hB {
		goto at
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hC
	if hC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hD
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bK == hD {
		goto au
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hE {
		goto au
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hF
	if hF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
au:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bL == hG {
		goto av
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hH {
		goto av
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hI
	if hI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
av:
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = 904
	c8 = c
	c9 = b + 176
	goto B
b9:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto bh
	}
	kf = m.G11
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gY, kg)
	a = m.M
	if kh != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto j
bh:
	c1 = Fn12705(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c1
	if c1 == 0 {
		goto j
	}
	Q = c1
	goto cb
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
cc:
	kl = m.Env.PyObject_GetAttr(m, Q, gZ)
	a = m.M
	l = kl
	goto cd
ce:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = g3 + 1
c9:
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g4 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = g4 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	c2 = 2
	c3 = b + 112
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		B = aU
		R = ak
		bC = c2
		bD = c3
		goto Q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		B = aU
		R = ak
		bC = c2
		bD = c3
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = aU
	R = ak
	bC = c2
	bD = c3
	goto Q
}
func Fn13036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j2, b, bQ, j3, bR, c4, c5, eo, c6, ep, c7, eq, j4, j5, er, j6 int32
	var es, j7, et, c8, eu, bS, ev, c9, ew, j8, ex, j9, ey, da, ez, bT int32
	var eA, db, eB, ka, eC, kb, eD, dc, kc, bU, kd, ke, kf, bV, eE, eF int32
	var dd, bW, eG, eH, bX, eI, de, df, dg, eJ, kg, eK, kh, eL, eM, bY int32
	var eN, eO, ki, eP, kj, kk, bZ, eQ, kl, eR, km, eS, kn, v, c, n int32
	var b0, b1, ad, eT, eU, eV, eW, eX, ko, dh, kp, bn, eY, aT, kq, eZ int32
	var e0, e1, kr, ks, kt, b2, e2, e3, b3, e4, e5, b4, e6, e7, b5, e8 int32
	var e9, b6, fa, fb, fc, fd, ku, kv, kw, fe, H, kx, ky, di, dj, ff int32
	var fg, fh, fi, fj, bo, aU, fk, e, fl, fm, fn, fo, b7, fp, fq, fr int32
	var kz, dk, kA, bp, fs, ft, fu, kB, kC, kD, dl, kE, bq, dm, fv, fw int32
	var kF, dn, kG, br, fx, fy, fz, kH, kI, kJ, do, kK, aV, dp, fA, b8 int32
	var kL, kM, b9, fB, fC, fD, h, kN, fE, kO, dq, fF, kP, dr, kQ, bs int32
	var fG, fH, kR, kS, kT, kU, kV, fI, I, kW, kX, ds, dt, fJ, fK, fL int32
	var fM, aW, bt, fN, fO, g, fP, fQ, fR, fS, am, kY, fT, fU, fV, kZ int32
	var k0, ca, k1, fW, k2, k3, k4, k5, fX, aX, k6, k7, k8, bu, bv, fY int32
	var fZ, f0, k9, la, bw, f1, f2, f3, lb, f4, f5, lc, f6, f7, cb, f8 int32
	var f9, ld, du, le, bx, ga, gb, gc, lf, lg, lh, li, lj, dv, lk, by int32
	var dw, gd, ll, aY, ge, gf, lm, gg, gh, ln, aZ, gi, gj, lo, gk, gl int32
	var lp, a0, gm, gn, lq, gp, gq, lr, ls, a1, gr, gs, lt, gt, gu, lu int32
	var gv, lv, cc, lw, gw, lx, gx, ly, an, gy, lz, gz, lA, gA, lB, lC int32
	var gB, gC, bz, gD, lD, gE, lE, dx, lF, lG, gF, gG, gH, gI, gJ, gK int32
	var gL, k, f, i, gM, lH, dy, lI, bA, gN, gO, gP, lJ, lK, lL, dz int32
	var lM, bB, dA, gQ, lN, dB, gR, lO, lP, gS, gT, gU, j, gV, lQ, dC int32
	var lR, bC, gW, gX, lS, lT, lU, gY, J, lV, gZ, lW, g0, lX, lY, K int32
	var cd, g1, g2, lZ, l4, dD, dE, g3, g4, g5, g6, a2, g7, g8, ao, l5 int32
	var ap, g9, l, ha, hb, hc, hd, he, hf, hg, hh, hi, ce, l6, l7, l8 int32
	var d, l9, ma, mb, mc, hj, hk, hl, cf, md, me, hm, mf, mg, mh, cg int32
	var mi, dF, ch, a3, mj, ci, mk, ml, mm, hn, L, ho, hp, mn, cj, mo int32
	var mp, mq, hq, ae, dG, mr, ms, mt, hr, mu, mv, hs, ht, hu, hv, hw int32
	var a4, hx, hy, hz, hA, mw, mx, hB, my, aq, hC, mz, mA, ck, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, mB, mC, hP, mD, mE, mF int32
	var cl, mG, hQ, dH, dI, ar, mH, cm, mI, mJ, mK, hR, N, hS, hT, mL int32
	var dJ, cn, mM, mN, mO, hU, af, dK, mP, mQ, mR, hV, mS, mT, hW, hX int32
	var hY, hZ, h0, a5, h1, h2, h3, h4, mU, mV, h5, mW, as, h6, mX, mY int32
	var co, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, a6, il int32
	var im, in, io, dL, cp, cq, cr, ip, iq, mZ, dM, m0, bD, ir, is, m1 int32
	var m2, m3, m4, m5, it, O, m6, iu, m7, iv, m8, m9, w, iw, na, ix int32
	var iy, iz, iA, iB, iC, nb, nc, nd, ne, nf, ng, nh, a7, iD, iE, iF int32
	var ni, a8, iG, iH, iI, iJ, iK, iL, iM, iN, iO, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, iP, iQ, iR, nj, dX, nk, bE, iS, iT, nl, nm int32
	var nn, no, np, iU, P, nq, iV, nr, iW, ns, nt, Q, nu, dY, iX, iY int32
	var nv, nw, dZ, d0, iZ, i0, i1, i2, at, i3, i4, a9, nx, au, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, je, jf, ny, d1, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, d2, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, jg, jh, ji, nz, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, jj, jk, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, x, y, z, A, B, C, D int32
	var E, F, G, jl, jm, av, aw, ax, ay, az, aA, aB, aC, aD, jn, jo int32
	var jp, jq, nA, jr, js, cO, jt, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ju, ag, ah, ai, aj, ak, al, jv, jw, ec, ed, jx, o, p, q, r int32
	var s, t, u, jy, aE, aF, aG, aH, aI, aJ, aK, aL, aM, jz, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var jA, jB, bl, aN, bm, aO, aP, aQ, aR, aS, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, cY, jQ, jR, cZ, jS, jT, c0, jU int32
	var jV, c1, jW, jX, c2, jY, jZ, c3, j0, j1, bP int32
	var en, nB, nC, nD int64
	_, _, _, _ = kf, kq, kt, nf
	j2 = m.G0
	b = j2 - 160
	m.G0 = b
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = en
	bQ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j3
	nB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nD
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 < 0 {
		goto n
	}
	if c4 == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 84057
	kq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bv
	}
	eZ = aT + 6360
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	if l2 < 1 {
		goto bx
	}
	e0 = 3
by:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	if l2 < 1 {
		goto bz
	}
	e1 = aT + 30796
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e1
	kr = m.G10
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, aT+124823, b)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b2 == 0 {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e2 {
		goto o
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = e3
	if e3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b3 == 0 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e4 {
		goto p
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = e5
	if e5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b4 == 0 {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < e6 {
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = e7
	if e7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b5 == 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < e8 {
		goto r
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = e9
	if e9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fa {
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fb
	if fb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
s:
	fc = m.G1
	Fn12972(m, fc+84050, 70, fc+3058)
	a = m.M
	bP = 0
j:
	m.G0 = b + 160
	return bP
k:
	if aS == 0 {
		goto t
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jC {
		goto t
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jD
	if jD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jE {
		goto u
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jF
	if jF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jG {
		goto v
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jH
	if jH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	jI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jI {
		goto Z
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jJ
	if jJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Z:
	if aP == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
w:
	jM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jM {
		goto aa
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jN
	if jN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aa:
	if aN == 0 {
		goto x
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jO {
		goto x
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jP
	if jP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cY == 0 {
		goto y
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jQ {
		goto y
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jR
	if jR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cZ == 0 {
		goto z
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jS {
		goto z
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jT
	if jT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c0 == 0 {
		goto A
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < jU {
		goto A
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = jV
	if jV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c1 == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jW {
		goto B
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jX
	if jX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 == 0 {
		goto C
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jY {
		goto C
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jZ
	if jZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c3 == 0 {
		bP = aR
		goto j
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j0 {
		bP = aR
		goto j
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j1
	if j1 != 0 {
		bP = aR
		goto j
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	bP = aR
	goto j
ab:
	jA = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jA {
		bl = cP
		aN = cR
		bm = cS
		aO = cT
		aP = cU
		aQ = cV
		aR = cW
		aS = cX
		goto k
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jB
	if jB != 0 {
		bl = cP
		aN = cR
		bm = cS
		aO = cT
		aP = cU
		aQ = cV
		aR = cW
		aS = cX
		goto k
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	bl = cP
	aN = cR
	bm = cS
	aO = cT
	aP = cU
	aQ = cV
	aR = cW
	aS = cX
	goto k
ac:
	if ef == 0 {
		bl = ee
		aN = eg
		bm = eh
		aO = ei
		aP = ej
		aQ = ek
		aR = el
		aS = em
		goto k
	}
	cP = ee
	cQ = ef
	cR = eg
	cS = eh
	cT = ei
	cU = ej
	cV = ek
	cW = el
	cX = em
	goto ab
c:
	jz = m.G1
	Fn12972(m, jz+84050, aM, jz+3058)
	a = m.M
	ee = aE
	ef = aF
	eg = aG
	eh = aH
	ei = aI
	ej = aJ
	ek = aK
	el = 0
	em = aL
	goto ac
a:
	jy = 0
	aE = o
	aF = p
	aG = q
	aH = r
	aI = jy
	aJ = s
	aK = jy
	aL = t
	aM = u
	goto c
ad:
	jx = 0
	o = ad
	p = jx
	q = c
	r = n
	s = v
	t = jx
	u = 95
	goto a
D:
	kx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ky = m.G43
	if kx == ky {
		goto bB
	}
	fj = b + 132
	bo = H
	aU = 0
	fk = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	e = Fn12971(m, bo, fj, fk)
	a = m.M
	if aU == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	fn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	b7 = 0
	if e != 0 {
		goto bD
	}
	ec = ad
	ed = 95
af:
	o = ec
	p = 0
	q = c
	r = n
	s = v
	t = b7
	u = ed
	goto a
bE:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto bF
	}
	ku = m.G11
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, fd, kv)
	a = m.M
	if kw == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	fe = Fn12978(m, dh)
	a = m.M
	if fe == 0 {
		goto ad
	}
	H = fe
	goto D
F:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eT + 1
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eU + 1
bH:
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eV + 1
bI:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
bJ:
	eX = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[152])))
	dh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[153])))
	kp = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, ko, dh, kp)
	a = m.M
	if bn == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eY {
		H = bn
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eY + 1
	H = bn
	goto D
V:
	dd = 0
	switch l2 + -1 {
	case 0:
		de = dd
		df = dd
		goto ag
	case 1:
		eH = dd
		goto ah
	case 2:
		goto bK
	default:
		goto bu
	}
n:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bV == 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eE {
		goto i
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eF
	if eF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto i
W:
	j4 = m.G1
	j5 = Fn13018(m, l3, l1+l2<<2, b+128, b+80, l2, c4, j4+84057)
	a = m.M
	if j5 < 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if er != 0 {
		c8 = er
		goto bL
	}
	j6 = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < es {
		goto bM
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = es + 1
bM:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = et
	c8 = et
bL:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eu != 0 {
		c9 = eu
		goto bN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ev {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ev + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	c9 = bS
bN:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ew != 0 {
		da = ew
		goto bP
	}
	j8 = m.G31
	ex = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < ex {
		goto bQ
	}
	j9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(j9))) = ex + 1
bQ:
	ey = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ey
	da = ey
bP:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ez != 0 {
		db = ez
		goto bR
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eA + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	db = bT
bR:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eB != 0 {
		dc = eB
		goto bT
	}
	ka = m.G30
	eC = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < eC {
		goto bU
	}
	kb = m.G30
	*(*int32)(unsafe.Add(a, uint32(kb))) = eC + 1
bU:
	eD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eD
	dc = eD
bT:
	if l2 != 0 {
		v = c8
		c = db
		n = c9
		b0 = da
		b1 = dc
		goto F
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if kc != 0 {
		v = c8
		c = db
		n = c9
		b0 = da
		b1 = dc
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + 84057
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU + 125401
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bU+124823, b+48)
	a = m.M
	goto n
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	goto W
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ep {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ep + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	goto X
bt:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eo + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	goto Y
ag:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eJ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eJ + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	if de != 0 {
		eM = de
		goto bZ
	}
	kg = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < eK {
		goto b0
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(kh))) = eK + 1
b0:
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eL
	eM = eL
bZ:
	if df != 0 {
		eO = df
		goto b1
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eN {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eN + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	eO = bY
b1:
	ki = m.G31
	eP = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < eP {
		goto b3
	}
	kj = m.G31
	*(*int32)(unsafe.Add(a, uint32(kj))) = eP + 1
b3:
	kk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kk
	bZ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eQ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	kl = m.G30
	eR = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < eR {
		goto b5
	}
	km = m.G30
	*(*int32)(unsafe.Add(a, uint32(km))) = eR + 1
b5:
	eS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eS
	kn = m.G31
	v = eM
	c = bZ
	n = eO
	b0 = kn
	b1 = eS
	goto F
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eI {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eI + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	de = bX
	df = eH
	goto ag
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	eH = bW
	goto ah
bv:
	eZ = aT + 7330
	goto bw
bx:
	e0 = 1
	goto by
bz:
	e1 = aT + 125401
	goto bA
bB:
	di = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ff {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ff + 1
b8:
	fg = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fg + 1
b9:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto ai
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	fj = b + 128
	bo = di
	aU = dj
	fk = 2
	goto bC
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fp {
		goto aj
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fq
	if fq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	fr = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[152])))
	dk = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[154])))
	kA = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, kz, dk, kA)
	a = m.M
	if bp == 0 {
		goto ca
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fs < 1073741824 {
		goto cb
	}
	if n == bp {
		goto G
	}
	h = n
H:
	kN = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < fE {
		goto cc
	}
	kO = m.G5
	*(*int32)(unsafe.Add(a, uint32(kO))) = fE + 1
cc:
	dq = m.G5
	if v != dq {
		goto cd
	}
	k = e
	f = dq
	i = dq
ce:
	gM = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[152])))
	dy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[154])))
	lI = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, lH, dy, lI)
	a = m.M
	if bA == 0 {
		goto cf
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gN < 1073741824 {
		goto cg
	}
	if c == bA {
		goto I
	}
	j = c
J:
	gV = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[152])))
	dC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[155])))
	lR = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, dC, lR)
	a = m.M
	if bC == 0 {
		goto ch
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gW {
		J = bC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gW + 1
	J = bC
ak:
	lV = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[156])))
	lW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if g0 == 0 {
		goto ci
	}
	lX = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, J, gZ)
	a = m.M
	K = lX
cj:
	if K != 0 {
		goto ck
	}
	cd = 0
	x = k
	y = f
	z = j
	A = cd
	B = i
	C = cd
	D = J
	E = cd
	F = 117
	G = cd
d:
	jl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jl {
		av = x
		aw = y
		ax = z
		ay = A
		az = B
		aA = C
		aB = E
		aC = F
		aD = G
		goto K
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jm
	if jm != 0 {
		av = x
		aw = y
		ax = z
		ay = A
		az = B
		aA = C
		aB = E
		aC = F
		aD = G
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	av = x
	aw = y
	ax = z
	ay = A
	az = B
	aA = C
	aB = E
	aC = F
	aD = G
K:
	if aD == 0 {
		aE = av
		aF = aw
		aG = ax
		aH = h
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		goto c
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jn {
		aE = av
		aF = aw
		aG = ax
		aH = h
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		goto c
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jo
	if jo == 0 {
		d3 = av
		d4 = aw
		d5 = ax
		d6 = ay
		d7 = az
		d8 = aA
		d9 = aB
		ea = aC
		eb = aD
		goto L
	}
	aE = av
	aF = aw
	aG = ax
	aH = h
	aI = ay
	aJ = az
	aK = aA
	aL = aB
	aM = aC
	goto c
al:
	ec = e
	ed = 96
	goto af
am:
	ec = e
	ed = 97
	goto af
G:
	fw = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[152])))
	dn = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[154])))
	kG = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, kF, dn, kG)
	a = m.M
	if br == 0 {
		goto cl
	}
	fx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fx {
		b8 = br
		goto M
	}
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = fy
	aV = br
	dp = fy
cm:
	if 1073741823 < dp {
		b8 = aV
		goto M
	}
	fA = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fA
	if fA != 0 {
		b8 = aV
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	b8 = aV
M:
	kL = m.G31
	kM = m.G30
	if c == b8 {
		goto cn
	}
	b9 = kL
co:
	fB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fB {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fB + 1
cp:
	fC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	h = b9
	goto H
ao:
	if 1073741823 < dm {
		goto ap
	}
	fv = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	if n == bq {
		goto G
	}
	h = n
	goto H
ca:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cq
	}
	kB = m.G11
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, fu, kC)
	a = m.M
	if kD == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	dl = Fn12978(m, dk)
	a = m.M
	if dl == 0 {
		goto al
	}
	kE = *(*int32)(unsafe.Add(a, uint32(dl)))
	bq = dl
	dm = kE
	goto ao
cb:
	ft = fs + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ft
	bq = bp
	dm = ft
	goto ao
ap:
	if n != bq {
		h = n
		goto H
	}
	goto G
cl:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cr
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fz, kI)
	a = m.M
	if kJ == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	do = Fn12978(m, dn)
	a = m.M
	if do == 0 {
		goto am
	}
	kK = *(*int32)(unsafe.Add(a, uint32(do)))
	aV = do
	dp = kK
	goto cm
cn:
	b9 = kM
	goto co
aq:
	o = e
	p = jw
	q = c
	r = h
	s = v
	t = b7
	u = 100
	goto a
b:
	jv = 0
	aE = ag
	aF = ah
	aG = ai
	aH = h
	aI = aj
	aJ = ak
	aK = jv
	aL = jv
	aM = al
	goto c
ar:
	ag = e
	ah = ju
	ai = c
	aj = am
	ak = g
	al = 110
	goto b
L:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aE = d3
	aF = d4
	aG = d5
	aH = h
	aI = d6
	aJ = d7
	aK = d8
	aL = d9
	aM = ea
	goto c
as:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	nA = m.G5
	if jq <= 1073741823 {
		goto cs
	}
	o = e
	p = nA
	q = c
	r = h
	s = g
	t = 0
	u = 110
	goto a
at:
	o = e
	p = jp
	q = c
	r = h
	s = g
	t = a8
	u = 111
	goto a
l:
	if bL == 0 {
		av = bF
		aw = bG
		ax = bH
		ay = bI
		az = bJ
		aA = bK
		aB = bM
		aC = bN
		aD = bO
		goto K
	}
	x = bF
	y = bG
	z = bH
	A = bI
	B = bJ
	C = bK
	D = bL
	E = bM
	F = bN
	G = bO
	goto d
au:
	jj = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jj {
		bF = cD
		bG = cE
		bH = cF
		bI = cG
		bJ = cH
		bK = cI
		bL = cJ
		bM = cK
		bN = cM
		bO = cN
		goto l
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jk
	if jk != 0 {
		bF = cD
		bG = cE
		bH = cF
		bI = cG
		bJ = cH
		bK = cI
		bL = cJ
		bM = cK
		bN = cM
		bO = cN
		goto l
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bF = cD
	bG = cE
	bH = cF
	bI = cG
	bJ = cH
	bK = cI
	bL = cJ
	bM = cK
	bN = cM
	bO = cN
	goto l
g:
	if bi == 0 {
		bF = ba
		bG = bb
		bH = bc
		bI = bd
		bJ = be
		bK = bf
		bL = bg
		bM = bh
		bN = bj
		bO = bk
		goto l
	}
	cD = ba
	cE = bb
	cF = bc
	cG = bd
	cH = be
	cI = bf
	cJ = bg
	cK = bh
	cL = bi
	cM = bj
	cN = bk
	goto au
ct:
	ji = 0
	nz = m.G5
	cP = e
	cQ = nz
	cR = c
	cS = h
	cT = ji
	cU = g
	cV = ji
	cW = i6
	cX = a8
	goto ab
e:
	jg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jg {
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		bi = aa
		bj = ab
		bk = ac
		goto g
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jh
	if jh != 0 {
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		bi = aa
		bj = ab
		bk = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ba = S
	bb = T
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
	goto g
N:
	d2 = 0
	if cs == d2 {
		ba = ct
		bb = cu
		bc = cv
		bd = cw
		be = cx
		bf = cy
		bg = d2
		bh = cz
		bi = cA
		bj = cB
		bk = cC
		goto g
	}
	R = cs
	S = ct
	T = cu
	U = cv
	V = cw
	W = cx
	X = cy
	Y = d2
	Z = cz
	aa = cA
	ab = cB
	ac = cC
	goto e
cu:
	iP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iP {
		goto av
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iQ
	if iQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
av:
	iR = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[152])))
	dX = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[155])))
	nk = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dX, nk)
	a = m.M
	if bE == 0 {
		goto cv
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iS {
		P = bE
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iS + 1
	P = bE
aw:
	nq = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[156])))
	nr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if iW == 0 {
		goto cw
	}
	ns = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, P, iV)
	a = m.M
	Q = ns
cx:
	nu = m.G5
	if Q != 0 {
		goto cy
	}
	dY = 0
	x = e
	y = nu
	z = c
	A = dY
	B = g
	C = dY
	D = P
	E = a8
	F = 111
	G = dY
	goto d
O:
	dW = 0
	R = dN
	S = dO
	T = dP
	U = dQ
	V = dR
	W = dS
	X = dT
	Y = dW
	Z = dU
	aa = dW
	ab = dV
	ac = dW
	goto e
ax:
	dN = iK
	dO = e
	dP = iL
	dQ = c
	dR = iM
	dS = g
	dT = 0
	dU = iN
	dV = iO
	goto O
ay:
	iK = iG
	iL = iH
	iM = iI
	iN = 0
	iO = iJ
	goto ax
P:
	iq = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[152])))
	dM = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[155])))
	m0 = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, mZ, dM, m0)
	a = m.M
	if bD == 0 {
		goto cz
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ir {
		O = bD
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ir + 1
	O = bD
az:
	m6 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[157])))
	m7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if iv == 0 {
		goto cA
	}
	m8 = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, O, iu)
	a = m.M
	w = m8
cB:
	iw = 110
	na = m.G5
	if w != 0 {
		goto cC
	}
	ix = 0
	iK = O
	iL = na
	iM = ix
	iN = ix
	iO = iw
	goto ax
aA:
	ag = e
	ah = ip
	ai = c
	aj = am
	ak = g
	al = 103
	goto b
m:
	iG = cp
	iH = cq
	iI = cr
	iJ = 105
	goto ay
Q:
	o = e
	p = dL
	q = c
	r = h
	s = g
	t = 0
	u = 105
	goto a
cd:
	fF = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[152])))
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[153])))
	kQ = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kP, dr, kQ)
	a = m.M
	if bs == 0 {
		goto cD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fG {
		I = bs
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fG + 1
	I = bs
aB:
	kW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kX = m.G43
	if kW == kX {
		goto cE
	}
	aW = 0
	bt = I
	fN = b + 132
	fO = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	g = Fn12971(m, bt, fN, fO)
	a = m.M
	if aW == 0 {
		goto R
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fP {
		goto R
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fQ
	if fQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	fR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fR {
		goto aC
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fS
	if fS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aC:
	am = 0
	kY = m.G5
	if g != 0 {
		goto cG
	}
	ag = e
	ah = kY
	ai = c
	aj = am
	ak = v
	al = 100
	goto b
cD:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cH
	}
	kR = m.G11
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.G5
	kU = m.Env.PyErr_GivenExceptionMatches(m, fH, kS)
	a = m.M
	if kU == 0 {
		jw = kT
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	kV = m.G5
	fI = Fn12978(m, dr)
	a = m.M
	if fI == 0 {
		jw = kV
		goto aq
	}
	I = fI
	goto aB
cE:
	ds = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fJ {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fJ + 1
cI:
	fK = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fL {
		goto aD
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	aW = dt
	bt = ds
	fN = b + 128
	fO = 2
	goto cF
cG:
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	fV = m.Env.PyObject_Size(m, g)
	a = m.M
	kZ = m.G5
	if fV == 2 {
		goto cK
	}
	if fV != -1 {
		goto cL
	}
	ag = e
	ah = kZ
	ai = c
	aj = am
	ak = g
	al = 101
	goto b
cK:
	f9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[152])))
	du = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[154])))
	le = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, ld, du, le)
	a = m.M
	if bx == 0 {
		goto cM
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bx)))
	if ga < 1073741824 {
		goto cN
	}
	if c == bx {
		goto S
	}
	goto P
cL:
	k0 = m.G1
	ca = m.Env.PyObject_Repr(m, g)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[158])))
	fW = 102
	k2 = m.G5
	if ca == 0 {
		ag = e
		ah = k2
		ai = c
		aj = am
		ak = g
		al = fW
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	k4 = m.G17
	if k3 == k4 {
		aX = ca
		goto cO
	}
	k5 = m.G5
	fX = Fn13033(m, ca, k1)
	a = m.M
	if fX == 0 {
		ag = e
		ah = k5
		ai = c
		aj = am
		ak = g
		al = fW
		goto b
	}
	aX = fX
cO:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[159])))
	k8 = m.G5
	bu = m.Env.PyUnicode_Concat(m, k7, aX)
	a = m.M
	if bu == 0 {
		bv = 0
		cD = e
		cE = k8
		cF = c
		cG = bv
		cH = g
		cI = bv
		cJ = bv
		cK = bv
		cL = aX
		cM = 102
		cN = bv
		goto au
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fY {
		goto aF
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aF:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	k9 = m.G25
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	bw = Fn12971(m, la, b+132, -2147483647)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f1 {
		goto aG
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f2
	if f2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aG:
	f3 = 102
	lb = m.G5
	if bw == 0 {
		o = e
		p = lb
		q = c
		r = h
		s = g
		t = f0
		u = f3
		goto a
	}
	f4 = 0
	Fn13021(m, bw, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	lc = m.G5
	if 1073741823 < f5 {
		o = e
		p = lc
		q = c
		r = h
		s = g
		t = f4
		u = f3
		goto a
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f6
	f7 = 102
	cb = 0
	f8 = m.G5
	if f6 != 0 {
		o = e
		p = f8
		q = c
		r = h
		s = g
		t = cb
		u = f7
		goto a
	}
	d3 = e
	d4 = f8
	d5 = c
	d6 = cb
	d7 = g
	d8 = cb
	d9 = cb
	ea = f7
	eb = bw
	goto L
S:
	ll = m.G5
	aY = m.Env.PyLong_FromLong(m, int32(43))
	a = m.M
	if aY != 0 {
		goto cP
	}
	ag = e
	ah = ll
	ai = c
	aj = am
	ak = g
	al = 105
	goto b
aH:
	if 1073741823 < dw {
		goto aI
	}
	gd = dw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	if c != by {
		goto P
	}
	goto S
cM:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto cQ
	}
	lf = m.G11
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.G5
	li = m.Env.PyErr_GivenExceptionMatches(m, gc, lg)
	a = m.M
	if li == 0 {
		ip = lh
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	lj = m.G5
	dv = Fn12978(m, du)
	a = m.M
	if dv == 0 {
		ip = lj
		goto aA
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dv)))
	by = dv
	dw = lk
	goto aH
cN:
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb
	by = bx
	dw = gb
	goto aH
aI:
	if c != by {
		goto P
	}
	goto S
cP:
	ge = 0
	gf = m.Env.PySequence_Contains(m, g, aY)
	a = m.M
	lm = m.G5
	if gf < ge {
		cp = aY
		cq = lm
		cr = ge
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aJ:
	if gf != 0 {
		goto aK
	}
	ln = m.G5
	aZ = m.Env.PyLong_FromLong(m, int32(43))
	a = m.M
	if aZ == 0 {
		dL = ln
		goto Q
	}
	gi = 0
	gj = m.Env.PySequence_Contains(m, e, aZ)
	a = m.M
	lo = m.G5
	if gj < gi {
		cp = aZ
		cq = lo
		cr = gi
		goto m
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aL:
	if gj != 1 {
		goto aK
	}
	gv = 43
cR:
	lv = m.G5
	cc = m.Env.PyLong_FromLong(m, gv)
	a = m.M
	if cc != 0 {
		goto cS
	}
	o = e
	p = lv
	q = c
	r = h
	s = g
	t = 0
	u = 106
	goto a
h:
	gy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gy {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gy + 1
cT:
	lz = m.G37
	gz = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < gz {
		goto cU
	}
	lA = m.G37
	*(*int32)(unsafe.Add(a, uint32(lA))) = gz + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	gA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[161])))
	gB = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB
	gC = 0
	bz = m.Env.PyObject_VectorcallMethod(m, lC, b+128, int32(-2147483645), gC)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < gD {
		goto aM
	}
	lD = m.G37
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = gE
	if gE != 0 {
		goto aM
	}
	lE = m.G37
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
aM:
	if bz != 0 {
		goto cV
	}
	dx = 0
	x = e
	y = an
	z = c
	A = dx
	B = g
	C = dx
	D = e
	E = dx
	F = 108
	G = gC
	goto d
aK:
	lp = m.G5
	a0 = m.Env.PyLong_FromLong(m, int32(47))
	a = m.M
	if a0 == 0 {
		dL = lp
		goto Q
	}
	gm = 0
	gn = m.Env.PySequence_Contains(m, g, a0)
	a = m.M
	lq = m.G5
	if gn < gm {
		cp = a0
		cq = lq
		cr = gm
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gp {
		goto aN
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq
	if gq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aN:
	lr = m.G5
	if gn != 0 {
		an = lr
		goto h
	}
	ls = m.G5
	a1 = m.Env.PyLong_FromLong(m, int32(47))
	a = m.M
	if a1 == 0 {
		dL = ls
		goto Q
	}
	gr = 0
	gs = m.Env.PySequence_Contains(m, e, a1)
	a = m.M
	lt = m.G5
	if gs < gr {
		cp = a1
		cq = lt
		cr = gr
		goto m
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aO
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aO:
	lu = m.G5
	if gs != 1 {
		an = lu
		goto h
	}
	gv = 47
	goto cR
cS:
	lw = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < gw {
		an = cc
		goto h
	}
	lx = m.G5
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = gx
	if gx != 0 {
		an = cc
		goto h
	}
	ly = m.G5
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
	an = cc
	goto h
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	gF = m.Env.PyObject_VectorcallMethod(m, lG, b+128, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		goto aP
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	gI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gI {
		goto aQ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gJ
	if gJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aQ:
	if gF == 0 {
		o = e
		p = an
		q = c
		r = h
		s = g
		t = 0
		u = 108
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gK {
		goto aR
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gL
	if gL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	k = gF
	f = an
	i = g
	goto ce
aS:
	o = k
	p = f
	q = c
	r = h
	s = i
	t = b7
	u = 115
	goto a
I:
	lN = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[163])))
	gR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gR {
		gS = dB
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gR + 1
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[163])))
	gS = lP
cW:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto aT
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	j = gS
	goto J
aU:
	if 1073741823 < dA {
		goto aV
	}
	gQ = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gQ
	if gQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	if c == bB {
		goto I
	}
	j = c
	goto J
cf:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto cX
	}
	lJ = m.G11
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, gP, lK)
	a = m.M
	if lL == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	dz = Fn12978(m, dy)
	a = m.M
	if dz == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dz)))
	bB = dz
	dA = lM
	goto aU
cg:
	gO = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gO
	bB = bA
	dA = gO
	goto aU
aV:
	if c != bB {
		j = c
		goto J
	}
	goto I
aW:
	o = k
	p = f
	q = j
	r = h
	s = i
	t = b7
	u = 117
	goto a
ch:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto cY
	}
	lS = m.G11
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, gX, lT)
	a = m.M
	if lU == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gY = Fn12978(m, dC)
	a = m.M
	if gY == 0 {
		goto aW
	}
	J = gY
	goto ak
ci:
	lY = m.Env.PyObject_GetAttr(m, J, gZ)
	a = m.M
	K = lY
	goto cj
ck:
	g1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g1 {
		goto aX
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g2
	if g2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	lZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l4 = m.G43
	if lZ == l4 {
		goto cZ
	}
	a2 = K
	g7 = b + 128 | 4
	g8 = -2147483647
	ao = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	l5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[164])))
	if ap == 0 {
		hh = a2
		hi = ao
		goto c1
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g9 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = g9 + 1
c2:
	l = m.Env.PyObject_Vectorcall(m, a2, g7, g8, ap)
	a = m.M
	if ao == 0 {
		goto T
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ha {
		goto T
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hb
	if hb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto aY
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < he {
		goto aZ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hf
	if hf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aZ:
	if l != 0 {
		goto c3
	}
	hg = 0
	hh = hg
	hi = hg
c1:
	ce = 0
	cs = hh
	ct = k
	cu = f
	cv = j
	cw = ce
	cx = i
	cy = ce
	cz = ce
	cA = hi
	cB = 117
	cC = ce
	goto N
cZ:
	dD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g3 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g3 + 1
c4:
	g4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < g4 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = g4 + 1
c5:
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto a0
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g6
	if g6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	a2 = dD
	g7 = b + 128
	g8 = 2
	ao = dE
	goto c0
c3:
	l6 = m.G5
	if f == l6 {
		a6 = 0
		goto f
	}
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[165])))
	d = Fn12962(m, l8)
	a = m.M
	if d != 0 {
		goto c6
	}
	ag = k
	ah = f
	ai = j
	aj = l
	ak = i
	al = 121
	goto b
a1:
	io = 0
	R = d
	S = k
	T = f
	U = j
	V = l
	W = i
	X = d
	Y = a3
	Z = ch
	aa = io
	ab = dF
	ac = io
	goto e
a2:
	in = 0
	R = d
	S = k
	T = f
	U = j
	V = l
	W = i
	X = d
	Y = in
	Z = ch
	aa = L
	ab = 124
	ac = in
	goto e
a3:
	im = 0
	R = N
	S = k
	T = f
	U = j
	V = l
	W = i
	X = d
	Y = d
	Z = dJ
	aa = im
	ab = 129
	ac = im
	goto e
f:
	il = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < il {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = il + 1
c7:
	ee = k
	ef = f
	eg = j
	eh = h
	ei = l
	ej = i
	ek = a6
	el = l
	em = 0
	goto ac
c6:
	l9 = m.G31
	if h == l9 {
		goto a4
	}
	ma = m.G30
	if h == ma {
		goto a4
	}
	mb = m.G5
	if h != mb {
		goto c8
	}
a4:
	mc = m.G31
	hl = base.B2i32(h == mc)
c9:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if hl == 0 {
		goto da
	}
	if 1073741823 < cf {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
db:
	md = *(*int32)(unsafe.Add(a, uint32(f)+4))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md)+87)))
	if me&1 == 0 {
		goto dc
	}
	hm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(hm) {
		goto dd
	}
	mf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = mf * (1 - hm&3)
a5:
	if cg != -1 {
		goto a6
	}
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi == 0 {
		goto a6
	}
	dN = d
	dO = k
	dP = f
	dQ = j
	dR = l
	dS = i
	dT = d
	dU = 0
	dV = 123
	goto O
c8:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hj <= hk {
		hl = hk
		goto c9
	}
	aE = k
	aF = f
	aG = j
	aH = h
	aI = l
	aJ = i
	aK = d
	aL = hj
	aM = 122
	goto c
a7:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	a6 = d
	goto f
da:
	if 1073741823 < cf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
de:
	mB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(mB)+87)))
	if mC&1 == 0 {
		goto df
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(hP) {
		goto dg
	}
	mD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = mD * (1 - hP&3)
a8:
	if cl != -1 {
		goto a9
	}
	mG = m.Env.PyErr_Occurred(m)
	a = m.M
	if mG == 0 {
		goto a9
	}
	hQ = 0
	x = k
	y = f
	z = j
	A = l
	B = i
	C = d
	D = d
	E = hQ
	F = 128
	G = hQ
	goto d
dc:
	mh = Fn13037(m, f)
	a = m.M
	cg = mh
	goto a5
dd:
	mg = m.Env.PyLong_AsLong(m, f)
	a = m.M
	cg = mg
	goto a5
a6:
	dF = 123
	ch = 0
	a3 = m.Env.PyUnicode_FromOrdinal(m, cg)
	a = m.M
	if a3 == 0 {
		dN = d
		dO = k
		dP = f
		dQ = j
		dR = l
		dS = i
		dT = d
		dU = ch
		dV = dF
		goto O
	}
	mj = m.G1
	ci = m.Env.PyObject_ASCII(m, a3)
	a = m.M
	if ci == 0 {
		goto a1
	}
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[158])))
	ml = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	mm = m.G17
	if ml == mm {
		L = ci
		goto dh
	}
	hn = Fn13033(m, ci, mk)
	a = m.M
	if hn == 0 {
		goto a1
	}
	L = hn
dh:
	ho = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ba:
	mn = m.G1
	cj = m.Env.PyObject_Repr(m, i)
	a = m.M
	if cj == 0 {
		goto a2
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[158])))
	mp = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	mq = m.G17
	if mp == mq {
		ae = cj
		goto di
	}
	hq = Fn13033(m, cj, mo)
	a = m.M
	if hq == 0 {
		goto a2
	}
	ae = hq
di:
	dG = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	hr = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	mu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ht = 25
	hu = 31
	hv = 2
	hw = 7
	a4 = Fn13038(m, b+128, 5, mu+mv+109, hs<<(uint(ht)%32)>>(uint(hu)%32)+int32(uint32(hs)>>(uint(hv)%32))&hw|(hr<<(uint(ht)%32)>>(uint(hu)%32)+int32(uint32(hr)>>(uint(hv)%32))&hw))
	a = m.M
	if a4 == 0 {
		R = d
		S = k
		T = f
		U = j
		V = l
		W = i
		X = d
		Y = ae
		Z = ch
		aa = L
		ab = dF
		ac = 0
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hx {
		goto bb
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hy
	if hy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto bc
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA
	if hA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	mw = m.G55
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mx
	hB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = my
	aq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[170])))
	if aq != 0 {
		goto dj
	}
	hK = d
	hL = a4
dk:
	hM = 0
	cs = hK
	ct = k
	cu = f
	cv = j
	cw = l
	cx = i
	cy = d
	cz = hM
	cA = hM
	cB = 123
	cC = hL
	goto N
dl:
	hN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hN {
		a6 = d
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hO
	if hO == 0 {
		ik = ck
		goto a7
	}
	a6 = d
	goto f
dj:
	hC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hC {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = hC + 1
dm:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[171])))
	ck = m.Env.PyObject_VectorcallMethod(m, mA, b+112, int32(-2147483645), aq)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto bd
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bd:
	hF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hF {
		goto be
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hG
	if hG != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
be:
	hH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hH {
		goto bf
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hI
	if hI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	if ck != 0 {
		goto dl
	}
	hJ = 0
	hK = hJ
	hL = hJ
	goto dk
df:
	mF = Fn13037(m, f)
	a = m.M
	cl = mF
	goto a8
dg:
	mE = m.Env.PyLong_AsLong(m, f)
	a = m.M
	cl = mE
	goto a8
a9:
	dH = 128
	dI = 0
	ar = m.Env.PyUnicode_FromOrdinal(m, cl)
	a = m.M
	if ar == 0 {
		x = k
		y = f
		z = j
		A = l
		B = i
		C = d
		D = d
		E = dI
		F = dH
		G = 0
		goto d
	}
	mH = m.G1
	cm = m.Env.PyObject_ASCII(m, ar)
	a = m.M
	if cm == 0 {
		x = k
		y = f
		z = j
		A = l
		B = i
		C = d
		D = d
		E = dI
		F = dH
		G = ar
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[158])))
	mJ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mK = m.G17
	if mJ == mK {
		N = cm
		goto bg
	}
	hR = Fn13033(m, cm, mI)
	a = m.M
	if hR != 0 {
		N = hR
		goto bg
	}
	x = k
	y = f
	z = j
	A = l
	B = i
	C = d
	D = d
	E = dI
	F = dH
	G = ar
	goto d
bg:
	hS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hS {
		goto bh
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hT
	if hT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bh:
	mL = m.G1
	dJ = 0
	cn = m.Env.PyObject_Repr(m, i)
	a = m.M
	if cn == dJ {
		goto a3
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[158])))
	mN = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	mO = m.G17
	if mN == mO {
		af = cn
		goto dn
	}
	hU = Fn13033(m, cn, mM)
	a = m.M
	if hU == 0 {
		goto a3
	}
	af = hU
dn:
	dK = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	hV = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	mS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hX = 25
	hY = 31
	hZ = 2
	h0 = 7
	a5 = Fn13038(m, b+128, 5, mS+mT+111, hW<<(uint(hX)%32)>>(uint(hY)%32)+int32(uint32(hW)>>(uint(hZ)%32))&h0|(hV<<(uint(hX)%32)>>(uint(hY)%32)+int32(uint32(hV)>>(uint(hZ)%32))&h0))
	a = m.M
	if a5 == 0 {
		R = N
		S = k
		T = f
		U = j
		V = l
		W = i
		X = d
		Y = d
		Z = dJ
		aa = 0
		ab = 128
		ac = af
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h1 {
		goto bi
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h2
	if h2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bi:
	h3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	mU = m.G87
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mV
	h5 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mW
	as = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[170])))
	if as != 0 {
		goto do
	}
	ie = d
	ig = a5
dp:
	ih = 0
	ba = k
	bb = f
	bc = j
	bd = l
	be = i
	bf = d
	bg = ie
	bh = ih
	bi = ig
	bj = 128
	bk = ih
	goto g
dq:
	ii = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ii {
		a6 = d
		goto f
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ij
	if ij != 0 {
		a6 = d
		goto f
	}
	ik = co
	goto a7
do:
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = h6 + 1
dr:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[171])))
	co = m.Env.PyObject_VectorcallMethod(m, mY, b+112, int32(-2147483645), as)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto bk
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bk:
	h9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h9 {
		goto bl
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ia
	if ia != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bl:
	ib = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ib {
		goto bm
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ic
	if ic != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	if co != 0 {
		goto dq
	}
	id = 0
	ie = id
	ig = id
	goto dp
cz:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto ds
	}
	m1 = m.G11
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.G5
	m4 = m.Env.PyErr_GivenExceptionMatches(m, is, m2)
	a = m.M
	if m4 == 0 {
		ju = m3
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	m5 = m.G5
	it = Fn12978(m, dM)
	a = m.M
	if it == 0 {
		ju = m5
		goto ar
	}
	O = it
	goto az
cA:
	m9 = m.Env.PyObject_GetAttr(m, O, iu)
	a = m.M
	w = m9
	goto cB
cC:
	iy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bn:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+56))
	if iB == 0 {
		goto dt
	}
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if iC != 0 {
		goto du
	}
dt:
	nb = *(*int32)(unsafe.Add(a, uint32(iA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nb
	nc = m.G1
	nd = m.G10
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, nc+82676, b+32)
	a = m.M
	goto as
du:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[173])))
	a7 = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, w, nh)
	a = m.M
	if a7 == 0 {
		goto as
	}
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iD {
		goto bo
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iE
	if iE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bo:
	iF = 0
	ni = m.G5
	a8 = Fn13034(m, a7, g, iF)
	a = m.M
	if a8 != 0 {
		goto cu
	}
	iG = a7
	iH = ni
	iI = iF
	iJ = iw
	goto ay
cv:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto dv
	}
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.G5
	no = m.Env.PyErr_GivenExceptionMatches(m, iT, nm)
	a = m.M
	if no == 0 {
		jp = nn
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	np = m.G5
	iU = Fn12978(m, dX)
	a = m.M
	if iU == 0 {
		jp = np
		goto at
	}
	P = iU
	goto aw
cw:
	nt = m.Env.PyObject_GetAttr(m, P, iV)
	a = m.M
	Q = nt
	goto cx
cy:
	iX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iX {
		goto bp
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iY
	if iY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bp:
	nv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nw = m.G43
	if nv == nw {
		goto dw
	}
	at = 0
	i3 = b + 128 | 4
	i4 = -2147483647
	a9 = Q
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	nx = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[174])))
	if au == 0 {
		je = at
		jf = a9
		goto dy
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = i5 + 1
dz:
	i6 = m.Env.PyObject_Vectorcall(m, a9, i3, i4, au)
	a = m.M
	if at == 0 {
		goto U
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i7 {
		goto U
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i8
	if i8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	i9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i9 {
		goto bq
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ja
	if ja != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bq:
	jb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jb {
		goto br
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jc
	if jc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	if i6 != 0 {
		goto ct
	}
	jd = 0
	je = jd
	jf = jd
dy:
	ny = m.G5
	d1 = 0
	cs = je
	ct = e
	cu = ny
	cv = c
	cw = d1
	cx = g
	cy = d1
	cz = a8
	cA = jf
	cB = 111
	cC = d1
	goto N
dw:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iZ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iZ + 1
dA:
	i0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < i0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = i0 + 1
dB:
	i1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i1 {
		goto bs
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i2
	if i2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bs:
	at = d0
	i3 = b + 128
	i4 = 2
	a9 = dZ
	goto dx
cs:
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	js = 110
	cO = 0
	jt = m.G5
	if jr != 0 {
		o = e
		p = jt
		q = c
		r = h
		s = g
		t = cO
		u = js
		goto a
	}
	d3 = e
	d4 = jt
	d5 = c
	d6 = cO
	d7 = g
	d8 = cO
	d9 = cO
	ea = js
	eb = w
	goto L
}
