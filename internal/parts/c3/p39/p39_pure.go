//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p38"
	"unsafe"
)

func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, mx, b, eH, my, mz, mA, mB, eI, mC, mD, dd, C, i, de, eJ int32
	var mE, df, mF, bn, eK, eL, mG, mH, mI, eM, D, mJ, mK, cc, dg, eN int32
	var eO, eP, eQ, bo, eR, eS, eT, eU, mL, cd, eV, eW, ce, eX, eY, dh int32
	var bp, eZ, mM, di, mN, bq, e0, e1, mO, mP, mQ, e2, aJ, e3, e4, e5 int32
	var e6, e7, e8, mR, dj, mS, br, e9, fa, mT, mU, mV, fb, dk, T, mW int32
	var mX, cf, cg, fc, fd, fe, ff, fg, aK, fh, fi, fj, aL, fk, fl, fm int32
	var dl, fn, fo, fp, fq, dm, dn, fr, fs, ft, fu, fv, l, t, mY, mZ int32
	var m0, m1, fw, m2, fx, m3, m4, ch, fy, fz, c, fA, m5, do, m6, ci int32
	var fB, fC, m7, m8, m9, fD, fE, fF, fG, na, dp, nb, bs, fH, fI, nc int32
	var nd, ne, fJ, E, nf, ng, cj, dq, fK, fL, fM, fN, bt, fO, fP, fQ int32
	var fR, bu, ck, fS, fT, fU, fV, fW, dr, ai, nh, ni, cl, ds, fX, fY int32
	var fZ, f0, f1, aM, bv, f2, f3, u, f4, f5, f6, f7, f8, f9, dt, nj int32
	var nk, nl, nm, ga, gb, gc, gd, ge, gf, gg, gh, nn, du, no, bw, gi int32
	var gj, np, nq, nr, gk, F, ns, nt, cm, dv, gl, gm, gn, gp, bx, gq int32
	var gr, gs, gt, nu, cn, gu, gv, co, gw, gx, aj, h, gy, nv, nw, gz int32
	var gA, dw, gB, nx, gC, cp, gD, gE, by, ny, nz, nA, nB, dx, gF, gG int32
	var nC, nD, nE, cq, gH, bz, gI, dy, dz, gJ, gK, j, gL, gM, dA, nF int32
	var dB, ak, bA, gN, gO, gP, gQ, nG, gR, nH, nI, gS, gT, U, V, gU int32
	var cr, gV, nJ, gW, gX, G, nK, nL, gY, gZ, g0, g1, nM, nN, nO, nP int32
	var g2, g3, g4, g5, nQ, nR, nS, g6, nT, g7, nU, g8, nV, nW, v, cs int32
	var bB, g9, nX, dC, nY, bC, ha, hb, nZ, n0, n1, hc, dD, al, hd, he int32
	var hf, hg, n2, n3, n4, n5, w, hh, hi, hj, hk, n6, hl, n7, hm, n8 int32
	var n9, H, hn, ho, hp, hq, hr, hs, ht, oa, dE, ob, bD, hu, hv, oc int32
	var od, oe, hw, dF, hx, hy, aN, of, dG, am, og, hz, dH, hA, dI, hB int32
	var oh, aO, aP, aQ, oi, hC, oj, hD, ok, ol, x, om, hE, hF, hG, hH int32
	var on, oo, op, oq, n, hI, hJ, or, hK, os, hL, ot, ou, o, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, dJ, ov, ow, I, dK, ox, oy, aR, bE int32
	var hV, hW, dL, dM, hX, hY, an, bF, ct, cu, hZ, y, h0, h1, dN, oz int32
	var oA, oB, oC, h2, h3, h4, h5, h6, bG, h7, oD, oE, h8, aS, oF, cv int32
	var oG, oH, oI, h9, z, oJ, ia, oK, ib, oL, oM, ao, ic, oN, cw, oO int32
	var oP, oQ, id, W, ie, ig, dO, oR, oS, oT, ih, oU, oV, ii, ij, ik int32
	var il, im, bH, in, io, ip, iq, ap, oW, oX, oY, cx, cy, ir, is, it int32
	var iu, bI, dP, iv, iw, ix, aT, iy, iz, iA, iB, dQ, cz, iC, iD, oZ int32
	var iE, o0, iF, o1, o2, aq, cA, aU, X, iG, iH, o3, iI, o4, iJ, o5 int32
	var o6, cB, iK, iL, dR, o7, o8, J, o9, pa, aV, bJ, iM, iN, dS, dT int32
	var iO, iP, ar, cC, bK, cD, dU, iQ, iR, cE, bL, cF, dV, p, q, dW int32
	var dX, cG, pb, pc, pd, pe, pf, iS, aW, iT, pg, iU, ph, iV, pi, pj int32
	var as, dY, pk, cH, pl, pm, pn, iW, Y, iX, iY, iZ, po, pp, pq, i0 int32
	var bM, i1, i2, dZ, pr, ps, bN, i3, i4, i5, bO, i6, i7, cI, pt, pu int32
	var pv, i8, aX, i9, cJ, pw, px, r, py, ja, pz, jb, pA, pB, at, pC int32
	var cK, pD, pE, pF, jc, A, jd, je, pG, cL, pH, pI, pJ, jf, Z, jg int32
	var pK, pL, jh, pM, pN, ji, jj, jk, jl, jm, bP, jn, jo, jp, jq, pO int32
	var pP, bQ, bR, jr, js, d0, d1, jt, ju, au, cM, cN, bS, bT, jv, jw int32
	var jx, jy, jz, jA, jB, jC, jD, d2, bU, bV, bW, bX, aa, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, cO, cP, bY, av, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, aY, aZ, bZ, a0 int32
	var a1, a2, a3, a4, pQ, pR, pS, pT, pU, pV, a5, j5, ab, pW, pX, cQ int32
	var d3, j6, j7, j8, j9, b0, a6, ka, kb, kc, g, kd, ke, kf, kg, b1 int32
	var ac, kh, pY, pZ, ki, kj, b2, kk, p0, kl, d4, km, kn, b3, p1, p2 int32
	var p3, p4, d5, ko, kp, p5, p6, p7, b4, kq, d6, kr, ks, d7, kt, d8 int32
	var d9, ku, kv, k, kw, kx, ea, p8, eb, a7, b5, ky, kz, kA, kB, p9 int32
	var kC, kD, qa, qb, qc, kE, qd, qe, kF, kG, kH, ad, K, cR, a8, kI int32
	var kJ, kK, kL, a9, qf, qg, L, ec, qh, cS, qi, qj, qk, kM, ae, ql int32
	var qm, ba, cT, bb, kN, kO, qn, cU, cV, qo, qp, qq, kP, af, kQ, kR int32
	var kS, qr, qs, kT, qt, qu, kU, kV, kW, kX, kY, bc, kZ, k0, k1, k2 int32
	var qv, qw, cW, ed, k3, k4, k5, k6, b6, ee, k7, k8, bd, k9, la, lb int32
	var lc, ld, le, cX, lf, lg, ef, eg, lh, b7, li, lj, lk, eh, ll, lm int32
	var ln, lo, ag, ah, cY, N, O, cZ, aw, lp, qx, b8, qy, qz, qA, qB int32
	var qC, s, lq, lr, qD, qE, ei, ls, lt, b9, lu, lv, lw, lx, ly, ej int32
	var qF, ek, lz, lA, el, lB, qG, qH, c0, lC, lD, em, en, eo, ep, eq int32
	var er, lE, lF, lG, ca, d, e, f, lH, es, et, eu, ev, ew, lI, lJ int32
	var lK, lL, lM, lN, be, bf, bg, bh, bi, bj, bk, ex, ey, ez, eA, eB int32
	var eC, eD, eE, lO, ax, ay, eF, lP, lQ, lR, lS, lT, c1, lU, lV, lW int32
	var lX, lY, lZ, l2, l3, l4, l5, az, aA, P, bl, Q, R, S, aB, aC int32
	var aD, aE, c2, l6, l7, c3, l8, l9, ma, mb, mc, md, c4, me, mf, mg int32
	var mh, mi, mj, mk, eG, c5, c6, c7, c8, c9, da, db, ml, mm, dc, bm int32
	var aF, aG, aH, aI, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int32
	var cb int64
	_, _, _, _, _, _, _ = nB, nE, nK, nS, p4, p7, qc
	B = 0
	mx = m.G0
	b = mx - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH + 1
bJ:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[0])))
	mA = m.Env.PyObject_GetOptionalAttr(m, l0, mz, b+96)
	a = m.M
	if mA != 0 {
		goto bK
	}
	mB = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < eI {
		goto bL
	}
	mC = m.G10
	*(*int32)(unsafe.Add(a, uint32(mC))) = eI + 1
bL:
	mD = m.G10
	i = mD
bM:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = de
	eJ = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	df = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2])))
	mF = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mE, df, mF)
	a = m.M
	if bn == de {
		goto bN
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eK {
		D = bn
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eK + 1
	D = bn
P:
	mJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mK = m.G21
	if mJ == mK {
		goto bO
	}
	bo = D
	eR = 0
	eS = b + 100
	eT = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eR
	eU = 0
	mL = Fn1810(m, bo, eS, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mL
	cd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cd == eU {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eV {
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eW
	if eW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
j:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	eX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eY
	if eY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Q:
	dh = 767
	bp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bp == 0 {
		ax = ce
		ay = dh
		goto d
	}
	eZ = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[3])))
	mN = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mM, di, mN)
	a = m.M
	if bq == 0 {
		goto bQ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e0 {
		aJ = bq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = e0 + 1
	aJ = bq
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = e4
	if e4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto T
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
T:
	if bp == aJ {
		goto bR
	}
	l = l0
bS:
	t = 0
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[4])))
	m0 = m.Env.PyObject_HasAttrWithError(m, l, mZ)
	a = m.M
	switch m0 + 1 {
	case 0:
		az = l
		aA = i
		P = t
		bl = 770
		Q = t
		R = t
		S = t
		aB = t
		aC = t
		aD = t
		aE = t
		goto f
	case 1:
		c = l
		goto U
	default:
	}
	m1 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[4])))
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fx == 0 {
		goto bT
	}
	m3 = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, l, fw)
	a = m.M
	ch = m3
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	if ch != 0 {
		goto bV
	}
	d = l
	e = t
	f = 771
a:
	lH = 0
	es = d
	et = e
	eu = f
	ev = lH
	ew = lH
V:
	lI = es
	lJ = et
	lK = eu
	lL = ev
	lM = ew
	lN = 0
bW:
	be = lI
	bf = lJ
	bg = lK
	bh = lL
	bi = lM
	bj = lN
	bk = 0
g:
	ex = be
	ey = bf
	ez = bg
	eA = bh
	eB = bi
	eC = bj
	eD = bk
	eE = 0
W:
	lO = 0
	az = ex
	aA = i
	P = ey
	bl = ez
	Q = eA
	R = eB
	S = eC
	aB = eD
	aC = eE
	aD = lO
	aE = lO
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c2 == 0 {
		goto k
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l6 {
		goto k
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l7
	if l7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c3 == 0 {
		goto l
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l8 {
		goto l
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l9
	if l9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
l:
	if S == 0 {
		goto m
	}
	ma = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ma {
		goto m
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mb
	if mb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if R == 0 {
		goto n
	}
	mc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mc {
		goto n
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = md
	if md != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c4 == 0 {
		goto o
	}
	me = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < me {
		goto o
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mf
	if mf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mg {
		goto p
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mh
	if mh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	mi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mi {
		goto q
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mj
	if mj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	mk = m.G1
	Fn1817(m, mk+18583, bl, mk+1609)
	a = m.M
	eG = 0
	if aA == eG {
		dc = eG
		bm = az
		aF = aB
		aG = aC
		aH = aD
		aI = aE
		goto r
	}
	c5 = eG
	c6 = az
	c7 = aA
	c8 = aB
	c9 = aC
	da = aD
	db = aE
bX:
	ml = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ml {
		dc = c5
		bm = c6
		aF = c8
		aG = c9
		aH = da
		aI = db
		goto r
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mm
	if mm != 0 {
		dc = c5
		bm = c6
		aF = c8
		aG = c9
		aH = da
		aI = db
		goto r
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	dc = c5
	bm = c6
	aF = c8
	aG = c9
	aH = da
	aI = db
r:
	if aI == 0 {
		goto s
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mn {
		goto s
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mo
	if mo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aH == 0 {
		goto t
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mp {
		goto t
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mq
	if mq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < mr {
		goto u
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ms
	if ms != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mt {
		goto v
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mu
	if mu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	mv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mv {
		goto X
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mw
	if mw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
X:
	m.G0 = b + 160
	return dc
Y:
	az = l0
	aA = lU
	P = lV
	bl = lW
	Q = lX
	R = lY
	S = lZ
	aB = l2
	aC = l3
	aD = l4
	aE = l5
	goto f
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	if dd != 0 {
		i = dd
		goto bM
	}
	C = 0
	lU = C
	lV = C
	lW = 765
	lX = C
	lY = C
	lZ = C
	l2 = C
	l3 = C
	l4 = C
	l5 = C
	goto Y
Z:
	c1 = 0
	lU = i
	lV = lP
	lW = lQ
	lX = lR
	lY = lS
	lZ = lT
	l2 = c1
	l3 = c1
	l4 = c1
	l5 = c1
	goto Y
d:
	eF = 0
	lP = ax
	lQ = ay
	lR = eF
	lS = eF
	lT = eF
	goto Z
aa:
	ax = 0
	ay = 767
	goto d
bN:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bY
	}
	mG = m.G16
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, eL, mH)
	a = m.M
	if mI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eM = Fn1820(m, df)
	a = m.M
	if eM == 0 {
		goto aa
	}
	D = eM
	goto P
bO:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	dg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eN {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eN + 1
bZ:
	eO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eO {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eO + 1
b0:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	bo = dg
	eR = cc
	eS = b + 96
	eT = 2
	goto bP
bQ:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto b1
	}
	mO = m.G16
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, e1, mP)
	a = m.M
	if mQ == 0 {
		ax = ce
		ay = dh
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	e2 = Fn1820(m, di)
	a = m.M
	if e2 == 0 {
		ax = ce
		ay = dh
		goto d
	}
	aJ = e2
	goto R
bR:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e7
	e8 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	dj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[5])))
	mS = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mR, dj, mS)
	a = m.M
	if br == e7 {
		goto b2
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e9 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	T = br
b4:
	mW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mX = m.G21
	if mW == mX {
		goto b5
	}
	fg = T
	aK = 0
	fh = b + 100
	fi = -2147483647
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	fj = 0
	aL = Fn1810(m, fg, fh, fi, fj)
	a = m.M
	if aK == fj {
		goto w
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fk {
		goto w
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fl
	if fl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fn {
		goto ac
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = fo
	if fo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ac:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fp
	fq = 768
	if aL == fp {
		ax = fm
		ay = fq
		goto d
	}
	dm = 0
	dn = Fn1951(m, aL, dm, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	if dn != 0 {
		goto b7
	}
	fr = 0
	lP = dm
	lQ = fq
	lR = fr
	lS = fr
	lT = aL
	goto Z
b2:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto ad
	}
	mT = m.G16
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, fa, mU)
	a = m.M
	if mV != 0 {
		goto b8
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fb
	ax = fb
	ay = 768
	goto d
ad:
	dk = Fn1820(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	if dk != 0 {
		T = dk
		goto b4
	}
	ax = 0
	ay = 768
	goto d
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
b5:
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fc {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fc + 1
b9:
	fd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fd + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	fe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fe {
		goto ae
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ff
	if ff != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	fg = cg
	aK = cf
	fh = b + 96
	fi = 2
	goto b6
b7:
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fs {
		goto af
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ft
	if ft != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	l = dn
	goto bS
U:
	fA = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	do = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[6])))
	m6 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, m5, do, m6)
	a = m.M
	if ci == 0 {
		goto cb
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fB + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
cd:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fF
	fG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	dp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[2])))
	nb = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, na, dp, nb)
	a = m.M
	if bs == fF {
		goto ce
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fH {
		E = bs
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fH + 1
	E = bs
ah:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ng = m.G21
	if nf == ng {
		goto cf
	}
	bt = E
	fO = 0
	fP = b + 100
	fQ = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fO
	fR = 0
	bu = Fn1810(m, bt, fP, fQ, fR)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck == fR {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
x:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		goto ai
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fW
	if fW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ai:
	dr = 773
	if bu == 0 {
		d = c
		e = fU
		f = dr
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ni = m.G21
	if nh == ni {
		goto ch
	}
	f1 = b + 100
	aM = 0
	bv = ai
	f2 = -2147483647
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	f3 = 0
	u = Fn1810(m, bv, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	if aM == f3 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto aj
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		goto ak
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f9
	if f9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ak:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	if u == dt {
		d = c
		e = dt
		f = dr
		goto a
	}
	nj = m.G9
	if u == nj {
		goto al
	}
	nk = m.G10
	if u == nk {
		goto al
	}
	nl = m.G5
	if u != nl {
		goto cj
	}
al:
	nm = m.G9
	gc = base.B2i32(u == nm)
ck:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto am
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ge
	if ge != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gf
	if gc == gf {
		goto cl
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gg
	gh = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	du = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[7])))
	no = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, nn, du, no)
	a = m.M
	if bw == gg {
		goto cm
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gi {
		F = bw
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gi + 1
	F = bw
an:
	ns = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nt = m.G21
	if ns == nt {
		goto cn
	}
	bx = F
	gq = 0
	gr = b + 100
	gs = -2147483646
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gq
	gt = 0
	nu = Fn1810(m, bx, gr, gs, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nu
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == gt {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
z:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	gw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gw {
		goto ao
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gx
	if gx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ao:
	aj = 774
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if h == 0 {
		d = c
		e = co
		f = aj
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nv = m.G31
	if gy == nv {
		goto cp
	}
	nw = m.G32
	if gy != nw {
		goto cq
	}
	gz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gz != 2 {
		by = gz
		goto ap
	}
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gB {
		gC = gA
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gB + 1
	nx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gC = nx
cr:
	cp = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gD + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	dy = cp
	dz = dw
aq:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	U = dy
	V = dz
A:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gU = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[8])))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[9])))
	if gV < 1 {
		goto as
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if nJ != 44 {
		goto as
	}
	gW = m.G1
	gX = gV + -1
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[9]))) = gX
	G = *(*int32)(unsafe.Add(a, uint32(gW+887492+gX<<2)+2976))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 0
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cb
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(G))) = cb
	nK = m.Env.PyObject_Init(m, G, cr)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	aw = G
ct:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = U
	lp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lp {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lp + 1
cu:
	qx = m.G2
	b8 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[10])))
	qz = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[11])))
	qA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[12])))
	qB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[13])))
	qC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	s = Fn2001(m, qy, qx+963, qz, aw, qA, qB, qC)
	a = m.M
	if s == 0 {
		b9 = aw
		goto B
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lq {
		goto at
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lr
	if lr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	qD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qE = m.G31
	if qD != qE {
		goto cv
	}
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		lt = ei
		goto cw
	}
	ls = ei + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ls
	lt = ls
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	ek = lt
	lz = s
cx:
	if 1073741823 < ek {
		goto au
	}
	lA = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lA
	if lA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	el = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = el
	if el == 0 {
		goto av
	}
	lB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lB {
		c0 = el
		lC = lz
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lB + 1
	qG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c0 = qH
	lC = qG
cy:
	*(*int32)(unsafe.Add(a, uint32(c0)+20)) = lC
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = V
	lD = 0
	em = c0
	en = b + 152
	eo = lD
	ep = lD
	eq = U
	er = V
aw:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(en))) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lE
	c5 = em
	c6 = c
	c7 = i
	c8 = eo
	c9 = ep
	da = eq
	db = er
	goto bX
bT:
	m4 = m.Env.PyObject_GetAttr(m, l, fw)
	a = m.M
	ch = m4
	goto bU
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c = ch
	goto U
cb:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto ay
	}
	m7 = m.G16
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, fC, m8)
	a = m.M
	if m9 != 0 {
		goto cz
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fD
	d = c
	e = fD
	f = 773
	goto a
ay:
	fE = Fn1820(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fE
	if fE != 0 {
		goto cd
	}
	d = c
	e = t
	f = 773
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
az:
	d = c
	e = 0
	f = 773
	goto a
ce:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cA
	}
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, fI, nd)
	a = m.M
	if ne == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fJ = Fn1820(m, dp)
	a = m.M
	if fJ == 0 {
		goto az
	}
	E = fJ
	goto ah
cf:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	dq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fK {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fK + 1
cB:
	fL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fL {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fL + 1
cC:
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fM {
		goto aA
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fN
	if fN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	bt = dq
	fO = cj
	fP = b + 96
	fQ = 2
	goto cg
ch:
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fX {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fX + 1
cD:
	fY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fY {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fY + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto aB
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	f1 = b + 96
	aM = ds
	bv = cl
	f2 = 2
	goto ci
aC:
	d = c
	e = 0
	f = 774
	goto a
aD:
	es = c
	et = gQ
	eu = aj
	ev = 0
	ew = ak
	goto V
aE:
	ca = 0
	az = c
	aA = i
	P = lF
	bl = lG
	Q = ca
	R = ca
	S = ca
	aB = ca
	aC = ca
	aD = U
	aE = V
	goto f
av:
	lF = 0
	lG = 775
	goto aE
cv:
	ej = m.Env.PySequence_Tuple(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	if ej == 0 {
		goto av
	}
	qF = *(*int32)(unsafe.Add(a, uint32(s)))
	ek = qF
	lz = ej
	goto cx
B:
	lu = 775
	lv = m.G1
	Fn1817(m, lv+24879, lu, lv+1609)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lw {
		goto aF
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lx
	if lx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aF:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ly
	lF = ly
	lG = lu
	goto aE
c:
	cZ = 0
	ex = c
	ey = N
	ez = O
	eA = cZ
	eB = cZ
	eC = cZ
	eD = cZ
	eE = H
	goto W
aG:
	pW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	pX = m.G21
	if pW == pX {
		goto cF
	}
	b0 = ab
	a6 = 0
	ka = b + 100
	kb = -2147483646
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	kc = 0
	g = Fn1810(m, b0, ka, kb, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if a6 == kc {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
C:
	kf = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kf {
		goto aH
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kg
	if kg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aH:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	ac = 778
	if g == b1 {
		N = b1
		O = ac
		goto c
	}
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pY = m.G31
	if kh == pY {
		goto cH
	}
	pZ = m.G32
	if kh != pZ {
		goto cI
	}
	ki = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ki != 2 {
		b3 = ki
		goto aI
	}
	kj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kk {
		kl = kj
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kk + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kl = p0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	d4 = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	km = *(*int32)(unsafe.Add(a, uint32(d4)))
	if km <= 1073741823 {
		ks = km
		d7 = d4
		kt = b2
		goto aJ
	}
	d8 = d4
	d9 = b2
aK:
	ku = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ku {
		goto aL
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kv
	if kv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ad = d8
	K = d9
D:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cR
	a8 = m.Env.PySet_New(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	kI = 780
	if a8 == cR {
		ag = cR
		ah = kI
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if kJ == -1 {
		ag = cR
		ah = kI
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kK {
		goto aM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kL
	if kL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aM:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	if kJ < 2 {
		goto cK
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[15])))
	L = Fn1807(m, qg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	ec = 781
	if L == 0 {
		ag = a9
		ah = ec
		goto e
	}
	qh = m.G1
	cS = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cS == 0 {
		goto aN
	}
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[16])))
	qj = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	qk = m.G27
	if qj == qk {
		ae = cS
		goto cL
	}
	kM = Fn2013(m, cS, qi)
	a = m.M
	if kM == 0 {
		goto aN
	}
	ae = kM
cL:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[17])))
	ba = Fn1807(m, qm)
	a = m.M
	if ba == 0 {
		eh = a9
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	bb = Fn1810(m, ba, b+100, -2147483647, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	if bb == cT {
		lj = cT
		lk = ba
		goto aO
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kN {
		goto aP
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kO
	if kO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aP:
	qn = m.G1
	cU = 0
	cV = m.Env.PyObject_Repr(m, bb)
	a = m.M
	if cV == cU {
		eh = cU
		goto E
	}
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[16])))
	qp = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	qq = m.G27
	if qp == qq {
		af = cV
		goto cM
	}
	kP = Fn2013(m, cV, qo)
	a = m.M
	if kP == 0 {
		eh = cU
		goto E
	}
	af = kP
cM:
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto aQ
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aQ:
	kS = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qr
	qs = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qs
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	qt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(af)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(af)+16))
	kV = 25
	kW = 31
	kX = 2
	kY = 7
	bc = Fn1960(m, b+96, 4, qt+qu+44, kU<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kU)>>(uint(kX)%32))&kY|(kT<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kT)>>(uint(kX)%32))&kY))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	if bc == 0 {
		lj = cU
		lk = af
		goto aO
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kZ {
		goto aR
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k0
	if k0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	k1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < k1 {
		goto aS
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k2
	if k2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	qv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	qw = m.G21
	if qv == qw {
		goto cN
	}
	b6 = L
	ee = 0
	k7 = -2147483647
	k8 = b + 92
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	bd = Fn1810(m, b6, k8, k7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn1787(m, ee)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k9 {
		goto aT
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = la
	if la != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lc {
		goto aU
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ld
	if ld != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aU:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = le
	if bd == le {
		ag = lb
		ah = ec
		goto e
	}
	cX = 0
	Fn1853(m, bd, cX, cX, cX)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lf {
		goto aV
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg
	if lg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ag = cX
	ah = ec
e:
	cY = 0
	az = c
	aA = i
	P = ag
	bl = ah
	Q = cY
	R = cY
	S = cY
	aB = cY
	aC = H
	aD = ad
	aE = K
	goto f
cP:
	hx = b + 92
	hy = b + 100
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	dG = of
cQ:
	am = *(*int32)(unsafe.Add(a, uint32(dG)))
	if am == 0 {
		goto cR
	}
	og = m.G5
	if am != og {
		goto cS
	}
cR:
	hz = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if hz != 0 {
		dG = hz
		goto cQ
	}
	dH = 0
	aO = dH
	aP = dH
	aQ = dH
cT:
	oi = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[20])))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if hD == 0 {
		goto cU
	}
	ok = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, c, hC)
	a = m.M
	x = ok
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	if x != 0 {
		goto cW
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dX = om
aW:
	Fn1787(m, dX)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	pb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn1787(m, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
	pc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1787(m, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	pd = m.G4
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn1958(m, aN, pe)
	a = m.M
	if pf == cG {
		goto cX
	}
	iS = m.G1
	Fn1817(m, iS+18583, 789, iS+1609)
	a = m.M
	Fn1959(m, aN, b+152, b+156, b+148)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iT {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iT + 1
cY:
	pg = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[21])))
	ph = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if iV == 0 {
		goto cZ
	}
	pi = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, c, iU)
	a = m.M
	as = pi
c0:
	dY = 0
	if as == dY {
		cO = dY
		cP = dY
		goto F
	}
	pk = m.G1
	cH = m.Env.PyObject_Repr(m, as)
	a = m.M
	if cH == 0 {
		goto aX
	}
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[16])))
	pm = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	pn = m.G27
	if pm == pn {
		Y = cH
		goto c1
	}
	iW = Fn2013(m, cH, pl)
	a = m.M
	if iW == 0 {
		goto aX
	}
	Y = iW
c1:
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	iZ = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bM = Fn1960(m, b+96, 3, pq+47, i0<<25>>31+int32(uint32(i0)>>2)&7)
	a = m.M
	if bM == 0 {
		cI = Y
		goto G
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i1 {
		goto aZ
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i2
	if i2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aZ:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	pr = m.G12
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	bN = Fn1810(m, ps, b+92, -2147483647, dZ)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i3 {
		goto a0
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i4
	if i4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a0:
	i5 = 0
	if bN == i5 {
		cO = dZ
		cP = i5
		goto F
	}
	bO = 0
	Fn1853(m, bN, bO, bO, aW)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i6 {
		cI = bO
		goto G
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i7
	if i7 != 0 {
		cI = bO
		goto G
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	cI = bO
G:
	cO = cI
	cP = 0
F:
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	Fn1787(m, cO)
	a = m.M
	Fn1787(m, cP)
	a = m.M
	Fn1787(m, av)
	a = m.M
	Fn1961(m, bY, b+132, b+128, b+124)
	a = m.M
	Fn1959(m, bY, b+144, b+140, b+136)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jN <= 1073741823 {
		goto c2
	}
	aY = b + 136
	aZ = b + 124
	bZ = 791
	a0 = b + 144
	a1 = bY
	a2 = b + 140
	a3 = b + 128
	a4 = b + 132
h:
	pQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	pR = *(*int32)(unsafe.Add(a, uint32(a3)))
	pS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn1962(m, a1, pQ, pR, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	pU = *(*int32)(unsafe.Add(a, uint32(a2)))
	pV = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn1843(m, a1, pT, pU, pV)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = a5
	*(*int32)(unsafe.Add(a, uint32(a0))) = a5
	*(*int32)(unsafe.Add(a, uint32(aY))) = a5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a5
	j5 = bZ
c3:
	Fn1962(m, aN, aP, aO, aQ)
	a = m.M
	d = c
	e = 0
	f = j5
	goto a
c4:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto a1
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hs
	ht = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	dE = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[7])))
	ob = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dE, ob)
	a = m.M
	if bD == hs {
		goto c5
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hu {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hu + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	ab = bD
	goto aG
a2:
	hp = 0
	es = c
	et = hp
	eu = hn
	ev = hp
	ew = ho
	goto V
cj:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if gb < ga {
		hn = dr
		ho = ga
		goto a2
	}
	gc = gb
	goto ck
a3:
	if g6 == 0 {
		goto cP
	}
	nT = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[20])))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if g8 == 0 {
		goto c7
	}
	nV = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, c, g7)
	a = m.M
	v = nV
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	cs = 0
	bB = 777
	if v == cs {
		d = c
		e = cs
		f = bB
		goto a
	}
	g9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	dC = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[24])))
	nY = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, nX, dC, nY)
	a = m.M
	if bC == 0 {
		goto c9
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ha {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ha + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	al = bC
db:
	hd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+52))
	hf = *(*int32)(unsafe.Add(a, uint32(hd)+56))
	if hf == 0 {
		goto a4
	}
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	if hg == 0 {
		goto a4
	}
	n2 = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, v, al)
	a = m.M
	w = n2
a5:
	if w == 0 {
		d = c
		e = cs
		f = bB
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a7:
	n6 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[25])))
	n7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if hm == 0 {
		goto dc
	}
	n8 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, w, hl)
	a = m.M
	H = n8
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if H != 0 {
		goto c4
	}
	hn = bB
	ho = w
	goto a2
de:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gN
	g4 = m.G1
	if ak != 0 {
		goto df
	}
	g5 = 21920
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4 + g5
	nQ = m.G22
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, g4+45284, b+80)
	a = m.M
	goto aD
cl:
	nM = m.G9
	if i == nM {
		goto a8
	}
	nN = m.G10
	if i == nN {
		goto a8
	}
	nO = m.G5
	if i != nO {
		goto dh
	}
a8:
	nP = m.G9
	g6 = base.B2i32(i == nP)
	goto a3
cm:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto di
	}
	np = m.G16
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, gj, nq)
	a = m.M
	if nr == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gk = Fn1820(m, du)
	a = m.M
	if gk == 0 {
		goto aC
	}
	F = gk
	goto an
cn:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gl {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gl + 1
dj:
	gm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gm {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gm + 1
dk:
	gn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gn {
		goto a9
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gp
	if gp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	bx = dv
	gq = cm
	gr = b + 96
	gs = 3
	goto co
cq:
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j == 0 {
		d = c
		e = co
		f = aj
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gL {
		goto ba
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gM
	if gM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(nF)+112))
	ak = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ak == dA {
		gN = dA
		goto dl
	}
	bA = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bA
	if bA != 0 {
		goto dm
	}
	gN = 1
dl:
	gO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gO {
		goto bb
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gP
	if gP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bb:
	gQ = 0
	nG = Fn1963(m)
	a = m.M
	if nG == gQ {
		goto de
	}
	goto aD
dn:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gH {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gH + 1
do:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	gI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gI {
		dy = bz
		dz = cq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gI + 1
	dy = bz
	dz = cq
	goto aq
ap:
	if by < 3 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ny = m.G1
	nz = m.G22
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+104371, b+48)
	a = m.M
	d = c
	e = co
	f = aj
	goto a
cp:
	gE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gE == 2 {
		goto dn
	}
	by = gE
	goto ap
dp:
	dx = 0
	if by < dx {
		d = c
		e = dx
		f = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	gF = m.G1
	if by == 1 {
		goto dq
	}
	gG = 21920
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gF + gG
	nC = m.G22
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, gF+45284, b+64)
	a = m.M
	d = c
	e = dx
	f = aj
	goto a
dq:
	gG = 104833
	goto dr
dm:
	gR = 0
	nH = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	nI = Fn1957(m, nH)
	a = m.M
	if !(gR <= nI) {
		lI = c
		lJ = gR
		lK = aj
		lL = 0
		lM = ak
		lN = j
		goto bW
	}
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		U = bA
		V = ak
		goto A
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gT
	if gT != 0 {
		U = bA
		V = ak
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	U = bA
	V = ak
	goto A
as:
	nL = *(*int32)(unsafe.Add(a, uint32(cr)+152))
	gY = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, cr, 0)
	a = m.M
	if gY != 0 {
		aw = gY
		goto ct
	}
	gZ = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < g0 {
		b9 = gZ
		goto B
	}
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g1))) = g0 + 1
	b9 = g1
	goto B
dh:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if g2 <= g3 {
		g6 = g3
		goto a3
	}
	d = c
	e = g2
	f = 776
	goto a
df:
	g5 = 104833
	goto dg
c7:
	nW = m.Env.PyObject_GetAttr(m, c, g7)
	a = m.M
	v = nW
	goto c8
c9:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto bc
	}
	nZ = m.G16
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, hb, n0)
	a = m.M
	if n1 != 0 {
		goto ds
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hc
	d = c
	e = hc
	f = bB
	goto a
bc:
	dD = Fn1820(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	if dD == 0 {
		d = c
		e = cs
		f = bB
		goto a
	}
	al = dD
	goto db
ds:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
a4:
	if he == 0 {
		goto dt
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(he)+12))
	if n3 != 0 {
		n4 = Fn1821(m, v, al)
		a = m.M
		w = n4
		goto a5
	}
dt:
	n5 = Fn1822(m, v, al)
	a = m.M
	w = n5
	goto a5
dc:
	n9 = m.Env.PyObject_GetAttr(m, w, hl)
	a = m.M
	H = n9
	goto dd
c5:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto bd
	}
	oc = m.G16
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, hv, od)
	a = m.M
	if oe != 0 {
		goto du
	}
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hw
	N = hw
	O = 778
	goto c
bd:
	dF = Fn1820(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	if dF != 0 {
		ab = dF
		goto aG
	}
	N = 0
	O = 778
	goto c
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cS:
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = hA + 1
dv:
	dI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hB {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hB + 1
dw:
	oh = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	aO = am
	aP = dI
	aQ = oh
	goto cT
cU:
	ol = m.Env.PyObject_GetAttr(m, c, hC)
	a = m.M
	x = ol
	goto cV
cW:
	hE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+52))
	hG = *(*int32)(unsafe.Add(a, uint32(hE)+56))
	if hG == 0 {
		goto be
	}
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if hH == 0 {
		goto be
	}
	on = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, x, l1)
	a = m.M
	n = on
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	if n != 0 {
		goto dx
	}
	dX = 0
	goto aW
be:
	if hF == 0 {
		goto dy
	}
	oo = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	if oo != 0 {
		op = Fn1821(m, x, l1)
		a = m.M
		n = op
		goto bf
	}
dy:
	oq = Fn1822(m, x, l1)
	a = m.M
	n = oq
	goto bf
dx:
	hI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hI {
		goto bg
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ
	if hJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bg:
	or = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[25])))
	os = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hL == 0 {
		goto dz
	}
	ot = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, n, hK)
	a = m.M
	o = ot
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		dX = n
		goto aW
	}
	hM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hM {
		goto bh
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bh:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hO
	if aP == hO {
		goto H
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hP {
		goto H
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hQ
	if hQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hR {
		goto I
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hS
	if hS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dJ
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[26])))
	I = Fn1807(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	dK = 795
	if I == dJ {
		p = dJ
		q = dK
		goto b
	}
	ox = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oy = m.G21
	if ox == oy {
		goto dB
	}
	an = I
	bF = 0
	ct = hy
	cu = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	hZ = 0
	y = Fn1810(m, an, ct, cu, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1787(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h0 {
		goto bi
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h1
	if h1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bi:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dN
	if y == dN {
		p = dN
		q = dK
		goto b
	}
	oz = m.G9
	if y == oz {
		goto bj
	}
	oA = m.G10
	if y == oA {
		goto bj
	}
	oB = m.G5
	if y != oB {
		goto dC
	}
bj:
	oC = m.G9
	h4 = base.B2i32(y == oC)
dD:
	h5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h5 {
		goto bk
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h6
	if h6 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	if h4 != 0 {
		goto dE
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h7
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[15])))
	h8 = Fn1807(m, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h8
	aS = 796
	if h8 == h7 {
		goto L
	}
	oF = m.G1
	cv = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cv == 0 {
		goto L
	}
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[16])))
	oH = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	oI = m.G27
	if oH == oI {
		z = cv
		goto dF
	}
	h9 = Fn2013(m, cv, oG)
	a = m.M
	if h9 == 0 {
		goto L
	}
	z = h9
dF:
	oJ = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[21])))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if ib == 0 {
		goto dG
	}
	oL = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, c, ia)
	a = m.M
	ao = oL
dH:
	if ao != 0 {
		goto dI
	}
	ic = 0
	be = c
	bf = ic
	bg = aS
	bh = ic
	bi = z
	bj = bG
	bk = o
	goto g
dz:
	ou = m.Env.PyObject_GetAttr(m, n, hK)
	a = m.M
	o = ou
	goto dA
b:
	dW = 0
	be = c
	bf = p
	bg = q
	bh = dW
	bi = dW
	bj = dW
	bk = o
	goto g
dB:
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hV + 1
dJ:
	hW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hW {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hW + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	dL = 2
	dM = b + 96
	hX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hX {
		an = aR
		bF = bE
		ct = dM
		cu = dL
		goto K
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hY
	if hY != 0 {
		an = aR
		bF = bE
		ct = dM
		cu = dL
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	an = aR
	bF = bE
	ct = dM
	cu = dL
	goto K
dC:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if h3 < h2 {
		p = h2
		q = dK
		goto b
	}
	h4 = h3
	goto dD
L:
	dV = 0
	be = c
	bf = dV
	bg = aS
	bh = dV
	bi = dV
	bj = bG
	bk = o
	goto g
bl:
	be = c
	bf = 0
	bg = aS
	bh = ao
	bi = z
	bj = bG
	bk = o
	goto g
dE:
	oZ = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[20])))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if iF == 0 {
		goto dL
	}
	o1 = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, c, iE)
	a = m.M
	aq = o1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	cA = 0
	aU = 798
	if aq == cA {
		p = cA
		q = aU
		goto b
	}
	X = Fn1808(m, aq, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	if X == 0 {
		p = cA
		q = aU
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iG {
		goto bm
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iH
	if iH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bm:
	o3 = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[27])))
	o4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if iJ == 0 {
		goto dN
	}
	o5 = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, X, iI)
	a = m.M
	cB = o5
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	if cB == 0 {
		p = cA
		q = aU
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iK {
		goto bn
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iL
	if iL != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bn:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[28])))
	J = Fn1807(m, o8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == dR {
		p = dR
		q = aU
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pa = m.G21
	if o9 == pa {
		goto dP
	}
	ar = J
	cC = hy
	bK = 0
	cD = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	dU = Fn1810(m, ar, cC, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	Fn1787(m, bK)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iQ {
		goto bo
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iR
	if iR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bo:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	if dU == cE {
		p = cE
		q = aU
		goto b
	}
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	if bL == 0 {
		p = cE
		q = aU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = cB
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	em = bL
	en = b + 148
	eo = o
	ep = cF
	eq = cF
	er = cF
	goto aw
dG:
	oM = m.Env.PyObject_GetAttr(m, c, ia)
	a = m.M
	ao = oM
	goto dH
dI:
	oN = m.G1
	cw = m.Env.PyObject_Repr(m, ao)
	a = m.M
	if cw == 0 {
		goto bl
	}
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[16])))
	oP = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	oQ = m.G27
	if oP == oQ {
		W = cw
		goto dQ
	}
	id = Fn2013(m, cw, oO)
	a = m.M
	if id == 0 {
		goto bl
	}
	W = id
dQ:
	ie = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ie {
		goto bp
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ig
	if ig != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	dO = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	ih = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	oU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ij = 25
	ik = 31
	il = 2
	im = 7
	bH = Fn1960(m, b+96, 5, oU+oV+40, ii<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ii)>>(uint(il)%32))&im|(ih<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ih)>>(uint(il)%32))&im))
	a = m.M
	if bH == 0 {
		be = c
		bf = W
		bg = aS
		bh = 0
		bi = z
		bj = bG
		bk = o
		goto g
	}
	in = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < in {
		goto bq
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = io
	if io != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bq:
	ip = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ip {
		goto br
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iq
	if iq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
br:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oW = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	oX = m.G21
	if oW == oX {
		goto dR
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bI = ap
	dP = oY
	iv = -2147483647
	iw = hx
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	ix = 0
	aT = Fn1810(m, bI, iw, iv, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn1787(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iy {
		goto bs
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iz
	if iz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bs:
	iA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iA {
		goto bt
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iB
	if iB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bt:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dQ
	if aT == dQ {
		p = dQ
		q = aS
		goto b
	}
	cz = 0
	Fn1853(m, aT, cz, cz, cz)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iC {
		goto bu
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iD
	if iD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	p = cz
	q = aS
	goto b
dR:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ir {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ir + 1
dT:
	is = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < is {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = is + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	it = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < it {
		goto bv
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iu
	if iu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bv:
	bI = cy
	dP = cx
	iv = 2
	iw = b + 88
	goto dS
dL:
	o2 = m.Env.PyObject_GetAttr(m, c, iE)
	a = m.M
	aq = o2
	goto dM
dN:
	o6 = m.Env.PyObject_GetAttr(m, X, iI)
	a = m.M
	cB = o6
	goto dO
dP:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iM {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iM + 1
dV:
	iN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iN {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iN + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	dS = 2
	dT = b + 96
	iO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iO {
		ar = aV
		cC = dT
		bK = bJ
		cD = dS
		goto M
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iP
	if iP != 0 {
		ar = aV
		cC = dT
		bK = bJ
		cD = dS
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ar = aV
	cC = dT
	bK = bJ
	cD = dS
	goto M
bw:
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	aY = jW
	aZ = jX
	bZ = jY
	a0 = jZ
	a1 = j0
	a2 = j1
	a3 = j3
	a4 = j4
	goto h
aX:
	cO = 0
	cP = as
	goto F
cX:
	pt = m.G34
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = Fn1958(m, aN, pu)
	a = m.M
	if pv != 0 {
		goto dX
	}
	j5 = 789
	goto c3
cZ:
	pj = m.Env.PyObject_GetAttr(m, c, iU)
	a = m.M
	as = pj
	goto c0
dX:
	i8 = m.G1
	Fn1817(m, i8+18583, 789, i8+1609)
	a = m.M
	Fn1959(m, aN, b+148, b+156, b+152)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i9 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9 + 1
dY:
	cJ = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[15])))
	r = Fn1807(m, px)
	a = m.M
	if r == cJ {
		bU = cJ
		bV = cJ
		bW = cJ
		goto i
	}
	py = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[21])))
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if jb == 0 {
		goto dZ
	}
	pA = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, c, ja)
	a = m.M
	at = pA
d0:
	if at != 0 {
		goto d1
	}
	d2 = 0
bx:
	bU = 0
	bV = r
	bW = d2
i:
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn1787(m, bU)
	a = m.M
	Fn1787(m, bW)
	a = m.M
	Fn1787(m, aa)
	a = m.M
	Fn1787(m, aa)
	a = m.M
	Fn1787(m, bV)
	a = m.M
	Fn1961(m, bX, b+136, b+140, b+144)
	a = m.M
	Fn1959(m, bX, b+124, b+128, b+132)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if jE <= 1073741823 {
		goto d2
	}
	aY = b + 132
	aZ = b + 144
	bZ = 793
	a0 = b + 124
	a1 = bX
	a2 = b + 128
	a3 = b + 140
	a4 = b + 136
	goto h
dZ:
	pB = m.Env.PyObject_GetAttr(m, c, ja)
	a = m.M
	at = pB
	goto d0
by:
	bU = at
	bV = r
	bW = 0
	goto i
d1:
	pC = m.G1
	cK = m.Env.PyObject_Repr(m, at)
	a = m.M
	if cK == 0 {
		goto by
	}
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[16])))
	pE = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	pF = m.G27
	if pE == pF {
		A = cK
		goto d3
	}
	jc = Fn2013(m, cK, pD)
	a = m.M
	if jc == 0 {
		goto by
	}
	A = jc
d3:
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto bz
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = je
	if je != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bz:
	pG = m.G1
	cL = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cL == 0 {
		d2 = A
		goto bx
	}
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[16])))
	pI = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	pJ = m.G27
	if pI == pJ {
		Z = cL
		goto d4
	}
	jf = Fn2013(m, cL, pH)
	a = m.M
	if jf == 0 {
		d2 = A
		goto bx
	}
	Z = jf
d4:
	jg = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	jh = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	pM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jj = 25
	jk = 31
	jl = 2
	jm = 7
	bP = Fn1960(m, b+96, 4, pM+pN+43, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
	a = m.M
	if bP == 0 {
		bU = Z
		bV = r
		bW = A
		goto i
	}
	jn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jn {
		goto bA
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jo
	if jo != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jp {
		goto bB
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bB:
	pO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pP = m.G21
	if pO == pP {
		goto d5
	}
	au = r
	cM = hx
	cN = -2147483647
	bS = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	bT = Fn1810(m, au, cM, cN, 0)
	a = m.M
	Fn1787(m, bS)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jv {
		goto bC
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jw
	if jw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bC:
	jx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jx {
		goto bD
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jy
	if jy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bD:
	jz = 0
	if bT == jz {
		goto O
	}
	jA = 0
	Fn1853(m, bT, jA, jA, aX)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
O:
	jD = 0
	bU = jD
	bV = jD
	bW = jz
	goto i
d5:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jr {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = jr + 1
d6:
	js = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < js {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = js + 1
d7:
	d0 = 2
	d1 = b + 88
	jt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jt {
		au = bQ
		cM = d1
		cN = d0
		bS = bR
		goto N
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ju
	if ju != 0 {
		au = bQ
		cM = d1
		cN = d0
		bS = bR
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	au = bQ
	cM = d1
	cN = d0
	bS = bR
	goto N
d2:
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jF
	jG = b + 132
	jH = b + 128
	jI = b + 124
	jJ = b + 144
	jK = b + 140
	jL = b + 136
	jM = 793
	if jF != 0 {
		aY = jG
		aZ = jJ
		bZ = jM
		a0 = jI
		a1 = bX
		a2 = jH
		a3 = jK
		a4 = jL
		goto h
	}
	jW = jG
	jX = jJ
	jY = jM
	jZ = jI
	j0 = bX
	j1 = jH
	j2 = aX
	j3 = jK
	j4 = jL
	goto bw
c2:
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jO
	jP = b + 136
	jQ = b + 140
	jR = b + 144
	jS = b + 124
	jT = b + 128
	jU = b + 132
	jV = 791
	if jO != 0 {
		aY = jP
		aZ = jS
		bZ = jV
		a0 = jR
		a1 = bY
		a2 = jQ
		a3 = jT
		a4 = jU
		goto h
	}
	jW = jP
	jX = jS
	jY = jV
	jZ = jR
	j0 = bY
	j1 = jQ
	j2 = aW
	j3 = jT
	j4 = jU
	goto bw
cF:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < j6 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = j6 + 1
d8:
	j7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j7 + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cQ
	j8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j8 {
		goto bE
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = j9
	if j9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bE:
	b0 = cQ
	a6 = d3
	ka = b + 96
	kb = 3
	goto cG
cI:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k == 0 {
		N = b1
		O = ac
		goto c
	}
	kw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kw {
		goto bF
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kx
	if kx != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bF:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ea
	p8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(p8)+112))
	a7 = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	if a7 == ea {
		ky = ea
		goto ea
	}
	b5 = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if b5 != 0 {
		goto eb
	}
	ky = 1
ea:
	kz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kz {
		goto bG
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kA
	if kA != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bG:
	kB = 0
	p9 = Fn1963(m)
	a = m.M
	if p9 != 0 {
		N = kB
		O = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ky
	kC = m.G1
	if a7 != 0 {
		goto ec
	}
	kD = 21920
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kC + kD
	qa = m.G22
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, kC+45284, b+32)
	a = m.M
	N = kB
	O = ac
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(d7))) = ks + 1
	d8 = d7
	d9 = kt
	goto aK
ee:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	kq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kq {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = kq + 1
ef:
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= kr {
		d8 = d6
		d9 = b4
		goto aK
	}
	ks = kr
	d7 = d6
	kt = b4
	goto aJ
aI:
	if b3 < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	p1 = m.G1
	p2 = m.G22
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, p1+104371, b)
	a = m.M
	N = b1
	O = ac
	goto c
cH:
	kn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kn == 2 {
		goto ee
	}
	b3 = kn
	goto aI
eg:
	d5 = 0
	if b3 < d5 {
		N = d5
		O = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	ko = m.G1
	if b3 == 1 {
		goto eh
	}
	kp = 21920
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko + kp
	p5 = m.G22
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, ko+45284, b+16)
	a = m.M
	N = d5
	O = ac
	goto c
eh:
	kp = 104833
	goto ei
eb:
	kE = 0
	qd = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	qe = Fn1957(m, qd)
	a = m.M
	if kE <= qe {
		goto ej
	}
	kF = 0
	ex = c
	ey = kE
	ez = ac
	eA = kF
	eB = b5
	eC = k
	eD = kF
	eE = H
	goto W
ec:
	kD = 104833
	goto ed
ej:
	kG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kG {
		ad = b5
		K = a7
		goto D
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kH
	if kH != 0 {
		ad = b5
		K = a7
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ad = b5
	K = a7
	goto D
aN:
	ag = a9
	ah = 782
	goto e
bH:
	lo = 0
	az = c
	aA = i
	P = ll
	bl = lm
	Q = ln
	R = lo
	S = ae
	aB = lo
	aC = H
	aD = ad
	aE = K
	goto f
E:
	ll = eh
	lm = 782
	ln = 0
	goto bH
aO:
	ll = lj
	lm = 782
	ln = lk
	goto bH
cK:
	ef = 0
	eg = Fn1951(m, ad, ef, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eg
	lh = 785
	if eg == ef {
		ag = a9
		ah = lh
		goto e
	}
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	if b7 == 0 {
		ag = a9
		ah = lh
		goto e
	}
	li = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < li {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = li + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = eg
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = K
	em = b7
	en = b + 152
	eo = 0
	ep = H
	eq = ad
	er = K
	goto aw
cN:
	cW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < k3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = k3 + 1
el:
	k4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < k4 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = k4 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cW
	k5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k5 {
		goto bI
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k6
	if k6 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bI:
	b6 = cW
	ee = ed
	k7 = 2
	k8 = b + 88
	goto cO
}
func Fn5072(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, gE, b, c, gF, gG, cF, gH, gI, gJ, cG, gK, bz, T, gL, cH int32
	var bA, cI, bB, cJ, gM, k, l, n, cK, gN, bC, gO, aC, cL, cM, gP int32
	var gQ, gR, bD, U, gS, cN, gT, cO, gU, gV, r, cP, cQ, gW, gX, ai int32
	var aD, cR, cS, bE, bF, cT, cU, I, V, aY, aZ, cV, W, cW, cX, cY int32
	var cZ, c0, gY, c1, c2, X, gZ, c3, c4, bG, c5, g0, c6, c7, Y, c8 int32
	var c9, da, a0, g1, Z, db, g2, a1, bH, dc, dd, de, df, aE, aj, dg int32
	var dh, di, ak, dj, dk, dl, dm, dn, do, dp, dq, g3, g4, a2, dr, ds int32
	var bI, bJ, bK, dt, g5, bL, du, al, aF, bM, bN, bO, dv, dw, g6, bP int32
	var J, g7, dx, a3, dy, bQ, dz, g8, dA, bR, dB, dC, g9, am, ha, a4 int32
	var dD, dE, hb, dF, dG, dH, dI, hc, hd, dJ, bS, dK, dL, an, ao, ap int32
	var v, aq, s, t, a5, dM, bT, bU, bV, aG, aH, dN, dO, dP, dQ, dR int32
	var dS, dT, he, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bW, bX, bY, ar int32
	var bZ, b0, b1, b2, b3, a6, a7, d3, u, as, K, aI, aa, L, N, O int32
	var P, ab, ac, hf, hg, hh, hi, hj, b4, d4, d5, hk, b5, w, at, x int32
	var y, z, A, d6, a8, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, a9, em, en, eo, ep, eq, er, es, p, B, C, D int32
	var hl, et, hm, eu, hn, ho, hp, ev, hq, hr, hs, ht, Q, ew, ex, ey int32
	var ez, eA, eB, eC, hu, ba, eD, eE, b6, b7, b8, eF, hv, hw, eG, eH int32
	var b9, ca, bb, bc, bd, eI, be, bf, bg, aJ, aK, aL, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, hx, hy, hz, aM, aN, aO, cb, eR, eS, hA, hB, j int32
	var f, g, bh, eT, eU, bi, eV, eW, bj, eX, eY, R, cc, eZ, au, e0 int32
	var av, e1, E, d, e2, hC, cd, hD, aP, e3, e4, hE, hF, hG, e5, h int32
	var hH, hI, hJ, hK, e6, hL, e7, ce, e8, cf, cg, e9, fa, ch, fb, hM int32
	var aQ, fc, ci, cj, fd, hN, fe, ck, aw, hO, hP, hQ, bk, cl, ff, cm int32
	var fg, hR, fh, cn, fi, hS, fj, aR, co, hT, bl, fk, fl, hU, hV, bm int32
	var fm, fn, fo, fp, fq, fr, cp, fs, ad, ft, hW, fu, hX, fv, hY, hZ int32
	var ae, fw, fx, fy, fz, h0, h1, h2, bn, h3, fA, cq, h4, fB, h5, h6 int32
	var af, fC, cr, aS, fD, fE, h7, fF, h8, fG, h9, ia, q, bo, cs, ib int32
	var ic, id, ie, fH, fI, fJ, fK, fL, fM, fN, ig, fO, ct, ih, fP, ii int32
	var ij, cu, cv, ik, fQ, cw, il, fR, im, in, e, aT, io, ip, iq, ir int32
	var fS, fT, ag, fU, cx, fV, is, F, aU, it, fW, fX, i, o, ax, bp int32
	var fY, fZ, f0, G, cy, iu, f1, f2, cz, f3, aV, f4, cA, f5, aW, aX int32
	var f6, cB, f7, f8, f9, ga, bq, gb, gc, gd, ge, gf, gg, ay, br, bs int32
	var iv, iw, bt, gh, gi, gj, gk, gl, gm, cC, S, ah, gn, bu, gp, gq int32
	var gr, gs, gt, gu, az, aA, bv, gv, gw, bw, gx, gy, bx, gz, gA, ix int32
	var gB, iy, by, aB int32
	var gC, cD, cE, gD int64
	_, _ = hV, iw
	H = 0
	gE = m.G0
	b = gE - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gF {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	default:
		aB = H
	}
e:
	m.G0 = b + 48
	return aB
ag:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = am
	m.Env.PyObject_GC_Track(m, by)
	a = m.M
	aB = by
	goto e
l:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = iy
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5186(m, l0)
	a = m.M
	goto l
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gv {
		goto o
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gw
	if gw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bx == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	ix = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if ix == 0 {
		goto m
	}
	Fn5326(m, 1)
	a = m.M
	gB = m.G1
	Fn5173(m, gB+34052, aA, gB+1582)
	a = m.M
	goto m
a:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bi == 0 {
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		goto s
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eW
	if eW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bj == 0 {
		goto t
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eX {
		goto t
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eY
	if eY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto aV
	}
	eZ = 0
	E = eZ
	d = eZ
u:
	e2 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[33])))
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[34])))
	hD = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, cd, hD)
	a = m.M
	if aP == 0 {
		goto aW
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e3 {
		h = aP
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3 + 1
	h = aP
ah:
	if d == h {
		bl = 1
		goto v
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+84))
	if -1 < hI {
		goto w
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hJ&64 == 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < e6 {
		goto ai
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if hL&64 == 0 {
		goto ai
	}
	e7 = 1
	if d == h {
		aQ = e7
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ce == 0 {
		goto aX
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if 1 <= e8 {
		goto aY
	}
	fc = 0
aZ:
	bl = fc
v:
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto aj
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	if R == 0 {
		goto ak
	}
	hU = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if hU == E {
		goto ak
	}
	hV = m.Env.PyException_SetTraceback(m, R, E)
	a = m.M
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	if bm == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if E == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	if bl != 0 {
		goto a0
	}
	S = l1
	ah = 104
A:
	gn = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = j
	if bu == 0 {
		goto B
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gp {
		goto B
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gq
	if gq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if g == 0 {
		az = S
		aA = ah
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		az = S
		aA = ah
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		az = S
		aA = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	az = S
	aA = ah
	goto c
a1:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = k
	f = l
	g = n
	goto a
g:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eR {
		goto al
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = aM
	f = aN
	g = aO
	goto a
a2:
	hy = m.G4
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetObject(m, hz, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aM = k
	aN = l
	aO = n
	goto g
am:
	if aK == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if aJ == 0 {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		goto E
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	if aL == 0 {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eN {
		goto F
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	if eO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < eQ {
		goto m
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = eQ + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aJ = be
	aK = bf
	aL = bg
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if 1073741823 < ca {
		be = bb
		bf = bc
		bg = bd
		goto n
	}
	eI = ca + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eI
	if eI != 0 {
		be = bb
		bf = bc
		bg = bd
		goto n
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	be = bb
	bf = bc
	bg = bd
	goto n
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gD
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eF
	hv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hv
	if l2 == eF {
		j = b6
		f = b7
		g = b8
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eG < 1073741824 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	be = b6
	bf = b7
	bg = b8
	goto n
h:
	if p == 0 {
		aJ = B
		aK = C
		aL = D
		goto am
	}
	hl = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[35])))
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	if eu != 0 {
		goto a4
	}
	hn = m.Env.PyObject_Call(m, p, et, int32(0))
	a = m.M
	Q = hn
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	if Q == ey {
		j = B
		f = C
		g = D
		goto a
	}
	ez = Fn5332(m, l0, Q, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ez == 1 {
		goto a5
	}
	if ez != 0 {
		j = B
		f = C
		g = D
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(eC)))
	b9 = eC
	ca = hu
	bb = B
	bc = C
	bd = D
	goto an
a6:
	if aa == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	if ab == ef {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ei
	if ac == ei {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aI
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	if a9 == em {
		goto J
	}
	en = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < en {
		goto J
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo
	if eo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if P == 0 {
		goto K
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if K == 0 {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < er {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = es
	if es != 0 {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = as
	B = L
	C = N
	D = O
	goto h
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = at
	if a8 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		goto L
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	if A == 0 {
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		goto M
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if w == 0 {
		j = x
		f = y
		g = z
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		j = x
		f = y
		g = z
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		j = x
		f = y
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
	f = y
	g = z
	goto a
N:
	hf = m.G9
	if u == hf {
		goto ar
	}
	hg = m.G10
	if u == hg {
		goto ar
	}
	hh = m.G5
	if u != hh {
		goto a7
	}
ar:
	hi = m.G9
	b4 = base.B2i32(u == hi)
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto as
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if b4 < 0 {
		w = K
		at = aI
		x = L
		y = N
		z = O
		A = P
		goto d
	}
	if b4 != 0 {
		goto a6
	}
	hk = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5203(m, hk, aa, ab, ac)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	w = K
	at = aI
	x = L
	y = N
	z = O
	A = P
	goto d
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cE
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	if l2 == ar {
		w = a7
		at = a6
		x = bW
		y = bX
		z = bY
		A = b3
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d3 {
		u = l2
		as = b1
		K = a7
		aI = a6
		aa = bZ
		L = bW
		N = bX
		O = bY
		P = b3
		ab = b0
		ac = b2
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d3 + 1
	u = l2
	as = b1
	K = a7
	aI = a6
	aa = bZ
	L = bW
	N = bX
	O = bY
	P = b3
	ab = b0
	ac = b2
	goto N
aS:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cD
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cD
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 != 0 {
		goto a9
	}
	a5 = 0
	Fn5151(m, a5)
	a = m.M
	Fn5151(m, a5)
	a = m.M
	Fn5151(m, a5)
	a = m.M
	dM = m.G1
	Fn5173(m, dM+34035, 105, dM+1582)
	a = m.M
	Fn5327(m, l1, b+36, b+40, b+32)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	aG = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if aG == a5 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	aH = Fn5212(m, aq, aG)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	if aH == 0 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	dR = Fn5332(m, l0, aH, b+44)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
av:
	if dR == 1 {
		goto ba
	}
	if dR != 0 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dU
	u = he
	as = dU
	K = s
	aI = t
	aa = bT
	L = an
	N = ao
	O = ap
	P = v
	ab = bU
	ac = bV
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bP = g6
bb:
	J = *(*int32)(unsafe.Add(a, uint32(bP)))
	if J == 0 {
		goto bc
	}
	g7 = m.G5
	if J != g7 {
		goto bd
	}
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if dx != 0 {
		bP = dx
		goto bb
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	dA = a3
	bR = a3
	dB = a3
be:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		am = al
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dC + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = g9
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dB
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	hb = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[36])))
	if dF == 0 {
		goto bg
	}
	dG = m.G1
	dH = dF + -1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[36]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dG+920676+dH<<2+1040)))
	m.Env.X_Py_NewReference(m, dI)
	a = m.M
	by = dI
	goto ag
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gC
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dt
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g5
	if l2 == dt {
		aM = bI
		aN = bJ
		aO = bK
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < du {
		al = l2
		aF = bL
		bM = bI
		bN = bJ
		bO = bK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = du + 1
	al = l2
	aF = bL
	bM = bI
	bN = bJ
	bO = bK
	goto O
aQ:
	gG = m.G5
	if l2 == gG {
		goto bh
	}
	cF = 101
	if l2 == 0 {
		az = l1
		aA = cF
		goto c
	}
	gH = m.G1
	gI = m.G12
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetString(m, gJ, gH+27105)
	a = m.M
	az = l1
	aA = cF
	goto c
bh:
	cG = b + 12
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bz = gK
bi:
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if T == 0 {
		goto bj
	}
	gL = m.G5
	if T != gL {
		goto bk
	}
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cH != 0 {
		bz = cH
		goto bi
	}
	bA = 0
	k = bA
	l = bA
	n = bA
bl:
	cK = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	bC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
	gO = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bC, gO)
	a = m.M
	if aC == 0 {
		goto bm
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	U = aC
bo:
	gS = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[38])))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cO == 0 {
		goto bp
	}
	gU = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, U, cN)
	a = m.M
	r = gU
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto ax
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gX = m.G21
	if gW == gX {
		goto br
	}
	I = 0
	V = r
	aY = cG
	aZ = -2147483648
Q:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	W = Fn5166(m, V, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if I == cV {
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cY {
		goto ay
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	if cZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	if W == c0 {
		j = k
		f = l
		g = n
		goto a
	}
	gY = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[39])))
	X = m.Env.X_PyType_Lookup(m, c1, c2)
	a = m.M
	if X == 0 {
		goto a1
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if c3 != 0 {
		goto bs
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c4 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	c5 = X
bu:
	g0 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[40])))
	Y = m.Env.X_PyType_Lookup(m, c6, c7)
	a = m.M
	if Y == 0 {
		goto a2
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+136))
	if c9 != 0 {
		goto bv
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = da + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = Y
	db = c8
bx:
	g2 = m.G21
	if db == g2 {
		goto by
	}
	aE = Z
	aj = 0
	dg = cG
	dh = -2147483648
bz:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = Fn5166(m, aE, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	if aj == di {
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto S
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
az:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	if ak == dn {
		aM = k
		aN = l
		aO = n
		goto g
	}
	do = Fn5332(m, l0, ak, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto aA
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if do == 1 {
		goto bA
	}
	if do != 0 {
		aM = k
		aN = l
		aO = n
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = g3
	aF = g4
	bM = k
	bN = l
	bO = n
	goto O
bk:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cI + 1
bB:
	bB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cJ + 1
bC:
	gM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	k = T
	l = bB
	n = gM
	goto bl
bm:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aB
	}
	gP = m.G16
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cM, gQ)
	a = m.M
	if gR != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = k
	f = l
	g = n
	goto a
aB:
	bD = Fn5176(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	if bD == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	U = bD
	goto bo
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bp:
	gV = m.Env.PyObject_GetAttr(m, U, cN)
	a = m.M
	r = gV
	goto bq
br:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR + 1
bE:
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	bE = 1
	bF = b + 8
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		I = aD
		V = ai
		aY = bF
		aZ = bE
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		I = aD
		V = ai
		aY = bF
		aZ = bE
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = aD
	V = ai
	aY = bF
	aZ = bE
	goto Q
bs:
	bG = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, X, W, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	if bG == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	c5 = bG
	goto bu
bv:
	a0 = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, Y, W, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	if a0 == 0 {
		aM = k
		aN = l
		aO = n
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = a0
	db = g1
	goto bx
by:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dc + 1
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dd + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto aC
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	aE = a1
	aj = bH
	dg = b + 8
	dh = 1
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto T
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dy + 1
bI:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dz + 1
bJ:
	g8 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	dA = J
	bR = g8
	dB = bQ
	goto be
bg:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[41])))
	dJ = m.Env.X_PyObject_GC_New(m, hd)
	a = m.M
	if dJ != 0 {
		by = dJ
		goto ag
	}
	bS = 0
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		aB = bS
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		aB = bS
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aB = bS
	goto e
ba:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto l
a9:
	if v == 0 {
		goto U
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto U
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if t == 0 {
		goto V
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	if s == dZ {
		goto W
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = aq
	B = an
	C = ao
	D = ap
	goto h
a7:
	hj = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	b4 = hj
	goto a8
a4:
	ho = m.G1
	hp = m.Env.Py_EnterRecursiveCall(m, ho+11065)
	a = m.M
	if hp != 0 {
		goto aD
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, p, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		Q = ev
		goto ao
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq != 0 {
		goto aD
	}
	hr = m.G1
	hs = m.G19
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+43629)
	a = m.M
aD:
	Q = 0
	goto ao
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ba == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eD {
		goto X
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eE
	if eE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto l
a3:
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eH
	b9 = l2
	ca = eH
	bb = b6
	bc = b7
	bd = b8
	goto an
aV:
	au = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	e0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e0 + 1
bK:
	av = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	if av == 0 {
		E = 0
		d = au
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e1 {
		E = av
		d = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e1 + 1
	E = av
	d = au
	goto u
aW:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aE
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, e4, hF)
	a = m.M
	if hG != 0 {
		goto bL
	}
	S = l1
	ah = 106
	goto A
aE:
	e5 = Fn5176(m, cd)
	a = m.M
	if e5 != 0 {
		h = e5
		goto ah
	}
	S = l1
	ah = 106
	goto A
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
w:
	hT = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	bl = hT
	goto v
ai:
	if e6&67108864 == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= ci {
		goto bM
	}
	co = 0
aF:
	bl = co
	goto v
f:
	fc = aQ
	goto aZ
aX:
	ch = d
bN:
	if ch == 0 {
		goto bO
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if fb != h {
		ch = fb
		goto bN
	}
	aQ = e7
	goto f
aY:
	cf = ce + 16
	cg = e8 + -1
bP:
	e9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	fa = base.B2i32(e9 == h)
	if e9 == h {
		aQ = fa
		goto f
	}
	if cg != 0 {
		cf = cf + 4
		cg = cg + -1
		goto bP
	}
	aQ = fa
	goto f
bO:
	hM = m.G18
	aQ = base.B2i32(h == hM)
	goto f
bM:
	cj = h + 16
	fd = ci
bQ:
	hN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if d == hN {
		goto bR
	}
	fe = fd + -1
	if fe != 0 {
		cj = cj + 4
		fd = fe
		goto bQ
	}
	ck = 0
bS:
	aw = *(*int32)(unsafe.Add(a, uint32(h+16+ck<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if -1 < hP {
		goto i
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if hQ&64 == 0 {
		goto i
	}
	bk = 1
	if d == aw {
		aR = bk
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cl == 0 {
		goto bT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if ff < 1 {
		goto i
	}
	cm = cl + 16
	fg = ff
bU:
	hR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if hR == aw {
		aR = bk
		goto j
	}
	fh = fg + -1
	if fh == 0 {
		goto i
	}
	cm = cm + 4
	fg = fh
	goto bU
bR:
	co = 1
	goto aF
j:
	co = aR
	goto aF
bV:
	aR = 0
	goto j
i:
	fj = ck + 1
	if fj != ci {
		ck = fj
		goto bS
	}
	goto bV
bT:
	cn = d
bW:
	if cn == 0 {
		goto bX
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if fi != aw {
		cn = fi
		goto bW
	}
	aR = bk
	goto j
bX:
	hS = m.G18
	if aw == hS {
		aR = bk
		goto j
	}
	goto i
a0:
	fs = m.G1
	Fn5173(m, fs+34035, 104, fs+1582)
	a = m.M
	Fn5327(m, l1, b+36, b+40, b+32)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ft {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	hW = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[42])))
	hX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if fv == 0 {
		goto bZ
	}
	hY = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, ad, fu)
	a = m.M
	ae = hY
b0:
	fw = 107
	if ae != 0 {
		goto b1
	}
	i = 0
	o = fw
b:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	if i == bp {
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto Y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	G = *(*int32)(unsafe.Add(a, uint32(f0)))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(f0))) = cy
	if G == cy {
		goto b2
	}
	iu = m.G5
	if G != iu {
		goto b3
	}
b2:
	if G == 0 {
		goto Z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	f5 = 0
	aW = f5
	aX = f5
	f6 = cy
b4:
	Fn5327(m, ax, b+28, b+20, b+24)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f7 {
		goto aG
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = f8
	if f8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aG:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = f6
	if bq == f9 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aa:
	if aX == 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gd {
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge
	if ge != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	if aW == 0 {
		goto ac
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gf {
		goto ac
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg
	if gg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bs == 0 {
		goto aH
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if iv == ay {
		goto aH
	}
	iw = m.Env.PyException_SetTraceback(m, bs, ay)
	a = m.M
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = bs
	if bt == 0 {
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto ad
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ad:
	if br == 0 {
		goto ae
	}
	gj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gj {
		goto ae
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gk
	if gk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if ay == 0 {
		goto af
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gl {
		goto af
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gm
	if gm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	S = ax
	ah = o
	goto A
bZ:
	hZ = m.Env.PyObject_GetAttr(m, ad, fu)
	a = m.M
	ae = hZ
	goto b0
b1:
	fx = m.Env.PyObject_Size(m, ae)
	a = m.M
	if fx == -1 {
		i = ae
		o = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto aI
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	if fx != 1 {
		h0 = m.Env.PyThreadState_Get(m)
		a = m.M
		h1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		Fn5203(m, h0, h1, ad, h2)
		a = m.M
		bn = 0
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
		i = bn
		o = 108
		goto b
	}
	h3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[42])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if fB == 0 {
		goto b5
	}
	h5 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, cq, fA)
	a = m.M
	af = h5
b6:
	fC = 110
	if af != 0 {
		goto b7
	}
	i = 0
	o = fC
	goto b
b5:
	h6 = m.Env.PyObject_GetAttr(m, cq, fA)
	a = m.M
	af = h6
	goto b6
b7:
	cr = 0
	aS = Fn5309(m, af, cr, cr)
	a = m.M
	if aS == cr {
		i = af
		o = fC
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	h7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[43])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if fG == 0 {
		goto b8
	}
	h9 = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, aS, fF)
	a = m.M
	q = h9
b9:
	bo = 0
	cs = 111
	if q == bo {
		i = bo
		o = cs
		goto b
	}
	ib = m.G9
	if q == ib {
		goto aK
	}
	ic = m.G10
	if q == ic {
		goto aK
	}
	id = m.G5
	if q != id {
		goto ca
	}
aK:
	ie = m.G9
	fI = base.B2i32(q == ie)
cb:
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	if fI == 0 {
		goto cc
	}
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		cv = fL
		goto aM
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	cv = fN
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	ik = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[44])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	il = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if fR == 0 {
		goto cd
	}
	im = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, cw, fQ)
	a = m.M
	e = im
ce:
	aT = 112
	if e == 0 {
		i = bo
		o = aT
		goto b
	}
	io = m.G9
	if e == io {
		goto aN
	}
	ip = m.G10
	if e == ip {
		goto aN
	}
	iq = m.G5
	if e != iq {
		goto cf
	}
aN:
	ir = m.G9
	fT = base.B2i32(e == ir)
cg:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if fT != 0 {
		goto ch
	}
	if 1073741823 < ag {
		goto aO
	}
	fU = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		F = cx
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = is
k:
	aU = 0
	it = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5208(m, it, aU, aU, F)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fW {
		i = aU
		o = aT
		goto b
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fX
	if fX != 0 {
		i = aU
		o = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	i = aU
	o = aT
	goto b
b8:
	ia = m.Env.PyObject_GetAttr(m, aS, fF)
	a = m.M
	q = ia
	goto b9
ca:
	fH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= fH {
		fI = fH
		goto cb
	}
	i = q
	o = cs
	goto b
cc:
	ig = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[45])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if fP == 0 {
		goto ci
	}
	ii = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, ct, fO)
	a = m.M
	cu = ii
cj:
	if cu == 0 {
		i = bo
		o = cs
		goto b
	}
	cv = cu
	goto aM
ci:
	ij = m.Env.PyObject_GetAttr(m, ct, fO)
	a = m.M
	cu = ij
	goto cj
cd:
	in = m.Env.PyObject_GetAttr(m, cw, fQ)
	a = m.M
	e = in
	goto ce
cf:
	fS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fS {
		fT = fS
		goto cg
	}
	i = e
	o = aT
	goto b
ch:
	if 1073741823 < ag {
		F = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	if ag == 1073741823 {
		F = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		F = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = e
	goto k
b3:
	cz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f3 + 1
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aV != 0 {
		goto cl
	}
	cA = 0
aP:
	aW = cA
	aX = cz
	f6 = G
	goto b4
cl:
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f4 {
		cA = aV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = f4 + 1
	cA = aV
	goto aP
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, kN, b, c, kO, kP, d5, kQ, kR, kS, c0, d6, kT, kU, d7, kV int32
	var kW, kX, r, kY, bm, kZ, k0, c1, k1, k2, k3, d8, V, k4, k5, k6 int32
	var k7, k8, c2, d9, ea, k9, bn, eb, ec, aP, ed, la, lb, lc, ld, le int32
	var bo, ee, ef, eg, eh, ei, ej, c3, ek, el, b0, em, en, eo, lf, c4 int32
	var lg, bp, ep, eq, lh, li, lj, c5, c6, bq, c7, lk, ll, lm, c8, ln int32
	var lo, lp, c9, er, da, lq, lr, aQ, db, ls, lt, lu, lv, dc, dd, de int32
	var df, es, et, lw, lx, aR, eu, ly, lz, lA, lB, ev, ew, ex, ey, lC int32
	var W, lD, lE, dg, lF, lG, lH, dh, lI, lJ, lK, ez, di, dj, dk, eA int32
	var dl, lL, lM, dm, dn, lN, lO, lP, lQ, eB, eC, ai, lR, lS, b1, do int32
	var eD, eE, eF, eG, eH, br, eI, aS, lT, lU, lV, bs, eJ, eK, eL, eM int32
	var lW, eN, lX, eO, lY, lZ, dp, eP, eQ, l3, dq, l4, bt, eR, eS, l5 int32
	var l6, l7, eT, X, l8, eU, l9, eV, ma, mb, Q, eW, eX, mc, md, b2 int32
	var b3, eY, eZ, e0, e1, e2, aT, e3, bu, e4, e5, e6, e7, e8, e9, me int32
	var fa, mf, mg, I, dr, fb, mh, mi, mj, fc, mk, ml, mm, bv, mn, mo int32
	var mp, mq, b4, bw, mr, ms, aj, mt, fd, mu, fe, mv, mw, ak, ff, fg int32
	var mx, my, aU, fh, Y, fi, fj, fk, fl, mz, mA, b5, ds, fm, fn, fo int32
	var fp, fq, dt, fr, bx, n, fs, ft, fu, b6, fv, mB, mC, fw, fx, by int32
	var fy, mD, fz, du, fA, fB, bz, mE, mF, mG, mH, fC, fD, mI, mJ, mK int32
	var bA, fE, dv, fF, dw, fG, fH, bB, bC, fI, w, fJ, fK, fL, dx, mL int32
	var dy, aV, bD, fM, fN, fO, mM, fP, fQ, mN, mO, mP, mQ, mR, al, am int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aW, bE, bF, dz, b7 int32
	var mS, mT, o, mU, mV, mW, Z, mX, mY, b8, dA, f2, f3, f4, f5, dB int32
	var bG, f6, f7, bH, f8, f9, ga, gb, gc, gd, mZ, m0, m1, x, ge, m2 int32
	var m3, m4, an, m5, m6, dC, dD, gf, gg, gh, gi, bI, dE, gj, gk, gl int32
	var bJ, gm, gn, gp, gq, dF, m7, m8, aa, m9, na, b9, dG, gr, gs, gt int32
	var gu, dH, gv, bK, gw, aX, gx, gy, gz, nb, nc, aY, nd, ne, ab, nf int32
	var ng, ca, dI, gA, gB, gC, gD, bL, dJ, gE, gF, aZ, gG, gH, gI, gJ int32
	var gK, gL, nh, ni, nj, nk, nl, nm, nn, a0, a1, a2, gM, gN, dK, bM int32
	var a3, a4, a5, gO, gP, no, dL, aw, np, gQ, dM, gR, dN, gS, nq, bN int32
	var bO, bP, ax, gT, nr, ns, nt, nu, a6, gU, gV, gW, gX, gY, gZ, nv int32
	var nw, nx, ny, nz, nA, nB, cb, g0, g1, a7, a8, a9, ba, bb, bc, bd int32
	var g2, g3, nC, ao, nD, nE, dO, dP, g4, g5, dQ, dR, g6, g7, cc, cd int32
	var bQ, nF, nG, nH, ce, be, g8, g9, ha, hb, hc, hd, he, hf, dS, hg int32
	var hh, ay, az, aA, aB, aC, aD, aE, hi, hj, nI, nJ, bR, hk, hl, nK int32
	var nL, nM, nN, nO, nP, cf, hm, hn, ho, hp, aF, hq, hr, nQ, nR, bS int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, ap int32
	var y, z, A, B, s, C, hH, nS, nT, nU, bf, nV, hI, nW, nX, nY int32
	var hJ, nZ, n0, n1, n2, aG, hK, hL, hM, hN, hO, hP, hQ, n3, hR, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, hS, R, aq, ar, bT, as, bg, at int32
	var od, oe, of, og, oh, dT, hT, hU, oi, oj, ok, ol, dU, ac, ad, bh int32
	var ae, af, hV, cg, hW, hX, hY, hZ, h0, h1, h2, h3, h4, ch, h5, h6 int32
	var h7, ci, h8, h9, ia, cj, ib, ic, id, ck, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, ip, J, K, t, om, iq, on, ir, oo, op, oq, is int32
	var or, os, ot, ou, aH, it, iu, iv, iw, ix, iy, ov, ow, ox, oy, oz int32
	var oA, oB, cl, iz, iA, dV, dW, cm, cn, iB, aI, aJ, p, aK, L, aL int32
	var co, iC, iD, iE, cp, iF, iG, iH, cq, iI, iJ, iK, oC, iL, oD, iM int32
	var oE, oF, oG, iN, oH, oI, oJ, oK, cr, iO, iP, oL, bU, iQ, iR, l int32
	var i, cs, iS, iT, ct, iU, iV, cu, iW, iX, iY, oM, oN, oO, bi, oP int32
	var iZ, oQ, oR, oS, i0, oT, oU, oV, oW, N, i1, i2, i3, i4, oX, oY int32
	var oZ, o0, o1, dX, i5, i6, o2, o3, o4, o5, dY, cv, i7, i8, i9, cw int32
	var ja, jb, jc, cx, jd, je, jf, cy, o6, jg, cz, cA, jh, ji, jj, jk int32
	var jl, jm, S, T, j, ag, D, cB, jn, jo, jp, cC, jq, jr, js, cD int32
	var jt, ju, jv, o7, jw, o8, jx, o9, pa, pb, jy, pc, pd, pe, pf, cE int32
	var jz, jA, pg, bV, jB, jC, jD, cF, ph, cG, cH, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, q, k, d, O, u, cI, jQ, jR, cJ int32
	var jS, jT, cK, jU, jV, jW, pi, pj, pk, bj, pl, jX, pm, pn, po, jY int32
	var pp, pq, pr, ps, P, jZ, j0, j1, j2, pt, pu, pv, pw, px, dZ, j3 int32
	var j4, py, pz, pA, pB, d0, j5, cL, pC, cM, cN, j6, j7, j8, j9, cO int32
	var ka, kb, cP, kc, kd, ke, cQ, kf, kg, kh, cR, ki, kj, kk, cS, pD int32
	var kl, cT, cU, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, ah, aM int32
	var U, au, kx, pE, pF, d1, ky, kz, pG, bW, bX, kA, kB, kC, kD, pH int32
	var f, g, e, h, cV, kE, kF, E, F, v, G, cW, kG, kH, bk, bY int32
	var aN, bZ, cX, kI, kJ, pI, kK, aO, bl, av, pJ, kL, kM int32
	var d2, d3, d4, cY, cZ int64
	_, _, _ = mH, mK, mP
	H = 0
	kN = m.G0
	b = kN - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kO {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	case 3:
		goto bQ
	case 4:
		goto bR
	case 5:
		goto bS
	case 6:
		goto bT
	default:
		kL = b
		kM = H
	}
bU:
	m.G0 = kL + 112
	return kM
f:
	pJ = *(*int32)(unsafe.Add(a, uint32(av)+108))
	kL = av
	kM = pJ
	goto bU
i:
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = -1
	Fn6535(m, aO)
	a = m.M
	av = bl
	goto f
m:
	cX = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	if cX == 0 {
		goto u
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kI {
		goto u
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kJ
	if kJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
u:
	pI = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	if pI == 0 {
		aO = bk
		bl = aN
		goto i
	}
	Fn6705(m, 0)
	a = m.M
	kK = m.G1
	Fn6522(m, kK+93909, bZ, kK+2465)
	a = m.M
	aO = bk
	bl = aN
	goto i
c:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if cW == 0 {
		bk = E
		bY = F
		aN = v
		bZ = G
		goto m
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kG {
		bk = E
		bY = F
		aN = v
		bZ = G
		goto m
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kH
	if kH != 0 {
		bk = E
		bY = F
		aN = v
		bZ = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	bk = E
	bY = F
	aN = v
	bZ = G
	goto m
a:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if cV == 0 {
		E = f
		F = g
		v = e
		G = h
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kE {
		E = f
		F = g
		v = e
		G = h
		goto c
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kF
	if kF != 0 {
		E = f
		F = g
		v = e
		G = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	E = f
	F = g
	v = e
	G = h
	goto c
p:
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < kD {
		aO = l0
		bl = b
		goto i
	}
	pH = m.G5
	*(*int32)(unsafe.Add(a, uint32(pH))) = kD + 1
	aO = l0
	bl = b
	goto i
v:
	kA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kA {
		f = l0
		g = l1
		e = b
		h = bX
		goto a
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kB
	if kB != 0 {
		f = l0
		g = l1
		e = b
		h = bX
		goto a
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	f = l0
	g = l1
	e = b
	h = bX
	goto a
g:
	kx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	pE = m.G5
	if kx == pE {
		goto as
	}
	pF = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if pF != 0 {
		goto as
	}
	d1 = 0
	Fn6558(m, kx, d1, d1, d1)
	a = m.M
	f = ah
	g = aM
	e = U
	h = 208
	goto a
at:
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
	ah = ks
	aM = kt
	U = ku
	au = kv
	goto g
d:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cI == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cJ == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if cK == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
y:
	jW = m.G1
	Fn6522(m, jW+93836, 201, jW+2465)
	a = m.M
	Fn6703(m, k, d+104, d+96, d+100)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = pk
	bj = m.Env.PyTuple_FromArray(m, d+48, int32(3))
	a = m.M
	if bj == 0 {
		goto z
	}
	pl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(pl)+64))
	if jX != 0 {
		goto bV
	}
	pm = m.Env.PyObject_Call(m, u, bj, int32(0))
	a = m.M
	P = pm
au:
	jZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jZ {
		goto av
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j0
	if j0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	j1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j1 {
		goto aw
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j2
	if j2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aw:
	if P == 0 {
		goto z
	}
	pt = m.G9
	if P == pt {
		goto ax
	}
	pu = m.G10
	if P == pu {
		goto ax
	}
	pv = m.G5
	if P != pv {
		goto bW
	}
ax:
	pw = m.G9
	dZ = base.B2i32(P == pw)
bX:
	j3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j3 {
		goto ay
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j4
	if j4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	if dZ < 0 {
		goto z
	}
	if dZ != 0 {
		goto bY
	}
	py = m.Env.PyThreadState_Get(m)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(d)+104))
	pA = *(*int32)(unsafe.Add(a, uint32(d)+96))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+100))
	Fn6553(m, py, pz, pA, pB)
	a = m.M
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d0
z:
	j5 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(j5)))
	pC = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(j5))) = pC
	cM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if cL == 0 {
		goto A
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j6 {
		goto A
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j7
	if j7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
A:
	if cN == 0 {
		goto B
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j8 {
		goto B
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j9
	if j9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
B:
	cO = 201
	if cM == 0 {
		f = q
		g = k
		e = d
		h = cO
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ka {
		f = q
		g = k
		e = d
		h = cO
		goto a
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kb
	if kb != 0 {
		f = q
		g = k
		e = d
		h = cO
		goto a
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	f = q
	g = k
	e = d
	h = cO
	goto a
az:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	q = jK
	k = jL
	d = jM
	O = jN
	u = jP
	goto d
q:
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(jD)))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(jD))) = ph
	cG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cF == 0 {
		goto C
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jE {
		goto C
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jF
	if jF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
C:
	if cH == 0 {
		goto D
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jG {
		goto D
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jH
	if jH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
D:
	if cG == 0 {
		q = l0
		k = l1
		d = b
		O = c
		u = i
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jI {
		q = l0
		k = l1
		d = b
		O = c
		u = i
		goto d
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jJ
	if jJ != 0 {
		q = l0
		k = l1
		d = b
		O = c
		u = i
		goto d
	}
	jK = l0
	jL = l1
	jM = b
	jN = c
	jO = cG
	jP = i
	goto az
j:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if cB == 0 {
		goto E
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jn {
		goto E
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jo
	if jo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
E:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = jp
	cC = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if cC == jp {
		goto F
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jq {
		goto F
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jr
	if jr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = js
	cD = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if cD == js {
		goto G
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jt {
		goto G
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ju
	if ju != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
G:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = jv
	if D == jv {
		ah = S
		aM = T
		U = j
		au = ag
		goto g
	}
	o7 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[46])))
	o8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(o8)+64))
	if jx != 0 {
		goto bZ
	}
	o9 = m.Env.PyObject_Call(m, D, jw, int32(0))
	a = m.M
	cE = o9
aA:
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = cE
	jz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jz {
		bV = cE
		goto b0
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jA
	if jA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b1:
	pg = *(*int32)(unsafe.Add(a, uint32(j)+84))
	bV = pg
b0:
	if bV != 0 {
		goto b2
	}
	f = S
	g = T
	e = j
	h = 201
	goto a
b:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs == 0 {
		goto H
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iS {
		goto H
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iT
	if iT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
H:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ct == 0 {
		goto I
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iU {
		goto I
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iV
	if iV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cu == 0 {
		goto J
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iW {
		goto J
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iX
	if iX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
J:
	iY = m.G1
	Fn6522(m, iY+93836, 202, iY+2465)
	a = m.M
	Fn6703(m, l1, b+100, b+96, b+104)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oO
	bi = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if bi == 0 {
		goto q
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oP)+64))
	if iZ != 0 {
		goto b3
	}
	oQ = m.Env.PyObject_Call(m, l, bi, int32(0))
	a = m.M
	N = oQ
aB:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i1 {
		goto aC
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i2
	if i2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	i3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i3 {
		goto aD
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i4
	if i4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aD:
	if N == 0 {
		goto q
	}
	oX = m.G9
	if N == oX {
		goto aE
	}
	oY = m.G10
	if N == oY {
		goto aE
	}
	oZ = m.G5
	if N != oZ {
		goto b4
	}
aE:
	o0 = m.G9
	dX = base.B2i32(N == o0)
b5:
	i5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i5 {
		goto aF
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i6
	if i6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	if dX < 0 {
		goto q
	}
	if dX != 0 {
		goto b6
	}
	o2 = m.Env.PyThreadState_Get(m)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6553(m, o2, o3, o4, o5)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dY
	goto q
n:
	co = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if co == 0 {
		goto K
	}
	iC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iC {
		goto K
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iD
	if iD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
K:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = iE
	cp = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if cp == iE {
		goto L
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iF {
		goto L
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iG
	if iG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
L:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = iH
	cq = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if cq == iH {
		goto M
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iI {
		goto M
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iJ
	if iJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
M:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = iK
	if L == iK {
		S = aI
		T = aJ
		j = p
		ag = aK
		D = aL
		goto j
	}
	oC = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[46])))
	oD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(oD)+64))
	if iM != 0 {
		goto b7
	}
	oE = m.Env.PyObject_Call(m, L, iL, int32(0))
	a = m.M
	cr = oE
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = cr
	iO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iO {
		bU = cr
		goto b8
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iP
	if iP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b9:
	oL = *(*int32)(unsafe.Add(a, uint32(p)+72))
	bU = oL
b8:
	if bU == 0 {
		q = aI
		k = aJ
		d = p
		O = aK
		u = aL
		goto d
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iQ {
		goto aH
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iR
	if iR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 0
	S = aI
	T = aJ
	j = p
	ag = aK
	D = aL
	goto j
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if 1073741823 < dW {
		aI = l0
		aJ = l1
		p = b
		aK = c
		L = cm
		aL = cn
		goto n
	}
	iB = dW + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iB
	if iB != 0 {
		aI = l0
		aJ = l1
		p = b
		aK = c
		L = cm
		aL = cn
		goto n
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	aI = l0
	aJ = l1
	p = b
	aK = c
	L = cm
	aL = cn
	goto n
h:
	if t == 0 {
		aI = l0
		aJ = l1
		p = b
		aK = c
		L = J
		aL = K
		goto n
	}
	om = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[46])))
	on = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(on)+64))
	if ir != 0 {
		goto ca
	}
	oo = m.Env.PyObject_Call(m, t, iq, int32(0))
	a = m.M
	aH = oo
aJ:
	it = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < it {
		goto aK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iu
	if iu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	if aH == 0 {
		l = J
		i = K
		goto b
	}
	iv = Fn6702(m, l0, aH, b+108)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iw {
		goto aL
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ix
	if ix != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aL:
	if iv == 1 {
		goto cb
	}
	if iv != 0 {
		l = J
		i = K
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ov = *(*int32)(unsafe.Add(a, uint32(iy)))
	dV = iy
	dW = ov
	cm = J
	cn = K
	goto aI
aM:
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	J = im
	K = in
	t = io
	goto h
cc:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ch == 0 {
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h5 {
		goto N
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = h6
	if h6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
N:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h7
	ci = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ci == h7 {
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < h8 {
		goto O
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = h9
	if h9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
O:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ia
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cj == ia {
		goto P
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ib {
		goto P
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ic
	if ic != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
P:
	id = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bT
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ie
	if ck == ie {
		goto Q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ig {
		goto Q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ih
	if ih != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
Q:
	if aq == 0 {
		goto R
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ii {
		goto R
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ij
	if ij != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if at == 0 {
		J = ar
		K = as
		t = bg
		goto h
	}
	ik = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ik {
		J = ar
		K = as
		t = bg
		goto h
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = il
	if il != 0 {
		J = ar
		K = as
		t = bg
		goto h
	}
	im = ar
	in = as
	io = bg
	ip = at
	goto aM
aN:
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	l = h2
	i = h3
	goto b
k:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = bh
	if cg == 0 {
		goto S
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hW {
		goto S
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hX
	if hX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
S:
	if ac == 0 {
		goto T
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hY {
		goto T
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hZ
	if hZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	if af == 0 {
		l = ad
		i = ae
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h0 {
		l = ad
		i = ae
		goto b
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h1
	if h1 != 0 {
		l = ad
		i = ae
		goto b
	}
	h2 = ad
	h3 = ae
	h4 = af
	goto aN
U:
	od = m.G9
	if R == od {
		goto aO
	}
	oe = m.G10
	if R == oe {
		goto aO
	}
	of = m.G5
	if R != of {
		goto cd
	}
aO:
	og = m.G9
	dT = base.B2i32(R == og)
ce:
	hT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	if dT < 0 {
		ac = aq
		ad = ar
		bh = bT
		ae = as
		af = at
		goto k
	}
	if dT != 0 {
		goto cc
	}
	oi = m.Env.PyThreadState_Get(m)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6553(m, oi, oj, ok, ol)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dU
	ac = aq
	ad = ar
	bh = bT
	ae = as
	af = at
	goto k
e:
	hH = m.G1
	Fn6522(m, hH+93836, ap, hH+2465)
	a = m.M
	Fn6703(m, l1, b+104, b+96, b+100)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nU
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if bf == 0 {
		ac = y
		ad = z
		bh = A
		ae = B
		af = C
		goto k
	}
	nV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nV)+64))
	if hI != 0 {
		goto cf
	}
	nW = m.Env.PyObject_Call(m, s, bf, int32(0))
	a = m.M
	aG = nW
aQ:
	hK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hK {
		goto aR
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hL
	if hL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	hM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aS:
	if aG == 0 {
		ac = y
		ad = z
		bh = A
		ae = B
		af = C
		goto k
	}
	hO = Fn6702(m, l0, aG, b+108)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hP {
		goto aT
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hQ
	if hQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	if hO == 1 {
		goto cg
	}
	if hO != 0 {
		ac = y
		ad = z
		bh = A
		ae = B
		af = C
		goto k
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hR
	R = n3
	aq = y
	ar = z
	bT = A
	as = B
	bg = hR
	at = C
	goto U
aU:
	hF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hF {
		f = l0
		g = l1
		e = b
		h = b7
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hG
	if hG != 0 {
		f = l0
		g = l1
		e = b
		h = b7
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = l0
	g = l1
	e = b
	h = b7
	goto a
aV:
	hD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hD {
		q = l0
		k = l1
		d = b
		O = c
		u = o
		goto d
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hE
	if hE != 0 {
		q = l0
		k = l1
		d = b
		O = c
		u = o
		goto d
	}
	jK = l0
	jL = l1
	jM = b
	jN = c
	jO = x
	jP = o
	goto az
ch:
	ho = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ho {
		goto aW
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hp
	if hp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aW:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	hq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hq + 1
ci:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hr
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	bS = m.Env.PyObject_VectorcallMethod(m, nR, b+48, int32(-2147483647), hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	hs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hs {
		goto aX
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ht
	if ht != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if bS != 0 {
		goto cj
	}
	ap = 206
	y = ay
	z = az
	A = aA
	B = aB
	s = aC
	C = aD
	goto e
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bc
	nK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nK
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bb
	nL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9
	nN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = nP
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cf == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	av = b
	goto f
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	hi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hi {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hi + 1
cl:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	bR = m.Env.PyObject_VectorcallMethod(m, nJ, b+48, int32(-2147483647), hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	hk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hk {
		goto aZ
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hl
	if hl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	if bR != 0 {
		goto ch
	}
	ap = 205
	y = ay
	z = az
	A = aA
	B = aB
	s = aC
	C = aD
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g3 {
		ao = a7
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = g3 + 1
	nC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ao = nC
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	nD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	nE = m.G21
	if nD == nE {
		goto cn
	}
	cc = b + 48 | 4
	cd = -2147483645
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	nF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nH
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = Fn6515(m, ce, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if bQ == 0 {
		goto Y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g8 {
		goto Y
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g9
	if g9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a0:
	hc = 204
	if be == 0 {
		ap = hc
		y = a8
		z = a9
		A = ba
		B = bb
		s = bc
		C = bd
		goto e
	}
	hd = Fn6702(m, l0, be, b+108)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < he {
		goto a1
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hf
	if hf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	if hd == 1 {
		goto ck
	}
	if hd != 0 {
		ap = hc
		y = a8
		z = a9
		A = ba
		B = bb
		s = bc
		C = bd
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hg {
		goto a2
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = hh
	if hh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = a8
	az = a9
	aA = ba
	aB = bb
	aC = bc
	aD = bd
	goto aY
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gO {
		goto a3
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gP
	if gP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a3:
	no = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dL = no
co:
	aw = *(*int32)(unsafe.Add(a, uint32(dL)))
	if aw == 0 {
		goto cp
	}
	np = m.G5
	if aw != np {
		goto cq
	}
cp:
	gQ = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if gQ != 0 {
		dL = gQ
		goto co
	}
	dM = 0
	bN = dM
	bO = dM
	bP = dM
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dK
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	gT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gT {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gT + 1
cs:
	nr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	a6 = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	gU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gU {
		goto a4
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gV
	if gV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	gW = 203
	if a6 == 0 {
		ap = gW
		y = bN
		z = a3
		A = bO
		B = a4
		s = a5
		C = bP
		goto e
	}
	gX = Fn6702(m, l0, a6, b+108)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gY {
		goto a5
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gZ
	if gZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	if gX == 1 {
		goto ct
	}
	if gX != 0 {
		ap = gW
		y = bN
		z = a3
		A = bO
		B = a4
		s = a5
		C = bP
		goto e
	}
	nv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a7 = nv
	a8 = bN
	a9 = a3
	ba = bO
	bb = a4
	bc = a5
	bd = bP
	goto W
r:
	gM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gM {
		l = a0
		i = a1
		goto b
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gN
	if gN == 0 {
		h2 = a0
		h3 = a1
		h4 = a2
		goto aN
	}
	l = a0
	i = a1
	goto b
o:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	b7 = 201
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[50])))
	o = Fn6701(m, aW, mT)
	a = m.M
	if o == dz {
		f = l0
		g = l1
		e = b
		h = b7
		goto a
	}
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mW = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[51])))
	Z = Fn6701(m, mV, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if Z == 0 {
		goto aU
	}
	mX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mY = m.G21
	if mX == mY {
		goto cu
	}
	dB = 0
	bG = Z
	f6 = b + 52
	f7 = -2147483648
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	bH = Fn6515(m, bG, f6, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	Fn6492(m, dB)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto a6
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a6:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	if bH == ga {
		goto aU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gb {
		goto a7
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gc
	if gc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a7:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gd
	Fn6700(m, l1, b+92, b+88, b+84)
	a = m.M
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m1 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[50])))
	x = Fn6701(m, m0, m1)
	a = m.M
	if x == gd {
		q = l0
		k = l1
		d = b
		O = c
		u = o
		goto d
	}
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ge
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[51])))
	an = Fn6701(m, m3, m4)
	a = m.M
	if an == ge {
		goto aV
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m6 = m.G21
	if m5 == m6 {
		goto cw
	}
	bI = an
	dE = 0
	gj = b + 52
	gk = -2147483648
cx:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	bJ = Fn6515(m, bI, gj, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	Fn6492(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a8:
	if bJ == 0 {
		goto aV
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gp {
		goto a9
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gq
	if gq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
a9:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dF
	Fn6700(m, l1, b+80, b+76, b+72)
	a = m.M
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[52])))
	aa = Fn6511(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if aa == dF {
		l = x
		i = o
		goto b
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	na = m.G21
	if m9 == na {
		goto cy
	}
	dH = dF
	gv = b + 52
	bK = aa
	gw = -2147483648
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	aX = Fn6515(m, bK, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	Fn6492(m, dH)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gx {
		goto ba
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gy
	if gy != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gz
	if aX == gz {
		l = x
		i = o
		goto b
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[53])))
	aY = Fn6701(m, aX, nc)
	a = m.M
	if aY == 0 {
		l = x
		i = o
		goto b
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[54])))
	ab = Fn6701(m, aX, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	if ab == 0 {
		a0 = x
		a1 = o
		a2 = aY
		goto r
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ng = m.G21
	if nf == ng {
		goto cA
	}
	bL = ab
	dJ = 0
	gE = b + 52
	gF = -2147483648
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	aZ = Fn6515(m, bL, gE, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn6492(m, dJ)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gG {
		goto bb
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gH
	if gH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gI
	if aZ == gI {
		a0 = x
		a1 = o
		a2 = aY
		goto r
	}
	gJ = Fn6702(m, l0, aZ, b+108)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if gJ == 1 {
		goto cC
	}
	if gJ != 0 {
		a0 = x
		a1 = o
		a2 = aY
		goto r
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dK = nh
	bM = aX
	a3 = x
	a4 = o
	a5 = aY
	goto Z
bd:
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	aW = fZ
	bE = f0
	bF = f1
	goto o
cD:
	fW = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	fX = b + 100
	if fW != 0 {
		aW = bB
		bE = fX
		bF = bC
		goto o
	}
	fY = n
	fZ = bB
	f0 = fX
	f1 = bC
	goto bd
cE:
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	if fT <= 1073741823 {
		goto cF
	}
	aW = bD
	bE = b + 104
	bF = aV
	goto o
l:
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		f = l0
		g = l1
		e = b
		h = am
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		f = l0
		g = l1
		e = b
		h = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	f = l0
	g = l1
	e = b
	h = am
	goto a
be:
	lR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lS = m.G21
	if lR == lS {
		goto cG
	}
	eH = b + 48 | 4
	br = ai
	eI = -2147483645
	aS = 0
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	lT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lV
	bs = Fn6515(m, br, eH, eI)
	a = m.M
	if aS == 0 {
		goto aa
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aa:
	eL = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eL {
		goto bf
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eM
	if eM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bs != 0 {
		goto cI
	}
	E = l0
	F = l1
	v = b
	G = 106
	goto c
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cZ
	lM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cZ
	lO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lO
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cZ
	if l2 == dm {
		l = dn
		i = dl
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eB < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aI = l0
	aJ = l1
	p = b
	aK = c
	L = dn
	aL = dl
	goto n
bS:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	lD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = cY
	dg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cY
	lG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lG
	dh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = W
	lI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lK
	ez = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W
	di = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = W
	dj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cY
	if l2 == W {
		ac = di
		ad = dh
		bh = dj
		ae = dg
		af = dk
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eA {
		R = l2
		aq = di
		ar = dh
		bT = dj
		as = dg
		bg = ez
		at = dk
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eA + 1
	R = l2
	aq = di
	ar = dh
	bT = dj
	as = dg
	bg = ez
	at = dk
	goto U
bR:
	et = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d4
	lx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	eu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = d4
	lz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lz
	lB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lB
	ev = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aR
	ew = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	ex = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aR
	ey = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aR
	if l2 != 0 {
		ay = ew
		az = eu
		aA = ex
		aB = et
		aC = ev
		aD = ey
		goto aY
	}
	ap = 204
	y = ew
	z = eu
	A = ex
	B = et
	s = ev
	C = ey
	goto e
bQ:
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d3
	lr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aQ
	db = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = d3
	lt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lt
	lv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lv
	dc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	dd = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aQ
	de = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aQ
	if l2 != 0 {
		goto cK
	}
	ap = 203
	y = dd
	z = db
	A = de
	B = da
	s = dc
	C = df
	goto e
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bq
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = d2
	ll = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = d2
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lp
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bq
	if l2 == bq {
		a0 = c8
		a1 = c7
		a2 = c9
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < er {
		dK = l2
		bM = c6
		a3 = c8
		a4 = c7
		a5 = c9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = er + 1
	dK = l2
	bM = c6
	a3 = c8
	a4 = c7
	a5 = c9
	goto Z
cL:
	eo = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[55])))
	c4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[56])))
	lg = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lf, c4, lg)
	a = m.M
	if bp == 0 {
		goto cM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ep {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ep + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	ai = bp
	goto be
bO:
	if l2 != 0 {
		goto p
	}
	f = l0
	g = l1
	e = b
	h = 103
	goto a
bN:
	kP = m.G5
	if l2 == kP {
		goto cO
	}
	d5 = 101
	if l2 == 0 {
		f = l0
		g = l1
		e = b
		h = d5
		goto a
	}
	kQ = m.G1
	kR = m.G12
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	m.Env.PyErr_SetString(m, kS, kQ+57674)
	a = m.M
	f = l0
	g = l1
	e = b
	h = d5
	goto a
cO:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kT = m.G11
	kU = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[57])))
	if d6 == kT {
		goto cP
	}
	kV = m.G33
	if d6 != kV {
		goto cQ
	}
cP:
	kW = Fn6704(m, c0, d7)
	a = m.M
	r = kW
cR:
	if r != 0 {
		goto cS
	}
	f = l0
	g = l1
	e = b
	h = 102
	goto a
cQ:
	kX = m.Env.PyObject_GetItem(m, c0, d7)
	a = m.M
	r = kX
	goto cR
cS:
	kY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[58])))
	kZ = m.G5
	if bm != kZ {
		goto cT
	}
	k0 = m.G5
	if r != k0 {
		goto s
	}
	bn = 0
t:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto bg
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bg:
	if bn == 0 {
		goto cL
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed + 1
cU:
	la = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lc
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	bo = m.Env.PyObject_VectorcallMethod(m, le, b+48, int32(-2147483644), int32(0))
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto bh
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bh:
	eg = 103
	if bo == 0 {
		f = l0
		g = l1
		e = b
		h = eg
		goto a
	}
	eh = Fn6702(m, l0, bo, b+108)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ei {
		goto bi
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ej
	if ej != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bi:
	if eh == 1 {
		goto cV
	}
	if eh != 0 {
		f = l0
		g = l1
		e = b
		h = eg
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto p
cW:
	k9 = m.Env.PyUnicode_Equal(m, r, bm)
	a = m.M
	bn = base.B2i32(k9 == 0)
	goto t
s:
	d8 = 102
	V = m.Env.PyObject_RichCompare(m, r, bm, int32(3))
	a = m.M
	if V == 0 {
		al = r
		am = d8
		goto l
	}
	k4 = m.G9
	if V == k4 {
		goto bj
	}
	k5 = m.G10
	if V == k5 {
		goto bj
	}
	k6 = m.G5
	if V != k6 {
		goto cX
	}
bj:
	k7 = m.G9
	c2 = base.B2i32(V == k7)
cY:
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto bk
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ea
	if ea != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	if 0 <= c2 {
		bn = c2
		goto t
	}
	al = r
	am = d8
	goto l
cT:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k1 = m.G29
	if c1 == k1 {
		goto s
	}
	k2 = m.G28
	if c1 != k2 {
		goto cZ
	}
	if r != bm {
		goto s
	}
	bn = 0
	goto t
cZ:
	k3 = m.G27
	if c1 != k3 {
		goto s
	}
	if r != bm {
		goto cW
	}
	bn = 0
	goto t
cX:
	k8 = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	c2 = k8
	goto cY
cV:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b0 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	av = b
	goto f
cM:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto bl
	}
	lh = m.G16
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eq, li)
	a = m.M
	if lj != 0 {
		goto c0
	}
	E = l0
	F = l1
	v = b
	G = 106
	goto c
bl:
	c5 = Fn6525(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	if c5 != 0 {
		ai = c5
		goto be
	}
	E = l0
	F = l1
	v = b
	G = 106
	goto c
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
cK:
	es = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < es {
		a7 = l2
		a8 = dd
		a9 = db
		ba = de
		bb = da
		bc = dc
		bd = df
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = es + 1
	a7 = l2
	a8 = dd
	a9 = db
	ba = de
	bb = da
	bc = dc
	bd = df
	goto W
cJ:
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eC
	dV = l2
	dW = eC
	cm = dn
	cn = dl
	goto aI
cG:
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < eD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = eD + 1
c1:
	eE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eE + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto bm
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bm:
	eH = b + 48
	br = b1
	eI = 4
	aS = do
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	lW = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[60])))
	lX = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if eO == 0 {
		goto c3
	}
	lY = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, bs, eN)
	a = m.M
	dp = lY
c4:
	if dp != 0 {
		goto c5
	}
	f = l0
	g = l1
	e = b
	h = 107
	goto a
c3:
	lZ = m.Env.PyObject_GetAttr(m, bs, eN)
	a = m.M
	dp = lZ
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dp
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eP
	eQ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[55])))
	dq = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[61])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, l3, dq, l4)
	a = m.M
	if bt == eP {
		goto c6
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eR {
		X = bt
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eR + 1
	X = bt
bn:
	l8 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[62])))
	l9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if eV == 0 {
		goto c7
	}
	ma = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, X, eU)
	a = m.M
	Q = ma
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q != 0 {
		goto c9
	}
	bW = X
	bX = 108
	goto v
c6:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto bo
	}
	l5 = m.G16
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, eS, l6)
	a = m.M
	if l7 != 0 {
		goto da
	}
	f = l0
	g = l1
	e = b
	h = 108
	goto a
bo:
	eT = Fn6525(m, dq)
	a = m.M
	if eT != 0 {
		X = eT
		goto bn
	}
	f = l0
	g = l1
	e = b
	h = 108
	goto a
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
c7:
	mb = m.Env.PyObject_GetAttr(m, X, eU)
	a = m.M
	Q = mb
	goto c8
c9:
	eW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eW {
		goto bp
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eX
	if eX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bp:
	mc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	md = m.G21
	if mc == md {
		goto db
	}
	e2 = b + 52
	aT = 0
	e3 = -2147483648
	bu = Q
dc:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	e5 = Fn6515(m, bu, e2, e3)
	a = m.M
	if aT == e4 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e8 {
		goto bq
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = e9
	if e9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if e5 != 0 {
		goto dd
	}
	f = l0
	g = l1
	e = b
	h = 108
	goto a
db:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eY + 1
de:
	eZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eZ + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto br
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	e2 = b + 48
	aT = b2
	e3 = 1
	bu = b3
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5
	me = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < fa {
		goto dg
	}
	mf = m.G5
	*(*int32)(unsafe.Add(a, uint32(mf))) = fa + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	mg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = mg
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		f = l0
		g = l1
		e = b
		h = 112
		goto a
	}
	dr = 112
	fb = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[63])))
	mi = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[64])))
	mj = m.Env.PyDict_SetItem(m, I, mh, mi)
	a = m.M
	if mj < 0 {
		al = I
		am = dr
		goto l
	}
	fc = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[65])))
	ml = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[66])))
	mm = m.Env.PyDict_SetItem(m, I, mk, ml)
	a = m.M
	if mm < 0 {
		al = I
		am = dr
		goto l
	}
	bv = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[67])))
	mo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[68])))
	mp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[55])))
	mq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69])))
	b4 = Fn6519(m, bv+776592, 8, mn, c, mo, mp, mq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	if b4 == 0 {
		al = I
		am = dr
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = I
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
	if bw == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[61])))
	aj = Fn6511(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	if aj == 0 {
		bk = l0
		bY = l1
		aN = b
		bZ = 200
		goto m
	}
	mt = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[70])))
	mu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if fe == 0 {
		goto dh
	}
	mv = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aj, fd)
	a = m.M
	ak = mv
di:
	if ak != 0 {
		goto dj
	}
	f = l0
	g = l1
	e = b
	h = 200
	goto a
dh:
	mw = m.Env.PyObject_GetAttr(m, aj, fd)
	a = m.M
	ak = mw
	goto di
dj:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto bs
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[71])))
	aU = Fn6511(m, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	fh = 200
	if aU == 0 {
		bW = ak
		bX = fh
		goto v
	}
	Y = Fn6513(m, ak, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if Y == 0 {
		bW = ak
		bX = fh
		goto v
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fi {
		goto bt
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fj
	if fj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bt:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fk {
		goto bu
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fl
	if fl != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mA = m.G21
	if mz == mA {
		goto dk
	}
	fq = b + 52
	dt = 0
	fr = -2147483648
	bx = Y
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dt
	n = Fn6515(m, bx, fq, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	Fn6492(m, dt)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fs {
		goto bv
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ft
	if ft != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bv:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	b6 = 200
	if n == fu {
		f = l0
		g = l1
		e = b
		h = b6
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mB = m.G31
	if fv == mB {
		goto dm
	}
	mC = m.G32
	if fv != mC {
		goto dn
	}
	fw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fw != 2 {
		bz = fw
		goto bw
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fy {
		fz = fx
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fy + 1
	mD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fz = mD
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	du = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(du)))
	if fA <= 1073741823 {
		dw = du
		fG = fA
		fH = by
		goto bx
	}
	bB = du
	bC = by
by:
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if fI <= 1073741823 {
		goto cD
	}
	aW = bB
	bE = b + 100
	bF = bC
	goto o
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fm {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fm + 1
dp:
	fn = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fn {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fn + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fo {
		goto bz
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fp
	if fp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	fq = b + 48
	dt = ds
	fr = 1
	bx = b5
	goto dl
dn:
	w = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	fJ = 200
	if w == 0 {
		E = l0
		F = l1
		v = b
		G = fJ
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		goto bA
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bA:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	mL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	aV = m.T0[dy].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	if aV == dx {
		fM = dx
		goto dr
	}
	bD = m.T0[dy].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bD != 0 {
		goto ds
	}
	fM = 1
dr:
	fN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fN {
		goto bB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fO
	if fO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mM = Fn6711(m)
	a = m.M
	if mM != 0 {
		E = l0
		F = l1
		v = b
		G = fJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	fP = m.G1
	if aV != 0 {
		goto dt
	}
	fQ = 21920
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fP + fQ
	mN = m.G22
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, fP+45284, b+32)
	a = m.M
	f = l0
	g = l1
	e = b
	h = 200
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(dw))) = fG + 1
	bB = dw
	bC = fH
	goto by
dv:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fE + 1
dw:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741824 <= fF {
		bB = dv
		bC = bA
		goto by
	}
	dw = dv
	fG = fF
	fH = bA
	goto bx
bw:
	if bz < 3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mE = m.G1
	mF = m.G22
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+104371, b)
	a = m.M
	f = l0
	g = l1
	e = b
	h = b6
	goto a
dm:
	fB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fB == 2 {
		goto dv
	}
	bz = fB
	goto bw
dx:
	if bz < 0 {
		f = l0
		g = l1
		e = b
		h = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	fC = m.G1
	if bz != 0 {
		goto dy
	}
	fD = 21920
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fC + fD
	mI = m.G22
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, fC+45284, b+16)
	a = m.M
	f = l0
	g = l1
	e = b
	h = b6
	goto a
dy:
	fD = 104833
	goto dz
ds:
	mQ = m.T0[dy].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mR = Fn6712(m, mQ)
	a = m.M
	if 0 <= mR {
		goto cE
	}
	al = bD
	am = 200
	goto l
dt:
	fQ = 104833
	goto du
cF:
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fU
	fV = b + 104
	if fU == 0 {
		fY = w
		fZ = bD
		f0 = fV
		f1 = aV
		goto bd
	}
	aW = bD
	bE = fV
	bF = aV
	goto o
cu:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < f2 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = f2 + 1
dA:
	f3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f3 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f4 {
		goto bC
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f5
	if f5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bC:
	dB = dA
	bG = b8
	f6 = b + 48
	f7 = 1
	goto cv
cw:
	dC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < gf {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = gf + 1
dC:
	gg = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gg {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gg + 1
dD:
	gh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gh {
		goto bD
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gi
	if gi != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bD:
	bI = dC
	dE = dD
	gj = b + 48
	gk = 1
	goto cx
cy:
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gr {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gr + 1
dE:
	gs = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gs {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gs + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto bE
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bE:
	dH = dG
	gv = b + 48
	bK = b9
	gw = 1
	goto cz
cA:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gA {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gA + 1
dG:
	gB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gB {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gB + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	gC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gC {
		goto bF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gD
	if gD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bF:
	bL = ca
	dJ = dI
	gE = b + 48
	gF = 1
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aX
	ni = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nj
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = x
	nk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nm
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aY
	nn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nn
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	av = b
	goto f
cq:
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gR {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gR + 1
dI:
	dN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gS {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gS + 1
dJ:
	nq = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	bN = dN
	bO = aw
	bP = nq
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a5
	nw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nw
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a4
	nx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ny
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a3
	nz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = nB
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cb == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g0 {
		goto ae
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g1
	if g1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	av = b
	goto f
cn:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < g4 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = g4 + 1
dK:
	g5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < g5 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = g5 + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = 4
	dR = b + 48
	g6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g6 {
		cc = dR
		cd = dQ
		goto X
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g7
	if g7 != 0 {
		cc = dR
		cd = dQ
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	cc = dR
	cd = dQ
	goto X
cj:
	hu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hu {
		goto bG
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hv
	if hv != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bG:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	if ay == hw {
		goto af
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hx {
		goto af
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hy
	if hy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	if aA == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	if aD == 0 {
		J = az
		K = aB
		t = aC
		goto h
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hB {
		J = az
		K = aB
		t = aC
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hC
	if hC == 0 {
		im = az
		in = aB
		io = aC
		ip = aD
		goto aM
	}
	J = az
	K = aB
	t = aC
	goto h
cf:
	nX = m.G1
	nY = m.Env.Py_EnterRecursiveCall(m, nX+11065)
	a = m.M
	if nY != 0 {
		goto bH
	}
	hJ = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, s, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hJ != 0 {
		aG = hJ
		goto aQ
	}
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ != 0 {
		goto bH
	}
	n0 = m.G1
	n1 = m.G19
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	m.Env.PyErr_SetString(m, n2, n0+43629)
	a = m.M
bH:
	aG = 0
	goto aQ
cg:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hS
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hS
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = oc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	av = b
	goto f
cd:
	oh = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dT = oh
	goto ce
ca:
	op = m.G1
	oq = m.Env.Py_EnterRecursiveCall(m, op+11065)
	a = m.M
	if oq != 0 {
		goto bI
	}
	is = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, t, iq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if is != 0 {
		aH = is
		goto aJ
	}
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or != 0 {
		goto bI
	}
	os = m.G1
	ot = m.G19
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	m.Env.PyErr_SetString(m, ou, os+43629)
	a = m.M
bI:
	aH = 0
	goto aJ
cb:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ow
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	ox = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = J
	oz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oB
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cl == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iz {
		goto ah
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iA
	if iA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	av = b
	goto f
b7:
	oF = m.G1
	oG = m.Env.Py_EnterRecursiveCall(m, oF+11065)
	a = m.M
	if oG != 0 {
		goto bJ
	}
	iN = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, L, iL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iN != 0 {
		cr = iN
		goto aG
	}
	oH = m.Env.PyErr_Occurred(m)
	a = m.M
	if oH != 0 {
		goto bJ
	}
	oI = m.G1
	oJ = m.G19
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.Env.PyErr_SetString(m, oK, oI+43629)
	a = m.M
bJ:
	cr = 0
	goto aG
b3:
	oR = m.G1
	oS = m.Env.Py_EnterRecursiveCall(m, oR+11065)
	a = m.M
	if oS != 0 {
		goto bK
	}
	i0 = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, l, bi, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i0 != 0 {
		N = i0
		goto aB
	}
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT != 0 {
		goto bK
	}
	oU = m.G1
	oV = m.G19
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	m.Env.PyErr_SetString(m, oW, oU+43629)
	a = m.M
bK:
	N = 0
	goto aB
b4:
	o1 = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	dX = o1
	goto b5
b6:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cv == 0 {
		goto ai
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < i7 {
		goto ai
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = i8
	if i8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ai:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	cw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cw == i9 {
		goto aj
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ja {
		goto aj
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jb
	if jb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aj:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jc
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cx == jc {
		goto ak
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jd {
		goto ak
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = je
	if je != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(jf)))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(jf))) = o6
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jg
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy == jg {
		goto al
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jh {
		goto al
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ji
	if ji != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
al:
	if cA == 0 {
		goto am
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jj {
		goto am
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jk
	if jk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
am:
	if cz == 0 {
		S = l0
		T = l1
		j = b
		ag = c
		D = i
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jl {
		S = l0
		T = l1
		j = b
		ag = c
		D = i
		goto j
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jm
	if jm != 0 {
		S = l0
		T = l1
		j = b
		ag = c
		D = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	S = l0
	T = l1
	j = b
	ag = c
	D = i
	goto j
bZ:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+11065)
	a = m.M
	if pb != 0 {
		goto bL
	}
	jy = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, D, jw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jy != 0 {
		cE = jy
		goto aA
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bL
	}
	pd = m.G1
	pe = m.G19
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+43629)
	a = m.M
bL:
	cE = 0
	goto aA
b2:
	jB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jB {
		ah = S
		aM = T
		U = j
		au = ag
		goto g
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jC
	if jC != 0 {
		ah = S
		aM = T
		U = j
		au = ag
		goto g
	}
	ks = S
	kt = T
	ku = j
	kv = ag
	kw = bV
	goto at
bY:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cP == 0 {
		goto an
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kc {
		goto an
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kd
	if kd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
an:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ke
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if cQ == ke {
		goto ao
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < kf {
		goto ao
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kg
	if kg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ao:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = kh
	cR = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cR == kh {
		goto ap
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ki {
		goto ap
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kj
	if kj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ap:
	kk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(kk)))
	pD = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(kk))) = pD
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = kl
	cT = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if cS == kl {
		goto aq
	}
	km = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < km {
		goto aq
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kn
	if kn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aq:
	if cU == 0 {
		goto ar
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ko {
		goto ar
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kp
	if kp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ar:
	if cT == 0 {
		ah = q
		aM = k
		U = d
		au = O
		goto g
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kq {
		ah = q
		aM = k
		U = d
		au = O
		goto g
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kr
	if kr != 0 {
		ah = q
		aM = k
		U = d
		au = O
		goto g
	}
	ks = q
	kt = k
	ku = d
	kv = O
	kw = cT
	goto at
bV:
	pn = m.G1
	po = m.Env.Py_EnterRecursiveCall(m, pn+11065)
	a = m.M
	if po != 0 {
		goto bM
	}
	jY = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, u, bj, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jY != 0 {
		P = jY
		goto au
	}
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp != 0 {
		goto bM
	}
	pq = m.G1
	pr = m.G19
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	m.Env.PyErr_SetString(m, ps, pq+43629)
	a = m.M
bM:
	P = 0
	goto au
bW:
	px = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	dZ = px
	goto bX
as:
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(U)+108)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < kz {
		aO = ah
		bl = U
		goto i
	}
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(pG))) = kz + 1
	aO = ah
	bl = U
	goto i
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c3, lv, b, eS, bX, eT, lw, eU, eV, bh, lx, ly, eW, eX, eY, eZ int32
	var e0, e1, h, e2, e3, ad, c4, c5, c6, ae, bi, bY, lz, c7, aH, lA int32
	var e4, c8, e5, c9, e6, lB, aS, af, ag, lC, e7, lD, e8, lE, lF, Q int32
	var e9, lG, fa, lH, fb, lI, lJ, fc, da, lK, lL, lM, lN, fd, db, dc int32
	var s, fe, ff, fg, lO, lP, fh, fi, bZ, fj, lQ, fk, b0, fl, fm, bj int32
	var lR, lS, lT, lU, dd, fn, fo, lV, lW, lX, bk, fp, bl, fq, de, df int32
	var fr, fs, ft, J, fu, fv, dg, lY, dh, ah, bm, fw, fx, fy, lZ, fz int32
	var fA, l3, l4, l5, fB, l6, l7, fC, fD, H, g, di, fE, fF, fG, fH int32
	var fI, fJ, fK, dj, l8, l9, R, fL, fM, fN, fO, ma, mb, i, fP, dk int32
	var fQ, fR, fS, dl, fT, fU, mc, bn, md, me, dm, mf, mg, mh, mi, fV int32
	var ai, mj, mk, ml, mm, mn, dn, fW, fX, fY, fZ, do, mo, mp, aj, dp int32
	var mq, mr, aT, bo, f0, f1, dq, dr, f2, f3, bp, aI, b1, b2, ms, mt int32
	var aU, f4, f5, ds, dt, f6, f7, f8, f9, mu, mv, b3, ga, gb, gc, mw int32
	var I, gd, b4, ge, mx, my, aV, du, gf, gg, gh, mz, mA, mB, mC, mD int32
	var mE, mF, mG, gi, gj, mH, aJ, bq, gk, gl, mI, gm, mJ, gn, mK, mL int32
	var b5, gp, gq, gr, gs, dv, gt, gu, gv, dw, aW, gw, mM, mN, mO, gx int32
	var d, gy, gz, gA, gB, as, mP, dx, mQ, mR, ak, dy, mS, mT, aX, br int32
	var gC, gD, dz, dA, gE, gF, b6, aK, bs, b7, mU, mV, aY, gG, gH, dB int32
	var dC, gI, gJ, gK, b8, gL, mW, gM, gN, aZ, mX, mY, gO, gP, gQ, gR int32
	var at, gS, gT, mZ, bt, m0, m1, m2, m3, m4, W, gU, gV, m5, m6, dD int32
	var bu, gW, gX, gY, gZ, g0, b9, m7, m8, X, g1, g2, g3, m9, na, nb int32
	var nc, g4, g5, g6, g7, g8, dE, g9, nd, ne, al, dF, nf, ng, a0, bv int32
	var ha, hb, dG, dH, hc, hd, ca, aL, bw, cb, nh, a1, he, hf, dI, dJ int32
	var hg, hh, hi, cc, hj, ni, hk, hl, a2, nj, nk, hm, hn, ho, hp, aM int32
	var hq, nl, bx, nm, nn, no, np, nq, Y, hr, hs, nr, ns, dK, by, ht int32
	var hu, hv, hw, hx, cd, nt, nu, Z, hy, hz, hA, nv, nw, nx, ny, hB int32
	var hC, hD, hE, hF, ce, hG, nz, nA, am, dL, nB, nC, a3, bz, hH, hI int32
	var dM, dN, hJ, hK, cf, aN, bA, cg, nD, nE, a4, hL, hM, dO, dP, hN int32
	var hO, a5, nF, hP, ch, hQ, bB, hR, ci, nG, nH, bC, hS, hT, bD, dQ int32
	var hU, e, nI, dR, hV, hW, hX, nJ, nK, nL, nM, nN, nO, nP, aa, cj int32
	var au, hY, nQ, nR, hZ, h0, h1, h2, dS, nS, h3, nT, dT, ck, cl, h4 int32
	var cm, bE, cn, t, l, n, u, S, av, nU, nV, h5, nW, dU, h6, dV int32
	var h7, dW, h8, co, dX, h9, nX, nY, nZ, ia, ib, ic, K, a6, id, n0 int32
	var n1, ie, ig, dY, ih, n2, ii, dZ, ij, ik, bF, n3, n4, n5, n6, il int32
	var d0, im, in, n7, n8, n9, d1, io, d2, ip, iq, d3, d4, ir, is, oa int32
	var L, d5, it, iu, d6, ob, d7, a7, bG, iv, iw, ix, iy, oc, iz, iA int32
	var od, oe, of, og, oh, iB, iC, r, f, iD, iE, iF, iG, iH, iI, oi int32
	var cp, iJ, d8, v, iK, oj, ok, iL, iM, d9, iN, ol, iO, ea, iP, iQ int32
	var bH, om, on, oo, op, eb, iR, iS, iT, oq, or, os, cq, iU, ec, iV int32
	var ed, iW, iX, N, iY, iZ, ee, ot, ef, a8, i0, i1, i2, i3, eg, ou int32
	var ov, ow, i4, i5, O, i6, i7, c, i8, i9, bI, ox, ja, oy, oz, eh int32
	var oA, jb, an, oB, oC, oD, oE, oF, cr, jc, jd, oG, je, oH, bJ, ei int32
	var jf, ej, jg, jh, ji, jj, bK, jk, jl, ek, el, em, oI, oJ, en, jm int32
	var oK, oL, oM, oN, oO, jn, oP, oQ, jo, oR, oS, oT, oU, oV, jp, oW int32
	var oX, oY, oZ, ao, o0, o1, o2, o3, o4, cs, jq, jr, aw, js, jt, ju int32
	var o5, o6, o7, o8, o9, bL, jv, jw, ap, ct, jx, jy, jz, pa, aq, jA int32
	var cu, jB, pb, pc, jC, jD, jE, jF, jG, aO, jH, jI, jJ, pd, jK, pe int32
	var jL, jM, eo, ep, jN, ab, eq, jO, jP, er, jQ, pf, w, jR, jS, jT int32
	var a9, pg, jU, jV, ph, jW, es, jX, jY, pi, pj, pk, pl, bM, et, jZ int32
	var j0, pm, j1, j2, j3, bN, eu, j4, j5, cv, pn, j6, j7, j8, po, pp int32
	var pq, ev, pr, ps, j9, ka, pt, bO, ew, kb, kc, T, kd, ke, kf, kg int32
	var ba, ex, ey, kh, ki, kj, ez, eA, eB, eC, eD, eE, eF, eG, eH, kk int32
	var cw, cx, bP, j, k, bb, U, V, bc, kl, bd, be, bf, km, kn, P int32
	var ko, cy, kp, kq, kr, cz, ks, kt, ku, kv, kw, kx, pu, cA, aP, ax int32
	var pv, ky, pw, px, py, pz, pA, eI, kz, kA, eJ, pB, kB, eK, kC, pC int32
	var pD, eL, cB, pE, eM, pF, bQ, kD, kE, pG, pH, pI, kF, ar, pJ, pK int32
	var bR, bS, kG, kH, eN, eO, kI, kJ, cC, ay, aQ, cD, kK, bT, kL, kM int32
	var kN, kO, cE, kP, kQ, kR, ac, kS, cF, kT, kU, kV, kW, kX, kY, kZ int32
	var az, x, y, z, o, A, p, B, C, q, D, E, F, G, cG, k0 int32
	var k1, cH, k2, k3, cI, k4, k5, k6, k7, k8, k9, la, cJ, cK, bU, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, pL, cT, cU, eP, cV, cW, eQ, cX, cY int32
	var cZ, c0, c1, c2, lb, aA, aB, bV, aR, aC, bW, aD, aE, aF, aG, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var pM, pN, ls, lt, eR, lu int64
	var pO, pP, pQ, bg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lx, lU, lX, l5, mX, m8, nj, nu, nN, n6, n9, of, op, os, o7
	c3 = 0
	lv = m.G0
	b = lv - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	eS = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[72])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[73])))
	if eT < 1 {
		goto av
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if lw != 12 {
		goto av
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[73]))) = eV
	bh = *(*int32)(unsafe.Add(a, uint32(eU+941972+eV<<2)+2764))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	lx = m.Env.PyObject_Init(m, bh, bX)
	a = m.M
	m.Env.PyObject_GC_Track(m, bh)
	a = m.M
	h = bh
bF:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e2 + 1
bG:
	e3 = 0
	ad = m.Env.PyList_New(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad != 0 {
		goto bH
	}
	c4 = h
	c5 = e3
	c6 = 543
aw:
	ae = 0
	x = ae
	y = ae
	z = ae
	o = b
	A = c4
	p = c5
	B = ae
	C = c6
	q = ae
	D = ae
	E = ae
	F = ae
	G = ae
b:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if cG == 0 {
		goto u
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k0 {
		goto u
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1
	if k1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
u:
	cH = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if cH == 0 {
		goto v
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k2 {
		goto v
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k3
	if k3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if cI == 0 {
		goto w
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k4 {
		goto w
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k5
	if k5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k6 {
		goto x
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k7
	if k7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k8 {
		goto y
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k9
	if k9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	la = m.G1
	Fn8105(m, la+33506, C, la+1715)
	a = m.M
	cJ = x
	cK = y
	bU = z
	cL = o
	cM = A
	cN = B
	cO = 0
	cP = D
	cQ = E
	cR = F
	cS = G
ax:
	if bU == 0 {
		aA = cJ
		aB = cK
		bV = cL
		aR = cM
		aC = cN
		bW = cO
		aD = cP
		aE = cQ
		aF = cR
		aG = cS
		goto o
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bU)))
	cT = cJ
	cU = cK
	eP = bU
	cV = cL
	cW = cM
	eQ = pL
	cX = cN
	cY = cO
	cZ = cP
	c0 = cQ
	c1 = cR
	c2 = cS
bI:
	if 1073741823 < eQ {
		aA = cT
		aB = cU
		bV = cV
		aR = cW
		aC = cX
		bW = cY
		aD = cZ
		aE = c0
		aF = c1
		aG = c2
		goto o
	}
	lb = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = lb
	if lb != 0 {
		aA = cT
		aB = cU
		bV = cV
		aR = cW
		aC = cX
		bW = cY
		aD = cZ
		aE = c0
		aF = c1
		aG = c2
		goto o
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	aA = cT
	aB = cU
	bV = cV
	aR = cW
	aC = cX
	bW = cY
	aD = cZ
	aE = c0
	aF = c1
	aG = c2
o:
	if aG == 0 {
		goto z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lc {
		goto z
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ld
	if ld != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto A
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aB == 0 {
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lg {
		goto B
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lh
	if lh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < li {
		goto C
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj
	if lj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if aF == 0 {
		goto D
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lk {
		goto D
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ll
	if ll != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	if aE == 0 {
		goto E
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lm {
		goto E
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ln
	if ln != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if aD == 0 {
		goto F
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lo {
		goto F
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lp
	if lp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	lq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lq {
		goto ay
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lr
	if lr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	m.G0 = bV + 176
	return bW
bH:
	bi = b + 156
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(bY)+92))
	c7 = lz
bJ:
	aH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aH == 0 {
		goto bK
	}
	lA = m.G5
	if aH != lA {
		goto bL
	}
bK:
	e4 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if e4 != 0 {
		c7 = e4
		goto bJ
	}
	c8 = 0
	aS = c8
	af = c8
	ag = c8
bM:
	lC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[74])))
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if e8 == 0 {
		goto bN
	}
	lE = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l1, e7)
	a = m.M
	Q = lE
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	e9 = 0
	if Q == e9 {
		P = e9
		goto f
	}
	lG = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[75])))
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if fb == 0 {
		goto bP
	}
	lI = m.G1
	lJ = m.Env.Py_EnterRecursiveCall(m, lI+11065)
	a = m.M
	if lJ != 0 {
		goto G
	}
	fc = 0
	da = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, Q, fa, fc)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da == fc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	s = da
bR:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto az
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lO = m.G31
	if fg == lO {
		goto bS
	}
	lP = m.G32
	if fg != lP {
		goto bT
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fh != 2 {
		bj = fh
		goto aA
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fj {
		fk = fi
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fj + 1
	lQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fk = lQ
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fl {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fl + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	de = bZ
	df = b0
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	H = de
	g = df
H:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	if ag == di {
		goto I
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fE {
		goto I
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fF
	if fF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if aS == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
J:
	if af == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	fK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fK {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fK + 1
bW:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dj
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	R = m.Env.PyObject_VectorcallMethod(m, l9, b+152, int32(-2147483647), dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	fL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fL {
		goto aD
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	if R == 0 {
		kl = dj
		goto aE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fN + 1
bX:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fO
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	i = m.Env.PyObject_VectorcallMethod(m, mb, b+152, int32(-2147483647), fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if fP < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
L:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	if i == dl {
		kl = dl
		goto aE
	}
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fT {
		goto aF
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fU
	if fU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[78])))
	md = m.G5
	if bn != md {
		goto bZ
	}
	me = m.G5
	if i != me {
		goto p
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f8 + 1
b0:
	f9 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	b3 = 0
	ga = m.Env.PyObject_VectorcallMethod(m, mv, b+152, int32(-2147483646), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		I = ga
		goto b1
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b2:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	I = mw
b1:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	b4 = 554
	if I == gd {
		U = b3
		V = b4
		goto e
	}
	ge = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mx = m.G28
	my = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[81])))
	if ge != mx {
		goto b3
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if du&1 == 0 {
		goto b4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	bq = aV
b6:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto aG
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	mI = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[82])))
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if gn == 0 {
		goto b7
	}
	mK = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, l0, gm)
	a = m.M
	b5 = mK
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	if b5 == 0 {
		U = b3
		V = b4
		goto e
	}
	gp = 0
	gq = Fn8417(m, bq, b5)
	a = m.M
	if gq < gp {
		U = gp
		V = b4
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gr {
		goto aH
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gs
	if gs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gt {
		goto aI
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = gu
	if gu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aI:
	if gq == 0 {
		goto b9
	}
	gv = 0
	dw = m.Env.PyList_New(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dw
	if dw != 0 {
		goto ca
	}
	U = gv
	V = 555
e:
	bc = 0
	x = bc
	y = bc
	z = ad
	o = b
	A = h
	p = U
	B = g
	C = V
	q = bc
	D = bc
	E = bc
	F = bc
	G = i
	goto b
av:
	ly = *(*int32)(unsafe.Add(a, uint32(bX)+152))
	eW = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, bX, 0)
	a = m.M
	if eW != 0 {
		h = eW
		goto bF
	}
	eX = 0
	eY = 541
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		c4 = eZ
		c5 = eX
		c6 = eY
		goto aw
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	c4 = e1
	c5 = eX
	c6 = eY
	goto aw
bL:
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5 + 1
cb:
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e6 + 1
cc:
	lB = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	aS = aH
	af = lB
	ag = c9
	goto bM
bN:
	lF = m.Env.PyObject_GetAttr(m, l1, e7)
	a = m.M
	Q = lF
	goto bO
f:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ko
	cy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cy == ko {
		goto N
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kp {
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kq
	if kq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
N:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kr
	cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cz == kr {
		goto O
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ks {
		goto O
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kt
	if kt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
O:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	if P == ku {
		goto P
	}
	kv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kv {
		goto P
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kw
	if kw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	kx = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	pu = m.G22
	cA = 545
	if kx == 0 {
		ac = cA
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(pu)))
	if aP == ax {
		goto Q
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if ky&67108864 == 0 {
		goto cd
	}
	pw = Fn8367(m, aP, ax)
	a = m.M
	eL = pw
aJ:
	if eL == 0 {
		ac = cA
		goto g
	}
Q:
	cB = m.G1
	Fn8105(m, cB+33506, 545, cB+1715)
	a = m.M
	Fn8348(m, bY, b+168, b+164, b+172)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[83])))
	eM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[84])))
	pF = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, pE, eM, pF)
	a = m.M
	if bQ == 0 {
		goto ce
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kD {
		ar = bQ
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kD + 1
	ar = bQ
aK:
	pJ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pK = m.G21
	if pJ == pK {
		goto cf
	}
	cC = -2147483648
	ay = 0
	aQ = ar
	cD = bi
R:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	bT = Fn8096(m, aQ, cD, cC)
	a = m.M
	if ay == kK {
		goto S
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kL {
		goto S
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kM
	if kM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	kN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kN {
		goto aL
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kO
	if kO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aL:
	cE = 547
	if bT == 0 {
		ac = cE
		goto g
	}
	kP = 0
	Fn8141(m, bT, kP, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kQ {
		ac = cE
		goto g
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kR
	if kR != 0 {
		ac = cE
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	ac = cE
g:
	kS = *(*int32)(unsafe.Add(a, uint32(bY)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = aS
	if cF == 0 {
		goto T
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kT {
		goto T
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kU
	if kU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	if ag == 0 {
		goto U
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kV {
		goto U
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kW
	if kW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	kX = 0
	if af == kX {
		goto V
	}
	kY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kY {
		goto V
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kZ
	if kZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	az = 0
	x = az
	y = az
	z = ad
	o = b
	A = h
	p = kX
	B = az
	C = ac
	q = az
	D = az
	E = az
	F = az
	G = az
	goto b
q:
	km = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < km {
		P = bf
		goto f
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kn
	if kn != 0 {
		P = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	P = bf
	goto f
bP:
	db = 0
	dc = m.Env.PyObject_Call(m, Q, fa, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc == db {
		be = Q
		bf = db
		goto q
	}
	s = dc
	goto bR
G:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fd
	be = Q
	bf = fd
	goto q
bQ:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK != 0 {
		goto G
	}
	lL = m.G1
	lM = m.G19
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+43629)
	a = m.M
	goto G
bT:
	ft = 0
	J = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if J == ft {
		P = ft
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fu {
		goto aM
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fv
	if fv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dg
	lY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(lY)+112))
	ah = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	if ah == dg {
		fw = dg
		goto cg
	}
	bm = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	if bm != 0 {
		goto ch
	}
	fw = 1
cg:
	fx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fx {
		goto aN
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fy
	if fy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	lZ = Fn8323(m)
	a = m.M
	if lZ != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fw
	fz = m.G1
	if ah != 0 {
		goto cj
	}
	fA = 21920
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fz + fA
	l3 = m.G22
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, fz+45284, b+144)
	a = m.M
ci:
	fB = 0
	if ah != 0 {
		be = ah
		bf = fB
		goto q
	}
	P = fB
	goto f
cl:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	fp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fp {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp + 1
cm:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	fq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fq {
		de = bk
		df = bl
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq + 1
	de = bk
	df = bl
	goto aB
aA:
	if bj < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	lR = m.G1
	lS = m.G22
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+104371, b+112)
	a = m.M
	P = 0
	goto f
bS:
	fm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fm == 2 {
		goto cl
	}
	bj = fm
	goto aA
cn:
	dd = 0
	if bj < dd {
		P = dd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	fn = m.G1
	if bj == 1 {
		goto co
	}
	fo = 21920
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fn + fo
	lV = m.G22
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, fn+45284, b+128)
	a = m.M
	P = dd
	goto f
co:
	fo = 104833
	goto cp
ch:
	l6 = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	l7 = Fn8334(m, l6)
	a = m.M
	if 0 <= l7 {
		goto cq
	}
	be = ah
	bf = J
	goto q
cj:
	fA = 104833
	goto ck
cq:
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fC {
		H = ah
		g = bm
		goto H
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	if fD != 0 {
		H = ah
		g = bm
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	H = ah
	g = bm
	goto H
aE:
	bd = 0
	x = bd
	y = bd
	z = ad
	o = b
	A = h
	p = kl
	B = g
	C = 549
	q = bd
	D = bd
	E = bd
	F = bd
	G = H
	goto b
bY:
	dk = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fR = dk
cs:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto L
cr:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fQ {
		goto L
	}
	fR = fQ
	goto cs
aO:
	if fZ == 0 {
		goto M
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[84])))
	aj = Fn8098(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	dp = 552
	if aj == do {
		U = do
		V = dp
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mr = m.G21
	if mq == mr {
		goto ct
	}
	bp = 0
	aI = aj
	b1 = bi
	b2 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	aU = Fn8096(m, aI, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	Fn8067(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f4 {
		goto aP
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5
	if f5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	if aU == ds {
		U = ds
		V = dp
		goto e
	}
	dt = 0
	Fn8141(m, aU, dt, dt)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f6 {
		goto aQ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f7
	if f7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	U = dt
	V = dp
	goto e
p:
	fV = 551
	ai = m.Env.PyObject_RichCompare(m, i, bn, int32(3))
	a = m.M
	if ai != 0 {
		goto cu
	}
	U = 0
	V = fV
	goto e
bZ:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mf = m.G29
	if dm == mf {
		goto p
	}
	mg = m.G28
	if dm != mg {
		goto cv
	}
	if i == bn {
		goto M
	}
	goto p
cv:
	mh = m.G27
	if dm != mh {
		goto p
	}
	if i == bn {
		goto M
	}
	mi = m.Env.PyUnicode_Equal(m, i, bn)
	a = m.M
	fZ = base.B2i32(mi == 0)
	goto aO
cu:
	mj = m.G9
	if ai == mj {
		goto aR
	}
	mk = m.G10
	if ai == mk {
		goto aR
	}
	ml = m.G5
	if ai != ml {
		goto cw
	}
aR:
	mm = m.G9
	dn = base.B2i32(ai == mm)
cx:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto aS
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aS:
	fY = 0
	if dn < fY {
		U = fY
		V = fV
		goto e
	}
	fZ = dn
	goto aO
cw:
	mn = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	dn = mn
	goto cx
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f0 + 1
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f1 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = f1 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	dq = 2
	dr = b + 152
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f2 {
		bp = bo
		aI = aT
		b1 = dr
		b2 = dq
		goto W
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f3
	if f3 != 0 {
		bp = bo
		aI = aT
		b1 = dr
		b2 = dq
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bp = bo
	aI = aT
	b1 = dr
	b2 = dq
	goto W
l:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	if aJ == 0 {
		U = b3
		V = b4
		goto e
	}
	bq = aJ
	goto b6
cA:
	gi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if gg != 0 {
		goto cB
	}
	gj = gi
cC:
	mH = m.Env.PyLong_FromLong(m, gj+1)
	a = m.M
	aJ = mH
	goto l
b3:
	mE = m.G29
	if ge != mE {
		goto cD
	}
	pO = *(*float64)(unsafe.Add(a, uint32(I)+8))
	mF = m.Env.PyFloat_FromDouble(m, base.F64_add(pO, float64(1)))
	a = m.M
	aJ = mF
	goto l
b4:
	gg = du & 2
	gh = int32(uint32(du) >> 3)
	if gh == 1 {
		goto cA
	}
	if gh != 2 {
		goto cE
	}
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	ls = pM<<30 | pN
	if gg != 0 {
		goto cF
	}
	lt = ls
cG:
	mz = m.Env.PyLong_FromLongLong(m, lt+1)
	a = m.M
	aJ = mz
	goto l
cE:
	mA = m.G28
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+48))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.T0[mC].(func(*base.Module, int32, int32) int32)(m, I, aV)
	a = m.M
	aJ = mD
	goto l
cF:
	lt = 0 - ls
	goto cG
cD:
	mG = m.Env.PyNumber_Add(m, I, aV)
	a = m.M
	aJ = mG
	goto l
cB:
	gj = 0 - gi
	goto cC
b7:
	mL = m.Env.PyObject_GetAttr(m, l0, gm)
	a = m.M
	b5 = mL
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	mM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mM
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	gx = 0
	d = m.Env.PyObject_VectorcallMethod(m, mO, b+152, int32(-2147483645), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto cI
	}
	U = gx
	V = 557
	goto e
ca:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	cJ = aW
	cK = aW
	bU = ad
	cL = b
	cM = h
	cN = g
	cO = dw
	cP = aW
	cQ = aW
	cR = aW
	cS = i
	goto ax
cI:
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto aU
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	mP = m.Env.PyObject_Size(m, d)
	a = m.M
	switch mP + 1 {
	case 0:
		x = as
		y = as
		z = d
		o = b
		A = h
		p = as
		B = g
		C = 559
		q = as
		D = as
		E = as
		F = as
		G = i
		goto b
	case 1:
		goto cJ
	default:
	}
	gK = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[87])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[88])))
	if gL < 1 {
		goto aV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if mW != 24 {
		goto aV
	}
	gM = m.G1
	gN = gL + -1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[88]))) = gN
	aZ = *(*int32)(unsafe.Add(a, uint32(gM+941972+gN<<2)+2800))
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = eR
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eR
	mX = m.Env.PyObject_Init(m, aZ, b8)
	a = m.M
	m.Env.PyObject_GC_Track(m, aZ)
	a = m.M
	at = aZ
cK:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = h
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gS + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gT + 1
cM:
	mZ = m.G2
	bt = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[93])))
	W = Fn8343(m, m0, mZ+4520, m1, at, m2, m3, m4)
	a = m.M
	if W == 0 {
		bu = at
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		goto aW
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gV
	if gV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+60)))
	m6 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+60)) = uint8(m6)
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	if m5 == dD {
		goto cN
	}
	Fn8124(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	j = dD
	k = 562
a:
	bb = 0
	x = bb
	y = bb
	z = d
	o = b
	A = h
	p = j
	B = g
	C = k
	q = bb
	D = bb
	E = bb
	F = bb
	G = i
	goto b
cJ:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[84])))
	ak = Fn8098(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	dy = 560
	if ak == dx {
		j = dx
		k = dy
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mT = m.G21
	if mS == mT {
		goto cO
	}
	b6 = -2147483647
	aK = ak
	bs = 0
	b7 = bi
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mV
	aY = Fn8096(m, aK, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	Fn8067(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aX:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	if aY == dB {
		j = dB
		k = dy
		goto a
	}
	dC = 0
	Fn8141(m, aY, dC, dC)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gI {
		goto aY
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gJ
	if gJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j = dC
	k = dy
	goto a
cO:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gC + 1
cP:
	gD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	dz = 2
	dA = b + 152
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		b6 = dz
		aK = aX
		bs = br
		b7 = dA
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		b6 = dz
		aK = aX
		bs = br
		b7 = dA
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	b6 = dz
	aK = aX
	bs = br
	b7 = dA
	goto Y
cN:
	b9 = 0
	m7 = m.G5
	m8 = Fn8127(m, W, m7, b+152, b9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(W)+60)) = uint8(b9)
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	g1 = 562
	if X == b9 {
		j = b9
		k = g1
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g2 {
		goto aZ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g3
	if g3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	m9 = m.G9
	if X == m9 {
		goto a0
	}
	na = m.G10
	if X == na {
		goto a0
	}
	nb = m.G5
	if X != nb {
		goto cR
	}
a0:
	nc = m.G9
	g6 = base.B2i32(X == nc)
cS:
	g7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	if g6 == dE {
		goto cT
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[95])))
	al = Fn8098(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	dF = 563
	if al == g9 {
		j = dE
		k = dF
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ng = m.G21
	if nf == ng {
		goto cU
	}
	ca = -2147483647
	aL = al
	bw = 0
	cb = bi
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	nh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	a1 = Fn8096(m, aL, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn8067(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto a2
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dI
	if a1 == dI {
		j = dI
		k = dF
		goto a
	}
	dJ = 0
	Fn8141(m, a1, dJ, dJ)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hg {
		goto a3
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hh
	if hh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	j = dJ
	k = dF
	goto a
X:
	gW = 562
	gX = m.G1
	Fn8105(m, gX+25108, gW, gX+1715)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gY {
		goto a4
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gZ
	if gZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	j = g0
	k = gW
	goto a
aV:
	mY = *(*int32)(unsafe.Add(a, uint32(b8)+152))
	gO = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, b8, 0)
	a = m.M
	if gO != 0 {
		at = gO
		goto cK
	}
	gP = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < gQ {
		bu = gP
		goto X
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = gQ + 1
	bu = gR
	goto X
cR:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if g5 < g4 {
		j = g4
		k = g1
		goto a
	}
	g6 = g5
	goto cS
cT:
	hi = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[96])))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[97])))
	if hj < 1 {
		goto a5
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if ni != 20 {
		goto a5
	}
	hk = m.G1
	hl = hj + -1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[97]))) = hl
	a2 = *(*int32)(unsafe.Add(a, uint32(hk+941972+hl<<2)+2836))
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = 0
	lu = 0
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = lu
	*(*int64)(unsafe.Add(a, uint32(a2))) = lu
	nj = m.Env.PyObject_Init(m, a2, cc)
	a = m.M
	m.Env.PyObject_GC_Track(m, a2)
	a = m.M
	aM = a2
cV:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = d
	hq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hq + 1
cW:
	nl = m.G2
	bx = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	nn = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
	no = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	np = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[92])))
	nq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	Y = Fn8343(m, nm, nl+4521, nn, aM, no, np, nq)
	a = m.M
	if Y == 0 {
		by = aM
		goto aa
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hr {
		goto a6
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hs
	if hs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+60)))
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+60)) = uint8(ns)
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dK
	if nr == dK {
		goto cX
	}
	Fn8124(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j = dK
	k = 565
	goto a
cU:
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ha + 1
cY:
	hb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hb {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hb + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	dG = 2
	dH = b + 152
	hc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hc {
		ca = dG
		aL = a0
		bw = bv
		cb = dH
		goto Z
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hd
	if hd != 0 {
		ca = dG
		aL = a0
		bw = bv
		cb = dH
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ca = dG
	aL = a0
	bw = bv
	cb = dH
	goto Z
cX:
	cd = 0
	nt = m.G5
	nu = Fn8127(m, Y, nt, b+152, cd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(Y)+60)) = uint8(cd)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	hy = 565
	if Z == cd {
		j = cd
		k = hy
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hz {
		goto a7
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hA
	if hA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	nv = m.G9
	if Z == nv {
		goto a8
	}
	nw = m.G10
	if Z == nw {
		goto a8
	}
	nx = m.G5
	if Z != nx {
		goto c0
	}
a8:
	ny = m.G9
	hD = base.B2i32(Z == ny)
c1:
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	if hD == ce {
		goto c2
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hG
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[84])))
	am = Fn8098(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	dL = 566
	if am == hG {
		j = ce
		k = dL
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nC = m.G21
	if nB == nC {
		goto c3
	}
	cf = -2147483647
	aN = am
	bA = 0
	cg = bi
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nE
	a4 = Fn8096(m, aN, cg, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a4
	Fn8067(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ba:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	if a4 == dO {
		j = dO
		k = dL
		goto a
	}
	dP = 0
	Fn8141(m, a4, dP, dP)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hN {
		goto bb
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hO
	if hO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j = dP
	k = dL
	goto a
aa:
	ht = 565
	hu = m.G1
	Fn8105(m, hu+25108, ht, hu+1715)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hx
	j = hx
	k = ht
	goto a
a5:
	nk = *(*int32)(unsafe.Add(a, uint32(cc)+152))
	hm = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, cc, 0)
	a = m.M
	if hm != 0 {
		aM = hm
		goto cV
	}
	hn = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < ho {
		by = hn
		goto aa
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho + 1
	by = hp
	goto aa
c0:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hC < hB {
		j = hB
		k = hy
		goto a
	}
	hD = hC
	goto c1
c2:
	a5 = 0
	nF = m.Env.PyObject_Size(m, d)
	a = m.M
	switch nF + 1 {
	case 0:
		x = a5
		y = a5
		z = d
		o = b
		A = h
		p = ce
		B = g
		C = 568
		q = a5
		D = a5
		E = a5
		F = a5
		G = i
		goto b
	default:
	case 2:
		goto c4
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hR {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hR + 1
c5:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[100])))
	bC = m.Env.PyObject_VectorcallMethod(m, nH, b+152, int32(-2147483647), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	Fn8067(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	if bC != 0 {
		goto c6
	}
	j = ci
	k = 572
	goto a
c3:
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hH {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hH + 1
c7:
	hI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hI + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	dM = 2
	dN = b + 152
	hJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hJ {
		cf = dM
		aN = a3
		bA = bz
		cg = dN
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hK
	if hK != 0 {
		cf = dM
		aN = a3
		bA = bz
		cg = dN
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cf = dM
	aN = a3
	bA = bz
	cg = dN
	goto ab
c4:
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(hP <= 1073741823) {
		ch = 0
		aA = ch
		aB = 0
		bV = b
		aR = h
		aC = g
		bW = d
		aD = ch
		aE = ch
		aF = ch
		aG = i
		goto o
	}
	hQ = hP + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = hQ
	bB = 0
	cT = bB
	cU = bB
	eP = d
	cV = b
	cW = h
	eQ = hQ
	cX = g
	cY = d
	cZ = bB
	c0 = bB
	c1 = bB
	c2 = i
	goto bI
c6:
	hS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hS {
		goto bd
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hT
	if hT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	bD = 0
	dQ = Fn8324(m, d, bD, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dQ
	hU = 573
	if dQ == bD {
		j = bD
		k = hU
		goto a
	}
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e == 0 {
		j = bD
		k = hU
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(nI))) = dQ
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+56))
	if hW == dR {
		goto c9
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX != 0 {
		goto da
	}
c9:
	nJ = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nJ
	nK = m.G1
	nL = m.G12
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, nK+61493, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cw = dR
	cx = 574
ac:
	bP = 0
	x = bP
	y = e
	z = d
	o = b
	A = h
	p = cw
	B = g
	C = cx
	q = bP
	D = bP
	E = bP
	F = bP
	G = i
	goto b
da:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[101])))
	aa = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, d, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	cj = 0
	au = 574
	if aa == cj {
		cw = cj
		cx = au
		goto ac
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nQ = m.G32
	if hY == nQ {
		goto db
	}
	nR = m.G31
	if hY != nR {
		goto dc
	}
db:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h0 {
		cm = hZ
		bE = hZ
		goto ad
	}
	h1 = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h1
	h2 = 0
	dT = h1
	ck = h2
	cl = h2
dd:
	if 1073741823 < dT {
		cm = ck
		bE = cl
		goto ad
	}
	h4 = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h4
	if h4 != 0 {
		cm = ck
		bE = cl
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cm = ck
	bE = cl
ad:
	cn = 0
	t = cn
	l = cn
	n = cn
	u = cn
	S = cm
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bE != 0 {
		goto de
	}
	nU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	nV = m.G32
	h5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if nU != nV {
		goto df
	}
	if h5 <= S {
		goto r
	}
	nW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(nW+S<<2)))
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if h6 < 1073741824 {
		dW = dU
		h8 = h6
		goto be
	}
	co = dU
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	K = co
	a6 = S + 1
dg:
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n0 = m.G31
	if id == n0 {
		goto dh
	}
	n1 = m.G32
	if id != n1 {
		goto di
	}
	ie = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ie != 2 {
		bF = ie
		goto bg
	}
	ig = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ih {
		ii = ig
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ih + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ii = n2
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if ij <= 1073741823 {
		iq = ij
		d3 = dZ
		goto bh
	}
	d4 = dZ
bi:
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ir {
		goto bj
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = is
	if is != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	r = d4
	f = oa
ae:
	if t == 0 {
		goto af
	}
	iD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iD {
		goto af
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iE
	if iE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	if u == iF {
		goto ag
	}
	iG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iG {
		goto ag
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iH
	if iH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iI == 0 {
		goto dk
	}
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(oi+iI<<2+-4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	v = cp
dm:
	iK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oj = m.G31
	if iK == oj {
		goto dn
	}
	ok = m.G32
	if iK != ok {
		goto do
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iL != 2 {
		bH = iL
		goto bk
	}
	iM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iN {
		iO = iM
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iN + 1
	ol = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iO = ol
dp:
	ea = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	ed = d9
bl:
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iW {
		goto bm
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iX
	if iX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	O = ed
ah:
	if n == 0 {
		goto ai
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto ai
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	c = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l == 0 {
		goto aj
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i8 {
		goto aj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i9
	if i9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ox = m.G29
	if bI != ox {
		goto dr
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = m.G29
	if ja != oy {
		goto ds
	}
	pP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	pQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(pP, pQ) != 0 {
		goto c
	}
n:
	ct = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	jx = 0
	if ct == jx {
		goto bn
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jy {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jy + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = f
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jz {
		aq = ct
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jz + 1
	pa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aq = pa
du:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = r
	jA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jA <= cu {
		goto bo
	}
	if cu <= jA>>1 {
		goto bo
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jB {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jB + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cu + 1
	pb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(pb+cu<<2))) = aq
dw:
	jC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jC {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jD
	if jD != 0 {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kg = aq
dx:
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
	t = f
	l = c
	n = O
	u = r
	S = a6
	goto m
dc:
	dS = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	if dS == 0 {
		cw = cj
		cx = au
		goto ac
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(nS)+112))
	if h3 == 0 {
		cw = cj
		cx = au
		goto ac
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aa)))
	dT = nT
	ck = -1
	cl = h3
	goto dd
bp:
	kk = 0
	x = t
	y = e
	z = d
	o = b
	A = h
	p = kk
	B = g
	C = au
	q = kk
	D = l
	E = n
	F = u
	G = i
	goto b
ak:
	x = t
	y = e
	z = d
	o = b
	A = h
	p = eH
	B = g
	C = au
	q = 0
	D = l
	E = n
	F = u
	G = i
	goto b
al:
	x = f
	y = e
	z = d
	o = b
	A = h
	p = eC
	B = g
	C = eD
	q = eE
	D = eF
	E = eG
	F = r
	G = i
	goto b
am:
	eC = eA
	eD = eB
	eE = 0
	eF = l
	eG = n
	goto al
an:
	eA = 0
	eB = 575
	goto am
ao:
	eC = ez
	eD = 575
	eE = a8
	eF = l
	eG = n
	goto al
bq:
	eC = kh
	eD = ki
	eE = kj
	eF = c
	eG = O
	goto al
ap:
	kh = ex
	ki = ey
	kj = 0
	goto bq
dy:
	ex = ba
	ey = 577
	goto ap
r:
	ia = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ia {
		goto br
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ib
	if ib != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ic {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ic + 1
dz:
	cJ = t
	cK = e
	bU = d
	cL = b
	cM = h
	cN = g
	cO = e
	cP = l
	cQ = n
	cR = u
	cS = i
	goto ax
de:
	dX = m.T0[bE].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dX
	if dX != 0 {
		K = dX
		a6 = S
		goto dg
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 == 0 {
		goto r
	}
	nX = m.G23
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = Fn8142(m, h9, nY)
	a = m.M
	if nZ == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
be:
	*(*int32)(unsafe.Add(a, uint32(dW))) = h8 + 1
	co = dW
	goto bf
df:
	if h5 <= S {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av+S<<2+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h7 {
		co = dV
		goto bf
	}
	dW = dV
	h8 = h7
	goto be
di:
	L = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if L == 0 {
		goto bp
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	it = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < it {
		goto bs
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = iu
	if iu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bs:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	ob = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	a7 = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	if a7 == d6 {
		iv = d6
		goto dA
	}
	bG = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bG != 0 {
		goto dB
	}
	iv = 1
dA:
	iw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iw {
		goto bt
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ix
	if ix != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bt:
	iy = 0
	oc = Fn8323(m)
	a = m.M
	if oc != 0 {
		eH = iy
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iz = m.G1
	if a7 != 0 {
		goto dC
	}
	iA = 21920
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz + iA
	od = m.G22
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, iz+45284, b+96)
	a = m.M
	x = t
	y = e
	z = d
	o = b
	A = h
	p = iy
	B = g
	C = au
	q = 0
	D = l
	E = n
	F = u
	G = i
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(d3))) = iq + 1
	d4 = d3
	goto bi
dE:
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	io = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < io {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = io + 1
dF:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741824 <= ip {
		d4 = d2
		goto bi
	}
	iq = ip
	d3 = d2
	goto bh
bg:
	if bF < 3 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	n3 = m.G1
	n4 = m.G22
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+104371, b+64)
	a = m.M
	il = 0
	x = t
	y = e
	z = d
	o = b
	A = h
	p = il
	B = g
	C = au
	q = il
	D = l
	E = n
	F = u
	G = i
	goto b
dh:
	ik = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ik == 2 {
		goto dE
	}
	bF = ik
	goto bg
dG:
	d0 = 0
	if bF < d0 {
		eH = d0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	im = m.G1
	if bF == 1 {
		goto dH
	}
	in = 21920
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = im + in
	n7 = m.G22
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, im+45284, b+80)
	a = m.M
	eH = d0
	goto ak
dH:
	in = 104833
	goto dI
dB:
	og = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oh = Fn8334(m, og)
	a = m.M
	if 0 <= oh {
		goto dJ
	}
	x = t
	y = e
	z = d
	o = b
	A = h
	p = L
	B = g
	C = au
	q = bG
	D = l
	E = n
	F = u
	G = i
	goto b
dC:
	iA = 104833
	goto dD
dJ:
	iB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iB {
		r = bG
		f = a7
		goto ae
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iC
	if iC != 0 {
		r = bG
		f = a7
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = bG
	f = a7
	goto ae
dk:
	d8 = Fn8333(m, e, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	if d8 == 0 {
		goto an
	}
	v = d8
	goto dm
j:
	goto dy
c:
	jF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jF + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jG + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	aO = 0
	jH = Fn8417(m, r, c)
	a = m.M
	if jH < aO {
		ba = aO
		goto j
	}
	if jH == 0 {
		goto dM
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < jJ {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ + 1
dN:
	pd = *(*int32)(unsafe.Add(a, uint32(c)))
	jM = b + 172
	eo = pd
dO:
	ep = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < eo {
		ab = ep
		goto aq
	}
	jN = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jN
	if jN != 0 {
		ab = ep
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = ep
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jO {
		goto bu
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jP
	if jP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bu:
	er = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	if er != 0 {
		goto dP
	}
	kh = aO
	ki = 577
	kj = ab
	goto bq
bv:
	ex = jE
	ey = 576
	goto ap
ar:
	jE = 0
	goto bv
h:
	if ap != 0 {
		goto c
	}
	goto n
bw:
	ap = base.B2i32(jw < 1)
	goto h
as:
	if bL == 0 {
		goto c
	}
	if bJ&2 != 0 {
		goto dQ
	}
	jv = bL
dR:
	jw = jv
	goto bw
dS:
	o8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = o8 - o9
	goto as
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	jt = m.G1
	if a8 != 0 {
		goto dU
	}
	ju = 21920
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jt + ju
	o5 = m.G22
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_Format(m, o6, jt+45284, b+48)
	a = m.M
	ez = eg
	goto ao
do:
	N = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if N == 0 {
		goto an
	}
	iY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iY {
		goto bx
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iZ
	if iZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bx:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	ot = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ot)+112))
	a8 = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if a8 == ee {
		i1 = ee
		goto dW
	}
	i0 = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i0
	if i0 != 0 {
		goto dX
	}
	i1 = 1
dW:
	i2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i2 {
		goto by
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i3
	if i3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
by:
	eg = 0
	ou = Fn8323(m)
	a = m.M
	if ou == eg {
		goto dT
	}
	ez = eg
	goto ao
dY:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iU {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iU + 1
dZ:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	iV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iV {
		ed = cq
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = iV + 1
	ed = cq
	goto bl
bk:
	if bH < 3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	om = m.G1
	on = m.G22
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, om+104371, b+16)
	a = m.M
	goto an
dn:
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iQ == 2 {
		goto dY
	}
	bH = iQ
	goto bk
d0:
	eb = 0
	iR = 575
	if bH < eb {
		eA = eb
		eB = iR
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	iS = m.G1
	if bH == 1 {
		goto d1
	}
	iT = 21920
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS + iT
	oq = m.G22
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, iS+45284, b+32)
	a = m.M
	eA = eb
	eB = iR
	goto am
d1:
	iT = 104833
	goto d2
dX:
	ov = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	ow = Fn8334(m, ov)
	a = m.M
	if ow < 0 {
		ez = N
		goto ao
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i4 {
		O = a8
		goto ah
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i5
	if i5 != 0 {
		O = a8
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = a8
	goto ah
i:
	js = 0
	if js <= aw {
		ap = aw
		goto h
	}
	jE = js
	goto bv
k:
	ao = m.Env.PyObject_RichCompare(m, f, c, int32(1))
	a = m.M
	if ao == 0 {
		goto ar
	}
	o0 = m.G9
	if ao == o0 {
		goto bz
	}
	o1 = m.G10
	if ao == o1 {
		goto bz
	}
	o2 = m.G5
	if ao != o2 {
		goto d3
	}
bz:
	o3 = m.G9
	cs = base.B2i32(ao == o3)
d4:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		aw = cs
		goto i
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		aw = cs
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aw = cs
	goto i
dr:
	oG = m.G28
	if bI != oG {
		goto d5
	}
	if f == c {
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = m.G28
	if je != oH {
		goto d6
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ != ei {
		goto d7
	}
	bK = int32(uint32(bJ) >> 3)
d8:
	if bK == 0 {
		goto c
	}
	if bK == 1 {
		goto dS
	}
	jk = bK << 2
	jl = 8
	ek = c + jk + jl
	el = bK
	em = f + jk + jl
d9:
	oI = *(*int32)(unsafe.Add(a, uint32(em)))
	oJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	en = oI - oJ
	if uint32(el) < 2 {
		bL = en
		goto as
	}
	jm = -4
	if en == 0 {
		ek = ek + jm
		el = el + -1
		em = em + jm
		goto d9
	}
	bL = en
	goto as
ds:
	oz = m.G28
	if ja != oz {
		goto k
	}
	bg = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eh) {
		goto ea
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(bg, base.F64_convert_i32_s(oA*(1-eh&3))) == 0 {
		goto n
	}
	goto c
ea:
	if uint64(base.I64_reinterpret_f64(bg)<<1) < 18437736874454810624 {
		goto eb
	}
	if base.F64_le(bg, float64(0)) != 0 {
		goto c
	}
	goto n
eb:
	jb = eh & 3
	if base.F64_ge(bg, float64(0)) == 0 {
		goto ec
	}
	if 1 < uint32(jb) {
		goto n
	}
	if base.F64_lt(bg, float64(1.073741824e+09)) != 0 {
		goto c
	}
ed:
	an = m.Env.PyObject_RichCompare(m, f, c, int32(1))
	a = m.M
	if an == 0 {
		goto ar
	}
	oB = m.G9
	if an == oB {
		goto bA
	}
	oC = m.G10
	if an == oC {
		goto bA
	}
	oD = m.G5
	if an != oD {
		goto ee
	}
bA:
	oE = m.G9
	cr = base.B2i32(an == oE)
ef:
	jc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jc {
		aw = cr
		goto i
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jd
	if jd != 0 {
		aw = cr
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aw = cr
	goto i
ec:
	if jb == 0 {
		goto c
	}
	if base.F64_gt(bg, float64(-1.073741824e+09)) != 0 {
		goto n
	}
	goto ed
ee:
	oF = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	cr = oF
	goto ef
d5:
	oM = m.G27
	if bI != oM {
		goto eg
	}
	if f == c {
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oO = m.G27
	if oN != oO {
		goto k
	}
	jn = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if jn != -1 {
		goto eh
	}
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto ar
	}
eh:
	ap = base.B2i32(jn < 1)
	goto h
d6:
	oK = m.G29
	if je != oK {
		goto k
	}
	oL = Fn8420(m, f, c)
	a = m.M
	aw = oL
	goto i
d7:
	jf = 3
	ej = bJ & jf
	jg = ei & jf
	if !(uint32(ej) <= uint32(jg)) {
		ap = 1
		goto h
	}
	if !(uint32(jg) <= uint32(ej)) {
		ap = 0
		goto h
	}
	jh = 3
	ji = int32(uint32(bJ) >> (uint(jh) % 32))
	jj = (ji - int32(uint32(ei)>>(uint(jh)%32))) * (1 - ej)
	if jj != 0 {
		jw = jj
		goto bw
	}
	bK = ji
	goto d8
eg:
	oQ = m.G35
	if bI != oQ {
		goto ei
	}
	if f == c {
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = m.G35
	if jo != oR {
		goto ej
	}
	oS = Fn8421(m, f, c)
	a = m.M
	ap = oS
	goto h
ei:
	oV = m.G36
	if bI != oV {
		goto k
	}
	if f == c {
		goto c
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G36
	if jp != oW {
		goto ek
	}
	oX = Fn8423(m, f, c)
	a = m.M
	ap = oX
	goto h
ej:
	oT = m.G36
	if jo != oT {
		goto k
	}
	oU = Fn8422(m, f, c)
	a = m.M
	ap = oU
	goto h
ek:
	oY = m.G35
	if jp != oY {
		goto k
	}
	oZ = Fn8424(m, f, c)
	a = m.M
	ap = oZ
	goto h
d3:
	o4 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cs = o4
	goto d4
dU:
	ju = 104833
	goto dV
dQ:
	jv = 0 - bL
	goto dR
bn:
	ex = jx
	ey = 579
	goto ap
bo:
	pc = m.Env.PyList_Append(m, e, aq)
	a = m.M
	if pc == -1 {
		goto bn
	}
	goto dw
dM:
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(jK < 1073741824) {
		pe = *(*int32)(unsafe.Add(a, uint32(b)+168))
		ab = pe
		goto aq
	}
	jL = jK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jL
	jM = b + 168
	eo = jL
	goto dO
dP:
	jQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jQ {
		w = er
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jQ + 1
	pf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	w = pf
el:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = O
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jR + 1
em:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ab
	jS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jS {
		goto bB
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jT
	if jT != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bB:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G32
	if a9 != pg {
		goto en
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jU == 0 {
		goto s
	}
	jV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jV {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jV + 1
eo:
	ph = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jW = ph + jU<<2 + -4
	es = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = w
	jX = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
at:
	ke = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ke {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kf
	if kf != 0 {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kg = w
	goto dx
d:
	kd = 0
	if T < kd {
		ba = kd
		goto j
	}
	goto at
s:
	bO = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bO == 0 {
		ba = aO
		goto j
	}
	ew = m.Env.PyObject_SetItem(m, e, bO, w)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kb {
		T = ew
		goto d
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kc
	if kc != 0 {
		T = ew
		goto d
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	T = ew
	goto d
en:
	pi = m.G11
	if a9 != pi {
		goto ep
	}
	pj = m.G11
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+8))
	bM = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bM == 0 {
		ba = aO
		goto j
	}
	et = m.T0[pl].(func(*base.Module, int32, int32, int32) int32)(m, e, bM, w)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jZ {
		T = et
		goto d
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j0
	if j0 != 0 {
		T = et
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	T = et
	goto d
ep:
	pm = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	j1 = pm & 96
	if j1 == 32 {
		goto au
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if j2 == 0 {
		goto au
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+8))
	if j3 == 0 {
		goto au
	}
	bN = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bN == 0 {
		ba = aO
		goto j
	}
	eu = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, e, bN, w)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j4 {
		T = eu
		goto d
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j5
	if j5 != 0 {
		T = eu
		goto d
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	T = eu
	goto d
au:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	if cv == 0 {
		goto bC
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if pn == 0 {
		goto bC
	}
	j6 = -1
	j7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if j7 == 0 {
		ev = j6
		goto bD
	}
	j8 = m.T0[j7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j8 < 0 {
		goto eq
	}
	ev = j8 + -1
bD:
	pr = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	ps = m.T0[pr].(func(*base.Module, int32, int32, int32) int32)(m, e, ev, w)
	a = m.M
	T = ps
	goto d
bC:
	if j1 != 32 {
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if j9 == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	if ka == 0 {
		goto s
	}
	pt = Fn8425(m, e, ka, -1, w)
	a = m.M
	T = pt
	goto d
eq:
	po = m.G30
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_ExceptionMatches(m, pp)
	a = m.M
	if pq == 0 {
		ba = aO
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ev = j6
	goto bD
cd:
	px = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if -1 < py {
		goto t
	}
	if -1 < ky {
		goto t
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	if pz&1073741824 == 0 {
		goto t
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if pA&64 == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)+172))
	if eI == 0 {
		goto er
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if kz < 1 {
		ac = cA
		goto g
	}
	kA = kz
	eJ = eI + 16
es:
	pB = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if pB == ax {
		goto Q
	}
	kB = kA + -1
	if kB == 0 {
		ac = cA
		goto g
	}
	kA = kB
	eJ = eJ + 4
	goto es
t:
	pD = m.Env.PyErr_GivenExceptionMatches(m, aP, ax)
	a = m.M
	eL = pD
	goto aJ
er:
	eK = aP
et:
	if eK == 0 {
		goto eu
	}
	kC = *(*int32)(unsafe.Add(a, uint32(eK)+128))
	if kC != ax {
		eK = kC
		goto et
	}
	goto Q
eu:
	pC = m.G18
	eL = base.B2i32(ax == pC)
	goto aJ
ce:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE == 0 {
		goto bE
	}
	pG = m.G16
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_GivenExceptionMatches(m, kE, pH)
	a = m.M
	if pI != 0 {
		goto ev
	}
	ac = 547
	goto g
bE:
	kF = Fn8112(m, eM)
	a = m.M
	if kF != 0 {
		ar = kF
		goto aK
	}
	ac = 547
	goto g
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
cf:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kG {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kG + 1
ew:
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kH + 1
ex:
	eN = 1
	eO = b + 152
	kI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kI {
		cC = eN
		ay = bS
		aQ = bR
		cD = eO
		goto R
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kJ
	if kJ != 0 {
		cC = eN
		ay = bS
		aQ = bR
		cD = eO
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	cC = eN
	ay = bS
	aQ = bR
	cD = eO
	goto R
}
func Fn11867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q7, e, h7, q8, h8, q9, h9, ra, rb, E, fg, z, ia, ib, ic, rc int32
	var rd, id, fh, re, ie, ig, rf, rg, rh, ri, rj, rk, rl, rm, ih, ii int32
	var rn, H, ij, ik, il, ro, rp, ap, im, in, fi, fj, bz, rq, rr, bA int32
	var io, ip, fk, aW, iq, ir, is, it, iu, iv, bB, iw, ix, iy, bC, iz int32
	var c, b6, iA, iB, iC, iD, iE, iF, iG, iH, iI, O, iJ, iK, iL, iM int32
	var iN, bD, rs, rt, aq, iO, iP, iQ, bE, b7, ru, rv, bF, iR, iS, iT int32
	var ar, x, iU, iV, iW, iX, fl, fm, t, em, en, eo, ep, aX, rw, rx int32
	var ry, iY, fn, iZ, i0, i1, i2, rz, rA, rB, rC, rD, rE, i3, fo, i4 int32
	var rF, b8, i5, i6, i7, i8, i9, as, rG, eq, fp, ja, at, jb, f, jc int32
	var jd, je, jf, rH, jg, rI, jh, rJ, rK, aY, ji, rL, fq, rM, b9, jj int32
	var jk, rN, rO, rP, jl, aZ, P, bG, jm, jn, jo, jp, rQ, rR, rS, rT int32
	var jq, jr, ca, js, jt, ju, rU, cb, jv, rV, a0, jw, rW, cc, jx, rX int32
	var jy, rY, jz, rZ, r0, cd, jA, r1, jB, r2, jC, r3, r4, er, jD, jE int32
	var r5, jF, r6, jG, r7, r8, fr, r9, sa, n, o, g, sb, jH, sc, jI int32
	var sd, se, p, jJ, jK, sf, fs, jL, sg, sh, q, si, jM, sj, ft, sk int32
	var ce, jN, jO, sl, sm, sn, so, sp, jP, a1, sq, u, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, es, jZ, j0, sr, ss, st, su, j1, j2, sv, Y int32
	var j3, a2, j4, j5, sw, fu, sx, cf, j6, j7, sy, sz, sA, sB, sC, j8 int32
	var j9, a3, sD, au, Q, ka, kb, cg, fv, a4, sE, kc, sF, kd, sG, h int32
	var sH, sI, sJ, sK, ke, kf, kg, sL, fw, kh, sM, sN, I, ki, sO, fx int32
	var sP, ch, kj, kk, sQ, sR, sS, kl, Z, sT, km, sU, kn, sV, sW, A int32
	var ko, kp, kq, sX, fy, sY, ci, kr, ks, sZ, s0, s1, kt, aa, s2, ku int32
	var s3, kv, s4, s5, ab, kw, kx, ky, s6, s7, fz, fA, kz, kA, kB, kC int32
	var kD, cj, bH, kE, B, kF, kG, kH, kI, kJ, s8, s9, kK, fB, ta, kL int32
	var kM, tb, tc, td, te, tf, tg, th, ti, kN, kO, tj, R, kP, kQ, kR int32
	var av, kS, kT, tk, tl, fC, fD, kU, kV, kW, kX, bI, kY, ck, kZ, tm int32
	var tn, bJ, k0, k1, k2, k3, k4, k5, k6, fE, k7, k8, k9, la, to, fF int32
	var lb, tp, tq, fG, lc, ld, tr, fH, le, ts, tt, fI, lf, lg, lh, tu int32
	var fJ, tv, cl, li, lj, tw, tx, ty, lk, fK, ll, lm, l, b, i, j int32
	var k, tz, ln, tA, lo, tB, tC, aw, lp, tD, fL, tE, cm, lq, lr, tF int32
	var tG, tH, ls, a5, lt, lu, lv, lw, lx, ly, lz, lA, tI, fM, tJ, cn int32
	var lB, lC, tK, tL, tM, lD, J, lE, lF, lG, tN, lH, lI, fN, et, lJ int32
	var S, lK, lL, co, lM, lN, tO, lO, tP, lP, tQ, tR, ax, lQ, tS, fO int32
	var tT, cp, lR, lS, tU, tV, tW, lT, a6, lU, lV, fP, lW, lX, lY, lZ int32
	var l2, l3, tX, fQ, tY, cq, l4, l5, tZ, t0, t1, l6, K, l7, l8, cr int32
	var l9, t2, ma, mb, fR, eu, mc, T, md, me, cs, mf, mg, t3, mh, t4 int32
	var mi, t5, t6, ay, mj, t7, fS, t8, ct, mk, ml, t9, ua, ub, mm, a7 int32
	var mn, mo, mp, mq, mr, ms, mt, mu, uc, fT, ud, cu, mv, mw, ue, uf int32
	var ug, mx, L, my, mz, mA, uh, mB, mC, fU, ev, mD, U, mE, mF, cv int32
	var mG, mH, fV, d, ui, mI, uj, mJ, uk, ul, V, mK, mL, mM, mN, um int32
	var mO, mP, ew, fW, mQ, C, mR, mS, cw, un, mT, uo, mU, up, uq, mV int32
	var mW, mX, mY, ur, mZ, us, m0, ut, uu, W, m1, m2, m3, m4, m5, uv int32
	var m6, m7, ex, fX, m8, D, m9, na, cx, uw, nb, ux, nc, uy, uz, nd int32
	var ne, nf, ng, nh, ey, uA, uB, r, ni, nj, nk, nl, uC, uD, nm, nn int32
	var ez, no, uE, np, fY, nq, nr, cy, uF, uG, uH, uI, fZ, ns, nt, nu int32
	var uJ, uK, uL, eA, nv, f0, nw, nx, ny, f1, cz, cA, nz, nA, F, nB int32
	var nC, uM, f2, a8, cB, nD, uN, uO, nE, nF, nG, nH, nI, nJ, s, v int32
	var nK, uP, f3, uQ, cC, nL, nM, uR, uS, uT, nN, ac, uU, nO, uV, nP int32
	var uW, uX, w, nQ, a9, nR, nS, nT, uY, f4, uZ, cD, nU, nV, u0, u1 int32
	var u2, nW, G, nX, u3, f5, u4, cE, nY, nZ, u5, u6, u7, n0, N, u8 int32
	var n1, u9, n2, va, vb, X, n3, vc, n4, vd, n5, ve, vf, ad, eB, vg int32
	var n6, vh, n7, vi, vj, az, f6, n8, n9, bK, oa, cF, vk, vl, f7, f8 int32
	var ob, oc, od, oe, of, cG, bL, og, cH, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, bM, oA, eC, oB int32
	var oC, oD, f9, ga, oE, oF, oG, vm, oH, oI, vn, vo, vp, cI, cJ, cK int32
	var oJ, oK, oL, oM, oN, oO, cL, oP, oQ, cM, cN, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, eD, eE, eF, eG, eH, eI, o1, gb, gc, gd, ge int32
	var gf, gg, gh, gi, cO, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg int32
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, gw, gx, gy, gz int32
	var gA, gB, gC, pt, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, cP, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, cQ, pH, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var y, ba, pI, pJ, pK, pL, pM, pN, pO, pP, aA, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, p0, aB, p1, p2, p3, p4, p5, p6, p7, p8, p9 int32
	var qa, qb, qc, qd, qe, qf, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, bb, bc, ae, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, qg int32
	var qh, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, qi, qj, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, qk, ql, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, hJ, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, qm, qn, ds, dt, du, dv, dw int32
	var bv, bw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, qo, qp, qq int32
	var qr, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, qs, qt, e2, e3, e4, e5, e6, bx, by, e7, e8, e9, fa, fb, fc int32
	var fd, fe, qu, qv, qw, qx, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, af, ag, ah, ai, aj, ak, al, am, an, ao, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, qy, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, qz, eb, ff, qA, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0 int32
	var vq, vr, q1, q2, vs, vt, q3, h6, q4, vu, vv, q5, q6 int64
	var vw, vx float64
	_, _, _ = uI, uL, vp
	q7 = m.G0
	e = q7 - 112
	m.G0 = e
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h7 + 1
b9:
	q8 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[102])))
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if h9 == 0 {
		goto ca
	}
	ra = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, l0, h8)
	a = m.M
	E = ra
cb:
	if E != 0 {
		goto cc
	}
	ia = 525
	ib = 0
cd:
	hK = ia
	hL = ib
	hM = 0
ad:
	hN = 0
	hO = hK
	hP = hL
	hQ = hM
	hR = hN
	hS = hN
	hT = hN
ae:
	hU = 0
	af = l1
	ag = hO
	ah = hP
	ai = hQ
	aj = hU
	ak = hU
	al = hU
	am = hR
	an = hS
	ao = hT
a:
	hV = af
	hW = ag
	hX = ah
	hY = ai
	hZ = 0
	h0 = aj
	h1 = ak
	h2 = al
	h3 = am
	h4 = an
	h5 = ao
af:
	qy = 0
	dY = qy
	dZ = hV
	d0 = hW
	d1 = hX
	d2 = hY
	d3 = hZ
	d4 = h0
	d5 = h1
	d6 = h2
	d7 = h3
	d8 = h4
	d9 = h5
	ea = qy
h:
	qz = m.G1
	Fn11626(m, qz+33559, d0, qz+2932)
	a = m.M
	eb = dY
	ff = dZ
	qA = 0
	ec = d1
	ed = d2
	ee = d3
	ef = d4
	eg = d5
	eh = d6
	ei = d7
	ej = d8
	ek = d9
	el = ea
ce:
	if E == 0 {
		goto n
	}
	qB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qB {
		goto n
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qC
	if qC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if ec == 0 {
		goto o
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qD {
		goto o
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qE
	if qE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
o:
	if ed == 0 {
		goto p
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qF {
		goto p
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qG
	if qG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
p:
	if ek == 0 {
		goto q
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qH {
		goto q
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qI
	if qI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
q:
	if ej == 0 {
		goto r
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qJ {
		goto r
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qK
	if qK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
r:
	if ei == 0 {
		goto s
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qL {
		goto s
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qM
	if qM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
s:
	if eh == 0 {
		goto t
	}
	qN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qN {
		goto t
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qO
	if qO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
t:
	if eg == 0 {
		goto u
	}
	qP = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qP {
		goto u
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qQ
	if qQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
u:
	if ef == 0 {
		goto v
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qR {
		goto v
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qS
	if qS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	if ee == 0 {
		goto w
	}
	qT = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qT {
		goto w
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qU
	if qU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
w:
	if eb == 0 {
		goto x
	}
	qV = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qV {
		goto x
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qW
	if qW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
x:
	if el == 0 {
		goto y
	}
	qX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qX {
		goto y
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qY
	if qY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
y:
	qZ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < qZ {
		goto ag
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = q0
	if q0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
ag:
	m.G0 = e + 112
	return qA
ca:
	rb = m.Env.PyObject_GetAttr(m, l0, h8)
	a = m.M
	E = rb
	goto cb
cf:
	ic = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rc = m.G28
	rd = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[103])))
	if ic != rc {
		goto cg
	}
	fh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fh&1 == 0 {
		goto ch
	}
	re = m.Env.PyLong_FromLong(m, int32(-1980))
	a = m.M
	H = re
e:
	if H != 0 {
		goto ci
	}
	ij = 0
	em = z
	en = 526
	eo = ij
	ep = ij
z:
	aX = 0
	gj = l1
	gk = em
	gl = en
	gm = eo
	gn = ep
	gp = aX
	gq = aX
	gr = aX
	gs = aX
	gt = aX
	gu = aX
	gv = aX
ah:
	o2 = gj
	o3 = gk
	o4 = gl
	o5 = gm
	o6 = gn
	o7 = gp
	o8 = 0
	o9 = gq
	pa = gr
	pb = gs
	pc = gt
	pd = gu
	pe = gv
cj:
	pf = o2
	pg = 0
	ph = o3
	pi = o4
	pj = o5
	pk = o6
	pl = o7
	pm = o8
	pn = o9
	po = pa
	pp = pb
	pq = pc
	pr = pd
	ps = pe
ck:
	p1 = pf
	p2 = pg
	p3 = ph
	p4 = pi
	p5 = pj
	p6 = pk
	p7 = 0
	p8 = pl
	p9 = pm
	qa = pn
	qb = po
	qc = pp
	qd = pq
	qe = pr
	qf = ps
cl:
	g5 = 0
	g6 = p1
	g7 = p2
	g8 = p3
	g9 = p4
	ha = p5
	hb = p6
	hc = p7
	hd = p8
	he = g5
	hf = g5
	hg = p9
	hh = qa
	hi = qb
	hj = qc
	hk = qd
	hl = qe
	hm = qf
	hn = g5
ai:
	ho = 0
	bb = g6
	bc = g7
	ae = g8
	bd = g9
	be = ha
	bf = hb
	bg = hc
	bh = ho
	bi = ho
	bj = ho
	bk = hd
	bl = he
	bm = hf
	bn = hg
	bo = hh
	bp = hi
	bq = hj
	br = hk
	bs = hl
	bt = hm
	bu = hn
d:
	qg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qg {
		goto aj
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qh
	if qh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	hp = bb
	hq = bc
	hr = bk
	hs = bd
	ht = be
	hu = bf
	hv = bg
	hw = bh
	hx = bi
	hy = bj
	hz = bu
	hA = bl
	hB = bm
	hC = bn
	hD = bo
	hE = bp
	hF = bq
	hG = br
	hH = bs
	hI = bt
cm:
	if hq == 0 {
		cR = hp
		cS = hr
		cT = hs
		cU = ht
		cV = hu
		cW = hv
		cX = hw
		cY = hx
		cZ = hy
		c0 = hz
		c1 = hA
		c2 = hB
		c3 = hC
		c4 = hD
		c5 = hE
		c6 = hF
		c7 = hG
		c8 = hH
		c9 = hI
		goto A
	}
	aC = hp
	aD = hq
	aE = hr
	aF = hs
	aG = ht
	aH = hu
	aI = hv
	aJ = hw
	aK = hx
	aL = hy
	aM = hz
	aN = hA
	aO = hB
	aP = hC
	aQ = hD
	aR = hE
	aS = hF
	aT = hG
	aU = hH
	aV = hI
f:
	qi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qi {
		cR = aC
		cS = aE
		cT = aF
		cU = aG
		cV = aH
		cW = aI
		cX = aJ
		cY = aK
		cZ = aL
		c0 = aM
		c1 = aN
		c2 = aO
		c3 = aP
		c4 = aQ
		c5 = aR
		c6 = aS
		c7 = aT
		c8 = aU
		c9 = aV
		goto A
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qj
	if qj != 0 {
		cR = aC
		cS = aE
		cT = aF
		cU = aG
		cV = aH
		cW = aI
		cX = aJ
		cY = aK
		cZ = aL
		c0 = aM
		c1 = aN
		c2 = aO
		c3 = aP
		c4 = aQ
		c5 = aR
		c6 = aS
		c7 = aT
		c8 = aU
		c9 = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cR = aC
	cS = aE
	cT = aF
	cU = aG
	cV = aH
	cW = aI
	cX = aJ
	cY = aK
	cZ = aL
	c0 = aM
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
	c8 = aU
	c9 = aV
A:
	if cW == 0 {
		da = cR
		db = cS
		dc = cT
		dd = cU
		de = cV
		df = cX
		dg = cY
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		goto B
	}
	eJ = cR
	eK = cS
	eL = cT
	eM = cU
	eN = cV
	eO = cW
	eP = cX
	eQ = cY
	eR = cZ
	eS = c0
	eT = c1
	eU = c2
	eV = c3
	eW = c4
	eX = c5
	eY = c6
	eZ = c7
	e0 = c8
	e1 = c9
cn:
	qk = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < qk {
		da = eJ
		db = eK
		dc = eL
		dd = eM
		de = eN
		df = eP
		dg = eQ
		dh = eR
		di = eS
		dj = eT
		dk = eU
		dl = eV
		dm = eW
		dn = eX
		do = eY
		dp = eZ
		dq = e0
		dr = e1
		goto B
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ql
	if ql != 0 {
		da = eJ
		db = eK
		dc = eL
		dd = eM
		de = eN
		df = eP
		dg = eQ
		dh = eR
		di = eS
		dj = eT
		dk = eU
		dl = eV
		dm = eW
		dn = eX
		do = eY
		dp = eZ
		dq = e0
		dr = e1
		goto B
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	da = eJ
	db = eK
	dc = eL
	dd = eM
	de = eN
	df = eP
	dg = eQ
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eW
	dn = eX
	do = eY
	dp = eZ
	dq = e0
	dr = e1
B:
	hJ = 0
	if df == hJ {
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		bv = dg
		bw = dh
		dx = di
		dy = dj
		dz = dk
		dA = dl
		dB = dm
		dC = dn
		dD = do
		dE = dp
		dF = dq
		dG = dr
		dH = hJ
		goto C
	}
	bN = da
	bO = db
	bP = dc
	bQ = dd
	bR = de
	bS = df
	bT = dg
	bU = dh
	bV = di
	bW = dj
	bX = dk
	bY = dl
	bZ = dm
	b0 = dn
	b1 = do
	b2 = dp
	b3 = dq
	b4 = dr
	b5 = hJ
D:
	qm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qm {
		ds = bN
		dt = bO
		du = bP
		dv = bQ
		dw = bR
		bv = bT
		bw = bU
		dx = bV
		dy = bW
		dz = bX
		dA = bY
		dB = bZ
		dC = b0
		dD = b1
		dE = b2
		dF = b3
		dG = b4
		dH = b5
		goto C
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qn
	if qn != 0 {
		ds = bN
		dt = bO
		du = bP
		dv = bQ
		dw = bR
		bv = bT
		bw = bU
		dx = bV
		dy = bW
		dz = bX
		dA = bY
		dB = bZ
		dC = b0
		dD = b1
		dE = b2
		dF = b3
		dG = b4
		dH = b5
		goto C
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	ds = bN
	dt = bO
	du = bP
	dv = bQ
	dw = bR
	bv = bT
	bw = bU
	dx = bV
	dy = bW
	dz = bX
	dA = bY
	dB = bZ
	dC = b0
	dD = b1
	dE = b2
	dF = b3
	dG = b4
	dH = b5
C:
	if bv == 0 {
		goto E
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qo {
		goto E
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qp
	if qp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
E:
	if bw == 0 {
		goto F
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qq {
		goto F
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qr
	if qr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	if dx == 0 {
		e2 = ds
		e3 = dt
		e4 = du
		e5 = dv
		e6 = dw
		bx = dy
		by = dz
		e7 = dA
		e8 = dB
		e9 = dC
		fa = dD
		fb = dE
		fc = dF
		fd = dG
		fe = dH
		goto G
	}
	dI = ds
	dJ = dt
	dK = du
	dL = dv
	dM = dw
	dN = dx
	dO = dy
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
ak:
	qs = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < qs {
		e2 = dI
		e3 = dJ
		e4 = dK
		e5 = dL
		e6 = dM
		bx = dO
		by = dP
		e7 = dQ
		e8 = dR
		e9 = dS
		fa = dT
		fb = dU
		fc = dV
		fd = dW
		fe = dX
		goto G
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = qt
	if qt != 0 {
		e2 = dI
		e3 = dJ
		e4 = dK
		e5 = dL
		e6 = dM
		bx = dO
		by = dP
		e7 = dQ
		e8 = dR
		e9 = dS
		fa = dT
		fb = dU
		fc = dV
		fd = dW
		fe = dX
		goto G
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	e2 = dI
	e3 = dJ
	e4 = dK
	e5 = dL
	e6 = dM
	bx = dO
	by = dP
	e7 = dQ
	e8 = dR
	e9 = dS
	fa = dT
	fb = dU
	fc = dV
	fd = dW
	fe = dX
G:
	if bx == 0 {
		goto H
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qu {
		goto H
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qv
	if qv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
H:
	if by == 0 {
		goto I
	}
	qw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qw {
		goto I
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qx
	if qx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	dY = e7
	dZ = e2
	d0 = e4
	d1 = e5
	d2 = e6
	d3 = e3
	d4 = e8
	d5 = e9
	d6 = fa
	d7 = fb
	d8 = fc
	d9 = fd
	ea = fe
	goto h
cc:
	fg = 0
	z = Fn11817(m, E, fg, fg)
	a = m.M
	if z != 0 {
		goto cf
	}
	ia = 526
	ib = fg
	goto cd
co:
	ih = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ie != 0 {
		goto cp
	}
	ii = ih
cq:
	rn = m.Env.PyLong_FromLong(m, ii+-1980)
	a = m.M
	H = rn
	goto e
cg:
	rk = m.G29
	if ic != rk {
		goto cr
	}
	vw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	rl = m.Env.PyFloat_FromDouble(m, base.F64_add(vw, float64(-1980)))
	a = m.M
	H = rl
	goto e
ch:
	ie = fh & 2
	ig = int32(uint32(fh) >> 3)
	if ig == 1 {
		goto co
	}
	if ig != 2 {
		goto cs
	}
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	q1 = vq<<30 | vr
	if ie != 0 {
		goto ct
	}
	q2 = q1
cu:
	rf = m.Env.PyLong_FromLongLong(m, q2+-1980)
	a = m.M
	H = rf
	goto e
cs:
	rg = m.G28
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+48))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	rj = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, z, id)
	a = m.M
	H = rj
	goto e
ct:
	q2 = 0 - q1
	goto cu
cr:
	rm = m.Env.PyNumber_Subtract(m, z, id)
	a = m.M
	H = rm
	goto e
cp:
	ii = 0 - ih
	goto cq
al:
	aB = 0
	p1 = l1
	p2 = aB
	p3 = pV
	p4 = pW
	p5 = pX
	p6 = pY
	p7 = pZ
	p8 = aB
	p9 = aB
	qa = aB
	qb = aB
	qc = aB
	qd = aB
	qe = aB
	qf = p0
	goto cl
am:
	pU = 0
	pV = pQ
	pW = pR
	pX = pS
	pY = pU
	pZ = pT
	p0 = pU
	goto al
an:
	aA = 0
	aC = l1
	aD = aY
	aE = aA
	aF = pI
	aG = c
	aH = f
	aI = pJ
	aJ = pK
	aK = pL
	aL = pM
	aM = pN
	aN = pO
	aO = pP
	aP = aA
	aQ = aA
	aR = aA
	aS = aA
	aT = aA
	aU = aA
	aV = aA
	goto f
ao:
	ba = 0
	pI = 528
	pJ = ba
	pK = ba
	pL = ba
	pM = ba
	pN = ba
	pO = ba
	pP = ba
	goto an
ap:
	y = 0
	if gX == y {
		dY = y
		dZ = gW
		d0 = gY
		d1 = c
		d2 = f
		d3 = y
		d4 = gZ
		d5 = g0
		d6 = g1
		d7 = g2
		d8 = g3
		d9 = g4
		ea = y
		goto h
	}
	bb = gW
	bc = y
	ae = gX
	bd = gY
	be = c
	bf = f
	bg = y
	bh = y
	bi = y
	bj = y
	bk = y
	bl = y
	bm = y
	bn = y
	bo = gZ
	bp = g0
	bq = g1
	br = g2
	bs = g3
	bt = g4
	bu = y
	goto d
aq:
	af = pH
	ag = 542
	ah = c
	ai = f
	aj = jJ
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
ar:
	cQ = 0
	eJ = pu
	eK = pv
	eL = pw
	eM = c
	eN = px
	eO = py
	eP = cQ
	eQ = cQ
	eR = cQ
	eS = cQ
	eT = cQ
	eU = pz
	eV = pA
	eW = pB
	eX = pC
	eY = pD
	eZ = pE
	e0 = pF
	e1 = pG
	goto cn
J:
	af = h
	ag = 545
	ah = c
	ai = f
	aj = I
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
K:
	cP = 0
	bN = h
	bO = cP
	bP = gM
	bQ = c
	bR = f
	bS = gN
	bT = gO
	bU = gP
	bV = gQ
	bW = cP
	bX = cP
	bY = cP
	bZ = gR
	b0 = gS
	b1 = gT
	b2 = gU
	b3 = gV
	b4 = g
	b5 = cP
	goto D
L:
	gM = gD
	gN = gE
	gO = gF
	gP = gG
	gQ = 0
	gR = gH
	gS = gI
	gT = gJ
	gU = gK
	gV = gL
	goto K
M:
	pt = 0
	gD = gw
	gE = gx
	gF = pt
	gG = pt
	gH = gy
	gI = gz
	gJ = gA
	gK = gB
	gL = gC
	goto L
as:
	gw = 546
	gx = A
	gy = I
	gz = q
	gA = p
	gB = n
	gC = o
	goto M
at:
	sH = m.G9
	if h == sH {
		goto au
	}
	sI = m.G10
	if h == sI {
		goto au
	}
	sJ = m.G5
	if h != sJ {
		goto cv
	}
au:
	sK = m.G9
	kg = base.B2i32(h == sK)
cw:
	if kg != 0 {
		goto cx
	}
	l = 0
	b = q
	i = p
	j = n
	k = o
cy:
	tz = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[111])))
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if lo == 0 {
		goto cz
	}
	tB = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, l0, ln)
	a = m.M
	aw = tB
cA:
	if aw != 0 {
		goto cB
	}
	af = h
	ag = 551
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
cC:
	jZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jZ {
		goto av
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j0
	if j0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
av:
	sr = m.G9
	if u == sr {
		goto aw
	}
	ss = m.G10
	if u == ss {
		goto aw
	}
	st = m.G5
	if u != st {
		goto cD
	}
aw:
	su = m.G9
	j3 = base.B2i32(u == su)
cE:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j3 != 0 {
		goto cF
	}
	if 1073741823 < a2 {
		goto ax
	}
	j4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j4
	if j4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	j5 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[109])))
	fu = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[112])))
	sx = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sw, fu, sx)
	a = m.M
	if cf == 0 {
		goto cG
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j6 {
		a3 = cf
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j6 + 1
	a3 = cf
ay:
	sD = m.G5
	au = Fn11871(m, o, a3)
	a = m.M
	if au != 0 {
		goto cH
	}
	Q = 0
	aC = sD
	aD = a3
	aE = Q
	aF = 542
	aG = c
	aH = f
	aI = Q
	aJ = Q
	aK = Q
	aL = Q
	aM = Q
	aN = Q
	aO = Q
	aP = Q
	aQ = Q
	aR = q
	aS = p
	aT = n
	aU = o
	aV = g
	goto f
az:
	es = 0
	pu = jQ
	pv = es
	pw = jR
	px = jS
	py = jT
	pz = es
	pA = es
	pB = es
	pC = jU
	pD = jV
	pE = jW
	pF = jX
	pG = jY
	goto ar
i:
	jb = 0
	f = Fn11869(m, ar, at, jb)
	a = m.M
	if f != 0 {
		goto cI
	}
	pV = ar
	pW = fl
	pX = c
	pY = 0
	pZ = at
	p0 = jb
	goto al
aA:
	if 1073741823 < fp {
		at = eq
		goto i
	}
	ja = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ja
	if ja != 0 {
		at = eq
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	at = eq
	goto i
cJ:
	rG = *(*int32)(unsafe.Add(a, uint32(t)))
	eq = b8
	fp = rG
	goto aA
aB:
	as = 0
	pf = l1
	pg = i5
	ph = i6
	pi = i7
	pj = i8
	pk = i9
	pl = as
	pm = as
	pn = as
	po = as
	pp = as
	pq = as
	pr = as
	ps = as
	goto ck
cK:
	rw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rx = m.G28
	ry = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[107])))
	if rw != rx {
		goto cL
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fn&1 == 0 {
		goto cM
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if iZ <= 1073741823 {
		goto cN
	}
	at = t
	goto i
ci:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ik {
		goto aC
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = il
	if il != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[104])))
	ap = Fn11868(m, H, rp, 9)
	a = m.M
	if ap != 0 {
		goto cO
	}
	iw = H
	ix = 526
	iy = 0
cP:
	bC = 0
	iA = iw
	iB = ix
	iC = bC
	iD = iy
	iE = bC
	iF = bC
	iG = bC
	iH = bC
	iI = bC
cQ:
	O = 0
	aC = l1
	aD = iA
	aE = O
	aF = iB
	aG = O
	aH = O
	aI = iC
	aJ = iD
	aK = iE
	aL = iF
	aM = iG
	aN = iH
	aO = iI
	aP = O
	aQ = O
	aR = O
	aS = O
	aT = O
	aU = O
	aV = O
	goto f
cR:
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto aD
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aD:
	iL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iL {
		goto aE
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM
	if iM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aE:
	iN = 0
	bD = Fn11817(m, E, 3, iN)
	a = m.M
	if bD != 0 {
		goto cS
	}
	hK = 527
	hL = c
	hM = iN
	goto ad
cT:
	iz = 0
	c = Fn11869(m, aW, bB, iz)
	a = m.M
	if c != 0 {
		goto cR
	}
	b6 = 0
	iA = aW
	iB = iu
	iC = bB
	iD = iz
	iE = b6
	iF = b6
	iG = b6
	iH = b6
	iI = b6
	goto cQ
cO:
	im = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < im {
		goto aF
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = in
	if in != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	fi = 526
	fj = 0
	bz = Fn11817(m, E, 1, fj)
	a = m.M
	if bz == 0 {
		em = ap
		en = fi
		eo = fj
		ep = 0
		goto z
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[105])))
	bA = Fn11868(m, bz, rr, 5)
	a = m.M
	if bA == 0 {
		i5 = bz
		i6 = ap
		i7 = fi
		i8 = fj
		i9 = 0
		goto aB
	}
	io = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aG:
	fk = 0
	aW = Fn11869(m, ap, bA, fk)
	a = m.M
	if aW == fk {
		pQ = ap
		pR = fi
		pS = fk
		pT = bA
		goto am
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iq {
		goto aH
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ir
	if ir != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	is = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < is {
		goto aI
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = it
	if it != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	iu = 526
	iv = 0
	bB = Fn11817(m, E, 2, iv)
	a = m.M
	if bB != 0 {
		goto cT
	}
	iw = aW
	ix = iu
	iy = iv
	goto cP
cS:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[106])))
	aq = Fn11868(m, bD, rt, 11)
	a = m.M
	if aq == 0 {
		em = bD
		en = 527
		eo = c
		ep = 0
		goto z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iO {
		goto aJ
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iP
	if iP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aJ:
	iQ = 0
	bE = Fn11817(m, E, 4, iQ)
	a = m.M
	if bE == 0 {
		b7 = 0
		jQ = l1
		jR = 527
		jS = iQ
		jT = aq
		jU = b7
		jV = b7
		jW = b7
		jX = b7
		jY = b7
		goto az
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[105])))
	bF = Fn11868(m, bE, rv, 5)
	a = m.M
	if bF == 0 {
		pQ = bE
		pR = 527
		pS = c
		pT = aq
		goto am
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iR {
		goto aK
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iS
	if iS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	iT = 0
	ar = Fn11869(m, aq, bF, iT)
	a = m.M
	if ar == 0 {
		x = 0
		aC = l1
		aD = bF
		aE = x
		aF = 527
		aG = c
		aH = x
		aI = aq
		aJ = iT
		aK = x
		aL = x
		aM = x
		aN = x
		aO = x
		aP = x
		aQ = x
		aR = x
		aS = x
		aT = x
		aU = x
		aV = x
		goto f
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iU {
		goto aL
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iV
	if iV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	iW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iW {
		goto aM
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iX
	if iX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aM:
	fl = 527
	fm = 0
	t = Fn11817(m, E, 5, fm)
	a = m.M
	if t != 0 {
		goto cK
	}
	em = ar
	en = fl
	eo = c
	ep = fm
	goto z
j:
	if b8 != 0 {
		goto cJ
	}
	i5 = t
	i6 = ar
	i7 = fl
	i8 = c
	i9 = fm
	goto aB
cU:
	i3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if i1 != 0 {
		goto cV
	}
	fo = i3
cW:
	i4 = base.I32_div_s(fo, int32(2))
	rF = m.Env.PyLong_FromLong(m, i4-base.B2i32(fo < i4<<1))
	a = m.M
	b8 = rF
	goto j
cL:
	rE = m.Env.PyNumber_FloorDivide(m, t, iY)
	a = m.M
	b8 = rE
	goto j
cM:
	i1 = fn & 2
	i2 = int32(uint32(fn) >> 3)
	if i2 == 1 {
		goto cU
	}
	if i2 != 2 {
		goto cX
	}
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	q3 = vs<<30 | vt
	if i1 != 0 {
		goto cY
	}
	h6 = q3
cZ:
	q4 = base.I64_div_s(h6, int64(2))
	rz = m.Env.PyLong_FromLongLong(m, q4-base.I64_extend_i32_u(base.B2i32(h6 < q4<<1)))
	a = m.M
	b8 = rz
	goto j
cN:
	i0 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = i0
	eq = t
	fp = i0
	goto aA
cX:
	rA = m.G28
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+48))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+116))
	rD = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, t, iY)
	a = m.M
	b8 = rD
	goto j
cY:
	h6 = 0 - q3
	goto cZ
cV:
	fo = 0 - i3
	goto cW
cI:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jc {
		goto aN
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jd
	if jd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aN:
	je = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < je {
		goto aO
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jf
	if jf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aO:
	rH = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[108])))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jh == 0 {
		goto c0
	}
	rJ = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l0, jg)
	a = m.M
	aY = rJ
c1:
	if aY != 0 {
		goto c2
	}
	hK = 528
	hL = c
	hM = f
	goto ad
c0:
	rK = m.Env.PyObject_GetAttr(m, l0, jg)
	a = m.M
	aY = rK
	goto c1
c2:
	ji = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[109])))
	fq = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[110])))
	rM = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, rL, fq, rM)
	a = m.M
	if b9 == 0 {
		goto c3
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jj {
		aZ = b9
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jj + 1
	aZ = b9
aP:
	P = Fn11870(m, aY, aZ)
	a = m.M
	if P != 0 {
		goto c4
	}
	bG = 0
	pI = 528
	pJ = aZ
	pK = bG
	pL = bG
	pM = bG
	pN = bG
	pO = bG
	pP = bG
	goto an
c3:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto c5
	}
	rN = m.G16
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jk, rO)
	a = m.M
	if rP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	jl = Fn11645(m, fq)
	a = m.M
	if jl == 0 {
		goto ao
	}
	aZ = jl
	goto aP
c4:
	jm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jm {
		goto aQ
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jn
	if jn != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jo {
		goto aR
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jp
	if jp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	rQ = m.G9
	if P == rQ {
		goto aS
	}
	rR = m.G10
	if P == rR {
		goto aS
	}
	rS = m.G5
	if P != rS {
		goto c6
	}
aS:
	rT = m.G9
	js = base.B2i32(P == rT)
c7:
	jt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jt {
		goto aT
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ju
	if ju != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	if js == 0 {
		goto c8
	}
	rU = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[113])))
	jv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jv <= 1073741823 {
		goto c9
	}
	n = cb
	o = cb
	g = cb
k:
	sb = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[114])))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if jI == 0 {
		goto da
	}
	sd = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	p = sd
db:
	jJ = 0
	if p != 0 {
		goto dc
	}
	jK = 0
	af = l1
	ag = 536
	ah = c
	ai = f
	aj = jJ
	ak = jK
	al = jK
	am = n
	an = o
	ao = g
	goto a
c6:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if jq <= jr {
		js = jr
		goto c7
	}
	ca = 0
	gW = l1
	gX = P
	gY = 528
	gZ = jq
	g0 = ca
	g1 = ca
	g2 = ca
	g3 = ca
	g4 = ca
	goto ap
dd:
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx + 1
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[113])))
	n = sa
	o = cc
	g = a0
	goto k
c8:
	rX = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[115])))
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if jz == 0 {
		goto de
	}
	rZ = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, l0, jy)
	a = m.M
	cd = rZ
df:
	jA = 0
	if cd != 0 {
		goto dg
	}
	jD = 532
	jE = 0
dh:
	hO = jD
	hP = c
	hQ = f
	hR = jA
	hS = 0
	hT = jE
	goto ae
c9:
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv + 1
	rV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[113])))
	jw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(jw <= 1073741823) {
		n = a0
		o = a0
		g = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jw + 1
	rW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[113])))
	jx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if jx <= 1073741823 {
		goto dd
	}
	n = cc
	o = cc
	g = a0
	goto k
de:
	r0 = m.Env.PyObject_GetAttr(m, l0, jy)
	a = m.M
	cd = r0
	goto df
di:
	r5 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[116])))
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if jG == 0 {
		goto dj
	}
	r7 = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, l0, jF)
	a = m.M
	fr = r7
dk:
	if fr == 0 {
		goto dl
	}
	n = fr
	o = er
	g = cd
	goto k
dg:
	r1 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[117])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if jC == 0 {
		goto dm
	}
	r3 = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	er = r3
dn:
	if er != 0 {
		goto di
	}
	jD = 533
	jE = cd
	goto dh
dm:
	r4 = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	er = r4
	goto dn
dj:
	r8 = m.Env.PyObject_GetAttr(m, l0, jF)
	a = m.M
	fr = r8
	goto dk
dl:
	hO = 534
	hP = c
	hQ = f
	hR = jA
	hS = er
	hT = cd
	goto ae
da:
	se = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	p = se
	goto db
dc:
	sf = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[113])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < jL {
		q = fs
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = jL + 1
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[113])))
	q = sh
do:
	si = m.G5
	if l1 != si {
		h = l1
		goto at
	}
	jM = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[109])))
	ft = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[112])))
	sk = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, sj, ft, sk)
	a = m.M
	if ce == 0 {
		goto dp
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		a1 = ce
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jN + 1
	a1 = ce
aU:
	sq = m.G5
	u = Fn11871(m, n, a1)
	a = m.M
	if u != 0 {
		goto cC
	}
	jQ = sq
	jR = 542
	jS = f
	jT = a1
	jU = q
	jV = p
	jW = n
	jX = o
	jY = g
	goto az
dp:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == 0 {
		goto dq
	}
	sl = m.G16
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.G5
	so = m.Env.PyErr_GivenExceptionMatches(m, jO, sm)
	a = m.M
	if so == 0 {
		pH = sn
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	sp = m.G5
	jP = Fn11645(m, ft)
	a = m.M
	if jP == 0 {
		pH = sp
		goto aq
	}
	a1 = jP
	goto aU
cD:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	sv = m.G5
	if j1 <= j2 {
		j3 = j2
		goto cE
	}
	Y = 0
	hp = sv
	hq = u
	hr = Y
	hs = 542
	ht = c
	hu = f
	hv = Y
	hw = Y
	hx = Y
	hy = Y
	hz = Y
	hA = Y
	hB = Y
	hC = Y
	hD = j1
	hE = q
	hF = p
	hG = n
	hH = o
	hI = g
	goto cm
c:
	sE = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < kc {
		goto aV
	}
	sF = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(sF))) = kd
	if kd != 0 {
		goto aV
	}
	sG = m.G5
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
aV:
	h = a4
	goto at
aW:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	a4 = fv
	goto c
aX:
	af = j9
	ag = 542
	ah = c
	ai = f
	aj = 0
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
cF:
	if 1073741823 < a2 {
		a4 = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
	if a2 == 1073741823 {
		a4 = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 == 0 {
		fv = u
		goto aW
	}
	a4 = u
	goto c
cG:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto dr
	}
	sy = m.G16
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.G5
	sB = m.Env.PyErr_GivenExceptionMatches(m, j7, sz)
	a = m.M
	if sB == 0 {
		j9 = sA
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	sC = m.G5
	j8 = Fn11645(m, fu)
	a = m.M
	if j8 != 0 {
		a3 = j8
		goto ay
	}
	j9 = sC
	goto aX
cH:
	ka = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ka {
		goto aY
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kb
	if kb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		a4 = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
	if cg == 1073741823 {
		a4 = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		a4 = au
		goto c
	}
	fv = au
	goto aW
cv:
	ke = 0
	kf = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ke <= kf {
		kg = kf
		goto cw
	}
	af = h
	ag = 543
	ah = c
	ai = f
	aj = ke
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
aZ:
	hV = h
	hW = 549
	hX = c
	hY = f
	hZ = 0
	h0 = I
	h1 = q
	h2 = fE
	h3 = fG
	h4 = fI
	h5 = g
	goto af
cx:
	sL = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[118])))
	kh = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kh {
		I = fw
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kh + 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[118])))
	I = sN
ds:
	ki = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[109])))
	fx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[119])))
	sP = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, sO, fx, sP)
	a = m.M
	if ch == 0 {
		goto dt
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kj {
		Z = ch
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = kj + 1
	Z = ch
a0:
	sT = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[120])))
	sU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if kn == 0 {
		goto du
	}
	sV = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, Z, km)
	a = m.M
	A = sV
dv:
	if A != 0 {
		goto dw
	}
	kP = Z
	kQ = 545
	kR = 0
dx:
	av = 0
	aC = h
	aD = kP
	aE = av
	aF = kQ
	aG = c
	aH = f
	aI = av
	aJ = kR
	aK = av
	aL = av
	aM = av
	aN = av
	aO = av
	aP = av
	aQ = I
	aR = q
	aS = p
	aT = n
	aU = o
	aV = g
	goto f
dt:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto dy
	}
	sQ = m.G16
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, kk, sR)
	a = m.M
	if sS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	kl = Fn11645(m, fx)
	a = m.M
	if kl == 0 {
		goto J
	}
	Z = kl
	goto a0
du:
	sW = m.Env.PyObject_GetAttr(m, Z, km)
	a = m.M
	A = sW
	goto dv
dz:
	kS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kS {
		goto a1
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kT
	if kT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a1:
	tk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tl = m.G21
	if tk == tl {
		goto dA
	}
	bI = 0
	kY = e + 48 | 4
	ck = A
	kZ = -2147483643
dB:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = R
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = tn
	bJ = Fn11635(m, ck, kY, kZ)
	a = m.M
	if bI == 0 {
		goto N
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < k0 {
		goto N
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = k1
	if k1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
N:
	k2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k2 {
		goto a2
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k3
	if k3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	k4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k4 {
		goto a3
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k5
	if k5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	if bJ == 0 {
		goto J
	}
	k6 = 0
	fE = Fn11827(m, p, bJ, k6)
	a = m.M
	if fE != 0 {
		goto dC
	}
	gj = h
	gk = bJ
	gl = 545
	gm = c
	gn = f
	gp = k6
	gq = I
	gr = q
	gs = p
	gt = n
	gu = o
	gv = g
	goto ah
dw:
	ko = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ko {
		goto a4
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kp
	if kp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	kq = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[109])))
	fy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[119])))
	sY = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, sX, fy, sY)
	a = m.M
	if ci == 0 {
		goto dD
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kr {
		aa = ci
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kr + 1
	aa = ci
a5:
	s2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[122])))
	s3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if kv == 0 {
		goto dE
	}
	s4 = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, aa, ku)
	a = m.M
	ab = s4
dF:
	kw = 546
	if ab != 0 {
		goto dG
	}
	gD = kw
	gE = A
	gF = 0
	gG = aa
	gH = I
	gI = q
	gJ = p
	gK = n
	gL = o
	goto L
dD:
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto dH
	}
	sZ = m.G16
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_GivenExceptionMatches(m, ks, s0)
	a = m.M
	if s1 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	kt = Fn11645(m, fy)
	a = m.M
	if kt == 0 {
		goto as
	}
	aa = kt
	goto a5
dE:
	s5 = m.Env.PyObject_GetAttr(m, aa, ku)
	a = m.M
	ab = s5
	goto dF
dG:
	kx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kx {
		goto a6
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ky
	if ky != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	s6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s7 = m.G21
	if s6 == s7 {
		goto dI
	}
	kD = e + 52
	cj = ab
	bH = 0
	kE = -2147483647
dJ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bH
	B = Fn11635(m, cj, kD, kE)
	a = m.M
	if bH == 0 {
		goto O
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kF {
		goto O
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kG
	if kG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
O:
	kH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kH {
		goto a7
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kI
	if kI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	if B == 0 {
		gw = kw
		gx = A
		gy = I
		gz = q
		gA = p
		gB = n
		gC = o
		goto M
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	s8 = m.G28
	s9 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[123])))
	if kJ != s8 {
		goto dK
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fB&1 == 0 {
		goto dL
	}
	ta = m.Env.PyLong_FromLong(m, int32(-4))
	a = m.M
	R = ta
g:
	if R != 0 {
		goto dz
	}
	kP = B
	kQ = 546
	kR = A
	goto dx
dI:
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < kz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = kz + 1
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kA + 1
dN:
	kB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kB {
		goto a8
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kC
	if kC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	kD = e + 48
	cj = fz
	bH = fA
	kE = 2
	goto dJ
dO:
	kN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kL != 0 {
		goto dP
	}
	kO = kN
dQ:
	tj = m.Env.PyLong_FromLong(m, kO+-4)
	a = m.M
	R = tj
	goto g
dK:
	tg = m.G29
	if kJ != tg {
		goto dR
	}
	vx = *(*float64)(unsafe.Add(a, uint32(B)+8))
	th = m.Env.PyFloat_FromDouble(m, base.F64_add(vx, float64(-4)))
	a = m.M
	R = th
	goto g
dL:
	kL = fB & 2
	kM = int32(uint32(fB) >> 3)
	if kM == 1 {
		goto dO
	}
	if kM != 2 {
		goto dS
	}
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	q5 = vu<<30 | vv
	if kL != 0 {
		goto dT
	}
	q6 = q5
dU:
	tb = m.Env.PyLong_FromLongLong(m, q6+-4)
	a = m.M
	R = tb
	goto g
dS:
	tc = m.G28
	td = *(*int32)(unsafe.Add(a, uint32(tc)+48))
	te = *(*int32)(unsafe.Add(a, uint32(td)+4))
	tf = m.T0[te].(func(*base.Module, int32, int32) int32)(m, B, kK)
	a = m.M
	R = tf
	goto g
dT:
	q6 = 0 - q5
	goto dU
dR:
	ti = m.Env.PyNumber_Subtract(m, B, kK)
	a = m.M
	R = ti
	goto g
dP:
	kO = 0 - kN
	goto dQ
dA:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kU {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = kU + 1
dV:
	kV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kV {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kV + 1
dW:
	kW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kW {
		goto a9
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kX
	if kX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a9:
	bI = fD
	kY = e + 48
	ck = fC
	kZ = 6
	goto dB
dC:
	k7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < k7 {
		goto ba
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = k8
	if k8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	k9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k9 {
		goto bb
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = la
	if la != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bb:
	to = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[124])))
	lb = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lb {
		fG = fF
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lb + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[124])))
	fG = tq
dX:
	lc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lc {
		goto bc
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ld
	if ld != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	tr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[124])))
	le = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < le {
		fI = fH
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = le + 1
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[124])))
	fI = tt
dY:
	lf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	lh = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[109])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[125])))
	tv = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, tu, fJ, tv)
	a = m.M
	if cl == 0 {
		goto dZ
	}
	li = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < li {
		fK = cl
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = li + 1
	fK = cl
be:
	ll = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ll {
		goto bf
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lm
	if lm != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bf:
	l = I
	b = fK
	i = fE
	j = fG
	k = fI
	goto cy
dZ:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto d0
	}
	tw = m.G16
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_GivenExceptionMatches(m, lj, tx)
	a = m.M
	if ty == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lk = Fn11645(m, fJ)
	a = m.M
	if lk == 0 {
		goto aZ
	}
	fK = lk
	goto be
cz:
	tC = m.Env.PyObject_GetAttr(m, l0, ln)
	a = m.M
	aw = tC
	goto cA
cB:
	lp = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[109])))
	fL = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[126])))
	tE = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tD, fL, tE)
	a = m.M
	if cm == 0 {
		goto d1
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lq {
		a5 = cm
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = lq + 1
	a5 = cm
bg:
	lt = 0
	lu = Fn11801(m, aw, a5)
	a = m.M
	if lt <= lu {
		goto d2
	}
	eD = a5
	eE = 551
	eF = aw
	eG = lt
	eH = 0
	eI = b
P:
	o1 = 0
	gb = o1
	gc = eD
	gd = eE
	ge = o1
	gf = eF
	gg = eG
	gh = eH
	gi = eI
bh:
	cO = 0
	bb = h
	bc = gb
	ae = gc
	bd = gd
	be = c
	bf = f
	bg = ge
	bh = gf
	bi = cO
	bj = cO
	bk = gg
	bl = cO
	bm = cO
	bn = gh
	bo = l
	bp = gi
	bq = i
	br = j
	bs = k
	bt = g
	bu = cO
	goto d
bi:
	gw = 551
	gx = aw
	gy = l
	gz = b
	gA = i
	gB = j
	gC = k
	goto M
d1:
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr == 0 {
		goto d3
	}
	tF = m.G16
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, lr, tG)
	a = m.M
	if tH == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ls = Fn11645(m, fL)
	a = m.M
	if ls == 0 {
		goto bi
	}
	a5 = ls
	goto bg
d2:
	lv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lv {
		goto bj
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lw
	if lw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	lx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lx {
		goto bk
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ly
	if ly != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bk:
	if lu == 0 {
		goto d4
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = lz + 1
d5:
	lA = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[109])))
	fM = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[127])))
	tJ = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, tI, fM, tJ)
	a = m.M
	if cn == 0 {
		goto d6
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lB {
		J = cn
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = lB + 1
	J = cn
bl:
	lE = 0
	lF = Fn11837(m, b, J)
	a = m.M
	if lE <= lF {
		goto d7
	}
	eD = b
	eE = 552
	eF = J
	eG = lE
	eH = 0
	eI = b
	goto P
bm:
	o0 = 0
	o2 = h
	o3 = b
	o4 = 552
	o5 = c
	o6 = f
	o7 = o0
	o8 = o0
	o9 = l
	pa = b
	pb = i
	pc = j
	pd = k
	pe = g
	goto cj
bn:
	gj = h
	gk = ax
	gl = 553
	gm = c
	gn = f
	gp = 0
	gq = l
	gr = b
	gs = i
	gt = j
	gu = k
	gv = g
	goto ah
bo:
	oZ = 0
	g6 = h
	g7 = oR
	g8 = oS
	g9 = oT
	ha = c
	hb = f
	hc = oU
	hd = oV
	he = oZ
	hf = oZ
	hg = oW
	hh = l
	hi = oX
	hj = i
	hk = j
	hl = k
	hm = g
	hn = oY
	goto ai
bp:
	cN = 0
	dI = h
	dJ = cN
	dK = 554
	dL = c
	dM = f
	dN = b
	dO = cN
	dP = cN
	dQ = cN
	dR = l
	dS = b
	dT = i
	dU = j
	dV = k
	dW = g
	dX = cN
	goto ak
bq:
	cM = 0
	dI = h
	dJ = cM
	dK = 555
	dL = c
	dM = f
	dN = ay
	dO = cM
	dP = cM
	dQ = cM
	dR = l
	dS = b
	dT = i
	dU = j
	dV = k
	dW = g
	dX = cM
	goto ak
br:
	oQ = 0
	gD = 556
	gE = b
	gF = oQ
	gG = oQ
	gH = l
	gI = b
	gJ = i
	gK = j
	gL = k
	goto L
b:
	ui = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[128])))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if mJ == 0 {
		goto d8
	}
	uk = m.T0[mJ].(func(*base.Module, int32, int32) int32)(m, l0, mI)
	a = m.M
	V = uk
d9:
	if V != 0 {
		goto ea
	}
	oP = 558
eb:
	hV = h
	hW = oP
	hX = c
	hY = f
	hZ = 0
	h0 = l
	h1 = d
	h2 = i
	h3 = j
	h4 = k
	h5 = g
	goto af
Q:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = fV
	goto b
d4:
	tO = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[111])))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if lP == 0 {
		goto ec
	}
	tQ = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, l0, lO)
	a = m.M
	ax = tQ
ed:
	if ax != 0 {
		goto ee
	}
	af = h
	ag = 553
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
d6:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto ef
	}
	tK = m.G16
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_GivenExceptionMatches(m, lC, tL)
	a = m.M
	if tM == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	lD = Fn11645(m, fM)
	a = m.M
	if lD == 0 {
		goto bm
	}
	J = lD
	goto bl
d7:
	if lF == 0 {
		goto eg
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lG {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = lG + 1
eh:
	tN = *(*int32)(unsafe.Add(a, uint32(J)))
	fN = tN
	et = b
ei:
	if 1073741823 < fN {
		S = et
		goto R
	}
	lJ = fN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lJ
	if lJ != 0 {
		S = et
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	S = et
R:
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lK {
		goto bs
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lL
	if lL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bs:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = co + 1
	if co == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	lM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lM {
		d = S
		goto b
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lN
	if lN == 0 {
		fV = S
		goto Q
	}
	d = S
	goto b
eg:
	lH = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(lH <= 1073741823) {
		S = J
		goto R
	}
	lI = lH + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = lI
	fN = lI
	et = J
	goto ei
ec:
	tR = m.Env.PyObject_GetAttr(m, l0, lO)
	a = m.M
	ax = tR
	goto ed
ee:
	lQ = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[109])))
	fO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[129])))
	tT = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, tS, fO, tT)
	a = m.M
	if cp == 0 {
		goto ej
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lR {
		a6 = cp
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = lR + 1
	a6 = cp
bt:
	lU = 0
	lV = Fn11801(m, ax, a6)
	a = m.M
	if lU <= lV {
		goto ek
	}
	fP = 0
	oR = fP
	oS = ax
	oT = 553
	oU = fP
	oV = lU
	oW = fP
	oX = b
	oY = a6
	goto bo
ej:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto el
	}
	tU = m.G16
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, lS, tV)
	a = m.M
	if tW == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	lT = Fn11645(m, fO)
	a = m.M
	if lT == 0 {
		goto bn
	}
	a6 = lT
	goto bt
ek:
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lW {
		goto bu
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lX
	if lX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	lY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lY {
		goto bv
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lZ
	if lZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	if lV == 0 {
		goto em
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l2 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 1
en:
	l3 = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[109])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[130])))
	tY = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, tX, fQ, tY)
	a = m.M
	if cq == 0 {
		goto eo
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < l4 {
		K = cq
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = l4 + 1
	K = cq
bw:
	l7 = 0
	l8 = Fn11837(m, b, K)
	a = m.M
	if l7 <= l8 {
		goto ep
	}
	cr = 0
	g6 = h
	g7 = cr
	g8 = K
	g9 = 554
	ha = c
	hb = f
	hc = cr
	hd = l7
	he = cr
	hf = cr
	hg = cr
	hh = l
	hi = b
	hj = i
	hk = j
	hl = k
	hm = g
	hn = b
	goto ai
em:
	t3 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[111])))
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(t4)+72))
	if mi == 0 {
		goto eq
	}
	t5 = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l0, mh)
	a = m.M
	ay = t5
er:
	if ay != 0 {
		goto es
	}
	af = h
	ag = 555
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
eo:
	l5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l5 == 0 {
		goto et
	}
	tZ = m.G16
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_GivenExceptionMatches(m, l5, t0)
	a = m.M
	if t1 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	l6 = Fn11645(m, fQ)
	a = m.M
	if l6 == 0 {
		goto bp
	}
	K = l6
	goto bw
ep:
	if l8 == 0 {
		goto eu
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l9 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l9 + 1
ev:
	t2 = *(*int32)(unsafe.Add(a, uint32(K)))
	fR = t2
	eu = b
ew:
	if 1073741823 < fR {
		T = eu
		goto T
	}
	mc = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mc
	if mc != 0 {
		T = eu
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	T = eu
T:
	md = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < md {
		goto bx
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = me
	if me != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs + 1
	if cs == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mf {
		d = T
		goto b
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mg
	if mg == 0 {
		fV = T
		goto Q
	}
	d = T
	goto b
eu:
	ma = *(*int32)(unsafe.Add(a, uint32(K)))
	if !(ma <= 1073741823) {
		T = K
		goto T
	}
	mb = ma + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = mb
	fR = mb
	eu = K
	goto ew
eq:
	t6 = m.Env.PyObject_GetAttr(m, l0, mh)
	a = m.M
	ay = t6
	goto er
es:
	mj = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[109])))
	fS = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[131])))
	t8 = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, t7, fS, t8)
	a = m.M
	if ct == 0 {
		goto ex
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mk {
		a7 = ct
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = mk + 1
	a7 = ct
by:
	mn = 0
	mo = Fn11801(m, ay, a7)
	a = m.M
	if mn <= mo {
		goto ey
	}
	gM = 555
	gN = a7
	gO = mn
	gP = 0
	gQ = ay
	gR = l
	gS = b
	gT = i
	gU = j
	gV = k
	goto K
ex:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto ez
	}
	t9 = m.G16
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, ml, ua)
	a = m.M
	if ub == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	mm = Fn11645(m, fS)
	a = m.M
	if mm == 0 {
		goto bq
	}
	a7 = mm
	goto by
ey:
	mp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mp {
		goto bz
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mq
	if mq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bz:
	mr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mr {
		goto bA
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ms
	if ms != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bA:
	if mo == 0 {
		d = b
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mt {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = mt + 1
eA:
	mu = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[109])))
	fT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[132])))
	ud = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uc, fT, ud)
	a = m.M
	if cu == 0 {
		goto eB
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mv {
		L = cu
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = mv + 1
	L = cu
bB:
	my = 0
	mz = Fn11837(m, b, L)
	a = m.M
	if my <= mz {
		goto eC
	}
	gM = 556
	gN = b
	gO = my
	gP = 0
	gQ = L
	gR = l
	gS = b
	gT = i
	gU = j
	gV = k
	goto K
eB:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto eD
	}
	ue = m.G16
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, mw, uf)
	a = m.M
	if ug == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	mx = Fn11645(m, fT)
	a = m.M
	if mx == 0 {
		goto br
	}
	L = mx
	goto bB
eC:
	if mz == 0 {
		goto eE
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mA {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = mA + 1
eF:
	uh = *(*int32)(unsafe.Add(a, uint32(L)))
	fU = uh
	ev = b
eG:
	if 1073741823 < fU {
		U = ev
		goto V
	}
	mD = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mD
	if mD != 0 {
		U = ev
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	U = ev
V:
	mE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mE {
		goto bC
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mF
	if mF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cv + 1
	if cv == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	mG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mG {
		d = U
		goto b
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mH
	if mH != 0 {
		d = U
		goto b
	}
	fV = U
	goto Q
eE:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if !(mB <= 1073741823) {
		U = L
		goto V
	}
	mC = mB + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	fU = mC
	ev = L
	goto eG
d8:
	ul = m.Env.PyObject_GetAttr(m, l0, mI)
	a = m.M
	V = ul
	goto d9
ea:
	mK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mK {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mK + 1
eH:
	mL = 0
	mM = Fn11837(m, V, d)
	a = m.M
	if !(mL <= mM) {
		eD = d
		eE = 558
		eF = V
		eG = mL
		eH = 0
		eI = d
		goto P
	}
	if mM == 0 {
		goto eI
	}
	mN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mN {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = mN + 1
eJ:
	um = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = V
	fW = um
eK:
	if 1073741823 < fW {
		C = ew
		goto X
	}
	mQ = fW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mQ
	if mQ != 0 {
		C = ew
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = ew
X:
	mR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mR {
		goto bD
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mS
	if mS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	if cw == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	un = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[128])))
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(uo)+76))
	if mU == 0 {
		goto eL
	}
	up = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, l0, mT, C)
	a = m.M
	mV = up
eM:
	mW = 0
	if mW <= mV {
		goto eN
	}
	cI = 558
	cJ = C
	cK = mW
l:
	oJ = 0
	oK = cI
	oL = cJ
	oM = cK
	oN = oJ
	oO = oJ
eO:
	cL = 0
	bN = h
	bO = cL
	bP = oK
	bQ = c
	bR = f
	bS = oL
	bT = oM
	bU = oN
	bV = oO
	bW = cL
	bX = cL
	bY = cL
	bZ = l
	b0 = d
	b1 = i
	b2 = j
	b3 = k
	b4 = g
	b5 = cL
	goto D
eI:
	mO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mO {
		C = d
		goto X
	}
	mP = mO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	ew = d
	fW = mP
	goto eK
eL:
	uq = m.Env.PyObject_SetAttr(m, l0, mT, C)
	a = m.M
	mV = uq
	goto eM
eN:
	mX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mX {
		goto bE
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mY
	if mY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bE:
	ur = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[133])))
	us = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if m0 == 0 {
		goto eP
	}
	ut = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, l0, mZ)
	a = m.M
	W = ut
eQ:
	if W != 0 {
		goto eR
	}
	oP = 559
	goto eb
eP:
	uu = m.Env.PyObject_GetAttr(m, l0, mZ)
	a = m.M
	W = uu
	goto eQ
eR:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
eS:
	m2 = 0
	m3 = 559
	m4 = Fn11837(m, W, d)
	a = m.M
	if !(m2 <= m4) {
		oK = m3
		oL = W
		oM = m2
		oN = 0
		oO = d
		goto eO
	}
	if m4 == 0 {
		goto eT
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m5 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = m5 + 1
eU:
	uv = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = W
	fX = uv
eV:
	if 1073741823 < fX {
		D = ex
		goto Z
	}
	m8 = fX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m8
	if m8 != 0 {
		D = ex
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ex
Z:
	m9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m9 {
		goto bF
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = na
	if na != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bF:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
	if cx == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	uw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[133])))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(ux)+76))
	if nc == 0 {
		goto eW
	}
	uy = m.T0[nc].(func(*base.Module, int32, int32, int32) int32)(m, l0, nb, D)
	a = m.M
	nd = uy
eX:
	ne = 0
	if ne <= nd {
		goto eY
	}
	cI = m3
	cJ = D
	cK = ne
	goto l
eT:
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		D = d
		goto Z
	}
	m7 = m6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	ex = d
	fX = m7
	goto eV
eW:
	uz = m.Env.PyObject_SetAttr(m, l0, nb, D)
	a = m.M
	nd = uz
	goto eX
eY:
	nf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nf {
		goto bG
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ng
	if ng != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bG:
	nh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nh {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nh + 1
eZ:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ey
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	r = m.Env.PyObject_VectorcallMethod(m, uB, e+48, int32(-2147483647), ey)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ni {
		goto bH
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = nj
	if nj != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bH:
	if r == 0 {
		nk = 0
		dY = nk
		dZ = h
		d0 = 560
		d1 = c
		d2 = f
		d3 = nk
		d4 = l
		d5 = d
		d6 = i
		d7 = j
		d8 = k
		d9 = g
		ea = ey
		goto h
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	uC = m.G31
	if nl == uC {
		goto e0
	}
	uD = m.G32
	if nl != uD {
		goto e1
	}
	nm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nm != 2 {
		cy = nm
		goto bI
	}
	nn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < no {
		np = nn
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = no + 1
	uE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	np = uE
e2:
	fY = *(*int32)(unsafe.Add(a, uint32(np)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(fY)))
	if nq <= 1073741823 {
		nx = nq
		ny = ez
		f1 = fY
		goto bJ
	}
	cz = ez
	cA = fY
bK:
	nz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nz {
		s = cz
		v = cA
		goto m
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nA
	if nA == 0 {
		nH = cz
		nI = r
		nJ = cA
		goto bL
	}
	s = cz
	v = cA
m:
	nK = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[109])))
	f3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[119])))
	uQ = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, uP, f3, uQ)
	a = m.M
	if cC == 0 {
		goto e3
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nL {
		ac = cC
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = nL + 1
	ac = cC
bM:
	uU = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[120])))
	uV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if nP == 0 {
		goto e4
	}
	uW = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, ac, nO)
	a = m.M
	w = uW
e5:
	nQ = 561
	a9 = 0
	if w != 0 {
		goto e6
	}
	eD = ac
	eE = nQ
	eF = a9
	eG = s
	eH = v
	eI = d
	goto P
bN:
	oF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oF {
		goto bO
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oG
	if oG != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bO:
	vm = Fn11788(m)
	a = m.M
	if vm != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oE
	oH = m.G1
	if a8 != 0 {
		goto e8
	}
	oI = 21920
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oH + oI
	vn = m.G22
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, oH+45284, e+32)
	a = m.M
e7:
	gW = h
	gX = a8
	gY = 560
	gZ = l
	g0 = d
	g1 = i
	g2 = j
	g3 = k
	g4 = g
	goto ap
bL:
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
	s = nH
	v = nJ
	goto m
fa:
	nB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nB {
		goto bP
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nC
	if nC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bP:
	uM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(uM)+112))
	a8 = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if a8 != 0 {
		goto fb
	}
	oE = 0
	goto bN
bQ:
	cI = 560
	cJ = r
	cK = 0
	goto l
e1:
	F = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if F != 0 {
		goto fa
	}
	goto bQ
bJ:
	*(*int32)(unsafe.Add(a, uint32(f1))) = nx + 1
	cz = ny
	cA = f1
	goto bK
fc:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < nv {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = nv + 1
fd:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	nw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741824 <= nw {
		cz = eA
		cA = f0
		goto bK
	}
	nx = nw
	ny = eA
	f1 = f0
	goto bJ
bI:
	if cy < 3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	uF = m.G1
	uG = m.G22
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+104371, e)
	a = m.M
	goto bQ
e0:
	nr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nr == 2 {
		goto fc
	}
	cy = nr
	goto bI
fe:
	fZ = 0
	ns = 560
	if cy < fZ {
		cI = ns
		cJ = r
		cK = fZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cy
	nt = m.G1
	if cy == 1 {
		goto ff
	}
	nu = 21920
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = nt + nu
	uJ = m.G22
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, nt+45284, e+16)
	a = m.M
	cI = ns
	cJ = r
	cK = fZ
	goto l
ff:
	nu = 104833
	goto fg
fb:
	cB = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cB == 0 {
		oE = 1
		goto bN
	}
	nD = 0
	uN = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uO = Fn11787(m, uN, 2)
	a = m.M
	if !(nD <= uO) {
		nE = 0
		oR = nE
		oS = a8
		oT = 560
		oU = F
		oV = nD
		oW = nE
		oX = d
		oY = cB
		goto bo
	}
	nF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nF {
		s = a8
		v = cB
		goto m
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nG
	if nG != 0 {
		s = a8
		v = cB
		goto m
	}
	nH = a8
	nI = F
	nJ = cB
	goto bL
ab:
	dY = v
	dZ = h
	d0 = f9
	d1 = c
	d2 = f
	d3 = s
	d4 = l
	d5 = d
	d6 = i
	d7 = j
	d8 = k
	d9 = g
	ea = ga
	goto h
bR:
	f9 = 561
	ga = ey
	goto ab
e3:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto fh
	}
	uR = m.G16
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, nM, uS)
	a = m.M
	if uT == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	nN = Fn11645(m, f3)
	a = m.M
	if nN == 0 {
		goto bR
	}
	ac = nN
	goto bM
e4:
	uX = m.Env.PyObject_GetAttr(m, ac, nO)
	a = m.M
	w = uX
	goto e5
e6:
	nR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nR {
		goto bS
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nS
	if nS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bS:
	nT = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[109])))
	f4 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[135])))
	uZ = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, uY, f4, uZ)
	a = m.M
	if cD == 0 {
		goto fi
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nU {
		G = cD
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = nU + 1
	G = cD
bT:
	nX = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[109])))
	f5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[136])))
	u4 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, u3, f5, u4)
	a = m.M
	if cE == 0 {
		goto fj
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nY {
		N = cE
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nY + 1
	N = cE
bU:
	u8 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[128])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if n2 == 0 {
		goto fk
	}
	va = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, l0, n1)
	a = m.M
	X = va
fl:
	n3 = 562
	if X != 0 {
		goto fm
	}
	gb = N
	gc = G
	gd = n3
	ge = w
	gf = a9
	gg = s
	gh = v
	gi = d
	goto bh
bV:
	pu = h
	pv = s
	pw = 561
	px = f
	py = w
	pz = 0
	pA = v
	pB = l
	pC = d
	pD = i
	pE = j
	pF = k
	pG = g
	goto ar
fi:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto fn
	}
	u0 = m.G16
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_GivenExceptionMatches(m, nV, u1)
	a = m.M
	if u2 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	nW = Fn11645(m, f4)
	a = m.M
	if nW == 0 {
		goto bV
	}
	G = nW
	goto bT
bW:
	gb = 0
	gc = G
	gd = nQ
	ge = w
	gf = a9
	gg = s
	gh = v
	gi = d
	goto bh
fj:
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ == 0 {
		goto fo
	}
	u5 = m.G16
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_GivenExceptionMatches(m, nZ, u6)
	a = m.M
	if u7 == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fo:
	n0 = Fn11645(m, f5)
	a = m.M
	if n0 == 0 {
		goto bW
	}
	N = n0
	goto bU
fk:
	vb = m.Env.PyObject_GetAttr(m, l0, n1)
	a = m.M
	X = vb
	goto fl
fm:
	vc = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[137])))
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if n5 == 0 {
		goto fp
	}
	ve = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, l0, n4)
	a = m.M
	ad = ve
fq:
	if ad != 0 {
		goto fr
	}
	eB = 0
	bb = h
	bc = N
	ae = G
	bd = n3
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = eB
	bk = s
	bl = eB
	bm = eB
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = eB
	goto d
fp:
	vf = m.Env.PyObject_GetAttr(m, l0, n4)
	a = m.M
	ad = vf
	goto fq
fr:
	vg = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[111])))
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if n7 == 0 {
		goto fs
	}
	vi = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, l0, n6)
	a = m.M
	az = vi
ft:
	if az != 0 {
		goto fu
	}
	f6 = 0
	bb = h
	bc = N
	ae = G
	bd = 563
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = f6
	bm = f6
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = f6
	goto d
fs:
	vj = m.Env.PyObject_GetAttr(m, l0, n6)
	a = m.M
	az = vj
	goto ft
fu:
	n8 = 565
	n9 = m.Env.PyObject_Size(m, s)
	a = m.M
	if n9 == -1 {
		goto bX
	}
	bK = m.Env.PyLong_FromSsize_t(m, n9)
	a = m.M
	if bK == 0 {
		goto bX
	}
	oa = m.Env.PyObject_Size(m, i)
	a = m.M
	if oa == -1 {
		goto bY
	}
	cF = m.Env.PyLong_FromSsize_t(m, oa)
	a = m.M
	if cF == 0 {
		goto bY
	}
	vk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	vl = m.G21
	if vk == vl {
		goto fv
	}
	of = -2147483635
	cG = w
	bL = 0
	og = e + 48 | 4
fw:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cF
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bL
	cH = Fn11635(m, cG, og, of)
	a = m.M
	if bL == 0 {
		goto ac
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oh {
		goto ac
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oi
	if oi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	oj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oj {
		goto bZ
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ok
	if ok != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bZ:
	ol = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ol {
		goto b0
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = om
	if om != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b0:
	on = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < on {
		goto b1
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oo
	if oo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b1:
	op = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < op {
		goto b2
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oq
	if oq != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b2:
	or = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < or {
		goto b3
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = os
	if os != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b3:
	ot = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ot {
		goto b4
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ou
	if ou != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b4:
	ov = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ov {
		goto b5
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ow
	if ow != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
b5:
	ox = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ox {
		goto b6
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oy
	if oy != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b6:
	if cH != 0 {
		goto fx
	}
	f9 = 561
	ga = 0
	goto ab
bX:
	oD = 0
	bb = h
	bc = N
	ae = G
	bd = n8
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = az
	bm = oD
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = oD
	goto d
bY:
	bb = h
	bc = N
	ae = G
	bd = n8
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = az
	bm = bK
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = 0
	goto d
fv:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ob {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = ob + 1
fy:
	oc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < oc {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = oc + 1
fz:
	od = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < od {
		goto b7
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oe
	if oe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b7:
	of = 14
	cG = f7
	bL = f8
	og = e + 48
	goto fw
fx:
	oz = 0
	bM = Fn11827(m, cH, s, oz)
	a = m.M
	if bM == 0 {
		f9 = 566
		ga = cH
		goto ab
	}
	oA = Fn11827(m, bM, i, 0)
	a = m.M
	if oA == 0 {
		eC = 0
		bN = h
		bO = s
		bP = 566
		bQ = c
		bR = f
		bS = bM
		bT = oz
		bU = eC
		bV = eC
		bW = eC
		bX = eC
		bY = v
		bZ = l
		b0 = d
		b1 = i
		b2 = j
		b3 = k
		b4 = g
		b5 = cH
		goto D
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oB {
		goto b8
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oC
	if oC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b8:
	eb = v
	ff = h
	qA = oA
	ec = c
	ed = f
	ee = s
	ef = l
	eg = d
	eh = i
	ei = j
	ej = k
	ek = g
	el = cH
	goto ce
e8:
	oI = 104833
	goto e9
}
