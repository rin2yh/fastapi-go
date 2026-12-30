//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p46"
	"unsafe"
)

func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iU
	my = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn + 70848
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn + 102944
	i4 = m.G15
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, bn+102398, b+16)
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
	Fn956(m, iS+70829, 601, iS+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF + 70848
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mu
	mv = m.G15
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, iF+94253, b+80)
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
	Fn956(m, h7+70829, v, h7+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo + 70848
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo + 102944
	i7 = m.G15
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, bo+102398, b+48)
	a = m.M
	goto h
aC:
	if l2 != 1 {
		goto bE
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 70848
	i0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i0
	i1 = m.G15
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, cm+94253, b)
	a = m.M
	goto h
aD:
	iV = m.G1
	iW = Fn1096(m, l3, l1+l2<<2, b+224, b+192, l2, cj, iV+70848)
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
	dp = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr + 16104
	jf = m.G4
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, dr+102649, b+96)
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
	ji = m.G9
	jj = m.G1
	if ds == ji {
		goto bT
	}
	dt = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[6])))
	jk = m.G33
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
	jp = m.G24
	jq = m.G23
	dG = base.B2i32(aM == jq)
	d = ad
	e = ad
	f = ad
	g = ad
	h = ad
e:
	jr = Fn1114(m, ac, dC, b+284, b+276, b+280, dD)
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
	jv = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[7])))
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[8])))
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
	kH = m.G28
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
	a6 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[9])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[7])))
	bH = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[10])))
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
	jl = m.G29
	if dz == jl {
		goto aO
	}
	jm = m.G12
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
	Fn1139(m, bf, b+268, b+264, b+260)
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
	jI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[7])))
	cu = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[11])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[12])))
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
	jF = m.G18
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+66012, b+128)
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
	dZ = Fn959(m, cu)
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[11])))
	aN = Fn944(m, jO)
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
	en = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[13])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[14])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[15])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[16])))
	kE = m.G24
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
	ei = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[17])))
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
	L = Fn945(m, Q, aN)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[13])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[18])))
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
	jX = m.G23
	if w == jX {
		goto a6
	}
	jY = m.G24
	if w == jY {
		goto a6
	}
	jZ = m.G5
	if w != jZ {
		goto cG
	}
a6:
	j0 = m.G23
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
	j1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[19])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[20])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[21])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[22])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[18])))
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
	kw = m.G23
	if X == kw {
		goto a8
	}
	kx = m.G24
	if X == kx {
		goto a8
	}
	ky = m.G5
	if X != ky {
		goto cL
	}
a8:
	kz = m.G23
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
	kt = m.G22
	if cx == kt {
		goto s
	}
	ku = m.G25
	if cx != ku {
		goto cN
	}
	if K != a4 {
		goto s
	}
	a5 = 1
	goto t
cN:
	kv = m.G11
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
	kK = m.G29
	if eP == kK {
		goto cT
	}
	kL = m.G12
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
	a8 = Fn1104(m, k1+867120, i, aQ)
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
	lx = Fn1105(m)
	a = m.M
	if lx != 0 {
		ba = aw
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	ly = m.G1
	lz = m.G35
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+44210, b+176)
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
	kP = m.G35
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+102482, b+144)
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
	eY = 21592
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX + eY
	kS = m.G35
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eX+44210, b+160)
	a = m.M
	D = cF
	goto c
c4:
	eY = 102944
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
		cL = kV + 21592
		goto ax
	}
	e7 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e7
	kX = m.G1
	if e7 == 0 {
		cK = 1
		cL = kX + 102944
		goto ax
	}
	e8 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e8
	kY = m.G1
	if e8 == 0 {
		cK = 2
		cL = kY + 21592
		goto ax
	}
	kZ = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	k0 = Fn1103(m, kZ, 3)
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
	a9 = Fn1104(m, k2+867140, j, aR)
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
	fv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[23])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[22])))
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
	lc = m.G23
	if N == lc {
		goto bk
	}
	ld = m.G24
	if N == ld {
		goto bk
	}
	le = m.G5
	if N != le {
		goto db
	}
bk:
	lf = m.G23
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
	fI = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[23])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[22])))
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
	lr = m.G23
	if O == lr {
		goto bo
	}
	ls = m.G24
	if O == ls {
		goto bo
	}
	lt = m.G5
	if O != lt {
		goto dl
	}
bo:
	lu = m.G23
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[12])))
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
	lM = m.G18
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_Format(m, lN, lL+66012, b+112)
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
	lV = m.G20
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
	l5 = m.G20
	if aU == l5 {
		bc = bI
		goto l
	}
	goto k
cc:
	gF = m.G1
	Fn956(m, gF+70829, 622, gF+2608)
	a = m.M
	Fn1139(m, ae, b+272, b+276, b+280)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gG {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gG + 1
dC:
	gH = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[7])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[24])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[25])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[26])))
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
	gK = Fn959(m, c0)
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
	mn = m.G28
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
	mo = m.G49
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	bK = Fn966(m, be, gW, gV)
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
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c8, km, b, c9, da, db, eq, dc, er, dd, es, kn, et, ko, eu, kp int32
	var ev, kq, ew, bD, ex, kr, ey, ks, ez, bE, eA, kt, bF, eB, bG, ku int32
	var de, kv, bH, eC, df, dg, eD, dh, eE, kw, eF, kx, eG, eH, ky, eI int32
	var kz, kA, kB, bI, eJ, kC, aX, kD, eK, eL, kE, kF, kG, q, i, c int32
	var z, di, eM, eN, eO, kH, eP, kI, eQ, kJ, kK, d, ay, eR, kL, kM int32
	var eS, kN, dj, kO, aY, eT, eU, kP, kQ, kR, eV, kS, dk, kT, bJ, kU int32
	var dl, ab, kV, eW, dm, eX, dn, eY, kW, az, A, B, eZ, e0, kX, do int32
	var kY, aZ, e1, e2, kZ, k0, k1, dp, H, k2, k3, bK, bL, e3, e4, e5 int32
	var e6, a0, aA, e7, e8, k, e9, fa, fb, fc, k4, k5, k6, fd, fe, ff int32
	var k7, dq, bM, fg, ac, k8, fh, k9, fi, la, fj, fk, fl, fm, fn, fo int32
	var fp, bN, fq, fr, I, bO, fs, ft, dr, fu, lb, bP, ad, J, lc, fv int32
	var ld, le, lf, lg, lh, ds, fw, fx, dt, li, fy, du, fz, lj, lk, dv int32
	var fA, ll, lm, ln, lo, lp, lq, bQ, fB, fC, fD, lr, dw, bR, ls, lt int32
	var lu, fE, aB, lv, lw, a1, fF, fG, fH, lx, ly, a2, fI, fJ, bS, a3 int32
	var lz, fK, fL, ae, af, aC, aD, aE, fM, bT, fN, fO, fP, fQ, lA, fR int32
	var fS, lB, fT, lC, lD, lE, bU, lF, lG, lH, lI, aF, bV, aG, fU, fV int32
	var bW, fW, e, fX, bX, lJ, lK, lL, lM, aH, bY, aI, fY, fZ, r, dx int32
	var f0, lN, lO, lP, lQ, dy, lR, lS, f1, lT, lU, g, f2, f3, f4, lV int32
	var a4, lW, f5, lX, lY, lZ, l4, l5, dz, f6, bZ, l6, l7, l8, l9, aJ int32
	var b0, aK, f7, f8, f9, ga, ma, dA, mb, a5, gb, gc, mc, md, me, gd int32
	var dB, K, mf, mg, b1, b2, ge, gf, gg, gh, aL, gi, gj, a6, v, gk int32
	var gl, dC, gm, gn, gp, gq, mh, mi, mj, mk, gr, gs, gt, gu, gv, b3 int32
	var ml, mm, mn, mo, aM, b4, aN, gw, gx, gy, mp, dD, mq, a7, gz, gA int32
	var mr, ms, mt, gB, dE, f, gC, gD, gE, gF, mu, dF, mv, a8, gG, gH int32
	var mw, mx, my, gI, C, mz, mA, b5, dG, gJ, gK, gL, gM, gN, gO, gP int32
	var a9, mB, mC, b6, gQ, gR, b7, gS, gT, dH, w, gU, mD, mE, gV, gW int32
	var gX, b8, mF, gY, dI, mG, dJ, b9, ca, cb, gZ, h, cc, ba, g0, ag int32
	var s, mH, mI, g1, mJ, dK, g2, dL, g3, g4, dM, cd, dN, g5, mK, mL int32
	var mM, g6, g7, g8, g9, mN, ha, ce, hb, dO, hc, aO, hd, he, hf, hg int32
	var hh, mO, mP, bb, bc, hi, hj, dP, dQ, hk, hl, L, cf, ah, cg, hm int32
	var aP, hn, ho, hp, hq, ch, aQ, hr, hs, bd, ht, mQ, mR, mS, aR, be int32
	var hu, hv, dR, dS, hw, hx, ai, ci, cj, ck, mT, mU, mV, cl, hy, hz int32
	var hA, hB, hC, hD, hE, hF, dT, aj, hG, hH, hI, hJ, mW, mX, mY, mZ int32
	var D, hK, hL, bf, m0, dU, m1, dV, hM, hN, cm, hO, hP, ak, al, am int32
	var an, ao, dW, hQ, hR, cn, co, cp, aS, bg, x, y, hS, hT, hU, cq int32
	var aT, bh, bi, l, n, o, dX, hV, hW, hX, hY, hZ, h0, h1, dY, N int32
	var O, P, Q, R, S, T, U, V, W, ap, cr, h2, m2, h3, m3, dZ int32
	var m4, bj, h4, h5, m5, m6, m7, h6, m8, d0, m9, X, na, nb, cs, d1 int32
	var h7, h8, h9, ia, aU, ib, ic, bk, nc, j, id, ie, ig, ih, bl, nd int32
	var ii, ne, nf, ij, ik, il, ct, ng, nh, im, ni, nj, d2, cu, cv, cw int32
	var in, cx, cy, bm, io, E, aq, t, nk, nl, ip, nm, d3, iq, d4, ir int32
	var is, d5, d6, it, iu, nn, no, np, iv, iw, d7, ix, iy, nq, iz, nr int32
	var ns, cz, iA, cA, iB, iC, iD, iE, nt, nu, bn, bo, iF, iG, d8, d9 int32
	var iH, iI, ar, Y, cB, cC, iJ, u, iK, iL, iM, iN, ea, F, iO, nv int32
	var nw, nx, ny, nz, nA, nB, Z, iP, iQ, iR, iS, as, nC, nD, cD, eb int32
	var iT, iU, iV, iW, bp, iX, aV, iY, aa, iZ, i0, i1, i2, i3, i4, cE int32
	var i5, i6, i7, i8, nE, nF, nG, nH, G, i9, ja, bq, nI, ec, nJ, nK int32
	var jb, jc, nL, jd, je, ed, ee, br, bs, bt, bu, jf, nM, ef, jg, nN int32
	var nO, eg, eh, ei, jh, cF, cG, cH, cI, cJ, cK, cL, cM, ji, jj, jk int32
	var jl, jm, jn, jo, bv, bw, bx, by, jp, jq, bz, jr, js, jt, ju, cN int32
	var jv, jw, jx, jy, jz, jA, cO, jB, jC, cP, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, ej, ek, el, em, en, eo, cQ, cR, cS, cT, cU, cV, cW int32
	var jM, jN, p, at, aW, au, av, aw, ax, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, cX, jY, jZ, cY, j0, j1, cZ, j2, j3, c0, j4, j5, c1 int32
	var j6, j7, j8, c2, nP, nQ, nR, c3, j9, ka, c4, kb, kc, c5, kd, ke int32
	var c6, kf, kg, c7, kh, ki, kj, bA, bB int32
	var kk, nS, nT, nU int64
	var ep, nV, kl, bC, nW, nX, nY, nZ float64
	_, _, _ = kD, kG, nR
	c8 = 0
	km = m.G0
	b = km - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	kk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kk
	c9 = m.G1
	nS = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nU
	if l3 == c8 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da < 0 {
		goto t
	}
	if da == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 20647
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 21592
	kD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bB
	}
	eK = aX + 4913
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	if l2 < 2 {
		goto bD
	}
	eL = 3
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, aX+102398, b)
	a = m.M
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c4 == 0 {
		goto u
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c5 == 0 {
		goto v
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kd {
		goto v
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ke
	if ke != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == 0 {
		goto w
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kf {
		goto w
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kg
	if kg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
w:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c7 == 0 {
		goto x
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kh {
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ki
	if ki != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
x:
	kj = m.G1
	Fn3701(m, kj+20633, 460, kj+2189)
	a = m.M
	bA = b
	bB = 0
j:
	m.G0 = bA + 128
	return bB
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j9 {
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ka
	if ka != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 20647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2 + 21592
	nP = m.G15
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, c2+102398, b+32)
	a = m.M
	goto t
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
bG:
	kH = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[30])))
	kI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eQ == 0 {
		goto bH
	}
	kJ = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, di, eP)
	a = m.M
	d = kJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ay = 0
	if d != 0 {
		goto bJ
	}
	l = ay
	n = i
	o = 467
a:
	dX = 0
	hV = l
	hW = dX
	hX = dX
	hY = n
	hZ = c
	h0 = dX
	h1 = o
bK:
	dY = 0
	N = hV
	O = dY
	P = hW
	Q = hX
	R = hY
	S = hZ
	T = h0
	U = h1
	V = dY
	W = dY
c:
	bv = N
	bw = O
	bx = P
	by = Q
	jp = R
	jq = S
	bz = T
	jr = U
	js = 0
	jt = V
	ju = W
bL:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cN == 0 {
		goto y
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jv {
		goto y
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jw
	if jw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if bw == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cO == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cP == 0 {
		goto C
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jD {
		goto C
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jE
	if jE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
C:
	if by == 0 {
		goto D
	}
	jF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jF {
		goto D
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jG
	if jG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	if bx == 0 {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	jL = m.G1
	Fn3701(m, jL+20633, jr, jL+2189)
	a = m.M
	ej = 0
	ek = jp
	el = jq
	em = js
	en = jt
	eo = ju
bM:
	if d == 0 {
		p = b
		at = ej
		aW = ek
		au = el
		av = em
		aw = en
		ax = eo
		goto G
	}
	cQ = b
	cR = ej
	cS = ek
	cT = el
	cU = em
	cV = en
	cW = eo
bN:
	jM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jM {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jN
	if jN != 0 {
		p = cQ
		at = cR
		aW = cS
		au = cT
		av = cU
		aw = cV
		ax = cW
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = cQ
	at = cR
	aW = cS
	au = cT
	av = cU
	aw = cV
	ax = cW
G:
	if av == 0 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto H
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	if ax == 0 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jQ {
		goto I
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jR
	if jR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
I:
	if aw == 0 {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	jU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jU {
		goto aA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jV
	if jV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aA:
	if au == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if cX == 0 {
		goto L
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jY {
		goto L
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jZ
	if jZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if cY == 0 {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < j0 {
		goto M
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = j1
	if j1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cZ == 0 {
		goto N
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < j2 {
		goto N
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j3
	if j3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if c0 == 0 {
		goto O
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < j4 {
		goto O
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = j5
	if j5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if c1 == 0 {
		bA = p
		bB = at
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < j6 {
		bA = p
		bB = at
		goto j
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = j7
	if j7 != 0 {
		bA = p
		bB = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	bA = p
	bB = at
	goto j
av:
	switch l2 + -2 {
	case 0:
		df = c8
		goto aB
	case 1:
		goto bO
	default:
		goto bA
	}
aw:
	kn = m.G1
	et = 0
	ko = Fn3786(m, l3, l1+l2<<2, b+64, b+96, l2, da, kn+20647, et)
	a = m.M
	if ko < et {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eu != 0 {
		bD = eu
		goto bP
	}
	kp = m.G5
	ev = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < ev {
		goto bQ
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(kq))) = ev + 1
bQ:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	bD = ew
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ex != 0 {
		bE = ex
		goto bR
	}
	kr = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < ey {
		goto bS
	}
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(ks))) = ey + 1
bS:
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ez
	bE = ez
bR:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eA != 0 {
		bG = eA
		goto bT
	}
	kt = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[31])))
	eB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eB + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = bF
bT:
	if 1 < uint32(l2) {
		q = bD
		i = bE
		c = bG
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ku == 0 {
		j8 = l2
		goto az
	}
	de = l2 + 1
	if de == 2 {
		q = bD
		i = bE
		c = bG
		goto k
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+96+de<<2)))
	if kv == 0 {
		j8 = de
		goto az
	}
	q = bD
	i = bE
	c = bG
	goto k
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = es + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	goto aw
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < er {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = er + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	goto ax
bz:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eq + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	goto ay
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < eD {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = eD + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	if df != 0 {
		eH = df
		goto b0
	}
	kw = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eF {
		goto b1
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eF + 1
b1:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eG
	eH = eG
b0:
	ky = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < eI {
		goto b2
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = eI + 1
b2:
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kA
	kB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[31])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eJ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	kC = m.G5
	q = eH
	i = kC
	c = bI
	goto k
bO:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	df = bH
	goto aB
bB:
	eK = aX + 5666
	goto bC
bD:
	eL = 2
	goto bE
bH:
	kK = m.Env.PyObject_GetAttr(m, di, eP)
	a = m.M
	d = kK
	goto bI
P:
	cr = 0
	h2 = m.Env.PyList_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h2
	m2 = m.G5
	if h2 == cr {
		cK = cr
		cL = m2
		goto l
	}
	h3 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[32])))
	dZ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[33])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, m3, dZ, m4)
	a = m.M
	if bj == 0 {
		goto b5
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	X = bj
b7:
	na = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nb = m.G28
	if na == nb {
		goto b8
	}
	aU = 0
	ib = b + 68
	ic = -2147483646
	bk = X
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	j = Fn3687(m, bk, ib, ic)
	a = m.M
	if aU == 0 {
		goto Q
	}
	id = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < id {
		goto Q
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ie
	if ie != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	ig = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ig {
		goto aC
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ih
	if ih != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aC:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	nd = m.G5
	if j == bl {
		cK = bl
		cL = nd
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ne = m.G12
	if ii == ne {
		goto ca
	}
	nf = m.G29
	if ii != nf {
		goto cb
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	ij = *(*int32)(unsafe.Add(a, uint32(j)))
	if ij <= 1073741823 {
		goto cc
	}
	cx = j
	cy = 0
	bm = 0
R:
	io = b + 68
	E = cx
	aq = cy
	t = 0
cd:
	if bm != 0 {
		goto ce
	}
	nk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nl = m.G12
	ip = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if nk != nl {
		goto cf
	}
	if ip <= aq {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(nm+aq<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iq < 1073741824 {
		is = iq
		d5 = d3
		goto aD
	}
	d6 = d3
aE:
	iA = aq + 1
	cA = d6
cg:
	if t == 0 {
		goto S
	}
	iB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iB {
		goto S
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iC
	if iC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iD + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iE + 1
ci:
	nt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nu = m.G28
	if nt == nu {
		goto cj
	}
	ar = d
	Y = 0
	cB = io
	cC = -2147483648
T:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Fn3687(m, ar, cB, cC)
	a = m.M
	if Y == iJ {
		goto U
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iK {
		goto U
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iL
	if iL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	iM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iM {
		goto aF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iN
	if iN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	ea = 0
	if u != 0 {
		goto ck
	}
	ed = ea
	ee = 0
aG:
	br = 0
	bs = ed
	bt = ee
	bu = cA
aH:
	jf = *(*int32)(unsafe.Add(a, uint32(bu)))
	nM = m.G5
	ef = 0
	if 1073741823 < jf {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nM
		goto V
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jg
	nN = m.G5
	if jg != 0 {
		cF = br
		cG = bs
		cH = ef
		cI = bt
		cJ = nN
		goto V
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	nO = m.G5
	cF = br
	cG = bs
	cH = ef
	cI = bt
	cJ = nO
V:
	ji = cF
	jj = cG
	jk = cH
	jl = cI
	jm = cJ
	jn = 0
cl:
	jo = 0
	bv = ji
	bw = jj
	bx = jk
	by = jl
	jp = jm
	jq = c
	bz = jn
	jr = 473
	js = ap
	jt = jo
	ju = jo
	goto bL
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eR = m.Env.PyObject_Size(m, z)
	a = m.M
	if eR == -1 {
		l = ay
		n = i
		o = 468
		goto a
	}
	ep = base.F64_convert_i32_s(eR)
	kL = m.G5
	if i != kL {
		goto cm
	}
	kM = m.G5
	if q != kM {
		goto cn
	}
	eS = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[32])))
	dj = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[34])))
	kO = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kN, dj, kO)
	a = m.M
	if aY == 0 {
		goto co
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eT {
		ap = aY
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT + 1
	ap = aY
	goto P
e:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	l = aT
	n = bh
	o = bi
	goto a
f:
	fX = m.Env.PyObject_Size(m, e)
	a = m.M
	if fX != -1 {
		goto cp
	}
	l = ay
	n = e
	o = 485
	goto a
n:
	fW = 0
	hV = fR
	hW = fW
	hX = fW
	hY = bW
	hZ = aC
	h0 = aD
	h1 = aE
	goto bK
cm:
	lE = m.G5
	if q == lE {
		e = i
		goto f
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lG
	lH = m.G15
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	aF = Fn3687(m, lI, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bV = 484
	if aF == bU {
		l = bU
		n = i
		o = bV
		goto a
	}
	aG = 0
	Fn3734(m, aF, aG, aG, aG)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		aT = aG
		bh = i
		bi = bV
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aT = aG
	bh = i
	bi = bV
	goto e
cn:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dl = kU
cq:
	ab = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ab == 0 {
		goto cr
	}
	kV = m.G5
	if ab != kV {
		goto cs
	}
cr:
	eW = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if eW != 0 {
		dl = eW
		goto cq
	}
	dm = 0
	az = dm
	A = dm
	B = dm
ct:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36])))
	kY = *(*int32)(unsafe.Add(a, uint32(do)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kX, do, kY)
	a = m.M
	if aZ == eZ {
		goto cu
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	H = aZ
cw:
	k2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k3 = m.G28
	if k2 == k3 {
		goto cx
	}
	a0 = H
	aA = 0
	e7 = b + 68
	e8 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	k = Fn3687(m, a0, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if aA == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		goto aI
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aI:
	if k == 0 {
		goto o
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = m.G12
	if k4 != k5 {
		goto aJ
	}
	k6 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if k6 == 0 {
		goto aJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if fd <= 1073741823 {
		goto cz
	}
	ac = k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k8 = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fh {
		goto aK
	}
	k9 = m.G5
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fi
	if fi != 0 {
		goto aK
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aK:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fj
	if B == fj {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if az == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if A == 0 {
		e = ac
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		e = ac
		goto f
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fp
	if fp != 0 {
		e = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = ac
	goto f
co:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aL
	}
	kP = m.G17
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_GivenExceptionMatches(m, eU, kQ)
	a = m.M
	if kR != 0 {
		goto cA
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	kS = m.G5
	l = eV
	n = kS
	o = 471
	goto a
aL:
	dk = Fn3704(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	kT = m.G5
	if dk != 0 {
		ap = dk
		goto P
	}
	l = ay
	n = kT
	o = 471
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cs:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eX + 1
cB:
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < eY {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = eY + 1
cC:
	kW = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	az = ab
	A = kW
	B = dn
	goto ct
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == I {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lb = m.G15
	bP = 475
	if fu == dr {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	J = *(*int32)(unsafe.Add(a, uint32(lb)))
	if ad == J {
		goto ac
	}
	lc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(lc)+84))
	if fv&67108864 == 0 {
		goto cD
	}
	ld = Fn3795(m, ad, J)
	a = m.M
	dv = ld
aM:
	if dv == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
ac:
	fA = m.G1
	Fn3701(m, fA+20633, 475, fA+2189)
	a = m.M
	Fn3796(m, bJ, b+116, b+124, b+120)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&1 != 0 {
		goto cE
	}
	ln = m.Env.PyThreadState_Get(m)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3724(m, ln, lo, lp, lq)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	aC = c
	aD = bQ
	aE = 478
g:
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = az
	if bT == 0 {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	if B == 0 {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	lA = m.G5
	fR = 0
	if A == fR {
		bW = lA
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	lB = m.G5
	if 1073741823 < fS {
		bW = lB
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	lC = m.G5
	if fT != 0 {
		bW = lC
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	lD = m.G5
	bW = lD
	goto n
cu:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cF
	}
	kZ = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, e2, k0)
	a = m.M
	if k1 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	dp = Fn3704(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if dp == 0 {
		goto o
	}
	H = dp
	goto cw
cx:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e3 + 1
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto aN
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	a0 = bL
	aA = bK
	e7 = b + 64
	e8 = 2
	goto cy
aO:
	if 1073741823 < dq {
		ac = bM
		goto X
	}
	fg = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		ac = bM
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ac = bM
	goto X
aJ:
	ff = m.Env.PySequence_List(m, k)
	a = m.M
	if ff == 0 {
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = k7
	bM = ff
	goto aO
cz:
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fe
	dq = fe
	bM = k
	goto aO
cD:
	le = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+84))
	if -1 < lf {
		goto p
	}
	if -1 < fv {
		goto p
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if lg&1073741824 == 0 {
		goto p
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if lh&64 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if ds == 0 {
		goto cI
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if fw < 1 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fw
	dt = ds + 16
cJ:
	li = *(*int32)(unsafe.Add(a, uint32(dt)))
	if li == J {
		goto ac
	}
	fy = fx + -1
	if fy == 0 {
		aC = c
		aD = I
		aE = bP
		goto g
	}
	fx = fy
	dt = dt + 4
	goto cJ
p:
	lk = m.Env.PyErr_GivenExceptionMatches(m, ad, J)
	a = m.M
	dv = lk
	goto aM
cI:
	du = ad
cK:
	if du == 0 {
		goto cL
	}
	fz = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if fz != J {
		du = fz
		goto cK
	}
	goto ac
cL:
	lj = m.G20
	dv = base.B2i32(J == lj)
	goto aM
cE:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fB + 1
cM:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	lr = m.G1
	dw = 481
	bR = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bR == 0 {
		ae = I
		af = dw
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[37])))
	lt = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lu = m.G11
	if lt == lu {
		aB = bR
		goto cN
	}
	fE = Fn3809(m, bR, ls)
	a = m.M
	if fE == 0 {
		ae = I
		af = dw
		goto d
	}
	aB = fE
cN:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[38])))
	a1 = m.Env.PyUnicode_Concat(m, lw, aB)
	a = m.M
	if a1 != 0 {
		goto cO
	}
	ae = aB
	af = dw
d:
	aC = q
	aD = ae
	aE = af
	goto g
cO:
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	a2 = Fn3687(m, ly, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto aR
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aR:
	bS = 480
	if a2 == 0 {
		ae = fH
		af = bS
		goto d
	}
	a3 = 0
	lz = m.G5
	Fn3734(m, a2, a3, a3, lz)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fK {
		ae = a3
		af = bS
		goto d
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fL
	if fL != 0 {
		ae = a3
		af = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ae = a3
	af = bS
	goto d
cp:
	if base.F64_eq(base.F64_convert_i32_s(fX), ep) != 0 {
		goto cP
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = m.G35
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	aH = Fn3687(m, lM, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	bY = 486
	if aH == bX {
		l = bX
		n = e
		o = bY
		goto a
	}
	aI = 0
	Fn3734(m, aH, aI, aI, aI)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fZ
	if fZ != 0 {
		aT = aI
		bh = e
		bi = bY
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	l = aI
	n = e
	o = bY
	goto a
cP:
	r = Fn3793(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dx = 487
	if r == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lN = m.G22
	lO = m.G1
	if f0 != lN {
		goto cQ
	}
	nV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bC = nV
q:
	lU = m.Env.PyFloat_FromDouble(m, base.F64_add(bC, float64(0)))
	a = m.M
	g = lU
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g == 0 {
		l = ay
		n = e
		o = dx
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f2 {
		goto aS
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f3
	if f3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	lV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[40])))
	lW = m.G5
	if a4 == lW {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lX = m.G22
	if f5 != lX {
		goto cS
	}
	nW = *(*float64)(unsafe.Add(a, uint32(g)+8))
	nX = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	if base.F64_le(nW, nX) != 0 {
		goto af
	}
cT:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[32])))
	dA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[41])))
	mb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ma, dA, mb)
	a = m.M
	if a5 == f9 {
		goto cU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gb + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	K = a5
cW:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mg = m.G28
	if mf == mg {
		goto cX
	}
	aL = 0
	gi = b + 68
	gj = -2147483647
	a6 = K
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	v = Fn3687(m, a6, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	if aL == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	gm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gm {
		goto aU
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gn
	if gn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aU:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gp
	gq = 490
	if v == gp {
		x = dC
		y = gq
		goto b
	}
	mh = m.G23
	if v == mh {
		goto aV
	}
	mi = m.G24
	if v == mi {
		goto aV
	}
	mj = m.G5
	if v != mj {
		goto cZ
	}
aV:
	mk = m.G23
	gt = base.B2i32(v == mk)
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if gt != 0 {
		goto c1
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	mn = m.G35
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aM = Fn3687(m, mo, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	b4 = 491
	if aM == b3 {
		x = b3
		y = b4
		goto b
	}
	aN = 0
	Fn3734(m, aM, aN, aN, aN)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gw {
		aS = aN
		bg = b4
		goto h
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gx
	if gx != 0 {
		aS = aN
		bg = b4
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	x = aN
	y = b4
b:
	hS = x
	hT = 0
	hU = y
c2:
	cq = 0
	N = hS
	O = cq
	P = hT
	Q = cq
	R = e
	S = c
	T = cq
	U = hU
	V = cq
	W = g
	goto c
cQ:
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[40])))
	lQ = m.G25
	if f0 != lQ {
		goto c3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dy&1 != 0 {
		bC = float64(0)
		goto q
	}
	if 15 < uint32(dy) {
		goto c4
	}
	lR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = base.F64_convert_i32_s(lR * (1 - dy&2))
	goto q
c3:
	lT = m.Env.PyNumber_Add(m, r, lP)
	a = m.M
	g = lT
	goto cR
c4:
	kl = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(kl, float64(-1)) != 0 {
		bC = kl
		goto q
	}
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		bC = float64(-1)
		goto q
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f1
	l = f1
	n = e
	o = dx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	x = aS
	y = bg
	goto b
af:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l7
	l8 = m.G35
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aJ = Fn3687(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	b0 = 489
	if aJ == bZ {
		x = bZ
		y = b0
		goto b
	}
	aK = 0
	Fn3734(m, aJ, aK, aK, aK)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f7 {
		aS = aK
		bg = b0
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f8
	if f8 != 0 {
		aS = aK
		bg = b0
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aS = aK
	bg = b0
	goto h
aX:
	f6 = 0
	if f6 <= dz {
		goto c5
	}
	x = f6
	y = 488
	goto b
aT:
	l4 = m.Env.PyObject_RichCompare(m, g, a4, int32(1))
	a = m.M
	l5 = Fn3792(m, l4)
	a = m.M
	dz = l5
	goto aX
cS:
	lY = m.G25
	if f5 != lY {
		goto aT
	}
	if g == a4 {
		goto af
	}
	lZ = Fn3858(m, g, a4)
	a = m.M
	dz = lZ
	goto aX
c5:
	if dz == 0 {
		goto cT
	}
	goto af
cU:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto aY
	}
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, gc, md)
	a = m.M
	if me != 0 {
		goto c6
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	x = gd
	y = 490
	goto b
aY:
	dB = Fn3704(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB != 0 {
		K = dB
		goto cW
	}
	x = 0
	y = 490
	goto b
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ge {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ge + 1
c7:
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	gg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	aL = b1
	gi = b + 64
	gj = 2
	a6 = b2
	goto cY
cZ:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gr <= gs {
		gt = gs
		goto c0
	}
	hS = 0
	hT = gr
	hU = gq
	goto c2
c1:
	gy = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[32])))
	dD = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[44])))
	mq = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dD, mq)
	a = m.M
	if a7 == 0 {
		goto c9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gz {
		f = a7
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz + 1
	f = a7
a0:
	gC = 0
	gD = m.Env.PyList_New(m, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	if gD != 0 {
		goto da
	}
	cn = gC
	co = 494
ah:
	cp = 0
	N = cn
	O = cp
	P = cp
	Q = cp
	R = e
	S = c
	T = cp
	U = co
	V = f
	W = g
	goto c
c9:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto a1
	}
	mr = m.G17
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gA, ms)
	a = m.M
	if mt != 0 {
		goto db
	}
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gB
	x = gB
	y = 492
	goto b
a1:
	dE = Fn3704(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	if dE != 0 {
		f = dE
		goto a0
	}
	x = dC
	y = 492
	goto b
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
da:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gE
	gF = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[32])))
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[33])))
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, dF, mv)
	a = m.M
	if a8 == gE {
		goto dc
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gG {
		C = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gG + 1
	C = a8
a2:
	mz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mA = m.G28
	if mz == mA {
		goto dd
	}
	gN = 0
	gO = b + 68
	gP = -2147483646
	a9 = C
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	mC = Fn3687(m, a9, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mC
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto ai
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gQ {
		goto ai
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gR
	if gR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	gS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a3:
	dH = 495
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		cn = b7
		co = dH
		goto ah
	}
	gU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mD = m.G12
	if gU == mD {
		goto df
	}
	mE = m.G29
	if gU != mE {
		goto dg
	}
df:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if gV <= 1073741823 {
		goto dh
	}
	h = w
	cc = 0
	ba = 0
aj:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	ag = cc
	s = g0
di:
	if ba != 0 {
		goto dj
	}
	mH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mI = m.G12
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mH != mI {
		goto dk
	}
	if g1 <= ag {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(mJ+ag<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if g2 < 1073741824 {
		g4 = g2
		dM = dK
		goto a4
	}
	cd = dK
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	hc = ag + 1
	aO = cd
dl:
	if s == 0 {
		goto ak
	}
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
dm:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
dn:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mP = m.G28
	if mO == mP {
		goto do
	}
	L = 0
	cf = -2147483648
	ah = d
	cg = b + 68
al:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	aP = Fn3687(m, ah, cg, cf)
	a = m.M
	if L == hm {
		goto am
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	hp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hp {
		goto a6
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hq
	if hq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	ch = 494
	if aP != 0 {
		goto dp
	}
	ht = 0
dq:
	ak = f
	al = 0
	am = ht
	an = ch
	ao = aO
s:
	dW = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hQ {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hR
	if hR != 0 {
		N = ak
		O = h
		P = al
		Q = am
		R = e
		S = c
		T = dW
		U = an
		V = f
		W = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = ak
	O = h
	P = al
	Q = am
	R = e
	S = c
	T = dW
	U = an
	V = f
	W = g
	goto c
a7:
	cn = 0
	co = 495
	goto ah
dc:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto dr
	}
	mw = m.G17
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gH, mx)
	a = m.M
	if my == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gI = Fn3704(m, dF)
	a = m.M
	if gI == 0 {
		goto a7
	}
	C = gI
	goto a2
dd:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	dG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gJ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gJ + 1
ds:
	gK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gK + 1
dt:
	gL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gL {
		goto a8
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gM
	if gM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a8:
	gN = b5
	gO = b + 64
	gP = 3
	a9 = dG
	goto de
a9:
	if 1073741823 < dJ {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	gZ = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gZ
	if gZ != 0 {
		h = b9
		cc = ca
		ba = cb
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = b9
	cc = ca
	ba = cb
	goto aj
dg:
	b8 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if b8 == 0 {
		cn = b7
		co = dH
		goto ah
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mF)+112))
	if gY != 0 {
		goto du
	}
	dI = 0
	N = b7
	O = b8
	P = dI
	Q = dI
	R = e
	S = c
	T = dI
	U = dH
	V = f
	W = g
	goto c
dh:
	gW = gV + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	gX = 0
	dJ = gW
	b9 = w
	ca = gX
	cb = gX
	goto a9
du:
	mG = *(*int32)(unsafe.Add(a, uint32(w)))
	dJ = mG
	b9 = b8
	ca = -1
	cb = gY
	goto a9
dv:
	hP = 0
	ak = hP
	al = hP
	am = dT
	an = ch
	ao = aO
	goto s
dw:
	ce = 0
	hb = 495
	if s != 0 {
		ak = ce
		al = ce
		am = ce
		an = hb
		ao = s
		goto s
	}
	dO = 0
	N = dO
	O = h
	P = dO
	Q = ce
	R = e
	S = c
	T = dO
	U = hb
	V = f
	W = g
	goto c
r:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if s == 0 {
		goto an
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ha
	ej = mN
	ek = e
	el = c
	em = ha
	en = f
	eo = g
	goto bM
dj:
	dN = m.T0[ba].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dN
	if dN != 0 {
		hc = ag
		aO = dN
		goto dl
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto r
	}
	mK = m.G30
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = Fn3723(m, g5, mL)
	a = m.M
	if mM == 0 {
		goto dw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(dM))) = g4 + 1
	cd = dM
	goto a5
dk:
	if g1 <= ag {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h+16+ag<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < g3 {
		cd = dL
		goto a5
	}
	g4 = g3
	dM = dL
	goto a4
do:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hi {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi + 1
dx:
	hj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hj + 1
dy:
	dP = 1
	dQ = b + 64
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hl
	if hl != 0 {
		L = bc
		cf = dP
		ah = bb
		cg = dQ
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = bc
	cf = dP
	ah = bb
	cg = dQ
	goto al
dz:
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mR = m.G28
	if mQ == mR {
		goto dA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = f
	ci = mS
	cj = -2147483644
	ck = b + 64 | 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mU
	mV = Fn3687(m, ai, ck, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mV
	cl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cl == 0 {
		goto ap
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hE {
		goto bd
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hF
	if hF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	dT = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == dT {
		goto be
	}
	hG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+52))
	hI = *(*int32)(unsafe.Add(a, uint32(hG)+56))
	if hI == 0 {
		goto bf
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if hJ == 0 {
		goto bf
	}
	mW = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	D = mW
bg:
	if D == 0 {
		goto be
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bh
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if m0 <= dU {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dU + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(m1+dU<<2))) = D
	cm = 0
aq:
	hO = 0
	if cm == hO {
		ag = hc
		s = aO
		goto di
	}
	ak = D
	al = hO
	am = dT
	an = ch
	ao = aO
	goto s
dp:
	aQ = Fn3827(m, aP, g, 0)
	a = m.M
	if aQ == 0 {
		ak = f
		al = aP
		am = 0
		an = ch
		ao = aO
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		goto bi
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	bd = m.Env.PyFloat_FromDouble(m, base.F64_add(ep, float64(-1)))
	a = m.M
	if bd != 0 {
		goto dz
	}
	ht = aQ
	goto dq
dA:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hu {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hu + 1
dC:
	hv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hv {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hv + 1
dD:
	dR = 5
	dS = b + 64
	hw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hw {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hx
	if hx != 0 {
		ai = be
		ci = aR
		cj = dR
		ck = dS
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = be
	ci = aR
	cj = dR
	ck = dS
	goto ao
be:
	goto dv
bf:
	if hH == 0 {
		goto dE
	}
	mX = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	if mX != 0 {
		mY = Fn3848(m, z, aj)
		a = m.M
		D = mY
		goto bg
	}
dE:
	mZ = Fn3849(m, z, aj)
	a = m.M
	D = mZ
	goto bg
dB:
	dV = m.Env.PyList_Append(m, bf, D)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hM {
		cm = dV
		goto aq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hN
	if hN != 0 {
		cm = dV
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cm = dV
	goto aq
l:
	cM = 0
	ji = cK
	jj = cM
	jk = cM
	jl = cM
	jm = cL
	jn = cM
	goto cl
b5:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bj
	}
	m5 = m.G17
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, h5, m6)
	a = m.M
	if m7 != 0 {
		goto dF
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	m8 = m.G5
	cK = h6
	cL = m8
	goto l
bj:
	d0 = Fn3704(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	m9 = m.G5
	if d0 == 0 {
		cK = cr
		cL = m9
		goto l
	}
	X = d0
	goto b7
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
b8:
	cs = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < h7 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = h7 + 1
dG:
	h8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < h8 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = h8 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	h9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h9 {
		goto bk
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ia
	if ia != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bk:
	aU = d1
	ib = b + 64
	ic = 3
	bk = cs
	goto b9
ar:
	jh = 0
	cF = eg
	cG = eh
	cH = jh
	cI = jh
	cJ = ei
	goto V
bl:
	if 1073741823 < d2 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	in = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = in
	if in != 0 {
		cx = cu
		cy = cv
		bm = cw
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cx = cu
	cy = cv
	bm = cw
	goto R
cb:
	ct = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	ng = m.G5
	if ct == 0 {
		eg = bl
		eh = j
		ei = ng
		goto ar
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	im = *(*int32)(unsafe.Add(a, uint32(nh)+112))
	ni = m.G5
	if im == 0 {
		eg = bl
		eh = j
		ei = ni
		goto ar
	}
	nj = *(*int32)(unsafe.Add(a, uint32(j)))
	d2 = nj
	cu = ct
	cv = -1
	cw = im
	goto bl
cc:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ik
	il = 0
	d2 = ik
	cu = j
	cv = il
	cw = il
	goto bl
bm:
	ed = jd
	ee = je
	goto aG
dI:
	ed = 0
	ee = cE
	goto aG
dJ:
	ns = m.G5
	cz = 0
	if t != 0 {
		br = cz
		bs = cz
		bt = cz
		bu = t
		goto aH
	}
	eg = 0
	eh = cz
	ei = ns
	goto ar
m:
	iv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iv {
		goto bn
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iw
	if iw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	if t == d7 {
		goto as
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ix {
		goto as
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iy
	if iy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iz
	nr = m.G5
	cQ = b
	cR = nq
	cS = nr
	cT = c
	cU = ap
	cV = iz
	cW = d7
	goto bN
ce:
	it = m.T0[bm].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if it != 0 {
		iA = aq
		cA = it
		goto cg
	}
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto m
	}
	nn = m.G30
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn3723(m, iu, no)
	a = m.M
	if np == 0 {
		goto dJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aD:
	*(*int32)(unsafe.Add(a, uint32(d5))) = is + 1
	d6 = d5
	goto aE
cf:
	if ip <= aq {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(E+aq<<2+16)))
	ir = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ir {
		d6 = d4
		goto aE
	}
	is = ir
	d5 = d4
	goto aD
cj:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iF + 1
dK:
	iG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iG + 1
dL:
	d8 = 1
	d9 = b + 64
	iH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iH {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iI
	if iI != 0 {
		ar = bn
		Y = bo
		cB = d9
		cC = d8
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = bn
	Y = bo
	cB = d9
	cC = d8
	goto T
ck:
	F = m.Env.PyFloat_FromDouble(m, ep)
	a = m.M
	if F == 0 {
		jd = ea
		je = u
		goto bm
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nv = m.G22
	if iO != nv {
		goto dM
	}
	nw = m.G5
	if F == nw {
		goto dN
	}
	nY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nZ = *(*float64)(unsafe.Add(a, uint32(u)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_mul(nY, nZ))
	a = m.M
	Z = nx
at:
	if Z != 0 {
		goto dO
	}
	br = F
	bs = ea
	bt = u
	bu = cA
	goto aH
dM:
	nz = m.G25
	if iO != nz {
		goto dP
	}
	nA = Fn3864(m, u, F)
	a = m.M
	Z = nA
	goto at
dN:
	ny = Fn3863(m, u)
	a = m.M
	Z = ny
	goto at
dP:
	nB = m.Env.PyNumber_Multiply(m, u, F)
	a = m.M
	Z = nB
	goto at
dO:
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		goto bo
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iQ
	if iQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iR {
		goto bp
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iS
	if iS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nD = m.G28
	if nC == nD {
		goto dQ
	}
	bp = as
	iX = -2147483647
	aV = 0
	iY = io
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aa = Fn3687(m, bp, iY, iX)
	a = m.M
	if aV == 0 {
		goto au
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto bq
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i3 {
		goto br
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i4
	if i4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	if aa == cE {
		goto bs
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+52))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+56))
	if i7 == 0 {
		goto bt
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 == 0 {
		goto bt
	}
	nE = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, z, aa)
	a = m.M
	G = nE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		jd = aa
		je = cE
		goto bm
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto bv
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bv:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nI = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if nI <= ec {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ec + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nJ+ec<<2))) = G
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	E = nL
	aq = iA
	t = cA
	goto cd
dQ:
	cD = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iT + 1
dT:
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = iU + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	iV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iV {
		goto bx
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iW
	if iW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bx:
	bp = cD
	iX = 2
	aV = eb
	iY = b + 64
	goto dR
bs:
	goto dI
bt:
	if i6 == 0 {
		goto dV
	}
	nF = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	if nF != 0 {
		nG = Fn3848(m, z, aa)
		a = m.M
		G = nG
		goto bu
	}
dV:
	nH = Fn3849(m, z, aa)
	a = m.M
	G = nH
	goto bu
dS:
	nK = m.Env.PyList_Append(m, bq, G)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jb {
		goto by
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jc
	if jc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
by:
	if nK != 0 {
		goto bs
	}
	goto bw
	goto bw
}
func Fn6286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, b, ax, dr, W, a3, ay, a4, az, a5, aA, a6, aB, a7, ds, dt int32
	var aC, a8, aD, a9, aE, ba, aF, bb, X, du, dv, dw, dx, dy, bc, bd int32
	var aG, be, aH, dz, bf, bg, aI, D, E, dA, dB, dC, dD, bh, bi, bj int32
	var bk, aJ, dE, c, dF, dG, dH, I, dI, p, bl, bm, dJ, bn, dK, bo int32
	var dL, dM, q, dN, bp, dO, bq, dP, dQ, F, br, bs, bt, bu, dR, dS int32
	var Y, dT, bv, dU, dV, r, dW, bw, dX, bx, dY, dZ, v, by, bz, bA int32
	var bB, bC, bD, bE, bF, f, d0, bG, d1, bH, d2, d3, g, bI, d4, aK int32
	var bJ, d5, J, aL, bK, aM, bL, bM, bN, bO, K, bP, aN, aO, aP, d6 int32
	var d7, aQ, bQ, d8, d9, ea, eb, aR, ec, bR, ed, ee, d, ef, bS, eg int32
	var bT, eh, ei, Z, h, bU, ej, ek, bV, aa, bW, el, em, en, eo, ab int32
	var bX, bY, bZ, b0, b1, b2, ep, eq, er, es, et, b3, eu, ev, L, b4 int32
	var ac, N, b5, b6, b7, b8, ew, ex, i, ey, b9, ez, ca, eA, eB, w int32
	var aS, O, eC, eD, k, cb, cc, eE, eF, cd, ce, cf, eG, ad, aT, cg int32
	var e, aU, eH, ch, ci, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ae, eT, af, aV, cj, o, ck, eU, eV, eW, cl, P, cm, cn, eX, eY int32
	var aW, aX, co, cp, cq, cr, cs, aY, Q, ct, R, cu, cv, cw, cx, ag int32
	var aZ, cy, cz, eZ, cA, e0, cB, e1, e2, s, e3, cC, e4, cD, e5, e6 int32
	var l, cE, cF, cG, e7, e8, ah, cH, a0, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, j, cR, x, G, H, cS, cT, cU, a1, a2, S, ai, aj, cV int32
	var cW, cX, y, z, t, A, cY, cZ, ak, al, am, c0, c1, B, an, c2 int32
	var c3, c4, c5, u, c6, c7, C, n, ao, c8, c9, ap, da, db, aq, dc int32
	var dd, ar, de, df, T, as, e9, fa, fb, at, dg, dh, au, di, dj, av int32
	var dk, dl, aw, dm, dn, do, U, V int32
	var dp, fc, fd int64
	_, _, _ = dw, et, fb
	dq = m.G0
	b = dq - 144
	m.G0 = b
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	ax = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	fc = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	if l3 == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto D
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 67721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 21592
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, X+102398, b+16)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	do = m.G1
	Fn6151(m, do+67623, 167, do+1275)
	a = m.M
	U = 0
	V = b
j:
	m.G0 = V + 144
	return U
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 67721
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 21592
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, as+102398, b+48)
	a = m.M
	goto h
al:
	T = E + 2
	goto c
am:
	T = E + 3
	goto c
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if aJ == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if dE == 0 {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = m.G5
	I = m.Env.PySlice_New(m, dF, dG, dH)
	a = m.M
	if I == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	p = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bj, I)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if p == 0 {
		goto r
	}
	dJ = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bo == 0 {
		goto an
	}
	dL = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	q = dL
ao:
	if q != 0 {
		goto ap
	}
	j = 169
a:
	cR = m.G1
	Fn6151(m, cR+67623, j, cR+1275)
	a = m.M
	u = 0
d:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		C = u
		n = b
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		C = u
		n = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = u
	n = b
s:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if ao == 0 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+116))
	if ap == 0 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+120))
	if aq == 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+124))
	if ar == 0 {
		U = C
		V = n
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		U = C
		V = n
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		U = C
		V = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = C
	V = n
	goto j
J:
	bc = 0
	bd = (bc - l2) & 3
	if bd == bc {
		aI = l2
		goto aq
	}
	aG = b + 112 + l2<<2
	be = bd
	aH = l2
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dz == 0 {
		T = aH
		goto c
	}
	bf = aH + 1
	bg = be + -1
	if bg != 0 {
		aG = aG + 4
		be = bg
		aH = bf
		goto ar
	}
	aI = bf
aq:
	if uint32(l2+-1) < 3 {
		goto k
	}
	D = b + 112 + aI<<2
	E = aI
as:
	dA = *(*int32)(unsafe.Add(a, uint32(D)))
	if dA == 0 {
		T = E
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dB != 0 {
		goto at
	}
	T = E + 1
	goto c
ai:
	dx = m.G1
	dy = Fn6255(m, l3, a3, b+80, b+112, l2, W, dx+67721)
	a = m.M
	if dy < 0 {
		goto h
	}
	goto J
D:
	if l2 != 4 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a8 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	goto k
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	ds = m.G1
	dt = Fn6255(m, l3, a3, b+80, b+112, l2, W, ds+67721)
	a = m.M
	if dt < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto J
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	goto E
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	goto F
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	goto G
at:
	dC = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dC == 0 {
		goto al
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dD == 0 {
		goto am
	}
	bh = 4
	bi = E + bh
	if bi != bh {
		D = D + 16
		E = bi
		goto as
	}
	goto k
aC:
	c5 = m.G1
	Fn6151(m, c5+67623, aj, c5+1275)
	a = m.M
	u = 0
	goto d
l:
	if B == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	c4 = m.G1
	Fn6151(m, c4+67623, an, c4+1275)
	a = m.M
	u = 0
	goto d
K:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		B = ak
		an = am
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		B = ak
		an = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	B = ak
	an = am
	goto l
b:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if z == 0 {
		B = y
		an = A
		goto l
	}
	ak = y
	al = z
	am = A
	goto K
x:
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	cX = 0
	if ai == cX {
		goto aC
	}
	y = cX
	z = 0
	t = ai
	A = aj
	goto b
y:
	S = a1
	ai = 0
	aj = a2
	goto x
e:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if G != 0 {
		a1 = G
		a2 = H
		goto y
	}
	cU = m.G1
	Fn6151(m, cU+67623, H, cU+1275)
	a = m.M
	u = 0
	goto d
f:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		u = cO
		goto d
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	u = cQ
	goto d
O:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto f
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if N == 0 {
		goto aD
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[50])))
	i = Fn6147(m, ex)
	a = m.M
	if i != 0 {
		goto aE
	}
	j = 171
	goto a
m:
	N = base.B2i32(0 < ac)
	goto g
z:
	if L == 0 {
		N = aK
		goto g
	}
	if J&2 != 0 {
		goto aF
	}
	b4 = L
aG:
	ac = b4
	goto m
aH:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = eu - ev
	goto z
r:
	b3 = m.G1
	Fn6151(m, b3+67623, 168, b3+1275)
	a = m.M
	C = 0
	n = b
	goto s
H:
	ep = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	eq = m.G1
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, eq+60018, b)
	a = m.M
	goto r
an:
	dM = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	q = dM
	goto ao
ap:
	dN = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[51])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bq == 0 {
		goto aI
	}
	dP = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, q, bp)
	a = m.M
	F = dP
aJ:
	if F != 0 {
		goto aK
	}
	x = q
	G = 0
	H = 169
	goto e
aI:
	dQ = m.Env.PyObject_GetAttr(m, q, bp)
	a = m.M
	F = dQ
	goto aJ
aK:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if F != dR {
		goto aL
	}
	dT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[49])))
	if Y == 0 {
		goto aM
	}
	dU = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	r = dU
aN:
	if r != 0 {
		goto aO
	}
	j = 170
	goto a
aL:
	ec = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
	if Y == 0 {
		goto aP
	}
	ed = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	d = ed
aQ:
	if d != 0 {
		goto aR
	}
	j = 174
	goto a
aM:
	dV = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	r = dV
	goto aN
aO:
	dW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[53])))
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bx == 0 {
		goto aS
	}
	dY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, r, bw)
	a = m.M
	v = dY
aT:
	if v != 0 {
		goto aU
	}
	a1 = r
	a2 = 170
	goto y
aS:
	dZ = m.Env.PyObject_GetAttr(m, r, bw)
	a = m.M
	v = dZ
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bA = 0
	bB = m.Env.PyObject_Size(m, v)
	a = m.M
	if bB == -1 {
		x = v
		G = bA
		H = 170
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bE = 170
	bF = m.Env.PyObject_Size(m, p)
	a = m.M
	if bF == -1 {
		j = bE
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, bF+bB)
	a = m.M
	if f == 0 {
		j = bE
		goto a
	}
	d0 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[54])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bH == 0 {
		goto aV
	}
	d2 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	g = d2
aW:
	bI = 170
	if g == 0 {
		x = f
		G = bA
		H = bI
		goto e
	}
	d4 = m.G5
	if f == d4 {
		goto V
	}
	aK = 0
	if f == g {
		N = aK
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = m.G25
	if bJ != d5 {
		goto aX
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J != aL {
		goto aY
	}
	K = int32(uint32(J) >> 3)
aZ:
	if K == 0 {
		N = aK
		goto g
	}
	if K == 1 {
		goto aH
	}
	bP = K<<2 + 8
	aN = K
	aO = f + bP
	aP = g + bP
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = d6 - d7
	if uint32(aN) < 2 {
		L = aQ
		goto z
	}
	bQ = -4
	if aQ == 0 {
		aN = aN + -1
		aO = aO + bQ
		aP = aP + bQ
		goto a0
	}
	L = aQ
	goto z
aV:
	d3 = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	g = d3
	goto aW
W:
	if 0 <= aR {
		N = aR
		goto g
	}
	x = f
	G = g
	H = bI
	goto e
V:
	ea = m.Env.PyObject_RichCompare(m, f, g, int32(4))
	a = m.M
	eb = Fn6148(m, ea)
	a = m.M
	aR = eb
	goto W
aX:
	d8 = m.G22
	if bJ != d8 {
		goto V
	}
	d9 = Fn6269(m, f, g)
	a = m.M
	aR = d9
	goto W
aY:
	bK = 3
	aM = J & bK
	bL = aL & bK
	if !(uint32(aM) <= uint32(bL)) {
		ac = -1
		goto m
	}
	if !(uint32(bL) <= uint32(aM)) {
		ac = 1
		goto m
	}
	bM = 3
	bN = int32(uint32(J) >> (uint(bM) % 32))
	bO = (bN - int32(uint32(aL)>>(uint(bM)%32))) * (1 - aM)
	if bO != 0 {
		ac = bO
		goto m
	}
	K = bN
	goto aZ
aP:
	ee = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	d = ee
	goto aQ
aR:
	ef = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[49])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bT == 0 {
		goto a1
	}
	eh = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	Z = eh
a2:
	if Z != 0 {
		goto a3
	}
	a1 = d
	a2 = 174
	goto y
a1:
	ei = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	Z = ei
	goto a2
a3:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		x = Z
		G = d
		H = 174
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G12
	if ej != ek {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV <= aa {
		goto X
	}
	if aa <= bV>>1 {
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa + 1
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(el+aa<<2))) = h
n:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto f
	}
	cN = h
	goto O
a5:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), int32(0))
	a = m.M
	if ab != 0 {
		goto a7
	}
	S = d
	ai = h
	aj = 174
	goto x
X:
	em = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= em {
		goto n
	}
	S = d
	ai = h
	aj = 174
	goto x
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto n
aF:
	b4 = 0 - L
	goto aG
aD:
	eZ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[49])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cB == 0 {
		goto a8
	}
	e1 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	s = e1
a9:
	if s != 0 {
		goto ba
	}
	j = 172
	goto a
aE:
	ey = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[54])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if ca == 0 {
		goto bb
	}
	eA = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	w = eA
bc:
	aS = 0
	O = 171
	if w != 0 {
		goto bd
	}
	y = 0
	z = aS
	t = i
	A = O
	goto b
bb:
	eB = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	w = eB
	goto bc
bd:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[56])))
	k = Fn6267(m, w, eD)
	a = m.M
	if k == 0 {
		y = 0
		z = w
		t = i
		A = O
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G25
	if eE != eF {
		goto be
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if cd <= 1073741823 {
		goto bf
	}
	e = k
A:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G11
	if aU != eH {
		goto bg
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch <= 1073741823 {
		goto bh
	}
	o = e
B:
	ck = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	eW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	P = Fn6268(m, b+80, eW+33, cl<<25>>31+int32(uint32(cl)>>2)&7)
	a = m.M
	if P == 0 {
		y = o
		z = aS
		t = i
		A = O
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G28
	if eX == eY {
		goto bi
	}
	cs = b + 140
	aY = 0
	Q = i
	ct = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	R = Fn6158(m, Q, cs, ct)
	a = m.M
	Fn6137(m, aY)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	ag = 171
	if R == 0 {
		j = ag
		goto a
	}
	aZ = 0
	Fn6192(m, R, aZ, aZ, aZ)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		j = ag
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	if cz != 0 {
		j = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	j = ag
	goto a
ad:
	if 1073741823 < aT {
		e = ad
		goto A
	}
	cg = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		e = ad
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = ad
	goto A
be:
	cf = m.Env.PyNumber_Long(m, k)
	a = m.M
	if cf == 0 {
		y = k
		z = aS
		t = i
		A = O
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = cf
	aT = eG
	goto ad
bf:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	ad = k
	aT = ce
	goto ad
ae:
	if 1073741823 < aV {
		o = af
		goto B
	}
	cj = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		o = af
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = af
	goto B
bg:
	eI = m.G25
	if aU != eI {
		goto bk
	}
	eJ = m.G25
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ae = eL
af:
	if ae != 0 {
		goto bl
	}
	y = 0
	z = e
	t = i
	A = O
	goto b
bh:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	af = e
	aV = ci
	goto ae
bk:
	eM = m.G22
	if aU == eM {
		eN = m.G22
		eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
		eP = m.T0[eO].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eP
		goto af
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[59])))
	eS = m.Env.PyObject_Format(m, e, eR)
	a = m.M
	ae = eS
	goto af
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	af = ae
	aV = eT
	goto ae
bi:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = co + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cp {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cp + 1
bn:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cs = b + 136
	aY = aX
	Q = aW
	ct = 2
	goto bj
a8:
	e2 = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	s = e2
	goto a9
ba:
	e3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[53])))
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cD == 0 {
		goto bo
	}
	e5 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, cC)
	a = m.M
	l = e5
bp:
	if l != 0 {
		goto bq
	}
	ak = 0
	al = s
	am = 172
	goto K
bo:
	e6 = m.Env.PyObject_GetAttr(m, s, cC)
	a = m.M
	l = e6
	goto bp
bq:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cG + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	ah = m.Env.PyObject_VectorcallMethod(m, e8, b+80, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto C
	}
	a0 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		cJ = a0
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI
bs:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ah == 0 {
		j = 172
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto f
	}
	cN = ah
	goto O
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, it, b, c, iu, iv, bE, cF, iw, ix, iy, cG, cH, iz, bF, iA int32
	var ao, cI, cJ, iB, iC, iD, cK, h, cL, iE, bG, iF, ap, cM, cN, iG int32
	var iH, iI, cO, bH, cP, cQ, bI, iJ, iK, iL, cR, iM, iN, iO, iP, aq int32
	var T, iQ, r, cS, cT, s, cU, cV, iR, bJ, iS, ar, cW, cX, iT, iU int32
	var iV, cY, t, cZ, iW, bK, iX, as, c0, c1, iY, iZ, i0, c2, U, i1 int32
	var i2, bL, c3, c4, c5, c6, c7, c8, bM, i3, i4, a8, bN, c9, da, db int32
	var dc, dd, at, de, df, i5, a9, dg, dh, di, dj, bO, dk, dl, au, dm int32
	var dn, do, i6, dp, bP, i7, dq, i8, i9, E, ba, dr, ja, bQ, jb, av int32
	var ds, dt, jc, jd, je, du, F, dv, jf, jg, bb, bc, bd, bR, dw, dx int32
	var dy, dz, dA, dB, jh, bS, ji, aw, dC, dD, jj, jk, jl, dE, bT, u int32
	var dF, jm, bU, jn, ax, dG, dH, jo, jp, jq, dI, g, jr, js, jt, dJ int32
	var ju, dK, jv, dL, bV, dM, jw, dN, jx, jy, dO, dP, jz, jA, dQ, jB int32
	var dR, dS, jC, jD, dT, dU, jE, jF, dV, jG, dW, jH, dX, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, dY, jS, jT, jU, V, dZ, bW, be, ay int32
	var az, d0, d1, G, d2, d3, jV, bX, jW, aA, d4, d5, jX, jY, jZ, d6 int32
	var W, j0, j1, aB, d7, d8, d9, ea, eb, j2, j3, bf, bY, ec, ed, ee int32
	var ef, eg, X, eh, ei, j4, ej, ek, el, em, en, eo, bZ, ep, eq, b0 int32
	var b1, j5, Y, j6, er, j7, es, j8, j9, v, et, ka, eu, b2, kb, ev int32
	var kc, kd, ew, bg, ex, ey, ke, ez, b3, kf, eA, kg, kh, H, b4, ki int32
	var eB, b5, kj, eC, kk, kl, I, eD, eE, eF, eG, eH, eI, km, kn, Z int32
	var eJ, b6, eK, eL, bh, eM, ko, kp, kq, bi, kr, ks, aa, eN, eO, eP int32
	var eQ, eR, bj, kt, b7, ku, eS, eT, kv, eU, kw, kx, eV, eW, ky, eX int32
	var eY, b8, kz, eZ, kA, kB, e0, e1, kC, e2, e3, b9, kD, e4, kE, kF int32
	var e5, e6, ca, cb, kG, kH, w, kI, kJ, cc, cd, e7, e8, e9, fa, fb int32
	var aC, ce, fc, kK, J, fd, fe, kL, ff, cf, kM, fg, kN, kO, fh, cg int32
	var fi, fj, kP, kQ, ab, fk, fl, kR, kS, kT, fm, fn, K, fo, kU, bk int32
	var kV, fp, kW, fq, kX, kY, x, kZ, fr, ch, k0, fs, k1, k2, L, k3 int32
	var k4, k5, ac, ft, fu, fv, fw, bl, fx, fy, fz, fA, ci, fB, fC, k6 int32
	var aD, fD, fE, fF, bm, fG, fH, fI, bn, fJ, fK, k7, k8, k9, aE, aF int32
	var la, lb, aG, N, ad, fL, ae, fM, aH, bo, lc, ld, aI, le, fN, fO int32
	var cj, ck, fP, cl, lf, fQ, lg, lh, j, fR, fS, li, lj, lk, ll, fT int32
	var fU, aJ, fV, fW, af, fX, ag, fY, aK, bp, lm, ln, aL, lo, fZ, f0 int32
	var bq, br, f1, f2, f3, f4, f5, f6, lp, lq, lr, ls, bs, f7, lt, lu int32
	var y, lv, lw, cm, cn, f8, f9, ga, gb, ah, gc, bt, gd, co, lx, ly int32
	var O, ge, aM, gf, gg, gh, gi, gj, gk, gl, gm, lz, z, lA, lB, cp int32
	var cq, gn, gp, gq, gr, aN, cr, gs, gt, lC, lD, lE, aO, gu, gv, gw int32
	var gx, ai, aj, gy, gz, gA, gB, gC, cs, gD, gE, lF, aP, gF, gG, gH int32
	var bu, gI, gJ, gK, bv, gL, gM, lG, lH, lI, lJ, lK, lL, gN, bw, lM int32
	var bx, by, gO, gP, gQ, gR, gS, gT, P, gU, gV, lN, ct, lO, aQ, gW int32
	var gX, lP, lQ, lR, gY, cu, aR, lS, lT, lU, aS, gZ, g0, g1, g2, bz int32
	var g3, g4, g5, lV, cv, lW, aT, g6, g7, g8, lX, lY, lZ, g9, cw, aU int32
	var l3, ha, hb, hc, hd, Q, he, hf, l4, cx, l5, aV, hg, hh, l6, l7 int32
	var l8, hi, cy, hj, l9, cz, ma, aW, hk, hl, mb, mc, md, hm, cA, aX int32
	var hn, me, mf, mg, ho, hp, hq, aY, mh, mi, mj, aZ, hr, hs, ht, hu int32
	var cB, hv, hw, hx, hy, hz, hA, mk, hB, hC, a0, a1, a2, a3, ml, mm int32
	var mn, R, q, mo, mp, mq, a4, hD, mr, ms, ak, hE, mt, mu, mv, hF int32
	var a5, hG, hH, hI, hJ, hK, mw, mx, al, hL, my, hM, hN, hO, hP, a6 int32
	var hQ, mz, mA, am, hR, mB, mC, mD, hS, a7, hT, hU, hV, hW, hX, mE int32
	var mF, an, hY, mG, mH, mI, hZ, h0, h1, A, mJ, mK, mL, mM, mN, mO int32
	var B, mP, mQ, mR, mS, S, mT, mU, bA, h2, h3, h4, cC, h5, d, e int32
	var f, h6, h7, h8, h9, cD, C, k, l, n, D, o, p, bB, ia, ib int32
	var bC, ic, id, ie, ig, bD, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var mV, ir, mW, is int32
	var cE int64
	_ = jR
	i = 0
	it = m.G0
	b = it - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iu {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	default:
		is = i
	}
bl:
	m.G0 = b + 80
	return is
j:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	is = mW
	goto bl
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6414(m, l0)
	a = m.M
	goto j
b:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bB == 0 {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ia {
		goto q
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ib
	if ib != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bC == 0 {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ic {
		goto r
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = id
	if id != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	mV = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if mV == 0 {
		goto e
	}
	ir = m.G1
	Fn6520(m)
	a = m.M
	Fn6403(m, ir+92072, D, ir+848)
	a = m.M
	goto e
P:
	cD = 0
	C = h6
	k = h7
	l = cD
	n = h8
	D = h9
	o = cD
	p = cD
	goto b
a:
	h6 = d
	h7 = 0
	h8 = e
	h9 = f
	goto P
Q:
	d = l1
	e = 0
	f = 72
	goto a
R:
	h5 = 0
	C = l1
	k = h5
	l = h
	n = h5
	D = T
	o = s
	p = r
	goto b
y:
	d = l1
	e = 0
	f = 75
	goto a
S:
	cC = 0
	C = l1
	k = cC
	l = cC
	n = h2
	D = h3
	o = cC
	p = h4
	goto b
T:
	h6 = l1
	h7 = 0
	h8 = G
	h9 = 75
	goto P
k:
	d = l1
	e = 0
	f = bA
	goto a
f:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6531(m, l1, ml, mm, mn)
	a = m.M
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	mo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6382(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	mp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6382(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Fn6382(m, a3)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6382(m, mq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	Fn6382(m, a1)
	a = m.M
	Fn6382(m, a0)
	a = m.M
	Fn6382(m, q)
	a = m.M
	Fn6532(m, R, b+48, b+44, b+40)
	a = m.M
	Fn6522(m, R, b+52, b+56, b+60)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	hD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hD + 1
bm:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[65])))
	ak = Fn6397(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	hE = 98
	if ak == 0 {
		B = hE
		goto c
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	hF = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, mv, b+16, int32(-2147483645), hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn6382(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hG {
		goto U
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hH
	if hH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hI
	if a5 == hI {
		B = hE
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hJ {
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hK
	if hK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[63])))
	al = Fn6397(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	hL = 99
	if al == 0 {
		B = hL
		goto c
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hM = m.Env.PyObject_IsInstance(m, my, al)
	a = m.M
	if hM == -1 {
		B = hL
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hN {
		goto W
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hO
	if hO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	if hM == hP {
		goto bn
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	hQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hQ + 1
bo:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[64])))
	am = Fn6397(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	hR = 100
	if am == 0 {
		B = hR
		goto c
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	hS = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, mD, b+16, int32(-2147483645), hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn6382(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hT {
		goto X
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hU
	if hU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV
	if a7 == hV {
		B = hR
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hW {
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hX
	if hX == 0 {
		h1 = a7
		goto Y
	}
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6531(m, R, mJ, mK, mL)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6431(m, R, mM, mN, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	d = R
	e = A
	f = a2
	goto a
Z:
	hC = 0
	a0 = hC
	a1 = fR
	a2 = hB
	a3 = hC
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	gU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gU + 1
bp:
	gV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[61])))
	ct = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[65])))
	lO = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lN, ct, lO)
	a = m.M
	if aQ == 0 {
		goto bq
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = aQ
bs:
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aS = m.Env.PyObject_VectorcallMethod(m, lU, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	gZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gZ {
		goto aa
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g0
	if g0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	if aS == bz {
		g7 = bz
		goto ac
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g3 {
		goto ad
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g4
	if g4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ad:
	g5 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[61])))
	cv = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[63])))
	lW = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cv, lW)
	a = m.M
	if aT == 0 {
		goto bt
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = aT
bv:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ha = m.Env.PyObject_IsInstance(m, l3, aU)
	a = m.M
	if ha == -1 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hb {
		goto af
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hc
	if hc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
af:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hd
	if ha == hd {
		goto bw
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	he = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < he {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = he + 1
bx:
	hf = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[61])))
	cx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[64])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, l4, cx, l5)
	a = m.M
	if aV == 0 {
		goto by
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hg + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aY = aV
bA:
	mh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	aZ = m.Env.PyObject_VectorcallMethod(m, mj, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	hr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ht {
		goto ah
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hu
	if hu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	if aZ == cB {
		hy = cB
		goto ai
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hv {
		goto m
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hw
	if hw != 0 {
		goto m
	}
	hx = aZ
bB:
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
m:
	hz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < hA {
		goto e
	}
	mk = m.G5
	*(*int32)(unsafe.Add(a, uint32(mk))) = hA + 1
	goto e
h:
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gN)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(gN))) = lM
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gO {
		goto z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gP
	if gP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bx == 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto g
bC:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lL
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
aj:
	if aP == 0 {
		goto B
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gF {
		goto B
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gG
	if gG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gH
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bu == gH {
		goto C
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gI {
		goto C
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gJ
	if gJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
C:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gK
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bv == gK {
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto D
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto h
bD:
	gz = Fn6519(m, l0, aO, b+76)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gA {
		goto ak
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB
	if gB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	if gz == 1 {
		goto bC
	}
	gC = 0
	if gz != 0 {
		a0 = gw
		a1 = gC
		a2 = gx
		a3 = gC
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = lF
	goto aj
d:
	gy = 0
	a0 = ai
	a1 = gy
	a2 = aj
	a3 = gy
	goto f
i:
	Fn6382(m, aF)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6382(m, la)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6382(m, lb)
	a = m.M
	Fn6382(m, aE)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if aG == N {
		aH = N
		bo = N
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	fL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL + 1
bE:
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae != 0 {
		goto bF
	}
	aH = ad
	bo = 0
E:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[67])))
	aI = Fn6397(m, ld)
	a = m.M
	if aI != 0 {
		goto bG
	}
	ai = N
	aj = 90
	goto d
bH:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k9
	Fn6424(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
am:
	if aD == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fF
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bm == fF {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
G:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto g
bI:
	ku = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[68])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kv)+76))
	if eU == 0 {
		goto bJ
	}
	kw = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, Y, eS, eT)
	a = m.M
	eV = kw
bK:
	eW = 0
	if eW <= eV {
		goto bL
	}
	d = l1
	e = eW
	f = 82
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto e
bM:
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto an
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	dy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[61])))
	bS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[62])))
	ji = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jh, bS, ji)
	a = m.M
	if aw == dA {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	u = aw
bP:
	dF = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[61])))
	bU = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[69])))
	jn = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jm, bU, jn)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		g = ax
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG + 1
	g = ax
ap:
	jr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	js = m.G25
	if jr != js {
		goto bR
	}
	jt = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = m.G25
	if dJ != ju {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dK) {
		goto bS
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = jv * (1 - dK&3)
	if dL != 0 {
		goto bT
	}
	bV = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dM < 1073741824 {
		bW = dM
		be = bV
		goto K
	}
	ay = bV
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = ay
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d2 + 1
bV:
	d3 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[61])))
	bX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[65])))
	jW = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jV, bX, jW)
	a = m.M
	if aA == 0 {
		goto bW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		W = aA
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	W = aA
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aB = m.Env.PyObject_VectorcallMethod(m, j1, b+16, int32(-2147483646), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	eb = 75
	if aB == 0 {
		bA = eb
		goto k
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j3 = m.G28
	if j2 == j3 {
		goto bX
	}
	eg = u
	X = 0
	eh = b + 20
	ei = -2147483646
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	j4 = Fn6398(m, eg, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j4
	if X == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	el = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ep = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aw:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b1 == b0 {
		d = l1
		e = b0
		f = eb
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j5 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b1 == j5 {
		goto bI
	}
	j6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[71])))
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	es = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if es == 0 {
		goto bZ
	}
	j8 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, Y, er)
	a = m.M
	v = j8
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	et = 77
	if v == 0 {
		bA = et
		goto k
	}
	ka = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[71])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kb)+76))
	if ev == 0 {
		goto b1
	}
	kc = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, b2, eu, v)
	a = m.M
	ew = kc
b2:
	bg = 0
	if ew < bg {
		d = l1
		e = bg
		f = et
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	ke = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[72])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eA == 0 {
		goto b3
	}
	kg = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, b3, ez)
	a = m.M
	H = kg
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	b4 = 78
	if H == 0 {
		d = l1
		e = bg
		f = b4
		goto a
	}
	ki = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[71])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eC == 0 {
		goto b5
	}
	kk = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, b5, eB)
	a = m.M
	I = kk
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if I == 0 {
		d = l1
		e = bg
		f = b4
		goto a
	}
	eD = 0
	eE = Fn6529(m, H, I)
	a = m.M
	if eE < eD {
		d = l1
		e = eD
		f = b4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		goto ay
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	if eG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eH {
		goto az
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eI
	if eI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	if eE == 0 {
		goto b7
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[67])))
	Z = Fn6397(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	eJ = 79
	if Z == 0 {
		bA = eJ
		goto k
	}
	b6 = 0
	Fn6436(m, Z, b6, b6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = l1
	e = b6
	f = eJ
	goto a
n:
	bR = 0
	C = l1
	k = bR
	l = bb
	n = bc
	D = bd
	o = bR
	p = bR
	goto b
aB:
	T = 72
	iQ = m.G25
	r = m.Env.PyNumber_Or(m, iQ, aq)
	a = m.M
	if r != 0 {
		goto b8
	}
	bb = h
	bc = 0
	bd = T
	goto n
bk:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cE
	iM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cE
	iO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iO
	if l2 != 0 {
		aP = cR
		goto aj
	}
	ai = 0
	aj = 94
	goto d
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	if l2 != 0 {
		aD = cQ
		goto am
	}
	aE = bI
	aF = bI
	goto i
bi:
	if l2 != 0 {
		goto b9
	}
	d = l1
	e = 0
	f = 80
	goto a
bh:
	iv = m.G5
	if l2 == iv {
		goto ca
	}
	bE = 0
	cF = 71
	if l2 == bE {
		d = l1
		e = bE
		f = cF
		goto a
	}
	iw = m.G1
	ix = m.G15
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	m.Env.PyErr_SetString(m, iy, iw+56199)
	a = m.M
	d = l1
	e = bE
	f = cF
	goto a
ca:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	cH = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[61])))
	bF = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[62])))
	iA = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bF, iA)
	a = m.M
	if ao == cG {
		goto cb
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		h = ao
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI + 1
	h = ao
aC:
	cL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[61])))
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[63])))
	iF = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iE, bG, iF)
	a = m.M
	if ap == 0 {
		goto cc
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = ap
	goto aB
cb:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ce
	}
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, cJ, iC)
	a = m.M
	if iD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	cK = Fn6406(m, bF)
	a = m.M
	if cK == 0 {
		goto Q
	}
	h = cK
	goto aC
cc:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto aD
	}
	iG = m.G17
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, cN, iH)
	a = m.M
	if iI != 0 {
		goto cf
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	bb = h
	bc = cO
	bd = 72
	goto n
aD:
	bH = Fn6406(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	if bH != 0 {
		aq = bH
		goto aB
	}
	bb = h
	bc = 0
	bd = 72
	goto n
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b9:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b7 = l2
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b7 = l2
	goto I
b8:
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto aE
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
cg:
	cV = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[64])))
	iS = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iR, bJ, iS)
	a = m.M
	if ar == 0 {
		goto ch
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		t = ar
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cW + 1
	t = ar
aF:
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[61])))
	bK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[73])))
	iX = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bK, iX)
	a = m.M
	if as == 0 {
		goto ci
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		U = as
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c0 + 1
	U = as
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	bL = m.Env.PyObject_VectorcallMethod(m, i2, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto aH
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto aI
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto aJ
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	if bL != 0 {
		goto cj
	}
	bM = 0
	C = l1
	k = bM
	l = h
	n = bM
	D = T
	o = bM
	p = r
	goto b
ch:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ck
	}
	iT = m.G17
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, cX, iU)
	a = m.M
	if iV == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	cY = Fn6406(m, bJ)
	a = m.M
	if cY == 0 {
		goto R
	}
	t = cY
	goto aF
ci:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aK
	}
	iY = m.G17
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto cl
	}
	C = l1
	k = t
	l = h
	n = 0
	D = T
	o = s
	p = r
	goto b
aK:
	c2 = Fn6406(m, bK)
	a = m.M
	if c2 != 0 {
		U = c2
		goto aG
	}
	C = l1
	k = t
	l = h
	n = 0
	D = T
	o = s
	p = r
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cj:
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i4 = m.G28
	if i3 == i4 {
		goto cm
	}
	dd = 0
	at = h
	de = b + 20
	df = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dd
	i5 = Fn6398(m, at, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == 0 {
		goto N
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aM:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto aN
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do == 0 {
		d = l1
		e = au
		f = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	i6 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[71])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dq == 0 {
		goto co
	}
	i8 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bP, dp)
	a = m.M
	E = i8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ba = 73
	if E == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	dr = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[61])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[64])))
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ja, bQ, jb)
	a = m.M
	if av == 0 {
		goto cq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		F = av
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
	F = av
aO:
	dv = 0
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = m.Env.PyObject_SetItem(m, jf, F, E)
	a = m.M
	if dv <= jg {
		goto bM
	}
	bb = F
	bc = dv
	bd = ba
	goto n
cm:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
cr:
	da = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < da {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
cs:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto aP
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	dd = a8
	at = bN
	de = b + 16
	df = 3
	goto cn
co:
	i9 = m.Env.PyObject_GetAttr(m, bP, dp)
	a = m.M
	E = i9
	goto cp
cq:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto ct
	}
	jc = m.G17
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dt, jd)
	a = m.M
	if je == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	du = Fn6406(m, bQ)
	a = m.M
	if du == 0 {
		d = l1
		e = au
		f = ba
		goto a
	}
	F = du
	goto aO
bN:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto aQ
	}
	jj = m.G17
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, dD, jk)
	a = m.M
	if jl != 0 {
		goto cu
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	d = l1
	e = dE
	f = 75
	goto a
aQ:
	bT = Fn6406(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	if bT == 0 {
		goto y
	}
	u = bT
	goto bP
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
bQ:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cv
	}
	jo = m.G17
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dH, jp)
	a = m.M
	if jq == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dI = Fn6406(m, bU)
	a = m.M
	if dI == 0 {
		goto y
	}
	g = dI
	goto ap
K:
	*(*int32)(unsafe.Add(a, uint32(be))) = bW + 1
	ay = be
	goto L
aR:
	h2 = dZ
	h3 = 75
	h4 = g
	goto S
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	if V != 0 {
		az = V
		goto bU
	}
	dZ = 0
	goto aR
cw:
	jU = m.Env.PyLong_FromSsize_t(m, dO|dL)
	a = m.M
	V = jU
	goto o
bR:
	jS = m.G5
	jT = m.Env.PyNumber_Or(m, g, jS)
	a = m.M
	V = jT
	goto o
J:
	dT = *(*int32)(unsafe.Add(a, uint32(dJ)+48))
	if dT == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+60))
	if dU == 0 {
		goto p
	}
	jE = m.G42
	jF = m.G5
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, g, jF)
	a = m.M
	if jE != dV {
		V = dV
		goto o
	}
	jG = m.G42
	dW = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < dW {
		goto p
	}
	jH = m.G42
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = dX
	if dX != 0 {
		goto p
	}
	jI = m.G42
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+12))
	jL = m.G5
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jK
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+102789, b)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = dY
	goto aR
aS:
	jB = m.G25
	dR = *(*int32)(unsafe.Add(a, uint32(jB)+48))
	if dR == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+60))
	if dS == 0 {
		goto J
	}
	jC = m.G5
	jD = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, g, jC)
	a = m.M
	V = jD
	goto o
bS:
	jz = m.G5
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+8)))
	if jA&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dQ {
		ay = g
		goto L
	}
	bW = dQ
	be = g
	goto K
bT:
	jw = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	if 15 < uint32(dN) {
		goto aS
	}
	jx = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	dO = jy * (1 - dN&3)
	if dO != 0 {
		goto cw
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dP {
		ay = g
		goto L
	}
	bW = dP
	be = g
	goto K
bW:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto cx
	}
	jX = m.G17
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, d5, jY)
	a = m.M
	if jZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	d6 = Fn6406(m, bX)
	a = m.M
	if d6 == 0 {
		goto T
	}
	W = d6
	goto ar
bX:
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ed + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	eg = bf
	X = bY
	eh = b + 16
	ei = 3
	goto bY
bZ:
	j9 = m.Env.PyObject_GetAttr(m, Y, er)
	a = m.M
	v = j9
	goto b0
b1:
	kd = m.Env.PyObject_SetAttr(m, b2, eu, v)
	a = m.M
	ew = kd
	goto b2
b3:
	kh = m.Env.PyObject_GetAttr(m, b3, ez)
	a = m.M
	H = kh
	goto b4
b5:
	kl = m.Env.PyObject_GetAttr(m, b5, eB)
	a = m.M
	I = kl
	goto b6
b7:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	ko = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kq
	bi = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[74])))
	aa = m.Env.PyObject_VectorcallMethod(m, ks, b+16, int32(-2147483644), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn6382(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	eN = 80
	if aa == bi {
		d = l1
		e = bi
		f = eN
		goto a
	}
	eO = Fn6519(m, l0, aa, b+76)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aU:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eR
	if eO == 1 {
		goto cB
	}
	bj = 0
	if eO != 0 {
		C = l1
		k = bj
		l = bj
		n = eR
		D = eN
		o = bj
		p = bj
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b7 = kt
	goto I
cB:
	Fn6424(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
bJ:
	kx = m.Env.PyObject_SetAttr(m, Y, eS, eT)
	a = m.M
	eV = kx
	goto bK
bL:
	ky = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[75])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(kz)+76))
	if eZ == 0 {
		goto cC
	}
	kA = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, b8, eX, eY)
	a = m.M
	e0 = kA
cD:
	e1 = 0
	if e1 <= e0 {
		goto cE
	}
	d = l1
	e = e1
	f = 83
	goto a
cC:
	kB = m.Env.PyObject_SetAttr(m, b8, eX, eY)
	a = m.M
	e0 = kB
	goto cD
cE:
	kC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[76])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if e4 == 0 {
		goto cF
	}
	kE = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, b9, e2, e3)
	a = m.M
	e5 = kE
cG:
	e6 = 0
	if e6 <= e5 {
		goto cH
	}
	d = l1
	e = e6
	f = 84
	goto a
cF:
	kF = m.Env.PyObject_SetAttr(m, b9, e2, e3)
	a = m.M
	e5 = kF
	goto cG
cH:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = 85
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[77])))
	w = Fn6397(m, kH)
	a = m.M
	if w == ca {
		d = l1
		e = ca
		f = cb
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kJ = m.G28
	if kI == kJ {
		goto cI
	}
	fb = b + 20
	aC = w
	ce = 0
	fc = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	kK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kK
	J = Fn6398(m, aC, fb, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn6382(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	if J == 0 {
		bA = cb
		goto k
	}
	kL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[78])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kM)+76))
	if fg == 0 {
		goto cK
	}
	kN = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, cf, ff, J)
	a = m.M
	fh = kN
cL:
	cg = 0
	if fh < cg {
		d = l1
		e = cg
		f = cb
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fi {
		goto aW
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fj
	if fj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aW:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[65])))
	ab = Fn6397(m, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	fk = 86
	if ab == 0 {
		d = l1
		e = cg
		f = fk
		goto a
	}
	fl = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kT = m.Env.PyObject_SetItem(m, kR, ab, kS)
	a = m.M
	if fl <= kT {
		goto cM
	}
	h2 = 0
	h3 = fk
	h4 = fl
	goto S
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e7 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e7 + 1
cN:
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e8 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = e8 + 1
cO:
	e9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	fb = b + 16
	aC = cc
	ce = cd
	fc = 2
	goto cJ
cK:
	kO = m.Env.PyObject_SetAttr(m, cf, ff, J)
	a = m.M
	fh = kO
	goto cL
cM:
	fm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn6530(m, l1, b+60, b+56, b+52)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fo {
		bk = K
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fo + 1
	kU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = kU
cP:
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[79])))
	kW = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto cQ
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, bk, fp)
	a = m.M
	x = kX
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x != 0 {
		goto cS
	}
	aE = K
	aF = 0
	goto i
cQ:
	kY = m.Env.PyObject_GetAttr(m, bk, fp)
	a = m.M
	x = kY
	goto cR
cS:
	kZ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[80])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k0 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fs == 0 {
		goto cT
	}
	k1 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ch, fr)
	a = m.M
	L = k1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		aE = K
		aF = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k3
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ac = m.Env.PyObject_VectorcallMethod(m, k5, b+16, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn6382(m, K)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto a0
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	if ac == bl {
		aE = bl
		aF = bl
		goto i
	}
	fx = Fn6519(m, l0, ac, b+76)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	if fx == 1 {
		goto bH
	}
	if fx != 0 {
		aE = 0
		aF = fA
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fB {
		goto a2
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fC
	if fC != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = k6
	goto am
cT:
	k2 = m.Env.PyObject_GetAttr(m, ch, fr)
	a = m.M
	L = k2
	goto cU
bF:
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fM {
		aH = ad
		bo = ae
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM + 1
	aH = ad
	bo = ae
	goto E
bG:
	le = Fn6437(m, aH, aI)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fN {
		goto a3
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fO
	if fO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a3:
	Fn6431(m, l1, aH, aG, bo)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	if le == cj {
		goto cV
	}
	ck = m.G1
	Fn6403(m, ck+91200, 89, ck+848)
	a = m.M
	Fn6522(m, l1, b+72, b+68, b+64)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[81])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fQ == 0 {
		goto cW
	}
	lg = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, cl, fP)
	a = m.M
	j = lg
cX:
	fR = 0
	fS = 91
	if j == fR {
		hB = fS
		goto Z
	}
	li = m.G23
	if j == li {
		goto a4
	}
	lj = m.G24
	if j == lj {
		goto a4
	}
	lk = m.G5
	if j != lk {
		goto cY
	}
a4:
	ll = m.G23
	f4 = base.B2i32(j == ll)
cZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	if f4 == 0 {
		goto c0
	}
	lp = m.Env.PyThreadState_Get(m)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6431(m, lp, lq, lr, ls)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	ai = bs
	aj = 92
	goto d
cV:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if aJ != 0 {
		goto c1
	}
	fW = 0
	aK = fW
	bp = fW
O:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[82])))
	aL = Fn6397(m, ln)
	a = m.M
	if aL != 0 {
		goto c2
	}
	ai = 0
	aj = 95
	goto d
cW:
	lh = m.Env.PyObject_GetAttr(m, cl, fP)
	a = m.M
	j = lh
	goto cX
cY:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fT <= fU {
		f4 = fU
		goto cZ
	}
	a0 = fT
	a1 = j
	a2 = fS
	a3 = 0
	goto f
c1:
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fX + 1
c3:
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if ag == 0 {
		aK = af
		bp = 0
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fY {
		aK = af
		bp = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY + 1
	aK = af
	bp = ag
	goto O
c2:
	lo = Fn6437(m, aK, aL)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto a6
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	Fn6431(m, l1, aK, aJ, bp)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	if lo == 0 {
		ai = bq
		aj = 89
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f1
	if br == f1 {
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		goto h
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto h
c0:
	f7 = 93
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[83])))
	y = Fn6397(m, lu)
	a = m.M
	if y == 0 {
		hB = f7
		goto Z
	}
	lv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lw = m.G28
	if lv == lw {
		goto c4
	}
	ah = y
	gc = b + 20
	bt = 0
	gd = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	co = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ly
	O = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[86])))
	if O == 0 {
		gk = ah
		gl = bt
		goto c6
	}
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ge + 1
c7:
	aM = m.Env.PyObject_Vectorcall(m, ah, gc, gd, O)
	a = m.M
	Fn6382(m, bt)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gf {
		goto a7
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gg
	if gg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		goto a8
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	if aM != 0 {
		goto c8
	}
	gj = 0
	gk = gj
	gl = gj
c6:
	a0 = gk
	a1 = 0
	a2 = f7
	a3 = gl
	goto f
c4:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f8 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f8 + 1
c9:
	f9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f9 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = f9 + 1
da:
	ga = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	ah = cm
	gc = b + 16
	bt = cn
	gd = 2
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		z = aM
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = lz
db:
	lA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lB = m.G28
	if lA == lB {
		goto dc
	}
	aN = z
	cr = 0
	gs = b + 16 | 4
	gt = -2147483645
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	lC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lE
	aO = Fn6398(m, aN, gs, gt)
	a = m.M
	Fn6382(m, cr)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gu {
		goto ba
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gv
	if gv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ba:
	gw = 0
	gx = 94
	if aO != 0 {
		goto bD
	}
	ai = gw
	aj = gx
	goto d
dc:
	cp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gn + 1
de:
	gp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp + 1
df:
	gq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gq {
		goto bb
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gr
	if gr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bb:
	aN = cp
	cr = cq
	gs = b + 16
	gt = 4
	goto dd
ai:
	d = l1
	e = hy
	f = 100
	goto a
bw:
	hj = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[61])))
	cz = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[64])))
	ma = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cz, ma)
	a = m.M
	if aW == 0 {
		goto dg
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hk {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hk + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = aW
di:
	hn = 0
	me = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mg = m.Env.PyObject_SetItem(m, me, aX, mf)
	a = m.M
	if mg < hn {
		hq = hn
		goto bc
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ho {
		goto m
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hp
	if hp == 0 {
		hx = aX
		goto bB
	}
	goto m
by:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bd
	}
	l6 = m.G17
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, hh, l7)
	a = m.M
	if l8 != 0 {
		goto dj
	}
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	d = l1
	e = hi
	f = 100
	goto a
ae:
	d = l1
	e = bz
	f = 99
	goto a
bt:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto be
	}
	lX = m.G17
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, g8, lY)
	a = m.M
	if lZ != 0 {
		goto dk
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	d = l1
	e = g9
	f = 99
	goto a
ac:
	d = l1
	e = g7
	f = 98
	goto a
bq:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto bf
	}
	lP = m.G17
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, gX, lQ)
	a = m.M
	if lR != 0 {
		goto dl
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	d = l1
	e = gY
	f = 98
	goto a
bf:
	cu = Fn6406(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	if cu != 0 {
		aR = cu
		goto bs
	}
	g7 = 0
	goto ac
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
be:
	cw = Fn6406(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	if cw == 0 {
		goto ae
	}
	aU = cw
	goto bv
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
bd:
	cy = Fn6406(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	if cy != 0 {
		aY = cy
		goto bA
	}
	hy = 0
	goto ai
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
bc:
	d = l1
	e = hq
	f = 102
	goto a
dg:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto bg
	}
	mb = m.G17
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, hl, mc)
	a = m.M
	if md != 0 {
		goto dm
	}
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hm
	d = l1
	e = hm
	f = 102
	goto a
bg:
	cA = Fn6406(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	if cA != 0 {
		aX = cA
		goto di
	}
	hq = 0
	goto bc
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
c:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6531(m, R, mP, mQ, mR)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6382(m, mS)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6382(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	mU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6382(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	d = R
	e = S
	f = B
	goto a
Y:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	goto l
bn:
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[64])))
	an = Fn6397(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	hY = 102
	if an == 0 {
		B = hY
		goto c
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mI = m.Env.PyObject_SetItem(m, mG, an, mH)
	a = m.M
	if mI < 0 {
		B = hY
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto l
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto l
	}
	h1 = an
	goto Y
}
func Fn9535(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, c, hT, cm, hU, hV, hW, cn, co, bj, bA, cp, cq, cr, cs, ct int32
	var cu, bB, hX, hY, hZ, h0, bC, bD, cv, h1, cw, bE, h2, cx, h3, cy int32
	var cz, cA, cB, cC, cD, cE, bF, l, aP, cF, cG, bG, h4, h5, ay, bk int32
	var am, h6, h7, cH, cI, h8, cJ, cK, bH, aQ, h9, ia, bI, bl, bJ, bK int32
	var bm, bn, bL, bM, bo, bN, ib, ic, cL, cM, bp, id, bq, cN, cO, ie int32
	var cP, cQ, bO, br, cR, ig, cS, cT, bP, bQ, cU, cV, cW, cX, cY, bR int32
	var cZ, ih, ii, ij, c0, D, ik, c1, az, il, c2, im, c3, in, c4, io int32
	var c5, ip, c6, iq, ir, c7, aR, c8, c9, da, db, is, it, dc, iu, iv int32
	var bS, iw, dd, ix, iy, iz, bT, iA, iB, iC, iD, bU, iE, iF, de, iG int32
	var iH, iI, iJ, iK, iL, iM, i, iN, iO, aA, df, dg, iP, iQ, iR, dh int32
	var di, aB, iS, iT, iU, iV, iW, iX, aC, dj, dk, iY, iZ, i0, dl, dm int32
	var bV, i1, i2, i3, i4, bW, i5, i6, i7, b, i8, dn, i9, ja, jb, aS int32
	var jc, bX, aD, jd, je, jf, aT, jg, jh, aU, do, dp, dq, dr, ji, ds int32
	var jj, jk, dt, an, du, jl, dv, jm, dw, dx, jn, jo, jp, dy, jq, jr int32
	var dz, dA, dB, dC, js, jt, dD, dE, dF, ju, jv, dG, dH, jw, jx, dI int32
	var dJ, dK, jy, jz, dL, aV, aE, jA, jB, E, jC, dM, jD, dN, jE, jF int32
	var ao, dO, dP, jG, jH, aW, F, dQ, dR, dS, dT, bY, jI, bZ, jJ, dU int32
	var jK, jL, jM, jN, G, dV, dW, jO, jP, jQ, dX, jR, jS, dY, bs, dZ int32
	var d0, jT, jU, d1, jV, jW, d2, H, d3, d4, d5, jX, jY, jZ, j0, j1 int32
	var b0, j2, j3, aF, d6, d7, j4, j5, ap, d8, d9, ea, j6, j7, j8, eb int32
	var j9, ka, ec, ed, ee, ef, bt, kb, kc, I, kd, eg, ke, eh, kf, kg int32
	var j, ei, ej, aq, k, kh, ki, ek, kj, kk, el, aG, em, kl, km, kn int32
	var en, eo, ko, kp, ep, kq, kr, eq, aH, er, ks, kt, ku, es, et, kv int32
	var kw, eu, kx, ky, ev, aI, ew, kz, kA, kB, ex, ey, kC, kD, ez, kE int32
	var kF, eA, aJ, eB, kG, kH, kI, eC, eD, kJ, kK, ar, eE, eF, eG, eH int32
	var kL, kM, J, kN, eI, kO, eJ, kP, kQ, aK, eK, eL, as, eM, eN, eO int32
	var eP, eQ, eR, eS, kR, kS, kT, eT, kU, kV, eU, eV, bu, eW, eX, kW int32
	var kX, kY, eY, b1, kZ, k0, k1, eZ, k2, k3, k4, k5, k6, k7, e0, b2 int32
	var k8, k9, la, e1, lb, lc, ld, le, lf, lg, e2, b3, lh, li, lj, e3 int32
	var lk, ll, lm, aL, aX, ln, lo, K, lp, e4, lq, e5, lr, ls, L, e6 int32
	var e7, e8, lt, lu, e9, lv, lw, fa, fb, N, lx, b4, ly, fc, lz, lA int32
	var lB, lC, aM, b5, fd, fe, at, ff, fg, fh, fi, lD, lE, lF, fj, lG int32
	var lH, fk, fl, fm, fn, lI, lJ, lK, fo, b6, lL, lM, lN, fp, lO, lP int32
	var lQ, bv, b7, lR, lS, O, lT, fq, lU, fr, lV, lW, aN, fs, ft, fu int32
	var lX, lY, au, fv, fw, lZ, l1, l2, fx, l3, l4, fy, fz, fA, fB, aY int32
	var o, fC, l5, l6, l7, l8, b8, fD, l9, ma, mb, aZ, mc, md, me, mf int32
	var s, mg, mh, b9, fE, a0, mi, mj, mk, fF, ml, mm, fG, fH, fI, fJ int32
	var fK, a1, mn, mo, mp, mq, P, mr, ms, mt, mu, fL, mv, mw, fM, fN int32
	var fO, fP, fQ, a2, mx, my, mz, mA, Q, mB, mC, mD, mE, fR, mF, mG int32
	var fS, fT, fU, fV, fW, a3, mH, mI, mJ, mK, R, mL, mM, mN, mO, fX int32
	var mP, mQ, fY, fZ, f0, f1, f2, a4, mR, mS, mT, mU, S, mV, mW, mX int32
	var mY, f3, mZ, m0, f4, f5, f6, f7, f8, a5, m1, m2, m3, m4, T, m5 int32
	var m6, m7, m8, f9, m9, na, ga, gb, gc, gd, ge, a6, nb, nc, nd, ne int32
	var U, nf, ng, nh, ni, gf, nj, nk, gg, gh, gi, gj, gk, a7, nl, nm int32
	var nn, no, V, np, nq, nr, ns, gl, nt, nu, gm, gn, gp, gq, gr, a8 int32
	var nv, nw, nx, ny, W, nz, nA, nB, nC, gs, nD, nE, gt, gu, gv, gw int32
	var gx, gy, nF, nG, av, nH, gz, gA, nI, nJ, nK, gB, gC, gD, gE, a9 int32
	var nL, nM, nN, nO, X, nP, nQ, ca, gF, gG, gH, nR, nS, nT, gI, gJ int32
	var ba, nU, nV, nW, nX, Y, nY, nZ, cb, gK, gL, gM, n0, n1, n2, gN int32
	var gO, bb, n3, n4, n5, n6, aw, n7, gP, gQ, n8, n9, oa, gR, gS, bc int32
	var ob, oc, od, oe, ax, of, gT, gU, og, oh, oi, gV, gW, bd, oj, ok int32
	var ol, om, Z, on, oo, cc, gX, gY, gZ, op, oq, or, g0, g1, os, ot int32
	var aO, g2, ou, ov, g3, g4, g5, cd, ow, ox, be, oy, oz, bf, g6, g7 int32
	var oA, oB, bw, g8, g9, ha, hb, aa, hc, hd, he, oC, oD, oE, hf, hg int32
	var oF, oG, oH, hh, hi, ab, ac, ad, ae, af, hj, p, q, r, ce, cf int32
	var bx, t, u, v, by, n, f, g, h, hk, cg, ch, hl, bg, bh, bi int32
	var ag, ah, ai, aj, ak, hm, hn, ho, hp, hq, hr, hs, w, al, x, y int32
	var z, A, B, C, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, oI, oJ, oK, ci, cj, hI, hJ, hK, hL, hM, d, e, oL int32
	var hN, oM, oN, ck, hO, bz, oO, hP, hQ, oP, oQ, oR, oS, oT, oU, hR int32
	var cl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, j1, k4, ld, lm, lQ, mg, mr, mB, mL, mV, m5, nf, np, nz, nH
	_, _, _, _, _ = nP, nY, n7, of, on
	hS = m.G0
	c = hS - 336
	m.G0 = c
	hT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[87])))
	if cm == 0 {
		goto aJ
	}
	if cm != l0 {
		goto aK
	}
	cl = 0
u:
	m.G0 = c + 336
	return cl
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cn + 1
aL:
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[87]))) = l0
	bj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[88]))) = bj
	bA = 0
	if bj != 0 {
		goto aM
	}
	d = bA
	e = 1
a:
	oL = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[87])))
	if hN == 0 {
		goto aN
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[88])))
	if d^1|base.B2i32(oN == 0) != 0 {
		bz = hN
		goto aO
	}
	ck = m.G1
	Fn9551(m, ck+34949, e, ck+1909)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[87])))
	if hO == 0 {
		goto g
	}
	bz = hO
aO:
	oO = m.G1
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[87]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hP {
		goto g
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hQ
	if hQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
g:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[87])))
	if oU != 0 {
		goto aP
	}
	hR = -1
aQ:
	cl = hR
	goto u
aK:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+99509)
	a = m.M
	cl = -1
	goto u
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cp + 1
aR:
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89]))) = cr
	if cr == 0 {
		d = bA
		e = 1
		goto a
	}
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[90]))) = ct
	if ct == 0 {
		d = bA
		e = 1
		goto a
	}
	cu = 0
	bB = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[89])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bB+82552, hY)
	a = m.M
	if !(cu <= hZ) {
		d = cu
		e = 1
		goto a
	}
	h0 = m.G7
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bC&-65536 == 51314688 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = int32(uint32(bC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+116))) = int32(uint32(bC)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 64424509443
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bD + 34954
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bD + 45249
	cv = c + 128
	h1 = m.Env.PyOS_snprintf(m, cv, int32(200), bD+66868, c+96)
	a = m.M
	cw = 1
	bE = 0
	h2 = m.Env.PyErr_WarnEx(m, bE, cv, cw)
	a = m.M
	if h2 < bE {
		d = bE
		e = cw
		goto a
	}
aS:
	cx = 0
	h3 = m.G1
	cy = m.Env.PyTuple_New(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[91]))) = cy
	if cy == 0 {
		d = cx
		e = 1
		goto a
	}
	cz = 0
	cA = m.G1
	cB = m.Env.PyBytes_FromStringAndSize(m, cA+102944, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[92]))) = cB
	if cB == 0 {
		d = cz
		e = 1
		goto a
	}
	cC = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+102944, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[93]))) = cE
	if cE == 0 {
		d = cC
		e = 1
		goto a
	}
	bF = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bF, int32(6338))
	a = m.M
	if l == bF {
		d = bF
		e = 1
		goto a
	}
	aP = l + 16
	cF = 0
	cG = cF
	bG = cF
aT:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+520400+bG))))
	ay = cG
	bk = h5 | 65280
	am = bG + 1
aU:
	if bk&1 == 0 {
		goto aV
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+520400+am))))
	*(*uint8)(unsafe.Add(a, uint32(aP+ay))) = uint8(h7)
	cH = 1
	bm = ay + cH
	bn = am + cH
aW:
	if 6338 <= uint32(bm) {
		goto aX
	}
	if bk&512 == 0 {
		cG = bm
		bG = bn
		goto aT
	}
	ay = bm
	bk = int32(uint32(bk) >> 1)
	am = bn
	goto aU
aX:
	if bn != 4183 {
		goto aY
	}
	bL = 0
	bM = bL
	bo = bL
	bN = bL
aZ:
	ib = m.G1
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib+519712+bo))))
	cL = ic & 4095
	cM = 0
	bp = m.Env.PyUnicode_DecodeUTF8(m, aP+bM, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bp
	if bp == cM {
		bq = bp
		goto v
	}
	if uint32(bN) < 28 {
		bq = bp
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, c+128)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bq = id
v:
	if bq != 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	hM = 1
a1:
	d = 0
	e = hM
	goto a
aV:
	cI = am + 2
	h8 = m.G1
	cJ = h8 + 520400 + am
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bH = cK & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto a2
	}
	bI = cI
	bl = aQ
	bJ = bH
x:
	bK = bl + 3
	if bK == 0 {
		goto a3
	}
	base.MemoryCopy(m, aP+ay, aP+(ay-(bJ+bl))+-3, bK)
a3:
	bm = bK + ay
	bn = bI
	goto aW
a2:
	if !(base.I32_extend8_s(aQ) < 0) {
		bI = cI
		bl = aQ & 31
		bJ = aQ<<2&384 + bH
		goto x
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+520400+am+2))))
	bI = am + 3
	bl = ia
	bJ = aQ<<7&16256 + bH
	goto x
y:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = hK
	e = hL
	goto a
aY:
	oI = m.G1
	oJ = m.G6
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.Env.PyErr_SetString(m, oK, oI+66037)
	a = m.M
	ci = 1
	cj = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hI {
		d = cj
		e = ci
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		d = cj
		e = ci
		goto a
	}
	hK = cj
	hL = ci
	goto y
a4:
	bO = cP
	br = -60
a5:
	cR = m.G1
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(cR+520336+br+60))))
	cS = ig & 1023
	cT = m.Env.PyBytes_FromStringAndSize(m, aP+bO, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+944548+br+876))) = cT
	if cT != 0 {
		goto a6
	}
	bP = 1
	bQ = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		d = bQ
		e = bP
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV == 0 {
		hK = bQ
		hL = bP
		goto y
	}
	d = bQ
	e = bP
	goto a
a0:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+944548+bo+192))) = bq
	cP = bM + cL
	cQ = bN + 1
	if cQ != 156 {
		bM = cP
		bo = bo + 4
		bN = cQ
		goto aZ
	}
	goto a4
a7:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bR = 192
a8:
	cZ = 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih+944548+bR)))
	ij = m.Env.PyObject_Hash(m, ii)
	a = m.M
	if ij == -1 {
		hM = cZ
		goto a1
	}
	c0 = bR + 4
	if c0 != 876 {
		bR = c0
		goto a8
	}
	D = 0
	ik = m.G1
	c1 = m.Env.PyLong_FromLong(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[94]))) = c1
	if c1 == D {
		d = D
		e = cZ
		goto a
	}
	az = 1
	il = m.G1
	c2 = m.Env.PyLong_FromLong(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[95]))) = c2
	if c2 == 0 {
		d = D
		e = az
		goto a
	}
	im = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[96]))) = c3
	if c3 == 0 {
		d = D
		e = az
		goto a
	}
	in = m.G1
	c4 = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[97]))) = c4
	if c4 == 0 {
		d = D
		e = az
		goto a
	}
	io = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[98]))) = c5
	if c5 == 0 {
		d = D
		e = az
		goto a
	}
	ip = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[99]))) = c6
	if c6 == 0 {
		d = D
		e = az
		goto a
	}
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq != 0 {
		goto c
	}
	ir = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ir
	c7 = 1
	aR = m.Env.PyTuple_Pack(m, c7, c+80)
	a = m.M
	if aR == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn9536(m, 0, c8+820128, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[100]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[100])))
	dc = it
ba:
	if dc != 0 {
		goto A
	}
a9:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto A
	}
	d = c7
	e = 1
	goto a
a6:
	cW = br + 4
	if cW != 0 {
		bO = bO + cS
		br = cW
		goto a5
	}
	goto a7
c:
	hH = 1
	d = hH
	e = hH
	goto a
A:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv != 0 {
		goto c
	}
	bS = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[100])))
	dd = Fn9536(m, iw, bS+820216, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101]))) = dd
	if dd != 0 {
		goto bc
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto c
	}
bc:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[102])))
	if iz == 0 {
		goto bd
	}
	bT = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[87])))
	iB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[103])))
	iC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[104])))
	iD = m.Env.PyObject_SetAttr(m, iA, iB, iC)
	a = m.M
	if iD < 0 {
		goto c
	}
bd:
	bU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bU == 0 {
		goto c
	}
	iE = m.G1
	iF = m.Env.PyDict_GetItemString(m, bU, iE+34954)
	a = m.M
	if iF != 0 {
		goto be
	}
	de = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[87])))
	iH = m.Env.PyDict_SetItemString(m, bU, de+34954, iG)
	a = m.M
	if iH < 0 {
		goto c
	}
be:
	iI = Fn9537(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn9538(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn9539(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn9540(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn9541(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	i = 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[105])))
	aA = Fn9542(m, iO)
	a = m.M
	if aA == 0 {
		d = i
		e = 8
		goto a
	}
	df = 0
	dg = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[88])))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105])))
	iR = m.Env.PyDict_SetItem(m, iP, iQ, aA)
	a = m.M
	if df <= iR {
		goto bf
	}
	f = 8
	g = aA
	h = df
b:
	hk = 0
	ag = f
	ah = g
	ai = h
	aj = hk
	ak = hk
h:
	hm = ag
	hn = ah
	ho = 0
	hp = ai
	hq = aj
	hr = ak
bg:
	hs = 0
	w = hm
	al = hn
	x = ho
	y = hp
	z = hq
	A = hs
	B = hr
	C = hs
j:
	ht = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ht {
		goto B
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hu
	if hu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if y == 0 {
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hv {
		goto l
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hw
	if hw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hx {
		goto m
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hy
	if hy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hz {
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hA
	if hA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hB {
		goto o
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hC
	if hC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hD {
		goto p
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hE
	if hE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if C == 0 {
		d = i
		e = w
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		d = i
		e = w
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		d = i
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = i
	e = w
	goto a
k:
	ag = bg
	ah = b
	ai = bh
	aj = 0
	ak = bi
	goto h
q:
	hl = 0
	ag = cg
	ah = b
	ai = hl
	aj = hl
	ak = ch
	goto h
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	aB = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = iX
	aC = Fn9543(m, c+128)
	a = m.M
	if aC == 0 {
		d = i
		e = 10
		goto a
	}
	dj = 0
	dk = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[88])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[112])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, aC)
	a = m.M
	if !(dj <= i0) {
		f = 10
		g = aC
		h = dj
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	bV = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[113])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[114])))
	i4 = m.Env.PyDict_SetItem(m, i1, i2, i3)
	a = m.M
	if !(0 <= i4) {
		d = i
		e = 15
		goto a
	}
	bW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[106])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[115])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[116])))
	b = Fn9544(m, i5, i6, i7)
	a = m.M
	if b == 0 {
		d = i
		e = 17
		goto a
	}
	i8 = m.G9
	dn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < dn {
		goto bh
	}
	i9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(i9))) = dn + 1
bh:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[117])))
	aS = 66
	jc = m.G9
	bX = 0
	aD = Fn9545(m, jb)
	a = m.M
	if aD == bX {
		bg = aS
		bh = bX
		bi = jc
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[113])))
	jf = m.G9
	aT = Fn9546(m, je)
	a = m.M
	if aT != 0 {
		goto bi
	}
	ab = aS
	ac = bX
	ad = 0
	ae = aD
	af = jf
i:
	hj = 0
	w = ab
	al = b
	x = hj
	y = ac
	z = ad
	A = ae
	B = af
	C = hj
	goto j
d:
	f = n
	g = b
	h = 0
	goto b
f:
	by = 0
	w = t
	al = b
	x = by
	y = u
	z = by
	A = by
	B = by
	C = v
	goto j
r:
	bx = 0
	w = 78
	al = b
	x = bx
	y = ce
	z = bx
	A = bx
	B = cf
	C = bx
	goto j
e:
	ag = p
	ah = b
	ai = q
	aj = r
	ak = 0
	goto h
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aD
	aU = Fn9547(m, jh, c+132, -2147483646)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto E
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	ji = m.G9
	if aU == 0 {
		cg = aS
		ch = ji
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aU
	ds = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[119])))
	dt = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dt
	an = m.Env.PyObject_VectorcallMethod(m, jk, c+128, int32(-2147483645), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		goto G
	}
	jl = m.G9
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = dv
	if dv != 0 {
		goto G
	}
	jm = m.G9
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
G:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
H:
	if an == 0 {
		n = aS
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jo = m.G9
	jp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[120])))
	if jn != jo {
		goto bj
	}
	jq = m.Env.PyDict_SetItem(m, b, dy, an)
	a = m.M
	dz = jq
bk:
	dA = 0
	if dz < dA {
		bg = aS
		bh = an
		bi = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	js = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jt = m.G9
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[121])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[122])))
	if js != jt {
		goto bl
	}
	ju = m.Env.PyDict_SetItem(m, b, dF, dE)
	a = m.M
	dG = ju
bm:
	dH = 0
	if dH <= dG {
		goto bn
	}
	f = 74
	g = b
	h = dH
	goto b
bj:
	jr = m.Env.PyObject_SetItem(m, b, dy, an)
	a = m.M
	dz = jr
	goto bk
bl:
	jv = m.Env.PyObject_SetItem(m, b, dF, dE)
	a = m.M
	dG = jv
	goto bm
bn:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jx = m.G9
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[123])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[124])))
	if jw != jx {
		goto bo
	}
	jy = m.Env.PyDict_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jy
bp:
	aV = 0
	if aV <= dL {
		goto bq
	}
	f = 75
	g = b
	h = aV
	goto b
bo:
	jz = m.Env.PyObject_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jz
	goto bp
bq:
	aE = 76
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[105])))
	E = Fn9546(m, jB)
	a = m.M
	if E == 0 {
		f = aE
		g = b
		h = aV
		goto b
	}
	jC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[125])))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dN == 0 {
		goto br
	}
	jE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, E, dM)
	a = m.M
	ao = jE
bs:
	if ao == 0 {
		bg = aE
		bh = aV
		bi = E
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[113])))
	aW = Fn9546(m, jH)
	a = m.M
	if aW == 0 {
		t = aE
		u = aV
		v = ao
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aW
	F = Fn9547(m, ao, c+132, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
K:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	bY = 0
	if F == bY {
		cg = aE
		ch = bY
		goto q
	}
	jI = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[126])))
	jJ = m.G5
	if bZ == jJ {
		goto bt
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(dU)+84))
	jL = m.G11
	if dU == jL {
		goto M
	}
	if jK&268435456 == 0 {
		goto M
	}
bt:
	jM = m.Env.PyNumber_Remainder(m, bZ, F)
	a = m.M
	G = jM
bu:
	if G == 0 {
		bg = aE
		bh = F
		bi = bY
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jP = m.G9
	jQ = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[127])))
	if jO != jP {
		goto bv
	}
	jR = m.Env.PyDict_SetItem(m, b, dX, G)
	a = m.M
	dY = jR
bw:
	bs = 0
	if dY < bs {
		t = aE
		u = bs
		v = G
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[127])))
	d1 = m.Env.PyObject_GetItem(m, b, jU)
	a = m.M
	if d1 != 0 {
		H = d1
		goto P
	}
	jV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[127])))
	d2 = Fn9546(m, jW)
	a = m.M
	if d2 != 0 {
		H = d2
		goto P
	}
	f = 77
	g = b
	h = 0
	goto b
br:
	jF = m.Env.PyObject_GetAttr(m, E, dM)
	a = m.M
	ao = jF
	goto bs
M:
	jN = m.Env.PyUnicode_Format(m, bZ, F)
	a = m.M
	G = jN
	goto bu
bv:
	jS = m.Env.PyObject_SetItem(m, b, dX, G)
	a = m.M
	dY = jS
	goto bw
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d4 == 0 {
		goto bx
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 != 0 {
		goto by
	}
bx:
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = jX
	jY = m.G1
	jZ = m.G15
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, jY+60018, c)
	a = m.M
	t = 77
	u = bs
	v = H
	goto f
by:
	b0 = 77
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[128])))
	aF = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, j3)
	a = m.M
	if aF == 0 {
		t = b0
		u = bs
		v = H
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[129])))
	ap = m.Env.PyNumber_Add(m, j5, aF)
	a = m.M
	if ap == 0 {
		d8 = 0
		ag = b0
		ah = b
		ai = aF
		aj = d8
		ak = d8
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
R:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G9
	j8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[130])))
	if j6 != j7 {
		goto bz
	}
	j9 = m.Env.PyDict_SetItem(m, b, eb, ap)
	a = m.M
	ec = j9
bA:
	ed = 0
	if ec < ed {
		t = b0
		u = ed
		v = ap
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	bt = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[105])))
	I = Fn9546(m, kc)
	a = m.M
	if I != 0 {
		goto bB
	}
	ce = bt
	cf = 0
	goto r
bz:
	ka = m.Env.PyObject_SetItem(m, b, eb, ap)
	a = m.M
	ec = ka
	goto bA
bB:
	kd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[131])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eh == 0 {
		goto bC
	}
	kf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, I, eg)
	a = m.M
	j = kf
bD:
	if j == 0 {
		ce = bt
		cf = I
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	aq = 93
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = aq
		q = bt
		r = j
		goto e
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[122])))
	ek = m.Env.PyObject_GetItem(m, b, ki)
	a = m.M
	if ek != 0 {
		aG = ek
		goto bE
	}
	kj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[122])))
	el = Fn9546(m, kk)
	a = m.M
	if el == 0 {
		ag = aq
		ah = b
		ai = bt
		aj = j
		ak = k
		goto h
	}
	aG = el
bE:
	em = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[132])))
	kn = m.Env.PyDict_SetItem(m, k, km, aG)
	a = m.M
	if kn < em {
		ab = aq
		ac = em
		ad = j
		ae = aG
		af = k
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[124])))
	ep = m.Env.PyObject_GetItem(m, b, kp)
	a = m.M
	if ep != 0 {
		aH = ep
		goto bF
	}
	kq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[124])))
	eq = Fn9546(m, kr)
	a = m.M
	if eq == 0 {
		goto V
	}
	aH = eq
bF:
	er = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[133])))
	ku = m.Env.PyDict_SetItem(m, k, kt, aH)
	a = m.M
	if ku < er {
		ab = aq
		ac = er
		ad = j
		ae = aH
		af = k
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[127])))
	eu = m.Env.PyObject_GetItem(m, b, kw)
	a = m.M
	if eu != 0 {
		aI = eu
		goto bG
	}
	kx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[127])))
	ev = Fn9546(m, ky)
	a = m.M
	if ev == 0 {
		goto X
	}
	aI = ev
bG:
	ew = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[134])))
	kB = m.Env.PyDict_SetItem(m, k, kA, aI)
	a = m.M
	if kB < ew {
		ab = aq
		ac = ew
		ad = j
		ae = aI
		af = k
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Y:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[130])))
	ez = m.Env.PyObject_GetItem(m, b, kD)
	a = m.M
	if ez != 0 {
		aJ = ez
		goto bH
	}
	kE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[130])))
	eA = Fn9546(m, kF)
	a = m.M
	if eA == 0 {
		goto X
	}
	aJ = eA
bH:
	eB = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[135])))
	kI = m.Env.PyDict_SetItem(m, k, kH, aJ)
	a = m.M
	if kI < eB {
		ab = aq
		ac = eB
		ad = j
		ae = aJ
		af = k
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto Z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[136])))
	ar = m.Env.PyUnicode_Format(m, kK, k)
	a = m.M
	if ar == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aa
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	eG = 95
	eH = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[105])))
	J = Fn9546(m, kM)
	a = m.M
	if J != 0 {
		goto bI
	}
	ab = eG
	ac = eH
	ad = j
	ae = ar
	af = 0
	goto i
bC:
	kg = m.Env.PyObject_GetAttr(m, I, eg)
	a = m.M
	j = kg
	goto bD
V:
	ag = aq
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
X:
	ag = 94
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
bI:
	kN = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[137])))
	kO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if eJ == 0 {
		goto bJ
	}
	kP = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, J, eI)
	a = m.M
	aK = kP
bK:
	if aK == 0 {
		ab = eG
		ac = eH
		ad = j
		ae = ar
		af = J
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eK {
		goto ab
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eL
	if eL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ar
	as = Fn9547(m, j, c+132, -2147483646)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ac
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		goto ad
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if as != 0 {
		goto bL
	}
	eS = 0
	ce = eS
	cf = eS
	goto r
bJ:
	kQ = m.Env.PyObject_GetAttr(m, J, eI)
	a = m.M
	aK = kQ
	goto bK
bL:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kS = m.G9
	kT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[138])))
	if kR != kS {
		goto bM
	}
	kU = m.Env.PyDict_SetItem(m, b, eT, as)
	a = m.M
	eU = kU
bN:
	eV = 0
	if eV <= eU {
		goto bO
	}
	bu = 0
	w = 78
	al = b
	x = bu
	y = eV
	z = bu
	A = bu
	B = bu
	C = as
	goto j
bM:
	kV = m.Env.PyObject_SetItem(m, b, eT, as)
	a = m.M
	eU = kV
	goto bN
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto af
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[122])))
	kY = m.Env.PyObject_DelItem(m, b, kX)
	a = m.M
	if -1 < kY {
		goto bP
	}
	eY = 96
	b1 = 0
	kZ = m.G31
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_ExceptionMatches(m, k0)
	a = m.M
	if k1 == b1 {
		f = eY
		g = b
		h = b1
		goto b
	}
	eZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ + 9933
	k2 = m.G18
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eZ+65987, c+16)
	a = m.M
	f = eY
	g = b
	h = b1
	goto b
bP:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[124])))
	k7 = m.Env.PyObject_DelItem(m, b, k6)
	a = m.M
	if -1 < k7 {
		goto bQ
	}
	e0 = 96
	b2 = 0
	k8 = m.G31
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_ExceptionMatches(m, k9)
	a = m.M
	if la == b2 {
		f = e0
		g = b
		h = b2
		goto b
	}
	e1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1 + 30766
	lb = m.G18
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, e1+65987, c+32)
	a = m.M
	f = e0
	g = b
	h = b2
	goto b
bQ:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[130])))
	lg = m.Env.PyObject_DelItem(m, b, lf)
	a = m.M
	if -1 < lg {
		goto bR
	}
	e2 = 96
	b3 = 0
	lh = m.G31
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_ExceptionMatches(m, li)
	a = m.M
	if lj == b3 {
		f = e2
		g = b
		h = b3
		goto b
	}
	e3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3 + 62004
	lk = m.G18
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, e3+65987, c+48)
	a = m.M
	f = e2
	g = b
	h = b3
	goto b
bR:
	aL = 102
	aX = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[105])))
	K = Fn9546(m, lo)
	a = m.M
	if K == aX {
		f = aL
		g = b
		h = aX
		goto b
	}
	lp = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[131])))
	lq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if e5 == 0 {
		goto bS
	}
	lr = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, K, e4)
	a = m.M
	L = lr
bT:
	if L != 0 {
		goto bU
	}
	e6 = 0
	hm = aL
	hn = b
	ho = K
	hp = aX
	hq = e6
	hr = e6
	goto bg
bS:
	ls = m.Env.PyObject_GetAttr(m, K, e4)
	a = m.M
	L = ls
	goto bT
bU:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto ag
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[127])))
	e9 = m.Env.PyObject_GetItem(m, b, lu)
	a = m.M
	if e9 != 0 {
		N = e9
		goto ah
	}
	lv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[127])))
	fa = Fn9546(m, lw)
	a = m.M
	if fa != 0 {
		N = fa
		goto ah
	}
	fb = 0
	ab = aL
	ac = aX
	ad = fb
	ae = L
	af = fb
	goto i
ah:
	lx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[139])))
	ly = m.G5
	if b4 == ly {
		goto bV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	lA = m.G11
	if fc == lA {
		goto ai
	}
	if lz&268435456 == 0 {
		goto ai
	}
bV:
	lB = m.Env.PyNumber_Remainder(m, b4, N)
	a = m.M
	aM = lB
bW:
	if aM != 0 {
		goto bX
	}
	b5 = 0
	w = aL
	al = b
	x = N
	y = aX
	z = b5
	A = L
	B = b5
	C = b5
	goto j
ai:
	lC = m.Env.PyUnicode_Format(m, b4, N)
	a = m.M
	aM = lC
	goto bW
bX:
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
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aM
	at = Fn9547(m, L, c+132, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if at == 0 {
		n = aL
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[140])))
	if lD != lE {
		goto bY
	}
	lG = m.Env.PyDict_SetItem(m, b, fj, at)
	a = m.M
	fk = lG
bZ:
	fl = 0
	if fk < fl {
		t = aL
		u = fl
		v = at
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[127])))
	lK = m.Env.PyObject_DelItem(m, b, lJ)
	a = m.M
	if -1 < lK {
		goto b0
	}
	fo = 103
	b6 = 0
	lL = m.G31
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_ExceptionMatches(m, lM)
	a = m.M
	if lN == b6 {
		f = fo
		g = b
		h = b6
		goto b
	}
	fp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fp + 62139
	lO = m.G18
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, fp+65987, c+64)
	a = m.M
	f = fo
	g = b
	h = b6
	goto b
bY:
	lH = m.Env.PyObject_SetItem(m, b, fj, at)
	a = m.M
	fk = lH
	goto bZ
b0:
	bv = 107
	b7 = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[105])))
	O = Fn9546(m, lS)
	a = m.M
	if O == b7 {
		cg = bv
		ch = b7
		goto q
	}
	lT = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[131])))
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fr == 0 {
		goto b1
	}
	lV = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, O, fq)
	a = m.M
	aN = lV
b2:
	if aN == 0 {
		bg = bv
		bh = O
		bi = b7
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fu
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lY
	au = Fn9547(m, aN, c+132, -2147483647)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	if au == 0 {
		f = bv
		g = b
		h = fu
		goto b
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G9
	l2 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[142])))
	if lZ != l1 {
		goto b3
	}
	l3 = m.Env.PyDict_SetItem(m, b, fx, au)
	a = m.M
	fy = l3
b4:
	fz = 0
	if fy < fz {
		t = bv
		u = fz
		v = au
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	aY = 112
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		n = aY
		goto d
	}
	fC = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[143])))
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, o, l6, l7)
	a = m.M
	if l8 < fC {
		t = aY
		u = fC
		v = o
		goto f
	}
	b8 = 0
	fD = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[144])))
	ma = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[145])))
	mb = m.Env.PyDict_SetItem(m, o, l9, ma)
	a = m.M
	if mb < b8 {
		t = aY
		u = b8
		v = o
		goto f
	}
	aZ = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[146])))
	md = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[115])))
	me = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	mf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[147])))
	s = Fn9548(m, aZ+819904, mc, md, me, mf)
	a = m.M
	if s == 0 {
		t = aY
		u = b8
		v = o
		goto f
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	mh = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = b9
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fE + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	if a0 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mj = m.G9
	mk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[149])))
	if mi != mj {
		goto b6
	}
	ml = m.Env.PyDict_SetItem(m, b, fF, s)
	a = m.M
	fG = ml
b7:
	fH = 0
	if fG < fH {
		p = aY
		q = fH
		r = s
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aq
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	fK = 143
	a1 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[150])))
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[115])))
	mp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[88])))
	mq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[151])))
	P = Fn9548(m, a1+819920, mn, mo, mp, mq)
	a = m.M
	if P == 0 {
		n = fK
		goto d
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G9
	mu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[152])))
	if ms != mt {
		goto b8
	}
	mv = m.Env.PyDict_SetItem(m, b, fL, P)
	a = m.M
	fM = mv
b9:
	fN = 0
	if fM < fN {
		p = fK
		q = fN
		r = P
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto ar
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	fQ = 157
	a2 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[153])))
	my = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[115])))
	mz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	mA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[154])))
	Q = Fn9548(m, a2+819936, mx, my, mz, mA)
	a = m.M
	if Q == 0 {
		n = fQ
		goto d
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = m.G9
	mE = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[155])))
	if mC != mD {
		goto ca
	}
	mF = m.Env.PyDict_SetItem(m, b, fR, Q)
	a = m.M
	fS = mF
cb:
	fT = 0
	if fS < fT {
		p = fQ
		q = fT
		r = Q
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	fW = 179
	a3 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	mI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	mJ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
	mK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[157])))
	R = Fn9548(m, a3+819952, mH, mI, mJ, mK)
	a = m.M
	if R == 0 {
		n = fW
		goto d
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mN = m.G9
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[158])))
	if mM != mN {
		goto cc
	}
	mP = m.Env.PyDict_SetItem(m, b, fX, R)
	a = m.M
	fY = mP
cd:
	fZ = 0
	if fY < fZ {
		p = fW
		q = fZ
		r = R
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	f2 = 197
	a4 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[159])))
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[115])))
	mT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	mU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[160])))
	S = Fn9548(m, a4+819968, mR, mS, mT, mU)
	a = m.M
	if S == 0 {
		n = f2
		goto d
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mX = m.G9
	mY = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[161])))
	if mW != mX {
		goto ce
	}
	mZ = m.Env.PyDict_SetItem(m, b, f3, S)
	a = m.M
	f4 = mZ
cf:
	f5 = 0
	if f4 < f5 {
		p = f2
		q = f5
		r = S
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	f8 = 238
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[88])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[163])))
	T = Fn9548(m, a5+819984, m1, m2, m3, m4)
	a = m.M
	if T == 0 {
		n = f8
		goto d
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G9
	m8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[164])))
	if m6 != m7 {
		goto cg
	}
	m9 = m.Env.PyDict_SetItem(m, b, f9, T)
	a = m.M
	ga = m9
ch:
	gb = 0
	if ga < gb {
		p = f8
		q = gb
		r = T
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto av
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
av:
	ge = 341
	a6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[165])))
	nc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115])))
	nd = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[88])))
	ne = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[166])))
	U = Fn9548(m, a6+820000, nb, nc, nd, ne)
	a = m.M
	if U == 0 {
		n = ge
		goto d
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nh = m.G9
	ni = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[167])))
	if ng != nh {
		goto ci
	}
	nj = m.Env.PyDict_SetItem(m, b, gf, U)
	a = m.M
	gg = nj
cj:
	gh = 0
	if gg < gh {
		p = ge
		q = gh
		r = U
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	gk = 347
	a7 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[168])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[115])))
	nn = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[88])))
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[169])))
	V = Fn9548(m, a7+820016, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		n = gk
		goto d
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nr = m.G9
	ns = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[107])))
	if nq != nr {
		goto ck
	}
	nt = m.Env.PyDict_SetItem(m, b, gl, V)
	a = m.M
	gm = nt
cl:
	gn = 0
	if gm < gn {
		p = gk
		q = gn
		r = V
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		goto ax
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	gr = 361
	a8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[170])))
	nw = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[115])))
	nx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	ny = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[171])))
	W = Fn9548(m, a8+820032, nv, nw, nx, ny)
	a = m.M
	if W == 0 {
		n = gr
		goto d
	}
	nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G9
	nC = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[108])))
	if nA != nB {
		goto cm
	}
	nD = m.Env.PyDict_SetItem(m, b, gs, W)
	a = m.M
	gt = nD
cn:
	gu = 0
	if gt < gu {
		p = gr
		q = gu
		r = W
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	gx = 17
	gy = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[106])))
	nG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[91])))
	av = Fn9549(m, nF, nG, b)
	a = m.M
	if av == 0 {
		n = gx
		goto d
	}
	nH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	gz = 0
	gA = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[88])))
	nJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[106])))
	nK = m.Env.PyDict_SetItem(m, nI, nJ, av)
	a = m.M
	if nK < gz {
		p = gx
		q = gz
		r = av
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gD {
		goto aA
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	if gE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aA:
	a9 = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[107])))
	nM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[115])))
	nN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[88])))
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[172])))
	X = Fn9548(m, a9+820048, nL, nM, nN, nO)
	a = m.M
	if X != 0 {
		goto co
	}
	d = i
	e = 373
	goto a
b1:
	lW = m.Env.PyObject_GetAttr(m, O, fq)
	a = m.M
	aN = lW
	goto b2
b3:
	l4 = m.Env.PyObject_SetItem(m, b, fx, au)
	a = m.M
	fy = l4
	goto b4
b6:
	mm = m.Env.PyObject_SetItem(m, b, fF, s)
	a = m.M
	fG = mm
	goto b7
b8:
	mw = m.Env.PyObject_SetItem(m, b, fL, P)
	a = m.M
	fM = mw
	goto b9
ca:
	mG = m.Env.PyObject_SetItem(m, b, fR, Q)
	a = m.M
	fS = mG
	goto cb
cc:
	mQ = m.Env.PyObject_SetItem(m, b, fX, R)
	a = m.M
	fY = mQ
	goto cd
ce:
	m0 = m.Env.PyObject_SetItem(m, b, f3, S)
	a = m.M
	f4 = m0
	goto cf
cg:
	na = m.Env.PyObject_SetItem(m, b, f9, T)
	a = m.M
	ga = na
	goto ch
ci:
	nk = m.Env.PyObject_SetItem(m, b, gf, U)
	a = m.M
	gg = nk
	goto cj
ck:
	nu = m.Env.PyObject_SetItem(m, b, gl, V)
	a = m.M
	gm = nu
	goto cl
cm:
	nE = m.Env.PyObject_SetItem(m, b, gs, W)
	a = m.M
	gt = nE
	goto cn
co:
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ca
	gF = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gF {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gF + 1
cp:
	gG = 0
	gH = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[88])))
	nS = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[107])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, X)
	a = m.M
	if !(gG <= nT) {
		f = 373
		g = X
		h = gG
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto aB
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	ba = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[108])))
	nV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[115])))
	nW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[88])))
	nX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	Y = Fn9548(m, ba+820064, nU, nV, nW, nX)
	a = m.M
	if Y == 0 {
		d = i
		e = 386
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cb
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gK + 1
cq:
	gL = 0
	gM = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[88])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[108])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, Y)
	a = m.M
	if !(gL <= n2) {
		f = 386
		g = Y
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[111])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[115])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[88])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[175])))
	aw = Fn9548(m, bb+820080, n3, n4, n5, n6)
	a = m.M
	if aw == 0 {
		d = i
		e = 398
		goto a
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gP = 0
	gQ = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[88])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[111])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aw)
	a = m.M
	if !(gP <= oa) {
		f = 398
		g = aw
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gR {
		goto aD
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gS
	if gS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	bc = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	oc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[115])))
	od = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[88])))
	oe = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[176])))
	ax = Fn9548(m, bc+820096, ob, oc, od, oe)
	a = m.M
	if ax == 0 {
		d = i
		e = 416
		goto a
	}
	of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gT = 0
	gU = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[88])))
	oh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[109])))
	oi = m.Env.PyDict_SetItem(m, og, oh, ax)
	a = m.M
	if !(gT <= oi) {
		f = 416
		g = ax
		h = gT
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto aE
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	bd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[110])))
	ok = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	om = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[177])))
	Z = Fn9548(m, bd+820112, oj, ok, ol, om)
	a = m.M
	if Z == 0 {
		d = i
		e = 447
		goto a
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cc
	gX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gX + 1
cr:
	gY = 0
	gZ = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[88])))
	oq = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[110])))
	or = m.Env.PyDict_SetItem(m, op, oq, Z)
	a = m.M
	if !(gY <= or) {
		f = 447
		g = Z
		h = gY
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[103])))
	aO = Fn9546(m, ot)
	a = m.M
	if aO == 0 {
		d = i
		e = 472
		goto a
	}
	g2 = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[104])))
	g3 = Fn9550(m, aO, ov)
	a = m.M
	if !(g2 <= g3) {
		f = 472
		g = aO
		h = g2
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g4 {
		goto aG
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = g5
	if g5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aG:
	if g3 == 0 {
		goto t
	}
	cd = 475
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[109])))
	be = Fn9546(m, ox)
	a = m.M
	if be == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = oz
	bf = Fn9547(m, be, c+132, -2147483647)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g6 {
		goto aH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g7
	if g7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aH:
	if bf == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bf
	bw = Fn9547(m, oB, c+132, -2147483647)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aI
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aI:
	if bw == 0 {
		d = i
		e = cd
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	hc = 0
	hd = 1
	he = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[181])))
	oD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[182])))
	oE = m.Env.PyDict_SetItem(m, aa, oC, oD)
	a = m.M
	if oE < hc {
		f = hd
		g = aa
		h = hc
		goto b
	}
	hf = 0
	hg = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[88])))
	oG = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[183])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aa)
	a = m.M
	if oH < hf {
		f = hd
		g = aa
		h = hf
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
aN:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto g
	}
	oQ = m.G1
	oR = m.G3
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	m.Env.PyErr_SetString(m, oS, oQ+34949)
	a = m.M
	goto g
aP:
	hR = 0
	goto aQ
}
func Fn11551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hF, b, b7, hG, aV, b8, bj, b9, bk, ca, hH, hI, bl, cb, bm, cc int32
	var aW, hJ, hK, hL, hM, hN, cd, bn, bo, ce, hO, cf, cg, bp, aw, ax int32
	var hP, hQ, hR, hS, ch, c, d, ay, ci, hT, cj, hU, ck, hV, hW, C int32
	var cl, cm, hX, hY, hZ, h0, cn, co, cp, cq, cr, bq, h1, h2, cs, h3 int32
	var br, ct, h4, h5, h6, cu, h7, cv, h8, h9, V, cw, ia, bs, ib, aF int32
	var cx, cy, ic, id, ie, cz, bt, aG, cA, cB, cC, cD, cE, cF, cG, ig int32
	var aX, ih, cH, ii, cI, ij, N, ik, cJ, il, cK, im, in, k, cL, cM int32
	var cN, cO, cP, az, cQ, cR, cS, cT, aY, cU, cV, aA, aB, cW, cX, io int32
	var ip, aC, cY, cZ, c0, c1, bu, aH, c2, c3, c4, c5, iq, c6, ir, is int32
	var Y, bv, aZ, c7, it, bw, iu, aI, c8, c9, iv, iw, ix, da, Z, db int32
	var dc, dd, de, df, dg, dh, iy, iz, di, dj, dk, dl, iA, dm, iB, dn int32
	var iC, iD, aa, do, iE, iF, iG, H, dp, dq, iH, iI, iJ, iK, dr, ds int32
	var dt, du, dv, dw, iL, iM, dx, bx, dy, dz, iN, by, dA, iO, iP, i int32
	var iQ, dB, iR, dC, iS, iT, ab, bz, a0, dD, iU, bA, iV, aJ, dE, dF int32
	var iW, iX, iY, dG, ac, dH, dI, dJ, dK, dL, iZ, a1, i0, dM, i1, i2 int32
	var ad, i3, i4, ae, dN, dO, i5, dP, i6, dQ, i7, i8, dR, dS, dT, dU int32
	var i9, dV, ja, jb, af, bB, a2, dW, jc, bC, jd, aK, dX, dY, je, jf int32
	var jg, dZ, ag, d0, d1, d2, d3, d4, jh, d5, ji, d6, jj, jk, I, d7 int32
	var d8, d9, jl, ea, eb, bD, aL, ec, x, ed, ee, ef, bE, eg, eh, ei int32
	var ej, jm, ek, jn, el, jo, jp, z, em, en, jq, jr, O, eo, bF, ep int32
	var eq, er, bG, es, et, js, eu, jt, ev, ju, jv, P, jw, ew, jx, ex int32
	var jy, jz, l, ey, ez, jA, jB, jC, jD, eA, eB, eC, ah, eD, jE, eE int32
	var jF, eF, jG, jH, ai, a3, jI, jJ, p, eG, eH, eI, jK, jL, jM, jN int32
	var eJ, eK, aM, jO, eL, jP, eM, jQ, jR, J, a4, eN, jS, eO, jT, eP int32
	var jU, jV, K, eQ, eR, eS, eT, eU, eV, jW, eW, eX, aN, bH, eY, aj int32
	var eZ, e0, jX, jY, jZ, e1, e2, e3, e4, e5, bI, e6, e7, a5, e8, e9 int32
	var fa, a6, j0, j1, j2, bJ, bK, bL, j3, bM, j4, j5, j6, j7, j8, bN int32
	var fb, j9, fc, ka, kb, D, fd, fe, kc, kd, ff, fg, bO, fh, fi, fj int32
	var fk, fl, ke, fm, kf, kg, kh, ki, kj, Q, kk, fn, kl, fo, km, kn int32
	var R, ko, fp, kp, fq, kq, kr, n, bP, fr, fs, ks, kt, ku, kv, ft int32
	var fu, fv, ak, fw, kw, fx, kx, fy, ky, kz, al, kA, kB, q, fz, fA int32
	var kC, kD, kE, kF, fB, fC, fD, am, fE, kG, fF, kH, fG, kI, kJ, an int32
	var kK, kL, kM, aO, fH, fI, fJ, kN, aP, fK, fL, kO, ao, kP, fM, kQ int32
	var fN, kR, kS, fO, fP, fQ, fR, bQ, bR, kT, kU, kV, fS, ap, fT, kW int32
	var fU, kX, fV, kY, kZ, S, a7, k0, fW, k1, fX, k2, k3, E, fY, fZ int32
	var k4, k5, k6, k7, f0, f1, f2, f3, f4, k8, f5, k9, aQ, f6, f7, bS int32
	var T, r, f8, la, f9, lb, ga, lc, ld, gb, gc, gd, le, ge, lf, gf int32
	var lg, lh, F, gg, li, lj, lk, ll, gh, gi, gj, gk, lm, gl, ln, gm int32
	var lo, lp, A, gn, gp, gq, lq, lr, aD, gr, bT, gs, gt, gu, bU, bV int32
	var gv, gw, gx, gy, G, o, ls, gz, lt, gA, lu, lv, a8, bW, bX, gB int32
	var bY, lw, gC, aR, lx, j, gD, gE, bZ, gF, gG, gH, gI, ly, gJ, lz int32
	var gK, lA, lB, lC, lD, lE, lF, gL, lG, aq, b0, b1, gM, aE, ar, gN int32
	var gO, gP, gQ, gR, lH, gS, lI, gT, lJ, lK, gU, gV, gW, gX, lL, gY int32
	var lM, gZ, lN, lO, as, g0, lP, lQ, g1, g2, g3, g4, lR, g5, lS, g6 int32
	var lT, lU, lV, lW, g7, g8, g9, lX, lY, ha, aS, hb, hc, hd, he, hf int32
	var hg, b2, b3, b4, hh, W, X, s, t, u, v, hi, hj, at, au, av int32
	var e, f, g, h, a9, hk, hl, hm, hn, w, y, B, ba, ho, hp, bb int32
	var hq, hr, hs, lZ, b5, bc, bd, b6, ht, L, U, hu, hv, be, hw, hx int32
	var bf, hy, hz, aT, bg, l4, l5, l6, bh, hA, hB, bi, hC, hD, hE, aU int32
	var l7 int64
	_, _, _ = hL, lF, l6
	hF = m.G0
	b = hF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b7 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	l7 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l7
	if l3 == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto j
	}
	if aV == 0 {
		goto E
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto F
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 95388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 21592
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aW+102398, b+16)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bi == 0 {
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hC {
		goto o
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hD
	if hD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	hE = m.G1
	Fn11252(m, hE+95369, 1171, hE+2891)
	a = m.M
	aU = 0
l:
	m.G0 = b + 128
	return aU
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bh == 0 {
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hA {
		goto k
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hB
	if hB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + 95388
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg + 21592
	l4 = m.G15
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, bg+102398, b+48)
	a = m.M
	goto j
bc:
	aT = aw + 2
	goto i
bd:
	aT = aw + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
be:
	hT = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[186])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ck == 0 {
		goto bf
	}
	hV = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	C = hV
bg:
	cl = 1174
	if C != 0 {
		goto bh
	}
	cm = 0
	e = cm
	f = d
	g = cm
	h = cl
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a9 == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto p
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	if g == 0 {
		w = e
		y = f
		B = h
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hm {
		w = e
		y = f
		B = h
		goto c
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hn
	if hn != 0 {
		w = e
		y = f
		B = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = e
	y = f
	B = h
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ho {
		goto q
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hp
	if hp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto r
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	hs = m.G1
	Fn11252(m, hs+95369, B, hs+2891)
	a = m.M
	if w != 0 {
		goto bi
	}
	L = 0
	U = y
h:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto G
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf == 0 {
		aU = L
		goto l
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hy {
		aU = L
		goto l
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hz
	if hz != 0 {
		aU = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aU = L
	goto l
H:
	cd = (2 - l2) & 3
	if cd == 0 {
		bp = l2
		goto bj
	}
	bn = l2
	bo = b + 80 + l2<<2
	ce = cd
bk:
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hO == 0 {
		aT = bn
		goto i
	}
	cf = bn + 1
	cg = ce + -1
	if cg != 0 {
		bn = cf
		bo = bo + 4
		ce = cg
		goto bk
	}
	bp = cf
bj:
	if uint32(l2+1) < 3 {
		goto m
	}
	aw = bp
	ax = b + 80 + bp<<2
bl:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hP == 0 {
		aT = aw
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if hQ != 0 {
		goto bm
	}
	aT = aw + 1
	goto i
a9:
	hM = m.G1
	hN = Fn11405(m, l3, b8, b+88, b+80, l2, aV, hM+95388)
	a = m.M
	if hN < 0 {
		goto j
	}
	goto H
E:
	if l2 != 2 {
		goto bb
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	goto m
F:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ca {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ca + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	hH = m.G1
	hI = Fn11405(m, l3, b8, b+88, b+80, l2, aV, hH+95388)
	a = m.M
	if hI < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto H
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	goto F
bm:
	hR = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if hR == 0 {
		goto bc
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if hS == 0 {
		goto bd
	}
	ch = aw + 4
	if ch != 2 {
		aw = ch
		ax = ax + 16
		goto bl
	}
	goto m
bf:
	hW = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	C = hW
	goto bg
I:
	if 1073741823 < b5 {
		L = bc
		U = bd
		goto h
	}
	ht = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ht
	if ht != 0 {
		L = bc
		U = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	L = bc
	U = bd
	goto h
bh:
	hX = m.G23
	if C == hX {
		goto J
	}
	hY = m.G24
	if C == hY {
		goto J
	}
	hZ = m.G5
	if C != hZ {
		goto br
	}
J:
	h0 = m.G23
	cp = base.B2i32(C == h0)
bs:
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if cp != 0 {
		goto bt
	}
	bq = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[187])))
	cs = Fn11552(m, d, h2)
	a = m.M
	if cs < bq {
		at = bq
		au = d
		av = cl
		goto g
	}
	if cs == 0 {
		goto bu
	}
bt:
	h3 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[188])))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		L = br
		U = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[188])))
	L = h5
	U = d
	goto h
g:
	e = at
	f = au
	g = 0
	h = av
	goto a
b:
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		at = s
		au = u
		av = v
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		at = s
		au = u
		av = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	at = s
	au = u
	av = v
	goto g
br:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cn <= co {
		cp = co
		goto bs
	}
	s = cn
	t = C
	u = d
	v = 1174
	goto b
bu:
	h6 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[189])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if cv == 0 {
		goto bv
	}
	h8 = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	V = h8
bw:
	if V != 0 {
		goto bx
	}
	e = bq
	f = d
	g = 0
	h = 1178
	goto a
bv:
	h9 = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	V = h9
	goto bw
bx:
	cw = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[190])))
	bs = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[191])))
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bs, ib)
	a = m.M
	if aF == 0 {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = aF
bA:
	cA = 0
	cB = Fn11426(m, V, aG)
	a = m.M
	if cB < cA {
		cI = cA
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto M
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	cE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cG
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if cB == cG {
		goto bB
	}
	ih = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[192])))
	if aX == 0 {
		goto bC
	}
	ii = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	N = ii
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	if N != 0 {
		goto bE
	}
	w = 0
	y = d
	B = 1180
	goto c
e:
	iQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[189])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dC == 0 {
		goto bF
	}
	iS = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	ab = iS
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	bz = 1193
	a0 = 0
	if ab == a0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	dD = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[190])))
	bA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[193])))
	iV = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bA, iV)
	a = m.M
	if aJ == 0 {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		ac = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE + 1
	ac = aJ
O:
	dH = Fn11426(m, ab, ac)
	a = m.M
	if 0 <= dH {
		goto bI
	}
	s = i
	t = ac
	u = d
	v = 1193
	goto b
bB:
	iq = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[189])))
	if aX == 0 {
		goto bJ
	}
	ir = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = ir
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	bv = 1183
	aZ = 0
	if Y == aZ {
		at = aZ
		au = d
		av = bv
		goto g
	}
	c7 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[190])))
	bw = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[193])))
	iu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, it, bw, iu)
	a = m.M
	if aI == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c8 {
		Z = aI
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c8 + 1
	Z = aI
P:
	db = 0
	dc = Fn11426(m, Y, Z)
	a = m.M
	if db <= dc {
		goto bM
	}
	s = db
	t = Z
	u = d
	v = 1183
	goto b
bC:
	ij = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	N = ij
	goto bD
L:
	s = cI
	t = V
	u = d
	v = 1178
	goto b
by:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto Q
	}
	ic = m.G17
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, cy, id)
	a = m.M
	if ie != 0 {
		goto bN
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	cI = cz
	goto L
Q:
	bt = Fn11271(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	if bt != 0 {
		aG = bt
		goto bA
	}
	s = 0
	t = V
	u = d
	v = 1178
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bE:
	ik = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[194])))
	il = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if cK == 0 {
		goto bO
	}
	im = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, N, cJ)
	a = m.M
	k = im
bP:
	if k != 0 {
		goto bQ
	}
	cL = 0
	e = cL
	f = d
	g = cL
	h = 1180
	goto a
bO:
	in = m.Env.PyObject_GetAttr(m, N, cJ)
	a = m.M
	k = in
	goto bP
bQ:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = m.Env.PyObject_Size(m, k)
	a = m.M
	if cP == -1 {
		w = k
		y = d
		B = 1181
		goto c
	}
	az = m.Env.PyLong_FromSsize_t(m, cP)
	a = m.M
	if az == 0 {
		e = k
		f = d
		g = cO
		h = 1181
		goto a
	}
	cQ = Fn11451(m, d, az)
	a = m.M
	if !(0 <= cQ) {
		s = k
		t = az
		u = d
		v = 1181
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	if cQ == 0 {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bR:
	aY = 1182
	cU = 0
	cV = m.Env.PyObject_Size(m, k)
	a = m.M
	if cV == -1 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aA = m.Env.PyLong_FromSsize_t(m, cV)
	a = m.M
	if aA == 0 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aB = Fn11546(m, d, aA, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB == 0 {
		e = k
		f = d
		g = aA
		h = aY
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto T
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	if cX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, ip, b+88, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	if aC == bu {
		e = k
		f = d
		g = bu
		h = aY
		goto a
	}
	aH = Fn11452(m, k, aC, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	if aH == 0 {
		s = k
		t = aC
		u = d
		v = 1182
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(c4 <= 1073741823) {
		i = aH
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		i = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aH
	goto e
bJ:
	is = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = is
	goto bK
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bS
	}
	iv = m.G17
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, c9, iw)
	a = m.M
	if ix == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	da = Fn11271(m, bw)
	a = m.M
	if da == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	Z = da
	goto P
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if dc == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	di = 0
	dj = m.Env.PyObject_VectorcallMethod(m, iz, b+88, int32(-2147483646), di)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if dj != 0 {
		i = dj
		goto e
	}
	e = 0
	f = d
	g = di
	h = 1184
	goto a
bT:
	iA = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[192])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dn == 0 {
		goto bV
	}
	iC = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	aa = iC
bW:
	if aa != 0 {
		goto bX
	}
	do = 0
	e = do
	f = d
	g = do
	h = 1188
	goto a
bV:
	iD = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	aa = iD
	goto bW
bX:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[196])))
	iG = m.G23
	H = Fn11553(m, aa, iF, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		s = 0
		t = aa
		u = d
		v = 1188
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto aa
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	iH = m.G23
	if H == iH {
		goto ab
	}
	iI = m.G24
	if H == iI {
		goto ab
	}
	iJ = m.G5
	if H != iJ {
		goto bY
	}
ab:
	iK = m.G23
	dt = base.B2i32(H == iK)
bZ:
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if dt == 0 {
		goto b0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, iM, b+88, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if bx != 0 {
		i = bx
		goto e
	}
	e = 0
	f = d
	g = dx
	h = 1189
	goto a
bY:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bZ
	}
	e = dr
	f = d
	g = 0
	h = 1188
	goto a
b0:
	iN = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[188])))
	dA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dA {
		i = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dA + 1
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[188])))
	i = iP
	goto e
bF:
	iT = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	ab = iT
	goto bG
bH:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto b2
	}
	iW = m.G17
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dF, iX)
	a = m.M
	if iY == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dG = Fn11271(m, bA)
	a = m.M
	if dG == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	ac = dG
	goto O
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		goto ae
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dJ
	if dJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto af
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if dH == 0 {
		goto b3
	}
	i0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[197])))
	if a1 == 0 {
		goto b4
	}
	i1 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	ad = i1
b5:
	if ad != 0 {
		goto b6
	}
	e = i
	f = d
	g = 0
	h = 1194
	goto a
f:
	e = O
	f = x
	g = W
	h = X
	goto a
ag:
	W = hh
	X = 1198
	goto f
t:
	w = O
	y = x
	B = b4
	goto c
u:
	s = O
	t = b2
	u = x
	v = b3
	goto b
n:
	ls = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[198])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if gA == 0 {
		goto b7
	}
	lu = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	a8 = lu
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	bW = 1216
	bX = 0
	if a8 == bX {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if bY == 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if lw == 0 {
		goto ah
	}
	gC = m.G5
	aR = m.Env.PySlice_New(m, gC, a8, gC)
	a = m.M
	if aR == 0 {
		goto ai
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	j = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, G, aR)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		goto aj
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == 0 {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gH {
		goto al
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gI
	if gI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ly = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[198])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gK == 0 {
		goto b9
	}
	lA = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, c, gJ)
	a = m.M
	aq = lA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	b0 = 1217
	b1 = 0
	if aq != 0 {
		goto cb
	}
	e = j
	f = o
	g = b1
	h = b0
	goto a
b3:
	i9 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[189])))
	if a1 == 0 {
		goto cc
	}
	ja = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	af = ja
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	bB = 1195
	a2 = 0
	if af == a2 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	dW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[190])))
	bC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[191])))
	jd = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jc, bC, jd)
	a = m.M
	if aK == 0 {
		goto ce
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dX {
		ag = aK
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX + 1
	ag = aK
am:
	d0 = Fn11426(m, af, ag)
	a = m.M
	if 0 <= d0 {
		goto cf
	}
	s = i
	t = ag
	u = d
	v = 1195
	goto b
b4:
	i2 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	ad = i2
	goto b5
b6:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[187])))
	ae = Fn11554(m, ad, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	if ae == 0 {
		s = i
		t = ad
		u = d
		v = 1194
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	i5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[186])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if dQ == 0 {
		goto cg
	}
	i7 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, ae)
	a = m.M
	dR = i7
ch:
	dS = 0
	if dS <= dR {
		goto ci
	}
	e = i
	f = d
	g = dS
	h = 1194
	goto a
cg:
	i8 = m.Env.PyObject_SetAttr(m, c, dP, ae)
	a = m.M
	dR = i8
	goto ch
ci:
	dT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dT {
		goto ao
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dU
	if dU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = i
	o = d
	goto n
cc:
	jb = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	af = jb
	goto cd
ce:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dY, jf)
	a = m.M
	if jg == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn11271(m, bC)
	a = m.M
	if dZ == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	ag = dZ
	goto am
cf:
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	if d0 == 0 {
		goto ck
	}
	jh = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[199])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if d6 == 0 {
		goto cl
	}
	jj = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	I = jj
cm:
	if I != 0 {
		goto cn
	}
	e = i
	f = d
	g = 0
	h = 1196
	goto a
d:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	la = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[186])))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lb)+76))
	if ga == f8 {
		goto co
	}
	lc = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, r)
	a = m.M
	gb = lc
cp:
	if 0 <= gb {
		goto cq
	}
	b2 = r
	b3 = 1198
	goto u
ar:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = f7
	r = bS
	goto d
as:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if fS == 0 {
		goto cr
	}
	if 1073741823 < ap {
		goto at
	}
	fT = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	kW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[192])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fV == 0 {
		goto cs
	}
	kY = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, fU)
	a = m.M
	S = kY
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S != 0 {
		goto cu
	}
	W = 0
	X = 1200
	goto f
ck:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aM, b+116, b+112, b+108)
	a = m.M
	jO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[192])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eM == 0 {
		goto cv
	}
	jQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	J = jQ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	a4 = 0
	if J == a4 {
		bJ = a4
		bK = a4
		bL = a4
		goto au
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eN {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eN + 1
cx:
	jS = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[199])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eP == 0 {
		goto cy
	}
	jU = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	K = jU
cz:
	if K != 0 {
		goto cA
	}
	eQ = 0
	eT = eQ
	eU = eQ
cB:
	bJ = eT
	bK = eU
	bL = J
au:
	Fn11230(m, bK)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11230(m, j3)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn11230(m, bL)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11230(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	Fn11230(m, bJ)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11230(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	j6 = m.G15
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = Fn11251(m, aM, j7)
	a = m.M
	if j8 != 0 {
		goto cC
	}
	bR = 1208
av:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11254(m, aM, kT, kU, kV)
	a = m.M
	e = i
	f = d
	g = 0
	h = bR
	goto a
cl:
	jk = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	I = jk
	goto cm
cn:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	d8 = Fn11462(m, I, d)
	a = m.M
	if !(0 <= d8) {
		s = i
		t = I
		u = d
		v = 1196
		goto b
	}
	if d8 == 0 {
		goto cE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d9 + 1
cF:
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = jl
	aL = I
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	if 1073741823 < bD {
		x = aL
		goto v
	}
	ec = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		x = aL
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = aL
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ef + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto ax
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	jm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[192])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if el == 0 {
		goto cH
	}
	jo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	z = jo
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	em = 1197
	if z != 0 {
		goto cJ
	}
	e = i
	f = x
	g = 0
	h = em
	goto a
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ea < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
		x = d
		goto v
	}
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	bD = eb
	aL = d
	goto cG
cH:
	jp = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	z = jp
	goto cI
cJ:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = en + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	O = m.Env.PyObject_VectorcallMethod(m, jr, b+88, int32(-2147483645), int32(0))
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if eo < 1073741824 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	if O != 0 {
		goto cM
	}
	e = i
	f = x
	g = bG
	h = em
	goto a
cL:
	bF = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF == 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eq = bF
cO:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto x
cN:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep
	goto cO
cM:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	js = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[192])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if ev == 0 {
		goto cP
	}
	ju = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, c, eu)
	a = m.M
	P = ju
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	if P == 0 {
		hh = bG
		goto ag
	}
	jw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[201])))
	jx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if ex == 0 {
		goto cR
	}
	jy = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, P, ew)
	a = m.M
	l = jy
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto cT
	}
	b4 = 1198
	goto t
cP:
	jv = m.Env.PyObject_GetAttr(m, c, eu)
	a = m.M
	P = jv
	goto cQ
cR:
	jz = m.Env.PyObject_GetAttr(m, P, ew)
	a = m.M
	l = jz
	goto cS
cT:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jA = m.G23
	if l == jA {
		goto aA
	}
	jB = m.G24
	if l == jB {
		goto aA
	}
	jC = m.G5
	if l != jC {
		goto cU
	}
aA:
	jD = m.G23
	eC = base.B2i32(l == jD)
cV:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if eC != 0 {
		goto cW
	}
	if 1073741823 < ah {
		goto aB
	}
	eD = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	jE = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[197])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eF == 0 {
		goto cX
	}
	jG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	ai = jG
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto cZ
	}
	b4 = 1199
	goto t
cU:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eB < eA {
		hh = eA
		goto ag
	}
	eC = eB
	goto cV
cZ:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[187])))
	p = Fn11554(m, ai, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	eG = 1199
	if p != 0 {
		goto c0
	}
	W = 0
	X = eG
	goto f
cW:
	a3 = b + 124
	if 1073741823 < ah {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	if ah == 1073741823 {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		T = a3
		r = l
		goto d
	}
	f7 = a3
	bS = l
	goto ar
cX:
	jH = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	ai = jH
	goto cY
c0:
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jK = m.G23
	if p == jK {
		goto aD
	}
	jL = m.G24
	if p == jL {
		goto aD
	}
	jM = m.G5
	if p != jM {
		goto c1
	}
aD:
	jN = m.G23
	fS = base.B2i32(p == jN)
	goto as
c1:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eJ <= eK {
		fS = eK
		goto as
	}
	W = eJ
	X = eG
	goto f
cv:
	jR = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	J = jR
	goto cw
aE:
	kk = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[192])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fo == 0 {
		goto c2
	}
	km = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	R = km
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if R != 0 {
		goto c4
	}
	w = Q
	y = d
	B = 1212
	goto c
cy:
	jV = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	K = jV
	goto cz
c5:
	if eS == 0 {
		goto c6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eV + 1
c7:
	jW = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = K
	bH = jW
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if 1073741823 < bH {
		aj = aN
		goto y
	}
	eY = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	if eY != 0 {
		aj = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = aN
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	jZ = m.Env.PyObject_VectorcallMethod(m, jY, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jZ
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e8 == a5 {
		bJ = a5
		bK = e5
		bL = a5
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11230(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11230(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11230(m, j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	Q = e8
	goto aE
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
c9:
	eS = Fn11462(m, K, d)
	a = m.M
	if 0 <= eS {
		goto c5
	}
	eT = K
	eU = d
	goto cB
c6:
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(eW < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
		aj = d
		goto y
	}
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	aN = d
	bH = eX
	goto c8
cC:
	bN = m.G1
	Fn11252(m, bN+95369, 1208, bN+2891)
	a = m.M
	Fn11253(m, aM, b+120, b+124, b+104)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[192])))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if fc == 0 {
		goto da
	}
	ka = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	D = ka
db:
	fd = 1211
	if D == 0 {
		bR = fd
		goto av
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fe + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	ff = m.Env.PyObject_VectorcallMethod(m, kd, b+88, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fg {
		goto z
	}
	bO = fg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		fi = bO
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto z
	}
	fi = fh
dd:
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if ff == 0 {
		bR = fd
		goto av
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11230(m, ke)
	a = m.M
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	kf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11230(m, kf)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11230(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	kh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11254(m, aM, kh, ki, kj)
	a = m.M
	Q = ff
	goto aE
da:
	kb = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	D = kb
	goto db
c2:
	kn = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	R = kn
	goto c3
c4:
	ko = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[201])))
	kp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fq == 0 {
		goto de
	}
	kq = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, R, fp)
	a = m.M
	n = kq
df:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	bP = 1212
	if n == 0 {
		bQ = bP
		goto aL
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ks = m.G23
	if n == ks {
		goto aN
	}
	kt = m.G24
	if n == kt {
		goto aN
	}
	ku = m.G5
	if n != ku {
		goto dg
	}
aN:
	kv = m.G23
	fv = base.B2i32(n == kv)
dh:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if fv != 0 {
		goto di
	}
	if 1073741823 < ak {
		goto aO
	}
	fw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	kw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[197])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fy == 0 {
		goto dj
	}
	ky = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	al = ky
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if al != 0 {
		goto dl
	}
	bQ = 1213
aL:
	e = Q
	f = d
	g = 0
	h = bQ
	goto a
de:
	kr = m.Env.PyObject_GetAttr(m, R, fp)
	a = m.M
	n = kr
	goto df
dg:
	ft = 0
	fu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ft <= fu {
		fv = fu
		goto dh
	}
	e = Q
	f = d
	g = ft
	h = bP
	goto a
A:
	kP = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[186])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kQ)+76))
	if fN == 0 {
		goto dm
	}
	kR = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, c, fM, ao)
	a = m.M
	fO = kR
dn:
	fP = 0
	if fP <= fO {
		goto do
	}
	e = Q
	f = d
	g = fP
	h = bP
	goto a
dl:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[187])))
	q = Fn11554(m, al, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto dp
	}
	w = Q
	y = d
	B = 1213
	goto c
di:
	if ak < 1073741824 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ao = n
	goto A
dj:
	kz = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	al = kz
	goto dk
dq:
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if ak == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto B
dp:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kC = m.G23
	if q == kC {
		goto aQ
	}
	kD = m.G24
	if q == kD {
		goto aQ
	}
	kE = m.G5
	if q != kE {
		goto dr
	}
aQ:
	kF = m.G23
	fD = base.B2i32(q == kF)
ds:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if fD == 0 {
		goto dt
	}
	if 1073741823 < am {
		goto aR
	}
	fE = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	kG = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[192])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if fG == 0 {
		goto du
	}
	kI = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	an = kI
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto dw
	}
	w = Q
	y = d
	B = 1214
	goto c
dr:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fB <= fC {
		fD = fC
		goto ds
	}
	e = Q
	f = d
	g = fB
	h = 1213
	goto a
dw:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[196])))
	kM = m.G23
	aO = Fn11553(m, an, kL, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO != 0 {
		goto dx
	}
	bQ = 1214
	goto aL
dt:
	if am < 1073741824 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ao = q
	goto A
du:
	kJ = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	an = kJ
	goto dv
dy:
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if am == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto C
dx:
	fH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		aP = aO
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	kN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = kN
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = kO
	goto A
dm:
	kS = m.Env.PyObject_SetAttr(m, c, fM, ao)
	a = m.M
	fO = kS
	goto dn
do:
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aU:
	G = Q
	o = d
	goto n
cu:
	k0 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[194])))
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fX == 0 {
		goto dA
	}
	k2 = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, S, fW)
	a = m.M
	E = k2
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	if E != 0 {
		goto dC
	}
	b4 = 1200
	goto t
cr:
	a7 = b + 120
	if 1073741823 < ap {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	if ap == 1073741823 {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap == 0 {
		f7 = a7
		bS = p
		goto ar
	}
	T = a7
	r = p
	goto d
cs:
	kZ = m.Env.PyObject_GetAttr(m, c, fU)
	a = m.M
	S = kZ
	goto ct
dA:
	k3 = m.Env.PyObject_GetAttr(m, S, fW)
	a = m.M
	E = k3
	goto dB
dC:
	fY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k4 = m.G23
	if E == k4 {
		goto aW
	}
	k5 = m.G24
	if E == k5 {
		goto aW
	}
	k6 = m.G5
	if E != k6 {
		goto dD
	}
aW:
	k7 = m.G23
	f2 = base.B2i32(E == k7)
dE:
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	k8 = m.G23
	f5 = b + 124
	k9 = m.G24
	if f2 != 0 {
		goto dF
	}
	aQ = k8
dG:
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f6 {
		T = f5
		r = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6 + 1
	T = f5
	r = aQ
	goto d
dD:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dE
	}
	W = f0
	X = 1200
	goto f
dF:
	aQ = k9
	goto dG
co:
	ld = m.Env.PyObject_SetAttr(m, c, f9, r)
	a = m.M
	gb = ld
	goto cp
cq:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aY
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	le = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[186])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if gf == 0 {
		goto dH
	}
	lg = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, c, ge)
	a = m.M
	F = lg
dI:
	gg = 0
	if F != 0 {
		goto dJ
	}
	W = gg
	X = 1201
	goto f
dH:
	lh = m.Env.PyObject_GetAttr(m, c, ge)
	a = m.M
	F = lh
	goto dI
dJ:
	li = m.G23
	if F == li {
		goto aZ
	}
	lj = m.G24
	if F == lj {
		goto aZ
	}
	lk = m.G5
	if F != lk {
		goto dK
	}
aZ:
	ll = m.G23
	gi = base.B2i32(F == ll)
dL:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto a0
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	if gi != 0 {
		goto dM
	}
	G = O
	o = x
	goto n
dK:
	gh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= gh {
		gi = gh
		goto dL
	}
	b2 = F
	b3 = 1201
	goto u
dM:
	lm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[192])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gm == 0 {
		goto dN
	}
	lo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	A = lo
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	gn = 1202
	if A == 0 {
		W = gg
		X = gn
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gp + 1
dP:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aD = m.Env.PyObject_VectorcallMethod(m, lr, b+88, int32(-2147483647), gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if gr < 1073741824 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if aD == bU {
		W = bU
		X = gn
		goto f
	}
	bV = Fn11452(m, O, aD, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	if bV != 0 {
		goto dR
	}
	b2 = aD
	b3 = 1202
	goto u
dN:
	lp = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	A = lp
	goto dO
dQ:
	bT = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gt = bT
dT:
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gu
	if gu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto D
dS:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto D
	}
	gt = gs
	goto dT
dR:
	gv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gv {
		goto a1
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gw
	if gw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto a2
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = bV
	o = x
	goto n
b7:
	lv = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	a8 = lv
	goto b8
b9:
	lG = m.Env.PyObject_GetAttr(m, c, gJ)
	a = m.M
	aq = lG
	goto ca
ai:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	e = G
	f = o
	g = gL
	h = bW
	goto a
ah:
	lB = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	lC = m.G1
	lD = m.G15
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, lC+60018, b)
	a = m.M
	goto ai
cb:
	gM = m.Env.PyObject_Size(m, j)
	a = m.M
	if gM == -1 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE == 0 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	ar = Fn11546(m, aq, aE, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar == 0 {
		w = j
		y = o
		B = 1217
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a4:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gR
	lH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[198])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gT == gR {
		goto dU
	}
	lJ = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, c, gS, ar)
	a = m.M
	gU = lJ
dV:
	gV = 0
	if gV <= gU {
		goto dW
	}
	e = j
	f = o
	g = gV
	h = 1217
	goto a
dU:
	lK = m.Env.PyObject_SetAttr(m, c, gS, ar)
	a = m.M
	gU = lK
	goto dV
dW:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a5:
	lL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[198])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gZ == 0 {
		goto dX
	}
	lN = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c, gY)
	a = m.M
	as = lN
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as != 0 {
		goto dZ
	}
	w = j
	y = o
	B = 1218
	goto c
dX:
	lO = m.Env.PyObject_GetAttr(m, c, gY)
	a = m.M
	as = lO
	goto dY
dZ:
	g0 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[187])))
	g1 = Fn11552(m, as, lQ)
	a = m.M
	if !(g0 <= g1) {
		e = j
		f = o
		g = g0
		h = 1218
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	if g1 == g4 {
		goto d0
	}
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[186])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if g6 == 0 {
		goto d1
	}
	lT = m.G23
	lU = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, c, g5, lT)
	a = m.M
	g7 = lU
d2:
	g8 = 0
	if !(g8 <= g7) {
		e = j
		f = o
		g = g8
		h = 1219
		goto a
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ha = 0
	aS = m.Env.PyObject_VectorcallMethod(m, lY, b+88, int32(-2147483646), ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aS != 0 {
		goto d4
	}
	e = j
	f = o
	g = ha
	h = 1220
	goto a
d1:
	lV = m.G23
	lW = m.Env.PyObject_SetAttr(m, c, g5, lV)
	a = m.M
	g7 = lW
	goto d2
d4:
	hd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hd {
		goto a8
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = he
	if he != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(hf <= 1073741823) {
		L = j
		U = o
		goto h
	}
	hg = hf + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	b5 = hg
	bc = j
	bd = o
	b6 = j
	goto I
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = lZ
	bc = 0
	bd = y
	b6 = w
	goto I
}
