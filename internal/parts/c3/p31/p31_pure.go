//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p30"
	"unsafe"
)

func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn415(m, a+53, l0, l1, l2)
	return b
}
func Fn1198(m *base.Module, l0 int32, l1 int32) int32 {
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
	mB = m.G12
	eI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < eI {
		goto bL
	}
	mC = m.G12
	*(*int32)(unsafe.Add(a, uint32(mC))) = eI + 1
bL:
	mD = m.G12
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
	mL = Fn949(m, bo, eS, eT, eU)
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
	Fn956(m, mk+15682, bl, mk+1451)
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
	mG = m.G15
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, eL, mH)
	a = m.M
	if mI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eM = Fn959(m, df)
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
	mO = m.G15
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
	e2 = Fn959(m, di)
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
	aL = Fn949(m, fg, fh, fi, fj)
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
	dn = Fn1089(m, aL, dm, dm)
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
	mT = m.G15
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
	dk = Fn959(m, dj)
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
	bu = Fn949(m, bt, fP, fQ, fR)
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
	u = Fn949(m, bv, f1, f2, f3)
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
	nj = m.G11
	if u == nj {
		goto al
	}
	nk = m.G12
	if u == nk {
		goto al
	}
	nl = m.G5
	if u != nl {
		goto cj
	}
al:
	nm = m.G11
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
	nu = Fn949(m, bx, gr, gs, gt)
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
	nv = m.G21
	if gy == nv {
		goto cp
	}
	nw = m.G20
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
	G = *(*int32)(unsafe.Add(a, uint32(gW+759572+gX<<2)+2976))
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
	s = Fn1139(m, qy, qx+472, qz, aw, qA, qB, qC)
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
	qE = m.G21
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
	m7 = m.G15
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
	fE = Fn959(m, do)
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
	nc = m.G15
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, fI, nd)
	a = m.M
	if ne == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fJ = Fn959(m, dp)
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
	Fn956(m, lv+20764, lu, lv+1451)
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
	g = Fn949(m, b0, ka, kb, kc)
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
	pY = m.G21
	if kh == pY {
		goto cH
	}
	pZ = m.G20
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
	L = Fn946(m, qg)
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
	qk = m.G10
	if qj == qk {
		ae = cS
		goto cL
	}
	kM = Fn1151(m, cS, qi)
	a = m.M
	if kM == 0 {
		goto aN
	}
	ae = kM
cL:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[17])))
	ba = Fn946(m, qm)
	a = m.M
	if ba == 0 {
		eh = a9
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	bb = Fn949(m, ba, b+100, -2147483647, cT)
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
	qq = m.G10
	if qp == qq {
		af = cV
		goto cM
	}
	kP = Fn1151(m, cV, qo)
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
	bc = Fn1098(m, b+96, 4, qt+qu+44, kU<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kU)>>(uint(kX)%32))&kY|(kT<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kT)>>(uint(kX)%32))&kY))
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
	bd = Fn949(m, b6, k8, k7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn926(m, ee)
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
	Fn992(m, bd, cX, cX, cX)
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
	Fn926(m, dX)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	pb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn926(m, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
	pc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn926(m, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	pd = m.G4
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn1096(m, aN, pe)
	a = m.M
	if pf == cG {
		goto cX
	}
	iS = m.G1
	Fn956(m, iS+15682, 789, iS+1451)
	a = m.M
	Fn1097(m, aN, b+152, b+156, b+148)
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
	pn = m.G10
	if pm == pn {
		Y = cH
		goto c1
	}
	iW = Fn1151(m, cH, pl)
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
	bM = Fn1098(m, b+96, 3, pq+47, i0<<25>>31+int32(uint32(i0)>>2)&7)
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
	pr = m.G13
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	bN = Fn949(m, ps, b+92, -2147483647, dZ)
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
	Fn992(m, bN, bO, bO, aW)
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
	Fn926(m, cO)
	a = m.M
	Fn926(m, cP)
	a = m.M
	Fn926(m, av)
	a = m.M
	Fn1099(m, bY, b+132, b+128, b+124)
	a = m.M
	Fn1097(m, bY, b+144, b+140, b+136)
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
	Fn1100(m, a1, pQ, pR, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	pU = *(*int32)(unsafe.Add(a, uint32(a2)))
	pV = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn982(m, a1, pT, pU, pV)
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
	Fn1100(m, aN, aP, aO, aQ)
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
	g5 = 18628
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4 + g5
	nQ = m.G38
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, g4+37992, b+80)
	a = m.M
	goto aD
cl:
	nM = m.G11
	if i == nM {
		goto a8
	}
	nN = m.G12
	if i == nN {
		goto a8
	}
	nO = m.G5
	if i != nO {
		goto dh
	}
a8:
	nP = m.G11
	g6 = base.B2i32(i == nP)
	goto a3
cm:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto di
	}
	np = m.G15
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, gj, nq)
	a = m.M
	if nr == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gk = Fn959(m, du)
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
	nG = Fn1101(m)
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
	nz = m.G38
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+88972, b+48)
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
	gG = 18628
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gF + gG
	nC = m.G38
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, gF+37992, b+64)
	a = m.M
	d = c
	e = dx
	f = aj
	goto a
dq:
	gG = 89434
	goto dr
dm:
	gR = 0
	nH = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	nI = Fn1095(m, nH)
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
	g5 = 89434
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
	nZ = m.G15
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
	dD = Fn959(m, dC)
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
		n4 = Fn960(m, v, al)
		a = m.M
		w = n4
		goto a5
	}
dt:
	n5 = Fn961(m, v, al)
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
	oc = m.G15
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
	dF = Fn959(m, dE)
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
		op = Fn960(m, x, l1)
		a = m.M
		n = op
		goto bf
	}
dy:
	oq = Fn961(m, x, l1)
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
	I = Fn946(m, ow)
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
	y = Fn949(m, an, ct, cu, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	Fn926(m, bF)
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
	oz = m.G11
	if y == oz {
		goto bj
	}
	oA = m.G12
	if y == oA {
		goto bj
	}
	oB = m.G5
	if y != oB {
		goto dC
	}
bj:
	oC = m.G11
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
	h8 = Fn946(m, oE)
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
	oI = m.G10
	if oH == oI {
		z = cv
		goto dF
	}
	h9 = Fn1151(m, cv, oG)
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
	X = Fn947(m, aq, l1)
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
	J = Fn946(m, o8)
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
	dU = Fn949(m, ar, cC, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	Fn926(m, bK)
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
	oQ = m.G10
	if oP == oQ {
		W = cw
		goto dQ
	}
	id = Fn1151(m, cw, oO)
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
	bH = Fn1098(m, b+96, 5, oU+oV+40, ii<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ii)>>(uint(il)%32))&im|(ih<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ih)>>(uint(il)%32))&im))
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
	aT = Fn949(m, bI, iw, iv, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn926(m, dP)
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
	Fn992(m, aT, cz, cz, cz)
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
	pt = m.G46
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = Fn1096(m, aN, pu)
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
	Fn956(m, i8+15682, 789, i8+1451)
	a = m.M
	Fn1097(m, aN, b+148, b+156, b+152)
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
	r = Fn946(m, px)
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
	Fn926(m, bU)
	a = m.M
	Fn926(m, bW)
	a = m.M
	Fn926(m, aa)
	a = m.M
	Fn926(m, aa)
	a = m.M
	Fn926(m, bV)
	a = m.M
	Fn1099(m, bX, b+136, b+140, b+144)
	a = m.M
	Fn1097(m, bX, b+124, b+128, b+132)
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
	pF = m.G10
	if pE == pF {
		A = cK
		goto d3
	}
	jc = Fn1151(m, cK, pD)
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
	pJ = m.G10
	if pI == pJ {
		Z = cL
		goto d4
	}
	jf = Fn1151(m, cL, pH)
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
	bP = Fn1098(m, b+96, 4, pM+pN+43, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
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
	bT = Fn949(m, au, cM, cN, 0)
	a = m.M
	Fn926(m, bS)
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
	Fn992(m, bT, jA, jA, aX)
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
	p9 = Fn1101(m)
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
	kD = 18628
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kC + kD
	qa = m.G38
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, kC+37992, b+32)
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
	p2 = m.G38
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, p1+88972, b)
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
	kp = 18628
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko + kp
	p5 = m.G38
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, ko+37992, b+16)
	a = m.M
	N = d5
	O = ac
	goto c
eh:
	kp = 89434
	goto ei
eb:
	kE = 0
	qd = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	qe = Fn1095(m, qd)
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
	kD = 89434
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
	eg = Fn1089(m, ad, ef, ef)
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
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, eH, b, bH, as, bI, aZ, bJ, a0, bK, a1, bL, eI, eJ, a2, bM int32
	var a3, bN, a4, bO, at, eK, eL, eM, eN, eO, bP, bQ, a5, a6, eP, a7 int32
	var a8, K, L, eQ, eR, eS, eT, bR, eU, B, t, r, eV, bS, eW, bT int32
	var eX, eY, C, bU, bV, bW, eZ, e0, e1, a9, e2, e3, e4, e5, bX, bY int32
	var bZ, b0, e6, ba, b1, e7, e8, e9, b2, fa, b3, fb, fc, e, b4, bb int32
	var fd, fe, u, ff, fg, bc, fh, b5, bd, v, fi, fj, fk, fl, fm, au int32
	var b6, b7, fn, ad, be, b8, bf, b9, ca, cb, cc, ae, cd, bg, bh, bi int32
	var fo, fp, bj, ce, fq, fr, af, cf, fs, ft, ag, cg, av, ch, aw, fu int32
	var bk, ax, fv, fw, fx, ci, y, cj, fy, fz, fA, ck, N, cl, cm, bl int32
	var fB, fC, O, cn, co, cp, cq, cr, cs, ct, fD, fE, bm, cu, cv, c int32
	var ay, fF, bn, D, fG, cw, bo, cx, bp, cy, fH, P, Q, R, fI, cz int32
	var fJ, cA, fK, fL, z, cB, l, cC, cD, cE, fM, fN, S, bq, cF, cG int32
	var cH, fO, fP, fQ, fR, fS, fT, fU, fV, cI, cJ, fW, E, cK, d, cL int32
	var cM, cN, fX, az, fY, fZ, f0, cO, f1, f2, cP, f3, f4, cQ, cR, f5 int32
	var cS, cT, f6, cU, f7, cV, f8, cW, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, aA, gj, cX, gk, cY, cZ, c0, gl, c1, c2, gm, gn, c3, gp int32
	var c4, c5, gq, gr, c6, gs, gt, gu, c7, c8, gv, c9, gw, da, gx, db int32
	var gy, dc, br, dd, gz, gA, de, gB, df, gC, gD, gE, gF, n, aB, ah int32
	var T, gG, aC, dg, dh, di, gH, gI, f, bs, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, g, gJ, bt, dt, gK, gL, du, gM, dv, gN, bu, gO int32
	var gP, aD, dw, gQ, dx, gR, U, dy, dz, dA, gS, gT, dB, dC, dD, dE int32
	var dF, bv, aE, dG, dH, bw, dI, dJ, dK, F, ai, dL, bx, gU, aj, gV int32
	var ak, dM, dN, gW, by, dO, dP, dQ, dR, dS, dT, dU, gX, gY, gZ, g0 int32
	var g1, dV, V, bz, g2, g3, g4, g5, g6, dW, W, dX, G, bA, g7, dY int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, al, X, hk, hl int32
	var am, dZ, d0, an, hm, hn, ao, d1, d2, aF, d3, d4, Y, Z, aG, aa int32
	var d5, d6, ho, hp, hq, hr, hs, ht, ab, d7, d8, h, i, j, k, d9 int32
	var aH, aI, aJ, aK, aL, ea, eb, ec, bB, bC, ed, w, p, q, x, A int32
	var aM, ee, ef, eg, eh, aN, ei, ej, ek, bD, aO, aP, aQ, aR, el, em int32
	var H, I, J, en, eo, s, o, aS, ep, eq, aT, er, es, aU, et, eu int32
	var ap, aV, hu, hv, hw, aW, ev, ew, aX, ex, ey, aY, ez, eA, eB, aq int32
	var ar int32
	var hx, hy, hz, hA, eC, eD int64
	var ac, hB, hC, hD, eE, bE, eF, eG, bF, hE float64
	_, _, _, _ = eM, gh, g1, hw
	bG = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bH = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hy
	if l3 == bG {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto m
	}
	if as == 0 {
		goto M
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 34487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 18628
	eK = m.G13
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, at+88888, b+32)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aY == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eB = m.G1
	Fn2990(m, eB+34474, 93, eB+2285)
	a = m.M
	aq = 0
	ar = b
o:
	m.G0 = ar + 176
	return aq
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV + 34487
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV + 18628
	hu = m.G13
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aV+88888, b+64)
	a = m.M
	goto m
aB:
	ap = L + 2
	goto f
aC:
	ap = L + 3
	goto f
aD:
	ap = l2 + a6
	goto f
p:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	eV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[35])))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bT == r {
		goto aE
	}
	eX = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, t, bS)
	a = m.M
	C = eX
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		goto aG
	}
	ec = 94
aH:
	bB = 0
	bC = ec
P:
	ed = 0
	w = bB
	p = ed
	q = b
	x = ed
	A = bC
c:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+168))
	if aM == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if aN == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	ek = m.G1
	Fn2990(m, ek+34474, A, ek+2285)
	a = m.M
	bD = 0
	if w == bD {
		H = bD
		I = q
		J = x
		goto A
	}
	aO = bD
	aP = w
	aQ = q
	aR = x
aI:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	H = aO
	I = aQ
	J = aR
A:
	if J == 0 {
		s = H
		o = I
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		s = H
		o = I
		goto e
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		s = H
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = H
	o = I
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+120))
	if aS == 0 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+124))
	if aT == 0 {
		goto C
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aU == 0 {
		aq = s
		ar = o
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		aq = s
		ar = o
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		aq = s
		ar = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aq = s
	ar = o
	goto o
Q:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		a8 = l2
		goto aJ
	}
	a5 = b + 120 + l2<<2
	a6 = 0
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eP == 0 {
		goto aD
	}
	a7 = a6 + 1
	if bQ^a7 != 3 {
		a5 = a5 + 4
		a6 = a7
		goto aK
	}
	a8 = l2 + a7
aJ:
	if uint32(l2) < 3 {
		goto p
	}
	K = b + 120 + a8<<2
	L = a8
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if eQ == 0 {
		ap = L
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eR != 0 {
		goto aM
	}
	ap = L + 1
	goto f
ay:
	eN = m.G1
	eO = Fn3045(m, l3, bI, b+96, b+120, l2, as, eN+34487)
	a = m.M
	if eO < 0 {
		goto m
	}
	goto Q
M:
	if l2 != 3 {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto p
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	eI = m.G1
	eJ = Fn3045(m, l3, bI, b+96, b+120, l2, as, eI+34487)
	a = m.M
	if eJ < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto Q
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	goto N
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	goto O
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eS == 0 {
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eT == 0 {
		goto aC
	}
	bR = L + 4
	if bR != 3 {
		K = K + 16
		L = bR
		goto aL
	}
	goto p
aE:
	eY = m.Env.PyObject_GetAttr(m, t, bS)
	a = m.M
	C = eY
	goto aF
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	eZ = m.G5
	if C != eZ {
		goto aT
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36])))
	a9 = m.Env.PyUnicode_Join(m, e1, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 != 0 {
		s = a9
		o = b
		goto e
	}
	bB = bW
	bC = 95
	goto P
aT:
	e2 = m.G11
	if B == e2 {
		goto S
	}
	e3 = m.G12
	if B == e3 {
		goto S
	}
	e4 = m.G5
	if B != e4 {
		goto aU
	}
S:
	e5 = m.G11
	b0 = base.B2i32(B == e5)
aV:
	if b0 != 0 {
		goto aW
	}
	e6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		s = ba
		o = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[37])))
	s = e8
	o = b
	goto e
T:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = aI
	p = aJ
	q = b
	x = aK
	A = aL
	goto c
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d9 == 0 {
		w = h
		p = i
		q = b
		x = j
		A = k
		goto c
	}
	aH = d9
	aI = h
	aJ = i
	aK = j
	aL = k
	goto T
aU:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bX <= bY {
		b0 = bY
		goto aV
	}
	bZ = 0
	h = bZ
	i = bX
	j = bZ
	k = 96
	goto a
aW:
	e9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[35])))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b3 == 0 {
		goto aX
	}
	fb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	e = fb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e != 0 {
		goto aZ
	}
	ec = 98
	goto aH
aX:
	fc = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	e = fc
	goto aY
aZ:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if fd&1 == b4 {
		c = e
		goto U
	}
	fe = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[38])))
	ff = m.G5
	if u == ff {
		goto V
	}
	if e == u {
		goto d
	}
	fg = m.G27
	if bb != fg {
		goto a0
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(bc) {
		goto a1
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_lt(ac, base.F64_convert_i32_s(fh*(1-bc&3))) != 0 {
		goto g
	}
d:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[39])))
	bm = m.Env.PyNumber_InPlaceMultiply(m, e, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto a2
	}
	bB = e
	bC = 104
	goto P
U:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bn = fF
a3:
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	if D == 0 {
		goto a4
	}
	fG = m.G5
	if D != fG {
		goto a5
	}
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cw != 0 {
		bn = cw
		goto a3
	}
	bo = 0
	P = bo
	Q = bo
	R = bo
a6:
	fI = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[40])))
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cA == 0 {
		goto a7
	}
	fK = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, t, cz)
	a = m.M
	z = fK
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	cB = 0
	if z == cB {
		V = cB
		goto h
	}
	l = Fn3075(m, z, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l != 0 {
		goto a9
	}
	V = z
h:
	Fn2973(m, V)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2973(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2973(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	g4 = m.G13
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = Fn3077(m, ay, g5)
	a = m.M
	if g6 != 0 {
		goto ba
	}
	d7 = 106
bb:
	Fn3055(m, ay, R, P, Q)
	a = m.M
	d8 = 0
	h = c
	i = d8
	j = d8
	k = d7
	goto a
W:
	h = e
	i = ct
	j = 0
	k = 100
	goto a
g:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	fu = m.G1
	bk = 102
	ax = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ax != 0 {
		goto bc
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
X:
	if ch == 0 {
		goto d
	}
	goto g
q:
	ch = int32(uint32(av) >> 31)
	goto X
D:
	if ag == 0 {
		goto d
	}
	if ad&2 != 0 {
		goto bd
	}
	cg = ag
be:
	av = cg
	goto q
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = fs - ft
	goto D
r:
	cf = 0
	if af < cf {
		ct = cf
		goto W
	}
	ch = af
	goto X
V:
	fq = m.Env.PyObject_RichCompare(m, e, u, int32(0))
	a = m.M
	fr = Fn3070(m, fq)
	a = m.M
	af = fr
	goto r
a0:
	fn = m.G26
	if bb != fn {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ad != be {
		goto bg
	}
	ae = int32(uint32(ad) >> 3)
bh:
	if ae == 0 {
		goto d
	}
	if ae == 1 {
		goto bf
	}
	cd = ae<<2 + 8
	bg = ae
	bh = e + cd
	bi = u + cd
bi:
	fo = *(*int32)(unsafe.Add(a, uint32(bh)))
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = fo - fp
	if uint32(bg) < 2 {
		ag = bj
		goto D
	}
	ce = -4
	if bj == 0 {
		bg = bg + -1
		bh = bh + ce
		bi = bi + ce
		goto bi
	}
	ag = bj
	goto D
a1:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(ac, float64(0)) == 0 {
		goto d
	}
	goto g
bj:
	b5 = bc & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(b5) {
		goto d
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto g
	}
bl:
	bd = 0
	v = m.Env.PyObject_RichCompare(m, e, u, bd)
	a = m.M
	if v == bd {
		ct = bd
		goto W
	}
	fi = m.G11
	if v == fi {
		goto Y
	}
	fj = m.G12
	if v == fj {
		goto Y
	}
	fk = m.G5
	if v != fk {
		goto bm
	}
Y:
	fl = m.G11
	au = base.B2i32(v == fl)
bn:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		af = au
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		af = au
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	af = au
	goto r
bk:
	if b5 == 0 {
		goto g
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bl
bm:
	fm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fm
	goto bn
bg:
	b8 = 3
	bf = ad & b8
	b9 = be & b8
	if !(uint32(bf) <= uint32(b9)) {
		av = -1
		goto q
	}
	if !(uint32(b9) <= uint32(bf)) {
		av = 1
		goto q
	}
	ca = 3
	cb = int32(uint32(ad) >> (uint(ca) % 32))
	cc = (cb - int32(uint32(be)>>(uint(ca)%32))) * (1 - bf)
	if cc != 0 {
		av = cc
		goto q
	}
	ae = cb
	goto bh
bd:
	cg = 0 - ag
	goto be
bc:
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[41])))
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G10
	if fw == fx {
		y = ax
		goto Z
	}
	ci = Fn3072(m, ax, fv)
	a = m.M
	if ci != 0 {
		y = ci
		goto Z
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
Z:
	cj = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+16))
	N = Fn3073(m, b+96, 3, fA+41, ck<<25>>31+int32(uint32(ck)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	if N == 0 {
		h = e
		i = y
		j = aw
		k = bk
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	fB = m.G38
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	O = Fn2989(m, fC, b+136, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if O == 0 {
		h = e
		i = bl
		j = 0
		k = 101
		goto a
	}
	cp = 0
	Fn3074(m, O, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	w = e
	p = cs
	q = b
	x = cp
	A = 101
	goto c
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c = bm
	goto U
a5:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
bo:
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cy + 1
bp:
	fH = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	P = D
	Q = fH
	R = bp
	goto a6
a7:
	fL = m.Env.PyObject_GetAttr(m, t, cz)
	a = m.M
	z = fL
	goto a8
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fM = m.G26
	fN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[44])))
	if cE != fM {
		goto bq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bq&1 == 0 {
		goto br
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cF + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	d = S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G27
	if cN != fX {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G27
	if az != fY {
		goto bv
	}
	hC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(hC, hD))
	a = m.M
	n = fZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if n == 0 {
		V = d
		goto h
	}
	aC = d
	dg = n
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[45])))
	f = m.Env.PyNumber_Add(m, gI, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	if f != 0 {
		goto bx
	}
	V = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	cK = 0
	if E == cK {
		V = cK
		goto h
	}
	d = E
	goto bt
by:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bz
	}
	cJ = cI
bA:
	fW = m.Env.PyLong_FromLong(m, cJ+1)
	a = m.M
	E = fW
	goto i
bq:
	fT = m.G27
	if cE != fT {
		goto bB
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fU = m.Env.PyFloat_FromDouble(m, base.F64_add(hB, float64(1)))
	a = m.M
	E = fU
	goto i
br:
	cG = bq & 2
	cH = int32(uint32(bq) >> 3)
	if cH == 1 {
		goto by
	}
	if cH != 2 {
		goto bC
	}
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hA = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eC = hz<<30 | hA
	if cG != 0 {
		goto bD
	}
	eD = eC
bE:
	fO = m.Env.PyLong_FromLongLong(m, eD+1)
	a = m.M
	E = fO
	goto i
bC:
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l, S)
	a = m.M
	E = fS
	goto i
bD:
	eD = 0 - eC
	goto bE
bB:
	fV = m.Env.PyNumber_Add(m, l, S)
	a = m.M
	E = fV
	goto i
bz:
	cJ = 0 - cI
	goto bA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	gG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aC = gG
	dg = T
	goto bw
s:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
	T = ah
	goto j
bF:
	gF = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, eF))
	a = m.M
	n = gF
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	V = d
	goto h
bu:
	gi = m.G26
	if cN != gi {
		goto bG
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = m.G26
	if aA != gj {
		goto bH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cX) {
		goto bI
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gk * (1 - cX&3)
	if cY != 0 {
		goto bJ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cZ < 1073741824 {
		aB = cZ
		ah = d
		goto s
	}
	T = d
	goto j
bv:
	f0 = m.G26
	if az != f0 {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cO) {
		goto bL
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = base.F64_convert_i32_s(f1 * (1 - cO&3))
ah:
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(eF, float64(0)) != 0 {
		goto bF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cP {
		T = d
		goto j
	}
	aB = cP
	ah = d
	goto s
bK:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if f3&1 == 0 {
		goto E
	}
	f4 = m.G27
	cQ = *(*int32)(unsafe.Add(a, uint32(f4)+48))
	if cQ == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR == 0 {
		goto E
	}
	f5 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = f5
	goto b
bL:
	eE = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto ah
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto k
	}
	bE = float64(-1)
	goto ah
E:
	cS = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if cS == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if cT == 0 {
		goto t
	}
	f6 = m.G43
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if f6 != cU {
		n = cU
		goto b
	}
	f7 = m.G43
	cV = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cV {
		goto t
	}
	f8 = m.G43
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cW
	if cW != 0 {
		goto t
	}
	f9 = m.G43
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 42
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+89279, b+16)
	a = m.M
	goto k
ai:
	gE = m.G1
	Fn3076(m, d, c, gE+88804)
	a = m.M
	goto k
bG:
	gD = m.Env.PyNumber_Multiply(m, d, c)
	a = m.M
	n = gD
	goto b
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	if c7 == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if c8 == 0 {
		goto u
	}
	gv = m.G43
	c9 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gv != c9 {
		n = c9
		goto b
	}
	gw = m.G43
	da = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < da {
		goto u
	}
	gx = m.G43
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = db
	if db != 0 {
		goto u
	}
	gy = m.G43
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
u:
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if dc == 0 {
		goto ai
	}
	br = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if br == 0 {
		goto ai
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dd) {
		goto bM
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gA = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, gz*(1-dd&3))
	a = m.M
	n = gA
	goto b
bH:
	gr = m.G27
	if aA != gr {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c6) {
		goto bN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = base.F64_convert_i32_s(gs * (1 - c6&3))
aj:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gu = m.Env.PyFloat_FromDouble(m, base.F64_mul(bF, hE))
	a = m.M
	n = gu
	goto b
ak:
	gp = m.G26
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if c4 == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c5 == 0 {
		goto F
	}
	gq = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = gq
	goto b
bI:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gn&1 == 0 {
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		T = c
		goto j
	}
	aB = c3
	ah = c
	goto s
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c0) {
		goto ak
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = gl * (1 - c0&3)
	if c1 != 0 {
		goto bO
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c2 {
		T = c
		goto j
	}
	aB = c2
	ah = c
	goto s
bO:
	gm = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)*base.I64_extend_i32_s(cY))
	a = m.M
	n = gm
	goto b
bN:
	eG = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eG, float64(-1)) != 0 {
		bF = eG
		goto aj
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto k
	}
	bF = float64(-1)
	goto aj
bM:
	de = m.Env.PyLong_AsSsize_t(m, d)
	a = m.M
	if de != -1 {
		df = de
		goto bP
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto k
	}
	df = -1
bP:
	gC = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	n = gC
	goto b
bx:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
al:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	if R == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if Q == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bQ:
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		h = c
		i = 0
		j = f
		k = 111
		goto a
	}
	gJ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[37])))
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dt {
		du = bt
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt + 1
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[37])))
	du = gL
bR:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gM))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	dv = 0
	gN = m.Env.PyList_Extend(m, g, B)
	a = m.M
	if !(dv <= gN) {
		aH = g
		aI = c
		aJ = dv
		aK = f
		aL = 111
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gP = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[37])))
	if gO <= bu {
		goto bS
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bu + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+bu<<2))) = aD
bU:
	U = m.Env.PyList_AsTuple(m, g)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	dA = 111
	if U != 0 {
		goto bV
	}
	w = c
	p = 0
	q = b
	x = f
	A = dA
	goto c
bS:
	dx = 0
	gR = m.Env.PyList_Append(m, g, aD)
	a = m.M
	if dx <= gR {
		goto bU
	}
	h = c
	i = dx
	j = f
	k = 111
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	dB = m.Env.PyObject_VectorcallMethod(m, gT, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if dB == bv {
		w = c
		p = bv
		q = b
		x = f
		A = dA
		goto c
	}
	aE = 111
	dG = 0
	dH = m.Env.PyObject_Size(m, c)
	a = m.M
	switch dH + 1 {
	case 0:
		h = c
		i = dG
		j = f
		k = aE
		goto a
	case 1:
		goto bW
	default:
	}
	bw = m.Env.PyLong_FromSsize_t(m, 0-dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	if bw != 0 {
		F = bw
		goto J
	}
	h = c
	i = 0
	j = f
	k = aE
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	if bx == 0 {
		goto ap
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if gU == 0 {
		goto ap
	}
	aj = m.Env.PyLong_FromSsize_t(m, int32(1))
	a = m.M
	if aj == 0 {
		goto K
	}
	gV = m.G5
	ak = m.Env.PySlice_New(m, aj, F, gV)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	if ak == 0 {
		goto K
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, ai, ak)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	if by == 0 {
		h = c
		i = dG
		j = f
		k = aE
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dU
	aO = by
	aP = c
	aQ = b
	aR = f
	goto aI
bW:
	dI = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		F = dI
		goto J
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	F = dK
	goto J
K:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	h = c
	i = dV
	j = f
	k = aE
	goto a
ap:
	gX = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G13
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+52105, b)
	a = m.M
	goto K
ba:
	dW = m.G1
	Fn2990(m, dW+34474, 106, dW+2285)
	a = m.M
	Fn3054(m, ay, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dX + 1
bX:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = m.G10
	if bA != g7 {
		goto bY
	}
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		X = G
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dY + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = g8
L:
	if al != 0 {
		X = al
		goto au
	}
	Y = 0
	Z = 109
l:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	Fn2973(m, Y)
	a = m.M
	Fn3056(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn3054(m, aG, b+160, b+156, b+152)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3055(m, aG, ho, hp, hq)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3057(m, aG, hr, hs, ht)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	d7 = Z
	goto bb
au:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[47])))
	am = m.Env.PyUnicode_Concat(m, hl, X)
	a = m.M
	if am != 0 {
		goto bZ
	}
	Y = X
	Z = 109
	goto l
bY:
	g9 = m.G26
	if bA == g9 {
		ha = m.G26
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hc
		goto L
	}
	hd = m.G27
	if bA == hd {
		he = m.G27
		hf = *(*int32)(unsafe.Add(a, uint32(he)+44))
		hg = m.T0[hf].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hg
		goto L
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[41])))
	hj = m.Env.PyObject_Format(m, G, hi)
	a = m.M
	al = hj
	goto L
bZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	hm = m.G13
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ao = Fn2989(m, hn, b+100, -2147483647)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	aF = 108
	if ao == 0 {
		Y = an
		Z = aF
		goto l
	}
	Fn3074(m, ao, W)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		Y = an
		Z = aF
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d4
	if d4 != 0 {
		Y = an
		Z = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = an
	Z = aF
	goto l
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, kY, b, d6, kZ, k0, d7, k, d8, k1, k2, d9, be, ea, eb, ec int32
	var ed, ee, cN, k3, k4, l, ef, eg, eh, aB, ah, k5, cO, W, k6, ei int32
	var bf, ej, bL, ek, k7, aC, P, K, el, em, k8, k9, n, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, bM, la, cP, ai, lb, ex, cQ, X, cR int32
	var ey, aD, ez, aE, eA, g, Q, eB, lc, cS, ld, bg, eC, eD, le, lf int32
	var lg, eE, R, lh, eF, li, eG, lj, lk, o, eH, eI, ll, cT, aj, lm int32
	var ln, lo, bh, cU, cV, eJ, eK, cW, cX, eL, cY, lp, cZ, eM, lq, eN int32
	var c0, eO, c1, c2, eP, eQ, c3, eR, lr, E, bN, ls, lt, bi, eS, eT int32
	var eU, lu, lv, bO, eV, eW, eX, eY, eZ, e0, bj, e1, aF, e2, e3, lw int32
	var lx, c4, c5, e4, e5, e6, e7, e8, bk, aG, e9, bl, fa, fb, fc, fd int32
	var fe, ff, bm, fg, S, bP, ly, fh, fi, c6, fj, bn, fk, c7, fl, c8 int32
	var fm, lz, aH, fn, fo, lA, c9, lB, bo, fp, fq, lC, lD, lE, da, ak int32
	var lF, fr, lG, fs, lH, lI, L, ft, fu, fv, lJ, lK, aI, aJ, fw, fx int32
	var db, fy, fz, bQ, bR, al, Y, Z, fA, fB, fC, fD, lL, fE, lM, fF int32
	var lN, lO, e, fG, fH, dc, bS, fI, fJ, fK, bT, fL, fM, fN, fO, fP int32
	var lP, lQ, lR, lS, fQ, fR, fS, lT, dd, fT, lU, lV, lW, lX, lY, fU int32
	var lZ, fV, fW, fX, fY, fZ, f0, de, bU, aK, df, dg, f1, bV, bW, f2 int32
	var f3, dh, bX, f4, l6, bY, di, f5, f6, dj, H, dk, f7, bp, f8, dl int32
	var l7, l8, f, f9, ga, bq, gb, l9, gc, gd, ma, mb, mc, ge, md, gf int32
	var dm, dn, me, mf, mg, mh, aL, gg, gh, gi, gj, br, mi, mj, mk, gk int32
	var bZ, ml, mm, do, gl, b0, mn, mo, dp, p, gm, mp, gn, mq, gp, mr int32
	var ms, am, mt, mu, b1, bs, gq, gr, gs, dq, gt, gu, mv, dr, gv, mw int32
	var mx, ds, my, gw, mz, gx, mA, mB, c, gy, gz, mC, mD, gA, dt, gB int32
	var gC, gD, gE, gF, h, i, j, d, gG, gH, gI, mE, mF, aM, aN, gJ int32
	var gK, du, gL, gM, b2, an, aa, b3, N, gN, gO, gP, gQ, gR, gS, mG int32
	var mH, mI, mJ, gT, gU, gV, gW, b4, mK, mL, mM, mN, aO, gX, gY, gZ int32
	var g0, g1, g2, ab, g3, aP, g4, g5, mO, g6, g7, g8, g9, dv, b5, ha int32
	var F, hb, hc, bt, hd, he, mP, mQ, hf, hg, T, ac, mR, dw, ao, mS int32
	var hh, dx, hi, dy, hj, mT, hk, hl, mU, mV, aQ, aR, hm, hn, dz, ho int32
	var hp, b6, ad, ap, b7, s, hq, hr, hs, ht, hu, hv, hw, mW, hx, hy int32
	var mX, mY, mZ, m0, hz, dA, b8, hA, hB, dB, hC, m1, aq, ae, m2, hD int32
	var m3, m4, m5, m6, m7, dC, hE, dD, hF, m8, hG, dE, hH, m9, na, dF int32
	var hI, hJ, hK, hL, nb, nc, bu, bv, hM, hN, dG, hO, hP, ar, b9, bw int32
	var ca, hQ, hR, hS, nd, bx, hT, hU, dH, hV, hW, dI, hX, hY, hZ, cb int32
	var h0, h1, h2, cc, ne, h3, cd, ce, h4, h5, h6, h7, h8, h9, nf, ng int32
	var nh, ia, as, ib, ni, nj, ic, id, ie, nk, nl, dJ, dK, ig, ih, ii int32
	var ij, by, ik, dL, il, aS, im, in, io, ip, iq, nm, cf, cg, ir, nn int32
	var is, it, no, np, nq, nr, ns, nt, aT, dM, ch, iu, iv, dN, iw, ix int32
	var iy, ci, iz, iA, iB, cj, iC, iD, iE, ck, iF, iG, at, au, av, nu int32
	var nv, nw, iH, cl, nx, cm, cn, iI, iJ, iK, iL, iM, iN, bz, bA, iO int32
	var dO, iP, ny, nz, iQ, nA, nB, nC, iR, dP, nD, nE, bB, iS, iT, nF int32
	var G, I, O, J, af, bC, nG, nH, nI, nJ, iU, nK, nL, iV, nM, nN int32
	var nO, iW, nP, nQ, iX, bD, dQ, nR, nS, nT, nU, aU, nV, nW, iY, iZ int32
	var nX, nY, nZ, n0, n1, n2, aw, co, cp, i0, i1, i2, dR, i3, i4, i5 int32
	var bE, i6, bF, cq, i7, i8, i9, cr, ja, jb, jc, cs, jd, je, dS, jf int32
	var n3, ct, ax, ag, n4, jg, n5, n6, n7, n8, n9, dT, jh, dU, ji, oa int32
	var jj, dV, jk, ob, oc, dW, jl, aV, jm, jn, od, oe, dX, dY, jo, jp int32
	var jq, jr, bG, aW, js, jt, bH, ju, jv, jw, jx, jy, jz, bI, jA, U int32
	var cu, of, jB, jC, dZ, jD, bJ, jE, d0, jF, aX, aY, d1, jG, jH, jI int32
	var cv, jJ, jK, jL, jM, jN, jO, aZ, cw, cx, og, oh, cy, jP, jQ, jR int32
	var jS, jT, jU, a0, bK, jV, cz, oi, cA, cB, jW, jX, jY, jZ, j0, j1 int32
	var j2, ay, j3, a1, d2, a2, j4, j5, j6, cC, j7, j8, j9, ka, kb, kc int32
	var a3, cD, cE, oj, ok, cF, kd, ke, kf, kg, kh, ki, az, cG, cH, kj int32
	var cI, kk, kl, km, kn, ko, kp, kq, aA, d3, d4, V, t, u, q, v int32
	var w, x, y, z, A, B, C, D, cJ, kr, ks, cK, kt, ku, cL, kv int32
	var kw, kx, ky, cM, kz, kA, kB, a4, a5, d5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, kW, kX int32
	var ol, om float64
	_, _, _ = lv, oh, ok
	r = 0
	kY = m.G0
	b = kY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	d6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d6 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d6 + 1
bX:
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[48])))
	d7 = 0
	k = Fn3890(m, k0, d7, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k != 0 {
		goto bY
	}
	d3 = r
	d4 = 357
aQ:
	V = 0
	t = V
	u = l4
	q = d3
	v = V
	w = d4
	x = V
	y = V
	z = V
	A = V
	B = V
	C = V
	D = V
a:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ == 0 {
		goto p
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kr {
		goto p
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ks
	if ks != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
p:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cK == 0 {
		goto q
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kt {
		goto q
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ku
	if ku != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cL == 0 {
		goto r
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kv {
		goto r
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kw
	if kw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kx {
		goto s
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ky
	if ky != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cM == 0 {
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kz {
		goto t
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kA
	if kA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
t:
	kB = m.G1
	Fn3895(m, kB+502, w, kB+820)
	a = m.M
	a4 = t
	a5 = u
	d5 = 0
	a6 = v
	a7 = x
	a8 = y
	a9 = z
	ba = A
	bb = B
	bc = C
	bd = D
aR:
	if k == 0 {
		goto u
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kC {
		goto u
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kD
	if kD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if a8 == 0 {
		goto v
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kE {
		goto v
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kF
	if kF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	if a7 == 0 {
		goto w
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kG {
		goto w
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kH
	if kH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
w:
	if bc == 0 {
		goto x
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kI {
		goto x
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kJ
	if kJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	if a6 == 0 {
		goto y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kK {
		goto y
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kL
	if kL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	if a9 == 0 {
		goto z
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kM {
		goto z
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kN
	if kN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kO {
		goto A
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kP
	if kP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto B
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if a4 == 0 {
		goto C
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kS {
		goto C
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kT
	if kT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
C:
	if ba == 0 {
		goto D
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kU {
		goto D
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kV
	if kV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kW {
		goto E
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kX
	if kX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	m.G0 = b + 80
	return d5
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	d9 = 0
	be = m.Env.PyObject_VectorcallMethod(m, k2, b, int32(-2147483644), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto aS
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	if eb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if be == 0 {
		d3 = d9
		d4 = 359
		goto aQ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ec {
		goto aT
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ed
	if ed != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee + 1
b0:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = m.Env.PyObject_VectorcallMethod(m, k4, b, int32(-2147483647), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto aU
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg
	if eg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if l == 0 {
		d3 = cN
		d4 = 360
		goto aQ
	}
	eh = 4
	aB = b + eh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cO = k5
b1:
	W = *(*int32)(unsafe.Add(a, uint32(cO)))
	if W == 0 {
		goto b2
	}
	k6 = m.G5
	if W != k6 {
		goto b3
	}
b2:
	ei = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if ei != 0 {
		cO = ei
		goto b1
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	aC = bf
	P = bf
	K = bf
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	el = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = el + 1
b5:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	n = m.Env.PyObject_VectorcallMethod(m, k9, b, int32(-2147483647), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < en {
		goto aV
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = eo
	if eo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
aV:
	if n == 0 {
		goto b6
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	if P == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	if aC == es {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	cP = la
b7:
	ai = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ai == 0 {
		goto b8
	}
	lb = m.G5
	if ai != lb {
		goto b9
	}
b8:
	ex = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if ex != 0 {
		cP = ex
		goto b7
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	aH = cQ
ca:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	fo = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[51])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[52])))
	lB = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lA, c9, lB)
	a = m.M
	if bo == fn {
		goto cb
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fp {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fp + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	ak = bo
cd:
	lF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[53])))
	lG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fs == 0 {
		goto ce
	}
	lH = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ak, fr)
	a = m.M
	L = lH
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if L == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ft {
		goto aW
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu
	if fu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lK = m.G28
	if lJ == lK {
		goto cg
	}
	bQ = -2147483647
	bR = aB
	al = L
	Y = fv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Fn3901(m, al, bR, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if Y == 0 {
		goto J
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fC {
		goto aX
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fD
	if fD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	if Z == 0 {
		goto e
	}
	lL = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[54])))
	lM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fF == 0 {
		goto ch
	}
	lN = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, Z, fE)
	a = m.M
	e = lN
ci:
	if e == 0 {
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS == dc {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
K:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == fK {
		goto L
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
L:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fN
	if aH == fN {
		goto M
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		goto M
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	if fP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lP = m.G11
	if e == lP {
		goto aZ
	}
	lQ = m.G12
	if e == lQ {
		goto aZ
	}
	lR = m.G5
	if e != lR {
		goto cj
	}
aZ:
	lS = m.G11
	fS = base.B2i32(e == lS)
ck:
	if fS != 0 {
		goto cl
	}
	lT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[55])))
	fT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fT {
		i6 = dd
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fT + 1
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[55])))
	i6 = lV
cm:
	bF = 0
	a4 = bF
	a5 = l4
	d5 = i6
	a6 = bF
	a7 = n
	a8 = l
	a9 = bF
	ba = 0
	bb = bF
	bc = e
	bd = bF
	goto aR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ej + 1
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	ek = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ek + 1
co:
	k7 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aC = W
	P = bL
	K = k7
	goto b4
f:
	kj = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = aC
	if cI == 0 {
		goto N
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kk {
		goto N
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kl
	if kl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
N:
	if P == 0 {
		goto O
	}
	km = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < km {
		goto O
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kn
	if kn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	ko = 0
	if K == ko {
		goto P
	}
	kp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kp {
		goto P
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kq
	if kq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	aA = 0
	t = aA
	u = l4
	q = cG
	v = aA
	w = cH
	x = aA
	y = l
	z = aA
	A = ko
	B = aA
	C = aA
	D = aA
	goto a
a0:
	cG = 0
	cH = 363
	goto f
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	Fn3896(m, bm, b+48, b+44, b+40)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j4 {
		goto a2
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j5
	if j5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a2:
	j6 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = d2
	if cC == 0 {
		goto Q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j7 {
		goto Q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j8
	if j8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Q:
	if a2 == 0 {
		goto R
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j9 {
		goto R
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ka
	if ka != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	if a1 == 0 {
		goto S
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kb {
		goto S
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kc
	if kc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cE == 0 {
		goto a3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	if oj == a3 {
		goto a3
	}
	ok = m.Env.PyException_SetTraceback(m, cE, a3)
	a = m.M
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = cE
	if cF == 0 {
		goto T
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kd {
		goto T
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ke
	if ke != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	if cD == 0 {
		goto U
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kf {
		goto U
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kg
	if kg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
U:
	if a3 == 0 {
		goto V
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kh {
		goto V
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ki
	if ki != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
V:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	cG = az
	cH = 364
	goto f
g:
	j3 = 0
	a1 = j3
	d2 = bP
	a2 = j3
	goto a1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	fl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fl {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl + 1
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	fm = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fm + 1
cq:
	lz = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aH = lz
	goto ca
b6:
	X = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	if X != 0 {
		goto cr
	}
	ey = 0
	g = ey
	Q = ey
W:
	eB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	cS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[56])))
	ld = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cS, ld)
	a = m.M
	if bg == 0 {
		goto cs
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eC {
		R = bg
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eC + 1
	R = bg
a4:
	lh = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[57])))
	li = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if eG == 0 {
		goto ct
	}
	lj = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, R, eF)
	a = m.M
	o = lj
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	if o != 0 {
		goto cv
	}
	cG = R
	cH = 363
	goto f
cr:
	aD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez + 1
cw:
	aE = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aE == 0 {
		g = aD
		Q = 0
		goto W
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eA {
		g = aD
		Q = aE
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA + 1
	g = aD
	Q = aE
	goto W
cs:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cx
	}
	le = m.G15
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, eD, lf)
	a = m.M
	if lg == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eE = Fn3919(m, cS)
	a = m.M
	if eE == 0 {
		goto a0
	}
	R = eE
	goto a4
ct:
	lk = m.Env.PyObject_GetAttr(m, R, eF)
	a = m.M
	o = lk
	goto cu
cv:
	eH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eH {
		goto a5
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eI
	if eI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	ll = m.G4
	cT = 0
	if g == o {
		bi = cT
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ll)))
	if g == aj {
		bi = cT
		goto h
	}
	lm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+84))
	if -1 < ln {
		goto a6
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lo&64 == 0 {
		goto a6
	}
	if aj == 0 {
		goto cy
	}
	bh = 1
	if g == aj {
		E = bh
		goto b
	}
	if g == o {
		E = bh
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cU != 0 {
		goto cz
	}
	cV = g
cA:
	if cV == 0 {
		goto cB
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if eJ != aj {
		cV = eJ
		goto cA
	}
	E = bh
b:
	bN = E
X:
	bi = base.B2i32(bN == 0)
h:
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto a7
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eU
	if X == eU {
		goto a8
	}
	lu = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if lu == Q {
		goto a8
	}
	lv = m.Env.PyException_SetTraceback(m, X, Q)
	a = m.M
a8:
	bO = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = X
	if bO == 0 {
		goto Y
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eV {
		goto Y
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eW
	if eW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	if g == 0 {
		goto Z
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto Z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if Q == 0 {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	if bi == bj {
		goto cC
	}
	cG = bj
	cH = 362
	goto f
a6:
	ls = m.Env.PyErr_GivenExceptionMatches(m, g, aj)
	a = m.M
	if ls != 0 {
		bi = cT
		goto h
	}
	lt = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	bi = base.B2i32(lt == 0)
	goto h
cy:
	eN = 1
	if g == o {
		E = eN
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if c0 == 0 {
		goto cD
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if 1 <= eO {
		goto cE
	}
	bN = 0
	goto X
cB:
	lp = m.G18
	if aj == lp {
		E = bh
		goto b
	}
	cZ = g
cF:
	if cZ == 0 {
		goto cG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if eM != o {
		cZ = eM
		goto cF
	}
	E = bh
	goto b
cz:
	eK = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if !(1 <= eK) {
		bN = 0
		goto X
	}
	cW = cU + 16
	cX = eK + -1
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = base.B2i32(eL == aj) | base.B2i32(eL == o)
	if cY != 0 {
		E = cY
		goto b
	}
	if cX != 0 {
		cW = cW + 4
		cX = cX + -1
		goto cH
	}
	E = cY
	goto b
cG:
	lq = m.G18
	bN = base.B2i32(o == lq)
	goto X
cD:
	c3 = g
cI:
	if c3 == 0 {
		goto cJ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if eR != o {
		c3 = eR
		goto cI
	}
	E = eN
	goto b
cE:
	c1 = c0 + 16
	c2 = eO + -1
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(c1)))
	eQ = base.B2i32(eP == o)
	if eP == o {
		E = eQ
		goto b
	}
	if c2 != 0 {
		c1 = c1 + 4
		c2 = c2 + -1
		goto cK
	}
	E = eQ
	goto b
cJ:
	lr = m.G18
	E = base.B2i32(o == lr)
	goto b
cC:
	e1 = m.G1
	Fn3895(m, e1+502, 362, e1+820)
	a = m.M
	Fn3896(m, ah, b+56, b+68, b+76)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2 + 1
cL:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e3 + 1
cM:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lx = m.G28
	if lw == lx {
		goto cN
	}
	e8 = -2147483647
	bk = l2
	aG = 0
	e9 = aB
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bl = Fn3901(m, bk, e9, e8)
	a = m.M
	if aG == 0 {
		goto ab
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fa {
		goto ab
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fb
	if fb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto a9
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a9:
	if bl == 0 {
		goto ac
	}
	Fn3994(m, bl, 0)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ff
	if ff != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	S = *(*int32)(unsafe.Add(a, uint32(fg)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(fg))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	if S == bP {
		goto cP
	}
	ly = m.G5
	if S != ly {
		goto cQ
	}
cP:
	if S == 0 {
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto g
cN:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < e4 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = e4 + 1
cR:
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = e5 + 1
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e6 {
		goto ba
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e7
	if e7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ba:
	e8 = 2
	bk = c4
	aG = c5
	e9 = b
	goto cO
cQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fj {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fj + 1
cT:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bn != 0 {
		goto cU
	}
	c7 = 0
bb:
	a1 = c7
	d2 = S
	a2 = c6
	goto a1
cU:
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		c7 = bn
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk + 1
	c7 = bn
	goto bb
e:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cq == 0 {
		goto ad
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i7 {
		goto ad
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i8
	if i8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ad:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i9
	cr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cr == i9 {
		goto ae
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ja {
		goto ae
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jb
	if jb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ae:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jc
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == jc {
		goto af
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jd {
		goto af
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = je
	if je != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	jf = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	n3 = m.G54
	ct = 366
	if jf == dS {
		bK = ct
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n3)))
	if ax == ag {
		goto ag
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(n4)+84))
	if jg&67108864 == 0 {
		goto cV
	}
	n5 = Fn3917(m, ax, ag)
	a = m.M
	dW = n5
bc:
	if dW == 0 {
		bK = ct
		goto i
	}
ag:
	jl = m.G1
	Fn3895(m, jl+502, 366, jl+820)
	a = m.M
	Fn3896(m, bM, b+52, b+76, b+68)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jm + 1
cW:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jn + 1
cX:
	od = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	oe = m.G28
	if od == oe {
		goto cY
	}
	bG = l2
	aW = 0
	js = -2147483647
	jt = aB
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bH = Fn3901(m, bG, jt, js)
	a = m.M
	if aW == 0 {
		goto ah
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ju {
		goto ah
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jv
	if jv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	jw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jw {
		goto bd
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jx
	if jx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bd:
	if bH == 0 {
		goto ai
	}
	Fn3994(m, bH, 0)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jy {
		goto ai
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jz
	if jz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ai:
	bI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	U = *(*int32)(unsafe.Add(a, uint32(jA)))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(jA))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	if U == cu {
		goto c0
	}
	of = m.G5
	if U != of {
		goto c1
	}
c0:
	if U == 0 {
		goto aj
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jB {
		goto aj
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jC
	if jC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	jF = 0
	aX = jF
	aY = jF
	d1 = cu
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn3896(m, bI, b+28, b+32, b+36)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
be:
	jI = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = d1
	if cv == 0 {
		goto ak
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jJ {
		goto ak
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jK
	if jK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ak:
	if aY == 0 {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
al:
	if aX == 0 {
		goto am
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		goto am
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cx == 0 {
		goto bf
	}
	og = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if og == aZ {
		goto bf
	}
	oh = m.Env.PyException_SetTraceback(m, cx, aZ)
	a = m.M
bf:
	cy = *(*int32)(unsafe.Add(a, uint32(bI)+88))
	*(*int32)(unsafe.Add(a, uint32(bI)+88)) = cx
	if cy == 0 {
		goto an
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jP {
		goto an
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jQ
	if jQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
an:
	if cw == 0 {
		goto ao
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jR {
		goto ao
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jS
	if jS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ao:
	if aZ == 0 {
		goto ap
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jT {
		goto ap
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jU
	if jU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ap:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	bK = 368
i:
	jV = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jV)))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(jV))) = oi
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz == 0 {
		goto aq
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aq:
	if cB == 0 {
		goto ar
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jY {
		goto ar
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jZ
	if jZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ar:
	j0 = 0
	if cA == j0 {
		goto as
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j1 {
		goto as
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j2
	if j2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
as:
	ay = 0
	t = ay
	u = l4
	q = j0
	v = ay
	w = bK
	x = n
	y = l
	z = ay
	A = ay
	B = ay
	C = ay
	D = ay
	goto a
cb:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bg
	}
	lC = m.G15
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fq, lD)
	a = m.M
	if lE != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto e
bg:
	da = Fn3919(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = da
	if da == 0 {
		goto e
	}
	ak = da
	goto cd
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
ce:
	lI = m.Env.PyObject_GetAttr(m, ak, fr)
	a = m.M
	L = lI
	goto cf
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fw {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw + 1
c4:
	fx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fx {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fx + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	db = 2
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fy {
		bQ = db
		bR = b
		al = aJ
		Y = aI
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fz
	if fz != 0 {
		bQ = db
		bR = b
		al = aJ
		Y = aI
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bQ = db
	bR = b
	al = aJ
	Y = aI
	goto I
ch:
	lO = m.Env.PyObject_GetAttr(m, Z, fE)
	a = m.M
	e = lO
	goto ci
bh:
	bE = 0
	t = bE
	u = l4
	q = i3
	v = bE
	w = i4
	x = n
	y = l
	z = bE
	A = i5
	B = bE
	C = e
	D = bE
	goto a
c6:
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f2 {
		goto bi
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f3
	if f3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bi:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	if f1 == dh {
		goto c7
	}
	bX = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	if bX != 0 {
		goto c8
	}
	i3 = 0
	i4 = df
	i5 = dh
	goto bh
j:
	i3 = bV
	i4 = bW
	i5 = 0
	goto bh
cj:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fQ <= fR {
		fS = fR
		goto ck
	}
	bV = fQ
	bW = 369
	goto j
cl:
	lW = m.G5
	lX = m.G12
	lY = m.G11
	fU = base.B2i32(l5 == lY) | (base.B2i32(l5 == lX) | base.B2i32(l5 == lW))
	if fU != 1 {
		goto c9
	}
	lZ = m.G11
	fX = base.B2i32(l5 == lZ)
da:
	if fX == 0 {
		goto db
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fY < 1073741824 {
		f0 = fY
		de = l5
		goto bj
	}
	bU = l5
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	aK = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	df = 372
	dg = 0
	if aK == dg {
		bV = dg
		bW = df
		goto j
	}
	f1 = Fn4004(m, aK, bU)
	a = m.M
	if 0 <= f1 {
		goto c6
	}
	bV = dg
	bW = df
	goto j
c9:
	fV = 0
	fW = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fV <= fW {
		fX = fW
		goto da
	}
	bV = fV
	bW = 372
	goto j
bj:
	*(*int32)(unsafe.Add(a, uint32(de))) = f0 + 1
	bU = de
	goto bk
db:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fZ {
		bU = e
		goto bk
	}
	f0 = fZ
	de = e
	goto bj
bl:
	if 1073741823 < dj {
		goto bm
	}
	f7 = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = f7
	if f7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bm:
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	if bp == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f8 + 1
dc:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	f = m.Env.PyObject_VectorcallMethod(m, l8, b, int32(-2147483647), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f9 {
		goto bn
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga
	if ga != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if f != 0 {
		goto dd
	}
	bq = 0
	t = bq
	u = l4
	q = dl
	v = H
	w = 373
	x = n
	y = l
	z = bq
	A = bq
	B = bq
	C = e
	D = bq
	goto a
c7:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < di {
		f6 = di
		goto de
	}
	f5 = di + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = f5
	f6 = f5
de:
	dj = f6
	H = bY
	dk = bY
	goto bl
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(f4)))
	dj = l6
	H = bX
	dk = f4
	goto bl
dd:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	l9 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[55])))
	if f == gc {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ma = m.G26
	if gd != ma {
		goto dg
	}
	mb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = mb & 1
bo:
	if dm == 0 {
		goto dh
	}
df:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mf
	mg = m.G38
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	aL = Fn3901(m, mh, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Fn3881(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	gg = 375
	if aL != 0 {
		goto di
	}
	i0 = 0
	i1 = gg
	i2 = gb
dj:
	dR = 0
	t = dR
	u = l4
	q = i0
	v = H
	w = i1
	x = n
	y = l
	z = f
	A = i2
	B = dR
	C = e
	D = dR
	goto a
k:
	i0 = co
	i1 = cp
	i2 = 0
	goto dj
dh:
	br = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[60])))
	mk = m.Env.PyObject_HasAttrWithError(m, k, mj)
	a = m.M
	switch mk + 1 {
	case 0:
		t = br
		u = l4
		q = br
		v = H
		w = 379
		x = n
		y = l
		z = f
		A = br
		B = br
		C = e
		D = br
		goto a
	case 1:
		goto dk
	default:
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gk + 1
dl:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[60])))
	do = m.Env.PyObject_VectorcallMethod(m, mm, b, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	Fn3881(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	if do != 0 {
		p = do
		goto bp
	}
	co = bZ
	cp = 380
	goto k
dg:
	mc = m.G27
	if gd == mc {
		ol = *(*float64)(unsafe.Add(a, uint32(f)+8))
		dm = base.F64_eq(ol, float64(0))
		goto bo
	}
	ge = 0
	md = m.Env.PyObject_RichCompare(m, f, gc, int32(2))
	a = m.M
	gf = Fn3984(m, md)
	a = m.M
	if ge <= gf {
		dm = gf
		goto bo
	}
	co = ge
	cp = 374
	goto k
di:
	gh = 0
	Fn3994(m, aL, gh)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gi {
		goto bq
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gj
	if gj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	co = gh
	cp = gg
	goto k
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gm {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gm + 1
dm:
	mp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[61])))
	mq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gp == 0 {
		goto dn
	}
	mr = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, k, gn)
	a = m.M
	am = mr
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am != 0 {
		goto dp
	}
	gs = 0
dq:
	dq = 0
	t = dq
	u = l4
	q = gs
	v = H
	w = 383
	x = n
	y = l
	z = f
	A = dq
	B = dq
	C = e
	D = p
	goto a
dk:
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gl + 1
dr:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[62])))
	dp = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	Fn3881(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	if dp != 0 {
		p = dp
		goto bp
	}
	co = b0
	cp = 382
	goto k
dn:
	ms = m.Env.PyObject_GetAttr(m, k, gn)
	a = m.M
	am = ms
	goto do
ds:
	gt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gt {
		goto br
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gu
	if gu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	mv = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[55])))
	gv = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gv {
		ds = dr
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gv + 1
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[55])))
	ds = mx
dt:
	my = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[63])))
	mz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gx == 0 {
		goto du
	}
	mA = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, p, gw)
	a = m.M
	c = mA
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if c != 0 {
		goto dw
	}
	gy = 0
	t = gy
	u = l4
	q = b1
	v = H
	w = 387
	x = n
	y = l
	z = f
	A = gy
	B = ds
	C = e
	D = p
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	b1 = 0
	bs = m.Env.PyObject_VectorcallMethod(m, mu, b, int32(-2147483645), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	Fn3881(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto bs
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if bs != 0 {
		goto ds
	}
	gs = b1
	goto dq
du:
	mB = m.Env.PyObject_GetAttr(m, p, gw)
	a = m.M
	c = mB
	goto dv
dw:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	mC = m.G5
	mD = m.G12
	gA = m.G11
	dt = base.B2i32(f == gA)
	gB = dt | (base.B2i32(f == mD) | base.B2i32(f == mC))
	gC = l4
	gD = gz
	gE = H
	gF = ds
dx:
	h = gD
	i = gE
	j = gF
	d = gC
l:
	if gB != 0 {
		gH = dt
		goto bt
	}
	gG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gG {
		gH = gG
		goto bt
	}
	G = d
	I = i
	O = 390
	J = h
c:
	af = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	nG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3881(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	nH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3881(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	nI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3881(m, nI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	Fn3881(m, af)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3881(m, nJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	Fn4008(m, bC, b+28, b+32, b+36)
	a = m.M
	Fn3896(m, bC, b+60, b+64, b+72)
	a = m.M
	iU = 419
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[55])))
	iV = Fn4010(m, j, nL)
	a = m.M
	if iV < af {
		dQ = iU
		goto bu
	}
	if iV == 0 {
		goto au
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[65])))
	nO = m.Env.PyObject_HasAttrWithError(m, l3, nN)
	a = m.M
	switch nO + 1 {
	case 0:
		dQ = iU
		goto bu
	case 1:
		goto au
	default:
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iW {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = iW + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[65])))
	iX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, nQ, b, int32(-2147483646), iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	Fn3881(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iX
	if bD != 0 {
		goto dz
	}
	dQ = 420
bu:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3897(m, bC, nR, nS, nT)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3881(m, nU)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3881(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	nW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3881(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	t = c
	u = G
	q = af
	v = I
	w = dQ
	x = n
	y = l
	z = f
	A = J
	B = j
	C = e
	D = p
	goto a
bv:
	iO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iO {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iO + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	dO = 0
	iP = 419
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[55])))
	iQ = Fn4010(m, j, nz)
	a = m.M
	if iQ < dO {
		t = c
		u = d
		q = dO
		v = bz
		w = iP
		x = n
		y = l
		z = f
		A = bA
		B = j
		C = e
		D = p
		goto a
	}
	if iQ == 0 {
		goto av
	}
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[65])))
	nC = m.Env.PyObject_HasAttrWithError(m, l3, nB)
	a = m.M
	switch nC + 1 {
	case 0:
		t = c
		u = d
		q = dO
		v = bz
		w = iP
		x = n
		y = l
		z = f
		A = bA
		B = j
		C = e
		D = p
		goto a
	case 1:
		goto av
	default:
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = iR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	dP = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[65])))
	bB = m.Env.PyObject_VectorcallMethod(m, nE, b, int32(-2147483646), dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	Fn3881(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dP
	if bB != 0 {
		goto dC
	}
	t = c
	u = d
	q = dP
	v = bz
	w = 420
	x = n
	y = l
	z = f
	A = bA
	B = j
	C = e
	D = p
	goto a
bw:
	iH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(iH)))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iH))) = nx
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cl == 0 {
		goto aw
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iI {
		goto aw
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iJ
	if iJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aw:
	if cn == 0 {
		goto ax
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iK {
		goto ax
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL
	if iL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ax:
	if cm == 0 {
		goto ay
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto ay
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ay:
	bz = T
	bA = s
	goto bv
dD:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3897(m, ac, nu, nv, nw)
	a = m.M
	G = at
	I = T
	O = au
	J = av
	goto c
bt:
	if gH == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gI {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gI + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G28
	if mE == mF {
		goto dF
	}
	b2 = -2147483647
	an = c
	aa = 0
	b3 = aB
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	N = Fn3901(m, an, b3, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if aa == 0 {
		goto aA
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gN {
		goto aA
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gO
	if gO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto by
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gR
	gS = 390
	if N == gR {
		G = d
		I = i
		O = gS
		J = h
		goto c
	}
	mG = m.G11
	if N == mG {
		goto bz
	}
	mH = m.G12
	if N == mH {
		goto bz
	}
	mI = m.G5
	if N != mI {
		goto dG
	}
bz:
	mJ = m.G11
	gU = base.B2i32(N == mJ)
dH:
	gV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gV {
		goto bA
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gW
	if gW != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if gU != 0 {
		goto bx
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mL
	mM = m.G69
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aO = Fn3901(m, mN, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	Fn3881(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	gX = 391
	if aO == b4 {
		G = d
		I = i
		O = gX
		J = h
		goto c
	}
	Fn3994(m, aO, 0)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	G = d
	I = i
	O = gX
	J = h
	goto c
bx:
	if fU != 0 {
		g1 = base.B2i32(l5 == gA)
		goto bC
	}
	g0 = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if 0 <= g0 {
		g1 = g0
		goto bC
	}
	G = d
	I = i
	O = 392
	J = h
	goto c
dF:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gJ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gJ + 1
dI:
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gK {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gK + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	du = 2
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		b2 = du
		an = aN
		aa = aM
		b3 = b
		goto az
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gM
	if gM != 0 {
		b2 = du
		an = aN
		aa = aM
		b3 = b
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b2 = du
	an = aN
	aa = aM
	b3 = b
	goto az
dG:
	gT = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gT < 0 {
		G = d
		I = i
		O = gS
		J = h
		goto c
	}
	gU = gT
	goto dH
bC:
	if g1 != 0 {
		goto dK
	}
	T = i
dL:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	dw = mR
dM:
	ao = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ao == 0 {
		goto dN
	}
	mS = m.G5
	if ao != mS {
		goto dO
	}
dN:
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if hh != 0 {
		dw = hh
		goto dM
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	hk = dx
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hl {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hl + 1
dQ:
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mV = m.G28
	if mU == mV {
		goto dR
	}
	b6 = -2147483645
	ad = 0
	ap = l1
	b7 = b | eh
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	s = Fn3901(m, ap, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if ad == 0 {
		goto aC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hq {
		goto aC
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hr
	if hr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hs {
		goto bD
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ht
	if ht != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bD:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hu
	if s == hu {
		goto dS
	}
	if h == 0 {
		goto aD
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hv {
		goto aD
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hw
	if hw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mW = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[55])))
	if s == hx {
		goto bw
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mX = m.G26
	if hy != mX {
		goto dT
	}
	mY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dM = mY & 1
bE:
	if dM != 0 {
		goto bw
	}
	ch = Fn4009(m, d, s, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	if ch != 0 {
		goto dU
	}
	at = d
	au = 415
	av = s
d:
	goto dD
dK:
	g2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g2 + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ab = Fn4005(m, l5, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	g3 = 393
	if ab == 0 {
		G = d
		I = i
		O = g3
		J = h
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g4 = Fn4006(m, aP, ab)
	a = m.M
	if g4 < 0 {
		G = d
		I = i
		O = g3
		J = h
		goto c
	}
	if g4 == 0 {
		goto dW
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g5 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = g5 + 1
dX:
	mO = *(*int32)(unsafe.Add(a, uint32(ab)))
	g9 = b + 68
	dv = mO
dY:
	b5 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if 1073741823 < dv {
		F = b5
		goto aE
	}
	ha = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ha
	if ha != 0 {
		F = b5
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	F = b5
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto bF
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	if bt == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hd {
		goto bG
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = he
	if he != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[55])))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	hg = Fn4007(m, F, mQ)
	a = m.M
	if hf <= hg {
		goto dZ
	}
	G = d
	I = F
	O = 394
	J = h
	goto c
dW:
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if !(g6 < 1073741824) {
		g7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
		F = g7
		goto aE
	}
	g8 = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	g9 = b + 76
	dv = g8
	goto dY
dZ:
	if hg == 0 {
		T = F
		goto dL
	}
	bz = F
	bA = h
	goto bv
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	hi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hi {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hi + 1
d0:
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	hj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hj {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hj + 1
d1:
	mT = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	hk = mT
	goto dP
dR:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hm {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hm + 1
d2:
	hn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hn {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dz = 4
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ho {
		b6 = dz
		ad = aQ
		ap = aR
		b7 = b
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hp
	if hp != 0 {
		b6 = dz
		ad = aQ
		ap = aR
		b7 = b
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	b6 = dz
	ad = aQ
	ap = aR
	b7 = b
	goto aB
dS:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == dA {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hA {
		goto aG
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hB
	if hB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aG:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dB
	hC = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	m1 = m.G70
	if hC == dB {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(m1)))
	if aq == ae {
		goto aH
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if hD&67108864 == 0 {
		goto d4
	}
	m3 = Fn3917(m, aq, ae)
	a = m.M
	dF = m3
bH:
	if dF == 0 {
		goto m
	}
aH:
	hI = m.G1
	Fn3895(m, hI+502, 397, hI+820)
	a = m.M
	Fn3896(m, ac, b+68, b+76, b+52)
	a = m.M
	if gB != 0 {
		hK = dt
		goto bI
	}
	hJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto bI
	}
	at = d
	au = 399
	av = h
	goto d
dT:
	mZ = m.G27
	if hy == mZ {
		om = *(*float64)(unsafe.Add(a, uint32(s)+8))
		dM = base.F64_eq(om, float64(0))
		goto bE
	}
	m0 = m.Env.PyObject_RichCompare(m, s, hx, int32(2))
	a = m.M
	hz = Fn3984(m, m0)
	a = m.M
	if 0 <= hz {
		dM = hz
		goto bE
	}
	at = d
	au = 413
	av = s
	goto d
m:
	nf = m.G54
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = Fn3894(m, ac, ng)
	a = m.M
	if nh != 0 {
		goto d5
	}
	at = d
	au = 397
	av = h
	goto d
d4:
	m4 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+84))
	if -1 < m5 {
		goto n
	}
	if -1 < hD {
		goto n
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if m6&1073741824 == 0 {
		goto n
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if m7&64 == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dC == 0 {
		goto d6
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if hE < 1 {
		goto m
	}
	dD = dC + 16
	hF = hE
d7:
	m8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if m8 == ae {
		goto aH
	}
	hG = hF + -1
	if hG == 0 {
		goto m
	}
	dD = dD + 4
	hF = hG
	goto d7
n:
	na = m.Env.PyErr_GivenExceptionMatches(m, aq, ae)
	a = m.M
	dF = na
	goto bH
d6:
	dE = aq
d8:
	if dE == 0 {
		goto d9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dE)+128))
	if hH != ae {
		dE = hH
		goto d8
	}
	goto aH
d9:
	m9 = m.G18
	dF = base.B2i32(ae == m9)
	goto bH
bI:
	if hK != 0 {
		goto bJ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
ea:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G28
	if nb == nc {
		goto eb
	}
	ar = c
	b9 = -2147483648
	bw = 0
	ca = aB
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	hQ = Fn3901(m, ar, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hQ
	Fn3881(m, bw)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hR {
		bx = hQ
		goto ec
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hS
	if hS != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ed:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = nd
ec:
	if bx != 0 {
		goto ee
	}
	at = d
	au = 402
	av = h
	goto d
bJ:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hV = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hV {
		goto bK
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = hW
	if hW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hX {
		goto bL
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY
	if hY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bL:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hZ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cb == hZ {
		goto aJ
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h0 {
		goto aJ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h1
	if h1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aJ:
	h2 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(h2)))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(h2))) = ne
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc == h3 {
		goto aK
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h4 {
		goto aK
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = h5
	if h5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aK:
	if ce == 0 {
		goto aL
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aL:
	if cd == 0 {
		i = T
		goto l
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h8 {
		i = T
		goto l
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = h9
	if h9 != 0 {
		i = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	gC = d
	gD = h
	gE = T
	gF = j
	goto dx
eb:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hM {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hM + 1
ef:
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = hN + 1
eg:
	dG = 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		ar = bu
		b9 = dG
		bw = bv
		ca = b
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hP
	if hP != 0 {
		ar = bu
		b9 = dG
		bw = bv
		ca = b
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bu
	b9 = dG
	bw = bv
	ca = b
	goto aI
ee:
	hT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hT {
		goto bM
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU
	if hU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto bJ
d5:
	ia = m.G1
	Fn3895(m, ia+502, 397, ia+820)
	a = m.M
	Fn3896(m, ac, b+52, b+76, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ib = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ib {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ib + 1
eh:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[55])))
	ic = 0
	id = Fn3985(m, j, nj, ic)
	a = m.M
	if ic <= id {
		goto ei
	}
	cf = 405
aM:
	cg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ir
	nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3881(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	Fn4008(m, cg, b+36, b+32, b+28)
	a = m.M
	Fn3896(m, cg, b+48, b+44, b+40)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < is {
		goto bN
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = it
	if it != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bN:
	no = *(*int32)(unsafe.Add(a, uint32(b)+36))
	np = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3897(m, cg, no, np, nq)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3972(m, cg, nr, ns, nt)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	at = d
	au = cf
	av = h
	goto d
ei:
	if id == 0 {
		goto ej
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ie {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ie + 1
ek:
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nl = m.G28
	if nk == nl {
		goto el
	}
	by = l2
	ik = -2147483647
	dL = 0
	il = aB
em:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	aS = Fn3901(m, by, il, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn3881(m, dL)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < im {
		goto bO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = in
	if in != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bO:
	io = 410
	if aS == 0 {
		cf = io
		goto aM
	}
	Fn3994(m, aS, 0)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto bP
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cf = io
	goto aM
ej:
	nm = m.G5
	Fn3994(m, as, nm)
	a = m.M
	cf = 411
	goto aM
el:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ig {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ig + 1
en:
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ih {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ih + 1
eo:
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto bQ
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bQ:
	by = dJ
	ik = 2
	dL = dK
	il = b
	goto em
dU:
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		goto bR
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	if iv != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dN = Fn4009(m, j, s, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if dN == 0 {
		at = ch
		au = 416
		av = s
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		goto bS
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ix
	if ix != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bS:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iy
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci == iy {
		goto aN
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aN:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iB
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj == iB {
		goto aO
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aO:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iE
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck == iE {
		goto aP
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iF {
		goto aP
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iG
	if iG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = s
	i = T
	j = dN
	d = ch
	goto l
av:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a4 = c
	a5 = d
	d5 = nF
	a6 = bz
	a7 = n
	a8 = l
	a9 = f
	ba = bA
	bb = j
	bc = e
	bd = p
	goto aR
dC:
	iS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iS {
		goto bT
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iT
	if iT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto av
au:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3897(m, bC, nX, nY, nZ)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3972(m, bC, n0, n1, n2)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	t = c
	u = G
	q = aw
	v = I
	w = O
	x = n
	y = l
	z = f
	A = J
	B = j
	C = e
	D = p
	goto a
dz:
	iY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iY {
		goto bU
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iZ
	if iZ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto au
cV:
	n6 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+84))
	if -1 < n7 {
		goto o
	}
	if -1 < jg {
		goto o
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if n8&1073741824 == 0 {
		goto o
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if n9&64 == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if dT == 0 {
		goto ep
	}
	jh = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jh < 1 {
		bK = ct
		goto i
	}
	dU = dT + 16
	ji = jh
eq:
	oa = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oa == ag {
		goto ag
	}
	jj = ji + -1
	if jj == 0 {
		bK = ct
		goto i
	}
	dU = dU + 4
	ji = jj
	goto eq
o:
	oc = m.Env.PyErr_GivenExceptionMatches(m, ax, ag)
	a = m.M
	dW = oc
	goto bc
ep:
	dV = ax
er:
	if dV == 0 {
		goto es
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jk != ag {
		dV = jk
		goto er
	}
	goto ag
es:
	ob = m.G18
	dW = base.B2i32(ag == ob)
	goto bc
cY:
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jo {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = jo + 1
et:
	jp = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jp {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = jp + 1
eu:
	jq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jq {
		goto bV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = jr
	if jr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bV:
	bG = dX
	aW = dY
	js = 2
	jt = b
	goto cZ
c1:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < jD {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jD + 1
ev:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if bJ != 0 {
		goto ew
	}
	d0 = 0
bW:
	aX = d0
	aY = dZ
	d1 = U
	goto c2
ew:
	jE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jE {
		d0 = bJ
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jE + 1
	d0 = bJ
	goto bW
}
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var nR, b, gR, gS, gT, gU, q, K, gV, gW, gX, nS, fj, gY, nT, fk int32
	var gZ, nU, fl, g0, nV, g1, g2, nW, nX, nY, g3, ah, g4, fm, g5, g6 int32
	var g7, nZ, n0, g8, g9, ha, hb, n1, bP, fn, hc, hd, aW, n2, fo, he int32
	var hf, dr, n3, n4, n5, n6, bQ, ds, bR, hg, hh, n7, aA, n8, n9, hi int32
	var oa, hj, ob, oc, Y, od, oe, hk, of, hl, og, oh, hm, hn, ho, bS int32
	var oi, fp, hp, at, hq, hr, oj, hs, ok, ht, ol, om, Z, on, hu, hv int32
	var oo, hw, op, hx, oq, or, hy, hz, hA, aX, os, fq, hB, I, hC, hD int32
	var hE, hF, hG, hH, ot, ou, hI, au, hJ, hK, ov, ow, hL, ox, hM, oy int32
	var oz, aa, oA, hN, hO, oB, hP, oC, hQ, oD, oE, hR, hS, hT, aY, oF int32
	var hU, hV, W, hW, hX, hY, hZ, h0, h1, oG, dt, oH, oI, oJ, oK, bT int32
	var du, oL, bU, h2, oM, h3, oN, oO, h4, oP, fr, oQ, bV, h5, h6, oR int32
	var oS, oT, oU, oV, h7, ak, oW, oX, fs, ft, h8, h9, ia, ib, ic, aZ int32
	var bW, id, oY, oZ, dv, ie, ig, ih, ii, o0, o1, ij, o2, ik, L, o3 int32
	var il, fu, o4, dw, o5, o6, o7, o8, bX, dx, o9, bY, im, pa, in, pb int32
	var pc, pd, pe, pf, pg, ph, a0, io, pi, ip, iq, dy, pj, bZ, dz, pk int32
	var pl, ir, pm, is, pn, po, pp, fv, it, iu, iv, iw, pq, pr, ps, pt int32
	var al, pu, pv, fw, ix, iy, iz, iA, pw, px, py, pz, av, pA, pB, aB int32
	var iB, iC, iD, iE, pC, fx, iF, iG, iH, iI, pD, pE, pF, pG, aw, iJ int32
	var pH, pI, ax, iK, iL, iM, iN, iO, iP, iQ, iR, pJ, pK, pL, pM, pN int32
	var pO, pP, pQ, pR, a1, pS, aC, iS, iT, iU, iV, iW, iX, iY, pT, fy int32
	var pU, b0, iZ, i0, pV, pW, pX, pY, pZ, i1, am, p0, i2, p1, i3, p2 int32
	var p3, an, i4, i5, i6, p4, p5, fz, fA, i7, i8, i9, ja, a2, jb, b1 int32
	var jc, dA, jd, je, jf, jg, p6, jh, ji, aD, fB, jj, N, p7, jk, fC int32
	var p8, dB, p9, qa, qb, qc, b2, dC, qd, b3, jl, qe, jm, qf, qg, qh int32
	var qi, qj, qk, ql, a3, jn, qm, jo, jp, dD, qn, b4, dE, qo, qp, jq int32
	var qq, jr, qr, qs, js, qt, fD, qu, b5, jt, ju, qv, qw, qx, qy, qz int32
	var jv, ao, qA, jw, qB, jx, qC, qD, ap, qE, jy, jz, qF, qG, fE, fF int32
	var jA, jB, jC, jD, jE, b6, a4, jF, dF, jG, jH, jI, jJ, qH, jK, jL int32
	var fG, jM, O, aE, dG, jN, fH, qI, dH, qJ, qK, qL, qM, b7, dI, qN int32
	var b8, jO, qO, jP, qP, qQ, jQ, qR, qS, jR, jS, dJ, jT, qT, fI, dK int32
	var jU, qU, fJ, dL, jV, qV, fK, dM, jW, qW, fL, dN, jX, qX, jY, dO int32
	var jZ, j0, b9, qY, qZ, q0, q1, q2, fM, j1, q3, j2, j3, q4, q5, q6 int32
	var q7, dP, j4, dQ, j5, dR, j6, dS, j7, dT, j8, dU, j9, q8, J, q9 int32
	var ra, aF, ca, cb, rb, fN, aG, rc, a5, ka, kb, kc, kd, rd, cc, re int32
	var dV, rf, fO, rg, rh, ri, ke, kf, cd, ce, a6, a7, a8, a9, kg, kh int32
	var rj, rk, rl, rm, rn, ki, dW, dX, af, aq, ar, P, Q, R, S, T int32
	var U, kj, ro, rp, kk, kl, rq, km, rr, rs, kn, rt, dY, ru, rv, rw int32
	var rx, cf, dZ, ry, cg, ko, rz, kp, rA, rB, kq, rC, rD, kr, ks, rE int32
	var kt, rF, rG, ku, rH, d0, rI, rJ, rK, rL, ch, d1, rM, ci, kv, rN int32
	var kw, rO, rP, kx, rQ, rR, ky, kz, rS, kA, rT, rU, kB, rV, d2, rW int32
	var rX, rY, rZ, cj, d3, r0, ck, kC, r1, kD, r2, r3, kE, r4, r5, kF int32
	var kG, r6, kH, r7, r8, kI, r9, d4, sa, sb, sc, sd, cl, d5, se, cm int32
	var kJ, sf, kK, sg, sh, kL, si, sj, kM, kN, sk, kO, sl, sm, kP, sn int32
	var d6, so, sp, sq, sr, cn, d7, ss, co, kQ, st, kR, su, sv, kS, sw int32
	var sx, kT, kU, sy, fP, sz, sA, kV, sB, d8, sC, sD, sE, sF, cp, d9 int32
	var sG, cq, kW, sH, kX, sI, sJ, sK, sL, sM, ba, fQ, kY, as, kZ, k0 int32
	var sN, sO, sP, aH, sQ, sR, k1, sS, bb, fR, sT, aI, k2, k3, k4, k5 int32
	var sU, sV, sW, bc, sX, k6, aJ, k7, k8, k9, la, lb, sY, sZ, lc, s0 int32
	var bd, fS, s1, be, ld, le, lf, lg, s2, lh, ea, li, lj, lk, ll, fT int32
	var lm, ln, fU, lo, cr, lp, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var s3, lq, lr, ls, lt, lu, el, lv, em, lw, lx, ly, lz, en, lA, lB int32
	var lC, c, d, e, lD, eo, fV, fW, fX, ep, ag, lE, lF, r, s, t int32
	var fY, fZ, f0, f1, lG, lH, lI, lJ, lK, aK, f, g, h, i, j, k int32
	var l, n, o, p, f2, s4, s5, lL, lM, s6, f3, s7, cs, lN, lO, s8 int32
	var s9, ta, lP, aL, lQ, lR, lS, lT, tb, tc, eq, td, te, ct, lU, lV int32
	var lW, tf, lX, tg, th, lY, ti, aM, tj, lZ, tk, tl, tm, cu, f4, l8 int32
	var f5, l9, ma, mb, mc, cv, md, f6, f7, f8, tn, to, f9, me, tp, tq int32
	var ga, tr, ts, cw, mf, er, mg, mh, tt, tu, tv, tw, cx, es, mi, mj int32
	var mk, ml, tx, gb, ty, cy, mm, mn, tz, tA, tB, mo, aN, H, mp, mq int32
	var mr, ms, tC, tD, tE, X, tF, mt, tG, mu, mv, mw, tH, mx, my, tI int32
	var tJ, mz, tK, mA, mB, tL, tM, mC, mD, tN, mE, tO, mF, tP, mG, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, aO, t0, gc, gd, et, mH, ai int32
	var t1, t2, bf, eu, cz, mI, mJ, mK, mL, ay, t3, bg, mM, mN, t4, t5 int32
	var ev, mO, mP, mQ, mR, t6, bh, mS, mT, t7, t8, ew, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, ge, gf, gg, gh, gi, gj, aj int32
	var m7, m8, gk, gl, gm, t9, ua, ub, m9, ex, ey, ez, cA, cB, cC, cD int32
	var gn, na, nb, nc, nd, ne, nf, ng, nh, bi, bj, bk, az, bl, bm, bn int32
	var bo, bp, ni, nj, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, V, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bq, eL, eM, eN, eO, eP int32
	var nk, nl, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, nm, nn, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aP, cS, cT, no, np, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, nq, nr, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, ns, nt, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, aQ, fi, nu, nv, ab, ac, ad, ae, aR, aS, aT int32
	var aU, aV, bG, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var nw, dp, bH, dq, gP, bI, gQ, bJ, bK, bL, bM, bN, bO, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ int32
	_, _, _, _, _ = pN, q1, q6, rn, tY
	nR = m.G0
	b = nR - 96
	m.G0 = b
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gR + 1
bu:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gS + 1
bv:
	gT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gT + 1
bw:
	gU = 210
	q = 0
	K = m.Env.PyList_New(m, int32(5))
	a = m.M
	if K != 0 {
		goto bx
	}
	aR = l1
	aS = l5
	aT = l2
	aU = gU
	aV = 0
g:
	bG = 0
	u = aR
	v = bG
	w = aS
	x = b
	y = aT
	z = aU
	A = q
	B = aV
	C = bG
	D = bG
	E = bG
	F = bG
	G = bG
c:
	nw = m.G1
	Fn8860(m, nw+68034, z, nw+2241)
	a = m.M
	dp = u
	bH = v
	dq = w
	gP = x
	bI = y
	gQ = A
	bJ = B
	bK = C
	bL = D
	bM = E
	bN = F
	bO = G
V:
	if bJ == 0 {
		goto s
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nx {
		goto s
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ny
	if ny != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	if bH == 0 {
		goto t
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nz {
		goto t
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nA
	if nA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	if bL == 0 {
		goto u
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nB {
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = nC
	if nC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	if bO == 0 {
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nD {
		goto v
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nE
	if nE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
v:
	if bN == 0 {
		goto w
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < nF {
		goto w
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = nG
	if nG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < nH {
		goto x
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = nI
	if nI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bK == 0 {
		goto y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nJ {
		goto y
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nK
	if nK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	nL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nL {
		goto W
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nM
	if nM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
W:
	if bI == 0 {
		goto z
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nN {
		goto z
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = nO
	if nO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
z:
	nP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nP {
		goto X
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nQ
	if nQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
X:
	m.G0 = gP + 96
	return gQ
bx:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gV + 1
by:
	gW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(gW))) = l1
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gX {
		fj = gW
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gX + 1
	nS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fj = nS
bz:
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = l2
	gY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gY {
		fk = fj
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gY + 1
	nT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fk = nT
bA:
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = l3
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < gZ {
		fl = fk
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gZ + 1
	nU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = nU
bB:
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = l4
	g0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < g0 {
		g1 = fl
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = g0 + 1
	nV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g1 = nV
bC:
	*(*int32)(unsafe.Add(a, uint32(g1)+16)) = l5
	g2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g2 + 1
bD:
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	g3 = 0
	ah = m.Env.PyObject_VectorcallMethod(m, nY, b+80, int32(-2147483646), g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g4 {
		goto A
	}
	fm = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fm
	if fm != 0 {
		g6 = fm
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto A
	}
	g6 = g5
bE:
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g7
	if g7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	if ah == 0 {
		ab = l1
		ac = l5
		ad = gU
		ae = g3
		goto d
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+87)))
	if n0&1 == 0 {
		goto bF
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = int32(uint32(g8) >> 3)
	switch g9 {
	case 0:
		fo = g9
		goto B
	case 1:
		goto bG
	default:
	}
	n1 = m.Env.PyLong_AsSsize_t(m, ah)
	a = m.M
	aW = n1
k:
	if aW != -1 {
		fo = aW
		goto B
	}
bH:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 == 0 {
		fo = -1
		goto B
	}
	ex = l1
	ey = 210
	ez = ah
C:
	cA = ex
	cB = ey
	cC = ez
	cD = 0
l:
	gn = 0
	na = cA
	nb = cB
	nc = cC
	nd = gn
	ne = gn
	nf = cD
	ng = gn
bI:
	nh = 0
	bi = na
	bj = nh
	bk = nb
	az = nc
	bl = nd
	bm = ne
	bn = nf
	bo = ng
	bp = nh
h:
	ni = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ni {
		goto Y
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nj
	if nj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	gp = bi
	gq = bj
	gr = l2
	gs = bk
	gt = bm
	gu = bn
	gv = bo
	gw = bp
	gx = l5
	gy = bl
bJ:
	V = 0
	if gv == V {
		gz = gp
		gA = V
		gB = gq
		gC = gr
		gD = gs
		gE = V
		gF = V
		gG = V
		gH = V
		gI = V
		gJ = V
		gK = gt
		gL = gu
		gM = gw
		gN = gx
		gO = gy
		goto bK
	}
	eA = V
	eB = gp
	eC = gq
	eD = V
	eE = V
	eF = V
	eG = gr
	eH = gs
	eI = V
	eJ = gt
	eK = gu
	bq = gv
	eL = gw
	eM = gx
	eN = gy
	eO = V
	eP = V
D:
	nk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nk {
		goto Z
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nl
	if nl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Z:
	gz = eB
	gA = eO
	gB = eC
	gC = eG
	gD = eH
	gE = eP
	gF = eI
	gG = eF
	gH = eD
	gI = eE
	gJ = eA
	gK = eJ
	gL = eK
	gM = eL
	gN = eM
	gO = eN
bK:
	if gB == 0 {
		cE = gz
		cF = gA
		cG = b
		cH = gC
		cI = gD
		cJ = q
		cK = gE
		cL = gF
		cM = gG
		cN = gH
		cO = gI
		cP = gJ
		cQ = gK
		cR = gL
		aP = gM
		cS = gN
		cT = gO
		goto E
	}
	eQ = gz
	eR = gA
	eS = gB
	eT = gC
	eU = gD
	eV = gE
	eW = gF
	eX = gG
	eY = gH
	eZ = gI
	e0 = gJ
	e1 = gK
	e2 = gL
	e3 = gM
	e4 = gN
	e5 = gO
bL:
	nm = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < nm {
		cE = eQ
		cF = eR
		cG = b
		cH = eT
		cI = eU
		cJ = q
		cK = eV
		cL = eW
		cM = eX
		cN = eY
		cO = eZ
		cP = e0
		cQ = e1
		cR = e2
		aP = e3
		cS = e4
		cT = e5
		goto E
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nn
	if nn != 0 {
		cE = eQ
		cF = eR
		cG = b
		cH = eT
		cI = eU
		cJ = q
		cK = eV
		cL = eW
		cM = eX
		cN = eY
		cO = eZ
		cP = e0
		cQ = e1
		cR = e2
		aP = e3
		cS = e4
		cT = e5
		goto E
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	cE = eQ
	cF = eR
	cG = b
	cH = eT
	cI = eU
	cJ = q
	cK = eV
	cL = eW
	cM = eX
	cN = eY
	cO = eZ
	cP = e0
	cQ = e1
	cR = e2
	aP = e3
	cS = e4
	cT = e5
E:
	if aP == 0 {
		goto F
	}
	no = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < no {
		goto F
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = np
	if np != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if cQ == 0 {
		da = cE
		db = cF
		dc = cG
		dd = cH
		de = cI
		df = cJ
		dg = cK
		dh = cL
		di = cM
		dj = cN
		dk = cO
		dl = cP
		dm = cR
		dn = cS
		do = cT
		goto G
	}
	cU = cE
	cV = cF
	cW = cG
	cX = cH
	cY = cI
	cZ = cJ
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = cN
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
aa:
	nq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nq {
		da = cU
		db = cV
		dc = cW
		dd = cX
		de = cY
		df = cZ
		dg = c0
		dh = c1
		di = c2
		dj = c3
		dk = c4
		dl = c5
		dm = c7
		dn = c8
		do = c9
		goto G
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nr
	if nr != 0 {
		da = cU
		db = cV
		dc = cW
		dd = cX
		de = cY
		df = cZ
		dg = c0
		dh = c1
		di = c2
		dj = c3
		dk = c4
		dl = c5
		dm = c7
		dn = c8
		do = c9
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	da = cU
	db = cV
	dc = cW
	dd = cX
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c7
	dn = c8
	do = c9
G:
	if do == 0 {
		e6 = da
		e7 = db
		e8 = dc
		e9 = dd
		fa = de
		fb = df
		fc = dg
		fd = dh
		fe = di
		ff = dj
		fg = dk
		fh = dl
		aQ = dm
		fi = dn
		goto H
	}
	br = da
	bs = db
	bt = dc
	bu = dd
	bv = de
	bw = df
	bx = dg
	by = dh
	bz = di
	bA = dj
	bB = dk
	bC = dl
	bD = dm
	bE = dn
	bF = do
I:
	ns = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ns {
		e6 = br
		e7 = bs
		e8 = bt
		e9 = bu
		fa = bv
		fb = bw
		fc = bx
		fd = by
		fe = bz
		ff = bA
		fg = bB
		fh = bC
		aQ = bD
		fi = bE
		goto H
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nt
	if nt != 0 {
		e6 = br
		e7 = bs
		e8 = bt
		e9 = bu
		fa = bv
		fb = bw
		fc = bx
		fd = by
		fe = bz
		ff = bA
		fg = bB
		fh = bC
		aQ = bD
		fi = bE
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	e6 = br
	e7 = bs
	e8 = bt
	e9 = bu
	fa = bv
	fb = bw
	fc = bx
	fd = by
	fe = bz
	ff = bA
	fg = bB
	fh = bC
	aQ = bD
	fi = bE
H:
	if aQ == 0 {
		goto J
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nu {
		goto J
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nv
	if nv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	u = e6
	v = e7
	w = fi
	x = e8
	y = e9
	z = fa
	A = fb
	B = fc
	C = fd
	D = fe
	E = ff
	F = fg
	G = fh
	goto c
d:
	aR = ab
	aS = ac
	aT = l2
	aU = ad
	aV = ae
	goto g
B:
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	if fo == 4 {
		goto bM
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dr
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n4
	n5 = m.G13
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	bQ = Fn8850(m, n6, b+84, -2147483647)
	a = m.M
	Fn8835(m, dr)
	a = m.M
	ds = 211
	if bQ == dr {
		ab = l1
		ac = l5
		ad = ds
		ae = dr
		goto d
	}
	bR = 0
	Fn8897(m, bQ, bR, bR)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		ab = l1
		ac = l5
		ad = ds
		ae = bR
		goto d
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		ab = l1
		ac = l5
		ad = ds
		ae = bR
		goto d
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	ab = l1
	ac = l5
	ad = ds
	ae = bR
	goto d
bF:
	bP = m.Env.PyNumber_Index(m, ah)
	a = m.M
	if bP == 0 {
		goto bH
	}
	fn = Fn8964(m, bP)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		aW = fn
		goto k
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		aW = fn
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aW = fn
	goto k
bG:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if g8&2 != 0 {
		goto bN
	}
	hb = ha
bO:
	aW = hb
	goto k
bN:
	hb = 0 - ha
	goto bO
bM:
	n7 = m.G5
	if l5 == n7 {
		goto bP
	}
	aA = 0
	f = l1
	g = aA
	h = l2
	i = aA
	j = aA
	k = aA
	l = aA
	n = aA
	o = aA
	p = l5
e:
	f2 = 253
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[69])))
	lL = Fn8970(m, s5, p)
	a = m.M
	if 0 <= lL {
		goto bQ
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
ac:
	ex = l1
	ey = 216
	ez = m9
	goto C
K:
	t9 = m.G1
	ua = m.G16
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	m.Env.PyErr_SetString(m, ub, t9+36487)
	a = m.M
	ex = gk
	ey = gl
	ez = gm
	goto C
ad:
	cA = l1
	cB = 216
	cC = m7
	cD = m8
	goto l
L:
	aj = 0
	eQ = ge
	eR = aj
	eS = gf
	eT = gg
	eU = gh
	eV = gi
	eW = aj
	eX = aj
	eY = aj
	eZ = aj
	e0 = aj
	e1 = aj
	e2 = aj
	e3 = aj
	e4 = gj
	e5 = aj
	goto bL
ae:
	ge = m2
	gf = m3
	gg = l2
	gh = m4
	gi = m5
	gj = m6
	goto L
af:
	ab = W
	ac = m1
	ad = 220
	ae = h1
	goto d
bP:
	n8 = m.G5
	if l1 == n8 {
		goto bR
	}
	n9 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[70])))
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hj == 0 {
		goto bS
	}
	ob = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, l1, hi)
	a = m.M
	Y = ob
bT:
	od = m.G5
	if Y != 0 {
		goto bU
	}
	aR = l1
	aS = od
	aT = l2
	aU = 216
	aV = 0
	goto g
ag:
	aK = 0
	f = lJ
	g = aK
	h = l2
	i = aK
	j = aK
	k = aK
	l = aK
	n = aK
	o = aK
	p = lK
	goto e
ah:
	ge = f1
	gf = lG
	gg = l2
	gh = lH
	gi = lI
	gj = f1
	goto L
M:
	f1 = fY
	lG = fZ
	lH = f0
	lI = 0
	goto ah
b:
	aR = r
	aS = r
	aT = l2
	aU = s
	aV = t
	goto g
ai:
	r = lE
	s = lF
	t = 0
	goto b
N:
	ag = 0
	eA = ag
	eB = ep
	eC = fV
	eD = ag
	eE = ag
	eF = ag
	eG = l2
	eH = fW
	eI = ag
	eJ = ag
	eK = ag
	bq = fX
	eL = ag
	eM = ep
	eN = ag
	eO = ag
	eP = ag
	goto D
O:
	aR = eo
	aS = eo
	aT = aC
	aU = 227
	aV = 0
	goto g
aj:
	r = lD
	s = 232
	t = fC
	goto b
a:
	u = c
	v = P
	w = c
	x = b
	y = c
	z = d
	A = q
	B = Q
	C = e
	D = R
	E = S
	F = T
	G = U
	goto c
ak:
	lC = 0
	cU = en
	cV = P
	cW = b
	cX = en
	cY = lA
	cZ = q
	c0 = Q
	c1 = as
	c2 = R
	c3 = S
	c4 = T
	c5 = U
	c6 = lB
	c7 = lC
	c8 = en
	c9 = lC
	goto aa
al:
	cU = em
	cV = P
	cW = b
	cX = em
	cY = lw
	cZ = q
	c0 = Q
	c1 = as
	c2 = R
	c3 = S
	c4 = T
	c5 = U
	c6 = lx
	c7 = ly
	c8 = em
	c9 = lz
	goto aa
am:
	eA = U
	eB = el
	eC = lq
	eD = S
	eE = T
	eF = R
	eG = el
	eH = lr
	eI = as
	eJ = ls
	eK = 0
	bq = lt
	eL = lu
	eM = el
	eN = lv
	eO = P
	eP = Q
	goto D
m:
	s3 = m.G5
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
	f = eb
	g = ec
	h = ed
	i = ee
	j = ef
	k = eg
	l = eh
	n = ei
	o = ej
	p = ek
	goto e
bR:
	o3 = m.G5
	if l3 == o3 {
		goto bV
	}
	il = m.Env.PyObject_Size(m, l3)
	a = m.M
	fu = 0
	o4 = m.G5
	if il == 16 {
		goto bW
	}
	if il != -1 {
		goto bX
	}
	r = o4
	s = 222
	t = fu
	goto b
bS:
	oc = m.Env.PyObject_GetAttr(m, l1, hi)
	a = m.M
	Y = oc
	goto bT
bU:
	oe = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[71])))
	of = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(of)+64))
	if hl == 0 {
		goto bY
	}
	og = m.G1
	oh = m.Env.Py_EnterRecursiveCall(m, og+9520)
	a = m.M
	if oh != 0 {
		m9 = Y
		goto ac
	}
	hm = 0
	hn = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, Y, hk, hm)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hn != 0 {
		at = hn
		goto an
	}
	ho = 216
	bS = 0
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		bi = l1
		bj = bS
		bk = ho
		az = Y
		bl = bS
		bm = bS
		bn = hm
		bo = bS
		bp = bS
		goto h
	}
	gk = l1
	gl = ho
	gm = Y
	goto K
an:
	hq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hq {
		goto ao
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hr
	if hr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	oj = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[70])))
	ok = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if ht == 0 {
		goto bZ
	}
	ol = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, at, hs)
	a = m.M
	Z = ol
b0:
	on = m.G5
	if Z != 0 {
		goto b1
	}
	m2 = l1
	m3 = at
	m4 = 216
	m5 = 0
	m6 = on
	goto ae
bY:
	fp = 0
	hp = m.Env.PyObject_Call(m, Y, hk, fp)
	a = m.M
	if hp == fp {
		m7 = Y
		m8 = fp
		goto ad
	}
	at = hp
	goto an
bZ:
	om = m.Env.PyObject_GetAttr(m, at, hs)
	a = m.M
	Z = om
	goto b0
b1:
	hu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	oo = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[72])))
	op = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(op)+64))
	if hx == 0 {
		goto b2
	}
	oq = m.G1
	or = m.Env.Py_EnterRecursiveCall(m, oq+9520)
	a = m.M
	if or != 0 {
		m9 = Z
		goto ac
	}
	hy = 0
	hz = m.T0[hx].(func(*base.Module, int32, int32, int32) int32)(m, Z, hw, hy)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hz != 0 {
		I = hz
		goto aq
	}
	hA = 216
	aX = 0
	os = m.Env.PyErr_Occurred(m)
	a = m.M
	if os == aX {
		gk = l1
		gl = hA
		gm = Z
		goto K
	}
	bi = l1
	bj = aX
	bk = hA
	az = Z
	bl = aX
	bm = aX
	bn = hy
	bo = aX
	bp = aX
	goto h
aq:
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto ar
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
as:
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hG + 1
b3:
	hH = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	hI = 0
	au = m.Env.PyObject_VectorcallMethod(m, ou, b+80, int32(-2147483646), hI)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto at
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hK
	if hK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	ov = m.G5
	if au != 0 {
		goto b4
	}
	aR = I
	aS = ov
	aT = l2
	aU = 217
	aV = hI
	goto g
b2:
	fq = 0
	hB = m.Env.PyObject_Call(m, Z, hw, fq)
	a = m.M
	if hB == fq {
		m7 = Z
		m8 = fq
		goto ad
	}
	I = hB
	goto aq
b4:
	ow = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[70])))
	ox = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if hM == 0 {
		goto b5
	}
	oy = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, au, hL)
	a = m.M
	aa = oy
b6:
	oA = m.G5
	if aa != 0 {
		goto b7
	}
	m2 = I
	m3 = au
	m4 = 217
	m5 = 0
	m6 = oA
	goto ae
b5:
	oz = m.Env.PyObject_GetAttr(m, au, hL)
	a = m.M
	aa = oz
	goto b6
b7:
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto au
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	oB = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[75])))
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oC)+64))
	if hQ == 0 {
		goto b8
	}
	oD = m.G1
	oE = m.Env.Py_EnterRecursiveCall(m, oD+9520)
	a = m.M
	if oE == 0 {
		goto b9
	}
	cA = I
	cB = 217
	cC = aa
	cD = 0
	goto l
av:
	hW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hW {
		goto aw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hX
	if hX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	hY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hY {
		goto ax
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hZ
	if hZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	h0 = m.Env.PyObject_Size(m, W)
	a = m.M
	h1 = 0
	oG = m.G5
	if h0 == 32 {
		goto ca
	}
	if h0 != -1 {
		goto cb
	}
	ab = W
	ac = oG
	ad = 218
	ae = h1
	goto d
b8:
	hU = 0
	hV = m.Env.PyObject_Call(m, aa, hP, hU)
	a = m.M
	if hV != 0 {
		W = hV
		goto av
	}
	cA = I
	cB = 217
	cC = aa
	cD = hU
	goto l
b9:
	hR = 0
	hS = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, aa, hP, hR)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hS != 0 {
		W = hS
		goto av
	}
	hT = 217
	aY = 0
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == aY {
		gk = I
		gl = hT
		gm = aa
		goto K
	}
	bi = I
	bj = aY
	bk = hT
	az = aa
	bl = aY
	bm = aY
	bn = hR
	bo = aY
	bp = aY
	goto h
ca:
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[76])))
	fr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[77])))
	oQ = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, oP, fr, oQ)
	a = m.M
	if bV == 0 {
		goto cc
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h5 {
		ak = bV
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = h5 + 1
	ak = bV
ay:
	oW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	oX = m.G28
	if oW == oX {
		goto cd
	}
	ic = -2147483646
	aZ = 0
	bW = ak
	id = b + 84
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oZ
	dv = Fn8850(m, bW, id, ic)
	a = m.M
	if aZ == 0 {
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	ih = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ih {
		goto az
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ii
	if ii != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
az:
	o0 = m.G5
	if dv != 0 {
		goto cf
	}
	ab = W
	ac = o0
	ad = 220
	ae = 0
	goto d
cb:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = m.G38
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	bT = Fn8850(m, oK, b+84, -2147483647)
	a = m.M
	Fn8835(m, dt)
	a = m.M
	du = 219
	oL = m.G5
	if bT == dt {
		ab = W
		ac = oL
		ad = du
		ae = dt
		goto d
	}
	bU = 0
	Fn8897(m, bT, bU, bU)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	oM = m.G5
	if 1073741823 < h2 {
		ab = W
		ac = oM
		ad = du
		ae = bU
		goto d
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h3
	oN = m.G5
	if h3 != 0 {
		ab = W
		ac = oN
		ad = du
		ae = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	oO = m.G5
	ab = W
	ac = oO
	ad = du
	ae = bU
	goto d
cc:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto cg
	}
	oR = m.G15
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.G5
	oU = m.Env.PyErr_GivenExceptionMatches(m, h6, oS)
	a = m.M
	if oU == 0 {
		m1 = oT
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	oV = m.G5
	h7 = Fn8866(m, fr)
	a = m.M
	if h7 == 0 {
		m1 = oV
		goto af
	}
	ak = h7
	goto ay
cd:
	fs = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < h8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = h8 + 1
ch:
	h9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < h9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = h9 + 1
ci:
	ia = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ia {
		goto aA
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ib
	if ib != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	ic = 3
	aZ = ft
	bW = fs
	id = b + 80
	goto ce
cf:
	o1 = m.G5
	ij = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ij {
		lJ = W
		lK = dv
		goto ag
	}
	o2 = m.G5
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = ik
	L = 0
	if ik == L {
		eb = W
		ec = L
		ed = l2
		ee = L
		ef = L
		eg = L
		eh = L
		ei = L
		ej = L
		ek = dv
		goto m
	}
	f = W
	g = L
	h = l2
	i = L
	j = L
	k = L
	l = L
	n = L
	o = L
	p = dv
	goto e
bV:
	p7 = m.G5
	if l2 == p7 {
		goto cj
	}
	jk = m.Env.PyObject_Size(m, l2)
	a = m.M
	fC = 0
	p8 = m.G5
	if jk == 16 {
		goto ck
	}
	if jk != -1 {
		goto cl
	}
	r = p8
	s = 229
	t = fC
	goto b
bW:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[80])))
	if pe == 0 {
		goto aB
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[81])))
	ph = m.G5
	a0 = Fn8848(m, pg)
	a = m.M
	if a0 != 0 {
		goto cm
	}
	r = ph
	s = 224
	t = fu
	goto b
bX:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o6
	o7 = m.G38
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	bX = Fn8850(m, o8, b+84, -2147483647)
	a = m.M
	Fn8835(m, dw)
	a = m.M
	dx = 223
	o9 = m.G5
	if bX == dw {
		r = o9
		s = dx
		t = dw
		goto b
	}
	bY = 0
	Fn8897(m, bX, bY, bY)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(bX)))
	pa = m.G5
	if 1073741823 < im {
		r = pa
		s = dx
		t = bY
		goto b
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = in
	pb = m.G5
	if in != 0 {
		r = pb
		s = dx
		t = bY
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	pc = m.G5
	r = pc
	s = dx
	t = bY
	goto b
aB:
	pp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[83])))
	it = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+52))
	iv = *(*int32)(unsafe.Add(a, uint32(it)+56))
	if iv == 0 {
		goto aC
	}
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if iw == 0 {
		goto aC
	}
	pq = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l3, fv)
	a = m.M
	al = pq
aD:
	pu = m.G5
	if al != 0 {
		goto cn
	}
	r = pu
	s = 225
	t = fu
	goto b
cm:
	io = m.Env.PyObject_IsInstance(m, l3, a0)
	a = m.M
	pi = m.G5
	if io == -1 {
		fY = pi
		fZ = a0
		f0 = 224
		goto M
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aE:
	if io != 0 {
		goto aB
	}
	dy = 224
	pj = m.G5
	bZ = m.Env.PyObject_Repr(m, l3)
	a = m.M
	if bZ == 0 {
		lE = pj
		lF = dy
		goto ai
	}
	dz = 0
	pk = m.G50
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	Fn8897(m, pl, bZ, dz)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(bZ)))
	pm = m.G5
	if 1073741823 < ir {
		r = pm
		s = dy
		t = dz
		goto b
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = is
	pn = m.G5
	if is != 0 {
		r = pn
		s = dy
		t = dz
		goto b
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	po = m.G5
	r = po
	s = dy
	t = dz
	goto b
aC:
	if iu == 0 {
		goto co
	}
	pr = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	if pr != 0 {
		ps = Fn8965(m, l3, fv)
		a = m.M
		al = ps
		goto aD
	}
co:
	pt = Fn8966(m, l3, fv)
	a = m.M
	al = pt
	goto aD
cn:
	pv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[84])))
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+52))
	iz = *(*int32)(unsafe.Add(a, uint32(ix)+56))
	if iz == 0 {
		goto aF
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if iA == 0 {
		goto aF
	}
	pw = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, l3, fw)
	a = m.M
	av = pw
aG:
	pA = m.G5
	if av != 0 {
		goto cp
	}
	fY = pA
	fZ = al
	f0 = 225
	goto M
aF:
	if iy == 0 {
		goto cq
	}
	px = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	if px != 0 {
		py = Fn8965(m, l3, fw)
		a = m.M
		av = py
		goto aG
	}
cq:
	pz = Fn8966(m, l3, fw)
	a = m.M
	av = pz
	goto aG
cp:
	pB = m.G5
	aB = Fn8967(m, al, av)
	a = m.M
	if aB == 0 {
		fV = al
		fW = 225
		fX = av
		ep = pB
		goto N
	}
	iB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iB {
		goto aH
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iC
	if iC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	iD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iD {
		goto aI
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iE
	if iE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	pC = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[85])))
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+52))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+56))
	if iH == 0 {
		goto aJ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if iI == 0 {
		goto aJ
	}
	pD = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, l3, fx)
	a = m.M
	aw = pD
aK:
	iJ = 0
	pH = m.G5
	if aw != 0 {
		goto cr
	}
	cA = pH
	cB = 226
	cC = aB
	cD = iJ
	goto l
aJ:
	if iG == 0 {
		goto cs
	}
	pE = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if pE != 0 {
		pF = Fn8965(m, l3, fx)
		a = m.M
		aw = pF
		goto aK
	}
cs:
	pG = Fn8966(m, l3, fx)
	a = m.M
	aw = pG
	goto aK
cr:
	pI = m.G5
	ax = Fn8967(m, aB, aw)
	a = m.M
	if ax == 0 {
		iK = 0
		na = pI
		nb = 225
		nc = aB
		nd = iK
		ne = iK
		nf = iJ
		ng = aw
		goto bI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iL {
		goto aL
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iM
	if iM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aL:
	iN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iN {
		goto aM
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iO
	if iO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aM:
	iP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+56))
	if iQ == 0 {
		goto ct
	}
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	if iR != 0 {
		goto cu
	}
ct:
	pJ = *(*int32)(unsafe.Add(a, uint32(iP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pJ
	pK = m.G1
	pL = m.G13
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, pK+52105, b+64)
	a = m.M
	pO = m.G5
	f1 = pO
	lG = ax
	lH = 226
	lI = 0
	goto ah
cu:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[86])))
	pR = m.G5
	a1 = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l3, pQ)
	a = m.M
	if a1 == 0 {
		fY = pR
		fZ = ax
		f0 = 226
		goto M
	}
	pS = m.G5
	aC = Fn8967(m, ax, a1)
	a = m.M
	if aC == 0 {
		fV = ax
		fW = 226
		fX = a1
		ep = pS
		goto N
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iS {
		goto aN
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iT
	if iT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	iU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iU {
		goto aO
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iV
	if iV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aO:
	iW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iW {
		goto aP
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = iX
	if iX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	iY = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[76])))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[77])))
	pU = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pT, fy, pU)
	a = m.M
	if b0 == 0 {
		goto cv
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iZ {
		am = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iZ + 1
	am = b0
aQ:
	p0 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[87])))
	p1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if i3 == 0 {
		goto cw
	}
	p2 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, am, i2)
	a = m.M
	an = p2
cx:
	i4 = m.G5
	if an != 0 {
		goto cy
	}
	ge = i4
	gf = am
	gg = aC
	gh = 227
	gi = 0
	gj = i4
	goto L
cv:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto cz
	}
	pV = m.G15
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.G5
	pY = m.Env.PyErr_GivenExceptionMatches(m, i0, pW)
	a = m.M
	if pY == 0 {
		eo = pX
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	pZ = m.G5
	i1 = Fn8866(m, fy)
	a = m.M
	if i1 == 0 {
		eo = pZ
		goto O
	}
	am = i1
	goto aQ
cw:
	p3 = m.Env.PyObject_GetAttr(m, am, i2)
	a = m.M
	an = p3
	goto cx
cy:
	i5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i5 {
		goto aR
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i6
	if i6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	p4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p5 = m.G28
	if p4 == p5 {
		goto cA
	}
	a2 = 0
	jb = -2147483647
	b1 = an
	jc = b + 84
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	dA = Fn8850(m, b1, jc, jb)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jd {
		goto Q
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = je
	if je != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Q:
	jf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jf {
		goto aS
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jg
	if jg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aS:
	p6 = m.G5
	if dA == 0 {
		eo = p6
		goto O
	}
	jh = m.G5
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if ji <= 1073741823 {
		goto cC
	}
	aD = 0
	f = jh
	g = aD
	h = aC
	i = aD
	j = aD
	k = aD
	l = aD
	n = aD
	o = aD
	p = dA
	goto e
cA:
	fz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < i7 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = i7 + 1
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < i8 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = i8 + 1
cE:
	i9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i9 {
		goto aT
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ja
	if ja != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	a2 = fA
	jb = 2
	b1 = fz
	jc = b + 80
	goto cB
cC:
	fB = m.G5
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = jj
	N = 0
	if jj == N {
		eb = fB
		ec = N
		ed = aC
		ee = N
		ef = N
		eg = N
		eh = N
		ei = N
		ej = N
		ek = dA
		goto m
	}
	f = fB
	g = N
	h = aC
	i = N
	j = N
	k = N
	l = N
	n = N
	o = N
	p = dA
	goto e
cj:
	aE = 0
	dG = m.G5
	if l4 == dG {
		f = dG
		g = aE
		h = dG
		i = aE
		j = aE
		k = aE
		l = aE
		n = aE
		o = aE
		p = dG
		goto e
	}
	jN = m.Env.PyObject_Size(m, l4)
	a = m.M
	fH = 0
	qI = m.G5
	if jN == 6 {
		goto cF
	}
	if jN != -1 {
		goto cG
	}
	af = qI
	aq = 234
	ar = fH
f:
	aR = af
	aS = af
	aT = af
	aU = aq
	aV = ar
	goto g
ck:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[80])))
	if qi == 0 {
		goto aU
	}
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[81])))
	ql = m.G5
	a3 = Fn8848(m, qk)
	a = m.M
	if a3 != 0 {
		goto cH
	}
	r = ql
	s = 231
	t = fC
	goto b
cl:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qa
	qb = m.G38
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	b2 = Fn8850(m, qc, b+84, -2147483647)
	a = m.M
	Fn8835(m, dB)
	a = m.M
	dC = 230
	qd = m.G5
	if b2 == dB {
		r = qd
		s = dC
		t = dB
		goto b
	}
	b3 = 0
	Fn8897(m, b2, b3, b3)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b2)))
	qe = m.G5
	if 1073741823 < jl {
		r = qe
		s = dC
		t = b3
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jm
	qf = m.G5
	if jm != 0 {
		r = qf
		s = dC
		t = b3
		goto b
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	qg = m.G5
	r = qg
	s = dC
	t = b3
	goto b
aU:
	js = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[76])))
	fD = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[77])))
	qu = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, qt, fD, qu)
	a = m.M
	if b5 == 0 {
		goto cI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jt {
		ao = b5
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jt + 1
	ao = b5
aV:
	qA = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[87])))
	qB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if jx == 0 {
		goto cJ
	}
	qC = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, ao, jw)
	a = m.M
	ap = qC
cK:
	qE = m.G5
	if ap != 0 {
		goto cL
	}
	fV = 0
	fW = 232
	fX = ao
	ep = qE
	goto N
cH:
	jn = m.Env.PyObject_IsInstance(m, l2, a3)
	a = m.M
	qm = m.G5
	if jn == -1 {
		ex = qm
		ey = 231
		ez = a3
		goto C
	}
	jo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jo {
		goto aW
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jp
	if jp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aW:
	if jn != 0 {
		goto aU
	}
	dD = 231
	qn = m.G5
	b4 = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if b4 == 0 {
		lE = qn
		lF = dD
		goto ai
	}
	dE = 0
	qo = m.G50
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	Fn8897(m, qp, b4, dE)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	qq = m.G5
	if 1073741823 < jq {
		r = qq
		s = dD
		t = dE
		goto b
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jr
	qr = m.G5
	if jr != 0 {
		r = qr
		s = dD
		t = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	qs = m.G5
	r = qs
	s = dD
	t = dE
	goto b
cI:
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju == 0 {
		goto cM
	}
	qv = m.G15
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.G5
	qy = m.Env.PyErr_GivenExceptionMatches(m, ju, qw)
	a = m.M
	if qy == 0 {
		lD = qx
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	qz = m.G5
	jv = Fn8866(m, fD)
	a = m.M
	if jv == 0 {
		lD = qz
		goto aj
	}
	ao = jv
	goto aV
cJ:
	qD = m.Env.PyObject_GetAttr(m, ao, jw)
	a = m.M
	ap = qD
	goto cK
cL:
	jy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jy {
		goto aX
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jz
	if jz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	qF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qG = m.G28
	if qF == qG {
		goto cN
	}
	jE = b + 84
	b6 = ap
	a4 = 0
	jF = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	dF = Fn8850(m, b6, jE, jF)
	a = m.M
	if a4 == 0 {
		goto R
	}
	jG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jG {
		goto R
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jH
	if jH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	jI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jI {
		goto aY
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jJ
	if jJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aY:
	qH = m.G5
	if dF != 0 {
		goto cP
	}
	r = qH
	s = 232
	t = 0
	goto b
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < jA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = jA + 1
cQ:
	jB = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < jB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = jB + 1
cR:
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto aZ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD
	if jD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	jE = b + 80
	b6 = fE
	a4 = fF
	jF = 2
	goto cO
cP:
	jK = m.G5
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < jL {
		lJ = jK
		lK = dF
		goto ag
	}
	fG = m.G5
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = jM
	O = 0
	if jM == O {
		eb = fG
		ec = O
		ed = l2
		ee = O
		ef = O
		eg = O
		eh = O
		ei = O
		ej = O
		ek = dF
		goto m
	}
	f = fG
	g = O
	h = l2
	i = O
	j = O
	k = O
	l = O
	n = O
	o = O
	p = dF
	goto e
i:
	kj = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[69])))
	kk = Fn8970(m, rp, Q)
	a = m.M
	kl = 238
	rq = m.G5
	if kk < kj {
		c = rq
		d = kl
		e = kj
		goto a
	}
	if kk == 0 {
		goto cS
	}
	km = 0
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[89])))
	kn = Fn8971(m, Q, rs)
	a = m.M
	rt = m.G5
	if kn < km {
		c = rt
		d = kl
		e = km
		goto a
	}
	if kn != 0 {
		goto cT
	}
cS:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rv
	rw = m.G38
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	cf = Fn8850(m, rx, b+84, -2147483647)
	a = m.M
	Fn8835(m, dY)
	a = m.M
	dZ = 239
	ry = m.G5
	if cf == dY {
		c = ry
		d = dZ
		e = dY
		goto a
	}
	cg = 0
	Fn8897(m, cf, cg, cg)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(cf)))
	rz = m.G5
	if 1073741823 < ko {
		c = rz
		d = dZ
		e = cg
		goto a
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kp
	rA = m.G5
	if kp != 0 {
		c = rA
		d = dZ
		e = cg
		goto a
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	rB = m.G5
	c = rB
	d = dZ
	e = cg
	goto a
cF:
	jQ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	qR = m.G21
	if jQ == qR {
		goto cU
	}
	qS = m.G20
	if jQ != qS {
		goto cV
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jR != 6 {
		b9 = jR
		goto a0
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jT {
		fI = jS
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jT + 1
	qT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fI = qT
cW:
	dK = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jU {
		fJ = fI
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jU + 1
	qU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fJ = qU
cX:
	dL = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jV {
		fK = fJ
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jV + 1
	qV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fK = qV
cY:
	dM = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jW {
		fL = fK
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jW + 1
	qW = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	fL = qW
cZ:
	dN = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < jX {
		jY = fL
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = jX + 1
	qX = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	jY = qX
c0:
	dO = *(*int32)(unsafe.Add(a, uint32(jY)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jZ {
		P = dK
		Q = dJ
		R = dL
		S = dO
		T = dN
		U = dM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jZ + 1
	P = dK
	Q = dJ
	R = dL
	S = dO
	T = dN
	U = dM
	goto i
cG:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dH
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qK
	qL = m.G38
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	b7 = Fn8850(m, qM, b+84, -2147483647)
	a = m.M
	Fn8835(m, dH)
	a = m.M
	dI = 235
	qN = m.G5
	if b7 == dH {
		af = qN
		aq = dI
		ar = dH
		goto f
	}
	b8 = 0
	Fn8897(m, b7, b8, b8)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b7)))
	qO = m.G5
	if 1073741823 < jO {
		af = qO
		aq = dI
		ar = b8
		goto f
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jP
	qP = m.G5
	if jP != 0 {
		af = qP
		aq = dI
		ar = b8
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	qQ = m.G5
	af = qQ
	aq = dI
	ar = b8
	goto f
cV:
	q8 = m.G5
	J = m.Env.PyObject_GetIter(m, l4)
	a = m.M
	if J != 0 {
		goto c1
	}
	af = q8
	aq = 236
	ar = fH
	goto f
c2:
	dP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	j4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < j4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = j4 + 1
c3:
	dQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < j5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j5 + 1
c4:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	j6 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < j6 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = j6 + 1
c5:
	dS = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	j7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < j7 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = j7 + 1
c6:
	dT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	j8 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j8 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j8 + 1
c7:
	dU = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	j9 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < j9 {
		P = dQ
		Q = dP
		R = dR
		S = dU
		T = dT
		U = dS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = j9 + 1
	P = dQ
	Q = dP
	R = dR
	S = dU
	T = dT
	U = dS
	goto i
a0:
	if b9 < 7 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	qY = m.G1
	qZ = m.G38
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, qY+88972, b+16)
	a = m.M
	q2 = m.G5
	af = q2
	aq = 236
	ar = fH
	goto f
cU:
	j0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j0 == 6 {
		goto c2
	}
	b9 = j0
	goto a0
c8:
	fM = 0
	j1 = 236
	q3 = m.G5
	if b9 < fM {
		af = q3
		aq = j1
		ar = fM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	j2 = m.G1
	if b9 == 1 {
		goto c9
	}
	j3 = 18628
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2 + j3
	q4 = m.G38
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, j2+37992, b+32)
	a = m.M
	q7 = m.G5
	af = q7
	aq = j1
	ar = fM
	goto f
c9:
	j3 = 89434
	goto da
c1:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ra)+112))
	ca = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ca != 0 {
		goto db
	}
	cb = 0
	cd = q9 + 18628
	ce = cb
	a6 = cb
	a7 = cb
	a8 = cb
	a9 = cb
n:
	kg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kg {
		goto a1
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kh
	if kh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a1:
	rj = Fn8969(m)
	a = m.M
	if rj != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	rk = m.G1
	rl = m.G38
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_Format(m, rm, rk+37992, b+48)
	a = m.M
dc:
	ki = 236
	dW = 0
	dX = m.G5
	if ca != 0 {
		bi = dX
		bj = a6
		bk = ki
		az = ca
		bl = dW
		bm = a7
		bn = dW
		bo = a8
		bp = a9
		goto h
	}
	gp = dX
	gq = a6
	gr = dX
	gs = ki
	gt = a7
	gu = dW
	gv = a8
	gw = a9
	gx = dX
	gy = dW
	goto bJ
db:
	rb = m.G1
	fN = 0
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aG != 0 {
		goto dd
	}
	ka = rb + 89434
	kb = 1
	kc = 0
de:
	kd = 0
	cd = ka
	ce = kb
	a6 = kc
	a7 = fN
	a8 = kd
	a9 = kd
	goto n
df:
	rd = m.G1
	cc = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cc != 0 {
		goto dg
	}
	cd = rd + 18628
	ce = 3
	a6 = aG
	a7 = fN
	a8 = 0
	a9 = a5
	goto n
dd:
	rc = m.G1
	a5 = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a5 != 0 {
		goto df
	}
	ka = rc + 18628
	kb = 2
	kc = aG
	goto de
dg:
	re = m.G1
	dV = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if dV == 0 {
		cd = re + 18628
		ce = 4
		a6 = aG
		a7 = fN
		a8 = cc
		a9 = a5
		goto n
	}
	rf = m.G1
	fO = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if fO == 0 {
		cd = rf + 18628
		ce = 5
		a6 = aG
		a7 = dV
		a8 = cc
		a9 = a5
		goto n
	}
	rg = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	rh = Fn8968(m, rg, 6)
	a = m.M
	ri = m.G5
	if !(0 <= rh) {
		bi = ri
		bj = aG
		bk = 236
		az = ca
		bl = fO
		bm = dV
		bn = J
		bo = cc
		bp = a5
		goto h
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto a2
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a2:
	P = aG
	Q = ca
	R = a5
	S = fO
	T = dV
	U = cc
	goto i
cT:
	kq = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[69])))
	kr = Fn8970(m, rD, P)
	a = m.M
	ks = 240
	rE = m.G5
	if kr < kq {
		c = rE
		d = ks
		e = kq
		goto a
	}
	if kr == 0 {
		goto dh
	}
	kt = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[92])))
	ku = Fn8972(m, P, rG)
	a = m.M
	rH = m.G5
	if ku < kt {
		c = rH
		d = ks
		e = kt
		goto a
	}
	if ku != 0 {
		goto di
	}
dh:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rJ
	rK = m.G38
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	ch = Fn8850(m, rL, b+84, -2147483647)
	a = m.M
	Fn8835(m, d0)
	a = m.M
	d1 = 241
	rM = m.G5
	if ch == d0 {
		c = rM
		d = d1
		e = d0
		goto a
	}
	ci = 0
	Fn8897(m, ch, ci, ci)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(ch)))
	rN = m.G5
	if 1073741823 < kv {
		c = rN
		d = d1
		e = ci
		goto a
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kw
	rO = m.G5
	if kw != 0 {
		c = rO
		d = d1
		e = ci
		goto a
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	rP = m.G5
	c = rP
	d = d1
	e = ci
	goto a
di:
	kx = 0
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[69])))
	ky = Fn8970(m, rR, R)
	a = m.M
	kz = 242
	rS = m.G5
	if ky < kx {
		c = rS
		d = kz
		e = kx
		goto a
	}
	if ky == 0 {
		goto dj
	}
	kA = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[92])))
	kB = Fn8972(m, R, rU)
	a = m.M
	rV = m.G5
	if kB < kA {
		c = rV
		d = kz
		e = kA
		goto a
	}
	if kB != 0 {
		goto dk
	}
dj:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rX
	rY = m.G38
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	cj = Fn8850(m, rZ, b+84, -2147483647)
	a = m.M
	Fn8835(m, d2)
	a = m.M
	d3 = 243
	r0 = m.G5
	if cj == d2 {
		c = r0
		d = d3
		e = d2
		goto a
	}
	ck = 0
	Fn8897(m, cj, ck, ck)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(cj)))
	r1 = m.G5
	if 1073741823 < kC {
		c = r1
		d = d3
		e = ck
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kD
	r2 = m.G5
	if kD != 0 {
		c = r2
		d = d3
		e = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	r3 = m.G5
	c = r3
	d = d3
	e = ck
	goto a
dk:
	kE = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[69])))
	kF = Fn8970(m, r5, U)
	a = m.M
	kG = 244
	r6 = m.G5
	if kF < kE {
		c = r6
		d = kG
		e = kE
		goto a
	}
	if kF == 0 {
		goto dl
	}
	kH = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[95])))
	kI = Fn8972(m, U, r8)
	a = m.M
	r9 = m.G5
	if kI < kH {
		c = r9
		d = kG
		e = kH
		goto a
	}
	if kI != 0 {
		goto dm
	}
dl:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sb
	sc = m.G38
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	cl = Fn8850(m, sd, b+84, -2147483647)
	a = m.M
	Fn8835(m, d4)
	a = m.M
	d5 = 245
	se = m.G5
	if cl == d4 {
		c = se
		d = d5
		e = d4
		goto a
	}
	cm = 0
	Fn8897(m, cl, cm, cm)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	sf = m.G5
	if 1073741823 < kJ {
		c = sf
		d = d5
		e = cm
		goto a
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kK
	sg = m.G5
	if kK != 0 {
		c = sg
		d = d5
		e = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	sh = m.G5
	c = sh
	d = d5
	e = cm
	goto a
dm:
	kL = 0
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[69])))
	kM = Fn8970(m, sj, T)
	a = m.M
	kN = 246
	sk = m.G5
	if kM < kL {
		c = sk
		d = kN
		e = kL
		goto a
	}
	if kM == 0 {
		goto dn
	}
	kO = 0
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[95])))
	kP = Fn8972(m, T, sm)
	a = m.M
	sn = m.G5
	if kP < kO {
		c = sn
		d = kN
		e = kO
		goto a
	}
	if kP != 0 {
		goto do
	}
dn:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sp
	sq = m.G38
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	cn = Fn8850(m, sr, b+84, -2147483647)
	a = m.M
	Fn8835(m, d6)
	a = m.M
	d7 = 247
	ss = m.G5
	if cn == d6 {
		c = ss
		d = d7
		e = d6
		goto a
	}
	co = 0
	Fn8897(m, cn, co, co)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	st = m.G5
	if 1073741823 < kQ {
		c = st
		d = d7
		e = co
		goto a
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kR
	su = m.G5
	if kR != 0 {
		c = su
		d = d7
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	sv = m.G5
	c = sv
	d = d7
	e = co
	goto a
do:
	kS = 0
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[69])))
	kT = Fn8970(m, sx, S)
	a = m.M
	kU = 248
	sy = m.G5
	if kT < kS {
		c = sy
		d = kU
		e = kS
		goto a
	}
	if kT == 0 {
		goto dp
	}
	fP = 0
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[98])))
	kV = Fn8971(m, S, sA)
	a = m.M
	sB = m.G5
	if kV < fP {
		c = sB
		d = kU
		e = fP
		goto a
	}
	if kV != 0 {
		goto dq
	}
dp:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sD
	sE = m.G38
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	cp = Fn8850(m, sF, b+84, -2147483647)
	a = m.M
	Fn8835(m, d8)
	a = m.M
	d9 = 249
	sG = m.G5
	if cp == d8 {
		c = sG
		d = d9
		e = d8
		goto a
	}
	cq = 0
	Fn8897(m, cp, cq, cq)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(cp)))
	sH = m.G5
	if 1073741823 < kW {
		c = sH
		d = d9
		e = cq
		goto a
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kX
	sI = m.G5
	if kX != 0 {
		c = sI
		d = d9
		e = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	sJ = m.G5
	c = sJ
	d = d9
	e = cq
	goto a
dq:
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[100])))
	sM = m.G5
	ba = Fn8973(m, U, sL, 8)
	a = m.M
	if ba == 0 {
		c = sM
		d = 250
		e = fP
		goto a
	}
	fQ = m.G5
	kY = 0
	as = Fn8974(m, ba, T, kY)
	a = m.M
	if as == 0 {
		br = fQ
		bs = P
		bt = b
		bu = fQ
		bv = 250
		bw = q
		bx = Q
		by = 0
		bz = R
		bA = S
		bB = T
		bC = U
		bD = kY
		bE = fQ
		bF = ba
		goto I
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kZ {
		goto a3
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k0
	if k0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a3:
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[101])))
	sP = m.G5
	aH = m.Env.PyNumber_Lshift(m, Q, sO)
	a = m.M
	if aH == 0 {
		c = sP
		d = 251
		e = as
		goto a
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[102])))
	k1 = 251
	sS = m.G5
	bb = m.Env.PyNumber_Lshift(m, P, sR)
	a = m.M
	if bb == 0 {
		en = sS
		lA = k1
		lB = aH
		goto ak
	}
	fR = 0
	sT = m.G5
	aI = Fn8974(m, aH, bb, fR)
	a = m.M
	if aI == fR {
		em = sT
		lw = k1
		lx = aH
		ly = fR
		lz = bb
		goto al
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < k2 {
		goto a4
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = k3
	if k3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	k4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k4 {
		goto a5
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k5
	if k5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a5:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[103])))
	sW = m.G5
	bc = m.Env.PyNumber_Lshift(m, R, sV)
	a = m.M
	if bc != 0 {
		goto dr
	}
	li = 0
	lj = 252
	lk = aI
	ll = sW
ds:
	fT = 0
	lq = li
	lr = lj
	ls = fT
	lt = lk
	lu = fT
	el = ll
	lv = fT
	goto am
dt:
	lm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lm {
		goto a6
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ln
	if ln != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a6:
	fU = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(fU)))
	if lo <= 1073741823 {
		goto du
	}
	f = fU
	g = P
	h = fU
	i = Q
	j = as
	k = R
	l = S
	n = T
	o = U
	p = ea
	goto e
dr:
	sX = m.G5
	k6 = 0
	aJ = Fn8974(m, aI, bc, k6)
	a = m.M
	if aJ == 0 {
		k7 = 0
		lq = k6
		lr = 251
		ls = k7
		lt = aI
		lu = k7
		el = sX
		lv = bc
		goto am
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k8 {
		goto a7
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k9
	if k9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto a8
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a8:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[104])))
	lc = 252
	s0 = m.G5
	bd = Fn8973(m, as, sZ, 48)
	a = m.M
	if bd == 0 {
		en = s0
		lA = lc
		lB = aJ
		goto ak
	}
	fS = 0
	s1 = m.G5
	be = Fn8974(m, aJ, bd, fS)
	a = m.M
	if be == fS {
		em = s1
		lw = lc
		lx = aJ
		ly = fS
		lz = bd
		goto al
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ld {
		goto a9
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = le
	if le != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a9:
	lf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lf {
		goto ba
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg
	if lg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ba:
	s2 = m.G5
	lh = 0
	ea = Fn8974(m, be, S, lh)
	a = m.M
	if ea != 0 {
		goto dt
	}
	li = lh
	lj = 252
	lk = be
	ll = s2
	goto ds
du:
	cr = m.G5
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lp
	if lp != 0 {
		f = cr
		g = P
		h = cr
		i = Q
		j = as
		k = R
		l = S
		n = T
		o = U
		p = ea
		goto e
	}
	eb = cr
	ec = P
	ed = cr
	ee = Q
	ef = as
	eg = R
	eh = S
	ei = T
	ej = U
	ek = ea
	goto m
bQ:
	if lL == 0 {
		goto bb
	}
	lM = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[76])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[105])))
	s7 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, s6, f3, s7)
	a = m.M
	if cs == 0 {
		goto dv
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lN {
		aL = cs
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lN + 1
	aL = cs
bc:
	lQ = 0
	lR = Fn8975(m, p, aL)
	a = m.M
	if lQ <= lR {
		goto dw
	}
	br = f
	bs = g
	bt = b
	bu = h
	bv = 253
	bw = q
	bx = i
	by = j
	bz = k
	bA = l
	bB = n
	bC = o
	bD = lQ
	bE = p
	bF = aL
	goto I
dx:
	tf = m.G5
	if l6 != tf {
		goto dy
	}
	ay = p
S:
	t3 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[106])))
	mM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mM {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = mM + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	mN = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	ev = m.Env.PyObject_VectorcallMethod(m, t5, b+80, int32(-2147483644), int32(0))
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mO {
		goto bd
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mP
	if mP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bd:
	if ev != 0 {
		goto dA
	}
	u = f
	v = g
	w = ay
	x = b
	y = h
	z = 264
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tc
	eq = 254
	td = m.G38
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	ct = Fn8850(m, te, b+84, -2147483647)
	a = m.M
	if ct != 0 {
		goto dB
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = eq
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dv:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto be
	}
	s8 = m.G15
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_GivenExceptionMatches(m, lO, s9)
	a = m.M
	if ta != 0 {
		goto dC
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
be:
	lP = Fn8866(m, f3)
	a = m.M
	if lP != 0 {
		aL = lP
		goto bc
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = f2
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dw:
	lS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lS {
		goto bf
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lT
	if lT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	if lR != 0 {
		goto dx
	}
	goto bb
dB:
	lU = 0
	Fn8897(m, ct, lU, lU)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if !(lV <= 1073741823) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = eq
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lW
	if lW != 0 {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = eq
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	u = f
	v = g
	w = p
	x = b
	y = h
	z = eq
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bg:
	u = f
	v = g
	w = p
	x = b
	y = h
	z = 259
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dy:
	lX = 256
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[110])))
	lY = Fn8970(m, th, l6)
	a = m.M
	if !(0 <= lY) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = lX
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	if lY == 0 {
		goto bh
	}
	ti = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[100])))
	tj = m.G5
	if aM == tj {
		goto bi
	}
	if l6 == aM {
		goto o
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tk = m.G27
	if lZ != tk {
		goto dD
	}
	tl = Fn8976(m, l6, aM)
	a = m.M
	ga = tl
dE:
	if 0 <= ga {
		mg = ga
		goto bj
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = lX
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
o:
	ml = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[76])))
	gb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[111])))
	ty = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, tx, gb, ty)
	a = m.M
	if cy == 0 {
		goto dF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mm {
		aN = cy
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mm + 1
	aN = cy
bk:
	H = Fn8977(m, p, aN, 1)
	a = m.M
	if H != 0 {
		goto dG
	}
	br = f
	bs = g
	bt = b
	bu = h
	bv = 259
	bw = q
	bx = i
	by = j
	bz = k
	bA = l
	bB = n
	bC = o
	bD = 0
	bE = p
	bF = aN
	goto I
bh:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mh
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tu
	tv = m.G38
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	cx = Fn8850(m, tw, b+84, -2147483647)
	a = m.M
	Fn8835(m, mh)
	a = m.M
	es = 257
	if cx != 0 {
		goto dH
	}
	u = f
	v = g
	w = p
	x = b
	y = h
	z = es
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bj:
	if mg != 0 {
		goto o
	}
	goto bh
p:
	mg = base.B2i32(er < 1)
	goto bj
T:
	if cw == 0 {
		goto o
	}
	if cu&2 != 0 {
		goto dI
	}
	mf = cw
dJ:
	er = mf
	goto p
dK:
	tr = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	cw = tr - ts
	goto T
bi:
	tp = m.Env.PyObject_RichCompare(m, l6, aM, int32(1))
	a = m.M
	tq = Fn8958(m, tp)
	a = m.M
	ga = tq
	goto dE
dD:
	tm = m.G26
	if lZ != tm {
		goto bi
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if cu != f4 {
		goto dL
	}
	cv = int32(uint32(cu) >> 3)
dM:
	if cv == 0 {
		goto o
	}
	if cv == 1 {
		goto dK
	}
	md = cv<<2 + 8
	f6 = l6 + md
	f7 = aM + md
	f8 = cv
dN:
	tn = *(*int32)(unsafe.Add(a, uint32(f6)))
	to = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = tn - to
	if uint32(f8) < 2 {
		cw = f9
		goto T
	}
	me = -4
	if f9 == 0 {
		f6 = f6 + me
		f7 = f7 + me
		f8 = f8 + -1
		goto dN
	}
	cw = f9
	goto T
dL:
	l8 = 3
	f5 = cu & l8
	l9 = f4 & l8
	if !(uint32(f5) <= uint32(l9)) {
		er = -1
		goto p
	}
	if !(uint32(l9) <= uint32(f5)) {
		er = 1
		goto p
	}
	ma = 3
	mb = int32(uint32(cu) >> (uint(ma) % 32))
	mc = (mb - int32(uint32(f4)>>(uint(ma)%32))) * (1 - f5)
	if mc != 0 {
		er = mc
		goto p
	}
	cv = mb
	goto dM
dI:
	mf = 0 - cw
	goto dJ
dH:
	mi = 0
	Fn8897(m, cx, mi, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if !(mj <= 1073741823) {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = es
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mk
	if mk != 0 {
		u = f
		v = g
		w = p
		x = b
		y = h
		z = es
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	u = f
	v = g
	w = p
	x = b
	y = h
	z = es
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dF:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto dO
	}
	tz = m.G15
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, mn, tA)
	a = m.M
	if tB == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	mo = Fn8866(m, gb)
	a = m.M
	if mo == 0 {
		goto bg
	}
	aN = mo
	goto bk
dG:
	mp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mp {
		goto bl
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mq
	if mq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	mr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mr {
		goto bm
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ms
	if ms != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bm:
	tC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	tD = m.G26
	tE = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[113])))
	if tC != tD {
		goto dP
	}
	tF = m.G5
	if X == tF {
		goto U
	}
	mt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 15 < uint32(mt) {
		goto dQ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	mu = tG * (1 - mt&3)
	if mu != 0 {
		goto dR
	}
	mv = *(*int32)(unsafe.Add(a, uint32(X)))
	if mv <= 1073741823 {
		goto dS
	}
	aO = X
j:
	if aO == 0 {
		goto bn
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(H)))
	gd = t0
	et = aO
dT:
	if 1073741823 < gd {
		ai = et
		goto q
	}
	mH = gd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mH
	if mH != 0 {
		ai = et
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ai = et
q:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[114])))
	bf = m.Env.PyNumber_Lshift(m, l6, t2)
	a = m.M
	if bf != 0 {
		goto dU
	}
	u = f
	v = g
	w = ai
	x = b
	y = h
	z = 263
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
bo:
	*(*int32)(unsafe.Add(a, uint32(H))) = gc
	gd = gc
	et = H
	goto dT
bn:
	u = f
	v = g
	w = H
	x = b
	y = h
	z = 261
	A = q
	B = i
	C = j
	D = k
	E = l
	F = n
	G = o
	goto c
dP:
	tZ = m.Env.PyNumber_InPlaceOr(m, H, X)
	a = m.M
	aO = tZ
	goto j
U:
	tM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(tM)+48))
	if mC == 0 {
		goto r
	}
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+60))
	if mD == 0 {
		goto r
	}
	tN = m.G43
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, H, X)
	a = m.M
	if tN != mE {
		aO = mE
		goto j
	}
	tO = m.G43
	mF = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < mF {
		goto r
	}
	tP = m.G43
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = mG
	if mG != 0 {
		goto r
	}
	tQ = m.G43
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15740
	tR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+12))
	tT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tS
	tV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	tW = m.G13
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+89279, b)
	a = m.M
	goto bn
bp:
	tK = m.G26
	mA = *(*int32)(unsafe.Add(a, uint32(tK)+48))
	if mA == 0 {
		goto U
	}
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+60))
	if mB == 0 {
		goto U
	}
	tL = m.T0[mB].(func(*base.Module, int32, int32) int32)(m, H, X)
	a = m.M
	aO = tL
	goto j
dQ:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if tJ&1 == 0 {
		goto bp
	}
	mz = *(*int32)(unsafe.Add(a, uint32(H)))
	if mz <= 1073741823 {
		goto dV
	}
	ai = H
	goto q
dR:
	mw = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 15 < uint32(mw) {
		goto bp
	}
	tH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	mx = tH * (1 - mw&3)
	if mx != 0 {
		goto dW
	}
	my = *(*int32)(unsafe.Add(a, uint32(H)))
	if my <= 1073741823 {
		goto dX
	}
	ai = H
	goto q
dS:
	*(*int32)(unsafe.Add(a, uint32(X))) = mv + 1
	aO = X
	goto j
dW:
	tI = m.Env.PyLong_FromSsize_t(m, mx|mu)
	a = m.M
	aO = tI
	goto j
dX:
	gc = my + 1
	goto bo
dV:
	gc = mz + 1
	goto bo
dU:
	eu = Fn8974(m, ai, bf, 1)
	a = m.M
	if eu == 0 {
		cz = 0
		eA = o
		eB = f
		eC = cz
		eD = l
		eE = n
		eF = k
		eG = h
		eH = 263
		eI = j
		eJ = cz
		eK = cz
		bq = bf
		eL = cz
		eM = ai
		eN = cz
		eO = g
		eP = i
		goto D
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mI {
		goto bq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mJ
	if mJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bq:
	mK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mK {
		ay = eu
		goto S
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mL
	if mL != 0 {
		ay = eu
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ay = eu
	goto S
dA:
	mQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < mQ {
		goto br
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = mR
	if mR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
br:
	t6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[106])))
	mS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mS {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mS + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l7
	mT = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	ew = m.Env.PyObject_VectorcallMethod(m, t8, b+80, int32(-2147483644), int32(0))
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mU {
		goto bs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mV
	if mV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bs:
	if ew == 0 {
		u = f
		v = g
		w = ay
		x = b
		y = h
		z = 265
		A = q
		B = i
		C = j
		D = k
		E = l
		F = n
		G = o
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < mW {
		goto bt
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = mX
	if mX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bt:
	mY = m.G5
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < mZ {
		dp = f
		bH = g
		dq = ay
		gP = b
		bI = h
		gQ = mY
		bJ = i
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto V
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = mZ + 1
	dp = f
	bH = g
	dq = ay
	gP = b
	bI = h
	gQ = m0
	bJ = i
	bK = j
	bL = k
	bM = l
	bN = n
	bO = o
	goto V
}
func Fn9450(m *base.Module) int32 {
	a := m.M
	var da, b, bc, c, H, db, dc, dd, de, df, dg, dh, bd, aF, di, dj int32
	var dk, dl, be, ak, dm, dn, do, dp, dq, bf, aG, dr, ds, dt, du, bg int32
	var A, dv, dw, dx, dy, dz, dA, dB, dC, bh, aH, dD, dE, dF, dG, bi int32
	var bj, a8, dH, dI, dJ, bk, aI, dK, dL, dM, dN, bl, aJ, dO, dP, dQ int32
	var dR, bm, aK, dS, dT, dU, dV, bn, I, dW, dX, dY, dZ, d0, d1, d2 int32
	var bo, W, d3, d4, d5, d6, d7, d8, bp, X, d9, ea, eb, ec, ed, ee int32
	var bq, J, ef, eg, eh, ei, ej, ek, el, br, K, em, en, eo, bs, ep int32
	var eq, er, bt, L, es, et, eu, ev, ew, ex, ey, bu, N, ez, eA, eB int32
	var eC, eD, eE, eF, bv, w, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bw int32
	var f, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var bx, q, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, by, al, fe, ff int32
	var fg, fh, fi, bz, Y, fj, fk, fl, fm, fn, fo, bA, aL, fp, fq, fr int32
	var fs, bB, am, ft, fu, fv, fw, fx, bC, B, fy, fz, fA, fB, fC, fD int32
	var fE, fF, bD, i, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, bE, an, fV, fW, fX, fY, fZ, bF, l, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bG, p, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, bH, Z, gr, gs, gt, gu, gv, gw int32
	var bI, aM, gx, gy, gz, gA, bJ, ao, gB, gC, gD, gE, gF, bK, r, gG int32
	var gH, gI, bL, bM, gJ, bN, gK, gL, gM, bO, aN, gN, gO, gP, gQ, bP int32
	var ap, gR, gS, gT, gU, gV, bQ, aq, gW, gX, gY, gZ, g0, bR, aO, g1 int32
	var g2, g3, g4, bS, aP, g5, g6, g7, g8, bT, aQ, g9, ha, hb, hc, bU int32
	var C, hd, he, hf, hg, hh, hi, hj, hk, bV, aR, hl, hm, hn, ho, bW int32
	var ar, hp, hq, hr, hs, ht, bX, as, hu, hv, hw, hx, hy, bY, x, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, bZ, aS, hI, hJ, hK, hL, b0, aa int32
	var hM, hN, hO, hP, hQ, hR, b1, ab, hS, hT, hU, hV, hW, hX, b2, at int32
	var hY, hZ, h0, h1, h2, b3, au, h3, h4, h5, h6, h7, b4, ac, h8, h9 int32
	var ia, ib, ic, id, b5, aT, ie, ig, ih, ii, b6, aU, ij, ik, il, im int32
	var b7, aV, in, io, ip, iq, b8, s, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, b9, av, iC, iD, iE, iF, iG, ca, aw, iH, iI, iJ, iK int32
	var iL, cb, O, iM, iN, iO, iP, iQ, iR, iS, cc, ad, iT, iU, iV, iW int32
	var iX, iY, cd, aW, iZ, i0, i1, i2, ce, D, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, cf, ax, jb, jc, jd, je, jf, cg, E, jg, jh, ji, jj, jk int32
	var jl, jm, jn, ch, ae, jo, jp, jq, jr, js, jt, ci, af, ju, jv, jw int32
	var jx, jy, jz, cj, aX, jA, jB, jC, jD, ck, aY, jE, jF, jG, jH, cl int32
	var t, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, cm, ay, jT, jU int32
	var jV, jW, jX, cn, ag, jY, jZ, j0, j1, j2, co, aZ, j3, j4, j5, j6 int32
	var cp, a0, j7, j8, j9, ka, cq, a1, kb, kc, kd, ke, cr, a2, kf, kg int32
	var kh, ki, cs, ah, kj, kk, kl, km, kn, ko, ct, ai, kp, kq, kr, ks int32
	var kt, ku, cu, o, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int32
	var kH, kI, cv, a3, kJ, kK, kL, kM, cw, P, kN, kO, kP, kQ, kR, kS int32
	var kT, cx, az, kU, kV, kW, kX, kY, cy, e, kZ, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, cz, aA int32
	var lj, lk, ll, lm, ln, cA, a4, lo, lp, lq, lr, cB, Q, ls, lt, lu int32
	var lv, lw, lx, ly, cC, R, lz, lA, lB, lC, lD, lE, lF, cD, aj, lG int32
	var lH, lI, lJ, lK, lL, cE, aB, lM, lN, lO, lP, lQ, cF, a5, lR, lS int32
	var lT, lU, cG, aC, lV, cH, lW, lX, lY, cI, S, lZ, l0, l1, l2, l3 int32
	var l4, l5, cJ, n, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	var mi, mj, mk, cK, T, ml, mm, mn, mo, mp, mq, mr, cL, U, ms, mt int32
	var mu, mv, mw, mx, my, cM, F, mz, mA, mB, mC, mD, mE, mF, mG, cN int32
	var y, mH, mI, mJ, mK, mL, a9, mM, mN, mO, cO, j, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, cP, m1, m2, m3, cQ, V, m4, m5 int32
	var m6, m7, m8, m9, na, cR, u, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, cS, v, nm, nn, no, np, nq, nr, ns, nt, nu, nv, cT, G int32
	var nw, nx, ny, nz, nA, nB, nC, nD, cU, a6, nE, nF, nG, nH, cV, aD int32
	var nI, nJ, nK, nL, nM, cW, d, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, cX, aE int32
	var oa, ob, oc, od, oe, cY, z, of, og, oh, oi, oj, ok, ol, om, on int32
	var cZ, g, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, oF, c0, k, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, c1, h, oV, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, c2, o7, o8, o9, pa, pb, c3, c4, c5, ba, c6, bb, c7 int32
	var c8, a7 int32
	var pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int64
	var ps, pt, pu, pv, pw, c9, px, py, pz, pA, pB, pC, pD, pE, pF, pG int64
	var pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int64
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int64
	var qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, q4, q5 int64
	da = m.G0
	b = da - 960
	m.G0 = b
	bc = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		a7 = bc
		goto b
	}
	H = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = de
	pc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = pc
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
	bd = Fn9484(m, b+856, b+864, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124]))) = bd
	if bd == 0 {
		goto a
	}
	aF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = di
	pd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = pd
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[121])))
	dk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[127])))
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	be = Fn9484(m, b+848, b+864, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[129]))) = be
	if be == 0 {
		goto a
	}
	ak = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dn
	pe = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pe
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[133])))
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	bf = Fn9484(m, b+840, b+864, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[135]))) = bf
	if bf == 0 {
		goto a
	}
	aG = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dr
	pf = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pf
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[121])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	du = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	bg = Fn9484(m, b+832, b+864, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140]))) = bg
	if bg == 0 {
		goto a
	}
	A = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dz
	pg = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pg
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	bh = Fn9484(m, b+824, b+864, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147]))) = bh
	if bh == 0 {
		goto a
	}
	aH = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dD
	ph = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ph
	dE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[121])))
	dF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	dG = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	bi = Fn9484(m, b+816, b+864, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[152]))) = bi
	if bi == 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = bj
	a8 = m.G1
	pi = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pi
	dH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[121])))
	dI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[154])))
	bk = Fn9484(m, b+808, b+864, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[155]))) = bk
	if bk == bj {
		goto a
	}
	aI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dK
	pj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pj
	dL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[127])))
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	bl = Fn9484(m, b+800, b+864, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[159]))) = bl
	if bl == 0 {
		goto a
	}
	aJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dO
	pk = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = pk
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[121])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[127])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[161])))
	bm = Fn9484(m, b+792, b+864, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[162]))) = bm
	if bm == 0 {
		goto a
	}
	aK = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dS
	pl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pl
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[127])))
	dV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[164])))
	bn = Fn9484(m, b+784, b+864, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[165]))) = bn
	if bn == 0 {
		goto a
	}
	I = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = dZ
	pm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pm
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	bo = Fn9484(m, b+776, b+864, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173]))) = bo
	if bo == 0 {
		goto a
	}
	W = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = d5
	pn = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pn
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
	bp = Fn9484(m, b+768, b+864, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[179]))) = bp
	if bp == 0 {
		goto a
	}
	X = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eb
	po = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = po
	ec = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	ed = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[182])))
	ee = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[183])))
	bq = Fn9484(m, b+760, b+864, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[184]))) = bq
	if bq == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ei
	pp = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pp
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[189])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[190])))
	br = Fn9484(m, b+752, b+864, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[191]))) = br
	if br == 0 {
		goto a
	}
	K = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = em
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eo
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = bs
	pq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pq
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[121])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	bt = Fn9484(m, b+744, b+864, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[196]))) = bt
	if bt == 0 {
		goto a
	}
	L = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = es
	et = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ev
	pr = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pr
	ew = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	ex = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	ey = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[202])))
	bu = Fn9484(m, b+736, b+864, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203]))) = bu
	if bu == 0 {
		goto a
	}
	N = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eC
	ps = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ps
	eD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	eF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	bv = Fn9484(m, b+728, b+864, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209]))) = bv
	if bv == 0 {
		goto a
	}
	w = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eL
	pt = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pt
	eM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	bw = Fn9484(m, b+720, b+864, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = e0
	pu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	c9 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = base.I64_rotl(pw, c9)
	px = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = base.I64_rotl(px, c9)
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	bx = Fn9484(m, b+712, b+864, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235]))) = bx
	if bx == 0 {
		goto a
	}
	q = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fa
	py = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+892)) = base.I64_rotl(py, int64(32))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	pz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pz
	by = Fn9484(m, b+704, b+864, fd, fc, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244]))) = by
	if by == 0 {
		goto a
	}
	al = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ff
	pA = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pA
	fg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[121])))
	fh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[247])))
	fi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[248])))
	bz = Fn9484(m, b+696, b+864, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[249]))) = bz
	if bz == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fl
	pB = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pB
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[182])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[252])))
	bA = Fn9484(m, b+688, b+864, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[253]))) = bA
	if bA == 0 {
		goto a
	}
	aL = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fp
	pC = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pC
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[121])))
	fr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[255])))
	fs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[256])))
	bB = Fn9484(m, b+680, b+864, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257]))) = bB
	if bB == 0 {
		goto a
	}
	am = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fu
	pD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pD
	fv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	fw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[255])))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[260])))
	bC = Fn9484(m, b+672, b+864, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[261]))) = bC
	if bC == 0 {
		goto a
	}
	B = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fC
	pE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pE
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	fE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	fF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	bD = Fn9484(m, b+664, b+864, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268]))) = bD
	if bD == 0 {
		goto a
	}
	i = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fI
	pF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+876)) = pF
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = fR
	pG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pG
	fS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	bE = Fn9484(m, b+656, b+864, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282]))) = bE
	if bE == 0 {
		goto a
	}
	an = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fW
	pH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pH
	fX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121])))
	fY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[285])))
	fZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[286])))
	bF = Fn9484(m, b+648, b+864, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[287]))) = bF
	if bF == 0 {
		goto a
	}
	l = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = f8
	pI = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+900)) = pI
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = ga
	pJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pJ
	gb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	bG = Fn9484(m, b+640, b+864, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300]))) = bG
	if bG == 0 {
		goto a
	}
	p = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = gm
	pK = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pK
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	bH = Fn9484(m, b+632, b+864, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = gt
	pL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pL
	gu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	gv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[312])))
	gw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[313])))
	bI = Fn9484(m, b+624, b+864, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314]))) = bI
	if bI == 0 {
		goto a
	}
	aM = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gx
	pM = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pM
	gy = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[121])))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[316])))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[317])))
	bJ = Fn9484(m, b+616, b+864, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[318]))) = bJ
	if bJ == 0 {
		goto a
	}
	ao = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gC
	pN = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pN
	gD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[321])))
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[322])))
	bK = Fn9484(m, b+608, b+864, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[323]))) = bK
	if bK == 0 {
		goto a
	}
	r = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gH
	pO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pO
	gI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gI
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = bM
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = gJ
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = bN
	pP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pP
	gK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	gL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[330])))
	gM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[331])))
	bO = Fn9484(m, b+600, b+864, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[332]))) = bO
	if bO == 0 {
		goto a
	}
	aN = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gN
	pQ = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pQ
	gO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	gP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[182])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[334])))
	bP = Fn9484(m, b+592, b+864, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[335]))) = bP
	if bP == 0 {
		goto a
	}
	ap = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gS
	pR = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pR
	gT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	gU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[338])))
	gV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[339])))
	bQ = Fn9484(m, b+584, b+864, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[340]))) = bQ
	if bQ == 0 {
		goto a
	}
	aq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gX
	pS = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pS
	gY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[342])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[343])))
	bR = Fn9484(m, b+576, b+864, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[344]))) = bR
	if bR == 0 {
		goto a
	}
	aO = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g1
	pT = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pT
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[346])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[347])))
	bS = Fn9484(m, b+568, b+864, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[348]))) = bS
	if bS == 0 {
		goto a
	}
	aP = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g5
	pU = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pU
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[121])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[182])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[350])))
	bT = Fn9484(m, b+560, b+864, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[351]))) = bT
	if bT == 0 {
		goto a
	}
	aQ = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g9
	pV = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pV
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[353])))
	hc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[354])))
	bU = Fn9484(m, b+552, b+864, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[355]))) = bU
	if bU == 0 {
		goto a
	}
	C = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hh
	pW = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pW
	hi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	hj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[359])))
	hk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[360])))
	bV = Fn9484(m, b+544, b+864, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[361]))) = bV
	if bV == 0 {
		goto a
	}
	aR = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hl
	pX = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pX
	hm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[364])))
	ho = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[365])))
	bW = Fn9484(m, b+536, b+864, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[366]))) = bW
	if bW == 0 {
		goto a
	}
	ar = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hq
	pY = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pY
	hr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[121])))
	hs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[370])))
	ht = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[371])))
	bX = Fn9484(m, b+528, b+864, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[372]))) = bX
	if bX == 0 {
		goto a
	}
	as = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hv
	pZ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pZ
	hw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	hx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[375])))
	hy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[376])))
	bY = Fn9484(m, b+520, b+864, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[377]))) = bY
	if bY == 0 {
		goto a
	}
	x = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hE
	p0 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p0
	hF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	hH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[383])))
	bZ = Fn9484(m, b+512, b+864, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[384]))) = bZ
	if bZ == 0 {
		goto a
	}
	aS = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hI
	p1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p1
	hJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	hK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[386])))
	hL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[387])))
	b0 = Fn9484(m, b+504, b+864, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[388]))) = b0
	if b0 == 0 {
		goto a
	}
	aa = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hO
	p2 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p2
	hP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[391])))
	hR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[392])))
	b1 = Fn9484(m, b+496, b+864, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[393]))) = b1
	if b1 == 0 {
		goto a
	}
	ab = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hU
	p3 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p3
	hV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	hW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[396])))
	hX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[397])))
	b2 = Fn9484(m, b+488, b+864, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[398]))) = b2
	if b2 == 0 {
		goto a
	}
	at = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hZ
	p4 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p4
	h0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	h1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[379])))
	h2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[401])))
	b3 = Fn9484(m, b+480, b+864, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[402]))) = b3
	if b3 == 0 {
		goto a
	}
	au = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = h4
	p5 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p5
	h5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	h6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[182])))
	h7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[404])))
	b4 = Fn9484(m, b+472, b+864, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[405]))) = b4
	if b4 == 0 {
		goto a
	}
	ac = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ia
	p6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p6
	ib = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
	ic = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[407])))
	id = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[408])))
	b5 = Fn9484(m, b+464, b+864, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[409]))) = b5
	if b5 == 0 {
		goto a
	}
	aT = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ie
	p7 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p7
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[121])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[386])))
	ii = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[387])))
	b6 = Fn9484(m, b+456, b+864, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[411]))) = b6
	if b6 == 0 {
		goto a
	}
	aU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ij
	p8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p8
	ik = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	il = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[346])))
	im = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[413])))
	b7 = Fn9484(m, b+448, b+864, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[414]))) = b7
	if b7 == 0 {
		goto a
	}
	aV = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = in
	p9 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p9
	io = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[121])))
	ip = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[379])))
	iq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[413])))
	b8 = Fn9484(m, b+440, b+864, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[416]))) = b8
	if b8 == 0 {
		goto a
	}
	s = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = is
	it = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	iA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	iB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[422])))
	qa = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qa
	b9 = Fn9484(m, b+432, b+864, iz, iA, iB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[424]))) = b9
	if b9 == 0 {
		goto a
	}
	av = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iD
	qb = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qb
	iE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[426])))
	iG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[427])))
	ca = Fn9484(m, b+424, b+864, iE, iF, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[428]))) = ca
	if ca == 0 {
		goto a
	}
	aw = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iI
	qc = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qc
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[266])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[430])))
	cb = Fn9484(m, b+416, b+864, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[431]))) = cb
	if cb == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = iP
	qd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qd
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[436])))
	iS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[437])))
	cc = Fn9484(m, b+408, b+864, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[438]))) = cc
	if cc == 0 {
		goto a
	}
	ad = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = iV
	qe = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qe
	iW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[121])))
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[441])))
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[442])))
	cd = Fn9484(m, b+400, b+864, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[443]))) = cd
	if cd == 0 {
		goto a
	}
	aW = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iZ
	qf = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qf
	i0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[121])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[445])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[446])))
	ce = Fn9484(m, b+392, b+864, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[447]))) = ce
	if ce == 0 {
		goto a
	}
	D = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = i7
	qg = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qg
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	i9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[396])))
	ja = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[451])))
	cf = Fn9484(m, b+384, b+864, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[452]))) = cf
	if cf == 0 {
		goto a
	}
	ax = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jc
	qh = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qh
	jd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	je = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[455])))
	jf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[456])))
	cg = Fn9484(m, b+376, b+864, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[457]))) = cg
	if cg == 0 {
		goto a
	}
	E = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jk
	qi = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qi
	jl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	jm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[459])))
	jn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[460])))
	ch = Fn9484(m, b+368, b+864, jl, jm, jn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[461]))) = ch
	if ch == 0 {
		goto a
	}
	ae = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jq
	qj = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qj
	jr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	js = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[463])))
	jt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[464])))
	ci = Fn9484(m, b+360, b+864, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[465]))) = ci
	if ci == 0 {
		goto a
	}
	af = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jw
	qk = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qk
	jx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
	jy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[467])))
	jz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[468])))
	cj = Fn9484(m, b+352, b+864, jx, jy, jz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[469]))) = cj
	if cj == 0 {
		goto a
	}
	aX = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jA
	ql = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ql
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[121])))
	jC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[379])))
	jD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[471])))
	ck = Fn9484(m, b+344, b+864, jB, jC, jD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[472]))) = ck
	if ck == 0 {
		goto a
	}
	aY = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jE
	qm = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qm
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[474])))
	jH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[475])))
	cl = Fn9484(m, b+336, b+864, jF, jG, jH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[476]))) = cl
	if cl == 0 {
		goto a
	}
	t = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	jR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[391])))
	jS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[482])))
	qn = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qn
	cm = Fn9484(m, b+328, b+864, jQ, jR, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[484]))) = cm
	if cm == 0 {
		goto a
	}
	ay = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jU
	qo = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qo
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	jW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[386])))
	jX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[487])))
	cn = Fn9484(m, b+320, b+864, jV, jW, jX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[488]))) = cn
	if cn == 0 {
		goto a
	}
	ag = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jY
	qp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+868)) = qp
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jZ
	qq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qq
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[490])))
	co = Fn9484(m, b+312, b+864, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[491]))) = co
	if co == 0 {
		goto a
	}
	aZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = j3
	qr = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qr
	j4 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[121])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[493])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[494])))
	cp = Fn9484(m, b+304, b+864, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[495]))) = cp
	if cp == 0 {
		goto a
	}
	a0 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = j7
	qs = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qs
	j8 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	j9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[497])))
	ka = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[498])))
	cq = Fn9484(m, b+296, b+864, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[499]))) = cq
	if cq == 0 {
		goto a
	}
	a1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kb
	qt = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qt
	kc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[121])))
	kd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[417])))
	ke = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[501])))
	cr = Fn9484(m, b+288, b+864, kc, kd, ke, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[502]))) = cr
	if cr == 0 {
		goto a
	}
	a2 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kf
	qu = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qu
	kg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[121])))
	kh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[504])))
	ki = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[505])))
	cs = Fn9484(m, b+280, b+864, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[506]))) = cs
	if cs == 0 {
		goto a
	}
	ah = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kl
	qv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qv
	km = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[407])))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[509])))
	ct = Fn9484(m, b+272, b+864, km, kn, ko, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[510]))) = ct
	if ct == 0 {
		goto a
	}
	ai = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kr
	qw = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qw
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[379])))
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[512])))
	cu = Fn9484(m, b+264, b+864, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[513]))) = cu
	if cu == 0 {
		goto a
	}
	o = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = kF
	qx = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qx
	kG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	kH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	kI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[519])))
	cv = Fn9484(m, b+256, b+864, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[520]))) = cv
	if cv == 0 {
		goto a
	}
	a3 = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kJ
	qy = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qy
	kK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[121])))
	kL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[522])))
	kM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[505])))
	cw = Fn9484(m, b+248, b+864, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[523]))) = cw
	if cw == 0 {
		goto a
	}
	P = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = kQ
	qz = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qz
	kR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	kS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[527])))
	kT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[528])))
	cx = Fn9484(m, b+240, b+864, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[529]))) = cx
	if cx == 0 {
		goto a
	}
	az = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kV
	qA = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qA
	kW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	kX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[266])))
	kY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[531])))
	cy = Fn9484(m, b+232, b+864, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[532]))) = cy
	if cy == 0 {
		goto a
	}
	e = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	lh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[539])))
	li = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[540])))
	qB = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qB
	cz = Fn9484(m, b+224, b+864, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[542]))) = cz
	if cz == 0 {
		goto a
	}
	aA = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lk
	qC = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qC
	ll = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	lm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[544])))
	ln = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[545])))
	cA = Fn9484(m, b+216, b+864, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[546]))) = cA
	if cA == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lo
	qD = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qD
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[121])))
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[548])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[549])))
	cB = Fn9484(m, b+208, b+864, lp, lq, lr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[550]))) = cB
	if cB == 0 {
		goto a
	}
	Q = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = lv
	qE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qE
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	lx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[553])))
	ly = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[554])))
	cC = Fn9484(m, b+200, b+864, lw, lx, ly, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[555]))) = cC
	if cC == 0 {
		goto a
	}
	R = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = lC
	qF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qF
	lD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	lE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[559])))
	lF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[560])))
	cD = Fn9484(m, b+192, b+864, lD, lE, lF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[561]))) = cD
	if cD == 0 {
		goto a
	}
	aj = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lI
	qG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qG
	lJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[121])))
	lK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[564])))
	lL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[565])))
	cE = Fn9484(m, b+184, b+864, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[566]))) = cE
	if cE == 0 {
		goto a
	}
	aB = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lN
	qH = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qH
	lO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[121])))
	lP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[568])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[569])))
	cF = Fn9484(m, b+176, b+864, lO, lP, lQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[570]))) = cF
	if cF == 0 {
		goto a
	}
	a5 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lR
	qI = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qI
	lS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[240])))
	lU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[549])))
	cG = Fn9484(m, b+168, b+864, lS, lT, lU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[572]))) = cG
	if cG == 0 {
		goto a
	}
	aC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lV
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = cH
	lW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lW
	qJ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qJ
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	lY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[574])))
	cI = Fn9484(m, b+160, b+864, lX, cH, lY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[575]))) = cI
	if cI == 0 {
		goto a
	}
	S = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = l2
	qK = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qK
	l3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	l4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[396])))
	l5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[577])))
	cJ = Fn9484(m, b+152, b+864, l3, l4, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[578]))) = cJ
	if cJ == 0 {
		goto a
	}
	n = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = md
	me = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = mh
	qL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qL
	mi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	mj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[586])))
	mk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[587])))
	cK = Fn9484(m, b+144, b+864, mi, mj, mk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[588]))) = cK
	if cK == 0 {
		goto a
	}
	T = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mo
	qM = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qM
	mp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	mq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[590])))
	mr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[591])))
	cL = Fn9484(m, b+136, b+864, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[592]))) = cL
	if cL == 0 {
		goto a
	}
	U = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mv
	qN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qN
	mw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121])))
	mx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[595])))
	my = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[596])))
	cM = Fn9484(m, b+128, b+864, mw, mx, my, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[597]))) = cM
	if cM == 0 {
		goto a
	}
	F = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mD
	qO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qO
	mE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	mF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[600])))
	mG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[601])))
	cN = Fn9484(m, b+120, b+864, mE, mF, mG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[602]))) = cN
	if cN == 0 {
		goto a
	}
	y = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mL
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = a9
	mM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	mN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[606])))
	mO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[607])))
	qP = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qP
	cO = Fn9484(m, b+112, b+864, mM, mN, mO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[609]))) = cO
	if cO == 0 {
		goto a
	}
	j = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = m0
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = cP
	qQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[618])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qQ
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[619])))
	m3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[620])))
	cQ = Fn9484(m, b+104, b+864, m1, m2, m3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[621]))) = cQ
	if cQ == 0 {
		goto a
	}
	V = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = m7
	qR = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qR
	m8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	m9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[624])))
	na = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[625])))
	cR = Fn9484(m, b+96, b+864, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[626]))) = cR
	if cR == 0 {
		goto a
	}
	u = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	nk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[407])))
	nl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[629])))
	qS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qS
	cS = Fn9484(m, b+88, b+864, nj, nk, nl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[631]))) = cS
	if cS == 0 {
		goto a
	}
	v = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = no
	np = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	nu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[633])))
	nv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[634])))
	qT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[635])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qT
	cT = Fn9484(m, b+80, b+864, nt, nu, nv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[636]))) = cT
	if cT == 0 {
		goto a
	}
	G = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nA
	qU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qU
	nB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	nC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[640])))
	nD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[641])))
	cU = Fn9484(m, b+72, b+864, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[642]))) = cU
	if cU == 0 {
		goto a
	}
	a6 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nE
	qV = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[643])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qV
	nF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[121])))
	nG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[644])))
	nH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[645])))
	cV = Fn9484(m, b+64, b+864, nF, nG, nH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[646]))) = cV
	if cV == 0 {
		goto a
	}
	aD = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nJ
	qW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qW
	nK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[121])))
	nL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[379])))
	nM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[648])))
	cW = Fn9484(m, b+56, b+864, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[649]))) = cW
	if cW == 0 {
		goto a
	}
	d = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = nP
	qX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+876)) = qX
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = n5
	qY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = qY
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[658])))
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[659])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	qZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[660])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qZ
	cX = Fn9484(m, b+48, b+864, n9, n8, n7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[661]))) = cX
	if cX == 0 {
		goto a
	}
	aE = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ob
	q0 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q0
	oc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[121])))
	od = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[663])))
	oe = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[664])))
	cY = Fn9484(m, b+40, b+864, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[665]))) = cY
	if cY == 0 {
		goto a
	}
	z = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = of
	og = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ok
	q1 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[667])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q1
	ol = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	om = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	on = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[668])))
	cZ = Fn9484(m, b+32, b+864, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[669]))) = cZ
	if cZ == 0 {
		goto a
	}
	g = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = or
	os = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = oC
	q2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[679])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q2
	oD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	oE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[680])))
	oF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[681])))
	c0 = Fn9484(m, b+24, b+864, oD, oE, oF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[682]))) = c0
	if c0 == 0 {
		goto a
	}
	k = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oJ
	q3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[684])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q3
	oK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = oR
	q4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[692])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q4
	oS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	oT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[693])))
	oU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[694])))
	c1 = Fn9484(m, b+16, b+864, oS, oT, oU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[695]))) = c1
	if c1 == 0 {
		goto a
	}
	h = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[699])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[700])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = o6
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = c2
	o7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = o8
	q5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[705])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q5
	o9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	pa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[706])))
	pb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[707])))
	c3 = Fn9484(m, b+8, b+864, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[708]))) = c3
	if c3 == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		a7 = 0
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	ba = 0
	if c5 == ba {
		c8 = ba
		goto c
	}
	a7 = ba
b:
	m.G0 = b + 960
	return a7
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a7 = c8
	goto b
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		a7 = bc
		goto b
	}
	bb = -1
	c7 = c6 + bb
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		a7 = bb
		goto b
	}
	c8 = bb
	goto c
}
