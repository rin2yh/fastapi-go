//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p46"
	"unsafe"
)

func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, iP, b, c, iQ, iR, bH, cQ, iS, iT, iU, bI, cR, iV, cS, bJ int32
	var iW, cT, iX, iY, F, cU, cV, cW, iZ, i0, i1, i2, i3, cX, i4, i5 int32
	var r, cY, cZ, c0, i6, i7, c1, c2, c3, a2, i8, c4, i9, a3, bK, a4 int32
	var a5, c5, d, a6, aA, c6, D, ja, jb, c7, jc, bL, c8, bM, c9, da int32
	var bN, bO, db, dc, jd, je, jf, dd, de, jg, df, jh, ji, dg, aB, a7 int32
	var dh, di, jj, dj, bP, jk, dk, jl, jm, q, bQ, bR, dl, an, dm, jn int32
	var jo, dn, do, dp, dq, dr, ds, dt, k, a8, du, dv, n, G, jp, dw int32
	var jq, jr, js, dx, jt, ju, dy, jv, jw, dz, dA, dB, Y, dC, dD, jx int32
	var jy, bS, bT, dE, dF, jz, S, ao, ap, dG, jA, jB, a9, jC, dH, dI int32
	var ba, jD, dJ, dK, dL, jE, dM, bU, jF, dN, jG, jH, Z, bV, dO, jI int32
	var bb, jJ, aC, dP, dQ, jK, jL, jM, jN, jO, jP, dR, jQ, jR, jS, jT int32
	var jU, dS, dT, dU, bc, dV, dW, dX, jV, jW, dY, y, bW, dZ, jX, d0 int32
	var bX, d1, jY, d2, aD, d3, bd, d4, jZ, j0, d5, d6, j, j1, d7, j2 int32
	var d8, j3, be, j4, d9, ea, bf, j5, eb, ec, bY, ed, j6, bZ, j7, aE int32
	var ee, ef, j8, j9, ka, eg, b0, eh, ei, T, ej, kb, b1, kc, aF, ek int32
	var el, kd, ke, kf, em, b2, aG, kg, en, b3, kh, eo, ki, kj, aq, ep int32
	var kk, kl, bg, bh, eq, er, es, et, aH, ar, eu, ev, b4, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, bi, eF, eG, b5, eH, km, b6, kn, aI, eI int32
	var eJ, ko, kp, kq, eK, H, kr, eL, ks, eM, kt, ku, E, eN, eO, eP int32
	var kv, kw, bj, bk, eQ, eR, eS, eT, aJ, as, eU, eV, kx, b7, eW, eX int32
	var eY, eZ, e0, bl, e1, e2, ky, e3, b8, kz, e4, kA, kB, aa, e5, e6 int32
	var kC, kD, e7, b9, kE, e8, kF, kG, U, e9, kH, fa, ca, kI, fb, kJ int32
	var kK, fc, fd, fe, kL, ff, cb, kM, fg, kN, kO, ab, fh, fi, kP, kQ int32
	var fj, cc, kR, fk, kS, kT, V, fl, kU, fm, cd, kV, fn, kW, kX, fo int32
	var fp, fq, kY, fr, ce, kZ, fs, k0, k1, ac, ft, fu, k2, k3, fv, cf int32
	var k4, fw, k5, k6, k7, k8, fx, k9, la, lb, lc, ad, fy, fz, fA, fB int32
	var fC, fD, ld, fE, cg, le, fF, lf, lg, I, fG, lh, fH, li, fI, lj int32
	var lk, ae, fJ, fK, fL, fM, ll, lm, fN, ch, ln, fO, lo, lp, J, fP int32
	var lq, fQ, lr, fR, ls, lt, af, fS, fT, fU, fV, lu, lv, fW, ci, lw int32
	var fX, lx, ly, K, fY, lz, fZ, lA, f0, lB, lC, ag, f1, f2, f3, f4 int32
	var lD, lE, f5, cj, lF, f6, lG, lH, L, f7, lI, f8, lJ, f9, lK, lL int32
	var ah, ga, gb, gc, gd, lM, lN, lO, lP, ai, W, N, ck, ge, gf, lQ int32
	var cl, lR, l, gg, gh, lS, lT, gi, gj, bm, gk, lU, gl, bn, gm, gn int32
	var aK, lV, lW, lX, lY, gp, gq, gr, lZ, l3, l4, aL, gs, aM, gt, aN int32
	var aO, gu, gv, s, gw, gx, l5, cm, at, aP, gy, l6, l7, gz, gA, gB int32
	var gC, gD, aQ, aR, l8, l9, cn, gE, ma, gF, gG, mb, mc, md, me, mf int32
	var aj, gH, gI, gJ, mg, mh, mi, bo, mj, gK, gL, bp, mk, gM, gN, gO int32
	var gP, ml, mm, mn, mo, gQ, gR, gS, mp, mq, co, gT, gU, mr, ms, mt int32
	var mu, mv, mw, au, gV, gW, gX, cp, gY, mx, gZ, g0, my, mz, mA, g1 int32
	var g2, O, P, mB, mC, mD, mE, ak, mF, mG, p, cq, g3, g4, mH, cr int32
	var mI, o, g5, g6, mJ, mK, g7, g8, bq, g9, mL, ha, br, hb, hc, aS int32
	var hd, mM, mN, mO, mP, he, hf, hg, mQ, mR, mS, cs, aT, hh, aU, hi int32
	var aV, aW, hj, hk, hl, t, hm, hn, mT, ct, av, aX, mU, mV, ho, hp int32
	var hq, hr, hs, al, aY, bs, ht, hu, bt, hv, hw, hx, mW, z, hy, mX int32
	var hz, hA, mY, mZ, m0, hB, m1, m2, hC, m3, m4, hD, hE, hF, am, cu int32
	var hG, hH, m5, m6, cv, cw, hI, hJ, m7, X, aw, hK, ax, hL, hM, m8 int32
	var m9, bu, na, hN, hO, bv, nb, hP, hQ, hR, hS, nc, nd, ne, nf, hT int32
	var hU, hV, hW, ng, nh, cx, hX, hY, hZ, h0, h1, h2, h3, cy, h4, ni int32
	var h5, h6, nj, nk, nl, cz, cA, cB, A, B, C, h7, h8, f, e, g int32
	var h, i, h9, ia, bw, bx, by, bz, ib, ic, Q, u, R, bA, id, ie int32
	var bB, ig, ih, bC, ii, ij, bD, ik, il, im, in, nm, io, ip, nn, v int32
	var no, w, np, nq, nr, ns, iq, nt, ir, cC, is, cD, cE, it, iu, cF int32
	var iv, nu, aZ, iw, cG, cH, ix, nv, iy, cI, ay, nw, nx, ny, bE, cJ int32
	var iz, cK, iA, nz, iB, cL, iC, nA, iD, a0, cM, nB, cN, bF, iE, iF int32
	var bG, iG, iH, iI, nC, nD, az, a1, iJ, iK, nE, nF, iL, iM, iN, iO int32
	var cO, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, js, jP, jU, lY, l4, md, mA, mP, mS, m0, nl
	x = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iQ {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		cP = x
	}
T:
	m.G0 = b + 256
	return cP
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1665(m, l0)
	a = m.M
	cP = cO
	goto T
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bA == 0 {
		goto p
	}
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < id {
		goto p
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ie
	if ie != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bB == 0 {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bC == 0 {
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		goto r
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bD == 0 {
		goto s
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ik {
		goto s
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = il
	if il != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto t
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	nm = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if nm == 0 {
		goto bd
	}
	io = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(io)+88))
	if ip != 0 {
		goto be
	}
	v = 0
bf:
	no = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(no)))
	if v == w {
		goto bg
	}
	np = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+84))
	if -1 < nq {
		goto u
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if nr&64 == 0 {
		goto u
	}
	ns = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ns)+84))
	if -1 < iq {
		goto U
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if nt&64 == 0 {
		goto U
	}
	ir = 1
	if v == w {
		aZ = ir
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cC == 0 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if 1 <= is {
		goto bi
	}
	iw = 0
bj:
	cN = iw
V:
	if cN == 0 {
		goto e
	}
bg:
	Fn1740(m, io, b+184, b+252, b+248)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bF == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bG == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
w:
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iI + 38495
	nC = m.G6
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	az = m.Env.PyObject_CallFunction(m, nD, iI+21106, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if az != 0 {
		goto bk
	}
	if a1 == 0 {
		goto e
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iJ {
		goto e
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iK
	if iK == 0 {
		iN = a1
		goto W
	}
e:
	iO = m.G1
	Fn1653(m, iO+20452, R, iO+1412)
	a = m.M
bd:
	cO = 0
	goto o
X:
	ib = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ib {
		Q = bw
		u = by
		R = bz
		goto c
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ic
	if ic != 0 {
		Q = bw
		u = by
		R = bz
		goto c
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	Q = bw
	u = by
	R = bz
	goto c
a:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto Y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if g == 0 {
		Q = f
		u = h
		R = i
		goto c
	}
	bw = f
	bx = g
	by = h
	bz = i
	goto X
Z:
	h8 = 0
	f = l1
	e = h7
	g = h8
	h = h8
	i = 291
	goto a
b:
	f = l1
	e = A
	g = B
	h = 0
	i = C
	goto a
bc:
	if l2 != 0 {
		goto bl
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	Fn1635(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = W
	Fn1635(m, W)
	a = m.M
	Fn1635(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	Fn1635(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn1743(m, ai, b+208, b+204, b+200)
	a = m.M
	Fn1740(m, ai, b+220, b+216, b+212)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		gf = ck
		goto bm
	}
	ge = ck + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	gf = ge
bm:
	lQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if lQ < 1 {
		co = gf
		goto aa
	}
	cl = 0
bn:
	lR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = *(*int32)(unsafe.Add(a, uint32(lR+cl<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gg + 1
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lS = m.G32
	if gh == lS {
		goto bp
	}
	lT = m.G37
	if gh != lT {
		goto bq
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gi != 2 {
		aK = gi
		goto ab
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gk {
		gl = gj
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk + 1
	lU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gl = lU
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bn
	aN = bm
	aO = bn
ac:
	gu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gu {
		aQ = aN
		aR = aO
		goto k
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv == 0 {
		gB = l
		gC = aN
		gD = aO
		goto ad
	}
	aQ = aN
	aR = aO
k:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ
	Fn1635(m, l8)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cn
	Fn1635(m, l9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cn
	gE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ma = m.G5
	if gE != ma {
		goto bt
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gG + 14935
	mb = m.G4
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, gG+104551, b+64)
	a = m.M
	O = gF
	P = 326
d:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn1741(m, ai, mB, mC, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1635(m, mE)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
	mF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn1635(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ak
	mG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn1635(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	f = ai
	e = N
	g = O
	h = ak
	i = P
	goto a
bb:
	iR = m.G5
	if l2 == iR {
		goto bu
	}
	bH = 0
	cQ = 234
	if l2 == bH {
		Q = l1
		u = bH
		R = cQ
		goto c
	}
	iS = m.G1
	iT = m.G13
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+29677)
	a = m.M
	Q = l1
	u = bH
	R = cQ
	goto c
bu:
	bI = 0
	cR = m.Env.PyList_New(m, bI)
	a = m.M
	if cR == 0 {
		Q = l1
		u = bI
		R = 289
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cR
	iV = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[0])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if cT == 0 {
		goto bv
	}
	iX = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bJ, cS)
	a = m.M
	F = iX
bw:
	if F != 0 {
		goto bx
	}
	Q = l1
	u = bI
	R = 291
	goto c
bv:
	iY = m.Env.PyObject_GetAttr(m, bJ, cS)
	a = m.M
	F = iY
	goto bw
bx:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+56))
	if cV == 0 {
		goto by
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW != 0 {
		goto bz
	}
by:
	iZ = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = m.G1
	i1 = m.G13
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+52717, b+16)
	a = m.M
	cX = 0
	f = l1
	e = F
	g = cX
	h = cX
	i = 291
	goto a
bz:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	r = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, F, i5)
	a = m.M
	if r == 0 {
		h7 = F
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i6 = m.G37
	if c0 == i6 {
		goto bA
	}
	i7 = m.G32
	if c0 != i7 {
		goto bB
	}
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bC
	}
	d = r
	a6 = 0
	aA = 0
x:
	c6 = b + 188
	D = a6
l:
	if aA != 0 {
		goto bD
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jb = m.G37
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ja != jb {
		goto bE
	}
	if c7 <= D {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jc+D<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 < 1073741824 {
		da = c8
		bN = bL
		goto af
	}
	bO = bL
ag:
	dg = bO
	aB = D + 1
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	if a7 == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	jj = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if dk == 0 {
		goto bG
	}
	jl = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, bP, dj)
	a = m.M
	q = jl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	bQ = 292
	bR = 0
	if q == bR {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dl + 1
bI:
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	if an == 0 {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	dm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	dn = m.Env.PyObject_VectorcallMethod(m, jo, b+184, int32(-2147483645), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	if dn != 0 {
		goto bJ
	}
	f = l1
	e = d
	g = 0
	h = k
	i = bQ
	goto a
ak:
	if 1073741823 < bK {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	c5 = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = a3
	a6 = a4
	aA = a5
	goto x
bB:
	a2 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a2 != 0 {
		goto bK
	}
	bw = l1
	bx = r
	by = 0
	bz = 291
	goto X
bC:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	c3 = 0
	a3 = r
	bK = c2
	a4 = c3
	a5 = c3
	goto ak
bK:
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(i8)+112))
	if c4 == 0 {
		f = l1
		e = a2
		g = r
		h = 0
		i = 291
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = a2
	bK = i9
	a4 = -1
	a5 = c4
	goto ak
bL:
	f = l1
	e = d
	g = n
	h = k
	i = 294
	goto a
m:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	jg = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < df {
		goto bM
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = df + 1
bM:
	Fn1676(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ji = m.G5
	cP = ji
	goto T
bD:
	db = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if db != 0 {
		dg = db
		aB = D
		goto bF
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto m
	}
	jd = m.G27
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = Fn1677(m, dc, je)
	a = m.M
	if jf == 0 {
		h7 = d
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
	bO = bN
	goto ag
bE:
	if c7 <= D {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		bO = bM
		goto ag
	}
	da = c9
	bN = bM
	goto af
bG:
	jm = m.Env.PyObject_GetAttr(m, bP, dj)
	a = m.M
	q = jm
	goto bH
bJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dn
	if a8 == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		f = l1
		e = d
		g = 0
		h = k
		i = 293
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jp = m.G5
	if G == jp {
		dw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw + 14935
		jq = m.G4
		jr = *(*int32)(unsafe.Add(a, uint32(jq)))
		js = m.Env.PyErr_Format(m, jr, dw+104551, b+32)
		a = m.M
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G10
	ju = m.G1
	if dx == jt {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[5])))
	jv = m.G38
	if dx != jv {
		goto bO
	}
bN:
	jw = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		S = G
		ao = 1
		goto h
	}
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + dA
	S = G
	ao = dA
h:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	if S != 0 {
		ap = S
		dG = ao
		goto am
	}
	f = l1
	e = d
	g = n
	h = k
	i = 295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
A:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	jB = Fn1752(m, ap, jA, b+232, b+236, b+244, dG)
	a = m.M
	switch jB + 1 {
	case 0:
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	case 1:
		goto bP
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jC
	if a9 == 0 {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jD
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dJ
	if ba == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	jE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dN == 0 {
		goto bQ
	}
	jG = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, bU, dM)
	a = m.M
	Z = jG
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
	bV = 296
	if Z == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	dO = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[7])))
	bb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[8])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bb, jJ)
	a = m.M
	if aC == 0 {
		goto bS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		ad = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dP + 1
	ad = aC
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ad
	fy = m.Env.PyObject_IsInstance(m, Z, ad)
	a = m.M
	if fy == -1 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto ao
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fB {
		goto ap
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fC
	if fC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fD
	if fy == fD {
		goto A
	}
	ld = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[6])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	le = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fF == 0 {
		goto bT
	}
	lf = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cg, fE)
	a = m.M
	I = lf
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = I
	fG = 299
	if I == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	lh = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[9])))
	li = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fI == 0 {
		goto bV
	}
	lj = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, I, fH)
	a = m.M
	ae = lj
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ae
	if ae == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fL {
		goto ar
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM
	if fM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ll = m.G5
	if ae != ll {
		goto D
	}
	lm = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[6])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fO == 0 {
		goto bX
	}
	lo = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ch, fN)
	a = m.M
	J = lo
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	fP = 300
	if J == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	lq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[10])))
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fR == 0 {
		goto bZ
	}
	ls = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, J, fQ)
	a = m.M
	af = ls
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af
	if af == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lu = m.G5
	if af != lu {
		goto D
	}
	lv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[6])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lw = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fX == 0 {
		goto b1
	}
	lx = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, ci, fW)
	a = m.M
	K = lx
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	fY = 301
	if K == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	lz = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[11])))
	lA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if f0 == 0 {
		goto b3
	}
	lB = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, K, fZ)
	a = m.M
	ag = lB
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ag
	if ag == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lD = m.G12
	if ag != lD {
		goto D
	}
	lE = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[6])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if f6 == 0 {
		goto b5
	}
	lG = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, cj, f5)
	a = m.M
	L = lG
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	f7 = 302
	if L == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	lI = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[12])))
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f9 == 0 {
		goto b7
	}
	lK = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, L, f8)
	a = m.M
	ah = lK
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
	if ah == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lM = m.G11
	if ah != lM {
		goto A
	}
D:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = m.Env.PyDict_SetItem(m, n, lN, lO)
	a = m.M
	if lP == 0 {
		goto A
	}
	goto bL
ay:
	ap = Y
	dG = 0
	goto am
bO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dB
	if dy == dB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = G
	Y = m.Env.PyObject_VectorcallMethod(m, dy, b+184, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		goto ca
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dC
	f = l1
	e = d
	g = n
	h = dC
	i = 295
	goto a
b9:
	jz = m.Env.PyObject_GetIter(m, G)
	a = m.M
	S = jz
	ao = 0
	goto h
ca:
	dD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jx = m.G32
	if dD == jx {
		goto ay
	}
	jy = m.G37
	if dD == jy {
		goto ay
	}
	bS = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bT = 0
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		S = bS
		ao = bT
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		S = bS
		ao = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	S = bS
	ao = bT
	goto h
bP:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto az
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	if bc == dV {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	if jW == 0 {
		D = aB
		goto l
	}
	dY = 306
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto cb
	}
	f = l1
	e = d
	g = 0
	h = k
	i = dY
	goto a
bQ:
	jH = m.Env.PyObject_GetAttr(m, bU, dM)
	a = m.M
	Z = jH
	goto bR
bS:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto cc
	}
	jK = m.G17
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, dQ, jL)
	a = m.M
	if jM == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[13])))
	jP = m.Env.PyObject_GetOptionalAttr(m, jO, bb, b+184)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dR != 0 {
		ad = dR
		goto an
	}
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	jR = m.G1
	jS = m.G14
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, jR+56908, b+48)
	a = m.M
aA:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dS
	f = l1
	e = d
	g = n
	h = dS
	i = bV
	goto a
cb:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dZ {
		d0 = bW
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dZ + 1
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = jX
cd:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d0
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		d2 = bX
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = jY
ce:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d2
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if d3 <= bd {
		goto aB
	}
	if bd <= d3>>1 {
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ+bd<<2))) = y
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j1 = m.Env.PyDict_Size(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d7 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
ci:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d8 = 1
	j3 = Fn1752(m, j, j2, b+228, b+240, b+236, d8)
	a = m.M
	switch j3 + d8 {
	case 0:
		f = l1
		e = d
		g = j
		h = k
		i = 307
		goto a
	case 1:
		goto cj
	default:
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j4
	if be == 0 {
		goto F
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	if bf == 0 {
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eb {
		goto G
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ec
	if ec != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bY
	ed = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[7])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[14])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, j6, bZ, j7)
	a = m.M
	if aE == bY {
		goto ck
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aE
	T = aE
cm:
	ej = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[7])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[8])))
	kc = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kb, b1, kc)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = aF
cp:
	kg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[6])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if eo == 0 {
		goto cq
	}
	ki = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b3, en)
	a = m.M
	aq = ki
cr:
	ep = 308
	if aq == 0 {
		f = l1
		e = d
		g = j
		h = k
		i = ep
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kl = m.G22
	if kk == kl {
		goto cs
	}
	aH = T
	ar = 0
	eu = -2147483646
	ev = c6
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	b4 = Fn1652(m, aH, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b4
	if ar == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	if b4 == eE {
		A = d
		B = j
		C = ep
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b4
	if bi == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b5
	eH = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[7])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[15])))
	kn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, km, b6, kn)
	a = m.M
	if aI == b5 {
		goto cu
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		H = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI + 1
	H = aI
aG:
	kr = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[15])))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if eM == 0 {
		goto cv
	}
	kt = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, H, eL)
	a = m.M
	E = kt
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	eN = 311
	if E != 0 {
		goto cx
	}
	f = l1
	e = d
	g = j
	h = H
	i = eN
	goto a
aB:
	j0 = m.Env.PyList_Append(m, aD, y)
	a = m.M
	if j0 == -1 {
		f = l1
		e = d
		g = y
		h = k
		i = dY
		goto a
	}
	goto cg
cy:
	f = l1
	e = d
	g = j
	h = 0
	i = 311
	goto a
cj:
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		D = aB
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		D = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = aB
	goto l
ck:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aH
	}
	j8 = m.G17
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, ef, j9)
	a = m.M
	if ka != 0 {
		goto cz
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	f = l1
	e = d
	g = j
	h = eg
	i = 308
	goto a
aH:
	b0 = Fn1655(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
	if b0 != 0 {
		T = b0
		goto cm
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cn:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aI
	}
	kd = m.G17
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, el, ke)
	a = m.M
	if kf != 0 {
		goto cA
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = em
	f = l1
	e = d
	g = j
	h = em
	i = 308
	goto a
aI:
	b2 = Fn1655(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	if b2 != 0 {
		aG = b2
		goto cp
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cq:
	kj = m.Env.PyObject_GetAttr(m, b3, en)
	a = m.M
	aq = kj
	goto cr
cs:
	bg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eq {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eq + 1
cB:
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < er {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = er + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bh
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	aH = bh
	ar = bg
	eu = 3
	ev = b + 184
	goto ct
aK:
	goto cy
cu:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cD
	}
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, eJ, kp)
	a = m.M
	if kq == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eK = Fn1655(m, b6)
	a = m.M
	if eK == 0 {
		goto aK
	}
	H = eK
	goto aG
cv:
	ku = m.Env.PyObject_GetAttr(m, H, eL)
	a = m.M
	E = ku
	goto cw
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eO {
		goto aL
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eP
	if eP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G22
	if kv == kw {
		goto cE
	}
	aJ = E
	as = 0
	eU = -2147483647
	eV = c6
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kx
	b7 = Fn1652(m, aJ, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	if as == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e0
	if b7 == e0 {
		A = d
		B = j
		C = eN
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b7
	if bl == 0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	ky = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[10])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if e4 == 0 {
		goto cG
	}
	kA = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, b8, e3)
	a = m.M
	aa = kA
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto cI
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 314
	goto a
cE:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ + 1
cJ:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eR {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto aN
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aN:
	aJ = bk
	as = bj
	eU = 2
	eV = b + 184
	goto cF
cG:
	kB = m.Env.PyObject_GetAttr(m, b8, e3)
	a = m.M
	aa = kB
	goto cH
cI:
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e5 {
		goto aO
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6
	if e6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	kC = m.G5
	if aa == kC {
		goto L
	}
	kD = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[10])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if e8 == 0 {
		goto cL
	}
	kF = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, b9, e7)
	a = m.M
	U = kF
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	e9 = 315
	if U == 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	kH = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[10])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if fb == 0 {
		goto cN
	}
	kJ = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, ca, fa, U)
	a = m.M
	fc = kJ
cO:
	if fc < 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	kL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[11])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if fg == 0 {
		goto cP
	}
	kN = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, cb, ff)
	a = m.M
	ab = kN
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	if ab != 0 {
		goto cR
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 316
	goto a
cL:
	kG = m.Env.PyObject_GetAttr(m, b9, e7)
	a = m.M
	U = kG
	goto cM
cN:
	kK = m.Env.PyObject_SetAttr(m, ca, fa, U)
	a = m.M
	fc = kK
	goto cO
cP:
	kO = m.Env.PyObject_GetAttr(m, cb, ff)
	a = m.M
	ab = kO
	goto cQ
cR:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto aP
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	kP = m.G12
	if ab == kP {
		goto M
	}
	kQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[11])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if fk == 0 {
		goto cS
	}
	kS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, cc, fj)
	a = m.M
	V = kS
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	fl = 317
	if V == 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	kU = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[11])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kV = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if fn == 0 {
		goto cU
	}
	kW = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, cd, fm, V)
	a = m.M
	fo = kW
cV:
	if fo < 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	kY = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[12])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fs == 0 {
		goto cW
	}
	k0 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ce, fr)
	a = m.M
	ac = k0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	if ac != 0 {
		goto cY
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 318
	goto a
cS:
	kT = m.Env.PyObject_GetAttr(m, cc, fj)
	a = m.M
	V = kT
	goto cT
cU:
	kX = m.Env.PyObject_SetAttr(m, cd, fm, V)
	a = m.M
	fo = kX
	goto cV
cW:
	k1 = m.Env.PyObject_GetAttr(m, ce, fr)
	a = m.M
	ac = k1
	goto cX
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aQ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	k2 = m.G11
	if ac != k2 {
		goto cZ
	}
	k3 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[12])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k4 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fw == 0 {
		goto c0
	}
	k5 = m.G11
	k6 = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, cf, fv, k5)
	a = m.M
	fx = k6
c1:
	if !(0 <= fx) {
		f = l1
		e = d
		g = j
		h = 0
		i = 319
		goto a
	}
cZ:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	la = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lc = m.Env.PyObject_SetItem(m, k9, la, lb)
	a = m.M
	if 0 <= lc {
		goto ci
	}
	A = d
	B = j
	C = 320
	goto b
c0:
	k7 = m.G11
	k8 = m.Env.PyObject_SetAttr(m, cf, fv, k7)
	a = m.M
	fx = k8
	goto c1
bT:
	lg = m.Env.PyObject_GetAttr(m, cg, fE)
	a = m.M
	I = lg
	goto bU
bV:
	lk = m.Env.PyObject_GetAttr(m, I, fH)
	a = m.M
	ae = lk
	goto bW
bX:
	lp = m.Env.PyObject_GetAttr(m, ch, fN)
	a = m.M
	J = lp
	goto bY
bZ:
	lt = m.Env.PyObject_GetAttr(m, J, fQ)
	a = m.M
	af = lt
	goto b0
b1:
	ly = m.Env.PyObject_GetAttr(m, ci, fW)
	a = m.M
	K = ly
	goto b2
b3:
	lC = m.Env.PyObject_GetAttr(m, K, fZ)
	a = m.M
	ag = lC
	goto b4
b5:
	lH = m.Env.PyObject_GetAttr(m, cj, f5)
	a = m.M
	L = lH
	goto b6
b7:
	lL = m.Env.PyObject_GetAttr(m, L, f8)
	a = m.M
	ah = lL
	goto b8
bl:
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		g4 = cq
		goto c2
	}
	g3 = cq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	g4 = g3
c2:
	mH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mH < 1 {
		cx = g4
		goto aR
	}
	cr = 0
c3:
	mI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	o = *(*int32)(unsafe.Add(a, uint32(mI+cr<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g5 + 1
c4:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mJ = m.G32
	if g6 == mJ {
		goto c5
	}
	mK = m.G37
	if g6 != mK {
		goto c6
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g7 != 2 {
		aS = g7
		goto aS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		ha = g8
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9 + 1
	mL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ha = mL
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = br
	aV = br
	aW = bq
aT:
	hj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hj {
		al = aV
		aY = aW
		goto n
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hk
	if hk == 0 {
		hq = aV
		hr = o
		hs = aW
		goto aU
	}
	al = aV
	aY = aW
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY
	if bs == 0 {
		goto N
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ht {
		goto N
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hu
	if hu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hv
	if bt == hv {
		z = al
		goto aV
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hw {
		z = al
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hx
	if hx != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c9:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = mW
aV:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hy
	mX = m.G5
	if z != mX {
		goto da
	}
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hz
	hA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hA + 14935
	mY = m.G4
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, hA+104551, b+128)
	a = m.M
	hG = hz
db:
	f = l1
	e = p
	g = hG
	h = 0
	i = 326
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g2
	O = g1
	P = 325
	goto d
aX:
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aY
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cp
	gY = 325
	mx = Fn1755(m)
	a = m.M
	if mx != 0 {
		O = cp
		P = gY
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	gZ = m.G1
	if at != 0 {
		goto dc
	}
	g0 = 21106
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ + g0
	my = m.G26
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_Format(m, mz, gZ+41674, b+112)
	a = m.M
	O = cp
	P = gY
	goto d
aa:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gT
	if 1073741823 < co {
		goto aZ
	}
	gU = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aZ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn1741(m, ai, mr, ms, mt)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn1678(m, ai, mu, mv, mw)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	Q = ai
	u = gT
	R = 323
	goto c
de:
	mq = *(*int32)(unsafe.Add(a, uint32(N)))
	co = mq
	goto aa
ad:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	aQ = gC
	aR = gD
	goto k
bq:
	s = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if s != 0 {
		goto df
	}
	g1 = l
	g2 = 0
	goto aW
dg:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	gs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gs {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs + 1
dh:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aM
	gt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gt {
		aN = aL
		aO = aM
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt + 1
	aN = aL
	aO = aM
	goto ac
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if aK < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	lV = m.G1
	lW = m.G26
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, lV+104471, b+80)
	a = m.M
	O = l
	P = 325
	goto d
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gn == 2 {
		goto dg
	}
	aK = gn
	goto ab
di:
	gp = 325
	if aK < 0 {
		O = l
		P = gp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	gq = m.G1
	if aK == 1 {
		goto dj
	}
	gr = 21106
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gq + gr
	lZ = m.G26
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = m.Env.PyErr_Format(m, l3, gq+41674, b+96)
	a = m.M
	O = l
	P = gp
	goto d
dj:
	gr = 104795
	goto dk
df:
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto a0
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gx
	if gx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	at = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = at
	if at == 0 {
		gV = 0
		goto aX
	}
	aP = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	if aP == 0 {
		gV = 1
		goto aX
	}
	gy = 0
	l6 = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	l7 = Fn1753(m, l6)
	a = m.M
	if l7 < gy {
		g1 = gy
		g2 = s
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		aQ = at
		aR = aP
		goto k
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		aQ = at
		aR = aP
		goto k
	}
	gB = s
	gC = at
	gD = aP
	goto ad
bt:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[5])))
	aj = Fn1754(m, gE, 0, mf, b+232, b+196)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	if aj == 0 {
		gH = 0
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = gH
		O = gH
		P = 326
		goto d
	}
	gI = cl + 1
	gJ = 0
	Fn1635(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gJ
	mg = *(*int32)(unsafe.Add(a, uint32(b)+196))
dl:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	mi = Fn1752(m, aj, mh, b+228, b+224, b+236, mg)
	a = m.M
	switch mi + 1 {
	case 0:
		gQ = 326
		goto dm
	case 1:
		goto dn
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mj
	if bo == 0 {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gK {
		goto O
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gL
	if gL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mk
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gM
	if bp == gM {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto P
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
P:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gP
	ml = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mo = m.Env.PyObject_SetItem(m, ml, mm, mn)
	a = m.M
	if gP <= mo {
		goto dl
	}
	gQ = 327
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	O = aj
	P = gQ
	goto d
dn:
	gR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gR {
		goto a1
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gS
	if gS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a1:
	mp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if gI < mp {
		cl = gI
		goto bn
	}
	goto de
dc:
	g0 = 104795
	goto dd
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cB
	A = p
	B = cz
	C = cA
	goto b
a2:
	h2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h2 {
		goto a3
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h3
	if h3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	h4 = 325
	ni = Fn1755(m)
	a = m.M
	if ni != 0 {
		A = p
		B = cy
		C = h4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	h5 = m.G1
	if av != 0 {
		goto do
	}
	h6 = 21106
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h5 + h6
	nj = m.G26
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, h5+41674, b+176)
	a = m.M
	f = l1
	e = p
	g = cy
	h = 0
	i = h4
	goto a
aR:
	if 1073741823 < cx {
		goto a4
	}
	hX = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		cO = hY
		goto o
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	cO = h0
	goto o
dq:
	nh = *(*int32)(unsafe.Add(a, uint32(p)))
	cx = nh
	goto aR
aU:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	al = hq
	aY = hs
	goto n
c6:
	hl = 325
	t = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if t != 0 {
		goto dr
	}
	cz = o
	cA = hl
	cB = 0
	goto Q
ds:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aT
	hh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hh {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hh + 1
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
	hi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hi {
		aV = aU
		aW = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hi + 1
	aV = aU
	aW = aT
	goto aT
aS:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if aS < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	mM = m.G1
	mN = m.G26
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+104471, b+144)
	a = m.M
	cs = 325
a5:
	f = l1
	e = p
	g = o
	h = hd
	i = cs
	goto a
c5:
	hc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hc == 2 {
		goto ds
	}
	aS = hc
	goto aS
du:
	he = 325
	if aS < 0 {
		cs = he
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aS
	hf = m.G1
	if aS == 1 {
		goto dv
	}
	hg = 21106
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf + hg
	mQ = m.G26
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hf+41674, b+160)
	a = m.M
	cs = he
	goto a5
dv:
	hg = 104795
	goto dw
dr:
	hm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hm {
		goto a6
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hn
	if hn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a6:
	mT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	av = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = av
	if av == 0 {
		h1 = 0
		goto a2
	}
	aX = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aX
	if aX == 0 {
		h1 = 1
		goto a2
	}
	mU = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	mV = Fn1753(m, mU)
	a = m.M
	if !(0 <= mV) {
		cz = 0
		cA = hl
		cB = t
		goto Q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		al = aX
		aY = av
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		al = aX
		aY = av
		goto n
	}
	hq = aX
	hr = t
	hs = av
	goto aU
a7:
	hM = cr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
dx:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	m9 = Fn1752(m, ax, m8, b+232, b+224, b+236, hL)
	a = m.M
	switch m9 + 1 {
	case 0:
		hT = 326
		goto dy
	case 1:
		goto dz
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = na
	if bu == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nb
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hP
	if bv == hP {
		goto S
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hS
	nc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nf = m.Env.PyObject_SetItem(m, nc, nd, ne)
	a = m.M
	if hS <= nf {
		goto dx
	}
	hT = 327
dy:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hU
	f = l1
	e = p
	g = ax
	h = hU
	i = hT
	goto a
a8:
	ax = am
	hL = 0
	goto a7
f:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	if X != 0 {
		ax = X
		hL = aw
		goto a7
	}
	hK = 0
	cz = hK
	cA = 326
	cB = hK
	goto Q
dA:
	m7 = m.Env.PyObject_GetIter(m, z)
	a = m.M
	X = m7
	aw = 0
	goto f
dB:
	hH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m5 = m.G32
	if hH == m5 {
		goto a8
	}
	m6 = m.G37
	if hH == m6 {
		goto a8
	}
	cv = m.Env.PyObject_GetIter(m, am)
	a = m.M
	cw = 0
	hI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hI {
		X = cv
		aw = cw
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hJ
	if hJ != 0 {
		X = cv
		aw = cw
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = cv
	aw = cw
	goto f
da:
	hB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m1 = m.G10
	m2 = m.G1
	if hB == m1 {
		goto dC
	}
	hC = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[5])))
	m3 = m.G38
	if hB != m3 {
		goto dD
	}
dC:
	m4 = m.Env.PyDict_Size(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = m4
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		X = z
		aw = 1
		goto f
	}
	hE = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + hE
	X = z
	aw = hE
	goto f
dD:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hF
	if hC == hF {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	am = m.Env.PyObject_VectorcallMethod(m, hC, b+184, int32(-2147483647), int32(0))
	a = m.M
	if am != 0 {
		goto dB
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	hG = cu
	goto db
dz:
	hV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hM < ng {
		cr = hM
		goto c3
	}
	goto dq
do:
	h6 = 104795
	goto dp
be:
	nn = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	v = nn
	goto bf
u:
	nB = m.Env.PyErr_GivenExceptionMatches(m, v, w)
	a = m.M
	cN = nB
	goto V
U:
	if iq&67108864 == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 <= cG {
		goto dE
	}
	cM = 0
ba:
	cN = cM
	goto V
g:
	iw = aZ
	goto bj
bh:
	cF = v
dF:
	if cF == 0 {
		goto dG
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cF)+128))
	if iv != w {
		cF = iv
		goto dF
	}
	aZ = ir
	goto g
bi:
	cD = cC + 16
	cE = is + -1
dH:
	it = *(*int32)(unsafe.Add(a, uint32(cD)))
	iu = base.B2i32(it == w)
	if it == w {
		aZ = iu
		goto g
	}
	if cE != 0 {
		cD = cD + 4
		cE = cE + -1
		goto dH
	}
	aZ = iu
	goto g
dG:
	nu = m.G19
	aZ = base.B2i32(w == nu)
	goto g
dE:
	cH = w + 16
	ix = cG
dI:
	nv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if v == nv {
		goto dJ
	}
	iy = ix + -1
	if iy != 0 {
		cH = cH + 4
		ix = iy
		goto dI
	}
	cI = 0
dK:
	ay = *(*int32)(unsafe.Add(a, uint32(w+16+cI<<2)))
	nw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto i
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if ny&64 == 0 {
		goto i
	}
	bE = 1
	if v == ay {
		a0 = bE
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cJ == 0 {
		goto dL
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if iz < 1 {
		goto i
	}
	cK = cJ + 16
	iA = iz
dM:
	nz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if nz == ay {
		a0 = bE
		goto j
	}
	iB = iA + -1
	if iB == 0 {
		goto i
	}
	cK = cK + 4
	iA = iB
	goto dM
dJ:
	cM = 1
	goto ba
j:
	cM = a0
	goto ba
dN:
	a0 = 0
	goto j
i:
	iD = cI + 1
	if iD != cG {
		cI = iD
		goto dK
	}
	goto dN
dL:
	cL = v
dO:
	if cL == 0 {
		goto dP
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if iC != ay {
		cL = iC
		goto dO
	}
	a0 = bE
	goto j
dP:
	nA = m.G19
	if ay == nA {
		a0 = bE
		goto j
	}
	goto i
W:
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
	goto e
bk:
	m.Env.PyException_SetCause(m, az, a1)
	a = m.M
	nE = m.G6
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	m.Env.PyErr_SetObject(m, nF, az)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iL {
		goto e
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iM
	if iM != 0 {
		goto e
	}
	iN = az
	goto W
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ip, b, cJ, iq, bd, cK, bG, cL, bH, cM, ir, is, bI, cN, bJ, cO int32
	var be, it, iu, iv, iw, ix, cP, bK, bL, cQ, iy, cR, cS, bM, au, av int32
	var iz, iA, iB, iC, cT, d, c, cU, cV, iD, iE, cW, iF, iG, iH, p int32
	var z, cX, iI, aN, iJ, iK, bN, iL, iM, iN, cY, G, iO, iP, iQ, iR int32
	var iS, bO, cZ, c0, c1, iT, aO, c2, c3, c4, iU, iV, c5, iW, iX, iY int32
	var R, c6, iZ, c7, i0, c8, i1, i2, Y, c9, da, db, dc, dd, de, df int32
	var i3, i4, H, dg, i5, i6, dh, i7, i8, i9, aw, bP, ja, jb, bf, bQ int32
	var di, dj, dk, dl, bR, aP, dm, dn, aQ, do, dp, dq, dr, ds, dt, bS int32
	var bT, du, dv, dw, dx, jc, jd, dy, je, jf, jg, q, dz, jh, aR, ji int32
	var jj, bU, jk, jl, jm, dA, I, jn, jo, jp, jq, jr, bV, dB, dC, dD int32
	var js, aS, dE, dF, jt, dG, ju, dH, jv, jw, jx, jy, dI, bW, dJ, dK int32
	var jz, jA, dL, jB, jC, jD, r, dM, jE, aT, jF, jG, bX, jH, jI, jJ int32
	var dN, J, jK, jL, jM, jN, jO, bY, dO, dP, dQ, jP, aU, dR, dS, dT int32
	var dU, jQ, jR, dV, jS, jT, jU, ax, dW, dX, jV, jW, bg, dY, dZ, d0 int32
	var d1, d2, d3, Z, d4, jX, jY, d5, jZ, j0, j1, s, d6, j2, aV, j3 int32
	var j4, bZ, j5, j6, j7, d7, K, j8, j9, ka, kb, kc, b0, d8, d9, ea int32
	var kd, aW, eb, ec, ke, ed, kf, ee, kg, kh, ki, kj, ef, eg, eh, ei int32
	var ej, kk, kl, ek, km, kn, ko, aa, b1, kp, kq, bh, el, em, en, eo int32
	var ep, eq, er, ab, es, kr, ks, et, kt, ku, kv, t, eu, kw, aX, kx int32
	var ky, b2, kz, kA, kB, ev, L, kC, kD, kE, kF, kG, b3, ew, ex, ey int32
	var kH, aY, ez, eA, kI, eB, kJ, eC, kK, kL, kM, kN, eD, eE, eF, eG int32
	var eH, kO, kP, eI, u, eJ, eK, aZ, eL, eM, eN, eO, eP, eQ, eR, kQ int32
	var kR, eS, bi, eT, eU, eV, eW, a0, eX, kS, kT, eY, kU, kV, kW, ac int32
	var eZ, e0, kX, kY, e1, e2, e3, a1, A, e4, kZ, k0, e5, k1, k2, k3 int32
	var ad, b4, b5, k4, k5, C, e6, e7, e8, k6, k7, e9, fa, b6, k8, fb int32
	var b7, fc, fd, ae, S, k9, la, fe, ay, lb, b8, ff, b9, fg, ca, fh int32
	var lc, cb, cc, fi, fj, ld, le, lf, fk, fl, fm, lg, fn, lh, fo, li int32
	var lj, B, fp, lk, ll, bj, fq, cd, fr, fs, ft, fu, fv, fw, a2, ce int32
	var D, fx, fy, lm, ln, fz, fA, fB, T, lo, cf, lp, cg, fC, fD, bk int32
	var fE, lq, lr, fF, ls, lt, lu, n, ch, fG, af, lv, lw, fH, fI, lx int32
	var ly, fJ, fK, lz, lA, fL, fM, lB, lC, fN, fO, lD, lE, fP, fQ, lF int32
	var lG, fR, fS, lH, lI, fT, fU, fV, lJ, lK, U, fW, fX, lL, fY, lM int32
	var fZ, lN, lO, N, f0, f1, f2, f3, lP, lQ, ci, cj, f4, f5, f6, f7 int32
	var a3, f8, ck, f9, E, ga, gb, cl, lR, lS, lT, lU, gc, gd, ge, gf int32
	var gg, gh, lV, lW, gi, lX, lY, lZ, V, gj, l4, gk, gl, bl, l5, l6 int32
	var l7, gm, W, gn, gp, gq, l8, l9, ma, gr, gs, gt, gu, gv, gw, gx int32
	var mb, mc, gy, md, me, mf, ag, cm, gz, mg, mh, gA, gB, gC, mi, mj int32
	var gD, cn, co, gE, gF, az, mk, bm, ml, mm, a4, gG, gH, gI, gJ, mn int32
	var mo, gK, mp, mq, mr, ah, gL, ms, mt, gM, gN, gO, gP, mu, mv, gQ int32
	var F, gR, gS, gT, gU, mw, mx, my, mz, gV, gW, gX, gY, gZ, g0, o int32
	var g1, g2, mA, mB, g3, mC, mD, mE, X, cp, cq, mF, g4, mG, mH, mI int32
	var mJ, mK, mL, ai, g5, g6, g7, mM, mN, O, mO, P, g8, g9, mP, mQ int32
	var mR, cr, ha, mS, hb, hc, mT, hd, mU, he, mV, mW, v, hf, mX, mY int32
	var a5, mZ, m0, bn, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, m1, hv, hw, m2, m3, aj, hx, m4, m5, aA, hy, hz, hA int32
	var hB, cs, hC, m6, m7, hD, bo, hE, hF, hG, hH, hI, bp, a6, a7, a8 int32
	var a9, ak, al, ct, hJ, w, x, y, hK, hL, hM, hN, hO, cu, bq, br int32
	var hP, aB, aC, hQ, bs, bt, hR, hS, hT, hU, cv, cw, hV, am, an, ao int32
	var ap, cx, hW, hX, aq, ar, as, at, i, j, k, l, hY, hZ, e, f int32
	var g, h, cy, cz, cA, cB, cC, bu, h0, h1, bv, bw, bx, by, bz, cD int32
	var h2, h3, aD, aE, aF, aG, aH, h4, cE, aI, cF, cG, cH, cI, h5, h6 int32
	var aJ, aK, Q, aL, aM, bA, h7, h8, h9, ia, ib, ic, id, ie, bB, ig int32
	var ih, bC, ii, ij, ba, bD, m8, m9, na, bE, ik, il, bF, im, in, io int32
	var bb, bc int32
	var nb int64
	_, _, _ = iv, mI, na
	ip = m.G0
	b = ip - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iq
	nb = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nb
	if l3 == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto m
	}
	if bd == 0 {
		goto U
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto V
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 54437
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 21106
	it = m.G13
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, be+104387, b+16)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == 0 {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	io = m.G1
	Fn1960(m, io+54369, 250, io+2131)
	a = m.M
	bb = b
	bc = 0
o:
	m.G0 = bb + 128
	return bc
m:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE == 0 {
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ik {
		goto n
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = il
	if il != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + 54437
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD + 21106
	m8 = m.G13
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, bD+104387, b+48)
	a = m.M
	goto m
bf:
	ba = au + 2
	goto h
bg:
	ba = au + 3
	goto h
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G10
	iE = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[18])))
	if cV == iD {
		goto bh
	}
	iF = m.G38
	if cV != iF {
		goto bi
	}
bh:
	iG = Fn2014(m, c, cW)
	a = m.M
	p = iG
bj:
	z = 0
	if p != 0 {
		goto bk
	}
	cX = 0
	e = cX
	f = z
	g = cX
	h = 261
a:
	cy = 0
	cz = e
	cA = f
	cB = g
	cC = h
bl:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h0 {
		goto F
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1
	if h1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	if cz == 0 {
		goto bm
	}
	bv = cz
	bw = cy
	bx = cA
	by = cB
	bz = cC
bn:
	cD = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h2 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h3
	if h3 != 0 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aD = cD
	aE = bw
	aF = bx
	aG = by
	aH = bz
i:
	h4 = m.G1
	Fn1960(m, h4+54369, aH, h4+2131)
	a = m.M
	cE = aD
	aI = aE
	cF = b
	cG = 0
	cH = aF
	cI = aG
W:
	if aI == 0 {
		goto G
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h5 {
		goto G
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h6
	if h6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	aJ = cE
	aK = cI
	Q = cF
	aL = cG
	aM = cH
X:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+124))
	if bA == 0 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h7 {
		goto H
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h8
	if h8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	if aK == 0 {
		goto I
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h9 {
		goto I
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ia
	if ia != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ib {
		goto J
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ic
	if ic != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto K
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	if bB == 0 {
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto L
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
L:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if bC == 0 {
		bb = Q
		bc = aL
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		bb = Q
		bc = aL
		goto o
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		bb = Q
		bc = aL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bb = Q
	bc = aL
	goto o
Y:
	cP = (2 - l2) & 3
	if cP == 0 {
		bM = l2
		goto bo
	}
	bK = l2
	bL = b + 80 + l2<<2
	cQ = cP
bp:
	iy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iy == 0 {
		ba = bK
		goto h
	}
	cR = bK + 1
	cS = cQ + -1
	if cS != 0 {
		bK = cR
		bL = bL + 4
		cQ = cS
		goto bp
	}
	bM = cR
bo:
	if uint32(l2+1) < 3 {
		goto p
	}
	au = bM
	av = b + 80 + bM<<2
bq:
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if iz == 0 {
		ba = au
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if iA != 0 {
		goto br
	}
	ba = au + 1
	goto h
bc:
	iw = m.G1
	ix = Fn2001(m, l3, cK, b+104, b+80, l2, bd, iw+54437)
	a = m.M
	if ix < 0 {
		goto m
	}
	goto Y
U:
	if l2 != 2 {
		goto be
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	goto p
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	ir = m.G1
	is = Fn2001(m, l3, cK, b+104, b+80, l2, bd, ir+54437)
	a = m.M
	if is < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto Y
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cL + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	goto V
br:
	iB = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if iB == 0 {
		goto bf
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if iC == 0 {
		goto bg
	}
	cT = au + 4
	if cT != 2 {
		au = cT
		av = av + 16
		goto bq
	}
	goto p
bi:
	iH = m.Env.PyObject_GetItem(m, c, cW)
	a = m.M
	p = iH
	goto bj
bm:
	aD = 0
	aE = cy
	aF = cA
	aG = cB
	aH = cC
	goto i
bk:
	iI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[19])))
	iJ = m.G5
	if aN != iJ {
		goto bw
	}
	iK = m.G5
	if p != iK {
		goto q
	}
	aO = 1
r:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if aO == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G10
	iV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[20])))
	if c4 == iU {
		goto bx
	}
	iW = m.G38
	if c4 != iW {
		goto by
	}
bx:
	iX = Fn2014(m, c, c5)
	a = m.M
	R = iX
bz:
	if R != 0 {
		goto bA
	}
	c6 = 0
	e = c6
	f = z
	g = c6
	h = 262
	goto a
b:
	hY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hY {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hZ
	if hZ != 0 {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	f = z
	g = k
	h = l
	goto a
e:
	if aq == 0 {
		e = ar
		f = z
		g = as
		h = at
		goto a
	}
	i = aq
	j = ar
	k = as
	l = at
	goto b
j:
	cx = 0
	hW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hW {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hX
	if hX != 0 {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aq = an
	ar = cx
	as = ao
	at = ap
	goto e
M:
	hV = 0
	am = cv
	an = hV
	ao = hV
	ap = cw
	goto j
bB:
	iT = m.Env.PyUnicode_Equal(m, p, aN)
	a = m.M
	aO = base.B2i32(iT != 0)
	goto r
q:
	cY = 261
	G = m.Env.PyObject_RichCompare(m, p, aN, int32(2))
	a = m.M
	if G == 0 {
		cv = p
		cw = cY
		goto M
	}
	iO = m.G12
	if G == iO {
		goto ab
	}
	iP = m.G11
	if G == iP {
		goto ab
	}
	iQ = m.G5
	if G != iQ {
		goto bC
	}
ab:
	iR = m.G12
	bO = base.B2i32(G == iR)
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	c1 = 0
	if c1 <= bO {
		aO = bO
		goto r
	}
	am = p
	an = 0
	ao = c1
	ap = cY
	goto j
bw:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iL = m.G23
	if bN == iL {
		goto q
	}
	iM = m.G24
	if bN != iM {
		goto bE
	}
	if p != aN {
		goto q
	}
	aO = 1
	goto r
bE:
	iN = m.G25
	if bN != iN {
		goto q
	}
	if p != aN {
		goto bB
	}
	aO = 1
	goto r
bC:
	iS = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bO = iS
	goto bD
ad:
	hU = 0
	aD = hR
	aE = hU
	aF = hS
	aG = hU
	aH = hT
	goto i
s:
	hR = bs
	hS = 0
	hT = bt
	goto ad
f:
	hQ = 0
	e = aB
	f = hQ
	g = hQ
	h = aC
	goto a
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jc = m.G10
	jd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[18])))
	if dx == jc {
		goto bF
	}
	je = m.G38
	if dx != je {
		goto bG
	}
bF:
	jf = Fn2014(m, c, dy)
	a = m.M
	q = jf
bH:
	if q != 0 {
		goto bI
	}
	dz = 0
	e = dz
	f = z
	g = dz
	h = 265
	goto a
by:
	iY = m.Env.PyObject_GetItem(m, c, c5)
	a = m.M
	R = iY
	goto bz
bA:
	iZ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[21])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if c8 == 0 {
		goto bJ
	}
	i1 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	Y = i1
bK:
	c9 = 262
	if Y == 0 {
		cv = R
		cw = c9
		goto M
	}
	da = 0
	db = m.Env.PySequence_Contains(m, Y, R)
	a = m.M
	if db < da {
		am = R
		an = Y
		ao = da
		ap = c9
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto af
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if db != 0 {
		goto aa
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[22])))
	H = Fn1953(m, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H != 0 {
		goto bL
	}
	dt = 0
bM:
	bs = dt
	bt = 263
	goto s
bJ:
	i2 = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	Y = i2
	goto bK
bN:
	Fn2011(m, aQ)
	a = m.M
	bS = 0
	bT = 263
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < du {
		aB = bS
		aC = bT
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dv
	if dv != 0 {
		aB = bS
		aC = bT
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	dw = 0
	e = bS
	f = dw
	g = dw
	h = bT
	goto a
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G10
	i6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[20])))
	if dg == i5 {
		goto bO
	}
	i7 = m.G38
	if dg != i7 {
		goto bP
	}
bO:
	i8 = Fn2014(m, c, dh)
	a = m.M
	aw = i8
bQ:
	if aw != 0 {
		goto bR
	}
	bP = 0
	e = bP
	f = bP
	g = bP
	h = 263
	goto a
bP:
	i9 = m.Env.PyObject_GetItem(m, c, dh)
	a = m.M
	aw = i9
	goto bQ
bR:
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G22
	if ja == jb {
		goto bS
	}
	bR = 0
	aP = H
	dm = b + 108
	dn = -2147483647
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	aQ = Fn1963(m, aP, dm, dn)
	a = m.M
	Fn1944(m, bR)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	if aQ != 0 {
		goto bN
	}
	dt = ds
	goto bM
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < di {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = di + 1
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	bR = bQ
	aP = bf
	dm = b + 104
	dn = 2
	goto bT
bG:
	jg = m.Env.PyObject_GetItem(m, c, dy)
	a = m.M
	q = jg
	goto bH
bI:
	jh = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[23])))
	ji = m.G5
	if aR != ji {
		goto bW
	}
	jj = m.G5
	if q != jj {
		goto t
	}
	aS = 1
u:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if aS == 0 {
		goto bX
	}
	jt = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[24])))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if dH == 0 {
		goto bY
	}
	jv = m.G12
	jw = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, d, dG, jv)
	a = m.M
	dI = jw
bZ:
	bW = 0
	if bW <= dI {
		ct = bW
		goto N
	}
	dJ = 0
	e = bW
	f = dJ
	g = dJ
	h = 266
	goto a
v:
	hP = 0
	i = bq
	j = hP
	k = hP
	l = br
	goto b
b0:
	js = m.Env.PyUnicode_Equal(m, q, aR)
	a = m.M
	aS = base.B2i32(js != 0)
	goto u
t:
	dA = 265
	I = m.Env.PyObject_RichCompare(m, q, aR, int32(2))
	a = m.M
	if I == 0 {
		bq = q
		br = dA
		goto v
	}
	jn = m.G12
	if I == jn {
		goto ak
	}
	jo = m.G11
	if I == jo {
		goto ak
	}
	jp = m.G5
	if I != jp {
		goto b1
	}
ak:
	jq = m.G12
	bV = base.B2i32(I == jq)
b2:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	dD = 0
	if dD <= bV {
		aS = bV
		goto u
	}
	i = q
	j = dD
	k = 0
	l = dA
	goto b
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jk = m.G23
	if bU == jk {
		goto t
	}
	jl = m.G24
	if bU != jl {
		goto b3
	}
	if q != aR {
		goto t
	}
	aS = 1
	goto u
b3:
	jm = m.G25
	if bU != jm {
		goto t
	}
	if q != aR {
		goto b0
	}
	aS = 1
	goto u
b1:
	jr = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bV = jr
	goto b2
am:
	cu = 0
	e = cu
	f = cu
	g = cu
	h = hO
	goto a
c:
	hK = 0
	hL = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if hM <= 1073741823 {
		goto b4
	}
	cE = x
	aI = w
	cF = b
	cG = hL
	cH = y
	cI = hK
	goto W
N:
	hJ = 0
	w = hJ
	x = ct
	y = hJ
	goto c
bX:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = m.G10
	jA = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[18])))
	if dK == jz {
		goto b5
	}
	jB = m.G38
	if dK != jB {
		goto b6
	}
b5:
	jC = Fn2014(m, c, dL)
	a = m.M
	r = jC
b7:
	if r != 0 {
		goto b8
	}
	dM = 0
	e = dM
	f = z
	g = dM
	h = 267
	goto a
bY:
	jx = m.G12
	jy = m.Env.PyObject_SetAttr(m, d, dG, jx)
	a = m.M
	dI = jy
	goto bZ
b6:
	jD = m.Env.PyObject_GetItem(m, c, dL)
	a = m.M
	r = jD
	goto b7
b8:
	jE = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[21])))
	jF = m.G5
	if aT != jF {
		goto b9
	}
	jG = m.G5
	if r != jG {
		goto w
	}
	aU = 1
x:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	if aU == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dT + 1
cb:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = m.G10
	jR = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[25])))
	if dU == jQ {
		goto cc
	}
	jS = m.G38
	if dU != jS {
		goto cd
	}
cc:
	jT = Fn2014(m, c, dV)
	a = m.M
	ax = jT
ce:
	dW = 268
	if ax != 0 {
		goto cf
	}
	dX = 0
	e = dX
	f = z
	g = dX
	h = dW
	goto a
cg:
	jP = m.Env.PyUnicode_Equal(m, r, aT)
	a = m.M
	aU = base.B2i32(jP != 0)
	goto x
w:
	dN = 267
	J = m.Env.PyObject_RichCompare(m, r, aT, int32(2))
	a = m.M
	if J == 0 {
		bq = r
		br = dN
		goto v
	}
	jK = m.G12
	if J == jK {
		goto ao
	}
	jL = m.G11
	if J == jL {
		goto ao
	}
	jM = m.G5
	if J != jM {
		goto ch
	}
ao:
	jN = m.G12
	bY = base.B2i32(J == jN)
ci:
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto ap
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	dQ = 0
	if dQ <= bY {
		aU = bY
		goto x
	}
	i = r
	j = dQ
	k = 0
	l = dN
	goto b
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jH = m.G23
	if bX == jH {
		goto w
	}
	jI = m.G24
	if bX != jI {
		goto cj
	}
	if r != aT {
		goto w
	}
	aU = 1
	goto x
cj:
	jJ = m.G25
	if bX != jJ {
		goto w
	}
	if r != aT {
		goto cg
	}
	aU = 1
	goto x
ch:
	jO = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bY = jO
	goto ci
aq:
	ct = 0
	goto N
d:
	Fn1944(m, ak)
	a = m.M
	aq = A
	ar = al
	as = a1
	at = 278
	goto e
ar:
	ak = 0
	al = C
	goto d
k:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	w = a6
	x = a8
	y = a9
	goto c
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = m.G10
	jY = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[18])))
	if d4 == jX {
		goto ck
	}
	jZ = m.G38
	if d4 != jZ {
		goto cl
	}
ck:
	j0 = Fn2014(m, c, d5)
	a = m.M
	s = j0
cm:
	if s != 0 {
		goto cn
	}
	d6 = 0
	e = d6
	f = z
	g = d6
	h = 269
	goto a
cd:
	jU = m.Env.PyObject_GetItem(m, c, dV)
	a = m.M
	ax = jU
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bg = m.Env.PyObject_VectorcallMethod(m, jW, b+104, int32(-2147483646), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if bg == 0 {
		hO = dW
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d3
	Z = 0
	if d3 == Z {
		a6 = Z
		a7 = bg
		a8 = Z
		a9 = Z
		goto k
	}
	w = Z
	x = Z
	y = Z
	goto c
cl:
	j1 = m.Env.PyObject_GetItem(m, c, d5)
	a = m.M
	s = j1
	goto cm
cn:
	j2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[27])))
	j3 = m.G5
	if aV != j3 {
		goto co
	}
	j4 = m.G5
	if s != j4 {
		goto y
	}
	aW = 1
z:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto au
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if aW == 0 {
		goto cp
	}
	ke = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[24])))
	kf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if ee == 0 {
		goto cq
	}
	kg = m.G12
	kh = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, d, ed, kg)
	a = m.M
	ef = kh
cr:
	eg = 0
	if eg <= ef {
		goto cs
	}
	eh = 0
	e = eg
	f = eh
	g = eh
	h = 270
	goto a
ct:
	kd = m.Env.PyUnicode_Equal(m, s, aV)
	a = m.M
	aW = base.B2i32(kd != 0)
	goto z
y:
	d7 = 269
	K = m.Env.PyObject_RichCompare(m, s, aV, int32(2))
	a = m.M
	if K == 0 {
		bq = s
		br = d7
		goto v
	}
	j8 = m.G12
	if K == j8 {
		goto av
	}
	j9 = m.G11
	if K == j9 {
		goto av
	}
	ka = m.G5
	if K != ka {
		goto cu
	}
av:
	kb = m.G12
	b0 = base.B2i32(K == kb)
cv:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	ea = 0
	if ea <= b0 {
		aW = b0
		goto z
	}
	i = s
	j = ea
	k = 0
	l = d7
	goto b
co:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j5 = m.G23
	if bZ == j5 {
		goto y
	}
	j6 = m.G24
	if bZ != j6 {
		goto cw
	}
	if s != aV {
		goto y
	}
	aW = 1
	goto z
cw:
	j7 = m.G25
	if bZ != j7 {
		goto y
	}
	if s != aV {
		goto ct
	}
	aW = 1
	goto z
cu:
	kc = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	b0 = kc
	goto cv
cp:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G10
	ks = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[18])))
	if es == kr {
		goto cx
	}
	kt = m.G38
	if es != kt {
		goto cy
	}
cx:
	ku = Fn2014(m, c, et)
	a = m.M
	t = ku
cz:
	if t != 0 {
		goto cA
	}
	eu = 0
	e = eu
	f = z
	g = eu
	h = 272
	goto a
cq:
	ki = m.G12
	kj = m.Env.PyObject_SetAttr(m, d, ed, ki)
	a = m.M
	ef = kj
	goto cr
cs:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
cB:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kk = m.G10
	kl = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[25])))
	if ej == kk {
		goto cC
	}
	km = m.G38
	if ej != km {
		goto cD
	}
cC:
	kn = Fn2014(m, c, ek)
	a = m.M
	aa = kn
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto cF
	}
	b1 = 0
	bv = d
	bw = b1
	bx = b1
	by = b1
	bz = 271
	goto bn
cD:
	ko = m.Env.PyObject_GetItem(m, c, ek)
	a = m.M
	aa = ko
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, kq, b+104, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	if bh == 0 {
		bs = ep
		bt = 271
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = er
	ab = 0
	if er == ab {
		a6 = ab
		a7 = bh
		a8 = ab
		a9 = ab
		goto k
	}
	w = ab
	x = ab
	y = ab
	goto c
cy:
	kv = m.Env.PyObject_GetItem(m, c, et)
	a = m.M
	t = kv
	goto cz
cA:
	kw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[28])))
	kx = m.G5
	if aX != kx {
		goto cG
	}
	ky = m.G5
	if t != ky {
		goto A
	}
	aY = 1
B:
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	if aY == 0 {
		goto cH
	}
	kI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[29])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kJ)+76))
	if eC == 0 {
		goto cI
	}
	kK = m.G12
	kL = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, d, eB, kK)
	a = m.M
	eD = kL
cJ:
	eE = 0
	if eE <= eD {
		goto cK
	}
	eF = 0
	e = eE
	f = eF
	g = eF
	h = 273
	goto a
cL:
	kH = m.Env.PyUnicode_Equal(m, t, aX)
	a = m.M
	aY = base.B2i32(kH != 0)
	goto B
A:
	ev = 272
	L = m.Env.PyObject_RichCompare(m, t, aX, int32(2))
	a = m.M
	if L == 0 {
		bq = t
		br = ev
		goto v
	}
	kC = m.G12
	if L == kC {
		goto aA
	}
	kD = m.G11
	if L == kD {
		goto aA
	}
	kE = m.G5
	if L != kE {
		goto cM
	}
aA:
	kF = m.G12
	b3 = base.B2i32(L == kF)
cN:
	ew = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	ey = 0
	if ey <= b3 {
		aY = b3
		goto B
	}
	i = t
	j = ey
	k = 0
	l = ev
	goto b
cG:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kz = m.G23
	if b2 == kz {
		goto A
	}
	kA = m.G24
	if b2 != kA {
		goto cO
	}
	if t != aX {
		goto A
	}
	aY = 1
	goto B
cO:
	kB = m.G25
	if b2 != kB {
		goto A
	}
	if t != aX {
		goto cL
	}
	aY = 1
	goto B
cM:
	kG = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	b3 = kG
	goto cN
cH:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kS = m.G10
	kT = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[18])))
	if eX == kS {
		goto cP
	}
	kU = m.G38
	if eX != kU {
		goto cQ
	}
cP:
	kV = Fn2014(m, c, eY)
	a = m.M
	ac = kV
cR:
	if ac != 0 {
		goto cS
	}
	eZ = 0
	e = eZ
	f = z
	g = eZ
	h = 276
	goto a
cI:
	kM = m.G12
	kN = m.Env.PyObject_SetAttr(m, d, eB, kM)
	a = m.M
	eD = kN
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
cT:
	eH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eI = 0
	u = m.Env.PyObject_VectorcallMethod(m, kP, b+104, int32(-2147483646), eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if u == 0 {
		bs = eI
		bt = 274
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aZ < 1073741824 {
		goto cU
	}
	eL = m.G5
	if u == eL {
		eM = 0
		w = eM
		x = eL
		y = eM
		goto c
	}
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	eS = 0
	bi = m.Env.PyObject_VectorcallMethod(m, kR, b+104, int32(-2147483646), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bi != 0 {
		goto cW
	}
	hR = u
	hS = eS
	hT = 275
	goto ad
cU:
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	if aZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eN = m.G5
	if u != eN {
		goto aD
	}
	eO = 0
	w = eO
	x = eN
	y = eO
	goto c
aF:
	eP = m.G5
	if u != eP {
		goto aD
	}
	eQ = 0
	w = eQ
	x = eP
	y = eQ
	goto c
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		ct = u
		goto N
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eW
	a0 = 0
	if eW == a0 {
		a6 = a0
		a7 = bi
		a8 = u
		a9 = a0
		goto k
	}
	w = a0
	x = u
	y = a0
	goto c
cQ:
	kW = m.Env.PyObject_GetItem(m, c, eY)
	a = m.M
	ac = kW
	goto cR
cS:
	e0 = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[31])))
	e1 = Fn2022(m, ac, kY)
	a = m.M
	if !(e0 <= e1) {
		i = ac
		j = e0
		k = 0
		l = 276
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	if e1 == 0 {
		goto cX
	}
	a1 = 0
	A = m.Env.PyList_New(m, a1)
	a = m.M
	if A == a1 {
		ak = a1
		al = a1
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G10
	k0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[32])))
	if e4 == kZ {
		goto cY
	}
	k1 = m.G38
	if e4 != k1 {
		goto cZ
	}
cY:
	k2 = Fn2014(m, c, e5)
	a = m.M
	ad = k2
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b4 = 0
	if ad == b4 {
		ak = b4
		al = b4
		goto d
	}
	b5 = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[33])))
	C = Fn2023(m, ad, k5)
	a = m.M
	if C == b5 {
		ak = b5
		al = b5
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k6 = m.G37
	if e8 == k6 {
		goto c1
	}
	k7 = m.G32
	if e8 != k7 {
		goto c2
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e9 + 1
c3:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	b7 = fa
c4:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aI
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ae = 0
c5:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b7 != 0 {
		goto c6
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	la = m.G37
	fe = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k9 != la {
		goto c7
	}
	if fe <= ay {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(lb+ay<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ff < 1073741824 {
		ca = b8
		fh = ff
		goto aJ
	}
	cb = b8
	cc = ay
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc + 1
	D = cb
c8:
	if ae == 0 {
		goto O
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	lm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+87)))
	if ln&4 == 0 {
		goto c9
	}
	fz = 0
	fA = Fn2021(m, D, fz, fz)
	a = m.M
	if fA != 0 {
		T = fA
		goto P
	}
	ak = D
	al = 0
	goto d
cX:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G10
	lr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[18])))
	if fE == lq {
		goto da
	}
	ls = m.G38
	if fE != ls {
		goto db
	}
da:
	lt = Fn2014(m, c, fF)
	a = m.M
	n = lt
dc:
	if n != 0 {
		goto dd
	}
	ch = 0
	e = ch
	f = ch
	g = ch
	h = 280
	goto a
cZ:
	k3 = m.Env.PyObject_GetItem(m, c, e5)
	a = m.M
	ad = k3
	goto c0
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	b6 = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	if b6 == 0 {
		goto ar
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if fb == 0 {
		goto ar
	}
	b7 = fb
	goto c4
C:
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	Fn1944(m, ae)
	a = m.M
	lg = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[34])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fo == fm {
		goto de
	}
	li = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	B = li
df:
	if B == 0 {
		goto aM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fp + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	bj = m.Env.PyObject_VectorcallMethod(m, ll, b+104, int32(-2147483646), int32(0))
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if fq < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
Q:
	if bj == 0 {
		goto aM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fu <= 1073741823 {
		goto di
	}
	fv = 0
	w = A
	x = fv
	y = fv
	goto c
c6:
	fi = m.T0[b7].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if fi != 0 {
		D = fi
		goto c8
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto C
	}
	ld = m.G27
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn2017(m, fj, le)
	a = m.M
	if lf != 0 {
		goto dj
	}
	ak = ae
	al = 0
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(ca))) = fh + 1
	lc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cb = ca
	cc = lc
	goto aK
c7:
	if fe <= ay {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S+ay<<2+16)))
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fg {
		cb = b9
		cc = ay
		goto aK
	}
	ca = b9
	fh = fg
	goto aJ
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
de:
	lj = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	B = lj
	goto df
aM:
	ce = 0
	cy = A
	cz = ce
	cA = ce
	cB = ce
	cC = 279
	goto bl
dh:
	cd = fq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fs = cd
dl:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto Q
dk:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr
	goto dl
di:
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fw
	a2 = 0
	if fw == a2 {
		a6 = A
		a7 = bj
		a8 = a2
		a9 = a2
		goto k
	}
	w = A
	x = a2
	y = a2
	goto c
P:
	lo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lo <= cf {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cf + 1
	lp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+cf<<2))) = T
	bk = 0
R:
	if bk == 0 {
		ae = D
		goto c5
	}
	ak = D
	al = T
	goto d
c9:
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		T = D
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fB + 1
	T = D
	goto P
dm:
	cg = m.Env.PyList_Append(m, A, T)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		bk = cg
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		bk = cg
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bk = cg
	goto R
db:
	lu = m.Env.PyObject_GetItem(m, c, fF)
	a = m.M
	n = lu
	goto dc
dd:
	fG = 0
	af = 280
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[36])))
	fH = Fn2024(m, n, lw)
	a = m.M
	if !(fG <= fH) {
		i = n
		j = fG
		k = 0
		l = af
		goto b
	}
	if fH == 0 {
		goto g
	}
	fI = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[37])))
	fJ = Fn2024(m, n, ly)
	a = m.M
	if fI <= fJ {
		goto dn
	}
	i = n
	j = fI
	k = 0
	l = af
	goto b
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G10
	mo = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[18])))
	if gJ == mn {
		goto do
	}
	mp = m.G38
	if gJ != mp {
		goto dp
	}
do:
	mq = Fn2014(m, c, gK)
	a = m.M
	ah = mq
dq:
	if ah != 0 {
		goto dr
	}
	gT = 0
ds:
	gU = 0
	e = gT
	f = gU
	g = gU
	h = 298
	goto a
dt:
	lL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[38])))
	lM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fZ == 0 {
		goto du
	}
	lN = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, U, fY)
	a = m.M
	N = lN
dv:
	f0 = 288
	if N == 0 {
		hO = f0
		goto am
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f1 {
		goto aN
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f2
	if f2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	lP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lQ = m.G22
	if lP == lQ {
		goto dw
	}
	a3 = N
	f8 = b + 108
	ck = f3
	f9 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	E = Fn1963(m, a3, f8, f9)
	a = m.M
	Fn1944(m, ck)
	a = m.M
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
	cl = 0
	if E == cl {
		aB = cl
		aC = f0
		goto f
	}
	lR = m.G12
	if E == lR {
		goto aP
	}
	lS = m.G11
	if E == lS {
		goto aP
	}
	lT = m.G5
	if E != lT {
		goto dy
	}
aP:
	lU = m.G12
	ge = base.B2i32(E == lU)
dz:
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto aQ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	if ge != 0 {
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lV = m.G10
	lW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[18])))
	if gh == lV {
		goto dA
	}
	lX = m.G38
	if gh != lX {
		goto dB
	}
dA:
	lY = Fn2014(m, c, gi)
	a = m.M
	V = lY
dC:
	if V != 0 {
		goto dD
	}
	gj = 0
	e = cl
	f = gj
	g = gj
	h = 290
	goto a
g:
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
dn:
	if fJ == 0 {
		goto g
	}
	fK = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[39])))
	fL = Fn2024(m, n, lA)
	a = m.M
	if !(fK <= fL) {
		i = n
		j = fK
		k = 0
		l = af
		goto b
	}
	if fL == 0 {
		goto g
	}
	fM = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[40])))
	fN = Fn2024(m, n, lC)
	a = m.M
	if !(fM <= fN) {
		i = n
		j = fM
		k = 0
		l = af
		goto b
	}
	if fN == 0 {
		goto g
	}
	fO = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[41])))
	fP = Fn2024(m, n, lE)
	a = m.M
	if !(fO <= fP) {
		i = n
		j = fO
		k = 0
		l = af
		goto b
	}
	if fP == 0 {
		goto g
	}
	fQ = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[42])))
	fR = Fn2024(m, n, lG)
	a = m.M
	if !(fQ <= fR) {
		i = n
		j = fQ
		k = 0
		l = af
		goto b
	}
	if fR == 0 {
		goto g
	}
	fS = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[19])))
	fT = Fn2024(m, n, lI)
	a = m.M
	if !(fS <= fT) {
		i = n
		j = fS
		k = 0
		l = af
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fU {
		goto aR
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fV
	if fV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	if fT == 0 {
		goto l
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[43])))
	U = Fn1953(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	if U != 0 {
		goto dt
	}
	bs = 0
	bt = 288
	goto s
du:
	lO = m.Env.PyObject_GetAttr(m, U, fY)
	a = m.M
	N = lO
	goto dv
dw:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4 + 1
dE:
	f5 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f5 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f5 + 1
dF:
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	a3 = ci
	f8 = b + 104
	ck = cj
	f9 = 2
	goto dx
dy:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gc <= gd {
		ge = gd
		goto dz
	}
	aq = E
	ar = 0
	as = gc
	at = 288
	goto e
dB:
	lZ = m.Env.PyObject_GetItem(m, c, gi)
	a = m.M
	V = lZ
	goto dC
dD:
	l4 = m.G1
	gk = 0
	gl = 290
	bl = m.Env.PyObject_Repr(m, V)
	a = m.M
	if bl == 0 {
		i = V
		j = gk
		k = 0
		l = gl
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[44])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	l7 = m.G25
	if l6 == l7 {
		W = bl
		goto aT
	}
	gm = Fn2002(m, bl, l5)
	a = m.M
	if gm != 0 {
		W = gm
		goto aT
	}
	i = V
	j = gk
	k = 0
	l = gl
	goto b
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	gq = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	ma = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gr = ma + 65
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gt = gs<<25>>31 + int32(uint32(gs)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = Fn2039(m, b+104, 3, gr, gt)
	a = m.M
	if gu == 0 {
		cv = W
		cw = 290
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto aV
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gu
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mb = m.G10
	mc = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[18])))
	if gx == mb {
		goto dG
	}
	md = m.G38
	if gx != md {
		goto dH
	}
dG:
	me = Fn2014(m, c, gy)
	a = m.M
	ag = me
dI:
	if ag != 0 {
		goto dJ
	}
	cm = 0
	e = cm
	f = cm
	g = cm
	h = 291
	goto a
dH:
	mf = m.Env.PyObject_GetItem(m, c, gy)
	a = m.M
	ag = mf
	goto dI
dJ:
	gz = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[47])))
	gA = Fn2022(m, ag, mh)
	a = m.M
	if !(gz <= gA) {
		i = ag
		j = gz
		k = 0
		l = 291
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gB {
		goto aW
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gC
	if gC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	if gA == 0 {
		goto D
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[48])))
	gD = Fn2040(m, b+124, mj)
	a = m.M
	if gD != 0 {
		goto dK
	}
	cn = 0
	e = cn
	f = cn
	g = cn
	h = 292
	goto a
D:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	mk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mk
	bm = 296
	ml = m.G13
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	a4 = Fn1963(m, mm, b+96, -2147483647)
	a = m.M
	if a4 == az {
		aB = az
		aC = bm
		goto f
	}
	Fn2011(m, a4)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gG {
		aB = az
		aC = bm
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gH
	if gH != 0 {
		aB = az
		aC = bm
		goto f
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	gI = 0
	e = az
	f = gI
	g = gI
	h = bm
	goto a
dK:
	co = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto D
dp:
	mr = m.Env.PyObject_GetItem(m, c, gK)
	a = m.M
	ah = mr
	goto dq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dL:
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	m3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[49])))
	if aj == 0 {
		goto dM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx + 1
dN:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[50])))
	aA = m.Env.PyObject_VectorcallMethod(m, m5, b+104, int32(-2147483646), aj)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto aY
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hA {
		goto aZ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB
	if hB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aZ:
	if aA != 0 {
		goto dO
	}
dM:
	cs = 0
	e = cs
	f = cs
	g = cs
	h = 306
	goto a
dP:
	mw = m.G12
	if F == mw {
		goto a0
	}
	mx = m.G11
	if F == mx {
		goto a0
	}
	my = m.G5
	if F != my {
		goto dQ
	}
a0:
	mz = m.G12
	gX = base.B2i32(F == mz)
dR:
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	if gX == 0 {
		goto aX
	}
	g0 = 0
	o = m.Env.PyList_New(m, g0)
	a = m.M
	if o != 0 {
		goto dS
	}
	g1 = 0
	e = g0
	f = g1
	g = g1
	h = 301
	goto a
dr:
	gL = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[39])))
	gM = Fn2022(m, ah, mt)
	a = m.M
	if !(gL <= gM) {
		i = ah
		j = gL
		k = 0
		l = 298
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a2
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	if gM == 0 {
		goto aX
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	gQ = 0
	F = m.Env.PyObject_VectorcallMethod(m, mv, b+104, int32(-2147483646), gQ)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto a3
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	if F != 0 {
		goto dP
	}
	gT = gQ
	goto ds
dQ:
	gV = 0
	gW = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gV <= gW {
		gX = gW
		goto dR
	}
	aq = F
	ar = 0
	as = gV
	at = 298
	goto e
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G10
	mB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[32])))
	if g2 == mA {
		goto dU
	}
	mC = m.G38
	if g2 != mC {
		goto dV
	}
dU:
	mD = Fn2014(m, c, g3)
	a = m.M
	X = mD
dW:
	cp = 0
	cq = 301
	if X != 0 {
		goto dX
	}
	i = o
	j = 0
	k = cp
	l = cq
	goto b
dV:
	mE = m.Env.PyObject_GetItem(m, c, g3)
	a = m.M
	X = mE
	goto dW
dX:
	mF = m.G5
	if X == mF {
		g4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = g4 + 17717
		mG = m.G4
		mH = *(*int32)(unsafe.Add(a, uint32(mG)))
		mI = m.Env.PyErr_Format(m, mH, g4+104551, b)
		a = m.M
		mJ = m.G5
		i = o
		j = mJ
		k = cp
		l = cq
		goto b
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[52])))
	ai = Fn2041(m, X, mL, b+92, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai == 0 {
		i = o
		j = X
		k = cp
		l = cq
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	mM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = g7
S:
	mO = Fn2042(m, ai, mN, b+116, b+120, mM)
	a = m.M
	switch mO + 1 {
	case 0:
		hv = O
		goto a5
	case 1:
		goto dY
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto T
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+87)))
	if mQ&17 != 0 {
		O = P
		goto S
	}
	mR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mR <= cr {
		goto dZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cr + 1
	mS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(mS+cr<<2))) = P
	O = P
	goto S
a5:
	Fn1944(m, hv)
	a = m.M
	am = ai
	an = o
	ao = 0
	ap = 301
	goto j
d1:
	hv = P
	goto a5
dZ:
	m1 = m.Env.PyList_Append(m, o, P)
	a = m.M
	if m1 == 0 {
		O = P
		goto S
	}
	goto d1
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto a6
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	Fn1944(m, O)
	a = m.M
	mT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[34])))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if he == 0 {
		goto d2
	}
	mV = m.T0[he].(func(*base.Module, int32, int32) int32)(m, d, hd)
	a = m.M
	v = mV
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	if v != 0 {
		goto d4
	}
	hn = 0
d5:
	ho = 0
	aD = hn
	aE = ho
	aF = ho
	aG = o
	aH = 303
	goto i
d2:
	mW = m.Env.PyObject_GetAttr(m, d, hd)
	a = m.M
	v = mW
	goto d3
d6:
	hp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hp {
		goto a7
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hq
	if hq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a7:
	hr = 0
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht <= 1073741823 {
		goto d7
	}
	aJ = 0
	aK = o
	Q = b
	aL = hs
	aM = hr
	goto X
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hf {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hf + 1
d8:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[33])))
	a5 = Fn2023(m, o, mY)
	a = m.M
	if a5 == 0 {
		am = v
		an = 0
		ao = o
		ap = 303
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bn = m.Env.PyObject_VectorcallMethod(m, m0, b+104, int32(-2147483646), int32(0))
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hg {
		goto a8
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hh
	if hh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto a9
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hj
	if hj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		goto ba
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hm
	if bn != 0 {
		goto d6
	}
	hn = hm
	goto d5
d7:
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aJ = 0
	aK = o
	Q = b
	aL = hu
	aM = hr
	goto X
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hC + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	hD = 0
	bo = m.Env.PyObject_VectorcallMethod(m, m7, b+104, int32(-2147483645), hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto bb
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	if bo == 0 {
		e = hD
		f = aA
		g = 0
		h = 307
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(hG <= 1073741823) {
		hH = 0
		w = hH
		x = hH
		y = aA
		goto c
	}
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hI
	bp = 0
	if hI != 0 {
		w = bp
		x = bp
		y = aA
		goto c
	}
	a6 = bp
	a7 = bo
	a8 = bp
	a9 = aA
	goto k
b4:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM + 1
	cE = x
	aI = w
	cF = b
	cG = hN
	cH = y
	cI = hK
	goto W
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, in, b, cu, bh, cv, by, cw, bz, cx, bA, cy, io, ip, bB, cz int32
	var bC, cA, bD, cB, bi, iq, ir, is, it, iu, cC, cD, bE, bF, iv, bG int32
	var bH, aE, aF, iw, ix, iy, iz, cE, n, l, cF, cG, d, cH, iA, bI int32
	var iB, aN, cI, cJ, iC, iD, iE, cK, O, iF, cL, iG, cM, iH, iI, P int32
	var cN, cO, iJ, iK, bJ, bK, cP, cQ, cR, cS, cT, aO, aG, cU, E, cV int32
	var cW, cX, cY, aP, bL, iL, iM, iN, iO, cZ, c0, c1, c2, c3, c4, iP int32
	var bM, iQ, aQ, c5, c6, iR, iS, iT, c7, Q, iU, c8, iV, c9, iW, iX int32
	var R, da, db, dc, iY, iZ, bN, bO, dd, de, df, dg, dh, aR, aH, di int32
	var F, dj, dk, dl, dm, i0, i1, i2, i3, dn, do, dp, dq, dr, ds, i4 int32
	var bP, i5, aS, dt, du, i6, i7, i8, dv, S, i9, dw, ja, dx, jb, jc int32
	var T, dy, dz, dA, jd, je, bQ, bR, dB, dC, dD, dE, dF, aT, aI, dG int32
	var dH, dI, dJ, dK, dL, dM, jf, dN, jg, bS, jh, aU, dO, dP, ji, jj int32
	var jk, dQ, U, jl, dR, jm, dS, jn, jo, q, dT, dU, dV, dW, jp, jq int32
	var aV, jr, js, o, dX, dY, dZ, d0, d1, d2, bT, d3, d4, jt, ju, jv int32
	var jw, d5, d6, jx, bU, d7, d8, d9, ea, eb, jy, ec, jz, ed, ee, c int32
	var e, am, ab, jA, bV, an, jB, ef, bW, eg, bX, eh, jC, aW, aX, aY int32
	var jD, ei, jE, ej, jF, jG, w, ek, jH, jI, r, el, bY, em, en, eo int32
	var jJ, ep, jK, jL, aZ, a0, eq, er, bZ, b0, es, et, bj, ac, bk, ao int32
	var eu, ev, ew, ex, ey, b1, jM, b2, ez, ad, G, jN, eA, jO, jP, jQ int32
	var jR, jS, eB, b3, eC, b4, b5, eD, eE, b6, eF, jT, a1, eG, jU, b7 int32
	var eH, eI, bl, eJ, eK, jV, jW, f, eL, jX, b8, jY, a2, eM, eN, jZ int32
	var j0, j1, j2, j3, eO, eP, j4, j5, eQ, eR, eS, eT, V, j6, eU, j7 int32
	var eV, j8, j9, W, ka, eW, eX, kb, kc, b9, ca, eY, eZ, e0, e1, e2 int32
	var aJ, a3, e3, H, e4, e5, e6, e7, kd, ke, kf, kg, kh, e8, ki, e9 int32
	var fa, fb, fc, kj, kk, fd, fe, ff, fg, kl, km, kn, fh, ae, ko, kp int32
	var cb, cc, fi, fj, fk, fl, fm, cd, a4, fn, I, fo, fp, kq, kr, ks int32
	var kt, ku, fq, kv, fr, fs, ft, fu, kw, kx, ky, fv, fw, fx, fy, kz int32
	var kA, kB, af, kC, fz, kD, fA, kE, kF, X, kG, fB, fC, kH, kI, ce int32
	var cf, fD, fE, fF, fG, fH, cg, a5, fI, J, fJ, fK, kJ, fL, kK, kL int32
	var kM, kN, fM, kO, fN, fO, fP, kP, kQ, kR, aK, fQ, kS, fR, fS, fT int32
	var kT, kU, fU, fV, fW, fX, kV, kW, kX, ag, kY, fY, kZ, fZ, k0, k1 int32
	var Y, k2, f0, f1, k3, k4, ch, ci, f2, f3, f4, f5, f6, cj, a6, f7 int32
	var K, f8, f9, k5, k6, k7, k8, k9, ga, la, gb, gc, gd, ge, lb, lc int32
	var ld, gf, gg, gh, gi, le, lf, lg, ah, lh, gj, li, gk, lj, lk, Z int32
	var ll, gl, gm, lm, ln, ck, cl, gn, gp, gq, gr, gs, cm, a7, gt, L int32
	var gu, gv, lo, lp, lq, lr, ls, gw, lt, gx, gy, gz, gA, lu, gB, lv int32
	var gC, lw, lx, aL, ly, lz, lA, gD, gE, gF, gG, gH, gI, lB, lC, lD int32
	var ai, lE, gJ, lF, gK, lG, lH, ap, lI, gL, gM, gN, gO, lJ, gP, gQ int32
	var gR, lK, lL, gS, gT, gU, gV, lM, lN, lO, aM, gW, lP, gX, gY, gZ int32
	var lQ, lR, g0, g1, g2, g3, lS, lT, lU, aj, lV, g4, lW, g5, lX, lY int32
	var aa, lZ, g6, g7, l4, l5, cn, co, g8, g9, ha, hb, cp, hc, a8, hd int32
	var N, he, hf, l6, l7, l8, l9, ma, hg, hh, mb, hi, hj, hk, hl, mc int32
	var md, me, hm, hn, ho, hp, mf, hq, mg, hr, mh, mi, x, mj, mk, ml int32
	var mm, mn, hs, ht, mo, hu, hv, hw, bm, mp, mq, hx, hy, hz, hA, mr int32
	var ms, hB, hC, hD, hE, cq, cr, mt, hF, cs, hG, hH, hI, hJ, hK, hL int32
	var aq, ar, as, at, au, av, ak, hM, hN, aw, ax, ay, az, aA, aB, hO int32
	var hP, hQ, hR, y, z, A, B, C, D, hS, hT, hU, hV, hW, a9, ba int32
	var bb, bc, bd, be, hX, hY, hZ, g, h, i, j, k, h0, s, t, u int32
	var v, p, h1, h2, bn, bo, bp, bq, h3, h4, al, aC, aD, h5, h6, h7 int32
	var h8, br, h9, ia, bs, ib, ic, bt, id, ie, bf, bu, mu, mv, mw, bv int32
	var ig, ih, bw, ii, ij, bx, ik, il, im, bg int32
	var mx, my int64
	_, _ = is, mw
	ct = 0
	in = m.G0
	b = in - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	mx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	if l3 == ct {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto g
	}
	if bh == 0 {
		goto E
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 49215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 21106
	iq = m.G13
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bi+104387, b)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw == 0 {
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto n
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bx == 0 {
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ik {
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = il
	if il != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	im = m.G1
	Fn2460(m, im+49164, 1183, im+2690)
	a = m.M
	bg = 0
i:
	m.G0 = b + 96
	return bg
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 49215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 21106
	mu = m.G13
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, bu+104387, b+32)
	a = m.M
	goto g
bj:
	bf = aF + 2
	goto d
bk:
	bf = aF + 3
	goto d
bl:
	bf = l2 + bF
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
bn:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[56])))
	bI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[57])))
	iB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bI, iB)
	a = m.M
	if aN == 0 {
		goto bo
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		O = aN
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
	O = aN
H:
	iF = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[58])))
	iG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cM == 0 {
		goto bp
	}
	iH = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, O, cL)
	a = m.M
	P = iH
bq:
	if P != 0 {
		goto br
	}
	hU = O
	hV = 0
	hW = 1196
bs:
	a9 = hU
	ba = l
	bb = hV
	bc = n
	bd = 0
	be = hW
I:
	hX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hX {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hY
	if hY != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	g = ba
	h = bb
	i = bc
	j = bd
	k = be
a:
	h0 = m.G1
	Fn2460(m, h0+49164, k, h0+2690)
	a = m.M
	s = 0
	t = g
	u = h
	v = i
	p = j
b:
	if p == 0 {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h1 {
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h2
	if h2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		al = s
		aC = t
		aD = v
		goto k
	}
	bn = s
	bo = t
	bp = u
	bq = v
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	al = bn
	aC = bo
	aD = bq
k:
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h5 {
		goto J
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h6
	if h6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	h7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h7 {
		goto K
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h8
	if h8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h9 {
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ia
	if ia != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto r
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == 0 {
		bg = al
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < id {
		bg = al
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie
	if ie != 0 {
		bg = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bg = al
	goto i
L:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bH = l2
		goto bu
	}
	bE = b + 80 + l2<<2
	bF = 0
bv:
	iv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if iv == 0 {
		goto bl
	}
	bG = bF + 1
	if cD^bG != 3 {
		bE = bE + 4
		bF = bG
		goto bv
	}
	bH = l2 + bG
bu:
	if uint32(l2) < 3 {
		goto j
	}
	aE = b + 80 + bH<<2
	aF = bH
bw:
	iw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iw == 0 {
		bf = aF
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ix != 0 {
		goto bx
	}
	bf = aF + 1
	goto d
bg:
	it = m.G1
	iu = Fn2662(m, l3, cv, b+64, b+80, l2, bh, it+49215)
	a = m.M
	if iu < 0 {
		goto g
	}
	goto L
E:
	if l2 != 3 {
		goto bi
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cz + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	goto j
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	io = m.G1
	ip = Fn2662(m, l3, cv, b+64, b+80, l2, bh, io+49215)
	a = m.M
	if ip < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto L
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	goto F
bh:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto G
bx:
	iy = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if iy == 0 {
		goto bj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if iz == 0 {
		goto bk
	}
	cE = aF + 4
	if cE != 3 {
		aE = aE + 16
		aF = cE
		goto bw
	}
	goto j
s:
	hZ = 0
	g = l
	h = hZ
	i = n
	j = hZ
	k = 1196
	goto a
bo:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bE
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, cJ, iD)
	a = m.M
	if iE == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cK = Fn2463(m, bI)
	a = m.M
	if cK == 0 {
		goto s
	}
	O = cK
	goto H
bp:
	iI = m.Env.PyObject_GetAttr(m, O, cL)
	a = m.M
	P = iI
	goto bq
br:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iK = m.G22
	if iJ == iK {
		goto bF
	}
	cT = b + 68
	aO = P
	aG = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	E = Fn2447(m, aO, cT, cU)
	a = m.M
	if aG == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	aP = 0
	bL = 1196
	if E != 0 {
		goto bH
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
bF:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	cT = b + 64
	aO = bJ
	aG = bK
	cU = 2
	goto bG
bH:
	iL = m.G12
	if E == iL {
		goto P
	}
	iM = m.G11
	if E == iM {
		goto P
	}
	iN = m.G5
	if E != iN {
		goto bK
	}
P:
	iO = m.G12
	c1 = base.B2i32(E == iO)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if c1 != 0 {
		goto R
	}
	c4 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[56])))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[57])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bM, iQ)
	a = m.M
	if aQ == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		Q = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
	Q = aQ
S:
	iU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[59])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if c9 == 0 {
		goto bN
	}
	iW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, Q, c8)
	a = m.M
	R = iW
bO:
	if R != 0 {
		goto bP
	}
	da = 0
	hG = l
	hH = da
	hI = n
	hJ = da
	hK = 1196
	hL = Q
bQ:
	aq = 0
	ar = hG
	as = hH
	at = hI
	au = hJ
	av = hK
	ak = hL
e:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	if aq == 0 {
		g = ar
		h = as
		i = at
		j = au
		k = av
		goto a
	}
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
l:
	hO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hO {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hP
	if hP != 0 {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	g = ax
	h = ay
	i = az
	j = aA
	k = aB
	goto a
c:
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	if hT != 0 {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	h = A
	i = B
	j = C
	k = D
	goto a
U:
	y = hQ
	z = l
	A = 0
	B = n
	C = hR
	D = 1196
	goto c
bK:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c0 < cZ {
		hQ = E
		hR = cZ
		goto U
	}
	c1 = c0
	goto bL
u:
	g = l
	h = cs
	i = n
	j = 0
	k = 1199
	goto a
bR:
	jf = m.G5
	if n != jf {
		goto bS
	}
	c = l
	e = 0
bT:
	am = b + 68
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bV = jA
bU:
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if an == 0 {
		goto bV
	}
	jB = m.G5
	if an != jB {
		goto bW
	}
bV:
	ef = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if ef != 0 {
		bV = ef
		goto bU
	}
	bW = 0
	aW = bW
	aX = bW
	aY = bW
bX:
	jD = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[60])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ej == 0 {
		goto bY
	}
	jF = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	w = jF
bZ:
	if w == 0 {
		goto V
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	r = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto v
	}
	bY = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		en = bY
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto v
	}
	en = em
b1:
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if r == 0 {
		goto V
	}
	jJ = m.G5
	if r == jJ {
		goto b2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ep + 1
b3:
	jK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jL = m.G22
	if jK == jL {
		goto b4
	}
	bj = -2147483646
	ac = 0
	bk = am
	ao = r
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	eu = Fn2447(m, ao, bk, bj)
	a = m.M
	if ac == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if eu != 0 {
		goto b5
	}
	cq = r
	cr = 1216
X:
	Fn2774(m, ab, aX, aW, aY)
	a = m.M
	mt = m.G5
	g = c
	h = e
	i = mt
	j = cq
	k = cr
	goto a
R:
	ds = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[56])))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[62])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i4, bP, i5)
	a = m.M
	if aS == 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dt {
		S = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dt + 1
	S = aS
Y:
	i9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[63])))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dx == 0 {
		goto b7
	}
	jb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, S, dw)
	a = m.M
	T = jb
b8:
	if T != 0 {
		goto b9
	}
	dy = 0
	aw = S
	ax = l
	ay = dy
	az = n
	aA = dy
	aB = 1199
	goto l
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	iR = m.G17
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, c6, iS)
	a = m.M
	if iT != 0 {
		goto ca
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
Z:
	c7 = Fn2463(m, bM)
	a = m.M
	if c7 != 0 {
		Q = c7
		goto S
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bN:
	iX = m.Env.PyObject_GetAttr(m, Q, c8)
	a = m.M
	R = iX
	goto bO
bP:
	db = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	iY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iZ = m.G22
	if iY == iZ {
		goto cb
	}
	dh = b + 68
	aR = R
	aH = 0
	di = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	F = Fn2447(m, aR, dh, di)
	a = m.M
	if aH == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	dl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	if F == 0 {
		goto s
	}
	i0 = m.G12
	if F == i0 {
		goto ac
	}
	i1 = m.G11
	if F == i1 {
		goto ac
	}
	i2 = m.G5
	if F != i2 {
		goto cd
	}
ac:
	i3 = m.G12
	dp = base.B2i32(F == i3)
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dq {
		goto ad
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	if dr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	if dp == 0 {
		goto bR
	}
	goto R
cb:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
cf:
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < de {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = de + 1
cg:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	dh = b + 64
	aR = bN
	aH = bO
	di = 2
	goto cc
cd:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if do < dn {
		hQ = F
		hR = dn
		goto U
	}
	dp = do
	goto ce
b6:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ch
	}
	i6 = m.G17
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, du, i7)
	a = m.M
	if i8 == 0 {
		cs = aP
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dv = Fn2463(m, bP)
	a = m.M
	if dv == 0 {
		cs = aP
		goto u
	}
	S = dv
	goto Y
b7:
	jc = m.Env.PyObject_GetAttr(m, S, dw)
	a = m.M
	T = jc
	goto b8
b9:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	jd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	je = m.G22
	if jd == je {
		goto ci
	}
	dF = b + 68
	aT = T
	aI = 0
	dG = -2147483648
cj:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dI = Fn2447(m, aT, dF, dG)
	a = m.M
	if aI == dH {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	if dI != 0 {
		al = dI
		aC = l
		aD = n
		goto k
	}
	cs = 0
	goto u
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dB + 1
ck:
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC + 1
cl:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	dF = b + 64
	aT = bQ
	aI = bR
	dG = 1
	goto cj
A:
	hF = 0
	g = l
	h = hF
	i = n
	j = hF
	k = 1201
	goto a
B:
	j6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[64])))
	j7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if eV == 0 {
		goto cm
	}
	j8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, V, eU)
	a = m.M
	W = j8
cn:
	ka = m.G5
	if W != 0 {
		goto co
	}
	a9 = V
	ba = c
	bb = e
	bc = ka
	bd = f
	be = 1218
	goto I
cp:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eQ = 0
	eR = m.Env.PyObject_VectorcallMethod(m, j5, b+64, int32(-2147483645), eQ)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if eR != 0 {
		bn = eR
		bo = l
		bp = o
		bq = n
		goto bt
	}
	g = l
	h = o
	i = n
	j = eQ
	k = 1240
	goto a
bS:
	dN = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[56])))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[57])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aU == 0 {
		goto cr
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		U = aU
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO + 1
	U = aU
aj:
	jl = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[66])))
	jm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dS == 0 {
		goto cs
	}
	jn = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, U, dR)
	a = m.M
	q = jn
ct:
	if q != 0 {
		goto cu
	}
	hU = U
	hV = 0
	hW = 1201
	goto bs
cr:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cv
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dP, jj)
	a = m.M
	if jk == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dQ = Fn2463(m, bS)
	a = m.M
	if dQ == 0 {
		goto A
	}
	U = dQ
	goto aj
cs:
	jo = m.Env.PyObject_GetAttr(m, U, dR)
	a = m.M
	q = jo
	goto ct
cu:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dV + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dW
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[67])))
	aV = Fn2447(m, jq, b+68, -2147483647)
	a = m.M
	if aV == 0 {
		aq = q
		ar = l
		as = 0
		at = n
		au = dW
		av = 1201
		ak = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	o = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dZ {
		goto am
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d0
	if d0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if o == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		d4 = bT
		goto cx
	}
	d3 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	d4 = d3
cx:
	jt = m.G12
	if o == jt {
		goto ao
	}
	ju = m.G11
	if o == ju {
		goto ao
	}
	jv = m.G5
	if o != jv {
		goto cy
	}
ao:
	jw = m.G12
	bU = d4
	d7 = base.B2i32(o != jw)
cz:
	if 1073741823 < bU {
		goto ap
	}
	d8 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if d7 != 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d9 + 1
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	jy = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ec {
		goto cB
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ec + 1
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	c = o
	e = o
	goto bT
cy:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if !(d5 <= d6) {
		y = o
		z = l
		A = o
		B = n
		C = d5
		D = 1201
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = jx
	d7 = base.B2i32(d6 == 0)
	goto cz
bW:
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
cC:
	bX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eh + 1
cD:
	jC = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	aW = an
	aX = bX
	aY = jC
	goto bX
bY:
	jG = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	w = jG
	goto bZ
as:
	eL = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[56])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[57])))
	jY = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b8, jY)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		V = a2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
	V = a2
	goto B
b2:
	Fn2410(m, aX)
	a = m.M
	Fn2410(m, aW)
	a = m.M
	Fn2410(m, aY)
	a = m.M
	jW = m.G5
	f = jW
	goto as
b5:
	Fn2774(m, ab, aX, aW, aY)
	a = m.M
	jV = m.G5
	s = eu
	t = c
	u = e
	v = jV
	p = r
	goto b
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	jM = m.G13
	b2 = 0
	ez = 1211
	if b1 == b2 {
		cq = b2
		cr = ez
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(jM)))
	if ad != G {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = 0
	bl = b1
cG:
	eJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eJ {
		goto C
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eK
	if eK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	Fn2774(m, ab, aX, aW, aY)
	a = m.M
	f = 0
	goto as
b4:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq + 1
cH:
	er = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = er + 1
cI:
	bZ = 3
	b0 = b + 64
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bj = bZ
	ac = a0
	bk = b0
	ao = aZ
	goto w
cF:
	jN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if eA&67108864 == 0 {
		goto cJ
	}
	jO = Fn2769(m, ad, G)
	a = m.M
	b7 = jO
at:
	if b7 == 0 {
		cq = b2
		cr = ez
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = eI
	if eH == eI {
		goto C
	}
	bl = eH
	goto cG
cJ:
	jP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto m
	}
	if -1 < eA {
		goto m
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jR&1073741824 == 0 {
		goto m
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if jS&64 == 0 {
		goto m
	}
	eB = 1
	if ad == G {
		a1 = eB
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if b3 == 0 {
		goto cK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eC {
		goto cL
	}
	eG = 0
cM:
	b7 = eG
	goto at
m:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ad, G)
	a = m.M
	b7 = jU
	goto at
f:
	eG = a1
	goto cM
cK:
	b6 = ad
cN:
	if b6 == 0 {
		goto cO
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eF != G {
		b6 = eF
		goto cN
	}
	a1 = eB
	goto f
cL:
	b4 = b3 + 16
	b5 = eC + -1
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	eE = base.B2i32(eD == G)
	if eD == G {
		a1 = eE
		goto f
	}
	if b5 != 0 {
		b4 = b4 + 4
		b5 = b5 + -1
		goto cP
	}
	a1 = eE
	goto f
cO:
	jT = m.G19
	a1 = base.B2i32(G == jT)
	goto f
cE:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto au
	}
	jZ = m.G17
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.G5
	j2 = m.Env.PyErr_GivenExceptionMatches(m, eN, j0)
	a = m.M
	if j2 != 0 {
		goto cQ
	}
	g = c
	h = e
	i = j1
	j = f
	k = 1218
	goto a
au:
	j3 = m.G5
	eO = Fn2463(m, b8)
	a = m.M
	if eO != 0 {
		V = eO
		goto B
	}
	g = c
	h = e
	i = j3
	j = f
	k = 1218
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cm:
	j9 = m.Env.PyObject_GetAttr(m, V, eU)
	a = m.M
	W = j9
	goto cn
co:
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	kb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kc = m.G22
	if kb == kc {
		goto cR
	}
	e2 = -2147483647
	aJ = 0
	a3 = W
	e3 = am
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	H = Fn2447(m, a3, e3, e2)
	a = m.M
	if aJ == 0 {
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto D
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	kd = m.G5
	if H != 0 {
		goto cT
	}
	g = c
	h = e
	i = kd
	j = f
	k = 1218
	goto a
cR:
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eY {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eY + 1
cU:
	eZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eZ + 1
cV:
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	e2 = 2
	aJ = ca
	a3 = b9
	e3 = b + 64
	goto cS
cT:
	ke = m.G12
	if H == ke {
		goto ay
	}
	kf = m.G11
	if H == kf {
		goto ay
	}
	kg = m.G5
	if H != kg {
		goto cW
	}
ay:
	kh = m.G12
	e9 = base.B2i32(H == kh)
cX:
	fa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if e9 == 0 {
		goto cY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fd = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto aA
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fg = m.G5
	if fd != 0 {
		s = fd
		t = c
		u = e
		v = fg
		p = f
		goto b
	}
	g = c
	h = e
	i = fg
	j = f
	k = 1219
	goto a
cW:
	e8 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ki = m.G5
	if 0 <= e8 {
		e9 = e8
		goto cX
	}
	y = H
	z = c
	A = e
	B = ki
	C = f
	D = 1218
	goto c
cY:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[69])))
	kn = m.G5
	fh = 1220
	ae = Fn2441(m, km)
	a = m.M
	if ae == 0 {
		g = c
		h = e
		i = kn
		j = f
		k = fh
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kp = m.G22
	if ko == kp {
		goto c0
	}
	fm = -2147483647
	cd = 0
	a4 = ae
	fn = am
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	I = Fn2447(m, a4, fn, fm)
	a = m.M
	Fn2410(m, cd)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	kq = m.G5
	if I == 0 {
		g = c
		h = e
		i = kq
		j = f
		k = fh
		goto a
	}
	kr = m.G12
	if I == kr {
		goto aC
	}
	ks = m.G11
	if I == ks {
		goto aC
	}
	kt = m.G5
	if I != kt {
		goto c2
	}
aC:
	ku = m.G12
	fr = base.B2i32(I == ku)
c3:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if fr == 0 {
		goto c4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
c5:
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, ky, b+64, int32(-2147483645), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aE
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	fy = m.G5
	if fv != 0 {
		s = fv
		t = c
		u = e
		v = fy
		p = f
		goto b
	}
	g = c
	h = e
	i = fy
	j = f
	k = 1221
	goto a
c0:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fi + 1
c6:
	fj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fj + 1
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	fm = 2
	cd = cc
	a4 = cb
	fn = b + 64
	goto c1
c2:
	fq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	kv = m.G5
	if 0 <= fq {
		fr = fq
		goto c3
	}
	y = I
	z = c
	A = e
	B = kv
	C = f
	D = 1220
	goto c
c4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[71])))
	kB = m.G5
	af = Fn2441(m, kA)
	a = m.M
	if af == 0 {
		g = c
		h = e
		i = kB
		j = f
		k = 1222
		goto a
	}
	kC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[72])))
	kD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fA == 0 {
		goto c8
	}
	kE = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, af, fz)
	a = m.M
	X = kE
c9:
	kG = m.G5
	if X != 0 {
		goto da
	}
	hG = c
	hH = e
	hI = kG
	hJ = f
	hK = 1222
	hL = af
	goto bQ
c8:
	kF = m.Env.PyObject_GetAttr(m, af, fz)
	a = m.M
	X = kF
	goto c9
da:
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aG:
	kH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kI = m.G22
	if kH == kI {
		goto db
	}
	fH = -2147483647
	cg = 0
	a5 = X
	fI = am
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	J = Fn2447(m, a5, fI, fH)
	a = m.M
	Fn2410(m, cg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		goto aH
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	kJ = m.G5
	fL = 1222
	if J == 0 {
		g = c
		h = e
		i = kJ
		j = f
		k = fL
		goto a
	}
	kK = m.G12
	if J == kK {
		goto aI
	}
	kL = m.G11
	if J == kL {
		goto aI
	}
	kM = m.G5
	if J != kM {
		goto dd
	}
aI:
	kN = m.G12
	fN = base.B2i32(J == kN)
de:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	if fN == 0 {
		goto aK
	}
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[73])))
	kR = m.G5
	aK = Fn2441(m, kQ)
	a = m.M
	if aK == 0 {
		g = c
		h = e
		i = kR
		j = f
		k = fL
		goto a
	}
	fQ = m.Env.PyObject_IsSubclass(m, c, aK)
	a = m.M
	kS = m.G5
	if fQ != -1 {
		goto df
	}
	y = aK
	z = c
	A = e
	B = kS
	C = f
	D = 1222
	goto c
db:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fD {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + 1
dg:
	fE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fE {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fE + 1
dh:
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	fH = 2
	cg = cf
	a5 = ce
	fI = b + 64
	goto dc
dd:
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	kO = m.G5
	if 0 <= fM {
		fN = fM
		goto de
	}
	y = J
	z = c
	A = e
	B = kO
	C = f
	D = 1222
	goto c
aK:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[74])))
	kX = m.G5
	ag = Fn2441(m, kW)
	a = m.M
	if ag != 0 {
		goto di
	}
	g = c
	h = e
	i = kX
	j = f
	k = 1226
	goto a
df:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto aM
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if fQ == 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fU = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	fX = m.G5
	if fU != 0 {
		s = fU
		t = c
		u = e
		v = fX
		p = f
		goto b
	}
	g = c
	h = e
	i = fX
	j = f
	k = 1225
	goto a
di:
	kY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[76])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fZ == 0 {
		goto dk
	}
	k0 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, ag, fY)
	a = m.M
	Y = k0
dl:
	k2 = m.G5
	if Y != 0 {
		goto dm
	}
	aw = ag
	ax = c
	ay = e
	az = k2
	aA = f
	aB = 1226
	goto l
dk:
	k1 = m.Env.PyObject_GetAttr(m, ag, fY)
	a = m.M
	Y = k1
	goto dl
dm:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k4 = m.G22
	if k3 == k4 {
		goto dn
	}
	f6 = -2147483647
	cj = 0
	a6 = Y
	f7 = am
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	K = Fn2447(m, a6, f7, f6)
	a = m.M
	Fn2410(m, cj)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	k5 = m.G5
	if K != 0 {
		goto dp
	}
	g = c
	h = e
	i = k5
	j = f
	k = 1226
	goto a
dn:
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f2 + 1
dq:
	f3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f3 + 1
dr:
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f4 {
		goto aQ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f5
	if f5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	f6 = 2
	cj = ci
	a6 = ch
	f7 = b + 64
	goto do
dp:
	k6 = m.G12
	if K == k6 {
		goto aR
	}
	k7 = m.G11
	if K == k7 {
		goto aR
	}
	k8 = m.G5
	if K != k8 {
		goto ds
	}
aR:
	k9 = m.G12
	gb = base.B2i32(K == k9)
dt:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	if gb == 0 {
		goto du
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ge + 1
dv:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gf = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	gi = m.G5
	if gf != 0 {
		s = gf
		t = c
		u = e
		v = gi
		p = f
		goto b
	}
	g = c
	h = e
	i = gi
	j = f
	k = 1227
	goto a
ds:
	ga = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	la = m.G5
	if 0 <= ga {
		gb = ga
		goto dt
	}
	y = K
	z = c
	A = e
	B = la
	C = f
	D = 1226
	goto c
du:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[57])))
	lg = m.G5
	ah = Fn2441(m, lf)
	a = m.M
	if ah == 0 {
		g = c
		h = e
		i = lg
		j = f
		k = 1228
		goto a
	}
	lh = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[78])))
	li = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gk == 0 {
		goto dw
	}
	lj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, ah, gj)
	a = m.M
	Z = lj
dx:
	ll = m.G5
	if Z != 0 {
		goto dy
	}
	a9 = ah
	ba = c
	bb = e
	bc = ll
	bd = f
	be = 1228
	goto I
dw:
	lk = m.Env.PyObject_GetAttr(m, ah, gj)
	a = m.M
	Z = lk
	goto dx
dy:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	lm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ln = m.G22
	if lm == ln {
		goto dz
	}
	gs = -2147483647
	cm = 0
	a7 = Z
	gt = am
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	L = Fn2447(m, a7, gt, gs)
	a = m.M
	Fn2410(m, cm)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gu {
		goto aV
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv
	if gv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	lo = m.G5
	if L != 0 {
		goto dB
	}
	g = c
	h = e
	i = lo
	j = f
	k = 1228
	goto a
dz:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn + 1
dC:
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gp {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp + 1
dD:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	gs = 2
	cm = cl
	a7 = ck
	gt = b + 64
	goto dA
dB:
	lp = m.G12
	if L == lp {
		goto aX
	}
	lq = m.G11
	if L == lq {
		goto aX
	}
	lr = m.G5
	if L != lr {
		goto dE
	}
aX:
	ls = m.G12
	gx = base.B2i32(L == ls)
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto aY
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	if gx == 0 {
		goto dG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
dH:
	lu = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[79])))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gC == 0 {
		goto dI
	}
	lw = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	aL = lw
dJ:
	ly = m.G5
	if aL != 0 {
		goto dK
	}
	aw = d
	ax = c
	ay = e
	az = ly
	aA = f
	aB = 1229
	goto l
dE:
	gw = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	lt = m.G5
	if 0 <= gw {
		gx = gw
		goto dF
	}
	y = L
	z = c
	A = e
	B = lt
	C = f
	D = 1228
	goto c
dG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[80])))
	lD = m.G5
	ai = Fn2441(m, lC)
	a = m.M
	if ai != 0 {
		goto dL
	}
	g = c
	h = e
	i = lD
	j = f
	k = 1230
	goto a
dI:
	lx = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	aL = lx
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gD = m.Env.PyObject_VectorcallMethod(m, lA, b+64, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	gI = m.G5
	if gD != 0 {
		s = gD
		t = c
		u = e
		v = gI
		p = f
		goto b
	}
	g = c
	h = e
	i = gI
	j = f
	k = 1229
	goto a
dL:
	lE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[82])))
	lF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gK == 0 {
		goto dM
	}
	lG = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	ap = lG
dN:
	lI = m.G5
	if ap != 0 {
		goto dO
	}
	y = ai
	z = c
	A = e
	B = lI
	C = f
	D = 1230
	goto c
dM:
	lH = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	ap = lH
	goto dN
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto a1
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	gN = m.Env.PyObject_IsInstance(m, c, ap)
	a = m.M
	gO = 0
	lJ = m.G5
	if gN == -1 {
		aq = gO
		ar = c
		as = e
		at = lJ
		au = f
		av = 1230
		ak = ap
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	if gN == 0 {
		goto dP
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gR + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gS = m.Env.PyObject_VectorcallMethod(m, lL, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	gV = m.G5
	if gS != 0 {
		s = gS
		t = c
		u = e
		v = gV
		p = f
		goto b
	}
	g = c
	h = e
	i = gV
	j = f
	k = 1231
	goto a
dP:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[84])))
	lO = m.G5
	aM = Fn2441(m, lN)
	a = m.M
	if aM == 0 {
		g = c
		h = e
		i = lO
		j = f
		k = 1232
		goto a
	}
	gW = m.Env.PyObject_IsInstance(m, c, aM)
	a = m.M
	lP = m.G5
	if gW == -1 {
		aq = gO
		ar = c
		as = e
		at = lP
		au = f
		av = 1232
		ak = aM
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	if gW == 0 {
		goto dR
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g0 = m.Env.PyObject_VectorcallMethod(m, lR, b+64, int32(-2147483646), int32(0))
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	g3 = m.G5
	if g0 != 0 {
		s = g0
		t = c
		u = e
		v = g3
		p = f
		goto b
	}
	g = c
	h = e
	i = g3
	j = f
	k = 1233
	goto a
dR:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[86])))
	lU = m.G5
	aj = Fn2441(m, lT)
	a = m.M
	if aj == 0 {
		g = c
		h = e
		i = lU
		j = f
		k = 1236
		goto a
	}
	lV = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[87])))
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if g5 == 0 {
		goto dT
	}
	lX = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, aj, g4)
	a = m.M
	aa = lX
dU:
	lZ = m.G5
	if aa != 0 {
		goto dV
	}
	aw = aj
	ax = c
	ay = e
	az = lZ
	aA = f
	aB = 1236
	goto l
dT:
	lY = m.Env.PyObject_GetAttr(m, aj, g4)
	a = m.M
	aa = lY
	goto dU
dV:
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	l4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l5 = m.G22
	if l4 == l5 {
		goto dW
	}
	cp = 0
	hc = -2147483647
	a8 = aa
	hd = am
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	N = Fn2447(m, a8, hd, hc)
	a = m.M
	Fn2410(m, cp)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	l6 = m.G5
	if N != 0 {
		goto dY
	}
	g = c
	h = e
	i = l6
	j = f
	k = 1236
	goto a
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g8 + 1
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g9 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g9 + 1
d0:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a8:
	cp = co
	hc = 2
	a8 = cn
	hd = b + 64
	goto dX
dY:
	l7 = m.G12
	if N == l7 {
		goto a9
	}
	l8 = m.G11
	if N == l8 {
		goto a9
	}
	l9 = m.G5
	if N != l9 {
		goto d1
	}
a9:
	ma = m.G12
	hi = base.B2i32(N == ma)
d2:
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hj {
		goto ba
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	if hk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ba:
	if hi == 0 {
		goto d3
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hl {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hl + 1
d4:
	mc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hm = m.Env.PyObject_VectorcallMethod(m, me, b+64, int32(-2147483645), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hn {
		goto bb
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	hp = m.G5
	if hm != 0 {
		s = hm
		t = c
		u = e
		v = hp
		p = f
		goto b
	}
	g = c
	h = e
	i = hp
	j = f
	k = 1237
	goto a
d1:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	mb = m.G5
	if hg <= hh {
		hi = hh
		goto d2
	}
	aq = hg
	ar = c
	as = e
	at = mb
	au = f
	av = 1236
	ak = N
	goto e
d3:
	mf = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[89])))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hr == 0 {
		goto d5
	}
	mh = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, d, hq)
	a = m.M
	x = mh
d6:
	mj = m.G5
	if x != 0 {
		goto d7
	}
	g = c
	h = e
	i = mj
	j = f
	k = 1242
	goto a
d5:
	mi = m.Env.PyObject_GetAttr(m, d, hq)
	a = m.M
	x = mi
	goto d6
d7:
	mk = m.G12
	if x == mk {
		goto bc
	}
	ml = m.G11
	if x == ml {
		goto bc
	}
	mm = m.G5
	if x != mm {
		goto d8
	}
bc:
	mn = m.G12
	hu = base.B2i32(x == mn)
d9:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto bd
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if hu == 0 {
		goto ea
	}
	if 1073741823 < bm {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hx = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	hA = m.G5
	if hx != 0 {
		s = hx
		t = c
		u = e
		v = hA
		p = f
		goto b
	}
	g = c
	h = e
	i = hA
	j = f
	k = 1243
	goto a
d8:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	mo = m.G5
	if hs <= ht {
		hu = ht
		goto d9
	}
	aq = hs
	ar = c
	as = e
	at = mo
	au = f
	av = 1242
	ak = x
	goto e
ea:
	if 1073741823 < bm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hB = m.Env.PyObject_VectorcallMethod(m, ms, b+64, int32(-2147483646), int32(0))
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto bf
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hD
	if hD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	hE = m.G5
	if hB != 0 {
		s = hB
		t = c
		u = e
		v = hE
		p = f
		goto b
	}
	g = c
	h = e
	i = hE
	j = f
	k = 1244
	goto a
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, jq, b, dD, be, dE, cr, dF, cs, dG, ct, dH, jr, js, cu, dI int32
	var cv, dJ, cw, dK, bf, jt, ju, jv, jw, jx, dL, dM, cx, cy, jy, cz int32
	var cA, aw, ax, jz, jA, jB, jC, dN, ao, i, w, n, dO, jD, jE, jF int32
	var jG, dP, dQ, dR, aM, dS, dT, jH, cB, jI, aN, dU, dV, jJ, jK, jL int32
	var dW, y, jM, jN, bg, cC, dX, dY, dZ, d0, d1, aO, d2, d3, e, bh int32
	var d4, d5, cD, d6, d7, d8, d9, ea, jO, jP, eb, jQ, jR, jS, l, jT int32
	var aP, jU, jV, cE, jW, jX, jY, ec, z, ed, jZ, j0, j1, j2, j3, cF int32
	var ee, ef, eg, j4, aQ, eh, ei, ej, j5, j6, ek, j7, j8, j9, ay, el int32
	var ka, kb, em, az, en, eo, ep, kc, kd, ke, eq, er, es, cG, kf, kg int32
	var et, kh, eu, ki, ev, kj, kk, o, ew, ex, ey, kl, km, ez, bi, eA int32
	var cH, eB, eC, eD, eE, eF, d, c, eG, eH, kn, cI, ko, aR, eI, eJ int32
	var kp, kq, kr, eK, r, ks, eL, kt, eM, ku, kv, bj, cJ, cK, kw, eN int32
	var kx, eO, ky, kz, A, kA, eP, kB, eQ, kC, kD, bk, aS, eR, eS, kE int32
	var kF, bl, cL, eT, eU, eV, eW, aT, eX, eY, eZ, j, bm, e0, e1, cM int32
	var e2, e3, cN, e4, e5, e6, e7, e8, e9, kG, kH, fa, fb, bn, fc, kI int32
	var fd, cO, fe, ff, aU, kJ, kK, kL, kM, cP, fg, fh, fi, kN, kO, kP int32
	var bo, fj, cQ, fk, fl, cR, fm, aV, aW, fn, fo, p, fp, fq, kQ, cS int32
	var bp, cT, fr, kR, kS, fs, ft, f, g, fu, kT, fv, kU, fw, kV, kW int32
	var B, kX, fx, kY, fy, kZ, k0, ap, fz, fA, fB, k1, cU, k2, aX, fC int32
	var fD, k3, k4, k5, fE, aA, fF, fG, fH, fI, k6, fJ, k7, fK, k8, k9 int32
	var C, la, fL, lb, fM, lc, ld, bq, fN, fO, br, bs, le, lf, U, lg int32
	var fP, lh, fQ, li, lj, x, fR, fS, lk, fT, ll, fU, lm, ln, V, lo int32
	var fV, lp, fW, lq, lr, D, ls, fX, lt, fY, lu, lv, aq, fZ, f0, lw int32
	var lx, bt, cV, f1, f2, f3, f4, aY, bu, f5, f6, ly, W, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, bv, lz, cW, lA, lB, lC, gi, h int32
	var gj, gk, lD, cX, lE, aZ, cY, gl, gm, lF, lG, lH, gn, bw, lI, bx int32
	var a0, gp, gq, gr, gs, gt, lJ, lK, gu, cZ, gv, gw, k, lL, gx, lM int32
	var gy, lN, lO, E, c0, c1, lP, gz, lQ, gA, lR, lS, ar, gB, gC, c2 int32
	var lT, lU, gD, gE, gF, F, gG, lV, lW, X, a1, lX, gH, lY, gI, lZ int32
	var l4, q, gJ, gK, l5, gL, l6, gM, l7, l8, by, l9, gN, ma, gO, mb int32
	var mc, G, gP, md, gQ, me, gR, mf, mg, as, gS, gT, mh, mi, bz, c3 int32
	var gU, gV, gW, gX, gY, gZ, aB, g0, mj, at, g1, mk, ml, c4, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, a2, ha, hb, mm, mn, mo, hc, hd, mp, mq int32
	var mr, he, ms, hf, mt, mu, H, bA, mv, hg, mw, hh, mx, my, au, hi int32
	var hj, c5, mz, mA, hk, hl, hm, hn, ho, hp, hq, bB, mB, mC, aC, c6 int32
	var mD, mE, Y, mF, hr, mG, hs, mH, mI, s, ht, hu, mJ, hv, mK, hw int32
	var mL, mM, Z, mN, hx, mO, hy, mP, mQ, I, mR, hz, mS, hA, mT, mU int32
	var bC, hB, hC, mV, mW, bD, c7, hD, hE, hF, hG, aD, hH, hI, hJ, mX int32
	var a3, hK, aE, mY, hL, hM, c8, hN, hO, c9, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, mZ, m0, m1, h0, h1, aa, a4, a5, a6, a7, a8 int32
	var h2, da, db, dc, h3, J, K, h4, h5, dd, de, df, dg, dh, di, bE int32
	var m2, bF, m3, m4, m5, m6, m7, h6, av, h7, h8, m8, m9, ab, na, h9 int32
	var nb, ia, nc, nd, L, ib, ic, ne, nf, dj, dk, id, ie, ig, ih, a9 int32
	var ii, dl, ij, ba, ik, il, bb, im, in, io, aF, bG, ip, iq, ng, nh int32
	var ni, nj, nk, nl, aG, ir, nm, nn, no, is, it, dm, iu, iv, iw, ix int32
	var dn, iy, np, iz, iA, nq, nr, ns, do, dp, bH, bI, bJ, aH, aI, aJ int32
	var aK, aL, iB, iC, bK, iD, iE, iF, iG, iH, iI, iJ, bL, bM, bN, bO int32
	var bP, bQ, bR, dq, dr, bS, iK, ac, ad, ae, af, ds, bT, bU, bV, bW int32
	var bX, bY, bZ, dt, du, dv, dw, dx, dy, dz, dA, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, iL, N, O, t, P, Q, R, S, u, ag, T, v int32
	var b9, iM, iN, iO, iP, ca, iQ, iR, iS, iT, cb, iU, iV, iW, iX, iY int32
	var dB, cc, cd, ce, cf, cg, ch, ci, cj, iZ, i0, ah, ai, aj, ak, al int32
	var am, an, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, ck, jd int32
	var je, cl, jf, jg, cm, jh, ji, bc, cn, nt, nu, nv, co, jj, jk, cp int32
	var jl, jm, cq, jn, jo, jp, bd int32
	var nw, nx int64
	_, _, _, _, _ = jv, kM, kP, ns, nv
	dC = 0
	jq = m.G0
	b = jq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	dD = m.G1
	nw = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	if l3 == dC {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto g
	}
	if be == 0 {
		goto T
	}
	dE = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 13331
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 21106
	jt = m.G13
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, bf+104387, b+48)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cq == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	jp = m.G1
	Fn2460(m, jp+13280, 2550, jp+2690)
	a = m.M
	bd = 0
i:
	m.G0 = b + 208
	return bd
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co == 0 {
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jj {
		goto h
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jk
	if jk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn + 13331
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn + 21106
	nt = m.G13
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, cn+104387, b+80)
	a = m.M
	goto g
bq:
	bc = ax + 2
	goto e
br:
	bc = ax + 3
	goto e
bs:
	bc = l2 + cy
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dO + 1
bt:
	jD = m.G12
	if ao == jD {
		goto W
	}
	jE = m.G11
	if ao == jE {
		goto W
	}
	jF = m.G5
	if ao != jF {
		goto bu
	}
W:
	jG = m.G12
	dR = base.B2i32(ao == jG)
bv:
	if dR != 0 {
		goto bw
	}
	aM = 0
	aa = w
	a4 = aM
	a5 = aM
	a6 = aM
	a7 = aM
	a8 = aM
k:
	h2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = h2 + 1
bx:
	ah = aa
	ai = a4
	aj = aa
	ak = a8
	al = a5
	am = a6
	an = a7
l:
	if al == 0 {
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i1 {
		goto u
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i2
	if i2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if ak == 0 {
		goto v
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i3 {
		goto v
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i4
	if i4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i5 {
		goto w
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i6
	if i6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if am == 0 {
		goto x
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i7 {
		goto x
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i8
	if i8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ai == 0 {
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto X
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	if ah == 0 {
		goto y
	}
X:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto y
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck == 0 {
		goto z
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jd {
		goto z
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = je
	if je != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto A
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jf {
		goto A
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg
	if jg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		bd = aj
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		bd = aj
		goto i
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ji
	if ji != 0 {
		bd = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bd = aj
	goto i
Y:
	dL = 3
	dM = l2 & dL
	if dM == dL {
		cA = l2
		goto bz
	}
	cx = b + 112 + l2<<2
	cy = 0
bA:
	jy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jy == 0 {
		goto bs
	}
	cz = cy + 1
	if dM^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bA
	}
	cA = l2 + cz
bz:
	if uint32(l2) < 3 {
		goto j
	}
	aw = b + 112 + cA<<2
	ax = cA
bB:
	jz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if jz == 0 {
		bc = ax
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if jA != 0 {
		goto bC
	}
	bc = ax + 1
	goto e
bn:
	jw = m.G1
	jx = Fn2662(m, l3, dE, b+128, b+112, l2, be, jw+13331)
	a = m.M
	if jx < 0 {
		goto g
	}
	goto Y
T:
	if l2 != 3 {
		goto bp
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dJ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	goto j
U:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dH {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dH + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	jr = m.G1
	js = Fn2662(m, l3, dE, b+128, b+112, l2, be, jr+13331)
	a = m.M
	if js < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Y
V:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	goto U
bo:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	goto V
bC:
	jB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if jB == 0 {
		goto bq
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if jC == 0 {
		goto br
	}
	dN = ax + 4
	if dN != 3 {
		aw = aw + 16
		ax = dN
		goto bB
	}
	goto j
Z:
	iZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iZ {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i0
	if i0 != 0 {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	an = cj
	goto l
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b9 == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iM {
		goto B
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iN
	if iN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iO {
		goto C
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iP
	if iP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca == 0 {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iQ {
		goto D
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iR
	if iR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iS {
		goto E
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iT
	if iT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cb == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	if u == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iW {
		goto G
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	if iX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	iY = m.G1
	Fn2460(m, iY+13280, ag, iY+2690)
	a = m.M
	dB = 0
	if S == dB {
		ah = N
		ai = O
		aj = dB
		ak = P
		al = Q
		am = R
		an = T
		goto l
	}
	cc = N
	cd = O
	ce = dB
	cf = P
	cg = Q
	ch = R
	ci = S
	cj = T
	goto Z
m:
	iL = 0
	N = b0
	O = b1
	t = b2
	P = b3
	Q = b4
	R = b5
	S = b6
	u = iL
	ag = b7
	T = b8
	v = iL
	goto b
H:
	b0 = dt
	b1 = du
	b2 = 0
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	b8 = dA
	goto m
n:
	dt = bT
	du = 0
	dv = bU
	dw = bV
	dx = bW
	dy = bX
	dz = bY
	dA = bZ
	goto H
c:
	ds = 0
	bT = ac
	bU = ds
	bV = ad
	bW = ds
	bX = ae
	bY = af
	bZ = ds
	goto n
bu:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bv
	}
	ac = w
	ad = 0
	ae = dP
	af = 2556
	goto c
aa:
	iK = 0
	ac = w
	ad = iK
	ae = iK
	af = 2557
	goto c
I:
	bS = 0
	bT = dq
	bU = bS
	bV = bS
	bW = cD
	bX = bS
	bY = dr
	bZ = bS
	goto n
o:
	bT = bL
	bU = bR
	bV = bM
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	goto n
ab:
	iI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iI {
		goto ac
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iJ
	if iJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	bL = iC
	bM = iD
	bN = cD
	bO = iE
	bP = iF
	bQ = iG
	bR = iH
	goto o
d:
	iB = 0
	iC = aH
	bK = aI
	iD = aJ
	iE = aK
	iF = aL
	iG = iB
	iH = iB
	goto ab
ad:
	bJ = 0
	cc = e
	cd = bJ
	ce = e
	cf = bJ
	cg = 0
	ch = bJ
	ci = ay
	cj = bJ
	goto Z
ae:
	ac = d
	ad = c
	ae = 0
	af = 2567
	goto c
af:
	bI = 0
	b0 = d
	b1 = bI
	b2 = r
	b3 = bI
	b4 = c
	b5 = bI
	b6 = cK
	b7 = cJ
	b8 = bI
	goto m
J:
	bH = 0
	b0 = d
	b1 = bH
	b2 = bp
	b3 = bH
	b4 = c
	b5 = bH
	b6 = do
	b7 = dp
	b8 = bH
	goto m
ag:
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		goto ah
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	iy = 2567
	np = Fn2678(m)
	a = m.M
	if np != 0 {
		do = dn
		dp = iy
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iv
	iz = m.G1
	if bp != 0 {
		goto bJ
	}
	iA = 21106
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz + iA
	nq = m.G26
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, iz+41674, b+32)
	a = m.M
	do = dn
	dp = iy
	goto J
K:
	iu = 0
	bT = d
	bU = g
	bV = c
	bW = iu
	bX = iu
	bY = dm
	bZ = f
	goto n
L:
	dm = 2569
	goto K
ai:
	iC = d
	bK = is
	iD = c
	iE = 0
	iF = it
	iG = f
	iH = g
	goto ab
M:
	Fn2410(m, di)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, m2)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	Fn2410(m, dg)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	Fn2410(m, dh)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bF
	m5 = m.G14
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn2772(m, br, m6)
	a = m.M
	if m7 == bF {
		ir = bE
		goto bL
	}
	h6 = m.G1
	Fn2460(m, h6+13280, bE, h6+2690)
	a = m.M
	Fn2770(m, br, b+196, b+200, b+204)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h7 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = h7 + 1
bM:
	h8 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[94])))
	ab = Fn2441(m, m9)
	a = m.M
	if ab == h8 {
		aF = h8
		goto f
	}
	na = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[95])))
	nb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if ia == 0 {
		goto bN
	}
	nc = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, ab, h9)
	a = m.M
	L = nc
bO:
	if L != 0 {
		goto bP
	}
	aF = ab
f:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Fn2410(m, aF)
	a = m.M
	Fn2773(m, bG, b+168, b+164, b+160)
	a = m.M
	Fn2770(m, bG, b+180, b+176, b+172)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn2774(m, bG, ng, nh, ni)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2485(m, bG, nj, nk, nl)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	ir = 2580
bL:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	no = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2774(m, br, nm, nn, no)
	a = m.M
	dm = ir
	goto K
N:
	dg = dd
	dh = de
	di = 0
	bE = df
	goto M
ak:
	h5 = 0
	dd = h5
	de = h5
	df = h4
	goto N
al:
	dd = V
	de = 0
	df = 2577
	goto N
a:
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = J
	dz = K
	dA = f
	goto H
O:
	h3 = 0
	N = d
	O = k
	t = da
	P = g
	Q = c
	R = h
	S = h3
	u = h3
	ag = db
	T = f
	v = dc
	goto b
am:
	N = d
	O = k
	t = s
	P = g
	Q = c
	R = h
	S = aC
	u = Z
	ag = 2602
	T = f
	v = 0
	goto b
bw:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[56])))
	cB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[96])))
	jI = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cB, jI)
	a = m.M
	if aN == dS {
		goto bQ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		y = aN
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU + 1
	y = aN
an:
	jM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jN = m.G22
	if jM == jN {
		goto bR
	}
	d1 = 0
	aO = y
	d2 = b + 132
	d3 = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	e = Fn2447(m, aO, d2, d3)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bh == 0 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	if e != 0 {
		goto bT
	}
	dq = w
	dr = 2557
	goto I
bQ:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bU
	}
	jJ = m.G17
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, dV, jK)
	a = m.M
	if jL == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dW = Fn2463(m, cB)
	a = m.M
	if dW == 0 {
		goto aa
	}
	y = dW
	goto an
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dX + 1
bV:
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bW:
	dZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	d1 = bg
	aO = cC
	d2 = b + 128
	d3 = 2
	goto bS
bT:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G10
	jP = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[97])))
	if ea == jO {
		goto bX
	}
	jQ = m.G38
	if ea != jQ {
		goto bY
	}
bX:
	jR = Fn2446(m, e, eb)
	a = m.M
	l = jR
bZ:
	if l != 0 {
		goto b0
	}
	dq = e
	dr = 2558
	goto I
bY:
	jS = m.Env.PyObject_GetItem(m, e, eb)
	a = m.M
	l = jS
	goto bZ
b0:
	jT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[98])))
	jU = m.G5
	if aP != jU {
		goto b1
	}
	jV = m.G5
	if l != jV {
		goto p
	}
	aQ = 1
q:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if aQ == 0 {
		goto b2
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G10
	j6 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[99])))
	if ej == j5 {
		goto b3
	}
	j7 = m.G38
	if ej != j7 {
		goto b4
	}
b3:
	j8 = Fn2446(m, e, ek)
	a = m.M
	ay = j8
b5:
	if ay != 0 {
		goto b6
	}
	dq = e
	dr = 2559
	goto I
b7:
	j4 = m.Env.PyUnicode_Equal(m, l, aP)
	a = m.M
	aQ = base.B2i32(j4 != 0)
	goto q
p:
	ec = 2558
	z = m.Env.PyObject_RichCompare(m, l, aP, int32(2))
	a = m.M
	if z != 0 {
		goto b8
	}
	ed = 0
	aH = e
	aI = l
	aJ = ed
	aK = ed
	aL = ec
	goto d
b1:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jW = m.G23
	if cE == jW {
		goto p
	}
	jX = m.G24
	if cE != jX {
		goto b9
	}
	if l != aP {
		goto p
	}
	aQ = 1
	goto q
b9:
	jY = m.G25
	if cE != jY {
		goto p
	}
	if l != aP {
		goto b7
	}
	aQ = 1
	goto q
b8:
	jZ = m.G12
	if z == jZ {
		goto as
	}
	j0 = m.G11
	if z == j0 {
		goto as
	}
	j1 = m.G5
	if z != j1 {
		goto ca
	}
as:
	j2 = m.G12
	cF = base.B2i32(z == j2)
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eg = 0
	if eg <= cF {
		aQ = cF
		goto q
	}
	aH = e
	aI = l
	aJ = 0
	aK = eg
	aL = ec
	goto d
ca:
	j3 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = j3
	goto cb
b2:
	cG = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[100])))
	et = m.Env.PySequence_Contains(m, e, kg)
	a = m.M
	if cG <= et {
		goto cc
	}
	ex = 2562
cd:
	ac = e
	ad = 0
	ae = cG
	af = ex
	goto c
b4:
	j9 = m.Env.PyObject_GetItem(m, e, ek)
	a = m.M
	ay = j9
	goto b5
b6:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = el + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	em = 0
	az = m.Env.PyObject_VectorcallMethod(m, kb, b+128, int32(-2147483645), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	if az == 0 {
		ac = e
		ad = em
		ae = ay
		af = 2560
		goto c
	}
	ep = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[99])))
	ke = m.Env.PyObject_SetItem(m, e, kd, az)
	a = m.M
	if !(ep <= ke) {
		aH = e
		aI = az
		aJ = ep
		aK = ay
		aL = 2560
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = es + 1
	goto ad
r:
	c = Fn2657(m, ao, -1, 1)
	a = m.M
	if c != 0 {
		goto cf
	}
	ac = d
	ad = 0
	ae = cG
	af = 2566
	goto c
cg:
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ey + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ez = 0
	bi = m.Env.PyObject_VectorcallMethod(m, km, b+128, int32(-2147483646), ez)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto Q
	}
	cH = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		eC = cH
		goto ci
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto Q
	}
	eC = eB
ci:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if bi != 0 {
		goto cj
	}
	ac = e
	ad = ez
	ae = 0
	af = ew
	goto c
cc:
	if et != 1 {
		d = e
		goto r
	}
	kh = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[103])))
	ki = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if ev == 0 {
		goto ck
	}
	kj = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, i, eu)
	a = m.M
	o = kj
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	ew = 2563
	if o != 0 {
		goto cg
	}
	ex = ew
	goto cd
ck:
	kk = m.Env.PyObject_GetAttr(m, i, eu)
	a = m.M
	o = kk
	goto cl
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		d = bi
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		d = bi
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = bi
	goto r
cf:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	eH = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[56])))
	cI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[104])))
	ko = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cI, ko)
	a = m.M
	if aR == eG {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eI {
		r = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI + 1
	r = aR
aw:
	ks = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[105])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if eM == 0 {
		goto cn
	}
	ku = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	bj = ku
co:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	cJ = 2567
	cK = 0
	if bj == cK {
		goto af
	}
	kw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[106])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eO == 0 {
		goto cp
	}
	ky = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	A = ky
cq:
	if A == 0 {
		goto af
	}
	kA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[107])))
	kB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eQ == 0 {
		goto cr
	}
	kC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, A, eP)
	a = m.M
	bk = kC
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	if bk != 0 {
		goto ct
	}
	aS = 0
	N = d
	O = aS
	t = r
	P = aS
	Q = c
	R = aS
	S = cK
	u = aS
	ag = cJ
	T = aS
	v = A
	goto b
cm:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cu
	}
	kp = m.G17
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, eJ, kq)
	a = m.M
	if kr == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eK = Fn2463(m, cI)
	a = m.M
	if eK == 0 {
		goto ae
	}
	r = eK
	goto aw
cn:
	kv = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	bj = kv
	goto co
cp:
	kz = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	A = kz
	goto cq
cr:
	kD = m.Env.PyObject_GetAttr(m, A, eP)
	a = m.M
	bk = kD
	goto cs
ct:
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	kE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kF = m.G22
	if kE == kF {
		goto cv
	}
	aT = r
	eX = 0
	eY = b + 132
	eZ = -2147483646
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eX
	j = Fn2447(m, aT, eY, eZ)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	e2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	e4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if j == 0 {
		ac = d
		ad = c
		ae = e6
		af = cJ
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G32
	if e9 == kG {
		goto cx
	}
	kH = m.G37
	if e9 != kH {
		goto cy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fa != 2 {
		aU = fa
		goto aB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		fd = fb
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fc + 1
	kI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = kI
cz:
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fe <= 1073741823 {
		fl = fe
		cR = cO
		fm = bn
		goto aC
	}
	aV = cO
	aW = bn
aD:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		f = aV
		g = aW
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		f = aV
		g = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = aV
	g = aW
S:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fu
	kT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[106])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fw == fu {
		goto cA
	}
	kV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	B = kV
cB:
	if B == 0 {
		goto L
	}
	kX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[108])))
	kY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fy == 0 {
		goto cC
	}
	kZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, B, fx)
	a = m.M
	ap = kZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ap
	if ap != 0 {
		goto cE
	}
	is = B
	it = 2569
	goto ai
cv:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bl
	cL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eT + 1
cF:
	eU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eU + 1
cG:
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	aT = cL
	eX = bl
	eY = b + 128
	eZ = 3
	goto cw
cH:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto aF
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fq
	if fq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	kQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kQ)+112))
	bp = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bp != 0 {
		goto cI
	}
	iv = 0
	goto ag
aG:
	aH = d
	aI = j
	aJ = c
	aK = 0
	aL = 2567
	goto d
cy:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 0 {
		goto cH
	}
	goto aG
aC:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
	aV = cR
	aW = fm
	goto aD
cJ:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fj + 1
cK:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fk {
		aV = cQ
		aW = bo
		goto aD
	}
	fl = fk
	cR = cQ
	fm = bo
	goto aC
aB:
	if aU < 3 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kJ = m.G1
	kK = m.G26
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, kJ+104471, b)
	a = m.M
	goto aG
cx:
	ff = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ff == 2 {
		goto cJ
	}
	aU = ff
	goto aB
cL:
	cP = 0
	fg = 2567
	if !(cP <= aU) {
		aH = d
		aI = j
		aJ = c
		aK = cP
		aL = fg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	fh = m.G1
	if aU == 1 {
		goto cM
	}
	fi = 21106
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh + fi
	kN = m.G26
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, fh+41674, b+16)
	a = m.M
	aH = d
	aI = j
	aJ = c
	aK = cP
	aL = fg
	goto d
cM:
	fi = 104795
	goto cN
cI:
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cT
	if cT == 0 {
		iv = 1
		goto ag
	}
	fr = 0
	kR = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kS = Fn2681(m, kR, 2)
	a = m.M
	if !(fr <= kS) {
		do = fr
		dp = 2567
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = cT
	g = bp
	goto S
cA:
	kW = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	B = kW
	goto cB
cC:
	k0 = m.Env.PyObject_GetAttr(m, B, fx)
	a = m.M
	ap = k0
	goto cD
cE:
	fz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	fB = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[56])))
	cU = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[109])))
	k2 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, k1, cU, k2)
	a = m.M
	if aX == 0 {
		goto cO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fC {
		aA = aX
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC + 1
	aA = aX
aJ:
	fF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fH {
		goto aL
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fI
	if fI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aL:
	if ap == aA {
		goto cP
	}
	k6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[106])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fK == 0 {
		goto cQ
	}
	k8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	C = k8
cR:
	if C != 0 {
		goto cS
	}
	dm = 2570
	goto K
cO:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cT
	}
	k3 = m.G17
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fD, k4)
	a = m.M
	if k5 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fE = Fn2463(m, cU)
	a = m.M
	if fE == 0 {
		goto L
	}
	aA = fE
	goto aJ
aM:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[56])))
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[109])))
	lE = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, lD, cX, lE)
	a = m.M
	if aZ == gj {
		goto cU
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cY {
		bx = cY
		a0 = aZ
		goto aN
	}
	gl = cY + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	bx = gl
	a0 = aZ
aN:
	if 1073741823 < bx {
		goto aO
	}
	gp = bx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gp
	if gp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	if h != a0 {
		goto cV
	}
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		k = gq
		goto aP
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	k = gs
aP:
	lL = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[106])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gy == 0 {
		goto cW
	}
	lN = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, c, gx)
	a = m.M
	E = lN
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	c0 = 2587
	c1 = 0
	if E == c1 {
		J = c1
		K = c0
		goto a
	}
	lP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[107])))
	lQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if gA == 0 {
		goto cY
	}
	lR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, E, gz)
	a = m.M
	ar = lR
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	if ar == 0 {
		J = c1
		K = c0
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[110])))
	gD = Fn2674(m, ar, lU)
	a = m.M
	if gD < c2 {
		J = c2
		K = c0
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	if gD == F {
		goto c0
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gG
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[62])))
	X = Fn2441(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	a1 = 2588
	if X == gG {
		J = F
		K = a1
		goto a
	}
	lX = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[111])))
	lY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if gI == 0 {
		goto c1
	}
	lZ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, X, gH)
	a = m.M
	q = lZ
c2:
	if q == 0 {
		J = F
		K = a1
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gJ {
		goto aS
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gK
	if gK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	l5 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[105])))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gM == 0 {
		goto c3
	}
	l7 = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	by = l7
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	if by != 0 {
		goto c5
	}
	hl = F
	hm = 2589
	hn = q
c6:
	ho = 0
	N = d
	O = k
	t = ho
	P = g
	Q = c
	R = h
	S = hl
	u = ho
	ag = hm
	T = f
	v = hn
	goto b
cP:
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, br, b+192, b+188, b+184)
	a = m.M
	bs = 2576
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[112])))
	U = Fn2441(m, lf)
	a = m.M
	if U == 0 {
		h4 = bs
		goto ak
	}
	lg = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[113])))
	lh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fQ == 0 {
		goto c7
	}
	li = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, U, fP)
	a = m.M
	x = li
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	if x != 0 {
		goto c9
	}
	dd = U
	de = 0
	df = bs
	goto N
cQ:
	k9 = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	C = k9
	goto cR
cS:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[108])))
	lb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if fM == 0 {
		goto da
	}
	lc = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, C, fL)
	a = m.M
	bq = lc
db:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	if bq != 0 {
		goto dc
	}
	is = C
	it = 2570
	goto ai
da:
	ld = m.Env.PyObject_GetAttr(m, C, fL)
	a = m.M
	bq = ld
	goto db
dc:
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aT:
	gi = b + 196
	h = bq
	goto aM
c7:
	lj = m.Env.PyObject_GetAttr(m, U, fP)
	a = m.M
	x = lj
	goto c8
c9:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aU
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	lk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[105])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fU == 0 {
		goto dd
	}
	lm = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, c, fT)
	a = m.M
	V = lm
de:
	if V != 0 {
		goto df
	}
	h4 = 2577
	goto ak
dd:
	ln = m.Env.PyObject_GetAttr(m, c, fT)
	a = m.M
	V = ln
	goto de
df:
	lo = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[114])))
	lp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fW == 0 {
		goto dg
	}
	lq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, i, fV)
	a = m.M
	D = lq
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	if D == 0 {
		goto al
	}
	ls = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[115])))
	lt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if fY == 0 {
		goto di
	}
	lu = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, D, fX)
	a = m.M
	aq = lu
dj:
	if aq == 0 {
		goto al
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lx = m.G22
	if lw == lx {
		goto dk
	}
	aY = x
	bu = 0
	f5 = b + 132
	f6 = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	ly = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	if W == 0 {
		dg = V
		dh = aq
		di = bu
		bE = bs
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = f7 + 1
dm:
	f8 = m.Env.PyObject_Vectorcall(m, aY, f5, f6, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	Fn2410(m, bu)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto aY
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	if f8 == bv {
		dg = bv
		dh = gf
		di = bv
		bE = bs
		goto M
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	lA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	lB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2410(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cW
	lC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2410(m, lC)
	a = m.M
	gi = b + 184
	h = lz
	goto aM
dg:
	lr = m.Env.PyObject_GetAttr(m, i, fV)
	a = m.M
	D = lr
	goto dh
di:
	lv = m.Env.PyObject_GetAttr(m, D, fX)
	a = m.M
	aq = lv
	goto dj
dk:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f1 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f1 + 1
dn:
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f2 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bt
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	aY = bt
	bu = cV
	f5 = b + 128
	f6 = 2
	goto dl
cU:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto a1
	}
	lF = m.G17
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, gm, lG)
	a = m.M
	if lH != 0 {
		goto dp
	}
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gn
	bL = d
	bM = c
	bN = h
	bO = gn
	bP = 2582
	bQ = f
	bR = g
	goto o
a1:
	bw = Fn2463(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	if bw != 0 {
		goto dq
	}
	bL = d
	bM = c
	bN = h
	bO = 0
	bP = 2582
	bQ = f
	bR = g
	goto o
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
dq:
	lI = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = lI
	a0 = bw
	goto aN
cV:
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gt + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	gu = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, lK, b+128, int32(-2147483646), gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gv {
		goto a2
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gw
	if gw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if cZ != 0 {
		k = cZ
		goto aP
	}
	bL = d
	bM = c
	bN = h
	bO = gu
	bP = 2585
	bQ = f
	bR = g
	goto o
cW:
	lO = m.Env.PyObject_GetAttr(m, c, gx)
	a = m.M
	E = lO
	goto cX
cY:
	lS = m.Env.PyObject_GetAttr(m, E, gz)
	a = m.M
	ar = lS
	goto cZ
a3:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	c6 = 2597
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[62])))
	Y = Fn2441(m, mE)
	a = m.M
	if Y == aC {
		J = aC
		K = c6
		goto a
	}
	mF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[117])))
	mG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hs == 0 {
		goto ds
	}
	mH = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, Y, hr)
	a = m.M
	s = mH
dt:
	if s != 0 {
		goto du
	}
	hW = 0
	hX = aC
	hY = Y
dv:
	N = d
	O = k
	t = hW
	P = g
	Q = c
	R = h
	S = hX
	u = hY
	ag = c6
	T = f
	v = 0
	goto b
dw:
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto a4
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a4:
	if hk != 0 {
		goto a3
	}
	bB = 0
	mB = m.G52
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	Fn2495(m, mC, bB, bB, bB)
	a = m.M
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = bB
	dz = bA
	dA = f
	goto H
c0:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[118])))
	if mq == 0 {
		goto a3
	}
	mr = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[106])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hf == 0 {
		goto dx
	}
	mt = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	H = mt
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	bA = 2596
	if H == 0 {
		J = F
		K = bA
		goto a
	}
	mv = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[107])))
	mw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if hh == 0 {
		goto dz
	}
	mx = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, H, hg)
	a = m.M
	au = mx
dA:
	if au == 0 {
		J = F
		K = bA
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[119])))
	hk = Fn2674(m, au, mA)
	a = m.M
	if c5 <= hk {
		goto dw
	}
	hl = c5
	hm = bA
	hn = au
	goto c6
c1:
	l4 = m.Env.PyObject_GetAttr(m, X, gH)
	a = m.M
	q = l4
	goto c2
c3:
	l8 = m.Env.PyObject_GetAttr(m, c, gL)
	a = m.M
	by = l8
	goto c4
c5:
	l9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[106])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gO == 0 {
		goto dB
	}
	mb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	G = mb
dC:
	if G != 0 {
		goto dD
	}
	gP = 0
	N = d
	O = k
	t = gP
	P = g
	Q = c
	R = h
	S = F
	u = gP
	ag = 2593
	T = f
	v = q
	goto b
dB:
	mc = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	G = mc
	goto dC
dD:
	md = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[120])))
	me = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if gR == 0 {
		goto dE
	}
	mf = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, G, gQ)
	a = m.M
	as = mf
dF:
	if as != 0 {
		goto dG
	}
	N = d
	O = k
	t = 0
	P = g
	Q = c
	R = h
	S = F
	u = G
	ag = 2593
	T = f
	v = q
	goto b
dE:
	mg = m.Env.PyObject_GetAttr(m, G, gQ)
	a = m.M
	as = mg
	goto dF
dG:
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto a6
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G22
	if mh == mi {
		goto dH
	}
	gY = 0
	gZ = b + 128 | 4
	aB = q
	g0 = -2147483647
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gY
	mj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[121])))
	if at == 0 {
		da = as
		db = a1
		dc = aB
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g1 + 1
dJ:
	mk = m.Env.PyObject_Vectorcall(m, aB, gZ, g0, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g2 {
		goto a7
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = g3
	if g3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g4 {
		goto a8
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g5
	if g5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto a9
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g7
	if g7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a2 != 0 {
		goto dK
	}
	ha = 0
	da = ha
	db = a1
	dc = ha
	goto O
dH:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU + 1
dL:
	gV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gV + 1
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gW {
		goto bb
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gX
	if gX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	gY = bz
	gZ = b + 128
	aB = c3
	g0 = 2
	goto dI
dK:
	hb = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[122])))
	mo = m.Env.PyObject_SetItem(m, d, mn, a2)
	a = m.M
	if mo < hb {
		J = hb
		K = a1
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hc {
		goto bc
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hd
	if hd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
dx:
	mu = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	H = mu
	goto dy
dz:
	my = m.Env.PyObject_GetAttr(m, H, hg)
	a = m.M
	au = my
	goto dA
ds:
	mI = m.Env.PyObject_GetAttr(m, Y, hr)
	a = m.M
	s = mI
	goto dt
dN:
	hZ = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[122])))
	m1 = m.Env.PyObject_SetItem(m, d, m0, aE)
	a = m.M
	if m1 < hZ {
		da = hZ
		db = c6
		dc = aE
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h1
	if h1 != 0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
du:
	ht = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ht {
		goto bd
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hu
	if hu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	mJ = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[105])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hw == 0 {
		goto dO
	}
	mL = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, c, hv)
	a = m.M
	Z = mL
dP:
	if Z != 0 {
		goto dQ
	}
	b0 = d
	b1 = k
	b2 = s
	b3 = g
	b4 = c
	b5 = h
	b6 = aC
	b7 = 2598
	b8 = f
	goto m
dO:
	mM = m.Env.PyObject_GetAttr(m, c, hv)
	a = m.M
	Z = mM
	goto dP
dQ:
	mN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[106])))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if hy == 0 {
		goto dR
	}
	mP = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, c, hx)
	a = m.M
	I = mP
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	if I == 0 {
		goto am
	}
	mR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[120])))
	mS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if hA == 0 {
		goto dT
	}
	mT = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, I, hz)
	a = m.M
	bC = mT
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	if bC == 0 {
		goto am
	}
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hB {
		goto be
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mW = m.G22
	if mV == mW {
		goto dV
	}
	aD = s
	hH = 0
	hI = b + 128 | 4
	hJ = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hH
	mX = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a3
	if a3 == 0 {
		hU = aD
		hV = Z
		goto dX
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK + 1
dY:
	aE = m.Env.PyObject_Vectorcall(m, aD, hI, hJ, a3)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto bf
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hN {
		goto bg
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hO
	if hO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < hP {
		goto bh
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = hQ
	if hQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hR {
		goto bi
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hS
	if hS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	if aE != 0 {
		goto dN
	}
	hT = 0
	hU = hT
	hV = hT
dX:
	hW = hU
	hX = 0
	hY = hV
	goto dv
dR:
	mQ = m.Env.PyObject_GetAttr(m, c, hx)
	a = m.M
	I = mQ
	goto dS
dT:
	mU = m.Env.PyObject_GetAttr(m, I, hz)
	a = m.M
	bC = mU
	goto dU
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hE + 1
d0:
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	aD = c7
	hH = bD
	hI = b + 128
	hJ = 2
	goto dW
bN:
	nd = m.Env.PyObject_GetAttr(m, ab, h9)
	a = m.M
	L = nd
	goto bO
bP:
	ib = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ib {
		goto bk
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ic
	if ic != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	ne = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nf = m.G22
	if ne == nf {
		goto d1
	}
	a9 = L
	ii = b + 132
	dl = 0
	ij = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	ba = Fn2447(m, a9, ii, ij)
	a = m.M
	Fn2410(m, dl)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ik {
		goto bl
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = il
	if il != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bl:
	bb = 0
	if ba == bb {
		aF = bb
		goto f
	}
	im = 0
	Fn2495(m, ba, im, im, av)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < in {
		aF = bb
		goto f
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = io
	if io != 0 {
		aF = bb
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aF = bb
	goto f
d1:
	dj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = id + 1
d3:
	ie = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ie {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ie + 1
d4:
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ig {
		goto bm
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ih
	if ih != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	a9 = dj
	ii = b + 128
	dl = dk
	ij = 2
	goto d2
bJ:
	iA = 104795
	goto bK
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dV, b, dW, aR, aS, by, aT, dX, dY, F, aC, dZ, d0, d1, aD int32
	var bz, n, d2, bA, d3, aU, d4, Y, bB, aE, d5, d6, d7, bC, bD, bE int32
	var d8, d9, ea, bF, eb, ec, bG, w, bH, o, bI, ed, ee, bJ, bK, aF int32
	var bL, bM, ef, bN, k, aV, bO, bP, i, eg, eh, bQ, S, ei, aW, bR int32
	var aX, bS, aY, bT, ej, aZ, a0, bU, bV, ek, el, em, bW, bX, bY, bZ int32
	var b0, d, b1, b2, b3, b4, en, eo, s, b5, b6, a1, ep, eq, er, es int32
	var b7, b8, b9, ca, et, eu, ev, cb, ew, ex, G, ey, cc, cd, H, I int32
	var a2, a3, ce, cf, c, cg, ez, a4, eA, Z, ch, ci, eB, eC, eD, cj int32
	var aG, ck, e, cl, l, cm, cn, co, aa, a5, cp, eE, aH, eF, eG, aI int32
	var cq, a6, eH, j, cr, a7, eI, eJ, eK, E, eL, eM, cs, ct, cu, eN int32
	var cv, a8, eO, eP, eQ, cw, cx, eR, eS, f, cy, cz, cA, T, U, V int32
	var W, a9, cB, cC, ab, cD, cE, cF, cG, cH, cI, cJ, eT, cK, eU, eV int32
	var eW, eX, cL, eY, eZ, cM, e0, cN, cO, cP, ba, J, cQ, e1, e2, bb int32
	var bc, cR, cS, e3, aJ, aK, aL, bd, be, e4, e5, e6, x, y, z, A int32
	var B, ac, ad, ae, af, ag, cT, cU, K, ah, ai, aj, cV, cW, X, g int32
	var cX, cY, cZ, p, q, e7, e8, bf, c0, e9, bg, bh, c1, fa, c2, fb int32
	var bi, fc, bj, c3, fd, bk, fe, ff, bl, c4, c5, bm, c6, bn, c7, c8 int32
	var fg, fh, fi, aM, c9, da, db, dc, dd, de, fj, fk, fl, h, fm, fn int32
	var ak, al, df, am, dg, dh, di, aN, fo, fp, fq, fr, fs, dj, dk, dl int32
	var ft, fu, fv, C, dm, dn, do, fw, bo, L, an, dp, fx, dq, dr, fy int32
	var fz, fA, aO, ds, dt, fB, fC, fD, fE, bp, du, dv, fF, fG, fH, aP int32
	var dw, dx, dy, dz, dA, t, u, dB, dC, dD, dE, fI, bq, br, bs, N int32
	var O, D, P, Q, R, dF, dG, bt, bu, bv, dH, dI, bw, ao, ap, aq int32
	var ar, as, at, dJ, au, av, aw, ax, ay, az, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, r, v, aQ, dT, dU, aA, aB int32
	var fJ int64
	_, _, _, _, _, _, _ = d1, d7, eW, ft, fv, fA, fE
	bx = 0
	dV = m.G0
	b = dV - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	dW = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	if l3 == bx {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto f
	}
	if aR == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 44194
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 104795
	d5 = m.G13
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aE+104387, b+80)
	a = m.M
f:
	dS = m.G1
	Fn7247(m, dS+44175, 150, dS+2271)
	a = m.M
	aA = b
	aB = 0
i:
	m.G0 = aA + 176
	return aB
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aQ == 0 {
		aA = r
		aB = v
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		aA = r
		aB = v
		goto i
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		aA = r
		aB = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aA = r
	aB = v
	goto i
F:
	if ay == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto n
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	if av == 0 {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	if aw == 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto p
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if au == 0 {
		r = ax
		v = az
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dQ {
		r = ax
		v = az
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dR
	if dR != 0 {
		r = ax
		v = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	r = ax
	v = az
	goto b
g:
	dJ = m.G1
	Fn7247(m, dJ+44175, at, dJ+2271)
	a = m.M
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = 0
	goto F
G:
	bw = 0
	ao = dH
	ap = bw
	aq = bw
	ar = b
	as = bw
	at = dI
	goto g
H:
	dH = 0
	dI = 152
	goto G
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		goto ap
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bG + 1
	c = n
I:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[124])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[125])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if Z == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		aG = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ch + 1
	aG = Z
J:
	ck = 0
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto ar
	}
	cy = aG
	cz = ck
	cA = 0
as:
	T = cy
	U = cz
	V = cA
	W = 0
q:
	a9 = 161
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = U
	y = V
	z = c
	A = W
	B = a9
c:
	if A == 0 {
		K = x
		ah = y
		ai = z
		aj = B
		goto r
	}
	ac = x
	ad = y
	ae = z
	af = A
	ag = B
K:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = ac
	ah = ad
	ai = ae
	aj = ag
r:
	if K == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	X = 0
	if ah != 0 {
		N = X
		O = X
		D = ah
		P = ai
		Q = X
		R = aj
		goto d
	}
	ao = X
	ap = X
	aq = X
	ar = b
	as = ai
	at = aj
	goto g
at:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto au
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bE, d9)
	a = m.M
	if ea == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bF = Fn7249(m, aU)
	a = m.M
	if bF != 0 {
		r = b
		v = bF
		goto b
	}
	goto H
av:
	if F == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
t:
	d2 = m.G5
	if n != d2 {
		goto ao
	}
	bA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[124])))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[125])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aU, d4)
	a = m.M
	if Y == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		r = b
		v = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	r = b
	v = Y
	goto b
D:
	if l2 != 1 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	n = aD
	goto t
E:
	aT = 0
	dX = m.G1
	dY = Fn7289(m, l3, l1+l2<<2, b+144, aT, b+136, l2, aR, dX+44194, aT)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dY < aT {
		goto av
	}
	if l2 != 0 {
		n = F
		goto t
	}
	if F != 0 {
		n = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC + 44194
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC + 104795
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aC+104387, b+112)
	a = m.M
	goto f
am:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto E
L:
	bv = 0
	ao = bv
	ap = bv
	aq = bv
	ar = b
	as = c
	at = 161
	goto g
u:
	ao = bt
	ap = f
	aq = 0
	ar = b
	as = bu
	at = 164
	goto g
d:
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	ao = N
	ap = Q
	aq = O
	ar = b
	as = P
	at = R
	goto g
N:
	cZ = 0
	p = cZ
	q = cZ
ay:
	if cY == 0 {
		goto az
	}
	e7 = m.Env.PyDict_Size(m, g)
	a = m.M
	if cX != e7 {
		goto aA
	}
	e8 = m.Env.PyDict_Next(m, g, b+140, b+144, b+172)
	a = m.M
	if e8 == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c0 {
		bg = bf
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bg = e9
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		t = bg
		u = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t = bg
	u = fa
e:
	if p == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	fI = m.Env.PyObject_SetAttr(m, f, t, u)
	a = m.M
	if fI != -1 {
		p = t
		q = u
		goto ay
	}
	N = u
	O = t
	D = g
	P = c
	Q = f
	R = 165
	goto d
O:
	g = J
	cX = 0
	cY = 0
	goto N
ap:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		dH = 0
		dI = 158
		goto G
	}
	bH = 158
	o = m.Env.PyObject_Dir(m, n)
	a = m.M
	if o != 0 {
		goto aC
	}
	bL = 0
aD:
	bM = 0
	ac = bL
	ad = bM
	ae = bM
	af = w
	ag = bH
	goto K
P:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	i = 0
j:
	if aV != 0 {
		goto aE
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G37
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != eh {
		goto aF
	}
	if bQ <= S {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ei+S<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bR < 1073741824 {
		aY = aW
		bT = bR
		goto R
	}
	aZ = S
	a0 = aW
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ + 1
	d = a0
aG:
	if i == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
aH:
	b4 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	s = m.Env.PyObject_VectorcallMethod(m, eo, b+144, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	a1 = 0
	if s == a1 {
		H = d
		I = a1
		goto l
	}
	ep = m.G12
	if s == ep {
		goto U
	}
	eq = m.G11
	if s == eq {
		goto U
	}
	er = m.G5
	if s != er {
		goto aI
	}
U:
	es = m.G12
	b8 = base.B2i32(s == es)
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if b8 != 0 {
		i = d
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+87)))
	if eu&16 == 0 {
		goto W
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto W
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, n, d)
	a = m.M
	G = ew
aK:
	if G == 0 {
		H = d
		I = a1
		goto l
	}
	ey = m.Env.PyDict_SetItem(m, w, d, G)
	a = m.M
	if ey == 0 {
		goto aL
	}
	H = d
	I = G
l:
	a2 = 158
	a3 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = I
	y = k
	z = a3
	A = w
	B = a2
	goto c
aM:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if bN != 0 {
		k = aF
		aV = bN
		goto P
	}
	ac = o
	ad = aF
	ae = 0
	af = w
	ag = bH
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = m.G37
	if bI == ed {
		goto aN
	}
	ee = m.G32
	if bI != ee {
		goto aO
	}
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ + 1
aP:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	k = o
	aV = bK
	goto P
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aF != 0 {
		goto aM
	}
	bL = o
	goto aD
aQ:
	b0 = 0
	if i == b0 {
		goto aR
	}
	H = i
	I = 0
	goto l
k:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if i == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	c = w
	goto I
aE:
	bU = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bU != 0 {
		d = bU
		goto aG
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto k
	}
	ek = m.G27
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn7304(m, bV, el)
	a = m.M
	if em == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = ej
	a0 = aY
	goto S
aF:
	if bQ <= S {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+16+S<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bS {
		aZ = S
		a0 = aX
		goto S
	}
	aY = aX
	bT = bS
	goto R
aR:
	x = 0
	y = k
	z = b0
	A = w
	B = 158
	goto c
aI:
	b7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aJ
	}
	H = d
	I = s
	goto l
W:
	ex = m.Env.PyObject_GetAttr(m, n, d)
	a = m.M
	G = ex
	goto aK
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		i = d
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		i = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	goto j
aq:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aS
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cj = Fn7249(m, a4)
	a = m.M
	if cj == 0 {
		goto L
	}
	aG = cj
	goto J
aT:
	e4 = m.G1
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+18968)
	a = m.M
	x = 0
	y = l
	z = c
	A = e
	B = 161
	goto c
aU:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
	if ab == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	eT = m.G5
	if c != eT {
		goto aV
	}
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cK + 14935
	eU = m.G4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cK+104551, b)
	a = m.M
	eX = m.G5
	bt = cJ
	bu = eX
	goto u
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aG
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aW:
	l = Fn7238(m, e)
	a = m.M
	if l == 0 {
		T = e
		U = ck
		V = 0
		W = e
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= co {
		goto aX
	}
	a6 = 0
aY:
	eH = m.G8
	if a6 != 0 {
		goto aZ
	}
	j = eH
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr + 1
a1:
	a7 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[128])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	eK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[130])))
	E = Fn7240(m, j, l, eI, eJ, 0, eK)
	a = m.M
	if E != 0 {
		goto a2
	}
	T = j
	U = 0
	V = l
	W = e
	goto q
aX:
	aa = 0
	a5 = l + 16
	cp = co
a3:
	eE = *(*int32)(unsafe.Add(a, uint32(a5)))
	aH = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if aa != 0 {
		goto a4
	}
	aI = aH
ac:
	cq = cp + -1
	if cq != 0 {
		aa = aI
		a5 = a5 + 4
		cp = cq
		goto a3
	}
	a6 = aI
	goto aY
a4:
	eF = m.Env.PyType_IsSubtype(m, aa, aH)
	a = m.M
	if eF != 0 {
		aI = aa
		goto ac
	}
	eG = m.Env.PyType_IsSubtype(m, aH, aa)
	a = m.M
	if eG == 0 {
		goto aT
	}
	aI = aH
	goto ac
aZ:
	j = a6
	goto a0
a2:
	if l == e {
		goto a5
	}
	eL = m.G1
	eM = m.Env.PyDict_SetItemString(m, E, eL+79956, e)
	a = m.M
	if eM < 0 {
		T = j
		U = E
		V = l
		W = e
		goto q
	}
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	cu = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cv = b + 144 | 4
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[131])))
	if a8 != eO {
		goto a6
	}
	cw = 24
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(j+cw)))
	if cx == 0 {
		goto ae
	}
	eR = m.T0[cx].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, cv, -2147483645, 0)
	a = m.M
	f = eR
a8:
	if f != 0 {
		goto aU
	}
	cy = j
	cz = E
	cA = l
	goto as
ae:
	eS = m.Env.PyObject_VectorcallDict(m, j, cv, int32(-2147483645), int32(0))
	a = m.M
	f = eS
	goto a8
a6:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+85)))
	if eP&8 == 0 {
		goto ae
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	cw = eQ
	goto a7
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = m.G10
	eZ = m.G1
	if cL == eY {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[132])))
	e0 = m.G38
	if cL != e0 {
		goto ba
	}
a9:
	cN = m.Env.PyDict_Size(m, c)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto bb
	}
	aL = c
	bd = cN
	be = 1
af:
	if aL != 0 {
		g = aL
		cX = bd
		cY = be
		goto N
	}
	bt = 0
	bu = c
	goto u
ba:
	if cM == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ba = 0
	J = m.Env.PyObject_VectorcallMethod(m, cM, b+144, int32(-2147483647), ba)
	a = m.M
	if J == ba {
		bt = ba
		bu = c
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e1 = m.G32
	if cQ == e1 {
		goto O
	}
	e2 = m.G37
	if cQ == e2 {
		goto O
	}
	bb = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bc = 0
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		aJ = bb
		aK = bc
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	if cS != 0 {
		aJ = bb
		aK = bc
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bb
	aK = bc
A:
	aL = aJ
	bd = aK
	be = 0
	goto af
bb:
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + cP
	aL = c
	bd = cN
	be = cP
	goto af
bc:
	e3 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aJ = e3
	aK = 0
	goto A
B:
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = 164
	goto d
C:
	Fn7228(m, C)
	a = m.M
	Fn7228(m, bq)
	a = m.M
	Fn7228(m, br)
	a = m.M
	Fn7228(m, bs)
	a = m.M
	goto B
ag:
	bq = L
	br = an
	bs = 0
	goto C
m:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+87)))
	if fn&4 == 0 {
		goto bd
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak != 2 {
		goto be
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		t = al
		u = am
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		t = al
		u = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = am
	goto e
ah:
	au = q
	av = f
	aw = p
	ax = b
	ay = c
	az = f
	goto F
aA:
	fj = m.G1
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	m.Env.PyErr_SetString(m, fl, fj+38454)
	a = m.M
	goto B
a:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = de + 1
	goto ah
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G32
	if c2 != fb {
		goto bh
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fc <= bi {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g+16+bi<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c3 < 1073741824 {
		c5 = c3
		bm = bj
		goto aj
	}
	h = bj
	goto m
bi:
	c6 = m.Env.PyIter_Next(m, g)
	a = m.M
	if c6 != 0 {
		h = c6
		goto m
	}
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	if c7 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto a
	}
	fg = m.G27
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = Fn7304(m, c8, fh)
	a = m.M
	if fi == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+88)) = c9
	if aM == c9 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = db
	if db != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(bm))) = c5 + 1
	h = bm
	goto m
bh:
	fd = m.G37
	if c2 != fd {
		goto bi
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe <= bk {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk + 1
	ff = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ff+bk<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= c4 {
		h = bl
		goto m
	}
	c5 = c4
	bm = bl
	goto aj
bd:
	C = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if C != 0 {
		goto bj
	}
	dm = 0
	bq = dm
	br = dm
	bs = h
	goto C
be:
	aN = 164
	if ak < 0 {
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fo = m.G5
	if h == fo {
		fp = m.G1
		fq = m.G13
		fr = *(*int32)(unsafe.Add(a, uint32(fq)))
		m.Env.PyErr_SetString(m, fr, fp+52642)
		a = m.M
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fs = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1 < uint32(ak) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	dk = m.G1
	if ak == 1 {
		goto bl
	}
	dl = 21106
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk + dl
	ft = m.Env.PyErr_Format(m, dj, dk+41674, b+48)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fu = m.G1
	fv = m.Env.PyErr_Format(m, dj, fu+104471, b+64)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bl:
	dl = 104795
	goto bm
bj:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	fw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	L = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if L != 0 {
		goto bn
	}
	dp = 0
bo:
	fx = Fn7305(m)
	a = m.M
	if fx != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	if L != 0 {
		goto bq
	}
	dr = 21106
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq + dr
	fy = m.G26
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, dq+41674, b+16)
	a = m.M
bp:
	bq = L
	br = 0
	bs = 0
	goto C
bs:
	aO = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aO == 0 {
		goto bt
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fB = m.G1
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+104471, b+32)
	a = m.M
	goto ag
bn:
	an = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if an != 0 {
		goto bs
	}
	dp = 1
	goto bo
bq:
	dr = 104795
	goto br
bt:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if du == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto h
	}
	fF = m.G27
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = Fn7304(m, dv, fG)
	a = m.M
	if fH == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = dw
	if aP == dw {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dx {
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dy
	if dy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
h:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		t = L
		u = an
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		t = L
		u = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = L
	u = an
	goto e
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iT, b, bm, iU, cj, ck, db, iV, iW, dc, iX, dd, iY, de, df, iZ int32
	var aM, dg, dh, di, I, aq, Q, cl, cm, i0, i1, i2, i3, bn, i4, i5 int32
	var i6, bo, i7, i8, i9, dj, c, i, dk, dl, dm, dn, j, do, ja, dp int32
	var jb, dq, jc, jd, z, bp, bq, je, dr, jf, jg, jh, ds, ji, jj, dt int32
	var jk, du, dv, dw, dx, ar, dy, dz, jl, jm, cn, co, dA, dB, jn, br int32
	var bs, a0, cp, cq, ac, dC, dD, dE, dF, ad, jo, jp, jq, dG, d, e int32
	var f, g, h, jr, C, dH, dI, k, dJ, dK, ae, js, cr, as, jt, dL int32
	var cs, dM, ct, dN, ju, at, E, F, dO, dP, jv, bt, jw, a1, dQ, dR int32
	var jx, jy, jz, jA, jB, jC, dS, dT, jD, jE, jF, jG, jH, dU, dV, dW int32
	var jI, cu, jJ, a2, dX, dY, jK, jL, jM, dZ, au, d0, d1, d2, d3, jN int32
	var jO, aN, L, d4, d5, d6, jP, d7, jQ, d8, jR, jS, V, jT, d9, jU int32
	var ea, jV, jW, w, eb, ec, jX, jY, jZ, j0, ed, af, cv, ee, j1, j2 int32
	var j3, j4, j5, j6, ef, j7, j8, j9, ka, eg, av, eh, kb, ei, kc, ej int32
	var kd, ke, J, a3, cw, R, kf, kg, ek, kh, el, em, A, ki, en, kj int32
	var eo, kk, kl, W, bu, km, ep, kn, eq, ko, kp, K, er, es, kq, a4 int32
	var kr, ks, cx, kt, ku, kv, X, kw, kx, ky, kz, kA, cy, et, eu, kB int32
	var a5, ev, ew, ex, kC, kD, kE, kF, aO, ey, ez, eA, Y, kG, kH, bv int32
	var cz, eB, eC, eD, eE, eF, aP, eG, eH, kI, a6, eI, kJ, bw, eJ, eK int32
	var cA, eL, eM, eN, eO, x, eP, kK, kL, eQ, eR, cB, eS, kM, cC, cD int32
	var eT, kN, eU, cE, eV, eW, a7, kO, kP, kQ, kR, cF, eX, eY, kS, kT int32
	var kU, bx, eZ, cG, e0, cH, e1, cI, e2, e3, G, e4, e5, e6, kV, kW int32
	var by, aw, e7, kX, e8, kY, kZ, k0, e9, fa, S, fb, fc, aQ, fd, fe int32
	var ff, aR, fg, fh, fi, fj, fk, fl, fm, fn, fo, k1, a8, fp, fq, k2 int32
	var a9, fr, fs, ft, fu, k3, fv, k4, fw, k5, k6, bz, fx, k7, cJ, fy int32
	var fz, k8, fA, k9, fB, la, lb, N, fC, lc, ld, le, lf, fD, fE, fF int32
	var fG, fH, lg, fI, lh, fJ, li, lj, T, fK, fL, bA, fM, lk, ll, fN int32
	var fO, lm, ln, fP, lo, fQ, lp, lq, O, fR, lr, ls, lt, lu, fS, fT int32
	var fU, fV, fW, fX, bB, fY, lv, lw, H, cK, cL, fZ, f0, lx, ly, lz int32
	var lA, lB, ba, cM, bC, bD, f1, f2, D, bE, f3, f4, f5, f6, f7, bF int32
	var f8, f9, bG, ga, gb, ag, cN, gc, aS, gd, aT, ge, Z, y, gf, lC int32
	var bH, lD, bb, gg, gh, lE, lF, lG, lH, lI, lJ, gi, gj, lK, lL, lM int32
	var lN, lO, B, cO, lP, lQ, lR, lS, gk, lT, cP, gl, cQ, gm, lU, gn int32
	var cR, gp, lV, cS, cT, gq, lW, gr, cU, aU, lX, lY, lZ, bI, cV, gs int32
	var cW, gt, l4, gu, cX, gv, l5, gw, bc, cY, l6, ah, gx, gy, l7, l8 int32
	var bJ, gz, gA, gB, gC, gD, gE, cZ, gF, P, gG, gH, l9, c0, ma, bd int32
	var gI, gJ, mb, mc, md, gK, aa, me, gL, mf, gM, mg, mh, U, gN, gO int32
	var mi, gP, mj, gQ, mk, ml, aV, mm, mn, c1, c2, gR, gS, gT, gU, be int32
	var aW, gV, gW, mo, mp, bK, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, c3, g8, g9, c4, ha, hb, hc, bL, hd, he, hf, bM, hg, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, aX, aY, bf, bN, hr, hs, ht, hu int32
	var hv, ab, c5, mq, hw, hx, c6, hy, bg, hz, c7, hA, bh, bi, hB, hC int32
	var hD, hE, bO, hF, hG, hH, hI, hJ, hK, aZ, bP, bQ, mr, ms, bR, hL int32
	var hM, hN, hO, hP, hQ, c8, bj, hR, bS, hS, hT, hU, hV, hW, hX, hY int32
	var ai, aj, ak, al, am, an, ao, ap, hZ, h0, ax, ay, az, aA, aB, bk int32
	var l, n, o, p, v, q, r, s, t, u, bT, h1, h2, bU, h3, h4 int32
	var bV, h5, h6, h7, c9, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, h8 int32
	var h9, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, b6, it, iu int32
	var b7, iv, iw, b8, ix, iy, b9, iz, iA, ca, iB, iC, cb, iD, iE, cc int32
	var iF, mt, mu, mv, mw, mx, cd, iG, iH, ce, iI, iJ, cf, iK, iL, cg int32
	var iM, iN, ch, iO, iP, ci, iQ, iR, iS, bl int32
	var da, my, mz, mA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = i3, i6, i9, jh, jC, jH, kR, kU, lB, lJ, lO, l8, ms, mx
	iT = m.G0
	b = iT - 288
	m.G0 = b
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	bm = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iU
	my = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mA
	if l3 == 0 {
		goto aC
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto h
	}
	if cj == 0 {
		goto aC
	}
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn + 68209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn + 104795
	i4 = m.G13
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, bn+104387, b+16)
	a = m.M
m:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ce == 0 {
		goto u
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iI {
		goto u
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iJ
	if iJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cf == 0 {
		goto v
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iK {
		goto v
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iL
	if iL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cg == 0 {
		goto w
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iM {
		goto w
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iN
	if iN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ch == 0 {
		goto x
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iO {
		goto x
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iP
	if iP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ci == 0 {
		goto y
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		goto y
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
y:
	iS = m.G1
	Fn9234(m, iS+68190, 601, iS+2736)
	a = m.M
	bl = 0
n:
	m.G0 = b + 288
	return bl
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cd == 0 {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto m
o:
	iF = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(cc)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF + 68209
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mu
	mv = m.G13
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, iF+91793, b+80)
	a = m.M
	goto h
p:
	if aG == 0 {
		goto z
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ia {
		goto z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ib
	if ib != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	if aH == 0 {
		goto A
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ic {
		goto A
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = id
	if id != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aI == 0 {
		goto B
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ie {
		goto B
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ig
	if ig != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aD == 0 {
		goto C
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ih {
		goto C
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ii
	if ii != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	if aC == 0 {
		goto D
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ij {
		goto D
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ik
	if ik != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aF == 0 {
		goto E
	}
	il = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < il {
		goto E
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = im
	if im != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	if aL == 0 {
		goto F
	}
	in = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < in {
		goto F
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = io
	if io != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	if aK == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if aJ == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b6 == 0 {
		goto I
	}
	it = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < it {
		goto I
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iu
	if iu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b7 == 0 {
		goto J
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iv {
		goto J
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iw
	if iw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b8 == 0 {
		goto K
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ix {
		goto K
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iy
	if iy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b9 == 0 {
		goto L
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iz {
		goto L
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iA
	if iA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ca == 0 {
		goto M
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iB {
		goto M
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iC
	if iC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cb == 0 {
		bl = aE
		goto n
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iD {
		bl = aE
		goto n
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iE
	if iE != 0 {
		bl = aE
		goto n
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bl = aE
	goto n
aE:
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h8 {
		aC = bW
		aD = bX
		aE = bY
		aF = bZ
		aG = b0
		aH = b1
		aI = b2
		aJ = b3
		aK = b4
		aL = b5
		goto p
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h9
	if h9 != 0 {
		aC = bW
		aD = bX
		aE = bY
		aF = bZ
		aG = b0
		aH = b1
		aI = b2
		aJ = b3
		aK = b4
		aL = b5
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aC = bW
	aD = bX
	aE = bY
	aF = bZ
	aG = b0
	aH = b1
	aI = b2
	aJ = b3
	aK = b4
	aL = b5
	goto p
a:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bT == 0 {
		goto N
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h1 {
		goto N
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h2
	if h2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bU == 0 {
		goto O
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h3 {
		goto O
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h4
	if h4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
O:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bV == 0 {
		goto P
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h5 {
		goto P
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h6
	if h6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
P:
	h7 = m.G1
	Fn9234(m, h7+68190, v, h7+2736)
	a = m.M
	c9 = 0
	if Q == c9 {
		aC = l
		aD = n
		aE = c9
		aF = o
		aG = p
		aH = q
		aI = r
		aJ = s
		aK = t
		aL = u
		goto p
	}
	bW = l
	bX = n
	bY = c9
	bZ = o
	b0 = p
	b1 = q
	b2 = r
	b3 = s
	b4 = t
	b5 = u
	goto aE
d:
	bk = 0
	l = bk
	n = ax
	o = bk
	p = ay
	v = az
	q = aA
	r = aB
	s = bk
	t = bk
	u = bk
	goto a
bF:
	dj = 0
	c = m.Env.PyList_New(m, dj)
	a = m.M
	if c != 0 {
		goto bG
	}
	dk = 0
	dl = 617
bH:
	dm = 0
	ax = dm
	ay = dk
	az = dl
	aA = dm
	aB = dj
	goto d
bI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo + 68209
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo + 104795
	i7 = m.G13
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, bo+104387, b+48)
	a = m.M
	goto h
aC:
	if l2 != 1 {
		goto bE
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 68209
	i0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i0
	i1 = m.G13
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, cm+91793, b)
	a = m.M
	goto h
aD:
	iV = m.G1
	iW = Fn9374(m, l3, l1+l2<<2, b+224, b+192, l2, cj, iV+68209)
	a = m.M
	if iW < 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dc != 0 {
		df = dc
		goto bJ
	}
	iX = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < dd {
		goto bK
	}
	iY = m.G5
	*(*int32)(unsafe.Add(a, uint32(iY))) = dd + 1
bK:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = de
	df = de
bJ:
	if l2 != 0 {
		goto bL
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if iZ == 0 {
		goto bI
	}
bL:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aM != 0 {
		goto bM
	}
	cc = b + 224 | 4
	goto o
bD:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < db {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = db + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	goto aD
bM:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dg == 0 {
		cc = b + 224 | 8
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dh == 0 {
		cc = b + 224 | 12
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if di == 0 {
		cc = b + 240
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aq
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto bF
	}
	cl = 0
	ax = cl
	ay = aq
	az = 616
	aA = cl
	aB = cl
	goto d
bO:
	dn = 0
	j = m.Env.PySet_New(m, dn)
	a = m.M
	if j != 0 {
		goto bP
	}
	ax = dn
	ay = c
	az = 619
	aA = i
	aB = 0
	goto d
bG:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bO
	}
	dk = c
	dl = 618
	goto bH
bP:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = do
	ja = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[138])))
	jb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dq == do {
		goto bQ
	}
	jc = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, I, dp)
	a = m.M
	z = jc
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = z
	bp = 620
	bq = 0
	if z == bq {
		ax = bq
		ay = c
		az = bp
		aA = i
		aB = j
		goto d
	}
	je = m.G5
	if z != je {
		goto bS
	}
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr + 14935
	jf = m.G4
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, dr+104551, b+96)
	a = m.M
	ax = bq
	ay = c
	az = bp
	aA = i
	aB = j
	goto d
bQ:
	jd = m.Env.PyObject_GetAttr(m, I, dp)
	a = m.M
	z = jd
	goto bR
bS:
	ds = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ji = m.G10
	jj = m.G1
	if ds == ji {
		goto bT
	}
	dt = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[139])))
	jk = m.G38
	if ds != jk {
		goto bU
	}
bT:
	du = m.Env.PyDict_Size(m, z)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	if dv <= 1073741823 {
		goto bV
	}
	a0 = z
	cp = du
	cq = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a0
	if a0 == 0 {
		ax = bq
		ay = c
		az = bp
		aA = i
		aB = j
		goto d
	}
	ac = a0
	dC = cp
	dD = cq
bW:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto aG
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad
	jo = m.G5
	jp = m.G11
	jq = m.G12
	dG = base.B2i32(aM == jq)
	d = ad
	e = ad
	f = ad
	g = ad
	h = ad
e:
	jr = Fn9392(m, ac, dC, b+284, b+276, b+280, dD)
	a = m.M
	switch jr + 1 {
	case 0:
		ai = d
		aj = e
		ak = ac
		al = f
		am = 620
		an = ad
		ao = g
		ap = h
		goto i
	case 1:
		goto bX
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if e == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d == 0 {
		goto R
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	cr = js
bY:
	as = *(*int32)(unsafe.Add(a, uint32(cr)))
	if as == 0 {
		goto bZ
	}
	jt = m.G5
	if as != jt {
		goto b0
	}
bZ:
	dL = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if dL != 0 {
		cr = dL
		goto bY
	}
	cs = 0
	at = cs
	E = cs
	F = cs
b1:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dO
	dP = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[140])))
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[141])))
	jw = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, bt, jw)
	a = m.M
	if a1 == dO {
		goto b2
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		Y = a1
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
	Y = a1
aH:
	kG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kH = m.G22
	if kG == kH {
		goto b3
	}
	eF = 0
	aP = Y
	eG = -2147483647
	eH = b + 224 | 4
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eF
	kI = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a6
	if a6 == 0 {
		ba = aP
		goto S
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eI + 1
b5:
	kJ = m.Env.PyObject_Vectorcall(m, aP, eH, eG, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = kJ
	bw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bw == 0 {
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	x = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if x != 0 {
		goto b6
	}
	ba = 0
S:
	cM = 0
	if ba == cM {
		D = cM
		goto c
	}
	bC = ba
	bD = cM
b7:
	f1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f1 {
		D = bD
		goto c
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f2
	if f2 != 0 {
		D = bD
		goto c
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	D = bD
c:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bE == 0 {
		goto U
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f3 {
		goto U
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f4
	if f4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
U:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f5
	if D == f5 {
		goto V
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f6 {
		goto V
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f7
	if f7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bF == 0 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f8 {
		goto W
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f9
	if f9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
W:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bG == 0 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ga {
		goto X
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gb
	if gb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
X:
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ag
	if ag != 0 {
		goto b8
	}
	gc = 0
	Z = gc
	y = gc
Y:
	gf = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[140])))
	bH = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[143])))
	lD = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lC, bH, lD)
	a = m.M
	if bb == 0 {
		goto b9
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gg {
		B = bb
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg + 1
	B = bb
aK:
	cO = 1
	if y == B {
		ah = cO
		goto f
	}
	lP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto Z
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if lR&64 == 0 {
		goto Z
	}
	lS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < gk {
		goto aL
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if lT&64 == 0 {
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if cP == 0 {
		goto ca
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if 1 <= gl {
		goto cb
	}
	ah = 0
f:
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		goto aM
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	if ag == 0 {
		goto aN
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if l7 == Z {
		goto aN
	}
	l8 = m.Env.PyException_SetTraceback(m, ag, Z)
	a = m.M
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = ag
	if bJ == 0 {
		goto aa
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gz {
		goto aa
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gA
	if gA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	if Z == 0 {
		goto ac
	}
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto ac
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gE
	if gE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cZ
	if ah != 0 {
		goto cc
	}
	bj = 622
q:
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = at
	if bS == 0 {
		goto ad
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hS {
		goto ad
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hT
	if hT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ad:
	if E == 0 {
		goto ae
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hU {
		goto ae
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hV
	if hV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	hW = 0
	if F == hW {
		goto af
	}
	hX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hX {
		goto af
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hY
	if hY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	ai = k
	aj = C
	ak = ac
	al = f
	am = bj
	an = hW
	ao = g
	ap = h
i:
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hZ {
		l = ai
		n = aj
		o = al
		p = c
		v = am
		q = i
		r = j
		s = an
		t = ao
		u = ap
		goto a
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h0
	if h0 != 0 {
		l = ai
		n = aj
		o = al
		p = c
		v = am
		q = i
		r = j
		s = an
		t = ao
		u = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	l = ai
	n = aj
	o = al
	p = c
	v = am
	q = i
	r = j
	s = an
	t = ao
	u = ap
	goto a
aO:
	ac = ar
	dC = 0
	dD = dx
	goto bW
bU:
	if dt == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
	dx = 0
	ar = m.Env.PyObject_VectorcallMethod(m, dt, b+224, int32(-2147483647), dx)
	a = m.M
	if ar != 0 {
		goto ce
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dy
	ax = dy
	ay = c
	az = bp
	aA = i
	aB = j
	goto d
bV:
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv + dw
	a0 = z
	cp = du
	cq = dw
	goto aF
r:
	a0 = br
	cp = bs
	cq = 0
	goto aF
cd:
	jn = m.Env.PyObject_GetIter(m, z)
	a = m.M
	br = jn
	bs = 0
	goto r
ce:
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jl = m.G32
	if dz == jl {
		goto aO
	}
	jm = m.G37
	if dz == jm {
		goto aO
	}
	cn = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	co = 0
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dA {
		br = cn
		bs = co
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dB
	if dB != 0 {
		br = cn
		bs = co
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	br = cn
	bs = co
	goto r
ag:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	if aY == bN {
		goto ah
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hr {
		goto ah
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hs
	if hs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	if aX == 0 {
		goto ai
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ht {
		goto ai
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hu
	if hu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	hv = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(hv)))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = c5
	if ab == c5 {
		goto cf
	}
	mq = m.G5
	if ab != mq {
		goto cg
	}
cf:
	if ab == 0 {
		goto aj
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	hA = 0
	bh = hA
	bi = hA
	hB = c5
ch:
	Fn9417(m, bf, b+268, b+264, b+260)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hC {
		goto aP
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hD
	if hD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	hE = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hB
	if bO == 0 {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hF {
		goto ak
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG
	if hG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ak:
	if bi == 0 {
		goto al
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hH {
		goto al
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hI
	if hI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	if bh == 0 {
		goto am
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hJ {
		goto am
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hK
	if hK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bQ == 0 {
		goto aQ
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if mr == aZ {
		goto aQ
	}
	ms = m.Env.PyException_SetTraceback(m, bQ, aZ)
	a = m.M
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = bQ
	if bR == 0 {
		goto an
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hL {
		goto an
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hM
	if hM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
an:
	if bP == 0 {
		goto ao
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hN {
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hO
	if hO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ao:
	if aZ == 0 {
		goto ap
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hP {
		goto ap
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hQ
	if hQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ap:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c8
	bj = 631
	goto q
aR:
	aX = 0
	aY = hq
	goto ag
aS:
	hq = 0
	goto aR
aT:
	d = k
	e = C
	f = hn
	g = ho
	h = hp
	goto e
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		goto aU
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dV
	if dV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	dW = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[140])))
	cu = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[144])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jI, cu, jJ)
	a = m.M
	if a2 == 0 {
		goto ci
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dX {
		au = a2
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dX + 1
	au = a2
aV:
	d0 = 0
	d1 = m.Env.PyDict_Contains(m, Q, au)
	a = m.M
	if d0 <= d1 {
		goto cj
	}
	ai = d
	aj = e
	ak = au
	al = f
	am = 643
	an = d0
	ao = g
	ap = h
	goto i
b0:
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dM + 1
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dN + 1
cl:
	ju = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	at = as
	E = ct
	F = ju
	goto b1
b2:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto aW
	}
	jx = m.G17
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, dR, jy)
	a = m.M
	if jz != 0 {
		goto cm
	}
	D = 0
	goto c
aW:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[145])))
	jC = m.Env.PyObject_GetOptionalAttr(m, jB, bt, b+224)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dS != 0 {
		Y = dS
		goto aH
	}
	dT = 0
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD != 0 {
		D = dT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	jE = m.G1
	jF = m.G14
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+56908, b+128)
	a = m.M
	D = dT
	goto c
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
aX:
	l = d
	n = e
	o = f
	p = c
	v = 643
	q = i
	r = j
	s = 0
	t = g
	u = h
	goto a
ci:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cn
	}
	jK = m.G17
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, dY, jL)
	a = m.M
	if jM == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dZ = Fn9237(m, cu)
	a = m.M
	if dZ == 0 {
		goto aX
	}
	au = dZ
	goto aV
cj:
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto aY
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d3
	if d3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	if d1 != 1 {
		goto co
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[144])))
	aN = Fn9222(m, jO)
	a = m.M
	if aN != 0 {
		goto cp
	}
	l = d
	n = e
	o = f
	p = c
	v = 644
	q = i
	r = j
	s = 0
	t = g
	u = h
	goto a
j:
	ki = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[146])))
	kj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eo == 0 {
		goto cq
	}
	kk = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, I, en)
	a = m.M
	W = kk
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	bu = 650
	if W == 0 {
		l = d
		n = e
		o = f
		p = c
		v = bu
		q = i
		r = j
		s = A
		t = g
		u = h
		goto a
	}
	km = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[147])))
	kn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if eq == 0 {
		goto cs
	}
	ko = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, W, ep)
	a = m.M
	K = ko
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = K
	if K == 0 {
		l = d
		n = e
		o = f
		p = c
		v = bu
		q = i
		r = j
		s = A
		t = g
		u = h
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < er {
		goto aZ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = es
	if es != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	kq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[148])))
	kr = m.G5
	if a4 != kr {
		goto cu
	}
	ks = m.G5
	if K != ks {
		goto s
	}
	a5 = 1
t:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto a0
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ex
	if a5 == ex {
		goto a1
	}
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[149])))
	kE = m.G11
	kF = m.Env.PyObject_SetItem(m, A, kD, kE)
	a = m.M
	if 0 <= kF {
		goto a1
	}
	l = d
	n = e
	o = f
	p = c
	v = 651
	q = i
	r = j
	s = A
	t = g
	u = h
	goto a
a2:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if eg != 0 {
		goto cv
	}
	if 1073741823 < av {
		goto a3
	}
	eh = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a3:
	kb = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[150])))
	kc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if ej == 0 {
		goto cw
	}
	kd = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, I, ei)
	a = m.M
	J = kd
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = J
	if J != 0 {
		goto cy
	}
	l = d
	n = e
	o = f
	p = c
	v = 645
	q = i
	r = j
	s = L
	t = g
	u = h
	goto a
co:
	af = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = af
	cv = 647
	if af != 0 {
		goto cz
	}
	l = d
	n = e
	o = f
	p = c
	v = cv
	q = i
	r = j
	s = 0
	t = g
	u = h
	goto a
cp:
	L = Fn9223(m, Q, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = L
	if L == 0 {
		ai = d
		aj = e
		ak = aN
		al = f
		am = 644
		an = 0
		ao = g
		ap = h
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto a4
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d5
	if d5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a4:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d6
	jP = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[146])))
	jQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if d8 == d6 {
		goto cA
	}
	jR = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, I, d7)
	a = m.M
	V = jR
cB:
	if V != 0 {
		goto cC
	}
	l = d
	n = e
	o = f
	p = c
	v = 645
	q = i
	r = j
	s = L
	t = g
	u = h
	goto a
cA:
	jS = m.Env.PyObject_GetAttr(m, I, d7)
	a = m.M
	V = jS
	goto cB
cC:
	jT = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[151])))
	jU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if ea == 0 {
		goto cD
	}
	jV = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, V, d9)
	a = m.M
	w = jV
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w
	if w != 0 {
		goto cF
	}
	ai = d
	aj = e
	ak = V
	al = f
	am = 645
	an = L
	ao = g
	ap = h
	goto i
cD:
	jW = m.Env.PyObject_GetAttr(m, V, d9)
	a = m.M
	w = jW
	goto cE
cF:
	eb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eb {
		goto a5
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ec
	if ec != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a5:
	jX = m.G12
	if w == jX {
		goto a6
	}
	jY = m.G11
	if w == jY {
		goto a6
	}
	jZ = m.G5
	if w != jZ {
		goto cG
	}
a6:
	j0 = m.G12
	eg = base.B2i32(w == j0)
	goto a2
cG:
	ed = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ed {
		eg = ed
		goto a2
	}
	l = d
	n = e
	o = f
	p = c
	v = 645
	q = i
	r = j
	s = L
	t = g
	u = h
	goto a
cz:
	ee = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[152])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[153])))
	j3 = m.Env.PyDict_SetItem(m, af, j1, j2)
	a = m.M
	if !(0 <= j3) {
		l = d
		n = e
		o = f
		p = c
		v = cv
		q = i
		r = j
		s = 0
		t = g
		u = h
		goto a
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[154])))
	j6 = m.Env.PyDict_SetItem(m, af, j5, Q)
	a = m.M
	if !(0 <= j6) {
		l = d
		n = e
		o = f
		p = c
		v = cv
		q = i
		r = j
		s = 0
		t = g
		u = h
		goto a
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j7 == ef {
		A = af
		goto j
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[155])))
	ka = m.Env.PyObject_SetItem(m, af, j9, c)
	a = m.M
	if 0 <= ka {
		A = af
		goto j
	}
	l = d
	n = e
	o = f
	p = c
	v = 649
	q = i
	r = j
	s = af
	t = g
	u = h
	goto a
g:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[151])))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ek
	kh = m.Env.PyObject_SetItem(m, L, kg, R)
	a = m.M
	if ek <= kh {
		goto cH
	}
	l = d
	n = e
	o = f
	p = c
	v = 645
	q = i
	r = j
	s = L
	t = g
	u = h
	goto a
a7:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	R = cw
	goto g
cy:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a3 < 1073741824 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = J
	R = J
	goto g
cv:
	if av < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = w
	R = w
	goto g
cw:
	ke = m.Env.PyObject_GetAttr(m, I, ei)
	a = m.M
	J = ke
	goto cx
cJ:
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = w
	if av == 1073741823 {
		R = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av == 0 {
		cw = w
		goto a7
	}
	R = w
	goto g
cI:
	*(*int32)(unsafe.Add(a, uint32(J))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = J
	if a3 == 1073741823 {
		R = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		R = J
		goto g
	}
	cw = J
	goto a7
cH:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		A = L
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		A = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = L
	goto j
cq:
	kl = m.Env.PyObject_GetAttr(m, I, en)
	a = m.M
	W = kl
	goto cr
cs:
	kp = m.Env.PyObject_GetAttr(m, W, ep)
	a = m.M
	K = kp
	goto ct
cK:
	kB = m.Env.PyUnicode_Equal(m, K, a4)
	a = m.M
	a5 = base.B2i32(kB != 0)
	goto t
s:
	X = m.Env.PyObject_RichCompare(m, K, a4, int32(2))
	a = m.M
	if X == 0 {
		l = d
		n = e
		o = f
		p = c
		v = bu
		q = i
		r = j
		s = A
		t = g
		u = h
		goto a
	}
	kw = m.G12
	if X == kw {
		goto a8
	}
	kx = m.G11
	if X == kx {
		goto a8
	}
	ky = m.G5
	if X != ky {
		goto cL
	}
a8:
	kz = m.G12
	cy = base.B2i32(X == kz)
cM:
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto a9
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	if cy < 0 {
		l = d
		n = e
		o = f
		p = c
		v = bu
		q = i
		r = j
		s = A
		t = g
		u = h
		goto a
	}
	a5 = cy
	goto t
cu:
	cx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kt = m.G23
	if cx == kt {
		goto s
	}
	ku = m.G24
	if cx != ku {
		goto cN
	}
	if K != a4 {
		goto s
	}
	a5 = 1
	goto t
cN:
	kv = m.G25
	if cx != kv {
		goto s
	}
	if K != a4 {
		goto cK
	}
	a5 = 1
	goto t
cL:
	kA = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	cy = kA
	goto cM
a1:
	aO = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aO
	if aO == 0 {
		l = d
		n = e
		o = f
		p = c
		v = 652
		q = i
		r = j
		s = A
		t = g
		u = h
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ey + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = A
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ez + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eA + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	bW = d
	bX = e
	bY = aO
	bZ = f
	b0 = c
	b1 = i
	b2 = j
	b3 = A
	b4 = g
	b5 = h
	goto aE
b3:
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bv
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eB + 1
cR:
	eC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
cS:
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto ba
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	eF = bv
	aP = cz
	eG = 2
	eH = b + 224
	goto b4
b6:
	eP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kK = m.G32
	if eP == kK {
		goto cT
	}
	kL = m.G37
	if eP != kL {
		goto cU
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if eQ != 3 {
		a7 = eQ
		goto bb
	}
	eR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eS {
		cC = eR
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eS + 1
	kM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = kM
cV:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eT {
		eU = cC
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eT + 1
	kN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eU = kN
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eV {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eV + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	cI = cB
bc:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto bd
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	S = cI
aq:
	if f == 0 {
		goto ar
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto ar
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if h == 0 {
		goto as
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto as
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ff
	aR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if g == ff {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fi
	if E == fi {
		goto au
	}
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto au
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	if at == 0 {
		goto av
	}
	fl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if F == 0 {
		goto aw
	}
	fn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fn {
		goto aw
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fo
	if fo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	k1 = m.G1
	a8 = Fn9382(m, k1+879296, i, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a8
	if a8 != 0 {
		goto cY
	}
	H = 633
b:
	ai = k
	aj = C
	ak = ac
	al = S
	am = H
	an = 0
	ao = aR
	ap = aQ
	goto i
ax:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fZ {
		goto be
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	if f0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	lx = Fn9383(m)
	a = m.M
	if lx != 0 {
		ba = aw
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	ly = m.G1
	lz = m.G26
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+41674, b+176)
	a = m.M
	ba = aw
	goto S
cU:
	G = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if G != 0 {
		goto cZ
	}
	D = 0
	goto c
c0:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eZ {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eZ + 1
c1:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cG
	e0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = e0 + 1
c2:
	cH = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cH
	e1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < e1 {
		cI = bx
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = e1 + 1
	cI = bx
	goto bc
bb:
	if a7 < 4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	kO = m.G1
	kP = m.G26
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+104471, b+144)
	a = m.M
	D = 0
	goto c
cT:
	eW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if eW == 3 {
		goto c0
	}
	a7 = eW
	goto bb
c3:
	cF = 0
	if a7 < cF {
		D = cF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	eX = m.G1
	if a7 == 1 {
		goto c4
	}
	eY = 21106
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX + eY
	kS = m.G26
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eX+41674, b+160)
	a = m.M
	D = cF
	goto c
c4:
	eY = 104795
	goto c5
cZ:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto bf
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e5
	if e5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e6
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(kW)+112))
	aw = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aw == 0 {
		cK = e6
		cL = kV + 21106
		goto ax
	}
	e7 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e7
	kX = m.G1
	if e7 == 0 {
		cK = 1
		cL = kX + 104795
		goto ax
	}
	e8 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e8
	kY = m.G1
	if e8 == 0 {
		cK = 2
		cL = kY + 21106
		goto ax
	}
	kZ = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	k0 = Fn9381(m, kZ, 3)
	a = m.M
	if k0 < 0 {
		bC = aw
		bD = G
		goto b7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e9 {
		S = aw
		goto aq
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fa
	if fa != 0 {
		S = aw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	S = aw
	goto aq
cY:
	fp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fp {
		goto bg
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fq
	if fq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bg:
	k2 = m.G1
	a9 = Fn9382(m, k2+879316, j, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a9
	if a9 == 0 {
		H = 634
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		goto bh
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fs
	if fs != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	if dG|(base.B2i32(aM == jp)|base.B2i32(aM == jo)) != 0 {
		fu = dG
		goto bi
	}
	ft = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if 0 <= ft {
		fu = ft
		goto bi
	}
	H = 635
	goto b
bi:
	if fu == 0 {
		goto c6
	}
	k3 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[156])))
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if fw == 0 {
		goto c7
	}
	k5 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, k, fv)
	a = m.M
	bz = k5
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bz
	fx = 636
	if bz == 0 {
		H = fx
		goto b
	}
	k7 = m.Env.PyDict_SetItem(m, Q, bz, S)
	a = m.M
	if k7 < 0 {
		H = fx
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fy {
		goto bj
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fz
	if fz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bj:
	k8 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[155])))
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fB == 0 {
		goto c9
	}
	la = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, k, fA)
	a = m.M
	N = la
da:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
	fC = 637
	if N == 0 {
		H = fC
		goto b
	}
	lc = m.G12
	if N == lc {
		goto bk
	}
	ld = m.G11
	if N == ld {
		goto bk
	}
	le = m.G5
	if N != le {
		goto db
	}
bk:
	lf = m.G12
	fE = base.B2i32(N == lf)
dc:
	fF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fF {
		goto bl
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fG
	if fG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bl:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fH
	if fE == fH {
		d = k
		e = C
		f = S
		g = aR
		h = aQ
		goto e
	}
	lg = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[156])))
	lh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fJ == 0 {
		goto dd
	}
	li = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, k, fI)
	a = m.M
	T = li
de:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = T
	fK = 638
	if T == 0 {
		H = fK
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fL <= bA {
		goto bm
	}
	if bA <= fL>>1 {
		goto bm
	}
	fM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fM {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fM + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	lk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+bA<<2))) = T
dg:
	fN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fN {
		goto bn
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fO
	if fO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
dh:
	hn = S
	ho = aR
	hp = aQ
	goto aT
c6:
	lm = m.Env.PyDict_SetItem(m, Q, C, S)
	a = m.M
	if 0 <= lm {
		goto di
	}
	H = 640
	goto b
c7:
	k6 = m.Env.PyObject_GetAttr(m, k, fv)
	a = m.M
	bz = k6
	goto c8
c9:
	lb = m.Env.PyObject_GetAttr(m, k, fA)
	a = m.M
	N = lb
	goto da
db:
	fD = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fD < 0 {
		H = fC
		goto b
	}
	fE = fD
	goto dc
dd:
	lj = m.Env.PyObject_GetAttr(m, k, fI)
	a = m.M
	T = lj
	goto de
bm:
	ll = m.Env.PyList_Append(m, c, T)
	a = m.M
	if ll == -1 {
		H = fK
		goto b
	}
	goto dg
di:
	ln = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[155])))
	lo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if fQ == 0 {
		goto dj
	}
	lp = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, k, fP)
	a = m.M
	O = lp
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
	fR = 641
	if O == 0 {
		H = fR
		goto b
	}
	lr = m.G12
	if O == lr {
		goto bo
	}
	ls = m.G11
	if O == ls {
		goto bo
	}
	lt = m.G5
	if O != lt {
		goto dl
	}
bo:
	lu = m.G12
	fT = base.B2i32(O == lu)
dm:
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto bp
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bp:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fW
	if fT == fW {
		d = k
		e = C
		f = S
		g = aR
		h = aQ
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fX <= bB {
		goto bq
	}
	if bB <= fX>>1 {
		goto bq
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fY + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB + 1
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lv+bB<<2))) = C
	goto dh
dj:
	lq = m.Env.PyObject_GetAttr(m, k, fP)
	a = m.M
	O = lq
	goto dk
dl:
	fS = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fS < 0 {
		H = fR
		goto b
	}
	fT = fS
	goto dm
bq:
	lw = m.Env.PyList_Append(m, c, C)
	a = m.M
	if lw != -1 {
		d = k
		e = C
		f = S
		g = aR
		h = aQ
		goto e
	}
	H = 642
	goto b
b8:
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aS
	gd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gd {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gd + 1
do:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aT
	if aT == 0 {
		Z = 0
		y = aS
		goto Y
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ge {
		Z = aT
		y = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ge + 1
	Z = aT
	y = aS
	goto Y
b9:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto br
	}
	lE = m.G17
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.Env.PyErr_GivenExceptionMatches(m, gh, lF)
	a = m.M
	if lG != 0 {
		goto dp
	}
	bj = 630
	goto q
br:
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[145])))
	lJ = m.Env.PyObject_GetOptionalAttr(m, lI, bH, b+224)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gi != 0 {
		B = gi
		goto aK
	}
	gj = 630
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK != 0 {
		bj = gj
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	lL = m.G1
	lM = m.G14
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_Format(m, lN, lL+56908, b+112)
	a = m.M
	bj = gj
	goto q
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
Z:
	l6 = m.Env.PyErr_GivenExceptionMatches(m, y, B)
	a = m.M
	ah = l6
	goto f
aL:
	if gk&67108864 == 0 {
		goto Z
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 1 <= cS {
		goto dq
	}
	cY = 0
bs:
	ah = cY
	goto f
ca:
	cR = y
dr:
	if cR == 0 {
		goto ds
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gp != B {
		cR = gp
		goto dr
	}
	ah = cO
	goto f
cb:
	cQ = cP + 16
	gm = gl
dt:
	lU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if lU == B {
		ah = cO
		goto f
	}
	gn = gm + -1
	if gn != 0 {
		cQ = cQ + 4
		gm = gn
		goto dt
	}
	ah = 0
	goto f
ds:
	lV = m.G19
	ah = base.B2i32(B == lV)
	goto f
dq:
	cT = B + 16
	gq = cS
du:
	lW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if y == lW {
		goto dv
	}
	gr = gq + -1
	if gr != 0 {
		cT = cT + 4
		gq = gr
		goto du
	}
	cU = 0
dw:
	aU = *(*int32)(unsafe.Add(a, uint32(B+16+cU<<2)))
	lX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	if -1 < lY {
		goto k
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if lZ&64 == 0 {
		goto k
	}
	bI = 1
	if y == aU {
		bc = bI
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if cV == 0 {
		goto dx
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if gs < 1 {
		goto k
	}
	cW = cV + 16
	gt = gs
dy:
	l4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if l4 == aU {
		bc = bI
		goto l
	}
	gu = gt + -1
	if gu == 0 {
		goto k
	}
	cW = cW + 4
	gt = gu
	goto dy
dv:
	cY = 1
	goto bs
l:
	cY = bc
	goto bs
dz:
	bc = 0
	goto l
k:
	gw = cU + 1
	if gw != cS {
		cU = gw
		goto dw
	}
	goto dz
dx:
	cX = y
dA:
	if cX == 0 {
		goto dB
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if gv != aU {
		cX = gv
		goto dA
	}
	bc = bI
	goto l
dB:
	l5 = m.G19
	if aU == l5 {
		bc = bI
		goto l
	}
	goto k
cc:
	gF = m.G1
	Fn9234(m, gF+68190, 622, gF+2736)
	a = m.M
	Fn9417(m, ae, b+272, b+276, b+280)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gG {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gG + 1
dC:
	gH = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[140])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[157])))
	ma = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, l9, c0, ma)
	a = m.M
	if bd == 0 {
		goto dD
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gI {
		aa = bd
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI + 1
	aa = bd
bt:
	me = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[158])))
	mf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if gM == 0 {
		goto dE
	}
	mg = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, aa, gL)
	a = m.M
	U = mg
dF:
	if U == 0 {
		hq = aa
		goto aR
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gN {
		goto bu
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gO
	if gO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bu:
	mi = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[159])))
	mj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gQ == 0 {
		goto dG
	}
	mk = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, P, gP)
	a = m.M
	aV = mk
dH:
	if aV != 0 {
		goto dI
	}
	aX = U
	aY = 0
	goto ag
dD:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto dJ
	}
	mb = m.G17
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gJ, mc)
	a = m.M
	if md == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gK = Fn9237(m, c0)
	a = m.M
	if gK == 0 {
		goto aS
	}
	aa = gK
	goto bt
dE:
	mh = m.Env.PyObject_GetAttr(m, aa, gL)
	a = m.M
	U = mh
	goto dF
dG:
	ml = m.Env.PyObject_GetAttr(m, P, gP)
	a = m.M
	aV = ml
	goto dH
dI:
	mm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mn = m.G22
	if mm == mn {
		goto dK
	}
	be = U
	aW = 0
	gV = -2147483646
	gW = b + 228
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aW
	mo = m.G57
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	bK = Fn9244(m, be, gW, gV)
	a = m.M
	if aW == 0 {
		goto ay
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gX {
		goto ay
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gY
	if gY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	gZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gZ {
		goto bv
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g0
	if g0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	g1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g1 {
		goto bw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g2
	if g2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bw:
	if bK != 0 {
		goto dM
	}
	g3 = 0
	aX = g3
	aY = g3
	goto ag
dK:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gR {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gR + 1
dN:
	gS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gS {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gS + 1
dO:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto bx
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bx:
	be = c1
	aW = c2
	gV = 3
	gW = b + 224
	goto dL
dM:
	g4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g4 {
		goto by
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g5
	if g5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
by:
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto bz
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	g8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < g8 {
		goto bA
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = g9
	if g9 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ha = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ha {
		goto bB
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hb
	if hb != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bB:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hc
	bL = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bL == hc {
		goto az
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hd {
		goto az
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = he
	if he != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
az:
	hf = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = at
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hg
	if bM == hg {
		goto aA
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto aA
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hi
	if hi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aA:
	if E == 0 {
		goto aB
	}
	hj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	if F == 0 {
		d = k
		e = C
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		d = k
		e = C
		goto e
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		d = k
		e = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hn = f
	ho = g
	hp = h
	goto aT
cg:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hy {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = hy + 1
dP:
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bg != 0 {
		goto dQ
	}
	c7 = 0
bC:
	bh = c7
	bi = c6
	hB = ab
	goto ch
dQ:
	hz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hz {
		c7 = bg
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hz + 1
	c7 = bg
	goto bC
}
