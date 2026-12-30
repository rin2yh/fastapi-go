//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p38"
	"unsafe"
)

func Fn2144(m *base.Module, l0 int32, l1 int32) int32 {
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
	mB = m.G24
	eI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < eI {
		goto bL
	}
	mC = m.G24
	*(*int32)(unsafe.Add(a, uint32(mC))) = eI + 1
bL:
	mD = m.G24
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
	mK = m.G28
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
	mL = Fn1895(m, bo, eS, eT, eU)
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
	Fn1902(m, mk+18261, bl, mk+1577)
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
	mG = m.G17
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, eL, mH)
	a = m.M
	if mI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eM = Fn1905(m, df)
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
	mO = m.G17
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
	e2 = Fn1905(m, di)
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
	mX = m.G28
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
	aL = Fn1895(m, fg, fh, fi, fj)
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
	dn = Fn2035(m, aL, dm, dm)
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
	mT = m.G17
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
	dk = Fn1905(m, dj)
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
	ng = m.G28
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
	bu = Fn1895(m, bt, fP, fQ, fR)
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
	ni = m.G28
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
	u = Fn1895(m, bv, f1, f2, f3)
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
	nj = m.G23
	if u == nj {
		goto al
	}
	nk = m.G24
	if u == nk {
		goto al
	}
	nl = m.G5
	if u != nl {
		goto cj
	}
al:
	nm = m.G23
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
	nt = m.G28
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
	nu = Fn1895(m, bx, gr, gs, gt)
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
	nv = m.G29
	if gy == nv {
		goto cp
	}
	nw = m.G12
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
	G = *(*int32)(unsafe.Add(a, uint32(gW+876036+gX<<2)+2976))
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
	s = Fn2085(m, qy, qx+999, qz, aw, qA, qB, qC)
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
	qE = m.G29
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
	m7 = m.G17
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
	fE = Fn1905(m, do)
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
	nc = m.G17
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, fI, nd)
	a = m.M
	if ne == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fJ = Fn1905(m, dp)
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
	Fn1902(m, lv+24551, lu, lv+1577)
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
	pX = m.G28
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
	g = Fn1895(m, b0, ka, kb, kc)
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
	pY = m.G29
	if kh == pY {
		goto cH
	}
	pZ = m.G12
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
	L = Fn1892(m, qg)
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
	qk = m.G11
	if qj == qk {
		ae = cS
		goto cL
	}
	kM = Fn2097(m, cS, qi)
	a = m.M
	if kM == 0 {
		goto aN
	}
	ae = kM
cL:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[17])))
	ba = Fn1892(m, qm)
	a = m.M
	if ba == 0 {
		eh = a9
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	bb = Fn1895(m, ba, b+100, -2147483647, cT)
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
	qq = m.G11
	if qp == qq {
		af = cV
		goto cM
	}
	kP = Fn2097(m, cV, qo)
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
	bc = Fn2044(m, b+96, 4, qt+qu+44, kU<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kU)>>(uint(kX)%32))&kY|(kT<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kT)>>(uint(kX)%32))&kY))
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
	qw = m.G28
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
	bd = Fn1895(m, b6, k8, k7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn1872(m, ee)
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
	Fn1938(m, bd, cX, cX, cX)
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
	Fn1872(m, dX)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	pb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn1872(m, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
	pc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1872(m, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	pd = m.G4
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn2042(m, aN, pe)
	a = m.M
	if pf == cG {
		goto cX
	}
	iS = m.G1
	Fn1902(m, iS+18261, 789, iS+1577)
	a = m.M
	Fn2043(m, aN, b+152, b+156, b+148)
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
	pn = m.G11
	if pm == pn {
		Y = cH
		goto c1
	}
	iW = Fn2097(m, cH, pl)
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
	bM = Fn2044(m, b+96, 3, pq+47, i0<<25>>31+int32(uint32(i0)>>2)&7)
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
	pr = m.G15
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	bN = Fn1895(m, ps, b+92, -2147483647, dZ)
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
	Fn1938(m, bN, bO, bO, aW)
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
	Fn1872(m, cO)
	a = m.M
	Fn1872(m, cP)
	a = m.M
	Fn1872(m, av)
	a = m.M
	Fn2045(m, bY, b+132, b+128, b+124)
	a = m.M
	Fn2043(m, bY, b+144, b+140, b+136)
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
	Fn2046(m, a1, pQ, pR, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	pU = *(*int32)(unsafe.Add(a, uint32(a2)))
	pV = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn1928(m, a1, pT, pU, pV)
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
	Fn2046(m, aN, aP, aO, aQ)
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
	g5 = 21592
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4 + g5
	nQ = m.G35
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, g4+44210, b+80)
	a = m.M
	goto aD
cl:
	nM = m.G23
	if i == nM {
		goto a8
	}
	nN = m.G24
	if i == nN {
		goto a8
	}
	nO = m.G5
	if i != nO {
		goto dh
	}
a8:
	nP = m.G23
	g6 = base.B2i32(i == nP)
	goto a3
cm:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto di
	}
	np = m.G17
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, gj, nq)
	a = m.M
	if nr == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gk = Fn1905(m, du)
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
	nG = Fn2047(m)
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
	nz = m.G35
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+102482, b+48)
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
	gG = 21592
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gF + gG
	nC = m.G35
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, gF+44210, b+64)
	a = m.M
	d = c
	e = dx
	f = aj
	goto a
dq:
	gG = 102944
	goto dr
dm:
	gR = 0
	nH = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	nI = Fn2041(m, nH)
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
	g5 = 102944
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
	nZ = m.G17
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
	dD = Fn1905(m, dC)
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
		n4 = Fn1906(m, v, al)
		a = m.M
		w = n4
		goto a5
	}
dt:
	n5 = Fn1907(m, v, al)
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
	oc = m.G17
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
	dF = Fn1905(m, dE)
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
		op = Fn1906(m, x, l1)
		a = m.M
		n = op
		goto bf
	}
dy:
	oq = Fn1907(m, x, l1)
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
	I = Fn1892(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	dK = 795
	if I == dJ {
		p = dJ
		q = dK
		goto b
	}
	ox = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oy = m.G28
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
	y = Fn1895(m, an, ct, cu, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1872(m, bF)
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
	oz = m.G23
	if y == oz {
		goto bj
	}
	oA = m.G24
	if y == oA {
		goto bj
	}
	oB = m.G5
	if y != oB {
		goto dC
	}
bj:
	oC = m.G23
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
	h8 = Fn1892(m, oE)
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
	oI = m.G11
	if oH == oI {
		z = cv
		goto dF
	}
	h9 = Fn2097(m, cv, oG)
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
	X = Fn1893(m, aq, l1)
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
	J = Fn1892(m, o8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == dR {
		p = dR
		q = aU
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pa = m.G28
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
	dU = Fn1895(m, ar, cC, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	Fn1872(m, bK)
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
	oQ = m.G11
	if oP == oQ {
		W = cw
		goto dQ
	}
	id = Fn2097(m, cw, oO)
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
	bH = Fn2044(m, b+96, 5, oU+oV+40, ii<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ii)>>(uint(il)%32))&im|(ih<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ih)>>(uint(il)%32))&im))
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
	oX = m.G28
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
	aT = Fn1895(m, bI, iw, iv, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn1872(m, dP)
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
	Fn1938(m, aT, cz, cz, cz)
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
	pt = m.G31
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = Fn2042(m, aN, pu)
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
	Fn1902(m, i8+18261, 789, i8+1577)
	a = m.M
	Fn2043(m, aN, b+148, b+156, b+152)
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
	r = Fn1892(m, px)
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
	Fn1872(m, bU)
	a = m.M
	Fn1872(m, bW)
	a = m.M
	Fn1872(m, aa)
	a = m.M
	Fn1872(m, aa)
	a = m.M
	Fn1872(m, bV)
	a = m.M
	Fn2045(m, bX, b+136, b+140, b+144)
	a = m.M
	Fn2043(m, bX, b+124, b+128, b+132)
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
	pF = m.G11
	if pE == pF {
		A = cK
		goto d3
	}
	jc = Fn2097(m, cK, pD)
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
	pJ = m.G11
	if pI == pJ {
		Z = cL
		goto d4
	}
	jf = Fn2097(m, cL, pH)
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
	bP = Fn2044(m, b+96, 4, pM+pN+43, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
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
	pP = m.G28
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
	bT = Fn1895(m, au, cM, cN, 0)
	a = m.M
	Fn1872(m, bS)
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
	Fn1938(m, bT, jA, jA, aX)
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
	p9 = Fn2047(m)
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
	kD = 21592
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kC + kD
	qa = m.G35
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, kC+44210, b+32)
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
	p2 = m.G35
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, p1+102482, b)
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
	kp = 21592
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko + kp
	p5 = m.G35
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, ko+44210, b+16)
	a = m.M
	N = d5
	O = ac
	goto c
eh:
	kp = 102944
	goto ei
eb:
	kE = 0
	qd = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	qe = Fn2041(m, qd)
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
	kD = 102944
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
	eg = Fn2035(m, ad, ef, ef)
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
func Fn3322(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, kS, b, kT, dZ, kU, d0, kV, kW, k, d1, d2, d3, kX, kY, a4 int32
	var d4, cI, d5, d6, d7, f, d8, d9, ea, kZ, eb, k0, ec, k1, k2, l int32
	var ed, ee, ef, k3, k4, c, eg, cJ, eh, ei, ej, a5, k5, ek, k6, el int32
	var k7, k8, A, k9, em, la, en, lb, lc, B, eo, ep, ld, eq, le, er int32
	var lf, lg, es, lh, li, lj, lk, et, eu, cK, ev, h, ew, ex, ey, ll int32
	var ez, lm, eA, ln, lo, C, cL, lp, eB, lq, eC, lr, ls, D, eD, eE int32
	var lt, eF, lu, eG, lv, lw, eH, lx, ly, lz, lA, eI, cM, cN, e, eJ int32
	var eK, eL, lB, eM, lC, eN, lD, lE, E, cO, lF, eO, lG, eP, lH, lI int32
	var F, eQ, eR, lJ, eS, lK, eT, lL, lM, eU, lN, lO, lP, lQ, eV, cP int32
	var cQ, ai, eW, eX, eY, lR, eZ, lS, lT, lU, lV, lW, lX, e0, e1, lY int32
	var e2, lZ, e3, l1, e4, l2, l3, ao, l4, e5, e6, l5, l6, e7, l7, e8 int32
	var l8, l9, n, ma, e9, fa, fb, mb, mc, a6, fc, cR, fd, fe, ff, cS int32
	var md, fg, fh, me, mf, mg, mh, fi, fj, mi, fk, mj, bU, mk, bV, ml int32
	var mm, ap, mn, cT, cU, mo, fl, mp, fm, mq, mr, aq, ms, mt, cV, bW int32
	var fn, fo, fp, fq, mu, mv, cW, mw, ar, fr, fs, mx, cX, my, a7, ft int32
	var fu, mz, mA, mB, fv, mC, cY, mD, as, mE, fw, mF, fx, mG, mH, i int32
	var mI, cZ, fy, fz, fA, fB, mJ, c0, mK, a8, fC, fD, mL, mM, mN, mO int32
	var mP, fE, G, mQ, fF, mR, fG, mS, mT, w, mU, fH, fI, mV, mW, bX int32
	var c1, fJ, fK, fL, fM, aE, a9, fN, fO, fP, aF, fQ, fR, fS, fT, c2 int32
	var mX, mY, mZ, H, fU, fV, fW, fX, fY, fZ, f0, m0, bY, bZ, b0, f1 int32
	var b1, m1, c3, at, m2, f2, c4, f3, c5, f4, m3, c6, c7, c8, m4, f5 int32
	var m5, f6, m6, m7, u, f7, f8, f9, m8, m9, b2, ga, c9, gb, gc, gd int32
	var ge, gf, b3, gg, na, nb, gh, b4, I, nc, nd, ne, nf, gi, ng, ba int32
	var nh, ni, nj, nk, gj, nl, gk, nm, nn, gl, no, gm, np, da, nq, J int32
	var gn, gp, gq, nr, ns, gr, b5, gs, gt, gu, gv, nt, nu, K, aG, nv int32
	var db, nw, gw, nx, ny, nz, nA, aH, nB, nC, aI, bb, gx, gy, dc, gz int32
	var gA, au, b6, bc, b7, bd, gB, gC, gD, gE, gF, gG, gH, gI, L, nD int32
	var b8, gJ, dd, de, gK, gL, gM, gN, gO, df, nE, nF, nG, nH, gP, gQ int32
	var nI, gR, nJ, gS, nK, gT, nL, nM, g, nN, be, b9, gU, gV, nO, dg int32
	var nP, bf, gW, gX, nQ, nR, nS, nT, nU, gY, N, nV, gZ, nW, g0, nX int32
	var nY, x, nZ, g1, g2, n0, n1, ca, dh, g3, g4, g5, g6, aJ, g7, bg int32
	var g8, di, aK, g9, ha, hb, hc, dj, n2, n3, n4, dk, hd, he, hf, hg int32
	var hh, hi, hj, n5, hk, hl, hm, O, n6, hn, ho, hp, n7, n8, hq, hr int32
	var hs, n9, dl, oa, bh, ht, hu, ob, oc, od, hv, oe, dm, of, hw, av int32
	var og, hx, oh, hy, oi, oj, y, ok, hz, hA, hB, ol, om, cb, cc, hC int32
	var hD, hE, hF, aL, bi, hG, hH, dn, bj, hI, hJ, hK, hL, hM, hN, on int32
	var oo, op, do, hO, hP, hQ, hR, oq, z, or, hS, os, hT, ot, ou, j int32
	var ov, dp, hU, hV, P, ow, hW, ox, oy, oz, oA, hX, oB, oC, oD, oE int32
	var hY, oF, oG, oH, oI, hZ, oJ, oK, bk, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, oL, h8, h9, ia, cd, ce, oM, dq, aw, oN, ib, dr, ic, ds, id int32
	var oO, dt, du, dv, ie, ig, oP, dw, oQ, bl, ih, ii, oR, oS, oT, ij int32
	var dx, aM, ik, oU, dy, oV, bm, il, im, oW, oX, oY, in, Q, io, ip int32
	var oZ, dz, o0, bn, iq, ir, o1, o2, o3, is, R, o4, it, o5, iu, o6 int32
	var o7, S, iv, iw, o8, o9, cf, dA, ix, iy, iz, iA, iB, iC, aN, iD int32
	var pa, ax, iE, pb, cg, iF, iG, iH, iI, iJ, iK, aj, bo, iL, iM, pc int32
	var pd, pe, aO, aP, iN, iO, dB, iP, iQ, ay, bp, ch, ci, iR, d, iS int32
	var iT, iU, iV, iW, iX, iY, bq, pf, iZ, pg, i0, ph, i1, pi, pj, pk int32
	var cj, pl, pm, pn, po, i2, pp, i3, pq, pr, az, i4, ps, pt, i5, i6 int32
	var ck, pu, i7, pv, i8, pw, px, aQ, cl, i9, cm, py, pz, ak, pA, ja int32
	var pB, jb, pC, pD, T, jc, jd, pE, pF, aR, br, je, jf, dC, jg, jh int32
	var aA, cn, co, cp, dD, bs, pG, ji, jj, jk, pH, pI, jl, dE, jm, jn int32
	var dF, jo, jp, dG, jq, dH, pJ, pK, U, pL, jr, pM, js, pN, pO, aB int32
	var pP, pQ, aS, bt, jt, ju, dI, jv, jw, bu, aC, cq, cr, pR, jx, dJ int32
	var jy, jz, jA, jB, jC, jD, jE, dK, dL, dM, bv, aT, pS, jF, pT, jG int32
	var pU, pV, jH, jI, jJ, jK, jL, jM, cs, dN, bw, bx, by, bz, pW, aU int32
	var pX, pY, pZ, p0, p1, p2, dO, jN, p3, jO, p4, p5, V, jP, jQ, jR int32
	var p6, p7, jS, ct, jT, jU, jV, jW, p8, p9, W, bA, qa, qb, aV, bB int32
	var jX, jY, dP, jZ, j0, bC, cu, aD, cv, qc, qd, bD, j1, j2, j3, j4 int32
	var j5, j6, al, qe, cw, cx, aW, aX, aY, aZ, a0, a1, a2, j7, cy, cz int32
	var cA, dQ, dR, dS, o, p, q, j8, dT, dU, dV, dW, dX, j9, bE, bF int32
	var bG, bH, bI, bJ, bK, ka, cB, am, cC, X, dY, kb, kc, kd, ke, an int32
	var kf, kg, kh, v, r, s, Y, t, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, cD, ki, kj, cE, kk, kl, cF, km, kn, ko, kp, kq, kr, ks, kt int32
	var cG, ku, kv, cH, kw, kx, ky, kz, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR int32
	a3 = 0
	kS = m.G0
	b = kS - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	kT = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[33])))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if d0 == a3 {
		goto bv
	}
	kV = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, l0, dZ)
	a = m.M
	k = kV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	d1 = 541
	if k == 0 {
		kf = d1
		goto Y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d2 + 1
bx:
	d3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	a4 = m.Env.PyObject_VectorcallMethod(m, kY, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d4 < 1073741824 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
m:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if a4 == f {
		r = f
		s = f
		Y = d1
		t = f
		Z = f
		aa = f
		ab = f
		ac = f
		ad = f
		ae = f
		af = f
		ag = f
		ah = f
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	kZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[36])))
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if ec == ea {
		goto bz
	}
	k1 = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, l0, eb)
	a = m.M
	l = k1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	ed = 543
	if l == 0 {
		kf = ed
		goto Y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ee + 1
bB:
	ef = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = m.Env.PyObject_VectorcallMethod(m, k4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if eg < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if c == a5 {
		kg = a5
		kh = ed
		goto aa
	}
	k5 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[36])))
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if el == 0 {
		goto bD
	}
	k7 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, l0, ek)
	a = m.M
	A = k7
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if A == 0 {
		dY = a5
		goto ab
	}
	k9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[38])))
	la = *(*int32)(unsafe.Add(a, uint32(A)+4))
	en = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if en == 0 {
		goto bF
	}
	lb = m.T0[en].(func(*base.Module, int32, int32) int32)(m, A, em)
	a = m.M
	B = lb
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if B == 0 {
		dY = a5
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	ld = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[39])))
	le = *(*int32)(unsafe.Add(a, uint32(B)+4))
	er = *(*int32)(unsafe.Add(a, uint32(le)+64))
	if er == 0 {
		goto bH
	}
	lf = m.G1
	lg = m.Env.Py_EnterRecursiveCall(m, lf+10679)
	a = m.M
	if lg != 0 {
		goto ad
	}
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, B, eq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if es != 0 {
		h = es
		goto ae
	}
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto ad
	}
	li = m.G1
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+42561)
	a = m.M
ad:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	dY = et
ab:
	kb = 0
	kc = dY
	kd = kb
	ke = kb
bI:
	an = 0
	r = kc
	s = kd
	Y = 544
	t = ke
	Z = an
	aa = an
	ab = an
	ac = an
	ad = an
	ae = an
	af = an
	ag = an
	ah = c
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cD == 0 {
		goto o
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ki {
		goto o
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kj
	if kj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
o:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cE == 0 {
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kk {
		goto p
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kl
	if kl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
p:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cF == 0 {
		goto q
	}
	km = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < km {
		goto q
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kn
	if kn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	ko = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ko {
		goto r
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kp
	if kp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kq {
		goto s
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kr
	if kr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	ks = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ks {
		goto t
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kt
	if kt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cG == 0 {
		goto u
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ku {
		goto u
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kv
	if kv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
u:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cH == 0 {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kw {
		goto v
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kx
	if kx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	ky = m.G1
	Fn3161(m, ky+58880, Y, ky+811)
	a = m.M
	kz = 0
	bL = Z
	bM = aa
	bN = ab
	bO = ac
	bP = ad
	bQ = ae
	bR = af
	bS = ag
	bT = ah
bJ:
	if bT == 0 {
		goto w
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto w
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if bS == 0 {
		goto x
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bR == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
y:
	if bQ == 0 {
		goto z
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kG {
		goto z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kH
	if kH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
z:
	if bP == 0 {
		goto A
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kI {
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kJ
	if kJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
A:
	if bO == 0 {
		goto B
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kK {
		goto B
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kL
	if kL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
B:
	if bN == 0 {
		goto C
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kM {
		goto C
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kN
	if kN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	if bM == 0 {
		goto D
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kO {
		goto D
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kP
	if kP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
D:
	if bL == 0 {
		goto E
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kQ {
		goto E
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kR
	if kR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	m.G0 = b + 48
	return kz
bv:
	kW = m.Env.PyObject_GetAttr(m, l0, dZ)
	a = m.M
	k = kW
	goto bw
aa:
	v = 0
	r = kg
	s = v
	Y = kh
	t = v
	Z = v
	aa = v
	ab = v
	ac = v
	ad = v
	ae = v
	af = v
	ag = v
	ah = v
	goto b
Y:
	kg = 0
	kh = kf
	goto aa
by:
	cI = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d6 = cI
bL:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
bK:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5
	goto bL
bz:
	k2 = m.Env.PyObject_GetAttr(m, l0, eb)
	a = m.M
	l = k2
	goto bA
bC:
	cJ = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ei = cJ
bN:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto n
bM:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh
	goto bN
bD:
	k8 = m.Env.PyObject_GetAttr(m, l0, ek)
	a = m.M
	A = k8
	goto bE
bF:
	lc = m.Env.PyObject_GetAttr(m, A, em)
	a = m.M
	B = lc
	goto bG
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto af
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ey
	ll = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[36])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if eA == ey {
		goto bO
	}
	ln = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, l0, ez)
	a = m.M
	C = ln
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	cL = 0
	if C == cL {
		cC = cL
		goto F
	}
	lp = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[38])))
	lq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if eC == 0 {
		goto bQ
	}
	lr = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, C, eB)
	a = m.M
	D = lr
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if D == 0 {
		cC = cL
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto ag
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	lt = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[40])))
	lu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lu)+64))
	if eG == 0 {
		goto bS
	}
	lv = m.G1
	lw = m.Env.Py_EnterRecursiveCall(m, lv+10679)
	a = m.M
	if lw != 0 {
		goto ah
	}
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, D, eF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH != 0 {
		e = eH
		goto ai
	}
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx != 0 {
		goto ah
	}
	ly = m.G1
	lz = m.G16
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+42561)
	a = m.M
ah:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eI
	cC = eI
F:
	X = 0
	r = cC
	s = X
	Y = 545
	t = X
	Z = X
	aa = X
	ab = X
	ac = X
	ad = X
	ae = X
	af = X
	ag = h
	ah = c
	goto b
bH:
	eu = 0
	cK = m.Env.PyObject_Call(m, B, eq, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cK
	if cK != 0 {
		h = cK
		goto ae
	}
	ev = 0
	kc = ev
	kd = eu
	ke = ev
	goto bI
bO:
	lo = m.Env.PyObject_GetAttr(m, l0, ez)
	a = m.M
	C = lo
	goto bP
bQ:
	ls = m.Env.PyObject_GetAttr(m, C, eB)
	a = m.M
	D = ls
	goto bR
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	lB = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[36])))
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if eN == eL {
		goto bT
	}
	lD = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, l0, eM)
	a = m.M
	E = lD
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	cO = 0
	if E == cO {
		cB = cO
		goto G
	}
	lF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[38])))
	lG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if eP == 0 {
		goto bV
	}
	lH = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, E, eO)
	a = m.M
	F = lH
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if F == 0 {
		cB = cO
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eQ {
		goto ak
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eR
	if eR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	lJ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[41])))
	lK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if eT == 0 {
		goto bX
	}
	lL = m.G1
	lM = m.Env.Py_EnterRecursiveCall(m, lL+10679)
	a = m.M
	if lM != 0 {
		goto al
	}
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, F, eS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eU != 0 {
		ai = eU
		goto am
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN != 0 {
		goto al
	}
	lO = m.G1
	lP = m.G16
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+42561)
	a = m.M
al:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	cB = eV
G:
	am = 0
	r = cB
	s = am
	Y = 546
	t = am
	Z = am
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = e
	ag = h
	ah = c
	goto b
bS:
	cM = 0
	cN = m.Env.PyObject_Call(m, D, eF, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cN
	if cN == cM {
		cC = cM
		goto F
	}
	e = cN
	goto ai
bT:
	lE = m.Env.PyObject_GetAttr(m, l0, eM)
	a = m.M
	E = lE
	goto bU
bV:
	lI = m.Env.PyObject_GetAttr(m, E, eO)
	a = m.M
	F = lI
	goto bW
am:
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto an
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	lR = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < eZ {
		goto bY
	}
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(lS))) = eZ + 1
bY:
	lT = m.G5
	if c == lT {
		goto H
	}
	lU = m.G23
	if h == lU {
		goto ao
	}
	lV = m.G24
	if h == lV {
		goto ao
	}
	lW = m.G5
	if h != lW {
		goto bZ
	}
ao:
	lX = m.G23
	e2 = base.B2i32(h == lX)
b0:
	if e2 == 0 {
		goto H
	}
	lZ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[42])))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e4 == 0 {
		goto b1
	}
	l2 = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, l0, e3)
	a = m.M
	ao = l2
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	l4 = m.G5
	if ao != 0 {
		goto b3
	}
	o = 0
	p = 550
	q = l4
a:
	j8 = 0
	dT = o
	dU = j8
	dV = p
	dW = j8
	dX = q
ap:
	j9 = 0
	bE = dT
	bF = dU
	bG = dV
	bH = dW
	bI = j9
	bJ = j9
	bK = dX
h:
	ka = 0
	r = bE
	s = bF
	Y = bG
	t = bH
	Z = bI
	aa = bJ
	ab = ka
	ac = ka
	ad = bK
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
bX:
	cP = 0
	cQ = m.Env.PyObject_Call(m, F, eS, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	if cQ == cP {
		cB = cP
		goto G
	}
	ai = cQ
	goto am
I:
	dT = dR
	dU = g
	dV = b9
	dW = 0
	dX = dS
	goto ap
i:
	dQ = 0
	bE = cy
	bF = dQ
	bG = cz
	bH = dQ
	bI = dQ
	bJ = O
	bK = cA
	goto h
aq:
	cy = 0
	cz = hz
	cA = j7
	goto i
e:
	bE = aZ
	bF = 0
	bG = a0
	bH = a1
	bI = z
	bJ = O
	bK = a2
	goto h
f:
	aZ = aW
	a0 = aX
	a1 = 0
	a2 = aY
	goto e
j:
	bE = cw
	bF = j
	bG = 580
	bH = 0
	bI = z
	bJ = O
	bK = cx
	goto h
g:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3129(m, pW)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	pX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3129(m, pX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn3129(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3129(m, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3129(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn3129(m, bz)
	a = m.M
	Fn3129(m, by)
	a = m.M
	Fn3129(m, bw)
	a = m.M
	p0 = m.G55
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = Fn3323(m, ce, p1)
	a = m.M
	if p2 != 0 {
		goto b4
	}
	al = 583
d:
	Fn3325(m, ce, du, dt, dv)
	a = m.M
	qe = m.G5
	aZ = aU
	a0 = al
	a1 = 0
	a2 = qe
	goto e
k:
	dN = 0
	bw = dN
	bx = cs
	by = dN
	bz = dN
	goto g
ar:
	jM = 0
	bw = jM
	bx = aM
	by = jM
	bz = Q
	goto g
as:
	jL = 0
	aZ = jL
	a0 = cl
	a1 = jL
	a2 = d
	goto e
at:
	pS = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[43])))
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pT)+76))
	if jG == 0 {
		goto b5
	}
	pU = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, l0, jF, bv)
	a = m.M
	jH = pU
b6:
	jI = 0
	if jI <= jH {
		goto b7
	}
	jJ = 0
	r = jI
	s = jJ
	Y = 595
	t = jJ
	Z = dK
	aa = dL
	ab = dM
	ac = bv
	ad = aT
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
H:
	nE = m.G23
	if e == nE {
		goto au
	}
	nF = m.G24
	if e == nF {
		goto au
	}
	nG = m.G5
	if e != nG {
		goto b8
	}
au:
	nH = m.G23
	gR = base.B2i32(e == nH)
b9:
	if gR == 0 {
		goto ca
	}
	nJ = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[44])))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gT == 0 {
		goto cb
	}
	nL = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l0, gS)
	a = m.M
	g = nL
cc:
	nN = m.G5
	be = 0
	b9 = 569
	if g == be {
		o = be
		p = b9
		q = nN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gU {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gU + 1
cd:
	gV = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[45])))
	dg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[46])))
	nP = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dg, nP)
	a = m.M
	if bf == 0 {
		goto ce
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gW {
		N = bf
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gW + 1
	N = bf
av:
	nV = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[47])))
	nW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if g0 == 0 {
		goto cf
	}
	nX = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, N, gZ)
	a = m.M
	x = nX
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	nZ = m.G5
	if x == 0 {
		dT = be
		dU = g
		dV = b9
		dW = N
		dX = nZ
		goto ap
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	n0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n1 = m.G28
	if n0 == n1 {
		goto ch
	}
	aJ = 0
	g7 = -2147483648
	bg = x
	g8 = b + 4
ci:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn3151(m, bg, g8, g7, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	if aJ == di {
		goto J
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g9 {
		goto J
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ha
	if ha != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	hb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hb {
		goto ax
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hc
	if hc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ax:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	n2 = m.G5
	if aK == dj {
		dR = dj
		dS = n2
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dk = m.Env.PyObject_VectorcallMethod(m, n4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hi {
		goto aA
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hj
	if hj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	n5 = m.G5
	if dk == 0 {
		o = hh
		p = b9
		q = n5
		goto a
	}
	O = dk
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n6 = m.G5
	if c != n6 {
		goto cj
	}
	hn = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < ho {
		z = hn
		goto l
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho + 1
	z = hp
l:
	or = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[33])))
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hT == 0 {
		goto ck
	}
	ot = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, l0, hS)
	a = m.M
	j = ot
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	ov = m.G5
	dp = 0
	hU = 579
	if j == dp {
		aW = dp
		aX = hU
		aY = ov
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hV {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hV + 1
cm:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	ow = m.G5
	if P == 0 {
		cw = dp
		cx = ow
		goto j
	}
	hW = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[49])))
	oz = m.Env.PyDict_SetItem(m, P, oy, O)
	a = m.M
	oA = m.G5
	if oz < hW {
		cw = hW
		cx = oA
		goto j
	}
	hX = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[50])))
	oD = m.Env.PyDict_SetItem(m, P, oC, ai)
	a = m.M
	oE = m.G5
	if oD < hX {
		cw = hX
		cx = oE
		goto j
	}
	hY = 0
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[51])))
	oH = m.Env.PyDict_SetItem(m, P, oG, z)
	a = m.M
	oI = m.G5
	if oH < hY {
		cw = hY
		cx = oI
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	hZ = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bk = m.Env.PyObject_VectorcallMethod(m, oK, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	h0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h0 {
		goto aC
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if h1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	h2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h2 {
		goto aD
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h3
	if h3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h5 {
		goto aE
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h6
	if h6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h7
	oL = m.G5
	if bk == h7 {
		aW = h4
		aX = hU
		aY = oL
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h8 {
		goto aF
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h9
	if h9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aF:
	ia = 4
	cd = b + ia
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	dq = oM
cn:
	aw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aw == 0 {
		goto co
	}
	oN = m.G5
	if aw != oN {
		goto cp
	}
co:
	ib = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if ib != 0 {
		dq = ib
		goto cn
	}
	dr = 0
	dt = dr
	du = dr
	dv = dr
cq:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ie
	ig = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[45])))
	dw = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[53])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dw, oQ)
	a = m.M
	if bl == ie {
		goto cr
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ih {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ih + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	aM = bl
ct:
	ik = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[45])))
	dy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[54])))
	oV = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oU, dy, oV)
	a = m.M
	if bm == 0 {
		goto cu
	}
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		Q = bm
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = il + 1
	Q = bm
aG:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[45])))
	dz = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[55])))
	o0 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oZ, dz, o0)
	a = m.M
	if bn == io {
		goto cv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iq {
		R = bn
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq + 1
	R = bn
aH:
	o4 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[56])))
	o5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iu == 0 {
		goto cw
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, R, it)
	a = m.M
	S = o6
cx:
	if S != 0 {
		goto cy
	}
	bw = R
	bx = aM
	by = 0
	bz = Q
	goto g
bZ:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	lY = m.G5
	if e0 <= e1 {
		e2 = e1
		goto b0
	}
	o = e0
	p = 550
	q = lY
	goto a
b1:
	l3 = m.Env.PyObject_GetAttr(m, l0, e3)
	a = m.M
	ao = l3
	goto b2
b3:
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	l5 = m.G5
	if ao == l5 {
		goto H
	}
	l6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[33])))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if e8 == 0 {
		goto cz
	}
	l8 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l0, e7)
	a = m.M
	n = l8
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ma = m.G5
	e9 = 551
	if n != 0 {
		goto cB
	}
	o = 0
	p = e9
	q = ma
	goto a
cz:
	l9 = m.Env.PyObject_GetAttr(m, l0, e7)
	a = m.M
	n = l9
	goto cA
cB:
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	fb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	a6 = m.Env.PyObject_VectorcallMethod(m, mc, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if fc < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS
	md = m.G5
	if a6 == cS {
		o = cS
		p = e9
		q = md
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	me = m.G23
	if e == me {
		goto aK
	}
	mf = m.G24
	if e == mf {
		goto aK
	}
	mg = m.G5
	if e != mg {
		goto cE
	}
aK:
	mh = m.G23
	fk = base.B2i32(e == mh)
cF:
	mj = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[42])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if fk == 0 {
		goto cG
	}
	if bV == 0 {
		goto cH
	}
	ml = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, l0, bU)
	a = m.M
	ap = ml
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	mn = m.G5
	cT = 0
	cU = 554
	if ap == cT {
		o = cT
		p = cU
		q = mn
		goto a
	}
	mo = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[44])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if fm == 0 {
		goto cJ
	}
	mq = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	aq = mq
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ms = m.G5
	if aq == 0 {
		o = cT
		p = cU
		q = ms
		goto a
	}
	mt = m.G5
	cV = 0
	bW = Fn3282(m, ap, aq, cV)
	a = m.M
	if bW == cV {
		o = cV
		p = cU
		q = mt
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fp {
		ar = bW
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fq
	if fq != 0 {
		ar = bW
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = bW
L:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fr
	fs = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[45])))
	cX = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[58])))
	my = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cX, my)
	a = m.M
	if a7 == fr {
		goto cL
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ft {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	as = a7
cN:
	mE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[59])))
	mF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fx == 0 {
		goto cO
	}
	mG = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, as, fw)
	a = m.M
	i = mG
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	mI = m.G5
	cZ = 556
	if i != 0 {
		goto cQ
	}
	bY = 0
	bZ = cZ
	b0 = mI
M:
	f1 = 0
	gK = bY
	gL = f1
	gM = bZ
	gN = f1
	gO = b0
cR:
	df = 0
	r = gK
	s = gL
	Y = gM
	t = gN
	Z = df
	aa = df
	ab = df
	ac = ar
	ad = gO
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
cD:
	cR = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fe = cR
cT:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto K
cS:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto K
	}
	fe = fd
	goto cT
cE:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	mi = m.G5
	if fi <= fj {
		fk = fj
		goto cF
	}
	o = fi
	p = 554
	q = mi
	goto a
cG:
	if bV == 0 {
		goto cU
	}
	mu = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, l0, bU)
	a = m.M
	cW = mu
cV:
	mw = m.G5
	if cW != 0 {
		ar = cW
		goto L
	}
	o = 0
	p = 554
	q = mw
	goto a
cH:
	mm = m.Env.PyObject_GetAttr(m, l0, bU)
	a = m.M
	ap = mm
	goto cI
cJ:
	mr = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	aq = mr
	goto cK
cU:
	mv = m.Env.PyObject_GetAttr(m, l0, bU)
	a = m.M
	cW = mv
	goto cV
N:
	gK = dd
	gL = i
	gM = cZ
	gN = 0
	gO = de
	goto cR
aM:
	dd = 0
	de = gJ
	goto N
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	c3 = m1
cX:
	at = *(*int32)(unsafe.Add(a, uint32(c3)))
	if at == 0 {
		goto cY
	}
	m2 = m.G5
	if at != m2 {
		goto cZ
	}
cY:
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if f2 != 0 {
		c3 = f2
		goto cX
	}
	c4 = 0
	c6 = c4
	c7 = c4
	c8 = c4
c0:
	m4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[33])))
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if f6 == 0 {
		goto c1
	}
	m6 = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	u = m6
c2:
	f7 = 558
	if u == 0 {
		b4 = f7
		goto aN
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f8 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f8 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f9 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	b2 = m.Env.PyObject_VectorcallMethod(m, m9, b, int32(-2147483645), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if ga < 1073741824 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
O:
	if b2 == 0 {
		b4 = f7
		goto aN
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ge {
		goto aO
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf
	if gf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	gg = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[62])))
	gh = Fn3151(m, nb, b+4, -2147483646, b3)
	a = m.M
	Fn3129(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if gh != 0 {
		goto c5
	}
	b4 = 559
aN:
	I = 0
	Fn3129(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	Fn3129(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3129(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3129(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	nd = m.G55
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = Fn3323(m, b1, ne)
	a = m.M
	if nf == I {
		L = b4
		goto c
	}
	gi = m.G1
	Fn3161(m, gi+58880, b4, gi+811)
	a = m.M
	Fn3324(m, b1, b+44, b+40, b+36)
	a = m.M
	ng = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < ba {
		goto P
	}
	nh = m.G5
	*(*int32)(unsafe.Add(a, uint32(nh))) = ba + 1
	if ba == 1073741823 {
		goto P
	}
	ni = m.G5
	*(*int32)(unsafe.Add(a, uint32(ni))) = ba
	if ba != 0 {
		goto P
	}
	nj = m.G5
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
P:
	nk = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[33])))
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gk == 0 {
		goto c6
	}
	nm = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, l0, gj)
	a = m.M
	J = nm
c7:
	gn = 563
	if J == 0 {
		L = gn
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gp {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gp + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	gq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[64])))
	gr = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, ns, b, int32(-2147483646), gr)
	a = m.M
	Fn3129(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto aP
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	if b5 == 0 {
		L = gn
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aQ:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[65])))
	K = Fn3143(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	aG = 564
	if K == 0 {
		L = aG
		goto c
	}
	nv = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[66])))
	nw = m.G5
	if db == nw {
		goto c9
	}
	gw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(gw)+84))
	ny = m.G11
	if gw == ny {
		goto aR
	}
	if nx&268435456 == 0 {
		goto aR
	}
c9:
	nz = m.Env.PyNumber_Remainder(m, db, H)
	a = m.M
	aH = nz
da:
	if aH == 0 {
		L = aG
		goto c
	}
	nB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	nC = m.G28
	if nB == nC {
		goto db
	}
	au = K
	b6 = b + 4
	bc = 0
	b7 = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	bd = Fn3151(m, au, b6, b7, 0)
	a = m.M
	Fn3129(m, bc)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto aS
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gC
	if gC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aS:
	gD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aT:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	if bd == gF {
		L = aG
		goto c
	}
	gG = 0
	Fn3198(m, bd, gG, gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gH {
		L = aG
		goto c
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI
	if gI != 0 {
		L = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = aG
c:
	Fn3325(m, b1, c8, c6, c7)
	a = m.M
	nD = m.G5
	b8 = 0
	r = I
	s = b8
	Y = L
	t = b8
	Z = b8
	aa = b8
	ab = H
	ac = ar
	ad = nD
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
cL:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto aU
	}
	mz = m.G17
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, fu, mA)
	a = m.M
	if mB != 0 {
		goto dc
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	mC = m.G5
	bY = fv
	bZ = 556
	b0 = mC
	goto M
aU:
	cY = Fn3164(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	mD = m.G5
	if cY != 0 {
		as = cY
		goto cN
	}
	bY = 0
	bZ = 556
	b0 = mD
	goto M
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cO:
	mH = m.Env.PyObject_GetAttr(m, as, fw)
	a = m.M
	i = mH
	goto cP
cQ:
	fy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fy {
		goto aV
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fz
	if fz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fA + 1
dd:
	fB = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[45])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[58])))
	mK = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c0, mK)
	a = m.M
	if a8 == 0 {
		goto de
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fC {
		G = a8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fC + 1
	G = a8
aW:
	mQ = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[67])))
	mR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if fG == 0 {
		goto df
	}
	mS = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, G, fF)
	a = m.M
	w = mS
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	mU = m.G5
	if w == 0 {
		dd = G
		de = mU
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto aX
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aX:
	mV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mW = m.G28
	if mV == mW {
		goto dh
	}
	aE = 0
	a9 = w
	fN = -2147483647
	fO = b + 4
di:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	fP = 0
	aF = Fn3151(m, a9, fO, fN, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aE == fP {
		goto R
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto R
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aY:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	mX = m.G5
	if aF == c2 {
		dd = c2
		de = mX
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	H = m.Env.PyObject_VectorcallMethod(m, mZ, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto aZ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	fW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fW {
		goto a0
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fX
	if fX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	m0 = m.G5
	if H != 0 {
		goto cW
	}
	bY = fY
	bZ = cZ
	b0 = m0
	goto M
de:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto dj
	}
	mL = m.G17
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.G5
	mO = m.Env.PyErr_GivenExceptionMatches(m, fD, mM)
	a = m.M
	if mO == 0 {
		gJ = mN
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	mP = m.G5
	fE = Fn3164(m, c0)
	a = m.M
	if fE == 0 {
		gJ = mP
		goto aM
	}
	G = fE
	goto aW
df:
	mT = m.Env.PyObject_GetAttr(m, G, fF)
	a = m.M
	w = mT
	goto dg
dh:
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fJ + 1
dk:
	fK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fK {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fK + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto a2
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	aE = c1
	a9 = bX
	fN = 2
	fO = b
	goto di
cZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = f3 + 1
dm:
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f4 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f4 + 1
dn:
	m3 = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	c6 = at
	c7 = m3
	c8 = c5
	goto c0
c1:
	m7 = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	u = m7
	goto c2
c6:
	nq = m.Env.PyObject_GetAttr(m, l0, gj)
	a = m.M
	J = nq
	goto c7
c5:
	nn = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < gl {
		goto a3
	}
	no = m.G5
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = gm
	if gm != 0 {
		goto a3
	}
	np = m.G5
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
a3:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	Fn3129(m, c8)
	a = m.M
	Fn3129(m, c6)
	a = m.M
	Fn3129(m, c7)
	a = m.M
	dK = da
	dL = da
	dM = H
	bv = ar
	aT = gh
	goto at
c4:
	c9 = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 == 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gc = c9
dp:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto O
do:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gb {
		goto O
	}
	gc = gb
	goto dp
aR:
	nA = m.Env.PyUnicode_Format(m, db, H)
	a = m.M
	aH = nA
	goto da
db:
	aI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gx {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx + 1
dq:
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gy + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	dc = 2
	gz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gz {
		au = aI
		b6 = b
		bc = bb
		b7 = dc
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gA
	if gA != 0 {
		au = aI
		b6 = b
		bc = bb
		b7 = dc
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	au = aI
	b6 = b
	bc = bb
	b7 = dc
	goto Q
b8:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	nI = m.G5
	if gP <= gQ {
		gR = gQ
		goto b9
	}
	o = gP
	p = 569
	q = nI
	goto a
ca:
	hk = m.G5
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < hl {
		O = hk
		goto aB
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl + 1
	O = hm
	goto aB
cb:
	nM = m.Env.PyObject_GetAttr(m, l0, gS)
	a = m.M
	g = nM
	goto cc
ce:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto ds
	}
	nQ = m.G17
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.G5
	nT = m.Env.PyErr_GivenExceptionMatches(m, gX, nR)
	a = m.M
	if nT == 0 {
		dR = be
		dS = nS
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	nU = m.G5
	gY = Fn3164(m, dg)
	a = m.M
	if gY == 0 {
		dR = be
		dS = nU
		goto I
	}
	N = gY
	goto av
cf:
	nY = m.Env.PyObject_GetAttr(m, N, gZ)
	a = m.M
	x = nY
	goto cg
ch:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g3 + 1
dt:
	g4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g4 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = g4 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a4:
	aJ = dh
	g7 = 1
	bg = ca
	g8 = b
	goto ci
cj:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+87)))
	if n8&8 == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hq {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hq + 1
dw:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hr
	hs = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[45])))
	dl = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[46])))
	oa = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, n9, dl, oa)
	a = m.M
	if bh == hr {
		goto dx
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ht {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ht + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	av = bh
dz:
	og = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[47])))
	oh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hy == 0 {
		goto dA
	}
	oi = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, av, hx)
	a = m.M
	y = oi
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	ok = m.G5
	hz = 574
	if y == 0 {
		j7 = ok
		goto aq
	}
	hA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hA {
		goto a5
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hB
	if hB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ol = *(*int32)(unsafe.Add(a, uint32(y)+4))
	om = m.G28
	if ol == om {
		goto dC
	}
	aL = 0
	bi = y
	hG = -2147483648
	hH = b + 4
dD:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	bj = Fn3151(m, bi, hH, hG, dn)
	a = m.M
	if aL == dn {
		goto S
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hI {
		goto S
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hJ
	if hJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hN
	on = m.G5
	if bj == hN {
		cy = hK
		cz = hz
		cA = on
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	do = m.Env.PyObject_VectorcallMethod(m, op, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto a7
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hP
	if hP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hQ {
		goto a8
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR
	if hR != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	oq = m.G5
	if do == 0 {
		j7 = oq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	z = do
	goto l
dv:
	hw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hw {
		z = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hw + 1
	z = c
	goto l
dx:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a9
	}
	ob = m.G17
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_GivenExceptionMatches(m, hu, oc)
	a = m.M
	if od != 0 {
		goto dE
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hv
	oe = m.G5
	cy = hv
	cz = 574
	cA = oe
	goto i
a9:
	dm = Fn3164(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dm
	of = m.G5
	if dm != 0 {
		av = dm
		goto dz
	}
	cy = 0
	cz = 574
	cA = of
	goto i
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dA:
	oj = m.Env.PyObject_GetAttr(m, av, hx)
	a = m.M
	y = oj
	goto dB
dC:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hC {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hC + 1
dF:
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hD + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		goto ba
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	aL = cb
	bi = cc
	hG = 1
	hH = b
	goto dD
ck:
	ou = m.Env.PyObject_GetAttr(m, l0, hS)
	a = m.M
	j = ou
	goto cl
cp:
	ic = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ic {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ic + 1
dH:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < id {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = id + 1
dI:
	oO = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	dt = aw
	du = ds
	dv = oO
	goto cq
cr:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto bb
	}
	oR = m.G17
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, ii, oS)
	a = m.M
	if oT != 0 {
		goto dJ
	}
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	cs = ij
	goto k
bb:
	dx = Fn3164(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx
	if dx != 0 {
		aM = dx
		goto ct
	}
	cs = 0
	goto k
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cu:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto dK
	}
	oW = m.G17
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, im, oX)
	a = m.M
	if oY == 0 {
		cs = aM
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	in = Fn3164(m, dy)
	a = m.M
	if in == 0 {
		cs = aM
		goto k
	}
	Q = in
	goto aG
cv:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto dL
	}
	o1 = m.G17
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, ir, o2)
	a = m.M
	if o3 == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	is = Fn3164(m, dz)
	a = m.M
	if is == 0 {
		goto ar
	}
	R = is
	goto aH
cw:
	o7 = m.Env.PyObject_GetAttr(m, R, it)
	a = m.M
	S = o7
	goto cx
cy:
	iv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iv {
		goto bc
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iw
	if iw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bc:
	o8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o9 = m.G28
	if o8 == o9 {
		goto dM
	}
	iB = 0
	iC = -2147483648
	aN = S
	iD = b | ia
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = iB
	pa = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[69])))
	if ax == 0 {
		iL = aM
		iM = aN
		goto dO
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE + 1
dP:
	pb = m.Env.PyObject_Vectorcall(m, aN, iD, iC, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pb
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cg == 0 {
		goto T
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bd:
	iJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iJ {
		goto be
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iK
	if iK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
be:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bo != 0 {
		goto dQ
	}
	iL = aj
	iM = 0
dO:
	bw = 0
	bx = iL
	by = iM
	bz = Q
	goto g
dM:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	dA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ix {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ix + 1
dR:
	iy = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iy {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = iy + 1
dS:
	iz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iz {
		goto bf
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iA
	if iA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bf:
	iB = cf
	iC = 1
	aN = dA
	iD = b
	goto dN
dQ:
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pd = m.G28
	if pc == pd {
		goto dT
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = aj
	bp = pe
	ch = -2147483646
	ci = cd
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	iR = 0
	d = Fn3151(m, ay, ci, ch, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn3129(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iS {
		goto bg
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iT
	if iT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	iU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bi:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	if d == bq {
		bw = bq
		bx = iW
		by = bq
		bz = bq
		goto g
	}
	pf = m.G5
	iZ = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < iZ {
		goto bj
	}
	pg = m.G5
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = i0
	if i0 != 0 {
		goto bj
	}
	ph = m.G5
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
bj:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i1
	Fn3129(m, du)
	a = m.M
	Fn3129(m, dt)
	a = m.M
	Fn3129(m, dv)
	a = m.M
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[70])))
	if pj == i1 {
		goto bk
	}
	pk = m.G5
	if d != pk {
		goto bk
	}
	cj = 0
	pl = m.G44
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	Fn3198(m, pm, cj, cj)
	a = m.M
	pn = m.G5
	aZ = cj
	a0 = 588
	a1 = cj
	a2 = pn
	goto e
dT:
	aO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iN + 1
dU:
	iO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iO {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = iO + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	dB = 3
	iP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iP {
		ay = aP
		bp = aO
		ch = dB
		ci = b
		goto U
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iQ
	if iQ != 0 {
		ay = aP
		bp = aO
		ch = dB
		ci = b
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ay = aP
	bp = aO
	ch = dB
	ci = b
	goto U
bk:
	po = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[71])))
	pp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if i3 == 0 {
		goto dW
	}
	pq = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, d, i2)
	a = m.M
	az = pq
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	if az != 0 {
		goto dY
	}
	i4 = 0
	aZ = i4
	a0 = 590
	a1 = i4
	a2 = d
	goto e
dW:
	pr = m.Env.PyObject_GetAttr(m, d, i2)
	a = m.M
	az = pr
	goto dX
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bl:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	if pt&268435456 == ck {
		goto dZ
	}
	pu = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[71])))
	pv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if i8 == 0 {
		goto d0
	}
	pw = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, d, i7)
	a = m.M
	aQ = pw
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	cl = 591
	if aQ == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i9 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i9 + 1
d2:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[46])))
	ak = Fn3143(m, pz)
	a = m.M
	if ak == cm {
		aW = cm
		aX = cl
		aY = d
		goto f
	}
	pA = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[47])))
	pB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if jb == 0 {
		goto d3
	}
	pC = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ak, ja)
	a = m.M
	T = pC
d4:
	if T == 0 {
		aZ = cm
		a0 = cl
		a1 = ak
		a2 = d
		goto e
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jc {
		goto bm
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jd
	if jd != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	pE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pF = m.G28
	if pE == pF {
		goto d5
	}
	aA = T
	cn = 0
	co = -2147483648
	cp = cd
V:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	bs = Fn3151(m, aA, cp, co, dD)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3129(m, pG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	ji = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ji {
		goto bn
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jj
	if jj != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bn:
	if bs == 0 {
		goto as
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = jk
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	jl = 0
	dE = m.Env.PyObject_VectorcallMethod(m, pI, b, int32(-2147483646), jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dE
	Fn3129(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jm {
		goto bo
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jn
	if jn != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jo = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jo {
		goto bp
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jp
	if jp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bp:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	if dE == dG {
		aW = dG
		aX = cl
		aY = d
		goto f
	}
	jD = dE
d6:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jE
	dK = z
	dL = O
	dM = jE
	bv = jD
	aT = d
	goto at
dZ:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	dH = 593
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[53])))
	U = Fn3143(m, pK)
	a = m.M
	if U == jq {
		aW = ck
		aX = dH
		aY = d
		goto f
	}
	pL = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[71])))
	pM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	js = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if js == 0 {
		goto d7
	}
	pN = m.T0[js].(func(*base.Module, int32, int32) int32)(m, d, jr)
	a = m.M
	aB = pN
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	if aB != 0 {
		goto d9
	}
	bE = ck
	bF = U
	bG = dH
	bH = 0
	bI = z
	bJ = O
	bK = d
	goto h
d0:
	px = m.Env.PyObject_GetAttr(m, d, i7)
	a = m.M
	aQ = px
	goto d1
d3:
	pD = m.Env.PyObject_GetAttr(m, ak, ja)
	a = m.M
	T = pD
	goto d4
d5:
	aR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	br = *(*int32)(unsafe.Add(a, uint32(T)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = je + 1
ea:
	jf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jf {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jf + 1
eb:
	dC = 1
	jg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jg {
		aA = br
		cn = aR
		co = dC
		cp = b
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jh
	if jh != 0 {
		aA = br
		cn = aR
		co = dC
		cp = b
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	aA = br
	cn = aR
	co = dC
	cp = b
	goto V
d7:
	pO = m.Env.PyObject_GetAttr(m, d, jr)
	a = m.M
	aB = pO
	goto d8
d9:
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pQ = m.G28
	if pP == pQ {
		goto ec
	}
	bu = 0
	aC = U
	cq = -2147483646
	cr = cd
W:
	pR = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	jx = 0
	dJ = Fn3151(m, aC, cr, cq, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn3129(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jy {
		goto bq
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jz
	if jz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bq:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jB {
		goto br
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jC
	if jC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	if dJ == 0 {
		aW = jA
		aX = dH
		aY = d
		goto f
	}
	jD = dJ
	goto d6
ec:
	aS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	bt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jt {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jt + 1
ed:
	ju = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ju {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ju + 1
ee:
	dI = 3
	jv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jv {
		bu = aS
		aC = bt
		cq = dI
		cr = b
		goto W
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jw
	if jw != 0 {
		bu = aS
		aC = bt
		cq = dI
		cr = b
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bu = aS
	aC = bt
	cq = dI
	cr = b
	goto W
b5:
	pV = m.Env.PyObject_SetAttr(m, l0, jF, bv)
	a = m.M
	jH = pV
	goto b6
b7:
	jK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jK {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK + 1
ef:
	kz = aT
	bL = dK
	bM = dL
	bN = dM
	bO = bv
	bP = aT
	bQ = ai
	bR = e
	bS = h
	bT = c
	goto bJ
b4:
	dO = m.G1
	Fn3161(m, dO+58880, 583, dO+811)
	a = m.M
	Fn3324(m, ce, b+36, b+28, b+32)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[33])))
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(p3)+72))
	if jO == 0 {
		goto eg
	}
	p4 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, l0, jN)
	a = m.M
	V = p4
eh:
	jP = 585
	if V == 0 {
		al = jP
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jQ {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	jR = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[64])))
	jS = 0
	ct = m.Env.PyObject_VectorcallMethod(m, p7, b, int32(-2147483646), jS)
	a = m.M
	Fn3129(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto bs
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bs:
	if ct == 0 {
		al = jP
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bt:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[65])))
	W = Fn3143(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bA = 586
	if W == 0 {
		al = bA
		goto d
	}
	qa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qb = m.G28
	if qa == qb {
		goto ej
	}
	bC = 0
	cu = -2147483647
	aD = W
	cv = cd
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qd
	bD = Fn3151(m, aD, cv, cu, 0)
	a = m.M
	Fn3129(m, bC)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j1 {
		goto bu
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j2
	if j2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	if bD == j3 {
		al = bA
		goto d
	}
	j4 = 0
	Fn3198(m, bD, j4, j4)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < j5 {
		al = bA
		goto d
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = j6
	if j6 != 0 {
		al = bA
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	al = bA
	goto d
eg:
	p5 = m.Env.PyObject_GetAttr(m, l0, jN)
	a = m.M
	V = p5
	goto eh
ej:
	aV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jX + 1
ek:
	jY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	dP = 2
	jZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jZ {
		bC = bB
		cu = dP
		aD = aV
		cv = b
		goto X
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j0
	if j0 != 0 {
		bC = bB
		cu = dP
		aD = aV
		cv = b
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bC = bB
	cu = dP
	aD = aV
	cv = b
	goto X
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bX = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[74])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[75])))
	if eT < 1 {
		goto av
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if lw != 12 {
		goto av
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[75]))) = eV
	bh = *(*int32)(unsafe.Add(a, uint32(eU+927092+eV<<2)+2764))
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
	Fn7741(m, la+33147, C, la+1683)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[76])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[77])))
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if fb == 0 {
		goto bP
	}
	lI = m.G1
	lJ = m.Env.Py_EnterRecursiveCall(m, lI+10679)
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
	lO = m.G29
	if fg == lO {
		goto bS
	}
	lP = m.G12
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
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[78])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[79])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[80])))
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
	mu = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[82])))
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
	mx = m.G25
	my = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[83])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[84])))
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
	gq = Fn8052(m, bq, b5)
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
	pu = m.G35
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
	pw = Fn8002(m, aP, ax)
	a = m.M
	eL = pw
aJ:
	if eL == 0 {
		ac = cA
		goto g
	}
Q:
	cB = m.G1
	Fn7741(m, cB+33147, 545, cB+1683)
	a = m.M
	Fn7983(m, bY, b+168, b+164, b+172)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[85])))
	eM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[86])))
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
	pK = m.G28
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
	bT = Fn7732(m, aQ, cD, cC)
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
	Fn7777(m, bT, kP, kP)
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
	lM = m.G16
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+42561)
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
	lZ = Fn7958(m)
	a = m.M
	if lZ != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fw
	fz = m.G1
	if ah != 0 {
		goto cj
	}
	fA = 21592
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fz + fA
	l3 = m.G35
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, fz+44210, b+144)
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
	lS = m.G35
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+102482, b+112)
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
	fo = 21592
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fn + fo
	lV = m.G35
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, fn+44210, b+128)
	a = m.M
	P = dd
	goto f
co:
	fo = 102944
	goto cp
ch:
	l6 = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	l7 = Fn7969(m, l6)
	a = m.M
	if 0 <= l7 {
		goto cq
	}
	be = ah
	bf = J
	goto q
cj:
	fA = 102944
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[86])))
	aj = Fn7734(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	dp = 552
	if aj == do {
		U = do
		V = dp
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mr = m.G28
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	aU = Fn7732(m, aI, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	Fn7703(m, bp)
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
	Fn7777(m, aU, dt, dt)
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
	mf = m.G22
	if dm == mf {
		goto p
	}
	mg = m.G25
	if dm != mg {
		goto cv
	}
	if i == bn {
		goto M
	}
	goto p
cv:
	mh = m.G11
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
	mj = m.G23
	if ai == mj {
		goto aR
	}
	mk = m.G24
	if ai == mk {
		goto aR
	}
	ml = m.G5
	if ai != ml {
		goto cw
	}
aR:
	mm = m.G23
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
	mE = m.G22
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
	mA = m.G25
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[88])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[89])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[90])))
	if gL < 1 {
		goto aV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if mW != 24 {
		goto aV
	}
	gM = m.G1
	gN = gL + -1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[90]))) = gN
	aZ = *(*int32)(unsafe.Add(a, uint32(gM+927092+gN<<2)+2800))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[93])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	W = Fn7978(m, m0, mZ+4270, m1, at, m2, m3, m4)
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
	Fn7760(m, W)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[86])))
	ak = Fn7734(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	dy = 560
	if ak == dx {
		j = dx
		k = dy
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mT = m.G28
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
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mV
	aY = Fn7732(m, aK, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	Fn7703(m, bs)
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
	Fn7777(m, aY, dC, dC)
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
	m8 = Fn7763(m, W, m7, b+152, b9)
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
	m9 = m.G23
	if X == m9 {
		goto a0
	}
	na = m.G24
	if X == na {
		goto a0
	}
	nb = m.G5
	if X != nb {
		goto cR
	}
a0:
	nc = m.G23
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[97])))
	al = Fn7734(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	dF = 563
	if al == g9 {
		j = dE
		k = dF
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ng = m.G28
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
	a1 = Fn7732(m, aL, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn7703(m, bw)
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
	Fn7777(m, a1, dJ, dJ)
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
	Fn7741(m, gX+24780, gW, gX+1683)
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
	cc = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[98])))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[99])))
	if hj < 1 {
		goto a5
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if ni != 20 {
		goto a5
	}
	hk = m.G1
	hl = hj + -1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[99]))) = hl
	a2 = *(*int32)(unsafe.Add(a, uint32(hk+927092+hl<<2)+2836))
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
	nm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	nn = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[100])))
	no = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	np = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[94])))
	nq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[95])))
	Y = Fn7978(m, nm, nl+4271, nn, aM, no, np, nq)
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
	Fn7760(m, Y)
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
	nu = Fn7763(m, Y, nt, b+152, cd)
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
	nv = m.G23
	if Z == nv {
		goto a8
	}
	nw = m.G24
	if Z == nw {
		goto a8
	}
	nx = m.G5
	if Z != nx {
		goto c0
	}
a8:
	ny = m.G23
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[86])))
	am = Fn7734(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	dL = 566
	if am == hG {
		j = ce
		k = dL
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nC = m.G28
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nE
	a4 = Fn7732(m, aN, cg, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a4
	Fn7703(m, bA)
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
	Fn7777(m, a4, dP, dP)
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
	Fn7741(m, hu+24780, ht, hu+1683)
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
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[102])))
	bC = m.Env.PyObject_VectorcallMethod(m, nH, b+152, int32(-2147483647), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	Fn7703(m, d)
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
	dQ = Fn7959(m, d, bD, bD)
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
	nL = m.G15
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, nK+60018, b)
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[103])))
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
	nQ = m.G12
	if hY == nQ {
		goto db
	}
	nR = m.G29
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
	nV = m.G12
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
	n0 = m.G29
	if id == n0 {
		goto dh
	}
	n1 = m.G12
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
	oj = m.G29
	if iK == oj {
		goto dn
	}
	ok = m.G12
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
	ox = m.G22
	if bI != ox {
		goto dr
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = m.G22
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
	nX = m.G30
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = Fn7778(m, h9, nY)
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
	oc = Fn7958(m)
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
	iA = 21592
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz + iA
	od = m.G35
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, iz+44210, b+96)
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
	n4 = m.G35
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+102482, b+64)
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
	in = 21592
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = im + in
	n7 = m.G35
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, im+44210, b+80)
	a = m.M
	eH = d0
	goto ak
dH:
	in = 102944
	goto dI
dB:
	og = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oh = Fn7969(m, og)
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
	iA = 102944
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
	d8 = Fn7968(m, e, -1)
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
	jH = Fn8052(m, r, c)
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
	ju = 21592
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jt + ju
	o5 = m.G35
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_Format(m, o6, jt+44210, b+48)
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
	ou = Fn7958(m)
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
	on = m.G35
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, om+102482, b+16)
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
	iT = 21592
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS + iT
	oq = m.G35
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, iS+44210, b+32)
	a = m.M
	eA = eb
	eB = iR
	goto am
d1:
	iT = 102944
	goto d2
dX:
	ov = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	ow = Fn7969(m, ov)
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
	o0 = m.G23
	if ao == o0 {
		goto bz
	}
	o1 = m.G24
	if ao == o1 {
		goto bz
	}
	o2 = m.G5
	if ao != o2 {
		goto d3
	}
bz:
	o3 = m.G23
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
	oG = m.G25
	if bI != oG {
		goto d5
	}
	if f == c {
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = m.G25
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
	oz = m.G25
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
	oB = m.G23
	if an == oB {
		goto bA
	}
	oC = m.G24
	if an == oC {
		goto bA
	}
	oD = m.G5
	if an != oD {
		goto ee
	}
bA:
	oE = m.G23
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
	oM = m.G11
	if bI != oM {
		goto eg
	}
	if f == c {
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oO = m.G11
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
	oK = m.G22
	if je != oK {
		goto k
	}
	oL = Fn8055(m, f, c)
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
	oQ = m.G10
	if bI != oQ {
		goto ei
	}
	if f == c {
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = m.G10
	if jo != oR {
		goto ej
	}
	oS = Fn8056(m, f, c)
	a = m.M
	ap = oS
	goto h
ei:
	oV = m.G26
	if bI != oV {
		goto k
	}
	if f == c {
		goto c
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G26
	if jp != oW {
		goto ek
	}
	oX = Fn8058(m, f, c)
	a = m.M
	ap = oX
	goto h
ej:
	oT = m.G26
	if jo != oT {
		goto k
	}
	oU = Fn8057(m, f, c)
	a = m.M
	ap = oU
	goto h
ek:
	oY = m.G10
	if jp != oY {
		goto k
	}
	oZ = Fn8059(m, f, c)
	a = m.M
	ap = oZ
	goto h
d3:
	o4 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cs = o4
	goto d4
dU:
	ju = 102944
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
	pg = m.G12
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
	pi = m.G9
	if a9 != pi {
		goto ep
	}
	pj = m.G9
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
	pt = Fn8060(m, e, ka, -1, w)
	a = m.M
	T = pt
	goto d
eq:
	po = m.G32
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
	pC = m.G20
	eL = base.B2i32(ax == pC)
	goto aJ
ce:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE == 0 {
		goto bE
	}
	pG = m.G17
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_GivenExceptionMatches(m, kE, pH)
	a = m.M
	if pI != 0 {
		goto ev
	}
	ac = 547
	goto g
bE:
	kF = Fn7748(m, eM)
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
func Fn11486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, f3, d, f4, bA, bB, cq, f5, f6, U, a3, f7, f8, f9, a4, cr int32
	var c, ga, cs, gb, ct, gc, a5, gd, ge, gf, cu, cv, gg, y, cw, gh int32
	var cx, gi, cy, gj, gk, D, cz, cA, gl, cB, bC, a6, gm, gn, gp, cC int32
	var r, cD, cE, gq, cF, gr, cG, gs, gt, V, bD, a7, gu, a8, gv, gw int32
	var gx, cH, E, cI, cJ, cK, gy, gz, cL, gA, gB, cM, cN, cO, cP, cQ int32
	var bE, aD, cR, cS, cT, cU, b, gC, gD, cV, gE, cW, gF, gG, F, cX int32
	var gH, bF, gI, aE, cY, cZ, gJ, gK, gL, c0, W, c1, c2, c3, c4, c5 int32
	var c6, c7, gM, bG, gN, aF, c8, c9, gO, gP, gQ, da, z, gR, db, gS int32
	var dc, gT, gU, o, dd, de, gV, df, gW, dg, gX, gY, X, gZ, dh, g0 int32
	var di, g1, g2, ae, a9, g3, g4, bH, bI, dj, dk, dl, dm, aG, dn, af int32
	var do, G, dp, dq, dr, ds, dt, du, dv, dw, g5, bJ, g6, dx, g7, g8 int32
	var g9, ha, s, dy, dz, dA, dB, ba, dC, hb, hc, dD, dE, hd, dF, he int32
	var dG, hf, hg, g, H, dH, hh, hi, hj, dI, bK, dJ, dK, dL, dM, hk int32
	var hl, hm, hn, ho, dN, bL, hp, hq, aH, hr, bM, bb, dO, e, hs, dP int32
	var ht, dQ, hu, hv, i, hw, hx, dR, dS, dT, dU, dV, hy, hz, hA, hB int32
	var bN, bc, hC, bO, bd, dW, f, hD, hE, hF, hG, dX, dY, dZ, hH, bP int32
	var hI, aI, d0, d1, hJ, hK, hL, d2, t, hM, d3, hN, d4, hO, hP, A int32
	var be, d5, hQ, hR, bQ, bR, d6, d7, d8, d9, ea, aJ, ag, eb, I, ec int32
	var ed, ee, ef, hS, bS, hT, eg, hU, hV, hW, hX, u, eh, ei, ej, bf int32
	var ek, hY, hZ, bT, el, em, en, h0, h1, h2, h3, eo, ep, h4, bU, h5 int32
	var eq, h6, h7, h8, h9, v, er, bg, es, ia, ib, et, eu, ev, bV, ic int32
	var id, h, ew, ex, ie, ig, ih, ey, ii, ez, eA, ij, eB, ik, eC, il int32
	var im, p, in, io, ip, iq, eD, eE, eF, eG, eH, ir, eI, is, eJ, it int32
	var iu, B, iv, bW, iw, eK, ix, iy, iz, iA, w, eL, eM, eN, bh, eO int32
	var iB, iC, eP, eQ, iD, eR, eS, iE, eT, iF, eU, iG, iH, q, iI, iJ int32
	var iK, iL, eV, eW, eX, eY, iM, eZ, iN, e0, iO, iP, J, e1, iQ, bX int32
	var iR, aK, e2, e3, iS, iT, iU, e4, Y, e5, e6, e7, e8, e9, fa, iV int32
	var fb, iW, fc, iX, iY, K, iZ, fd, i0, fe, i1, i2, Z, ff, fg, fh int32
	var fi, fj, fk, fl, i3, fm, i4, fn, i5, i6, C, i7, bY, i8, fo, i9 int32
	var ja, jb, jc, x, fp, fq, fr, bi, fs, jd, je, ft, fu, fv, bj, jf int32
	var bk, fw, jg, jh, ji, jj, fx, bl, bm, bn, L, bZ, b0, b1, fy, fz int32
	var fA, fB, fC, b2, bo, fD, fE, fF, j, k, l, n, fG, bp, b3, b4 int32
	var b5, fH, b6, b7, b8, b9, ca, cb, ah, ai, aj, ak, al, am, an, ao int32
	var cc, cd, bq, ce, cf, cg, ch, ci, cj, fI, fJ, ck, cl, cm, aL, ap int32
	var aq, ar, as, at, au, av, aw, fK, fL, aM, aN, aO, aP, aQ, aR, aS int32
	var br, bs, bt, bu, bv, bw, bx, fM, fN, ax, ay, az, aA, aB, aC, N int32
	var O, P, Q, R, S, fO, fP, aT, by, aU, aV, aW, fQ, cn, aX, aY int32
	var aZ, a0, a1, fR, fS, aa, ab, ac, ad, fT, fU, fV, fW, fX, fY, T int32
	var bz, fZ, f0, f1, a2 int32
	var jk, jl, jm, f2, co int64
	_, _ = f9, gf
	cp = 0
	f3 = m.G0
	d = f3 - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cp
	f4 = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = jk
	if l3 == cp {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto c
	}
	if bA == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 86199
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5 + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 102944
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, a5+102398, d)
	a = m.M
c:
	f1 = m.G1
	Fn11252(m, f1+85346, 496, f1+2891)
	a = m.M
	a2 = 0
g:
	m.G0 = d + 96
	return a2
G:
	if y != 0 {
		goto aR
	}
	cw = m.G1
	Fn11252(m, cw+85346, 497, cw+2891)
	a = m.M
	T = 0
h:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bz == 0 {
		a2 = T
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fZ {
		a2 = T
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f0
	if f0 != 0 {
		a2 = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a2 = T
	goto g
aS:
	gg = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	y = gg
	goto G
aT:
	if U == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cu {
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
p:
	ga = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[105])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if ct == 0 {
		goto aS
	}
	gc = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	y = gc
	goto G
E:
	if l2 != 1 {
		goto aQ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a4
	c = a4
	goto p
F:
	f5 = m.G1
	f6 = Fn11405(m, l3, l1+l2<<2, d+80, d+64, l2, bA, f5+86199)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if f6 < 0 {
		goto aT
	}
	if l2 != 0 {
		c = U
		goto p
	}
	if U != 0 {
		c = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a3 + 86199
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a3 + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a3 + 102944
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a3+102398, d+32)
	a = m.M
	goto c
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bB
	goto F
aR:
	gh = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[106])))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cy == 0 {
		goto aW
	}
	gj = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, y, cx)
	a = m.M
	D = gj
aX:
	if D != 0 {
		goto aY
	}
	b3 = y
	b4 = 0
	b5 = 497
H:
	fH = 0
	b6 = b3
	b7 = b4
	b8 = b5
	b9 = fH
	ca = fH
I:
	cb = 0
	ah = cb
	ai = cb
	aj = b6
	ak = b7
	al = b8
	am = b9
	an = ca
	ao = cb
d:
	cc = ah
	cd = ai
	bq = aj
	ce = 0
	cf = ak
	cg = al
	ch = am
	ci = an
	cj = ao
aZ:
	fI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fI {
		goto J
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fJ
	if fJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
J:
	if cd == 0 {
		aM = cc
		aN = ce
		aO = cf
		aP = cg
		aQ = ch
		aR = ci
		aS = cj
		goto q
	}
	ap = cc
	aq = cd
	ar = ce
	as = cf
	at = cg
	au = ch
	av = ci
	aw = cj
r:
	fK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fK {
		aM = ap
		aN = ar
		aO = as
		aP = at
		aQ = au
		aR = av
		aS = aw
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL
	if fL != 0 {
		aM = ap
		aN = ar
		aO = as
		aP = at
		aQ = au
		aR = av
		aS = aw
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aM = ap
	aN = ar
	aO = as
	aP = at
	aQ = au
	aR = av
	aS = aw
q:
	if aN == 0 {
		ax = aM
		ay = aO
		az = aP
		aA = aQ
		aB = aR
		aC = aS
		goto i
	}
	br = aM
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
	bw = aR
	bx = aS
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		ax = br
		ay = bt
		az = bu
		aA = bv
		aB = bw
		aC = bx
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		ax = br
		ay = bt
		az = bu
		aA = bv
		aB = bw
		aC = bx
		goto i
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ax = br
	ay = bt
	az = bu
	aA = bv
	aB = bw
	aC = bx
i:
	if ax == 0 {
		aT = ay
		by = az
		aU = aA
		aV = aB
		aW = aC
		goto s
	}
	N = ax
	O = ay
	P = az
	Q = aA
	R = aB
	S = aC
e:
	fO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fO {
		aT = O
		by = P
		aU = Q
		aV = R
		aW = S
		goto s
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fP
	if fP != 0 {
		aT = O
		by = P
		aU = Q
		aV = R
		aW = S
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aT = O
	by = P
	aU = Q
	aV = R
	aW = S
s:
	fQ = m.G1
	Fn11252(m, fQ+85346, by, fQ+2891)
	a = m.M
	cn = 0
	if aT == cn {
		aa = cn
		ab = aU
		ac = aV
		ad = aW
		goto t
	}
	aX = aT
	aY = cn
	aZ = aU
	a0 = aV
	a1 = aW
K:
	fR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fR {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fS
	if fS != 0 {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		goto t
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aa = aY
	ab = aZ
	ac = a0
	ad = a1
t:
	if ab == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ac == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	if ad == 0 {
		T = aa
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fX {
		T = aa
		goto h
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fY
	if fY != 0 {
		T = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	T = aa
	goto h
aW:
	gk = m.Env.PyObject_GetAttr(m, y, cx)
	a = m.M
	D = gk
	goto aX
w:
	aL = 0
	ap = aL
	aq = ck
	ar = cl
	as = aL
	at = cm
	au = aL
	av = aL
	aw = aL
	goto r
aY:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	gl = m.G1
	cB = 497
	bC = 0
	a6 = m.Env.PyObject_Str(m, D)
	a = m.M
	if a6 == bC {
		ck = D
		cl = bC
		cm = cB
		goto w
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[107])))
	gn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gp = m.G11
	if gn == gp {
		r = a6
		goto a1
	}
	cC = Fn11487(m, a6, gm)
	a = m.M
	if cC == 0 {
		ck = D
		cl = bC
		cm = cB
		goto w
	}
	r = cC
a1:
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	gq = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[108])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cG == 0 {
		goto a2
	}
	gs = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	V = gs
a3:
	bD = 497
	a7 = 0
	if V == a7 {
		b3 = r
		b4 = a7
		b5 = bD
		goto H
	}
	gu = m.G1
	a8 = m.Env.PyObject_Repr(m, V)
	a = m.M
	if a8 == 0 {
		goto N
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[107])))
	gw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gx = m.G11
	if gw == gx {
		E = a8
		goto a4
	}
	cH = Fn11487(m, a8, gv)
	a = m.M
	if cH == 0 {
		goto N
	}
	E = cH
a4:
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		goto O
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	if cJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	cK = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gz
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	cL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = E
	gA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cN = 25
	cO = 31
	cP = 2
	cQ = 7
	bE = Fn11488(m, d+80, 4, gA+gB+11, cM<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cM)>>(uint(cP)%32))&cQ|(cL<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cL)>>(uint(cP)%32))&cQ))
	a = m.M
	if bE != 0 {
		goto a5
	}
	aD = 0
	cc = aD
	cd = aD
	bq = r
	ce = E
	cf = a7
	cg = bD
	ch = aD
	ci = aD
	cj = aD
	goto aZ
a2:
	gt = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	V = gt
	goto a3
N:
	bp = 0
	ah = bp
	ai = V
	aj = r
	ak = a7
	al = bD
	am = bp
	an = bp
	ao = bp
	goto d
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		ck = bE
		cl = 0
		cm = 497
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bE
	gD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[111])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cW == 0 {
		goto a6
	}
	gF = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	F = gF
a7:
	if F != 0 {
		goto a8
	}
	fD = 498
	fE = 0
a9:
	fF = 0
	j = fD
	k = fE
	l = fF
	n = fF
a:
	fG = m.G1
	Fn11252(m, fG+85346, j, fG+2891)
	a = m.M
	aX = b
	aY = 0
	aZ = k
	a0 = l
	a1 = n
	goto K
a6:
	gG = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	F = gG
	goto a7
a8:
	cX = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[112])))
	bF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[113])))
	gI = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bF, gI)
	a = m.M
	if aE == 0 {
		goto ba
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cY {
		W = aE
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY + 1
	W = aE
R:
	c1 = 0
	c2 = Fn11460(m, F, W)
	a = m.M
	if c1 <= c2 {
		goto bb
	}
	fz = c1
	fA = W
	fB = F
	fC = 498
bc:
	b2 = 0
	ap = fz
	aq = fA
	ar = fB
	as = b
	at = fC
	au = b2
	av = b2
	aw = b2
	goto r
S:
	bo = 0
	br = bo
	bs = F
	bt = b
	bu = 498
	bv = bo
	bw = bo
	bx = bo
	goto a0
ba:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bd
	}
	gJ = m.G17
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, cZ, gK)
	a = m.M
	if gL == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	c0 = Fn11271(m, bF)
	a = m.M
	if c0 == 0 {
		goto S
	}
	W = c0
	goto R
bb:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto T
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto U
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if c2 == 0 {
		goto j
	}
	c7 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[112])))
	bG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[114])))
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bG, gN)
	a = m.M
	if aF == 0 {
		goto be
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c8 {
		z = aF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8 + 1
	z = aF
V:
	gR = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[115])))
	gS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dc == 0 {
		goto bf
	}
	gT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, z, db)
	a = m.M
	o = gT
bg:
	if o != 0 {
		goto bh
	}
	b3 = z
	b4 = b
	b5 = 500
	goto H
x:
	fD = 500
	fE = 0
	goto a9
y:
	fy = 0
	N = bZ
	O = b
	P = b0
	Q = fy
	R = fy
	S = b1
	goto e
j:
	hd = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[116])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dG == 0 {
		goto bi
	}
	hf = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	g = hf
bj:
	H = 0
	if g != 0 {
		goto bk
	}
	dH = 0
	j = 502
	k = dH
	l = dH
	n = H
	goto a
be:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bl
	}
	gO = m.G17
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	da = Fn11271(m, bG)
	a = m.M
	if da == 0 {
		goto x
	}
	z = da
	goto V
bf:
	gU = m.Env.PyObject_GetAttr(m, z, db)
	a = m.M
	o = gU
	goto bg
bh:
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[111])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dg == 0 {
		goto bm
	}
	gX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	X = gX
bn:
	if X != 0 {
		goto bo
	}
	bZ = o
	b0 = 500
	b1 = 0
	goto y
bm:
	gY = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	X = gY
	goto bn
bo:
	gZ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[111])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if di == 0 {
		goto bp
	}
	g1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	ae = g1
bq:
	if ae != 0 {
		goto br
	}
	a9 = 0
	ah = o
	ai = a9
	aj = X
	ak = b
	al = 501
	am = a9
	an = a9
	ao = a9
	goto d
bp:
	g2 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	ae = g2
	goto bq
br:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = m.G28
	if g3 == g4 {
		goto bs
	}
	aG = o
	dn = d + 72
	af = 0
	do = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = af
	G = Fn11261(m, aG, dn, do)
	a = m.M
	if af == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto Y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Z:
	if G == 0 {
		goto x
	}
	g5 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117])))
	g6 = m.G5
	if bJ == g6 {
		goto bu
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	g8 = m.G11
	if dx == g8 {
		goto aa
	}
	if g7&268435456 == 0 {
		goto aa
	}
bu:
	g9 = m.Env.PyNumber_Remainder(m, bJ, G)
	a = m.M
	s = g9
bv:
	if s != 0 {
		goto bw
	}
	dy = 0
	fz = dy
	fA = G
	fB = dy
	fC = 499
	goto bc
bs:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dj {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dj + 1
bx:
	dk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dk + 1
by:
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	aG = bH
	dn = d + 68
	af = bI
	do = 3
	goto bt
aa:
	ha = m.Env.PyUnicode_Format(m, bJ, G)
	a = m.M
	s = ha
	goto bv
bw:
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dB <= ba {
		goto ad
	}
	if ba <= dB>>1 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dC + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	hb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hb+ba<<2))) = s
bA:
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto j
ad:
	hc = m.Env.PyList_Append(m, b, s)
	a = m.M
	if hc != -1 {
		goto bA
	}
	bZ = s
	b0 = 499
	b1 = 0
	goto y
bi:
	hg = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	g = hg
	goto bj
bk:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = m.G25
	hj = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[118])))
	if hh != hi {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bK&1 == 0 {
		goto bB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if dJ <= 1073741823 {
		goto bC
	}
	e = g
B:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[116])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto bD
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	i = hu
bE:
	if i != 0 {
		goto bF
	}
	j = 503
	k = e
	l = 0
	n = H
	goto a
ae:
	if 1073741823 < bM {
		e = bb
		goto B
	}
	dO = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		e = bb
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = bb
	goto B
k:
	if aH != 0 {
		goto bG
	}
	bZ = g
	b0 = 502
	b1 = 0
	goto y
bH:
	hq = m.Env.PyLong_FromLong(m, int32(uint32(bL)>>16))
	a = m.M
	aH = hq
	goto k
A:
	hp = m.Env.PyNumber_Rshift(m, g, dI)
	a = m.M
	aH = hp
	goto k
bB:
	dL = bK & 2
	dM = int32(uint32(bK) >> 3)
	if dM == 1 {
		goto bI
	}
	if dM != 2 {
		goto bJ
	}
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	f2 = jl<<30 | jm
	if dL != 0 {
		goto bK
	}
	co = f2
bL:
	if co < 0 {
		goto A
	}
	hk = m.Env.PyLong_FromLongLong(m, int64(uint64(co)>>16))
	a = m.M
	aH = hk
	goto k
bC:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	bM = dK
	bb = g
	goto ae
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dL != 0 {
		goto bM
	}
	bL = dN
bN:
	if 0 <= bL {
		goto bH
	}
	goto A
bJ:
	hl = m.G25
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+48))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, g, dI)
	a = m.M
	aH = ho
	goto k
bK:
	co = 0 - f2
	goto bL
bM:
	bL = 0 - dN
	goto bN
bG:
	hr = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = hr
	bb = aH
	goto ae
bD:
	hv = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	i = hv
	goto bE
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hx = m.G25
	if hw != hx {
		goto bO
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dR&1 == 0 {
		goto bP
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if dS <= 1073741823 {
		goto bQ
	}
	f = i
C:
	hD = m.G23
	if e == hD {
		goto af
	}
	hE = m.G24
	if e == hE {
		goto af
	}
	hF = m.G5
	if e != hF {
		goto bR
	}
af:
	hG = m.G23
	dY = base.B2i32(e == hG)
bS:
	if dY == 0 {
		goto l
	}
	dZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[112])))
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[119])))
	hI = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bP, hI)
	a = m.M
	if aI == 0 {
		goto bT
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		t = aI
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0 + 1
	t = aI
ag:
	hM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[120])))
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if d4 == 0 {
		goto bU
	}
	hO = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, t, d3)
	a = m.M
	A = hO
bV:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if A == 0 {
		goto bW
	}
	if 1073741823 < be {
		goto ah
	}
	d5 = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	hQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hR = m.G28
	if hQ == hR {
		goto bX
	}
	ea = d + 72
	aJ = A
	ag = 0
	eb = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ag
	I = Fn11261(m, aJ, ea, eb)
	a = m.M
	if ag == 0 {
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto D
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	if I != 0 {
		goto bZ
	}
	j = 505
	k = e
	l = f
	n = 0
	goto a
aj:
	if 1073741823 < bO {
		f = bd
		goto C
	}
	dW = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dW
	if dW != 0 {
		f = bd
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = bd
	goto C
ak:
	if bN != 0 {
		goto b0
	}
	bc = 0
	ap = bc
	aq = i
	ar = bc
	as = b
	at = 503
	au = e
	av = bc
	aw = bc
	goto r
bO:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[121])))
	hB = m.Env.PyNumber_And(m, i, hA)
	a = m.M
	bN = hB
	goto ak
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dR&2 == 0 {
		dV = dU
		goto b1
	}
	dV = 1073741824 - dU
b1:
	hy = m.Env.PyLong_FromLong(m, dV&65535)
	a = m.M
	bN = hy
	goto ak
bQ:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	bO = dT
	bd = i
	goto aj
b0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = hC
	bd = bN
	goto aj
bR:
	dX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dX {
		dY = dX
		goto bS
	}
	j = 504
	k = e
	l = f
	n = 0
	goto a
l:
	h0 = m.G23
	if f == h0 {
		goto al
	}
	h1 = m.G24
	if f == h1 {
		goto al
	}
	h2 = m.G5
	if f != h2 {
		goto b2
	}
al:
	h3 = m.G23
	ep = base.B2i32(f == h3)
b3:
	if ep == 0 {
		goto m
	}
	h4 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[122])))
	h5 = m.G5
	if bU == h5 {
		goto b4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	h7 = m.G11
	if eq == h7 {
		goto am
	}
	if h6&268435456 == 0 {
		goto am
	}
b4:
	h8 = m.Env.PyNumber_Remainder(m, bU, f)
	a = m.M
	v = h8
b5:
	if v != 0 {
		goto b6
	}
	j = 507
	k = e
	l = f
	n = H
	goto a
bT:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto an
	}
	hJ = m.G17
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, d1, hK)
	a = m.M
	if hL != 0 {
		goto b7
	}
	j = 505
	k = e
	l = f
	n = H
	goto a
an:
	d2 = Fn11271(m, bP)
	a = m.M
	if d2 != 0 {
		t = d2
		goto ag
	}
	j = 505
	k = e
	l = f
	n = H
	goto a
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bU:
	hP = m.Env.PyObject_GetAttr(m, t, d3)
	a = m.M
	A = hP
	goto bV
ao:
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto l
bW:
	bT = 505
	if 1073741823 < be {
		j = bT
		k = e
		l = f
		n = H
		goto a
	}
	el = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		j = bT
		k = e
		l = f
		n = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = bT
	k = e
	l = f
	n = H
	goto a
bX:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d6 + 1
b8:
	d7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d7 + 1
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	ea = d + 68
	aJ = bQ
	ag = bR
	eb = 2
	goto bY
bZ:
	hS = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[123])))
	hT = m.G5
	if bS == hT {
		goto ca
	}
	eg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	hV = m.G11
	if eg == hV {
		goto aq
	}
	if hU&268435456 == 0 {
		goto aq
	}
ca:
	hW = m.Env.PyNumber_Remainder(m, bS, I)
	a = m.M
	u = hW
cb:
	if u != 0 {
		goto cc
	}
	N = I
	O = b
	P = 505
	Q = e
	R = f
	S = 0
	goto e
aq:
	hX = m.Env.PyUnicode_Format(m, bS, I)
	a = m.M
	u = hX
	goto cb
cc:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ej <= bf {
		goto as
	}
	if bf <= ej>>1 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf + 1
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bf<<2))) = u
	goto ao
as:
	hZ = m.Env.PyList_Append(m, b, u)
	a = m.M
	if hZ != -1 {
		goto ao
	}
	b6 = u
	b7 = b
	b8 = 505
	b9 = e
	ca = f
	goto I
b2:
	eo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eo {
		ep = eo
		goto b3
	}
	j = 506
	k = e
	l = f
	n = 0
	goto a
m:
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
ce:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bV
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	h = m.Env.PyObject_VectorcallMethod(m, id, d+68, int32(-2147483647), bV)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if h != 0 {
		goto cf
	}
	j = 508
	k = e
	l = f
	n = bV
	goto a
am:
	h9 = m.Env.PyUnicode_Format(m, bU, f)
	a = m.M
	v = h9
	goto b5
b6:
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if er <= bg {
		goto au
	}
	if bg <= er>>1 {
		goto au
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < es {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = es + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg + 1
	ia = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ia+bg<<2))) = v
ch:
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto m
au:
	ib = m.Env.PyList_Append(m, b, v)
	a = m.M
	if ib != -1 {
		goto ch
	}
	b6 = v
	b7 = b
	b8 = 507
	b9 = e
	ca = f
	goto I
cf:
	ie = m.G5
	ig = m.G24
	ih = m.G23
	ey = base.B2i32(h == ih) | (base.B2i32(h == ig) | base.B2i32(h == ie))
	if ey != 1 {
		goto ci
	}
	ii = m.G23
	eA = base.B2i32(h == ii)
cj:
	if eA == 0 {
		goto ck
	}
	ij = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[125])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eC == 0 {
		goto cl
	}
	il = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	p = il
cm:
	if p == 0 {
		goto av
	}
	in = m.G23
	if p == in {
		goto aw
	}
	io = m.G24
	if p == io {
		goto aw
	}
	ip = m.G5
	if p != ip {
		goto cn
	}
aw:
	iq = m.G23
	eF = base.B2i32(p == iq)
co:
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if eF == 0 {
		goto n
	}
ck:
	ir = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[125])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eJ == 0 {
		goto cp
	}
	it = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	B = it
cq:
	if B != 0 {
		goto cr
	}
	L = 510
b:
	j = L
	k = e
	l = f
	n = h
	goto a
av:
	L = 509
	goto b
ci:
	ez = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ez < 0 {
		goto av
	}
	eA = ez
	goto cj
o:
	ah = bl
	ai = 0
	aj = bm
	ak = b
	al = bn
	am = e
	an = f
	ao = h
	goto d
n:
	if ey == 0 {
		goto cs
	}
	iD = m.G23
	eS = base.B2i32(h == iD)
ct:
	if eS == 0 {
		goto cu
	}
	iE = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[126])))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eU == 0 {
		goto cv
	}
	iG = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	q = iG
cw:
	if q == 0 {
		goto ay
	}
	iI = m.G23
	if q == iI {
		goto az
	}
	iJ = m.G24
	if q == iJ {
		goto az
	}
	iK = m.G5
	if q != iK {
		goto cx
	}
az:
	iL = m.G23
	eW = base.B2i32(q == iL)
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if eW == 0 {
		goto f
	}
cu:
	iM = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[111])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if e0 == 0 {
		goto cz
	}
	iO = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	J = iO
cA:
	if J != 0 {
		goto cB
	}
	L = 512
	goto b
cl:
	im = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	p = im
	goto cm
cn:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eD <= eE {
		eF = eE
		goto co
	}
	bl = eD
	bm = p
	bn = 509
	goto o
cp:
	iu = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	B = iu
	goto cq
cr:
	iv = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[127])))
	iw = m.G5
	if bW == iw {
		goto cC
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	iy = m.G11
	if eK == iy {
		goto aB
	}
	if ix&268435456 == 0 {
		goto aB
	}
cC:
	iz = m.Env.PyNumber_Remainder(m, bW, B)
	a = m.M
	w = iz
cD:
	if w != 0 {
		goto cE
	}
	bl = 0
	bm = B
	bn = 510
	goto o
aB:
	iA = m.Env.PyUnicode_Format(m, bW, B)
	a = m.M
	w = iA
	goto cD
cE:
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto aC
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eN <= bh {
		goto aD
	}
	if bh <= eN>>1 {
		goto aD
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eO + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh + 1
	iB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iB+bh<<2))) = w
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eP {
		goto n
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eQ
	if eQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto n
aD:
	iC = m.Env.PyList_Append(m, b, w)
	a = m.M
	if iC != -1 {
		goto cG
	}
	N = w
	O = b
	P = 510
	Q = e
	R = f
	S = h
	goto e
ay:
	L = 511
	goto b
cs:
	eR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if eR < 0 {
		goto ay
	}
	eS = eR
	goto ct
f:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jf = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[128])))
	if fv <= bj {
		goto aE
	}
	if bj <= fv>>1 {
		goto aE
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + 1
	jg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jg+bj<<2))) = bk
cI:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[129])))
	fx = m.Env.PyUnicode_Join(m, jj, b)
	a = m.M
	if fx == 0 {
		goto cJ
	}
	aX = b
	aY = fx
	aZ = e
	a0 = f
	a1 = h
	goto K
cv:
	iH = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	q = iH
	goto cw
cx:
	eV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= eV {
		eW = eV
		goto cy
	}
	ax = q
	ay = b
	az = 511
	aA = e
	aB = f
	aC = h
	goto i
cz:
	iP = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	J = iP
	goto cA
cB:
	e1 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[112])))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[113])))
	iR = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bX, iR)
	a = m.M
	if aK == 0 {
		goto cK
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e2 {
		Y = aK
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e2 + 1
	Y = aK
aF:
	e5 = 0
	e6 = Fn11460(m, J, Y)
	a = m.M
	if e5 <= e6 {
		goto cL
	}
	ah = J
	ai = e5
	aj = Y
	ak = b
	al = 512
	am = e
	an = f
	ao = h
	goto d
aG:
	N = J
	O = b
	P = 512
	Q = e
	R = f
	S = h
	goto e
cK:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cM
	}
	iS = m.G17
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, e3, iT)
	a = m.M
	if iU == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	e4 = Fn11271(m, bX)
	a = m.M
	if e4 == 0 {
		goto aG
	}
	Y = e4
	goto aF
cL:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aI
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	if e6 != 0 {
		goto aJ
	}
	iV = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[125])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fc == 0 {
		goto cN
	}
	iX = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	K = iX
cO:
	if K != 0 {
		goto cP
	}
	L = 513
	goto b
aJ:
	i3 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[126])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fn == 0 {
		goto cQ
	}
	i5 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	C = i5
cR:
	if C != 0 {
		goto cS
	}
	L = 514
	goto b
cN:
	iY = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	K = iY
	goto cO
cP:
	iZ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[126])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fe == 0 {
		goto cT
	}
	i1 = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, c, fd)
	a = m.M
	Z = i1
cU:
	ff = 513
	if Z != 0 {
		goto cV
	}
	bl = 0
	bm = K
	bn = ff
	goto o
cT:
	i2 = m.Env.PyObject_GetAttr(m, c, fd)
	a = m.M
	Z = i2
	goto cU
cV:
	fg = 0
	fh = Fn11460(m, K, Z)
	a = m.M
	if !(fg <= fh) {
		ah = Z
		ai = fg
		aj = K
		ak = b
		al = ff
		am = e
		an = f
		ao = h
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	fk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	if fh == 0 {
		goto f
	}
	goto aJ
cQ:
	i6 = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	C = i6
	goto cR
cS:
	i7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[130])))
	i8 = m.G5
	if bY == i8 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(fo)+84))
	ja = m.G11
	if fo == ja {
		goto aM
	}
	if i9&268435456 == 0 {
		goto aM
	}
cW:
	jb = m.Env.PyNumber_Remainder(m, bY, C)
	a = m.M
	x = jb
cX:
	if x != 0 {
		goto cY
	}
	N = C
	O = b
	P = 514
	Q = e
	R = f
	S = h
	goto e
aM:
	jc = m.Env.PyUnicode_Format(m, bY, C)
	a = m.M
	x = jc
	goto cX
cY:
	fp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fr <= bi {
		goto aO
	}
	if bi <= fr>>1 {
		goto aO
	}
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fs + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi + 1
	jd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jd+bi<<2))) = x
c0:
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto f
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
aO:
	je = m.Env.PyList_Append(m, b, x)
	a = m.M
	if je != -1 {
		goto c0
	}
	bl = 0
	bm = x
	bn = 514
	goto o
aE:
	jh = m.Env.PyList_Append(m, b, bk)
	a = m.M
	if jh != -1 {
		goto cI
	}
	L = 515
	goto b
cJ:
	L = 516
	goto b
}
func Fn11492(m *base.Module, l0 int32, l1 int32) int32 {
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
	h8 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[131])))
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
	Fn11252(m, qz+33200, d0, qz+2891)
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
	rc = m.G25
	rd = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[132])))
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
	z = Fn11442(m, E, fg, fg)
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
	rk = m.G22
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
	rg = m.G25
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
	sH = m.G23
	if h == sH {
		goto au
	}
	sI = m.G24
	if h == sI {
		goto au
	}
	sJ = m.G5
	if h != sJ {
		goto cv
	}
au:
	sK = m.G23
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
	sr = m.G23
	if u == sr {
		goto aw
	}
	ss = m.G24
	if u == ss {
		goto aw
	}
	st = m.G5
	if u != st {
		goto cD
	}
aw:
	su = m.G23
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
	sw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[112])))
	fu = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[139])))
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
	au = Fn11496(m, o, a3)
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
	f = Fn11494(m, ar, at, jb)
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
	rx = m.G25
	ry = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[136])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[133])))
	ap = Fn11493(m, H, rp, 9)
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
	bD = Fn11442(m, E, 3, iN)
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
	c = Fn11494(m, aW, bB, iz)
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
	bz = Fn11442(m, E, 1, fj)
	a = m.M
	if bz == 0 {
		em = ap
		en = fi
		eo = fj
		ep = 0
		goto z
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[134])))
	bA = Fn11493(m, bz, rr, 5)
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
	aW = Fn11494(m, ap, bA, fk)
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
	bB = Fn11442(m, E, 2, iv)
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
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[135])))
	aq = Fn11493(m, bD, rt, 11)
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
	bE = Fn11442(m, E, 4, iQ)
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
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[134])))
	bF = Fn11493(m, bE, rv, 5)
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
	ar = Fn11494(m, aq, bF, iT)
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
	t = Fn11442(m, E, 5, fm)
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
	rA = m.G25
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
	jg = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[137])))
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
	rL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[112])))
	fq = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[138])))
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
	P = Fn11495(m, aY, aZ)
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
	rN = m.G17
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jk, rO)
	a = m.M
	if rP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	jl = Fn11271(m, fq)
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
	rQ = m.G23
	if P == rQ {
		goto aS
	}
	rR = m.G24
	if P == rR {
		goto aS
	}
	rS = m.G5
	if P != rS {
		goto c6
	}
aS:
	rT = m.G23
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
	cb = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[140])))
	jv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jv <= 1073741823 {
		goto c9
	}
	n = cb
	o = cb
	g = cb
k:
	sb = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[141])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[140])))
	n = sa
	o = cc
	g = a0
	goto k
c8:
	rX = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[142])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[140])))
	jw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(jw <= 1073741823) {
		n = a0
		o = a0
		g = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jw + 1
	rW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[140])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[125])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[126])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[140])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < jL {
		q = fs
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = jL + 1
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[140])))
	q = sh
do:
	si = m.G5
	if l1 != si {
		h = l1
		goto at
	}
	jM = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[112])))
	ft = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[139])))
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
	u = Fn11496(m, n, a1)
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
	sl = m.G17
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
	jP = Fn11271(m, ft)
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
	sy = m.G17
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
	j8 = Fn11271(m, fu)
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
	fw = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[143])))
	kh = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kh {
		I = fw
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kh + 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[143])))
	I = sN
ds:
	ki = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[112])))
	fx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[144])))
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
	km = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[145])))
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
	sQ = m.G17
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, kk, sR)
	a = m.M
	if sS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	kl = Fn11271(m, fx)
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
	tl = m.G28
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
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = tn
	bJ = Fn11261(m, ck, kY, kZ)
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
	fE = Fn11452(m, p, bJ, k6)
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
	sX = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[112])))
	fy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[144])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[147])))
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
	sZ = m.G17
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_GivenExceptionMatches(m, ks, s0)
	a = m.M
	if s1 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	kt = Fn11271(m, fy)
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
	s7 = m.G28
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
	B = Fn11261(m, cj, kD, kE)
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
	s8 = m.G25
	s9 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[148])))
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
	tg = m.G22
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
	tc = m.G25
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
	fF = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[149])))
	lb = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lb {
		fG = fF
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lb + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[149])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[149])))
	le = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < le {
		fI = fH
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = le + 1
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[149])))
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
	tu = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[112])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[150])))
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
	tw = m.G17
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_GivenExceptionMatches(m, lj, tx)
	a = m.M
	if ty == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lk = Fn11271(m, fJ)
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
	tD = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[112])))
	fL = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[151])))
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
	lu = Fn11426(m, aw, a5)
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
	tF = m.G17
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, lr, tG)
	a = m.M
	if tH == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ls = Fn11271(m, fL)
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
	tI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[112])))
	fM = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[152])))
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
	lF = Fn11462(m, b, J)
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
	mI = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[153])))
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
	tK = m.G17
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_GivenExceptionMatches(m, lC, tL)
	a = m.M
	if tM == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	lD = Fn11271(m, fM)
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
	tS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[112])))
	fO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[154])))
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
	lV = Fn11426(m, ax, a6)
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
	tU = m.G17
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, lS, tV)
	a = m.M
	if tW == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	lT = Fn11271(m, fO)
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
	tX = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[112])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[155])))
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
	l8 = Fn11462(m, b, K)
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
	tZ = m.G17
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_GivenExceptionMatches(m, l5, t0)
	a = m.M
	if t1 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	l6 = Fn11271(m, fQ)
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
	t7 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[112])))
	fS = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[156])))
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
	mo = Fn11426(m, ay, a7)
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
	t9 = m.G17
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, ml, ua)
	a = m.M
	if ub == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	mm = Fn11271(m, fS)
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
	uc = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[112])))
	fT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[157])))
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
	mz = Fn11462(m, b, L)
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
	ue = m.G17
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, mw, uf)
	a = m.M
	if ug == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	mx = Fn11271(m, fT)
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
	mM = Fn11462(m, V, d)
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
	mT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[153])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[158])))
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
	m4 = Fn11462(m, W, d)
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
	nb = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[158])))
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
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[159])))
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
	uC = m.G29
	if nl == uC {
		goto e0
	}
	uD = m.G12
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
	uP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[112])))
	f3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[144])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[145])))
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
	vm = Fn11413(m)
	a = m.M
	if vm != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oE
	oH = m.G1
	if a8 != 0 {
		goto e8
	}
	oI = 21592
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oH + oI
	vn = m.G35
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, oH+44210, e+32)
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
	uG = m.G35
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+102482, e)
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
	nu = 21592
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = nt + nu
	uJ = m.G35
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, nt+44210, e+16)
	a = m.M
	cI = ns
	cJ = r
	cK = fZ
	goto l
ff:
	nu = 102944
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
	uO = Fn11412(m, uN, 2)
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
	uR = m.G17
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, nM, uS)
	a = m.M
	if uT == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	nN = Fn11271(m, f3)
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
	uY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[112])))
	f4 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[160])))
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
	u3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[112])))
	f5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[161])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[153])))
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
	u0 = m.G17
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_GivenExceptionMatches(m, nV, u1)
	a = m.M
	if u2 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	nW = Fn11271(m, f4)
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
	u5 = m.G17
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_GivenExceptionMatches(m, nZ, u6)
	a = m.M
	if u7 == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fo:
	n0 = Fn11271(m, f5)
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
	n4 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[162])))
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
	vl = m.G28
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
	cH = Fn11261(m, cG, og, of)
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
	bM = Fn11452(m, cH, s, oz)
	a = m.M
	if bM == 0 {
		f9 = 566
		ga = cH
		goto ab
	}
	oA = Fn11452(m, bM, i, 0)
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
	oI = 102944
	goto e9
}
