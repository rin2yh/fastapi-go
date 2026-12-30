//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p41"
	"unsafe"
)

func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 84124
	jT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bn
	}
	d1 = aP + 5792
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
	d3 = aP + 24710
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d3
	jU = m.G10
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, aP+98279, c)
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
	Fn393(m, d8+83946, 1076, d8+1936)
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
	Fn393(m, i1+83946, cx, i1+1936)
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
	Fn393(m, d0+83946, 1082, d0+1936)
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
	jG = Fn529(m, l3, l1+l2<<2, c+96, cF, c+112, l2, cB, jF+84124, cF)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bX + 84124
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bX + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bX + 98896
	jM = m.G10
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, bX+98279, c+64)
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
	d1 = aP + 6863
	goto bo
bp:
	d2 = 1
	goto bq
br:
	d3 = aP + 98896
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
	Fn393(m, i3+83946, aA, i3+1936)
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
	ct = Fn595(m, ay, az, 0)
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
		ka = Fn539(m, s, z)
		a = m.M
		f = ka
		goto am
	}
bT:
	kb = Fn540(m, s, z)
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
	cn = Fn595(m, aw, ax, il)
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
	eF = Fn428(m, kB)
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
	b = Fn630(m, ac, aQ)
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
	eS = Fn563(m, aq, kN)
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
	eW = Fn407(m, b, kP)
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
	f1 = Fn563(m, e, mp)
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
	fb = Fn428(m, le)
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
	a2 = Fn595(m, f, i, 0)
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
	g9 = Fn404(m, bG, g6, g7)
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
	no = m.Env.PyErr_Format(m, nn, nl+67404, c+48)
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
	nj = m.Env.PyErr_Format(m, ni, ng+67404, c+32)
	a = m.M
	cj = D
	ck = 1117
	cl = 0
	goto w
b:
	bE = 0
	gW = Fn397(m, b, e)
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
	b9 = Fn595(m, ar, as, ga)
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
	gl = Fn600(m, e, aW)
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
	aY = Fn631(m, e, aX, c4)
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
	c6 = Fn595(m, C, aZ, c5)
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
	g1 = Fn415(m, dc)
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
	ae = Fn399(m, b, e, dh)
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
		nI = Fn539(m, t, G)
		a = m.M
		x = nI
		goto bc
	}
eq:
	nJ = Fn540(m, t, G)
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
	a3 = Fn595(m, a2, h, 0)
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
	ce = Fn595(m, a3, v, hH)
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
	id = Fn428(m, n9)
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
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j6, b, cF, j7, cG, cH, dP, cI, dQ, cJ, dR, cK, dS, cL, j8, j9 int32
	var dT, ka, dU, kb, dV, aQ, kc, cM, kd, cN, ke, bN, dW, cO, cP, dX int32
	var cQ, dY, cR, dZ, kf, d0, kg, d1, aR, kh, d2, d3, ki, kj, kk, f int32
	var y, G, d4, d5, e, d6, d7, kl, cS, km, aS, d8, d9, kn, ko, kp int32
	var ea, C, kq, kr, cT, cU, eb, ec, ed, ee, au, ef, T, eg, ks, kt int32
	var U, eh, d, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, ku int32
	var cV, kv, aT, eu, ev, kw, kx, ky, ew, D, kz, kA, cW, cX, ex, ey int32
	var ez, eA, V, av, eB, eC, kB, kC, W, eD, z, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, cY, eN, eO, kD, eP, kE, eQ, kF, kG, w, eR, kH int32
	var kI, kJ, kK, eS, eT, eU, eV, eW, kL, eX, kM, eY, kN, kO, x, kP int32
	var kQ, kR, kS, eZ, e0, e1, e2, e3, kT, e4, kU, cZ, kV, aU, e5, e6 int32
	var kW, kX, kY, kZ, k0, e7, E, k1, k2, c0, c1, e8, e9, fa, fb, aV int32
	var aw, fc, fd, fe, ff, fg, fh, fi, fj, k3, k4, fk, k5, fl, k6, c int32
	var k7, fm, k8, fn, k9, la, j, lb, fo, c2, lc, ld, le, lf, aW, c3 int32
	var fp, fq, lg, fr, lh, li, lj, lk, ll, fs, lm, ft, ln, aX, fu, lo int32
	var fv, fw, lp, c4, lq, aY, fx, fy, lr, ls, lt, fz, h, lu, fA, lv int32
	var fB, lw, lx, H, bO, ly, fC, lz, fD, lA, lB, X, fE, c5, t, fF int32
	var fG, fH, fI, lC, fJ, lD, fK, lE, lF, u, fL, fM, fN, lG, lH, fO int32
	var fP, fQ, lI, bP, c6, fR, k, lJ, fS, lK, fT, lL, lM, v, c7, c8 int32
	var c9, lN, lO, fU, fV, fW, fX, lP, da, bQ, fY, g, lQ, lR, fZ, lS int32
	var f0, f1, f2, lT, f3, f4, lU, lV, f5, lW, f6, f7, lX, lY, lZ, l4 int32
	var i, f8, f9, ga, gb, gc, l5, l6, gd, ge, gf, gg, l7, db, bR, gh int32
	var A, l8, gi, l9, gj, ma, mb, I, gk, gl, mc, gm, md, gn, me, mf int32
	var Y, gp, aZ, gq, gr, gs, gt, mg, mh, dc, dd, gu, gv, gw, gx, ax int32
	var gy, gz, a0, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, a1, gL int32
	var gM, gN, gO, mi, de, mj, a2, gP, gQ, mk, ml, mm, gR, ay, gS, mn int32
	var mo, gT, gU, gV, gW, gX, mp, gY, mq, gZ, mr, ms, l, mt, g0, df int32
	var mu, mv, mw, mx, a3, dg, g1, g2, my, g3, mz, mA, mB, mC, mD, g4 int32
	var mE, g5, mF, a4, g6, mG, g7, a5, g8, g9, ha, hb, mH, dh, mI, a6 int32
	var hc, hd, mJ, mK, mL, he, az, hf, mM, mN, hg, hh, hi, hj, hk, mO int32
	var hl, mP, hm, mQ, mR, n, mS, hn, mT, mU, mV, mW, a7, di, ho, hp int32
	var mX, hq, mY, mZ, m0, m1, m2, hr, m3, hs, m4, a8, ht, hu, m5, hv int32
	var bS, hw, hx, hy, hz, m6, hA, m7, hB, m8, m9, o, na, hC, nb, nc int32
	var nd, ne, a9, dj, hD, hE, nf, hF, ng, nh, ni, nj, nk, hG, nl, hH int32
	var nm, ba, hI, hJ, nn, hK, bT, hL, hM, hN, hO, no, hP, np, hQ, nq int32
	var nr, p, ns, hR, nt, nu, nv, nw, bb, dk, hS, hT, nx, hU, ny, nz int32
	var nA, nB, nC, hV, nD, hW, nE, bc, hX, hY, nF, hZ, bU, h0, h1, nG int32
	var nH, nI, nJ, h2, nK, h3, nL, h4, nM, nN, q, nO, h5, nP, nQ, nR int32
	var nS, bd, dl, h6, h7, nT, h8, nU, nV, nW, nX, nY, h9, nZ, ia, n0 int32
	var be, ib, ic, n1, id, bV, ie, ig, n2, n3, n4, n5, ih, ii, n6, n7 int32
	var n8, ij, ik, n9, oa, bf, bW, il, ob, oc, im, in, io, ip, iq, od int32
	var oe, F, of, ir, og, is, oh, oi, J, bX, oj, it, ok, iu, ol, om int32
	var Z, iv, iw, aA, ix, iy, iz, iA, bY, dm, iB, iC, iD, iE, K, L int32
	var N, O, P, Q, R, iF, iG, on, oo, bg, iH, op, oq, iI, iJ, iK int32
	var iL, iM, or, os, S, ot, iN, ou, iO, ov, ow, aa, dn, do, iP, ox int32
	var iQ, oy, iR, oz, oA, ab, aB, iS, iT, iU, iV, iW, bZ, iX, iY, iZ int32
	var i0, i1, i2, ac, aC, oB, bh, bi, bj, bk, bl, bm, dp, b0, bn, b1 int32
	var B, ad, oC, oD, b2, i3, i4, i5, i6, i7, ae, af, dq, i8, i9, b3 int32
	var ja, jb, jc, jd, je, jf, jg, jh, dr, ji, jj, ag, ah, ai, aj, ak int32
	var jk, ds, dt, du, dv, dw, dx, dy, jl, al, bo, bp, bq, br, bs, bt int32
	var bu, bv, jm, jn, r, s, jo, jp, jq, jr, js, jt, b4, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, ju, jv, aD, aE, aF, aG, aH, aI, aJ, aK, aL, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, jw, jx, bw, bx, by, bz, bA, bB, bC, bD, co int32
	var cp, cq, cr, cs, ct, cu, cv, jy, jz, am, an, ao, ap, aq, ar, as int32
	var jA, jB, jC, jD, jE, jF, aM, aN, aO, bE, jG, dJ, dK, dL, dM, dN int32
	var jH, bF, bG, bH, bI, jI, jJ, bJ, bK, bL, jK, jL, at, aP, jM, jN int32
	var cw, jO, jP, cx, jQ, jR, cy, jS, jT, cz, jU, jV, dO, cA, oE, oF int32
	var oG, cB, jW, jX, cC, jY, jZ, cD, j0, j1, cE, j2, j3, j4, bM int32
	var j5, oH, oI int64
	_, _, _, _ = kh, kk, n8, oG
	j6 = m.G0
	b = j6 - 128
	m.G0 = b
	j5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j5
	cF = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j7
	oH = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oI
	if l3 == 0 {
		goto ab
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG < 0 {
		goto w
	}
	if cG == 0 {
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
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 76103
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 24710
	kh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bu
	}
	d2 = aR + 5792
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	if l2 < 3 {
		goto bw
	}
	d3 = 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3
	ki = m.G10
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, aR+98279, b)
	a = m.M
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cC == 0 {
		goto x
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jY {
		goto x
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jZ
	if jZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
x:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD == 0 {
		goto y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j0 {
		goto y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j1
	if j1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
y:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cE == 0 {
		goto z
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j2 {
		goto z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j3
	if j3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
z:
	j4 = m.G1
	Fn393(m, j4+76084, 1975, j4+1936)
	a = m.M
	bM = 0
l:
	m.G0 = b + 128
	return bM
w:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cB == 0 {
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jW {
		goto k
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jX
	if jX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 76103
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 24710
	oE = m.G10
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cA+98279, b+48)
	a = m.M
	goto w
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d4 + 1
by:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d5 + 1
bz:
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d6 + 1
bA:
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[17])))
	cS = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[28])))
	km = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cS, km)
	a = m.M
	if aS == 0 {
		goto bB
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		C = aS
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d8 + 1
	C = aS
ag:
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kr = m.G43
	if kq == kr {
		goto bC
	}
	au = C
	ef = b + 84
	T = 0
	eg = -2147483647
bD:
	ks = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	kt = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[29])))
	if U == 0 {
		ep = au
		eq = T
		goto bE
	}
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eh {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eh + 1
bF:
	d = m.Env.PyObject_Vectorcall(m, au, ef, eg, U)
	a = m.M
	if T == 0 {
		goto B
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto B
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	em = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	if d != 0 {
		goto bG
	}
	eo = 0
	ep = eo
	eq = eo
bE:
	jo = y
	jp = ep
	jq = f
	jr = G
	js = eq
	jt = 1986
bH:
	b4 = 0
	dz = jo
	dA = jp
	dB = jq
	dC = jr
	dD = b4
	dE = js
	dF = b4
	dG = jt
	dH = b4
	dI = b4
bI:
	if dE == 0 {
		aD = dz
		aE = dA
		aF = dB
		aG = dC
		aH = dD
		aI = dF
		aJ = dG
		aK = dH
		aL = dI
		goto m
	}
	b5 = dz
	b6 = dA
	b7 = dB
	b8 = dC
	b9 = dD
	ca = dE
	cb = dF
	cc = dG
	cd = dH
	ce = dI
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ju {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto m
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jv
	if jv != 0 {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto m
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
	aL = ce
m:
	if aE == 0 {
		bw = aD
		bx = aF
		by = aG
		bz = aH
		bA = aI
		bB = aJ
		bC = aK
		bD = aL
		goto C
	}
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	ck = aI
	cl = aJ
	cm = aK
	cn = aL
bK:
	jw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jw {
		bw = cf
		bx = ch
		by = ci
		bz = cj
		bA = ck
		bB = cl
		bC = cm
		bD = cn
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jx
	if jx != 0 {
		bw = cf
		bx = ch
		by = ci
		bz = cj
		bA = ck
		bB = cl
		bC = cm
		bD = cn
		goto C
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	bw = cf
	bx = ch
	by = ci
	bz = cj
	bA = ck
	bB = cl
	bC = cm
	bD = cn
C:
	if bz == 0 {
		am = bw
		an = bx
		ao = by
		ap = bA
		aq = bB
		ar = bC
		as = bD
		goto D
	}
	co = bw
	cp = bx
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
	cv = bD
bL:
	jy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jy {
		am = co
		an = cp
		ao = cq
		ap = cs
		aq = ct
		ar = cu
		as = cv
		goto D
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jz
	if jz != 0 {
		am = co
		an = cp
		ao = cq
		ap = cs
		aq = ct
		ar = cu
		as = cv
		goto D
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	am = co
	an = cp
	ao = cq
	ap = cs
	aq = ct
	ar = cu
	as = cv
D:
	if ap == 0 {
		goto E
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jA {
		goto E
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jB
	if jB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if as == 0 {
		goto F
	}
	jC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jC {
		goto F
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jD
	if jD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	if ar == 0 {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jE {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jF
	if jF != 0 {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aM = am
	aN = an
	aO = ao
	bE = aq
n:
	jG = m.G1
	Fn393(m, jG+76084, bE, jG+1936)
	a = m.M
	dJ = 0
	if aO == dJ {
		bJ = aM
		bK = dJ
		bL = aN
		goto aj
	}
	bF = aM
	bG = dJ
	bH = aN
	bI = aO
ak:
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		bJ = bF
		bK = bG
		bL = bH
		goto aj
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jJ
	if jJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bM:
	if bF == 0 {
		at = bG
		aP = bH
		goto G
	}
	bJ = bF
	bK = bG
	bL = bH
aj:
	jK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jK {
		at = bK
		aP = bL
		goto G
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jL
	if jL != 0 {
		at = bK
		aP = bL
		goto G
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	at = bK
	aP = bL
G:
	jM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jM {
		goto al
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jN
	if jN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cw == 0 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jO {
		goto H
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jP
	if jP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
H:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cx == 0 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jQ {
		goto I
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jR
	if jR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
I:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cy == 0 {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
J:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cz == 0 {
		bM = at
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jU {
		bM = at
		goto l
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jV
	if jV != 0 {
		bM = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	bM = at
	goto l
ab:
	switch l2 + -3 {
	case 0:
		cO = 0
		goto am
	case 1:
		goto bN
	default:
		goto bt
	}
ac:
	cL = 0
	j8 = m.G1
	j9 = Fn529(m, l3, l1+l2<<2, b+80, cL, b+112, l2, cG, j8+76103, cL)
	a = m.M
	if j9 < cL {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dT != 0 {
		aQ = dT
		goto bO
	}
	ka = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < dU {
		goto bP
	}
	kb = m.G5
	*(*int32)(unsafe.Add(a, uint32(kb))) = dU + 1
bP:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	aQ = dV
bO:
	if 2 < uint32(l2) {
		f = aQ
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if kc != 0 {
		goto bQ
	}
	dO = l2
	goto A
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dS {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dS + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cK
	goto ac
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dR + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	goto ad
af:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dQ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	goto ae
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	goto af
bQ:
	cM = l2 + 1
	if cM == 3 {
		f = aQ
		goto f
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b+112+cM<<2)))
	if kd == 0 {
		dO = cM
		goto A
	}
	cN = l2 + 2
	if cN == 3 {
		f = aQ
		goto f
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b+112+cN<<2)))
	if ke == 0 {
		dO = cN
		goto A
	}
	f = aQ
	goto f
am:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dX + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dY + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if cO != 0 {
		f = cO
		goto f
	}
	kf = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < d0 {
		goto bY
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = d0 + 1
bY:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	f = d1
	goto f
bN:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dW + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	cO = bN
	goto am
bu:
	d2 = aR + 6863
	goto bv
bw:
	d3 = 3
	goto bx
K:
	jH = m.G1
	Fn393(m, jH+76084, dN, jH+1936)
	a = m.M
	bF = dK
	bG = 0
	bH = dL
	bI = dM
	goto ak
bB:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto b0
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, d9, ko)
	a = m.M
	if kp == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ea = Fn415(m, cS)
	a = m.M
	if ea != 0 {
		C = ea
		goto ag
	}
b1:
	dK = y
	dL = f
	dM = G
	dN = 1986
	goto K
bC:
	cT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eb {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eb + 1
b2:
	ec = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ec {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ec + 1
b3:
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	au = cT
	ef = b + 80
	T = cU
	eg = 2
	goto bD
bG:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto ao
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	et = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	cV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
	kv = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cV, kv)
	a = m.M
	if aT == 0 {
		goto b4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		D = aT
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu + 1
	D = aT
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kA = m.G43
	if kz == kA {
		goto b5
	}
	V = 0
	av = D
	eB = b + 84
	eC = -2147483647
b6:
	kB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	kC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[29])))
	if W == 0 {
		eL = V
		eM = av
		goto b7
	}
	eD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eD {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eD + 1
b8:
	z = m.Env.PyObject_Vectorcall(m, av, eB, eC, W)
	a = m.M
	if V == 0 {
		goto L
	}
	eE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eE {
		goto L
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eF
	if eF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	eG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eG {
		goto aq
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eH
	if eH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eI {
		goto ar
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eJ
	if eJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ar:
	if z != 0 {
		goto b9
	}
	eK = 0
	eL = eK
	eM = eK
b7:
	cY = 0
	aD = y
	aE = eL
	aF = f
	aG = d
	aH = eM
	aI = cY
	aJ = 1987
	aK = cY
	aL = cY
	goto m
as:
	dK = y
	dL = f
	dM = d
	dN = 1987
	goto K
b4:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto ca
	}
	kw = m.G11
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, ev, kx)
	a = m.M
	if ky == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ew = Fn415(m, cV)
	a = m.M
	if ew == 0 {
		goto as
	}
	D = ew
	goto ap
b5:
	cW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ey {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ey + 1
cc:
	ez = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	V = cX
	av = cW
	eB = b + 80
	eC = 2
	goto b6
b9:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto au
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[5])))
	kE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if eQ == 0 {
		goto cd
	}
	kF = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	w = kF
ce:
	eR = 1991
	if w == 0 {
		r = f
		s = eR
		goto a
	}
	kH = m.G31
	if w == kH {
		goto av
	}
	kI = m.G30
	if w == kI {
		goto av
	}
	kJ = m.G5
	if w != kJ {
		goto cf
	}
av:
	kK = m.G31
	eU = base.B2i32(w == kK)
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto aw
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	if eU != 0 {
		goto ch
	}
	kL = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[5])))
	kM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if eY == 0 {
		goto ci
	}
	kN = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	x = kN
cj:
	if x == 0 {
		r = f
		s = eR
		goto a
	}
	kP = m.G31
	if x == kP {
		goto ax
	}
	kQ = m.G30
	if x == kQ {
		goto ax
	}
	kR = m.G5
	if x != kR {
		goto ck
	}
ax:
	kS = m.G31
	e1 = base.B2i32(x == kS)
cl:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	if e1 == 0 {
		goto cm
	}
ch:
	kT = m.G5
	if f != kT {
		c = f
		goto cn
	}
	e4 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[17])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[18])))
	kV = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cZ, kV)
	a = m.M
	if aU == 0 {
		goto co
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e5 {
		E = aU
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e5 + 1
	E = aU
az:
	k1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cp
	}
	aV = E
	aw = 0
	fc = b + 84
	fd = -2147483648
cq:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ff = Fn404(m, aV, fc, fd)
	a = m.M
	if aw == fe {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto aA
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	k3 = m.G5
	if ff == 0 {
		dr = k3
		goto N
	}
	k4 = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < fk {
		goto aB
	}
	k5 = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = fl
	if fl != 0 {
		goto aB
	}
	k6 = m.G5
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
aB:
	c = ff
cn:
	k7 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[6])))
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fn == 0 {
		goto cr
	}
	k9 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, e, fm)
	a = m.M
	j = k9
cs:
	if j != 0 {
		goto ct
	}
	r = c
	s = 1994
a:
	dK = z
	dL = r
	dM = d
	dN = s
	goto K
cd:
	kG = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	w = kG
	goto ce
h:
	jm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jm {
		goto aC
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jn
	if jn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	dz = z
	dA = bo
	dB = bp
	dC = d
	dD = bq
	dE = br
	dF = bs
	dG = bt
	dH = bu
	dI = bv
	goto bI
O:
	jl = 0
	al = ds
	bo = dt
	bp = du
	bq = dv
	br = dw
	bs = dx
	bt = dy
	bu = jl
	bv = jl
	goto h
d:
	jk = 0
	ds = ag
	dt = ah
	du = ai
	dv = jk
	dw = aj
	dx = jk
	dy = ak
	goto O
aD:
	ag = ji
	ah = 0
	ai = f
	aj = jj
	ak = 1991
	goto d
cf:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eT < eS {
		ji = w
		jj = eS
		goto aD
	}
	eU = eT
	goto cg
N:
	r = dr
	s = 1993
	goto a
aE:
	b5 = z
	b6 = ja
	b7 = jb
	b8 = d
	b9 = jc
	ca = jd
	cb = je
	cc = jf
	cd = jg
	ce = jh
	goto bJ
aF:
	b3 = 0
	ja = b3
	jb = c
	jc = b3
	jd = c
	je = b3
	jf = i8
	jg = i9
	jh = b3
	goto aE
aG:
	i8 = 1995
	i9 = 0
	goto aF
aH:
	dq = 0
	co = z
	cp = c
	cq = d
	cr = c
	cs = dq
	ct = 1997
	cu = dq
	cv = dq
	goto bL
e:
	bF = z
	bG = ae
	bH = af
	bI = d
	goto ak
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	b2 = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483645), int32(0))
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i3 {
		goto aI
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i4
	if i4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if b2 != 0 {
		goto cu
	}
	i5 = m.G1
	Fn393(m, i5+76084, 2017, i5+1936)
	a = m.M
cu:
	i6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i6 {
		ae = b2
		af = ad
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i7
	if i7 != 0 {
		ae = b2
		af = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = b2
	af = ad
	goto e
P:
	if 1073741823 < b0 {
		B = bn
		ad = b1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b0 + 1
	B = bn
	ad = b1
	goto o
Q:
	aM = z
	aN = c
	aO = d
	bE = dp
	goto n
i:
	ds = bh
	dt = bi
	du = bj
	dv = 0
	dw = bk
	dx = bl
	dy = bm
	goto O
g:
	oB = *(*int32)(unsafe.Add(a, uint32(ac)))
	b0 = oB
	bn = ac
	b1 = aC
	goto P
aJ:
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	ac = i1
	aC = c
	goto g
aK:
	if iF != 0 {
		goto cv
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iG {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iG + 1
cw:
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[31])))
	bg = Fn387(m, oo)
	a = m.M
	if bg != 0 {
		goto cx
	}
	i8 = 2004
	i9 = 0
	goto aF
c:
	ja = 0
	jb = K
	jc = L
	jd = N
	je = O
	jf = P
	jg = Q
	jh = R
	goto aE
j:
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gL {
		goto aL
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gM
	if gM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if a1 == 0 {
		goto cy
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gN + 1
cz:
	gO = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[17])))
	de = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[31])))
	mj = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, de, mj)
	a = m.M
	if a2 == 0 {
		goto cA
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gP {
		ay = a2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gP + 1
	ay = a2
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	gS = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	gT = m.Env.PyObject_VectorcallMethod(m, mo, b+80, int32(-2147483644), int32(0))
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	gW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gW {
		goto aO
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gX
	if gX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aO:
	if gT != 0 {
		ae = gT
		af = c
		goto e
	}
	r = c
	s = 1995
	goto a
aP:
	a1 = 1
	goto j
cm:
	fw = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[33])))
	lq = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lp, c4, lq)
	a = m.M
	if aY == 0 {
		goto cB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		h = aY
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx + 1
	h = aY
aQ:
	lu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[4])))
	lv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fB == 0 {
		goto cC
	}
	lw = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, e, fA)
	a = m.M
	H = lw
cD:
	if H != 0 {
		goto cE
	}
	bO = 0
	K = f
	L = bO
	N = h
	O = bO
	P = 2013
	Q = bO
	R = bO
	goto c
ci:
	kO = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	x = kO
	goto cj
ck:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if e0 < eZ {
		ji = x
		jj = eZ
		goto aD
	}
	e1 = e0
	goto cl
co:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cF
	}
	kW = m.G11
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.G5
	kZ = m.Env.PyErr_GivenExceptionMatches(m, e6, kX)
	a = m.M
	if kZ == 0 {
		dr = kY
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k0 = m.G5
	e7 = Fn415(m, cZ)
	a = m.M
	if e7 == 0 {
		dr = k0
		goto N
	}
	E = e7
	goto az
cp:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < e8 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = e8 + 1
cG:
	e9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < e9 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = e9 + 1
cH:
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		goto aR
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	aV = c0
	aw = c1
	fc = b + 80
	fd = 1
	goto cq
cr:
	la = m.Env.PyObject_GetAttr(m, e, fm)
	a = m.M
	j = la
	goto cs
ct:
	lb = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[34])))
	if j == fo {
		goto aP
	}
	c2 = 0
	lc = m.G5
	if j == lc {
		a1 = c2
		goto j
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)+4))
	le = m.G17
	if ld != le {
		goto cI
	}
	lf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lf != 1 {
		a1 = c2
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c3 = aW & 32
	fp = int32(uint32(aW)>>2) & 7
	if fp == 1 {
		goto cJ
	}
	if fp != 2 {
		goto cK
	}
	if c3 == 0 {
		goto cL
	}
	if aW&64 != 0 {
		goto cM
	}
	fq = 28
cN:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(j+fq))))
	aX = lg
p:
	if aX == 78 {
		goto aP
	}
	a1 = c2
	goto j
cI:
	fu = 0
	lo = m.Env.PyObject_RichCompare(m, j, fo, int32(2))
	a = m.M
	fv = Fn428(m, lo)
	a = m.M
	if fu <= fv {
		a1 = fv
		goto j
	}
	ag = j
	ah = 0
	ai = c
	aj = fu
	ak = 1994
	goto d
cK:
	if c3 == 0 {
		goto cO
	}
	if aW&64 != 0 {
		goto cP
	}
	fs = 28
cQ:
	ft = j + fs
cR:
	ln = *(*int32)(unsafe.Add(a, uint32(ft)))
	aX = ln
	goto p
cL:
	lk = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(lk))))
	aX = ll
	goto p
cJ:
	if c3 == 0 {
		goto cS
	}
	if aW&64 != 0 {
		goto cT
	}
	fr = 28
cU:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(j+fr))))
	aX = lh
	goto p
cM:
	fq = 20
	goto cN
cS:
	li = *(*int32)(unsafe.Add(a, uint32(j)+28))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	aX = lj
	goto p
cT:
	fr = 20
	goto cU
cO:
	lm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ft = lm
	goto cR
cP:
	fs = 20
	goto cQ
R:
	r = f
	s = 2013
	goto a
cB:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto cV
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, fy, ls)
	a = m.M
	if lt == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fz = Fn415(m, c4)
	a = m.M
	if fz == 0 {
		goto R
	}
	h = fz
	goto aQ
cC:
	lx = m.Env.PyObject_GetAttr(m, e, fA)
	a = m.M
	H = lx
	goto cD
cE:
	ly = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[4])))
	lz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fD == 0 {
		goto cW
	}
	lA = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	X = lA
cX:
	fE = 2013
	c5 = 0
	if X == c5 {
		ag = H
		ah = c5
		ai = f
		aj = h
		ak = fE
		goto d
	}
	t = Fn647(m, H, X)
	a = m.M
	if t == 0 {
		bh = H
		bi = c5
		bj = f
		bk = h
		bl = X
		bm = fE
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fF {
		goto aS
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fG
	if fG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	fH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fH {
		goto aT
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fI
	if fI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aT:
	lC = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[10])))
	lD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fK == 0 {
		goto cY
	}
	lE = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	u = lE
cZ:
	fL = 0
	fM = 2014
	if u != 0 {
		goto c0
	}
	fN = 0
	K = f
	L = fN
	N = h
	O = fN
	P = fM
	Q = fL
	R = t
	goto c
cW:
	lB = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	X = lB
	goto cX
cY:
	lF = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	u = lF
	goto cZ
c0:
	lG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lH = m.G36
	if lG != lH {
		goto c1
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	if fO <= 1073741823 {
		goto c2
	}
	k = u
S:
	lJ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[10])))
	lK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fT == 0 {
		goto c3
	}
	lL = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, d, fS)
	a = m.M
	v = lL
c4:
	c7 = 2014
	c8 = 0
	if v != 0 {
		goto c5
	}
	c9 = 0
	al = k
	bo = c8
	bp = f
	bq = c9
	br = h
	bs = c9
	bt = c7
	bu = c9
	bv = t
	goto h
aU:
	if 1073741823 < c6 {
		k = bP
		goto S
	}
	fR = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fR
	if fR != 0 {
		k = bP
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = bP
	goto S
c1:
	fQ = m.Env.PyNumber_Long(m, u)
	a = m.M
	if fQ != 0 {
		goto c6
	}
	K = f
	L = 0
	N = h
	O = u
	P = fM
	Q = fL
	R = t
	goto c
c2:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fP
	bP = u
	c6 = fP
	goto aU
c6:
	lI = *(*int32)(unsafe.Add(a, uint32(u)))
	bP = fQ
	c6 = lI
	goto aU
c3:
	lM = m.Env.PyObject_GetAttr(m, d, fS)
	a = m.M
	v = lM
	goto c4
c5:
	lN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lO = m.G36
	if lN != lO {
		goto c7
	}
	fU = *(*int32)(unsafe.Add(a, uint32(v)))
	if fU <= 1073741823 {
		goto c8
	}
	g = v
T:
	lQ = m.G5
	if k == lQ {
		goto c9
	}
	lR = m.G5
	if g == lR {
		goto U
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(fZ) {
		goto da
	}
	lS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f0 = lS * (1 - fZ&3)
	if f0 != 0 {
		goto db
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
	i = k
b:
	if i != 0 {
		goto dc
	}
	f8 = 0
	al = k
	bo = c8
	bp = f
	bq = f8
	br = h
	bs = f8
	bt = c7
	bu = g
	bv = t
	goto h
aV:
	if 1073741823 < da {
		g = bQ
		goto T
	}
	fY = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fY
	if fY != 0 {
		g = bQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = bQ
	goto T
c7:
	fW = m.Env.PyNumber_Long(m, v)
	a = m.M
	if fW != 0 {
		goto dd
	}
	fX = 0
	al = k
	bo = c8
	bp = f
	bq = fX
	br = h
	bs = v
	bt = c7
	bu = fX
	bv = t
	goto h
c8:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fV
	da = fV
	bQ = v
	goto aV
dd:
	lP = *(*int32)(unsafe.Add(a, uint32(v)))
	da = lP
	bQ = fW
	goto aV
c9:
	lZ = m.G5
	l4 = m.Env.PyNumber_Multiply(m, lZ, g)
	a = m.M
	i = l4
	goto b
U:
	lY = Fn673(m, k, g)
	a = m.M
	i = lY
	goto b
aW:
	lW = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+48))
	if f6 == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if f7 == 0 {
		goto U
	}
	lX = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, k, g)
	a = m.M
	i = lX
	goto b
da:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if lV&1 == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f5 + 1
	i = g
	goto b
db:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(f2) {
		goto aW
	}
	lT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f3 = lT * (1 - f2&3)
	if f3 != 0 {
		goto de
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f4 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f4 + 1
	i = g
	goto b
de:
	lU = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f3)*base.I64_extend_i32_s(f0))
	a = m.M
	i = lU
	goto b
dc:
	f9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aY:
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l6 = m.G17
	if l5 != l6 {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	if gd <= 1073741823 {
		goto dg
	}
	A = i
V:
	l8 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[6])))
	l9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gj == 0 {
		goto dh
	}
	ma = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, e, gi)
	a = m.M
	I = ma
di:
	gk = 0
	gl = 2015
	if I != 0 {
		goto dj
	}
	K = f
	L = gk
	N = h
	O = 0
	P = gl
	Q = A
	R = t
	goto c
aZ:
	if 1073741823 < db {
		A = bR
		goto V
	}
	gh = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gh
	if gh != 0 {
		A = bR
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = bR
	goto V
df:
	gf = m.Env.PyObject_Str(m, i)
	a = m.M
	if gf != 0 {
		goto dk
	}
	gg = 0
	K = f
	L = gg
	N = h
	O = i
	P = 2014
	Q = gg
	R = t
	goto c
dg:
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ge
	db = ge
	bR = i
	goto aZ
dk:
	l7 = *(*int32)(unsafe.Add(a, uint32(i)))
	db = l7
	bR = gf
	goto aZ
dh:
	mb = m.Env.PyObject_GetAttr(m, e, gi)
	a = m.M
	I = mb
	goto di
dj:
	mc = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[6])))
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gn == 0 {
		goto dl
	}
	me = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, gm)
	a = m.M
	Y = me
dm:
	if Y == 0 {
		K = f
		L = gk
		N = h
		O = I
		P = gl
		Q = A
		R = t
		goto c
	}
	gp = 0
	aZ = Fn595(m, I, Y, gp)
	a = m.M
	if aZ != 0 {
		goto dn
	}
	al = Y
	bo = gp
	bp = f
	bq = 0
	br = h
	bs = I
	bt = 2015
	bu = A
	bv = t
	goto h
dl:
	mf = m.Env.PyObject_GetAttr(m, d, gm)
	a = m.M
	Y = mf
	goto dm
dn:
	gq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a0:
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	mg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mh = m.G43
	if mg == mh {
		goto do
	}
	ax = 0
	gy = b + 80 | 4
	gz = -2147483645
	a0 = h
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	gA = Fn404(m, a0, gy, gz)
	a = m.M
	if ax == 0 {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
W:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gF {
		goto a3
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	gH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gH {
		goto a4
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gI
	if gI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a4:
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a5
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a5:
	if gA != 0 {
		ac = gA
		aC = f
		goto g
	}
	goto R
do:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gu {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gu + 1
dq:
	gv = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gv {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gv + 1
dr:
	gw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	ax = dd
	gy = b + 80
	gz = 4
	a0 = dc
	goto dp
cy:
	mp = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[6])))
	mq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gZ == 0 {
		goto ds
	}
	mr = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, d, gY)
	a = m.M
	l = mr
dt:
	if l != 0 {
		goto du
	}
	r = c
	s = 1996
	goto a
cA:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto dv
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gQ, ml)
	a = m.M
	if mm == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gR = Fn415(m, de)
	a = m.M
	if gR == 0 {
		goto aG
	}
	ay = gR
	goto aM
ds:
	ms = m.Env.PyObject_GetAttr(m, d, gY)
	a = m.M
	l = ms
	goto dt
du:
	mt = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[34])))
	if l == g0 {
		goto a7
	}
	df = 0
	mu = m.G5
	if l == mu {
		a5 = df
		goto q
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mw = m.G17
	if mv != mw {
		goto dw
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mx != 1 {
		a5 = df
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = a3 & 32
	g1 = int32(uint32(a3)>>2) & 7
	if g1 == 1 {
		goto dx
	}
	if g1 != 2 {
		goto dy
	}
	if dg == 0 {
		goto dz
	}
	if a3&64 != 0 {
		goto dA
	}
	g2 = 28
dB:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(l+g2))))
	a4 = my
r:
	if a4 == 78 {
		goto a7
	}
	a5 = df
q:
	g8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g8 {
		goto a8
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g9
	if g9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	if a5 == 0 {
		goto dC
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
dD:
	hb = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[17])))
	dh = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[31])))
	mI = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mH, dh, mI)
	a = m.M
	if a6 == 0 {
		goto dE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		az = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hc + 1
	az = a6
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	hf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hg = m.Env.PyObject_VectorcallMethod(m, mN, b+80, int32(-2147483644), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto ba
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	hj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hj {
		goto bb
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hk
	if hk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	if hg != 0 {
		ae = hg
		af = c
		goto e
	}
	r = c
	s = 1997
	goto a
a7:
	a5 = 1
	goto q
dw:
	g6 = 0
	mG = m.Env.PyObject_RichCompare(m, l, g0, int32(2))
	a = m.M
	g7 = Fn428(m, mG)
	a = m.M
	if g6 <= g7 {
		a5 = g7
		goto q
	}
	ag = l
	ah = 0
	ai = c
	aj = g6
	ak = 1996
	goto d
dy:
	if dg == 0 {
		goto dF
	}
	if a3&64 != 0 {
		goto dG
	}
	g4 = 28
dH:
	g5 = l + g4
dI:
	mF = *(*int32)(unsafe.Add(a, uint32(g5)))
	a4 = mF
	goto r
dz:
	mC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(mC))))
	a4 = mD
	goto r
dx:
	if dg == 0 {
		goto dJ
	}
	if a3&64 != 0 {
		goto dK
	}
	g3 = 28
dL:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l+g3))))
	a4 = mz
	goto r
dA:
	g2 = 20
	goto dB
dJ:
	mA = *(*int32)(unsafe.Add(a, uint32(l)+28))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA))))
	a4 = mB
	goto r
dK:
	g3 = 20
	goto dL
dF:
	mE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	g5 = mE
	goto dI
dG:
	g4 = 20
	goto dH
dC:
	mO = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[6])))
	mP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hm == 0 {
		goto dM
	}
	mQ = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, e, hl)
	a = m.M
	n = mQ
dN:
	if n != 0 {
		goto dO
	}
	r = c
	s = 1998
	goto a
dE:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto dP
	}
	mJ = m.G11
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_GivenExceptionMatches(m, hd, mK)
	a = m.M
	if mL == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	he = Fn415(m, dh)
	a = m.M
	if he == 0 {
		goto aH
	}
	az = he
	goto a9
dM:
	mR = m.Env.PyObject_GetAttr(m, e, hl)
	a = m.M
	n = mR
	goto dN
dO:
	mS = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[23])))
	if n != hn {
		goto dQ
	}
	bS = 1
X:
	hw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hw {
		goto bc
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hx
	if hx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	if bS == 0 {
		goto dR
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hy {
		B = e
		ad = c
		goto o
	}
	hz = hy + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hz
	b0 = hz
	bn = e
	b1 = c
	goto P
dQ:
	mT = m.G5
	if n == mT {
		bS = 0
		goto X
	}
	mU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mV = m.G17
	if mU != mV {
		goto dS
	}
	mW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mW != 1 {
		goto dT
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	di = a7 & 32
	ho = int32(uint32(a7)>>2) & 7
	if ho == 1 {
		goto dU
	}
	if ho != 2 {
		goto dV
	}
	if di == 0 {
		goto dW
	}
	if a7&64 != 0 {
		goto dX
	}
	hp = 28
dY:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(n+hp))))
	a8 = mX
s:
	if a8 == 110 {
		ht = 1
		goto dZ
	}
dT:
	ht = 0
dZ:
	bS = ht
	goto X
dS:
	hu = 0
	m5 = m.Env.PyObject_RichCompare(m, n, hn, int32(2))
	a = m.M
	hv = Fn428(m, m5)
	a = m.M
	if hu <= hv {
		bS = hv
		goto X
	}
	ag = n
	ah = 0
	ai = c
	aj = hu
	ak = 1998
	goto d
dV:
	if di == 0 {
		goto d0
	}
	if a7&64 != 0 {
		goto d1
	}
	hr = 28
d2:
	hs = n + hr
d3:
	m4 = *(*int32)(unsafe.Add(a, uint32(hs)))
	a8 = m4
	goto s
dW:
	m1 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1))))
	a8 = m2
	goto s
dU:
	if di == 0 {
		goto d4
	}
	if a7&64 != 0 {
		goto d5
	}
	hq = 28
d6:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(n+hq))))
	a8 = mY
	goto s
dX:
	hp = 20
	goto dY
d4:
	mZ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	a8 = m0
	goto s
d5:
	hq = 20
	goto d6
d0:
	m3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hs = m3
	goto d3
d1:
	hr = 20
	goto d2
dR:
	m6 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[6])))
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hB == 0 {
		goto d7
	}
	m8 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	o = m8
d8:
	if o != 0 {
		goto d9
	}
	r = c
	s = 2000
	goto a
d7:
	m9 = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	o = m9
	goto d8
d9:
	na = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[23])))
	if o != hC {
		goto ea
	}
	bT = 1
Y:
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto bd
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	if bT == 0 {
		goto eb
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	if hN <= 1073741823 {
		goto ec
	}
	B = d
	ad = c
	goto o
ea:
	nb = m.G5
	if o == nb {
		bT = 0
		goto Y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nd = m.G17
	if nc != nd {
		goto ed
	}
	ne = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ne != 1 {
		goto ee
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dj = a9 & 32
	hD = int32(uint32(a9)>>2) & 7
	if hD == 1 {
		goto ef
	}
	if hD != 2 {
		goto eg
	}
	if dj == 0 {
		goto eh
	}
	if a9&64 != 0 {
		goto ei
	}
	hE = 28
ej:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(o+hE))))
	ba = nf
t:
	if ba == 110 {
		hI = 1
		goto ek
	}
ee:
	hI = 0
ek:
	bT = hI
	goto Y
ed:
	hJ = 0
	nn = m.Env.PyObject_RichCompare(m, o, hC, int32(2))
	a = m.M
	hK = Fn428(m, nn)
	a = m.M
	if hJ <= hK {
		bT = hK
		goto Y
	}
	ag = o
	ah = 0
	ai = c
	aj = hJ
	ak = 2000
	goto d
eg:
	if dj == 0 {
		goto el
	}
	if a9&64 != 0 {
		goto em
	}
	hG = 28
en:
	hH = o + hG
eo:
	nm = *(*int32)(unsafe.Add(a, uint32(hH)))
	ba = nm
	goto t
eh:
	nj = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	ba = nk
	goto t
ef:
	if dj == 0 {
		goto ep
	}
	if a9&64 != 0 {
		goto eq
	}
	hF = 28
er:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(o+hF))))
	ba = ng
	goto t
ei:
	hE = 20
	goto ej
ep:
	nh = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	ba = ni
	goto t
eq:
	hF = 20
	goto er
el:
	nl = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hH = nl
	goto eo
em:
	hG = 20
	goto en
eb:
	no = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[6])))
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if hQ == 0 {
		goto es
	}
	nq = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	p = nq
et:
	if p != 0 {
		goto eu
	}
	r = c
	s = 2002
	goto a
ec:
	hO = hN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = hO
	b0 = hO
	bn = d
	b1 = c
	goto P
es:
	nr = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	p = nr
	goto et
eu:
	ns = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[9])))
	if p != hR {
		goto ev
	}
	bU = 1
Z:
	h0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h0 {
		goto be
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h1
	if h1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	if bU == 0 {
		goto ew
	}
	nG = m.G31
	if d == nG {
		goto bf
	}
	nH = m.G30
	if d == nH {
		goto bf
	}
	nI = m.G5
	if d != nI {
		goto ex
	}
bf:
	nJ = m.G31
	iF = base.B2i32(d == nJ)
	goto aK
ev:
	nt = m.G5
	if p == nt {
		bU = 0
		goto Z
	}
	nu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nv = m.G17
	if nu != nv {
		goto ey
	}
	nw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nw != 1 {
		goto ez
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dk = bb & 32
	hS = int32(uint32(bb)>>2) & 7
	if hS == 1 {
		goto eA
	}
	if hS != 2 {
		goto eB
	}
	if dk == 0 {
		goto eC
	}
	if bb&64 != 0 {
		goto eD
	}
	hT = 28
eE:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(p+hT))))
	bc = nx
u:
	if bc == 70 {
		hX = 1
		goto eF
	}
ez:
	hX = 0
eF:
	bU = hX
	goto Z
ey:
	hY = 0
	nF = m.Env.PyObject_RichCompare(m, p, hR, int32(2))
	a = m.M
	hZ = Fn428(m, nF)
	a = m.M
	if hY <= hZ {
		bU = hZ
		goto Z
	}
	ag = p
	ah = 0
	ai = c
	aj = hY
	ak = 2002
	goto d
eB:
	if dk == 0 {
		goto eG
	}
	if bb&64 != 0 {
		goto eH
	}
	hV = 28
eI:
	hW = p + hV
eJ:
	nE = *(*int32)(unsafe.Add(a, uint32(hW)))
	bc = nE
	goto u
eC:
	nB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(nB))))
	bc = nC
	goto u
eA:
	if dk == 0 {
		goto eK
	}
	if bb&64 != 0 {
		goto eL
	}
	hU = 28
eM:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(p+hU))))
	bc = ny
	goto u
eD:
	hT = 20
	goto eE
eK:
	nz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(nz))))
	bc = nA
	goto u
eL:
	hU = 20
	goto eM
eG:
	nD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hW = nD
	goto eJ
eH:
	hV = 20
	goto eI
ew:
	nK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[6])))
	nL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if h4 == 0 {
		goto eN
	}
	nM = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, h3)
	a = m.M
	q = nM
eO:
	if q != 0 {
		goto eP
	}
	r = c
	s = 2007
	goto a
ex:
	h2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= h2 {
		iF = h2
		goto aK
	}
	dp = 2003
	goto Q
eN:
	nN = m.Env.PyObject_GetAttr(m, d, h3)
	a = m.M
	q = nN
	goto eO
eP:
	nO = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[9])))
	if q != h5 {
		goto eQ
	}
	bV = 1
aa:
	ie = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ie {
		goto bg
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ig
	if ig != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	if bV == 0 {
		goto eR
	}
	n2 = m.G31
	if e == n2 {
		goto bh
	}
	n3 = m.G30
	if e == n3 {
		goto bh
	}
	n4 = m.G5
	if e != n4 {
		goto eS
	}
bh:
	n5 = m.G31
	ij = base.B2i32(e == n5)
eT:
	if ij != 0 {
		goto eU
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ik {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ik + 1
eV:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[31])))
	bf = Fn387(m, oa)
	a = m.M
	if bf != 0 {
		goto eW
	}
	bW = 0
	cf = z
	cg = c
	ch = c
	ci = d
	cj = bW
	ck = bW
	cl = 2009
	cm = bW
	cn = bW
	goto bK
eQ:
	nP = m.G5
	if q == nP {
		bV = 0
		goto aa
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nR = m.G17
	if nQ != nR {
		goto eX
	}
	nS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nS != 1 {
		goto eY
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dl = bd & 32
	h6 = int32(uint32(bd)>>2) & 7
	if h6 == 1 {
		goto eZ
	}
	if h6 != 2 {
		goto e0
	}
	if dl == 0 {
		goto e1
	}
	if bd&64 != 0 {
		goto e2
	}
	h7 = 28
e3:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(q+h7))))
	be = nT
v:
	if be == 70 {
		ib = 1
		goto e4
	}
eY:
	ib = 0
e4:
	bV = ib
	goto aa
eX:
	ic = 0
	n1 = m.Env.PyObject_RichCompare(m, q, h5, int32(2))
	a = m.M
	id = Fn428(m, n1)
	a = m.M
	if ic <= id {
		bV = id
		goto aa
	}
	jo = z
	jp = ic
	jq = c
	jr = d
	js = q
	jt = 2007
	goto bH
e0:
	if dl == 0 {
		goto e5
	}
	if bd&64 != 0 {
		goto e6
	}
	h9 = 28
e7:
	ia = q + h9
e8:
	n0 = *(*int32)(unsafe.Add(a, uint32(ia)))
	be = n0
	goto v
e1:
	nX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(nX))))
	be = nY
	goto v
eZ:
	if dl == 0 {
		goto e9
	}
	if bd&64 != 0 {
		goto fa
	}
	h8 = 28
fb:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(q+h8))))
	be = nU
	goto v
e2:
	h7 = 20
	goto e3
e9:
	nV = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV))))
	be = nW
	goto v
fa:
	h8 = 20
	goto fb
e5:
	nZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ia = nZ
	goto e8
e6:
	h9 = 20
	goto e7
eR:
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii + 14806
	n6 = m.G27
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, ii+11032, b+32)
	a = m.M
	r = c
	s = 2017
	goto a
eS:
	ih = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ih {
		ij = ih
		goto eT
	}
	r = c
	s = 2008
	goto a
eU:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[35])))
	F = Fn387(m, oe)
	a = m.M
	if F != 0 {
		goto fc
	}
	r = c
	s = 2011
	goto a
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	il = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	im = m.Env.PyObject_VectorcallMethod(m, oc, b+80, int32(-2147483645), int32(0))
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		goto bi
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	if io != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	ip = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ip {
		goto bj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iq
	if iq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bj:
	if im != 0 {
		ae = im
		af = c
		goto e
	}
	r = c
	s = 2009
	goto a
fc:
	of = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[4])))
	og = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if is == 0 {
		goto fd
	}
	oh = m.T0[is].(func(*base.Module, int32, int32) int32)(m, e, ir)
	a = m.M
	J = oh
fe:
	if J != 0 {
		goto ff
	}
	bX = 0
	K = c
	L = bX
	N = F
	O = bX
	P = 2011
	Q = bX
	R = bX
	goto c
fd:
	oi = m.Env.PyObject_GetAttr(m, e, ir)
	a = m.M
	J = oi
	goto fe
ff:
	oj = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[4])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if iu == 0 {
		goto fg
	}
	ol = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, d, it)
	a = m.M
	Z = ol
fh:
	iv = 2011
	iw = 0
	if Z != 0 {
		goto fi
	}
	bh = J
	bi = 0
	bj = c
	bk = F
	bl = iw
	bm = iv
	goto i
fg:
	om = m.Env.PyObject_GetAttr(m, d, it)
	a = m.M
	Z = om
	goto fh
fi:
	aA = Fn647(m, J, Z)
	a = m.M
	if aA == 0 {
		bh = J
		bi = Z
		bj = c
		bk = F
		bl = iw
		bm = iv
		goto i
	}
	ix = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ix {
		goto bk
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iy
	if iy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	iz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iz {
		goto bl
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iA
	if iA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bY = Fn541(m, F, aA)
	a = m.M
	if bY == 0 {
		dm = 0
		K = c
		L = aA
		N = F
		O = dm
		P = 2011
		Q = dm
		R = dm
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iB {
		goto bm
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iC
	if iC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	iD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iD {
		ac = bY
		aC = c
		goto g
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iE
	if iE == 0 {
		i1 = bY
		i2 = aA
		goto aJ
	}
	ac = bY
	aC = c
	goto g
cv:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[35])))
	S = Fn387(m, os)
	a = m.M
	if S != 0 {
		goto fj
	}
	dp = 2006
	goto Q
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	iH = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iI = m.Env.PyObject_VectorcallMethod(m, oq, b+80, int32(-2147483645), int32(0))
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto bn
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	iL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iL {
		goto bo
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iM
	if iM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bo:
	if iI != 0 {
		ae = iI
		af = c
		goto e
	}
	dp = 2004
	goto Q
fj:
	ot = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[4])))
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if iO == 0 {
		goto fk
	}
	ov = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, e, iN)
	a = m.M
	aa = ov
fl:
	dn = 2006
	do = 0
	if aa != 0 {
		goto fm
	}
	iP = 0
	bh = S
	bi = iP
	bj = c
	bk = iP
	bl = do
	bm = dn
	goto i
fk:
	ow = m.Env.PyObject_GetAttr(m, e, iN)
	a = m.M
	aa = ow
	goto fl
fm:
	ox = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[4])))
	oy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if iR == 0 {
		goto fn
	}
	oz = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, d, iQ)
	a = m.M
	ab = oz
fo:
	if ab != 0 {
		goto fp
	}
	iS = 0
fq:
	ds = S
	dt = 0
	du = c
	dv = aa
	dw = iS
	dx = do
	dy = dn
	goto O
fn:
	oA = m.Env.PyObject_GetAttr(m, d, iQ)
	a = m.M
	ab = oA
	goto fo
fr:
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto bp
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iU
	if iU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bp:
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto bq
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iW
	if iW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bq:
	bZ = Fn541(m, S, aB)
	a = m.M
	if bZ != 0 {
		goto fs
	}
	bh = S
	bi = aB
	bj = c
	bk = 0
	bl = do
	bm = dn
	goto i
fp:
	aB = Fn647(m, aa, ab)
	a = m.M
	if aB != 0 {
		goto fr
	}
	iS = ab
	goto fq
fs:
	iX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iX {
		goto br
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iY
	if iY != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
br:
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		ac = bZ
		aC = c
		goto g
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		ac = bZ
		aC = c
		goto g
	}
	i1 = bZ
	i2 = aB
	goto aJ
}
func Fn918(m *base.Module, l0 int32) int32 {
	a := m.M
	var gT, k, gU, bx, gV, gW, gX, by, bz, aR, a4, bA, bB, bC, bD, bE int32
	var bF, a5, gY, gZ, g0, g1, a6, bG, a7, bH, g2, bI, a8, g3, bJ, g4 int32
	var bK, bL, bM, bN, bO, bP, bQ, a9, l, ak, bR, bS, ba, g5, g6, ae int32
	var aS, S, g7, g8, bT, bU, g9, bV, bW, bb, al, ha, hb, bc, aT, bd int32
	var be, aU, aV, bf, bg, aW, bh, hc, hd, bX, bY, aX, he, aY, bZ, b0 int32
	var hf, b1, b2, bi, aZ, b3, hg, b4, b5, bj, bk, b6, b7, b8, b9, ca int32
	var bl, hh, hi, hj, cb, hk, cc, am, cd, ce, cf, cg, hl, hm, ch, hn int32
	var ho, bm, hp, ci, hq, hr, hs, bn, ht, hu, hv, hw, bo, hx, hy, cj int32
	var hz, hA, hB, hC, ck, hD, cl, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, cm, hR, af, hS, T, cn, hT, co, ag, cp, hU, hV int32
	var hW, cq, cr, cs, ct, cu, hX, hY, U, cv, hZ, cw, ah, cx, h0, h1 int32
	var h2, cy, cz, cA, cB, h3, bp, V, h4, cC, bq, cD, h5, h6, h7, cE int32
	var cF, cG, h8, h9, b, cH, an, ia, ib, ic, id, n, ie, ig, br, cI int32
	var ih, ii, ij, cJ, ik, il, cK, cL, cM, cN, cO, ao, im, in, io, ip int32
	var o, iq, ir, is, it, cP, iu, iv, cQ, cR, cS, cT, cU, ap, iw, ix int32
	var iy, iz, p, iA, iB, iC, iD, cV, iE, iF, cW, cX, cY, cZ, c0, aq int32
	var iG, iH, iI, iJ, q, iK, iL, iM, iN, c1, iO, iP, c2, c3, c4, c5 int32
	var c6, ar, iQ, iR, iS, iT, r, iU, iV, iW, iX, c7, iY, iZ, c8, c9 int32
	var da, db, dc, as, i0, i1, i2, i3, s, i4, i5, i6, i7, dd, i8, i9 int32
	var de, df, dg, dh, di, at, ja, jb, jc, jd, t, je, jf, jg, jh, dj int32
	var ji, jj, dk, dl, dm, dn, do, au, jk, jl, jm, jn, u, jo, jp, jq int32
	var jr, dp, js, jt, dq, dr, ds, dt, du, av, ju, jv, jw, jx, v, jy int32
	var jz, jA, jB, dv, jC, jD, dw, dx, dy, dz, dA, aw, jE, jF, jG, jH int32
	var w, jI, jJ, jK, jL, dB, jM, jN, dC, dD, dE, dF, dG, ax, jO, jP int32
	var jQ, jR, x, jS, jT, jU, jV, dH, jW, jX, dI, dJ, dK, dL, dM, ay int32
	var jY, jZ, j0, j1, y, j2, j3, j4, j5, dN, j6, j7, dO, dP, dQ, dR int32
	var dS, az, j8, j9, ka, kb, z, kc, kd, ke, kf, dT, kg, kh, dU, dV int32
	var dW, dX, dY, aA, ki, kj, kk, kl, A, km, kn, ko, kp, dZ, kq, kr int32
	var d0, d1, d2, d3, ks, kt, d4, ku, kv, d5, W, kw, kx, ky, d6, kz int32
	var kA, d7, d8, d9, ea, eb, aB, kB, kC, kD, kE, B, kF, kG, kH, kI int32
	var ec, kJ, kK, ed, ee, ef, eg, eh, aC, kL, kM, kN, kO, C, kP, kQ int32
	var kR, kS, ei, kT, kU, ej, ek, el, em, en, aD, kV, kW, kX, kY, D int32
	var kZ, k0, k1, k2, eo, k3, k4, ep, eq, er, es, k5, k6, et, k7, k8 int32
	var eu, X, k9, la, lb, ev, lc, ld, ew, ex, ey, ez, eA, aE, le, lf int32
	var lg, lh, E, li, lj, lk, ll, eB, lm, ln, eC, eD, eE, eF, eG, aF int32
	var lo, lp, lq, lr, F, ls, lt, lu, lv, eH, lw, lx, eI, eJ, eK, eL int32
	var eM, aG, ly, lz, lA, lB, G, lC, lD, lE, lF, eN, lG, lH, eO, eP int32
	var eQ, eR, lI, lJ, eS, lK, lL, eT, Y, lM, lN, lO, eU, lP, lQ, eV int32
	var eW, eX, eY, eZ, aH, lR, lS, lT, lU, H, lV, lW, lX, lY, e0, lZ int32
	var l1, e1, e2, e3, e4, e5, aI, l2, l3, l4, l5, I, l6, l7, l8, l9 int32
	var e6, ma, mb, e7, e8, e9, fa, mc, md, fb, me, mf, fc, Z, mg, mh int32
	var mi, fd, mj, mk, fe, ff, fg, fh, fi, aJ, ml, mm, mn, mo, J, mp int32
	var mq, mr, ms, fj, mt, mu, fk, fl, fm, fn, fo, aK, mv, mw, mx, my int32
	var K, mz, mA, mB, mC, fp, mD, mE, fq, fr, fs, ft, fu, aL, mF, mG int32
	var mH, mI, L, mJ, mK, mL, mM, fv, mN, mO, fw, fx, fy, fz, mP, mQ int32
	var fA, mR, mS, fB, aa, mT, mU, mV, fC, mW, mX, fD, fE, fF, fG, fH int32
	var aM, mY, mZ, m0, m1, N, m2, m3, m4, m5, fI, m6, m7, fJ, fK, fL int32
	var fM, fN, aN, m8, m9, na, nb, O, nc, nd, ne, nf, fO, ng, nh, fP int32
	var fQ, fR, fS, fT, aO, ni, nj, nk, nl, P, nm, nn, no, np, fU, nq int32
	var nr, fV, fW, fX, fY, ns, nt, fZ, nu, nv, f0, ab, nw, nx, ny, f1 int32
	var nz, nA, f2, f3, f4, f5, f6, aP, nB, nC, nD, nE, Q, nF, nG, nH int32
	var nI, f7, nJ, nK, f8, f9, ga, gb, gc, aQ, nL, nM, nN, nO, R, nP int32
	var nQ, nR, nS, gd, nT, nU, ge, gf, gg, gh, bs, gi, nV, nW, ai, ac int32
	var gj, gk, nX, nY, nZ, gl, n0, n1, gm, gn, gp, gq, gr, gs, n2, n3 int32
	var ad, n4, gt, gu, n5, n6, n7, gv, gw, gx, gy, aj, gz, gA, n8, n9 int32
	var oa, gB, gC, g, h, a0, a1, a2, f, c, d, e, gD, gE, gF, gG int32
	var gH, gI, gJ, ob, oc, od, bt, bu, gK, gL, gM, gN, i, j, oe, gO int32
	var of, og, bv, gP, a3, oh, gQ, gR, oi, oj, ok, ol, om, on, gS, bw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g2, ie, iq, iA, iK, iU, i4, je, jo, jy, jI, jS, j2, kc, km, kF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kP, kZ, li, ls, lC, lV, l6, mp, mz, mJ, m2, nc, nm, nF, nP, n4
	gT = m.G0
	k = gT - 256
	m.G0 = k
	gU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[38])))
	if bx == 0 {
		goto ao
	}
	if bx != l0 {
		goto ap
	}
	bw = 0
i:
	m.G0 = k + 256
	return bw
ao:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = by + 1
aq:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[38]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[39]))) = aR
	a4 = 0
	if aR != 0 {
		goto ar
	}
	i = a4
	j = 1
c:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[38])))
	if gO == 0 {
		goto as
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[39])))
	if i^1|base.B2i32(og == 0) != 0 {
		a3 = gO
		goto at
	}
	bv = m.G1
	Fn941(m, bv+14010, j, bv+825)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[38])))
	if gP == 0 {
		goto e
	}
	a3 = gP
at:
	oh = m.G1
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[38]))) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
e:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[38])))
	if on != 0 {
		goto au
	}
	gS = -1
av:
	bw = gS
	goto i
ap:
	gV = m.G1
	gW = m.G6
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.Env.PyErr_SetString(m, gX, gV+93299)
	a = m.M
	bw = -1
	goto i
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aw:
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40]))) = bC
	if bC == 0 {
		i = a4
		j = 1
		goto c
	}
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[41]))) = bE
	if bE == 0 {
		i = a4
		j = 1
		goto c
	}
	bF = 0
	a5 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	gZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	g0 = m.Env.PyObject_SetAttrString(m, gY, a5+83040, gZ)
	a = m.M
	if !(bF <= g0) {
		i = bF
		j = 1
		goto c
	}
	g1 = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if a6&-65536 == 51314688 {
		goto ax
	}
	bG = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(a6)>>(uint(bG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a7 + 14015
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a7 + 50801
	bH = k + 48
	g2 = m.Env.PyOS_snprintf(m, bH, int32(200), a7+74492, k+bG)
	a = m.M
	bI = 1
	a8 = 0
	g3 = m.Env.PyErr_WarnEx(m, a8, bH, bI)
	a = m.M
	if g3 < a8 {
		i = a8
		j = bI
		goto c
	}
ax:
	bJ = 0
	g4 = m.G1
	bK = m.Env.PyTuple_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42]))) = bK
	if bK == 0 {
		i = bJ
		j = 1
		goto c
	}
	bL = 0
	bM = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, bM+98896, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[43]))) = bN
	if bN == 0 {
		i = bL
		j = 1
		goto c
	}
	bO = 0
	bP = m.G1
	bQ = m.Env.PyUnicode_FromStringAndSize(m, bP+98896, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44]))) = bQ
	if bQ == 0 {
		i = bO
		j = 1
		goto c
	}
	a9 = 0
	l = m.Env.PyBytes_FromStringAndSize(m, a9, int32(2156))
	a = m.M
	if l == a9 {
		i = a9
		j = 1
		goto c
	}
	ak = l + 16
	bR = 0
	bS = bR
	ba = bR
ay:
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+228128+ba))))
	ae = bS
	aS = g6 | 65280
	S = ba + 1
az:
	if aS&1 == 0 {
		goto aA
	}
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+228128+S))))
	*(*uint8)(unsafe.Add(a, uint32(ak+ae))) = uint8(g8)
	bT = 1
	aU = ae + bT
	aV = S + bT
aB:
	if 2156 <= uint32(aU) {
		goto aC
	}
	if aS&512 == 0 {
		bS = aU
		ba = aV
		goto ay
	}
	ae = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto az
aC:
	if aV != 1217 {
		goto aD
	}
	bf = 0
	bg = bf
	aW = bf
	bh = bf
aE:
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+227472+aW))))
	bX = hd & 63
	bY = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, ak+bg, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aX
	if aX == bY {
		aY = aX
		goto j
	}
	if uint32(bh) < 8 {
		aY = aX
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aY = he
j:
	if aY != 0 {
		goto aF
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	i = 0
	j = 1
	goto c
aA:
	bU = S + 2
	g9 = m.G1
	bV = g9 + 228128 + S
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	bb = bW & 255
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	if bW <= -1 {
		goto aG
	}
	bc = bU
	aT = al
	bd = bb
k:
	be = aT + 3
	if be == 0 {
		goto aH
	}
	base.MemoryCopy(m, ak+ae, ak+(ae-(bd+aT))+-3, be)
aH:
	aU = be + ae
	aV = bc
	goto aB
aG:
	if !(base.I32_extend8_s(al) < 0) {
		bc = bU
		aT = al & 31
		bd = al<<2&384 + bb
		goto k
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+228128+S+2))))
	bc = S + 3
	aT = hb
	bd = al<<7&16256 + bb
	goto k
l:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = gM
	j = gN
	goto c
aD:
	ob = m.G1
	oc = m.G6
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	m.Env.PyErr_SetString(m, od, ob+73750)
	a = m.M
	bt = 1
	bu = 0
	gK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gK {
		i = bu
		j = bt
		goto c
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gL
	if gL != 0 {
		i = bu
		j = bt
		goto c
	}
	gM = bu
	gN = bt
	goto l
aI:
	bi = b1
	aZ = -128
aJ:
	b3 = m.G1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b3+228000+aZ+128))))
	b4 = hg & 63
	b5 = m.Env.PyBytes_FromStringAndSize(m, ak+bi, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3+779428+aZ+992))) = b5
	if b5 != 0 {
		goto aK
	}
	bj = 1
	bk = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		i = bk
		j = bj
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 == 0 {
		gM = bk
		gN = bj
		goto l
	}
	i = bk
	j = bj
	goto c
aF:
	hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(hf+779428+aW+348))) = aY
	b1 = bg + bX
	b2 = bh + 1
	if b2 != 129 {
		bg = b1
		aW = aW + 4
		bh = b2
		goto aE
	}
	goto aI
aL:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bl = 348
aM:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh+779428+bl)))
	hj = m.Env.PyObject_Hash(m, hi)
	a = m.M
	if hj == -1 {
		goto g
	}
	cb = bl + 4
	if cb != 992 {
		bl = cb
		goto aM
	}
	hk = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	cc = 1
	am = m.Env.PyTuple_Pack(m, cc, k)
	a = m.M
	if am == 0 {
		goto aN
	}
	cd = m.G1
	ce = Fn919(m, 0, cd+623392, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[45]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cf {
		ch = ce
		goto aO
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cg
	if cg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[45])))
	ch = hm
aO:
	if ch != 0 {
		goto n
	}
aN:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto n
	}
	i = cc
	j = 1
	goto c
aK:
	b8 = aZ + 4
	if b8 != 0 {
		bi = bi + b4
		aZ = b8
		goto aJ
	}
	goto aL
n:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto d
	}
	bm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	ci = Fn919(m, hp, bm+623480, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[46]))) = ci
	if ci != 0 {
		goto aQ
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq != 0 {
		goto d
	}
aQ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[47])))
	if hs == 0 {
		goto aR
	}
	bn = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
	hu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48])))
	hv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[49])))
	hw = m.Env.PyObject_SetAttr(m, ht, hu, hv)
	a = m.M
	if hw < 0 {
		goto d
	}
aR:
	bo = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bo == 0 {
		goto d
	}
	hx = m.G1
	hy = m.Env.PyDict_GetItemString(m, bo, hx+14015)
	a = m.M
	if hy != 0 {
		goto aS
	}
	cj = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[38])))
	hA = m.Env.PyDict_SetItemString(m, bo, cj+14015, hz)
	a = m.M
	if hA < 0 {
		goto d
	}
aS:
	hB = Fn920(m)
	a = m.M
	if hB < 0 {
		goto d
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hC
	ck = 1
	hD = m.G1
	cl = m.Env.PyTuple_FromArray(m, k+48, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[50]))) = cl
	if cl != 0 {
		goto aT
	}
	i = ck
	j = 1
	goto c
d:
	gJ = 1
	i = gJ
	j = gJ
	goto c
aT:
	hE = Fn921(m)
	a = m.M
	if hE < 0 {
		goto d
	}
	hF = Fn922(m)
	a = m.M
	if hF < 0 {
		goto d
	}
	hG = Fn923(m)
	a = m.M
	if hG < 0 {
		goto d
	}
	hH = Fn924(m)
	a = m.M
	if hH < 0 {
		goto d
	}
	hI = Fn925(m)
	a = m.M
	if hI < 0 {
		goto d
	}
	hJ = Fn926(m)
	a = m.M
	if hJ < 0 {
		goto d
	}
	hK = Fn927(m)
	a = m.M
	if hK < 0 {
		goto d
	}
	hL = Fn928(m)
	a = m.M
	if hL < 0 {
		goto d
	}
	hM = Fn929(m)
	a = m.M
	if hM < 0 {
		goto d
	}
	hN = Fn930(m)
	a = m.M
	if hN < 0 {
		goto d
	}
	hO = Fn931(m)
	a = m.M
	if hO < 0 {
		goto d
	}
	hP = Fn932(m)
	a = m.M
	if hP < 0 {
		goto d
	}
	hQ = Fn933(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	cm = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hR
	af = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[52])))
	T = Fn934(m, hS, k+48)
	a = m.M
	if T == 0 {
		i = af
		j = 5
		goto c
	}
	cn = 5
	hT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[51])))
	ag = Fn935(m, T, co)
	a = m.M
	if ag == 0 {
		g = T
		h = cn
		goto b
	}
	cp = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[39])))
	hW = m.Env.PyDict_SetItem(m, hV, co, ag)
	a = m.M
	if hW < cp {
		f = T
		c = cn
		d = ag
		e = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	cu = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[54])))
	U = Fn934(m, hY, k+48)
	a = m.M
	if U != 0 {
		goto aU
	}
	i = af
	j = 6
	goto c
a:
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if d == 0 {
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto h
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		i = af
		j = c
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		i = af
		j = c
		goto c
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		i = af
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = af
	j = c
	goto c
f:
	f = a0
	c = a1
	d = a2
	e = 0
	goto a
b:
	a0 = g
	a1 = h
	a2 = 0
	goto f
aU:
	cv = 6
	hZ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[53])))
	ah = Fn935(m, U, cw)
	a = m.M
	if ah == 0 {
		g = U
		h = cv
		goto b
	}
	cx = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[39])))
	h2 = m.Env.PyDict_SetItem(m, h1, cw, ah)
	a = m.M
	if h2 < cx {
		f = U
		c = cv
		d = ah
		e = cx
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	h3 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[55])))
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V == 0 {
		i = 1
		j = 8
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(h4))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cC + 1
aV:
	bq = 0
	cD = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[56])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, V)
	a = m.M
	if !(bq <= h7) {
		a0 = V
		a1 = 8
		a2 = bq
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	cG = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[55])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[57])))
	b = Fn936(m, h8, h9)
	a = m.M
	if b == 0 {
		i = 1
		j = 11
		goto c
	}
	cH = 12
	an = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[58])))
	ib = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	ic = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	id = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	n = Fn937(m, an+622912, ia, ib, ic, id)
	a = m.M
	if n == 0 {
		a0 = b
		a1 = cH
		a2 = bq
		goto f
	}
	ie = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	ig = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = br
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
aW:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = m.G9
	ij = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[60])))
	if ih != ii {
		goto aX
	}
	ik = m.Env.PyDict_SetItem(m, b, cJ, n)
	a = m.M
	cK = ik
aY:
	cL = 0
	if cL <= cK {
		goto aZ
	}
	f = b
	c = cH
	d = n
	e = cL
	goto a
aX:
	il = m.Env.PyObject_SetItem(m, b, cJ, n)
	a = m.M
	cK = il
	goto aY
aZ:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	cO = 24
	ao = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	in = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
	io = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	ip = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[62])))
	o = Fn937(m, ao+622928, im, in, io, ip)
	a = m.M
	if o == 0 {
		g = b
		h = cO
		goto b
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = m.G9
	it = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[63])))
	if ir != is {
		goto a0
	}
	iu = m.Env.PyDict_SetItem(m, b, cP, o)
	a = m.M
	cQ = iu
a1:
	cR = 0
	if cQ < cR {
		f = b
		c = cO
		d = o
		e = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	cU = 32
	ap = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[64])))
	ix = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57])))
	iy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	iz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[65])))
	p = Fn937(m, ap+622944, iw, ix, iy, iz)
	a = m.M
	if p == 0 {
		g = b
		h = cU
		goto b
	}
	iA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iC = m.G9
	iD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[66])))
	if iB != iC {
		goto a2
	}
	iE = m.Env.PyDict_SetItem(m, b, cV, p)
	a = m.M
	cW = iE
a3:
	cX = 0
	if cW < cX {
		f = b
		c = cU
		d = p
		e = cX
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	c0 = 35
	aq = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[67])))
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	q = Fn937(m, aq+622960, iG, iH, iI, iJ)
	a = m.M
	if q == 0 {
		g = b
		h = c0
		goto b
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = m.G9
	iN = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[69])))
	if iL != iM {
		goto a4
	}
	iO = m.Env.PyDict_SetItem(m, b, c1, q)
	a = m.M
	c2 = iO
a5:
	c3 = 0
	if c2 < c3 {
		f = b
		c = c0
		d = q
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	c6 = 42
	ar = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	iS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	r = Fn937(m, ar+622976, iQ, iR, iS, iT)
	a = m.M
	if r == 0 {
		g = b
		h = c6
		goto b
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G9
	iX = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[72])))
	if iV != iW {
		goto a6
	}
	iY = m.Env.PyDict_SetItem(m, b, c7, r)
	a = m.M
	c8 = iY
a7:
	c9 = 0
	if c8 < c9 {
		f = b
		c = c6
		d = r
		e = c9
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dc = 45
	as = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	i1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	i3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	s = Fn937(m, as+622992, i0, i1, i2, i3)
	a = m.M
	if s == 0 {
		g = b
		h = dc
		goto b
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = m.G9
	i7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[75])))
	if i5 != i6 {
		goto a8
	}
	i8 = m.Env.PyDict_SetItem(m, b, dd, s)
	a = m.M
	de = i8
a9:
	df = 0
	if de < df {
		f = b
		c = dc
		d = s
		e = df
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	di = 48
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[76])))
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[77])))
	t = Fn937(m, at+623008, ja, jb, jc, jd)
	a = m.M
	if t == 0 {
		g = b
		h = di
		goto b
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jg = m.G9
	jh = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[78])))
	if jf != jg {
		goto ba
	}
	ji = m.Env.PyDict_SetItem(m, b, dj, t)
	a = m.M
	dk = ji
bb:
	dl = 0
	if dk < dl {
		f = b
		c = di
		d = t
		e = dl
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	do = 51
	au = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	jl = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	jm = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	jn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[80])))
	u = Fn937(m, au+623024, jk, jl, jm, jn)
	a = m.M
	if u == 0 {
		g = b
		h = do
		goto b
	}
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G9
	jr = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[81])))
	if jp != jq {
		goto bc
	}
	js = m.Env.PyDict_SetItem(m, b, dp, u)
	a = m.M
	dq = js
bd:
	dr = 0
	if dq < dr {
		f = b
		c = do
		d = u
		e = dr
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	du = 54
	av = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[82])))
	jv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[83])))
	v = Fn937(m, av+623040, ju, jv, jw, jx)
	a = m.M
	if v == 0 {
		g = b
		h = du
		goto b
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = m.G9
	jB = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[84])))
	if jz != jA {
		goto be
	}
	jC = m.Env.PyDict_SetItem(m, b, dv, v)
	a = m.M
	dw = jC
bf:
	dx = 0
	if dw < dx {
		f = b
		c = du
		d = v
		e = dx
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	dA = 64
	aw = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[85])))
	jF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	w = Fn937(m, aw+623056, jE, jF, jG, jH)
	a = m.M
	if w == 0 {
		g = b
		h = dA
		goto b
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G9
	jL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[87])))
	if jJ != jK {
		goto bg
	}
	jM = m.Env.PyDict_SetItem(m, b, dB, w)
	a = m.M
	dC = jM
bh:
	dD = 0
	if dC < dD {
		f = b
		c = dA
		d = w
		e = dD
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	dG = 67
	ax = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[89])))
	x = Fn937(m, ax+623072, jO, jP, jQ, jR)
	a = m.M
	if x == 0 {
		g = b
		h = dG
		goto b
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jU = m.G9
	jV = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[90])))
	if jT != jU {
		goto bi
	}
	jW = m.Env.PyDict_SetItem(m, b, dH, x)
	a = m.M
	dI = jW
bj:
	dJ = 0
	if dI < dJ {
		f = b
		c = dG
		d = x
		e = dJ
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	dM = 70
	ay = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[57])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[39])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	y = Fn937(m, ay+623088, jY, jZ, j0, j1)
	a = m.M
	if y == 0 {
		g = b
		h = dM
		goto b
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j4 = m.G9
	j5 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[93])))
	if j3 != j4 {
		goto bk
	}
	j6 = m.Env.PyDict_SetItem(m, b, dN, y)
	a = m.M
	dO = j6
bl:
	dP = 0
	if dO < dP {
		f = b
		c = dM
		d = y
		e = dP
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dS = 74
	az = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	j9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	ka = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	kb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	z = Fn937(m, az+623104, j8, j9, ka, kb)
	a = m.M
	if z == 0 {
		g = b
		h = dS
		goto b
	}
	kc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ke = m.G9
	kf = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[96])))
	if kd != ke {
		goto bm
	}
	kg = m.Env.PyDict_SetItem(m, b, dT, z)
	a = m.M
	dU = kg
bn:
	dV = 0
	if dU < dV {
		f = b
		c = dS
		d = z
		e = dV
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto G
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	dY = 78
	aA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[97])))
	kj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	kk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[39])))
	kl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[98])))
	A = Fn937(m, aA+623120, ki, kj, kk, kl)
	a = m.M
	if A == 0 {
		g = b
		h = dY
		goto b
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = m.G9
	kp = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[99])))
	if kn != ko {
		goto bo
	}
	kq = m.Env.PyDict_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kq
bp:
	d1 = 0
	if d0 < d1 {
		f = b
		c = dY
		d = A
		e = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[99])))
	d4 = m.Env.PyObject_GetItem(m, b, kt)
	a = m.M
	if d4 != 0 {
		W = d4
		goto I
	}
	ku = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[99])))
	d5 = Fn938(m, kv)
	a = m.M
	if d5 != 0 {
		W = d5
		goto I
	}
	g = b
	h = 82
	goto b
a0:
	iv = m.Env.PyObject_SetItem(m, b, cP, o)
	a = m.M
	cQ = iv
	goto a1
a2:
	iF = m.Env.PyObject_SetItem(m, b, cV, p)
	a = m.M
	cW = iF
	goto a3
a4:
	iP = m.Env.PyObject_SetItem(m, b, c1, q)
	a = m.M
	c2 = iP
	goto a5
a6:
	iZ = m.Env.PyObject_SetItem(m, b, c7, r)
	a = m.M
	c8 = iZ
	goto a7
a8:
	i9 = m.Env.PyObject_SetItem(m, b, dd, s)
	a = m.M
	de = i9
	goto a9
ba:
	jj = m.Env.PyObject_SetItem(m, b, dj, t)
	a = m.M
	dk = jj
	goto bb
bc:
	jt = m.Env.PyObject_SetItem(m, b, dp, u)
	a = m.M
	dq = jt
	goto bd
be:
	jD = m.Env.PyObject_SetItem(m, b, dv, v)
	a = m.M
	dw = jD
	goto bf
bg:
	jN = m.Env.PyObject_SetItem(m, b, dB, w)
	a = m.M
	dC = jN
	goto bh
bi:
	jX = m.Env.PyObject_SetItem(m, b, dH, x)
	a = m.M
	dI = jX
	goto bj
bk:
	j7 = m.Env.PyObject_SetItem(m, b, dN, y)
	a = m.M
	dO = j7
	goto bl
bm:
	kh = m.Env.PyObject_SetItem(m, b, dT, z)
	a = m.M
	dU = kh
	goto bn
bo:
	kr = m.Env.PyObject_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kr
	goto bp
I:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kx = m.G9
	ky = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[100])))
	if kw != kx {
		goto bq
	}
	kz = m.Env.PyDict_SetItem(m, b, d6, W)
	a = m.M
	d7 = kz
br:
	d8 = 0
	if d8 <= d7 {
		goto bs
	}
	f = b
	c = 82
	d = W
	e = d8
	goto a
bq:
	kA = m.Env.PyObject_SetItem(m, b, d6, W)
	a = m.M
	d7 = kA
	goto br
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eb = 84
	aB = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	kC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	kD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	kE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[102])))
	B = Fn937(m, aB+623136, kB, kC, kD, kE)
	a = m.M
	if B == 0 {
		g = b
		h = eb
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = m.G9
	kI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[103])))
	if kG != kH {
		goto bt
	}
	kJ = m.Env.PyDict_SetItem(m, b, ec, B)
	a = m.M
	ed = kJ
bu:
	ee = 0
	if ed < ee {
		f = b
		c = eb
		d = B
		e = ee
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	eh = 86
	aC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	kM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	kN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[39])))
	kO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105])))
	C = Fn937(m, aC+623152, kL, kM, kN, kO)
	a = m.M
	if C == 0 {
		g = b
		h = eh
		goto b
	}
	kP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = m.G9
	kS = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[106])))
	if kQ != kR {
		goto bv
	}
	kT = m.Env.PyDict_SetItem(m, b, ei, C)
	a = m.M
	ej = kT
bw:
	ek = 0
	if ej < ek {
		f = b
		c = eh
		d = C
		e = ek
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	en = 93
	aD = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	kW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57])))
	kX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[39])))
	kY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	D = Fn937(m, aD+623168, kV, kW, kX, kY)
	a = m.M
	if D == 0 {
		g = b
		h = en
		goto b
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k1 = m.G9
	k2 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[109])))
	if k0 != k1 {
		goto bx
	}
	k3 = m.Env.PyDict_SetItem(m, b, eo, D)
	a = m.M
	ep = k3
by:
	eq = 0
	if ep < eq {
		f = b
		c = en
		d = D
		e = eq
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[109])))
	et = m.Env.PyObject_GetItem(m, b, k6)
	a = m.M
	if et != 0 {
		X = et
		goto N
	}
	k7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[109])))
	eu = Fn938(m, k8)
	a = m.M
	if eu != 0 {
		X = eu
		goto N
	}
	g = b
	h = 95
	goto b
bt:
	kK = m.Env.PyObject_SetItem(m, b, ec, B)
	a = m.M
	ed = kK
	goto bu
bv:
	kU = m.Env.PyObject_SetItem(m, b, ei, C)
	a = m.M
	ej = kU
	goto bw
bx:
	k4 = m.Env.PyObject_SetItem(m, b, eo, D)
	a = m.M
	ep = k4
	goto by
N:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	la = m.G9
	lb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[110])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, b, ev, X)
	a = m.M
	ew = lc
bA:
	ex = 0
	if ex <= ew {
		goto bB
	}
	f = b
	c = 95
	d = X
	e = ex
	goto a
bz:
	ld = m.Env.PyObject_SetItem(m, b, ev, X)
	a = m.M
	ew = ld
	goto bA
bB:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eA = 97
	aE = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[111])))
	lf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	lg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
	lh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[112])))
	E = Fn937(m, aE+623184, le, lf, lg, lh)
	a = m.M
	if E == 0 {
		g = b
		h = eA
		goto b
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lk = m.G9
	ll = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[113])))
	if lj != lk {
		goto bC
	}
	lm = m.Env.PyDict_SetItem(m, b, eB, E)
	a = m.M
	eC = lm
bD:
	eD = 0
	if eC < eD {
		f = b
		c = eA
		d = E
		e = eD
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	eG = 99
	aF = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[114])))
	lp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57])))
	lq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	lr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	F = Fn937(m, aF+623200, lo, lp, lq, lr)
	a = m.M
	if F == 0 {
		g = b
		h = eG
		goto b
	}
	ls = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lu = m.G9
	lv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[116])))
	if lt != lu {
		goto bE
	}
	lw = m.Env.PyDict_SetItem(m, b, eH, F)
	a = m.M
	eI = lw
bF:
	eJ = 0
	if eI < eJ {
		f = b
		c = eG
		d = F
		e = eJ
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto Q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	eM = 103
	aG = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	lz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[57])))
	lA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[39])))
	lB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	G = Fn937(m, aG+623216, ly, lz, lA, lB)
	a = m.M
	if G == 0 {
		g = b
		h = eM
		goto b
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[119])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, eN, G)
	a = m.M
	eO = lG
bH:
	eP = 0
	if eO < eP {
		f = b
		c = eM
		d = G
		e = eP
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[119])))
	eS = m.Env.PyObject_GetItem(m, b, lJ)
	a = m.M
	if eS != 0 {
		Y = eS
		goto S
	}
	lK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[119])))
	eT = Fn938(m, lL)
	a = m.M
	if eT != 0 {
		Y = eT
		goto S
	}
	g = b
	h = 105
	goto b
bC:
	ln = m.Env.PyObject_SetItem(m, b, eB, E)
	a = m.M
	eC = ln
	goto bD
bE:
	lx = m.Env.PyObject_SetItem(m, b, eH, F)
	a = m.M
	eI = lx
	goto bF
bG:
	lH = m.Env.PyObject_SetItem(m, b, eN, G)
	a = m.M
	eO = lH
	goto bH
S:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = m.G9
	lO = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[120])))
	if lM != lN {
		goto bI
	}
	lP = m.Env.PyDict_SetItem(m, b, eU, Y)
	a = m.M
	eV = lP
bJ:
	eW = 0
	if eW <= eV {
		goto bK
	}
	f = b
	c = 105
	d = Y
	e = eW
	goto a
bI:
	lQ = m.Env.PyObject_SetItem(m, b, eU, Y)
	a = m.M
	eV = lQ
	goto bJ
bK:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	eZ = 107
	aH = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[121])))
	lS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57])))
	lT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[39])))
	lU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	H = Fn937(m, aH+623232, lR, lS, lT, lU)
	a = m.M
	if H == 0 {
		g = b
		h = eZ
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[123])))
	if lW != lX {
		goto bL
	}
	lZ = m.Env.PyDict_SetItem(m, b, e0, H)
	a = m.M
	e1 = lZ
bM:
	e2 = 0
	if e1 < e2 {
		f = b
		c = eZ
		d = H
		e = e2
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	e5 = 110
	aI = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[124])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125])))
	I = Fn937(m, aI+623248, l2, l3, l4, l5)
	a = m.M
	if I == 0 {
		g = b
		h = e5
		goto b
	}
	l6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l8 = m.G9
	l9 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[126])))
	if l7 != l8 {
		goto bN
	}
	ma = m.Env.PyDict_SetItem(m, b, e6, I)
	a = m.M
	e7 = ma
bO:
	e8 = 0
	if e7 < e8 {
		f = b
		c = e5
		d = I
		e = e8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto V
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[126])))
	fb = m.Env.PyObject_GetItem(m, b, md)
	a = m.M
	if fb != 0 {
		Z = fb
		goto W
	}
	me = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[126])))
	fc = Fn938(m, mf)
	a = m.M
	if fc != 0 {
		Z = fc
		goto W
	}
	g = b
	h = 112
	goto b
bL:
	l1 = m.Env.PyObject_SetItem(m, b, e0, H)
	a = m.M
	e1 = l1
	goto bM
bN:
	mb = m.Env.PyObject_SetItem(m, b, e6, I)
	a = m.M
	e7 = mb
	goto bO
W:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mh = m.G9
	mi = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[127])))
	if mg != mh {
		goto bP
	}
	mj = m.Env.PyDict_SetItem(m, b, fd, Z)
	a = m.M
	fe = mj
bQ:
	ff = 0
	if ff <= fe {
		goto bR
	}
	f = b
	c = 112
	d = Z
	e = ff
	goto a
bP:
	mk = m.Env.PyObject_SetItem(m, b, fd, Z)
	a = m.M
	fe = mk
	goto bQ
bR:
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	fi = 114
	aJ = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[128])))
	mm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57])))
	mn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	J = Fn937(m, aJ+623264, ml, mm, mn, mo)
	a = m.M
	if J == 0 {
		g = b
		h = fi
		goto b
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mr = m.G9
	ms = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[130])))
	if mq != mr {
		goto bS
	}
	mt = m.Env.PyDict_SetItem(m, b, fj, J)
	a = m.M
	fk = mt
bT:
	fl = 0
	if fk < fl {
		f = b
		c = fi
		d = J
		e = fl
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	fo = 117
	aK = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[131])))
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	mx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	my = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	K = Fn937(m, aK+623280, mv, mw, mx, my)
	a = m.M
	if K == 0 {
		g = b
		h = fo
		goto b
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G9
	mC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[133])))
	if mA != mB {
		goto bU
	}
	mD = m.Env.PyDict_SetItem(m, b, fp, K)
	a = m.M
	fq = mD
bV:
	fr = 0
	if fq < fr {
		f = b
		c = fo
		d = K
		e = fr
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fu = 122
	aL = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	mG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[57])))
	mH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[39])))
	mI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135])))
	L = Fn937(m, aL+623296, mF, mG, mH, mI)
	a = m.M
	if L == 0 {
		g = b
		h = fu
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mL = m.G9
	mM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[136])))
	if mK != mL {
		goto bW
	}
	mN = m.Env.PyDict_SetItem(m, b, fv, L)
	a = m.M
	fw = mN
bX:
	fx = 0
	if fw < fx {
		f = b
		c = fu
		d = L
		e = fx
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fy {
		goto aa
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fz
	if fz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[136])))
	fA = m.Env.PyObject_GetItem(m, b, mQ)
	a = m.M
	if fA != 0 {
		aa = fA
		goto ab
	}
	mR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[136])))
	fB = Fn938(m, mS)
	a = m.M
	if fB != 0 {
		aa = fB
		goto ab
	}
	g = b
	h = 126
	goto b
bS:
	mu = m.Env.PyObject_SetItem(m, b, fj, J)
	a = m.M
	fk = mu
	goto bT
bU:
	mE = m.Env.PyObject_SetItem(m, b, fp, K)
	a = m.M
	fq = mE
	goto bV
bW:
	mO = m.Env.PyObject_SetItem(m, b, fv, L)
	a = m.M
	fw = mO
	goto bX
ab:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = m.G9
	mV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[137])))
	if mT != mU {
		goto bY
	}
	mW = m.Env.PyDict_SetItem(m, b, fC, aa)
	a = m.M
	fD = mW
bZ:
	fE = 0
	if fE <= fD {
		goto b0
	}
	f = b
	c = 126
	d = aa
	e = fE
	goto a
bY:
	mX = m.Env.PyObject_SetItem(m, b, fC, aa)
	a = m.M
	fD = mX
	goto bZ
b0:
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto ac
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	fH = 128
	aM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[138])))
	mZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[57])))
	m0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
	m1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[139])))
	N = Fn937(m, aM+623312, mY, mZ, m0, m1)
	a = m.M
	if N == 0 {
		g = b
		h = fH
		goto b
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m4 = m.G9
	m5 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[140])))
	if m3 != m4 {
		goto b1
	}
	m6 = m.Env.PyDict_SetItem(m, b, fI, N)
	a = m.M
	fJ = m6
b2:
	fK = 0
	if fJ < fK {
		f = b
		c = fH
		d = N
		e = fK
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	fN = 130
	aN = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
	m9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57])))
	na = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	nb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142])))
	O = Fn937(m, aN+623328, m8, m9, na, nb)
	a = m.M
	if O == 0 {
		g = b
		h = fN
		goto b
	}
	nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ne = m.G9
	nf = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[143])))
	if nd != ne {
		goto b3
	}
	ng = m.Env.PyDict_SetItem(m, b, fO, O)
	a = m.M
	fP = ng
b4:
	fQ = 0
	if fP < fQ {
		f = b
		c = fN
		d = O
		e = fQ
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fT = 137
	aO = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	nj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[57])))
	nk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	nl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[145])))
	P = Fn937(m, aO+623344, ni, nj, nk, nl)
	a = m.M
	if P == 0 {
		g = b
		h = fT
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = m.G9
	np = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[146])))
	if nn != no {
		goto b5
	}
	nq = m.Env.PyDict_SetItem(m, b, fU, P)
	a = m.M
	fV = nq
b6:
	fW = 0
	if fV < fW {
		f = b
		c = fT
		d = P
		e = fW
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[146])))
	fZ = m.Env.PyObject_GetItem(m, b, nt)
	a = m.M
	if fZ != 0 {
		ab = fZ
		goto ag
	}
	nu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[146])))
	f0 = Fn938(m, nv)
	a = m.M
	if f0 != 0 {
		ab = f0
		goto ag
	}
	g = b
	h = 139
	goto b
b1:
	m7 = m.Env.PyObject_SetItem(m, b, fI, N)
	a = m.M
	fJ = m7
	goto b2
b3:
	nh = m.Env.PyObject_SetItem(m, b, fO, O)
	a = m.M
	fP = nh
	goto b4
b5:
	nr = m.Env.PyObject_SetItem(m, b, fU, P)
	a = m.M
	fV = nr
	goto b6
ag:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[147])))
	if nw != nx {
		goto b7
	}
	nz = m.Env.PyDict_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nz
b8:
	f3 = 0
	if f3 <= f2 {
		goto b9
	}
	f = b
	c = 139
	d = ab
	e = f3
	goto a
b7:
	nA = m.Env.PyObject_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nA
	goto b8
b9:
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	f6 = 141
	aP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[148])))
	nC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[57])))
	nD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	nE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[149])))
	Q = Fn937(m, aP+623360, nB, nC, nD, nE)
	a = m.M
	if Q == 0 {
		g = b
		h = f6
		goto b
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nH = m.G9
	nI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[150])))
	if nG != nH {
		goto ca
	}
	nJ = m.Env.PyDict_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nJ
cb:
	f9 = 0
	if f8 < f9 {
		f = b
		c = f6
		d = Q
		e = f9
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ga {
		goto ai
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gb
	if gb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	gc = 144
	aQ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[151])))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	nO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[152])))
	R = Fn937(m, aQ+623376, nL, nM, nN, nO)
	a = m.M
	if R == 0 {
		g = b
		h = gc
		goto b
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	nS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[153])))
	if nQ != nR {
		goto cc
	}
	nT = m.Env.PyDict_SetItem(m, b, gd, R)
	a = m.M
	ge = nT
cd:
	gf = 0
	if ge < gf {
		f = b
		c = gc
		d = R
		e = gf
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	bs = 147
	gi = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[53])))
	ai = Fn938(m, nW)
	a = m.M
	if ai != 0 {
		goto ce
	}
	f = b
	c = bs
	d = 0
	e = gi
	goto a
ca:
	nK = m.Env.PyObject_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nK
	goto cb
cc:
	nU = m.Env.PyObject_SetItem(m, b, gd, R)
	a = m.M
	ge = nU
	goto cd
ce:
	ac = Fn939(m, ai)
	a = m.M
	if ac == 0 {
		f = b
		c = bs
		d = ai
		e = gi
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nY = m.G9
	nZ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[154])))
	if nX != nY {
		goto cf
	}
	n0 = m.Env.PyDict_SetItem(m, b, gl, ac)
	a = m.M
	gm = n0
cg:
	gn = 0
	if gn <= gm {
		goto ch
	}
	f = b
	c = bs
	d = gn
	e = ac
	goto a
cf:
	n1 = m.Env.PyObject_SetItem(m, b, gl, ac)
	a = m.M
	gm = n1
	goto cg
ch:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	gr = 11
	gs = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[55])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[42])))
	ad = Fn940(m, n2, n3, b)
	a = m.M
	if ad == 0 {
		g = b
		h = gr
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gt = 0
	gu = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[39])))
	n6 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[55])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, ad)
	a = m.M
	if n7 < gt {
		f = b
		c = gr
		d = gt
		e = ad
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gx {
		goto an
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	if gy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
an:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	gz = 0
	gA = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[39])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[155])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aj)
	a = m.M
	if !(gz <= oa) {
		a0 = aj
		a1 = 1
		a2 = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto e
as:
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		goto e
	}
	oj = m.G1
	ok = m.G3
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+14010)
	a = m.M
	goto e
au:
	gS = 0
	goto av
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j3
	nB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 68868
	kq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bv
	}
	eZ = aT + 5792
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
	e1 = aT + 24710
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e1
	kr = m.G10
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, aT+98279, b)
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
	Fn5725(m, fc+68861, 70, fc+2436)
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
	Fn5725(m, jz+68861, aM, jz+2436)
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
	e = Fn5724(m, bo, fj, fk)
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
	fe = Fn5731(m, dh)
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
	ko = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[160])))
	dh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[161])))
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
	j5 = Fn5771(m, l3, l1+l2<<2, b+128, b+80, l2, c4, j4+68868)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + 68868
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU + 98896
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bU+98279, b+48)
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
	eZ = aT + 6863
	goto bw
bx:
	e0 = 1
	goto by
bz:
	e1 = aT + 98896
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
	kz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[160])))
	dk = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[162])))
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
	lH = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[160])))
	dy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[162])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[160])))
	dC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[163])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[164])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[160])))
	dn = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[162])))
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
	dl = Fn5731(m, dk)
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
	do = Fn5731(m, dn)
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
	nj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[160])))
	dX = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[163])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[164])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[160])))
	dM = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[163])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[165])))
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
	kP = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[160])))
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[161])))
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
	g = Fn5724(m, bt, fN, fO)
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
	fI = Fn5731(m, dr)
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
	ld = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[160])))
	du = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[162])))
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
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[166])))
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
	fX = Fn5786(m, ca, k1)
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
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[167])))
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
	bw = Fn5724(m, la, b+132, -2147483647)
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
	Fn5774(m, bw, f4)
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
	dv = Fn5731(m, du)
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
	lB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[169])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[170])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[171])))
	gR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gR {
		gS = dB
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gR + 1
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[171])))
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
	dz = Fn5731(m, dy)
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
	gY = Fn5731(m, dC)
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
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[172])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[173])))
	d = Fn5715(m, l8)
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
	mh = Fn5790(m, f)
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[166])))
	ml = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	mm = m.G17
	if ml == mm {
		L = ci
		goto dh
	}
	hn = Fn5786(m, ci, mk)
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
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[166])))
	mp = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	mq = m.G17
	if mp == mq {
		ae = cj
		goto di
	}
	hq = Fn5786(m, cj, mo)
	a = m.M
	if hq == 0 {
		goto a2
	}
	ae = hq
di:
	dG = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[176])))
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
	a4 = Fn5791(m, b+128, 5, mu+mv+109, hs<<(uint(ht)%32)>>(uint(hu)%32)+int32(uint32(hs)>>(uint(hv)%32))&hw|(hr<<(uint(ht)%32)>>(uint(hu)%32)+int32(uint32(hr)>>(uint(hv)%32))&hw))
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
	my = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = my
	aq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[178])))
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[179])))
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
	mF = Fn5790(m, f)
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[166])))
	mJ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mK = m.G17
	if mJ == mK {
		N = cm
		goto bg
	}
	hR = Fn5786(m, cm, mI)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[166])))
	mN = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	mO = m.G17
	if mN == mO {
		af = cn
		goto dn
	}
	hU = Fn5786(m, cn, mM)
	a = m.M
	if hU == 0 {
		goto a3
	}
	af = hU
dn:
	dK = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[180])))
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
	a5 = Fn5791(m, b+128, 5, mS+mT+111, hW<<(uint(hX)%32)>>(uint(hY)%32)+int32(uint32(hW)>>(uint(hZ)%32))&h0|(hV<<(uint(hX)%32)>>(uint(hY)%32)+int32(uint32(hV)>>(uint(hZ)%32))&h0))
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
	mU = m.G86
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mV
	h5 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mW
	as = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[178])))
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[179])))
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
	it = Fn5731(m, dM)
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
	nf = m.Env.PyErr_Format(m, ne, nc+67404, b+32)
	a = m.M
	goto as
du:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[181])))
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
	a8 = Fn5787(m, a7, g, iF)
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
	iU = Fn5731(m, dX)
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
	au = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[182])))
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
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hW, b, bP, hX, aN, cQ, bQ, cR, bR, cS, bS, cT, bT, cU, bU, hY int32
	var hZ, bV, cV, bW, cW, bX, cX, bY, cY, aO, h0, h1, h2, bZ, h3, h4 int32
	var cZ, c0, b0, c1, b1, h5, c2, c3, b2, U, V, h6, h7, h8, h9, c4 int32
	var c5, aP, s, l, y, n, c6, ia, W, ib, b3, F, ic, c7, aj, c8 int32
	var aQ, c9, id, b4, X, O, ie, da, ig, db, ih, ii, G, dc, dd, ak int32
	var de, df, dg, dh, di, ij, ik, il, im, al, b5, dj, dk, Y, dl, z int32
	var am, in, dm, dn, b6, do, an, dp, b7, io, ip, iq, ir, is, dq, it int32
	var iu, iv, aR, dr, ds, dt, iw, du, ix, iy, iz, dv, iA, iB, aS, aT int32
	var dw, dx, dy, dz, ao, dA, Z, dB, dC, b8, dD, dE, dF, dG, iC, iD int32
	var dH, iE, dI, iF, c, A, iG, b9, H, iH, dJ, ap, dK, aU, dL, iI int32
	var P, f, h, iJ, dM, iK, dN, iL, iM, r, dO, iN, iO, aV, dP, ca int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, cb, iP int32
	var iQ, iR, iS, aq, cc, d4, d5, aa, d6, B, ar, iT, aW, aX, iU, aY int32
	var Q, I, iV, d7, iW, iX, iY, iZ, i0, cd, d8, ce, d9, i1, ea, cf int32
	var eb, i2, i3, cg, i4, ch, aZ, i5, R, J, i6, ec, i7, i8, i9, ja int32
	var jb, ci, ed, cj, ee, jc, ef, ck, eg, jd, je, cl, jf, cm, eh, jg int32
	var K, t, jh, ei, ji, jj, jk, jl, jm, ej, cn, ek, co, cp, el, em int32
	var cq, en, jn, as, eo, jo, cr, ep, g, eq, jp, jq, jr, cs, js, jt int32
	var er, ju, ct, es, et, cu, eu, ev, ew, jv, cv, ex, jw, ey, ez, cw int32
	var eA, at, eB, cx, eC, eD, jx, eE, jy, eF, a0, eG, eH, jz, jA, jB int32
	var jC, jD, jE, eI, d, eJ, jF, jG, eK, jH, cy, eL, eM, cz, eN, eO int32
	var eP, jI, cA, a1, cB, eQ, cC, eR, jJ, eS, cD, eT, jK, au, eU, eV int32
	var jL, eW, jM, eX, jN, jO, eY, jP, eZ, jQ, cE, e0, e1, cF, e2, e3 int32
	var e4, e5, a2, jR, ab, jS, a3, e6, e7, e8, e9, fa, fb, cG, S, av int32
	var fc, C, cH, jT, fd, fe, cI, ff, aw, fg, cJ, jU, fh, ac, ad, cK int32
	var fi, fj, fk, a4, fl, fm, fn, fo, fp, fq, ae, a5, a6, jV, jW, a7 int32
	var fr, fs, ft, fu, a8, a9, ba, bb, bc, bd, fv, fw, ax, ay, az, aA int32
	var aB, aC, aD, af, L, fx, be, fy, fz, fA, fB, fC, fD, bf, fE, jX int32
	var fF, fG, jY, fH, jZ, fI, D, fJ, j0, j1, T, fK, cL, fL, fM, cM int32
	var fN, fO, fP, cN, fQ, fR, fS, fT, e, o, fU, fV, bg, fW, fX, fY int32
	var fZ, f0, f1, f2, u, v, bh, j2, f3, j3, f4, j4, j5, p, f5, f6 int32
	var j6, j7, aE, f7, cO, f8, f9, ga, gb, gc, gd, ge, bi, gf, gg, gh int32
	var gi, gj, gk, gl, ag, bj, bk, j8, j9, bl, gm, gn, gp, gq, gr, gs int32
	var ah, gt, bm, gu, gv, gw, gx, gy, gz, bn, gA, gB, gC, bo, gD, gE int32
	var gF, bp, gG, gH, bq, gI, w, x, br, ka, gJ, kb, gK, kc, kd, q int32
	var gL, gM, ke, kf, aF, gN, cP, gO, gP, gQ, gR, gS, gT, gU, bs, gV int32
	var gW, gX, gY, gZ, g0, g1, ai, bt, bu, kg, kh, bv, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, bw, ha, hb, hc, hd, he, hf, bx, hg, hh, hi, by int32
	var hj, hk, hl, bz, bA, hm, hn, aG, bB, aH, ho, bC, hp, hq, hr, hs int32
	var ht, hu, i, j, bD, hv, hw, aI, aJ, bE, hx, hy, bF, hz, hA, hB int32
	var E, N, k, hC, hD, bG, hE, hF, bH, hG, hH, bI, hI, hJ, bJ, hK int32
	var hL, aK, bK, ki, kj, kk, bL, hM, hN, bM, hO, hP, bN, hQ, hR, bO int32
	var hS, hT, hU, aL, aM int32
	var hV, kl, km int64
	_, _, _, _, _, _, _ = h2, is, jS, jW, j9, kh, kk
	hW = m.G0
	b = hW - 176
	m.G0 = b
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hV
	bP = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hX
	kl = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = km
	if l3 == 0 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto h
	}
	if aN == 0 {
		goto aB
	}
	cQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto bj
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto bk
	default:
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 24710
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, aO+98279, b+16)
	a = m.M
i:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto v
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hO {
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hP
	if hP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
v:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		goto w
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hQ {
		goto w
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hR
	if hR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
w:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO == 0 {
		goto x
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hS {
		goto x
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hT
	if hT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
x:
	hU = m.G1
	Fn6817(m, hU+78270, 207, hU+2180)
	a = m.M
	aL = 0
	aM = b
j:
	m.G0 = aM + 176
	return aL
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL == 0 {
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hM {
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hN
	if hN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 24710
	ki = m.G10
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, bK+98279, b+48)
	a = m.M
	goto h
bm:
	aK = V + 2
	goto c
bn:
	aK = V + 3
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c6 + 1
bo:
	ia = m.G5
	if s != ia {
		goto bp
	}
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(W)+92))
	b3 = ib
bq:
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	if F == 0 {
		goto br
	}
	ic = m.G5
	if F != ic {
		goto bs
	}
br:
	c7 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if c7 != 0 {
		b3 = c7
		goto bq
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	b4 = aj
	X = aj
	O = aj
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	ie = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[186])))
	ig = *(*int32)(unsafe.Add(a, uint32(l)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if db == 0 {
		goto bu
	}
	ih = m.T0[db].(func(*base.Module, int32, int32) int32)(m, l, da)
	a = m.M
	G = ih
bv:
	if G == 0 {
		goto aF
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if dd == 0 {
		goto bw
	}
	ak = m.T0[dd].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if ak != 0 {
		goto bx
	}
	Fn7117(m)
	a = m.M
aF:
	Fn6772(m, G)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dq
	it = m.G22
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = Fn7118(m, W, iu)
	a = m.M
	if iv != 0 {
		goto by
	}
	aH = 210
bz:
	ho = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = b4
	if bC == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hr {
		goto z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hs
	if hs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if O == 0 {
		i = y
		j = aH
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ht {
		i = y
		j = aH
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hu
	if hu != 0 {
		i = y
		j = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = y
	j = aH
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bD == 0 {
		aI = i
		aJ = j
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hv {
		aI = i
		aJ = j
		goto l
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hw
	if hw != 0 {
		aI = i
		aJ = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aI = i
	aJ = j
l:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bE == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	hB = m.G1
	Fn6817(m, hB+78270, aJ, hB+2180)
	a = m.M
	E = 0
	N = aI
	k = b
d:
	hC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hC {
		goto aG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hD
	if hD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if bG == 0 {
		goto C
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hE {
		goto C
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hF
	if hF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if bH == 0 {
		goto D
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hG {
		goto D
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hH
	if hH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if bI == 0 {
		goto E
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hI {
		goto E
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hJ
	if hJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if bJ == 0 {
		aL = E
		aM = k
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hK {
		aL = E
		aM = k
		goto j
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hL
	if hL != 0 {
		aL = E
		aM = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aL = E
	aM = k
	goto j
aH:
	cZ = 0
	c0 = (cZ - l2) & 3
	if c0 == cZ {
		b2 = l2
		goto bA
	}
	b0 = b + 112 + l2<<2
	c1 = c0
	b1 = l2
bB:
	h5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if h5 == 0 {
		aK = b1
		goto c
	}
	c2 = b1 + 1
	c3 = c1 + -1
	if c3 != 0 {
		b0 = b0 + 4
		c1 = c3
		b1 = c2
		goto bB
	}
	b2 = c2
bA:
	if uint32(l2+-1) < 3 {
		goto k
	}
	U = b + 112 + b2<<2
	V = b2
bC:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if h6 == 0 {
		aK = V
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if h7 != 0 {
		goto bD
	}
	aK = V + 1
	goto c
bj:
	bZ = 0
	h3 = m.G1
	h4 = Fn7073(m, l3, cQ, b+80, bZ, b+112, l2, aN, h3+78436, bZ)
	a = m.M
	if h4 < bZ {
		goto h
	}
	goto aH
aB:
	if l2 != 4 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cV + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cX {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cX + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cY + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	goto k
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = 0
	hY = m.G1
	hZ = Fn7073(m, l3, cQ, b+80, bU, b+112, l2, aN, hY+78436, bU)
	a = m.M
	if hZ < bU {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto aH
aD:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	goto aC
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cS + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	goto aD
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cR + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	goto aE
bD:
	h8 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if h8 == 0 {
		goto bm
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if h9 == 0 {
		goto bn
	}
	c4 = 4
	c5 = V + c4
	if c5 != c4 {
		U = U + 16
		V = c5
		goto bC
	}
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	Fn7085(m, Y, b+152, b+148, b+144)
	a = m.M
	ka = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[186])))
	kb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gK == 0 {
		goto bM
	}
	kc = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, l, gJ)
	a = m.M
	q = kc
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	if q == 0 {
		goto aJ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gL {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gL + 1
bO:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gM
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aF = m.Env.PyObject_VectorcallMethod(m, kf, b+80, int32(-2147483647), gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if gN < 1073741824 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
F:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gR
	if aF == gR {
		goto aJ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gS {
		goto aK
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT
	if gT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = br
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gV
	if bs == gV {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if x == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if w == 0 {
		goto I
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g0 {
		goto I
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g1
	if g1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu == 0 {
		goto aL
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if kg == ai {
		goto aL
	}
	kh = m.Env.PyException_SetTraceback(m, bu, ai)
	a = m.M
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = bu
	if bv == 0 {
		goto J
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g2 {
		goto J
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g3
	if g3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	if bt == 0 {
		goto K
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g4 {
		goto K
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g5
	if g5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
K:
	if ai == 0 {
		goto L
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g6 {
		goto L
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g7
	if g7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g8
	aG = 215
m:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	aH = aG
	goto bz
n:
	gI = 0
	w = gI
	x = gI
	br = am
	goto aI
bp:
	iz = m.G5
	if y != iz {
		c = y
		goto aM
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dv + 1
bQ:
	iA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iB = m.G43
	if iA == iB {
		goto bR
	}
	ao = s
	dA = b + 84
	Z = 0
	dB = -2147483648
bS:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	b8 = Fn6815(m, ao, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	if Z == dC {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto aN
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iC = m.G5
	if b8 != 0 {
		goto bT
	}
	aI = iC
	aJ = 222
	goto l
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c8 + 1
bU:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c9 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c9 + 1
bV:
	id = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	b4 = F
	X = aQ
	O = id
	goto bt
bu:
	ii = m.Env.PyObject_GetAttr(m, l, da)
	a = m.M
	G = ii
	goto bv
bw:
	io = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = io
	ip = m.G1
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+30277, b)
	a = m.M
	goto aF
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto aO
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto aP
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ik
	il = m.G6
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	al = Fn6815(m, im, b+84, -2147483647)
	a = m.M
	if al == di {
		goto N
	}
	b5 = 0
	Fn6850(m, al, b5, b5, b5)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto N
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	z = *(*int32)(unsafe.Add(a, uint32(dl)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(dl))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	if z == am {
		goto bW
	}
	in = m.G5
	if z != in {
		goto bX
	}
bW:
	if z == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto n
bX:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	do = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < do {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = do + 1
bY:
	an = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if an != 0 {
		goto bZ
	}
	b7 = 0
aQ:
	w = b7
	x = b6
	br = z
	goto aI
bZ:
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dp {
		b7 = an
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dp + 1
	b7 = an
	goto aQ
by:
	aR = *(*int32)(unsafe.Add(a, uint32(W)+88))
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = dr
	if aR == dr {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	iw = m.G30
	du = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < du {
		goto b0
	}
	ix = m.G30
	*(*int32)(unsafe.Add(a, uint32(ix))) = du + 1
b0:
	Fn7097(m, W, X, b4, O)
	a = m.M
	iy = m.G30
	E = iy
	N = y
	k = b
	goto d
aM:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(A)+92))
	b9 = iG
b1:
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	if H == 0 {
		goto b2
	}
	iH = m.G5
	if H != iH {
		goto b3
	}
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dJ != 0 {
		b9 = dJ
		goto b1
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	P = ap
	f = ap
	h = ap
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	iJ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[186])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dN == 0 {
		goto b5
	}
	iL = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, l, dM)
	a = m.M
	r = iL
b6:
	if r == 0 {
		goto aR
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	aV = m.Env.PyObject_VectorcallMethod(m, iO, b+80, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto P
	}
	ca = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dR = ca
b9:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if aV == 0 {
		goto aR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dT {
		goto aS
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU
	if dU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aS:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if h == dV {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto Q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	if P == dY {
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	if f == d1 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iQ
	iR = m.G6
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	aq = Fn6815(m, iS, b+84, -2147483647)
	a = m.M
	if aq == cb {
		goto T
	}
	cc = 0
	Fn6850(m, aq, cc, cc, cc)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto T
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	B = *(*int32)(unsafe.Add(a, uint32(d6)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	if B == ar {
		goto ca
	}
	iT = m.G5
	if B != iT {
		goto cb
	}
ca:
	if B != 0 {
		goto cc
	}
U:
	f2 = 0
	u = f2
	v = f2
	bh = ar
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	Fn7085(m, aa, b+172, b+168, b+164)
	a = m.M
	j2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[186])))
	j3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if f4 == 0 {
		goto ce
	}
	j4 = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l, f3)
	a = m.M
	p = j4
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	if p == 0 {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f5 + 1
cg:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aE = m.Env.PyObject_VectorcallMethod(m, j7, b+80, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if f7 < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
V:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gb
	if aE == gb {
		goto aT
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bh
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	if bi == gf {
		goto W
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gg {
		goto W
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gh
	if gh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gi {
		goto X
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gj
	if gj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if u == 0 {
		goto Y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gk {
		goto Y
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gl
	if gl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bk == 0 {
		goto aV
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if j8 == ag {
		goto aV
	}
	j9 = m.Env.PyException_SetTraceback(m, bk, ag)
	a = m.M
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = bk
	if bl == 0 {
		goto Z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gm {
		goto Z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gn
	if gn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Z:
	if bj == 0 {
		goto aa
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		goto aa
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gq
	if gq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aa:
	if ag == 0 {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	i = c
	j = 260
	goto b
bR:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dw {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dw + 1
ci:
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dx + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto aW
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	ao = aT
	dA = b + 80
	Z = aS
	dB = 1
	goto bS
bT:
	iD = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < dH {
		goto aX
	}
	iE = m.G5
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = dI
	if dI != 0 {
		goto aX
	}
	iF = m.G5
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = b8
	goto aM
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dK + 1
ck:
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dL + 1
cl:
	iI = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	P = H
	f = iI
	h = aU
	goto b4
b5:
	iM = m.Env.PyObject_GetAttr(m, l, dM)
	a = m.M
	r = iM
	goto b6
a:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = P
	if bg == fU {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fW {
		goto ac
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fX
	if fX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ac:
	if h == 0 {
		goto ad
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto ad
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	if f == 0 {
		E = e
		N = c
		k = b
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f0 {
		E = e
		N = c
		k = b
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f1
	if f1 != 0 {
		E = e
		N = c
		k = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = e
	N = c
	k = b
	goto d
o:
	fI = m.G1
	Fn6817(m, fI+78270, 224, fI+2180)
	a = m.M
	Fn7085(m, A, b+156, b+128, b+160)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fJ + 1
cm:
	j0 = m.G31
	j1 = m.G30
	if D == c {
		goto cn
	}
	T = j0
co:
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fK + 1
cp:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fN {
		goto aZ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fO
	if fO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(D)))
	if fP < 1073741824 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e = T
	o = b + 152
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fF = bf
cs:
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fG
	jY = m.G30
	fH = b + 132
	if fG != 0 {
		e = jY
		o = fH
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	jZ = m.G30
	e = jZ
	o = fH
	goto a
e:
	fx = *(*int32)(unsafe.Add(a, uint32(A)+92))
	be = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = P
	if be == 0 {
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if f == 0 {
		i = c
		j = L
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		i = c
		j = L
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		i = c
		j = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = L
	goto b
f:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = af
	*(*int32)(unsafe.Add(a, uint32(aD))) = af
	*(*int32)(unsafe.Add(a, uint32(aA))) = af
	*(*int32)(unsafe.Add(a, uint32(az))) = af
	*(*int32)(unsafe.Add(a, uint32(aB))) = af
	*(*int32)(unsafe.Add(a, uint32(ax))) = af
	L = ay
	goto e
p:
	eI = m.G1
	Fn6817(m, eI+78270, 224, eI+2180)
	a = m.M
	Fn7085(m, A, b+160, b+128, b+156)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
ct:
	if d != c {
		goto cu
	}
	jF = Fn7121(m, d, aP)
	a = m.M
	if jF != -1 {
		goto cv
	}
	S = 233
ag:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(av)+92))
	C = *(*int32)(unsafe.Add(a, uint32(fc)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(fc))) = cH
	if C == cH {
		goto cw
	}
	jT = m.G5
	if C != jT {
		goto cx
	}
cw:
	if C == 0 {
		goto ah
	}
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		goto ah
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fe
	if fe != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	fh = 0
	ac = fh
	ad = fh
	cK = cH
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	Fn7085(m, av, b+152, b+148, b+144)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	fk = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cK
	if a4 == 0 {
		goto ai
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	if ad == 0 {
		goto aj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if ac == 0 {
		goto ak
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fp {
		goto ak
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq
	if fq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 == 0 {
		goto a2
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if jV == ae {
		goto a2
	}
	jW = m.Env.PyException_SetTraceback(m, a6, ae)
	a = m.M
a2:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a6
	if a7 == 0 {
		goto al
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fs
	if fs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
al:
	if a5 == 0 {
		goto am
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ft {
		goto am
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu
	if fu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
am:
	a8 = b + 132
	a9 = b + 136
	ba = b + 140
	bb = b + 144
	bc = b + 148
	bd = b + 152
	if ae == 0 {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fv {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fw
	if fw != 0 {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ax = a8
	ay = S
	az = ba
	aA = bb
	aB = a9
	aC = bc
	aD = bd
	goto f
a3:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn7122(m, a0, b+144, b+148, b+152)
	a = m.M
	Fn7085(m, a0, b+132, b+136, b+140)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eG {
		goto a4
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eH
	if eH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7097(m, a0, jz, jA, jB)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn6845(m, a0, jC, jD, jE)
	a = m.M
	ax = b + 152
	ay = eF
	az = b + 144
	aA = b + 140
	aB = b + 148
	aC = b + 136
	aD = b + 132
	goto f
a5:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	jx = m.G30
	eE = b + 152
	if eD != 0 {
		e = jx
		o = eE
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	jy = m.G30
	e = jy
	o = eE
	goto a
cb:
	cw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eA + 1
cz:
	at = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if at != 0 {
		goto cA
	}
	cx = 0
a6:
	u = cx
	v = cw
	bh = B
	goto cd
cc:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto U
aR:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+88))
	iU = m.G22
	aY = 224
	if aX == aW {
		L = aY
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	I = *(*int32)(unsafe.Add(a, uint32(iU)))
	if Q == I {
		goto o
	}
	iV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iV)+84))
	if d7&67108864 == 0 {
		goto cB
	}
	iW = Fn7119(m, Q, I)
	a = m.M
	cg = iW
a7:
	if cg != 0 {
		goto o
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ch = i4
cC:
	if ch == 0 {
		L = aY
		goto e
	}
	aZ = ch
cD:
	i5 = m.G6
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i5)))
	if R == J {
		goto p
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if ec&67108864 == 0 {
		goto cE
	}
	i7 = Fn7119(m, R, J)
	a = m.M
	cl = i7
a8:
	if cl != 0 {
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cm = jf
cF:
	if cm == 0 {
		L = aY
		goto e
	}
	eh = cm
cG:
	jg = m.G71
	K = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	t = *(*int32)(unsafe.Add(a, uint32(jg)))
	if K == t {
		goto cH
	}
	jh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jh)+84))
	if ei&67108864 == 0 {
		goto cI
	}
	ji = Fn7119(m, K, t)
	a = m.M
	cr = ji
a9:
	if cr == 0 {
		L = aY
		goto e
	}
cH:
	ep = m.G1
	Fn6817(m, ep+78270, 224, ep+2180)
	a = m.M
	Fn7085(m, A, b+156, b+128, b+160)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eq + 1
cJ:
	if g == c {
		goto cK
	}
	jp = m.Env.PyThreadState_Get(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6845(m, jp, jq, g, jr)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cs
	eF = 256
	goto a3
b8:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto P
	}
	dR = dQ
	goto b9
cB:
	iX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+84))
	if -1 < iY {
		goto q
	}
	if -1 < d7 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if iZ&1073741824 == 0 {
		goto q
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if i0&64 == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if cd == 0 {
		goto cL
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if d8 < 1 {
		aZ = aX
		goto cD
	}
	ce = cd + 16
	d9 = d8
cM:
	i1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i1 == I {
		goto o
	}
	ea = d9 + -1
	if ea == 0 {
		ch = aX
		goto cC
	}
	ce = ce + 4
	d9 = ea
	goto cM
q:
	i3 = m.Env.PyErr_GivenExceptionMatches(m, Q, I)
	a = m.M
	cg = i3
	goto a7
cL:
	cf = Q
cN:
	if cf == 0 {
		goto cO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if eb == I {
		goto o
	}
	cf = eb
	goto cN
cO:
	i2 = m.G14
	cg = base.B2i32(I == i2)
	goto a7
cE:
	i8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+84))
	if -1 < i9 {
		goto r
	}
	if -1 < ec {
		goto r
	}
	ja = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if ja&1073741824 == 0 {
		goto r
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if jb&64 == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if ci == 0 {
		goto cP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if ed < 1 {
		eh = aZ
		goto cG
	}
	cj = ci + 16
	ee = ed
cQ:
	jc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jc == J {
		goto p
	}
	ef = ee + -1
	if ef == 0 {
		cm = aZ
		goto cF
	}
	cj = cj + 4
	ee = ef
	goto cQ
r:
	je = m.Env.PyErr_GivenExceptionMatches(m, R, J)
	a = m.M
	cl = je
	goto a8
cP:
	ck = R
cR:
	if ck == 0 {
		goto cS
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if eg == J {
		goto p
	}
	ck = eg
	goto cR
cS:
	jd = m.G14
	cl = base.B2i32(J == jd)
	goto a8
cI:
	jj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+84))
	if -1 < jk {
		goto s
	}
	if -1 < ei {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if jl&1073741824 == 0 {
		goto s
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if jm&64 == 0 {
		goto s
	}
	ej = 1
	if K == t {
		as = ej
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if cn == 0 {
		goto cT
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= ek {
		goto cU
	}
	eo = 0
cV:
	cr = eo
	goto a9
s:
	jo = m.Env.PyErr_GivenExceptionMatches(m, K, t)
	a = m.M
	cr = jo
	goto a9
g:
	eo = as
	goto cV
cT:
	cq = K
cW:
	if cq == 0 {
		goto cX
	}
	en = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if en != t {
		cq = en
		goto cW
	}
	as = ej
	goto g
cU:
	co = cn + 16
	cp = ek + -1
cY:
	el = *(*int32)(unsafe.Add(a, uint32(co)))
	em = base.B2i32(el == t)
	if el == t {
		as = em
		goto g
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto cY
	}
	as = em
	goto g
cX:
	jn = m.G14
	as = base.B2i32(t == jn)
	goto g
cK:
	js = Fn7121(m, g, aP)
	a = m.M
	if js == -1 {
		eF = 257
		goto a3
	}
	jt = m.G30
	er = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < er {
		goto cZ
	}
	ju = m.G30
	*(*int32)(unsafe.Add(a, uint32(ju))) = er + 1
cZ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+160))
	es = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < es {
		goto ba
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = et
	if et != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eu {
		goto bb
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ev
	if ev != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(ew < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
		jv = m.G30
		e = jv
		o = b + 152
		goto a
	}
	cv = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
		eC = cv
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	jw = m.G30
	if ex <= 1073741823 {
		eC = ex
		goto a5
	}
	e = jw
	o = b + 152
	goto a
cA:
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		cx = at
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eB + 1
	cx = at
	goto a6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	jU = m.G30
	e = jU
	o = b + 132
	goto a
cu:
	jI = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if cA == a1 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+172))
	if cB == 0 {
		goto c0
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if eQ < 1 {
		goto u
	}
	cC = cB + 16
	eR = eQ
c1:
	jJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if jJ == a1 {
		goto t
	}
	eS = eR + -1
	if eS == 0 {
		goto u
	}
	cC = cC + 4
	eR = eS
	goto c1
cv:
	jG = m.G30
	eK = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eK {
		goto c2
	}
	jH = m.G30
	*(*int32)(unsafe.Add(a, uint32(jH))) = eK + 1
c2:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eL {
		goto bd
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = eM
	if eM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eN {
		goto be
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eO
	if eO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto bc
	}
	bf = eP + -1
	goto a0
u:
	e5 = m.Env.PyThreadState_Get(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jR == ab {
		goto c3
	}
	jS = m.Env.PyException_SetTraceback(m, d, ab)
	a = m.M
c3:
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+88))
	*(*int32)(unsafe.Add(a, uint32(e5)+88)) = d
	if a3 == 0 {
		goto an
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto an
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	if a2 == 0 {
		goto ao
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e8 {
		goto ao
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9
	if e9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ao:
	if ab == 0 {
		goto ap
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto ap
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fb
	if fb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	S = 247
	goto ag
t:
	au = Fn7123(m, d)
	a = m.M
	if au != 0 {
		goto c4
	}
	S = 243
	goto ag
c0:
	cD = cA
c5:
	if cD == 0 {
		goto c6
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if eT != a1 {
		cD = eT
		goto c5
	}
	goto t
c6:
	jK = m.G14
	if a1 != jK {
		goto u
	}
	goto t
c4:
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		goto bf
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eV
	if eV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bf:
	if au != c {
		goto u
	}
	jL = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[191])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eX == 0 {
		goto c7
	}
	jN = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, aP)
	a = m.M
	eY = jN
c8:
	if 0 <= eY {
		goto c9
	}
	S = 245
	goto ag
c7:
	jO = m.Env.PyObject_SetAttr(m, c, eW, aP)
	a = m.M
	eY = jO
	goto c8
c9:
	jP = m.G30
	eZ = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < eZ {
		goto da
	}
	jQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(jQ))) = eZ + 1
da:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < e0 {
		goto bg
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = e1
	if e1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < e2 {
		goto bh
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = e3
	if e3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto bc
	}
	bf = e4 + -1
	goto a0
cx:
	cI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ff + 1
db:
	aw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aw != 0 {
		goto dc
	}
	cJ = 0
bi:
	ac = cJ
	ad = cI
	cK = C
	goto cy
dc:
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		cJ = aw
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg + 1
	cJ = aw
	goto bi
cr:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(d)))
	jX = m.G30
	if fE <= 1073741823 {
		fF = fE
		goto cs
	}
	e = jX
	o = b + 132
	goto a
cn:
	T = j1
	goto co
cq:
	cN = fP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fR = cN
de:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fS
	fT = b + 152
	if fS != 0 {
		e = T
		o = fT
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = T
	o = fT
	goto a
dd:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fQ <= 1073741823 {
		fR = fQ
		goto de
	}
	e = T
	o = b + 152
	goto a
ce:
	j5 = m.Env.PyObject_GetAttr(m, l, f3)
	a = m.M
	p = j5
	goto cf
aT:
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bh
	if bm == 0 {
		goto aq
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gu {
		goto aq
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gv
	if gv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if v == 0 {
		goto ar
	}
	gw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gw {
		goto ar
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gx
	if gx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gy {
		goto as
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gz
	if gz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == 0 {
		goto at
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gA {
		goto at
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gB
	if gB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gC
	bo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bo == gC {
		goto au
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == gF {
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
av:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	i = c
	j = 262
	goto b
ch:
	cO = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	f9 = cO
dg:
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ga
	if ga != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto V
df:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8
	goto dg
bM:
	kd = m.Env.PyObject_GetAttr(m, l, gJ)
	a = m.M
	q = kd
	goto bN
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = br
	if bw == 0 {
		goto aw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ha {
		goto aw
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hb
	if hb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aw:
	if x == 0 {
		goto ax
	}
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto ax
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if w == 0 {
		goto ay
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < he {
		goto ay
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hf
	if hf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == 0 {
		goto az
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hg {
		goto az
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hh
	if hh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hi
	by = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if by == hi {
		goto aA
	}
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hj {
		goto aA
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hk
	if hk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aA:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hl
	bz = 217
	bA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bA == hl {
		aG = bz
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hm {
		aG = bz
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hn
	if hn != 0 {
		aG = bz
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aG = bz
	goto m
bP:
	cP = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gP = cP
di:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto F
dh:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto F
	}
	gP = gO
	goto di
}
func Fn8365(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, c, gn, bN, gp, gq, gr, bO, bP, aV, bf, bQ, bR, bS, bT, bU int32
	var bV, bg, gs, gt, gu, gv, bh, bW, bi, bX, gw, bY, bj, gx, bZ, gy int32
	var b0, b1, b2, b3, b4, b5, b6, bk, A, aq, b7, b8, bl, gz, gA, aj int32
	var aW, Y, gB, gC, b9, ca, gD, cb, cc, bm, ar, gE, gF, bn, aX, bo int32
	var bp, aY, aZ, bq, br, a0, bs, gG, gH, cd, ce, a1, gI, a2, cf, cg int32
	var gJ, ch, ci, bt, a3, cj, gK, ck, cl, bu, bv, cm, cn, co, cp, cq int32
	var bw, gL, gM, gN, cr, cs, a4, bx, by, gO, gP, gQ, ct, cu, cv, gR int32
	var gS, cw, as, cx, cy, cz, cA, gT, gU, cB, gV, gW, gX, gY, bz, gZ int32
	var g0, g1, g2, bA, g3, g4, cC, g5, g6, C, g7, bB, cD, g8, g9, u int32
	var ha, bC, hb, hc, ak, cE, cF, hd, he, hf, cG, cH, hg, hh, al, cI int32
	var cJ, hi, hj, hk, cK, cL, bD, hl, hm, hn, ho, bE, hp, hq, hr, hs int32
	var bF, ht, hu, hv, hw, o, hx, hy, hz, hA, cM, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, am, cN, cO int32
	var hT, hU, hV, cP, cQ, Z, hW, hX, hY, hZ, h0, h1, h2, an, cR, cS int32
	var h3, h4, h5, cT, cU, g, cV, z, cW, h6, h7, h8, cX, cY, h9, ia int32
	var ib, cZ, c0, ic, id, ie, c1, c2, ig, ih, ii, c3, c4, ij, ik, il int32
	var c5, c6, im, in, io, c7, c8, ip, iq, ir, c9, da, is, it, iu, db int32
	var dc, iv, iw, ix, dd, de, iy, iz, iA, df, dg, iB, iC, iD, dh, di int32
	var iE, iF, iG, dj, dk, iH, iI, iJ, dl, dm, iK, iL, iM, dn, do, iN int32
	var iO, iP, dp, dq, at, iQ, iR, iS, iT, aa, iU, dr, ds, iV, iW, iX int32
	var dt, du, au, iY, iZ, i0, i1, ab, i2, dv, dw, i3, i4, i5, dx, dy int32
	var av, i6, i7, i8, i9, ac, ja, dz, dA, jb, jc, jd, dB, dC, aw, je int32
	var jf, jg, jh, ad, ji, dD, dE, jj, jk, jl, dF, dG, ax, jm, jn, jo int32
	var jp, ae, jq, dH, dI, jr, js, jt, dJ, dK, dL, a5, ju, dM, jv, jw int32
	var b, dN, ay, jx, jy, jz, jA, F, jB, jC, jD, jE, dO, jF, jG, dP int32
	var dQ, dR, dS, dT, az, jH, jI, jJ, jK, G, jL, jM, jN, jO, dU, jP int32
	var jQ, dV, dW, dX, dY, dZ, aA, jR, jS, jT, jU, H, jV, jW, jX, jY int32
	var d0, jZ, j0, d1, d2, d3, d4, d5, aB, j1, j2, j3, j4, I, j5, j6 int32
	var j7, j8, d6, j9, ka, d7, d8, d9, ea, eb, aC, kb, kc, kd, ke, J int32
	var kf, kg, kh, ki, ec, kj, kk, ed, ee, ef, eg, eh, aD, kl, km, kn int32
	var ko, K, kp, kq, kr, ks, ei, kt, ku, ej, ek, el, em, en, aE, kv int32
	var kw, kx, ky, L, kz, kA, kB, kC, eo, kD, kE, ep, eq, er, es, et int32
	var aF, kF, kG, kH, kI, D, kJ, kK, bG, eu, kL, kM, kN, ev, kO, kP int32
	var ew, ex, ey, ez, eA, aG, kQ, kR, kS, kT, N, kU, kV, kW, kX, eB int32
	var kY, kZ, eC, eD, eE, eF, eG, aH, k0, k1, k2, k3, O, k4, k5, k6 int32
	var k7, eH, k8, k9, eI, eJ, eK, eL, eM, aI, la, lb, lc, ld, P, le int32
	var lf, lg, lh, eN, li, lj, eO, eP, eQ, eR, eS, aJ, lk, ll, lm, ln int32
	var E, lo, lp, bH, eT, lq, lr, ls, eU, lt, lu, eV, eW, eX, eY, eZ int32
	var aK, lv, lw, lx, ly, Q, lz, lA, lB, lC, e0, lD, lE, e1, e2, e3 int32
	var e4, e5, lF, lG, e6, lH, af, lI, e7, e8, lJ, lK, lL, e9, fa, fb int32
	var fc, lM, lN, ao, fd, fe, v, ff, fg, fh, fi, h, fj, fk, n, a6 int32
	var bI, fl, lO, lP, d, lQ, lR, fm, fn, aL, lS, lT, lU, lV, R, lW int32
	var lX, lY, lZ, fo, l1, l2, fp, fq, fr, aM, l3, l4, l5, l6, S, l7 int32
	var l8, l9, ma, fs, mb, mc, ft, fu, fv, aN, md, me, mf, mg, T, mh int32
	var mi, mj, mk, fw, ml, mm, fx, fy, fz, aO, mn, mo, mp, mq, U, mr int32
	var ms, mt, mu, fA, mv, mw, fB, fC, fD, aP, mx, my, mz, mA, V, mB int32
	var mC, mD, mE, fE, mF, mG, fF, fG, fH, aQ, mH, mI, mJ, mK, W, mL int32
	var mM, mN, mO, fI, mP, mQ, fJ, fK, fL, aR, mR, mS, mT, mU, X, mV int32
	var mW, mX, mY, fM, mZ, m0, fN, fO, fP, m1, m2, ag, m3, fQ, m4, m5 int32
	var m6, fR, fS, fT, fU, fV, fW, fX, fY, ap, fZ, f0, m7, m8, m9, f1 int32
	var f2, B, f3, w, x, y, i, j, k, l, q, p, r, s, t, f4 int32
	var f5, a7, a8, a9, ba, f6, f7, aS, aT, aU, bb, bc, bd, f8, f9, ah int32
	var ai, ga, gb, gc, na, nb, nc, bJ, bK, gd, ge, gf, gg, e, f, nd int32
	var gh, ne, nf, bL, gi, be, ng, gj, gk, nh, ni, nj, nk, nl, nm, gl int32
	var bM int32
	var nn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iU, i2, ja, ji, jq, jB, jL, jV, j5, kf, kp, kz, kJ, kU, k4
	_, _, _, _, _, _, _, _, _, _, _, _ = le, lo, lz, lI, lW, l7, mh, mr, mB, mL, mV, m3
	gm = m.G0
	c = gm - 256
	m.G0 = c
	gn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[192])))
	if bN == 0 {
		goto ae
	}
	if bN != l0 {
		goto af
	}
	bM = 0
k:
	m.G0 = c + 256
	return bM
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ag:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[192]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[193]))) = aV
	bf = 0
	if aV != 0 {
		goto ah
	}
	e = bf
	f = 1
a:
	nd = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[192])))
	if gh == 0 {
		goto ai
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[193])))
	if e^1|base.B2i32(nf == 0) != 0 {
		be = gh
		goto aj
	}
	bL = m.G1
	Fn8378(m, bL+36149, f, bL+1789)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	if gi == 0 {
		goto f
	}
	be = gi
aj:
	ng = m.G1
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[192]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
f:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[192])))
	if nm != 0 {
		goto ak
	}
	gl = -1
al:
	bM = gl
	goto k
af:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+96354)
	a = m.M
	bM = -1
	goto k
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
am:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[194]))) = bS
	if bS == 0 {
		e = bf
		f = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[195]))) = bU
	if bU == 0 {
		e = bf
		f = 1
		goto a
	}
	bV = 0
	bg = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[192])))
	gt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[194])))
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+83040, gt)
	a = m.M
	if !(bV <= gu) {
		e = bV
		f = 1
		goto a
	}
	gv = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bh&-65536 == 51314688 {
		goto an
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bh)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 36154
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 50801
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+74492, c+bW)
	a = m.M
	bY = 1
	bj = 0
	gx = m.Env.PyErr_WarnEx(m, bj, bX, bY)
	a = m.M
	if gx < bj {
		e = bj
		f = bY
		goto a
	}
an:
	bZ = 0
	gy = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[196]))) = b0
	if b0 == 0 {
		e = bZ
		f = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+98896, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[197]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+98896, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[198]))) = b6
	if b6 == 0 {
		e = b4
		f = 1
		goto a
	}
	bk = 0
	A = m.Env.PyBytes_FromStringAndSize(m, bk, int32(5305))
	a = m.M
	if A == bk {
		e = bk
		f = 1
		goto a
	}
	aq = A + 16
	b7 = 0
	b8 = b7
	bl = b7
ao:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+525456+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+525456+Y))))
	*(*uint8)(unsafe.Add(a, uint32(aq+aj))) = uint8(gC)
	b9 = 1
	aY = aj + b9
	aZ = Y + b9
ar:
	if 5305 <= uint32(aY) {
		goto as
	}
	if aW&512 == 0 {
		b8 = aY
		bl = aZ
		goto ao
	}
	aj = aY
	aW = int32(uint32(aW) >> 1)
	Y = aZ
	goto ap
as:
	if aZ != 3418 {
		goto at
	}
	bq = 0
	br = bq
	a0 = bq
	bs = bq
au:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+524464+a0))))
	cd = gH & 511
	ce = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, aq+br, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	if a1 == ce {
		a2 = a1
		goto l
	}
	if uint32(bs) < 35 {
		a2 = a1
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = gI
l:
	if a2 != 0 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	e = 0
	f = 1
	goto a
aq:
	ca = Y + 2
	gD = m.G1
	cb = gD + 525456 + Y
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bm = cc & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aw
	}
	bn = ca
	aX = ar
	bo = bm
m:
	bp = aX + 3
	if bp == 0 {
		goto ax
	}
	base.MemoryCopy(m, aq+aj, aq+(aj-(bo+aX))+-3, bp)
ax:
	aY = bp + aj
	aZ = bn
	goto ar
aw:
	if !(base.I32_extend8_s(ar) < 0) {
		bn = ca
		aX = ar & 31
		bo = ar<<2&384 + bm
		goto m
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+525456+Y+2))))
	bn = Y + 3
	aX = gF
	bo = ar<<7&16256 + bm
	goto m
n:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = gf
	f = gg
	goto a
at:
	na = m.G1
	nb = m.G6
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetString(m, nc, na+73750)
	a = m.M
	bJ = 0
	bK = 1
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		e = bJ
		f = bK
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		e = bJ
		f = bK
		goto a
	}
	gf = bJ
	gg = bK
	goto n
ay:
	bt = ch
	a3 = -96
az:
	cj = m.G1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+525360+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+841060+a3+1264))) = cl
	if cl != 0 {
		goto aA
	}
	bu = 0
	bv = 1
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		e = bu
		f = bv
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn == 0 {
		gf = bu
		gg = bv
		goto n
	}
	e = bu
	f = bv
	goto a
av:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+841060+a0+272))) = a2
	ch = br + cd
	ci = bs + 1
	if ci != 224 {
		br = ch
		a0 = a0 + 4
		bs = ci
		goto au
	}
	goto ay
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bw = 272
aC:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL+841060+bw)))
	gN = m.Env.PyObject_Hash(m, gM)
	a = m.M
	if gN == -1 {
		goto h
	}
	cr = bw + 4
	if cr != 1264 {
		bw = cr
		goto aC
	}
	cs = m.G1
	a4 = 0
	bx = cs + 842324
	by = cs + 528874
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+528875+a4))))
	ct = gP
aF:
	cu = m.Env.PyLong_FromLong(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu
	if cu == 0 {
		goto h
	}
	cv = a4 + 1
	if cv != 20 {
		a4 = cv
		bx = bx + 4
		by = by + 2
		goto aD
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto g
	}
	gS = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	cw = 1
	as = m.Env.PyTuple_Pack(m, cw, c)
	a = m.M
	if as == 0 {
		goto aG
	}
	cx = m.G1
	cy = Fn8366(m, 0, cx+745680, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[199]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		cB = cy
		goto aH
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[199])))
	cB = gU
aH:
	if cB != 0 {
		goto p
	}
aG:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto p
	}
	e = 1
	f = cw
	goto a
aA:
	co = a3 + 4
	if co != 0 {
		bt = bt + ck
		a3 = co
		goto az
	}
	goto aB
aE:
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	ct = gQ
	goto aF
g:
	gc = 1
	e = gc
	f = gc
	goto a
p:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto g
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[200])))
	if gY == 0 {
		goto aJ
	}
	bz = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[192])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[201])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[202])))
	g2 = m.Env.PyObject_SetAttr(m, gZ, g0, g1)
	a = m.M
	if g2 < 0 {
		goto g
	}
aJ:
	bA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	g3 = m.G1
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+36154)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[192])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+36154, g5)
	a = m.M
	if g6 < 0 {
		goto g
	}
aK:
	C = m.G1
	g7 = m.G20
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = g7
	bB = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206]))) = bB
	cD = C + 842048
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[208]))) = C + 842204
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210]))) = C + 841936
	g8 = Fn8367(m)
	a = m.M
	if g8 < 0 {
		goto g
	}
	g9 = Fn8368(m)
	a = m.M
	if g9 < 0 {
		goto g
	}
	u = 1
	ha = Fn8369(m)
	a = m.M
	if !(0 <= ha) {
		e = u
		f = 1
		goto a
	}
	bC = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	nn = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = nn
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hc
	ak = Fn8370(m, c+48, 4)
	a = m.M
	if ak == 0 {
		e = u
		f = 9
		goto a
	}
	cE = 0
	cF = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[193])))
	he = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[214])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ak)
	a = m.M
	if cE <= hf {
		goto aL
	}
	i = 9
	j = ak
	k = cE
	l = 0
b:
	q = i
	p = j
	r = k
	s = l
	t = 0
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f5
	if f5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if r == 0 {
		aS = q
		aT = s
		aU = t
		goto i
	}
	a7 = q
	a8 = r
	a9 = s
	ba = t
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aS = a7
	aT = a9
	aU = ba
i:
	if aT == 0 {
		ah = aS
		ai = aU
		goto j
	}
	bb = aS
	bc = aT
	bd = aU
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		ah = bb
		ai = bd
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		ah = bb
		ai = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ah = bb
	ai = bd
j:
	if ai == 0 {
		e = u
		f = ah
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		e = u
		f = ah
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		e = u
		f = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = u
	f = ah
	goto a
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[215])))
	al = Fn8371(m, hh)
	a = m.M
	if al == 0 {
		e = u
		f = 16
		goto a
	}
	cI = 0
	cJ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[193])))
	hj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[215])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, al)
	a = m.M
	if !(cI <= hk) {
		i = 16
		j = al
		k = cI
		l = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	bD = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[193])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[216])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[217])))
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if !(0 <= ho) {
		e = u
		f = 18
		goto a
	}
	bE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[193])))
	hq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[218])))
	hr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[219])))
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if !(0 <= hs) {
		e = u
		f = 19
		goto a
	}
	bF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[193])))
	hu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[220])))
	hv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[221])))
	hw = m.Env.PyDict_SetItem(m, ht, hu, hv)
	a = m.M
	if !(0 <= hw) {
		e = u
		f = 20
		goto a
	}
	o = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hA
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hE
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cM
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hS
	am = Fn8370(m, c+48, 24)
	a = m.M
	if am == 0 {
		e = u
		f = 23
		goto a
	}
	cN = 0
	cO = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[193])))
	hU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[245])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, am)
	a = m.M
	if !(cN <= hV) {
		i = 23
		j = am
		k = cN
		l = 0
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	Z = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h2
	an = Fn8370(m, c+48, 7)
	a = m.M
	if an == 0 {
		e = u
		f = 28
		goto a
	}
	cR = 0
	cS = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[193])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[253])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, an)
	a = m.M
	if !(cR <= h5) {
		i = 28
		j = an
		k = cR
		l = 0
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	g = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if g == 0 {
		e = u
		f = 36
		goto a
	}
	cV = 0
	z = 36
	cW = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[254])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[255])))
	h8 = m.Env.PyDict_SetItem(m, g, h6, h7)
	a = m.M
	if h8 < cV {
		w = z
		x = g
		y = cV
		goto d
	}
	cX = 0
	cY = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[256])))
	ia = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[255])))
	ib = m.Env.PyDict_SetItem(m, g, h9, ia)
	a = m.M
	if ib < cX {
		w = z
		x = g
		y = cX
		goto d
	}
	cZ = 0
	c0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[257])))
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[255])))
	ie = m.Env.PyDict_SetItem(m, g, ic, id)
	a = m.M
	if ie < cZ {
		w = z
		x = g
		y = cZ
		goto d
	}
	c1 = 0
	c2 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[258])))
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[255])))
	ii = m.Env.PyDict_SetItem(m, g, ig, ih)
	a = m.M
	if ii < c1 {
		w = z
		x = g
		y = c1
		goto d
	}
	c3 = 0
	c4 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[259])))
	ik = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[260])))
	il = m.Env.PyDict_SetItem(m, g, ij, ik)
	a = m.M
	if il < c3 {
		w = z
		x = g
		y = c3
		goto d
	}
	c5 = 0
	c6 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[261])))
	in = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[262])))
	io = m.Env.PyDict_SetItem(m, g, im, in)
	a = m.M
	if io < c5 {
		w = z
		x = g
		y = c5
		goto d
	}
	c7 = 0
	c8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[263])))
	iq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[264])))
	ir = m.Env.PyDict_SetItem(m, g, ip, iq)
	a = m.M
	if ir < c7 {
		w = z
		x = g
		y = c7
		goto d
	}
	c9 = 0
	da = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[265])))
	it = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[260])))
	iu = m.Env.PyDict_SetItem(m, g, is, it)
	a = m.M
	if iu < c9 {
		w = z
		x = g
		y = c9
		goto d
	}
	db = 0
	dc = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[266])))
	iw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[267])))
	ix = m.Env.PyDict_SetItem(m, g, iv, iw)
	a = m.M
	if ix < db {
		w = z
		x = g
		y = db
		goto d
	}
	dd = 0
	de = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[268])))
	iz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[264])))
	iA = m.Env.PyDict_SetItem(m, g, iy, iz)
	a = m.M
	if iA < dd {
		w = z
		x = g
		y = dd
		goto d
	}
	df = 0
	dg = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[269])))
	iC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[270])))
	iD = m.Env.PyDict_SetItem(m, g, iB, iC)
	a = m.M
	if iD < df {
		w = z
		x = g
		y = df
		goto d
	}
	dh = 0
	di = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[271])))
	iF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[267])))
	iG = m.Env.PyDict_SetItem(m, g, iE, iF)
	a = m.M
	if iG < dh {
		w = z
		x = g
		y = dh
		goto d
	}
	dj = 0
	dk = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[272])))
	iI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[273])))
	iJ = m.Env.PyDict_SetItem(m, g, iH, iI)
	a = m.M
	if iJ < dj {
		w = z
		x = g
		y = dj
		goto d
	}
	dl = 0
	dm = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[274])))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[270])))
	iM = m.Env.PyDict_SetItem(m, g, iK, iL)
	a = m.M
	if iM < dl {
		w = z
		x = g
		y = dl
		goto d
	}
	dn = 0
	do = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[193])))
	iO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[275])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, g)
	a = m.M
	if iP < dn {
		w = z
		x = g
		y = dn
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[276])))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[277])))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[193])))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[278])))
	aa = Fn8372(m, at+745280, iQ, iR, iS, iT)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = u
	f = 45
	goto a
d:
	i = w
	j = x
	k = y
	l = 0
	goto b
aO:
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	dr = 0
	ds = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[193])))
	iW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[276])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aa)
	a = m.M
	if !(dr <= iX) {
		i = 45
		j = aa
		k = dr
		l = 0
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	au = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[279])))
	iZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[277])))
	i0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[193])))
	i1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[280])))
	ab = Fn8372(m, au+745296, iY, iZ, i0, i1)
	a = m.M
	if ab == 0 {
		e = u
		f = 57
		goto a
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	dv = 0
	dw = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[193])))
	i4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[279])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, ab)
	a = m.M
	if !(dv <= i5) {
		i = 57
		j = ab
		k = dv
		l = 0
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto x
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	av = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[212])))
	i7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[277])))
	i8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[281])))
	ac = Fn8372(m, av+745312, i6, i7, i8, i9)
	a = m.M
	if ac == 0 {
		e = u
		f = 183
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	dz = 0
	dA = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[193])))
	jc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[212])))
	jd = m.Env.PyDict_SetItem(m, jb, jc, ac)
	a = m.M
	if !(dz <= jd) {
		i = 183
		j = ac
		k = dz
		l = 0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aw = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[211])))
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	jg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[193])))
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[282])))
	ad = Fn8372(m, aw+745328, je, jf, jg, jh)
	a = m.M
	if ad == 0 {
		e = u
		f = 192
		goto a
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dD = 0
	dE = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[193])))
	jk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[211])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ad)
	a = m.M
	if !(dD <= jl) {
		i = 192
		j = ad
		k = dD
		l = 0
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[213])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[277])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[193])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[283])))
	ae = Fn8372(m, ax+745344, jm, jn, jo, jp)
	a = m.M
	if ae == 0 {
		e = u
		f = 205
		goto a
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dH = 0
	dI = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[193])))
	js = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[213])))
	jt = m.Env.PyDict_SetItem(m, jr, js, ae)
	a = m.M
	if !(dH <= jt) {
		i = 205
		j = ae
		k = dH
		l = 0
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto A
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dL = 0
	a5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[196])))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[284])))
	jv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[277])))
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[285])))
	b = Fn8373(m, dL, ju, dM, dM, jv, jw)
	a = m.M
	if b == 0 {
		e = u
		f = 215
		goto a
	}
	dN = 225
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[286])))
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[277])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[193])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[287])))
	F = Fn8372(m, ay+745360, jx, jy, jz, jA)
	a = m.M
	if F == 0 {
		w = dN
		x = b
		y = dL
		goto d
	}
	jB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[288])))
	if jC != jD {
		goto aP
	}
	jF = m.Env.PyDict_SetItem(m, b, dO, F)
	a = m.M
	dP = jF
aQ:
	dQ = 0
	if dQ <= dP {
		goto aR
	}
	i = dN
	j = b
	k = F
	l = dQ
	goto b
aP:
	jG = m.Env.PyObject_SetItem(m, b, dO, F)
	a = m.M
	dP = jG
	goto aQ
aR:
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	dT = 246
	az = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[289])))
	jI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[277])))
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[193])))
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[290])))
	G = Fn8372(m, az+745376, jH, jI, jJ, jK)
	a = m.M
	if G == 0 {
		B = dT
		goto e
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jN = m.G9
	jO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[291])))
	if jM != jN {
		goto aS
	}
	jP = m.Env.PyDict_SetItem(m, b, dU, G)
	a = m.M
	dV = jP
aT:
	dW = 0
	if dV < dW {
		i = dT
		j = b
		k = G
		l = dW
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	dZ = 260
	aA = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[292])))
	jS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[277])))
	jT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[193])))
	jU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[293])))
	H = Fn8372(m, aA+745392, jR, jS, jT, jU)
	a = m.M
	if H == 0 {
		B = dZ
		goto e
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G9
	jY = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[294])))
	if jW != jX {
		goto aU
	}
	jZ = m.Env.PyDict_SetItem(m, b, d0, H)
	a = m.M
	d1 = jZ
aV:
	d2 = 0
	if d1 < d2 {
		i = dZ
		j = b
		k = H
		l = d2
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	d5 = 274
	aB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[295])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[277])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[193])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[296])))
	I = Fn8372(m, aB+745408, j1, j2, j3, j4)
	a = m.M
	if I == 0 {
		B = d5
		goto e
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G9
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[297])))
	if j6 != j7 {
		goto aW
	}
	j9 = m.Env.PyDict_SetItem(m, b, d6, I)
	a = m.M
	d7 = j9
aX:
	d8 = 0
	if d7 < d8 {
		i = d5
		j = b
		k = I
		l = d8
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eb = 333
	aC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[298])))
	kc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[277])))
	kd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[193])))
	ke = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[299])))
	J = Fn8372(m, aC+745424, kb, kc, kd, ke)
	a = m.M
	if J == 0 {
		B = eb
		goto e
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G9
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[300])))
	if kg != kh {
		goto aY
	}
	kj = m.Env.PyDict_SetItem(m, b, ec, J)
	a = m.M
	ed = kj
aZ:
	ee = 0
	if ed < ee {
		i = eb
		j = b
		k = J
		l = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eh = 365
	aD = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[301])))
	km = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[277])))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[193])))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[302])))
	K = Fn8372(m, aD+745440, kl, km, kn, ko)
	a = m.M
	if K == 0 {
		B = eh
		goto e
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[303])))
	if kq != kr {
		goto a0
	}
	kt = m.Env.PyDict_SetItem(m, b, ei, K)
	a = m.M
	ej = kt
a1:
	ek = 0
	if ej < ek {
		i = eh
		j = b
		k = K
		l = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	en = 403
	aE = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[304])))
	kw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[277])))
	kx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[193])))
	ky = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[305])))
	L = Fn8372(m, aE+745456, kv, kw, kx, ky)
	a = m.M
	if L == 0 {
		B = en
		goto e
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kB = m.G9
	kC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[306])))
	if kA != kB {
		goto a2
	}
	kD = m.Env.PyDict_SetItem(m, b, eo, L)
	a = m.M
	ep = kD
a3:
	eq = 0
	if ep < eq {
		i = en
		j = b
		k = L
		l = eq
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	et = 426
	aF = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[307])))
	kG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[277])))
	kH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[193])))
	kI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[308])))
	D = Fn8372(m, aF+745472, kF, kG, kH, kI)
	a = m.M
	if D == 0 {
		B = et
		goto e
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	kK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bG
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eu + 1
a4:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G9
	kN = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[310])))
	if kL != kM {
		goto a5
	}
	kO = m.Env.PyDict_SetItem(m, b, ev, D)
	a = m.M
	ew = kO
a6:
	ex = 0
	if ew < ex {
		i = et
		j = b
		k = D
		l = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	eA = 463
	aG = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[311])))
	kR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[277])))
	kS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[193])))
	kT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[312])))
	N = Fn8372(m, aG+745488, kQ, kR, kS, kT)
	a = m.M
	if N == 0 {
		B = eA
		goto e
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G9
	kX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[313])))
	if kV != kW {
		goto a7
	}
	kY = m.Env.PyDict_SetItem(m, b, eB, N)
	a = m.M
	eC = kY
a8:
	eD = 0
	if eC < eD {
		i = eA
		j = b
		k = N
		l = eD
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	eG = 467
	aH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[314])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[277])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[193])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[315])))
	O = Fn8372(m, aH+745504, k0, k1, k2, k3)
	a = m.M
	if O == 0 {
		B = eG
		goto e
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = m.G9
	k7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[316])))
	if k5 != k6 {
		goto a9
	}
	k8 = m.Env.PyDict_SetItem(m, b, eH, O)
	a = m.M
	eI = k8
ba:
	eJ = 0
	if eI < eJ {
		i = eG
		j = b
		k = O
		l = eJ
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	eM = 471
	aI = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[317])))
	lb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[277])))
	lc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[193])))
	ld = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[318])))
	P = Fn8372(m, aI+745520, la, lb, lc, ld)
	a = m.M
	if P == 0 {
		B = eM
		goto e
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lg = m.G9
	lh = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[319])))
	if lf != lg {
		goto bb
	}
	li = m.Env.PyDict_SetItem(m, b, eN, P)
	a = m.M
	eO = li
bc:
	eP = 0
	if eO < eP {
		i = eM
		j = b
		k = P
		l = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto L
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eR
	if eR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	eS = 475
	aJ = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[320])))
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[277])))
	lm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[193])))
	ln = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[321])))
	E = Fn8372(m, aJ+745536, lk, ll, lm, ln)
	a = m.M
	if E == 0 {
		B = eS
		goto e
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lp = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bH
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
bd:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[323])))
	if lq != lr {
		goto be
	}
	lt = m.Env.PyDict_SetItem(m, b, eU, E)
	a = m.M
	eV = lt
bf:
	eW = 0
	if eV < eW {
		i = eS
		j = b
		k = E
		l = eW
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	eZ = 495
	aK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[324])))
	lw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[277])))
	lx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[193])))
	ly = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[325])))
	Q = Fn8372(m, aK+745552, lv, lw, lx, ly)
	a = m.M
	if Q == 0 {
		B = eZ
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[326])))
	if lA != lB {
		goto bg
	}
	lD = m.Env.PyDict_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lD
bh:
	e2 = 0
	if e1 < e2 {
		i = eZ
		j = b
		k = Q
		l = e2
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	e5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[196])))
	lG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[284])))
	e6 = 215
	lH = m.G8
	af = Fn8374(m, lH, lG, lF, b)
	a = m.M
	if af == 0 {
		B = e6
		goto e
	}
	lI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	e7 = 0
	e8 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[193])))
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[284])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, af)
	a = m.M
	if lL < e7 {
		i = e6
		j = b
		k = af
		l = e7
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[284])))
	ao = Fn8375(m, lN)
	a = m.M
	if ao != 0 {
		goto bi
	}
	e = u
	f = 518
	goto a
e:
	f3 = 0
	i = B
	j = b
	k = f3
	l = f3
	goto b
aS:
	jQ = m.Env.PyObject_SetItem(m, b, dU, G)
	a = m.M
	dV = jQ
	goto aT
aU:
	j0 = m.Env.PyObject_SetItem(m, b, d0, H)
	a = m.M
	d1 = j0
	goto aV
aW:
	ka = m.Env.PyObject_SetItem(m, b, d6, I)
	a = m.M
	d7 = ka
	goto aX
aY:
	kk = m.Env.PyObject_SetItem(m, b, ec, J)
	a = m.M
	ed = kk
	goto aZ
a0:
	ku = m.Env.PyObject_SetItem(m, b, ei, K)
	a = m.M
	ej = ku
	goto a1
a2:
	kE = m.Env.PyObject_SetItem(m, b, eo, L)
	a = m.M
	ep = kE
	goto a3
a5:
	kP = m.Env.PyObject_SetItem(m, b, ev, D)
	a = m.M
	ew = kP
	goto a6
a7:
	kZ = m.Env.PyObject_SetItem(m, b, eB, N)
	a = m.M
	eC = kZ
	goto a8
a9:
	k9 = m.Env.PyObject_SetItem(m, b, eH, O)
	a = m.M
	eI = k9
	goto ba
bb:
	lj = m.Env.PyObject_SetItem(m, b, eN, P)
	a = m.M
	eO = lj
	goto bc
be:
	lu = m.Env.PyObject_SetItem(m, b, eU, E)
	a = m.M
	eV = lu
	goto bf
bg:
	lE = m.Env.PyObject_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lE
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	fd = 518
	fe = 0
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		ff = 0
		q = fd
		p = ao
		r = ff
		s = ff
		t = fe
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fi + 1
bj:
	h = Fn8376(m, v)
	a = m.M
	if h == 0 {
		q = fd
		p = v
		r = v
		s = 0
		t = fe
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	n = Fn8377(m, h)
	a = m.M
	if n == 0 {
		a7 = 518
		a8 = v
		a9 = h
		ba = 0
		goto aM
	}
	a6 = 518
	bI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[327])))
	lO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[277])))
	lP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[328])))
	d = Fn8373(m, n, h, fl, fl, lO, lP)
	a = m.M
	if d == 0 {
		i = a6
		j = n
		k = v
		l = h
		goto b
	}
	if h == v {
		goto bk
	}
	lQ = m.G1
	lR = m.Env.PyDict_SetItemString(m, d, lQ+83216, v)
	a = m.M
	if lR < 0 {
		q = a6
		p = n
		r = v
		s = h
		t = d
		goto c
	}
bk:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aL = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[329])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[277])))
	lU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[193])))
	lV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[330])))
	R = Fn8372(m, aL+745568, lS, lT, lU, lV)
	a = m.M
	if R == 0 {
		q = 520
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lY = m.G9
	lZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[288])))
	if lX != lY {
		goto bl
	}
	l1 = m.Env.PyDict_SetItem(m, d, fo, R)
	a = m.M
	fp = l1
bm:
	if 0 <= fp {
		goto bn
	}
	q = 520
	p = n
	r = R
	s = h
	t = d
	goto c
bl:
	l2 = m.Env.PyObject_SetItem(m, d, fo, R)
	a = m.M
	fp = l2
	goto bm
bn:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aM = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[331])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[277])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[193])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[332])))
	S = Fn8372(m, aM+745584, l3, l4, l5, l6)
	a = m.M
	if S == 0 {
		q = 527
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G9
	ma = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[333])))
	if l8 != l9 {
		goto bo
	}
	mb = m.Env.PyDict_SetItem(m, d, fs, S)
	a = m.M
	ft = mb
bp:
	if 0 <= ft {
		goto bq
	}
	q = 527
	p = n
	r = S
	s = h
	t = d
	goto c
bo:
	mc = m.Env.PyObject_SetItem(m, d, fs, S)
	a = m.M
	ft = mc
	goto bp
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	aN = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[334])))
	me = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[277])))
	mf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[193])))
	mg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[335])))
	T = Fn8372(m, aN+745600, md, me, mf, mg)
	a = m.M
	if T == 0 {
		q = 530
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = m.G9
	mk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[336])))
	if mi != mj {
		goto br
	}
	ml = m.Env.PyDict_SetItem(m, d, fw, T)
	a = m.M
	fx = ml
bs:
	if 0 <= fx {
		goto bt
	}
	q = 530
	p = n
	r = T
	s = h
	t = d
	goto c
br:
	mm = m.Env.PyObject_SetItem(m, d, fw, T)
	a = m.M
	fx = mm
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	aO = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[337])))
	mo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[277])))
	mp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[193])))
	mq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[338])))
	U = Fn8372(m, aO+745616, mn, mo, mp, mq)
	a = m.M
	if U == 0 {
		q = 539
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mt = m.G9
	mu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[339])))
	if ms != mt {
		goto bu
	}
	mv = m.Env.PyDict_SetItem(m, d, fA, U)
	a = m.M
	fB = mv
bv:
	if 0 <= fB {
		goto bw
	}
	q = 539
	p = n
	r = U
	s = h
	t = d
	goto c
bu:
	mw = m.Env.PyObject_SetItem(m, d, fA, U)
	a = m.M
	fB = mw
	goto bv
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	aP = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[340])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[277])))
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[193])))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[341])))
	V = Fn8372(m, aP+745632, mx, my, mz, mA)
	a = m.M
	if V == 0 {
		q = 546
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mD = m.G9
	mE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[342])))
	if mC != mD {
		goto bx
	}
	mF = m.Env.PyDict_SetItem(m, d, fE, V)
	a = m.M
	fF = mF
by:
	if 0 <= fF {
		goto bz
	}
	q = 546
	p = n
	r = V
	s = h
	t = d
	goto c
bx:
	mG = m.Env.PyObject_SetItem(m, d, fE, V)
	a = m.M
	fF = mG
	goto by
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	aQ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[343])))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[277])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[193])))
	mK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[344])))
	W = Fn8372(m, aQ+745648, mH, mI, mJ, mK)
	a = m.M
	if W == 0 {
		q = 554
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mN = m.G9
	mO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[345])))
	if mM != mN {
		goto bA
	}
	mP = m.Env.PyDict_SetItem(m, d, fI, W)
	a = m.M
	fJ = mP
bB:
	if 0 <= fJ {
		goto bC
	}
	q = 554
	p = n
	r = W
	s = h
	t = d
	goto c
bA:
	mQ = m.Env.PyObject_SetItem(m, d, fI, W)
	a = m.M
	fJ = mQ
	goto bB
bC:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	aR = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[346])))
	mS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[277])))
	mT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[193])))
	mU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[347])))
	X = Fn8372(m, aR+745664, mR, mS, mT, mU)
	a = m.M
	if X == 0 {
		q = 561
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mX = m.G9
	mY = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[348])))
	if mW != mX {
		goto bD
	}
	mZ = m.Env.PyDict_SetItem(m, d, fM, X)
	a = m.M
	fN = mZ
bE:
	if 0 <= fN {
		goto bF
	}
	q = 561
	p = n
	r = X
	s = h
	t = d
	goto c
bD:
	m0 = m.Env.PyObject_SetItem(m, d, fM, X)
	a = m.M
	fN = m0
	goto bE
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto Z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[327])))
	ag = Fn8374(m, n, m2, h, d)
	a = m.M
	if ag == 0 {
		q = a6
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	fQ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[193])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[327])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, ag)
	a = m.M
	if m6 < 0 {
		q = a6
		p = n
		r = ag
		s = h
		t = d
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto ab
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto ac
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto g
	}
	fZ = 0
	f0 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[193])))
	m8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[349])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, ap)
	a = m.M
	if !(fZ <= m9) {
		bb = 1
		bc = ap
		bd = fZ
		goto aN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
ai:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh != 0 {
		goto f
	}
	ni = m.G1
	nj = m.G3
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+36149)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
}
