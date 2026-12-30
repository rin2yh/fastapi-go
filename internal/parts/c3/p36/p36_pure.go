//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p35"
	"unsafe"
)

func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn1777(m *base.Module, l0 int32, l1 int32) int32 {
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
	mK = m.G23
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
	mL = Fn1528(m, bo, eS, eT, eU)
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
	Fn1535(m, mk+17734, bl, mk+1545)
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
	mG = m.G18
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, eL, mH)
	a = m.M
	if mI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eM = Fn1538(m, df)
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
	mO = m.G18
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
	e2 = Fn1538(m, di)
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
	mX = m.G23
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
	aL = Fn1528(m, fg, fh, fi, fj)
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
	dn = Fn1668(m, aL, dm, dm)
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
	mT = m.G18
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
	dk = Fn1538(m, dj)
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
	ng = m.G23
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
	bu = Fn1528(m, bt, fP, fQ, fR)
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
	ni = m.G23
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
	u = Fn1528(m, bv, f1, f2, f3)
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
	nt = m.G23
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
	nu = Fn1528(m, bx, gr, gs, gt)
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
	nv = m.G32
	if gy == nv {
		goto cp
	}
	nw = m.G31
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
	G = *(*int32)(unsafe.Add(a, uint32(gW+846420+gX<<2)+2976))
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
	s = Fn1718(m, qy, qx+804, qz, aw, qA, qB, qC)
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
	qE = m.G32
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
	m7 = m.G18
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
	fE = Fn1538(m, do)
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
	nc = m.G18
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, fI, nd)
	a = m.M
	if ne == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fJ = Fn1538(m, dp)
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
	Fn1535(m, lv+23818, lu, lv+1545)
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
	pX = m.G23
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
	g = Fn1528(m, b0, ka, kb, kc)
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
	pY = m.G32
	if kh == pY {
		goto cH
	}
	pZ = m.G31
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
	L = Fn1525(m, qg)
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
	qk = m.G14
	if qj == qk {
		ae = cS
		goto cL
	}
	kM = Fn1730(m, cS, qi)
	a = m.M
	if kM == 0 {
		goto aN
	}
	ae = kM
cL:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[17])))
	ba = Fn1525(m, qm)
	a = m.M
	if ba == 0 {
		eh = a9
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	bb = Fn1528(m, ba, b+100, -2147483647, cT)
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
	qq = m.G14
	if qp == qq {
		af = cV
		goto cM
	}
	kP = Fn1730(m, cV, qo)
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
	bc = Fn1677(m, b+96, 4, qt+qu+44, kU<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kU)>>(uint(kX)%32))&kY|(kT<<(uint(kV)%32)>>(uint(kW)%32)+int32(uint32(kT)>>(uint(kX)%32))&kY))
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
	qw = m.G23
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
	bd = Fn1528(m, b6, k8, k7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn1505(m, ee)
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
	Fn1571(m, bd, cX, cX, cX)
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
	Fn1505(m, dX)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	pb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn1505(m, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cG
	pc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1505(m, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	pd = m.G4
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn1675(m, aN, pe)
	a = m.M
	if pf == cG {
		goto cX
	}
	iS = m.G1
	Fn1535(m, iS+17734, 789, iS+1545)
	a = m.M
	Fn1676(m, aN, b+152, b+156, b+148)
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
	pn = m.G14
	if pm == pn {
		Y = cH
		goto c1
	}
	iW = Fn1730(m, cH, pl)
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
	bM = Fn1677(m, b+96, 3, pq+47, i0<<25>>31+int32(uint32(i0)>>2)&7)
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
	bN = Fn1528(m, ps, b+92, -2147483647, dZ)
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
	Fn1571(m, bN, bO, bO, aW)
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
	Fn1505(m, cO)
	a = m.M
	Fn1505(m, cP)
	a = m.M
	Fn1505(m, av)
	a = m.M
	Fn1678(m, bY, b+132, b+128, b+124)
	a = m.M
	Fn1676(m, bY, b+144, b+140, b+136)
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
	Fn1679(m, a1, pQ, pR, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	pU = *(*int32)(unsafe.Add(a, uint32(a2)))
	pV = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn1561(m, a1, pT, pU, pV)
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
	Fn1679(m, aN, aP, aO, aQ)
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
	g5 = 20997
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4 + g5
	nQ = m.G26
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, g4+42843, b+80)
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
	np = m.G18
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, gj, nq)
	a = m.M
	if nr == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gk = Fn1538(m, du)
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
	nG = Fn1680(m)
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
	nz = m.G26
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+99663, b+48)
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
	gG = 20997
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gF + gG
	nC = m.G26
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, gF+42843, b+64)
	a = m.M
	d = c
	e = dx
	f = aj
	goto a
dq:
	gG = 100125
	goto dr
dm:
	gR = 0
	nH = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	nI = Fn1674(m, nH)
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
	g5 = 100125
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
	nZ = m.G18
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
	dD = Fn1538(m, dC)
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
		n4 = Fn1539(m, v, al)
		a = m.M
		w = n4
		goto a5
	}
dt:
	n5 = Fn1540(m, v, al)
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
	oc = m.G18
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
	dF = Fn1538(m, dE)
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
		op = Fn1539(m, x, l1)
		a = m.M
		n = op
		goto bf
	}
dy:
	oq = Fn1540(m, x, l1)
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
	I = Fn1525(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	dK = 795
	if I == dJ {
		p = dJ
		q = dK
		goto b
	}
	ox = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oy = m.G23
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
	y = Fn1528(m, an, ct, cu, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1505(m, bF)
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
	h8 = Fn1525(m, oE)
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
	oI = m.G14
	if oH == oI {
		z = cv
		goto dF
	}
	h9 = Fn1730(m, cv, oG)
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
	X = Fn1526(m, aq, l1)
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
	J = Fn1525(m, o8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == dR {
		p = dR
		q = aU
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pa = m.G23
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
	dU = Fn1528(m, ar, cC, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	Fn1505(m, bK)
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
	oQ = m.G14
	if oP == oQ {
		W = cw
		goto dQ
	}
	id = Fn1730(m, cw, oO)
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
	bH = Fn1677(m, b+96, 5, oU+oV+40, ii<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ii)>>(uint(il)%32))&im|(ih<<(uint(ij)%32)>>(uint(ik)%32)+int32(uint32(ih)>>(uint(il)%32))&im))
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
	oX = m.G23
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
	aT = Fn1528(m, bI, iw, iv, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn1505(m, dP)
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
	Fn1571(m, aT, cz, cz, cz)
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
	pt = m.G38
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = Fn1675(m, aN, pu)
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
	Fn1535(m, i8+17734, 789, i8+1545)
	a = m.M
	Fn1676(m, aN, b+148, b+156, b+152)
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
	r = Fn1525(m, px)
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
	Fn1505(m, bU)
	a = m.M
	Fn1505(m, bW)
	a = m.M
	Fn1505(m, aa)
	a = m.M
	Fn1505(m, aa)
	a = m.M
	Fn1505(m, bV)
	a = m.M
	Fn1678(m, bX, b+136, b+140, b+144)
	a = m.M
	Fn1676(m, bX, b+124, b+128, b+132)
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
	pF = m.G14
	if pE == pF {
		A = cK
		goto d3
	}
	jc = Fn1730(m, cK, pD)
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
	pJ = m.G14
	if pI == pJ {
		Z = cL
		goto d4
	}
	jf = Fn1730(m, cL, pH)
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
	bP = Fn1677(m, b+96, 4, pM+pN+43, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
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
	pP = m.G23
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
	bT = Fn1528(m, au, cM, cN, 0)
	a = m.M
	Fn1505(m, bS)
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
	Fn1571(m, bT, jA, jA, aX)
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
	p9 = Fn1680(m)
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
	kD = 20997
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kC + kD
	qa = m.G26
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, kC+42843, b+32)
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
	p2 = m.G26
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, p1+99663, b)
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
	kp = 20997
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko + kp
	p5 = m.G26
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, ko+42843, b+16)
	a = m.M
	N = d5
	O = ac
	goto c
eh:
	kp = 100125
	goto ei
eb:
	kE = 0
	qd = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	qe = Fn1674(m, qd)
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
	kD = 100125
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
	eg = Fn1668(m, ad, ef, ef)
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
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[33])))
	d7 = 0
	k = Fn4469(m, k0, d7, d7)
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
	Fn4474(m, kB+540, w, kB+858)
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[34])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[35])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[35])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[36])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[37])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[38])))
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
	lK = m.G23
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
	Z = Fn4480(m, al, bR, bQ)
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
	fE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[39])))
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
	lP = m.G9
	if e == lP {
		goto aZ
	}
	lQ = m.G10
	if e == lQ {
		goto aZ
	}
	lR = m.G5
	if e != lR {
		goto cj
	}
aZ:
	lS = m.G9
	fS = base.B2i32(e == lS)
ck:
	if fS != 0 {
		goto cl
	}
	lT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[40])))
	fT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fT {
		i6 = dd
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fT + 1
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[40])))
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
	Fn4475(m, bm, b+48, b+44, b+40)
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
	lc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[36])))
	cS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[42])))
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
	le = m.G18
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, eD, lf)
	a = m.M
	if lg == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eE = Fn4498(m, cS)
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
	lp = m.G21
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
	lq = m.G21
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
	lr = m.G21
	E = base.B2i32(o == lr)
	goto b
cC:
	e1 = m.G1
	Fn4474(m, e1+540, 362, e1+858)
	a = m.M
	Fn4475(m, ah, b+56, b+68, b+76)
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
	lx = m.G23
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
	bl = Fn4480(m, bk, e9, e8)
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
	Fn4573(m, bl, 0)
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
	n5 = Fn4496(m, ax, ag)
	a = m.M
	dW = n5
bc:
	if dW == 0 {
		bK = ct
		goto i
	}
ag:
	jl = m.G1
	Fn4474(m, jl+540, 366, jl+858)
	a = m.M
	Fn4475(m, bM, b+52, b+76, b+68)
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
	oe = m.G23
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
	bH = Fn4480(m, bG, jt, js)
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
	Fn4573(m, bH, 0)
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
	Fn4475(m, bI, b+28, b+32, b+36)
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
	lC = m.G18
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fq, lD)
	a = m.M
	if lE != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto e
bg:
	da = Fn4498(m, c9)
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
	lX = m.G10
	lY = m.G9
	fU = base.B2i32(l5 == lY) | (base.B2i32(l5 == lX) | base.B2i32(l5 == lW))
	if fU != 1 {
		goto c9
	}
	lZ = m.G9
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
	f1 = Fn4583(m, aK, bU)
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[43])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[40])))
	if f == gc {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ma = m.G12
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
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mf
	mg = m.G26
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	aL = Fn4480(m, mh, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Fn4460(m, dn)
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[45])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[45])))
	do = m.Env.PyObject_VectorcallMethod(m, mm, b, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	Fn4460(m, k)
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
	mc = m.G34
	if gd == mc {
		ol = *(*float64)(unsafe.Add(a, uint32(f)+8))
		dm = base.F64_eq(ol, float64(0))
		goto bo
	}
	ge = 0
	md = m.Env.PyObject_RichCompare(m, f, gc, int32(2))
	a = m.M
	gf = Fn4563(m, md)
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
	Fn4573(m, aL, gh)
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
	gn = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[46])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[47])))
	dp = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	Fn4460(m, k)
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
	dr = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[40])))
	gv = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gv {
		ds = dr
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gv + 1
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[40])))
	ds = mx
dt:
	my = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[48])))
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
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	b1 = 0
	bs = m.Env.PyObject_VectorcallMethod(m, mu, b, int32(-2147483645), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	Fn4460(m, p)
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
	mD = m.G10
	gA = m.G9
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
	Fn4460(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	nH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4460(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	nI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4460(m, nI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	Fn4460(m, af)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4460(m, nJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	Fn4587(m, bC, b+28, b+32, b+36)
	a = m.M
	Fn4475(m, bC, b+60, b+64, b+72)
	a = m.M
	iU = 419
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[40])))
	iV = Fn4589(m, j, nL)
	a = m.M
	if iV < af {
		dQ = iU
		goto bu
	}
	if iV == 0 {
		goto au
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[50])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[50])))
	iX = 0
	bD = m.Env.PyObject_VectorcallMethod(m, nQ, b, int32(-2147483646), iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	Fn4460(m, l3)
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
	Fn4476(m, bC, nR, nS, nT)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4460(m, nU)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4460(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	nW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4460(m, nW)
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
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[40])))
	iQ = Fn4589(m, j, nz)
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
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[50])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[50])))
	bB = m.Env.PyObject_VectorcallMethod(m, nE, b, int32(-2147483646), dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	Fn4460(m, l3)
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
	Fn4476(m, ac, nu, nv, nw)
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
	mF = m.G23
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
	N = Fn4480(m, an, b3, b2)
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
	mG = m.G9
	if N == mG {
		goto bz
	}
	mH = m.G10
	if N == mH {
		goto bz
	}
	mI = m.G5
	if N != mI {
		goto dG
	}
bz:
	mJ = m.G9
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mL
	mM = m.G69
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aO = Fn4480(m, mN, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	Fn4460(m, b4)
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
	Fn4573(m, aO, 0)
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
	mV = m.G23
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
	s = Fn4480(m, ap, b7, b6)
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
	hx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[40])))
	if s == hx {
		goto bw
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mX = m.G12
	if hy != mX {
		goto dT
	}
	mY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dM = mY & 1
bE:
	if dM != 0 {
		goto bw
	}
	ch = Fn4588(m, d, s, 1)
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
	ab = Fn4584(m, l5, j)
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
	g4 = Fn4585(m, aP, ab)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[40])))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	hg = Fn4586(m, F, mQ)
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
	m3 = Fn4496(m, aq, ae)
	a = m.M
	dF = m3
bH:
	if dF == 0 {
		goto m
	}
aH:
	hI = m.G1
	Fn4474(m, hI+540, 397, hI+858)
	a = m.M
	Fn4475(m, ac, b+68, b+76, b+52)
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
	mZ = m.G34
	if hy == mZ {
		om = *(*float64)(unsafe.Add(a, uint32(s)+8))
		dM = base.F64_eq(om, float64(0))
		goto bE
	}
	m0 = m.Env.PyObject_RichCompare(m, s, hx, int32(2))
	a = m.M
	hz = Fn4563(m, m0)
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
	nh = Fn4473(m, ac, ng)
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
	m9 = m.G21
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
	nc = m.G23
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
	hQ = Fn4480(m, ar, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hQ
	Fn4460(m, bw)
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
	Fn4474(m, ia+540, 397, ia+858)
	a = m.M
	Fn4475(m, ac, b+52, b+76, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ib = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ib {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ib + 1
eh:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[40])))
	ic = 0
	id = Fn4564(m, j, nj, ic)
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
	Fn4460(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	Fn4587(m, cg, b+36, b+32, b+28)
	a = m.M
	Fn4475(m, cg, b+48, b+44, b+40)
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
	Fn4476(m, cg, no, np, nq)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4551(m, cg, nr, ns, nt)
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
	nl = m.G23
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
	aS = Fn4480(m, by, il, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn4460(m, dL)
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
	Fn4573(m, aS, 0)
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
	Fn4573(m, as, nm)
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
	dN = Fn4588(m, j, s, 1)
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
	Fn4476(m, bC, nX, nY, nZ)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4551(m, bC, n0, n1, n2)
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
	ob = m.G21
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
func Fn9059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, fi, b, c, bN, fj, a4, bO, bP, bQ, S, D, a5, fk, f, bR int32
	var bS, fl, fm, bT, fn, fo, fp, fq, bU, bV, bW, a6, bX, fr, a7, fs int32
	var V, bY, bZ, ft, fu, fv, b0, t, fw, b1, fx, b2, fy, fz, u, b3 int32
	var b4, fA, fB, aq, a8, b5, b6, b7, b8, W, b9, ca, cb, fC, ar, cc int32
	var cd, ce, cf, as, d, cg, ch, fD, fE, fF, fG, ci, cj, ck, cl, at int32
	var cm, fH, fI, cn, a9, co, cp, cq, fJ, ba, fK, X, cr, cs, fL, fM int32
	var fN, ct, bb, bc, bd, be, bf, K, fO, cu, fP, cv, fQ, fR, k, bg int32
	var cw, cx, fS, Y, fT, fU, bh, fV, fW, fX, v, cy, fY, fZ, f0, f1 int32
	var f2, bi, cz, cA, cB, f3, Z, cC, cD, cE, cF, f4, bj, f5, aa, cG int32
	var cH, f6, f7, f8, cI, w, f9, cJ, ga, cK, gb, gc, l, E, cL, cM int32
	var cN, cO, gd, ge, x, cP, bk, cQ, cR, cS, ab, cT, gf, bl, gg, ac int32
	var cU, cV, gh, gi, gj, cW, y, gk, cX, gl, cY, gm, gn, p, cZ, c0 int32
	var c1, c2, gp, gq, z, c3, bm, c4, c5, c6, L, gr, bn, c7, c8, gs int32
	var gt, gu, au, gv, c9, da, gw, gx, gy, av, gz, gA, aw, db, dc, gB int32
	var gC, gD, ax, gE, gF, ay, dd, de, gG, gH, gI, az, gJ, gK, aA, df int32
	var dg, gL, gM, gN, ad, dh, gO, aB, di, gP, gQ, dj, dk, dl, dm, bo int32
	var gR, gS, aC, dn, do, gT, gU, gV, aD, gW, gX, aE, dp, dq, gY, gZ int32
	var g0, ae, dr, g1, aF, ds, g2, g3, af, g4, bp, N, g5, dt, bq, du int32
	var br, dv, g6, n, O, j, dw, dx, g7, bs, g8, ag, dy, dz, g9, ha int32
	var hb, dA, A, hc, dB, hd, dC, he, hf, r, dD, dE, hg, hh, T, U int32
	var dF, dG, bt, bu, dH, dI, aG, F, aH, P, dJ, B, dK, dL, bv, dM int32
	var dN, dO, dP, aI, dQ, hi, hj, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var Q, d0, aJ, d1, d2, d3, aK, d4, d5, bw, d6, d7, d8, hk, e, hl int32
	var R, hm, q, hn, ho, hp, ah, bx, by, d9, ea, bz, bA, eb, bB, hq int32
	var bC, ec, hr, ed, bD, ee, bE, bF, ef, eg, bG, eh, hs, o, aL, ht int32
	var hu, ei, aM, hv, bH, hw, ai, ej, ek, hx, hy, hz, el, C, hA, em int32
	var hB, en, hC, hD, s, eo, ep, eq, er, aN, es, hE, hF, et, eu, aO int32
	var ev, ew, ex, aP, ey, ez, eA, aQ, eB, eC, eD, aR, eE, eF, eG, eH int32
	var eI, eJ, eK, bI, bJ, aj, ak, al, eL, aS, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, G, H, eV, eW, eX, g, h, i, eY, eZ, aT, aU, aV int32
	var aW, aX, aY, e0, e1, bK, e2, bL, am, an, aZ, e3, e4, a0, e5, e6 int32
	var e7, e8, e9, fa, fb, hG, a1, a2, a3, bM, fc, I, J, ao, fd, fe int32
	var ff, fg, fh int32
	_ = fq
	ap = 0
	fi = m.G0
	b = fi - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	c = m.Env.PyList_New(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto aE
	}
	bN = 0
	bc = ap
	bd = 162
	be = bN
	bf = bN
N:
	bK = bc
	e2 = bd
	bL = be
	am = bf
	an = 0
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ == 0 {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto l
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if an == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	fb = m.G1
	Fn8917(m, fb+5459, e2, fb+2374)
	a = m.M
	if c != 0 {
		goto aG
	}
	I = bK
	J = bL
	ao = 0
e:
	if I == 0 {
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto o
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	m.G0 = b + 32
	return ao
O:
	if 1073741823 < bM {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	fc = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = a1
	J = a2
	ao = a3
	goto e
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	bK = aU
	e2 = aT
	bL = aW
	am = aV
	an = aX
	goto aF
P:
	eZ = 0
	aT = 166
	aU = f
	aV = eZ
	aW = D
	aX = eZ
	goto f
Q:
	aT = 166
	aU = f
	aV = eY
	aW = D
	aX = 0
	goto f
a:
	aT = g
	aU = f
	aV = h
	aW = d
	aX = i
	goto f
R:
	fO = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[52])))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cv == 0 {
		goto aH
	}
	fQ = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, cu)
	a = m.M
	k = fQ
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	bg = 170
	if k == 0 {
		eW = bg
		eX = as
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[53])))
	fT = m.G5
	if Y != fT {
		goto aJ
	}
	fU = m.G5
	if k != fU {
		goto g
	}
	Z = 1
h:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
	if Z == cE {
		goto aK
	}
	cF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[54])))
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[55])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if aa == 0 {
		goto aL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		w = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	w = aa
V:
	f9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[56])))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cK == 0 {
		goto aM
	}
	gb = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, w, cJ)
	a = m.M
	l = gb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	E = 171
	if l == 0 {
		G = E
		H = w
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
aO:
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = m.Env.PyObject_VectorcallMethod(m, ge, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if cP < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if x == ab {
		eW = E
		eX = ab
		goto S
	}
	cT = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[54])))
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[55])))
	gg = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bl, gg)
	a = m.M
	if ac == 0 {
		goto aQ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		y = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU + 1
	y = ac
X:
	gk = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[56])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cY == 0 {
		goto aR
	}
	gm = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, y, cX)
	a = m.M
	p = gm
aS:
	if p != 0 {
		goto aT
	}
	g = 172
	h = ab
	i = y
	goto a
aE:
	fj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aU:
	fh = 16
	bP = b + fh
	bQ = 0
	S = bQ
	D = bQ
	a5 = fh
aV:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(fk+a5)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G14
	if bS == fl {
		goto Y
	}
	fm = m.G5
	if f == fm {
		goto Y
	}
	bT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fn
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, bT+20768, b)
	a = m.M
	bU = 0
	aT = 165
	aU = S
	aV = bU
	aW = D
	aX = bU
	goto f
aX:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Z:
	cq = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[55])))
	fK = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, ba, fK)
	a = m.M
	if X == 0 {
		goto aY
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	K = X
	goto R
Y:
	if S == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	bX = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[54])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[55])))
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a7, fs)
	a = m.M
	if V == a6 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		t = V
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bY + 1
	t = V
aa:
	fw = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[60])))
	fx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if b2 == 0 {
		goto a1
	}
	fy = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, t, b1)
	a = m.M
	u = fy
a2:
	if u == 0 {
		eY = t
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fB = m.G23
	if fA == fB {
		goto a3
	}
	W = u
	b9 = 0
	ca = -2147483647
	cb = bP
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fC = Fn8911(m, W, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fC
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto ac
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	as = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == as {
		eY = as
		goto Q
	}
	if D == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fD = m.G9
	if d == fD {
		goto ad
	}
	fE = m.G10
	if d == fE {
		goto ad
	}
	fF = m.G5
	if d != fF {
		goto a5
	}
ad:
	fG = m.G9
	ck = base.B2i32(d == fG)
a6:
	if ck == 0 {
		goto ae
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl <= at {
		goto af
	}
	if at <= cl>>1 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+at<<2))) = d
ae:
	cn = a5 + 4
	if cn != 28 {
		S = f
		D = d
		a5 = cn
		goto aV
	}
	goto aX
a0:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a8
	}
	ft = m.G18
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bZ, fu)
	a = m.M
	if fv == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b0 = Fn8930(m, a7)
	a = m.M
	if b0 == 0 {
		goto P
	}
	t = b0
	goto aa
a1:
	fz = m.Env.PyObject_GetAttr(m, t, b1)
	a = m.M
	u = fz
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto ag
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	W = a8
	b9 = aq
	ca = 2
	cb = b + 12
	goto a4
a5:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ci <= cj {
		ck = cj
		goto a6
	}
	g = 167
	h = 0
	i = ci
	goto a
af:
	fI = m.Env.PyList_Append(m, c, d)
	a = m.M
	if fI != -1 {
		goto ae
	}
	g = 167
	h = as
	i = 0
	goto a
aY:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	fL = m.G18
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cs, fM)
	a = m.M
	if fN != 0 {
		goto bb
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	bc = f
	bd = 170
	be = d
	bf = ct
	goto N
ah:
	bb = Fn8930(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	if bb != 0 {
		K = bb
		goto R
	}
	bc = f
	bd = 170
	be = d
	bf = 0
	goto N
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aH:
	fR = m.Env.PyObject_GetAttr(m, K, cu)
	a = m.M
	k = fR
	goto aI
S:
	g = eW
	h = eX
	i = 0
	goto a
ai:
	eV = 0
	g = 171
	h = eV
	i = eV
	goto a
c:
	g = G
	h = 0
	i = H
	goto a
bc:
	f3 = m.Env.PyUnicode_Equal(m, k, Y)
	a = m.M
	Z = base.B2i32(f3 != 0)
	goto h
g:
	v = m.Env.PyObject_RichCompare(m, k, Y, int32(2))
	a = m.M
	if v != 0 {
		goto bd
	}
	cy = 0
	g = bg
	h = cy
	i = cy
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fV = m.G34
	if bh == fV {
		goto g
	}
	fW = m.G12
	if bh != fW {
		goto be
	}
	if k != Y {
		goto g
	}
	Z = 1
	goto h
be:
	fX = m.G14
	if bh != fX {
		goto g
	}
	if k != Y {
		goto bc
	}
	Z = 1
	goto h
bd:
	fY = m.G9
	if v == fY {
		goto aj
	}
	fZ = m.G10
	if v == fZ {
		goto aj
	}
	f0 = m.G5
	if v != f0 {
		goto bf
	}
aj:
	f1 = m.G9
	bi = base.B2i32(v == f1)
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto ak
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cB = 0
	if cB <= bi {
		Z = bi
		goto h
	}
	G = bg
	H = cB
	goto c
bf:
	f2 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bi = f2
	goto bg
al:
	g = 172
	h = ab
	i = 0
	goto a
v:
	eU = 0
	g = 175
	h = eU
	i = eU
	goto a
w:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	bp = g4
bh:
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	if N == 0 {
		goto bi
	}
	g5 = m.G5
	if N != g5 {
		goto bj
	}
bi:
	dt = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dt != 0 {
		bp = dt
		goto bh
	}
	bq = 0
	n = bq
	O = bq
	j = bq
bk:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	dx = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[54])))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[55])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bs, g8)
	a = m.M
	if ag == dw {
		goto bl
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		A = ag
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	A = ag
am:
	hc = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[61])))
	hd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dC == 0 {
		goto bm
	}
	he = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, A, dB)
	a = m.M
	r = he
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		Q = A
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	hg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hh = m.G23
	if hg == hh {
		goto bo
	}
	aG = -2147483648
	F = 0
	aH = bP
	P = r
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	B = Fn8911(m, P, aH, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if F == dJ {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dO
	if B == dO {
		Q = bv
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP <= aI {
		goto ap
	}
	if aI <= dP>>1 {
		goto ap
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + 1
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hi+aI<<2))) = B
bq:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if j == dT {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if n == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		goto d
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		goto d
	}
br:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if eS <= 1073741823 {
		goto bs
	}
	I = f
	J = d
	ao = c
	goto e
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[62])))
	if gR <= bo {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn + 1
bu:
	do = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gT+bo<<2))) = aC
	aD = do
bv:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gX = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[63])))
	if gW <= aD {
		goto bw
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dp + 1
bx:
	dq = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+aD<<2))) = aE
	ae = dq
by:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g1 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[64])))
	if dr <= ae {
		goto ar
	}
	if ae <= dr>>1 {
		goto ar
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ds {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ds + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g2+ae<<2))) = aF
	goto w
aL:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bA
	}
	f6 = m.G18
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cH, f7)
	a = m.M
	if f8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cI = Fn8930(m, bj)
	a = m.M
	if cI == 0 {
		goto ai
	}
	w = cI
	goto V
aM:
	gc = m.Env.PyObject_GetAttr(m, w, cJ)
	a = m.M
	l = gc
	goto aN
aP:
	bk = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cR = bk
bC:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto r
bB:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ
	goto bC
aQ:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bD
	}
	gh = m.G18
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, cV, gi)
	a = m.M
	if gj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cW = Fn8930(m, bl)
	a = m.M
	if cW == 0 {
		goto al
	}
	y = cW
	goto X
aR:
	gn = m.Env.PyObject_GetAttr(m, y, cX)
	a = m.M
	p = gn
	goto aS
aT:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bE:
	c2 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	z = m.Env.PyObject_VectorcallMethod(m, gq, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c3 < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
B:
	L = 0
	if z != 0 {
		goto bG
	}
	g = 172
	h = 0
	i = L
	goto a
bF:
	bm = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c5 = bm
bI:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bH:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4
	goto bI
bG:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gr <= bn {
		goto bJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bK:
	c8 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gs+bn<<2))) = x
	au = c8
bL:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gv <= au {
		goto bM
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c9 + 1
bN:
	da = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = da
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+au<<2))) = z
	av = da
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[67])))
	if gz <= av {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = db + 1
bQ:
	dc = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gB+av<<2))) = aw
	ax = dc
bR:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[68])))
	if gE <= ax {
		goto bS
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd + 1
bT:
	de = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gG+ax<<2))) = ay
	az = de
bU:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[69])))
	if gJ <= az {
		goto bV
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = df + 1
bW:
	dg = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+az<<2))) = aA
	ad = dg
bX:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[70])))
	if dh <= ad {
		goto at
	}
	if ad <= dh>>1 {
		goto at
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gP+ad<<2))) = aB
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto w
bJ:
	gt = m.Env.PyList_Append(m, c, x)
	a = m.M
	if gt == -1 {
		G = E
		H = L
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = gu
	goto bL
bM:
	gx = m.Env.PyList_Append(m, c, z)
	a = m.M
	if gx == -1 {
		G = E
		H = L
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = gy
	goto bO
bP:
	gC = m.Env.PyList_Append(m, c, aw)
	a = m.M
	if gC == -1 {
		G = E
		H = L
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = gD
	goto bR
bS:
	gH = m.Env.PyList_Append(m, c, ay)
	a = m.M
	if gH == -1 {
		G = E
		H = L
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = gI
	goto bU
bV:
	gM = m.Env.PyList_Append(m, c, aA)
	a = m.M
	if gM == -1 {
		G = E
		H = L
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = gN
	goto bX
at:
	gQ = m.Env.PyList_Append(m, c, aB)
	a = m.M
	if gQ == -1 {
		G = E
		H = L
		goto c
	}
	goto bZ
bt:
	gU = m.Env.PyList_Append(m, c, aC)
	a = m.M
	if gU == -1 {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = gV
	goto bv
bw:
	gZ = m.Env.PyList_Append(m, c, aE)
	a = m.M
	if gZ == -1 {
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = g0
	goto by
ar:
	g3 = m.Env.PyList_Append(m, c, aF)
	a = m.M
	if g3 == -1 {
		goto v
	}
	goto w
bj:
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = du + 1
b0:
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dv + 1
b1:
	g6 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	n = g6
	O = N
	j = br
	goto bk
i:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aJ == d0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == d3 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if Q == bw {
		goto E
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if d8 == 0 {
		e = bw
		goto b2
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	e = hk
b2:
	hl = m.G4
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = m.G54
	if e == R {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(hm)))
	if e == q {
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+84))
	if -1 < ho {
		goto aw
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hp&64 == 0 {
		goto aw
	}
	if R == 0 {
		goto b3
	}
	ah = 1
	if e == R {
		o = ah
		goto b
	}
	if e == q {
		o = ah
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bx != 0 {
		goto b4
	}
	by = e
b5:
	if by == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if d9 != R {
		by = d9
		goto b5
	}
	o = ah
b:
	aL = o
F:
	ei = aL
b7:
	if ei != 0 {
		goto j
	}
	bI = 179
	bJ = 0
ax:
	aj = bI
	ak = 0
	al = bJ
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = O
	if aS == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		goto H
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if n == 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		g = aj
		h = ak
		i = al
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR != 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aj
	h = ak
	i = al
	goto a
ay:
	Q = 0
	goto i
bl:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto b9
	}
	g9 = m.G18
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dz, ha)
	a = m.M
	if hb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dA = Fn8930(m, bs)
	a = m.M
	if dA == 0 {
		goto ay
	}
	A = dA
	goto am
bm:
	hf = m.Env.PyObject_GetAttr(m, A, dB)
	a = m.M
	r = hf
	goto bn
bo:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
ca:
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dG + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	bt = 1
	bu = b + 12
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aG = bt
	F = T
	aH = bu
	P = U
	goto x
ap:
	hj = m.Env.PyList_Append(m, c, B)
	a = m.M
	if hj == -1 {
		Q = bv
		goto i
	}
	goto bq
j:
	aM = m.G1
	Fn8917(m, aM+5459, 179, aM+2374)
	a = m.M
	Fn8918(m, af, b+24, b+28, b+20)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54])))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[55])))
	hw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bH, hw)
	a = m.M
	if ai == 0 {
		goto cc
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		C = ai
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej + 1
	C = ai
az:
	hA = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[71])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if en == 0 {
		goto cd
	}
	hC = m.T0[en].(func(*base.Module, int32, int32) int32)(m, C, em)
	a = m.M
	s = hC
ce:
	eo = 181
	if s != 0 {
		goto cf
	}
	aj = eo
	ak = C
	al = 0
	goto b8
aw:
	ht = m.Env.PyErr_GivenExceptionMatches(m, e, R)
	a = m.M
	if ht != 0 {
		goto j
	}
	hu = m.Env.PyErr_GivenExceptionMatches(m, e, q)
	a = m.M
	ei = hu
	goto b7
b3:
	ed = 1
	if e == q {
		o = ed
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bD == 0 {
		goto cg
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ee {
		goto ch
	}
	aL = 0
	goto F
b6:
	hq = m.G21
	if R == hq {
		o = ah
		goto b
	}
	bC = e
ci:
	if bC == 0 {
		goto cj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if ec != q {
		bC = ec
		goto ci
	}
	o = ah
	goto b
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if !(1 <= ea) {
		aL = 0
		goto F
	}
	bz = bx + 16
	bA = ea + -1
ck:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = base.B2i32(eb == R) | base.B2i32(eb == q)
	if bB != 0 {
		o = bB
		goto b
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto ck
	}
	o = bB
	goto b
cj:
	hr = m.G21
	aL = base.B2i32(q == hr)
	goto F
cg:
	bG = e
cl:
	if bG == 0 {
		goto cm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if eh != q {
		bG = eh
		goto cl
	}
	o = ed
	goto b
ch:
	bE = bD + 16
	bF = ee + -1
cn:
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	eg = base.B2i32(ef == q)
	if ef == q {
		o = eg
		goto b
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto cn
	}
	o = eg
	goto b
cm:
	hs = m.G21
	o = base.B2i32(q == hs)
	goto b
aA:
	bI = 181
	bJ = 0
	goto ax
cc:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto co
	}
	hx = m.G18
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ek, hy)
	a = m.M
	if hz == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	el = Fn8930(m, bH)
	a = m.M
	if el == 0 {
		goto aA
	}
	C = el
	goto az
cd:
	hD = m.Env.PyObject_GetAttr(m, C, em)
	a = m.M
	s = hD
	goto ce
cf:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er <= aN {
		goto aC
	}
	if aN <= er>>1 {
		goto aC
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = es + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hE+aN<<2))) = s
cq:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == ex {
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eA
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == eA {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = O
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE
	if aR == eE {
		goto L
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if n == 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK == 0 {
		goto br
	}
	goto d
aC:
	hF = m.Env.PyList_Append(m, c, s)
	a = m.M
	if hF == -1 {
		bI = eo
		bJ = s
		goto ax
	}
	goto cq
bs:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	a1 = f
	a2 = d
	a3 = c
	bM = eT
	goto O
aG:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = bK
	a2 = bL
	a3 = 0
	bM = hG
	goto O
}
func Fn10175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, nV, b, fQ, eg, eh, fR, ei, fS, ej, fT, ek, nW, nX, fU, nY int32
	var fV, nZ, fW, el, fX, n0, fY, n1, fZ, em, n2, cW, n3, n4, n5, cX int32
	var f0, f1, cY, f2, f3, cZ, f4, en, eo, ep, f5, n6, f6, n7, f7, eq int32
	var n8, f8, n9, f9, k, j, J, ga, gb, gc, gd, ge, gf, oa, er, ob int32
	var bt, gg, bc, oc, gh, gi, gj, od, oe, of, c0, gk, gl, c1, gm, gn int32
	var gp, gq, og, oh, oi, gr, bd, oj, ok, bu, gs, gt, gu, gv, gw, bv int32
	var gx, gy, gz, ol, es, om, bw, gA, gB, on, oo, op, gC, et, gD, bx int32
	var ac, gE, oq, or, gF, gG, gH, c2, be, os, gI, by, ot, eu, c3, c4 int32
	var c5, gJ, c6, Q, bz, ev, w, aj, c, ou, ov, gK, ow, ew, gL, ex int32
	var gM, ey, gN, c7, ez, gO, ox, oy, oz, gP, gQ, gR, gS, gT, oA, eA int32
	var oB, bA, gU, gV, oC, oD, oE, gW, bf, oF, oG, bB, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, oH, eB, oI, bC, g5, g6, oJ, oK, oL, g7, R, g8 int32
	var oM, oN, g9, ha, hb, c8, oO, hc, bg, oP, c9, eC, da, db, hd, S int32
	var dc, bD, ad, ak, q, oQ, oR, he, oS, eD, hf, eE, hg, eF, hh, eG int32
	var hi, hj, oT, oU, oV, a1, hk, hl, bh, dd, hm, hn, ho, hp, oW, oX int32
	var de, hq, hr, hs, bi, ht, hu, i, g, oY, oZ, o0, o1, hv, hw, eH int32
	var o2, o3, l, hx, hy, hz, o4, bj, o5, o6, o7, hA, hB, o8, o9, hC int32
	var d, hD, hE, pa, pb, al, pc, a2, hF, pd, eI, pe, hG, pf, am, pg int32
	var ph, pi, pj, pk, df, hH, hI, pl, bE, eJ, hJ, eK, hK, hL, hM, hN int32
	var bF, hO, eL, eM, eN, pm, pn, eO, hP, po, pp, bG, hQ, pq, hR, hS int32
	var pr, ps, bH, hT, dg, hU, dh, ae, pt, di, hV, eP, pu, pv, ag, hW int32
	var eQ, hX, hY, hZ, h0, pw, px, py, pz, pA, h1, h2, pB, h3, h4, h5 int32
	var pC, dj, ah, h6, h7, pD, pE, ai, h8, eR, h9, ia, ib, pF, pG, pH int32
	var pI, pJ, ic, id, pK, ie, ig, ih, ii, eS, pL, eT, ij, eU, bI, pM int32
	var V, ik, il, pN, im, pO, pP, in, io, ip, pQ, iq, ir, dk, is, pR int32
	var it, pS, pT, eV, dl, dm, dn, iu, s, bJ, do, W, a3, pU, pV, iv int32
	var pW, eW, iw, eX, ix, iy, eY, eZ, iz, iA, pX, pY, e0, pZ, iB, iC int32
	var a4, af, p0, iD, iE, p1, p2, bk, iF, e1, iG, iH, iI, iJ, p3, p4 int32
	var p5, bl, e2, a5, e3, dp, iK, iL, iM, iN, iO, iP, iQ, aH, iR, iS int32
	var iT, iU, p6, e4, p7, bK, iV, iW, p8, p9, qa, qb, qc, iX, a6, iY int32
	var iZ, qd, i0, i1, i2, i3, i4, i5, i6, i7, h, f, e, i8, i9, ja int32
	var qe, qf, qg, qh, qi, qj, qk, ql, qm, X, qn, bL, qo, qp, e5, qq int32
	var qr, qs, qt, jb, an, jc, qu, qv, qw, qx, qy, e6, jd, je, jf, qz int32
	var qA, bM, jg, jh, qB, ji, qC, e7, qD, bN, jj, jk, qE, qF, qG, qH int32
	var e8, qI, qJ, qK, qL, qM, qN, qO, aI, qP, qQ, dq, e9, jl, jm, jn int32
	var jo, jp, bm, bO, jq, qR, qS, r, jr, js, jt, ju, jv, qT, jw, qU int32
	var qV, jx, jy, bP, jz, qW, jA, fa, jB, jC, bQ, qX, qY, qZ, q0, q1 int32
	var fb, q2, jD, jE, jF, q3, q4, q5, q6, bR, jG, fc, jH, jI, jJ, fd int32
	var bS, bT, jK, jL, q7, Y, jM, jN, jO, jP, q8, fe, ao, bU, jQ, q9 int32
	var ra, ff, jR, jS, jT, jU, jV, T, bn, rb, jW, rc, jX, rd, jY, jZ int32
	var re, rf, j0, rg, j1, rh, ri, j2, rj, rk, rl, j3, rm, j4, rn, ro int32
	var j5, rp, j6, rq, rr, rs, rt, bV, ru, dr, fg, j7, rv, j8, rw, rx int32
	var ry, rz, j9, rA, ka, rB, rC, kb, rD, rE, rF, ap, rG, kc, rH, rI int32
	var ds, fh, kd, ke, kf, kg, bW, kh, fi, ki, dt, kj, kk, kl, rJ, km int32
	var kn, n, x, rK, rL, rM, ko, rN, kp, rO, rP, kq, rQ, kr, rR, rS int32
	var a7, rT, ks, kt, rU, rV, t, rW, rX, ku, kv, kw, rY, rZ, kx, ky int32
	var du, kz, r0, kA, fj, kB, kC, bX, r1, r2, r3, r4, fk, kD, r5, r6 int32
	var kE, kF, r7, r8, r9, dv, kG, fl, kH, kI, kJ, fm, fn, fo, kK, kL int32
	var sa, sb, Z, kM, kN, fp, sc, fq, a8, bY, kO, kP, kQ, kR, sd, se int32
	var sf, sg, sh, si, sj, kS, kT, kU, kV, kW, fr, kX, kY, bo, bp, kZ int32
	var k0, sk, k1, sl, k2, sm, o, p, sn, so, k3, sp, sq, sr, k4, ss int32
	var k5, st, su, aJ, sv, sw, sx, k6, sy, u, k7, k8, k9, sz, sA, la int32
	var lb, bZ, lc, sB, ld, fs, le, lf, b0, sC, sD, sE, sF, sG, ft, lg int32
	var sH, lh, li, sI, sJ, sK, sL, b1, lj, fu, lk, ll, fv, lm, b2, b3 int32
	var ln, lo, sM, aa, lp, lq, sN, fw, aq, b4, lr, sO, sP, sQ, ls, lt int32
	var lu, lv, lw, b5, b6, lx, ly, sR, lz, sS, lA, sT, ar, as, lB, sU int32
	var fx, sV, b7, lC, lD, sW, sX, sY, fy, lE, lF, sZ, s0, s1, s2, s3 int32
	var aK, s4, s5, dw, fz, lG, lH, lI, lJ, b8, bq, lK, lL, dx, lM, lN int32
	var lO, lP, lQ, lR, a9, lS, lT, lU, lV, lW, lX, lY, lZ, l4, s6, dy int32
	var dz, dA, l5, fA, l6, l7, s7, s8, fB, fC, fD, dB, U, ab, l8, l9 int32
	var ma, dC, mb, s9, mc, md, me, mf, mg, mh, mi, mj, mk, ta, tb, tc int32
	var dD, dE, dF, dG, dH, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, mP, mQ, b9, ca, cb, cc, cd, ce, cf, cg, fE, fF, fG int32
	var fH, fI, fJ, ch, fK, dI, mR, dJ, mS, mT, K, L, v, N, O, P int32
	var dK, mU, mV, mW, mX, dL, aL, br, dM, mY, mZ, m0, m1, td, te, ci int32
	var m2, m3, fL, fM, fN, fO, fP, cj, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, ck, cl, cm, cn, co, cp, cq, cr, cs, ba, ct, cu, cv, cw, nd int32
	var ne, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aM int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, nf, ng int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, nh, ni, d1, d2, d3, d4 int32
	var bb, d5, d6, d7, d8, d9, ea, eb, nj, nk, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, nv, y, z, A, B, C, D, E, F, G, H, I int32
	var nw, cK, cL, cM, a0, cN, cO, cP, cQ, cR, cS, ec, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, ed, nP int32
	var nQ, ee, nR, nS, ef, nT, nU, cT, cU int32
	var tf, tg int64
	var bs float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = n5, oc, of, qi, qN, q0, q5, r4, r9, sF, sK, s1, tc
	cV = 0
	nV = m.G0
	b = nV - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	fQ = m.G1
	tf = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tg
	if l3 == cV {
		goto ak
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg < 0 {
		goto B
	}
	if eg == 0 {
		goto ak
	}
	switch l2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto b7
	default:
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 8586
	oc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b9
	}
	gh = bc + 4790
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	if l2 < 1 {
		goto cb
	}
	gi = 3
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	if l2 < 1 {
		goto cd
	}
	gj = bc + 20997
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gj
	od = m.G15
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, bc+99579, b)
	a = m.M
i:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c0 == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c1 == 0 {
		goto D
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
D:
	gp = m.G1
	Fn9973(m, gp+8573, 593, gp+2323)
	a = m.M
	cT = 0
	cU = b
j:
	m.G0 = cU + 272
	return cT
ao:
	if cK == 0 {
		goto E
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nx {
		goto E
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ny
	if ny != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
E:
	if cS == 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nz {
		goto F
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nA
	if nA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
F:
	if cR == 0 {
		goto G
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto G
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
G:
	if cO == 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
H:
	if cQ == 0 {
		goto I
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nF {
		goto I
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nG
	if nG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
I:
	if cN == 0 {
		goto J
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nH {
		goto J
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nI
	if nI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
J:
	if cL == 0 {
		goto K
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nJ {
		goto K
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK
	if nK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
K:
	if cP == 0 {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nL {
		goto L
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nM
	if nM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
L:
	nN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nN {
		goto ap
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nO
	if nO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+248))
	if ed == 0 {
		goto M
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < nP {
		goto M
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = nQ
	if nQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
M:
	ee = *(*int32)(unsafe.Add(a, uint32(a0)+252))
	if ee == 0 {
		goto N
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nR {
		goto N
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nS
	if nS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
N:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+256))
	if ef == 0 {
		cT = cM
		cU = a0
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nT {
		cT = cM
		cU = a0
		goto j
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nU
	if nU != 0 {
		cT = cM
		cU = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	cT = cM
	cU = a0
	goto j
a:
	nw = m.G1
	Fn9973(m, nw+8573, F, nw+2323)
	a = m.M
	cK = y
	cL = z
	cM = 0
	a0 = A
	cN = B
	cO = C
	cP = D
	cQ = E
	cR = G
	cS = H
	ec = I
	goto ao
aq:
	y = nl
	z = nm
	A = nn
	B = np
	C = nq
	D = nr
	E = ns
	F = nt
	G = nu
	H = nv
	I = no
	goto a
k:
	if bb == 0 {
		goto O
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nj {
		goto O
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nk
	if nk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	nl = d1
	nm = d2
	nn = d3
	no = d4
	np = eb
	nq = ea
	nr = d5
	ns = d6
	nt = d7
	nu = d9
	nv = d8
	goto aq
f:
	nh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nh {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ni
	if ni != 0 {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d1 = aN
	d2 = aO
	d3 = aP
	d4 = aQ
	bb = aS
	d5 = aT
	d6 = aU
	d7 = aV
	d8 = aW
	d9 = aX
	ea = aY
	eb = aZ
	goto k
l:
	if cB == 0 {
		d1 = cx
		d2 = cy
		d3 = cz
		d4 = cA
		bb = cC
		d5 = cD
		d6 = cE
		d7 = cF
		d8 = cG
		d9 = cH
		ea = cI
		eb = cJ
		goto k
	}
	aN = cx
	aO = cy
	aP = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
	aW = cG
	aX = cH
	aY = cI
	aZ = cJ
	goto f
e:
	nf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nf {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ng
	if ng != 0 {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cx = at
	cy = au
	cz = aw
	cA = ax
	cB = ay
	cC = az
	cD = aA
	cE = aB
	cF = aC
	cG = aD
	cH = aE
	cI = aF
	cJ = aG
	goto l
ar:
	aM = 0
	at = aM
	au = J
	av = J
	aw = b
	ax = k
	ay = aM
	az = aM
	aA = j
	aB = aM
	aC = 596
	aD = aM
	aE = aM
	aF = aM
	aG = aM
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bd
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	bu = m.Env.PyObject_VectorcallMethod(m, ok, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bu
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto as
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	gu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gu {
		goto at
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gv
	if gv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
at:
	gw = 0
	if bu != 0 {
		goto cf
	}
	bv = 0
	y = bv
	z = J
	A = b
	B = bv
	C = bv
	D = j
	E = gw
	F = 596
	G = bv
	H = bv
	I = k
	goto a
cg:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto ch
	}
	og = m.G18
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, gq, oh)
	a = m.M
	if oi == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	gr = Fn9980(m, er)
	a = m.M
	if gr == 0 {
		goto ar
	}
	bd = gr
	goto P
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gb + 1
ci:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gc + 1
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
ck:
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ge + 1
cl:
	gf = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[75])))
	er = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[76])))
	ob = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, oa, er, ob)
	a = m.M
	if bt == 0 {
		goto cg
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gg {
		bd = bt
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gg + 1
	bd = bt
	goto P
ak:
	switch l2 + -1 {
	case 0:
		en = cV
		eo = 0
		goto au
	case 1:
		f3 = cV
		goto av
	case 2:
		goto cm
	default:
		goto b8
	}
B:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cX == 0 {
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f0 {
		goto i
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = f1
	if f1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto i
al:
	ek = 0
	nW = m.G1
	nX = Fn10103(m, l3, l1+l2<<2, b+224, ek, b+248, l2, eg, nW+8586, ek)
	a = m.M
	if nX < ek {
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fU != 0 {
		el = fU
		goto cn
	}
	nY = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < fV {
		goto co
	}
	nZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nZ))) = fV + 1
co:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fW
	el = fW
cn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fX != 0 {
		em = fX
		goto cp
	}
	n0 = m.G9
	fY = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < fY {
		goto cq
	}
	n1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n1))) = fY + 1
cq:
	fZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fZ
	em = fZ
cp:
	if l2 != 0 {
		k = em
		j = el
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n2 != 0 {
		k = em
		j = el
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW + 8586
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW + 100125
	n3 = m.G15
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, cW+99579, b+192)
	a = m.M
	goto B
am:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fT {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fT + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ej
	goto al
an:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fS {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fS + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ei
	goto am
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < fR {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = fR + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eh
	goto an
au:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if eo != 0 {
		eq = eo
		goto cv
	}
	n6 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < f6 {
		goto cw
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = f6 + 1
cw:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f7
	eq = f7
cv:
	if en != 0 {
		k = en
		j = eq
		goto m
	}
	n8 = m.G9
	f8 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < f8 {
		goto cx
	}
	n9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n9))) = f8 + 1
cx:
	f9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	k = f9
	j = eq
	goto m
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	en = f3
	eo = cZ
	goto au
cm:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f2 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f2 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	f3 = cY
	goto av
b9:
	gh = bc + 5543
	goto ca
cb:
	gi = 1
	goto cc
cd:
	gj = bc + 100125
	goto ce
cf:
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		goto aw
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	gz = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[75])))
	es = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[77])))
	om = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ol, es, om)
	a = m.M
	if bw == 0 {
		goto cA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gA {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gA + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bw
	ac = bw
cC:
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oq = m.G31
	if gE == oq {
		goto cD
	}
	or = m.G32
	if gE != or {
		goto cE
	}
cD:
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gF <= 1073741823 {
		goto cF
	}
	c6 = 0
	Q = ac
	bz = 0
Q:
	ev = b + 228
	w = 0
	aj = c6
	c = bu
R:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if bz != 0 {
		goto cG
	}
	ou = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ov = m.G31
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ou != ov {
		goto cH
	}
	if gK <= aj {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ow+aj<<2)))
	gL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if gL < 1073741824 {
		ey = ew
		gN = gL
		goto ax
	}
	c7 = ew
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c7
	br = c7
	dM = aj + 1
cI:
	if w == 0 {
		goto S
	}
	mY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mY {
		goto S
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mZ
	if mZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m0 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	m1 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = td
	te = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	ci = m.Env.PyObject_VectorcallMethod(m, te, b+224, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ci
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m2 {
		goto az
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m3
	if m3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if ci != 0 {
		goto cK
	}
	fL = br
	fM = Q
	fN = j
	fO = 598
	fP = 0
aA:
	cj = 0
	aN = fL
	aO = c
	aP = b
	aQ = k
	aR = fM
	aS = cj
	aT = fN
	aU = cj
	aV = fO
	aW = fP
	aX = cj
	aY = cj
	aZ = cj
	goto f
cA:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto aB
	}
	on = m.G18
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, gB, oo)
	a = m.M
	if op != 0 {
		goto cL
	}
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gC
	gD = gC
cM:
	bx = 0
	y = bx
	z = bu
	A = b
	B = bx
	C = bx
	D = j
	E = gD
	F = 597
	G = bx
	H = bx
	I = k
	goto a
aB:
	et = Fn9980(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = et
	if et != 0 {
		ac = et
		goto cC
	}
	gD = gw
	goto cM
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
T:
	if dP == 0 {
		cx = dN
		cy = dO
		cz = dQ
		cA = dR
		cB = dS
		cC = dT
		cD = dU
		cE = dV
		cF = dW
		cG = dX
		cH = dY
		cI = dZ
		cJ = d0
		goto l
	}
	at = dN
	au = dO
	av = dP
	aw = dQ
	ax = dR
	ay = dS
	az = dT
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	aG = d0
	goto e
g:
	nd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nd {
		goto aC
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ne
	if ne != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aC:
	dN = ck
	dO = cl
	dP = cr
	dQ = b
	dR = cm
	dS = ct
	dT = cn
	dU = co
	dV = cp
	dW = cq
	dX = cs
	dY = cu
	dZ = cv
	d0 = cw
	goto T
aD:
	nc = 0
	ck = 0
	cl = bu
	cm = k
	cn = nc
	co = j
	cp = nc
	cq = 597
	cr = m6
	cs = m7
	ba = ac
	ct = m8
	cu = m9
	cv = na
	cw = nb
	goto g
aE:
	if 1073741823 < eu {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	gJ = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gJ
	if gJ != 0 {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c6 = c3
	Q = c4
	bz = c5
	goto Q
cE:
	c2 = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if c2 != 0 {
		goto cN
	}
	be = 0
	m6 = be
	m7 = be
	m8 = be
	m9 = be
	na = be
	nb = be
	goto aD
cF:
	gG = gF + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	gH = 0
	eu = gG
	c3 = gH
	c4 = ac
	c5 = gH
	goto aE
cN:
	os = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(os)+112))
	if gI == 0 {
		by = 0
		m6 = by
		m7 = by
		m8 = c2
		m9 = by
		na = by
		nb = by
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)))
	eu = ot
	c3 = -1
	c4 = c2
	c5 = gI
	goto aE
cK:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = br
	aj = dM
	c = ci
	goto R
n:
	gP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gP {
		goto aF
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gQ
	if gQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	gR = m.G5
	if j != gR {
		goto cO
	}
	i = w
	g = gR
U:
	oY = m.G9
	if k == oY {
		goto aG
	}
	oZ = m.G10
	if k == oZ {
		goto aG
	}
	o0 = m.G5
	if k != o0 {
		goto cP
	}
aG:
	o1 = m.G9
	eH = base.B2i32(k == o1)
cQ:
	o2 = m.G10
	o3 = m.G9
	if eH != 0 {
		goto cR
	}
	l = o2
cS:
	hx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hx {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hx + 1
cT:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	o4 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < bj {
		goto V
	}
	o5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o5))) = bj + 1
	if bj == 1073741823 {
		goto V
	}
	o6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o6))) = bj + 2
	if 1073741821 < bj {
		goto V
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = bj + 3
V:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hA {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hA + 1
cU:
	hB = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	hC = 0
	d = m.Env.PyObject_VectorcallMethod(m, o9, b+224, int32(-2147483646), hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto aI
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hE
	if hE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	pa = m.G5
	if d != 0 {
		goto cV
	}
	K = c
	L = hC
	v = pa
	N = g
	O = 0
	P = 606
c:
	y = i
	z = K
	A = b
	B = L
	C = v
	D = N
	E = O
	F = P
	G = v
	H = v
	I = l
	goto a
cG:
	ez = m.T0[bz].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ez
	if ez != 0 {
		br = ez
		dM = aj
		goto cI
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto n
	}
	ox = m.G27
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = Fn9995(m, gO, oy)
	a = m.M
	if oz != 0 {
		goto cW
	}
	fL = w
	fM = Q
	fN = j
	fO = 597
	fP = 0
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(ey))) = gN + 1
	c7 = ey
	goto ay
cH:
	if gK <= aj {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q+16+aj<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < gM {
		c7 = ex
		goto ay
	}
	ey = ex
	gN = gM
	goto ax
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aJ:
	aL = 0
	ck = w
	cl = c
	cm = k
	cn = aL
	co = j
	cp = aL
	cq = 600
	cr = aL
	cs = aL
	ba = j
	ct = aL
	cu = aL
	cv = aL
	cw = aL
	goto g
aK:
	dL = 0
	nl = mU
	nm = c
	nn = b
	no = k
	np = dL
	nq = dL
	nr = mV
	ns = mW
	nt = mX
	nu = dL
	nv = dL
	goto aq
aL:
	dK = 0
	y = w
	z = c
	A = b
	B = dK
	C = dK
	D = bB
	E = g1
	F = 601
	G = dK
	H = dK
	I = k
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
cX:
	gT = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[75])))
	eA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[76])))
	oB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oA, eA, oB)
	a = m.M
	if bA == 0 {
		goto cY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gU {
		bf = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gU + 1
	bf = bA
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bf
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	bB = m.Env.PyObject_VectorcallMethod(m, oG, b+224, int32(-2147483646), int32(0))
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aO:
	g1 = 0
	if bB != 0 {
		goto cZ
	}
	mU = w
	mV = j
	mW = g1
	mX = 600
	goto aK
cY:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto c0
	}
	oC = m.G18
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, gV, oD)
	a = m.M
	if oE == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	gW = Fn9980(m, eA)
	a = m.M
	if gW == 0 {
		goto aJ
	}
	bf = gW
	goto aM
cZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	g4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[75])))
	eB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[77])))
	oI = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oH, eB, oI)
	a = m.M
	if bC == 0 {
		goto c1
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		R = bC
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = g5 + 1
	R = bC
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oM = m.G31
	if g8 == oM {
		goto c2
	}
	oN = m.G32
	if g8 != oN {
		goto c3
	}
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if g9 <= 1073741823 {
		goto c4
	}
	S = R
	dc = 0
	bD = 0
W:
	ad = w
	ak = dc
	q = bB
X:
	if bD != 0 {
		goto c5
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oR = m.G31
	he = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if oQ != oR {
		goto c6
	}
	if he <= ak {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(oS+ak<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if hf < 1073741824 {
		eF = eD
		hh = hf
		goto aR
	}
	eG = eD
aS:
	bh = eG
	dd = ak + 1
c7:
	if ad == 0 {
		goto Y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hm {
		goto Y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hn
	if hn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	ho = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ho {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ho + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	hp = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	de = m.Env.PyObject_VectorcallMethod(m, oX, b+224, int32(-2147483645), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hs
	if de != 0 {
		goto c9
	}
	bi = 0
	at = bh
	au = c
	av = S
	aw = b
	ax = k
	ay = bi
	az = bi
	aA = q
	aB = hs
	aC = 602
	aD = bi
	aE = bi
	aF = bi
	aG = bi
	goto e
c1:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto da
	}
	oJ = m.G18
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, g6, oK)
	a = m.M
	if oL == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	g7 = Fn9980(m, eB)
	a = m.M
	if g7 == 0 {
		goto aL
	}
	R = g7
	goto aQ
aU:
	if 1073741823 < eC {
		S = c9
		dc = da
		bD = db
		goto W
	}
	hd = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hd
	if hd != 0 {
		S = c9
		dc = da
		bD = db
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = c9
	dc = da
	bD = db
	goto W
c3:
	c8 = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if c8 != 0 {
		goto db
	}
	fL = w
	fM = R
	fN = bB
	fO = 601
	fP = 0
	goto aA
c4:
	ha = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	hb = 0
	c9 = R
	eC = ha
	da = hb
	db = hb
	goto aU
db:
	oO = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oO)+112))
	if hc == 0 {
		bg = 0
		at = w
		au = c
		av = c8
		aw = b
		ax = k
		ay = R
		az = bg
		aA = bB
		aB = bg
		aC = 601
		aD = bg
		aE = bg
		aF = bg
		aG = bg
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = c8
	eC = oP
	da = -1
	db = hc
	goto aU
o:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		i = ad
		g = q
		goto U
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl != 0 {
		i = ad
		g = q
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = ad
	g = q
	goto U
c5:
	hi = m.T0[bD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if hi != 0 {
		bh = hi
		dd = ak
		goto c7
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto o
	}
	oT = m.G27
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = Fn9995(m, hj, oU)
	a = m.M
	if oV != 0 {
		goto dc
	}
	a1 = 0
	at = ad
	au = c
	av = S
	aw = b
	ax = k
	ay = a1
	az = a1
	aA = q
	aB = a1
	aC = 601
	aD = a1
	aE = a1
	aF = a1
	aG = a1
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eF))) = hh + 1
	eG = eF
	goto aS
c6:
	if he <= ak {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S+16+ak<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hg {
		eG = eE
		goto aS
	}
	eF = eE
	hh = hg
	goto aR
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
c9:
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ht {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hu
	if hu != 0 {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ad = bh
	ak = dd
	q = de
	goto X
cP:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hv <= hw {
		eH = hw
		goto cQ
	}
	mU = i
	mV = g
	mW = hv
	mX = 604
	goto aK
cR:
	l = o3
	goto cS
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	pb = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[83])))
	pc = m.G5
	if al == pc {
		goto aV
	}
	a2 = 0
	if d == al {
		h = c
		f = a2
		e = g
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pd = m.G34
	if hF != pd {
		goto dd
	}
	bs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 15 < uint32(eI) {
		goto de
	}
	pe = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if base.F64_gt(bs, base.F64_convert_i32_s(pe*(1-eI&3))) == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
p:
	dh = 0
	ae = Fn10127(m, c, dh, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ae
	pt = m.G5
	di = 607
	if ae == dh {
		K = c
		L = dh
		v = pt
		N = g
		O = d
		P = di
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hV + 1
df:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ae
	ag = m.Env.PyObject_VectorcallMethod(m, pv, b+224, int32(-2147483647), eP)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hW {
		goto Z
	}
	eQ = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		hY = eQ
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX
dg:
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h0
	pw = m.G5
	if ag == h0 {
		K = c
		L = eP
		v = pw
		N = g
		O = d
		P = di
		goto c
	}
	px = m.G9
	if ag == px {
		goto aW
	}
	py = m.G10
	if ag == py {
		goto aW
	}
	pz = m.G5
	if ag != pz {
		goto dh
	}
aW:
	pA = m.G9
	h3 = base.B2i32(ag == pA)
di:
	h4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h4 {
		goto aX
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h5
	if h5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	if h3 != 0 {
		goto dj
	}
	h = c
	f = 0
	e = g
b:
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+56))
	if i9 == 0 {
		goto dk
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	if ja != 0 {
		goto dl
	}
dk:
	qe = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qe
	qf = m.G1
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, qf+58385, b+32)
	a = m.M
	qj = m.G5
	K = h
	L = f
	v = qj
	N = e
	O = d
	P = 613
	goto c
aY:
	mT = 0
	dN = i
	dO = c
	dP = mR
	dQ = b
	dR = l
	dS = mT
	dT = mT
	dU = g
	dV = d
	dW = 607
	dX = dJ
	dY = dJ
	dZ = dJ
	d0 = mS
	goto T
aZ:
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 609
	aW = dI
	aX = dI
	aY = dI
	aZ = aH
	goto f
aa:
	at = i
	au = fE
	av = fF
	aw = b
	ax = l
	ay = fG
	az = fH
	aA = fI
	aB = d
	aC = fJ
	aD = ch
	aE = ch
	aF = ch
	aG = fK
	goto e
h:
	fE = b9
	fF = ca
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	ch = cg
	fK = cb
	goto aa
a0:
	b9 = h
	ca = mN
	cb = f
	cc = 0
	cd = mO
	ce = e
	cf = mP
	cg = mQ
	goto h
a1:
	K = h
	L = f
	v = mM
	N = e
	O = d
	P = 614
	goto c
a2:
	ck = i
	cl = mB
	cm = mC
	cn = 0
	co = mD
	cp = d
	cq = mE
	cr = mF
	cs = mG
	ba = mH
	ct = mI
	cu = mJ
	cv = mK
	cw = mL
	goto g
a3:
	mB = mt
	mC = mu
	mD = e
	mE = mv
	mF = mw
	mG = mx
	mH = my
	mI = 0
	mJ = mz
	mK = mA
	mL = f
	goto a2
a4:
	mt = mm
	mu = l
	mv = mo
	mw = mp
	mx = mq
	my = mr
	mz = ms
	mA = mn
	goto a3
ab:
	ml = m.G5
	if dH != 0 {
		goto dm
	}
	y = i
	z = dD
	A = b
	B = f
	C = dE
	D = e
	E = d
	F = dF
	G = ml
	H = dG
	I = l
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mi
	mj = m.G1
	if me != 0 {
		goto dn
	}
	mk = 100125
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj + mk
	ta = m.G26
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mj+42843, b+80)
	a = m.M
	dD = mc
	dE = md
	dF = mf
	dG = mg
	dH = mh
	goto ab
a6:
	l9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < l9 {
		goto a7
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ma
	if ma != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	dC = m.G5
	mb = 614
	s9 = Fn10135(m)
	a = m.M
	if s9 == 0 {
		goto dp
	}
	dD = h
	dE = dC
	dF = mb
	dG = dC
	dH = ao
	goto ab
d:
	y = i
	z = bn
	A = b
	B = f
	C = U
	D = e
	E = d
	F = ab
	G = U
	H = T
	I = l
	goto a
a8:
	rK = m.G5
	if eH != 0 {
		goto dq
	}
	o = x
	p = rK
q:
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[85])))
	k3 = m.Env.PySequence_Contains(m, o, so)
	a = m.M
	sp = m.G5
	if 0 <= k3 {
		goto dr
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 622
	G = sp
	H = n
	I = l
	goto a
a9:
	qP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	qQ = m.G23
	if qP == qQ {
		goto ds
	}
	jp = -2147483646
	bm = 0
	bO = aI
	jq = ev
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bm
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qS
	r = Fn9963(m, bO, jq, jp)
	a = m.M
	if bm == 0 {
		goto ac
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jr {
		goto ac
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = js
	if js != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	jt = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jt {
		goto ba
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ju
	if ju != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ba:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jv
	qT = m.G5
	if r == jv {
		mM = qT
		goto a1
	}
	jw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qU = m.G32
	if jw == qU {
		goto du
	}
	qV = m.G31
	if jw != qV {
		goto dv
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != 2 {
		bQ = jx
		goto bb
	}
	jy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jz {
		jA = jy
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jz + 1
	qW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jA = qW
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	fa = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jB <= 1073741823 {
		jI = jB
		jJ = bP
		fd = fa
		goto bc
	}
	bS = bP
	bT = fa
bd:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		T = bS
		bn = bT
		goto r
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jL
	if jL == 0 {
		jT = r
		jU = bS
		jV = bT
		goto be
	}
	T = bS
	bn = bT
r:
	rb = m.G5
	jW = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < jW {
		goto bf
	}
	rc = m.G5
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = jX
	if jX != 0 {
		goto bf
	}
	rd = m.G5
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jY {
		goto bg
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jZ
	if jZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[87])))
	j0 = m.Env.PySequence_Contains(m, T, rf)
	a = m.M
	rg = m.G5
	j1 = 615
	if j0 < 0 {
		U = rg
		ab = j1
		goto d
	}
	if j0 != 1 {
		goto dx
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[88])))
	j2 = m.Env.PySequence_Contains(m, T, ri)
	a = m.M
	rj = m.G5
	if j2 < 0 {
		U = rj
		ab = j1
		goto d
	}
	if j2 == 0 {
		goto dy
	}
dx:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[88])))
	j3 = m.Env.PySequence_Contains(m, T, rl)
	a = m.M
	rm = m.G5
	j4 = 616
	if j3 < 0 {
		U = rm
		ab = j4
		goto d
	}
	if j3 != 1 {
		goto bh
	}
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[87])))
	j5 = m.Env.PySequence_Contains(m, T, ro)
	a = m.M
	rp = m.G5
	if j5 < 0 {
		U = rp
		ab = j4
		goto d
	}
	if j5 != 0 {
		goto bh
	}
dy:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j6
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = rr
	rs = m.G26
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	bV = Fn9963(m, rt, b+228, -2147483647)
	a = m.M
	ru = m.G5
	dr = 617
	if bV == j6 {
		U = ru
		ab = dr
		goto d
	}
	fg = 0
	Fn10006(m, bV, fg, fg, fg)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	rv = m.G5
	if 1073741823 < j7 {
		U = rv
		ab = dr
		goto d
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j8
	rw = m.G5
	if j8 != 0 {
		U = rw
		ab = dr
		goto d
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	rx = m.G5
	U = rx
	ab = dr
	goto d
bi:
	qJ = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qJ
	qK = m.G1
	qL = m.G15
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, qK+58385, b+176)
	a = m.M
	qO = m.G5
	K = c
	L = 0
	v = qO
	N = g
	O = d
	P = 608
	goto c
bj:
	if hU != 0 {
		goto p
	}
	h = c
	f = 0
	e = g
	goto b
s:
	hU = base.B2i32(0 < dg)
	goto bj
ad:
	if bH == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bE&2 != 0 {
		goto dz
	}
	hT = bH
dA:
	dg = hT
	goto s
dB:
	pr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bH = pr - ps
	goto ad
bk:
	K = c
	L = hR
	v = hS
	N = g
	O = d
	P = 607
	goto c
t:
	hQ = 0
	pq = m.G5
	if hQ <= bG {
		hU = bG
		goto bj
	}
	hR = hQ
	hS = pq
	goto bk
aV:
	po = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	pp = Fn10117(m, po)
	a = m.M
	bG = pp
	goto t
dd:
	pl = m.G12
	if hF != pl {
		goto aV
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if bE != eJ {
		goto dC
	}
	bF = int32(uint32(bE) >> 3)
dD:
	if bF == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bF == 1 {
		goto dB
	}
	hO = bF<<2 + 8
	eL = bF
	eM = d + hO
	eN = al + hO
dE:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = pm - pn
	if uint32(eL) < 2 {
		bH = eO
		goto ad
	}
	hP = -4
	if eO == 0 {
		eL = eL + -1
		eM = eM + hP
		eN = eN + hP
		goto dE
	}
	bH = eO
	goto ad
de:
	if uint64(base.I64_reinterpret_f64(bs)<<1) < 18437736874454810624 {
		goto dF
	}
	if base.F64_gt(bs, float64(0)) != 0 {
		goto p
	}
	h = c
	f = a2
	e = g
	goto b
dF:
	hG = eI & 3
	if base.F64_ge(bs, float64(0)) == 0 {
		goto dG
	}
	if 1 < uint32(hG) {
		goto p
	}
	if base.F64_lt(bs, float64(1.073741824e+09)) != 0 {
		h = c
		f = a2
		e = g
		goto b
	}
dH:
	pf = m.G5
	am = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	if am != 0 {
		goto dI
	}
	hR = 0
	hS = pf
	goto bk
dG:
	if hG == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if base.F64_gt(bs, float64(-1.073741824e+09)) != 0 {
		goto p
	}
	goto dH
dI:
	pg = m.G9
	if am == pg {
		goto bl
	}
	ph = m.G10
	if am == ph {
		goto bl
	}
	pi = m.G5
	if am != pi {
		goto dJ
	}
bl:
	pj = m.G9
	df = base.B2i32(am == pj)
dK:
	hH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hH {
		bG = df
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hI
	if hI != 0 {
		bG = df
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bG = df
	goto t
dJ:
	pk = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	df = pk
	goto dK
dC:
	hJ = 3
	eK = bE & hJ
	hK = eJ & hJ
	if !(uint32(eK) <= uint32(hK)) {
		dg = -1
		goto s
	}
	if !(uint32(hK) <= uint32(eK)) {
		dg = 1
		goto s
	}
	hL = 3
	hM = int32(uint32(bE) >> (uint(hL) % 32))
	hN = (hM - int32(uint32(eJ)>>(uint(hL)%32))) * (1 - eK)
	if hN != 0 {
		dg = hN
		goto s
	}
	bF = hM
	goto dD
dz:
	hT = 0 - bH
	goto dA
dh:
	h1 = 0
	h2 = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	pB = m.G5
	if h2 < h1 {
		mR = ag
		dJ = pB
		mS = h1
		goto aY
	}
	h3 = h2
	goto di
dj:
	pC = m.G5
	dj = 0
	ah = Fn10127(m, c, dj, dj)
	a = m.M
	if ah == dj {
		K = c
		L = dj
		v = pC
		N = g
		O = d
		P = di
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h6 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = h6 + 1
dL:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h7
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = m.Env.PyObject_VectorcallMethod(m, pE, b+224, int32(-2147483647), h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if h8 < 1073741824 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
ae:
	pF = m.G5
	if ai != 0 {
		goto dN
	}
	K = c
	L = 0
	v = pF
	N = g
	O = d
	P = di
	goto c
dM:
	eR = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eR
	if eR == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ia = eR
dP:
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto ae
dO:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9
	goto dP
dN:
	pG = m.G9
	if ai == pG {
		goto bm
	}
	pH = m.G10
	if ai == pH {
		goto bm
	}
	pI = m.G5
	if ai != pI {
		goto dQ
	}
bm:
	pJ = m.G9
	ie = base.B2i32(ai == pJ)
dR:
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bn
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bn:
	if ie != 0 {
		goto dS
	}
	h = c
	f = 0
	e = g
	goto b
dQ:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	pK = m.G5
	if id < ic {
		mR = ai
		dJ = pK
		mS = ic
		goto aY
	}
	ie = id
	goto dR
dS:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if eS == 0 {
		goto bi
	}
	pL = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if pL == 0 {
		goto bi
	}
	eT = 0
	ij = 608
	eU = m.G5
	bI = m.Env.PySlice_New(m, eU, d, eU)
	a = m.M
	if bI == eT {
		K = c
		L = eT
		v = eU
		N = g
		O = d
		P = ij
		goto c
	}
	pM = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	V = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	pN = m.G5
	if V == 0 {
		K = c
		L = eT
		v = pN
		N = g
		O = d
		P = ij
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pO = m.G31
	if im == pO {
		goto dT
	}
	pP = m.G32
	if im != pP {
		goto dU
	}
dT:
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if in <= 1073741823 {
		goto dV
	}
	s = V
	bJ = 0
	do = 0
af:
	W = 0
	a3 = do
dW:
	if bJ != 0 {
		goto dX
	}
	pU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pV = m.G31
	iv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pU != pV {
		goto dY
	}
	if iv <= a3 {
		goto u
	}
	pW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(pW+a3<<2)))
	iw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if iw < 1073741824 {
		iy = iw
		eY = eW
		goto bp
	}
	eZ = eW
bq:
	aH = eZ
	iR = a3 + 1
dZ:
	if W == 0 {
		goto ag
	}
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto ag
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	iU = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[75])))
	e4 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[91])))
	p7 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, p6, e4, p7)
	a = m.M
	if bK == 0 {
		goto d0
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iV {
		a6 = bK
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iV + 1
	a6 = bK
br:
	iY = 0
	iZ = m.Env.PySequence_Contains(m, a6, aH)
	a = m.M
	qd = m.G5
	if iY <= iZ {
		goto d1
	}
	b9 = c
	ca = a6
	cb = aH
	cc = s
	cd = iY
	ce = g
	cf = 609
	cg = qd
	goto h
bs:
	if 1073741823 < eV {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	iu = eV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iu
	if iu != 0 {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	s = dl
	bJ = dm
	do = dn
	goto af
dU:
	pQ = m.G5
	iq = 0
	ir = 608
	dk = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if dk != 0 {
		goto d2
	}
	is = 0
	fE = c
	fF = V
	fG = is
	fH = iq
	fI = g
	fJ = ir
	ch = pQ
	fK = is
	goto aa
dV:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	ip = 0
	eV = io
	dl = V
	dm = ip
	dn = ip
	goto bs
d2:
	pR = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	pS = m.G5
	if it == 0 {
		fE = c
		fF = V
		fG = dk
		fH = iq
		fI = g
		fJ = ir
		ch = pS
		fK = 0
		goto aa
	}
	pT = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = pT
	dl = dk
	dm = it
	dn = -1
	goto bs
bt:
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
	h = i4
	f = i5
	e = i7
	goto b
d3:
	i2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i2 {
		h = c
		f = aH
		e = g
		goto b
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i3
	if i3 != 0 {
		h = c
		f = aH
		e = g
		goto b
	}
	i4 = c
	i5 = aH
	i6 = s
	i7 = g
	goto bt
u:
	iB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iB {
		goto bu
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iC
	if iC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	a4 = 0
	af = Fn10163(m, c, a4, a4, a4, b+268, a4, a4, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = af
	p0 = m.G5
	if af == a4 {
		iQ = p0
		goto bv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = iD + 1
d4:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	bk = m.Env.PyObject_VectorcallMethod(m, p2, b+224, int32(-2147483647), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iF {
		goto ah
	}
	e1 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e1
	if e1 != 0 {
		iH = e1
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iG {
		goto ah
	}
	iH = iG
d5:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iI
	if iI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iJ
	p3 = m.G5
	if bk == iJ {
		iQ = p3
		goto bv
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[93])))
	bl = Fn10164(m, d, p5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	e2 = m.G5
	if bl != 0 {
		goto d6
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = bk
	aS = 0
	aT = g
	aU = d
	aV = 612
	aW = e2
	aX = e2
	aY = e2
	aZ = W
	goto f
dX:
	iz = m.T0[bJ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if iz != 0 {
		aH = iz
		iR = a3
		goto dZ
	}
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto u
	}
	pX = m.G27
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	e0 = m.G5
	pZ = Fn9995(m, iA, pY)
	a = m.M
	if pZ != 0 {
		goto d7
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 608
	aW = e0
	aX = e0
	aY = e0
	aZ = W
	goto f
bp:
	*(*int32)(unsafe.Add(a, uint32(eY))) = iy + 1
	eZ = eY
	goto bq
dY:
	if iv <= a3 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(s+16+a3<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ix {
		eZ = eX
		goto bq
	}
	iy = ix
	eY = eX
	goto bp
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
bv:
	K = c
	L = W
	v = iQ
	N = g
	O = d
	P = 612
	goto c
d6:
	a5 = 0
	e3 = m.G5
	dp = Fn10163(m, c, a5, a5, b+264, a5, a5, a5, a5)
	a = m.M
	if dp == 0 {
		mB = c
		mC = l
		mD = g
		mE = 612
		mF = a5
		mG = e3
		mH = bl
		mI = bk
		mJ = e3
		mK = e3
		mL = W
		goto a2
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iK {
		goto bw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iL
	if iL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto bx
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iN
	if iN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bx:
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(iO <= 1073741823) {
		h = dp
		f = W
		e = bk
		goto b
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iP
	if iP != 0 {
		h = dp
		f = W
		e = bk
		goto b
	}
	i4 = dp
	i5 = W
	i6 = c
	i7 = bk
	goto bt
d0:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d8
	}
	p8 = m.G18
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.G5
	qb = m.Env.PyErr_GivenExceptionMatches(m, iW, p9)
	a = m.M
	if qb == 0 {
		dI = qa
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	qc = m.G5
	iX = Fn9980(m, e4)
	a = m.M
	if iX == 0 {
		dI = qc
		goto aZ
	}
	a6 = iX
	goto br
d1:
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i0 {
		goto by
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i1
	if i1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	if iZ != 0 {
		W = aH
		a3 = iR
		goto dW
	}
	goto d3
dl:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[94])))
	qm = m.G5
	X = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, h, ql)
	a = m.M
	if X == 0 {
		K = h
		L = f
		v = qm
		N = e
		O = d
		P = 613
		goto c
	}
	qn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[95])))
	qo = m.G5
	if bL != qo {
		goto d9
	}
	qp = m.G5
	if X != qp {
		goto v
	}
	bM = 1
w:
	jg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bz:
	qB = m.G5
	if bM != 0 {
		goto ea
	}
	n = qB
	x = h
	goto a8
eb:
	qA = m.Env.PyUnicode_Equal(m, X, bL)
	a = m.M
	bM = base.B2i32(qA != 0)
	goto w
v:
	qt = m.G5
	jb = 613
	an = m.Env.PyObject_RichCompare(m, X, bL, int32(2))
	a = m.M
	if an != 0 {
		goto ec
	}
	jc = 0
	b9 = h
	ca = X
	cb = f
	cc = jc
	cd = jc
	ce = e
	cf = jb
	cg = qt
	goto h
d9:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qq = m.G34
	if e5 == qq {
		goto v
	}
	qr = m.G12
	if e5 != qr {
		goto ed
	}
	if X != bL {
		goto v
	}
	bM = 1
	goto w
ed:
	qs = m.G14
	if e5 != qs {
		goto v
	}
	if X != bL {
		goto eb
	}
	bM = 1
	goto w
ec:
	qu = m.G9
	if an == qu {
		goto bA
	}
	qv = m.G10
	if an == qv {
		goto bA
	}
	qw = m.G5
	if an != qw {
		goto ee
	}
bA:
	qx = m.G9
	e6 = base.B2i32(an == qx)
ef:
	jd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bB:
	jf = 0
	qz = m.G5
	if jf <= e6 {
		bM = e6
		goto w
	}
	mN = X
	mO = jf
	mP = jb
	mQ = qz
	goto a0
ee:
	qy = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	e6 = qy
	goto ef
ea:
	ji = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[75])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[96])))
	qD = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, qC, e7, qD)
	a = m.M
	if bN == 0 {
		goto eg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jj {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jj + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	aI = bN
	goto a9
eg:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto bC
	}
	qE = m.G18
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = m.Env.PyErr_GivenExceptionMatches(m, jk, qF)
	a = m.M
	if qG != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qH = m.G5
	K = h
	L = f
	v = qH
	N = e
	O = d
	P = 614
	goto c
bC:
	e8 = Fn9980(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	qI = m.G5
	if e8 != 0 {
		aI = e8
		goto a9
	}
	mM = qI
	goto a1
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
ds:
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
ej:
	jm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jm {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jm + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dq
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto bD
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bD:
	jp = 3
	bm = e9
	bO = dq
	jq = b + 224
	goto dt
be:
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	T = jU
	bn = jV
	goto r
el:
	jO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jO {
		goto bE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jP
	if jP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	q8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(q8)+112))
	ao = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
	if ao != 0 {
		goto em
	}
	l8 = 0
	goto a6
bF:
	jN = 0
	b9 = h
	ca = r
	cb = f
	cc = jN
	cd = jN
	ce = e
	cf = 614
	cg = jM
	goto h
dv:
	q7 = m.G5
	Y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if Y != 0 {
		goto el
	}
	jM = q7
	goto bF
bc:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jI + 1
	bS = jJ
	bT = fd
	goto bd
en:
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	jG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jG {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = jG + 1
eo:
	fc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741824 <= jH {
		bS = bR
		bT = fc
		goto bd
	}
	jI = jH
	jJ = bR
	fd = fc
	goto bc
bb:
	if bQ < 3 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	qX = m.G1
	qY = m.G26
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, qX+99663, b+144)
	a = m.M
	q1 = m.G5
	jM = q1
	goto bF
du:
	jC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jC == 2 {
		goto en
	}
	bQ = jC
	goto bb
ep:
	fb = 0
	q2 = m.G5
	jD = 614
	if bQ < fb {
		mN = r
		mO = fb
		mP = jD
		mQ = q2
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	jE = m.G1
	if bQ == 1 {
		goto eq
	}
	jF = 20997
er:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jE + jF
	q3 = m.G26
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = m.Env.PyErr_Format(m, q4, jE+42843, b+160)
	a = m.M
	q6 = m.G5
	b9 = h
	ca = r
	cb = f
	cc = 0
	cd = fb
	ce = e
	cf = jD
	cg = q6
	goto h
eq:
	jF = 100125
	goto er
em:
	bU = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if bU == 0 {
		l8 = 1
		goto a6
	}
	jQ = 0
	q9 = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	ra = Fn10133(m, q9, 2)
	a = m.M
	ff = m.G5
	if !(jQ <= ra) {
		ck = i
		cl = h
		cm = l
		cn = Y
		co = e
		cp = d
		cq = 614
		cr = jQ
		cs = ff
		ba = ao
		ct = bU
		cu = ff
		cv = ff
		cw = f
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jR {
		T = ao
		bn = bU
		goto r
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jS
	if jS != 0 {
		T = ao
		bn = bU
		goto r
	}
	jT = Y
	jU = ao
	jV = bU
	goto be
bh:
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[87])))
	j9 = m.Env.PySequence_Contains(m, T, rz)
	a = m.M
	rA = m.G5
	ka = 618
	if j9 < 0 {
		U = rA
		ab = ka
		goto d
	}
	if j9 != 1 {
		goto x
	}
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[88])))
	kb = m.Env.PySequence_Contains(m, T, rC)
	a = m.M
	rD = m.G5
	if kb < 0 {
		U = rD
		ab = ka
		goto d
	}
	if kb != 1 {
		goto x
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[97])))
	ap = Fn9956(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ap
	rG = m.G5
	kc = 619
	if ap == 0 {
		U = rG
		ab = kc
		goto d
	}
	rH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rI = m.G23
	if rH == rI {
		goto es
	}
	bW = ap
	kh = -2147483647
	fi = 0
	ki = ev
et:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fi
	dt = Fn9963(m, bW, ki, kh)
	a = m.M
	Fn9935(m, fi)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kj {
		goto bG
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kk
	if kk != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bG:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	rJ = m.G5
	if dt == kl {
		U = rJ
		ab = kc
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	n = T
	x = bn
	goto a8
es:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < kd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = kd + 1
eu:
	ke = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ke {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ke + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	kf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kf {
		goto bH
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kg
	if kg != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bH:
	bW = ds
	kh = 2
	fi = fh
	ki = b + 224
	goto et
ai:
	mt = x
	mu = fB
	mv = fC
	mw = fD
	mx = n
	my = t
	mz = dB
	mA = dB
	goto a3
bI:
	s7 = m.G5
	s8 = m.G9
	fB = s8
	fC = l6
	fD = l7
	dB = s7
	goto ai
bJ:
	dN = i
	dO = x
	dP = a8
	dQ = b
	dR = l5
	dS = kR
	dT = 0
	dU = e
	dV = d
	dW = 621
	dX = n
	dY = fA
	dZ = fA
	d0 = f
	goto T
y:
	aN = i
	aO = o
	aP = b
	aQ = l
	aR = u
	aS = dy
	aT = e
	aU = d
	aV = dz
	aW = n
	aX = dA
	aY = p
	aZ = f
	goto f
bK:
	lY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lY {
		goto bL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lZ
	if lZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bL:
	l4 = 623
	s6 = Fn10135(m)
	a = m.M
	if s6 == 0 {
		goto ew
	}
	dD = o
	dE = p
	dF = l4
	dG = n
	dH = aq
	goto ab
bM:
	s4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	s5 = m.G23
	if s4 == s5 {
		goto ex
	}
	b8 = aK
	bq = 0
	lK = -2147483647
	lL = ev
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bq
	dx = Fn9963(m, b8, lL, lK)
	a = m.M
	if bq == 0 {
		goto aj
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lM {
		goto aj
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lN
	if lN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aj:
	lO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lO {
		goto bN
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lP
	if lP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if dx != 0 {
		goto ez
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	lE = m.G1
	if a8 != 0 {
		goto eB
	}
	lF = 20997
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lE + lF
	sZ = m.G26
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, lE+42843, b+128)
	a = m.M
	s2 = m.G5
	s3 = m.G9
	l5 = s3
	fA = s2
	goto bJ
dq:
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[98])))
	ko = m.Env.PySequence_Contains(m, x, rM)
	a = m.M
	rN = m.G9
	kp = m.G5
	if !(0 <= ko) {
		y = i
		z = x
		A = b
		B = f
		C = kp
		D = e
		E = d
		F = 620
		G = kp
		H = n
		I = rN
		goto a
	}
	rO = m.G5
	if ko != 1 {
		o = x
		p = rO
		goto q
	}
	rP = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[99])))
	rQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if kr == 0 {
		goto eD
	}
	rR = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, x, kq)
	a = m.M
	a7 = rR
eE:
	rT = m.G9
	ks = m.G5
	if a7 != 0 {
		goto eF
	}
	y = i
	z = x
	A = b
	B = f
	C = ks
	D = e
	E = d
	F = 621
	G = ks
	H = n
	I = rT
	goto a
eD:
	rS = m.Env.PyObject_GetAttr(m, x, kq)
	a = m.M
	a7 = rS
	goto eE
eF:
	kt = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[100])))
	t = Fn9966(m, a7, rV, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t
	rW = m.G9
	rX = m.G5
	if t != 0 {
		goto eG
	}
	kS = a7
	kT = rW
	kU = 0
	kV = kt
	kW = 621
	fr = rX
eH:
	at = i
	au = x
	av = kS
	aw = b
	ax = kT
	ay = kU
	az = kV
	aA = e
	aB = d
	aC = kW
	aD = n
	aE = fr
	aF = fr
	aG = f
	goto e
z:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kZ {
		goto bO
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k0
	if k0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	sk = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < k1 {
		o = bo
		p = bp
		goto q
	}
	sl = m.G5
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = k2
	if k2 != 0 {
		o = bo
		p = bp
		goto q
	}
	sm = m.G5
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
	o = bo
	p = bp
	goto q
eI:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		bo = a8
		bp = bY
		goto z
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		bo = a8
		bp = bY
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bo = a8
	bp = bY
	goto z
eG:
	ku = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ku {
		goto bP
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kv
	if kv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bP:
	kw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rY = m.G32
	if kw == rY {
		goto eJ
	}
	rZ = m.G31
	if kw != rZ {
		goto eK
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kx != 2 {
		bX = kx
		goto bQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kz {
		kA = ky
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = kz + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kA = r0
eL:
	fj = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(fj)))
	if kB <= 1073741823 {
		kI = kB
		kJ = du
		fm = fj
		goto bR
	}
	fn = du
	fo = fj
bS:
	kK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kK {
		goto bT
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kL
	if kL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bo = fn
	bp = fo
	goto z
eK:
	sa = m.G5
	sb = m.G9
	Z = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Z != 0 {
		goto eM
	}
	fB = sb
	fC = 621
	fD = 0
	dB = sa
	goto ai
bR:
	*(*int32)(unsafe.Add(a, uint32(fm))) = kI + 1
	fn = kJ
	fo = fm
	goto bS
eN:
	dv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kG {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kG + 1
eO:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741824 <= kH {
		fn = dv
		fo = fl
		goto bS
	}
	kI = kH
	kJ = dv
	fm = fl
	goto bR
bQ:
	if bX < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	r1 = m.G1
	r2 = m.G26
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+99663, b+96)
	a = m.M
	l6 = 621
	l7 = 0
	goto bI
eJ:
	kC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kC == 2 {
		goto eN
	}
	bX = kC
	goto bQ
eP:
	fk = 0
	kD = 621
	r5 = m.G5
	r6 = m.G9
	if bX < fk {
		fB = r6
		fC = kD
		fD = fk
		dB = r5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	kE = m.G1
	if bX == 1 {
		goto eQ
	}
	kF = 20997
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE + kF
	r7 = m.G26
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_Format(m, r8, kE+42843, b+112)
	a = m.M
	l6 = kD
	l7 = fk
	goto bI
eQ:
	kF = 100125
	goto eR
eM:
	kM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kM {
		goto bU
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kN
	if kN != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bU:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fp
	sc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	a8 = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if a8 == fp {
		kO = fp
		goto eS
	}
	bY = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bY != 0 {
		goto eT
	}
	kO = 1
eS:
	kP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kP {
		goto bV
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kQ
	if kQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	kR = 0
	sd = m.G5
	se = m.G9
	sf = Fn10135(m)
	a = m.M
	if sf == kR {
		goto eA
	}
	l5 = se
	fA = sd
	goto bJ
eT:
	sg = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	sh = Fn10133(m, sg, 2)
	a = m.M
	si = m.G9
	sj = m.G5
	if 0 <= sh {
		goto eI
	}
	kS = a8
	kT = si
	kU = bY
	kV = Z
	kW = 621
	fr = sj
	goto eH
dr:
	sq = m.G5
	if k3 == 1 {
		goto eU
	}
	ar = o
	as = sq
eV:
	lB = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[75])))
	fx = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[101])))
	sV = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, fx, sV)
	a = m.M
	if b7 == 0 {
		goto eW
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lC {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = lC + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	aK = b7
	goto bM
eU:
	sr = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[99])))
	ss = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if k5 == 0 {
		goto eY
	}
	st = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, o, k4)
	a = m.M
	aJ = st
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aJ
	sv = m.G5
	if aJ != 0 {
		goto e0
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 623
	G = sv
	H = n
	I = l
	goto a
eY:
	su = m.Env.PyObject_GetAttr(m, o, k4)
	a = m.M
	aJ = su
	goto eZ
e0:
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[102])))
	k6 = 0
	sy = m.G5
	u = Fn9966(m, aJ, sx, k6)
	a = m.M
	if u == 0 {
		mm = o
		mn = p
		mo = 623
		mp = k6
		mq = n
		mr = aJ
		ms = sy
		goto a4
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k7 {
		goto bW
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k8
	if k8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sz = m.G32
	if k9 == sz {
		goto e1
	}
	sA = m.G31
	if k9 != sA {
		goto e2
	}
	la = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if la != 2 {
		b0 = la
		goto bX
	}
	lb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lc {
		ld = lb
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lc + 1
	sB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ld = sB
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bZ
	fs = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	le = *(*int32)(unsafe.Add(a, uint32(fs)))
	if le <= 1073741823 {
		ll = le
		fv = fs
		lm = bZ
		goto bY
	}
	b2 = fs
	b3 = bZ
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ln {
		b5 = b2
		b6 = b3
		goto A
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lo
	if lo == 0 {
		lu = b2
		lv = b3
		lw = u
		goto b0
	}
	b5 = b2
	b6 = b3
A:
	lx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	sR = m.G5
	lz = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < lz {
		goto b2
	}
	sS = m.G5
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = lA
	if lA != 0 {
		goto b2
	}
	sT = m.G5
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
b2:
	ar = b6
	as = b5
	goto eV
b0:
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
	b5 = lu
	b6 = lv
	goto A
e2:
	sM = m.G5
	aa = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aa != 0 {
		goto e4
	}
	dy = 0
	dz = 623
	dA = sM
	goto y
bY:
	*(*int32)(unsafe.Add(a, uint32(fv))) = ll + 1
	b2 = fv
	b3 = lm
	goto bZ
e5:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b1
	lj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lj {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = lj + 1
e6:
	fu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741824 <= lk {
		b2 = fu
		b3 = b1
		goto bZ
	}
	ll = lk
	fv = fu
	lm = b1
	goto bY
bX:
	if b0 < 3 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sC = m.G1
	sD = m.G26
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, sC+99663, b+48)
	a = m.M
	sG = m.G5
	dy = 0
	dz = 623
	dA = sG
	goto y
e1:
	lf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if lf == 2 {
		goto e5
	}
	b0 = lf
	goto bX
e7:
	ft = 0
	lg = 623
	sH = m.G5
	if b0 < ft {
		dy = ft
		dz = lg
		dA = sH
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	lh = m.G1
	if b0 == 1 {
		goto e8
	}
	li = 20997
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lh + li
	sI = m.G26
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, lh+42843, b+64)
	a = m.M
	sL = m.G5
	dy = ft
	dz = lg
	dA = sL
	goto y
e8:
	li = 100125
	goto e9
e4:
	lp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lp {
		goto b3
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lq
	if lq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b3:
	sN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(sN)+112))
	aq = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aq
	if aq == 0 {
		lX = 0
		goto bK
	}
	b4 = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if b4 == 0 {
		lX = 1
		goto bK
	}
	lr = 0
	sO = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	sP = Fn10133(m, sO, 2)
	a = m.M
	sQ = m.G5
	if !(lr <= sP) {
		ck = i
		cl = o
		cm = l
		cn = aa
		co = e
		cp = d
		cq = 623
		cr = b4
		cs = n
		ba = aq
		ct = lr
		cu = sQ
		cv = p
		cw = f
		goto g
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ls {
		b5 = b4
		b6 = aq
		goto A
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	if lt != 0 {
		b5 = b4
		b6 = aq
		goto A
	}
	lu = b4
	lv = aq
	lw = aa
	goto b0
eW:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD == 0 {
		goto b4
	}
	sW = m.G18
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, lD, sX)
	a = m.M
	if sY != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
b4:
	fy = Fn9980(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fy
	if fy != 0 {
		aK = fy
		goto bM
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
eB:
	lF = 100125
	goto eC
ex:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lG {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lG + 1
fb:
	lH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lH {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = lH + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dw
	lI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lI {
		goto b5
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lJ
	if lJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b5:
	b8 = dw
	bq = fz
	lK = 2
	lL = b + 224
	goto ey
ez:
	lQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lQ {
		goto b6
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lR
	if lR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
b6:
	a9 = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if a9 == 0 {
		y = i
		z = ar
		A = b
		B = f
		C = p
		D = e
		E = d
		F = 625
		G = as
		H = n
		I = l
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e
	lT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lT {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = lT + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = n
	lU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lU {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = lU + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = ar
	lV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lV {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lV + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = as
	lW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lW {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = lW + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = p
	cK = i
	cL = ar
	cM = a9
	a0 = b
	cN = f
	cO = p
	cP = e
	cQ = d
	cR = as
	cS = n
	ec = l
	goto ao
ew:
	mc = o
	md = p
	me = base.B2i32(aq == 0)
	mf = l4
	mg = n
	mh = aq
	mi = lX
	goto a5
dp:
	mc = h
	md = dC
	me = base.B2i32(ao == 0)
	mf = mb
	mg = dC
	mh = ao
	mi = l8
	goto a5
dn:
	mk = 20997
	goto do
dm:
	mm = dD
	mn = dE
	mo = dF
	mp = 0
	mq = dG
	mr = dH
	ms = ml
	goto a4
}
func Fn10379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn10278(m, nw+76456, z, nw+2424)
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[103])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n4
	n5 = m.G15
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	bQ = Fn10268(m, n6, b+84, -2147483647)
	a = m.M
	Fn10253(m, dr)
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
	Fn10315(m, bQ, bR, bR)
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
	fn = Fn10382(m, bP)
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
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[105])))
	lL = Fn10388(m, s5, p)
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
	ua = m.G19
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	m.Env.PyErr_SetString(m, ub, t9+41256)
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
	hi = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[106])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[107])))
	of = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(of)+64))
	if hl == 0 {
		goto bY
	}
	og = m.G1
	oh = m.Env.Py_EnterRecursiveCall(m, og+10430)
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
	hs = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[106])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[108])))
	op = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(op)+64))
	if hx == 0 {
		goto b2
	}
	oq = m.G1
	or = m.Env.Py_EnterRecursiveCall(m, oq+10430)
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
	ot = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[110])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[106])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[111])))
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oC)+64))
	if hQ == 0 {
		goto b8
	}
	oD = m.G1
	oE = m.Env.Py_EnterRecursiveCall(m, oD+10430)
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
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[112])))
	fr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[113])))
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
	oX = m.G23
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
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oZ
	dv = Fn10268(m, bW, id, ic)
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
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = m.G26
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	bT = Fn10268(m, oK, b+84, -2147483647)
	a = m.M
	Fn10253(m, dt)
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
	Fn10315(m, bT, bU, bU)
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
	oR = m.G18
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
	h7 = Fn10284(m, fr)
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[116])))
	if pe == 0 {
		goto aB
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[117])))
	ph = m.G5
	a0 = Fn10266(m, pg)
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o6
	o7 = m.G26
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	bX = Fn10268(m, o8, b+84, -2147483647)
	a = m.M
	Fn10253(m, dw)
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
	Fn10315(m, bX, bY, bY)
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
	fv = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[119])))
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
	pk = m.G37
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	Fn10315(m, pl, bZ, dz)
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
		ps = Fn10383(m, l3, fv)
		a = m.M
		al = ps
		goto aD
	}
co:
	pt = Fn10384(m, l3, fv)
	a = m.M
	al = pt
	goto aD
cn:
	pv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[120])))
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
		py = Fn10383(m, l3, fw)
		a = m.M
		av = py
		goto aG
	}
cq:
	pz = Fn10384(m, l3, fw)
	a = m.M
	av = pz
	goto aG
cp:
	pB = m.G5
	aB = Fn10385(m, al, av)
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
	fx = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[121])))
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
		pF = Fn10383(m, l3, fx)
		a = m.M
		aw = pF
		goto aK
	}
cs:
	pG = Fn10384(m, l3, fx)
	a = m.M
	aw = pG
	goto aK
cr:
	pI = m.G5
	ax = Fn10385(m, aB, aw)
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
	pL = m.G15
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, pK+58385, b+64)
	a = m.M
	pO = m.G5
	f1 = pO
	lG = ax
	lH = 226
	lI = 0
	goto ah
cu:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[122])))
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
	aC = Fn10385(m, ax, a1)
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
	pT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[112])))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[113])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[123])))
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
	pV = m.G18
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
	i1 = Fn10284(m, fy)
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
	p5 = m.G23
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
	dA = Fn10268(m, b1, jc, jb)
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[116])))
	if qi == 0 {
		goto aU
	}
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[117])))
	ql = m.G5
	a3 = Fn10266(m, qk)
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
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qa
	qb = m.G26
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	b2 = Fn10268(m, qc, b+84, -2147483647)
	a = m.M
	Fn10253(m, dB)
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
	Fn10315(m, b2, b3, b3)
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
	qt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[112])))
	fD = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[113])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[123])))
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
	qo = m.G37
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	Fn10315(m, qp, b4, dE)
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
	qv = m.G18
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
	jv = Fn10284(m, fD)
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
	qG = m.G23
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
	dF = Fn10268(m, b6, jE, jF)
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[105])))
	kk = Fn10388(m, rp, Q)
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
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[125])))
	kn = Fn10389(m, Q, rs)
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
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rv
	rw = m.G26
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	cf = Fn10268(m, rx, b+84, -2147483647)
	a = m.M
	Fn10253(m, dY)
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
	Fn10315(m, cf, cg, cg)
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
	qR = m.G32
	if jQ == qR {
		goto cU
	}
	qS = m.G31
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
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qK
	qL = m.G26
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	b7 = Fn10268(m, qM, b+84, -2147483647)
	a = m.M
	Fn10253(m, dH)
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
	Fn10315(m, b7, b8, b8)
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
	qZ = m.G26
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, qY+99663, b+16)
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
	j3 = 20997
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2 + j3
	q4 = m.G26
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, j2+42843, b+32)
	a = m.M
	q7 = m.G5
	af = q7
	aq = j1
	ar = fM
	goto f
c9:
	j3 = 100125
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
	cd = q9 + 20997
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
	rj = Fn10387(m)
	a = m.M
	if rj != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	rk = m.G1
	rl = m.G26
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_Format(m, rm, rk+42843, b+48)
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
	ka = rb + 100125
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
	cd = rd + 20997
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
	ka = rc + 20997
	kb = 2
	kc = aG
	goto de
dg:
	re = m.G1
	dV = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if dV == 0 {
		cd = re + 20997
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
		cd = rf + 20997
		ce = 5
		a6 = aG
		a7 = dV
		a8 = cc
		a9 = a5
		goto n
	}
	rg = m.T0[aF].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	rh = Fn10386(m, rg, 6)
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
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[105])))
	kr = Fn10388(m, rD, P)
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
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[128])))
	ku = Fn10390(m, P, rG)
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
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rJ
	rK = m.G26
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	ch = Fn10268(m, rL, b+84, -2147483647)
	a = m.M
	Fn10253(m, d0)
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
	Fn10315(m, ch, ci, ci)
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
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[105])))
	ky = Fn10388(m, rR, R)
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
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[128])))
	kB = Fn10390(m, R, rU)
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
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rX
	rY = m.G26
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	cj = Fn10268(m, rZ, b+84, -2147483647)
	a = m.M
	Fn10253(m, d2)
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
	Fn10315(m, cj, ck, ck)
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
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[105])))
	kF = Fn10388(m, r5, U)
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[131])))
	kI = Fn10390(m, U, r8)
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
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sb
	sc = m.G26
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	cl = Fn10268(m, sd, b+84, -2147483647)
	a = m.M
	Fn10253(m, d4)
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
	Fn10315(m, cl, cm, cm)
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
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[105])))
	kM = Fn10388(m, sj, T)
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
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[131])))
	kP = Fn10390(m, T, sm)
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
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sp
	sq = m.G26
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	cn = Fn10268(m, sr, b+84, -2147483647)
	a = m.M
	Fn10253(m, d6)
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
	Fn10315(m, cn, co, co)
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
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[105])))
	kT = Fn10388(m, sx, S)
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
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[134])))
	kV = Fn10389(m, S, sA)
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
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sD
	sE = m.G26
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	cp = Fn10268(m, sF, b+84, -2147483647)
	a = m.M
	Fn10253(m, d8)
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
	Fn10315(m, cp, cq, cq)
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
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[136])))
	sM = m.G5
	ba = Fn10391(m, U, sL, 8)
	a = m.M
	if ba == 0 {
		c = sM
		d = 250
		e = fP
		goto a
	}
	fQ = m.G5
	kY = 0
	as = Fn10392(m, ba, T, kY)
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
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[137])))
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[138])))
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
	aI = Fn10392(m, aH, bb, fR)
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
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[139])))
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
	aJ = Fn10392(m, aI, bc, k6)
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
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[140])))
	lc = 252
	s0 = m.G5
	bd = Fn10391(m, as, sZ, 48)
	a = m.M
	if bd == 0 {
		en = s0
		lA = lc
		lB = aJ
		goto ak
	}
	fS = 0
	s1 = m.G5
	be = Fn10392(m, aJ, bd, fS)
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
	ea = Fn10392(m, be, S, lh)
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
	s6 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[112])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[141])))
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
	lR = Fn10393(m, p, aL)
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
	bg = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[142])))
	mM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mM {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = mM + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	mN = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[144])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tc
	eq = 254
	td = m.G26
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	ct = Fn10268(m, te, b+84, -2147483647)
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
	s8 = m.G18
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
	lP = Fn10284(m, f3)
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
	Fn10315(m, ct, lU, lU)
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
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[146])))
	lY = Fn10388(m, th, l6)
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
	aM = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[136])))
	tj = m.G5
	if aM == tj {
		goto bi
	}
	if l6 == aM {
		goto o
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tk = m.G34
	if lZ != tk {
		goto dD
	}
	tl = Fn10394(m, l6, aM)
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
	tx = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[112])))
	gb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[147])))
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
	H = Fn10395(m, p, aN, 1)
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
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tu
	tv = m.G26
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	cx = Fn10268(m, tw, b+84, -2147483647)
	a = m.M
	Fn10253(m, mh)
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
	tq = Fn10376(m, tp)
	a = m.M
	ga = tq
	goto dE
dD:
	tm = m.G12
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
	Fn10315(m, cx, mi, mi)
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
	tz = m.G18
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, mn, tA)
	a = m.M
	if tB == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	mo = Fn10284(m, gb)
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
	tD = m.G12
	tE = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[149])))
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
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[150])))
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
	tN = m.G35
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, H, X)
	a = m.M
	if tN != mE {
		aO = mE
		goto j
	}
	tO = m.G35
	mF = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < mF {
		goto r
	}
	tP = m.G35
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = mG
	if mG != 0 {
		goto r
	}
	tQ = m.G35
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
	tW = m.G15
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+99970, b)
	a = m.M
	goto bn
bp:
	tK = m.G12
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
	eu = Fn10392(m, ai, bf, 1)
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
	bh = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[142])))
	mS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mS {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mS + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l7
	mT = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[144])))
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
