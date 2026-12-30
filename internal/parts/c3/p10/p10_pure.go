//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p9"
	"unsafe"
)

func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn + 72331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn + 104833
	i4 = m.G12
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, bn+104287, b+16)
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
	Fn868(m, iS+72312, 601, iS+2649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF + 72331
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mu
	mv = m.G12
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, iF+96090, b+80)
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
	Fn868(m, h7+72312, v, h7+2649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo + 72331
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo + 104833
	i7 = m.G12
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, bo+104287, b+48)
	a = m.M
	goto h
aC:
	if l2 != 1 {
		goto bE
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 72331
	i0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i0
	i1 = m.G12
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, cm+96090, b)
	a = m.M
	goto h
aD:
	iV = m.G1
	iW = Fn1009(m, l3, l1+l2<<2, b+224, b+192, l2, cj, iV+72331)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr + 16426
	jf = m.G4
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, dr+104538, b+96)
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
	ji = m.G11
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
	jp = m.G10
	jq = m.G9
	dG = base.B2i32(aM == jq)
	d = ad
	e = ad
	f = ad
	g = ad
	h = ad
e:
	jr = Fn1027(m, ac, dC, b+284, b+276, b+280, dD)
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
	kH = m.G21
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
	jl = m.G31
	if dz == jl {
		goto aO
	}
	jm = m.G32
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
	Fn1052(m, bf, b+268, b+264, b+260)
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
	jx = m.G16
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
	jF = m.G13
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+67487, b+128)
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
	jK = m.G16
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, dY, jL)
	a = m.M
	if jM == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dZ = Fn871(m, cu)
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
	aN = Fn856(m, jO)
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
	kE = m.G10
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
	L = Fn857(m, Q, aN)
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
	jX = m.G9
	if w == jX {
		goto a6
	}
	jY = m.G10
	if w == jY {
		goto a6
	}
	jZ = m.G5
	if w != jZ {
		goto cG
	}
a6:
	j0 = m.G9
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
	kw = m.G9
	if X == kw {
		goto a8
	}
	kx = m.G10
	if X == kx {
		goto a8
	}
	ky = m.G5
	if X != ky {
		goto cL
	}
a8:
	kz = m.G9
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
	kt = m.G29
	if cx == kt {
		goto s
	}
	ku = m.G28
	if cx != ku {
		goto cN
	}
	if K != a4 {
		goto s
	}
	a5 = 1
	goto t
cN:
	kv = m.G27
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
	kK = m.G31
	if eP == kK {
		goto cT
	}
	kL = m.G32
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
	a8 = Fn1017(m, k1+878576, i, aQ)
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
	lx = Fn1018(m)
	a = m.M
	if lx != 0 {
		ba = aw
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	ly = m.G1
	lz = m.G22
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+45284, b+176)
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
	kP = m.G22
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+104371, b+144)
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
	eY = 21920
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX + eY
	kS = m.G22
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eX+45284, b+160)
	a = m.M
	D = cF
	goto c
c4:
	eY = 104833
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
		cL = kV + 21920
		goto ax
	}
	e7 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e7
	kX = m.G1
	if e7 == 0 {
		cK = 1
		cL = kX + 104833
		goto ax
	}
	e8 = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e8
	kY = m.G1
	if e8 == 0 {
		cK = 2
		cL = kY + 21920
		goto ax
	}
	kZ = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	k0 = Fn1016(m, kZ, 3)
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
	a9 = Fn1017(m, k2+878596, j, aR)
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
	lc = m.G9
	if N == lc {
		goto bk
	}
	ld = m.G10
	if N == ld {
		goto bk
	}
	le = m.G5
	if N != le {
		goto db
	}
bk:
	lf = m.G9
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
	lr = m.G9
	if O == lr {
		goto bo
	}
	ls = m.G10
	if O == ls {
		goto bo
	}
	lt = m.G5
	if O != lt {
		goto dl
	}
bo:
	lu = m.G9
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
	lE = m.G16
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
	lM = m.G13
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_Format(m, lN, lL+67487, b+112)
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
	lV = m.G18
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
	l5 = m.G18
	if aU == l5 {
		bc = bI
		goto l
	}
	goto k
cc:
	gF = m.G1
	Fn868(m, gF+72312, 622, gF+2649)
	a = m.M
	Fn1052(m, ae, b+272, b+276, b+280)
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
	mb = m.G16
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gJ, mc)
	a = m.M
	if md == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gK = Fn871(m, c0)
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
	mn = m.G21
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
	mo = m.G48
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mp
	bK = Fn878(m, be, gW, gV)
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
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+67975)
	a = m.M
	return 0
}
func Fn11605(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, LD, b, LE, pz, LF, LG, LH, pA, pB, dY, aj, pC, pD, pE, pF int32
	var pG, pH, fP, LI, LJ, LK, LL, fQ, pI, fR, pJ, LM, fS, LN, fT, LO int32
	var pK, fU, pL, pM, fV, pN, pO, fW, P, bC, pP, pQ, fX, LP, LQ, a8 int32
	var dZ, aE, LR, LS, pR, pS, LT, pT, pU, fY, bD, LU, LV, fZ, d0, f0 int32
	var f1, d1, d2, f2, f3, d3, f4, LW, LX, pV, pW, d4, LY, d5, pX, pY int32
	var LZ, pZ, p0, f5, d6, p1, L0, p2, p3, f6, p4, p5, p6, p7, p8, p9 int32
	var f7, qa, L3, L4, L6, qb, Ma, qc, qd, a9, d7, f8, f9, Mb, Mc, Md int32
	var qe, qf, qg, qh, qi, d8, Me, Mf, qj, bE, qk, ql, qm, qn, Mg, Mh int32
	var qo, Mi, Mj, qp, Mk, bF, bG, qq, qr, qs, qt, qu, Ml, qv, Mm, Mn int32
	var ga, qw, Mo, qx, Mp, Mq, Mr, qy, gb, Ms, Mt, Mu, Mv, gc, Mw, Mx int32
	var qz, qA, My, Mz, qB, MA, qC, MB, qD, MC, qE, MD, qF, ME, qG, MF int32
	var qH, MG, qI, MH, qJ, MI, qK, MJ, qL, MK, qM, ML, qN, MM, qO, MN int32
	var qP, x, MO, ba, MP, MQ, d9, qQ, qR, MR, MS, MT, gd, qS, qT, aF int32
	var MU, MV, ea, qU, qV, MW, MX, MY, ge, qW, qX, aG, MZ, M0, eb, qY int32
	var qZ, M1, M2, M3, gf, q0, q1, aH, M4, M5, ec, q2, q3, M6, M7, M8 int32
	var gg, q4, q5, aI, M9, Na, ed, q6, q7, Nb, Nc, Nd, gh, q8, q9, aJ int32
	var Ne, Nf, ee, ra, rb, Ng, Nh, Ni, gi, rc, rd, aK, Nj, Nk, ef, re int32
	var rf, Nl, Nm, Nn, gj, rg, rh, aL, No, Np, eg, ri, rj, Nq, Nr, Ns int32
	var gk, rk, rl, aM, Nt, Nu, eh, rm, rn, Nv, Nw, Nx, gl, ro, rp, aN int32
	var Ny, Nz, ei, rq, rr, NA, NB, NC, gm, rs, rt, aO, bH, ru, ND, NE int32
	var gn, rv, NF, NG, NH, gp, rw, rx, ry, NI, NJ, bI, gq, NK, rz, NL int32
	var rA, NM, NN, gr, gs, rB, rC, rD, NO, NP, rE, NQ, NR, gt, rF, rG int32
	var ej, NS, NT, NU, bb, NV, gu, NW, NX, NY, NZ, ek, el, N0, N1, N2 int32
	var N3, gv, N4, N5, ak, N6, rH, N7, rI, N8, N9, aP, rJ, rK, rL, rM int32
	var Oa, Ob, Oc, rN, rO, Od, gw, Oe, Of, Og, Oh, Oi, bJ, Oj, Ok, bK int32
	var gx, rP, Ol, Om, On, gy, rQ, rR, em, Oo, Op, Oq, bL, Or, Os, Ot int32
	var Ou, Ov, Ow, en, Ox, Oy, Oz, OA, rS, OB, OC, OD, OE, gz, OF, OG int32
	var OH, OI, OJ, bM, OK, OL, bN, gA, rT, OM, ON, OO, gB, rU, rV, eo int32
	var OP, OQ, OR, bO, OS, OT, OU, OV, OW, OX, ep, OY, OZ, O0, O1, rW int32
	var O2, O3, O4, O5, gC, O6, O7, O8, O9, Pa, bP, rX, Pb, Pc, gD, gE int32
	var Pd, rY, gF, Pe, Pf, Pg, gG, rZ, r0, gH, r1, r2, eq, Ph, Pi, Pj int32
	var bQ, Pk, Pl, Pm, Pn, Po, Pp, er, Pq, Pr, Ps, Pt, r3, Pu, Pv, Pw int32
	var Px, gI, Py, Pz, PA, PB, PC, Q, PD, PE, PF, PG, PH, PI, PJ, PK int32
	var PL, PM, PN, PO, gJ, r4, r5, es, et, r6, bR, r7, PP, PQ, PR, gK int32
	var r8, r9, eu, PS, PT, gL, bc, sa, sb, PU, sc, sd, ev, gM, se, sf int32
	var sg, PV, gN, sh, gO, gP, gQ, PW, si, PX, al, PY, gR, PZ, P0, P1 int32
	var ew, sj, sk, sl, P2, P3, P4, P5, gS, P6, sm, P7, P8, P9, Qa, gT int32
	var gU, sn, so, sp, sq, gV, sr, ss, gW, gX, st, su, sv, Qb, Qc, gY int32
	var bd, sw, sx, Qd, sy, ex, S, gZ, sz, sA, sB, g0, g1, sC, Qe, Qf int32
	var g2, q, g3, g4, g5, Qg, Qh, Qi, ey, sD, sE, sF, Qj, Qk, Ql, Qm int32
	var g6, Qn, sG, Qo, Qp, Qq, Qr, g7, sH, sI, g8, sJ, sK, g9, sL, sM int32
	var sN, sO, sP, ha, Qs, Qt, am, sQ, Qu, Qv, Qw, hb, sR, Qx, Qy, Qz int32
	var hc, sS, sT, sU, hd, QA, QB, QC, QD, sV, he, QE, QF, QG, QH, sW int32
	var hf, QI, QJ, QK, QL, sX, hg, QM, QN, QO, QP, sY, hh, QQ, QR, QS int32
	var QT, sZ, hi, QU, QV, QW, QX, s0, hj, QY, QZ, Q0, Q1, s1, hk, Q2 int32
	var Q3, Q4, Q5, s2, hl, Q6, Q7, Q8, Q9, s3, hm, Ra, Rb, Rc, Rd, s4 int32
	var hn, Re, Rf, Rg, Rh, s5, ho, Ri, Rj, Rk, Rl, s6, hp, Rm, Rn, Ro int32
	var Rp, s7, hq, Rq, Rr, Rs, Rt, s8, hr, Ru, Rv, Rw, Rx, s9, hs, Ry int32
	var Rz, RA, RB, ez, RC, RD, bS, bT, RE, ta, RF, tb, RG, RH, ht, hu int32
	var tc, td, hv, RI, RJ, hw, RK, RL, be, RM, hx, te, tf, hy, tg, th int32
	var ti, tj, RN, RO, RP, hz, tk, tl, tm, hA, RQ, RR, RS, RT, tn, hB int32
	var RU, RV, RW, RX, to, hC, RY, RZ, R0, R1, tp, hD, R2, R3, R4, R5 int32
	var tq, hE, R6, R7, R8, R9, tr, hF, Sa, Sb, Sc, Sd, ts, hG, Se, Sf int32
	var Sg, Sh, tt, hH, Si, Sj, Sk, Sl, tu, hI, Sm, Sn, So, Sp, tv, hJ int32
	var Sq, Sr, Ss, St, tw, hK, Su, Sv, Sw, Sx, tx, hL, Sy, Sz, SA, SB int32
	var hM, SC, SD, bU, SE, ty, SF, tz, SG, SH, hN, hO, tA, tB, tC, SI int32
	var SJ, hP, SK, SL, bf, SM, hQ, tD, tE, hR, tF, tG, tH, tI, p, tJ int32
	var SN, SO, SP, tK, tL, tM, hS, SQ, SR, SS, ST, tN, hT, SU, SV, SW int32
	var SX, tO, hU, SY, SZ, S0, S1, tP, hV, S2, S3, S4, S5, tQ, hW, S6 int32
	var S7, S8, S9, tR, hX, Ta, Tb, Tc, Td, tS, hY, Te, Tf, Tg, Th, tT int32
	var hZ, Ti, Tj, Tk, Tl, tU, h0, Tm, Tn, To, Tp, tV, h1, Tq, Tr, Ts int32
	var Tt, tW, h2, Tu, Tv, Tw, Tx, tX, h3, Ty, Tz, TA, TB, tY, h4, TC int32
	var TD, TE, TF, tZ, h5, TG, TH, TI, TJ, t0, h6, TK, TL, TM, TN, t1 int32
	var h7, TO, TP, TQ, TR, t2, h8, TS, TT, TU, TV, t3, h9, TW, TX, TY int32
	var TZ, t4, ia, T1, T2, T3, T4, t5, ib, T5, T6, T7, T8, t6, ic, T9 int32
	var Ua, Ub, Uc, t7, id, Ud, Ue, Uf, Ug, t8, ie, Uh, Ui, Uj, Uk, t9 int32
	var ig, Ul, Um, Un, Uo, ua, ih, Up, Uq, Ur, Us, ub, ii, Ut, Uu, Uv int32
	var Uw, uc, ij, Ux, Uy, Uz, UA, eA, UB, UC, bV, bW, UD, ud, UE, ue int32
	var UF, UG, ik, il, uf, ug, uh, UH, UI, im, UJ, UK, bg, UL, in, ui int32
	var uj, io, uk, ul, um, un, UM, UN, UO, ip, uo, up, uq, iq, UP, UQ int32
	var UR, US, ur, ir, UT, UU, UV, UW, us, is, UX, UY, UZ, U0, ut, it int32
	var U1, U2, U3, U4, uu, iu, U5, U6, U7, U8, uv, iv, U9, Va, Vb, Vc int32
	var uw, iw, Vd, Ve, Vf, Vg, ux, ix, Vh, Vi, Vj, Vk, uy, iy, Vl, Vm int32
	var Vn, Vo, uz, iz, Vp, Vq, Vr, Vs, uA, iA, Vt, Vu, Vv, Vw, uB, iB int32
	var Vx, Vy, Vz, VA, uC, iC, VB, VC, VD, VE, uD, iD, VF, VG, VH, VI int32
	var iE, VJ, VK, bX, VL, uE, VM, uF, VN, VO, iF, iG, uG, uH, uI, VP int32
	var VQ, iH, VR, VS, bh, VT, iI, uJ, uK, iJ, uL, uM, uN, uO, F, uP int32
	var VU, VV, VW, uQ, uR, uS, iK, VX, VY, VZ, V0, uT, iL, V1, V2, V3 int32
	var V4, eB, V5, V6, bY, bZ, V7, uU, V8, uV, V9, Wa, iM, iN, uW, uX int32
	var uY, Wb, Wc, iO, Wd, We, bi, Wf, iP, uZ, u0, iQ, u1, u2, u3, u4 int32
	var Wg, Wh, Wi, iR, u5, u6, u7, iS, Wj, Wk, Wl, Wm, u8, iT, Wn, Wo int32
	var Wp, Wq, u9, iU, Wr, Ws, Wt, Wu, va, iV, Wv, Ww, Wx, Wy, vb, iW int32
	var Wz, WA, WB, WC, vc, iX, WD, WE, WF, WG, vd, iY, WH, WI, WJ, WK int32
	var ve, iZ, WL, WM, WN, WO, vf, i0, WP, WQ, WR, WS, vg, i1, WT, WU int32
	var WV, WW, eC, i2, WX, WY, WZ, W0, i3, W1, eD, i4, L, vh, W2, vi int32
	var vj, vk, i5, vl, vm, vn, W3, i6, vo, vp, W4, vq, W5, i7, W6, vr int32
	var W7, W8, vs, vt, vu, eE, i8, eF, B, W9, Xa, an, Xb, vv, Xc, vw int32
	var Xd, Xe, bj, vx, vy, Xf, Xg, aQ, vz, vA, i9, ja, Xh, Xi, Xj, vB int32
	var Xk, Xl, vC, vD, vE, vF, v, b0, Xm, Xn, Xo, Xp, Z, jb, Xq, Xr int32
	var Xs, jc, vG, Xt, Xu, Xv, Xw, vH, vI, vJ, b1, vK, Xx, Xy, Xz, XA int32
	var aa, jd, XB, XC, je, vL, jf, XD, XE, XF, vM, XG, XH, vN, vO, vP int32
	var vQ, vR, b2, XI, XJ, XK, XL, aR, vS, XM, aS, vT, vU, vV, jg, XN int32
	var XO, XP, vW, XQ, XR, vX, vY, vZ, v0, jh, b3, XS, XT, XU, XV, aT int32
	var v1, XW, aU, v2, v3, ji, XX, XY, XZ, v4, X0, X1, v5, v6, v7, v8 int32
	var v9, b4, X2, X3, X4, X5, aV, wa, X6, aW, wb, wc, wd, jj, X7, X8 int32
	var X9, we, Ya, Yb, wf, wg, wh, wi, Yc, Yd, Ye, Yf, Yg, ao, Yh, wj int32
	var wk, wl, wm, Yi, Yj, Yk, wn, wo, wp, jk, wq, wr, jl, ws, wt, jm int32
	var wu, wv, jn, b5, Yl, Ym, Yn, Yo, jo, ww, Yp, wx, Yq, Yr, Ys, Yt int32
	var wy, jp, wz, wA, jq, b6, Yu, Yv, Yw, Yx, jr, wB, Yy, wC, Yz, YA int32
	var YB, YC, wD, js, wE, wF, jt, b7, YD, YE, YF, YG, ju, wG, YH, YI int32
	var wH, jv, wI, YJ, wJ, wK, YK, YL, YM, wL, jw, wM, wN, jx, b8, YN int32
	var YO, YP, YQ, jy, wO, YR, wP, YS, YT, YU, YV, wQ, jz, wR, wS, jA int32
	var b9, YW, YX, YY, YZ, jB, wT, Y0, wU, Y1, Y2, Y3, Y4, wV, jC, wW int32
	var wX, jD, ca, Y5, Y6, Y7, Y8, jE, wY, Y9, wZ, Za, Zb, Zc, Zd, w0 int32
	var jF, w1, w2, jG, eG, Ze, w3, Zf, Zg, cb, Zh, Zi, w4, w5, w6, Zj int32
	var Zk, w7, w8, cc, w9, Zl, Zm, Zn, Zo, jH, xa, Zp, Zq, Zr, jI, xb int32
	var jJ, Zs, Zt, Zu, xc, xd, Zv, Zw, xe, xf, jK, xg, xh, cd, ce, Zx int32
	var Zy, Zz, ZA, bk, ZB, ZC, ZD, ZE, ZF, ZG, xi, xj, jL, jM, ZH, ZI int32
	var ZJ, xk, ZK, ZL, xl, xm, jN, xn, xo, xp, ZM, ZN, ZO, jO, ZP, ZQ int32
	var jP, eH, ZR, xq, ZS, xr, ZT, ZU, aX, jQ, xs, xt, eI, cf, ZV, ZW int32
	var ZX, ZY, jR, ZZ, Z0, Z1, jS, xu, xv, xw, xx, u, xy, jT, jU, Z2 int32
	var Z3, Z4, xz, Z5, Z6, xA, jV, xB, xC, jW, cg, Z7, Z8, Z9, aaa, jX int32
	var xD, aab, jY, aac, aad, aae, xE, xF, aaf, aag, xG, xH, jZ, xI, xJ, j0 int32
	var ch, aah, aai, aaj, aak, j1, xK, aal, aam, aan, j2, xL, j3, aao, aap, aaq int32
	var xM, xN, aar, aas, xO, xP, j4, xQ, xR, j5, ci, aat, aau, aav, aaw, j6 int32
	var xS, aax, j7, aay, aaz, aaA, xT, xU, aaB, aaC, xV, xW, j8, xX, xY, j9 int32
	var cj, aaD, aaE, aaF, aaG, ka, xZ, aaH, kb, aaI, aaJ, aaK, x0, x1, aaL, aaM int32
	var x2, x3, kc, x4, x5, x6, kd, aaN, aaO, aaP, aaQ, ck, aaR, x7, aaS, aaT int32
	var aaU, ab, aaV, aaW, ke, x8, kf, x9, kg, ya, yb, yc, kh, yd, ye, ki int32
	var aaX, aaY, aaZ, yf, yg, aa0, aa1, yh, yi, kj, yj, yk, kk, cl, aa2, aa3 int32
	var aa4, aa5, kl, yl, aa6, km, aa7, aa8, aa9, ym, yn, aba, abb, yo, yp, kn int32
	var yq, yr, ko, cm, abc, abd, abe, abf, kp, ys, abg, kq, abh, abi, abj, yt int32
	var yu, abk, abl, yv, yw, kr, yx, yy, yz, yA, abm, abn, abo, abp, ks, abq int32
	var yB, abr, abs, abt, abu, yC, kt, yD, yE, yF, ku, yG, yH, yI, yJ, abv int32
	var abw, abx, aby, cn, yK, abz, abA, abB, abC, kv, yL, abD, yM, abE, abF, abG int32
	var abH, yN, kw, yO, yP, kx, co, abI, abJ, abK, abL, ky, yQ, abM, yR, abN int32
	var abO, abP, abQ, yS, kz, yT, yU, kA, kB, abR, yV, abS, yW, yX, cp, yY int32
	var abT, abU, abV, abW, kC, yZ, abX, kD, abY, abZ, ab0, y0, y1, ab1, ab2, y2 int32
	var y3, kE, y4, y5, kF, cq, ab3, ab4, ab5, ab6, kG, y6, ab7, kH, ab8, ab9 int32
	var aca, y7, y8, acb, acc, y9, za, kI, zb, zc, kJ, cr, acd, ace, acf, acg int32
	var kK, zd, ach, kL, aci, acj, ack, ze, zf, acl, acm, zg, zh, kM, zi, zj int32
	var kN, cs, acn, aco, acp, acq, kO, zk, acr, kP, acs, act, acu, zl, zm, acv int32
	var acw, zn, zo, kQ, zp, zq, zr, acx, acy, acz, acA, kR, zs, acB, zt, acC int32
	var acD, acE, acF, zu, kS, zv, zw, kT, zx, zy, eJ, kU, acG, zz, acH, zA int32
	var ct, kV, acI, acJ, acK, acL, kW, zB, acM, kX, acN, acO, acP, zC, zD, acQ int32
	var acR, zE, cu, kY, zF, zG, eK, cv, acS, acT, acU, acV, kZ, zH, zI, zJ int32
	var acW, zK, acX, acY, acZ, zL, k0, zM, zN, ac0, eL, cw, k1, ac1, ac2, ac3 int32
	var zO, ac4, ac5, zP, zQ, r, k2, zR, zS, k3, cx, ac6, ac7, ac8, ac9, k4 int32
	var zT, ada, adb, adc, k5, zU, k6, add, ade, adf, zV, zW, adg, adh, zX, zY int32
	var k7, zZ, z0, z1, z2, adi, adj, adk, adl, k8, adm, z3, adn, ado, adp, adq int32
	var z4, k9, z5, z6, la, z7, z8, z9, lb, Aa, adr, ads, adt, Ab, adu, adv int32
	var adw, adx, Ac, ady, adz, adA, adB, Ad, adC, adD, adE, adF, Ae, adG, adH, adI int32
	var adJ, Af, adK, adL, adM, adN, Ag, adO, adP, adQ, adR, Ah, adS, adT, adU, adV int32
	var Ai, adW, adX, adY, adZ, Aj, ad0, ad1, ad2, ad3, Ak, ad4, ad5, ad6, ad7, Al int32
	var ad8, ad9, aea, aeb, Am, aec, aed, aee, aef, An, aeg, aeh, aei, aej, Ao, aek int32
	var ael, aem, aen, Ap, aeo, aep, aeq, aer, Aq, aes, aet, aeu, aev, Ar, aew, aex int32
	var aey, aez, As, At, Au, aeA, aeB, aeC, aeD, lc, Av, Aw, ld, cy, aeE, aeF int32
	var aeG, aeH, le, Ax, aeI, Ay, aeJ, aeK, aeL, aeM, Az, lf, AA, AB, lg, cz int32
	var aeN, aeO, aeP, aeQ, lh, AC, aeR, aeS, AD, li, AE, aeT, AF, AG, aeU, aeV int32
	var aeW, AH, lj, AI, AJ, lk, cA, aeX, aeY, aeZ, ae0, ll, AK, ae1, AL, ae2 int32
	var ae3, ae4, ae5, AM, lm, AN, AO, eM, ln, ae6, AP, ae7, AQ, cB, AR, ae8 int32
	var ae9, afa, afb, lo, AS, afc, lp, afd, afe, aff, AT, AU, afg, afh, AV, AW int32
	var lq, AX, AY, lr, cC, afi, afj, afk, afl, ls, AZ, afm, lt, afn, afo, afp int32
	var A0, A1, afq, afr, A2, A3, lu, A4, A5, lv, cD, afs, aft, afu, afv, lw int32
	var A6, afw, afx, afy, lx, A7, ly, afz, afA, afB, A8, A9, afC, afD, Ba, Bb int32
	var lz, Bc, Bd, lA, cE, afE, afF, afG, afH, lB, Be, afI, afJ, afK, lC, Bf int32
	var lD, afL, afM, afN, Bg, Bh, afO, afP, Bi, Bj, lE, Bk, Bl, lF, cF, afQ int32
	var afR, afS, afT, lG, Bm, afU, lH, afV, afW, afX, Bn, Bo, afY, afZ, Bp, Bq int32
	var lI, Br, Bs, Bt, Bu, af0, af1, af2, af3, lJ, af4, Bv, af5, af6, af7, af8 int32
	var Bw, lK, Bx, By, lL, Bz, BA, eN, lM, af9, BB, aga, BC, cG, BD, agb int32
	var agc, agd, age, lN, BE, agf, lO, agg, agh, agi, BF, BG, agj, agk, BH, BI int32
	var lP, BJ, BK, lQ, cH, agl, agm, agn, ago, lR, BL, agp, lS, agq, agr, ags int32
	var BM, BN, agt, agu, BO, BP, lT, BQ, BR, lU, cI, agv, agw, agx, agy, lV int32
	var BS, agz, lW, agA, agB, agC, BT, BU, agD, agE, BV, BW, lX, BX, BY, lY int32
	var cJ, agF, agG, agH, agI, lZ, BZ, agJ, l1, agK, agL, agM, B0, B1, agN, agO int32
	var B2, B3, l2, B4, B5, l3, cK, agP, agQ, agR, agS, l4, B6, agT, l5, agU int32
	var agV, agW, B7, B8, agX, agY, B9, Ca, l6, Cb, Cc, Cd, Ce, agZ, ag0, ag1 int32
	var ag2, l7, ag3, Cf, ag4, ag5, ag6, ag7, Cg, l8, Ch, Ci, l9, ma, Cj, Ck int32
	var Cl, ag8, ag9, cL, mb, aha, Cm, ahb, Cn, ahc, ahd, mc, md, Co, Cp, bl int32
	var ahe, Cq, Cr, me, Cs, Ct, eO, Cu, ahf, Cv, Cw, mf, Cx, Cy, eP, ahg int32
	var mg, s, bm, mh, ahh, Cz, ahi, ahj, o, mi, ahk, mj, ahl, ahm, ahn, eQ int32
	var CA, CB, mk, CC, aho, ahp, CD, CE, CF, ahq, ahr, CG, CH, ahs, aht, CI int32
	var CJ, CK, ahu, ahv, CL, CM, ahw, ahx, CN, CO, CP, ahy, ahz, CQ, CR, cM int32
	var CS, ahA, ahB, ahC, ahD, ac, ml, ahE, ahF, mm, CT, ahG, ahH, ahI, CU, ahJ int32
	var ahK, CV, CW, CX, CY, cN, CZ, ahL, ahM, ahN, ahO, ap, mn, ahP, ahQ, ahR int32
	var ahS, C0, ahT, ahU, C1, C2, C3, C4, cO, C5, ahV, ahW, ahX, ahY, aq, mo int32
	var ahZ, ah0, ah1, ah2, C6, ah3, ah4, C7, C8, C9, Da, cP, Db, ah5, ah6, ah7 int32
	var ah8, ad, mp, ah9, aia, mq, Dc, aib, aic, aid, Dd, aie, aif, De, Df, Dg int32
	var Dh, cQ, Di, aig, aih, aii, aij, ae, mr, aik, ail, ms, Dj, aim, ain, aio int32
	var Dk, aip, aiq, Dl, Dm, Dn, Do, cR, Dp, air, ais, ait, aiu, ar, mt, aiv int32
	var aiw, aix, aiy, Dq, aiz, aiA, Dr, Ds, Dt, Du, cS, Dv, aiB, aiC, aiD, aiE int32
	var af, mu, aiF, aiG, mv, Dw, aiH, aiI, aiJ, Dx, aiK, aiL, Dy, Dz, DA, DB int32
	var cT, DC, aiM, aiN, aiO, aiP, as, mw, aiQ, aiR, aiS, aiT, DD, aiU, aiV, DE int32
	var DF, DG, DH, cU, DI, aiW, aiX, aiY, aiZ, at, mx, ai0, ai1, ai2, ai3, DJ int32
	var ai4, ai5, DK, DL, DM, DN, cV, DO, ai6, ai7, ai8, ai9, au, my, aja, ajb int32
	var ajc, ajd, DP, aje, ajf, DQ, DR, DS, DT, cW, DU, ajg, ajh, aji, ajj, av int32
	var mz, ajk, ajl, ajm, ajn, DV, ajo, ajp, DW, DX, DY, DZ, cX, D0, ajq, ajr int32
	var ajs, ajt, ag, mA, aju, ajv, ajw, ajx, ajy, ajz, D1, ajA, ajB, D2, D3, D4 int32
	var D5, cY, D6, ajC, ajD, ajE, ajF, aw, mB, ajG, ajH, ajI, ajJ, D7, ajK, ajL int32
	var D8, D9, Ea, Eb, cZ, Ec, ajM, ajN, ajO, ajP, T, mC, ajQ, eR, ajR, ajS int32
	var Ed, ajT, ajU, ax, ajV, Ee, ajW, Ef, ajX, ajY, mD, Eg, Eh, ajZ, aj0, aj1 int32
	var aj2, aj3, Ei, aj4, aj5, Ej, Ek, El, Em, c0, En, aj6, aj7, aj8, aj9, ay int32
	var mE, aka, akb, akc, akd, Eo, ake, akf, Ep, Eq, Er, Es, akg, akh, aki, akj int32
	var az, akk, akl, mF, Et, Eu, mG, Ev, akm, akn, ako, Ew, Ex, Ey, Ez, mH int32
	var EA, EB, EC, mI, ED, EE, akp, akq, c1, akr, EF, aks, EG, akt, aku, mJ int32
	var mK, EH, EI, EJ, akv, EK, EL, mL, EM, EN, eS, EO, akw, EP, eT, eU int32
	var U, mM, EQ, ER, ES, mN, ET, EU, akx, EV, w, mO, EW, aky, akz, akA int32
	var eV, EX, EY, mP, EZ, eW, c2, akB, akC, akD, akE, mQ, t, E0, akF, akG int32
	var akH, akI, E1, E2, akJ, akK, E3, E4, mR, E5, E6, c3, mS, c4, akL, akM int32
	var akN, akO, bn, akP, E7, akQ, akR, E8, E9, Fa, akS, eX, akT, akU, akV, Fb int32
	var akW, akX, Fc, Fd, mT, Fe, Ff, c5, mU, c6, akY, akZ, ak0, ak1, bo, ak2 int32
	var Fg, ak3, ak4, Fh, Fi, Fj, ak5, eY, ak6, ak7, ak8, Fk, ak9, ala, Fl, Fm int32
	var mV, Fn, Fo, c7, mW, c8, alb, alc, ald, ale, bp, alf, Fp, alg, alh, Fq int32
	var Fr, Fs, ali, eZ, alj, alk, all, Ft, alm, aln, Fu, Fv, mX, Fw, Fx, c9 int32
	var da, alo, alp, alq, alr, mY, Fy, als, alt, alu, alv, Fz, FA, alw, alx, FB int32
	var FC, mZ, FD, FE, db, dc, aly, alz, alA, alB, m0, FF, alC, alD, alE, alF int32
	var FG, FH, alG, alH, FI, FJ, m1, FK, FL, dd, de, alI, alJ, alK, alL, m2 int32
	var FM, alM, alN, alO, alP, alQ, alR, alS, FN, FO, alT, alU, FP, FQ, m3, FR int32
	var FS, m4, alV, alW, alX, m5, FT, alY, alZ, al0, m6, FU, FV, m7, FW, al1 int32
	var al2, al3, al4, m8, FX, FY, FZ, F0, m9, F1, F2, F3, F4, e0, al5, F5 int32
	var al6, al7, g, F6, al8, al9, ama, F7, amb, amc, amd, ame, F8, F9, amf, amg int32
	var amh, Ga, ami, amj, amk, aml, Gb, Gc, amm, amn, amo, Gd, amp, amq, amr, ams int32
	var Ge, Gf, df, na, amt, amu, amv, amw, nb, e1, amx, amy, e2, amz, amA, Gg int32
	var amB, amC, Gh, e3, amD, amE, amF, amG, amH, Gi, amI, amJ, Gj, nc, Gk, Gl int32
	var e4, dg, amK, amL, amM, amN, nd, amO, amP, amQ, amR, Gm, Gn, amS, amT, Go int32
	var ne, Gp, Gq, e5, dh, amU, amV, amW, amX, nf, amY, amZ, am0, am1, Gr, Gs int32
	var am2, am3, Gt, ng, Gu, Gv, e6, di, am4, am5, am6, am7, nh, am8, am9, ana int32
	var anb, Gw, Gx, anc, and, Gy, ni, Gz, GA, e7, dj, ane, anf, ang, anh, nj int32
	var ani, anj, ank, anl, GB, GC, anm, ann, GD, nk, GE, GF, e8, dk, ano, anp int32
	var anq, anr, nl, ans, ant, anu, anv, GG, GH, anw, anx, GI, nm, GJ, GK, e9 int32
	var dl, anz, anA, anB, anC, nn, anD, anE, anF, anG, GL, GM, anH, anI, GN, no int32
	var GO, GP, fa, dm, anJ, anK, anL, anM, np, anN, anO, anP, nq, GQ, anQ, anR int32
	var anS, GR, GS, anT, anU, GT, nr, GU, GV, fb, dn, anV, anW, anX, anY, ns int32
	var anZ, an0, an1, an2, GW, GX, an3, an4, GY, nt, GZ, G4, fc, do, an5, an6 int32
	var an7, an8, nu, an9, aoa, aob, aoc, Ha, Hb, aod, aoe, Hc, nv, Hd, He, fd int32
	var dp, aof, aog, aoh, aoi, nw, aoj, aok, aol, aom, Hf, Hg, aon, aoo, Hh, nx int32
	var Hi, Hj, fe, dq, aop, aoq, aor, aos, ny, aot, aou, aov, aow, Hk, nz, Hl int32
	var Hm, aox, ff, Hn, aoy, aoz, aoA, Ho, aoB, aoC, Hp, nA, Hq, Hr, nB, aoD int32
	var aoE, Hs, aoF, aoG, Ht, aA, aoH, Hu, aoI, Hv, aoJ, aoK, nC, Hw, Hx, nD int32
	var dr, aoL, aoM, aoN, aoO, bq, aoP, aoQ, aoR, aoS, aoT, Hy, Hz, nE, HA, HB int32
	var HC, nF, aoU, aoV, aoW, HD, aoX, aoY, HE, HF, nG, nH, HG, HH, fg, ds int32
	var aoZ, ao0, ao1, ao2, nI, ao3, ao4, ao5, nJ, HI, ao6, ao7, ao8, HJ, HK, ao9 int32
	var apa, HL, nK, HM, HN, HO, nL, apb, apc, apd, ape, nM, dt, apf, apg, aph int32
	var api, nN, apj, apk, HP, nO, HQ, apl, HR, nP, HS, nQ, HT, HU, apm, apn int32
	var apo, HV, HW, app, apq, HX, HY, nR, HZ, H0, fh, du, apr, aps, apt, apu int32
	var nS, apv, apw, apx, nT, H1, apy, apz, apA, H2, H3, apB, apC, H4, H5, nU int32
	var H6, H7, fi, dv, apD, apE, apF, apG, nV, apH, apI, apJ, nW, H8, apK, apL int32
	var apM, H9, Ia, apN, apO, Ib, Ic, nX, Id, Ie, fj, dw, apP, apQ, apR, apS int32
	var nY, apT, apU, apV, nZ, If, apW, apX, apY, Ig, Ih, apZ, ap0, Ii, Ij, n0 int32
	var Ik, Il, n1, dx, ap1, ap2, ap3, ap4, n2, ap5, ap6, Im, R, In, n3, Io int32
	var Ip, ap7, ap8, ap9, Iq, Ir, aqa, aqb, Is, n4, It, Iu, fk, dy, aqc, aqd int32
	var aqe, aqf, n5, aqg, aqh, aqi, aqj, Iv, Iw, aqk, aql, Ix, n6, Iy, Iz, fl int32
	var dz, aqm, aqn, aqo, aqp, n7, aqq, aqr, aqs, aqt, IA, IB, aqu, aqv, IC, n8 int32
	var ID, IE, fm, dA, aqw, aqx, aqy, aqz, n9, aqA, aqB, aqC, oa, IF, aqD, aqE int32
	var aqF, IG, IH, aqG, aqH, II, ob, IJ, IK, fn, dB, aqI, aqJ, aqK, aqL, oc int32
	var aqM, aqN, aqO, od, IL, aqP, aqQ, aqR, IM, IN, aqS, aqT, IO, oe, IP, IQ int32
	var fo, dC, aqU, aqV, aqW, aqX, of, aqY, aqZ, aq0, og, IR, aq1, aq2, aq3, IS int32
	var IT, aq4, aq5, IU, oh, IV, IW, fp, dD, aq6, aq7, aq8, aq9, oi, ara, arb int32
	var arc, ard, IX, IY, are, arf, IZ, oj, I0, I1, fq, dE, arg, arh, ari, arj int32
	var ok, ark, arl, arm, arn, I2, I3, aro, arp, I4, ol, I5, I6, fr, dF, arq int32
	var arr, ars, art, om, aru, arv, arw, arx, I7, I8, ary, arz, I9, on, Ja, Jb int32
	var fs, dG, arA, arB, arC, arD, oo, arE, arF, arG, arH, Jc, Jd, arI, arJ, Je int32
	var op, Jf, Jg, Jh, Ji, arK, arL, arM, oq, arN, Jj, arO, arP, arQ, arR, or int32
	var Jk, Jl, os, Jm, Jn, Jo, arS, arT, br, Jp, Jq, Jr, Js, Jt, aY, Ju int32
	var Jv, Jw, Jx, bs, ot, ou, arU, V, ov, arV, Jy, arW, arX, G, arY, ow int32
	var Jz, arZ, ar0, ar1, ft, JA, JB, dH, dI, ar2, ar3, ar4, ar5, ox, ar6, ar7 int32
	var fu, ar8, ar9, JC, asa, asb, oy, fv, asc, asd, ase, asf, asg, JD, ash, asi int32
	var JE, JF, oz, JG, JH, dJ, dK, asj, ask, asl, asm, oA, asn, aso, asp, oB int32
	var JI, asq, asr, ass, JJ, JK, ast, asu, JL, JM, oC, JN, JO, dL, dM, asv int32
	var asw, asx, asy, oD, asz, asA, asB, asC, JP, JQ, asD, asE, JR, JS, oE, JT int32
	var JU, oF, asF, asG, asH, oG, asI, JV, JW, asJ, asK, asL, asM, oH, JX, JY int32
	var JZ, J0, J1, J2, oI, J3, J4, fw, dN, asN, asO, asP, asQ, oJ, asR, asS int32
	var J5, oK, J6, asT, J7, J8, J9, asU, asV, asW, oL, Ka, Kb, fx, fy, asX int32
	var asY, bt, asZ, as0, fz, dO, Kc, Kd, Ke, bu, as1, as2, as3, oM, Kf, Kg int32
	var as4, bv, as5, as6, as7, oN, Kh, Ki, oO, Kj, Kk, Kl, oP, Km, Kn, Ko int32
	var Kp, as8, as9, ata, Kq, oQ, oR, Kr, Ks, Kt, Ku, fA, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, o4, bw, bx, Kv, Kw, o5, o6, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, pf, Kx, Ky, Kz, KA, KB, W, X, Y int32
	var KC, C, D, E, KD, KE, pg, aZ, a0, a1, ph, KF, KG, KH, KI, KJ int32
	var KK, KL, KM, KN, KO, KP, KQ, KR, dP, dQ, dR, pi, I, J, K, pj int32
	var KS, KT, KU, KV, KW, KX, KY, KZ, K0, dS, dT, K1, fB, fC, fD, pk int32
	var pl, fE, fF, fG, pm, ah, ai, K2, K3, K4, K5, a2, a3, a4, a5, a6 int32
	var K6, K7, K8, pn, po, pp, pq, pr, atb, atc, atd, dU, dV, dW, dX, K9 int32
	var y, z, A, ps, H, fH, fI, pt, N, O, La, c, d, e, f, Lb int32
	var ate, atf, atg, Lc, Ld, Le, Lf, Lg, fJ, a7, aB, aC, Lh, Li, Lj, pu int32
	var h, i, j, k, l, n, fK, Lk, Ll, by, bz, bA, pv, bB, pw, fL int32
	var Lm, Ln, fM, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, ath, Ly, ati int32
	var atj, px, Lz, fN, atk, LA, LB, atl, atm, atn, ato, atp, atq, LC, py int32
	var atr, ats, att, atu, fO, atv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LM, P6, Qn, Xq, Xr, XB, XM, XW, X6, Yh, Yp, Yy, YH, YR, Y0, Y9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Zp, ZB, ZZ, aab, aal, aax, aaH, aaV, aa6, abg, abq, abD, abM, abX, ab7, ach
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = acr, acB, acM, acW, ada, adm, aeI, aeR, ae1, afc, afm, afw, afI, afU, af4, agf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agp, agz, agJ, agT, ag3, ahE, ahP, ahZ, ah9, aik, aiv, aiF, aiQ, ai0, aja, ajk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aju, ajw, ajG, ajQ, aka, akk, akF, akP, ak2, alf, als, alC, alM, alP, alY, amx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amO, amY, am8, ani, ans, anD, anN, anZ, an9, aoj, aot, aoP, ao3, apj, apv, apH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = apT, ap5, aqg, aqq, aqA, aqM, aqY, ara, ark, aru, arE, arN, ar6, asn, asz, asI
	_ = asR
	aD = 0
	LD = m.G0
	b = LD - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	LE = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[27])))
	if pz == aD {
		goto ej
	}
	if pz == l0 {
		py = aD
		goto R
	}
	LF = m.G1
	LG = m.G6
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	m.Env.PyErr_SetString(m, LH, LF+103639)
	a = m.M
	py = -1
R:
	m.G0 = b + 272
	return py
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pA {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pA + 1
ek:
	pB = m.G1
	*(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[27]))) = l0
	dY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[28]))) = dY
	aj = 1
	if dY == 0 {
		a7 = aj
		goto m
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pC {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = pC + 1
el:
	pD = m.G1
	pE = m.Env.PyImport_AddModuleRef(m, pD+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[29]))) = pE
	if pE == 0 {
		a7 = aj
		goto m
	}
	pF = m.G1
	pG = m.Env.PyImport_AddModuleRef(m, pF+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[30]))) = pG
	if pG == 0 {
		a7 = aj
		goto m
	}
	pH = 0
	fP = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[27])))
	LJ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[29])))
	LK = m.Env.PyObject_SetAttrString(m, LI, fP+84169, LJ)
	a = m.M
	if LK < pH {
		aB = pH
		aC = aj
		goto j
	}
	LL = m.G7
	fQ = *(*int32)(unsafe.Add(a, uint32(LL)))
	if fQ&-65536 == 51314688 {
		goto S
	}
	pI = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fQ)>>(uint(pI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR + 59829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fR + 46433
	pJ = b + 64
	LM = m.Env.PyOS_snprintf(m, pJ, int32(200), fR+68343, b+pI)
	a = m.M
	fS = 0
	LN = m.Env.PyErr_WarnEx(m, fS, pJ, int32(1))
	a = m.M
	if fS <= LN {
		goto S
	}
	Lh = fS
	Li = 1
	Lj = 0
em:
	pu = 0
	h = Lh
	i = pu
	j = Li
	k = Lj
	l = pu
	n = pu
b:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fK == 0 {
		goto x
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Lk {
		goto x
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Ll
	if Ll != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
x:
	by = h
	bz = i
	bA = l
	pv = j
	bB = k
	pw = n
T:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fL == 0 {
		goto y
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Lm {
		goto y
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Ln
	if Ln != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
y:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fM == 0 {
		goto z
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Lo {
		goto z
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Lp
	if Lp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Lq {
		goto A
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Lr
	if Lr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	if bA == 0 {
		goto B
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Ls {
		goto B
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Lt
	if Lt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
B:
	if by == 0 {
		goto C
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Lu {
		goto C
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Lv
	if Lv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
C:
	if bB == 0 {
		goto D
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Lw {
		goto D
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Lx
	if Lx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	ath = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(ath)+uint32(_consts[27])))
	if Ly == 0 {
		goto en
	}
	ati = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(ati)+uint32(_consts[28])))
	if pw^1|base.B2i32(atj == 0) != 0 {
		fN = Ly
		goto eo
	}
	px = m.G1
	Fn11626(m, px+59824, pv, px+2932)
	a = m.M
	Lz = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[27])))
	if Lz == 0 {
		goto k
	}
	fN = Lz
eo:
	atk = m.G1
	*(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[27]))) = 0
	LA = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < LA {
		goto k
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = LB
	if LB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
k:
	atp = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[27])))
	if atq != 0 {
		goto ep
	}
	LC = -1
eq:
	py = LC
	goto R
j:
	Lh = aB
	Li = aC
	Lj = 0
	goto em
m:
	aB = 0
	aC = a7
	goto j
S:
	fT = 0
	LO = m.G1
	pK = m.Env.PyTuple_New(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[31]))) = pK
	if pK == fT {
		aB = fT
		aC = aj
		goto j
	}
	fU = 0
	pL = m.G1
	pM = m.Env.PyBytes_FromStringAndSize(m, pL+104833, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[32]))) = pM
	if pM == fU {
		aB = fU
		aC = aj
		goto j
	}
	fV = 0
	pN = m.G1
	pO = m.Env.PyUnicode_FromStringAndSize(m, pN+104833, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[33]))) = pO
	if pO == fV {
		aB = fV
		aC = aj
		goto j
	}
	fW = 0
	P = m.Env.PyBytes_FromStringAndSize(m, fW, int32(27752))
	a = m.M
	if P == fW {
		aB = fW
		aC = aj
		goto j
	}
	bC = P + 16
	pP = 0
	pQ = pP
	fX = pP
er:
	LP = m.G1
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(LP+633504+fX))))
	a8 = pQ
	dZ = LQ | 65280
	aE = fX + 1
es:
	if dZ&1 == 0 {
		goto et
	}
	LR = m.G1
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(LR+633504+aE))))
	*(*uint8)(unsafe.Add(a, uint32(bC+a8))) = uint8(LS)
	pR = 1
	d1 = a8 + pR
	d2 = aE + pR
eu:
	if 27752 <= uint32(d1) {
		goto ev
	}
	if dZ&512 == 0 {
		pQ = d1
		fX = d2
		goto er
	}
	a8 = d1
	dZ = int32(uint32(dZ) >> 1)
	aE = d2
	goto es
ev:
	if d2 != 17638 {
		goto ew
	}
	f2 = 0
	f3 = f2
	d3 = f2
	f4 = f2
ex:
	LW = m.G1
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(LW+629488+d3))))
	pV = LX & 2047
	pW = 0
	d4 = m.Env.PyUnicode_DecodeUTF8(m, bC+f3, pV, pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	if d4 == pW {
		d5 = d4
		goto U
	}
	if uint32(f4) < 171 {
		d5 = d4
		goto U
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = LY
U:
	if d5 != 0 {
		goto ey
	}
	pX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pX {
		goto V
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pY
	if pY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	aB = 0
	aC = 1
	goto j
et:
	pS = aE + 2
	LT = m.G1
	pT = LT + 633504 + aE
	pU = int32(*(*int8)(unsafe.Add(a, uint32(pT))))
	fY = pU & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(pT+1))))
	if pU <= -1 {
		goto ez
	}
	fZ = pS
	d0 = bD
	f0 = fY
W:
	f1 = d0 + 3
	if f1 == 0 {
		goto eA
	}
	base.MemoryCopy(m, bC+a8, bC+(a8-(f0+d0))+-3, f1)
eA:
	d1 = f1 + a8
	d2 = fZ
	goto eu
ez:
	if !(base.I32_extend8_s(bD) < 0) {
		fZ = pS
		d0 = bD & 31
		f0 = bD<<2&384 + fY
		goto W
	}
	LU = m.G1
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(LU+633504+aE+2))))
	fZ = aE + 3
	d0 = LV
	f0 = bD<<7&16256 + fY
	goto W
X:
	fJ = 0
	h = fJ
	i = fJ
	j = Lc
	k = fJ
	l = Lg
	n = fJ
	goto b
Y:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aB = 0
	aC = Lf
	goto j
ew:
	ate = m.G1
	atf = m.G6
	atg = *(*int32)(unsafe.Add(a, uint32(atf)))
	m.Env.PyErr_SetString(m, atg, ate+67512)
	a = m.M
	Lc = 1
	Ld = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Ld {
		Lg = 0
		goto X
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Le
	if Le != 0 {
		Lg = 0
		goto X
	}
	Lf = Lc
	goto Y
eB:
	f5 = pZ
	d6 = -448
eC:
	p1 = m.G1
	L0 = int32(*(*uint16)(unsafe.Add(a, uint32(p1+633056+d6+448))))
	p2 = L0 & 1023
	p3 = m.Env.PyBytes_FromStringAndSize(m, bC+f5, p2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p1+975684+d6)+uint32(_consts[34]))) = p3
	if p3 != 0 {
		goto eD
	}
	f6 = 1
	p4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < p4 {
		N = f6
		O = 0
		goto h
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = p5
	p6 = 0
	if p5 == p6 {
		Lf = f6
		goto Y
	}
	N = f6
	O = p6
h:
	La = 0
	c = La
	d = N
	e = La
	f = O
a:
	Lb = 0
	h = c
	i = Lb
	j = d
	k = e
	l = Lb
	n = f
	goto b
ey:
	LZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(LZ+975684+d3+844))) = d5
	pZ = f3 + pV
	p0 = f4 + 1
	if p0 != 889 {
		f3 = pZ
		d3 = d3 + 4
		f4 = p0
		goto ex
	}
	goto eB
eE:
	p8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < p8 {
		goto Z
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = p9
	if p9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	f7 = 844
eF:
	qa = 1
	L3 = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(L3+975684+f7)))
	L6 = m.Env.PyObject_Hash(m, L4)
	a = m.M
	if L6 == -1 {
		a7 = qa
		goto m
	}
	qb = f7 + 4
	if qb != 4848 {
		f7 = qb
		goto eF
	}
	Ma = m.G1
	qc = m.Env.PyFloat_FromDouble(m, float64(1.05))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[35]))) = qc
	if qc == 0 {
		a7 = qa
		goto m
	}
	qd = m.G1
	a9 = 0
	d7 = -240
	f8 = qd + 651126
	f9 = qd + 650816
eG:
	if 36 < uint32(a9) {
		goto eH
	}
	Mb = m.G1
	atr = int64(*(*int8)(unsafe.Add(a, uint32(Mb+651152+a9))))
	fO = atr
E:
	Md = m.G1
	qe = m.Env.PyLong_FromLongLong(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Md+975684+d7)+uint32(_consts[36]))) = qe
	qf = 1
	if qe == 0 {
		a7 = qf
		goto m
	}
	qg = d7 + 4
	if qg != 0 {
		a9 = a9 + 1
		d7 = qg
		f8 = f8 + 2
		f9 = f9 + 8
		goto eG
	}
	qh = m.G1
	qi = m.Env.PyLong_FromString(m, qh+4146, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[37]))) = qi
	if qi == 0 {
		a7 = qf
		goto m
	}
	d8 = 0
	Me = m.Env.PyErr_Occurred(m)
	a = m.M
	if Me != 0 {
		H = d8
		goto e
	}
	Mf = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Mf
	qj = 1
	bE = m.Env.PyTuple_Pack(m, qj, b)
	a = m.M
	if bE == 0 {
		goto eI
	}
	qk = m.G1
	ql = Fn11606(m, 0, qk+857328, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[38]))) = ql
	qm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qm {
		qo = ql
		goto eJ
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qn
	if qn != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
eK:
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[38])))
	qo = Mh
eJ:
	if qo != 0 {
		goto eL
	}
eI:
	Mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mi != 0 {
		fH = d8
		fI = qj
		goto F
	}
eL:
	Mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mj != 0 {
		H = d8
		goto e
	}
	qp = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if qp == 0 {
		goto u
	}
	Mk = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, Mk+94257, int32(9))
	a = m.M
	if bF == 0 {
		goto u
	}
	bG = m.Env.PyObject_GetItem(m, qp, bF)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qq {
		goto aa
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qr
	if qr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aa:
	if bG == 0 {
		goto u
	}
	qs = m.Env.PyObject_IsTrue(m, bG)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qt {
		goto ab
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qu
	if qu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ab:
	if qs == -1 {
		goto u
	}
	Ml = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[39]))) = qs
eM:
	ga = m.G1
	qw = 0
	Mo = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[38])))
	qx = Fn11606(m, Mo, ga+857416, qw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[40]))) = qx
	if qx != 0 {
		goto eN
	}
	Mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mp != 0 {
		H = qw
		goto e
	}
eN:
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[41])))
	if Mr == 0 {
		goto eO
	}
	qy = 0
	gb = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[27])))
	Mt = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[42])))
	Mu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[43])))
	Mv = m.Env.PyObject_SetAttr(m, Ms, Mt, Mu)
	a = m.M
	if Mv < qy {
		H = qy
		goto e
	}
eO:
	gc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gc != 0 {
		goto eP
	}
	fH = 0
	fI = 1
F:
	pt = 0
	h = fH
	i = pt
	j = fI
	k = pt
	l = pt
	n = 1
	goto b
eD:
	p7 = d6 + 4
	if p7 != 0 {
		f5 = f5 + p2
		d6 = p7
		goto eC
	}
	goto eE
eH:
	if !(47 < uint32(a9)) {
		ats = int64(*(*int16)(unsafe.Add(a, uint32(f8))))
		fO = ats
		goto E
	}
	if !(57 < uint32(a9)) {
		Mc = m.G1
		att = int64(*(*int32)(unsafe.Add(a, uint32(Mc+651232+d7+48))))
		fO = att
		goto E
	}
	atu = *(*int64)(unsafe.Add(a, uint32(f9)))
	fO = atu
	goto E
e:
	fH = H
	fI = 1
	goto F
u:
	qv = 1
	Mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[39]))) = qv
	Mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mn != 0 {
		fH = d8
		fI = qv
		goto F
	}
	goto eM
eP:
	Mw = m.G1
	Mx = m.Env.PyDict_GetItemString(m, gc, Mw+59829)
	a = m.M
	if Mx != 0 {
		goto eQ
	}
	qz = 0
	qA = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[27])))
	Mz = m.Env.PyDict_SetItemString(m, gc, qA+59829, My)
	a = m.M
	if Mz < qz {
		H = qz
		goto e
	}
eQ:
	qB = 0
	MA = Fn11607(m)
	a = m.M
	if MA < qB {
		H = qB
		goto e
	}
	qC = 0
	MB = Fn11608(m)
	a = m.M
	if MB < qC {
		H = qC
		goto e
	}
	qD = 0
	MC = Fn11609(m)
	a = m.M
	if MC < qD {
		H = qD
		goto e
	}
	qE = 0
	MD = Fn11610(m)
	a = m.M
	if MD < qE {
		H = qE
		goto e
	}
	qF = 0
	ME = Fn11611(m)
	a = m.M
	if ME < qF {
		H = qF
		goto e
	}
	qG = 0
	MF = Fn11612(m)
	a = m.M
	if MF < qG {
		H = qG
		goto e
	}
	qH = 0
	MG = Fn11613(m)
	a = m.M
	if MG < qH {
		H = qH
		goto e
	}
	qI = 0
	MH = Fn11614(m)
	a = m.M
	if MH < qI {
		H = qI
		goto e
	}
	qJ = 0
	MI = Fn11615(m)
	a = m.M
	if MI < qJ {
		H = qJ
		goto e
	}
	qK = 0
	MJ = Fn11616(m)
	a = m.M
	if MJ < qK {
		H = qK
		goto e
	}
	qL = 0
	MK = Fn11617(m)
	a = m.M
	if MK < qL {
		H = qL
		goto e
	}
	qM = 0
	ML = Fn11618(m)
	a = m.M
	if ML < qM {
		H = qM
		goto e
	}
	qN = 0
	MM = Fn11619(m)
	a = m.M
	if MM < qN {
		H = qN
		goto e
	}
	qO = 0
	MN = Fn11620(m)
	a = m.M
	if MN < qO {
		H = qO
		goto e
	}
	qP = 0
	x = 1
	MO = Fn11621(m)
	a = m.M
	if !(qP <= MO) {
		c = qP
		d = 1
		e = 0
		f = x
		goto a
	}
	ba = 0
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[44])))
	d9 = Fn11622(m, MQ, ba, ba, ba, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d9
	qQ = 6
	if d9 == ba {
		y = qQ
		z = ba
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	qR = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[28])))
	MS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[44])))
	MT = m.Env.PyDict_SetItem(m, MR, MS, d9)
	a = m.M
	if MT < 0 {
		N = qQ
		O = x
		goto h
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qS = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < qS {
		goto ac
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = qT
	if qT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ac:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	MU = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[45])))
	ea = Fn11622(m, MV, aF, aF, aF, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ea
	qU = 7
	if ea == aF {
		y = qU
		z = aF
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ea
	qV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[28])))
	MX = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[46])))
	MY = m.Env.PyDict_SetItem(m, MW, MX, ea)
	a = m.M
	if MY < 0 {
		N = qU
		O = x
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qW = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < qW {
		goto ad
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = qX
	if qX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ad:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	MZ = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[47])))
	eb = Fn11622(m, M0, aG, aG, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	qY = 8
	if eb == aG {
		y = qY
		z = aG
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	qZ = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[28])))
	M2 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[47])))
	M3 = m.Env.PyDict_SetItem(m, M1, M2, eb)
	a = m.M
	if M3 < 0 {
		N = qY
		O = x
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q0 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < q0 {
		goto ae
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = q1
	if q1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
ae:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[48])))
	ec = Fn11622(m, M5, aH, aH, aH, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	q2 = 9
	if ec == aH {
		y = q2
		z = aH
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ec
	q3 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[28])))
	M7 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[48])))
	M8 = m.Env.PyDict_SetItem(m, M6, M7, ec)
	a = m.M
	if M8 < 0 {
		N = q2
		O = x
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q4 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < q4 {
		goto af
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = q5
	if q5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
af:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[49])))
	ed = Fn11622(m, Na, aI, aI, aI, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	q6 = 10
	if ed == aI {
		y = q6
		z = aI
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	q7 = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[28])))
	Nc = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[49])))
	Nd = m.Env.PyDict_SetItem(m, Nb, Nc, ed)
	a = m.M
	if Nd < 0 {
		N = q6
		O = x
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q8 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < q8 {
		goto ag
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = q9
	if q9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ag:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[50])))
	ee = Fn11622(m, Nf, aJ, aJ, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ee
	ra = 11
	if ee == aJ {
		y = ra
		z = aJ
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	rb = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[28])))
	Nh = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[50])))
	Ni = m.Env.PyDict_SetItem(m, Ng, Nh, ee)
	a = m.M
	if Ni < 0 {
		N = ra
		O = x
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < rc {
		goto ah
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = rd
	if rd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ah:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[51])))
	ef = Fn11622(m, Nk, aK, aK, aK, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	re = 12
	if ef == aK {
		y = re
		z = aK
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ef
	rf = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[28])))
	Nm = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[51])))
	Nn = m.Env.PyDict_SetItem(m, Nl, Nm, ef)
	a = m.M
	if Nn < 0 {
		N = re
		O = x
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rg = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rg {
		goto ai
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = rh
	if rh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ai:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[52])))
	eg = Fn11622(m, Np, aL, aL, aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eg
	ri = 13
	if eg == aL {
		y = ri
		z = aL
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	rj = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[28])))
	Nr = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[52])))
	Ns = m.Env.PyDict_SetItem(m, Nq, Nr, eg)
	a = m.M
	if Ns < 0 {
		N = ri
		O = x
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rk = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rk {
		goto aj
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rl
	if rl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
aj:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[53])))
	eh = Fn11622(m, Nu, aM, aM, aM, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	rm = 14
	if eh == aM {
		y = rm
		z = aM
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	rn = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[28])))
	Nw = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[53])))
	Nx = m.Env.PyDict_SetItem(m, Nv, Nw, eh)
	a = m.M
	if Nx < 0 {
		N = rm
		O = x
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < ro {
		goto ak
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = rp
	if rp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
ak:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	Ny = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[54])))
	ei = Fn11622(m, Nz, aN, aN, aN, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	rq = 15
	if ei == aN {
		y = rq
		z = aN
		A = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	rr = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[28])))
	NB = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[54])))
	NC = m.Env.PyDict_SetItem(m, NA, NB, ei)
	a = m.M
	if NC < 0 {
		N = rq
		O = x
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rs = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rs {
		goto al
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rt
	if rt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
al:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	bH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, bH, b+60, b+52, b+48)
	a = m.M
	ru = 18
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[55])))
	gn = Fn11622(m, NE, aO, aO, aO, aO)
	a = m.M
	if gn == aO {
		bb = ru
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	rv = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[28])))
	NG = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[55])))
	NH = m.Env.PyDict_SetItem(m, NF, NG, gn)
	a = m.M
	if NH < 0 {
		bb = ru
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rw = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < rw {
		goto am
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = rx
	if rx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
am:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ry
	NI = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[55])))
	bI = Fn11624(m, NJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	gq = 19
	if bI == ry {
		bb = gq
		goto p
	}
	NK = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[56])))
	NL = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(NL)+72))
	if rA == 0 {
		goto eR
	}
	NM = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, bI, rz)
	a = m.M
	gr = NM
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gr
	if gr == 0 {
		bb = gq
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rB {
		goto an
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rC
	if rC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
an:
	rD = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[28])))
	NP = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[56])))
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rE
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	NR = m.Env.PyDict_SetItem(m, NO, NP, NQ)
	a = m.M
	if NR < rE {
		bb = gq
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rF = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < rF {
		goto ao
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rG
	if rG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
ao:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	NS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11604(m, NS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ej
	NT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11604(m, NT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	NU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11604(m, NU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
eT:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, bJ, b+48, b+52, b+60)
	a = m.M
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[57])))
	bK = 0
	gx = Fn11622(m, Ok, bK, bK, bK, bK)
	a = m.M
	if gx == bK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	rP = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[28])))
	Om = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[57])))
	On = m.Env.PyDict_SetItem(m, Ol, Om, gx)
	a = m.M
	if On < 0 {
		goto ap
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rQ = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < rQ {
		goto aq
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = rR
	if rR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
aq:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = em
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11604(m, Oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = em
	Op = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11604(m, Op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11604(m, Oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
eU:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, bM, b+60, b+52, b+48)
	a = m.M
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[58])))
	bN = 0
	gA = Fn11622(m, OL, bN, bN, bN, bN)
	a = m.M
	if gA == bN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	rT = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[28])))
	ON = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[58])))
	OO = m.Env.PyDict_SetItem(m, OM, ON, gA)
	a = m.M
	if OO < 0 {
		goto ar
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rU = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < rU {
		goto as
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = rV
	if rV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
as:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eo
	OP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11604(m, OP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eo
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11604(m, OQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	OR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11604(m, OR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
eV:
	bP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11623(m, bP, b+48, b+52, b+60)
	a = m.M
	rX = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Pb
	Pc = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[60])))
	gD = 0
	gE = Fn11622(m, Pc, b+64, 1, gD, gD)
	a = m.M
	if gE == gD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gE
	Pd = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[59])))
	gF = Fn11629(m, gE, rY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gF
	if gF == 0 {
		goto G
	}
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[28])))
	Pg = m.Env.PyDict_SetItem(m, Pf, rY, gF)
	a = m.M
	if Pg < 0 {
		goto G
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < rZ {
		goto at
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = r0
	if r0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r1 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < r1 {
		goto au
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = r2
	if r2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
au:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eq
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11604(m, Ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11604(m, Pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11604(m, Pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
eW:
	Q = m.G1
	atv = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = atv
	PD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PD
	PE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = PE
	PF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = PF
	PG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = PG
	PH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = PH
	PI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = PI
	PJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PJ
	PK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = PL
	PM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = PM
	PN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = PN
	PO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = PO
	gJ = Fn11630(m, b+64, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	r4 = 1
	r5 = 39
	if gJ != 0 {
		goto eX
	}
	es = r5
	et = r4
H:
	r6 = 0
	c = r6
	d = es
	e = r6
	f = et
	goto a
c:
	ps = 0
	h = ps
	i = ps
	j = y
	k = ps
	l = z
	n = A
	goto b
q:
	K9 = 0
	h = K9
	i = dU
	j = dV
	k = K9
	l = dW
	n = dX
	goto b
I:
	atb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	atc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11628(m, bH, atb, atc, atd)
	a = m.M
	dU = pp
	dV = pq
	dW = pr
	dX = x
	goto q
J:
	pp = 0
	pq = pn
	pr = po
	goto I
p:
	NV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, NV)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	NW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, NW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gu
	NX = m.G3
	NY = *(*int32)(unsafe.Add(a, uint32(NX)))
	NZ = Fn11625(m, bH, NY)
	a = m.M
	if NZ == gu {
		pn = bb
		po = aO
		goto J
	}
	ek = m.G1
	Fn11626(m, ek+59829, bb, ek+2932)
	a = m.M
	Fn11627(m, bH, b+44, b+56, b+40)
	a = m.M
	el = 0
	N0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[28])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[55])))
	N2 = m.G5
	N3 = m.Env.PyDict_SetItem(m, N0, N1, N2)
	a = m.M
	if el <= N3 {
		goto eY
	}
	pn = 21
	po = el
	goto J
eR:
	NN = m.Env.PyObject_GetAttr(m, bI, rz)
	a = m.M
	gr = NN
	goto eS
eY:
	gv = 22
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[44])))
	ak = Fn11624(m, N5)
	a = m.M
	if ak == 0 {
		pn = gv
		po = el
		goto J
	}
	N6 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[56])))
	N7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(N7)+72))
	if rI == 0 {
		goto eZ
	}
	N8 = m.T0[rI].(func(*base.Module, int32, int32) int32)(m, ak, rH)
	a = m.M
	aP = N8
e0:
	if aP == 0 {
		pp = ak
		pq = gv
		pr = el
		goto I
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rJ {
		goto av
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = rK
	if rK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	rL = 0
	rM = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[28])))
	Ob = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[56])))
	Oc = m.Env.PyDict_SetItem(m, Oa, Ob, aP)
	a = m.M
	if rL <= Oc {
		goto e1
	}
	pp = rL
	pq = gv
	pr = aP
	goto I
eZ:
	N9 = m.Env.PyObject_GetAttr(m, ak, rH)
	a = m.M
	aP = N9
	goto e0
e1:
	rN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < rN {
		goto aw
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rO
	if rO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aw:
	Od = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, Od)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gw
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, Oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	Of = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, Of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	Og = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Oh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Oi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11628(m, bH, Og, Oh, Oi)
	a = m.M
	goto eT
eX:
	bR = 0
	r7 = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[28])))
	PQ = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[74])))
	PR = m.Env.PyDict_SetItem(m, PP, PQ, gJ)
	a = m.M
	if PR < bR {
		h = bR
		i = bR
		j = r5
		k = bR
		l = bR
		n = r4
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r8 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < r8 {
		goto ax
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = r9
	if r9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
ax:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eu
	PS = m.G16
	PT = *(*int32)(unsafe.Add(a, uint32(PS)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = PT
	gL = 1
	bc = m.Env.PyTuple_FromArray(m, b+64, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	sa = 44
	if bc == eu {
		K6 = eu
		K7 = sa
		K8 = gL
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	sb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < sb {
		sc = bc
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = sb + 1
	PU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sc = PU
e2:
	sd = Fn11631(m, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sd
	ev = 0
	if sd == ev {
		h = eu
		i = ev
		j = sa
		k = ev
		l = ev
		n = gL
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < se {
		goto az
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = sf
	if sf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
az:
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sg
	PV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gN = Fn11632(m, PV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gN
	if gN != 0 {
		goto e3
	}
	ah = sg
	ai = 44
l:
	K2 = ah
	K3 = ai
	K4 = 1
e4:
	K5 = 0
	a2 = K2
	a3 = K5
	a4 = K3
	a5 = K5
	a6 = K4
o:
	by = 0
	bz = a2
	bA = a3
	pv = a4
	bB = a5
	pw = a6
	goto T
ap:
	bL = 0
	Fn11604(m, bL)
	a = m.M
	Or = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, Or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	Os = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, Os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	Ot = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, Ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn11604(m, bL)
	a = m.M
	Ou = m.G3
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	Ow = Fn11625(m, bJ, Ov)
	a = m.M
	if Ow != 0 {
		goto e5
	}
	rS = 25
e6:
	OB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	OC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	OD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11628(m, bJ, OB, OC, OD)
	a = m.M
	es = rS
	et = x
	goto H
e7:
	OE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, OE)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gz
	OF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, OF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gz
	OG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, OG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gz
	OH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	OI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11628(m, bJ, OH, OI, OJ)
	a = m.M
	goto eU
e5:
	en = m.G1
	Fn11626(m, en+59829, 25, en+2932)
	a = m.M
	Fn11627(m, bJ, b+40, b+56, b+44)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28])))
	Oy = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[57])))
	Oz = m.G5
	OA = m.Env.PyDict_SetItem(m, Ox, Oy, Oz)
	a = m.M
	if 0 <= OA {
		goto e7
	}
	rS = 27
	goto e6
ar:
	bO = 0
	Fn11604(m, bO)
	a = m.M
	OS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, OS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	OT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, OT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	OU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, OU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn11604(m, bO)
	a = m.M
	OV = m.G3
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	OX = Fn11625(m, bM, OW)
	a = m.M
	if OX != 0 {
		goto e8
	}
	rW = 30
e9:
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11628(m, bM, O2, O3, O4)
	a = m.M
	es = rW
	et = x
	goto H
fa:
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, O5)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, O6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	O7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, O7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	O8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11628(m, bM, O8, O9, Pa)
	a = m.M
	goto eV
e8:
	ep = m.G1
	Fn11626(m, ep+59829, 30, ep+2932)
	a = m.M
	Fn11627(m, bM, b+44, b+56, b+40)
	a = m.M
	OY = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[28])))
	OZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[58])))
	O0 = m.G5
	O1 = m.Env.PyDict_SetItem(m, OY, OZ, O0)
	a = m.M
	if 0 <= O1 {
		goto fa
	}
	rW = 32
	goto e9
G:
	bQ = 0
	Fn11604(m, bQ)
	a = m.M
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, Pk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, Pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, Pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	Fn11604(m, bQ)
	a = m.M
	Pn = m.G3
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)))
	Pp = Fn11625(m, bP, Po)
	a = m.M
	if Pp != 0 {
		goto fb
	}
	r3 = 35
fc:
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11628(m, bP, Pu, Pv, Pw)
	a = m.M
	es = r3
	et = 1
	goto H
fd:
	Px = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, Px)
	a = m.M
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	Py = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, Py)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gI
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, Pz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gI
	PA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	PB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	PC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11628(m, bP, PA, PB, PC)
	a = m.M
	goto eW
fb:
	er = m.G1
	Fn11626(m, er+59829, 35, er+2932)
	a = m.M
	Fn11627(m, bP, b+40, b+56, b+44)
	a = m.M
	Pq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[28])))
	Pr = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[59])))
	Ps = m.G5
	Pt = m.Env.PyDict_SetItem(m, Pq, Pr, Ps)
	a = m.M
	if 0 <= Pt {
		goto fd
	}
	r3 = 37
	goto fc
ay:
	c = K6
	d = K7
	e = 0
	f = K8
	goto a
e3:
	sh = m.G1
	gO = 1
	gP = 44
	gQ = 0
	PW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[61])))
	PX = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[75])))
	al = Fn11633(m, gN, PW, si, si, PX, gQ)
	a = m.M
	if al == gQ {
		y = gP
		z = gQ
		A = gO
		goto c
	}
	PY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if PY == gR {
		ew = gR
		goto fe
	}
	PZ = m.G1
	P0 = m.Env.PyDict_SetItemString(m, al, PZ+84701, gR)
	a = m.M
	if P0 < 0 {
		goto aA
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ew = P1
fe:
	sj = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < sj {
		goto aB
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = sk
	if sk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aB:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sl
	P2 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P4 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[61])))
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gS = Fn11634(m, P3, P4, P5, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gS
	if gS == sl {
		goto aA
	}
	P6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gS)
	a = m.M
	sm = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[28])))
	P8 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[61])))
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qa = m.Env.PyDict_SetItem(m, P7, P8, P9)
	a = m.M
	if 0 <= Qa {
		goto ff
	}
	gT = 0
	h = gT
	i = gT
	j = gP
	k = gT
	l = al
	n = gO
	goto b
aA:
	pm = 0
	h = pm
	i = pm
	j = gP
	k = pm
	l = al
	n = gO
	goto b
ff:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sn = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < sn {
		goto aC
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = so
	if so != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	sp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < sp {
		goto aD
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = sq
	if sq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sr = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < sr {
		goto aE
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = ss
	if ss != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aE:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	st = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < st {
		goto aF
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = su
	if su != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
aF:
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sv
	Qb = m.G16
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qc
	gY = 1
	bd = m.Env.PyTuple_FromArray(m, b+64, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	sw = 48
	if bd == sv {
		K6 = gW
		K7 = sw
		K8 = gY
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	sx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < sx {
		sy = bd
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = sx + 1
	Qd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sy = Qd
fg:
	ex = 0
	S = Fn11631(m, sy)
	a = m.M
	if S == ex {
		h = gW
		i = ex
		j = sw
		k = ex
		l = ex
		n = gY
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < sz {
		goto aG
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = sA
	if sA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
aG:
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sB
	g0 = Fn11632(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	if g0 != 0 {
		goto fh
	}
	fE = sB
	fF = S
	fG = 48
K:
	a2 = fE
	a3 = fF
	a4 = fG
	a5 = 0
	a6 = 1
	goto o
fh:
	g1 = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[72])))
	Qe = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[75])))
	Qf = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[76])))
	g2 = Fn11633(m, g0, S, sC, sC, Qe, Qf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g2
	q = 1
	g3 = 48
	if g2 == 0 {
		g4 = 0
		h = g4
		i = g4
		j = g3
		k = g4
		l = S
		n = q
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if S == g5 {
		ey = g5
		goto fi
	}
	Qg = m.G1
	Qh = m.Env.PyDict_SetItemString(m, g2, Qg+84701, g5)
	a = m.M
	if Qh < 0 {
		goto aH
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = Qi
fi:
	sD = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sD {
		goto aI
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = sE
	if sE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aI:
	sF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sF
	Qj = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ql = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[72])))
	Qm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g6 = Fn11634(m, Qk, Ql, S, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g6
	if g6 == sF {
		goto aH
	}
	Qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	sG = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[28])))
	Qp = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[72])))
	Qq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qr = m.Env.PyDict_SetItem(m, Qo, Qp, Qq)
	a = m.M
	if Qr < 0 {
		fB = S
		fC = g3
		fD = q
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < sH {
		goto aJ
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = sI
	if sI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sJ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < sJ {
		goto aK
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = sK
	if sK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sL = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < sL {
		goto aL
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = sM
	if sM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
aL:
	sN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < sO {
		goto aM
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = sP
	if sP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	ha = 54
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[61])))
	am = Fn11624(m, Qt)
	a = m.M
	if am == 0 {
		y = ha
		z = sN
		A = q
		goto c
	}
	sQ = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[28])))
	Qv = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[62])))
	Qw = m.Env.PyDict_SetItem(m, Qu, Qv, am)
	a = m.M
	if 0 <= Qw {
		goto fj
	}
	hb = 0
	h = hb
	i = hb
	j = ha
	k = hb
	l = am
	n = q
	goto b
aH:
	pl = 0
	h = pl
	i = pl
	j = g3
	k = pl
	l = S
	n = q
	goto b
v:
	pk = 0
	h = pk
	i = pk
	j = fC
	k = pk
	l = fB
	n = fD
	goto b
fj:
	sR = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[28])))
	Qy = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[77])))
	Qz = m.Env.PyDict_SetItem(m, Qx, Qy, am)
	a = m.M
	if !(0 <= Qz) {
		hc = 0
		h = hc
		i = hc
		j = ha
		k = hc
		l = am
		n = q
		goto b
	}
	sS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < sS {
		goto aN
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sT
	if sT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aN:
	sU = 0
	hd = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[28])))
	QB = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[78])))
	QC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[79])))
	QD = m.Env.PyDict_SetItem(m, QA, QB, QC)
	a = m.M
	if !(sU <= QD) {
		c = sU
		d = 57
		e = 0
		f = q
		goto a
	}
	sV = 0
	he = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[28])))
	QF = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[80])))
	QG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[81])))
	QH = m.Env.PyDict_SetItem(m, QE, QF, QG)
	a = m.M
	if !(sV <= QH) {
		c = sV
		d = 58
		e = 0
		f = q
		goto a
	}
	sW = 0
	hf = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[28])))
	QJ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[82])))
	QK = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[81])))
	QL = m.Env.PyDict_SetItem(m, QI, QJ, QK)
	a = m.M
	if !(sW <= QL) {
		c = sW
		d = 59
		e = 0
		f = q
		goto a
	}
	sX = 0
	hg = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[28])))
	QN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[63])))
	QO = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[83])))
	QP = m.Env.PyDict_SetItem(m, QM, QN, QO)
	a = m.M
	if !(sX <= QP) {
		c = sX
		d = 62
		e = 0
		f = q
		goto a
	}
	sY = 0
	hh = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	QR = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[64])))
	QS = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[84])))
	QT = m.Env.PyDict_SetItem(m, QQ, QR, QS)
	a = m.M
	if !(sY <= QT) {
		c = sY
		d = 63
		e = 0
		f = q
		goto a
	}
	sZ = 0
	hi = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[28])))
	QV = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[65])))
	QW = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[85])))
	QX = m.Env.PyDict_SetItem(m, QU, QV, QW)
	a = m.M
	if !(sZ <= QX) {
		c = sZ
		d = 64
		e = 0
		f = q
		goto a
	}
	s0 = 0
	hj = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28])))
	QZ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[66])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[86])))
	Q1 = m.Env.PyDict_SetItem(m, QY, QZ, Q0)
	a = m.M
	if !(s0 <= Q1) {
		c = s0
		d = 65
		e = 0
		f = q
		goto a
	}
	s1 = 0
	hk = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[28])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[67])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[87])))
	Q5 = m.Env.PyDict_SetItem(m, Q2, Q3, Q4)
	a = m.M
	if !(s1 <= Q5) {
		c = s1
		d = 66
		e = 0
		f = q
		goto a
	}
	s2 = 0
	hl = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[28])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[88])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[89])))
	Q9 = m.Env.PyDict_SetItem(m, Q6, Q7, Q8)
	a = m.M
	if !(s2 <= Q9) {
		c = s2
		d = 69
		e = 0
		f = q
		goto a
	}
	s3 = 0
	hm = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[28])))
	Rb = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[90])))
	Rc = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[91])))
	Rd = m.Env.PyDict_SetItem(m, Ra, Rb, Rc)
	a = m.M
	if !(s3 <= Rd) {
		c = s3
		d = 70
		e = 0
		f = q
		goto a
	}
	s4 = 0
	hn = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[28])))
	Rf = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[92])))
	Rg = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[93])))
	Rh = m.Env.PyDict_SetItem(m, Re, Rf, Rg)
	a = m.M
	if !(s4 <= Rh) {
		c = s4
		d = 71
		e = 0
		f = q
		goto a
	}
	s5 = 0
	ho = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[28])))
	Rj = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[94])))
	Rk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[95])))
	Rl = m.Env.PyDict_SetItem(m, Ri, Rj, Rk)
	a = m.M
	if !(s5 <= Rl) {
		c = s5
		d = 72
		e = 0
		f = q
		goto a
	}
	s6 = 0
	hp = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[28])))
	Rn = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[96])))
	Ro = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[95])))
	Rp = m.Env.PyDict_SetItem(m, Rm, Rn, Ro)
	a = m.M
	if !(s6 <= Rp) {
		c = 0
		d = 73
		e = s6
		f = q
		goto a
	}
	s7 = 0
	hq = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[28])))
	Rr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[97])))
	Rs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[95])))
	Rt = m.Env.PyDict_SetItem(m, Rq, Rr, Rs)
	a = m.M
	if !(s7 <= Rt) {
		c = 0
		d = 75
		e = s7
		f = q
		goto a
	}
	s8 = 0
	hr = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[28])))
	Rv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[98])))
	Rw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[99])))
	Rx = m.Env.PyDict_SetItem(m, Ru, Rv, Rw)
	a = m.M
	if !(s8 <= Rx) {
		c = 0
		d = 85
		e = s8
		f = q
		goto a
	}
	s9 = 0
	hs = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[28])))
	Rz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	RA = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[101])))
	RB = m.Env.PyDict_SetItem(m, Ry, Rz, RA)
	a = m.M
	if !(s9 <= RB) {
		c = 0
		d = 86
		e = s9
		f = q
		goto a
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[51])))
	bS = Fn11624(m, RD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	bT = 87
	if bS == ez {
		y = bT
		z = ez
		A = q
		goto c
	}
	RE = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[102])))
	RF = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(RF)+72))
	if tb == 0 {
		goto fk
	}
	RG = m.T0[tb].(func(*base.Module, int32, int32) int32)(m, bS, ta)
	a = m.M
	ht = RG
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ht
	if ht == 0 {
		y = bT
		z = ez
		A = q
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tc = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < tc {
		goto aO
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = td
	if td != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
aO:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hv
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[98])))
	hw = Fn11624(m, RJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	if hw == hv {
		y = bT
		z = hv
		A = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hw
	RK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RK
	RL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = Fn11635(m, RL, b+68, -2147483647)
	a = m.M
	RM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, RM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	te = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < te {
		goto aP
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = tf
	if tf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tg = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < tg {
		goto aQ
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = th
	if th != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
aQ:
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ti
	if be == ti {
		dS = bT
		dT = q
		goto r
	}
	tj = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[28])))
	RO = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[103])))
	RP = m.Env.PyDict_SetItem(m, RN, RO, be)
	a = m.M
	if 0 <= RP {
		goto fm
	}
	hz = 0
	h = hz
	i = hz
	j = bT
	k = hz
	l = be
	n = q
	goto b
fk:
	RH = m.Env.PyObject_GetAttr(m, bS, ta)
	a = m.M
	ht = RH
	goto fl
r:
	K1 = 0
	c = K1
	d = dS
	e = K1
	f = dT
	goto a
fm:
	tk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < tk {
		goto aR
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = tl
	if tl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aR:
	tm = 0
	hA = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[28])))
	RR = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[104])))
	RS = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[83])))
	RT = m.Env.PyDict_SetItem(m, RQ, RR, RS)
	a = m.M
	if !(tm <= RT) {
		c = 0
		d = 89
		e = tm
		f = q
		goto a
	}
	tn = 0
	hB = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[28])))
	RV = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[105])))
	RW = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[106])))
	RX = m.Env.PyDict_SetItem(m, RU, RV, RW)
	a = m.M
	if !(tn <= RX) {
		c = 0
		d = 90
		e = tn
		f = q
		goto a
	}
	to = 0
	hC = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[28])))
	RZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[107])))
	R0 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[108])))
	R1 = m.Env.PyDict_SetItem(m, RY, RZ, R0)
	a = m.M
	if !(to <= R1) {
		c = 0
		d = 91
		e = to
		f = q
		goto a
	}
	tp = 0
	hD = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[28])))
	R3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[109])))
	R4 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[110])))
	R5 = m.Env.PyDict_SetItem(m, R2, R3, R4)
	a = m.M
	if !(tp <= R5) {
		c = 0
		d = 92
		e = tp
		f = q
		goto a
	}
	tq = 0
	hE = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[28])))
	R7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[111])))
	R8 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[112])))
	R9 = m.Env.PyDict_SetItem(m, R6, R7, R8)
	a = m.M
	if !(tq <= R9) {
		c = 0
		d = 93
		e = tq
		f = q
		goto a
	}
	tr = 0
	hF = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[28])))
	Sb = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[113])))
	Sc = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[114])))
	Sd = m.Env.PyDict_SetItem(m, Sa, Sb, Sc)
	a = m.M
	if !(tr <= Sd) {
		c = 0
		d = 94
		e = tr
		f = q
		goto a
	}
	ts = 0
	hG = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[28])))
	Sf = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[115])))
	Sg = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[116])))
	Sh = m.Env.PyDict_SetItem(m, Se, Sf, Sg)
	a = m.M
	if !(ts <= Sh) {
		c = 0
		d = 95
		e = ts
		f = q
		goto a
	}
	tt = 0
	hH = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[28])))
	Sj = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[117])))
	Sk = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[118])))
	Sl = m.Env.PyDict_SetItem(m, Si, Sj, Sk)
	a = m.M
	if !(tt <= Sl) {
		c = 0
		d = 96
		e = tt
		f = q
		goto a
	}
	tu = 0
	hI = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[28])))
	Sn = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[119])))
	So = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[84])))
	Sp = m.Env.PyDict_SetItem(m, Sm, Sn, So)
	a = m.M
	if !(tu <= Sp) {
		c = 0
		d = 99
		e = tu
		f = q
		goto a
	}
	tv = 0
	hJ = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[28])))
	Sr = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[120])))
	Ss = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[121])))
	St = m.Env.PyDict_SetItem(m, Sq, Sr, Ss)
	a = m.M
	if !(tv <= St) {
		c = 0
		d = 100
		e = tv
		f = q
		goto a
	}
	tw = 0
	hK = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[28])))
	Sv = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[122])))
	Sw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[123])))
	Sx = m.Env.PyDict_SetItem(m, Su, Sv, Sw)
	a = m.M
	if !(tw <= Sx) {
		c = 0
		d = 104
		e = tw
		f = q
		goto a
	}
	tx = 0
	hL = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[28])))
	Sz = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[124])))
	SA = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[125])))
	SB = m.Env.PyDict_SetItem(m, Sy, Sz, SA)
	a = m.M
	if !(tx <= SB) {
		c = 0
		d = 105
		e = tx
		f = q
		goto a
	}
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hM
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[51])))
	bU = Fn11624(m, SD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU == hM {
		KZ = hM
		K0 = q
		goto aS
	}
	SE = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[102])))
	SF = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(SF)+72))
	if tz == 0 {
		goto fn
	}
	SG = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, bU, ty)
	a = m.M
	hN = SG
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	if hN != 0 {
		goto fp
	}
	ah = 0
	ai = 106
	goto l
aS:
	c = 0
	d = 106
	e = KZ
	f = K0
	goto a
fn:
	SH = m.Env.PyObject_GetAttr(m, bU, ty)
	a = m.M
	hN = SH
	goto fo
fp:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tA = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < tA {
		goto aT
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = tB
	if tB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
aT:
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tC
	SI = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[122])))
	hP = Fn11624(m, SJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hP
	if hP == 0 {
		KZ = tC
		K0 = 1
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	SK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = SK
	SL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = Fn11635(m, SL, b+68, -2147483647)
	a = m.M
	SM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, SM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tD = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < tD {
		goto aU
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = tE
	if tE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tF = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < tF {
		goto aV
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = tG
	if tG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
aV:
	tH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tH
	if bf == 0 {
		ah = tH
		ai = 106
		goto l
	}
	tI = 0
	p = 1
	tJ = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[28])))
	SO = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[126])))
	SP = m.Env.PyDict_SetItem(m, SN, SO, bf)
	a = m.M
	if tI <= SP {
		goto fq
	}
	KU = 106
	KV = tI
	KW = bf
	KX = p
fr:
	KY = 0
	h = KY
	i = KY
	j = KU
	k = KV
	l = KW
	n = KX
	goto b
fq:
	tK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < tK {
		goto aW
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = tL
	if tL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aW:
	tM = 0
	hS = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[28])))
	SR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[127])))
	SS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[83])))
	ST = m.Env.PyDict_SetItem(m, SQ, SR, SS)
	a = m.M
	if !(tM <= ST) {
		c = 0
		d = 109
		e = tM
		f = p
		goto a
	}
	tN = 0
	hT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[28])))
	SV = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[128])))
	SW = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[106])))
	SX = m.Env.PyDict_SetItem(m, SU, SV, SW)
	a = m.M
	if !(tN <= SX) {
		c = 0
		d = 110
		e = tN
		f = p
		goto a
	}
	tO = 0
	hU = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[28])))
	SZ = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[129])))
	S0 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[108])))
	S1 = m.Env.PyDict_SetItem(m, SY, SZ, S0)
	a = m.M
	if !(tO <= S1) {
		c = 0
		d = 111
		e = tO
		f = p
		goto a
	}
	tP = 0
	hV = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[28])))
	S3 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[130])))
	S4 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[110])))
	S5 = m.Env.PyDict_SetItem(m, S2, S3, S4)
	a = m.M
	if !(tP <= S5) {
		c = 0
		d = 112
		e = tP
		f = p
		goto a
	}
	tQ = 0
	hW = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[28])))
	S7 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[131])))
	S8 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[112])))
	S9 = m.Env.PyDict_SetItem(m, S6, S7, S8)
	a = m.M
	if !(tQ <= S9) {
		c = 0
		d = 113
		e = tQ
		f = p
		goto a
	}
	tR = 0
	hX = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[28])))
	Tb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[132])))
	Tc = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[114])))
	Td = m.Env.PyDict_SetItem(m, Ta, Tb, Tc)
	a = m.M
	if !(tR <= Td) {
		c = 0
		d = 114
		e = tR
		f = p
		goto a
	}
	tS = 0
	hY = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[28])))
	Tf = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[133])))
	Tg = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[116])))
	Th = m.Env.PyDict_SetItem(m, Te, Tf, Tg)
	a = m.M
	if !(tS <= Th) {
		c = 0
		d = 115
		e = tS
		f = p
		goto a
	}
	tT = 0
	hZ = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[28])))
	Tj = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[134])))
	Tk = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[118])))
	Tl = m.Env.PyDict_SetItem(m, Ti, Tj, Tk)
	a = m.M
	if !(tT <= Tl) {
		c = 0
		d = 116
		e = tT
		f = p
		goto a
	}
	tU = 0
	h0 = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[28])))
	Tn = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[135])))
	To = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[84])))
	Tp = m.Env.PyDict_SetItem(m, Tm, Tn, To)
	a = m.M
	if !(tU <= Tp) {
		c = 0
		d = 117
		e = tU
		f = p
		goto a
	}
	tV = 0
	h1 = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[28])))
	Tr = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[136])))
	Ts = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[121])))
	Tt = m.Env.PyDict_SetItem(m, Tq, Tr, Ts)
	a = m.M
	if !(tV <= Tt) {
		c = 0
		d = 118
		e = tV
		f = p
		goto a
	}
	tW = 0
	h2 = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[28])))
	Tv = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[137])))
	Tw = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[138])))
	Tx = m.Env.PyDict_SetItem(m, Tu, Tv, Tw)
	a = m.M
	if !(tW <= Tx) {
		c = 0
		d = 119
		e = tW
		f = p
		goto a
	}
	tX = 0
	h3 = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[28])))
	Tz = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[139])))
	TA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[140])))
	TB = m.Env.PyDict_SetItem(m, Ty, Tz, TA)
	a = m.M
	if !(tX <= TB) {
		c = 0
		d = 120
		e = tX
		f = p
		goto a
	}
	tY = 0
	h4 = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[28])))
	TD = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[141])))
	TE = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[85])))
	TF = m.Env.PyDict_SetItem(m, TC, TD, TE)
	a = m.M
	if !(tY <= TF) {
		c = 0
		d = 121
		e = tY
		f = p
		goto a
	}
	tZ = 0
	h5 = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[28])))
	TH = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[142])))
	TI = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[143])))
	TJ = m.Env.PyDict_SetItem(m, TG, TH, TI)
	a = m.M
	if !(tZ <= TJ) {
		c = 0
		d = 122
		e = tZ
		f = p
		goto a
	}
	t0 = 0
	h6 = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[28])))
	TL = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[144])))
	TM = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[86])))
	TN = m.Env.PyDict_SetItem(m, TK, TL, TM)
	a = m.M
	if !(t0 <= TN) {
		c = 0
		d = 123
		e = t0
		f = p
		goto a
	}
	t1 = 0
	h7 = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[28])))
	TP = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[145])))
	TQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[146])))
	TR = m.Env.PyDict_SetItem(m, TO, TP, TQ)
	a = m.M
	if !(t1 <= TR) {
		c = 0
		d = 124
		e = t1
		f = p
		goto a
	}
	t2 = 0
	h8 = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[28])))
	TT = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[147])))
	TU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[148])))
	TV = m.Env.PyDict_SetItem(m, TS, TT, TU)
	a = m.M
	if !(t2 <= TV) {
		c = 0
		d = 125
		e = t2
		f = p
		goto a
	}
	t3 = 0
	h9 = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[28])))
	TX = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[149])))
	TY = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[150])))
	TZ = m.Env.PyDict_SetItem(m, TW, TX, TY)
	a = m.M
	if !(t3 <= TZ) {
		c = 0
		d = 126
		e = t3
		f = p
		goto a
	}
	t4 = 0
	ia = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[28])))
	T2 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[151])))
	T3 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[152])))
	T4 = m.Env.PyDict_SetItem(m, T1, T2, T3)
	a = m.M
	if !(t4 <= T4) {
		c = 0
		d = 127
		e = t4
		f = p
		goto a
	}
	t5 = 0
	ib = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[28])))
	T6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[153])))
	T7 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[106])))
	T8 = m.Env.PyDict_SetItem(m, T5, T6, T7)
	a = m.M
	if !(t5 <= T8) {
		c = 0
		d = 131
		e = t5
		f = p
		goto a
	}
	t6 = 0
	ic = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[28])))
	Ua = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[154])))
	Ub = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[108])))
	Uc = m.Env.PyDict_SetItem(m, T9, Ua, Ub)
	a = m.M
	if !(t6 <= Uc) {
		c = 0
		d = 133
		e = t6
		f = p
		goto a
	}
	t7 = 0
	id = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[28])))
	Ue = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[155])))
	Uf = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[84])))
	Ug = m.Env.PyDict_SetItem(m, Ud, Ue, Uf)
	a = m.M
	if !(t7 <= Ug) {
		c = 0
		d = 138
		e = t7
		f = p
		goto a
	}
	t8 = 0
	ie = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[28])))
	Ui = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[156])))
	Uj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[157])))
	Uk = m.Env.PyDict_SetItem(m, Uh, Ui, Uj)
	a = m.M
	if !(t8 <= Uk) {
		c = 0
		d = 141
		e = t8
		f = p
		goto a
	}
	t9 = 0
	ig = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[28])))
	Um = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[158])))
	Un = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[159])))
	Uo = m.Env.PyDict_SetItem(m, Ul, Um, Un)
	a = m.M
	if !(t9 <= Uo) {
		c = 0
		d = 142
		e = t9
		f = p
		goto a
	}
	ua = 0
	ih = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[28])))
	Uq = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[160])))
	Ur = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[161])))
	Us = m.Env.PyDict_SetItem(m, Up, Uq, Ur)
	a = m.M
	if !(ua <= Us) {
		c = 0
		d = 147
		e = ua
		f = p
		goto a
	}
	ub = 0
	ii = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[28])))
	Uu = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[162])))
	Uv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[163])))
	Uw = m.Env.PyDict_SetItem(m, Ut, Uu, Uv)
	a = m.M
	if !(ub <= Uw) {
		c = 0
		d = 157
		e = ub
		f = p
		goto a
	}
	uc = 0
	ij = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[28])))
	Uy = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[164])))
	Uz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[165])))
	UA = m.Env.PyDict_SetItem(m, Ux, Uy, Uz)
	a = m.M
	if !(uc <= UA) {
		c = 0
		d = 158
		e = uc
		f = p
		goto a
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[51])))
	bV = Fn11624(m, UC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = 159
	if bV == eA {
		y = bW
		z = eA
		A = p
		goto c
	}
	UD = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[102])))
	UE = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(UE)+72))
	if ue == 0 {
		goto fs
	}
	UF = m.T0[ue].(func(*base.Module, int32, int32) int32)(m, bV, ud)
	a = m.M
	ik = UF
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ik
	if ik == 0 {
		y = bW
		z = eA
		A = p
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uf = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < uf {
		goto aX
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = ug
	if ug != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
aX:
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uh
	UH = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[162])))
	im = Fn11624(m, UI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = im
	if im == uh {
		dS = bW
		dT = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = im
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UJ
	UK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = Fn11635(m, UK, b+68, -2147483647)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, UL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ui = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ui {
		goto aY
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = uj
	if uj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uk = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < uk {
		goto aZ
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = ul
	if ul != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
aZ:
	um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = um
	if bg == um {
		dS = bW
		dT = p
		goto r
	}
	un = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[28])))
	UN = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[166])))
	UO = m.Env.PyDict_SetItem(m, UM, UN, bg)
	a = m.M
	if 0 <= UO {
		goto fu
	}
	ip = 0
	h = ip
	i = ip
	j = bW
	k = ip
	l = bg
	n = p
	goto b
fs:
	UG = m.Env.PyObject_GetAttr(m, bV, ud)
	a = m.M
	ik = UG
	goto ft
fu:
	uo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < uo {
		goto a0
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = up
	if up != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	uq = 0
	iq = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[28])))
	UQ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[167])))
	UR = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[83])))
	US = m.Env.PyDict_SetItem(m, UP, UQ, UR)
	a = m.M
	if !(uq <= US) {
		c = 0
		d = 161
		e = uq
		f = p
		goto a
	}
	ur = 0
	ir = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[28])))
	UU = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[168])))
	UV = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[106])))
	UW = m.Env.PyDict_SetItem(m, UT, UU, UV)
	a = m.M
	if !(ur <= UW) {
		c = 0
		d = 162
		e = ur
		f = p
		goto a
	}
	us = 0
	is = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[28])))
	UY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[169])))
	UZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[108])))
	U0 = m.Env.PyDict_SetItem(m, UX, UY, UZ)
	a = m.M
	if !(us <= U0) {
		c = 0
		d = 163
		e = us
		f = p
		goto a
	}
	ut = 0
	it = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[28])))
	U2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[170])))
	U3 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[110])))
	U4 = m.Env.PyDict_SetItem(m, U1, U2, U3)
	a = m.M
	if !(ut <= U4) {
		c = 0
		d = 164
		e = ut
		f = p
		goto a
	}
	uu = 0
	iu = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[28])))
	U6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[171])))
	U7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[112])))
	U8 = m.Env.PyDict_SetItem(m, U5, U6, U7)
	a = m.M
	if !(uu <= U8) {
		c = 0
		d = 165
		e = uu
		f = p
		goto a
	}
	uv = 0
	iv = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[28])))
	Va = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[172])))
	Vb = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[114])))
	Vc = m.Env.PyDict_SetItem(m, U9, Va, Vb)
	a = m.M
	if !(uv <= Vc) {
		c = 0
		d = 166
		e = uv
		f = p
		goto a
	}
	uw = 0
	iw = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[28])))
	Ve = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[173])))
	Vf = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[116])))
	Vg = m.Env.PyDict_SetItem(m, Vd, Ve, Vf)
	a = m.M
	if !(uw <= Vg) {
		c = 0
		d = 167
		e = uw
		f = p
		goto a
	}
	ux = 0
	ix = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[28])))
	Vi = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[174])))
	Vj = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[118])))
	Vk = m.Env.PyDict_SetItem(m, Vh, Vi, Vj)
	a = m.M
	if !(ux <= Vk) {
		c = 0
		d = 168
		e = ux
		f = p
		goto a
	}
	uy = 0
	iy = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[28])))
	Vm = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[175])))
	Vn = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[84])))
	Vo = m.Env.PyDict_SetItem(m, Vl, Vm, Vn)
	a = m.M
	if !(uy <= Vo) {
		c = 0
		d = 169
		e = uy
		f = p
		goto a
	}
	uz = 0
	iz = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[28])))
	Vq = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[176])))
	Vr = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[121])))
	Vs = m.Env.PyDict_SetItem(m, Vp, Vq, Vr)
	a = m.M
	if !(uz <= Vs) {
		c = 0
		d = 170
		e = uz
		f = p
		goto a
	}
	uA = 0
	iA = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[28])))
	Vu = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[177])))
	Vv = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[138])))
	Vw = m.Env.PyDict_SetItem(m, Vt, Vu, Vv)
	a = m.M
	if !(uA <= Vw) {
		c = 0
		d = 171
		e = uA
		f = p
		goto a
	}
	uB = 0
	iB = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[28])))
	Vy = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[178])))
	Vz = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[140])))
	VA = m.Env.PyDict_SetItem(m, Vx, Vy, Vz)
	a = m.M
	if !(uB <= VA) {
		c = 0
		d = 172
		e = uB
		f = p
		goto a
	}
	uC = 0
	iC = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[28])))
	VC = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[179])))
	VD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[180])))
	VE = m.Env.PyDict_SetItem(m, VB, VC, VD)
	a = m.M
	if !(uC <= VE) {
		c = 0
		d = 175
		e = uC
		f = p
		goto a
	}
	uD = 0
	iD = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[28])))
	VG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[181])))
	VH = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[182])))
	VI = m.Env.PyDict_SetItem(m, VF, VG, VH)
	a = m.M
	if !(uD <= VI) {
		c = 0
		d = 176
		e = uD
		f = p
		goto a
	}
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	VJ = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[51])))
	bX = Fn11624(m, VK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	if bX == iE {
		KS = iE
		KT = p
		goto a1
	}
	VL = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[102])))
	VM = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(VM)+72))
	if uF == 0 {
		goto fv
	}
	VN = m.T0[uF].(func(*base.Module, int32, int32) int32)(m, bX, uE)
	a = m.M
	iF = VN
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	if iF != 0 {
		goto fx
	}
	ah = 0
	ai = 177
	goto l
a1:
	c = 0
	d = 177
	e = KS
	f = KT
	goto a
fv:
	VO = m.Env.PyObject_GetAttr(m, bX, uE)
	a = m.M
	iF = VO
	goto fw
fx:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uG = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < uG {
		goto a2
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = uH
	if uH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
a2:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uI
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[179])))
	iH = Fn11624(m, VQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iH
	if iH == 0 {
		KS = uI
		KT = 1
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iH
	VR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VR
	VS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = Fn11635(m, VS, b+68, -2147483647)
	a = m.M
	VT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11604(m, VT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < uJ {
		goto a3
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = uK
	if uK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uL = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uL {
		goto a4
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uM
	if uM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
a4:
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uN
	if bh == 0 {
		ah = uN
		ai = 177
		goto l
	}
	uO = 0
	F = 1
	uP = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[28])))
	VV = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[183])))
	VW = m.Env.PyDict_SetItem(m, VU, VV, bh)
	a = m.M
	if !(uO <= VW) {
		KU = 177
		KV = uO
		KW = bh
		KX = F
		goto fr
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < uQ {
		goto a5
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = uR
	if uR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a5:
	uS = 0
	iK = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[28])))
	VY = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[184])))
	VZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[185])))
	V0 = m.Env.PyDict_SetItem(m, VX, VY, VZ)
	a = m.M
	if !(uS <= V0) {
		c = 0
		d = 181
		e = uS
		f = F
		goto a
	}
	uT = 0
	iL = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[28])))
	V2 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[186])))
	V3 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[187])))
	V4 = m.Env.PyDict_SetItem(m, V1, V2, V3)
	a = m.M
	if !(uT <= V4) {
		c = 0
		d = 182
		e = uT
		f = F
		goto a
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	V5 = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[51])))
	bY = Fn11624(m, V6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	bZ = 183
	if bY == eB {
		y = bZ
		z = eB
		A = F
		goto c
	}
	V7 = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[102])))
	V8 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(V8)+72))
	if uV == 0 {
		goto fy
	}
	V9 = m.T0[uV].(func(*base.Module, int32, int32) int32)(m, bY, uU)
	a = m.M
	iM = V9
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iM
	if iM == 0 {
		y = bZ
		z = eB
		A = F
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uW = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uW {
		goto a6
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = uX
	if uX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
a6:
	uY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uY
	Wb = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[184])))
	iO = Fn11624(m, Wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iO
	if iO == uY {
		dS = bZ
		dT = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iO
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Wd
	We = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi = Fn11635(m, We, b+68, -2147483647)
	a = m.M
	Wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, Wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uZ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < uZ {
		goto a7
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = u0
	if u0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u1 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < u1 {
		goto a8
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = u2
	if u2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
a8:
	u3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u3
	if bi == u3 {
		dS = bZ
		dT = F
		goto r
	}
	u4 = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[28])))
	Wh = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[188])))
	Wi = m.Env.PyDict_SetItem(m, Wg, Wh, bi)
	a = m.M
	if 0 <= Wi {
		goto fA
	}
	iR = 0
	h = iR
	i = iR
	j = bZ
	k = iR
	l = bi
	n = F
	goto b
fy:
	Wa = m.Env.PyObject_GetAttr(m, bY, uU)
	a = m.M
	iM = Wa
	goto fz
fA:
	u5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < u5 {
		goto a9
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = u6
	if u6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a9:
	u7 = 0
	iS = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[28])))
	Wk = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[189])))
	Wl = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[83])))
	Wm = m.Env.PyDict_SetItem(m, Wj, Wk, Wl)
	a = m.M
	if u7 <= Wm {
		goto fB
	}
	I = 185
	J = u7
	K = F
g:
	pj = 0
	h = pj
	i = pj
	j = I
	k = pj
	l = J
	n = K
	goto b
fB:
	u8 = 0
	iT = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[28])))
	Wo = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[190])))
	Wp = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[106])))
	Wq = m.Env.PyDict_SetItem(m, Wn, Wo, Wp)
	a = m.M
	if !(u8 <= Wq) {
		I = 186
		J = u8
		K = F
		goto g
	}
	u9 = 0
	iU = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[28])))
	Ws = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[191])))
	Wt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[108])))
	Wu = m.Env.PyDict_SetItem(m, Wr, Ws, Wt)
	a = m.M
	if !(u9 <= Wu) {
		I = 187
		J = u9
		K = F
		goto g
	}
	va = 0
	iV = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[28])))
	Ww = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[192])))
	Wx = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[110])))
	Wy = m.Env.PyDict_SetItem(m, Wv, Ww, Wx)
	a = m.M
	if !(va <= Wy) {
		I = 188
		J = va
		K = F
		goto g
	}
	vb = 0
	iW = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[28])))
	WA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[193])))
	WB = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[112])))
	WC = m.Env.PyDict_SetItem(m, Wz, WA, WB)
	a = m.M
	if !(vb <= WC) {
		I = 189
		J = vb
		K = F
		goto g
	}
	vc = 0
	iX = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28])))
	WE = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[194])))
	WF = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[114])))
	WG = m.Env.PyDict_SetItem(m, WD, WE, WF)
	a = m.M
	if !(vc <= WG) {
		I = 190
		J = vc
		K = F
		goto g
	}
	vd = 0
	iY = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[28])))
	WI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[195])))
	WJ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[116])))
	WK = m.Env.PyDict_SetItem(m, WH, WI, WJ)
	a = m.M
	if !(vd <= WK) {
		I = 191
		J = vd
		K = F
		goto g
	}
	ve = 0
	iZ = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[28])))
	WM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[196])))
	WN = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[118])))
	WO = m.Env.PyDict_SetItem(m, WL, WM, WN)
	a = m.M
	if !(ve <= WO) {
		I = 192
		J = ve
		K = F
		goto g
	}
	vf = 0
	i0 = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[28])))
	WQ = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[197])))
	WR = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[84])))
	WS = m.Env.PyDict_SetItem(m, WP, WQ, WR)
	a = m.M
	if !(vf <= WS) {
		I = 193
		J = vf
		K = F
		goto g
	}
	vg = 0
	i1 = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[28])))
	WU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[198])))
	WV = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[121])))
	WW = m.Env.PyDict_SetItem(m, WT, WU, WV)
	a = m.M
	if !(vg <= WW) {
		I = 194
		J = vg
		K = F
		goto g
	}
	eC = 0
	i2 = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[28])))
	WY = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[199])))
	WZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[200])))
	W0 = m.Env.PyDict_SetItem(m, WX, WY, WZ)
	a = m.M
	if !(eC <= W0) {
		i3 = 0
		h = i3
		i = eC
		j = 196
		k = i3
		l = i3
		n = F
		goto b
	}
	W1 = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W1
	eD = 1
	i4 = 199
	L = m.Env.PyTuple_FromArray(m, b+64, eD)
	a = m.M
	if L == 0 {
		dP = eC
		dQ = i4
		dR = eD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	vh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < vh {
		vi = L
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = vh + 1
	W2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vi = W2
fC:
	vj = Fn11631(m, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vj
	if vj != 0 {
		goto fD
	}
	vk = 0
	h = vk
	i = eC
	j = i4
	k = vk
	l = L
	n = eD
	goto b
s:
	pi = 0
	h = pi
	i = dP
	j = dQ
	k = pi
	l = pi
	n = dR
	goto b
fD:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vl = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < vl {
		goto ba
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = vm
	if vm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
ba:
	vn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vn
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i6 = Fn11632(m, W3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i6
	if i6 == vn {
		fB = L
		fC = i4
		fD = eD
		goto v
	}
	vo = m.G1
	vp = 0
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vq = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[201])))
	W5 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[75])))
	i7 = Fn11633(m, i6, W4, vq, vq, W5, vp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	if i7 == 0 {
		fE = vp
		fF = L
		fG = 199
		goto K
	}
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W6 == L {
		goto fE
	}
	vr = 0
	W7 = m.G1
	W8 = m.Env.PyDict_SetItemString(m, i7, W7+84701, L)
	a = m.M
	if !(vr <= W8) {
		vs = 0
		h = vs
		i = vr
		j = 199
		k = vs
		l = L
		n = 1
		goto b
	}
fE:
	vt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < vt {
		goto bb
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = vu
	if vu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	eE = 1
	i8 = 199
	eF = 0
	B = m.Env.PyList_New(m, eF)
	a = m.M
	if B == eF {
		dP = eF
		dQ = i8
		dR = eE
		goto s
	}
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[51])))
	an = Fn11624(m, Xa)
	a = m.M
	if an != 0 {
		goto fF
	}
	KR = 0
fG:
	h = KR
	i = eF
	j = 200
	k = 0
	l = B
	n = eE
	goto b
fF:
	Xb = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[202])))
	Xc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vw = *(*int32)(unsafe.Add(a, uint32(Xc)+72))
	if vw == 0 {
		goto fH
	}
	Xd = m.T0[vw].(func(*base.Module, int32, int32) int32)(m, an, vv)
	a = m.M
	bj = Xd
fI:
	if bj != 0 {
		goto fJ
	}
	KR = an
	goto fG
fH:
	Xe = m.Env.PyObject_GetAttr(m, an, vv)
	a = m.M
	bj = Xe
	goto fI
fJ:
	vx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vx {
		goto bc
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vy
	if vy != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Xf = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xg
	aQ = Fn11635(m, bj, b+68, -2147483647)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < vz {
		goto bd
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = vA
	if vA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bd:
	if aQ == 0 {
		i9 = 0
		h = i9
		i = i9
		j = 200
		k = i9
		l = B
		n = eE
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xh = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	Xi = m.G11
	Xj = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[204])))
	if Xh != Xi {
		goto fK
	}
	Xk = m.Env.PyDict_SetItem(m, ja, vB, aQ)
	a = m.M
	vC = Xk
fL:
	if 0 <= vC {
		goto fM
	}
	vD = 0
	h = vD
	i = aQ
	j = 200
	k = vD
	l = B
	n = eE
	goto b
fK:
	Xl = m.Env.PyObject_SetItem(m, ja, vB, aQ)
	a = m.M
	vC = Xl
	goto fL
fM:
	vE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < vE {
		goto be
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = vF
	if vF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
be:
	v = 1
	b0 = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[205])))
	Xn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[75])))
	Xo = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28])))
	Xp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[206])))
	Z = Fn11636(m, b0+855776, v, Xm, 0, Xn, Xo, Xp)
	a = m.M
	if Z == 0 {
		jb = 0
		h = jb
		i = jb
		j = 202
		k = jb
		l = B
		n = v
		goto b
	}
	Xq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	Xr = m.Env.PyList_Append(m, B, Z)
	a = m.M
	Xs = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = jc
	vG = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < vG {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = vG + 1
fN:
	Xt = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xv = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[208])))
	Xw = Fn11637(m, Xu, Xv, Z)
	a = m.M
	if !(0 <= Xw) {
		vH = 0
		h = vH
		i = Z
		j = 202
		k = vH
		l = B
		n = v
		goto b
	}
	vI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < vI {
		goto bf
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = vJ
	if vJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bf:
	b1 = m.G1
	vK = 0
	Xx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[209])))
	Xy = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[75])))
	Xz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[28])))
	XA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[210])))
	aa = Fn11636(m, b1+855792, vK, Xx, vK, Xy, Xz, XA)
	a = m.M
	if aa == 0 {
		jd = 0
		h = jd
		i = jd
		j = 205
		k = jd
		l = B
		n = v
		goto b
	}
	XB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	XC = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = je
	vL = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < vL {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = vL + 1
fO:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XD = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	XE = m.G11
	XF = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[211])))
	if XD != XE {
		goto fP
	}
	XG = m.Env.PyDict_SetItem(m, jf, vM, aa)
	a = m.M
	vN = XG
fQ:
	if 0 <= vN {
		goto fR
	}
	vO = 0
	h = vO
	i = aa
	j = 205
	k = vO
	l = B
	n = v
	goto b
fP:
	XH = m.Env.PyObject_SetItem(m, jf, vM, aa)
	a = m.M
	vN = XH
	goto fQ
fR:
	vP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < vP {
		goto bg
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = vQ
	if vQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	vR = 0
	b2 = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[212])))
	XJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[75])))
	XK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	XL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[213])))
	aR = Fn11636(m, b2+855808, 2, XI, vR, XJ, XK, XL)
	a = m.M
	if aR == 0 {
		vS = 0
		h = vS
		i = vR
		j = 208
		k = vS
		l = B
		n = v
		goto b
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	aS = Fn11638(m, aR)
	a = m.M
	if aS == 0 {
		vT = 0
		h = vT
		i = aR
		j = 208
		k = vT
		l = B
		n = v
		goto b
	}
	vU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vU {
		goto bh
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = vV
	if vV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bh:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XN = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	XO = m.G11
	XP = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[214])))
	if XN != XO {
		goto fS
	}
	XQ = m.Env.PyDict_SetItem(m, jg, vW, aS)
	a = m.M
	vX = XQ
fT:
	vY = 0
	if vY <= vX {
		goto fU
	}
	h = 0
	i = vY
	j = 208
	k = aS
	l = B
	n = v
	goto b
fS:
	XR = m.Env.PyObject_SetItem(m, jg, vW, aS)
	a = m.M
	vX = XR
	goto fT
fU:
	vZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vZ {
		goto bi
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = v0
	if v0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bi:
	jh = 0
	b3 = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[215])))
	XT = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[75])))
	XU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[28])))
	XV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[216])))
	aT = Fn11636(m, b3+855824, 2, XS, jh, XT, XU, XV)
	a = m.M
	if aT == 0 {
		v1 = 0
		h = v1
		i = jh
		j = 217
		k = v1
		l = B
		n = v
		goto b
	}
	XW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	aU = Fn11638(m, aT)
	a = m.M
	if aU == 0 {
		h = 0
		i = jh
		j = 217
		k = aT
		l = B
		n = v
		goto b
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < v2 {
		goto bj
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = v3
	if v3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bj:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XX = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	XY = m.G11
	XZ = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[217])))
	if XX != XY {
		goto fV
	}
	X0 = m.Env.PyDict_SetItem(m, ji, v4, aU)
	a = m.M
	v5 = X0
fW:
	if 0 <= v5 {
		goto fX
	}
	v6 = 0
	h = v6
	i = aU
	j = 217
	k = v6
	l = B
	n = v
	goto b
fV:
	X1 = m.Env.PyObject_SetItem(m, ji, v4, aU)
	a = m.M
	v5 = X1
	goto fW
fX:
	v7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < v7 {
		goto bk
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = v8
	if v8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bk:
	v9 = 0
	b4 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[218])))
	X3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	X4 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[28])))
	X5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[219])))
	aV = Fn11636(m, b4+855840, 2, X2, v9, X3, X4, X5)
	a = m.M
	if aV == 0 {
		wa = 0
		h = wa
		i = v9
		j = 225
		k = wa
		l = B
		n = v
		goto b
	}
	X6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	aW = Fn11638(m, aV)
	a = m.M
	if aW == 0 {
		wb = 0
		h = wb
		i = aV
		j = 225
		k = wb
		l = B
		n = v
		goto b
	}
	wc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < wc {
		goto bl
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = wd
	if wd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bl:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X7 = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	X8 = m.G11
	X9 = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[220])))
	if X7 != X8 {
		goto fY
	}
	Ya = m.Env.PyDict_SetItem(m, jj, we, aW)
	a = m.M
	wf = Ya
fZ:
	wg = 0
	if wg <= wf {
		goto f0
	}
	h = 0
	i = wg
	j = 225
	k = aW
	l = B
	n = v
	goto b
fY:
	Yb = m.Env.PyObject_SetItem(m, jj, we, aW)
	a = m.M
	wf = Yb
	goto fZ
f0:
	wh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wh {
		goto bm
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wi
	if wi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bm:
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ye = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[201])))
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = Fn11634(m, Yd, Ye, Yf, Yg)
	a = m.M
	if ao == 0 {
		KO = i8
		KP = B
		KQ = v
		goto bn
	}
	Yh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	Fn11639(m, B, ao)
	a = m.M
	wj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < wj {
		goto bo
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = wk
	if wk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	wl = 0
	wm = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[28])))
	Yj = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[201])))
	Yk = m.Env.PyDict_SetItem(m, Yi, Yj, ao)
	a = m.M
	if wl <= Yk {
		goto f1
	}
	wn = 0
	h = wn
	i = wn
	j = i8
	k = ao
	l = wl
	n = v
	goto b
bn:
	dU = 0
	dV = KO
	dW = KP
	dX = KQ
	goto q
f1:
	wo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < wo {
		goto bp
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = wp
	if wp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wq = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < wq {
		goto bq
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = wr
	if wr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ws = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < ws {
		goto br
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = wt
	if wt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wu = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < wu {
		goto bs
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = wv
	if wv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
bs:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jn
	b5 = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[221])))
	Ym = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	Yn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	Yo = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[222])))
	jo = Fn11636(m, b5+855856, jn, Yl, jn, Ym, Yn, Yo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jo
	if jo == 0 {
		ww = 0
		c = ww
		d = 235
		e = ww
		f = v
		goto a
	}
	Yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	wx = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[28])))
	Yr = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[221])))
	Ys = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Yt = m.Env.PyDict_SetItem(m, Yq, Yr, Ys)
	a = m.M
	if !(0 <= Yt) {
		wy = 0
		c = wy
		d = 235
		e = wy
		f = v
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wz = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < wz {
		goto bt
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = wA
	if wA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
bt:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jq
	b6 = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[68])))
	Yv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[75])))
	Yw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[28])))
	Yx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[223])))
	jr = Fn11636(m, b6+855872, jq, Yu, jq, Yv, Yw, Yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jr
	if jr == 0 {
		wB = 0
		c = wB
		d = 254
		e = wB
		f = v
		goto a
	}
	Yy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	wC = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[28])))
	YA = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[68])))
	YB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YC = m.Env.PyDict_SetItem(m, Yz, YA, YB)
	a = m.M
	if !(0 <= YC) {
		wD = 0
		c = wD
		d = 254
		e = wD
		f = v
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wE = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < wE {
		goto bu
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = wF
	if wF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
bu:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jt
	b7 = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[224])))
	YE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	YF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[28])))
	YG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[225])))
	ju = Fn11636(m, b7+855888, jt, YD, jt, YE, YF, YG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ju
	if ju == 0 {
		wG = 0
		c = wG
		d = 272
		e = wG
		f = v
		goto a
	}
	YH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	YI = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jv = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(wH)+64)) = jv
	wI = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < wI {
		wJ = wH
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = wI + 1
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wJ = YJ
f2:
	wK = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[28])))
	YL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[224])))
	YM = m.Env.PyDict_SetItem(m, YK, YL, wJ)
	a = m.M
	if !(0 <= YM) {
		wL = 0
		c = wL
		d = 272
		e = wL
		f = v
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wM = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < wM {
		goto bv
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = wN
	if wN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
bv:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jx
	b8 = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[227])))
	YO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	YP = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	YQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[228])))
	jy = Fn11636(m, b8+855904, jx, YN, jx, YO, YP, YQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jy
	if jy == 0 {
		wO = 0
		c = wO
		d = 285
		e = wO
		f = v
		goto a
	}
	YR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	wP = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[28])))
	YT = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[227])))
	YU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YV = m.Env.PyDict_SetItem(m, YS, YT, YU)
	a = m.M
	if !(0 <= YV) {
		wQ = 0
		c = wQ
		d = 285
		e = wQ
		f = v
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wR = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < wR {
		goto bw
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = wS
	if wS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
bw:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jA
	b9 = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[229])))
	YX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[75])))
	YY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[28])))
	YZ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[230])))
	jB = Fn11636(m, b9+855920, jA, YW, jA, YX, YY, YZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	if jB == 0 {
		wT = 0
		c = wT
		d = 345
		e = wT
		f = v
		goto a
	}
	Y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jB)
	a = m.M
	wU = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[28])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[229])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y4 = m.Env.PyDict_SetItem(m, Y1, Y2, Y3)
	a = m.M
	if !(0 <= Y4) {
		wV = 0
		c = wV
		d = 345
		e = wV
		f = v
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wW = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < wW {
		goto bx
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = wX
	if wX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
bx:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jD
	ca = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[231])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[75])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[232])))
	jE = Fn11636(m, ca+855936, jD, Y5, jD, Y6, Y7, Y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jE
	if jE == 0 {
		wY = 0
		c = wY
		d = 404
		e = wY
		f = v
		goto a
	}
	Y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	wZ = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[28])))
	Zb = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[231])))
	Zc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zd = m.Env.PyDict_SetItem(m, Za, Zb, Zc)
	a = m.M
	if !(0 <= Zd) {
		w0 = 0
		c = w0
		d = 404
		e = w0
		f = v
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w1 = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < w1 {
		goto by
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = w2
	if w2 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
by:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jG
	eG = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[31])))
	w3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	Zf = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[75])))
	Zg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[233])))
	cb = Fn11633(m, jG, Ze, w3, w3, Zf, Zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	if cb == jG {
		KM = v
		goto bz
	}
	Zh = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	Zi = m.G11
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[234])))
	w6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[235])))
	if Zh != Zi {
		goto f3
	}
	Zj = m.Env.PyDict_SetItem(m, cb, w6, w5)
	a = m.M
	w7 = Zj
f4:
	w8 = 0
	if w8 <= w7 {
		goto f5
	}
	I = 426
	J = w8
	K = v
	goto g
bz:
	KN = 0
	c = KN
	d = 423
	e = KN
	f = KM
	goto a
f3:
	Zk = m.Env.PyObject_SetItem(m, cb, w6, w5)
	a = m.M
	w7 = Zk
	goto f4
f5:
	cc = m.G1
	w9 = 0
	Zl = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[236])))
	Zm = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[75])))
	Zn = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
	Zo = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[237])))
	jH = Fn11636(m, cc+855952, w9, Zl, w9, Zm, Zn, Zo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jH
	if jH == 0 {
		xa = 0
		c = xa
		d = 450
		e = xa
		f = v
		goto a
	}
	Zp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	Zq = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jI = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(Zr)+64)) = jI
	xb = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < xb {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = xb + 1
f6:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zs = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	Zt = m.G11
	Zu = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[211])))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Zs != Zt {
		goto f7
	}
	Zv = m.Env.PyDict_SetItem(m, jJ, xc, xd)
	a = m.M
	xe = Zv
f8:
	if 0 <= xe {
		goto f9
	}
	xf = 0
	c = xf
	d = 450
	e = xf
	f = v
	goto a
f7:
	Zw = m.Env.PyObject_SetItem(m, jJ, xc, xd)
	a = m.M
	xe = Zw
	goto f8
f9:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xg = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < xg {
		goto bA
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = xh
	if xh != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
bA:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[239])))
	Zy = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[75])))
	Zz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	ZA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[240])))
	bk = Fn11636(m, ce+855968, cd, Zx, cd, Zy, Zz, ZA)
	a = m.M
	if bk == cd {
		goto bB
	}
	ZB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZC
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[241])))
	ZF = Fn11635(m, ZE, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ZF
	ZG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11604(m, ZG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < xi {
		goto bC
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = xj
	if xj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bC:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jL == 0 {
		goto bB
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZH = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	ZI = m.G11
	ZJ = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[242])))
	if ZH != ZI {
		goto ga
	}
	ZK = m.Env.PyDict_SetItem(m, jM, xk, jL)
	a = m.M
	xl = ZK
gb:
	if 0 <= xl {
		goto gc
	}
	xm = 0
	c = xm
	d = 488
	e = xm
	f = v
	goto a
bB:
	KL = 0
	c = KL
	d = 488
	e = KL
	f = v
	goto a
ga:
	ZL = m.Env.PyObject_SetItem(m, jM, xk, jL)
	a = m.M
	xl = ZL
	goto gb
gc:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xn = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xn {
		goto bD
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = xo
	if xo != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
bD:
	xp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xp
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZO = *(*int32)(unsafe.Add(a, uint32(ZM)+uint32(_consts[242])))
	jO = m.Env.PyObject_GetItem(m, ZN, ZO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jO
	if jO != 0 {
		eH = jO
		goto bE
	}
	ZP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[242])))
	jP = Fn11624(m, ZQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jP
	if jP != 0 {
		eH = jP
		goto bE
	}
	ah = xp
	ai = 492
	goto l
bE:
	ZR = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[243])))
	ZS = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(ZS)+72))
	if xr == 0 {
		goto gd
	}
	ZT = m.T0[xr].(func(*base.Module, int32, int32) int32)(m, eH, xq)
	a = m.M
	aX = ZT
ge:
	if aX != 0 {
		goto gf
	}
	I = 492
	J = 0
	K = v
	goto g
gd:
	ZU = m.Env.PyObject_GetAttr(m, eH, xq)
	a = m.M
	aX = ZU
	goto ge
gf:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xs = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < xs {
		goto bF
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = xt
	if xt != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bF:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	cf = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[239])))
	ZW = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[75])))
	ZX = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
	ZY = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[244])))
	jR = Fn11636(m, cf+855984, eI, ZV, eI, ZW, ZX, ZY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	if jR == 0 {
		fE = eI
		fF = aX
		fG = 492
		goto K
	}
	ZZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z0
	Z1 = Fn11635(m, aX, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z1
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < xu {
		goto bG
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = xv
	if xv != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xw {
		goto bH
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xx
	if xx != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bH:
	u = 1
	xy = 492
	jT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jT == 0 {
		I = xy
		J = 0
		K = u
		goto g
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z2 = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	Z3 = m.G11
	Z4 = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[242])))
	if Z2 != Z3 {
		goto gg
	}
	Z5 = m.Env.PyDict_SetItem(m, jU, xz, jT)
	a = m.M
	xA = Z5
gh:
	if xA < 0 {
		N = xy
		O = u
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xB = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < xB {
		goto bI
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = xC
	if xC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
bI:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jW
	cg = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[245])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[75])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[28])))
	aaa = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[246])))
	jX = Fn11636(m, cg+856000, jW, Z7, jW, Z8, Z9, aaa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jX
	if jX != 0 {
		goto gi
	}
	xD = 0
	c = xD
	d = 496
	e = xD
	f = u
	goto a
gg:
	Z6 = m.Env.PyObject_SetItem(m, jU, xz, jT)
	a = m.M
	xA = Z6
	goto gh
gi:
	aab = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aac = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	aad = m.G11
	aae = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[247])))
	xF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aac != aad {
		goto gj
	}
	aaf = m.Env.PyDict_SetItem(m, jY, xE, xF)
	a = m.M
	xG = aaf
gk:
	if 0 <= xG {
		goto gl
	}
	xH = 0
	c = xH
	d = 496
	e = xH
	f = u
	goto a
gj:
	aag = m.Env.PyObject_SetItem(m, jY, xE, xF)
	a = m.M
	xG = aag
	goto gk
gl:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xI = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < xI {
		goto bJ
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = xJ
	if xJ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
bJ:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j0
	ch = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[248])))
	aai = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[75])))
	aaj = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[28])))
	aak = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[249])))
	j1 = Fn11636(m, ch+856016, j0, aah, j0, aai, aaj, aak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j1
	if j1 == 0 {
		xK = 0
		c = xK
		d = 518
		e = xK
		f = u
		goto a
	}
	aal = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	aam = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j2 = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(aan)+64)) = j2
	xL = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < xL {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = xL + 1
gm:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aao = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	aap = m.G11
	aaq = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[250])))
	xN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aao != aap {
		goto gn
	}
	aar = m.Env.PyDict_SetItem(m, j3, xM, xN)
	a = m.M
	xO = aar
gp:
	if 0 <= xO {
		goto gq
	}
	xP = 0
	c = xP
	d = 518
	e = xP
	f = u
	goto a
gn:
	aas = m.Env.PyObject_SetItem(m, j3, xM, xN)
	a = m.M
	xO = aas
	goto gp
gq:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xQ = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < xQ {
		goto bK
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = xR
	if xR != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
bK:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j5
	ci = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[251])))
	aau = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
	aav = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[28])))
	aaw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[252])))
	j6 = Fn11636(m, ci+856032, j5, aat, j5, aau, aav, aaw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	if j6 == 0 {
		xS = 0
		c = xS
		d = 568
		e = xS
		f = u
		goto a
	}
	aax = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aay = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	aaz = m.G11
	aaA = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[253])))
	xU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aay != aaz {
		goto gr
	}
	aaB = m.Env.PyDict_SetItem(m, j7, xT, xU)
	a = m.M
	xV = aaB
gs:
	if 0 <= xV {
		goto gt
	}
	xW = 0
	c = xW
	d = 568
	e = xW
	f = u
	goto a
gr:
	aaC = m.Env.PyObject_SetItem(m, j7, xT, xU)
	a = m.M
	xV = aaC
	goto gs
gt:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xX = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < xX {
		goto bL
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = xY
	if xY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
bL:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j9
	cj = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[254])))
	aaE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[75])))
	aaF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[28])))
	aaG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[255])))
	ka = Fn11636(m, cj+856048, j9, aaD, j9, aaE, aaF, aaG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ka
	if ka == 0 {
		xZ = 0
		c = xZ
		d = 578
		e = xZ
		f = u
		goto a
	}
	aaH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ka)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaI = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	aaJ = m.G11
	aaK = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[256])))
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aaI != aaJ {
		goto gu
	}
	aaL = m.Env.PyDict_SetItem(m, kb, x0, x1)
	a = m.M
	x2 = aaL
gv:
	if 0 <= x2 {
		goto gw
	}
	x3 = 0
	c = x3
	d = 578
	e = x3
	f = u
	goto a
gu:
	aaM = m.Env.PyObject_SetItem(m, kb, x0, x1)
	a = m.M
	x2 = aaM
	goto gv
gw:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x4 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < x4 {
		goto bM
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = x5
	if x5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
bM:
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x6
	kd = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kd
	if kd == x6 {
		goto L
	}
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[257])))
	aaP = m.G9
	aaQ = m.Env.PyDict_SetItem(m, kd, aaO, aaP)
	a = m.M
	if aaQ < 0 {
		goto L
	}
	ck = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[258])))
	x7 = 0
	aaS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[75])))
	aaT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[28])))
	aaU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[259])))
	ab = Fn11636(m, ck+856064, 2, aaR, x7, aaS, aaT, aaU)
	a = m.M
	if ab == x7 {
		goto L
	}
	aaV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	aaW = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = ke
	x8 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < x8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = x8 + 1
gx:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = kf
	x9 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < x9 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = x9 + 1
	kg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ya = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < ya {
		goto M
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = yb
	if yb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	yc = Fn11638(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yc
	if yc != 0 {
		goto gy
	}
	kh = 0
	h = kh
	i = kh
	j = 623
	k = kh
	l = ab
	n = u
	goto b
L:
	KK = 0
	c = KK
	d = 623
	e = KK
	f = u
	goto a
gy:
	yd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < yd {
		goto bN
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ye
	if ye != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bN:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaX = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	aaY = m.G11
	aaZ = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[260])))
	yg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aaX != aaY {
		goto gz
	}
	aa0 = m.Env.PyDict_SetItem(m, ki, yf, yg)
	a = m.M
	yh = aa0
gA:
	if 0 <= yh {
		goto gB
	}
	yi = 0
	c = yi
	d = 623
	e = yi
	f = u
	goto a
gz:
	aa1 = m.Env.PyObject_SetItem(m, ki, yf, yg)
	a = m.M
	yh = aa1
	goto gA
gB:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yj = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < yj {
		goto bO
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = yk
	if yk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
bO:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kk
	cl = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[261])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[75])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[28])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[262])))
	kl = Fn11636(m, cl+856080, kk, aa2, kk, aa3, aa4, aa5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kl
	if kl == 0 {
		yl = 0
		c = yl
		d = 662
		e = yl
		f = u
		goto a
	}
	aa6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kl)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa7 = *(*int32)(unsafe.Add(a, uint32(km)+4))
	aa8 = m.G11
	aa9 = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[263])))
	yn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aa7 != aa8 {
		goto gC
	}
	aba = m.Env.PyDict_SetItem(m, km, ym, yn)
	a = m.M
	yo = aba
gD:
	if 0 <= yo {
		goto gE
	}
	yp = 0
	c = yp
	d = 662
	e = yp
	f = u
	goto a
gC:
	abb = m.Env.PyObject_SetItem(m, km, ym, yn)
	a = m.M
	yo = abb
	goto gD
gE:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yq = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < yq {
		goto bP
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = yr
	if yr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
bP:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ko
	cm = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[264])))
	abd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[75])))
	abe = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[28])))
	abf = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[265])))
	kp = Fn11636(m, cm+856096, ko, abc, ko, abd, abe, abf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kp
	if kp == 0 {
		ys = 0
		c = ys
		d = 687
		e = ys
		f = u
		goto a
	}
	abg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abh = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	abi = m.G11
	abj = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[266])))
	yu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if abh != abi {
		goto gF
	}
	abk = m.Env.PyDict_SetItem(m, kq, yt, yu)
	a = m.M
	yv = abk
gG:
	if 0 <= yv {
		goto gH
	}
	yw = 0
	c = yw
	d = 687
	e = yw
	f = u
	goto a
gF:
	abl = m.Env.PyObject_SetItem(m, kq, yt, yu)
	a = m.M
	yv = abl
	goto gG
gH:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yx = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < yx {
		goto bQ
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = yy
	if yy != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
bQ:
	yz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yz
	yA = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[69])))
	abn = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[31])))
	abo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abp = m.G8
	ks = Fn11634(m, abp, abm, abn, abo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ks
	if ks == yz {
		KM = u
		goto bz
	}
	abq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	yB = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[28])))
	abs = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[69])))
	abt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	abu = m.Env.PyDict_SetItem(m, abr, abs, abt)
	a = m.M
	if !(0 <= abu) {
		yC = 0
		c = yC
		d = 423
		e = yC
		f = u
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yD = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < yD {
		goto bR
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = yE
	if yE != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
bR:
	yF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yF
	ku = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yG = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < yG {
		goto bS
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = yH
	if yH != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
bS:
	yI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yI
	yJ = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[28])))
	abw = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[267])))
	abx = m.G5
	aby = m.Env.PyDict_SetItem(m, abv, abw, abx)
	a = m.M
	if !(yI <= aby) {
		I = 704
		J = yF
		K = u
		goto g
	}
	cn = m.G1
	yK = 0
	abz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[268])))
	abA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[75])))
	abB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[28])))
	abC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[269])))
	kv = Fn11636(m, cn+856112, yK, abz, yK, abA, abB, abC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kv
	if kv == 0 {
		yL = 0
		c = yL
		d = 705
		e = yL
		f = u
		goto a
	}
	abD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	yM = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[28])))
	abF = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[268])))
	abG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abH = m.Env.PyDict_SetItem(m, abE, abF, abG)
	a = m.M
	if !(0 <= abH) {
		yN = 0
		c = yN
		d = 705
		e = yN
		f = u
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yO = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < yO {
		goto bT
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = yP
	if yP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
bT:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kx
	co = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[270])))
	abJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[75])))
	abK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[28])))
	abL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[271])))
	ky = Fn11636(m, co+856128, kx, abI, kx, abJ, abK, abL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ky
	if ky == 0 {
		yQ = 0
		c = yQ
		d = 721
		e = yQ
		f = u
		goto a
	}
	abM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	yR = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[28])))
	abO = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[270])))
	abP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abQ = m.Env.PyDict_SetItem(m, abN, abO, abP)
	a = m.M
	if !(0 <= abQ) {
		yS = 0
		c = yS
		d = 721
		e = yS
		f = u
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yT = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < yT {
		goto bU
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = yU
	if yU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
bU:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kA
	kB = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[31])))
	yV = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[272])))
	abS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[75])))
	yW = Fn11633(m, kA, abR, yV, yV, abS, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yW
	if yW == 0 {
		yX = 0
		c = yX
		d = 759
		e = yX
		f = u
		goto a
	}
	cp = m.G1
	yY = 0
	abT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[273])))
	abU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75])))
	abV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[28])))
	abW = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[274])))
	kC = Fn11636(m, cp+856144, yY, abT, yY, abU, abV, abW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kC
	if kC == 0 {
		yZ = 0
		c = yZ
		d = 761
		e = yZ
		f = u
		goto a
	}
	abX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abY = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	abZ = m.G11
	ab0 = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(ab0)+uint32(_consts[211])))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if abY != abZ {
		goto gI
	}
	ab1 = m.Env.PyDict_SetItem(m, kD, y0, y1)
	a = m.M
	y2 = ab1
gJ:
	if 0 <= y2 {
		goto gK
	}
	y3 = 0
	c = y3
	d = 761
	e = y3
	f = u
	goto a
gI:
	ab2 = m.Env.PyObject_SetItem(m, kD, y0, y1)
	a = m.M
	y2 = ab2
	goto gJ
gK:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y4 = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < y4 {
		goto bV
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = y5
	if y5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
bV:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kF
	cq = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[275])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[75])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[28])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[276])))
	kG = Fn11636(m, cq+856160, kF, ab3, kF, ab4, ab5, ab6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kG
	if kG == 0 {
		y6 = 0
		c = y6
		d = 764
		e = y6
		f = u
		goto a
	}
	ab7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kG)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab8 = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	ab9 = m.G11
	aca = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[277])))
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab8 != ab9 {
		goto gL
	}
	acb = m.Env.PyDict_SetItem(m, kH, y7, y8)
	a = m.M
	y9 = acb
gM:
	if 0 <= y9 {
		goto gN
	}
	za = 0
	c = za
	d = 764
	e = za
	f = u
	goto a
gL:
	acc = m.Env.PyObject_SetItem(m, kH, y7, y8)
	a = m.M
	y9 = acc
	goto gM
gN:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zb = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < zb {
		goto bW
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = zc
	if zc != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
bW:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kJ
	cr = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[278])))
	ace = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[75])))
	acf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[28])))
	acg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[279])))
	kK = Fn11636(m, cr+856176, kJ, acd, kJ, ace, acf, acg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kK
	if kK == 0 {
		zd = 0
		c = zd
		d = 771
		e = zd
		f = u
		goto a
	}
	ach = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aci = *(*int32)(unsafe.Add(a, uint32(kL)+4))
	acj = m.G11
	ack = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[280])))
	zf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aci != acj {
		goto gO
	}
	acl = m.Env.PyDict_SetItem(m, kL, ze, zf)
	a = m.M
	zg = acl
gP:
	if 0 <= zg {
		goto gQ
	}
	zh = 0
	c = zh
	d = 771
	e = zh
	f = u
	goto a
gO:
	acm = m.Env.PyObject_SetItem(m, kL, ze, zf)
	a = m.M
	zg = acm
	goto gP
gQ:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zi = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < zi {
		goto bX
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = zj
	if zj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
bX:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kN
	cs = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[281])))
	aco = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[75])))
	acp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[28])))
	acq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[282])))
	kO = Fn11636(m, cs+856192, kN, acn, kN, aco, acp, acq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kO
	if kO == 0 {
		zk = 0
		c = zk
		d = 776
		e = zk
		f = u
		goto a
	}
	acr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acs = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	act = m.G11
	acu = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[283])))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if acs != act {
		goto gR
	}
	acv = m.Env.PyDict_SetItem(m, kP, zl, zm)
	a = m.M
	zn = acv
gS:
	if 0 <= zn {
		goto gT
	}
	zo = 0
	c = zo
	d = 776
	e = zo
	f = u
	goto a
gR:
	acw = m.Env.PyObject_SetItem(m, kP, zl, zm)
	a = m.M
	zn = acw
	goto gS
gT:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zp = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < zp {
		goto bY
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = zq
	if zq != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	zr = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[272])))
	acy = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[31])))
	acz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acA = m.G8
	kR = Fn11634(m, acA, acx, acy, acz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kR
	if kR == 0 {
		zs = 0
		c = zs
		d = 759
		e = zs
		f = u
		goto a
	}
	acB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kR)
	a = m.M
	zt = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[28])))
	acD = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[272])))
	acE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acF = m.Env.PyDict_SetItem(m, acC, acD, acE)
	a = m.M
	if !(0 <= acF) {
		zu = 0
		c = zu
		d = 759
		e = zu
		f = u
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zv = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < zv {
		goto bZ
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = zw
	if zw != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zx = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < zx {
		goto b0
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = zy
	if zy != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
b0:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eJ
	kU = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[31])))
	zz = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[284])))
	acH = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[75])))
	zA = Fn11633(m, eJ, acG, zz, zz, acH, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zA
	if zA == eJ {
		KI = u
		goto b1
	}
	ct = m.G1
	kV = 0
	acI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[285])))
	acJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[75])))
	acK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[28])))
	acL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[286])))
	kW = Fn11636(m, ct+856208, kV, acI, kV, acJ, acK, acL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kW
	zB = 784
	if kW == kV {
		N = zB
		O = u
		goto h
	}
	acM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acN = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	acO = m.G11
	acP = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[211])))
	zD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if acN != acO {
		goto gU
	}
	acQ = m.Env.PyDict_SetItem(m, kX, zC, zD)
	a = m.M
	zE = acQ
gV:
	cu = 0
	if zE < cu {
		h = cu
		i = cu
		j = zB
		k = cu
		l = cu
		n = u
		goto b
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zF = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < zF {
		goto b2
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = zG
	if zG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
b2:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eK
	cv = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[287])))
	acT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[75])))
	acU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[28])))
	acV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[288])))
	kZ = Fn11636(m, cv+856224, eK, acS, eK, acT, acU, acV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kZ
	zH = 789
	zI = 1
	if kZ != 0 {
		goto gW
	}
	zJ = 0
	a2 = zJ
	a3 = eK
	a4 = zH
	a5 = zJ
	a6 = zI
	goto o
b1:
	KJ = 0
	c = KJ
	d = 782
	e = KJ
	f = KI
	goto a
gU:
	acR = m.Env.PyObject_SetItem(m, kX, zC, zD)
	a = m.M
	zE = acR
	goto gV
gW:
	acW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zK
	acX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = acX
	acY = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[241])))
	zL = Fn11635(m, acZ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zL
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zM = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < zM {
		eL = zL
		goto gX
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = zN
	if zN != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
gY:
	ac0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = ac0
gX:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	if eL == cw {
		by = cw
		bz = zK
		bA = cw
		pv = zH
		bB = cw
		pw = zI
		goto T
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac1 = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	ac2 = m.G11
	ac3 = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[289])))
	if ac1 != ac2 {
		goto gZ
	}
	ac4 = m.Env.PyDict_SetItem(m, k1, zO, eL)
	a = m.M
	zP = ac4
g0:
	zQ = 0
	r = 1
	if zQ <= zP {
		goto g1
	}
	I = 789
	J = zQ
	K = r
	goto g
gZ:
	ac5 = m.Env.PyObject_SetItem(m, k1, zO, eL)
	a = m.M
	zP = ac5
	goto g0
g1:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zR = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < zR {
		goto b3
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = zS
	if zS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
b3:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k3
	cx = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[290])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[75])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[291])))
	k4 = Fn11636(m, cx+856240, k3, ac6, k3, ac7, ac8, ac9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k4
	if k4 == 0 {
		zT = 0
		c = zT
		d = 798
		e = zT
		f = r
		goto a
	}
	ada = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(adc)+64)) = k5
	zU = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < zU {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = zU + 1
g2:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	add = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	ade = m.G11
	adf = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[293])))
	zW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if add != ade {
		goto g3
	}
	adg = m.Env.PyDict_SetItem(m, k6, zV, zW)
	a = m.M
	zX = adg
g4:
	if 0 <= zX {
		goto g5
	}
	zY = 0
	c = zY
	d = 798
	e = zY
	f = r
	goto a
g3:
	adh = m.Env.PyObject_SetItem(m, k6, zV, zW)
	a = m.M
	zX = adh
	goto g4
g5:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zZ = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < zZ {
		goto b4
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = z0
	if z0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
b4:
	z1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z1
	z2 = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[284])))
	adj = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[31])))
	adk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adl = m.G8
	k8 = Fn11634(m, adl, adi, adj, adk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k8
	if k8 == z1 {
		KI = r
		goto b1
	}
	adm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k8)
	a = m.M
	z3 = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[28])))
	ado = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[284])))
	adp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adq = m.Env.PyDict_SetItem(m, adn, ado, adp)
	a = m.M
	if !(0 <= adq) {
		z4 = 0
		c = z4
		d = 782
		e = z4
		f = r
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z5 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < z5 {
		goto b5
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = z6
	if z6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z7 = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < z7 {
		goto b6
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = z8
	if z8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
b6:
	z9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z9
	lb = m.Env.X_PyDict_NewPresized(m, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lb
	if lb == z9 {
		goto f
	}
	Aa = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[83])))
	ads = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[294])))
	adt = m.Env.PyDict_SetItem(m, lb, adr, ads)
	a = m.M
	if adt < 0 {
		goto f
	}
	Ab = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adv = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[106])))
	adw = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[295])))
	adx = m.Env.PyDict_SetItem(m, adu, adv, adw)
	a = m.M
	if adx < 0 {
		goto f
	}
	Ac = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adz = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[108])))
	adA = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[296])))
	adB = m.Env.PyDict_SetItem(m, ady, adz, adA)
	a = m.M
	if adB < 0 {
		goto f
	}
	Ad = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adD = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[110])))
	adE = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[296])))
	adF = m.Env.PyDict_SetItem(m, adC, adD, adE)
	a = m.M
	if adF < 0 {
		goto f
	}
	Ae = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adH = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[112])))
	adI = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[296])))
	adJ = m.Env.PyDict_SetItem(m, adG, adH, adI)
	a = m.M
	if adJ < 0 {
		goto f
	}
	Af = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adL = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[114])))
	adM = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[296])))
	adN = m.Env.PyDict_SetItem(m, adK, adL, adM)
	a = m.M
	if adN < 0 {
		goto f
	}
	Ag = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adP = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[116])))
	adQ = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[297])))
	adR = m.Env.PyDict_SetItem(m, adO, adP, adQ)
	a = m.M
	if adR < 0 {
		goto f
	}
	Ah = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adT = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[118])))
	adU = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[298])))
	adV = m.Env.PyDict_SetItem(m, adS, adT, adU)
	a = m.M
	if adV < 0 {
		goto f
	}
	Ai = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adX = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[84])))
	adY = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[299])))
	adZ = m.Env.PyDict_SetItem(m, adW, adX, adY)
	a = m.M
	if adZ < 0 {
		goto f
	}
	Aj = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad1 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[121])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[300])))
	ad3 = m.Env.PyDict_SetItem(m, ad0, ad1, ad2)
	a = m.M
	if ad3 < 0 {
		goto f
	}
	Ak = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad5 = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[138])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[297])))
	ad7 = m.Env.PyDict_SetItem(m, ad4, ad5, ad6)
	a = m.M
	if ad7 < 0 {
		goto f
	}
	Al = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad9 = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[85])))
	aea = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[301])))
	aeb = m.Env.PyDict_SetItem(m, ad8, ad9, aea)
	a = m.M
	if aeb < 0 {
		goto f
	}
	Am = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aed = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[86])))
	aee = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[58])))
	aef = m.Env.PyDict_SetItem(m, aec, aed, aee)
	a = m.M
	if aef < 0 {
		goto f
	}
	An = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeh = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[152])))
	aei = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[302])))
	aej = m.Env.PyDict_SetItem(m, aeg, aeh, aei)
	a = m.M
	if aej < 0 {
		goto f
	}
	Ao = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ael = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[303])))
	aem = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[304])))
	aen = m.Env.PyDict_SetItem(m, aek, ael, aem)
	a = m.M
	if aen < 0 {
		goto f
	}
	Ap = m.G1
	aeo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aep = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[87])))
	aeq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[59])))
	aer = m.Env.PyDict_SetItem(m, aeo, aep, aeq)
	a = m.M
	if aer < 0 {
		goto f
	}
	Aq = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aet = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[305])))
	aeu = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[306])))
	aev = m.Env.PyDict_SetItem(m, aes, aet, aeu)
	a = m.M
	if aev < 0 {
		goto f
	}
	Ar = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aex = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[307])))
	aey = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[308])))
	aez = m.Env.PyDict_SetItem(m, aew, aex, aey)
	a = m.M
	if 0 <= aez {
		goto g6
	}
	As = 0
	c = As
	d = 820
	e = As
	f = r
	goto a
f:
	KH = 0
	c = KH
	d = 820
	e = KH
	f = r
	goto a
g6:
	At = 0
	Au = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[28])))
	aeB = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[309])))
	aeC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeD = m.Env.PyDict_SetItem(m, aeA, aeB, aeC)
	a = m.M
	if !(At <= aeD) {
		I = 819
		J = At
		K = r
		goto g
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Av = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < Av {
		goto b7
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = Aw
	if Aw != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
b7:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ld
	cy = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[310])))
	aeF = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[75])))
	aeG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[28])))
	aeH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[311])))
	le = Fn11636(m, cy+856256, ld, aeE, ld, aeF, aeG, aeH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	if le == 0 {
		Ax = 0
		c = Ax
		d = 840
		e = Ax
		f = r
		goto a
	}
	aeI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	Ay = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[28])))
	aeK = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[310])))
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeM = m.Env.PyDict_SetItem(m, aeJ, aeK, aeL)
	a = m.M
	if !(0 <= aeM) {
		Az = 0
		c = Az
		d = 840
		e = Az
		f = r
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AA = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < AA {
		goto b8
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = AB
	if AB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
b8:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lg
	cz = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[312])))
	aeO = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[75])))
	aeP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[28])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[313])))
	lh = Fn11636(m, cz+856272, lg, aeN, lg, aeO, aeP, aeQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lh
	if lh == 0 {
		AC = 0
		c = AC
		d = 863
		e = AC
		f = r
		goto a
	}
	aeR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	aeS = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	li = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(AD)+64)) = li
	AE = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < AE {
		AF = AD
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = AE + 1
	aeT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AF = aeT
g7:
	AG = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[28])))
	aeV = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[312])))
	aeW = m.Env.PyDict_SetItem(m, aeU, aeV, AF)
	a = m.M
	if !(0 <= aeW) {
		AH = 0
		c = AH
		d = 863
		e = AH
		f = r
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AI = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < AI {
		goto b9
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = AJ
	if AJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
b9:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lk
	cA = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[314])))
	aeY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	aeZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[315])))
	ll = Fn11636(m, cA+856288, lk, aeX, lk, aeY, aeZ, ae0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ll
	if ll == 0 {
		AK = 0
		c = AK
		d = 881
		e = AK
		f = r
		goto a
	}
	ae1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ll)
	a = m.M
	AL = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[28])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[314])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae5 = m.Env.PyDict_SetItem(m, ae2, ae3, ae4)
	a = m.M
	if !(0 <= ae5) {
		AM = 0
		c = AM
		d = 881
		e = AM
		f = r
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AN = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < AN {
		goto ca
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = AO
	if AO != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
ca:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eM
	ln = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[31])))
	AP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[316])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[75])))
	AQ = Fn11633(m, eM, ae6, AP, AP, ae7, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AQ
	if AQ == eM {
		goto cb
	}
	cB = m.G1
	AR = 0
	ae8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[317])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[75])))
	afa = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[28])))
	afb = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[318])))
	lo = Fn11636(m, cB+856304, AR, ae8, AR, ae9, afa, afb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lo
	if lo != 0 {
		goto g8
	}
	AS = 0
	c = AS
	d = 902
	e = AS
	f = r
	goto a
cb:
	KG = 0
	c = KG
	d = 901
	e = KG
	f = r
	goto a
g8:
	afc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afd = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	afe = m.G11
	aff = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[211])))
	AU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afd != afe {
		goto g9
	}
	afg = m.Env.PyDict_SetItem(m, lp, AT, AU)
	a = m.M
	AV = afg
ha:
	if 0 <= AV {
		goto hb
	}
	AW = 0
	c = AW
	d = 902
	e = AW
	f = r
	goto a
g9:
	afh = m.Env.PyObject_SetItem(m, lp, AT, AU)
	a = m.M
	AV = afh
	goto ha
hb:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	AX = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < AX {
		goto cc
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = AY
	if AY != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
cc:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lr
	cC = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[319])))
	afj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[75])))
	afk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	afl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[320])))
	ls = Fn11636(m, cC+856320, lr, afi, lr, afj, afk, afl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ls
	if ls == 0 {
		AZ = 0
		c = AZ
		d = 910
		e = AZ
		f = r
		goto a
	}
	afm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ls)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afn = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	afo = m.G11
	afp = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[321])))
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afn != afo {
		goto hc
	}
	afq = m.Env.PyDict_SetItem(m, lt, A0, A1)
	a = m.M
	A2 = afq
hd:
	if 0 <= A2 {
		goto he
	}
	A3 = 0
	c = A3
	d = 910
	e = A3
	f = r
	goto a
hc:
	afr = m.Env.PyObject_SetItem(m, lt, A0, A1)
	a = m.M
	A2 = afr
	goto hd
he:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A4 = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < A4 {
		goto cd
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = A5
	if A5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
cd:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	cD = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[322])))
	aft = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[75])))
	afu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	afv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[323])))
	lw = Fn11636(m, cD+856336, lv, afs, lv, aft, afu, afv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lw
	if lw == 0 {
		A6 = 0
		c = A6
		d = 913
		e = A6
		f = r
		goto a
	}
	afw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lw)
	a = m.M
	afx = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lx = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(afy)+64)) = lx
	A7 = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < A7 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(lx))) = A7 + 1
hf:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afz = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	afA = m.G11
	afB = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[324])))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afz != afA {
		goto hg
	}
	afC = m.Env.PyDict_SetItem(m, ly, A8, A9)
	a = m.M
	Ba = afC
hh:
	if 0 <= Ba {
		goto hi
	}
	Bb = 0
	c = Bb
	d = 913
	e = Bb
	f = r
	goto a
hg:
	afD = m.Env.PyObject_SetItem(m, ly, A8, A9)
	a = m.M
	Ba = afD
	goto hh
hi:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bc = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Bc {
		goto ce
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Bd
	if Bd != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
ce:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lA
	cE = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[325])))
	afF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[75])))
	afG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	afH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[326])))
	lB = Fn11636(m, cE+856352, lA, afE, lA, afF, afG, afH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lB
	if lB == 0 {
		Be = 0
		c = Be
		d = 926
		e = Be
		f = r
		goto a
	}
	afI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	afJ = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lC = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(afK)+64)) = lC
	Bf = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Bf {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = Bf + 1
hj:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afL = *(*int32)(unsafe.Add(a, uint32(lD)+4))
	afM = m.G11
	afN = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[327])))
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afL != afM {
		goto hk
	}
	afO = m.Env.PyDict_SetItem(m, lD, Bg, Bh)
	a = m.M
	Bi = afO
hl:
	if 0 <= Bi {
		goto hm
	}
	Bj = 0
	c = Bj
	d = 926
	e = Bj
	f = r
	goto a
hk:
	afP = m.Env.PyObject_SetItem(m, lD, Bg, Bh)
	a = m.M
	Bi = afP
	goto hl
hm:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bk = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < Bk {
		goto cf
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = Bl
	if Bl != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
cf:
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lF
	cF = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[328])))
	afR = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[75])))
	afS = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[28])))
	afT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[329])))
	lG = Fn11636(m, cF+856368, lF, afQ, lF, afR, afS, afT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lG
	if lG == 0 {
		Bm = 0
		c = Bm
		d = 937
		e = Bm
		f = r
		goto a
	}
	afU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afV = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	afW = m.G11
	afX = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[330])))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afV != afW {
		goto hn
	}
	afY = m.Env.PyDict_SetItem(m, lH, Bn, Bo)
	a = m.M
	Bp = afY
ho:
	if 0 <= Bp {
		goto hp
	}
	Bq = 0
	c = Bq
	d = 937
	e = Bq
	f = r
	goto a
hn:
	afZ = m.Env.PyObject_SetItem(m, lH, Bn, Bo)
	a = m.M
	Bp = afZ
	goto ho
hp:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Br = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < Br {
		goto cg
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = Bs
	if Bs != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
cg:
	Bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Bt
	Bu = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[316])))
	af1 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[31])))
	af2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af3 = m.G8
	lJ = Fn11634(m, af3, af0, af1, af2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lJ
	if lJ == Bt {
		goto cb
	}
	af4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	Bv = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[28])))
	af6 = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[316])))
	af7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af8 = m.Env.PyDict_SetItem(m, af5, af6, af7)
	a = m.M
	if !(0 <= af8) {
		Bw = 0
		c = Bw
		d = 901
		e = Bw
		f = r
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bx = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Bx {
		goto ch
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = By
	if By != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Bz = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Bz {
		goto ci
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = BA
	if BA != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
ci:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eN
	lM = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[31])))
	BB = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[331])))
	aga = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[75])))
	BC = Fn11633(m, eN, af9, BB, BB, aga, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BC
	if BC == eN {
		goto cj
	}
	cG = m.G1
	BD = 0
	agb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[332])))
	agc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[75])))
	agd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[28])))
	age = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[333])))
	lN = Fn11636(m, cG+856384, BD, agb, BD, agc, agd, age)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lN
	if lN != 0 {
		goto hq
	}
	BE = 0
	c = BE
	d = 945
	e = BE
	f = r
	goto a
cj:
	KF = 0
	c = KF
	d = 944
	e = KF
	f = r
	goto a
hq:
	agf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lN)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agg = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	agh = m.G11
	agi = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[211])))
	BG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agg != agh {
		goto hr
	}
	agj = m.Env.PyDict_SetItem(m, lO, BF, BG)
	a = m.M
	BH = agj
hs:
	if 0 <= BH {
		goto ht
	}
	BI = 0
	c = BI
	d = 945
	e = BI
	f = r
	goto a
hr:
	agk = m.Env.PyObject_SetItem(m, lO, BF, BG)
	a = m.M
	BH = agk
	goto hs
ht:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BJ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < BJ {
		goto ck
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = BK
	if BK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
ck:
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lQ
	cH = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[334])))
	agm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[75])))
	agn = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[28])))
	ago = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[335])))
	lR = Fn11636(m, cH+856400, lQ, agl, lQ, agm, agn, ago)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lR
	if lR == 0 {
		BL = 0
		c = BL
		d = 949
		e = BL
		f = r
		goto a
	}
	agp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lR)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agq = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	agr = m.G11
	ags = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[336])))
	BN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agq != agr {
		goto hu
	}
	agt = m.Env.PyDict_SetItem(m, lS, BM, BN)
	a = m.M
	BO = agt
hv:
	if 0 <= BO {
		goto hw
	}
	BP = 0
	c = BP
	d = 949
	e = BP
	f = r
	goto a
hu:
	agu = m.Env.PyObject_SetItem(m, lS, BM, BN)
	a = m.M
	BO = agu
	goto hv
hw:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BQ = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < BQ {
		goto cl
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = BR
	if BR != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
cl:
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lU
	cI = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[337])))
	agw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[75])))
	agx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	agy = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[338])))
	lV = Fn11636(m, cI+856416, lU, agv, lU, agw, agx, agy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lV
	if lV == 0 {
		BS = 0
		c = BS
		d = 954
		e = BS
		f = r
		goto a
	}
	agz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agA = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	agB = m.G11
	agC = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(agC)+uint32(_consts[321])))
	BU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agA != agB {
		goto hx
	}
	agD = m.Env.PyDict_SetItem(m, lW, BT, BU)
	a = m.M
	BV = agD
hy:
	if 0 <= BV {
		goto hz
	}
	BW = 0
	c = BW
	d = 954
	e = BW
	f = r
	goto a
hx:
	agE = m.Env.PyObject_SetItem(m, lW, BT, BU)
	a = m.M
	BV = agE
	goto hy
hz:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BX = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < BX {
		goto cm
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = BY
	if BY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
cm:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lY
	cJ = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[339])))
	agG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[75])))
	agH = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[28])))
	agI = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[340])))
	lZ = Fn11636(m, cJ+856432, lY, agF, lY, agG, agH, agI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lZ
	if lZ == 0 {
		BZ = 0
		c = BZ
		d = 957
		e = BZ
		f = r
		goto a
	}
	agJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lZ)
	a = m.M
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	agL = m.G11
	agM = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[283])))
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agK != agL {
		goto hA
	}
	agN = m.Env.PyDict_SetItem(m, l1, B0, B1)
	a = m.M
	B2 = agN
hB:
	if 0 <= B2 {
		goto hC
	}
	B3 = 0
	c = B3
	d = 957
	e = B3
	f = r
	goto a
hA:
	agO = m.Env.PyObject_SetItem(m, l1, B0, B1)
	a = m.M
	B2 = agO
	goto hB
hC:
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B4 {
		goto cn
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = B5
	if B5 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cn:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	cK = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[341])))
	agQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[75])))
	agR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28])))
	agS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[342])))
	l4 = Fn11636(m, cK+856448, l3, agP, l3, agQ, agR, agS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	if l4 == 0 {
		B6 = 0
		c = B6
		d = 960
		e = B6
		f = r
		goto a
	}
	agT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agU = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	agV = m.G11
	agW = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[330])))
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agU != agV {
		goto hD
	}
	agX = m.Env.PyDict_SetItem(m, l5, B7, B8)
	a = m.M
	B9 = agX
hE:
	if 0 <= B9 {
		goto hF
	}
	Ca = 0
	c = Ca
	d = 960
	e = Ca
	f = r
	goto a
hD:
	agY = m.Env.PyObject_SetItem(m, l5, B7, B8)
	a = m.M
	B9 = agY
	goto hE
hF:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cb = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < Cb {
		goto co
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = Cc
	if Cc != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
co:
	Cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cd
	Ce = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[331])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[31])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag2 = m.G8
	l7 = Fn11634(m, ag2, agZ, ag0, ag1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l7
	if l7 == Cd {
		goto cj
	}
	ag3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l7)
	a = m.M
	Cf = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[28])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[331])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag7 = m.Env.PyDict_SetItem(m, ag4, ag5, ag6)
	a = m.M
	if !(0 <= ag7) {
		Cg = 0
		c = Cg
		d = 944
		e = Cg
		f = r
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ch = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < Ch {
		goto cp
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Ci
	if Ci != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
cp:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Cj = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Cj {
		goto cq
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = Ck
	if Ck != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
cq:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cl
	ag8 = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[47])))
	cL = Fn11624(m, ag9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	mb = 964
	if cL == Cl {
		y = mb
		z = l9
		A = r
		goto c
	}
	aha = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[343])))
	ahb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	Cn = *(*int32)(unsafe.Add(a, uint32(ahb)+72))
	if Cn == 0 {
		goto hG
	}
	ahc = m.T0[Cn].(func(*base.Module, int32, int32) int32)(m, cL, Cm)
	a = m.M
	mc = ahc
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mc
	if mc == 0 {
		aZ = mb
		a0 = l9
		a1 = r
		goto n
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Co = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < Co {
		goto cr
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = Cp
	if Cp != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
cr:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ahe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ahe
	Cq = 1
	Cr = m.Env.PyTuple_FromArray(m, b+64, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cr
	if Cr == bl {
		h = bl
		i = bl
		j = mb
		k = bl
		l = bl
		n = Cq
		goto b
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cs = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < Cs {
		goto cs
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = Ct
	if Ct != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
cs:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eO
	Cu = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Cu {
		Cv = eO
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = Cu + 1
	ahf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cv = ahf
hI:
	Cw = Fn11631(m, Cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cw
	if Cw != 0 {
		goto hJ
	}
	ah = 0
	ai = 964
	goto l
hG:
	ahd = m.Env.PyObject_GetAttr(m, cL, Cm)
	a = m.M
	mc = ahd
	goto hH
n:
	ph = 0
	h = ph
	i = ph
	j = aZ
	k = ph
	l = a0
	n = a1
	goto b
hJ:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cx = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Cx {
		goto ct
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Cy
	if Cy != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
ct:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eP
	ahg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mg = Fn11632(m, ahg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mg
	s = 1
	bm = 964
	if mg == eP {
		dP = eP
		dQ = bm
		dR = s
		goto s
	}
	mh = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cz = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[344])))
	ahi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[75])))
	ahj = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[345])))
	o = Fn11633(m, mg, ahh, Cz, Cz, ahi, ahj)
	a = m.M
	if o == 0 {
		mi = 0
		h = mi
		i = eP
		j = bm
		k = mi
		l = mi
		n = s
		goto b
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ahk == mj {
		eQ = mj
		goto hK
	}
	ahl = m.G1
	ahm = m.Env.PyDict_SetItemString(m, o, ahl+84701, mj)
	a = m.M
	if ahm < 0 {
		aZ = bm
		a0 = o
		a1 = s
		goto n
	}
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eQ = ahn
hK:
	CA = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < CA {
		goto cu
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = CB
	if CB != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cu:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mk
	CC = m.Env.PyList_New(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CC
	if CC == mk {
		aZ = bm
		a0 = o
		a1 = s
		goto n
	}
	aho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ahp = m.G11
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[79])))
	CF = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[346])))
	if aho != ahp {
		goto hL
	}
	ahq = m.Env.PyDict_SetItem(m, o, CF, CE)
	a = m.M
	CG = ahq
hM:
	CH = 0
	if CH <= CG {
		goto hN
	}
	dU = CH
	dV = 970
	dW = o
	dX = s
	goto q
hL:
	ahr = m.Env.PyObject_SetItem(m, o, CF, CE)
	a = m.M
	CG = ahr
	goto hM
hN:
	ahs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aht = m.G11
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[347])))
	CK = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[348])))
	if ahs != aht {
		goto hO
	}
	ahu = m.Env.PyDict_SetItem(m, o, CK, CJ)
	a = m.M
	CL = ahu
hP:
	CM = 0
	if CM <= CL {
		goto hQ
	}
	dU = CM
	dV = 973
	dW = o
	dX = s
	goto q
hO:
	ahv = m.Env.PyObject_SetItem(m, o, CK, CJ)
	a = m.M
	CL = ahv
	goto hP
hQ:
	ahw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ahx = m.G11
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[349])))
	CP = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[350])))
	if ahw != ahx {
		goto hR
	}
	ahy = m.Env.PyDict_SetItem(m, o, CP, CO)
	a = m.M
	CQ = ahy
hS:
	CR = 0
	if CR <= CQ {
		goto hT
	}
	dU = CR
	dV = 976
	dW = o
	dX = s
	goto q
hR:
	ahz = m.Env.PyObject_SetItem(m, o, CP, CO)
	a = m.M
	CQ = ahz
	goto hS
hT:
	cM = m.G1
	CS = 0
	ahA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[351])))
	ahB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[75])))
	ahC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	ahD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[352])))
	ac = Fn11636(m, cM+856464, CS, ahA, CS, ahB, ahC, ahD)
	a = m.M
	if ac == 0 {
		ml = 0
		h = ml
		i = ml
		j = 978
		k = ml
		l = o
		n = s
		goto b
	}
	ahE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ahF = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = mm
	CT = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < CT {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = CT + 1
hU:
	ahG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ahH = m.G11
	ahI = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[211])))
	if ahG != ahH {
		goto hV
	}
	ahJ = m.Env.PyDict_SetItem(m, o, CU, ac)
	a = m.M
	CV = ahJ
hW:
	CW = 0
	if CW <= CV {
		goto hX
	}
	h = 0
	i = CW
	j = 978
	k = ac
	l = o
	n = s
	goto b
hV:
	ahK = m.Env.PyObject_SetItem(m, o, CU, ac)
	a = m.M
	CV = ahK
	goto hW
hX:
	CX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < CX {
		goto cv
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = CY
	if CY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cv:
	cN = m.G1
	CZ = 0
	ahL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[354])))
	ahM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[75])))
	ahN = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[28])))
	ahO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[355])))
	ap = Fn11636(m, cN+856480, CZ, ahL, CZ, ahM, ahN, ahO)
	a = m.M
	if ap == 0 {
		mn = 0
		h = mn
		i = mn
		j = 1030
		k = mn
		l = o
		n = s
		goto b
	}
	ahP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	ahQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ahR = m.G11
	ahS = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[356])))
	if ahQ != ahR {
		goto hY
	}
	ahT = m.Env.PyDict_SetItem(m, o, C0, ap)
	a = m.M
	C1 = ahT
hZ:
	C2 = 0
	if C2 <= C1 {
		goto h0
	}
	h = 0
	i = C2
	j = 1030
	k = ap
	l = o
	n = s
	goto b
hY:
	ahU = m.Env.PyObject_SetItem(m, o, C0, ap)
	a = m.M
	C1 = ahU
	goto hZ
h0:
	C3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < C3 {
		goto cw
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = C4
	if C4 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cw:
	cO = m.G1
	C5 = 0
	ahV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[357])))
	ahW = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[75])))
	ahX = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[28])))
	ahY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[358])))
	aq = Fn11636(m, cO+856496, C5, ahV, C5, ahW, ahX, ahY)
	a = m.M
	if aq == 0 {
		mo = 0
		h = mo
		i = mo
		j = 1041
		k = mo
		l = o
		n = s
		goto b
	}
	ahZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ah0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah1 = m.G11
	ah2 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[247])))
	if ah0 != ah1 {
		goto h1
	}
	ah3 = m.Env.PyDict_SetItem(m, o, C6, aq)
	a = m.M
	C7 = ah3
h2:
	C8 = 0
	if C8 <= C7 {
		goto h3
	}
	h = 0
	i = C8
	j = 1041
	k = aq
	l = o
	n = s
	goto b
h1:
	ah4 = m.Env.PyObject_SetItem(m, o, C6, aq)
	a = m.M
	C7 = ah4
	goto h2
h3:
	C9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < C9 {
		goto cx
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Da
	if Da != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cx:
	cP = m.G1
	Db = 0
	ah5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[359])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[28])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[360])))
	ad = Fn11636(m, cP+856512, Db, ah5, Db, ah6, ah7, ah8)
	a = m.M
	if ad == 0 {
		mp = 0
		h = mp
		i = mp
		j = 1055
		k = mp
		l = o
		n = s
		goto b
	}
	ah9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	aia = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = mq
	Dc = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < Dc {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(mq))) = Dc + 1
h4:
	aib = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aic = m.G11
	aid = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[361])))
	if aib != aic {
		goto h5
	}
	aie = m.Env.PyDict_SetItem(m, o, Dd, ad)
	a = m.M
	De = aie
h6:
	Df = 0
	if Df <= De {
		goto h7
	}
	h = 0
	i = Df
	j = 1055
	k = ad
	l = o
	n = s
	goto b
h5:
	aif = m.Env.PyObject_SetItem(m, o, Dd, ad)
	a = m.M
	De = aif
	goto h6
h7:
	Dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Dg {
		goto cy
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Dh
	if Dh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cy:
	cQ = m.G1
	Di = 0
	aig = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[362])))
	aih = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[75])))
	aii = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28])))
	aij = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[363])))
	ae = Fn11636(m, cQ+856528, Di, aig, Di, aih, aii, aij)
	a = m.M
	if ae == 0 {
		mr = 0
		h = mr
		i = mr
		j = 1071
		k = mr
		l = o
		n = s
		goto b
	}
	aik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ail = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ms
	Dj = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Dj {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = Dj + 1
h8:
	aim = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ain = m.G11
	aio = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[365])))
	if aim != ain {
		goto h9
	}
	aip = m.Env.PyDict_SetItem(m, o, Dk, ae)
	a = m.M
	Dl = aip
ia:
	Dm = 0
	if Dm <= Dl {
		goto ib
	}
	h = 0
	i = Dm
	j = 1071
	k = ae
	l = o
	n = s
	goto b
h9:
	aiq = m.Env.PyObject_SetItem(m, o, Dk, ae)
	a = m.M
	Dl = aiq
	goto ia
ib:
	Dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Dn {
		goto cz
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Do
	if Do != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cz:
	cR = m.G1
	Dp = 0
	air = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[366])))
	ais = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[75])))
	ait = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[28])))
	aiu = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[367])))
	ar = Fn11636(m, cR+856544, Dp, air, Dp, ais, ait, aiu)
	a = m.M
	if ar == 0 {
		mt = 0
		h = mt
		i = mt
		j = 1084
		k = mt
		l = o
		n = s
		goto b
	}
	aiv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	aiw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aix = m.G11
	aiy = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[368])))
	if aiw != aix {
		goto ic
	}
	aiz = m.Env.PyDict_SetItem(m, o, Dq, ar)
	a = m.M
	Dr = aiz
id:
	Ds = 0
	if Ds <= Dr {
		goto ie
	}
	h = 0
	i = Ds
	j = 1084
	k = ar
	l = o
	n = s
	goto b
ic:
	aiA = m.Env.PyObject_SetItem(m, o, Dq, ar)
	a = m.M
	Dr = aiA
	goto id
ie:
	Dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Dt {
		goto cA
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Du
	if Du != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cA:
	cS = m.G1
	Dv = 0
	aiB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[369])))
	aiC = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[75])))
	aiD = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[28])))
	aiE = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[370])))
	af = Fn11636(m, cS+856560, Dv, aiB, Dv, aiC, aiD, aiE)
	a = m.M
	if af == 0 {
		mu = 0
		h = mu
		i = mu
		j = 1089
		k = mu
		l = o
		n = s
		goto b
	}
	aiF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	aiG = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = mv
	Dw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < Dw {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = Dw + 1
ig:
	aiH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aiI = m.G11
	aiJ = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[327])))
	if aiH != aiI {
		goto ih
	}
	aiK = m.Env.PyDict_SetItem(m, o, Dx, af)
	a = m.M
	Dy = aiK
ii:
	Dz = 0
	if Dz <= Dy {
		goto ij
	}
	h = 0
	i = Dz
	j = 1089
	k = af
	l = o
	n = s
	goto b
ih:
	aiL = m.Env.PyObject_SetItem(m, o, Dx, af)
	a = m.M
	Dy = aiL
	goto ii
ij:
	DA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < DA {
		goto cB
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = DB
	if DB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cB:
	cT = m.G1
	DC = 0
	aiM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[371])))
	aiN = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[75])))
	aiO = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	aiP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[372])))
	as = Fn11636(m, cT+856576, DC, aiM, DC, aiN, aiO, aiP)
	a = m.M
	if as == 0 {
		mw = 0
		h = mw
		i = mw
		j = 1124
		k = mw
		l = o
		n = s
		goto b
	}
	aiQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	aiR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aiS = m.G11
	aiT = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[373])))
	if aiR != aiS {
		goto ik
	}
	aiU = m.Env.PyDict_SetItem(m, o, DD, as)
	a = m.M
	DE = aiU
il:
	DF = 0
	if DF <= DE {
		goto im
	}
	h = 0
	i = DF
	j = 1124
	k = as
	l = o
	n = s
	goto b
ik:
	aiV = m.Env.PyObject_SetItem(m, o, DD, as)
	a = m.M
	DE = aiV
	goto il
im:
	DG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < DG {
		goto cC
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = DH
	if DH != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cC:
	cU = m.G1
	DI = 0
	aiW = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[374])))
	aiX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	aiY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[28])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[375])))
	at = Fn11636(m, cU+856592, DI, aiW, DI, aiX, aiY, aiZ)
	a = m.M
	if at == 0 {
		mx = 0
		h = mx
		i = mx
		j = 1134
		k = mx
		l = o
		n = s
		goto b
	}
	ai0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	ai1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai2 = m.G11
	ai3 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[376])))
	if ai1 != ai2 {
		goto in
	}
	ai4 = m.Env.PyDict_SetItem(m, o, DJ, at)
	a = m.M
	DK = ai4
io:
	DL = 0
	if DL <= DK {
		goto ip
	}
	h = 0
	i = DL
	j = 1134
	k = at
	l = o
	n = s
	goto b
in:
	ai5 = m.Env.PyObject_SetItem(m, o, DJ, at)
	a = m.M
	DK = ai5
	goto io
ip:
	DM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < DM {
		goto cD
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = DN
	if DN != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cD:
	cV = m.G1
	DO = 0
	ai6 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[377])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[75])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[28])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[378])))
	au = Fn11636(m, cV+856608, DO, ai6, DO, ai7, ai8, ai9)
	a = m.M
	if au == 0 {
		my = 0
		h = my
		i = my
		j = 1171
		k = my
		l = o
		n = s
		goto b
	}
	aja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	ajb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ajc = m.G11
	ajd = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[379])))
	if ajb != ajc {
		goto iq
	}
	aje = m.Env.PyDict_SetItem(m, o, DP, au)
	a = m.M
	DQ = aje
ir:
	DR = 0
	if DR <= DQ {
		goto is
	}
	h = 0
	i = DR
	j = 1171
	k = au
	l = o
	n = s
	goto b
iq:
	ajf = m.Env.PyObject_SetItem(m, o, DP, au)
	a = m.M
	DQ = ajf
	goto ir
is:
	DS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < DS {
		goto cE
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = DT
	if DT != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cE:
	cW = m.G1
	DU = 0
	ajg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[380])))
	ajh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[75])))
	aji = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28])))
	ajj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[381])))
	av = Fn11636(m, cW+856624, DU, ajg, DU, ajh, aji, ajj)
	a = m.M
	if av == 0 {
		mz = 0
		h = mz
		i = mz
		j = 1223
		k = mz
		l = o
		n = s
		goto b
	}
	ajk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	ajl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ajm = m.G11
	ajn = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[382])))
	if ajl != ajm {
		goto it
	}
	ajo = m.Env.PyDict_SetItem(m, o, DV, av)
	a = m.M
	DW = ajo
iu:
	DX = 0
	if DX <= DW {
		goto iv
	}
	h = 0
	i = DX
	j = 1223
	k = av
	l = o
	n = s
	goto b
it:
	ajp = m.Env.PyObject_SetItem(m, o, DV, av)
	a = m.M
	DW = ajp
	goto iu
iv:
	DY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < DY {
		goto cF
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = DZ
	if DZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cF:
	cX = m.G1
	D0 = 0
	ajq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[383])))
	ajr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[75])))
	ajs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[28])))
	ajt = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[384])))
	ag = Fn11636(m, cX+856640, D0, ajq, D0, ajr, ajs, ajt)
	a = m.M
	if ag == 0 {
		mA = 0
		h = mA
		i = mA
		j = 1239
		k = mA
		l = o
		n = s
		goto b
	}
	aju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ajv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajw = m.Env.PyList_Append(m, ajv, ag)
	a = m.M
	ajx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ajy = m.G11
	ajz = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[330])))
	if ajx != ajy {
		goto iw
	}
	ajA = m.Env.PyDict_SetItem(m, o, D1, ag)
	a = m.M
	D2 = ajA
ix:
	D3 = 0
	if D3 <= D2 {
		goto iy
	}
	h = 0
	i = D3
	j = 1239
	k = ag
	l = o
	n = s
	goto b
iw:
	ajB = m.Env.PyObject_SetItem(m, o, D1, ag)
	a = m.M
	D2 = ajB
	goto ix
iy:
	D4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < D4 {
		goto cG
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = D5
	if D5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cG:
	cY = m.G1
	D6 = 0
	ajC = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[385])))
	ajD = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[75])))
	ajE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[28])))
	ajF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[386])))
	aw = Fn11636(m, cY+856656, D6, ajC, D6, ajD, ajE, ajF)
	a = m.M
	if aw == 0 {
		mB = 0
		h = mB
		i = mB
		j = 1246
		k = mB
		l = o
		n = s
		goto b
	}
	ajG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	ajH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ajI = m.G11
	ajJ = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(ajJ)+uint32(_consts[387])))
	if ajH != ajI {
		goto iz
	}
	ajK = m.Env.PyDict_SetItem(m, o, D7, aw)
	a = m.M
	D8 = ajK
iA:
	D9 = 0
	if D9 <= D8 {
		goto iB
	}
	h = 0
	i = D9
	j = 1246
	k = aw
	l = o
	n = s
	goto b
iz:
	ajL = m.Env.PyObject_SetItem(m, o, D7, aw)
	a = m.M
	D8 = ajL
	goto iA
iB:
	Ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ea {
		goto cH
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Eb
	if Eb != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cH:
	cZ = m.G1
	Ec = 0
	ajM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[388])))
	ajN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[75])))
	ajO = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[28])))
	ajP = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[389])))
	T = Fn11636(m, cZ+856672, Ec, ajM, Ec, ajN, ajO, ajP)
	a = m.M
	if T == 0 {
		mC = 0
		h = mC
		i = mC
		j = 1251
		k = mC
		l = o
		n = s
		goto b
	}
	ajQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eR = 0
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[390])))
	Ed = m.Env.PyObject_CallObject(m, ajS, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = Ed
	if Ed == eR {
		pg = eR
		goto N
	}
	ajT = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[48])))
	ax = Fn11624(m, ajU)
	a = m.M
	if ax == 0 {
		pg = eR
		goto N
	}
	ajV = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[391])))
	ajW = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(ajW)+72))
	if Ef == 0 {
		goto iC
	}
	ajX = m.T0[Ef].(func(*base.Module, int32, int32) int32)(m, ax, Ee)
	a = m.M
	mD = ajX
iD:
	if mD != 0 {
		goto iE
	}
	h = 0
	i = ax
	j = 1251
	k = T
	l = o
	n = s
	goto b
N:
	h = 0
	i = pg
	j = 1251
	k = T
	l = o
	n = s
	goto b
iC:
	ajY = m.Env.PyObject_GetAttr(m, ax, Ee)
	a = m.M
	mD = ajY
	goto iD
iE:
	Eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Eg {
		goto cI
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Eh
	if Eh != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cI:
	ajZ = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(ajZ)+8)) = mD
	aj0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = aj0 + 6508
	aj1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj2 = m.G11
	aj3 = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[324])))
	if aj1 != aj2 {
		goto iF
	}
	aj4 = m.Env.PyDict_SetItem(m, o, Ei, T)
	a = m.M
	Ej = aj4
iG:
	Ek = 0
	if Ej < Ek {
		pg = Ek
		goto N
	}
	El = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < El {
		goto cJ
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Em
	if Em != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cJ:
	c0 = m.G1
	En = 0
	aj6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[392])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[75])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[393])))
	ay = Fn11636(m, c0+856688, En, aj6, En, aj7, aj8, aj9)
	a = m.M
	if ay != 0 {
		goto iH
	}
	mE = 0
	h = mE
	i = mE
	j = 1316
	k = mE
	l = o
	n = s
	goto b
iF:
	aj5 = m.Env.PyObject_SetItem(m, o, Ei, T)
	a = m.M
	Ej = aj5
	goto iG
iH:
	aka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	akb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	akc = m.G11
	akd = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[321])))
	if akb != akc {
		goto iI
	}
	ake = m.Env.PyDict_SetItem(m, o, Eo, ay)
	a = m.M
	Ep = ake
iJ:
	Eq = 0
	if Eq <= Ep {
		goto iK
	}
	h = 0
	i = Eq
	j = 1316
	k = ay
	l = o
	n = s
	goto b
iI:
	akf = m.Env.PyObject_SetItem(m, o, Eo, ay)
	a = m.M
	Ep = akf
	goto iJ
iK:
	Er = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Er {
		goto cK
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Es
	if Es != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cK:
	akg = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aki = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[344])))
	akj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = Fn11634(m, akh, aki, akj, o)
	a = m.M
	if az == 0 {
		KO = bm
		KP = o
		KQ = s
		goto bn
	}
	akk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	akl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11639(m, akl, az)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Et = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Et {
		goto cL
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Eu
	if Eu != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
cL:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mG
	Ev = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[28])))
	akn = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[344])))
	ako = m.Env.PyDict_SetItem(m, akm, akn, az)
	a = m.M
	if !(mG <= ako) {
		h = 0
		i = mG
		j = bm
		k = az
		l = o
		n = s
		goto b
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ew {
		goto cM
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Ex
	if Ex != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cM:
	Ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Ey {
		goto cN
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Ez
	if Ez != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cN:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EA = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < EA {
		goto cO
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = EB
	if EB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cO:
	EC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = EC
	mI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ED = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < ED {
		goto cP
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = EE
	if EE != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	akp = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(akp)+uint32(_consts[47])))
	c1 = Fn11624(m, akq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	if c1 == 0 {
		ah = EC
		ai = 1325
		goto l
	}
	akr = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[343])))
	aks = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	EG = *(*int32)(unsafe.Add(a, uint32(aks)+72))
	if EG == 0 {
		goto iL
	}
	akt = m.T0[EG].(func(*base.Module, int32, int32) int32)(m, c1, EF)
	a = m.M
	mJ = akt
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mJ
	if mJ != 0 {
		goto iN
	}
	y = 1325
	z = 0
	A = 1
	goto c
iL:
	aku = m.Env.PyObject_GetAttr(m, c1, EF)
	a = m.M
	mJ = aku
	goto iM
iN:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EH = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < EH {
		goto cQ
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = EI
	if EI != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
cQ:
	EJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EJ
	akv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = akv
	EK = 1
	EL = m.Env.PyTuple_FromArray(m, b+64, EK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EL
	if EL == 0 {
		K2 = EJ
		K3 = 1325
		K4 = EK
		goto e4
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EM = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < EM {
		goto cR
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = EN
	if EN != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
cR:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	EO = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < EO {
		EP = eS
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = EO + 1
	akw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EP = akw
iO:
	eT = 1
	eU = 1325
	U = Fn11631(m, EP)
	a = m.M
	if U == 0 {
		KD = eU
		KE = eT
		goto cS
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EQ = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < EQ {
		goto cT
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = ER
	if ER != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
cT:
	ES = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ES
	mN = Fn11632(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mN
	if mN == ES {
		fB = U
		fC = eU
		fD = eT
		goto v
	}
	ET = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[394])))
	akx = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[75])))
	EV = 0
	w = Fn11633(m, mN, U, EU, EU, akx, EV)
	a = m.M
	if w == EV {
		fB = U
		fC = eU
		fD = eT
		goto v
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == mO {
		eV = mO
		goto iP
	}
	EW = 0
	aky = m.G1
	akz = m.Env.PyDict_SetItemString(m, w, aky+84701, mO)
	a = m.M
	if akz < EW {
		C = EW
		D = eU
		E = eT
		goto d
	}
	akA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eV = akA
iP:
	EX = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < EX {
		goto cU
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = EY
	if EY != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cU:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mP
	EZ = m.Env.PyList_New(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EZ
	if EZ != 0 {
		goto iQ
	}
	a2 = mP
	a3 = U
	a4 = 1325
	a5 = w
	a6 = 1
	goto o
cS:
	y = KD
	z = 0
	A = KE
	goto c
d:
	h = 0
	i = C
	j = D
	k = w
	l = U
	n = E
	goto b
iQ:
	eW = 0
	c2 = m.G1
	akB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[395])))
	akC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[75])))
	akD = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[28])))
	akE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[396])))
	mQ = Fn11636(m, c2+856704, eW, akB, eW, akC, akD, akE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mQ
	t = 1
	E0 = 1326
	if mQ == eW {
		C = eW
		D = E0
		E = t
		goto d
	}
	akF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mQ)
	a = m.M
	akG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	akH = m.G11
	akI = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(akI)+uint32(_consts[211])))
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if akG != akH {
		goto iR
	}
	akJ = m.Env.PyDict_SetItem(m, w, E1, E2)
	a = m.M
	E3 = akJ
iS:
	E4 = 0
	if E3 < E4 {
		C = E4
		D = E0
		E = t
		goto d
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E5 = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < E5 {
		goto cV
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = E6
	if E6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
cV:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c3
	mS = 1336
	c4 = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[397])))
	akM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[75])))
	akN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
	akO = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[398])))
	bn = Fn11636(m, c4+856720, c3, akL, c3, akM, akN, akO)
	a = m.M
	if bn == c3 {
		C = c3
		D = mS
		E = t
		goto d
	}
	akP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	E7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E7
	akQ = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[241])))
	E8 = Fn11635(m, akR, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < E9 {
		eX = E8
		goto iT
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Fa
	if Fa != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
iU:
	akS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eX = akS
iT:
	if eX == 0 {
		C = E7
		D = mS
		E = t
		goto d
	}
	akT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	akU = m.G11
	akV = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[399])))
	if akT != akU {
		goto iV
	}
	akW = m.Env.PyDict_SetItem(m, w, Fb, eX)
	a = m.M
	Fc = akW
iW:
	Fd = 0
	if Fc < Fd {
		C = Fd
		D = mS
		E = t
		goto d
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fe = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < Fe {
		goto cW
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = Ff
	if Ff != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
cW:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c5
	mU = 1340
	c6 = m.G1
	akY = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[400])))
	akZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[75])))
	ak0 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[28])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[401])))
	bo = Fn11636(m, c6+856736, c5, akY, c5, akZ, ak0, ak1)
	a = m.M
	if bo == c5 {
		C = c5
		D = mU
		E = t
		goto d
	}
	ak2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	Fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fg
	ak3 = m.G1
	ak4 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[241])))
	Fh = Fn11635(m, ak4, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fh
	Fi = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Fi {
		eY = Fh
		goto iX
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Fj
	if Fj != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
iY:
	ak5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eY = ak5
iX:
	if eY == 0 {
		C = Fg
		D = mU
		E = t
		goto d
	}
	ak6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak7 = m.G11
	ak8 = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[402])))
	if ak6 != ak7 {
		goto iZ
	}
	ak9 = m.Env.PyDict_SetItem(m, w, Fk, eY)
	a = m.M
	Fl = ak9
i0:
	Fm = 0
	if Fl < Fm {
		C = Fm
		D = mU
		E = t
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < Fn {
		goto cX
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = Fo
	if Fo != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
cX:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	mW = 1344
	c8 = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[403])))
	alc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[75])))
	ald = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[28])))
	ale = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[404])))
	bp = Fn11636(m, c8+856752, c7, alb, c7, alc, ald, ale)
	a = m.M
	if bp == c7 {
		C = c7
		D = mW
		E = t
		goto d
	}
	alf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	Fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fp
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[241])))
	Fq = Fn11635(m, alh, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fq
	Fr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Fr {
		eZ = Fq
		goto i1
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Fs
	if Fs != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
i2:
	ali = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eZ = ali
i1:
	if eZ == 0 {
		C = Fp
		D = mW
		E = t
		goto d
	}
	alj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	alk = m.G11
	all = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[405])))
	if alj != alk {
		goto i3
	}
	alm = m.Env.PyDict_SetItem(m, w, Ft, eZ)
	a = m.M
	Fu = alm
i4:
	Fv = 0
	if Fu < Fv {
		C = Fv
		D = mW
		E = t
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fw = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < Fw {
		goto cY
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = Fx
	if Fx != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
cY:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	da = m.G1
	alo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[406])))
	alp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[75])))
	alq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
	alr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[407])))
	mY = Fn11636(m, da+856768, c9, alo, c9, alp, alq, alr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mY
	Fy = 1348
	if mY == c9 {
		C = c9
		D = Fy
		E = t
		goto d
	}
	als = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mY)
	a = m.M
	alt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	alu = m.G11
	alv = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[408])))
	FA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if alt != alu {
		goto i5
	}
	alw = m.Env.PyDict_SetItem(m, w, Fz, FA)
	a = m.M
	FB = alw
i6:
	FC = 0
	if FB < FC {
		C = FC
		D = Fy
		E = t
		goto d
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FD = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < FD {
		goto cZ
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = FE
	if FE != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
cZ:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	dc = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[409])))
	alz = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	alA = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[28])))
	alB = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[410])))
	m0 = Fn11636(m, dc+856784, db, aly, db, alz, alA, alB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m0
	FF = 1351
	if m0 == db {
		C = db
		D = FF
		E = t
		goto d
	}
	alC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m0)
	a = m.M
	alD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	alE = m.G11
	alF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[336])))
	FH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if alD != alE {
		goto i7
	}
	alG = m.Env.PyDict_SetItem(m, w, FG, FH)
	a = m.M
	FI = alG
i8:
	FJ = 0
	if FI < FJ {
		C = FJ
		D = FF
		E = t
		goto d
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FK = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < FK {
		goto c0
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = FL
	if FL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
c0:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	de = m.G1
	alI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[411])))
	alJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[75])))
	alK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[28])))
	alL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[412])))
	m2 = Fn11636(m, de+856800, dd, alI, dd, alJ, alK, alL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m2
	FM = 1370
	if m2 == dd {
		C = dd
		D = FM
		E = t
		goto d
	}
	alM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m2)
	a = m.M
	alN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	alP = m.Env.PyList_Append(m, alN, alO)
	a = m.M
	alQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	alR = m.G11
	alS = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[330])))
	FO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if alQ != alR {
		goto i9
	}
	alT = m.Env.PyDict_SetItem(m, w, FN, FO)
	a = m.M
	FP = alT
ja:
	FQ = 0
	if FP < FQ {
		C = FQ
		D = FM
		E = t
		goto d
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FR = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < FR {
		goto c1
	}
	FS = FR + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = FS
	if FS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
c1:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m4
	alV = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	alX = *(*int32)(unsafe.Add(a, uint32(alV)+uint32(_consts[394])))
	m5 = Fn11634(m, alW, alX, U, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m5
	FT = 1325
	if m5 == m4 {
		C = m4
		D = FT
		E = t
		goto d
	}
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m5)
	a = m.M
	alZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11639(m, alZ, al0)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FU = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < FU {
		goto c2
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = FV
	if FV != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
c2:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m7
	FW = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[28])))
	al2 = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[394])))
	al3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al4 = m.Env.PyDict_SetItem(m, al1, al2, al3)
	a = m.M
	if al4 < m7 {
		C = m7
		D = FT
		E = t
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FX = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < FX {
		goto c3
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = FY
	if FY != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	FZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < FZ {
		goto c4
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = F0
	if F0 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
c4:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F1 = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < F1 {
		goto c5
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = F2
	if F2 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	F3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < F3 {
		goto c6
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = F4
	if F4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c6:
	e0 = m.G1
	al5 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[31])))
	F5 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[70])))
	al6 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[75])))
	al7 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[413])))
	g = Fn11633(m, 0, al5, F5, F5, al6, al7)
	a = m.M
	if g != 0 {
		goto jb
	}
	F6 = 0
	c = F6
	d = 1417
	e = F6
	f = t
	goto a
iR:
	akK = m.Env.PyObject_SetItem(m, w, E1, E2)
	a = m.M
	E3 = akK
	goto iS
iV:
	akX = m.Env.PyObject_SetItem(m, w, Fb, eX)
	a = m.M
	Fc = akX
	goto iW
iZ:
	ala = m.Env.PyObject_SetItem(m, w, Fk, eY)
	a = m.M
	Fl = ala
	goto i0
i3:
	aln = m.Env.PyObject_SetItem(m, w, Ft, eZ)
	a = m.M
	Fu = aln
	goto i4
i5:
	alx = m.Env.PyObject_SetItem(m, w, Fz, FA)
	a = m.M
	FB = alx
	goto i6
i7:
	alH = m.Env.PyObject_SetItem(m, w, FG, FH)
	a = m.M
	FI = alH
	goto i8
i9:
	alU = m.Env.PyObject_SetItem(m, w, FN, FO)
	a = m.M
	FP = alU
	goto ja
jb:
	al8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al9 = m.G11
	ama = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[414])))
	if al8 != al9 {
		goto jc
	}
	amb = m.G5
	amc = m.Env.PyDict_SetItem(m, g, F7, amb)
	a = m.M
	F8 = amc
jd:
	F9 = 0
	if F9 <= F8 {
		goto je
	}
	W = F9
	X = 1444
	Y = t
i:
	KC = 0
	h = KC
	i = W
	j = X
	k = KC
	l = g
	n = Y
	goto b
jc:
	amd = m.G5
	ame = m.Env.PyObject_SetItem(m, g, F7, amd)
	a = m.M
	F8 = ame
	goto jd
je:
	amf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	amg = m.G11
	amh = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[415])))
	if amf != amg {
		goto jf
	}
	ami = m.G5
	amj = m.Env.PyDict_SetItem(m, g, Ga, ami)
	a = m.M
	Gb = amj
jg:
	Gc = 0
	if Gc <= Gb {
		goto jh
	}
	W = Gc
	X = 1445
	Y = t
	goto i
jf:
	amk = m.G5
	aml = m.Env.PyObject_SetItem(m, g, Ga, amk)
	a = m.M
	Gb = aml
	goto jg
jh:
	amm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	amn = m.G11
	amo = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[416])))
	if amm != amn {
		goto ji
	}
	amp = m.G10
	amq = m.Env.PyDict_SetItem(m, g, Gd, amp)
	a = m.M
	Ge = amq
jj:
	Gf = 0
	if Gf <= Ge {
		goto jk
	}
	W = Gf
	X = 1446
	Y = t
	goto i
ji:
	amr = m.G10
	ams = m.Env.PyObject_SetItem(m, g, Gd, amr)
	a = m.M
	Ge = ams
	goto jj
jk:
	df = m.G1
	na = 0
	amt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[417])))
	amu = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[75])))
	amv = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[28])))
	amw = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[418])))
	nb = Fn11636(m, df+856816, na, amt, na, amu, amv, amw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nb
	e1 = 1448
	if nb == na {
		aZ = e1
		a0 = g
		a1 = t
		goto n
	}
	amx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nb)
	a = m.M
	amy = m.G1
	e2 = 0
	amz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	amA = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[390])))
	Gg = m.Env.PyObject_CallObject(m, amA, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(amz)+56)) = Gg
	if Gg == e2 {
		W = e2
		X = e1
		Y = t
		goto i
	}
	amB = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[63])))
	Gh = Fn11624(m, amC)
	a = m.M
	if Gh == 0 {
		Kx = e2
		Ky = e1
		Kz = g
		KA = t
		goto c7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	amD = *(*int32)(unsafe.Add(a, uint32(e3)+56))
	*(*int32)(unsafe.Add(a, uint32(amD)+8)) = Gh
	amE = m.G2
	*(*int32)(unsafe.Add(a, uint32(e3)+72)) = amE + 6509
	amF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	amG = m.G11
	amH = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[211])))
	if amF != amG {
		goto jl
	}
	amI = m.Env.PyDict_SetItem(m, g, Gi, e3)
	a = m.M
	Gj = amI
jm:
	if Gj < 0 {
		aZ = e1
		a0 = g
		a1 = t
		goto n
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gk = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < Gk {
		goto c8
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = Gl
	if Gl != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
c8:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e4
	dg = m.G1
	amK = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[419])))
	amL = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[75])))
	amM = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[28])))
	amN = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[420])))
	nd = Fn11636(m, dg+856832, e4, amK, e4, amL, amM, amN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nd
	if nd == e4 {
		goto c9
	}
	amO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nd)
	a = m.M
	amP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	amQ = m.G11
	amR = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[421])))
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if amP != amQ {
		goto jn
	}
	amS = m.Env.PyDict_SetItem(m, g, Gm, Gn)
	a = m.M
	Go = amS
jo:
	if Go < 0 {
		goto c9
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gp = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Gp {
		goto da
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Gq
	if Gq != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
da:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e5
	dh = m.G1
	amU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[422])))
	amV = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[75])))
	amW = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[28])))
	amX = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[423])))
	nf = Fn11636(m, dh+856848, e5, amU, e5, amV, amW, amX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nf
	if nf == e5 {
		goto db
	}
	amY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nf)
	a = m.M
	amZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am0 = m.G11
	am1 = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(am1)+uint32(_consts[424])))
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if amZ != am0 {
		goto jp
	}
	am2 = m.Env.PyDict_SetItem(m, g, Gr, Gs)
	a = m.M
	Gt = am2
jq:
	if Gt < 0 {
		goto db
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gu = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Gu {
		goto dc
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Gv
	if Gv != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
dc:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e6
	di = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[425])))
	am5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[75])))
	am6 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[28])))
	am7 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[426])))
	nh = Fn11636(m, di+856864, e6, am4, e6, am5, am6, am7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nh
	if nh == e6 {
		goto dd
	}
	am8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nh)
	a = m.M
	am9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ana = m.G11
	anb = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[247])))
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am9 != ana {
		goto jr
	}
	anc = m.Env.PyDict_SetItem(m, g, Gw, Gx)
	a = m.M
	Gy = anc
js:
	if Gy < 0 {
		goto dd
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gz = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Gz {
		goto de
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = GA
	if GA != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
de:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	dj = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[427])))
	anf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[75])))
	ang = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[28])))
	anh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[428])))
	nj = Fn11636(m, dj+856880, e7, ane, e7, anf, ang, anh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nj
	if nj == e7 {
		goto df
	}
	ani = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nj)
	a = m.M
	anj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ank = m.G11
	anl = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(anl)+uint32(_consts[429])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if anj != ank {
		goto jt
	}
	anm = m.Env.PyDict_SetItem(m, g, GB, GC)
	a = m.M
	GD = anm
ju:
	if GD < 0 {
		goto df
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GE = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < GE {
		goto dg
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = GF
	if GF != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
dg:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	dk = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[430])))
	anp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[75])))
	anq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[28])))
	anr = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[431])))
	nl = Fn11636(m, dk+856896, e8, ano, e8, anp, anq, anr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nl
	if nl == e8 {
		goto dh
	}
	ans = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nl)
	a = m.M
	ant = *(*int32)(unsafe.Add(a, uint32(g)+4))
	anu = m.G11
	anv = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[432])))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ant != anu {
		goto jv
	}
	anw = m.Env.PyDict_SetItem(m, g, GG, GH)
	a = m.M
	GI = anw
jw:
	if GI < 0 {
		goto dh
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GJ = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < GJ {
		goto di
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = GK
	if GK != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
di:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e9
	dl = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[433])))
	anA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[75])))
	anB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[28])))
	anC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[434])))
	nn = Fn11636(m, dl+856912, e9, anz, e9, anA, anB, anC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nn
	if nn == e9 {
		goto dj
	}
	anD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nn)
	a = m.M
	anE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	anF = m.G11
	anG = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[435])))
	GM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if anE != anF {
		goto jx
	}
	anH = m.Env.PyDict_SetItem(m, g, GL, GM)
	a = m.M
	GN = anH
jy:
	if GN < 0 {
		goto dj
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GO = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < GO {
		goto dk
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = GP
	if GP != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
dk:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
	dm = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[436])))
	anK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[75])))
	anL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[28])))
	anM = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[437])))
	np = Fn11636(m, dm+856928, fa, anJ, fa, anK, anL, anM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = np
	if np == fa {
		goto dl
	}
	anN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, np)
	a = m.M
	anO = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nq = *(*int32)(unsafe.Add(a, uint32(anO)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(anP)+64)) = nq
	GQ = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < GQ {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(nq))) = GQ + 1
jz:
	anQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	anR = m.G11
	anS = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[438])))
	GS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if anQ != anR {
		goto jA
	}
	anT = m.Env.PyDict_SetItem(m, g, GR, GS)
	a = m.M
	GT = anT
jB:
	if GT < 0 {
		goto dl
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GU = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < GU {
		goto dm
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = GV
	if GV != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
dm:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fb
	dn = m.G1
	anV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[439])))
	anW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[75])))
	anX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	anY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[440])))
	ns = Fn11636(m, dn+856944, fb, anV, fb, anW, anX, anY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ns
	if ns == fb {
		goto dn
	}
	anZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	an0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an1 = m.G11
	an2 = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[441])))
	GX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if an0 != an1 {
		goto jC
	}
	an3 = m.Env.PyDict_SetItem(m, g, GW, GX)
	a = m.M
	GY = an3
jD:
	if GY < 0 {
		goto dn
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GZ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < GZ {
		goto do
	}
	G4 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = G4
	if G4 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
do:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fc
	do = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[442])))
	an6 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[75])))
	an7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[28])))
	an8 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[443])))
	nu = Fn11636(m, do+856960, fc, an5, fc, an6, an7, an8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nu
	if nu == fc {
		goto dp
	}
	an9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nu)
	a = m.M
	aoa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aob = m.G11
	aoc = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[444])))
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aoa != aob {
		goto jE
	}
	aod = m.Env.PyDict_SetItem(m, g, Ha, Hb)
	a = m.M
	Hc = aod
jF:
	if Hc < 0 {
		goto dp
	}
	nv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hd = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Hd {
		goto dq
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = He
	if He != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
dq:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fd
	dp = m.G1
	aof = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[445])))
	aog = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[75])))
	aoh = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	aoi = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[446])))
	nw = Fn11636(m, dp+856976, fd, aof, fd, aog, aoh, aoi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nw
	if nw == fd {
		goto dr
	}
	aoj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nw)
	a = m.M
	aok = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aol = m.G11
	aom = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[447])))
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aok != aol {
		goto jG
	}
	aon = m.Env.PyDict_SetItem(m, g, Hf, Hg)
	a = m.M
	Hh = aon
jH:
	if Hh < 0 {
		goto dr
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hi = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < Hi {
		goto ds
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = Hj
	if Hj != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
ds:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fe
	dq = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[448])))
	aoq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[75])))
	aor = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[28])))
	aos = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[449])))
	ny = Fn11636(m, dq+856992, fe, aop, fe, aoq, aor, aos)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ny
	if ny == fe {
		goto O
	}
	aot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aou = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aou
	aov = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[241])))
	Hk = Fn11635(m, aow, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Hk
	nz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Hl = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < Hl {
		ff = Hk
		goto jI
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = Hm
	if Hm != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
jJ:
	aox = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ff = aox
jI:
	Hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Hn
	if ff == Hn {
		goto O
	}
	aoy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aoz = m.G11
	aoA = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[450])))
	if aoy != aoz {
		goto jK
	}
	aoB = m.Env.PyDict_SetItem(m, g, Ho, ff)
	a = m.M
	Hp = aoB
jL:
	if Hp < 0 {
		goto O
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hq = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < Hq {
		goto dt
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = Hr
	if Hr != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
dt:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nB
	aoD = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[450])))
	Hs = m.Env.PyObject_GetItem(m, g, aoE)
	a = m.M
	if Hs != 0 {
		aA = Hs
		goto jM
	}
	aoF = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aoG = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[450])))
	Ht = Fn11624(m, aoG)
	a = m.M
	if Ht == 0 {
		Kv = nB
		Kw = t
		goto du
	}
	aA = Ht
jM:
	aoH = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[243])))
	aoI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Hv = *(*int32)(unsafe.Add(a, uint32(aoI)+72))
	if Hv == 0 {
		goto jN
	}
	aoJ = m.T0[Hv].(func(*base.Module, int32, int32) int32)(m, aA, Hu)
	a = m.M
	nC = aoJ
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nC
	if nC != 0 {
		goto jP
	}
	a2 = 0
	a3 = g
	a4 = 1699
	a5 = aA
	a6 = 1
	goto o
c7:
	KB = 0
	h = KB
	i = Kx
	j = Ky
	k = KB
	l = Kz
	n = KA
	goto b
jl:
	amJ = m.Env.PyObject_SetItem(m, g, Gi, e3)
	a = m.M
	Gj = amJ
	goto jm
c9:
	pf = 0
	h = pf
	i = pf
	j = 1544
	k = pf
	l = g
	n = t
	goto b
jn:
	amT = m.Env.PyObject_SetItem(m, g, Gm, Gn)
	a = m.M
	Go = amT
	goto jo
db:
	pe = 0
	h = pe
	i = pe
	j = 1547
	k = pe
	l = g
	n = t
	goto b
jp:
	am3 = m.Env.PyObject_SetItem(m, g, Gr, Gs)
	a = m.M
	Gt = am3
	goto jq
dd:
	pd = 0
	h = pd
	i = pd
	j = 1550
	k = pd
	l = g
	n = t
	goto b
jr:
	and = m.Env.PyObject_SetItem(m, g, Gw, Gx)
	a = m.M
	Gy = and
	goto js
df:
	pc = 0
	h = pc
	i = pc
	j = 1564
	k = pc
	l = g
	n = t
	goto b
jt:
	ann = m.Env.PyObject_SetItem(m, g, GB, GC)
	a = m.M
	GD = ann
	goto ju
dh:
	pb = 0
	h = pb
	i = pb
	j = 1642
	k = pb
	l = g
	n = t
	goto b
jv:
	anx = m.Env.PyObject_SetItem(m, g, GG, GH)
	a = m.M
	GI = anx
	goto jw
dj:
	pa = 0
	h = pa
	i = pa
	j = 1646
	k = pa
	l = g
	n = t
	goto b
jx:
	anI = m.Env.PyObject_SetItem(m, g, GL, GM)
	a = m.M
	GN = anI
	goto jy
dl:
	o9 = 0
	h = o9
	i = o9
	j = 1651
	k = o9
	l = g
	n = t
	goto b
jA:
	anU = m.Env.PyObject_SetItem(m, g, GR, GS)
	a = m.M
	GT = anU
	goto jB
dn:
	o8 = 0
	h = o8
	i = o8
	j = 1660
	k = o8
	l = g
	n = t
	goto b
jC:
	an4 = m.Env.PyObject_SetItem(m, g, GW, GX)
	a = m.M
	GY = an4
	goto jD
dp:
	o7 = 0
	h = o7
	i = o7
	j = 1676
	k = o7
	l = g
	n = t
	goto b
jE:
	aoe = m.Env.PyObject_SetItem(m, g, Ha, Hb)
	a = m.M
	Hc = aoe
	goto jF
dr:
	o6 = 0
	h = o6
	i = o6
	j = 1685
	k = o6
	l = g
	n = t
	goto b
jG:
	aoo = m.Env.PyObject_SetItem(m, g, Hf, Hg)
	a = m.M
	Hh = aoo
	goto jH
O:
	o5 = 0
	h = o5
	i = o5
	j = 1694
	k = o5
	l = g
	n = t
	goto b
jK:
	aoC = m.Env.PyObject_SetItem(m, g, Ho, ff)
	a = m.M
	Hp = aoC
	goto jL
du:
	W = Kv
	X = 1699
	Y = Kw
	goto i
jN:
	aoK = m.Env.PyObject_GetAttr(m, aA, Hu)
	a = m.M
	nC = aoK
	goto jO
jP:
	Hw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Hw {
		goto dv
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Hx
	if Hx != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dv:
	nD = 0
	dr = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[448])))
	aoM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[75])))
	aoN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[28])))
	aoO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[451])))
	bq = Fn11636(m, dr+857008, nD, aoL, nD, aoM, aoN, aoO)
	a = m.M
	if bq == 0 {
		W = nD
		X = 1699
		Y = 1
		goto i
	}
	aoP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	aoQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aoQ
	aoR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aoS = Fn11635(m, aoR, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aoS
	aoT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11604(m, aoT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Hy {
		goto dw
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Hz
	if Hz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dw:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HA = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < HA {
		goto dx
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = HB
	if HB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
dx:
	HC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HC
	nF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nF != 0 {
		goto jQ
	}
	bw = HC
	bx = 1699
t:
	a2 = bw
	a3 = g
	a4 = bx
	a5 = 0
	a6 = 1
	goto o
jQ:
	aoU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aoV = m.G11
	aoW = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[450])))
	if aoU != aoV {
		goto jR
	}
	aoX = m.Env.PyDict_SetItem(m, g, HD, nF)
	a = m.M
	HE = aoX
jS:
	HF = 0
	nG = 1
	if HE < HF {
		Kv = HF
		Kw = nG
		goto du
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HG = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < HG {
		goto dy
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = HH
	if HH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
dy:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fg
	ds = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[452])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[28])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[453])))
	nI = Fn11636(m, ds+857024, fg, aoZ, fg, ao0, ao1, ao2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nI
	if nI == fg {
		goto dz
	}
	ao3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nI)
	a = m.M
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nJ = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ao5)+64)) = nJ
	HI = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < HI {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = HI + 1
jT:
	ao6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao7 = m.G11
	ao8 = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[327])))
	HK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao6 != ao7 {
		goto jU
	}
	ao9 = m.Env.PyDict_SetItem(m, g, HJ, HK)
	a = m.M
	HL = ao9
jV:
	if HL < 0 {
		goto dz
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HM = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < HM {
		goto dA
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = HN
	if HN != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
dA:
	HO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HO
	nL = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nL
	if nL == HO {
		goto dB
	}
	apb = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(apb)+uint32(_consts[454])))
	apd = m.G10
	ape = m.Env.PyDict_SetItem(m, nL, apc, apd)
	a = m.M
	if ape < 0 {
		goto dB
	}
	nM = 0
	dt = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[455])))
	apg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
	aph = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[28])))
	api = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[456])))
	nN = Fn11636(m, dt+857040, nM, apf, nM, apg, aph, api)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nN
	if nN != 0 {
		goto jW
	}
	bw = nM
	bx = 1718
	goto t
jR:
	aoY = m.Env.PyObject_SetItem(m, g, HD, nF)
	a = m.M
	HE = aoY
	goto jS
dz:
	o4 = 0
	h = o4
	i = o4
	j = 1712
	k = o4
	l = g
	n = nG
	goto b
jU:
	apa = m.Env.PyObject_SetItem(m, g, HJ, HK)
	a = m.M
	HL = apa
	goto jV
dB:
	o3 = 0
	h = o3
	i = o3
	j = 1718
	k = o3
	l = g
	n = nG
	goto b
jW:
	apj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nN)
	a = m.M
	apk = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nO = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(HP)+64)) = nO
	HQ = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < HQ {
		HR = HP
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(nO))) = HQ + 1
	apl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HR = apl
jX:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(HR)+68)) = nP
	HS = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < HS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = HS + 1
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HT = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < HT {
		goto P
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = HU
	if HU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	apm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apn = m.G11
	apo = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[458])))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if apm != apn {
		goto jY
	}
	app = m.Env.PyDict_SetItem(m, g, HV, HW)
	a = m.M
	HX = app
jZ:
	HY = 0
	if HY <= HX {
		goto j0
	}
	W = HY
	X = 1718
	Y = 1
	goto i
jY:
	apq = m.Env.PyObject_SetItem(m, g, HV, HW)
	a = m.M
	HX = apq
	goto jZ
j0:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HZ = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < HZ {
		goto dC
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = H0
	if H0 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
dC:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	du = m.G1
	apr = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[459])))
	aps = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[75])))
	apt = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[28])))
	apu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[460])))
	nS = Fn11636(m, du+857056, fh, apr, fh, aps, apt, apu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nS
	if nS == 0 {
		bw = fh
		bx = 1829
		goto t
	}
	apv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nS)
	a = m.M
	apw = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nT = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(apx)+64)) = nT
	H1 = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < H1 {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(nT))) = H1 + 1
j1:
	apy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apz = m.G11
	apA = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[462])))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if apy != apz {
		goto j2
	}
	apB = m.Env.PyDict_SetItem(m, g, H2, H3)
	a = m.M
	H4 = apB
j3:
	H5 = 0
	if H5 <= H4 {
		goto j4
	}
	W = H5
	X = 1829
	Y = 1
	goto i
j2:
	apC = m.Env.PyObject_SetItem(m, g, H2, H3)
	a = m.M
	H4 = apC
	goto j3
j4:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H6 = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < H6 {
		goto dD
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = H7
	if H7 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
dD:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	dv = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[463])))
	apE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[75])))
	apF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[28])))
	apG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[464])))
	nV = Fn11636(m, dv+857072, fi, apD, fi, apE, apF, apG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nV
	if nV == 0 {
		bw = fi
		bx = 1871
		goto t
	}
	apH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nV)
	a = m.M
	apI = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nW = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(apJ)+64)) = nW
	H8 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < H8 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(nW))) = H8 + 1
j5:
	apK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apL = m.G11
	apM = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[466])))
	Ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if apK != apL {
		goto j6
	}
	apN = m.Env.PyDict_SetItem(m, g, H9, Ia)
	a = m.M
	Ib = apN
j7:
	Ic = 0
	if Ic <= Ib {
		goto j8
	}
	W = Ic
	X = 1871
	Y = 1
	goto i
j6:
	apO = m.Env.PyObject_SetItem(m, g, H9, Ia)
	a = m.M
	Ib = apO
	goto j7
j8:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Id = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Id {
		goto dE
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = Ie
	if Ie != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
dE:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fj
	dw = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[467])))
	apQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[75])))
	apR = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[28])))
	apS = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[468])))
	nY = Fn11636(m, dw+857088, fj, apP, fj, apQ, apR, apS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nY
	if nY == 0 {
		bw = fj
		bx = 1885
		goto t
	}
	apT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nY)
	a = m.M
	apU = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nZ = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(apV)+64)) = nZ
	If = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < If {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(nZ))) = If + 1
j9:
	apW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apX = m.G11
	apY = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[470])))
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if apW != apX {
		goto ka
	}
	apZ = m.Env.PyDict_SetItem(m, g, Ig, Ih)
	a = m.M
	Ii = apZ
kb:
	Ij = 0
	if Ij <= Ii {
		goto kc
	}
	W = Ij
	X = 1885
	Y = 1
	goto i
ka:
	ap0 = m.Env.PyObject_SetItem(m, g, Ig, Ih)
	a = m.M
	Ii = ap0
	goto kb
kc:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ik = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Ik {
		goto dF
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Il
	if Il != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
dF:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n1
	dx = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[471])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[75])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[28])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[472])))
	n2 = Fn11636(m, dx+857104, 2, ap1, n1, ap2, ap3, ap4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n2
	if n2 == 0 {
		bw = n1
		bx = 1903
		goto t
	}
	ap5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n2)
	a = m.M
	ap6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Im = Fn11638(m, ap6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Im
	R = 1
	In = 1903
	if Im == 0 {
		W = 0
		X = In
		Y = R
		goto i
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Io = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < Io {
		goto dG
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = Ip
	if Ip != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ap7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap8 = m.G11
	ap9 = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(ap9)+uint32(_consts[473])))
	Ir = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap7 != ap8 {
		goto kd
	}
	aqa = m.Env.PyDict_SetItem(m, g, Iq, Ir)
	a = m.M
	Is = aqa
ke:
	if Is < 0 {
		aZ = In
		a0 = g
		a1 = R
		goto n
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	It = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < It {
		goto dH
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Iu
	if Iu != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
dH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	dy = m.G1
	aqc = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[474])))
	aqd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	aqe = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[28])))
	aqf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[475])))
	n5 = Fn11636(m, dy+857120, fk, aqc, fk, aqd, aqe, aqf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n5
	if n5 == fk {
		goto dI
	}
	aqg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n5)
	a = m.M
	aqh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqi = m.G11
	aqj = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[476])))
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aqh != aqi {
		goto kf
	}
	aqk = m.Env.PyDict_SetItem(m, g, Iv, Iw)
	a = m.M
	Ix = aqk
kg:
	if Ix < 0 {
		goto dI
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Iy = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < Iy {
		goto dJ
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Iz
	if Iz != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
dJ:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fl
	dz = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[477])))
	aqn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[75])))
	aqo = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[28])))
	aqp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[478])))
	n7 = Fn11636(m, dz+857136, fl, aqm, fl, aqn, aqo, aqp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n7
	if n7 == fl {
		goto dK
	}
	aqq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n7)
	a = m.M
	aqr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqs = m.G11
	aqt = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[479])))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aqr != aqs {
		goto kh
	}
	aqu = m.Env.PyDict_SetItem(m, g, IA, IB)
	a = m.M
	IC = aqu
ki:
	if IC < 0 {
		goto dK
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ID = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < ID {
		goto dL
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = IE
	if IE != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
dL:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	dA = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[480])))
	aqx = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[75])))
	aqy = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[28])))
	aqz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[481])))
	n9 = Fn11636(m, dA+857152, fm, aqw, fm, aqx, aqy, aqz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n9
	if n9 == fm {
		goto dM
	}
	aqA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n9)
	a = m.M
	aqB = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oa = *(*int32)(unsafe.Add(a, uint32(aqB)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(aqC)+64)) = oa
	IF = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < IF {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(oa))) = IF + 1
kj:
	aqD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqE = m.G11
	aqF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[336])))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aqD != aqE {
		goto kk
	}
	aqG = m.Env.PyDict_SetItem(m, g, IG, IH)
	a = m.M
	II = aqG
kl:
	if II < 0 {
		goto dM
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IJ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < IJ {
		goto dN
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = IK
	if IK != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
dN:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fn
	dB = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[482])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[75])))
	aqK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[28])))
	aqL = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[483])))
	oc = Fn11636(m, dB+857168, fn, aqI, fn, aqJ, aqK, aqL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oc
	if oc == fn {
		goto dO
	}
	aqM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oc)
	a = m.M
	aqN = m.G1
	aqO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	od = *(*int32)(unsafe.Add(a, uint32(aqN)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(aqO)+64)) = od
	IL = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < IL {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = IL + 1
km:
	aqP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqQ = m.G11
	aqR = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(aqR)+uint32(_consts[484])))
	IN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aqP != aqQ {
		goto kn
	}
	aqS = m.Env.PyDict_SetItem(m, g, IM, IN)
	a = m.M
	IO = aqS
ko:
	if IO < 0 {
		goto dO
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IP = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < IP {
		goto dP
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = IQ
	if IQ != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
dP:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	dC = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[485])))
	aqV = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[75])))
	aqW = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[28])))
	aqX = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[486])))
	of = Fn11636(m, dC+857184, fo, aqU, fo, aqV, aqW, aqX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = of
	if of == fo {
		goto dQ
	}
	aqY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, of)
	a = m.M
	aqZ = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	og = *(*int32)(unsafe.Add(a, uint32(aqZ)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(aq0)+64)) = og
	IR = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < IR {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(og))) = IR + 1
kp:
	aq1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq2 = m.G11
	aq3 = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(aq3)+uint32(_consts[488])))
	IT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq1 != aq2 {
		goto kq
	}
	aq4 = m.Env.PyDict_SetItem(m, g, IS, IT)
	a = m.M
	IU = aq4
kr:
	if IU < 0 {
		goto dQ
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IV = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < IV {
		goto dR
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = IW
	if IW != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
dR:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	dD = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[489])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[75])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[490])))
	oi = Fn11636(m, dD+857200, fp, aq6, fp, aq7, aq8, aq9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oi
	if oi == fp {
		goto dS
	}
	ara = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oi)
	a = m.M
	arb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	arc = m.G11
	ard = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[491])))
	IY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arb != arc {
		goto ks
	}
	are = m.Env.PyDict_SetItem(m, g, IX, IY)
	a = m.M
	IZ = are
kt:
	if IZ < 0 {
		goto dS
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I0 = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < I0 {
		goto dT
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = I1
	if I1 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
dT:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	dE = m.G1
	arg = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[492])))
	arh = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[75])))
	ari = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[28])))
	arj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[493])))
	ok = Fn11636(m, dE+857216, fq, arg, fq, arh, ari, arj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ok
	if ok == fq {
		goto dU
	}
	ark = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ok)
	a = m.M
	arl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	arm = m.G11
	arn = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[330])))
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arl != arm {
		goto ku
	}
	aro = m.Env.PyDict_SetItem(m, g, I2, I3)
	a = m.M
	I4 = aro
kv:
	if I4 < 0 {
		goto dU
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I5 = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < I5 {
		goto dV
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = I6
	if I6 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
dV:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	dF = m.G1
	arq = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[494])))
	arr = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[75])))
	ars = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	art = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[495])))
	om = Fn11636(m, dF+857232, fr, arq, fr, arr, ars, art)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = om
	if om == fr {
		goto dW
	}
	aru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, om)
	a = m.M
	arv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	arw = m.G11
	arx = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[496])))
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arv != arw {
		goto kw
	}
	ary = m.Env.PyDict_SetItem(m, g, I7, I8)
	a = m.M
	I9 = ary
kx:
	if I9 < 0 {
		goto dW
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ja = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < Ja {
		goto dX
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = Jb
	if Jb != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
dX:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fs
	dG = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[497])))
	arB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[75])))
	arC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[28])))
	arD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[498])))
	oo = Fn11636(m, dG+857248, fs, arA, fs, arB, arC, arD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oo
	if oo == fs {
		goto dY
	}
	arE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oo)
	a = m.M
	arF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	arG = m.G11
	arH = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[499])))
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arF != arG {
		goto ky
	}
	arI = m.Env.PyDict_SetItem(m, g, Jc, Jd)
	a = m.M
	Je = arI
kz:
	if Je < 0 {
		goto dY
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Jf = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < Jf {
		goto dZ
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = Jg
	if Jg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
dZ:
	Jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Jh
	Ji = m.G1
	arK = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[70])))
	arL = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[31])))
	arM = m.G8
	oq = Fn11634(m, arM, arK, arL, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oq
	if oq == Jh {
		goto d0
	}
	arN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oq)
	a = m.M
	Jj = m.G1
	arO = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[28])))
	arP = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[70])))
	arQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arR = m.Env.PyDict_SetItem(m, arO, arP, arQ)
	a = m.M
	if arR < 0 {
		goto d0
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Jk = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < Jk {
		goto d1
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = Jl
	if Jl != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
d1:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = os
	Jm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Jm {
		goto d2
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Jn
	if Jn != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d2:
	Jo = 2239
	arS = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[70])))
	br = Fn11624(m, arT)
	a = m.M
	if br == 0 {
		dP = os
		dQ = Jo
		dR = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	Jp = 1
	Jq = m.Env.PyTuple_FromArray(m, b+64, Jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Jq
	if Jq != 0 {
		goto kA
	}
	Jr = 0
	h = Jr
	i = os
	j = Jo
	k = Jr
	l = br
	n = Jp
	goto b
kd:
	aqb = m.Env.PyObject_SetItem(m, g, Iq, Ir)
	a = m.M
	Is = aqb
	goto ke
dI:
	o2 = 0
	h = o2
	i = o2
	j = 1918
	k = o2
	l = g
	n = R
	goto b
kf:
	aql = m.Env.PyObject_SetItem(m, g, Iv, Iw)
	a = m.M
	Ix = aql
	goto kg
dK:
	o1 = 0
	h = o1
	i = o1
	j = 1977
	k = o1
	l = g
	n = R
	goto b
kh:
	aqv = m.Env.PyObject_SetItem(m, g, IA, IB)
	a = m.M
	IC = aqv
	goto ki
dM:
	o0 = 0
	h = o0
	i = o0
	j = 2000
	k = o0
	l = g
	n = R
	goto b
kk:
	aqH = m.Env.PyObject_SetItem(m, g, IG, IH)
	a = m.M
	II = aqH
	goto kl
dO:
	oZ = 0
	h = oZ
	i = oZ
	j = 2033
	k = oZ
	l = g
	n = R
	goto b
kn:
	aqT = m.Env.PyObject_SetItem(m, g, IM, IN)
	a = m.M
	IO = aqT
	goto ko
dQ:
	oY = 0
	h = oY
	i = oY
	j = 2066
	k = oY
	l = g
	n = R
	goto b
kq:
	aq5 = m.Env.PyObject_SetItem(m, g, IS, IT)
	a = m.M
	IU = aq5
	goto kr
dS:
	oX = 0
	h = oX
	i = oX
	j = 2110
	k = oX
	l = g
	n = R
	goto b
ks:
	arf = m.Env.PyObject_SetItem(m, g, IX, IY)
	a = m.M
	IZ = arf
	goto kt
dU:
	oW = 0
	h = oW
	i = oW
	j = 2114
	k = oW
	l = g
	n = R
	goto b
ku:
	arp = m.Env.PyObject_SetItem(m, g, I2, I3)
	a = m.M
	I4 = arp
	goto kv
dW:
	oV = 0
	h = oV
	i = oV
	j = 2136
	k = oV
	l = g
	n = R
	goto b
kw:
	arz = m.Env.PyObject_SetItem(m, g, I7, I8)
	a = m.M
	I9 = arz
	goto kx
dY:
	oU = 0
	h = oU
	i = oU
	j = 2232
	k = oU
	l = g
	n = R
	goto b
ky:
	arJ = m.Env.PyObject_SetItem(m, g, Jc, Jd)
	a = m.M
	Je = arJ
	goto kz
d0:
	oT = 0
	h = oT
	i = oT
	j = 1417
	k = oT
	l = g
	n = R
	goto b
kA:
	Js = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Js {
		goto d3
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Jt
	if Jt != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
d3:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ju = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Ju {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Ju + 1
kB:
	Jv = Fn11631(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jv
	if Jv == 0 {
		fE = 0
		fF = aY
		fG = 2239
		goto K
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Jw {
		goto d4
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Jx
	if Jx != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
d4:
	bs = 1
	ot = 2239
	ou = 0
	arU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = Fn11632(m, arU)
	a = m.M
	if V == ou {
		dP = ou
		dQ = ot
		dR = bs
		goto s
	}
	ov = m.G1
	arV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jy = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[71])))
	arW = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[75])))
	arX = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[500])))
	G = Fn11633(m, V, arV, Jy, Jy, arW, arX)
	a = m.M
	if G == 0 {
		Kx = ou
		Ky = ot
		Kz = V
		KA = bs
		goto c7
	}
	arY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arY == ow {
		ft = ow
		goto kC
	}
	Jz = 0
	arZ = m.G1
	ar0 = m.Env.PyDict_SetItemString(m, G, arZ+84701, ow)
	a = m.M
	if ar0 < Jz {
		oS = Jz
		goto Q
	}
	ar1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ft = ar1
kC:
	JA = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < JA {
		goto d5
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = JB
	if JB != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
d5:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[501])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[75])))
	ar4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	ar5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[502])))
	ox = Fn11636(m, dI+857264, dH, ar2, dH, ar3, ar4, ar5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ox
	if ox == dH {
		fA = dH
		goto w
	}
	ar6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ox)
	a = m.M
	ar7 = m.G1
	fu = 0
	ar8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar9 = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[390])))
	JC = m.Env.PyObject_CallObject(m, ar9, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar8)+56)) = JC
	if JC == fu {
		fA = fu
		goto w
	}
	asa = m.G1
	asb = *(*int32)(unsafe.Add(a, uint32(asa)+uint32(_consts[63])))
	oy = Fn11624(m, asb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oy
	if oy == 0 {
		fA = fu
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asc = *(*int32)(unsafe.Add(a, uint32(fv)+56))
	*(*int32)(unsafe.Add(a, uint32(asc)+8)) = oy
	asd = m.G2
	*(*int32)(unsafe.Add(a, uint32(fv)+72)) = asd + 6510
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ase = *(*int32)(unsafe.Add(a, uint32(G)+4))
	asf = m.G11
	asg = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(asg)+uint32(_consts[211])))
	if ase != asf {
		goto kD
	}
	ash = m.Env.PyDict_SetItem(m, G, JD, fv)
	a = m.M
	JE = ash
kE:
	JF = 0
	if JE < JF {
		fA = JF
		goto w
	}
	oz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	JG = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < JG {
		goto d6
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = JH
	if JH != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
d6:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[503])))
	ask = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[75])))
	asl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[28])))
	asm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[504])))
	oA = Fn11636(m, dK+857280, dJ, asj, dJ, ask, asl, asm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oA
	if oA == dJ {
		Ku = dJ
		goto d7
	}
	asn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oA)
	a = m.M
	aso = m.G1
	asp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oB = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(asp)+64)) = oB
	JI = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < JI {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = JI + 1
kF:
	asq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	asr = m.G11
	ass = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[506])))
	JK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if asq != asr {
		goto kG
	}
	ast = m.Env.PyDict_SetItem(m, G, JJ, JK)
	a = m.M
	JL = ast
kH:
	JM = 0
	if JL < JM {
		Ku = JM
		goto d7
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	JN = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < JN {
		goto d8
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = JO
	if JO != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
d8:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[507])))
	asw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[75])))
	asx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[28])))
	asy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[508])))
	oD = Fn11636(m, dM+857296, dL, asv, dL, asw, asx, asy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oD
	if oD == dL {
		Kt = dL
		goto d9
	}
	asz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oD)
	a = m.M
	asA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	asB = m.G11
	asC = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[509])))
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if asA != asB {
		goto kI
	}
	asD = m.Env.PyDict_SetItem(m, G, JP, JQ)
	a = m.M
	JR = asD
kJ:
	JS = 0
	if JR < JS {
		Kt = JS
		goto d9
	}
	oE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	JT = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < JT {
		goto ea
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = JU
	if JU != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
ea:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oF
	asF = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[71])))
	asH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oG = Fn11634(m, V, asG, asH, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oG
	if oG == oF {
		oS = oF
		goto Q
	}
	asI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oG)
	a = m.M
	JV = 0
	JW = m.G1
	asJ = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[28])))
	asK = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[71])))
	asL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asM = m.Env.PyDict_SetItem(m, asJ, asK, asL)
	a = m.M
	if asM < JV {
		oS = JV
		goto Q
	}
	oH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	JX = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < JX {
		goto eb
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = JY
	if JY != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	JZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < JZ {
		goto ec
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = J0
	if J0 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ec:
	J1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < J1 {
		goto ed
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = J2
	if J2 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ed:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J3 = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < J3 {
		goto ee
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = J4
	if J4 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
ee:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fw
	dN = m.G1
	asN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[510])))
	asO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	asP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28])))
	asQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[511])))
	oJ = Fn11636(m, dN+857312, fw, asN, fw, asO, asP, asQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oJ
	if oJ != 0 {
		goto kK
	}
	ah = fw
	ai = 2369
	goto l
Q:
	h = 0
	i = oS
	j = ot
	k = G
	l = V
	n = bs
	goto b
w:
	h = 0
	i = fA
	j = 2242
	k = G
	l = V
	n = bs
	goto b
kD:
	asi = m.Env.PyObject_SetItem(m, G, JD, fv)
	a = m.M
	JE = asi
	goto kE
d7:
	h = 0
	i = Ku
	j = 2248
	k = G
	l = V
	n = bs
	goto b
kG:
	asu = m.Env.PyObject_SetItem(m, G, JJ, JK)
	a = m.M
	JL = asu
	goto kH
d9:
	h = 0
	i = Kt
	j = 2328
	k = G
	l = V
	n = bs
	goto b
kI:
	asE = m.Env.PyObject_SetItem(m, G, JP, JQ)
	a = m.M
	JR = asE
	goto kJ
kK:
	asR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oJ)
	a = m.M
	asS = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oK = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(J5)+64)) = oK
	J6 = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < J6 {
		J7 = J5
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(oK))) = J6 + 1
	asT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J7 = asT
kL:
	J8 = 0
	J9 = m.G1
	asU = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[28])))
	asV = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[510])))
	asW = m.Env.PyDict_SetItem(m, asU, asV, J7)
	a = m.M
	if !(J8 <= asW) {
		y = 2369
		z = J8
		A = 1
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ka = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < Ka {
		goto ef
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = Kb
	if Kb != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
ef:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fx
	fy = m.G1
	asX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = asX
	asY = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = asY
	bt = 1
	asZ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[513])))
	as0 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[514])))
	fz = Fn11622(m, asZ, b+64, 2, as0, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fz
	dO = 2439
	if fz == fx {
		y = dO
		z = fx
		A = bt
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fz
	Kc = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[512])))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[73])))
	bu = Fn11629(m, fz, Ke)
	a = m.M
	if bu == 0 {
		aZ = dO
		a0 = fx
		a1 = bt
		goto n
	}
	as1 = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[28])))
	as3 = m.Env.PyDict_SetItem(m, as2, Ke, bu)
	a = m.M
	if !(0 <= as3) {
		oM = 0
		h = oM
		i = oM
		j = dO
		k = oM
		l = bu
		n = bt
		goto b
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Kf {
		goto eg
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Kg
	if Kg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
eg:
	as4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = Fn11629(m, as4, Kd)
	a = m.M
	if bv == 0 {
		KD = dO
		KE = bt
		goto cS
	}
	as5 = m.G1
	as6 = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[28])))
	as7 = m.Env.PyDict_SetItem(m, as6, Kd, bv)
	a = m.M
	if !(0 <= as7) {
		oN = 0
		h = oN
		i = oN
		j = dO
		k = oN
		l = bv
		n = bt
		goto b
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Kh {
		goto eh
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ki
	if Ki != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
eh:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kj = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < Kj {
		goto ei
	}
	Kk = Kj + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = Kk
	if Kk != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
ei:
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kl
	oP = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oP
	if oP == 0 {
		Km = 1
		Kn = 0
		a2 = Kl
		a3 = Kn
		a4 = Km
		a5 = Kn
		a6 = Km
		goto o
	}
	Ko = 0
	Kp = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[28])))
	as9 = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[515])))
	ata = m.Env.PyDict_SetItem(m, as8, as9, oP)
	a = m.M
	if !(Ko <= ata) {
		Kq = 1
		oQ = 0
		h = oQ
		i = oQ
		j = Kq
		k = oQ
		l = Ko
		n = Kq
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kr = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < Kr {
		goto k
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = Ks
	if Ks != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
	goto k
en:
	atl = m.Env.PyErr_Occurred(m)
	a = m.M
	if atl != 0 {
		goto k
	}
	atm = m.G1
	atn = m.G3
	ato = *(*int32)(unsafe.Add(a, uint32(atn)))
	m.Env.PyErr_SetString(m, ato, atm+59824)
	a = m.M
	goto k
ep:
	LC = 0
	goto eq
}
