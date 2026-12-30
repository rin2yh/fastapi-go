//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p11"
	"unsafe"
)

func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, iT, b, di, iU, iV, iW, eL, dj, iX, F, iY, iZ, eM, eN, eO int32
	var eP, dk, dl, dm, eQ, dn, bJ, i0, do, eR, eS, cd, ce, cf, cg, ch int32
	var ci, cj, ck, eT, eU, i1, i2, i3, bK, dp, cl, i4, i5, i6, i7, i8 int32
	var cm, eV, i9, eW, x, ja, eX, jb, jc, by, eY, eZ, bL, e0, cn, dq int32
	var e1, jd, e2, je, dr, e3, e4, jf, e5, e6, e7, e8, jg, co, e9, jh int32
	var ji, fa, jj, ds, jk, H, fb, fc, jl, fd, fe, jm, ff, cp, jn, fg int32
	var fh, jo, bM, dt, jp, u, fi, fj, fk, fl, du, jq, jr, js, fm, jt int32
	var ju, jv, jw, jx, fn, fo, dv, cq, cr, fp, fq, dw, fr, fs, dx, jy int32
	var dy, ft, bz, bN, fu, fv, bh, fw, cs, fx, jz, dz, jA, jB, bi, fy int32
	var V, fz, jC, dA, fA, fB, bO, jD, fC, fD, jE, dB, jF, jG, jH, fE int32
	var jI, bj, dC, jJ, jK, fF, jL, dD, jM, jN, jO, fG, jP, bk, fH, jQ int32
	var jR, E, dE, D, fI, fJ, r, bP, fK, dF, bQ, dG, dH, dI, W, X int32
	var dJ, dK, dL, dM, dN, bA, bB, bC, bD, bl, bm, bn, ax, ay, az, aA int32
	var jS, jT, y, jU, ct, jV, bo, dO, fL, jW, fM, dP, fN, jX, jY, jZ int32
	var j0, cu, dQ, fO, j1, j2, cv, j3, bR, dR, j4, cw, j5, j6, j7, j8 int32
	var j9, fP, ka, fQ, z, kb, kc, kd, ke, kf, dS, dT, dU, dV, fR, fS int32
	var fT, fU, fV, fW, kg, dW, dX, dY, fX, fY, fZ, f0, dZ, w, f1, kh int32
	var ki, kj, bS, kk, kl, km, G, f2, bT, f3, kn, bU, ko, f4, aB, f5 int32
	var f6, cx, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, cy, d0 int32
	var kB, bV, f7, kC, kD, kE, kF, bW, bX, bY, bZ, f8, f9, ga, gb, cz int32
	var cA, cB, cC, gc, gd, d1, kG, cD, kH, kI, kJ, kK, kL, ge, kM, gf int32
	var A, kN, kO, kP, kQ, cE, bE, Y, gg, gh, gi, kR, kS, kT, gj, gk int32
	var d2, gl, kU, gm, d3, kV, cF, kW, bp, d4, gn, kX, gp, d5, kY, kZ int32
	var k0, k1, gq, gr, gs, gt, k2, gu, B, k3, k4, bF, d6, gv, k5, k6 int32
	var k7, gw, gx, k8, k9, la, lb, lc, ld, le, b0, d7, lf, lg, lh, li int32
	var lj, d8, d9, ea, eb, gy, gz, lk, ll, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, ec, gA, gB, b1, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, lm, ln, gC, lo, aP, lp, bG, bH, b2, cS int32
	var lq, lr, ls, lt, lu, cT, gD, lv, gE, C, lw, gF, gG, gH, gI, gJ int32
	var gK, ed, gL, gM, gN, b3, gO, ee, gP, gQ, gR, gS, gT, lx, ly, lz int32
	var lA, lB, gU, gV, gW, gX, lC, lD, lE, gY, gZ, g0, lF, g1, lG, g2 int32
	var lH, g3, lI, bq, lJ, cU, cV, g4, lK, br, ef, g5, g6, lL, g7, g8 int32
	var eg, eh, lM, lN, lO, lP, lQ, cW, lR, ei, ej, lS, I, g9, ha, lT int32
	var ek, lU, J, hb, hc, lV, el, lW, K, hd, he, lX, em, lY, L, hf int32
	var hg, lZ, l4, cX, l5, bs, en, hh, l6, hi, eo, l7, l8, l9, ma, mb int32
	var ep, hj, hk, mc, md, hl, hm, me, hn, mf, ho, mg, aQ, mh, hp, mi int32
	var bt, bu, bv, bw, eq, hq, hr, cY, cZ, c0, c1, hs, b4, er, ht, hu int32
	var hv, hw, hx, c2, hy, hz, hA, hB, mj, hC, hD, es, hE, mk, c3, ml int32
	var hF, hG, hH, mm, hI, hJ, et, hK, eu, ev, ew, hL, hM, ex, hN, hO int32
	var ey, hP, hQ, mn, mo, hR, hS, mp, ez, hT, mq, eA, hU, c4, hV, eB int32
	var hW, eC, c5, hX, mr, eD, hY, c6, c7, hZ, h0, eE, h1, c8, ms, eF int32
	var eG, mt, b5, mu, mv, h2, h3, b6, h4, h5, eH, h6, mw, c9, mx, h7 int32
	var h8, h9, ia, my, b7, mz, mA, ib, ic, b8, mB, s, mC, Z, da, mD int32
	var bI, mE, mF, id, ie, mG, aa, mH, mI, ig, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, ih, ii, ij, bx, ik, mR, mS, mT, mU, il, im, mV, in, v int32
	var mW, mX, io, mY, mZ, ip, m0, m1, iq, ir int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var ni, is, it, iu, iv, iw, ix, iy, nj, nk, nl, nm, nn, no, iz, iA int64
	var iB, iC, np, nq, nr, ns, nt, nu, b9, ca, c, d, e, f, g, h int64
	var i, ab, aR, ac, db, iD, ad, aS, iE, ae, aT, N, af, dc, aU, dd int64
	var iF, ag, aV, iG, ah, aW, O, aX, ai, aY, aj, aZ, P, a0, ak, a1 int64
	var al, a2, Q, a3, nv, nw, cb, cc, j, k, l, n, o, p, q, am int64
	var a4, an, de, iH, ao, a5, iI, ap, a6, R, aq, df, a7, dg, iJ, ar int64
	var a8, iK, as, a9, S, ba, at, bb, au, bc, T, bd, av, be, aw, bf int64
	var U, bg, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, iL, nU, nV, nW, nX, nY, nZ int64
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of int64
	var og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov int64
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, iM, iN, iO int64
	var iP, oJ, eI, oK, iQ, iR, dh, oL, oM, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, eJ, eK, iS, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int64
	var o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm int64
	var pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int64
	var pD int64
	_, _, _ = j4, kG, lf
	t = 0
	iT = m.G0
	b = iT - 640
	m.G0 = b
	di = m.G1
	m2 = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = m2
	iU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 639
	if iU != 2 {
		goto aj
	}
	eL = di + 509376
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+112, dj, eL)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iX != 1 {
		goto al
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 640
	return
aj:
	iV = m.G1
	iW = Fn272(m, iV+509372, b+384)
	a = m.M
	eL = iW
	goto ak
al:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iY = m.Env.PyCallable_Check(m, F)
	a = m.M
	if iY != 0 {
		goto am
	}
	Fn1115(m, b+112, F)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iZ != 0 {
		goto an
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eP = 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eQ = 2
	dn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(dn) < uint32(eQ) {
		goto ao
	}
	bJ = dn + -2
ap:
	switch bJ {
	default:
		cd = bJ
		ce = 4
		cf = eP
		cg = dk
		ch = dl
		ci = dm
		cj = bJ
		ck = bJ
	case 1:
		goto aq
	case 2:
		goto ar
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto v
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i1 != 2 {
		goto as
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = m.Env.PyUnicode_FromStringAndSize(m, i2+206177, int32(8))
	a = m.M
	if bK == 0 {
		goto at
	}
	dp = m.Env.PyObject_GetAttr(m, i3, bK)
	a = m.M
	if dp != 0 {
		goto w
	}
	cl = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cl == 0 {
		goto au
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[2])))
	if i6 == 2 {
		goto av
	}
	Fn187(m, b+639)
	a = m.M
av:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[3])))
	if i5 == i8 {
		goto aw
	}
	cm = b + 120
	eV = 0
	i9 = m.G0
	eW = 48
	x = i9 - eW
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = cl
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(eV)
	ja = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(ja)
	Fn3039(m, x+36, x+47)
	a = m.M
	nb = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(cm)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(cm))) = ne
	m.G0 = x + eW
	nf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ni
w:
	fd = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fd {
		goto x
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fe
	if fe != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
x:
	if dp != 0 {
		goto ax
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iy
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ix
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iw
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iy
f:
	Fn499(m, b+24)
	a = m.M
	goto a
aq:
	cd = dk
	ce = dl
	cf = eP
	cg = eM
	ch = eN
	ci = eO
	cj = dm
	ck = 0
	goto k
an:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	na = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = na
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
am:
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= do {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = do + 1
ay:
	cd = do
	ce = t
	cf = t
	cg = t
	ch = t
	ci = t
	cj = F
	ck = 2
	goto k
ao:
	bJ = eQ
	goto ap
ar:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cd = dk
	ce = dl
	cf = i0
	cg = eM
	ch = eN
	ci = eO
	cj = dm
	ck = dn
	goto k
l:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+392))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+396))
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto az
	}
	fi = m.Env.Malloc(m, int32(50))
	a = m.M
	if fi == 0 {
		goto aA
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	fk = 50
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	fl = m.Env.Malloc(m, fk)
	a = m.M
	if fl == fj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 50
	du = m.G1
	nk = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = nk
	jq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 639
	if jq != 2 {
		goto aC
	}
	fm = du + 509408
aD:
	Fn1049(m, b+112, dj, fm)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jt != 1 {
		goto aE
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = no
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ju == 0 {
		goto aF
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, jv)
	a = m.M
aF:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if jw == 0 {
		goto aG
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, jx)
	a = m.M
aG:
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto y
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fo
	if fo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if bM != 0 {
		goto m
	}
	goto f
aw:
	Fn193(m, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ds = m.G1
	jk = m.G0
	H = jk - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(H))) = ds + 461977
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ds + 495508
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 639
	fb = m.G2
	iu = 32
	fc = 8
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = base.I64_extend_i32_u(fb+28)<<(uint(iu)%64) | base.I64_extend_i32_u(H+fc)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_u(fb+fc)<<(uint(iu)%64) | base.I64_extend_i32_u(H)
	jl = m.G1
	Fn217(m, jl+3518, H+16, ds+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn194(m, 4, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn189(m, b+336)
	a = m.M
	goto w
at:
	jj = m.G1
	Fn167(m, jj+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(eX) {
		goto aI
	}
	by = eX
	eY = b + 28
aJ:
	if by != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = 4294967296
	goto l
aI:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = jb
	eY = jc
	goto aJ
aK:
	eZ = by * 12
	bL = m.Env.Malloc(m, eZ)
	a = m.M
	if bL == 0 {
		goto aH
	}
	e0 = m.G2
	is = 32
	cn = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	dq = eY + cn*24
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(e0+288)<<(uint(is)%64) | base.I64_extend_i32_u(dq+12)
	e1 = m.G1
	jd = Fn306(m, b+112, e1+518148, e1+3861, b+336)
	a = m.M
	if jd != 0 {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if e2 == 0 {
		goto aM
	}
	je = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	dr = je
	e3 = e2 << 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(e0+289)<<(uint(is)%64) | base.I64_extend_i32_u(b+520)
	e4 = m.G1
	jf = Fn306(m, b+112, e4+518148, e4+481, b+336)
	a = m.M
	if jf != 0 {
		goto z
	}
	e5 = e3 + -16
	if e5 != 0 {
		dr = dr + 16
		e3 = e5
		goto aN
	}
aM:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e6
	it = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = it
	e7 = bL + cn*12
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(e7))) = it
	e8 = cn + 1
	if e8 != by {
		cn = e8
		goto aL
	}
	jg = m.G1
	Fn420(m, b+384|4, bL, by, jg+206056, 3)
	a = m.M
	co = bL
	e9 = by
aO:
	jh = *(*int32)(unsafe.Add(a, uint32(co)))
	if jh == 0 {
		goto aP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(co+4)))
	m.Env.Free(m, ji)
	a = m.M
aP:
	fa = e9 + -1
	if fa != 0 {
		co = co + 12
		e9 = fa
		goto aO
	}
	m.Env.Free(m, bL)
	a = m.M
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dp
	jm = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(jm+290)<<32 | base.I64_extend_i32_u(b+520)
	ff = m.G1
	Fn214(m, b+592, ff+32302, b+112)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+520))
	jn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[6])))
	if 0 < jn {
		goto aQ
	}
	Fn224(m, cp)
	a = m.M
n:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = nj
	jo = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = jo
	goto l
aQ:
	fg = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto n
aR:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = po
	bx = Fn289(m, 4, 32)
	a = m.M
	pp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(bx))) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = s
	Fn1693(m, b+296, l1)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ik != -3 {
		goto aS
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1424(m, b+520)
	a = m.M
	Fn499(m, bx)
	a = m.M
	m.Env.Free(m, bx)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mR == 0 {
		goto aT
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, mS)
	a = m.M
aT:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mT == 0 {
		goto aU
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, mU)
	a = m.M
aU:
	il = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < il {
		goto A
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = im
	if im != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bM == 0 {
		goto a
	}
	m.Env.Free(m, dt)
	a = m.M
	goto a
m:
	m.Env.Free(m, dt)
	a = m.M
	goto f
B:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mN == 0 {
		goto aV
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, mO)
	a = m.M
aV:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mP == 0 {
		goto aW
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, mQ)
	a = m.M
aW:
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		goto C
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if bM == 0 {
		goto f
	}
	goto m
D:
	if fC == 0 {
		goto aX
	}
	m.Env.Free(m, bO)
	a = m.M
aX:
	if c4 == 1 {
		eC = c4
		goto E
	}
	if eA == 1 {
		eC = c4
		goto E
	}
	eC = 2
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+336))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if mr != 0 {
		goto aY
	}
	eD = 0
	if c5 != 0 {
		goto aZ
	}
	c6 = eD
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if h0 != 0 {
		goto a0
	}
	eE = 0
	if c7 == eE {
		goto F
	}
	h1 = c7 << 4
	if h1+c7 == -25 {
		goto F
	}
	m.Env.Free(m, hZ-h1+-16)
	a = m.M
	eF = eB
	eG = eE
G:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if mt == 0 {
		goto a1
	}
	b6 = E
g:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if hV == 0 {
		goto a2
	}
	ia = h4
	iS = eJ
a3:
	my = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if my == 0 {
		goto a4
	}
	b8 = D
h:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mB
	oW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o1
	s = Fn289(m, 8, 144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hU
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hW
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = h0
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = eF
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = c7
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = eG
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(dy)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = o6
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = ia
	*(*int64)(unsafe.Add(a, uint32(s)+128)) = iS
	*(*int32)(unsafe.Add(a, uint32(s)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = b8
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(s)+88)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = pb
	mC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+120)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	Z = b + 256
	da = m.G1
	mD = m.G0
	bI = mD - 16
	m.G0 = bI
	pc = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(bI)+4)) = pc
	mE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bI + 15
	if mE != 2 {
		goto a5
	}
	id = da + 509392
a6:
	m.G0 = bI + 16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	mG = m.G0
	aa = mG - 48
	m.G0 = aa
	Fn973(m, aa+8, dj, ie)
	a = m.M
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if mH != 1 {
		goto a7
	}
	pd = *(*int64)(unsafe.Add(a, uint32(aa)+40))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = pg
	mI = 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(mI)
p:
	m.G0 = aa + 48
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if mM != 1 {
		goto aR
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1424(m, b+92)
	a = m.M
	goto B
i:
	if fJ == cu {
		goto a8
	}
	hs = int32(uint32(bO-cu+cs) >> 3)
	b4 = bQ + 12
a9:
	er = *(*int32)(unsafe.Add(a, uint32(b4+-4)))
	ht = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ht {
		goto H
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = hu
	if hu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
H:
	hv = *(*int32)(unsafe.Add(a, uint32(b4)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw + -1
	if hw != 1 {
		goto ba
	}
	Fn1374(m, b4)
	a = m.M
ba:
	hx = hs + -1
	if hx != 0 {
		hs = hx
		b4 = b4 + 8
		goto a9
	}
a8:
	if fC == 0 {
		goto bb
	}
	m.Env.Free(m, bO)
	a = m.M
bb:
	c2 = dQ
	hy = y + 1
bc:
	hz = *(*int32)(unsafe.Add(a, uint32(c2)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA + -1
	if hA != 1 {
		goto bd
	}
	Fn1374(m, c2)
	a = m.M
bd:
	hB = hy + -1
	if hB != 0 {
		c2 = c2 + 4
		hy = hB
		goto bc
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if mj == 0 {
		goto be
	}
	m.Env.Free(m, dQ)
	a = m.M
be:
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hC {
		goto I
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hD
	if hD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if W == 0 {
		goto bf
	}
	es = X
	hE = W
bg:
	mk = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(es)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[6])))
	if 0 < ml {
		goto bh
	}
	Fn224(m, c3)
	a = m.M
q:
	hH = hE + -1
	if hH != 0 {
		es = es + 8
		hE = hH
		goto bg
	}
bf:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if mm == 0 {
		goto bi
	}
	m.Env.Free(m, X)
	a = m.M
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hI {
		goto J
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hJ
	if hJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	et = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if et == 0 {
		goto K
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if hK == 0 {
		goto bj
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+384))
	oJ = *(*int64)(unsafe.Add(a, uint32(eu)))
	ev = eu
	ew = eu + 8
	hL = hK
	eI = (oJ ^ -1) & -9187201950435737472
bk:
	if eI != 0 {
		ey = ev
		hP = ew
		dh = eI
		goto bl
	}
	hM = ev
	ex = ew
bm:
	hN = ex + 8
	hO = hM + -128
	oK = *(*int64)(unsafe.Add(a, uint32(ex)))
	iQ = -9187201950435737472
	iR = oK & iQ
	if iR == iQ {
		hM = hO
		ex = hN
		goto bm
	}
	ey = hO
	hP = hN
	dh = iR ^ -9187201950435737472
bl:
	hQ = ey - base.I32_wrap_i64(base.I64_ctz(dh))<<1&240
	mn = *(*int32)(unsafe.Add(a, uint32(hQ+-16)))
	if mn == 0 {
		goto bn
	}
	mo = *(*int32)(unsafe.Add(a, uint32(hQ+-12)))
	m.Env.Free(m, mo)
	a = m.M
bn:
	hR = hL + -1
	if hR != 0 {
		ev = ey
		ew = hP
		hL = hR
		eI = (dh + -1) & dh
		goto bk
	}
bj:
	hS = et << 4
	if hS+et == -25 {
		goto K
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+384))
	m.Env.Free(m, mp-hS+-16)
	a = m.M
K:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if ez == 0 {
		goto L
	}
	hT = ez << 4
	if hT+ez == -25 {
		goto L
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	m.Env.Free(m, mq-hT+-16)
	a = m.M
L:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oM
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto B
e:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	hq = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hq {
		cY = bt
		cZ = bu
		c0 = bv
		c1 = bw
		goto i
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = hr
	if hr != 0 {
		cY = bt
		cZ = bu
		c0 = bv
		c1 = bw
		goto i
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cY = bt
	cZ = bu
	c0 = bv
	c1 = bw
	goto i
az:
	mi = m.G1
	Fn167(m, mi+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn194(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn194(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	jr = m.G1
	js = Fn272(m, jr+509404, b+384)
	a = m.M
	fm = js
	goto aD
aE:
	dv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 536870911 < uint32(dv) {
		goto M
	}
	cq = dv << 3
	if 2147483645 <= uint32(cq) {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fp = 0
	if cq == fp {
		dw = 4
		fr = fp
		goto bo
	}
	fq = m.Env.Malloc(m, cq)
	a = m.M
	if fq == 0 {
		goto bp
	}
	dw = fq
	fr = dv
bo:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	dx = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cr
	jy = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if dx != jy {
		goto N
	}
	dy = b + 232
	ft = m.G2
	iz = 32
	iA = base.I64_extend_i32_u(ft+8) << (uint(iz) % 64)
	iB = base.I64_extend_i32_u(ft+33) << (uint(iz) % 64)
	iC = iB | base.I64_extend_i32_u(b+520)
	bz = b + 392
	bN = b + 120
	fu = 0
	fv = cr
	bh = fu
	fw = dw
	cs = fu
	fx = 1
bq:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if jz == -1 {
		goto br
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dz
	jA = m.Env.PyDict_Next(m, fv, b+340, b+384, b+112)
	a = m.M
	if jA == dz {
		goto bs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jB + -1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+384))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
bt:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fz + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = V
	Fn1428(m, b+112, b+504, l2, l3)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jC == 0 {
		goto bv
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ns
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
O:
	gH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gH {
		goto P
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gI
	if gI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	gJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gJ {
		goto Q
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gK
	if gK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Q:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+336))
	gL = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < gL {
		goto R
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = gM
	if gM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
R:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bh == 0 {
		goto bw
	}
	b3 = gN + 4
	gO = bh
bx:
	ee = *(*int32)(unsafe.Add(a, uint32(b3+-4)))
	gP = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gP {
		goto S
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = gQ
	if gQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
S:
	gR = *(*int32)(unsafe.Add(a, uint32(b3)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS + -1
	if gS != 1 {
		goto by
	}
	Fn1374(m, b3)
	a = m.M
by:
	gT = gO + -1
	if gT != 0 {
		b3 = b3 + 8
		gO = gT
		goto bx
	}
bw:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if lx == 0 {
		goto bz
	}
	m.Env.Free(m, gN)
	a = m.M
bz:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ly == 0 {
		goto bA
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, lz)
	a = m.M
bA:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lA == 0 {
		goto bB
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, lB)
	a = m.M
bB:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto T
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if bM != 0 {
		goto m
	}
	goto f
M:
	hp = m.G1
	Fn217(m, hp+202154, 35, hp+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn194(m, 4, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ho = m.G1
	mg = m.G0
	aQ = mg - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ho + 50908
	mh = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ)+28)) = uint16(mh)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = ho + 495620
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aQ + 12
	Fn2772(m, aQ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	goto N
U:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bh != l4 {
		ep = fw
		goto V
	}
	cX = b + 80
	l5 = m.G0
	bs = l5 - 16
	m.G0 = bs
	en = 4
	hh = *(*int32)(unsafe.Add(a, uint32(cX)))
	l6 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	hi = hh << 1
	if uint32(en) < uint32(hi) {
		goto bD
	}
	eo = en
bE:
	Fn259(m, bs+en, hh, l6, eo, 4, 8)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if l7 != 1 {
		goto bF
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn257(m, l8, l9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	em = m.G1
	lY = m.G0
	L = lY - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(L))) = em + 475994
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = em + 495508
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 639
	hf = m.G2
	iP = 32
	hg = 8
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(hf+28)<<(uint(iP)%64) | base.I64_extend_i32_u(L+hg)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(hf+hg)<<(uint(iP)%64) | base.I64_extend_i32_u(L)
	lZ = m.G1
	Fn217(m, lZ+3518, L+16, em+516612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	el = m.G1
	lW = m.G0
	K = lW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(K))) = el + 475994
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = el + 495508
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b + 639
	hd = m.G2
	iO = 32
	he = 8
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(hd+28)<<(uint(iO)%64) | base.I64_extend_i32_u(K+he)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(hd+he)<<(uint(iO)%64) | base.I64_extend_i32_u(K)
	lX = m.G1
	Fn217(m, lX+3518, K+16, el+516580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ek = m.G1
	lU = m.G0
	J = lU - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(J))) = ek + 475994
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ek + 495508
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b + 639
	hb = m.G2
	iN = 32
	hc = 8
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(hb+28)<<(uint(iN)%64) | base.I64_extend_i32_u(J+hc)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(hb+hc)<<(uint(iN)%64) | base.I64_extend_i32_u(J)
	lV = m.G1
	Fn217(m, lV+3518, J+16, ek+516596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	ej = m.G1
	lS = m.G0
	I = lS - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(I))) = ej + 461977
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ej + 495508
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + 639
	g9 = m.G2
	iM = 32
	ha = 8
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = base.I64_extend_i32_u(g9+28)<<(uint(iM)%64) | base.I64_extend_i32_u(I+ha)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = base.I64_extend_i32_u(g9+ha)<<(uint(iM)%64) | base.I64_extend_i32_u(I)
	lT = m.G1
	Fn217(m, lT+3518, I+16, ej+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn193(m, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4294967296
	gW = m.Env.PyObject_Str(m, bH)
	a = m.M
	if gW != 0 {
		goto bM
	}
	Fn239(m, bN)
	a = m.M
	oD = *(*int64)(unsafe.Add(a, uint32(bN)+24))
	*(*int64)(unsafe.Add(a, uint32(bz)+24)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = oG
	gX = 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gX
	lC = m.G1
	lD = Fn425(m, bH, b+384, b+592, lC+518148)
	a = m.M
	if lD != 0 {
		goto bJ
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lE
	oH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = oH
	gY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gY {
		goto W
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gZ
	if gZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
W:
	if fx&1 != 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iC
	g0 = m.G1
	lF = Fn306(m, b+56, g0+518148, g0+3524, b+112)
	a = m.M
	if lF != 0 {
		goto bI
	}
	Fn1429(m, b+16, bG+8)
	a = m.M
	oI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iA | base.I64_extend_i32_u(b+384)
	g1 = m.G1
	lG = Fn306(m, b+68, g1+518148, g1+490, b+112)
	a = m.M
	if lG != 0 {
		goto bH
	}
	goto U
bv:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = m.Env.PyObject_Repr(m, bi)
	a = m.M
	if bH != 0 {
		goto bL
	}
	b2 = b + 120
	cS = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cS == 0 {
		goto bP
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[2])))
	if ls == 2 {
		goto bQ
	}
	Fn187(m, b+639)
	a = m.M
bQ:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[3])))
	if lr == lu {
		goto bK
	}
	cT = b + 120
	gD = 0
	lv = m.G0
	gE = 48
	C = lv - gE
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = cS
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(gD)
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(lw)
	Fn3039(m, C+36, C+47)
	a = m.M
	ov = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(cT)+24)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(cT)+16)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(cT))) = oy
	m.G0 = C + gE
bR:
	oz = *(*int64)(unsafe.Add(a, uint32(b2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oC
	gF = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG + -1
	if gG != gF {
		goto O
	}
	Fn1374(m, b+464)
	a = m.M
	goto O
br:
	gC = m.G1
	lo = m.G0
	aP = lo - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gC + 50868
	lp = 1
	*(*uint16)(unsafe.Add(a, uint32(aP)+28)) = uint16(lp)
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = gC + 495604
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aP + 12
	Fn2772(m, aP+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fA = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fA {
		goto X
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = fB
	if fB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
X:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jD = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[9])))
	if fD != 0 {
		dB = fD
		goto bS
	}
	jE = Fn267(m)
	a = m.M
	dB = jE
bS:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(dB)))
	fE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[10])))
	if fE != 0 {
		bj = fE
		goto bT
	}
	jI = Fn268(m)
	a = m.M
	bj = jI
bT:
	dC = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	jK = m.T0[jJ].(func(*base.Module, int32) int32)(m, jH)
	a = m.M
	nt = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nu
	b9 = *(*int64)(unsafe.Add(a, uint32(bj+8)))
	ca = b9 ^ base.I64_extend_i32_u(jK)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	ab = -6364136223846793006
	aR = (ca<<(uint(c)%64) | ca&d<<(uint(e)%64) | (ca&f<<(uint(g)%64) | ca&h<<(uint(i)%64)) | (int64(uint64(b9)>>(uint(i)%64))&h | int64(uint64(b9)>>(uint(g)%64))&f | (int64(uint64(b9)>>(uint(e)%64))&d | int64(uint64(b9)>>(uint(c)%64))))) * ab
	ac = 3278503208170049880
	db = aR<<(uint(c)%64) | aR&d<<(uint(e)%64) | (aR&f<<(uint(g)%64) | aR&h<<(uint(i)%64)) | (int64(uint64(aR)>>(uint(i)%64))&h | int64(uint64(aR)>>(uint(g)%64))&f | (int64(uint64(aR)>>(uint(e)%64))&d | int64(uint64(aR)>>(uint(c)%64)))) ^ ca*ac
	iD = *(*int64)(unsafe.Add(a, uint32(bj)+56))
	ad = db ^ iD
	aS = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * ab
	iE = *(*int64)(unsafe.Add(a, uint32(bj)+32))
	ae = ad*ac ^ (aS<<(uint(c)%64) | aS&d<<(uint(e)%64) | (aS&f<<(uint(g)%64) | aS&h<<(uint(i)%64)) | (int64(uint64(aS)>>(uint(i)%64))&h | int64(uint64(aS)>>(uint(g)%64))&f | (int64(uint64(aS)>>(uint(e)%64))&d | int64(uint64(aS)>>(uint(c)%64))))) ^ iE
	aT = (ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64))))) * ab
	N = aT<<(uint(c)%64) | aT&d<<(uint(e)%64) | (aT&f<<(uint(g)%64) | aT&h<<(uint(i)%64)) | (int64(uint64(aT)>>(uint(i)%64))&h | int64(uint64(aT)>>(uint(g)%64))&f | (int64(uint64(aT)>>(uint(e)%64))&d | int64(uint64(aT)>>(uint(c)%64)))) ^ ae*ac
	af = *(*int64)(unsafe.Add(a, uint32(bj)))
	dc = af ^ -1
	aU = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * dc
	dd = af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_rotl(aU<<(uint(c)%64)|aU&d<<(uint(e)%64)|(aU&f<<(uint(g)%64)|aU&h<<(uint(i)%64))|(int64(uint64(aU)>>(uint(i)%64))&h|int64(uint64(aU)>>(uint(g)%64))&f|(int64(uint64(aU)>>(uint(e)%64))&d|int64(uint64(aU)>>(uint(c)%64))))^N*dd, N)
	iF = *(*int64)(unsafe.Add(a, uint32(bj)+48))
	ag = db ^ iF
	aV = (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))) * ab
	iG = *(*int64)(unsafe.Add(a, uint32(bj)+40))
	ah = ag*ac ^ (aV<<(uint(c)%64) | aV&d<<(uint(e)%64) | (aV&f<<(uint(g)%64) | aV&h<<(uint(i)%64)) | (int64(uint64(aV)>>(uint(i)%64))&h | int64(uint64(aV)>>(uint(g)%64))&f | (int64(uint64(aV)>>(uint(e)%64))&d | int64(uint64(aV)>>(uint(c)%64))))) ^ iG
	aW = (ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) * ab
	O = aW<<(uint(c)%64) | aW&d<<(uint(e)%64) | (aW&f<<(uint(g)%64) | aW&h<<(uint(i)%64)) | (int64(uint64(aW)>>(uint(i)%64))&h | int64(uint64(aW)>>(uint(g)%64))&f | (int64(uint64(aW)>>(uint(e)%64))&d | int64(uint64(aW)>>(uint(c)%64)))) ^ ah*ac
	aX = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * dc
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_rotl(aX<<(uint(c)%64)|aX&d<<(uint(e)%64)|(aX&f<<(uint(g)%64)|aX&h<<(uint(i)%64))|(int64(uint64(aX)>>(uint(i)%64))&h|int64(uint64(aX)>>(uint(g)%64))&f|(int64(uint64(aX)>>(uint(e)%64))&d|int64(uint64(aX)>>(uint(c)%64))))^O*dd, O)
	ai = db ^ iG
	aY = (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) * ab
	aj = iD ^ (ai*ac ^ (aY<<(uint(c)%64) | aY&d<<(uint(e)%64) | (aY&f<<(uint(g)%64) | aY&h<<(uint(i)%64)) | (int64(uint64(aY)>>(uint(i)%64))&h | int64(uint64(aY)>>(uint(g)%64))&f | (int64(uint64(aY)>>(uint(e)%64))&d | int64(uint64(aY)>>(uint(c)%64))))))
	aZ = (aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64))))) * ab
	P = aZ<<(uint(c)%64) | aZ&d<<(uint(e)%64) | (aZ&f<<(uint(g)%64) | aZ&h<<(uint(i)%64)) | (int64(uint64(aZ)>>(uint(i)%64))&h | int64(uint64(aZ)>>(uint(g)%64))&f | (int64(uint64(aZ)>>(uint(e)%64))&d | int64(uint64(aZ)>>(uint(c)%64)))) ^ aj*ac
	a0 = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * dc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_rotl(a0<<(uint(c)%64)|a0&d<<(uint(e)%64)|(a0&f<<(uint(g)%64)|a0&h<<(uint(i)%64))|(int64(uint64(a0)>>(uint(i)%64))&h|int64(uint64(a0)>>(uint(g)%64))&f|(int64(uint64(a0)>>(uint(e)%64))&d|int64(uint64(a0)>>(uint(c)%64))))^P*dd, P)
	ak = db ^ iE
	a1 = (ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64))))) * ab
	al = iF ^ (ak*ac ^ (a1<<(uint(c)%64) | a1&d<<(uint(e)%64) | (a1&f<<(uint(g)%64) | a1&h<<(uint(i)%64)) | (int64(uint64(a1)>>(uint(i)%64))&h | int64(uint64(a1)>>(uint(g)%64))&f | (int64(uint64(a1)>>(uint(e)%64))&d | int64(uint64(a1)>>(uint(c)%64))))))
	a2 = (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64))))) * ab
	Q = a2<<(uint(c)%64) | a2&d<<(uint(e)%64) | (a2&f<<(uint(g)%64) | a2&h<<(uint(i)%64)) | (int64(uint64(a2)>>(uint(i)%64))&h | int64(uint64(a2)>>(uint(g)%64))&f | (int64(uint64(a2)>>(uint(e)%64))&d | int64(uint64(a2)>>(uint(c)%64)))) ^ al*ac
	a3 = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * dc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = base.I64_rotl(a3<<(uint(c)%64)|a3&d<<(uint(e)%64)|(a3&f<<(uint(g)%64)|a3&h<<(uint(i)%64))|(int64(uint64(a3)>>(uint(i)%64))&h|int64(uint64(a3)>>(uint(g)%64))&f|(int64(uint64(a3)>>(uint(e)%64))&d|int64(uint64(a3)>>(uint(c)%64))))^Q*dd, Q)
	fF = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[9])))
	if fF != 0 {
		dD = fF
		goto bU
	}
	jL = Fn267(m)
	a = m.M
	dD = jL
bU:
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(dD)))
	fG = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[10])))
	if fG != 0 {
		bk = fG
		goto bV
	}
	jP = Fn268(m)
	a = m.M
	bk = jP
bV:
	fH = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jN)+12))
	jR = m.T0[jQ].(func(*base.Module, int32) int32)(m, jO)
	a = m.M
	nv = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nw
	cb = *(*int64)(unsafe.Add(a, uint32(bk+8)))
	cc = cb ^ base.I64_extend_i32_u(jR)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	am = -6364136223846793006
	a4 = (cc<<(uint(j)%64) | cc&k<<(uint(l)%64) | (cc&n<<(uint(o)%64) | cc&p<<(uint(q)%64)) | (int64(uint64(cb)>>(uint(q)%64))&p | int64(uint64(cb)>>(uint(o)%64))&n | (int64(uint64(cb)>>(uint(l)%64))&k | int64(uint64(cb)>>(uint(j)%64))))) * am
	an = 3278503208170049880
	de = a4<<(uint(j)%64) | a4&k<<(uint(l)%64) | (a4&n<<(uint(o)%64) | a4&p<<(uint(q)%64)) | (int64(uint64(a4)>>(uint(q)%64))&p | int64(uint64(a4)>>(uint(o)%64))&n | (int64(uint64(a4)>>(uint(l)%64))&k | int64(uint64(a4)>>(uint(j)%64)))) ^ cc*an
	iH = *(*int64)(unsafe.Add(a, uint32(bk)+56))
	ao = de ^ iH
	a5 = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * am
	iI = *(*int64)(unsafe.Add(a, uint32(bk)+32))
	ap = ao*an ^ (a5<<(uint(j)%64) | a5&k<<(uint(l)%64) | (a5&n<<(uint(o)%64) | a5&p<<(uint(q)%64)) | (int64(uint64(a5)>>(uint(q)%64))&p | int64(uint64(a5)>>(uint(o)%64))&n | (int64(uint64(a5)>>(uint(l)%64))&k | int64(uint64(a5)>>(uint(j)%64))))) ^ iI
	a6 = (ap<<(uint(j)%64) | ap&k<<(uint(l)%64) | (ap&n<<(uint(o)%64) | ap&p<<(uint(q)%64)) | (int64(uint64(ap)>>(uint(q)%64))&p | int64(uint64(ap)>>(uint(o)%64))&n | (int64(uint64(ap)>>(uint(l)%64))&k | int64(uint64(ap)>>(uint(j)%64))))) * am
	R = a6<<(uint(j)%64) | a6&k<<(uint(l)%64) | (a6&n<<(uint(o)%64) | a6&p<<(uint(q)%64)) | (int64(uint64(a6)>>(uint(q)%64))&p | int64(uint64(a6)>>(uint(o)%64))&n | (int64(uint64(a6)>>(uint(l)%64))&k | int64(uint64(a6)>>(uint(j)%64)))) ^ ap*an
	aq = *(*int64)(unsafe.Add(a, uint32(bk)))
	df = aq ^ -1
	a7 = (R<<(uint(j)%64) | R&k<<(uint(l)%64) | (R&n<<(uint(o)%64) | R&p<<(uint(q)%64)) | (int64(uint64(R)>>(uint(q)%64))&p | int64(uint64(R)>>(uint(o)%64))&n | (int64(uint64(R)>>(uint(l)%64))&k | int64(uint64(R)>>(uint(j)%64))))) * df
	dg = aq<<(uint(j)%64) | aq&k<<(uint(l)%64) | (aq&n<<(uint(o)%64) | aq&p<<(uint(q)%64)) | (int64(uint64(aq)>>(uint(q)%64))&p | int64(uint64(aq)>>(uint(o)%64))&n | (int64(uint64(aq)>>(uint(l)%64))&k | int64(uint64(aq)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(a7<<(uint(j)%64)|a7&k<<(uint(l)%64)|(a7&n<<(uint(o)%64)|a7&p<<(uint(q)%64))|(int64(uint64(a7)>>(uint(q)%64))&p|int64(uint64(a7)>>(uint(o)%64))&n|(int64(uint64(a7)>>(uint(l)%64))&k|int64(uint64(a7)>>(uint(j)%64))))^R*dg, R)
	iJ = *(*int64)(unsafe.Add(a, uint32(bk)+48))
	ar = de ^ iJ
	a8 = (ar<<(uint(j)%64) | ar&k<<(uint(l)%64) | (ar&n<<(uint(o)%64) | ar&p<<(uint(q)%64)) | (int64(uint64(ar)>>(uint(q)%64))&p | int64(uint64(ar)>>(uint(o)%64))&n | (int64(uint64(ar)>>(uint(l)%64))&k | int64(uint64(ar)>>(uint(j)%64))))) * am
	iK = *(*int64)(unsafe.Add(a, uint32(bk)+40))
	as = ar*an ^ (a8<<(uint(j)%64) | a8&k<<(uint(l)%64) | (a8&n<<(uint(o)%64) | a8&p<<(uint(q)%64)) | (int64(uint64(a8)>>(uint(q)%64))&p | int64(uint64(a8)>>(uint(o)%64))&n | (int64(uint64(a8)>>(uint(l)%64))&k | int64(uint64(a8)>>(uint(j)%64))))) ^ iK
	a9 = (as<<(uint(j)%64) | as&k<<(uint(l)%64) | (as&n<<(uint(o)%64) | as&p<<(uint(q)%64)) | (int64(uint64(as)>>(uint(q)%64))&p | int64(uint64(as)>>(uint(o)%64))&n | (int64(uint64(as)>>(uint(l)%64))&k | int64(uint64(as)>>(uint(j)%64))))) * am
	S = a9<<(uint(j)%64) | a9&k<<(uint(l)%64) | (a9&n<<(uint(o)%64) | a9&p<<(uint(q)%64)) | (int64(uint64(a9)>>(uint(q)%64))&p | int64(uint64(a9)>>(uint(o)%64))&n | (int64(uint64(a9)>>(uint(l)%64))&k | int64(uint64(a9)>>(uint(j)%64)))) ^ as*an
	ba = (S<<(uint(j)%64) | S&k<<(uint(l)%64) | (S&n<<(uint(o)%64) | S&p<<(uint(q)%64)) | (int64(uint64(S)>>(uint(q)%64))&p | int64(uint64(S)>>(uint(o)%64))&n | (int64(uint64(S)>>(uint(l)%64))&k | int64(uint64(S)>>(uint(j)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = base.I64_rotl(ba<<(uint(j)%64)|ba&k<<(uint(l)%64)|(ba&n<<(uint(o)%64)|ba&p<<(uint(q)%64))|(int64(uint64(ba)>>(uint(q)%64))&p|int64(uint64(ba)>>(uint(o)%64))&n|(int64(uint64(ba)>>(uint(l)%64))&k|int64(uint64(ba)>>(uint(j)%64))))^S*dg, S)
	at = de ^ iK
	bb = (at<<(uint(j)%64) | at&k<<(uint(l)%64) | (at&n<<(uint(o)%64) | at&p<<(uint(q)%64)) | (int64(uint64(at)>>(uint(q)%64))&p | int64(uint64(at)>>(uint(o)%64))&n | (int64(uint64(at)>>(uint(l)%64))&k | int64(uint64(at)>>(uint(j)%64))))) * am
	au = iH ^ (at*an ^ (bb<<(uint(j)%64) | bb&k<<(uint(l)%64) | (bb&n<<(uint(o)%64) | bb&p<<(uint(q)%64)) | (int64(uint64(bb)>>(uint(q)%64))&p | int64(uint64(bb)>>(uint(o)%64))&n | (int64(uint64(bb)>>(uint(l)%64))&k | int64(uint64(bb)>>(uint(j)%64))))))
	bc = (au<<(uint(j)%64) | au&k<<(uint(l)%64) | (au&n<<(uint(o)%64) | au&p<<(uint(q)%64)) | (int64(uint64(au)>>(uint(q)%64))&p | int64(uint64(au)>>(uint(o)%64))&n | (int64(uint64(au)>>(uint(l)%64))&k | int64(uint64(au)>>(uint(j)%64))))) * am
	T = bc<<(uint(j)%64) | bc&k<<(uint(l)%64) | (bc&n<<(uint(o)%64) | bc&p<<(uint(q)%64)) | (int64(uint64(bc)>>(uint(q)%64))&p | int64(uint64(bc)>>(uint(o)%64))&n | (int64(uint64(bc)>>(uint(l)%64))&k | int64(uint64(bc)>>(uint(j)%64)))) ^ au*an
	bd = (T<<(uint(j)%64) | T&k<<(uint(l)%64) | (T&n<<(uint(o)%64) | T&p<<(uint(q)%64)) | (int64(uint64(T)>>(uint(q)%64))&p | int64(uint64(T)>>(uint(o)%64))&n | (int64(uint64(T)>>(uint(l)%64))&k | int64(uint64(T)>>(uint(j)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_rotl(bd<<(uint(j)%64)|bd&k<<(uint(l)%64)|(bd&n<<(uint(o)%64)|bd&p<<(uint(q)%64))|(int64(uint64(bd)>>(uint(q)%64))&p|int64(uint64(bd)>>(uint(o)%64))&n|(int64(uint64(bd)>>(uint(l)%64))&k|int64(uint64(bd)>>(uint(j)%64))))^T*dg, T)
	av = de ^ iI
	be = (av<<(uint(j)%64) | av&k<<(uint(l)%64) | (av&n<<(uint(o)%64) | av&p<<(uint(q)%64)) | (int64(uint64(av)>>(uint(q)%64))&p | int64(uint64(av)>>(uint(o)%64))&n | (int64(uint64(av)>>(uint(l)%64))&k | int64(uint64(av)>>(uint(j)%64))))) * am
	aw = iJ ^ (av*an ^ (be<<(uint(j)%64) | be&k<<(uint(l)%64) | (be&n<<(uint(o)%64) | be&p<<(uint(q)%64)) | (int64(uint64(be)>>(uint(q)%64))&p | int64(uint64(be)>>(uint(o)%64))&n | (int64(uint64(be)>>(uint(l)%64))&k | int64(uint64(be)>>(uint(j)%64))))))
	bf = (aw<<(uint(j)%64) | aw&k<<(uint(l)%64) | (aw&n<<(uint(o)%64) | aw&p<<(uint(q)%64)) | (int64(uint64(aw)>>(uint(q)%64))&p | int64(uint64(aw)>>(uint(o)%64))&n | (int64(uint64(aw)>>(uint(l)%64))&k | int64(uint64(aw)>>(uint(j)%64))))) * am
	U = bf<<(uint(j)%64) | bf&k<<(uint(l)%64) | (bf&n<<(uint(o)%64) | bf&p<<(uint(q)%64)) | (int64(uint64(bf)>>(uint(q)%64))&p | int64(uint64(bf)>>(uint(o)%64))&n | (int64(uint64(bf)>>(uint(l)%64))&k | int64(uint64(bf)>>(uint(j)%64)))) ^ aw*an
	bg = (U<<(uint(j)%64) | U&k<<(uint(l)%64) | (U&n<<(uint(o)%64) | U&p<<(uint(q)%64)) | (int64(uint64(U)>>(uint(q)%64))&p | int64(uint64(U)>>(uint(o)%64))&n | (int64(uint64(U)>>(uint(l)%64))&k | int64(uint64(U)>>(uint(j)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = base.I64_rotl(bg<<(uint(j)%64)|bg&k<<(uint(l)%64)|(bg&n<<(uint(o)%64)|bg&p<<(uint(q)%64))|(int64(uint64(bg)>>(uint(q)%64))&p|int64(uint64(bg)>>(uint(o)%64))&n|(int64(uint64(bg)>>(uint(l)%64))&k|int64(uint64(bg)>>(uint(j)%64))))^U*dg, U)
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto bW
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = 17179869184
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == dE {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 17179869184
	if bh != 0 {
		goto bY
	}
	fI = 0
	eA = fI
	hU = bz
	c4 = fI
	hV = dE
	eB = t
	hW = t
	goto D
bW:
	ln = m.G1
	Fn167(m, ln+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	lm = m.G1
	Fn167(m, lm+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fJ = bO + bh<<3
	r = b + 120
	bP = b + 608
	fK = b + 480
	dF = 0
	bQ = bO
	dG = dF
	dH = bz
	dI = dF
	W = dF
	X = 4
	dJ = t
	dK = t
	dL = t
	dM = t
	dN = t
	bA = t
	bB = t
	bC = t
	bD = t
	bl = t
	bm = t
	bn = t
	ax = t
	ay = t
	az = t
	aA = t
bZ:
	jS = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	jT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = jT
	y = *(*int32)(unsafe.Add(a, uint32(b)+456))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if y != jU {
		goto Y
	}
	ct = b + 448
	jV = m.G0
	bo = jV - 16
	m.G0 = bo
	dO = 4
	fL = *(*int32)(unsafe.Add(a, uint32(ct)))
	jW = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	fM = fL << 1
	if uint32(dO) < uint32(fM) {
		goto b0
	}
	dP = dO
b1:
	fN = 4
	Fn259(m, bo+dO, fL, jW, dP, fN, fN)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if jX != 1 {
		goto b2
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn257(m, jY, jZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cu = bQ + 8
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(dQ+y<<2))) = jS
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = y + fO
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn1697(m, b+592, j1, fO)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if j2 != -1 {
		goto b3
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+596)))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bR = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(y))
	a = m.M
	if bR == 0 {
		goto b4
	}
	dR = m.Env.PyDict_SetItem(m, D, j3, bR)
	a = m.M
	j4 = base.B2i32(-1 < dR)
	if -1 < dR {
		dS = dJ
		dT = dK
		dU = dL
		dV = dM
		goto b5
	}
	cw = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cw == 0 {
		goto b6
	}
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[2])))
	if j7 == 2 {
		goto b7
	}
	Fn187(m, b+639)
	a = m.M
b7:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[3])))
	if j6 == j9 {
		goto b8
	}
	fP = 0
	ka = m.G0
	fQ = 48
	z = ka - fQ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = cw
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(fP)
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(kb)
	Fn3039(m, z+36, z+47)
	a = m.M
	nx = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = nA
	m.G0 = z + fQ
	nB = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nE
b9:
	nF = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nG
	kc = *(*int32)(unsafe.Add(a, uint32(b)+464))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+468))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+472))
	kf = *(*int32)(unsafe.Add(a, uint32(b)+476))
	dS = kc
	dT = kd
	dU = ke
	dV = kf
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fR {
		goto Z
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fS
	if fS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	if -1 < dR {
		goto ca
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nI
	bt = dS
	bu = dT
	bv = dU
	bw = dV
	goto e
b0:
	dP = fM
	goto b1
b2:
	j0 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(ct))) = dP
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = j0
	m.G0 = bo + 16
	goto Y
aa:
	w = *(*int32)(unsafe.Add(a, uint32(b)+460))
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kh = m.G30
	if f1 == kh {
		goto cb
	}
	ki = m.G6
	if f1 == ki {
		goto cc
	}
	kj = m.G6
	bS = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < bS {
		goto r
	}
	kk = m.G6
	*(*int32)(unsafe.Add(a, uint32(kk))) = bS + 1
	if bS == 1073741823 {
		goto r
	}
	kl = m.G6
	*(*int32)(unsafe.Add(a, uint32(kl))) = bS
	if bS != 0 {
		goto r
	}
	km = m.G6
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
r:
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto cd
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f2 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f2 + 1
ce:
	bT = m.G1
	nJ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(r))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = nN
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	f3 = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	nO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = nT
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4294967296
	Fn1261(m, b+464)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bU = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(y))
	a = m.M
	if bU != 0 {
		goto cf
	}
	ko = m.G1
	Fn167(m, ko+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1261(m, b+592)
	a = m.M
	dW = dG
	dX = dH
	dY = dI
	fX = dJ
	fY = dK
	fZ = dL
	f0 = dM
	dZ = dN
	goto aa
b8:
	Fn193(m, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	kg = m.G1
	Fn167(m, kg+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn189(m, b+464)
	a = m.M
	goto b9
ca:
	if cv != 0 {
		goto cg
	}
	fT = dI
ch:
	if cv != 0 {
		goto ci
	}
	fU = dN
cj:
	if cv != 0 {
		goto ck
	}
	fV = 1
cl:
	if cv != 0 {
		goto cm
	}
	fW = y
cn:
	dW = fV
	dX = fW
	dY = fT
	fX = dS
	fY = dT
	fZ = dU
	f0 = dV
	dZ = fU
	goto aa
cg:
	fT = 1
	goto ch
ci:
	fU = y
	goto cj
ck:
	fV = dG
	goto cl
cm:
	fW = dH
	goto cn
j:
	if cu == fJ {
		eA = dW
		hU = dX
		c4 = dY
		hV = b1
		eB = bP
		hW = dZ
		goto D
	}
	bQ = cu
	dG = dW
	dH = dX
	dI = dY
	W = b1
	X = cG
	dJ = fX
	dK = fY
	dL = fZ
	dM = f0
	dN = dZ
	bA = cH
	bB = cI
	bC = cJ
	bD = cK
	bl = cL
	bm = cM
	bn = cN
	ax = cO
	ay = cP
	az = cQ
	aA = cR
	goto bZ
b:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+460))
	gA = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gA {
		b1 = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		cK = aH
		cL = aI
		cM = aJ
		cN = aK
		cO = aL
		cP = aM
		cQ = aN
		cR = aO
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = gB
	if gB != 0 {
		b1 = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		cK = aH
		cL = aI
		cM = aJ
		cN = aK
		cO = aL
		cP = aM
		cQ = aN
		cR = aO
		goto j
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	b1 = aC
	cG = aD
	cH = aE
	cI = aF
	cJ = aG
	cK = aH
	cL = aI
	cM = aJ
	cN = aK
	cO = aL
	cP = aM
	cQ = aN
	cR = aO
	goto j
co:
	ll = m.G1
	Fn167(m, ll+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn193(m, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	lk = m.G1
	Fn167(m, lk+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn194(m, 1, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn1702(m, b+336, iL, y)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(b)+460))
	b0 = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(y))
	a = m.M
	if b0 == 0 {
		goto co
	}
	d7 = m.Env.PyDict_SetItem(m, D, le, b0)
	a = m.M
	lf = base.B2i32(-1 < d7)
	if -1 < d7 {
		d8 = ax
		d9 = ay
		ea = az
		eb = aA
		goto cs
	}
	Fn286(m, b+112)
	a = m.M
	om = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if om != 1 {
		goto ct
	}
	on = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oq
cu:
	or = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = or
	os = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = os
	lg = *(*int32)(unsafe.Add(a, uint32(b)+592))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+596))
	li = *(*int32)(unsafe.Add(a, uint32(b)+600))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+604))
	d8 = lg
	d9 = lh
	ea = li
	eb = lj
cs:
	gy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gy {
		goto ac
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gz
	if gz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ac:
	if -1 < d7 {
		aC = W
		aD = X
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bl
		aJ = bm
		aK = bn
		aL = d8
		aM = d9
		aN = ea
		aO = eb
		goto b
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ou
	bt = d8
	bu = d9
	bv = ea
	bw = eb
	goto e
cv:
	gt = 0
	k2 = m.G0
	gu = 48
	B = k2 - gu
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(gt)
	k3 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(k3)
	Fn3039(m, B+36, B+47)
	a = m.M
	og = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = oj
	m.G0 = B + gu
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k4 == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d6 == 0 {
		goto cw
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gv == 0 {
		goto cx
	}
	m.T0[gv].(func(*base.Module, int32))(m, d6)
	a = m.M
cx:
	k5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if k5 == 0 {
		goto c
	}
	m.Env.Free(m, d6)
	a = m.M
c:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn1701(m, b+112, E, k8, y)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k9 == 0 {
		b1 = W
		cG = X
		cH = bA
		cI = bB
		cJ = bC
		cK = bD
		cL = bl
		cM = bm
		cN = bn
		cO = ax
		cP = ay
		cQ = az
		cR = aA
		goto j
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ol
	la = *(*int32)(unsafe.Add(a, uint32(b)+132))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cY = ld
	cZ = lc
	c0 = lb
	c1 = la
	goto i
cf:
	d1 = m.Env.PyDict_SetItem(m, E, kn, bU)
	a = m.M
	kG = base.B2i32(-1 < d1)
	if -1 < d1 {
		cE = bl
		bE = bm
		Y = bn
		goto cy
	}
	cD = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cD == 0 {
		goto cz
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[2])))
	if kJ == 2 {
		goto cA
	}
	Fn187(m, b+639)
	a = m.M
cA:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[3])))
	if kI == kL {
		goto cp
	}
	ge = 0
	kM = m.G0
	gf = 48
	A = kM - gf
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(ge)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(ge)
	kN = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(kN)
	Fn3039(m, A+36, A+47)
	a = m.M
	n8 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ob
	m.G0 = A + gf
	oc = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = of
cB:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+608))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+612))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+616))
	cE = kO
	bE = kP
	Y = kQ
cy:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto ad
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	if -1 < d1 {
		aC = W
		aD = X
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = cE
		aJ = bE
		aK = Y
		aL = ax
		aM = ay
		aN = az
		aO = aA
		goto b
	}
	if cE == 0 {
		goto d
	}
	if bE == 0 {
		goto cC
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gi == 0 {
		goto cD
	}
	m.T0[gi].(func(*base.Module, int32))(m, bE)
	a = m.M
cD:
	kR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if kR == 0 {
		goto d
	}
	m.Env.Free(m, bE)
	a = m.M
d:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	gl = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < gl {
		gm = d2
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = gl + 1
	kU = *(*int32)(unsafe.Add(a, uint32(b)+460))
	gm = kU
cE:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if d3 != kV {
		goto ae
	}
	cF = b + 436
	kW = m.G0
	bp = kW - 16
	m.G0 = bp
	d4 = 4
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	kX = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	gp = gn << 1
	if uint32(d4) < uint32(gp) {
		goto cF
	}
	d5 = d4
cG:
	Fn259(m, bp+d4, gn, kX, d5, 4, 8)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if kY != 1 {
		goto cH
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn257(m, kZ, k0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		bt = cz
		bu = cA
		bv = cB
		bw = cC
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		bt = cz
		bu = cA
		bv = cB
		bw = cC
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bt = cz
	bu = cA
	bv = cB
	bw = cC
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	Fn1699(m, b+384, b+112, y)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bV = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(y))
	a = m.M
	if bV == 0 {
		goto cq
	}
	f7 = m.Env.PyDict_SetItem(m, D, kB, bV)
	a = m.M
	if -1 < f7 {
		bW = bA
		bX = bB
		bY = bC
		bZ = bD
		goto cI
	}
	Fn286(m, b+112)
	a = m.M
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if nZ != 1 {
		goto cJ
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n3
cK:
	n4 = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n5
	kC = *(*int32)(unsafe.Add(a, uint32(b)+592))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+596))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+600))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bW = kC
	bX = kD
	bY = kE
	bZ = kF
cI:
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f8 {
		goto ag
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f9
	if f9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ag:
	if f7 < 0 {
		goto cL
	}
	ga = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ga {
		aC = W
		aD = X
		aE = bW
		aF = bX
		aG = bY
		aH = bZ
		aI = bl
		aJ = bm
		aK = bn
		aL = ax
		aM = ay
		aN = az
		aO = aA
		goto b
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gb
	if gb != 0 {
		aC = W
		aD = X
		aE = bW
		aF = bX
		aG = bY
		aH = bZ
		aI = bl
		aJ = bm
		aK = bn
		aL = ax
		aM = ay
		aN = az
		aO = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aC = W
	aD = X
	aE = bW
	aF = bX
	aG = bY
	aH = bZ
	aI = bl
	aJ = bm
	aK = bn
	aL = ax
	aM = ay
	aN = az
	aO = aA
	goto b
cM:
	cy = m.Env.Malloc(m, aB)
	a = m.M
	if cy == 0 {
		goto cr
	}
	if aB == 0 {
		d0 = cy
		goto s
	}
	base.MemoryCopy(m, cy, f5, aB)
	d0 = cy
	goto s
cN:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ku
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = f6
	kv = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(kv+291)<<32 | base.I64_extend_i32_u(b+460)
	kw = m.G1
	Fn975(m, b+112, kw+1430, b+504)
	a = m.M
	Fn1261(m, b+592)
	a = m.M
	nX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nY
	kx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cz = kx
	cA = ky
	cB = kz
	cC = kA
	goto af
cb:
	iL = m.Env.PyLong_AsLongLong(m, w)
	a = m.M
	if iL != -1 {
		goto ab
	}
	cx = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cx == 0 {
		goto ab
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[2])))
	if kr == 2 {
		goto cO
	}
	Fn187(m, b+639)
	a = m.M
cO:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[3])))
	if kq != kt {
		goto cv
	}
	Fn193(m, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	f4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f4 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -4294967297
	Fn1265(m, b+112, w)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f6 != -1 {
		goto cN
	}
	if aB != 0 {
		goto cM
	}
	d0 = 1
	goto s
cJ:
	Fn189(m, b+592)
	a = m.M
	goto cK
cL:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n7
	cz = bW
	cA = bX
	cB = bY
	cC = bZ
	goto af
cz:
	Fn189(m, b+592)
	a = m.M
	goto cB
cC:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[6])))
	if !(0 < kT) {
		Fn224(m, Y)
		a = m.M
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		goto d
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+440))
	gr = gq + d3<<3
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(gr))) = gm
	gs = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gs
	aC = gs
	aD = gq
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = cE
	aJ = bE
	aK = Y
	aL = ax
	aM = ay
	aN = az
	aO = aA
	goto b
cF:
	d5 = gp
	goto cG
cH:
	k1 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d5
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = k1
	m.G0 = bp + 16
	goto ae
cw:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[6])))
	if !(0 < k7) {
		Fn224(m, bF)
		a = m.M
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gw {
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx
	if gx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto c
ct:
	Fn189(m, b+592)
	a = m.M
	goto cu
bP:
	Fn189(m, b2)
	a = m.M
	goto bR
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gW
	gX = 0
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iC
	g2 = m.G1
	lH = Fn306(m, b+56, g2+518148, g2+3861, b+112)
	a = m.M
	if lH != 0 {
		goto bG
	}
	g3 = 8
	Fn1429(m, b+g3, bG+g3)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(bq) <= uint32(lJ-cU) {
		goto cQ
	}
	cV = b + 68
	g4 = 1
	lK = m.G0
	br = lK - 16
	m.G0 = br
	ef = bq + cU
	if uint32(bq) <= uint32(ef) {
		goto cR
	}
	g5 = 0
	Fn257(m, g5, g5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei + bq
	goto U
ah:
	if bq == 0 {
		ei = cW
		goto t
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, lR+cW, lI, bq)
	ei = cW
	goto t
cQ:
	if bq == 0 {
		ei = cU
		goto t
	}
	cW = cU
	goto ah
cS:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cW = lQ
	goto ah
cR:
	g6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	lL = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	g7 = 8
	g8 = g6 << 1
	if uint32(ef) < uint32(g8) {
		goto cT
	}
	eg = ef
cU:
	if uint32(eg) < uint32(g7) {
		goto cV
	}
	eh = eg
cW:
	Fn259(m, br+4, g6, lL, eh, g4, g4)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if lM != 1 {
		goto cX
	}
	lN = *(*int32)(unsafe.Add(a, uint32(br)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn257(m, lN, lO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	eg = g8
	goto cU
cV:
	eh = g7
	goto cW
cX:
	lP = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eh
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = lP
	m.G0 = br + 16
	goto cS
V:
	hj = ep + cs
	*(*int32)(unsafe.Add(a, uint32(hj))) = bi
	*(*int32)(unsafe.Add(a, uint32(hj+4))) = bG
	hk = bh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hk
	mc = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if mc == 0 {
		goto cY
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+524))
	m.Env.Free(m, md)
	a = m.M
cY:
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto ai
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	me = *(*int32)(unsafe.Add(a, uint32(b)+344))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+336))
	mf = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	if me == mf {
		fv = hn
		bh = hk
		fw = ep
		cs = cs + 8
		fx = 0
		goto bq
	}
	goto bC
cZ:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ep = mb
	goto V
bD:
	eo = hi
	goto bE
bF:
	ma = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(cX))) = eo
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = ma
	m.G0 = bs + 16
	goto cZ
bh:
	hF = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hF {
		goto q
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = hG
	if hG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto q
aY:
	oN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = oR
	c6 = hX
	goto o
aZ:
	hY = c5 << 4
	if hY+c5 == -25 {
		c6 = eD
		goto o
	}
	m.Env.Free(m, hX-hY+-16)
	a = m.M
	c6 = eD
	goto o
F:
	eF = eB
	eG = eE
	goto G
a0:
	c8 = b + 400
	oS = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(c8)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(c8)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oV
	ms = *(*int32)(unsafe.Add(a, uint32(b)+392))
	eF = ms
	eG = hZ
	goto G
a1:
	b5 = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[6])))
	if !(b5 < mv) {
		Fn224(m, E)
		a = m.M
		b6 = b5
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h2 {
		b6 = b5
		goto g
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h3
	if h3 != 0 {
		b6 = b5
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b6 = b5
	goto g
a2:
	h5 = base.I32_wrap_i64(eJ)
	eK = int64(uint64(eJ) >> 32)
	if eK == 0 {
		goto c0
	}
	eH = h5
	h6 = base.I32_wrap_i64(eK)
c1:
	mw = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(eH)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[6])))
	if 0 < mx {
		goto c2
	}
	Fn224(m, c9)
	a = m.M
u:
	h9 = h6 + -1
	if h9 != 0 {
		eH = eH + 8
		h6 = h9
		goto c1
	}
c0:
	if h4 == 0 {
		goto c3
	}
	m.Env.Free(m, h5)
	a = m.M
c3:
	ia = -1
	iS = eK
	goto a3
c2:
	h7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h7 {
		goto u
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = h8
	if h8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	goto u
a4:
	b7 = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[6])))
	if !(b7 < mA) {
		Fn224(m, D)
		a = m.M
		b8 = b7
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ib {
		b8 = b7
		goto h
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ic
	if ic != 0 {
		b8 = b7
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	b8 = b7
	goto h
a5:
	mF = Fn272(m, da+509388, bI)
	a = m.M
	id = mF
	goto a6
a7:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if ig != 2 {
		mJ = 0
		*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(mJ)
		*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(ig)
		goto p
	}
	if l2 != 0 {
		mK = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn973(m, Z, mK, ie)
		a = m.M
		goto p
	}
	mL = 512
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(mL)
	goto p
aS:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mV
	px = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iB | base.I64_extend_i32_u(b+68)
	in = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iA | base.I64_extend_i32_u(in+516572)
	Fn837(m, b+592, in+30594, b+384)
	a = m.M
	v = Fn289(m, 8, 88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = ik
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bx
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = jp
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = dt
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = bM
	py = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = pB
	mW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = mW
	pC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = pC
	mX = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = mX
	if ij&255 == 2 {
		goto c4
	}
	io = ij
c5:
	*(*uint8)(unsafe.Add(a, uint32(v)+84)) = uint8(io)
	mY = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = mY
	pD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = pD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 5
	mZ = Fn1054(m, b+112)
	a = m.M
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ip
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if m0 == ip {
		goto c6
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, m1)
	a = m.M
c6:
	iq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iq {
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ir
	if ir != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
c4:
	io = 1
	goto c5
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dq, ly, lz, lA, lB, lC, lD, lE, lF, dr, fV, ds, fW, lG, lH, lI int64
	var lJ, lK, fX, fY, dt, fZ, f0, lL, lM, lN, lO, lP, lQ, lR, lS, du int64
	var f1, dv, f2, lT, lU, lV, lW, lX, f3, f4, dw, f5, f6, f7, f8, dx int64
	var f9, lY, lZ, l4, l5, l6, l7, l8, l9, ga, gb, gc, dy, gd, ma, mb int64
	var mc, md, ao, me, mf, mg, ge, gf, mh, gg, mi, mj, mk, ml, mm, mn int64
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, dz, mQ, mR, dA int64
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, bu, G, dB, m1, m2, gh, gi int64
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, gj, nd, ne, nf, ng, nh int64
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, dC, nH, nI, dD, nJ, nK, nL int64
	var nM, nN, nO, nP, nQ, nR, bv, H, ca, bw, ap, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, n0, gk, n1, n2, gl, gm, n3, n4, n5, n6, n7, n8, n9 int64
	var oa, ob, oc, gn, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int64
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, dE, oH, oI, dF, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, bx int64
	var I, cb, by, aq, oS, oT, cc, bz, J, oU, oV int64
	var oW, b, oX, gp, gq, dG, oY, oZ, o0, o1, o2, gr, aQ, o3, gs, cd int32
	var o4, o5, o6, o7, o8, ce, gt, o9, gu, i, pa, pb, gv, pc, pd, bA int32
	var pe, pf, pg, ph, dH, pi, pj, pk, pl, gw, pm, pn, po, pp, pq, gx int32
	var cf, bB, v, gy, gz, bC, gA, gB, dI, pr, ps, pt, pu, pv, gC, bp int32
	var pw, gD, cg, px, py, pz, pA, pB, ch, gE, pC, gF, j, pD, pE, w int32
	var gG, gH, bD, pF, pG, pH, gI, pI, pJ, pK, dJ, pL, K, gJ, gK, pM int32
	var dK, pN, dL, gL, pO, gM, pP, ci, cj, bE, pQ, pR, dM, dN, pS, pT int32
	var gN, bq, pU, dO, dP, br, dQ, bs, dR, gO, dS, dT, pV, dU, gP, gQ int32
	var k, dV, dW, gR, gS, dX, ar, gT, aR, x, y, ah, L, dY, pW, l int32
	var c, pX, pY, gU, gV, ck, pZ, gW, gX, cl, dZ, gY, d0, cm, z, cn int32
	var p0, bF, gZ, p1, p2, d1, co, p3, aS, d2, g0, p4, g1, d3, p5, p6 int32
	var p7, p8, p9, d4, bG, g2, g3, g4, g5, g6, d5, qa, aT, d6, g7, qb int32
	var g8, d7, qc, qd, qe, qf, qg, g9, cp, ha, qh, cq, qi, aU, d8, hb int32
	var qj, hc, d9, qk, ql, qm, qn, hd, ea, cr, he, bH, hf, qo, eb, hg int32
	var ec, qp, qq, qr, qs, qt, hh, qu, cs, ct, hi, qv, qw, ed, N, hj int32
	var hk, qx, qy, qz, qA, qB, qC, qD, ee, hl, hm, qE, ef, eg, eh, ei int32
	var ej, ai, s, bt, ek, f, aj, hn, ho, qF, qG, hp, hq, hr, hs, ht int32
	var hu, cu, hv, el, em, hw, hx, hy, hz, cv, bI, qH, qI, qJ, qK, qL int32
	var en, cw, qM, cx, hA, qN, qO, eo, O, hB, hC, as, hD, hE, hF, hG int32
	var aV, ep, hH, qP, bJ, qQ, cy, qR, aW, eq, hI, er, hJ, qS, hK, es int32
	var et, qT, qU, qV, qW, qX, qY, eu, ev, hL, ew, ex, hM, hN, hO, hP int32
	var hQ, hR, ey, qZ, aX, ez, hS, q0, hT, eA, q1, q2, q3, q4, q5, hU int32
	var cz, hV, cA, hW, hX, hY, hZ, h0, eB, cB, q6, bK, bL, q7, q8, h1 int32
	var h2, aY, aZ, a0, a1, a2, q9, ra, h3, h4, at, au, av, aw, ax, h5 int32
	var h6, h7, h8, P, Q, R, h9, ia, ib, ic, id, ie, ig, ih, ii, rb int32
	var rc, ij, ik, eC, rd, n, eD, cC, il, im, eE, ay, a3, A, B, S int32
	var re, d, eF, o, rf, rg, rh, ri, rj, rk, in, io, cD, rl, ip, iq int32
	var cE, eG, ir, cF, C, cG, rm, bM, is, rn, ro, eH, cH, rp, a4, eI int32
	var it, rq, iu, eJ, rr, rs, rt, ru, rv, eK, bN, iv, iw, ix, iy, iz int32
	var eL, rw, a5, eM, iA, rx, iB, eN, ry, rz, rA, rB, rC, iC, cI, iD int32
	var rD, cJ, rE, a6, eO, iE, rF, iF, eP, rG, rH, rI, rJ, rK, cK, iG int32
	var bO, iH, rL, eQ, iI, eR, rM, rN, rO, rP, rQ, iJ, rR, cL, cM, iK int32
	var rS, rT, eS, T, iL, iM, rU, rV, rW, rX, rY, rZ, r0, eT, iN, iO int32
	var r1, eU, eV, eW, eX, ak, t, g, eY, iP, al, iQ, iR, r2, r3, iS int32
	var iT, iU, iV, iW, iX, cN, iY, eZ, e0, iZ, i0, i1, i2, cO, bP, r4 int32
	var r5, r6, r7, r8, e1, cP, r9, cQ, i3, sa, sb, e2, U, i4, i5, az int32
	var i6, i7, i8, i9, a7, e3, ja, sc, bQ, sd, cR, se, a8, e4, jb, e5 int32
	var jc, sf, jd, e6, e7, sg, sh, si, sj, sk, sl, e8, e9, je, fa, fb int32
	var jf, jg, jh, ji, jj, jk, fc, sm, a9, fd, jl, sn, jm, fe, so, sp int32
	var sq, sr, ss, jn, cS, jo, cT, jp, jq, jr, js, jt, ju, cU, st, bR int32
	var bS, su, sv, jv, jw, ba, bb, bc, bd, sw, sx, jx, jy, aA, aB, aC int32
	var aD, jz, jA, jB, jC, V, W, X, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var sy, cV, cW, cX, bT, bU, bV, jL, jM, aE, aF, aG, sz, sA, ff, cY int32
	var jN, sB, sC, sD, sE, cZ, jO, sF, jP, p, sG, jQ, fg, sH, sI, sJ int32
	var jR, jS, jT, jU, sK, sL, fh, jV, jW, c0, jX, jY, sM, q, fi, bW int32
	var jZ, j0, j1, fj, aH, be, D, E, Y, sN, e, fk, r, sO, sP, sQ int32
	var sR, sS, sT, j2, j3, c1, sU, j4, j5, c2, fl, j6, c3, F, c4, sV int32
	var bX, j7, sW, sX, fm, c5, sY, bf, fn, j8, sZ, j9, fo, s0, s1, s2 int32
	var s3, s4, fp, bY, ka, kb, kc, kd, ke, fq, s5, bg, fr, kf, s6, kg int32
	var fs, s7, s8, s9, ta, tb, kh, c6, ki, tc, c7, td, bh, ft, kj, te int32
	var kk, fu, tf, tg, th, ti, tj, c8, kl, bZ, km, tk, fv, kn, fw, tl int32
	var tm, tn, to, tp, ko, tq, c9, da, kp, tr, ts, fx, Z, kq, kr, tt int32
	var tu, tv, tw, tx, ty, tz, fy, ks, kt, tA, fz, fA, fB, fC, am, u int32
	var h, fD, ku, an, kv, kw, tB, tC, kx, ky, kz, kA, kB, kC, db, kD int32
	var fE, fF, kE, kF, kG, kH, dc, b0, tD, tE, tF, tG, tH, fG, dd, tI int32
	var de, kI, tJ, tK, fH, aa, kJ, kK, aI, kL, kM, kN, kO, bi, fI, kP int32
	var tL, b1, tM, df, tN, bj, fJ, kQ, fK, kR, tO, kS, fL, fM, tP, tQ int32
	var tR, tS, tT, tU, fN, fO, kT, fP, fQ, kU, kV, kW, kX, kY, kZ, fR int32
	var tV, bk, fS, k0, tW, k1, fT, tX, tY, tZ, t0, t1, k2, dg, k3, dh int32
	var k4, k5, k6, k7, k8, k9, di, t2, b2, b3, t3, t4, la, lb, bl, bm int32
	var bn, bo, t5, t6, lc, ld, aJ, aK, aL, aM, le, lf, lg, lh, ab, ac int32
	var ad, li, lj, lk, ll, lm, ln, lo, lp, t7, dj, dk, dl, b4, b5, b6 int32
	var lq, lr, aN, aO, aP, t8, dm, dn, do, b7, b8, b9, ls, lt, ae, af int32
	var ag, t9, ua, fU, lu, lv, dp, lw, lx int32
	dq = 0
	oW = m.G0
	b = oW - 720
	m.G0 = b
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if gp == 2 {
		goto a8
	}
	gq = gp
a9:
	if gq&1 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 7
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dG + 42229
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG + 43813
	oY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if oY != 2 {
		goto bb
	}
	oZ = m.G1
	gr = oZ + 604616
bc:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	o3 = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = m.Env.PyObject_IsInstance(m, aQ, o3)
	a = m.M
	if -1 < gs {
		goto bd
	}
	cd = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cd == 0 {
		goto be
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[2])))
	if o6 == 2 {
		goto bf
	}
	Fn187(m, b+719)
	a = m.M
bf:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[3])))
	if o5 == o8 {
		goto bg
	}
	ce = b + 608
	gt = 0
	o9 = m.G0
	gu = 48
	i = o9 - gu
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cd
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(gt)
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(pa)
	Fn3039(m, i+36, i+47)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ce)+24)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ce)+16)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ce))) = lB
	m.G0 = i + gu
	lC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lF
bh:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = dr
	fV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = fV
	ds = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = dr
	fW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	pb = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pb
	lG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = lJ
	ao = ds
g:
	dL = b + 528 | 4
	gL = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if gL != -1 {
		goto bi
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	cj = dL
	bE = pO
	gf = ao
bj:
	pQ = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pQ
	mh = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mh
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch pR {
	default:
		dN = bE
	case 1:
		goto bk
	case 2:
		dM = bE
		goto H
	}
I:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pS
	gg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = gg
	pT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gN = 8
	bq = pT + gN
	pU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dO = pU + gN
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(gg) {
	default:
	case 1:
		goto bl
	case 2:
		goto bm
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gO)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= dT {
		dU = dS
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT + 1
	pV = *(*int32)(unsafe.Add(a, uint32(gO)))
	dU = pV
bn:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	gQ = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gQ
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == gP {
		goto bo
	}
	dV = b + 508
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 34359738368
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn2037(m, b+200, gR, b+56)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mp
	gS = b + 484
	dX = b + 356
	ar = b + 656
	gT = 8
	aR = dT
	x = gT
	y = dW
	ah = gT
	L = dW
o:
	Fn2038(m, b+328, b+264)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dY == -2 {
		goto bp
	}
	pW = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(pW)
	l = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dY == -1 {
		goto bq
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+348))
	pX = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pX
	mr = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ms
	dm = dY
	dn = c
	cc = mq
	do = l
w:
	Fn2039(m, b+264)
	a = m.M
	b7 = dm
	b8 = dn
	bz = cc
	b9 = do
J:
	Fn1268(m, b+152)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ls {
		ae = b7
		af = b8
		J = bz
		ag = b9
		goto b
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lt
	if lt != 0 {
		ae = b7
		af = b8
		J = bz
		ag = b9
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ae = b7
	af = b8
	J = bz
	ag = b9
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	oU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oV
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ua) < 2 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < lu {
		goto K
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = lv
	if lv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
K:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dp == 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lw {
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lx
	if lx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
a:
	m.G0 = b + 720
	return
r:
	cj = b + 528 | 4
	bE = ci
	gf = dq
	goto bj
br:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn193(m, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gc
	dy = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dy
	gd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	pN = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pN
	ma = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = md
	ao = dy
	goto g
bu:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dK
	ci = dK
	goto r
bw:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l9
	dJ = m.G1
	pL = m.G0
	K = pL - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ + 475994
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dJ + 492800
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b + 424
	gJ = m.G2
	ga = 32
	gK = 8
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(gJ+28)<<(uint(ga)%64) | base.I64_extend_i32_u(K+gK)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(gJ+gK)<<(uint(ga)%64) | base.I64_extend_i32_u(K)
	pM = m.G1
	Fn217(m, pM+3518, K+16, dJ+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn193(m, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f8
	dx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	pK = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pK
	lY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = l5
	ao = dx
	goto g
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 7
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dI + 42229
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dI + 43813
	pr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if pr != 2 {
		goto by
	}
	ps = m.G1
	gC = ps + 604616
bz:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	pw = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = m.Env.PyObject_IsInstance(m, bp, pw)
	a = m.M
	if -1 < gD {
		goto bA
	}
	cg = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cg == 0 {
		goto bB
	}
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[2])))
	if pz == 2 {
		goto bC
	}
	Fn187(m, b+719)
	a = m.M
bC:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[3])))
	if py == pB {
		goto bs
	}
	ch = b + 608
	gE = 0
	pC = m.G0
	gF = 48
	j = pC - gF
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(gE)
	pD = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(pD)
	Fn3039(m, j+36, j+47)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(ch)+24)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(ch))) = lO
	m.G0 = j + gF
	lP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lS
bD:
	du = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = du
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = f1
	dv = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = du
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	pE = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pE
	lT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = lW
	ao = dv
	goto g
a8:
	gq = oX
	goto a9
bb:
	o0 = m.G1
	Fn449(m, b+600, o0+604612, b+200)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if o1 != 0 {
		goto bx
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gr = o2
	goto bc
bd:
	gv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if gs == 1 {
		goto bE
	}
	pc = m.G14
	if gv == pc {
		goto bv
	}
	pd = m.G14
	bA = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741824 <= bA {
		goto x
	}
	pe = m.G14
	*(*int32)(unsafe.Add(a, uint32(pe))) = bA + 1
	if bA == 1073741823 {
		goto x
	}
	pf = m.G14
	*(*int32)(unsafe.Add(a, uint32(pf))) = bA
	if bA != 0 {
		goto x
	}
	pg = m.G14
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
x:
	ph = Fn448(m, aQ)
	a = m.M
	if ph != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 15
	dH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dH + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dH + 60672
	pi = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 719
	if pi != 2 {
		goto bG
	}
	pj = m.G1
	gx = pj + 604904
bH:
	cf = *(*int32)(unsafe.Add(a, uint32(gx)))
	bB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741824 <= bB {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = bB + 1
	if bB == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
y:
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto bu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gy + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aQ
	gz = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	lK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = lK
	bC = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fY
	dt = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dt
	fZ = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fX
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = v
	ao = dt
	goto g
be:
	Fn189(m, b+200)
	a = m.M
	goto bh
bJ:
	gB = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(gB)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 0
	ci = gB
	goto r
bF:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 1
	ci = gA
	goto r
bG:
	po = m.G1
	Fn449(m, b+600, po+604900, b+424)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if pp != 0 {
		goto bw
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gx = pq
	goto bH
bE:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+87)))
	if pk&32 != 0 {
		goto bJ
	}
	pl = m.G14
	gw = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < gw {
		goto bK
	}
	pm = m.G14
	*(*int32)(unsafe.Add(a, uint32(pm))) = gw + 1
bK:
	pn = m.G14
	Fn1984(m, b+528, aQ, pn)
	a = m.M
	ao = dq
	goto g
by:
	pt = m.G1
	Fn449(m, b+600, pt+604612, b+200)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if pu != 0 {
		goto bt
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gC = pv
	goto bz
bA:
	if gD == 1 {
		goto bL
	}
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto br
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gG + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bp
	gH = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gH
	lX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = lX
	bD = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = f4
	dw = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dw
	f5 = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f3
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = w
	ao = dw
	goto g
bB:
	Fn189(m, b+200)
	a = m.M
	goto bD
bL:
	pF = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+87)))
	if pG&32 != 0 {
		goto bN
	}
	pH = m.G14
	gI = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < gI {
		goto bO
	}
	pI = m.G14
	*(*int32)(unsafe.Add(a, uint32(pI))) = gI + 1
bO:
	pJ = m.G14
	Fn1984(m, b+528, bp, pJ)
	a = m.M
	ao = dq
	goto g
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 0
	ci = 2
	goto r
bi:
	me = *(*int64)(unsafe.Add(a, uint32(b)+545))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+553))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mg
	gM = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gM
	ge = *(*int64)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gM
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ge
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(pP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gL
	goto a
H:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dM)
	dN = dM
	goto I
bk:
	if bE&255 != 0 {
		dN = bE
		goto I
	}
	dM = 0
	goto H
c:
	oS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oT
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t8
	ae = aN
	af = aO
	J = aq
	ag = aP
	goto b
z:
	Fn1268(m, b+116)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lq {
		aN = b4
		aO = b5
		aq = by
		aP = b6
		goto c
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lr
	if lr != 0 {
		aN = b4
		aO = b5
		aq = by
		aP = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aN = b4
	aO = b5
	aq = by
	aP = b6
	goto c
s:
	Fn2039(m, b+264)
	a = m.M
	b4 = dj
	b5 = dk
	by = cb
	b6 = dl
	goto z
bP:
	Fn193(m, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	sM = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto bR
	}
	fi = b + 92
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	j0 = 8
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = b + j0
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sM
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ff
	Fn1975(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(jZ)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bW
	gl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gm
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gm
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n8
	j1 = b + 484
	fj = b + 284
	aH = b + 656
	be = dN
	D = j0
	E = bW
	Y = bW
p:
	Fn1975(m, b+600, b+304)
	a = m.M
	n9 = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	oa = *(*int64)(unsafe.Add(a, uint32(fj)))
	ob = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ob
	sN = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	oc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oc
	gn = *(*int64)(unsafe.Add(a, uint32(b)+276))
	od = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = od
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n9
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = sN
	e = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	oe = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oe
	r = *(*int32)(unsafe.Add(a, uint32(b)+272))
	of = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = of
	if fk == -2 {
		goto bS
	}
	sO = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sO
	og = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oh
	sP = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(sP)
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = sQ + 1
	if fk == -1 {
		goto bT
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sR
	oi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oj
	dj = fk
	dk = e
	cb = gn
	dl = r
	goto s
L:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sK
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = n2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jS
	*(*int32)(unsafe.Add(a, uint32(l0))) = jT
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gk<<32 | base.I64_extend_i32_u(jU)
	sL = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(sL) < 2 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < jV {
		goto M
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = jW
	if jW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 == 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < jX {
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = jY
	if jY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto a
bm:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ff = m.Env.PyObject_Dir(m, sA)
	a = m.M
	if ff != 0 {
		goto bQ
	}
	cY = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cY == 0 {
		goto bU
	}
	jN = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[2])))
	if sC == 2 {
		goto bV
	}
	Fn187(m, b+719)
	a = m.M
bV:
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[3])))
	if sB == sE {
		goto bP
	}
	cZ = b + 680
	jO = 0
	sF = m.G0
	jP = 48
	p = sF - jP
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(jO)
	sG = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+47)) = uint8(sG)
	Fn3039(m, p+36, p+47)
	a = m.M
	nU = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(cZ)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(cZ)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = nX
	m.G0 = p + jP
	jQ = jN
bW:
	fg = b + 692
	nY = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(fg)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nZ
	sH = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sH
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+688)))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+684))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	jR = sJ
	jS = jQ
	jT = 1
	jU = sI
	gk = n0
	goto L
bl:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1972(m, b+600, rc)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+612))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+604))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if eC == -1 {
		goto bX
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rd
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m2
	jR = ij
	jS = ik
	jT = eC
	jU = base.I32_wrap_i64(dB)
	gk = int64(uint64(dB) >> 32)
	goto L
bo:
	rb = m.G1
	Fn167(m, rb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aR = id
	x = ie
	y = ig
	ah = ih
	L = ii
	goto o
d:
	h9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h9 {
		goto O
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ia
	if ia != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ib {
		dm = P
		dn = Q
		cc = G
		do = R
		goto w
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ic
	if ic != 0 {
		dm = P
		dn = Q
		cc = G
		do = R
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dm = P
	dn = Q
	cc = G
	do = R
	goto w
i:
	h5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h5 {
		goto P
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h6
	if h6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		aR = at
		x = au
		y = av
		ah = aw
		L = ax
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		aR = at
		x = au
		y = av
		ah = aw
		L = ax
		goto o
	}
	id = at
	ie = au
	ig = av
	ih = aw
	ii = ax
	goto N
Q:
	switch aV {
	case 0:
		goto bY
	default:
	case 2:
		goto bZ
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m0
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q6
	bu = *(*int64)(unsafe.Add(a, uint32(b)+436))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if f == 0 {
		P = aV
		Q = bL
		G = bu
		R = bK
		goto d
	}
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[6])))
	if 0 < q8 {
		goto b0
	}
	Fn224(m, f)
	a = m.M
	P = aV
	Q = bL
	G = bu
	R = bK
	goto d
R:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if f == 0 {
		goto b1
	}
	Fn547(m, b+600, k, f, bI)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if qH == 0 {
		goto b2
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mT
	qI = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qI
	mU = *(*int64)(unsafe.Add(a, uint32(b)+612))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+608))
	P = 1
	Q = aj
	G = mU
	R = qJ
	goto d
b3:
	Fn1891(m, b+424, bq, b+116, l3)
	a = m.M
	hy = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hz != -1 {
		aV = hz
		ep = hy
		goto Q
	}
	cv = hy
	goto R
S:
	el = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dA = base.I64_extend_i32_u(hv)
	em = 0
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		ae = em
		af = el
		J = dA
		ag = cu
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx != 0 {
		ae = em
		af = el
		J = dA
		ag = cu
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ae = em
	af = el
	J = dA
	ag = cu
	goto b
T:
	aj = pY & 1
	if aj != 0 {
		goto b4
	}
	hn = 0
b5:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(hn)
	if dP&1 != 0 {
		goto b6
	}
	Fn1891(m, b+424, bq, b+116, l3)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ho == -1 {
		cv = ek
		goto R
	}
	aV = ho
	ep = ek
	goto Q
A:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ej
	Fn1887(m, b+128)
	a = m.M
	ai = ef
	s = eg
	bt = eh
	ek = ei
	f = 0
	goto T
b7:
	ef = dZ
	eg = gY
	eh = d0
	ei = cm
	ej = z + 72
	goto A
U:
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto V
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if cs != 0 {
		goto b8
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qE
	mQ = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mR
	Fn1268(m, b+152)
	a = m.M
	ae = 1
	af = cs
	J = dz
	ag = ee
	goto b
W:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+500))
	qD = *(*int32)(unsafe.Add(a, uint32(b)+496))
	dz = mP
	ee = qD
	goto U
b9:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mO
	goto W
ca:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn1261(m, b+384)
	a = m.M
	at = aR
	au = x
	av = y
	aw = ah
	ax = L
	goto i
cg:
	mI = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mJ
	qA = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qA
	mK = *(*int64)(unsafe.Add(a, uint32(b)+396))
	qB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qC = *(*int32)(unsafe.Add(a, uint32(b)+388))
	P = gU
	Q = qC
	G = mK
	R = qB
	goto d
bp:
	Fn2039(m, b+264)
	a = m.M
	if y != 0 {
		cu = x
		hv = y
		goto S
	}
	if dR == 0 {
		hg = aR
		goto ch
	}
	eb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(eb) < uint32(bs) {
		goto ci
	}
	hg = eb
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ec + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec + 42229
	qp = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if qp != 2 {
		goto cj
	}
	qq = m.G1
	hh = qq + 604616
ck:
	qu = *(*int32)(unsafe.Add(a, uint32(hh)))
	cs = m.Env.PyObject_CallOneArg(m, qu, k)
	a = m.M
	if cs == 0 {
		goto cl
	}
	dz = gf
	ee = x
	goto U
bq:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+332)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Fn1891(m, b+384, dO, b+380, l3)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch gU + 1 {
	case 0:
	case 1:
		goto cm
	default:
		goto cg
	case 3:
		goto cf
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ai = x
	s = y
	bt = ah
	ek = L
	f = qo
	goto T
cm:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+392))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	gW = gV * 72
	gX = ck + gW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gX
	if gV == 0 {
		ef = x
		eg = y
		eh = ah
		ei = L
		ej = ck
		goto A
	}
	cl = 0
	dZ = x
	gY = y
	d0 = ah
	cm = L
cn:
	z = ck + cl
	cn = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if cn == -2 {
		goto b7
	}
	mt = *(*int64)(unsafe.Add(a, uint32(z+60)))
	*(*int64)(unsafe.Add(a, uint32(gS))) = mt
	p0 = *(*int32)(unsafe.Add(a, uint32(z+68)))
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = p0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cn
	mu = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mA
	bF = m.Env.Malloc(m, int32(5))
	a = m.M
	if bF == 0 {
		goto ce
	}
	gZ = m.G1
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bF)+4)) = uint8(p1)
	p2 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(bF))) = p2
	if cn == -1 {
		goto co
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if d1 != cn {
		goto X
	}
	co = b + 480
	p3 = m.G0
	aS = p3 - 16
	m.G0 = aS
	d2 = 4
	g0 = *(*int32)(unsafe.Add(a, uint32(co)))
	p4 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	g1 = g0 << 1
	if uint32(d2) < uint32(g1) {
		goto cp
	}
	d3 = d2
cq:
	Fn259(m, aS+d2, g0, p4, d3, 8, 16)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if p5 != 1 {
		goto cr
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, p6, p7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	ef = ea
	eg = bH
	eh = cr
	ei = bH
	ej = gX
	goto A
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g2
	base.MemoryCopy(m, b+600, b+424, int32(72))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g3 + 1
ct:
	Fn1314(m, b+528, c)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g4 {
		goto Z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g5
	if g5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if g6 == -1 {
		goto cu
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if d5 != g6 {
		goto aa
	}
	qa = m.G0
	aT = qa - 16
	m.G0 = aT
	d6 = 4
	g7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	qb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	g8 = g7 << 1
	if uint32(d6) < uint32(g8) {
		goto cv
	}
	d7 = d6
cw:
	Fn259(m, aT+d6, g7, qb, d7, 8, 16)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if qc != 1 {
		goto cx
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn257(m, qd, qe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	bG = m.Env.Malloc(m, int32(48))
	a = m.M
	if bG == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(bG))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	g2 = 1
	goto Y
X:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	d4 = p9 + d1<<4
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(d4))) = 21474836480
	g2 = d1 + 1
	goto Y
cp:
	d3 = g1
	goto cq
cr:
	p8 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = d3
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = p8
	m.G0 = aS + 16
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ha
	base.MemoryCopy(m, b+528, b+600, int32(72))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != qh {
		ea = dZ
		cr = d0
		goto ac
	}
	cq = b + 152
	qi = m.G0
	aU = qi - 16
	m.G0 = aU
	d8 = 4
	hb = *(*int32)(unsafe.Add(a, uint32(cq)))
	qj = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	hc = hb << 1
	if uint32(d8) < uint32(hc) {
		goto cy
	}
	d9 = d8
cz:
	Fn259(m, aU+d8, hb, qj, d9, 8, 72)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if qk != 1 {
		goto cA
	}
	ql = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, ql, qm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	cp = m.Env.Malloc(m, int32(48))
	a = m.M
	if cp == 0 {
		goto cc
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cp))) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	ha = 1
	goto ab
aa:
	qg = *(*int32)(unsafe.Add(a, uint32(b)+660))
	g9 = qg + d5<<4
	mB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(g9))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = mC
	ha = d5 + 1
	goto ab
cv:
	d7 = g8
	goto cw
cx:
	qf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = qf
	m.G0 = aT + 16
	goto aa
ac:
	he = 72
	base.MemoryCopy(m, cr+L*72+cl, b+528, he)
	bH = cm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	hf = cl + he
	if gW != hf {
		cl = hf
		dZ = ea
		gY = bH
		d0 = cr
		cm = bH
		goto cn
	}
	goto cs
cB:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ea = hd
	cr = hd
	goto ac
cy:
	d9 = hc
	goto cz
cA:
	qn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(cq))) = d9
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = qn
	m.G0 = aU + 16
	goto cB
cC:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mG
	qy = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qy
	mH = *(*int64)(unsafe.Add(a, uint32(b)+612))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+608))
	b7 = 1
	b8 = hg
	bz = mH
	b9 = qz
	goto J
cl:
	Fn286(m, b+600)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if qx != 0 {
		goto b9
	}
	Fn189(m, b+496)
	a = m.M
	goto W
ci:
	ct = m.Env.Malloc(m, int32(7))
	a = m.M
	if ct == 0 {
		goto cb
	}
	hi = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(ct)+3)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(ct))) = qw
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = m.Env.Malloc(m, int32(72))
	a = m.M
	if N == 0 {
		goto ca
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hj {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hj + 1
cD:
	hk = -1
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = hk
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = eb
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = bs
	*(*int64)(unsafe.Add(a, uint32(N)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	b7 = 0
	b8 = 1
	bz = 1
	b9 = N
	goto J
cj:
	qr = m.G1
	Fn449(m, b+600, qr+604612, b+528)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if qs != 0 {
		goto cC
	}
	qt = *(*int32)(unsafe.Add(a, uint32(b)+604))
	hh = qt
	goto ck
b8:
	Fn1268(m, b+152)
	a = m.M
	ae = -1
	af = cs
	J = dz
	ag = ee
	goto b
b4:
	hn = gR
	goto b5
b6:
	if s == 0 {
		goto b3
	}
	if f == 0 {
		goto t
	}
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[6])))
	if 0 < qG {
		goto cE
	}
	Fn224(m, f)
	a = m.M
t:
	hr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hr {
		goto ad
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hs
	if hs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	ht = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ht {
		goto ae
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hu
	if hu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	Fn2039(m, b+264)
	a = m.M
	cu = ai
	hv = s
	goto S
cE:
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hp {
		goto t
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hq
	if hq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto t
j:
	hD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hD {
		goto af
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hE
	if hE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hF {
		aR = as
		x = ai
		y = s
		ah = bt
		L = cv
		goto o
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hG
	if hG != 0 {
		aR = as
		x = ai
		y = s
		ah = bt
		L = cv
		goto o
	}
	id = as
	ie = ai
	ig = s
	ih = bt
	ii = cv
	goto N
b2:
	if dQ == 0 {
		as = aj
		goto j
	}
	qM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(qM) <= uint32(br) {
		as = aj
		goto j
	}
	cx = m.Env.Malloc(m, int32(7))
	a = m.M
	if cx == 0 {
		goto cF
	}
	hA = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cx)+3)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(cx))) = qO
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = m.Env.Malloc(m, int32(72))
	a = m.M
	if O == 0 {
		goto cG
	}
	hB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hB {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hB + 1
cH:
	hC = -1
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = br
	*(*int64)(unsafe.Add(a, uint32(O)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(O))) = hC
	P = 0
	Q = 1
	G = 1
	R = O
	goto d
b1:
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[6])))
	if !(0 < qL) {
		Fn224(m, bI)
		a = m.M
		as = aj
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < en {
		as = en
		goto j
	}
	cw = en + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = cw
	if cw != 0 {
		as = cw
		goto j
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	as = cw
	goto j
cG:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if f == 0 {
		at = aY
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto i
	}
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[6])))
	if 0 < ra {
		goto cI
	}
	Fn224(m, f)
	a = m.M
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto i
bZ:
	Fn1261(m, b+424)
	a = m.M
	aY = aj
	aZ = ai
	a0 = s
	a1 = bt
	a2 = ep
	goto B
cJ:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if aj != 0 {
		goto cK
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+432))
	qP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+436))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(bJ) <= uint32(qQ-s) {
		goto cL
	}
	cy = b + 152
	qR = m.G0
	aW = qR - 16
	m.G0 = aW
	eq = bJ + s
	if uint32(bJ) <= uint32(eq) {
		goto cM
	}
	hI = 0
	Fn257(m, hI, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn1268(m, b+424|4)
	a = m.M
	aY = aj
	aZ = ai
	a0 = s
	a1 = bt
	a2 = ep
	goto B
ag:
	if qP == 0 {
		goto cN
	}
	m.Env.Free(m, hH)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	aY = h0
	aZ = eB
	a0 = cB
	a1 = eB
	a2 = cB
	goto B
ah:
	hL = 72
	ew = eu + ev*hL
	ex = hH
	hM = bJ * hL
	hN = ev
cO:
	base.MemoryCopy(m, b+600, ex, int32(72))
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
cP:
	Fn1314(m, b+528, c)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hP {
		goto ai
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hQ
	if hQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if hR == -1 {
		goto cQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ey != hR {
		goto aj
	}
	qZ = m.G0
	aX = qZ - 16
	m.G0 = aX
	ez = 4
	hS = *(*int32)(unsafe.Add(a, uint32(ar)))
	q0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hT = hS << 1
	if uint32(ez) < uint32(hT) {
		goto cR
	}
	eA = ez
cS:
	Fn259(m, aX+ez, hS, q0, eA, 8, 16)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if q1 != 1 {
		goto cT
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn257(m, q2, q3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if bJ == 0 {
		h0 = aj
		eB = ai
		cB = s
		goto ag
	}
	eu = ai
	ev = s
	goto ah
cU:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eu = qX
	ev = qY
	goto ah
cM:
	er = 4
	hJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	qS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	hK = hJ << 1
	if uint32(eq) < uint32(hK) {
		goto cV
	}
	es = eq
cW:
	if uint32(es) < uint32(er) {
		goto cX
	}
	et = es
cY:
	Fn259(m, aW+er, hJ, qS, et, 8, 72)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if qT != 1 {
		goto cZ
	}
	qU = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, qU, qV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	es = hK
	goto cW
cX:
	et = er
	goto cY
cZ:
	qW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cy))) = et
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = qW
	m.G0 = aW + 16
	goto cU
c0:
	h0 = hW
	eB = eu
	cB = hY
	goto ag
ak:
	cA = 72
	hW = ex + cA
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hV
	hX = b + 528
	base.MemoryCopy(m, hX, b+600, cA)
	base.MemoryCopy(m, ew, hX, cA)
	hY = hN + 1
	hZ = hM + -72
	if hZ != 0 {
		ew = ew + cA
		ex = hW
		hM = hZ
		hN = hY
		goto cO
	}
	goto c0
cQ:
	cz = m.Env.Malloc(m, int32(48))
	a = m.M
	if cz == 0 {
		goto cJ
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cz))) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	hV = 1
	goto ak
aj:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	hU = q5 + ey<<4
	mV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(hU))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(hU)+8)) = mW
	hV = ey + 1
	goto ak
cR:
	eA = hT
	goto cS
cT:
	q4 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eA
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = q4
	m.G0 = aX + 16
	goto aj
b0:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h1 {
		P = aV
		Q = bL
		G = bu
		R = bK
		goto d
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h2
	if h2 != 0 {
		P = aV
		Q = bL
		G = bu
		R = bK
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	P = aV
	Q = bL
	G = bu
	R = bK
	goto d
cI:
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h3 {
		at = aY
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto i
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	if h4 != 0 {
		at = aY
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto i
bX:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto c1
	}
	eD = b + 180
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ik
	Fn2000(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(il)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cC
	gh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gi
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = m8
	im = b + 484
	eE = b + 284
	ay = b + 656
	a3 = eC
	A = 8
	B = cC
	S = cC
q:
	Fn2000(m, b+600, b+304)
	a = m.M
	m9 = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	na = *(*int64)(unsafe.Add(a, uint32(eE)))
	nb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nb
	re = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	nc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nc
	gj = *(*int64)(unsafe.Add(a, uint32(b)+276))
	nd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = m9
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = re
	d = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ne = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ne
	o = *(*int32)(unsafe.Add(a, uint32(b)+272))
	nf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nf
	if eF == -2 {
		goto c2
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nh
	rg = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(rg)
	rh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = rh + 1
	if eF == -1 {
		goto c3
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ri
	ni = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nj
	cV = eF
	cW = d
	ca = gj
	cX = o
C:
	Fn2039(m, b+264)
	a = m.M
	bT = cV
	bU = cW
	bw = ca
	bV = cX
al:
	Fn1268(m, b+116)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		aE = bT
		aF = bU
		ap = bw
		aG = bV
		goto h
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		aE = bT
		aF = bU
		ap = bw
		aG = bV
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aE = bT
	aF = bU
	ap = bw
	aG = bV
h:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nT
	sz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sz
	ae = aE
	af = aF
	J = ap
	ag = aG
	goto b
c1:
	sy = m.G1
	Fn167(m, sy+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a3 = jH
	A = jI
	B = jJ
	S = jK
	goto q
e:
	jD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jD {
		goto an
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jE
	if jE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	jF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jF {
		cV = V
		cW = W
		ca = H
		cX = X
		goto C
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jG
	if jG != 0 {
		cV = V
		cW = W
		ca = H
		cX = X
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cV = V
	cW = W
	ca = H
	cX = X
	goto C
k:
	jz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jz {
		goto ao
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jA
	if jA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jB {
		a3 = aA
		A = aB
		B = aC
		S = aD
		goto q
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jC
	if jC != 0 {
		a3 = aA
		A = aB
		B = aC
		S = aD
		goto q
	}
	jH = aA
	jI = aB
	jJ = aC
	jK = aD
	goto am
ap:
	switch a7 {
	case 0:
		goto c4
	default:
	case 2:
		goto c5
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nR
	st = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = st
	bv = *(*int64)(unsafe.Add(a, uint32(b)+436))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if g == 0 {
		V = a7
		W = bS
		H = bv
		X = bR
		goto e
	}
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[6])))
	if 0 < sv {
		goto c6
	}
	Fn224(m, g)
	a = m.M
	V = a7
	W = bS
	H = bv
	X = bR
	goto e
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if g == 0 {
		goto c7
	}
	Fn547(m, b+600, n, g, bP)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if r4 == 0 {
		goto c8
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nK
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r5
	nL = *(*int64)(unsafe.Add(a, uint32(b)+612))
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	V = 1
	W = al
	H = nL
	X = r6
	goto e
c9:
	Fn1891(m, b+424, bq, b+380, l3)
	a = m.M
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if i2 != -1 {
		a7 = i2
		e3 = i1
		goto ap
	}
	cO = i1
	goto aq
ar:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dD = base.I64_extend_i32_u(iY)
	e0 = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iZ {
		aE = e0
		aF = eZ
		ap = dD
		aG = cN
		goto h
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i0
	if i0 != 0 {
		aE = e0
		aF = eZ
		ap = dD
		aG = cN
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aE = e0
	aF = eZ
	ap = dD
	aG = cN
	goto h
as:
	iP = 0
	al = base.B2i32(rj != iP) & base.B2i32(rk == -2)
	if al != 0 {
		goto da
	}
	iQ = iP
db:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(iQ)
	if dP&1 != 0 {
		goto dc
	}
	Fn1891(m, b+424, bq, b+380, l3)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if iR == -1 {
		cO = eY
		goto aq
	}
	a7 = iR
	e3 = eY
	goto ap
D:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	Fn1887(m, b+152)
	a = m.M
	ak = eU
	t = eV
	g = 0
	eY = eW
	goto as
dd:
	eU = eG
	eV = ir
	eW = cF
	eX = C + 72
	goto D
at:
	iN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iN {
		goto au
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iO
	if iO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if cL != 0 {
		goto de
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r1
	nH = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nI
	Fn1268(m, b+116)
	a = m.M
	aE = 1
	aF = cL
	ap = dC
	aG = eT
	goto h
av:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+172))
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dC = nG
	eT = r0
	goto at
df:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nF
	goto av
dg:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn1261(m, b+384)
	a = m.M
	aA = a3
	aB = A
	aC = B
	aD = S
	goto k
dm:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nA
	rX = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rX
	nB = *(*int64)(unsafe.Add(a, uint32(b)+396))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	V = in
	W = rZ
	H = nB
	X = rY
	goto e
c2:
	Fn2039(m, b+264)
	a = m.M
	if B != 0 {
		cN = A
		iY = B
		goto ar
	}
	if dR == 0 {
		iI = a3
		goto dn
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eQ) < uint32(bs) {
		goto do
	}
	iI = eQ
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eR + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR + 42229
	rM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if rM != 2 {
		goto dp
	}
	rN = m.G1
	iJ = rN + 604616
dq:
	rR = *(*int32)(unsafe.Add(a, uint32(iJ)))
	cL = m.Env.PyObject_CallOneArg(m, rR, n)
	a = m.M
	if cL == 0 {
		goto dr
	}
	dC = gj
	eT = A
	goto at
c3:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	rk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o
	Fn1891(m, b+384, dO, b+148, l3)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch in + 1 {
	case 0:
	case 1:
		goto ds
	default:
		goto dm
	case 3:
		goto dl
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ak = A
	t = B
	g = rL
	eY = S
	goto as
ds:
	io = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rl = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rl
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	ip = io * 72
	iq = cD + ip
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iq
	if io == 0 {
		eU = A
		eV = B
		eW = S
		eX = cD
		goto D
	}
	cE = 0
	eG = A
	ir = B
	cF = S
dt:
	C = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if cG == -2 {
		goto dd
	}
	nk = *(*int64)(unsafe.Add(a, uint32(C+60)))
	*(*int64)(unsafe.Add(a, uint32(im))) = nk
	rm = *(*int32)(unsafe.Add(a, uint32(C+68)))
	*(*int32)(unsafe.Add(a, uint32(im)+8)) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cG
	nl = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = no
	np = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nr
	bM = m.Env.Malloc(m, int32(5))
	a = m.M
	if bM == 0 {
		goto dk
	}
	is = m.G1
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(is)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bM)+4)) = uint8(rn)
	ro = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ro
	if cG == -1 {
		goto du
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if eH != cG {
		goto aw
	}
	cH = b + 480
	rp = m.G0
	a4 = rp - 16
	m.G0 = a4
	eI = 4
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	rq = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	iu = it << 1
	if uint32(eI) < uint32(iu) {
		goto dv
	}
	eJ = eI
dw:
	Fn259(m, a4+eI, it, rq, eJ, 8, 16)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if rr != 1 {
		goto dx
	}
	rs = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, rs, rt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	eU = cK
	eV = bO
	eW = bO
	eX = iq
	goto D
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iv
	base.MemoryCopy(m, b+600, b+424, int32(72))
	iw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iw {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iw + 1
dz:
	Fn1314(m, b+528, d)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ix {
		goto ay
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iy
	if iy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if iz == -1 {
		goto dA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if eL != iz {
		goto az
	}
	rw = m.G0
	a5 = rw - 16
	m.G0 = a5
	eM = 4
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	rx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iB = iA << 1
	if uint32(eM) < uint32(iB) {
		goto dB
	}
	eN = eM
dC:
	Fn259(m, a5+eM, iA, rx, eN, 8, 16)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if ry != 1 {
		goto dD
	}
	rz = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, rz, rA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	bN = m.Env.Malloc(m, int32(48))
	a = m.M
	if bN == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(bN))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	iv = 1
	goto ax
aw:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eK = rv + eH<<4
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(eK))) = 21474836480
	iv = eH + 1
	goto ax
dv:
	eJ = iu
	goto dw
dx:
	ru = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = eJ
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = ru
	m.G0 = a4 + 16
	goto aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iD
	base.MemoryCopy(m, b+528, b+600, int32(72))
	rD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cF != rD {
		cK = eG
		goto aB
	}
	cJ = b + 116
	rE = m.G0
	a6 = rE - 16
	m.G0 = a6
	eO = 4
	iE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	rF = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	iF = iE << 1
	if uint32(eO) < uint32(iF) {
		goto dE
	}
	eP = eO
dF:
	Fn259(m, a6+eO, iE, rF, eP, 8, 72)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if rG != 1 {
		goto dG
	}
	rH = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	rI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, rH, rI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	cI = m.Env.Malloc(m, int32(48))
	a = m.M
	if cI == 0 {
		goto di
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cI))) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	iD = 1
	goto aA
az:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+660))
	iC = rC + eL<<4
	ns = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(iC))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(iC)+8)) = nt
	iD = eL + 1
	goto aA
dB:
	eN = iB
	goto dC
dD:
	rB = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eN
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = rB
	m.G0 = a5 + 16
	goto az
aB:
	iG = 72
	base.MemoryCopy(m, cK+S*72+cE, b+528, iG)
	bO = cF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	iH = cE + iG
	if ip != iH {
		cE = iH
		eG = cK
		ir = bO
		cF = bO
		goto dt
	}
	goto dy
dH:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cK = rK
	goto aB
dE:
	eP = iF
	goto dF
dG:
	rJ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eP
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = rJ
	m.G0 = a6 + 16
	goto dH
dI:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nx
	rV = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rV
	ny = *(*int64)(unsafe.Add(a, uint32(b)+612))
	rW = *(*int32)(unsafe.Add(a, uint32(b)+608))
	bT = 1
	bU = iI
	bw = ny
	bV = rW
	goto al
dr:
	Fn286(m, b+600)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if rU != 0 {
		goto df
	}
	Fn189(m, b+168)
	a = m.M
	goto av
do:
	cM = m.Env.Malloc(m, int32(7))
	a = m.M
	if cM == 0 {
		goto dh
	}
	iK = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cM)+3)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(cM))) = rT
	eS = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = m.Env.Malloc(m, int32(72))
	a = m.M
	if T == 0 {
		goto dg
	}
	iL = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iL {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iL + 1
dJ:
	iM = -1
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = iM
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = eQ
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = bs
	*(*int64)(unsafe.Add(a, uint32(T)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(T))) = iM
	bT = 0
	bU = 1
	bw = 1
	bV = T
	goto al
dp:
	rO = m.G1
	Fn449(m, b+600, rO+604612, b+528)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if rP != 0 {
		goto dI
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	iJ = rQ
	goto dq
de:
	Fn1268(m, b+116)
	a = m.M
	aE = -1
	aF = cL
	ap = dC
	aG = eT
	goto h
da:
	iQ = il
	goto db
dc:
	if t == 0 {
		goto c9
	}
	if g == 0 {
		goto u
	}
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[6])))
	if 0 < r3 {
		goto dK
	}
	Fn224(m, g)
	a = m.M
u:
	iU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iU {
		goto aC
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iV
	if iV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	iW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iW {
		goto aD
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iX
	if iX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	Fn2039(m, b+264)
	a = m.M
	cN = ak
	iY = t
	goto ar
dK:
	iS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iS {
		goto u
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iT
	if iT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto u
l:
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto aE
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		a3 = az
		A = ak
		B = t
		S = cO
		goto q
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		a3 = az
		A = ak
		B = t
		S = cO
		goto q
	}
	jH = az
	jI = ak
	jJ = t
	jK = cO
	goto am
c8:
	if dQ == 0 {
		az = al
		goto l
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(r9) <= uint32(br) {
		az = al
		goto l
	}
	cQ = m.Env.Malloc(m, int32(7))
	a = m.M
	if cQ == 0 {
		goto dL
	}
	i3 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cQ)+3)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sb
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = m.Env.Malloc(m, int32(72))
	a = m.M
	if U == 0 {
		goto dM
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < i4 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = i4 + 1
dN:
	i5 = -1
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = i5
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = br
	*(*int64)(unsafe.Add(a, uint32(U)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = cQ
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(U))) = i5
	V = 0
	W = 1
	H = 1
	X = U
	goto e
c7:
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[6])))
	if !(0 < r8) {
		Fn224(m, bP)
		a = m.M
		az = al
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e1 {
		az = e1
		goto l
	}
	cP = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP
	if cP != 0 {
		az = cP
		goto l
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	az = cP
	goto l
dM:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if g == 0 {
		aA = ba
		aB = bb
		aC = bc
		aD = bd
		goto k
	}
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[6])))
	if 0 < sx {
		goto dO
	}
	Fn224(m, g)
	a = m.M
	aA = ba
	aB = bb
	aC = bc
	aD = bd
	goto k
c5:
	Fn1261(m, b+424)
	a = m.M
	ba = al
	bb = ak
	bc = t
	bd = e3
	goto E
dP:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	if al != 0 {
		goto dQ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+432))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+436))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(bQ) <= uint32(sd-t) {
		goto dR
	}
	cR = b + 116
	se = m.G0
	a8 = se - 16
	m.G0 = a8
	e4 = bQ + t
	if uint32(bQ) <= uint32(e4) {
		goto dS
	}
	jb = 0
	Fn257(m, jb, jb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn1268(m, b+424|4)
	a = m.M
	ba = al
	bb = ak
	bc = t
	bd = e3
	goto E
aF:
	if sc == 0 {
		goto dT
	}
	m.Env.Free(m, ja)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	ba = jt
	bb = ju
	bc = cU
	bd = cU
	goto E
aG:
	je = 72
	fa = ja
	fb = e8 + e9*je
	jf = bQ * je
	jg = e9
dU:
	base.MemoryCopy(m, b+600, fa, int32(72))
	jh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jh {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jh + 1
dV:
	Fn1314(m, b+528, d)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		goto aH
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	if jj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aH:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if jk == -1 {
		goto dW
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fc != jk {
		goto aI
	}
	sm = m.G0
	a9 = sm - 16
	m.G0 = a9
	fd = 4
	jl = *(*int32)(unsafe.Add(a, uint32(ay)))
	sn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jm = jl << 1
	if uint32(fd) < uint32(jm) {
		goto dX
	}
	fe = fd
dY:
	Fn259(m, a9+fd, jl, sn, fe, 8, 16)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if so != 1 {
		goto dZ
	}
	sp = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, sp, sq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	if bQ == 0 {
		jt = al
		ju = ak
		cU = t
		goto aF
	}
	e8 = ak
	e9 = t
	goto aG
d0:
	sk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e8 = sk
	e9 = sl
	goto aG
dS:
	e5 = 4
	jc = *(*int32)(unsafe.Add(a, uint32(cR)))
	sf = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	jd = jc << 1
	if uint32(e4) < uint32(jd) {
		goto d1
	}
	e6 = e4
d2:
	if uint32(e6) < uint32(e5) {
		goto d3
	}
	e7 = e6
d4:
	Fn259(m, a8+e5, jc, sf, e7, 8, 72)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if sg != 1 {
		goto d5
	}
	sh = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	si = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, sh, si)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	e6 = jd
	goto d2
d3:
	e7 = e5
	goto d4
d5:
	sj = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(cR))) = e7
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = sj
	m.G0 = a8 + 16
	goto d0
d6:
	jt = jq
	ju = e8
	cU = jr
	goto aF
aJ:
	cT = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jo
	jp = b + 528
	base.MemoryCopy(m, jp, b+600, cT)
	base.MemoryCopy(m, fb, jp, cT)
	jq = fb + cT
	jr = jg + 1
	js = jf + -72
	if js != 0 {
		fa = fa + cT
		fb = jq
		jf = js
		jg = jr
		goto dU
	}
	goto d6
dW:
	cS = m.Env.Malloc(m, int32(48))
	a = m.M
	if cS == 0 {
		goto dP
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cS))) = nP
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	jo = 1
	goto aJ
aI:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+660))
	jn = ss + fc<<4
	nM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(jn))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(jn)+8)) = nN
	jo = fc + 1
	goto aJ
dX:
	fe = jm
	goto dY
dZ:
	sr = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fe
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = sr
	m.G0 = a9 + 16
	goto aI
c6:
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jv {
		V = a7
		W = bS
		H = bv
		X = bR
		goto e
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jw
	if jw != 0 {
		V = a7
		W = bS
		H = bv
		X = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	V = a7
	W = bS
	H = bv
	X = bR
	goto e
dO:
	jx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jx {
		aA = ba
		aB = bb
		aC = bc
		aD = bd
		goto k
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jy
	if jy != 0 {
		aA = ba
		aB = bb
		aC = bc
		aD = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aA = ba
	aB = bb
	aC = bc
	aD = bd
	goto k
bU:
	Fn189(m, b+680)
	a = m.M
	jQ = cj
	goto bW
bR:
	t7 = m.G1
	Fn167(m, t7+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	be = lm
	D = ln
	E = lo
	Y = lp
	goto p
f:
	li = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < li {
		goto aL
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lj
	if lj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	lk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lk {
		dj = ab
		dk = ac
		cb = I
		dl = ad
		goto s
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ll
	if ll != 0 {
		dj = ab
		dk = ac
		cb = I
		dl = ad
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dj = ab
	dk = ac
	cb = I
	dl = ad
	goto s
m:
	le = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < le {
		goto aM
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lf
	if lf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	lg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lg {
		be = aJ
		D = aK
		E = aL
		Y = aM
		goto p
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lh
	if lh != 0 {
		be = aJ
		D = aK
		E = aL
		Y = aM
		goto p
	}
	lm = aJ
	ln = aK
	lo = aL
	lp = aM
	goto aK
aN:
	switch bi {
	case 0:
		goto d7
	default:
	case 2:
		goto d8
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oR
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t2
	bx = *(*int64)(unsafe.Add(a, uint32(b)+436))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		ab = bi
		ac = b3
		I = bx
		ad = b2
		goto f
	}
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[6])))
	if 0 < t4 {
		goto d9
	}
	Fn224(m, h)
	a = m.M
	ab = bi
	ac = b3
	I = bx
	ad = b2
	goto f
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		goto ea
	}
	Fn547(m, b+600, q, h, b0)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if tD == 0 {
		goto eb
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oK
	tE = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tE
	oL = *(*int64)(unsafe.Add(a, uint32(b)+612))
	tF = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ab = 1
	ac = an
	I = oL
	ad = tF
	goto f
ec:
	Fn1891(m, b+424, bq, b+380, l3)
	a = m.M
	kG = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if kH != -1 {
		bi = kH
		fI = kG
		goto aN
	}
	dc = kG
	goto aO
aP:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dF = base.I64_extend_i32_u(kD)
	fF = 0
	kE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kE {
		aN = fF
		aO = fE
		aq = dF
		aP = db
		goto c
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kF
	if kF != 0 {
		aN = fF
		aO = fE
		aq = dF
		aP = db
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aN = fF
	aO = fE
	aq = dF
	aP = db
	goto c
aQ:
	ku = 0
	an = base.B2i32(sS != ku) & base.B2i32(sT == -2)
	if an != 0 {
		goto ed
	}
	kv = ku
ee:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(kv)
	if dP&1 != 0 {
		goto ef
	}
	Fn1891(m, b+424, bq, b+380, l3)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if kw == -1 {
		dc = fD
		goto aO
	}
	bi = kw
	fI = fD
	goto aN
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fC
	Fn1887(m, b+152)
	a = m.M
	am = fz
	u = fA
	h = 0
	fD = fB
	goto aQ
eg:
	fz = fl
	fA = j6
	fB = c3
	fC = F + 72
	goto F
aR:
	ks = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ks {
		goto aS
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kt
	if kt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	if c9 != 0 {
		goto eh
	}
	tA = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tA
	oH = *(*int64)(unsafe.Add(a, uint32(fi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(fi)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oI
	Fn1268(m, b+116)
	a = m.M
	aN = 1
	aO = c9
	aq = dE
	aP = fy
	goto c
aT:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+84))
	tz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dE = oG
	fy = tz
	goto aR
ei:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oF
	goto aT
ej:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn1261(m, b+384)
	a = m.M
	aJ = be
	aK = D
	aL = E
	aM = Y
	goto m
ep:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oA
	tw = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tw
	oB = *(*int64)(unsafe.Add(a, uint32(b)+396))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ty = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ab = j2
	ac = ty
	I = oB
	ad = tx
	goto f
bS:
	Fn2039(m, b+264)
	a = m.M
	if E != 0 {
		db = D
		kD = E
		goto aP
	}
	if dR == 0 {
		kn = be
		goto eq
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(fv) < uint32(bs) {
		goto er
	}
	kn = fv
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fw + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fw + 42229
	tl = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if tl != 2 {
		goto es
	}
	tm = m.G1
	ko = tm + 604616
et:
	tq = *(*int32)(unsafe.Add(a, uint32(ko)))
	c9 = m.Env.PyObject_CallOneArg(m, tq, q)
	a = m.M
	if c9 == 0 {
		goto eu
	}
	dE = gn
	fy = D
	goto aR
bT:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = r
	Fn1891(m, b+384, dO, b+148, l3)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch j2 + 1 {
	case 0:
	case 1:
		goto ev
	default:
		goto ep
	case 3:
		goto eo
	}
	tk = *(*int32)(unsafe.Add(a, uint32(b)+388))
	am = D
	u = E
	h = tk
	fD = Y
	goto aQ
ev:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	j4 = j3 * 72
	j5 = c1 + j4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j5
	if j3 == 0 {
		fz = D
		fA = E
		fB = Y
		fC = c1
		goto F
	}
	c2 = 0
	fl = D
	j6 = E
	c3 = Y
ew:
	F = c1 + c2
	c4 = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if c4 == -2 {
		goto eg
	}
	ok = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(j1))) = ok
	sV = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(j1)+8)) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c4
	ol = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = om
	on = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = or
	bX = m.Env.Malloc(m, int32(5))
	a = m.M
	if bX == 0 {
		goto en
	}
	j7 = m.G1
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bX)+4)) = uint8(sW)
	sX = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(bX))) = sX
	if c4 == -1 {
		goto ex
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fm != c4 {
		goto aU
	}
	c5 = b + 480
	sY = m.G0
	bf = sY - 16
	m.G0 = bf
	fn = 4
	j8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	sZ = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	j9 = j8 << 1
	if uint32(fn) < uint32(j9) {
		goto ey
	}
	fo = fn
ez:
	Fn259(m, bf+fn, j8, sZ, fo, 8, 16)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if s0 != 1 {
		goto eA
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, s1, s2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	fz = c8
	fA = bZ
	fB = bZ
	fC = j5
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ka
	base.MemoryCopy(m, b+600, b+424, int32(72))
	kb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kb + 1
eC:
	Fn1314(m, b+528, e)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kc {
		goto aW
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kd
	if kd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aW:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if ke == -1 {
		goto eD
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fq != ke {
		goto aX
	}
	s5 = m.G0
	bg = s5 - 16
	m.G0 = bg
	fr = 4
	kf = *(*int32)(unsafe.Add(a, uint32(aH)))
	s6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	kg = kf << 1
	if uint32(fr) < uint32(kg) {
		goto eE
	}
	fs = fr
eF:
	Fn259(m, bg+fr, kf, s6, fs, 8, 16)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if s7 != 1 {
		goto eG
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, s8, s9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	bY = m.Env.Malloc(m, int32(48))
	a = m.M
	if bY == 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(bY))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	ka = 1
	goto aV
aU:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fp = s4 + fm<<4
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(fp))) = 21474836480
	ka = fm + 1
	goto aV
ey:
	fo = j9
	goto ez
eA:
	s3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fo
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = s3
	m.G0 = bf + 16
	goto aU
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ki
	base.MemoryCopy(m, b+528, b+600, int32(72))
	tc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c3 != tc {
		c8 = fl
		goto aZ
	}
	c7 = b + 116
	td = m.G0
	bh = td - 16
	m.G0 = bh
	ft = 4
	kj = *(*int32)(unsafe.Add(a, uint32(c7)))
	te = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	kk = kj << 1
	if uint32(ft) < uint32(kk) {
		goto eH
	}
	fu = ft
eI:
	Fn259(m, bh+ft, kj, te, fu, 8, 72)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if tf != 1 {
		goto eJ
	}
	tg = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	th = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn257(m, tg, th)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	c6 = m.Env.Malloc(m, int32(48))
	a = m.M
	if c6 == 0 {
		goto el
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(c6))) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	ki = 1
	goto aY
aX:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+660))
	kh = tb + fq<<4
	os = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(kh))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(kh)+8)) = ot
	ki = fq + 1
	goto aY
eE:
	fs = kg
	goto eF
eG:
	ta = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = fs
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ta
	m.G0 = bg + 16
	goto aX
aZ:
	kl = 72
	base.MemoryCopy(m, c8+Y*72+c2, b+528, kl)
	bZ = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	km = c2 + kl
	if j4 != km {
		c2 = km
		fl = c8
		j6 = bZ
		c3 = bZ
		goto ew
	}
	goto eB
eK:
	tj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c8 = tj
	goto aZ
eH:
	fu = kk
	goto eI
eJ:
	ti = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fu
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = ti
	m.G0 = bh + 16
	goto eK
eL:
	ow = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ox
	tu = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tu
	oy = *(*int64)(unsafe.Add(a, uint32(b)+612))
	tv = *(*int32)(unsafe.Add(a, uint32(b)+608))
	b4 = 1
	b5 = kn
	by = oy
	b6 = tv
	goto z
eu:
	Fn286(m, b+600)
	a = m.M
	tt = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if tt != 0 {
		goto ei
	}
	Fn189(m, b+80)
	a = m.M
	goto aT
er:
	da = m.Env.Malloc(m, int32(7))
	a = m.M
	if da == 0 {
		goto ek
	}
	kp = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(da)+3)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(da))) = ts
	fx = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = m.Env.Malloc(m, int32(72))
	a = m.M
	if Z == 0 {
		goto ej
	}
	kq = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kq {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = kq + 1
eM:
	kr = -1
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = kr
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = fv
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = bs
	*(*int64)(unsafe.Add(a, uint32(Z)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(Z))) = kr
	b4 = 0
	b5 = 1
	by = 1
	b6 = Z
	goto z
es:
	tn = m.G1
	Fn449(m, b+600, tn+604612, b+528)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if to != 0 {
		goto eL
	}
	tp = *(*int32)(unsafe.Add(a, uint32(b)+604))
	ko = tp
	goto et
eh:
	Fn1268(m, b+116)
	a = m.M
	aN = -1
	aO = c9
	aq = dE
	aP = fy
	goto c
ed:
	kv = jZ
	goto ee
ef:
	if u == 0 {
		goto ec
	}
	if h == 0 {
		goto v
	}
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[6])))
	if 0 < tC {
		goto eN
	}
	Fn224(m, h)
	a = m.M
v:
	kz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kz {
		goto a0
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kA
	if kA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	kB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kB {
		goto a1
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kC
	if kC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	Fn2039(m, b+264)
	a = m.M
	db = am
	kD = u
	goto aP
eN:
	kx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kx {
		goto v
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ky
	if ky != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto v
n:
	kL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kL {
		goto a2
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kM
	if kM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a2:
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kN {
		be = aI
		D = am
		E = u
		Y = dc
		goto p
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kO
	if kO != 0 {
		be = aI
		D = am
		E = u
		Y = dc
		goto p
	}
	lm = aI
	ln = am
	lo = u
	lp = dc
	goto aK
eb:
	if dQ == 0 {
		aI = an
		goto n
	}
	tI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(tI) <= uint32(br) {
		aI = an
		goto n
	}
	de = m.Env.Malloc(m, int32(7))
	a = m.M
	if de == 0 {
		goto eO
	}
	kI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(de)+3)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(de))) = tK
	fH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = m.Env.Malloc(m, int32(72))
	a = m.M
	if aa == 0 {
		goto eP
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < kJ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = kJ + 1
eQ:
	kK = -1
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = kK
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = br
	*(*int64)(unsafe.Add(a, uint32(aa)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = de
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(aa))) = kK
	ab = 0
	ac = 1
	I = 1
	ad = aa
	goto f
ea:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[6])))
	if !(0 < tH) {
		Fn224(m, b0)
		a = m.M
		aI = an
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fG {
		aI = fG
		goto n
	}
	dd = fG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = dd
	if dd != 0 {
		aI = dd
		goto n
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aI = dd
	goto n
eP:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if h == 0 {
		aJ = bl
		aK = bm
		aL = bn
		aM = bo
		goto m
	}
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[6])))
	if 0 < t6 {
		goto eR
	}
	Fn224(m, h)
	a = m.M
	aJ = bl
	aK = bm
	aL = bn
	aM = bo
	goto m
d8:
	Fn1261(m, b+424)
	a = m.M
	bl = an
	bm = am
	bn = u
	bo = fI
	goto G
eS:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	if an != 0 {
		goto eT
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+432))
	tL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(b1) <= uint32(tM-u) {
		goto eU
	}
	df = b + 116
	tN = m.G0
	bj = tN - 16
	m.G0 = bj
	fJ = b1 + u
	if uint32(b1) <= uint32(fJ) {
		goto eV
	}
	kQ = 0
	Fn257(m, kQ, kQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	Fn1268(m, b+424|4)
	a = m.M
	bl = an
	bm = am
	bn = u
	bo = fI
	goto G
a3:
	if tL == 0 {
		goto eW
	}
	m.Env.Free(m, kP)
	a = m.M
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	bl = k8
	bm = k9
	bn = di
	bo = di
	goto G
a4:
	kT = 72
	fP = kP
	fQ = fN + fO*kT
	kU = b1 * kT
	kV = fO
eX:
	base.MemoryCopy(m, b+600, fP, int32(72))
	kW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kW {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kW + 1
eY:
	Fn1314(m, b+528, e)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kX {
		goto a5
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kY
	if kY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a5:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if kZ == -1 {
		goto eZ
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fR != kZ {
		goto a6
	}
	tV = m.G0
	bk = tV - 16
	m.G0 = bk
	fS = 4
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	tW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	k1 = k0 << 1
	if uint32(fS) < uint32(k1) {
		goto e0
	}
	fT = fS
e1:
	Fn259(m, bk+fS, k0, tW, fT, 8, 16)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if tX != 1 {
		goto e2
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Fn257(m, tY, tZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	if b1 == 0 {
		k8 = an
		k9 = am
		di = u
		goto a3
	}
	fN = am
	fO = u
	goto a4
e3:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fN = tT
	fO = tU
	goto a4
eV:
	fK = 4
	kR = *(*int32)(unsafe.Add(a, uint32(df)))
	tO = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kS = kR << 1
	if uint32(fJ) < uint32(kS) {
		goto e4
	}
	fL = fJ
e5:
	if uint32(fL) < uint32(fK) {
		goto e6
	}
	fM = fL
e7:
	Fn259(m, bj+fK, kR, tO, fM, 8, 72)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if tP != 1 {
		goto e8
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn257(m, tQ, tR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	fL = kS
	goto e5
e6:
	fM = fK
	goto e7
e8:
	tS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(df))) = fM
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = tS
	m.G0 = bj + 16
	goto e3
e9:
	k8 = k5
	k9 = fN
	di = k6
	goto a3
a7:
	dh = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = k3
	k4 = b + 528
	base.MemoryCopy(m, k4, b+600, dh)
	base.MemoryCopy(m, fQ, k4, dh)
	k5 = fQ + dh
	k6 = kV + 1
	k7 = kU + -72
	if k7 != 0 {
		fP = fP + dh
		fQ = k5
		kU = k7
		kV = k6
		goto eX
	}
	goto e9
eZ:
	dg = m.Env.Malloc(m, int32(48))
	a = m.M
	if dg == 0 {
		goto eS
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(dg))) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	k3 = 1
	goto a7
a6:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	k2 = t1 + fR<<4
	oM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(k2))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(k2)+8)) = oN
	k3 = fR + 1
	goto a7
e0:
	fT = k1
	goto e1
e2:
	t0 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = fT
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = t0
	m.G0 = bk + 16
	goto a6
d9:
	la = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < la {
		ab = bi
		ac = b3
		I = bx
		ad = b2
		goto f
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lb
	if lb != 0 {
		ab = bi
		ac = b3
		I = bx
		ad = b2
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ab = bi
	ac = b3
	I = bx
	ad = b2
	goto f
eR:
	lc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lc {
		aJ = bl
		aK = bm
		aL = bn
		aM = bo
		goto m
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ld
	if ld != 0 {
		aJ = bl
		aK = bm
		aL = bn
		aM = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aJ = bl
	aK = bm
	aL = bn
	aM = bo
	goto m
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, kh, b, s, ki, kj, kk, bw, kl, km, kn, eQ, ko, kp, eR, bj int32
	var bY, kq, kr, ks, eS, eT, eU, kt, eV, ku, kv, eW, bk, bZ, kw, kx int32
	var ky, eX, b0, bx, kz, b1, kA, by, kB, kC, kD, kE, kF, b2, kG, bz int32
	var kH, kI, kJ, H, eY, eZ, bA, e0, c3, e1, kK, b3, b4, e2, kL, e3 int32
	var e4, kM, kN, kO, o, l, Y, bB, e5, e6, e7, e8, q, kP, c4, e9 int32
	var kQ, c5, kR, kS, kT, fa, kU, aJ, kV, kW, fb, kX, fc, c6, kY, fd int32
	var c7, fe, b5, c8, ff, fg, c9, fh, kZ, fi, fj, fk, bC, fl, fm, fn int32
	var fo, k, bl, b6, n, aK, aL, aM, bD, fp, fq, k0, k1, b7, bE, k2 int32
	var da, fr, fs, ft, fu, k3, fv, fw, fx, db, dc, dd, de, aN, df, dg int32
	var dh, bm, fy, b8, b9, k4, k5, fz, bn, k6, k7, k8, k9, la, fA, lb int32
	var fB, w, lc, ca, fC, fD, ld, le, aO, di, bo, cb, cc, cd, dj, lf int32
	var lg, lh, bF, li, lj, lk, ll, ce, fE, fF, lm, fG, aP, cf, cg, ln int32
	var lo, lp, lq, lr, fH, ls, fI, x, lt, lu, lv, lw, lx, an, F, aQ int32
	var fJ, fK, fL, ly, lz, lA, dk, fM, fN, ch, aR, aS, aT, aU, fO, fP int32
	var dl, dm, dn, fQ, bp, ci, bq, br, bs, lB, fR, fS, cj, fT, fU, fV int32
	var lC, lD, lE, lF, lG, lH, fW, fX, lI, aV, bG, bH, bI, t, do, fY int32
	var lJ, fZ, f0, lK, lL, lM, lN, lO, lP, lQ, aW, f1, f2, f3, ck, lR int32
	var lS, lT, lU, lV, f4, lW, f5, y, lX, f6, f7, lY, dp, lZ, cl, l4 int32
	var aX, dq, f8, l5, f9, dr, ga, l6, l7, l8, l9, ma, mb, mc, bJ, gb int32
	var cm, bK, ds, md, cn, me, aY, dt, gc, mf, gd, du, mg, mh, mi, mj int32
	var mk, I, ge, bL, gf, ml, mm, gg, gh, gi, co, gj, cp, mn, mo, mp int32
	var mq, mr, gk, ms, gl, z, mt, gm, gn, mu, mv, gp, bM, mw, cq, cr int32
	var mx, aZ, dv, gq, dw, gr, my, gs, dx, dy, mz, mA, mB, mC, mD, mE int32
	var mF, gt, dz, gu, dA, dB, gv, gw, gx, cs, gy, gz, mG, mH, gA, gB int32
	var gC, gD, gE, mI, mJ, dC, gF, mK, mL, gG, bt, bN, dD, mM, ct, mN int32
	var a0, dE, gH, mO, gI, dF, mP, mQ, mR, mS, mT, J, gJ, gK, gL, mU int32
	var dG, mV, cu, mW, a1, dH, gM, mX, gN, dI, gO, mY, mZ, m0, m1, m2 int32
	var m3, gP, bO, m4, cv, cw, m5, a2, dJ, gQ, dK, gR, m6, gS, dL, dM int32
	var m7, m8, m9, na, nb, nc, nd, gT, dN, gU, dO, dP, gV, gW, gX, dQ int32
	var ne, a3, dR, gY, nf, gZ, dS, ng, nh, ni, nj, nk, g0, cx, g1, cy int32
	var g2, g3, g4, g5, nl, nm, nn, no, g6, g7, g8, g9, dT, np, cz, nq int32
	var a4, dU, ha, nr, hb, dV, ns, nt, nu, nv, nw, Q, nx, cA, hc, hd int32
	var he, a5, dW, hf, cB, hg, dX, bP, bQ, hh, hi, hj, dY, dZ, ny, d0 int32
	var nz, nA, d1, nB, cC, nC, a6, d2, hk, nD, hl, d3, hm, nE, nF, nG int32
	var nH, nI, nJ, hn, bR, nK, cD, cE, nL, a7, d4, ho, d5, hp, nM, hq int32
	var d6, d7, nN, nO, nP, nQ, nR, nS, nT, d8, hr, hs, d9, ea, ht, hu int32
	var hv, eb, nU, a8, ec, hw, nV, hx, ed, nW, nX, nY, nZ, n0, hy, cF int32
	var hz, cG, hA, hB, hC, hD, n1, hE, ee, hF, ef, hG, cH, R, bS, cI int32
	var n2, cJ, n3, a9, eg, hH, n4, hI, eh, n5, n6, n7, n8, hJ, hK, K int32
	var hL, cK, ei, ej, hM, ek, el, hN, cL, bT, n9, cM, oa, ba, em, hO int32
	var ob, hP, en, oc, od, oe, of, og, eo, L, hQ, ep, hR, N, cN, oh int32
	var hS, oi, hT, hU, bu, hV, oj, hW, ok, hX, ol, eq, om, on, r, hY int32
	var v, hZ, h0, oo, er, h1, h2, p, bU, G, op, h3, h4, h5, oq, h6 int32
	var h7, or, h8, os, ot, ou, cO, h9, ov, ow, ox, ia, es, oy, cP, oz int32
	var bb, et, ib, oA, ic, eu, oB, oC, oD, oE, oF, id, ie, ig, oG, ih int32
	var oH, oI, oJ, cQ, oK, ii, cR, oL, ij, ik, D, il, im, oM, in, ev int32
	var oN, cS, oO, bc, ew, io, oP, ip, ex, oQ, oR, oS, oT, ey, oU, iq int32
	var cT, ir, cU, oV, is, it, E, iu, iv, oW, iw, ix, bV, ez, oX, cV int32
	var oY, bd, eA, iy, oZ, iz, eB, o0, o1, o2, o3, eC, o4, iA, eD, iB int32
	var iC, iD, iE, iF, o5, ao, o6, iG, iH, iI, iJ, eE, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, o7, iT, o8, iU, o9, ap, pa, pb, c, A, B int32
	var C, u, pc, iV, pd, pe, pf, cW, pg, ph, pi, iW, pj, pk, eF, pl int32
	var S, iX, iY, pm, pn, po, eG, pp, pq, pr, iZ, i0, eH, i1, ps, i2 int32
	var i3, i4, i5, eI, i6, pt, cX, pu, i7, i8, i9, pv, pw, px, py, ja int32
	var jb, pz, pA, jc, jd, pB, pC, pD, je, jf, pE, pF, pG, jg, jh, pH int32
	var pI, ji, jj, jk, jl, T, be, bf, bg, bh, jm, jn, eJ, jo, pJ, jp int32
	var jq, cY, jr, js, O, aq, ar, as, eK, jt, pK, ju, jv, eL, eM, eN int32
	var eO, P, at, au, jw, jx, eP, jy, pL, cZ, pM, jz, jA, jB, pN, Z int32
	var aa, ab, jC, jD, jE, jF, jG, jH, av int32
	var pO, jI, jJ, jK, jL, jM, bW, bX, d, e, f, g, h, i, j, ac int64
	var aw, ad, c0, jN, ae, ax, jO, af, ay, U, ag, c1, az, c2, jP, ah int64
	var aA, jQ, ai, aB, V, aC, aj, aD, ak, aE, W, aF, al, aG, am, aH int64
	var X, aI, pP, pQ, pR, pS, pT, pU, bv, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int64
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx int64
	var qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN int64
	var qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int64
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, jR, jS, jT, jU, rd, re, rf int64
	var rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv int64
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int64
	var rM, rN, jV, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg int64
	var sh, jW, jX, jY, jZ, si, sj, sk, sl, sm, j0, j1, j2, j3, sn, so int64
	var sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, j4, sW, j5, j6, j7, j8, sX, sY, sZ, s0, s1, j9, ka, kb, kc int64
	var s2, s3, s4, s5, kd, ke, kf, kg, s6, s7, s8, s9, ta, tb, tc, td int64
	var te int64
	_, _ = k4, op
	bi = 0
	kh = m.G0
	b = kh - 528
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bi)
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	ki = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+87)))
	if kj&32 != 0 {
		goto aX
	}
	kk = m.G14
	bw = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < bw {
		goto q
	}
	kl = m.G14
	*(*int32)(unsafe.Add(a, uint32(kl))) = bw + 1
	if bw == 1073741823 {
		goto q
	}
	km = m.G14
	*(*int32)(unsafe.Add(a, uint32(km))) = bw
	if bw != 0 {
		goto q
	}
	kn = m.G14
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
q:
	eQ = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[29]))))
	if ko != 3 {
		goto aY
	}
	eS = eQ + 509092
aZ:
	eT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT == eU {
		goto K
	}
	kt = m.Env.PyType_IsSubtype(m, eT, eU)
	a = m.M
	if kt != 0 {
		goto K
	}
	eV = m.G1
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[29]))))
	if ku != 3 {
		goto a0
	}
	eX = eV + 509092
a1:
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)))
	bx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= bx {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = bx + 1
	if bx == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	kz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(kz)+84))
	if b1&67108864 != 0 {
		goto a2
	}
	kA = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741824 <= by {
		b2 = b1
		goto s
	}
	kB = m.G16
	*(*int32)(unsafe.Add(a, uint32(kB))) = by + 1
	if by == 1073741823 {
		b2 = b1
		goto s
	}
	kC = m.G16
	*(*int32)(unsafe.Add(a, uint32(kC))) = by
	if by != 0 {
		b2 = b1
		goto s
	}
	kD = m.G16
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	b2 = kF
s:
	if b2&33554432 != 0 {
		goto a3
	}
	kG = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741824 <= bz {
		goto t
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = bz + 1
	if bz == 1073741823 {
		goto t
	}
	kI = m.G5
	*(*int32)(unsafe.Add(a, uint32(kI))) = bz
	if bz != 0 {
		goto t
	}
	kJ = m.G5
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
t:
	H = m.Env.Malloc(m, int32(72))
	a = m.M
	if H == 0 {
		goto a4
	}
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s
	eZ = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	pO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = pO
	bA = m.G1
	jI = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jI
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	av = b
c:
	m.G0 = av + 528
	return
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(Y) {
		goto L
	}
	bB = Y << 2
	if 2147483645 <= uint32(bB) {
		goto L
	}
	if bB != 0 {
		goto a6
	}
	e6 = 4
	e7 = 0
a7:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == e8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	kP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[9])))
	if e9 != 0 {
		c5 = e9
		goto a9
	}
	kQ = Fn267(m)
	a = m.M
	c5 = kQ
a9:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(c5)))
	fa = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[10])))
	if fa != 0 {
		aJ = fa
		goto ba
	}
	kU = Fn268(m)
	a = m.M
	aJ = kU
ba:
	kV = *(*int32)(unsafe.Add(a, uint32(kS)+12))
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, kT)
	a = m.M
	fb = 8
	bW = *(*int64)(unsafe.Add(a, uint32(aJ+fb)))
	bX = bW ^ base.I64_extend_i32_u(kW)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	ac = -6364136223846793006
	aw = (bX<<(uint(d)%64) | bX&e<<(uint(f)%64) | (bX&g<<(uint(h)%64) | bX&i<<(uint(j)%64)) | (int64(uint64(bW)>>(uint(j)%64))&i | int64(uint64(bW)>>(uint(h)%64))&g | (int64(uint64(bW)>>(uint(f)%64))&e | int64(uint64(bW)>>(uint(d)%64))))) * ac
	ad = 3278503208170049880
	c0 = aw<<(uint(d)%64) | aw&e<<(uint(f)%64) | (aw&g<<(uint(h)%64) | aw&i<<(uint(j)%64)) | (int64(uint64(aw)>>(uint(j)%64))&i | int64(uint64(aw)>>(uint(h)%64))&g | (int64(uint64(aw)>>(uint(f)%64))&e | int64(uint64(aw)>>(uint(d)%64)))) ^ bX*ad
	jN = *(*int64)(unsafe.Add(a, uint32(aJ)+56))
	ae = c0 ^ jN
	ax = (ae<<(uint(d)%64) | ae&e<<(uint(f)%64) | (ae&g<<(uint(h)%64) | ae&i<<(uint(j)%64)) | (int64(uint64(ae)>>(uint(j)%64))&i | int64(uint64(ae)>>(uint(h)%64))&g | (int64(uint64(ae)>>(uint(f)%64))&e | int64(uint64(ae)>>(uint(d)%64))))) * ac
	jO = *(*int64)(unsafe.Add(a, uint32(aJ)+32))
	af = ae*ad ^ (ax<<(uint(d)%64) | ax&e<<(uint(f)%64) | (ax&g<<(uint(h)%64) | ax&i<<(uint(j)%64)) | (int64(uint64(ax)>>(uint(j)%64))&i | int64(uint64(ax)>>(uint(h)%64))&g | (int64(uint64(ax)>>(uint(f)%64))&e | int64(uint64(ax)>>(uint(d)%64))))) ^ jO
	ay = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * ac
	U = ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64)))) ^ af*ad
	ag = *(*int64)(unsafe.Add(a, uint32(aJ)))
	c1 = ag ^ -1
	az = (U<<(uint(d)%64) | U&e<<(uint(f)%64) | (U&g<<(uint(h)%64) | U&i<<(uint(j)%64)) | (int64(uint64(U)>>(uint(j)%64))&i | int64(uint64(U)>>(uint(h)%64))&g | (int64(uint64(U)>>(uint(f)%64))&e | int64(uint64(U)>>(uint(d)%64))))) * c1
	c2 = ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_rotl(az<<(uint(d)%64)|az&e<<(uint(f)%64)|(az&g<<(uint(h)%64)|az&i<<(uint(j)%64))|(int64(uint64(az)>>(uint(j)%64))&i|int64(uint64(az)>>(uint(h)%64))&g|(int64(uint64(az)>>(uint(f)%64))&e|int64(uint64(az)>>(uint(d)%64))))^U*c2, U)
	jP = *(*int64)(unsafe.Add(a, uint32(aJ)+48))
	ah = c0 ^ jP
	aA = (ah<<(uint(d)%64) | ah&e<<(uint(f)%64) | (ah&g<<(uint(h)%64) | ah&i<<(uint(j)%64)) | (int64(uint64(ah)>>(uint(j)%64))&i | int64(uint64(ah)>>(uint(h)%64))&g | (int64(uint64(ah)>>(uint(f)%64))&e | int64(uint64(ah)>>(uint(d)%64))))) * ac
	jQ = *(*int64)(unsafe.Add(a, uint32(aJ)+40))
	ai = ah*ad ^ (aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64))))) ^ jQ
	aB = (ai<<(uint(d)%64) | ai&e<<(uint(f)%64) | (ai&g<<(uint(h)%64) | ai&i<<(uint(j)%64)) | (int64(uint64(ai)>>(uint(j)%64))&i | int64(uint64(ai)>>(uint(h)%64))&g | (int64(uint64(ai)>>(uint(f)%64))&e | int64(uint64(ai)>>(uint(d)%64))))) * ac
	V = aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64)))) ^ ai*ad
	aC = (V<<(uint(d)%64) | V&e<<(uint(f)%64) | (V&g<<(uint(h)%64) | V&i<<(uint(j)%64)) | (int64(uint64(V)>>(uint(j)%64))&i | int64(uint64(V)>>(uint(h)%64))&g | (int64(uint64(V)>>(uint(f)%64))&e | int64(uint64(V)>>(uint(d)%64))))) * c1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = base.I64_rotl(aC<<(uint(d)%64)|aC&e<<(uint(f)%64)|(aC&g<<(uint(h)%64)|aC&i<<(uint(j)%64))|(int64(uint64(aC)>>(uint(j)%64))&i|int64(uint64(aC)>>(uint(h)%64))&g|(int64(uint64(aC)>>(uint(f)%64))&e|int64(uint64(aC)>>(uint(d)%64))))^V*c2, V)
	aj = c0 ^ jQ
	aD = (aj<<(uint(d)%64) | aj&e<<(uint(f)%64) | (aj&g<<(uint(h)%64) | aj&i<<(uint(j)%64)) | (int64(uint64(aj)>>(uint(j)%64))&i | int64(uint64(aj)>>(uint(h)%64))&g | (int64(uint64(aj)>>(uint(f)%64))&e | int64(uint64(aj)>>(uint(d)%64))))) * ac
	ak = jN ^ (aj*ad ^ (aD<<(uint(d)%64) | aD&e<<(uint(f)%64) | (aD&g<<(uint(h)%64) | aD&i<<(uint(j)%64)) | (int64(uint64(aD)>>(uint(j)%64))&i | int64(uint64(aD)>>(uint(h)%64))&g | (int64(uint64(aD)>>(uint(f)%64))&e | int64(uint64(aD)>>(uint(d)%64))))))
	aE = (ak<<(uint(d)%64) | ak&e<<(uint(f)%64) | (ak&g<<(uint(h)%64) | ak&i<<(uint(j)%64)) | (int64(uint64(ak)>>(uint(j)%64))&i | int64(uint64(ak)>>(uint(h)%64))&g | (int64(uint64(ak)>>(uint(f)%64))&e | int64(uint64(ak)>>(uint(d)%64))))) * ac
	W = aE<<(uint(d)%64) | aE&e<<(uint(f)%64) | (aE&g<<(uint(h)%64) | aE&i<<(uint(j)%64)) | (int64(uint64(aE)>>(uint(j)%64))&i | int64(uint64(aE)>>(uint(h)%64))&g | (int64(uint64(aE)>>(uint(f)%64))&e | int64(uint64(aE)>>(uint(d)%64)))) ^ ak*ad
	aF = (W<<(uint(d)%64) | W&e<<(uint(f)%64) | (W&g<<(uint(h)%64) | W&i<<(uint(j)%64)) | (int64(uint64(W)>>(uint(j)%64))&i | int64(uint64(W)>>(uint(h)%64))&g | (int64(uint64(W)>>(uint(f)%64))&e | int64(uint64(W)>>(uint(d)%64))))) * c1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_rotl(aF<<(uint(d)%64)|aF&e<<(uint(f)%64)|(aF&g<<(uint(h)%64)|aF&i<<(uint(j)%64))|(int64(uint64(aF)>>(uint(j)%64))&i|int64(uint64(aF)>>(uint(h)%64))&g|(int64(uint64(aF)>>(uint(f)%64))&e|int64(uint64(aF)>>(uint(d)%64))))^W*c2, W)
	al = c0 ^ jO
	aG = (al<<(uint(d)%64) | al&e<<(uint(f)%64) | (al&g<<(uint(h)%64) | al&i<<(uint(j)%64)) | (int64(uint64(al)>>(uint(j)%64))&i | int64(uint64(al)>>(uint(h)%64))&g | (int64(uint64(al)>>(uint(f)%64))&e | int64(uint64(al)>>(uint(d)%64))))) * ac
	am = jP ^ (al*ad ^ (aG<<(uint(d)%64) | aG&e<<(uint(f)%64) | (aG&g<<(uint(h)%64) | aG&i<<(uint(j)%64)) | (int64(uint64(aG)>>(uint(j)%64))&i | int64(uint64(aG)>>(uint(h)%64))&g | (int64(uint64(aG)>>(uint(f)%64))&e | int64(uint64(aG)>>(uint(d)%64))))))
	aH = (am<<(uint(d)%64) | am&e<<(uint(f)%64) | (am&g<<(uint(h)%64) | am&i<<(uint(j)%64)) | (int64(uint64(am)>>(uint(j)%64))&i | int64(uint64(am)>>(uint(h)%64))&g | (int64(uint64(am)>>(uint(f)%64))&e | int64(uint64(am)>>(uint(d)%64))))) * ac
	X = aH<<(uint(d)%64) | aH&e<<(uint(f)%64) | (aH&g<<(uint(h)%64) | aH&i<<(uint(j)%64)) | (int64(uint64(aH)>>(uint(j)%64))&i | int64(uint64(aH)>>(uint(h)%64))&g | (int64(uint64(aH)>>(uint(f)%64))&e | int64(uint64(aH)>>(uint(d)%64)))) ^ am*ad
	aI = (X<<(uint(d)%64) | X&e<<(uint(f)%64) | (X&g<<(uint(h)%64) | X&i<<(uint(j)%64)) | (int64(uint64(X)>>(uint(j)%64))&i | int64(uint64(X)>>(uint(h)%64))&g | (int64(uint64(X)>>(uint(f)%64))&e | int64(uint64(X)>>(uint(d)%64))))) * c1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_rotl(aI<<(uint(d)%64)|aI&e<<(uint(f)%64)|(aI&g<<(uint(h)%64)|aI&i<<(uint(j)%64))|(int64(uint64(aI)>>(uint(j)%64))&i|int64(uint64(aI)>>(uint(h)%64))&g|(int64(uint64(aI)>>(uint(f)%64))&e|int64(uint64(aI)>>(uint(d)%64))))^X*c2, X)
	Fn293(m, b+448, fb, c4)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pU
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if fc == 2 {
		goto bb
	}
	c6 = fc
bc:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if fd == 2 {
		goto bd
	}
	c7 = fd
be:
	if c7&3 == 2 {
		goto M
	}
	fe = 1
	if c7&fe != 0 {
		goto M
	}
	if c6&1 != 0 {
		bC = fe
		goto N
	}
	b5 = m.Env.Malloc(m, int32(8))
	a = m.M
	if b5 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 73
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b5
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ff
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fg + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fg + 493680
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c9 == c8 {
		goto O
	}
	fh = c9 << 3
	if fh+c9 == -17 {
		goto O
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, kZ-fh+-8)
	a = m.M
O:
	Fn1268(m, b+12)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		P = b
		at = o
		au = l
		goto f
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj == 0 {
		eL = b
		eM = o
		eN = l
		eO = q
		goto u
	}
	P = b
	at = o
	au = l
f:
	jw = *(*int32)(unsafe.Add(a, uint32(P)+264))
	jx = *(*int32)(unsafe.Add(a, uint32(P)+268))
	if jx == 0 {
		goto bg
	}
	eP = jw
	jy = jx
bh:
	pL = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(eP)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[6])))
	if 0 < pM {
		goto bi
	}
	Fn224(m, cZ)
	a = m.M
v:
	jB = jy + -1
	if jB != 0 {
		eP = eP + 4
		jy = jB
		goto bh
	}
bg:
	pN = *(*int32)(unsafe.Add(a, uint32(P)+260))
	if pN == 0 {
		Z = P
		aa = at
		ab = au
		goto j
	}
	m.Env.Free(m, jw)
	a = m.M
	Z = P
	aa = at
	ab = au
j:
	if aa == 0 {
		goto w
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jC {
		goto w
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jD
	if jD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ab == 0 {
		av = Z
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jE {
		av = Z
		goto c
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jF
	if jF != 0 {
		av = Z
		goto c
	}
	jG = Z
	jH = ab
bj:
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
	av = jG
	goto c
a4:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	kO = m.G1
	Fn225(m, b+456, kO+41751, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	kN = m.G1
	Fn225(m, b+456, kN+41751, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	e4 = m.Env.PyList_AsTuple(m, s)
	a = m.M
	if e4 == 0 {
		goto bm
	}
	o = e4
	l = 0
	goto e
a2:
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e3 + 1
bn:
	o = s
	l = 0
	goto e
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < e1 {
		b3 = c3
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = e1 + 1
	kK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = kK
bo:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b4 != 0 {
		goto bp
	}
	o = b3
	l = 0
	goto e
aX:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e0 + 1
bq:
	o = bi
	l = s
	goto e
aY:
	kp = m.G0
	eR = 16
	bj = kp - eR
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 0
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bY + 511480
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bY + 509036
	kq = m.G2
	Fn196(m, b+448, bY+509052, kq+1, bY+41751, 10, bj+4)
	a = m.M
	m.G0 = bj + eR
	kr = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if kr != 0 {
		goto bl
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+452))
	eS = ks
	goto aZ
a0:
	kv = m.G0
	eW = 16
	bk = kv - eW
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = 0
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bZ + 511480
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bZ + 509036
	kw = m.G2
	Fn196(m, b+448, bZ+509052, kw+1, bZ+41751, 10, bk+4)
	a = m.M
	m.G0 = bk + eW
	kx = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if kx != 0 {
		goto bk
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+452))
	eX = ky
	goto a1
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < e2 {
		o = b3
		l = b4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = e2 + 1
	kL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = b3
	l = kL
	goto e
bm:
	kM = m.G1
	Fn167(m, kM+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	P = eL
	at = eM
	au = eN
	goto f
g:
	eK = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if eK == 0 {
		goto P
	}
	jt = eK << 3
	if jt+eK == -17 {
		goto P
	}
	pK = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.Env.Free(m, pK-jt+-8)
	a = m.M
P:
	Fn1268(m, O+12)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ju {
		P = O
		at = aq
		au = ar
		goto f
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jv
	if jv != 0 {
		P = O
		at = aq
		au = ar
		goto f
	}
	eL = O
	eM = aq
	eN = ar
	eO = as
	goto u
h:
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = f0
	if cY == 0 {
		O = b
		aq = o
		ar = l
		as = q
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jr {
		O = b
		aq = o
		ar = l
		as = q
		goto g
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = js
	if js != 0 {
		O = b
		aq = o
		ar = l
		as = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	O = b
	aq = o
	ar = l
	as = q
	goto g
d:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	if l == 0 {
		c = b
		A = o
		B = l
		C = q
		u = N
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cN) <= uint32(oh) {
		c = b
		A = o
		B = l
		C = q
		u = N
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	oi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cN != oi {
		goto Q
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	hU = b + 436
	bu = b + 464
	hV = b + 244
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	hW = 1
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	hX = l
bt:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ol == -1 {
		goto bu
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eq
	om = m.Env.PyDict_Next(m, hX, b+164, b+376, b+448)
	a = m.M
	if om == eq {
		goto bv
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = on + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+376))
	hY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hY + 1
bw:
	v = *(*int32)(unsafe.Add(a, uint32(b)+448))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hZ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hZ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	h0 = 1
	Fn1967(m, b+272, b+176, h0, 0)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	switch oo + h0 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sI
bA:
	iG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iG {
		goto R
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iH
	if iH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	iI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iI {
		goto S
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iJ
	if iJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	iK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < iK {
		T = b
		be = o
		bf = l
		bg = q
		bh = N
		goto n
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = iL
	if iL != 0 {
		T = b
		be = o
		bf = l
		bg = q
		bh = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	T = b
	be = o
	bf = l
	bg = q
	bh = N
n:
	jm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jm {
		goto T
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jn
	if jn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if eJ == 0 {
		goto U
	}
	jo = eJ << 3
	if jo+eJ == -17 {
		goto U
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.Env.Free(m, pJ-jo+-8)
	a = m.M
U:
	Fn1268(m, T+12)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jp {
		P = T
		at = be
		au = bf
		goto f
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jq
	if jq != 0 {
		P = T
		at = be
		au = bf
		goto f
	}
	eL = T
	eM = be
	eN = bf
	eO = bg
	goto u
bB:
	if Y == 0 {
		ee = 1
		hF = dW
		goto bC
	}
	ee = Y + 1
	hF = dW + Y<<2
bC:
	ef = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hG {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hG + 1
bD:
	cH = m.Env.Malloc(m, int32(48))
	a = m.M
	if cH == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = 2
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = base.I64_extend_i32_u(Y)
	R = b + 456
	bS = m.G1
	rT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(R))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = rX
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cI != n2 {
		goto W
	}
	cJ = b + 12
	n3 = m.G0
	a9 = n3 - 16
	m.G0 = a9
	eg = 4
	hH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	n4 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	hI = hH << 1
	if uint32(eg) < uint32(hI) {
		goto bE
	}
	eh = eg
bF:
	Fn259(m, a9+eg, hH, n4, eh, 8, 72)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if n5 != 1 {
		goto bG
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, n6, n7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	hE = m.G1
	Fn217(m, hE+202154, 35, hE+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn194(m, 4, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	e5 = m.Env.Malloc(m, bB)
	a = m.M
	if e5 == 0 {
		goto bH
	}
	e6 = e5
	e7 = Y
	goto a7
a8:
	n1 = m.G1
	Fn167(m, n1+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	c6 = kX
	goto bc
bf:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if c4 == 0 {
		goto X
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fm = 1
	fn = bC & fm
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	k = b + 456
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	b6 = b + 504
	n = fl
	bv = 0
	aK = bi
	aL = bi
	aM = bi
	bD = bi
bI:
	fp = 0
	if o == fp {
		b7 = fp
		goto Y
	}
	fq = 0
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+76)))
	if k0 == fq {
		b7 = fq
		goto Y
	}
	k1 = Fn1988(m, o, base.I32_wrap_i64(bv))
	a = m.M
	b7 = k1
Y:
	bE = 0
	if l == bE {
		aV = bE
		bG = aK
		bH = aL
		bI = aM
		t = bD
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if k2 == 2 {
		aV = bE
		bG = aK
		bH = aL
		bI = aM
		t = bD
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(da) < 2 {
		goto bJ
	}
	fr = n + 32
	fs = 0
	ft = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fu = base.B2i32(fn == fs) & base.B2i32(ft != fs)
	if uint32(bC) < 2 {
		bp = fr
		ci = fu
		bq = aK
		br = aL
		bs = aM
		goto o
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	db = ft
	dc = fr
	dd = fu
	de = k3
bK:
	if db == 0 {
		bp = dc
		ci = dd
		bq = aK
		br = aL
		bs = aM
		goto o
	}
	aN = de
	df = aK
	dg = aL
	dh = aM
bL:
	bm = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy + 1
bM:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b8
	b9 = m.Env.PyDict_GetItemRef(m, l, bm, b+376)
	a = m.M
	k4 = base.B2i32(b9 < b8)
	if b9 < b8 {
		goto bN
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if b9 != 0 {
		goto bO
	}
	fz = 0
bP:
	ca = fz
Z:
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto aa
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aa:
	if b9 < b8 {
		goto bQ
	}
	if ca == 0 {
		dl = df
		dm = dg
		dn = dh
		goto ab
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	le = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = ca
	di = ld << 4
	bo = le
	cb = df
	cc = dg
	cd = dh
bR:
	if di == 0 {
		fS = aO
		cj = aN
		fT = cb
		fU = cc
		fV = cd
		goto ac
	}
	dj = 0
	lf = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+87)))
	if lg&16 != 0 {
		aR = dj
		aS = cb
		aT = cc
		aU = cd
		goto i
	}
	lh = m.G6
	bF = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < bF {
		goto x
	}
	li = m.G6
	*(*int32)(unsafe.Add(a, uint32(li))) = bF + 1
	if bF == 1073741823 {
		goto x
	}
	lj = m.G6
	*(*int32)(unsafe.Add(a, uint32(lj))) = bF
	if bF != 0 {
		goto x
	}
	lk = m.G6
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
x:
	ll = *(*int32)(unsafe.Add(a, uint32(bo)))
	switch ll {
	default:
	case 1:
		goto bS
	case 2:
		goto bT
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	fE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fE {
		aP = ce
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fE + 1
	aP = ce
y:
	cf = m.Env.PyObject_GetItem(m, aO, aP)
	a = m.M
	if cf != 0 {
		an = cb
		F = cc
		aQ = cd
		goto ad
	}
	cg = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cg == 0 {
		goto bU
	}
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[2])))
	if lp == 2 {
		goto bV
	}
	Fn187(m, b+527)
	a = m.M
bV:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[3])))
	if lo != lr {
		goto bW
	}
	Fn193(m, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if c6&1 != 0 {
		goto bX
	}
	fk = 2
bY:
	bC = fk
	goto N
bd:
	c7 = kY
	goto be
bX:
	fk = 3
	goto bY
X:
	if o == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(a5) <= uint32(Y) {
		goto d
	}
	dW = o + 16
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hf == 0 {
		goto bB
	}
	cB = b + 504
	hg = 0
	dX = hg
	bP = Y
	bQ = hg
bZ:
	if bP != 0 {
		goto b0
	}
	if uint32(a5) <= uint32(bQ) {
		goto d
	}
	dY = dX
	dZ = bQ
b1:
	ny = *(*int32)(unsafe.Add(a, uint32(dW+dZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ny
	Fn1891(m, b+184, hf+8, b+72, l3)
	a = m.M
	d0 = 1
	nz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch nz + d0 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rS
	O = b
	aq = o
	ar = l
	as = q
	goto g
l:
	do = *(*int32)(unsafe.Add(a, uint32(n)+56))
	fY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= fY {
		fZ = do
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fY + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+56))
	fZ = lJ
b4:
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = fZ
	if b7 == 0 {
		goto b5
	}
	if aV != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	lK = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1891(m, b+184, lK+8, b+72, l3)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch lL + 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rB
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ql
	lI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lI
	O = b
	aq = o
	ar = l
	as = q
	goto g
bQ:
	qg = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qi
	lG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fW = lH
	fX = aN
	goto ae
b9:
	qd = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qf
	lE = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	fW = lF
	fX = bp
	goto ae
ac:
	lC = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	lD = *(*int32)(unsafe.Add(a, uint32(cj+20)))
	Fn1960(m, b+24, lC, lD)
	a = m.M
	aV = cj
	bG = fT
	bH = fU
	bI = fV
	t = fS
	goto l
o:
	if ci != 0 {
		aV = bE
		bG = bq
		bH = br
		bI = bs
		t = bD
		goto l
	}
	Fn613(m, b+448, bp, l)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if lB != 0 {
		goto b9
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if fR == 0 {
		aV = bE
		bG = bq
		bH = br
		bI = bs
		t = bD
		goto l
	}
	fS = fR
	cj = bp
	fT = bq
	fU = br
	fV = bs
	goto ac
bJ:
	fv = n + 32
	fw = 0
	fx = base.B2i32(fn == fw) & base.B2i32(da != fw)
	if uint32(bC) < 2 {
		bp = fv
		ci = fx
		bq = aK
		br = aL
		bs = aM
		goto o
	}
	db = da
	dc = fv
	dd = fx
	de = n + 4
	goto bK
ca:
	bp = dc
	ci = dd
	bq = dl
	br = dm
	bs = dn
	goto o
bN:
	bn = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bn == 0 {
		goto cb
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[2])))
	if k8 == 2 {
		goto cc
	}
	Fn187(m, b+527)
	a = m.M
cc:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[3])))
	if k7 == la {
		goto cd
	}
	fA = 0
	lb = m.G0
	fB = 48
	w = lb - fB
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(fA)
	lc = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(lc)
	Fn3039(m, w+36, w+47)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = pY
	m.G0 = w + fB
	pZ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p2
	ca = bn
	goto Z
bO:
	fz = k5
	goto bP
cd:
	Fn193(m, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	Fn189(m, b+184)
	a = m.M
	ca = bn
	goto Z
ab:
	fQ = aN + 24
	if fQ != de+db*24 {
		aN = fQ
		df = dl
		dg = dm
		dh = dn
		goto bL
	}
	goto ca
ce:
	dl = aS
	dm = aT
	dn = aU
	goto ab
i:
	fO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fO {
		goto af
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fP
	if fP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	if aR != 0 {
		aO = aR
		di = di + -16
		bo = bo + 16
		cb = aS
		cc = aT
		cd = aU
		goto bR
	}
	goto ce
ad:
	fJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	if cf == 0 {
		goto cf
	}
	aR = cf
	aS = an
	aT = F
	aU = aQ
	goto i
cg:
	lx = m.G1
	Fn167(m, lx+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	p4 = int64(*(*uint32)(unsafe.Add(a, uint32(bo+4))))
	fG = m.Env.PyLong_FromLongLong(m, 0-p4)
	a = m.M
	if fG == 0 {
		goto cg
	}
	aP = fG
	goto y
bS:
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(bo+4))))
	fF = m.Env.PyLong_FromUnsignedLongLong(m, p3)
	a = m.M
	if fF != 0 {
		aP = fF
		goto y
	}
	lm = m.G1
	Fn167(m, lm+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+392))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+396))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+400))
	an = lv
	F = lw
	aQ = lu
	goto ad
bU:
	Fn189(m, b+376)
	a = m.M
	goto ah
bW:
	fH = 0
	ls = m.G0
	fI = 48
	x = ls - fI
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(fH)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(fH)
	lt = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(lt)
	Fn3039(m, x+36, x+47)
	a = m.M
	p5 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = p8
	m.G0 = x + fI
	p9 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qc
	goto ah
cf:
	if aQ == 0 {
		aR = cf
		aS = an
		aT = F
		aU = aQ
		goto i
	}
	if an == 0 {
		goto ch
	}
	fL = *(*int32)(unsafe.Add(a, uint32(F)))
	if fL == 0 {
		goto ci
	}
	m.T0[fL].(func(*base.Module, int32))(m, an)
	a = m.M
ci:
	ly = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ly == 0 {
		aR = dj
		aS = an
		aT = F
		aU = aQ
		goto i
	}
	m.Env.Free(m, an)
	a = m.M
	aR = dj
	aS = an
	aT = F
	aU = aQ
	goto i
ch:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[6])))
	if 0 < lA {
		goto cj
	}
	Fn224(m, F)
	a = m.M
	ch = 0
z:
	aR = 0
	aS = ch
	aT = F
	aU = aQ
	goto i
cj:
	dk = 0
	fM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fM {
		ch = dk
		goto z
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fN
	if fN != 0 {
		ch = dk
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ch = dk
	goto z
a:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = f0
	if cA == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
A:
	he = n + 80
	if he != fl+c4*80 {
		n = he
		bv = bv + 1
		aK = bG
		aL = bH
		aM = bI
		bD = t
		goto bI
	}
	goto X
ai:
	Fn1966(m, b+144, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g9 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = g9 + 1
ck:
	rC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(k))) = rG
	dT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	np = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dT != np {
		goto aj
	}
	cz = b + 12
	nq = m.G0
	a4 = nq - 16
	m.G0 = a4
	dU = 4
	ha = *(*int32)(unsafe.Add(a, uint32(cz)))
	nr = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	hb = ha << 1
	if uint32(dU) < uint32(hb) {
		goto cl
	}
	dV = dU
cm:
	Fn259(m, a4+dU, ha, nr, dV, 8, 72)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ns != 1 {
		goto cn
	}
	nt = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, nt, nu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	g8 = n + 32
	goto ai
al:
	g6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g6 {
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g7
	if g7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto h
co:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	nn = m.G1
	no = m.G1
	Fn217(m, no+206209, 145, nn+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	rs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rw
	goto al
cs:
	nl = m.G1
	nm = m.G1
	Fn296(m, nm+76355, 43, nl+494176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn193(m, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn193(m, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bO) <= uint32(m4-cv) {
		goto cw
	}
	cw = b + 12
	m5 = m.G0
	a2 = m5 - 16
	m.G0 = a2
	dJ = bO + cv
	if uint32(bO) <= uint32(dJ) {
		goto cx
	}
	gQ = 0
	Fn257(m, gQ, gQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dG != mV {
		goto am
	}
	cu = b + 260
	mW = m.G0
	a1 = mW - 16
	m.G0 = a1
	dH = 4
	gM = *(*int32)(unsafe.Add(a, uint32(cu)))
	mX = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gN = gM << 1
	if uint32(dH) < uint32(gN) {
		goto cy
	}
	dI = dH
cz:
	gO = 4
	Fn3040(m, a1+dH, gM, mX, dI, gO, gO)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if mY != 1 {
		goto cA
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[6])))
	if mJ <= 0 {
		goto cq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gF {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gF + 1
cB:
	mK = *(*int32)(unsafe.Add(a, uint32(n)+64))
	mL = *(*int32)(unsafe.Add(a, uint32(n)+60))
	gG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gG {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gG + 1
cC:
	bt = m.Env.Malloc(m, int32(48))
	a = m.M
	if bt == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = mK
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = mL
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	bN = m.G1
	rh = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(k))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = rl
	dD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dD != mM {
		goto an
	}
	ct = b + 12
	mN = m.G0
	a0 = mN - 16
	m.G0 = a0
	dE = 4
	gH = *(*int32)(unsafe.Add(a, uint32(ct)))
	mO = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	gI = gH << 1
	if uint32(dE) < uint32(gI) {
		goto cD
	}
	dF = dE
cE:
	Fn259(m, a0+dE, gH, mO, dF, 8, 72)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if mP != 1 {
		goto cF
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, mQ, mR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	if aV == 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	lM = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1891(m, b+184, lM+8, b+160, l3)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch lN + 1 {
	case 0:
		goto cH
	case 1:
		goto cI
	default:
		goto cr
	}
ao:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
cI:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bM) <= uint32(mw-cq) {
		goto cJ
	}
	cr = b + 12
	mx = m.G0
	aZ = mx - 16
	m.G0 = aZ
	dv = bM + cq
	if uint32(bM) <= uint32(dv) {
		goto cK
	}
	gq = 0
	Fn257(m, gq, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	gi = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if gi == 0 {
		goto cs
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gj = m.Env.PyDict_SetItem(m, q, gi, co)
	a = m.M
	if -1 < gj {
		goto cL
	}
	cp = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cp == 0 {
		goto cM
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[2])))
	if mp == 2 {
		goto cN
	}
	Fn187(m, b+527)
	a = m.M
cN:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[3])))
	if mo == mr {
		goto ct
	}
	gk = 0
	ms = m.G0
	gl = 48
	z = ms - gl
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(gk)
	mt = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(mt)
	Fn3039(m, z+36, z+47)
	a = m.M
	q1 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = q4
	m.G0 = z + gl
	q5 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q8
cO:
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rc
cL:
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto ap
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gn
	if gn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ap:
	if 0 <= gj {
		goto ao
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jU
	rd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = jT
	re = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = jS
	rf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = jR
	rg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rg
	mu = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mu
	goto al
cG:
	lO = *(*int32)(unsafe.Add(a, uint32(n)+68))
	lP = *(*int32)(unsafe.Add(a, uint32(n)+60))
	lQ = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1965(m, b+448, lO+8, lP, lQ, l3)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+452))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if f1 != -1 {
		qm = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qm
		qn = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qn
		qo = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qo
		qp = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qp
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
		*(*int32)(unsafe.Add(a, uint32(l0))) = f1
		goto h
	}
	if aW == 0 {
		goto cP
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if f2 == 0 {
		goto cQ
	}
	f3 = m.Env.PyDict_SetItem(m, q, f2, aW)
	a = m.M
	if -1 < f3 {
		goto aq
	}
	ck = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ck == 0 {
		goto cR
	}
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[2])))
	if lT == 2 {
		goto cS
	}
	Fn187(m, b+527)
	a = m.M
cS:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[3])))
	if lS == lV {
		goto cv
	}
	f4 = 0
	lW = m.G0
	f5 = 48
	y = lW - f5
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(f4)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(f4)
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(lX)
	Fn3039(m, y+36, y+47)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = qt
	m.G0 = y + f5
	qu = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qx
aq:
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f6 {
		goto ar
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f7
	if f7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ar:
	if 0 <= f3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qy = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qF
	lY = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lY
	goto h
cP:
	mb = *(*int32)(unsafe.Add(a, uint32(n)))
	if mb == 2 {
		goto cT
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+76)))
	if mc != 0 {
		goto cU
	}
	bJ = m.G1
	qG = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qK
cV:
	if base.B2i32(uint32(fm) < uint32(bC))&fo == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(gf) < 2 {
		goto cW
	}
	ml = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gg = mm
	gh = ml
cX:
	if gh == 0 {
		goto ak
	}
	g8 = gg
	goto ai
cQ:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dp != lZ {
		goto as
	}
	cl = b + 260
	l4 = m.G0
	aX = l4 - 16
	m.G0 = aX
	dq = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	l5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	f9 = f8 << 1
	if uint32(dq) < uint32(f9) {
		goto cY
	}
	dr = dq
cZ:
	ga = 4
	Fn3040(m, aX+dq, f8, l5, dr, ga, ga)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if l6 != 1 {
		goto c0
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn257(m, l7, l8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	Fn189(m, b+344)
	a = m.M
	goto aq
as:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(ma+dp<<2))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dp + 1
	goto a
cY:
	dr = f9
	goto cZ
c0:
	l9 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(cl))) = dr
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = l9
	m.G0 = aX + 16
	goto as
cU:
	bL = m.G1
	qW = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q0
	goto cV
cT:
	gb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gb {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gb + 1
c1:
	cm = m.Env.Malloc(m, int32(48))
	a = m.M
	if cm == 0 {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(cm))) = 2
	bK = m.G1
	qL = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(k))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = qP
	ds = *(*int32)(unsafe.Add(a, uint32(b)+20))
	md = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ds != md {
		goto at
	}
	cn = b + 12
	me = m.G0
	aY = me - 16
	m.G0 = aY
	dt = 4
	gc = *(*int32)(unsafe.Add(a, uint32(cn)))
	mf = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	gd = gc << 1
	if uint32(dt) < uint32(gd) {
		goto c2
	}
	du = dt
c3:
	Fn259(m, aY+dt, gc, mf, du, 8, 72)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if mg != 1 {
		goto c4
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn257(m, mh, mi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = mk + ds*72
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(I))) = -1
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = qQ
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = ge
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 3
	qR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(I)+48)) = qV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds + ge
	goto a
c2:
	du = gd
	goto c3
c4:
	mj = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(cn))) = du
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = mj
	m.G0 = aY + 16
	goto at
cW:
	gg = n + 4
	gh = gf
	goto cX
cM:
	Fn189(m, b+376)
	a = m.M
	goto cO
au:
	if mv == 0 {
		goto c5
	}
	m.Env.Free(m, gp)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gC
	goto ao
av:
	gu = 72
	dA = gt + dz*gu
	dB = gp
	gv = dz
	gw = bM * gu
c6:
	gx = b + 448
	cs = 72
	base.MemoryCopy(m, gx, dB, cs)
	gy = b + 376
	gz = 1
	mG = *(*int32)(unsafe.Add(a, uint32(n)+60))
	mH = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, gy, aV, gx, fo&gz, mG, mH)
	a = m.M
	base.MemoryCopy(m, dA, gy, cs)
	gA = gv + gz
	gB = gw + -72
	if gB != 0 {
		dA = dA + cs
		dB = dB + cs
		gv = gA
		gw = gB
		goto c6
	}
	gC = gA
	goto au
cJ:
	if bM == 0 {
		gC = cq
		goto au
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gt = mF
	dz = cq
	goto av
c7:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gt = mD
	dz = mE
	goto av
cK:
	dw = 4
	gr = *(*int32)(unsafe.Add(a, uint32(cr)))
	my = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	gs = gr << 1
	if uint32(dv) < uint32(gs) {
		goto c8
	}
	dx = dv
c9:
	if uint32(dx) < uint32(dw) {
		goto da
	}
	dy = dx
db:
	Fn259(m, aZ+dw, gr, my, dy, 8, 72)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if mz != 1 {
		goto dc
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, mA, mB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	dx = gs
	goto c9
da:
	dy = dw
	goto db
dc:
	mC = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = dy
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = mC
	m.G0 = aZ + 16
	goto c7
an:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = mT + dD*72
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J))) = -1
	rm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = rm
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = gJ
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = 3
	rn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = rr
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD + gJ
	gK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gK {
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gL
	if gL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
cD:
	dF = gI
	goto cE
cF:
	mS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(ct))) = dF
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = mS
	m.G0 = a0 + 16
	goto an
am:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(m2+dG<<2))) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dG + 1
	goto a
cy:
	dI = gN
	goto cz
cA:
	m1 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(cu))) = dI
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = m1
	m.G0 = a1 + 16
	goto am
aw:
	if m3 == 0 {
		goto dd
	}
	m.Env.Free(m, gP)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	goto a
ax:
	gU = 72
	dO = gP
	dP = gT + dN*gU
	gV = dN
	gW = bO * gU
de:
	base.MemoryCopy(m, b+448, dO, int32(72))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if gX == -1 {
		goto df
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if dQ != gX {
		goto ay
	}
	ne = m.G0
	a3 = ne - 16
	m.G0 = a3
	dR = 4
	gY = *(*int32)(unsafe.Add(a, uint32(b6)))
	nf = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	gZ = gY << 1
	if uint32(dR) < uint32(gZ) {
		goto dg
	}
	dS = dR
dh:
	Fn259(m, a3+dR, gY, nf, dS, 8, 16)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ng != 1 {
		goto di
	}
	nh = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, nh, ni)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	if bO == 0 {
		g5 = cv
		goto aw
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gT = nd
	dN = cv
	goto ax
dj:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gT = nb
	dN = nc
	goto ax
cx:
	dK = 4
	gR = *(*int32)(unsafe.Add(a, uint32(cw)))
	m6 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	gS = gR << 1
	if uint32(dJ) < uint32(gS) {
		goto dk
	}
	dL = dJ
dl:
	if uint32(dL) < uint32(dK) {
		goto dm
	}
	dM = dL
dn:
	Fn259(m, a2+dK, gR, m6, dM, 8, 72)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if m7 != 1 {
		goto do
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, m8, m9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	dL = gS
	goto dl
dm:
	dM = dK
	goto dn
do:
	na = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(cw))) = dM
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = na
	m.G0 = a2 + 16
	goto dj
dp:
	g5 = g3
	goto aw
az:
	cy = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = g1
	g2 = b + 376
	base.MemoryCopy(m, g2, b+448, cy)
	base.MemoryCopy(m, dP, g2, cy)
	g3 = gV + 1
	g4 = gW + -72
	if g4 != 0 {
		dO = dO + cy
		dP = dP + cy
		gV = g3
		gW = g4
		goto de
	}
	goto dp
df:
	cx = m.Env.Malloc(m, int32(48))
	a = m.M
	if cx == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(cx))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	g1 = 1
	goto az
ay:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+508))
	g0 = nk + dQ<<4
	*(*int64)(unsafe.Add(a, uint32(g0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(g0))) = 2
	g1 = dQ + 1
	goto az
dg:
	dS = gZ
	goto dh
di:
	nj = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dS
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = nj
	m.G0 = a3 + 16
	goto ay
aj:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = nw + dT*72
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(Q))) = -1
	rH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(Q)+56)) = rI
	nx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = nx
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = rN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT + 1
	goto a
cl:
	dV = hb
	goto cm
cn:
	nv = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = dV
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = nv
	m.G0 = a4 + 16
	goto aj
b0:
	hh = a5 - bQ
	if uint32(a5) < uint32(hh) {
		goto dq
	}
	hi = hh
dr:
	if uint32(hi) <= uint32(bP+-1) {
		goto d
	}
	hj = bP + bQ
	if uint32(a5) <= uint32(hj) {
		goto d
	}
	dY = bP + dX
	dZ = hj
	goto b1
dq:
	hi = 0
	goto dr
aA:
	dX = dY + d0
	bP = 0
	bQ = dZ + d0
	goto bZ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hD
	goto aA
ds:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bR) <= uint32(nK-cD) {
		goto dt
	}
	cE = b + 12
	nL = m.G0
	a7 = nL - 16
	m.G0 = a7
	d4 = bR + cD
	if uint32(bR) <= uint32(d4) {
		goto du
	}
	ho = 0
	Fn257(m, ho, ho)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d1 != nB {
		goto aC
	}
	cC = b + 260
	nC = m.G0
	a6 = nC - 16
	m.G0 = a6
	d2 = 4
	hk = *(*int32)(unsafe.Add(a, uint32(cC)))
	nD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hl = hk << 1
	if uint32(d2) < uint32(hl) {
		goto dv
	}
	d3 = d2
dw:
	hm = 4
	Fn3040(m, a6+d2, hk, nD, d3, hm, hm)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if nE != 1 {
		goto dx
	}
	nF = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, nF, nG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(nI+d1<<2))) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d1 + 1
	goto aA
dv:
	d3 = hl
	goto dw
dx:
	nH = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cC))) = d3
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = nH
	m.G0 = a6 + 16
	goto aC
aD:
	if nJ == 0 {
		goto aB
	}
	m.Env.Free(m, hn)
	a = m.M
	goto aB
aE:
	hs = 72
	jV = base.I64_extend_i32_u(dY)
	d9 = hr + d8*hs
	ea = hn
	ht = d8
	hu = bR * hs
dy:
	base.MemoryCopy(m, b+448, ea, int32(72))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if hv == -1 {
		goto dz
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if eb != hv {
		goto aF
	}
	nU = m.G0
	a8 = nU - 16
	m.G0 = a8
	ec = 4
	hw = *(*int32)(unsafe.Add(a, uint32(cB)))
	nV = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	hx = hw << 1
	if uint32(ec) < uint32(hx) {
		goto dA
	}
	ed = ec
dB:
	Fn259(m, a8+ec, hw, nV, ed, 8, 16)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if nW != 1 {
		goto dC
	}
	nX = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, nX, nY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	if bR == 0 {
		hD = cD
		goto aD
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d8 = cD
	hr = nT
	goto aE
dD:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d8 = nS
	hr = nR
	goto aE
du:
	d5 = 4
	hp = *(*int32)(unsafe.Add(a, uint32(cE)))
	nM = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hq = hp << 1
	if uint32(d4) < uint32(hq) {
		goto dE
	}
	d6 = d4
dF:
	if uint32(d6) < uint32(d5) {
		goto dG
	}
	d7 = d6
dH:
	Fn259(m, a7+d5, hp, nM, d7, 8, 72)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if nN != 1 {
		goto dI
	}
	nO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, nO, nP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	d6 = hq
	goto dF
dG:
	d7 = d5
	goto dH
dI:
	nQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(cE))) = d7
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = nQ
	m.G0 = a7 + 16
	goto dD
dJ:
	hD = hB
	goto aD
aG:
	cG = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hz
	hA = b + 376
	base.MemoryCopy(m, hA, b+448, cG)
	base.MemoryCopy(m, d9, hA, cG)
	hB = ht + 1
	hC = hu + -72
	if hC != 0 {
		d9 = d9 + cG
		ea = ea + cG
		ht = hB
		hu = hC
		goto dy
	}
	goto dJ
dz:
	cF = m.Env.Malloc(m, int32(48))
	a = m.M
	if cF == 0 {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(cF))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	hz = 1
	goto aG
aF:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	hy = n0 + eb<<4
	*(*int64)(unsafe.Add(a, uint32(hy)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(hy))) = 2
	hz = eb + 1
	goto aG
dA:
	ed = hx
	goto dB
dC:
	nZ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ed
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = nZ
	m.G0 = a8 + 16
	goto aF
V:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hK = cI * 72
	K = hJ + hK
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	rY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = rY
	hL = 1
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = hL
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = 3
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI + hL
	if uint32(a5) <= uint32(ee) {
		goto d
	}
	cK = cI + 2
	ei = ee
	ej = hK
	hM = hJ
	ek = bB + o + 20
dK:
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	hN = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hN {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hN + 1
dL:
	cL = m.Env.Malloc(m, int32(48))
	a = m.M
	if cL == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = 2
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = base.I64_extend_i32_u(ei)
	bT = m.G1
	r4 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(R))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = r8
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cK+-1 != n9 {
		eo = hM
		goto aH
	}
	cM = b + 12
	oa = m.G0
	ba = oa - 16
	m.G0 = ba
	em = 4
	hO = *(*int32)(unsafe.Add(a, uint32(cM)))
	ob = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	hP = hO << 1
	if uint32(em) < uint32(hP) {
		goto dM
	}
	en = em
dN:
	Fn259(m, ba+em, hO, ob, en, 8, 72)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if oc != 1 {
		goto dO
	}
	od = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, od, oe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	goto W
bE:
	eh = hI
	goto bF
bG:
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eh
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = n8
	m.G0 = a9 + 16
	goto dP
aH:
	L = eo + ej
	*(*int32)(unsafe.Add(a, uint32(L+76))) = el
	hQ = 72
	*(*int32)(unsafe.Add(a, uint32(L+hQ))) = -1
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(L+80))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	sb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	sc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	sd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	se = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(L+136))) = ep
	*(*int32)(unsafe.Add(a, uint32(L+132))) = cL
	*(*int32)(unsafe.Add(a, uint32(L+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(L+88))) = se
	*(*int64)(unsafe.Add(a, uint32(L+96))) = sd
	*(*int64)(unsafe.Add(a, uint32(L+104))) = sc
	*(*int64)(unsafe.Add(a, uint32(L+112))) = sb
	*(*int64)(unsafe.Add(a, uint32(L+120))) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	hR = ei + ep
	if a5 == hR {
		goto d
	}
	cK = cK + ep
	ei = hR
	ej = ej + hQ
	hM = eo
	ek = ek + 4
	goto dK
dQ:
	og = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = og
	goto aH
dM:
	en = hP
	goto dN
dO:
	of = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(cM))) = en
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = of
	m.G0 = ba + 16
	goto dQ
k:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if pc == 0 {
		goto B
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iV == 0 {
		goto dR
	}
	Fn1891(m, c+376, iV+8, c+156, l3)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(c)+376))
	switch pd + 1 {
	case 0:
		goto dS
	case 1:
		goto dT
	default:
	}
	ta = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = td
	te = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = te
	T = c
	be = A
	bf = B
	bg = C
	bh = u
	goto n
br:
	pb = m.G1
	Fn167(m, pb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iU = m.G1
	o9 = m.G0
	ap = o9 - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = iU + 50908
	pa = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+28)) = uint16(pa)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = iU + 495620
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ap + 12
	Fn2772(m, ap+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	goto Q
m:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	o8 = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	if o7 == o8 {
		hX = iT
		goto bt
	}
	goto dU
aI:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto m
p:
	iR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iR {
		goto m
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iS
	if iS != 0 {
		goto m
	}
	goto aI
b:
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		goto p
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto p
aJ:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
C:
	if G == -2 {
		goto dV
	}
	if G < 1 {
		goto b
	}
	m.Env.Free(m, p)
	a = m.M
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iM
	Fn1887(m, b+72)
	a = m.M
	goto C
dW:
	iM = D + 72
	goto aK
bu:
	iF = m.G1
	o5 = m.G0
	ao = o5 - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = iF + 50868
	o6 = 1
	*(*uint16)(unsafe.Add(a, uint32(ao)+28)) = uint16(o6)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = iF + 495604
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 12
	Fn2772(m, ao+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cU
	is = ir * 72
	it = cU + is
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = it
	if ir == 0 {
		eD = cU
		goto D
	}
	E = cU
	iu = is
dX:
	iv = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if iv == -2 {
		goto dY
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(E+60)))
	*(*int64)(unsafe.Add(a, uint32(hV))) = sJ
	oW = *(*int32)(unsafe.Add(a, uint32(E+68)))
	*(*int32)(unsafe.Add(a, uint32(hV)+8)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iv
	sK = *(*int64)(unsafe.Add(a, uint32(E)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sQ
	iw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iw {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iw + 1
dZ:
	ix = b + 448
	Fn1971(m, ix, b+184, r)
	a = m.M
	Fn981(m, bu)
	a = m.M
	bV = m.G1
	sR = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(bu)+32)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(bu))) = sV
	base.MemoryCopy(m, b+376, ix, int32(72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ez != oX {
		goto aL
	}
	cV = b + 12
	oY = m.G0
	bd = oY - 16
	m.G0 = bd
	eA = 4
	iy = *(*int32)(unsafe.Add(a, uint32(cV)))
	oZ = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	iz = iy << 1
	if uint32(eA) < uint32(iz) {
		goto d0
	}
	eB = eA
d1:
	Fn259(m, bd+eA, iy, oZ, eB, 8, 72)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if o0 != 1 {
		goto d2
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	o2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn257(m, o1, o2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	G = *(*int32)(unsafe.Add(a, uint32(b)+276))
	op = base.B2i32(G != -2)
	if G != -2 {
		h6 = p
		h7 = bU
		goto aM
	}
	Fn1265(m, b+448, p)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if h5 == -1 {
		h6 = h4
		h7 = h3
		goto aM
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sh
	oq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = oq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h5
	cT = -2
E:
	Fn1992(m, cT, p)
	a = m.M
	goto bA
bv:
	er = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < h1 {
		c = b
		A = o
		B = l
		C = q
		u = N
		goto k
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = h2
	if h2 != 0 {
		c = b
		A = o
		B = l
		C = q
		u = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	c = b
	A = o
	B = l
	C = q
	u = N
	goto k
aM:
	or = Fn1968(m, b+24, h6, h7)
	a = m.M
	if or != 0 {
		goto F
	}
	if oj&hW == 0 {
		goto d3
	}
	if G != -2 {
		goto d4
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= h8 {
		cO = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h8 + 1
	cO = p
G:
	h9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h9 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h9 + 1
d5:
	Fn547(m, b+448, N, cO, v)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if ov == 0 {
		goto F
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = jZ
	si = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = si
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = jY
	sj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = sj
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = jX
	sk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = jW
	sl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = sl
	ow = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ow
	cT = G
	goto E
d6:
	sz = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sD
	cT = G
	goto E
d7:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	ij = ii * 72
	ik = cR + ij
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ik
	if ii != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	Fn1887(m, b+72)
	a = m.M
	goto C
d9:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if G != -2 {
		goto ea
	}
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= ih {
		cQ = p
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ih + 1
	cQ = p
H:
	Fn547(m, b+448, q, cQ, oG)
	a = m.M
	sm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	if sm != 1 {
		goto C
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = j3
	sn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = j2
	so = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = so
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = j1
	sp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sp
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = j0
	sq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = sq
	oK = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = oK
	cT = G
	goto E
F:
	if G == -2 {
		goto eb
	}
	if G < 1 {
		goto b
	}
	m.Env.Free(m, p)
	a = m.M
	goto b
d3:
	if hT == 0 {
		goto ec
	}
	Fn1891(m, b+184, hT+8, b+180, l3)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch ox + 1 {
	case 0:
		goto d9
	case 1:
		goto d7
	default:
		goto d6
	}
d4:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if os != 0 {
		ot = Fn357(m, p, bU)
		a = m.M
		cO = ot
		goto G
	}
	ou = Fn1970(m, p, bU)
	a = m.M
	cO = ou
	goto G
ec:
	if ok&255 != hW {
		goto F
	}
	ia = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ia {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ia + 1
ed:
	Fn1989(m, b+448, v, r)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if es != oy {
		goto aN
	}
	cP = b + 12
	oz = m.G0
	bb = oz - 16
	m.G0 = bb
	et = 4
	ib = *(*int32)(unsafe.Add(a, uint32(cP)))
	oA = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	ic = ib << 1
	if uint32(et) < uint32(ic) {
		goto ee
	}
	eu = et
ef:
	Fn259(m, bb+et, ib, oA, eu, 8, 72)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if oB != 1 {
		goto eg
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn257(m, oC, oD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	id = 72
	base.MemoryCopy(m, oF+es*id, b+448, id)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + 1
	Fn1992(m, G, p)
	a = m.M
	goto p
ee:
	eu = ic
	goto ef
eg:
	oE = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(cP))) = eu
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = oE
	m.G0 = bb + 16
	goto aN
eb:
	ie = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ie {
		goto b
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ig
	if ig == 0 {
		goto aJ
	}
	goto b
ea:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if oH != 0 {
		oI = Fn357(m, p, bU)
		a = m.M
		cQ = oI
		goto H
	}
	oJ = Fn1970(m, p, bU)
	a = m.M
	cQ = oJ
	goto H
d8:
	D = cR
	il = ij
eh:
	im = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if im == -2 {
		goto dW
	}
	sr = *(*int64)(unsafe.Add(a, uint32(D+60)))
	*(*int64)(unsafe.Add(a, uint32(hU))) = sr
	oM = *(*int32)(unsafe.Add(a, uint32(D+68)))
	*(*int32)(unsafe.Add(a, uint32(hU)+8)) = oM
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = im
	ss = *(*int64)(unsafe.Add(a, uint32(D)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = st
	su = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sy
	in = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < in {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = in + 1
ei:
	Fn1971(m, b+448, b+376, r)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ev != oN {
		goto aO
	}
	cS = b + 12
	oO = m.G0
	bc = oO - 16
	m.G0 = bc
	ew = 4
	io = *(*int32)(unsafe.Add(a, uint32(cS)))
	oP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	ip = io << 1
	if uint32(ew) < uint32(ip) {
		goto ej
	}
	ex = ew
ek:
	Fn259(m, bc+ew, io, oP, ex, 8, 72)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if oQ != 1 {
		goto el
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn257(m, oR, oS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ey = 72
	oU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, oU+ev*ey, b+448, ey)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ev + 1
	iq = il + -72
	if iq == 0 {
		iM = ik
		goto aK
	}
	D = D + ey
	il = iq
	goto eh
ej:
	ex = ip
	goto ek
el:
	oT = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(cS))) = ex
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = oT
	m.G0 = bc + 16
	goto aO
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	Fn1887(m, b+72)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iB {
		goto aP
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iC
	if iC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	iD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iD {
		goto m
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iE
	if iE == 0 {
		goto aI
	}
	goto m
dY:
	eD = E + 72
	goto D
em:
	eD = it
	goto D
aL:
	eC = 72
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, o4+ez*eC, b+376, eC)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ez + 1
	iA = iu + -72
	if iA != 0 {
		E = E + eC
		iu = iA
		goto dX
	}
	goto em
d0:
	eB = iz
	goto d1
d2:
	o3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eB
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = o3
	m.G0 = bd + 16
	goto aL
dV:
	iN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iN {
		goto b
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iO
	if iO != 0 {
		goto b
	}
	goto aJ
B:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if pq == 0 {
		goto en
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pr
	s1 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iZ {
		goto aQ
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i0
	if i0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eH == 0 {
		goto aR
	}
	i1 = eH << 3
	if i1+eH == -17 {
		goto aR
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.Env.Free(m, ps-i1+-8)
	a = m.M
aR:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i2 {
		goto aS
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i3
	if i3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if i5 == 0 {
		goto eo
	}
	eI = i4
	i6 = i5
ep:
	pt = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eI)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[6])))
	if 0 < pu {
		goto eq
	}
	Fn224(m, cX)
	a = m.M
I:
	i9 = i6 + -1
	if i9 != 0 {
		eI = eI + 4
		i6 = i9
		goto ep
	}
eo:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if pv == 0 {
		goto aT
	}
	m.Env.Free(m, i4)
	a = m.M
aT:
	if A == 0 {
		goto J
	}
	ji = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ji {
		goto J
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jj
	if jj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if B == 0 {
		av = c
		goto c
	}
	jk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jk {
		av = c
		goto c
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jl
	if jl != 0 {
		av = c
		goto c
	}
	jG = c
	jH = B
	goto bj
dT:
	po = *(*int32)(unsafe.Add(a, uint32(c)+388))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+384))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = pp
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = eG
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = eG
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = eG + po*72
	Fn2071(m, c+12, c+448)
	a = m.M
	goto B
dS:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cW
	pg = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+87)))
	if ph&32 != 0 {
		goto er
	}
	pi = m.G14
	iW = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < iW {
		goto es
	}
	pj = m.G14
	*(*int32)(unsafe.Add(a, uint32(pj))) = iW + 1
es:
	pk = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cW
	eF = m.G1
	pl = m.G0
	S = pl - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(S))) = eF + 475994
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = eF + 493008
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c + 184
	iX = m.G2
	j4 = 32
	iY = 8
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(iX+28)<<(uint(j4)%64) | base.I64_extend_i32_u(S+iY)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(iX+iY)<<(uint(j4)%64) | base.I64_extend_i32_u(S)
	pm = m.G1
	Fn217(m, pm+3518, S+16, eF+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	pe = m.G1
	pf = m.G1
	Fn296(m, pf+76355, 43, pe+494192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn1037(m, c+448, C, cW)
	a = m.M
	sW = *(*int64)(unsafe.Add(a, uint32(c)+448))
	if sW == 1 {
		j5 = *(*int64)(unsafe.Add(a, uint32(c)+480))
		*(*int64)(unsafe.Add(a, uint32(c)+208)) = j5
		j6 = *(*int64)(unsafe.Add(a, uint32(c)+472))
		*(*int64)(unsafe.Add(a, uint32(c)+200)) = j6
		j7 = *(*int64)(unsafe.Add(a, uint32(c)+464))
		*(*int64)(unsafe.Add(a, uint32(c)+192)) = j7
		j8 = *(*int64)(unsafe.Add(a, uint32(c)+456))
		*(*int64)(unsafe.Add(a, uint32(c)+184)) = j8
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+452)) = j8
		sX = *(*int64)(unsafe.Add(a, uint32(c)+448))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = sX
		*(*int64)(unsafe.Add(a, uint32(c)+460)) = j7
		sY = *(*int64)(unsafe.Add(a, uint32(c)+456))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = sY
		*(*int64)(unsafe.Add(a, uint32(c)+468)) = j6
		sZ = *(*int64)(unsafe.Add(a, uint32(c)+464))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sZ
		*(*int64)(unsafe.Add(a, uint32(c)+476)) = j5
		s0 = *(*int64)(unsafe.Add(a, uint32(c)+472))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = s0
		pn = *(*int32)(unsafe.Add(a, uint32(c)+480))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pn
		Fn402(m, c+72)
		a = m.M
		T = c
		be = A
		bf = B
		bg = C
		bh = u
		goto n
	}
	Fn402(m, c+72)
	a = m.M
	goto B
en:
	pw = m.G1
	Fn416(m, c+448, c+260, pw+494224)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if px != 1 {
		goto et
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = kc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = kc
	s2 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s2
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = kb
	s3 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = s3
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = ka
	s4 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s4
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = j9
	s5 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = s5
	py = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = py
	ja = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ja {
		goto aU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jb
	if jb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aU:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn2072(m, pz, pA)
	a = m.M
	Fn1268(m, c+12)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jc {
		Z = c
		aa = A
		ab = B
		goto j
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jd
	if jd != 0 {
		Z = c
		aa = A
		ab = B
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	Z = c
	aa = A
	ab = B
	goto j
eq:
	i7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i7 {
		goto I
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = i8
	if i8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto I
et:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+452))
	Fn1991(m, c+376, pB, C)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if pC != 1 {
		goto eu
	}
	kd = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = kg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = kg
	s6 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s6
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = kf
	s7 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = s7
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = ke
	s8 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s8
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = kd
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = s9
	pD = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pD
	je = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < je {
		goto aV
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jf
	if jf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn2072(m, pE, pF)
	a = m.M
	Fn1268(m, c+12)
	a = m.M
	Z = c
	aa = A
	ab = B
	goto j
eu:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pG
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jg {
		goto aW
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn2072(m, pH, pI)
	a = m.M
	Fn1268(m, c+12)
	a = m.M
	goto aT
bi:
	jz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jz {
		goto v
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jA
	if jA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	goto v
}
func Fn2193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, b, bz, bA, bB, ad, ae, bC, bD, af, G, ag, p, ah, ai, H int32
	var q, I, l, r, J, aj, ak, al, bE, am, c, an, bF, bG, bH, bI int32
	var bJ, ao, K, n, ap, g, o, aq, L, ar, as, bK, bL, bM, s, at int32
	var au, bN, av, t, aw, bO, ax, bP, bQ, u, v, bR, j, ay, bS, az int32
	var N, aA, bT, bU, bV, bW, bX, O, aB, aC, P, bY, bZ, aD, aE, aF int32
	var w, Q, x, R, aG, b0, aH, b1, y, e, S, T, b2, b3, aI, h int32
	var b4, b5, U, b6, b7, i, b8, aJ, aK, z, V, A, b9, ca, cb, cc int32
	var cd, aL, ce, aM, d, cf, aN, aO, aP, aQ, aR, cg, ch, W, ci, f int32
	var aS, aT, cj, X int32
	var ck, cl, aU, cm, aV, Y, Z, aa, aW, cn, aX, co, cp, cq, cr, aY int64
	var aZ, B, a0, a1, C, a2, k, a3, a4, D, a5, a6, a7, a8, E, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, ab, bt, bu, F, bv, ac, cs, bw, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, bx int64
	_ = bH
	by = m.G0
	b = by - 96
	m.G0 = b
	if l0 != -2147483641 {
		X = 0
		goto b
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[65]))))
	if bB != 1 {
		goto l
	}
	ad = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[66])))
	cl = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[67])))
	aV = ck
	Y = cl
m:
	bD = m.G1
	*(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[67]))) = Y + 1
	af = 4
	Fn293(m, b+48, af, bA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 0 {
		goto n
	}
	w = af
	Q = 1
	x = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto e
	}
	aG = R << 2 & -8
	if aG+R == -17 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.Env.Free(m, b0-aG+-8)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto o
	}
	if x == 0 {
		goto f
	}
	e = b + 56
	S = x << 2
p:
	T = *(*int32)(unsafe.Add(a, uint32(w+-4+S)))
	if uint32(T) < uint32(aH) {
		goto q
	}
	b2 = m.G1
	b3 = m.G0
	aI = 32
	h = b3 - aI
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	b4 = m.G2
	bw = base.I64_extend_i32_u(b4+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bw | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw | base.I64_extend_i32_u(h+12)
	b5 = m.G1
	Fn217(m, b5+1375, h+16, b2+515180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return X
l:
	ae = m.G1
	Fn2248(m, b+48)
	a = m.M
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[65]))) = uint8(bC)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[66]))) = aU
	cm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aV = aU
	Y = cm
	goto m
n:
	ag = G << 2
	p = m.Env.Malloc(m, ag)
	a = m.M
	if p == 0 {
		goto r
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai != 0 {
		goto s
	}
	w = p
	Q = 0
	x = ah
	goto d
r:
	Fn194(m, 4, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = H + ai<<5
	I = p
	l = 0
t:
	r = q + -32
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	J = q + -28
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = q + -24
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	aW = 0
	bE = m.G0
	am = 80
	c = bE - am
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z ^ 8317987319222330741
	an = c + 8
	Fn1342(m, an, aj, al)
	a = m.M
	bF = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(bF)
	Fn1342(m, an, c+79, 1)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	cp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + am
	aY = cp | co<<56
	aZ = cq ^ aY
	B = 16
	a0 = aZ + cr
	a1 = base.I64_rotl(aZ, B) ^ a0
	C = 21
	a2 = aX + cn
	k = 32
	a3 = a1 + base.I64_rotl(a2, k)
	a4 = base.I64_rotl(a1, C) ^ a3
	D = 13
	a5 = base.I64_rotl(aX, D) ^ a2
	a6 = a0 + a5
	a7 = a4 + (base.I64_rotl(a6, k) ^ 255)
	a8 = base.I64_rotl(a4, B) ^ a7
	E = 17
	a9 = a6 ^ base.I64_rotl(a5, E)
	ba = a3 ^ aY + a9
	bb = a8 + base.I64_rotl(ba, k)
	bc = base.I64_rotl(a8, C) ^ bb
	bd = ba ^ base.I64_rotl(a9, D)
	be = bd + a7
	bf = bc + base.I64_rotl(be, k)
	bg = base.I64_rotl(bc, B) ^ bf
	bh = be ^ base.I64_rotl(bd, E)
	bi = bh + bb
	bj = bg + base.I64_rotl(bi, k)
	bk = base.I64_rotl(bg, C) ^ bj
	bl = base.I64_rotl(bh, D) ^ bi
	bm = bl + bf
	bn = bk + base.I64_rotl(bm, k)
	bo = base.I64_rotl(bl, E) ^ bm
	bp = base.I64_rotl(bo, D) ^ (bo + bj)
	bq = bp + bn
	br = base.I64_rotl(base.I64_rotl(bk, B)^bn, C) ^ base.I64_rotl(bp, E) ^ base.I64_rotl(bq, k) ^ bq
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bG != 0 {
		ao = aj
		K = al
		goto u
	}
	bH = Fn2250(m, b+48, b+64)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	ao = bI
	K = bJ
u:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bs = int64(uint64(br) >> 25)
	ap = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = n & base.I32_wrap_i64(br)
	aq = ap
	L = J
	ar = ap
v:
	ab = *(*int64)(unsafe.Add(a, uint32(g+o)))
	bt = ab ^ bs&127*72340172838076673
	bu = (bt ^ -1) & (bt + -72340172838076673) & -9187201950435737472
	if bu == 0 {
		goto w
	}
	F = bu
x:
	as = *(*int32)(unsafe.Add(a, uint32(g-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(F)))>>3)+o)&n<<2+-4)))
	bK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if K != bK {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bM = m.Env.Memcmp(m, ao, bL, K)
	a = m.M
	if bM == 0 {
		aC = I
		P = l
		goto g
	}
y:
	bv = (F + -1) & F
	if bv != 0 {
		F = bv
		goto x
	}
w:
	ac = ab & -9187201950435737472
	if ar == 1 {
		s = L
		goto z
	}
	if ac == 0 {
		goto A
	}
	s = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ac)))>>3) + o) & n
z:
	if ac&(ab<<1) != 0 {
		goto B
	}
	aD = s
	aE = 1
C:
	aF = aq + 8
	o = (aF + o) & n
	aq = aF
	L = aD
	ar = aE
	goto v
A:
	aD = L
	aE = 0
	goto C
g:
	if H != r {
		q = r
		I = aC
		l = P
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = bZ
	Q = base.B2i32(bY == 0)
	x = P
	goto d
B:
	at = int32(*(*int8)(unsafe.Add(a, uint32(g+s))))
	if at < 0 {
		av = at
		t = s
		goto D
	}
	cs = *(*int64)(unsafe.Add(a, uint32(g)))
	au = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cs&-9187201950435737472))) >> 3)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+au))))
	av = bN
	t = au
D:
	aw = base.I32_wrap_i64(bs) & 127
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(g+(t+-8)&n+8))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(g-t<<2+-4))) = r
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO + ax
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP - av&ax
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != bQ {
		O = I
		goto h
	}
	u = 4
	v = b + u
	bR = m.G0
	j = bR - 16
	m.G0 = j
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = ay << 1
	if uint32(u) < uint32(az) {
		goto E
	}
	N = u
F:
	aA = 4
	Fn3691(m, j+u, ay, bS, N, aA, aA)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bT != 1 {
		goto G
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(O+l<<2))) = int32(uint32(r-H) >> 5)
	aB = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = O
	P = aB
	goto g
H:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = bX
	goto h
E:
	N = az
	goto F
G:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bW
	m.G0 = j + 16
	goto H
f:
	if Q != 0 {
		X = y
		goto b
	}
	m.Env.Free(m, w)
	a = m.M
	X = y
	goto b
a:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	W = m.G1
	ci = m.G0
	f = ci - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 48
	aS = m.G2
	bx = 32
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aS+28)<<(uint(bx)%64) | base.I64_extend_i32_u(f+aT)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aS+aT)<<(uint(bx)%64) | base.I64_extend_i32_u(f)
	cj = m.G1
	Fn217(m, cj+3518, f+16, W+515196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ch = m.G1
	Fn167(m, ch+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cg = m.G1
	Fn167(m, cg+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = b1 + T<<5
	b6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	i = m.Env.PyUnicode_FromStringAndSize(m, b6, b7)
	a = m.M
	if i == 0 {
		goto J
	}
	Fn2187(m, b+48, U+16)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b8 != 1 {
		goto K
	}
	ct = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
K:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = m.Env.PyDict_SetItem(m, y, i, z)
	a = m.M
	if -1 < V {
		goto i
	}
	A = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if A == 0 {
		goto L
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[2])))
	if cb == 2 {
		goto M
	}
	Fn187(m, b+95)
	a = m.M
M:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	if ca == cd {
		goto I
	}
	aL = 0
	ce = m.G0
	aM = 48
	d = ce - aM
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aL)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cf)
	Fn3039(m, d+36, d+47)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = cA
	m.G0 = d + aM
	cB = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
i:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if 0 <= V {
		goto c
	}
	goto a
L:
	Fn189(m, b+16)
	a = m.M
	goto i
c:
	aR = S + -4
	if aR != 0 {
		S = aR
		goto p
	}
	goto f
k:
	if V < 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, q9, b, ra, rb, fA, rc, jA, h, b0, j, bi, jB, bj, bk, P int32
	var D, fB, rd, fC, re, bl, b1, fD, rf, Q, rg, c5, b2, rh, jC, fE int32
	var ri, jD, rj, jE, rk, b3, rl, fF, rm, bm, b4, fG, rn, R, ro, c6 int32
	var b5, rp, jF, fH, rq, jG, rr, jH, rs, b6, rt, ru, fI, rv, bn, b7 int32
	var fJ, rw, S, rx, c7, b8, ry, jI, fK, rz, jJ, rA, jK, rB, bo, rC int32
	var jL, c8, jM, jN, rD, fL, rE, bp, b9, fM, rF, T, rG, c9, ca, rH int32
	var jO, fN, rI, jP, rJ, jQ, rK, cb, rL, rM, cc, bq, jR, br, jS, fO int32
	var rN, jT, rO, rP, jU, jV, fP, jW, fQ, U, fR, rQ, rR, rS, rT, jX int32
	var rU, jY, jZ, rV, rW, fS, rX, bs, cd, fT, rY, V, rZ, da, ce, r0 int32
	var j0, fU, r1, j1, r2, j2, r3, bt, r4, j3, db, fV, j4, r5, fW, r6 int32
	var bu, cf, fX, r7, W, r8, dc, cg, r9, j5, fY, sa, j6, sb, j7, sc int32
	var ch, sd, se, ci, bv, j8, bw, j9, fZ, sf, ka, sg, sh, kb, kc, f0 int32
	var kd, f1, X, f2, si, sj, sk, ke, sl, kf, kg, sm, f3, sn, bx, cj int32
	var f4, so, Y, sp, dd, ck, sq, kh, f5, sr, ki, ss, kj, st, by, su int32
	var kk, de, f6, kl, sv, f7, sw, bz, cl, f8, sx, Z, sy, df, cm, sz int32
	var km, f9, sA, kn, sB, ko, sC, cn, sD, sE, co, bA, kp, bB, kq, ga int32
	var sF, kr, sG, sH, ks, kt, gb, ku, gc, aa, gd, sI, sJ, sK, sL, kv int32
	var sM, kw, kx, sN, ge, sO, bC, cp, gf, sP, ab, sQ, dg, cq, sR, ky int32
	var gg, sS, kz, sT, kA, sU, bD, sV, kB, dh, gh, kC, sW, gi, sX, bE int32
	var cr, gj, sY, ac, sZ, di, cs, s0, kD, gk, s1, kE, s2, kF, s3, ct int32
	var s4, s5, cu, bF, kG, bG, kH, gl, s6, kI, s7, s8, kJ, kK, gm, kL int32
	var gn, ad, gp, s9, ta, tb, tc, kM, gq, kN, dj, dk, td, kO, kP, kQ int32
	var kR, kS, te, tf, tg, th, kT, kU, kV, kW, kX, kY, ti, tj, kZ, k0 int32
	var k1, k2, k3, k4, tk, tl, k5, k6, k7, k8, k9, la, tm, tn, lb, lc int32
	var ld, le, lf, lg, lh, li, to, g, tp, tq, dl, tr, aD, gr, lj, ts int32
	var lk, gs, tt, tu, tv, tw, tx, gt, ll, ty, lm, ln, lo, lp, lq, lr int32
	var tz, tA, ls, lt, lu, lv, lw, lx, tB, tC, ly, lz, lA, lB, lC, lD int32
	var tD, tE, lE, lF, lG, lH, lI, lJ, tF, tG, gu, gv, gw, gx, dm, gy int32
	var lK, gz, gA, lL, lM, tH, tI, gB, gC, lN, tJ, tK, tL, tM, tN, gD int32
	var tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, dn, t1, t2 int32
	var t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui int32
	var gE, lO, lP, lQ, gF, lR, lS, lT, do, uj, uk, lU, gG, ul, lV, dp int32
	var um, aE, gH, lW, un, lX, gI, uo, up, uq, ur, gJ, lY, lZ, l4, us int32
	var ut, l5, i, f, d, cv, l6, gK, gL, l7, dq, l8, dr, l9, ds, dt int32
	var gM, gN, ma, mb, mc, md, me, du, gO, gP, gQ, gR, mf, uu, uv, uw int32
	var cw, cx, c, bH, aF, E, cy, cz, e, cA, bI, F, cB, G, cC, cD int32
	var cE, cF, s, gS, dv, ux, uy, gT, uz, gU, dw, uA, aG, mg, uB, mh int32
	var gV, uC, uD, uE, uF, uG, uH, dx, uI, gW, dy, uJ, aH, mi, uK, mj int32
	var gX, uL, uM, uN, uO, uP, mk, gY, uQ, ml, uR, uS, gZ, uT, g0, dz int32
	var uU, aI, mm, uV, mn, g1, uW, uX, uY, uZ, u0, u1, u2, u3, g2, u4 int32
	var g3, dA, u5, aJ, mo, u6, mp, g4, u7, u8, u9, va, vb, g5, vc, vd int32
	var g6, ve, g7, dB, vf, aK, mq, vg, mr, g8, vh, vi, vj, vk, vl, g9 int32
	var vm, vn, vo, vp, vq, vr, vs, vt, ha, dC, vu, aL, ms, vv, mt, hb int32
	var vw, vx, vy, vz, vA, vB, vC, dD, vD, vE, vF, vG, dE, vH, vI, vJ int32
	var vK, dF, vL, vM, vN, vO, dG, vP, vQ, vR, vS, dH, vT, vU, vV, vW int32
	var dI, vX, vY, hc, hd, he, hf, hg, hh, mu, vZ, bJ, mv, k, hi, ae int32
	var af, ag, ah, ai, aj, v0, ak, t, u, v, w, x, y, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, hj, mF, mG, mH, mI, mJ, hk, mK, mL, hl int32
	var mM, v1, hm, v2, hn, dJ, v3, aM, mN, v4, mO, ho, v5, v6, v7, v8 int32
	var v9, aN, wa, wb, dK, wc, wd, bK, bL, bM, bN, we, aO, aP, aQ, z int32
	var wf, mP, wg, mQ, p, dL, mR, hp, bO, bP, dM, wh, wi, wj, mS, mT int32
	var hq, wk, wl, wm, dN, wn, wo, wp, wq, mU, mV, hr, wr, ws, wt, dO int32
	var wu, wv, ww, wx, wy, wz, mW, mX, hs, wA, wB, wC, dP, wD, wE, wF int32
	var wG, mY, mZ, ht, wH, wI, wJ, dQ, wK, wL, m0, m1, m2, hu, dR, wM int32
	var aR, m3, wN, m4, hv, wO, wP, wQ, wR, dS, dT, hw, wS, hx, m5, wT int32
	var m6, m7, hy, wU, m8, m9, na, nb, nc, nd, ne, wV, hz, hA, q, cG int32
	var cH, cI, wW, bQ, wX, wY, dU, wZ, w0, dV, w1, w2, w3, dW, w4, w5 int32
	var dX, w6, w7, nf, hB, cJ, dY, hC, hD, dZ, hE, w8, w9, ng, hF, cK int32
	var d0, hG, xa, xb, nh, xc, xd, xe, xf, ni, nj, hH, xg, xh, xi, d1 int32
	var xj, xk, xl, xm, nk, nl, hI, xn, xo, xp, d2, xq, xr, hJ, nm, xs int32
	var nn, xt, al, xu, no, np, nq, hK, d3, xv, aS, nr, xw, ns, hL, xx int32
	var xy, xz, xA, d4, d5, hM, xB, hN, nt, xC, nu, xD, nv, nw, nx, ny int32
	var nz, nA, hO, hP, d6, hQ, xE, xF, xG, nB, xH, am, xI, nC, d7, hR int32
	var xJ, xK, xL, nD, xM, an, xN, xO, xP, nE, hS, d8, nF, xQ, nG, xR int32
	var xS, nH, xT, xU, nI, hT, d9, nJ, xV, nK, xW, xX, nL, xY, cL, H int32
	var ea, eb, hU, xZ, I, nM, ec, nN, ed, x0, x1, nO, x2, x3, nP, nQ int32
	var nR, x4, ee, x5, aT, hV, nS, hW, nT, x6, nU, hX, hY, x7, x8, x9 int32
	var ya, yb, yc, hZ, h0, yd, ye, nV, ef, yf, yg, eg, eh, ao, ei, cM int32
	var yh, ej, nW, ek, yi, yj, nX, yk, yl, nY, nZ, n0, ym, el, yn, aU int32
	var h1, n1, h2, n2, yo, n3, h3, h4, yp, yq, yr, ys, yt, em, yu, yv int32
	var yw, n4, en, eo, yx, h5, yy, h6, ep, yz, aV, n5, yA, n6, h7, yB int32
	var yC, yD, yE, yF, h8, n7, yG, yH, yI, yJ, yK, yL, n8, yM, ap, yN int32
	var yO, yP, n9, aq, yQ, yR, yS, yT, oa, ar, yU, yV, yW, yX, eq, yY int32
	var yZ, ob, er, h9, y0, y1, y2, oc, y3, as, y4, y5, n, y6, ia, es int32
	var ib, aW, ic, od, et, oe, id, eu, of, ie, og, y7, y8, y9, za, ig int32
	var oh, oi, oj, ok, cN, ol, ih, om, ii, on, zb, zc, zd, ze, oo, op int32
	var oq, or, os, ot, zf, zg, o, zh, ij, ev, ik, aX, il, ou, ew, ov int32
	var im, ex, ow, in, ox, zi, zj, zk, zl, io, oy, oz, oA, oB, cO, oC int32
	var ip, oD, iq, oE, zm, zn, zo, zp, oF, oG, oH, oI, oJ, oK, zq, zr int32
	var cP, J, ey, ez, ir, zs, K, oL, eA, oM, eB, zt, zu, oN, zv, oO int32
	var zw, oP, oQ, oR, zx, eC, zy, aY, is, oS, it, oT, zz, oU, iu, iv int32
	var zA, zB, zC, zD, zE, zF, iw, ix, zG, zH, oV, eD, zI, zJ, eE, eF int32
	var at, eG, cQ, zK, eH, oW, eI, zL, zM, oX, zN, oY, zO, oZ, o0, o1 int32
	var zP, eJ, zQ, aZ, iy, o2, iz, o3, zR, o4, iA, iB, zS, zT, zU, zV int32
	var zW, eK, zX, zY, zZ, o5, eL, eM, z0, iC, z1, iD, eN, z2, a0, o6 int32
	var z3, o7, iE, z4, z5, z6, z7, z8, iF, o8, z9, Aa, Ab, Ac, Ad, cR int32
	var cS, Ae, o9, Af, au, Ag, Ah, Ai, eO, Aj, Ak, Al, Am, iG, pa, pb int32
	var pc, pd, pe, pf, iH, eP, An, a1, pg, Ao, ph, iI, Ap, Aq, Ar, As int32
	var eQ, eR, iJ, At, iK, pi, Au, iL, pj, Av, pk, Aw, iM, iN, eS, eT int32
	var iO, eU, iP, Ax, Ay, a2, iQ, pl, Az, pm, iR, AA, AB, AC, AD, AE int32
	var bR, pn, po, pp, pq, pr, iS, AF, AG, iT, iU, iV, AH, eV, AI, a3 int32
	var iW, ps, AJ, pt, iX, AK, AL, AM, AN, AO, iY, eW, pu, bS, bT, av int32
	var aw, AP, AQ, pv, iZ, eX, i0, eY, i1, eZ, i2, i3, L, i4, pw, AR int32
	var AS, px, AT, i5, AU, i6, e0, AV, a4, py, AW, pz, i7, AX, AY, AZ int32
	var A0, A1, pA, A2, A3, A4, e1, A5, A6, A7, A8, pB, N, A9, Ba, Bb int32
	var i8, i9, pC, Bc, Bd, pD, pE, pF, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl int32
	var Bm, Bn, Bo, Bp, pG, pH, Bq, Br, ja, pI, pJ, pK, bU, pL, bV, pM int32
	var bW, pN, jb, jc, jd, pO, je, pP, pQ, cT, pR, jf, cU, pS, Bs, pT int32
	var pU, e2, Bt, pV, Bu, Bv, Bw, cV, pW, e3, pX, jg, Bx, pY, By, Bz int32
	var bX, pZ, p0, p1, cW, BA, p2, BB, p3, p4, p5, jh, p6, BC, p7, p8 int32
	var p9, e4, qa, qb, qc, qd, e5, cX, qe, qf, BD, qg, BE, ax, BF, BG int32
	var BH, BI, BJ, BK, BL, e6, BM, BN, BO, BP, e7, BQ, BR, qh, ji, BS int32
	var cY, BT, qi, BU, BV, e8, e9, A, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, BW, BX, BY, B, qj, l, jj, jk, jl int32
	var qk, ql, qm, qn, qo, qp, jm, qq, qr, qs, qt, qu, qv, qw, qx, BZ int32
	var B0, B1, B2, jn, B3, fp, B4, a5, jo, qy, B5, qz, jp, B6, B7, B8 int32
	var B9, Ca, cZ, a6, a7, ay, az, a8, a9, ba, bb, bc, bd, be, Cb, fq int32
	var fr, fs, ft, fu, fv, fw, qA, O, qB, qC, qD, c0, Cc, qE, Cd, qF int32
	var qG, qH, jq, qI, Ce, qJ, qK, jr, bY, fx, bZ, Cf, c1, c2, aA, aB int32
	var Cg, bf, aC, Ch, r, Ci, c3, c4, Cj, fy, Ck, bg, js, qL, Cl, qM int32
	var jt, Cm, Cn, Co, Cp, qN, qO, qP, qQ int32
	var bh, ju, qR, fz, qS, qT, Cq, Cr, Cs, Ct, Cu, Cv, qU, qV, qW, jv int64
	var Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL int64
	var CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1 int64
	var C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh int64
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx int64
	var Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN int64
	var DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0, D1, D2, D3 int64
	var D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej int64
	var qX, Ek, El, Em, En, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, qY, qZ, q0 int64
	var q1, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ, EK int64
	var EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0 int64
	var E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg int64
	var q2, q3, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu int64
	var Fv, Fw, Fx, q4, jw, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI int64
	var FJ, FK, FL, FM, FN, FO, FP, jx, jy, jz, q5, q6, q7, q8, FQ, FR int64
	var FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2 int64
	C = 0
	bh = 0
	q9 = m.G0
	b = q9 - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ju = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ju
	ra = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(rc)
	*(*uint8)(unsafe.Add(a, uint32(b)+182)) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(b)+181)) = uint8(rb)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ra
	qR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	fz = 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	qS = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = qS
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 80
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jA
	qT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = qT
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = qT
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = Cr
	h = b + 304
	b0 = b + 308
	j = b + 260
	bi = b + 320
	jB = b + 292
	bj = b + 288
	bk = b + 348
	P = b + 160
	D = C
	fB = 4
ag:
	Fn3195(m, b+188)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if rd == l3 {
		goto bb
	}
	fC = b + 188
	re = m.G0
	bl = re - 16
	m.G0 = bl
	b1 = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(fC)))
	Q = *(*int32)(unsafe.Add(a, uint32(rf)+80))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = Q
	if Q == 0 {
		goto o
	}
	if uint32(Q) < uint32(b1) {
		goto bc
	}
	if Q == b1 {
		goto o
	}
bd:
	rl = m.G1
	Fn258(m, fD, b1, Q, b1, rl+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	qQ = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qQ
	D = qQ
	fB = qP
	goto ag
ai:
	FQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = FT
	Cf = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Cf
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uint32(fx) < 2147483650 {
		goto aj
	}
	switch fx + 2147483646 {
	default:
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	case 4:
		goto aj
	}
	aA = m.Env.Malloc(m, int32(32))
	a = m.M
	if aA == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ
	FU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = FV
	c3 = aA
	c4 = 2
f:
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if D != Cj {
		goto ak
	}
	fy = b + 240
	Ck = m.G0
	bg = Ck - 16
	m.G0 = bg
	js = 4
	qL = *(*int32)(unsafe.Add(a, uint32(fy)))
	Cl = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	qM = qL << 1
	if uint32(js) < uint32(qM) {
		goto bi
	}
	jt = js
bj:
	Fn3691(m, bg+js, qL, Cl, jt, 4, 8)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if Cm != 1 {
		goto bk
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Co = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, Cn, Co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = jr + 592
	return
al:
	m.Env.Free(m, qK)
	a = m.M
	jr = qJ
	goto p
am:
	qB = *(*int32)(unsafe.Add(a, uint32(O)+32))
	qC = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if qC == 0 {
		goto bl
	}
	qD = qC
	c0 = qB
bm:
	Fn3227(m, c0)
	a = m.M
	Fn3228(m, c0)
	a = m.M
	Cc = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	m.Env.Free(m, Cc)
	a = m.M
	qE = qD + -1
	if qE != 0 {
		qD = qE
		c0 = c0 + 28
		goto bm
	}
bl:
	Cd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if Cd == 0 {
		goto bn
	}
	m.Env.Free(m, qB)
	a = m.M
bn:
	qF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	qG = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if qG == 0 {
		goto bo
	}
	qH = qG
	jq = qF
bp:
	Fn3229(m, jq)
	a = m.M
	qI = qH + -1
	if qI != 0 {
		qH = qI
		jq = jq + 8
		goto bp
	}
bo:
	Ce = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if Ce == 0 {
		jr = O
		goto p
	}
	qJ = O
	qK = qF
	goto al
g:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qA
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fq
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fr
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q8
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q7
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q6
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = q5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = qA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Fn3209(m, b+80)
	a = m.M
	O = b
	goto am
a:
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fq = a9
	fr = ba
	fs = bc
	ft = bd
	fu = be
	fv = bb
	fw = Cb
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a7
	D = ay
	fB = az
	goto ag
an:
	if gE == 0 {
		goto bq
	}
	lT = gE
	do = gF
br:
	uj = *(*int32)(unsafe.Add(a, uint32(do)))
	if uj == 0 {
		goto bs
	}
	uk = *(*int32)(unsafe.Add(a, uint32(do+4)))
	m.Env.Free(m, uk)
	a = m.M
bs:
	lU = lT + -1
	if lU != 0 {
		lT = lU
		do = do + 36
		goto br
	}
bq:
	if lS == 0 {
		goto bt
	}
	m.Env.Free(m, gF)
	a = m.M
bt:
	Fn3209(m, b+80)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ul = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gG != ul {
		goto ao
	}
	lV = 16
	dp = b + lV
	um = m.G0
	aE = um - lV
	m.G0 = aE
	gH = 4
	lW = *(*int32)(unsafe.Add(a, uint32(dp)))
	un = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	lX = lW << 1
	if uint32(gH) < uint32(lX) {
		goto bu
	}
	gI = gH
bv:
	Fn3691(m, aE+gH, lW, un, gI, 4, 8)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if uo != 1 {
		goto bw
	}
	up = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	uq = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn257(m, up, uq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn2748(m, 116, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	uh = m.G1
	ui = m.G1
	Fn296(m, ui+76355, 43, uh+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	uf = m.G1
	ug = m.G1
	Fn296(m, ug+76355, 43, uf+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	ud = m.G1
	ue = m.G1
	Fn296(m, ue+76355, 43, ud+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ub = m.G1
	uc = m.G1
	Fn296(m, uc+76355, 43, ub+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	t9 = m.G1
	ua = m.G1
	Fn296(m, ua+76355, 43, t9+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	t7 = m.G1
	t8 = m.G1
	Fn296(m, t8+76355, 43, t7+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	t5 = m.G1
	t6 = m.G1
	Fn296(m, t6+76355, 43, t5+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	t3 = m.G1
	t4 = m.G1
	Fn296(m, t4+76355, 43, t3+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tI
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = En
	Fn3207(m, b+280, b+188, b+552)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lN == -1 {
		goto bG
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Er
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	tL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fq = tK
	fr = gC
	fs = gB
	ft = tL
	fu = lN
	fv = tM
	fw = tN
	goto g
ap:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if D == 0 {
		goto bH
	}
	gA = gz
	lL = D
bI:
	Fn3206(m, gA)
	a = m.M
	lM = lL + -1
	if lM != 0 {
		gA = gA + 8
		lL = lM
		goto bI
	}
bH:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if tH == 0 {
		goto bJ
	}
	m.Env.Free(m, gz)
	a = m.M
bJ:
	if dm != -1 {
		fq = gu
		fr = gv
		fs = gw
		ft = gx
		fu = dm
		fv = gy
		fw = lK
		goto g
	}
	gE = gu
	lO = gv
	lP = gz
	lQ = gw
	gF = gx
	lR = dm
	qY = qX
	lS = gy
	goto an
bK:
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ej
	tG = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tG
	gu = lc
	gv = lg
	gw = lf
	gx = ld
	dm = lh
	qX = bh
	gy = le
	lK = lb
	goto ap
bL:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tE
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D7
	Fn3205(m, b+280, b+188, b+552)
	a = m.M
	D8 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D9
	lE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lJ == -1 {
		goto bM
	}
	tF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tF
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Ed
	a9 = lE
	ba = lI
	bb = lG
	bc = lH
	bd = lF
	be = lJ
	goto a
bN:
	tC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tC
	DS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = DV
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 5
	Fn3204(m, b+280, b+188, b+552, b+484)
	a = m.M
	DW = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = DX
	ly = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lD == -1 {
		goto bO
	}
	tD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tD
	DY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D1
	a9 = ly
	ba = lC
	bb = lA
	bc = lB
	bd = lz
	be = lD
	goto a
bP:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tA
	DG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = DJ
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 4
	Fn3204(m, b+280, b+188, b+552, b+484)
	a = m.M
	DK = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = DL
	ls = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lx == -1 {
		goto bQ
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tB
	DM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = DP
	a9 = ls
	ba = lw
	bb = lu
	bc = lv
	bd = lt
	be = lx
	goto a
bR:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ty
	Du = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Dx
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 3
	Fn3204(m, b+280, b+188, b+552, b+484)
	a = m.M
	Dy = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Dz
	lm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lr == -1 {
		goto bS
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = DD
	a9 = lm
	ba = lq
	bb = lo
	bc = lp
	bd = ln
	be = lr
	goto a
bT:
	Fn3202(m, b+280, b+188)
	a = m.M
	C6 = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C9
	tn = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tn
	lb = *(*int32)(unsafe.Add(a, uint32(b)+344))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+300))
	le = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	li = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if li == -2 {
		goto bK
	}
	Da = *(*int64)(unsafe.Add(a, uint32(bk)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(bk)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(bk)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Dj
	to = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = to
	g = m.Env.Malloc(m, int32(116))
	a = m.M
	if g == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = lc
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ld
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = le
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lf
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lg
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = lh
	*(*int32)(unsafe.Add(a, uint32(g))) = li
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = Dn
	tp = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = tp
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lb
	Do = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(g)+108)) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(g)+100)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(g)+92)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = Dt
	tq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if D != tq {
		gt = fB
		goto aq
	}
	dl = b + 240
	tr = m.G0
	aD = tr - 16
	m.G0 = aD
	gr = 4
	lj = *(*int32)(unsafe.Add(a, uint32(dl)))
	ts = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lk = lj << 1
	if uint32(gr) < uint32(lk) {
		goto bU
	}
	gs = gr
bV:
	Fn3691(m, aD+gr, lj, ts, gs, 4, 8)
	a = m.M
	tt = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if tt != 1 {
		goto bW
	}
	tu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, tu, tv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	tl = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tl
	CU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = CX
	Fn3201(m, b+280, b+188, b+552)
	a = m.M
	CY = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = CZ
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	la = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if la == -1 {
		goto bY
	}
	tm = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tm
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C3
	a9 = k5
	ba = k9
	bb = k7
	bc = k8
	bd = k6
	be = la
	goto a
bZ:
	tj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tj
	CI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = CL
	Fn3200(m, b+280, b+188, b+552)
	a = m.M
	CM = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = CN
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if k4 == -1 {
		goto b0
	}
	tk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tk
	CO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = CR
	a9 = kZ
	ba = k3
	bb = k1
	bc = k2
	bd = k0
	be = k4
	goto a
b1:
	th = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = th
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Cz
	Fn3199(m, b+280, b+188, b+552)
	a = m.M
	CA = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = CB
	kT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if kY == -1 {
		goto b2
	}
	ti = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ti
	CC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = CF
	a9 = kT
	ba = kX
	bb = kV
	bc = kW
	bd = kU
	be = kY
	goto a
ar:
	fF = b + 188
	rm = m.G0
	bm = rm - 16
	m.G0 = bm
	b4 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(fF)))
	R = *(*int32)(unsafe.Add(a, uint32(rn)+80))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = R
	if R == 0 {
		goto q
	}
	if uint32(R) < uint32(b4) {
		goto b3
	}
	if R == b4 {
		goto q
	}
b4:
	rt = m.G1
	Fn258(m, fG, b4, R, b4, rt+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	switch b3 + -123 {
	case 0:
		goto bL
	case 1:
		goto bX
	default:
		goto ar
	}
b6:
	switch b3 + -40 {
	case 0:
		goto b1
	case 1:
		goto bZ
	case 2:
		goto bP
	case 3:
		goto bN
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto ar
	case 23:
		goto bR
	case 51:
		goto bT
	default:
		goto b5
	}
o:
	if Q == b1 {
		goto b7
	}
	c5 = fD + Q
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	if b2 <= -1 {
		goto b8
	}
	b3 = b2 & 255
r:
	m.G0 = bl + 16
	goto b6
bc:
	rg = int32(*(*int8)(unsafe.Add(a, uint32(fD+Q))))
	if rg < -64 {
		goto bd
	}
	goto o
b9:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+3)))
	b3 = jD<<6 | rk&63 | fE<<18&1835008
	goto r
b7:
	rj = m.G2
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(rj+32)<<32 | base.I64_extend_i32_u(bl+4)
	jE = m.G1
	Fn217(m, jE+1099, bl+8, jE+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+1)))
	jC = rh & 63
	fE = b2 & 31
	if !(4294967263 < uint32(b2)) {
		b3 = fE<<6 | jC
		goto r
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+2)))
	jD = jC<<6 | ri&63
	if 4294967280 <= uint32(b2) {
		goto b9
	}
	b3 = jD | fE<<12
	goto r
ca:
	Fn3198(m, b+280, b+188)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if kR == -1 {
		bY = kO
		fx = kQ
		bZ = kP
		goto ai
	}
	qU = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qW
	jv = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jv
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qV
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qW
	te = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	tg = *(*int32)(unsafe.Add(a, uint32(b)+340))
	gu = kO
	gv = kQ
	gw = kP
	gx = te
	dm = kR
	qX = jv
	gy = tf
	lK = tg
	goto ap
h:
	td = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bY = dj
	fx = dk
	bZ = td
	goto ai
cb:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ge = b + 188
	sO = m.G0
	bC = sO - 16
	m.G0 = bC
	cp = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(ge)))
	ab = *(*int32)(unsafe.Add(a, uint32(sP)+80))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ab
	if ab == 0 {
		goto s
	}
	if uint32(ab) < uint32(cp) {
		goto cc
	}
	if ab == cp {
		goto s
	}
cd:
	sV = m.G1
	Fn258(m, gf, cp, ab, cp, sV+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	sm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	f3 = b + 188
	sn = m.G0
	bx = sn - 16
	m.G0 = bx
	cj = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	so = *(*int32)(unsafe.Add(a, uint32(f3)))
	Y = *(*int32)(unsafe.Add(a, uint32(so)+80))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = Y
	if Y == 0 {
		goto t
	}
	if uint32(Y) < uint32(cj) {
		goto cf
	}
	if Y == cj {
		goto t
	}
cg:
	su = m.G1
	Fn258(m, f4, cj, Y, cj, su+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fS = b + 188
	rX = m.G0
	bs = rX - 16
	m.G0 = bs
	cd = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(fS)))
	V = *(*int32)(unsafe.Add(a, uint32(rY)+80))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = V
	if V == 0 {
		goto u
	}
	if uint32(V) < uint32(cd) {
		goto ci
	}
	if V == cd {
		goto u
	}
cj:
	r4 = m.G1
	Fn258(m, fT, cd, V, cd, r4+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fI = b + 188
	rv = m.G0
	bn = rv - 16
	m.G0 = bn
	b7 = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(fI)))
	S = *(*int32)(unsafe.Add(a, uint32(rw)+80))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = S
	if S == 0 {
		goto v
	}
	if uint32(S) < uint32(b7) {
		goto cl
	}
	if S == b7 {
		goto v
	}
cm:
	rC = m.G1
	Fn258(m, fJ, b7, S, b7, rC+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	switch base.I32_rotl(b6+-36, int32(31)) {
	case 0:
		goto cb
	default:
		goto ck
	case 5:
		goto ch
	case 28:
		goto ca
	case 29:
		goto ce
	}
q:
	if R == b4 {
		goto co
	}
	c6 = fG + R
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	if b5 <= -1 {
		goto cp
	}
	b6 = b5 & 255
w:
	m.G0 = bm + 16
	goto cn
b3:
	ro = int32(*(*int8)(unsafe.Add(a, uint32(fG+R))))
	if ro < -64 {
		goto b4
	}
	goto q
cq:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+3)))
	b6 = jG<<6 | rs&63 | fH<<18&1835008
	goto w
co:
	rr = m.G2
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = base.I64_extend_i32_u(rr+32)<<32 | base.I64_extend_i32_u(bm+4)
	jH = m.G1
	Fn217(m, jH+1099, bm+8, jH+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+1)))
	jF = rp & 63
	fH = b5 & 31
	if !(4294967263 < uint32(b5)) {
		b6 = fH<<6 | jF
		goto w
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+2)))
	jG = jF<<6 | rq&63
	if 4294967280 <= uint32(b5) {
		goto cq
	}
	b6 = jG | fH<<12
	goto w
x:
	jM = c8 + ru
	if uint32(jM) < uint32(c8) {
		goto bF
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jN == -1 {
		goto bE
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fL = b + 188
	rE = m.G0
	bp = rE - 16
	m.G0 = bp
	b9 = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(fL)))
	T = *(*int32)(unsafe.Add(a, uint32(rF)+80))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = T
	if T == 0 {
		goto y
	}
	if uint32(T) < uint32(b9) {
		goto cr
	}
	if T == b9 {
		goto y
	}
cs:
	rL = m.G1
	Fn258(m, fM, b9, T, b9, rL+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if 2048 <= uint32(bo) {
		goto cu
	}
	c8 = 2
	goto x
cv:
	if 128 <= uint32(bo) {
		goto ct
	}
	c8 = 1
	goto x
v:
	if S == b7 {
		goto cw
	}
	c7 = fJ + S
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	if b8 <= -1 {
		goto cx
	}
	bo = b8 & 255
z:
	m.G0 = bn + 16
	goto cv
cl:
	rx = int32(*(*int8)(unsafe.Add(a, uint32(fJ+S))))
	if rx < -64 {
		goto cm
	}
	goto v
cy:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+3)))
	bo = jJ<<6 | rB&63 | fK<<18&1835008
	goto z
cw:
	rA = m.G2
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = base.I64_extend_i32_u(rA+32)<<32 | base.I64_extend_i32_u(bn+4)
	jK = m.G1
	Fn217(m, jK+1099, bn+8, jK+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+1)))
	jI = ry & 63
	fK = b8 & 31
	if !(4294967263 < uint32(b8)) {
		bo = fK<<6 | jI
		goto z
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
	jJ = jI<<6 | rz&63
	if 4294967280 <= uint32(b8) {
		goto cy
	}
	bo = jJ | fK<<12
	goto z
cu:
	if uint32(bo) < 65536 {
		goto cz
	}
	jL = 4
cA:
	c8 = jL
	goto x
cz:
	jL = 3
	goto cA
cB:
	rM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(jB)+8)) = rM
	Cs = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(jB))) = Cs
	cc = b + 188
	bq = *(*int32)(unsafe.Add(a, uint32(cc)))
	jR = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	br = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if jR == br {
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	rN = Fn3196(m, cc)
	a = m.M
	if rN != 10 {
		goto cC
	}
	if fO == -1 {
		goto cD
	}
	jT = 1
	jU = jT
	jV = fO + jT
cE:
	fP = Fn3196(m, cc)
	a = m.M
	if 128 <= uint32(fP) {
		goto cF
	}
	fQ = 1
as:
	*(*int32)(unsafe.Add(a, uint32(bq)+88)) = jU
	*(*int32)(unsafe.Add(a, uint32(bq)+84)) = jV
	U = fQ + jR
	*(*int32)(unsafe.Add(a, uint32(bq)+80)) = U
	fR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if U == 0 {
		goto A
	}
	if uint32(U) < uint32(br) {
		goto cG
	}
	if U == br {
		goto A
	}
cH:
	rS = m.G1
	Fn258(m, fR, br, U, br, rS+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if T == b9 {
		goto cI
	}
	c9 = fM + T
	ca = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	if ca <= -1 {
		goto cJ
	}
	cb = ca & 255
B:
	m.G0 = bp + 16
	goto cB
cr:
	rG = int32(*(*int8)(unsafe.Add(a, uint32(fM+T))))
	if rG < -64 {
		goto cs
	}
	goto y
cK:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+3)))
	cb = jP<<6 | rK&63 | fN<<18&1835008
	goto B
cI:
	rJ = m.G2
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(rJ+32)<<32 | base.I64_extend_i32_u(bp+4)
	jQ = m.G1
	Fn217(m, jQ+1099, bp+8, jQ+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+1)))
	jO = rH & 63
	fN = ca & 31
	if !(4294967263 < uint32(ca)) {
		cb = fN<<6 | jO
		goto B
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+2)))
	jP = jO<<6 | rI&63
	if 4294967280 <= uint32(ca) {
		goto cK
	}
	cb = jP | fN<<12
	goto B
cL:
	rT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(rT)
	jX = 1
	rU = base.B2i32(cb == 10)
	if cb == 10 {
		goto cM
	}
	jY = jN + jX
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = rD + rU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jM
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b6
	jZ = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jZ
	rV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dj = rV
	dk = jZ
	goto h
i:
	goto cL
cD:
	rP = m.G1
	Fn247(m, rP+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	if jS != -1 {
		jU = jS + 1
		jV = fO
		goto cE
	}
	rO = m.G1
	Fn247(m, rO+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if !(2048 <= uint32(fP)) {
		fQ = 2
		goto as
	}
	if uint32(fP) < 65536 {
		goto cO
	}
	jW = 4
cP:
	fQ = jW
	goto as
cO:
	jW = 3
	goto cP
A:
	if U == br {
		goto i
	}
	rR = int32(*(*int8)(unsafe.Add(a, uint32(fR+U))))
	if -1 < rR {
		goto i
	}
	goto i
cG:
	rQ = int32(*(*int8)(unsafe.Add(a, uint32(fR+U))))
	if rQ < -64 {
		goto cH
	}
	goto A
cM:
	jY = jX
	goto cN
C:
	fV = db + rW
	if uint32(fV) < uint32(db) {
		goto bD
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if j4 == -1 {
		goto bC
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fW = b + 188
	r6 = m.G0
	bu = r6 - 16
	m.G0 = bu
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(fW)))
	W = *(*int32)(unsafe.Add(a, uint32(r7)+80))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = W
	if W == 0 {
		goto D
	}
	if uint32(W) < uint32(cf) {
		goto cQ
	}
	if W == cf {
		goto D
	}
cR:
	sd = m.G1
	Fn258(m, fX, cf, W, cf, sd+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	if 2048 <= uint32(bt) {
		goto cT
	}
	db = 2
	goto C
cU:
	if 128 <= uint32(bt) {
		goto cS
	}
	db = 1
	goto C
u:
	if V == cd {
		goto cV
	}
	da = fT + V
	ce = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	if ce <= -1 {
		goto cW
	}
	bt = ce & 255
E:
	m.G0 = bs + 16
	goto cU
ci:
	rZ = int32(*(*int8)(unsafe.Add(a, uint32(fT+V))))
	if rZ < -64 {
		goto cj
	}
	goto u
cX:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+3)))
	bt = j1<<6 | r3&63 | fU<<18&1835008
	goto E
cV:
	r2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = base.I64_extend_i32_u(r2+32)<<32 | base.I64_extend_i32_u(bs+4)
	j2 = m.G1
	Fn217(m, j2+1099, bs+8, j2+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	j0 = r0 & 63
	fU = ce & 31
	if !(4294967263 < uint32(ce)) {
		bt = fU<<6 | j0
		goto E
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	j1 = j0<<6 | r1&63
	if 4294967280 <= uint32(ce) {
		goto cX
	}
	bt = j1 | fU<<12
	goto E
cT:
	if uint32(bt) < 65536 {
		goto cY
	}
	j3 = 4
cZ:
	db = j3
	goto C
cY:
	j3 = 3
	goto cZ
c0:
	se = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = se
	Ct = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = Ct
	ci = b + 188
	bv = *(*int32)(unsafe.Add(a, uint32(ci)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bv)+80))
	bw = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if j8 == bw {
		goto j
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	sf = Fn3196(m, ci)
	a = m.M
	if sf != 10 {
		goto c1
	}
	if fZ == -1 {
		goto c2
	}
	ka = 1
	kb = ka
	kc = fZ + ka
c3:
	f0 = Fn3196(m, ci)
	a = m.M
	if 128 <= uint32(f0) {
		goto c4
	}
	f1 = 1
at:
	*(*int32)(unsafe.Add(a, uint32(bv)+88)) = kb
	*(*int32)(unsafe.Add(a, uint32(bv)+84)) = kc
	X = f1 + j8
	*(*int32)(unsafe.Add(a, uint32(bv)+80)) = X
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if X == 0 {
		goto F
	}
	if uint32(X) < uint32(bw) {
		goto c5
	}
	if X == bw {
		goto F
	}
c6:
	sk = m.G1
	Fn258(m, f2, bw, X, bw, sk+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if W == cf {
		goto c7
	}
	dc = fX + W
	cg = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	if cg <= -1 {
		goto c8
	}
	ch = cg & 255
G:
	m.G0 = bu + 16
	goto c0
cQ:
	r8 = int32(*(*int8)(unsafe.Add(a, uint32(fX+W))))
	if r8 < -64 {
		goto cR
	}
	goto D
c9:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+3)))
	ch = j6<<6 | sc&63 | fY<<18&1835008
	goto G
c7:
	sb = m.G2
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = base.I64_extend_i32_u(sb+32)<<32 | base.I64_extend_i32_u(bu+4)
	j7 = m.G1
	Fn217(m, j7+1099, bu+8, j7+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	j5 = r9 & 63
	fY = cg & 31
	if !(4294967263 < uint32(cg)) {
		ch = fY<<6 | j5
		goto G
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
	j6 = j5<<6 | sa&63
	if 4294967280 <= uint32(cg) {
		goto c9
	}
	ch = j6 | fY<<12
	goto G
da:
	ke = 1
	sl = base.B2i32(ch == 10)
	if ch == 10 {
		goto db
	}
	kf = j4 + ke
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r5 + sl
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fV
	kg = -2147483644
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kg
	dj = fV
	dk = kg
	goto h
j:
	goto da
c2:
	sh = m.G1
	Fn247(m, sh+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	if j9 != -1 {
		kb = j9 + 1
		kc = fZ
		goto c3
	}
	sg = m.G1
	Fn247(m, sg+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	if !(2048 <= uint32(f0)) {
		f1 = 2
		goto at
	}
	if uint32(f0) < 65536 {
		goto dd
	}
	kd = 4
de:
	f1 = kd
	goto at
dd:
	kd = 3
	goto de
F:
	if X == bw {
		goto j
	}
	sj = int32(*(*int8)(unsafe.Add(a, uint32(f2+X))))
	if -1 < sj {
		goto j
	}
	goto j
c5:
	si = int32(*(*int8)(unsafe.Add(a, uint32(f2+X))))
	if si < -64 {
		goto c6
	}
	goto F
db:
	kf = ke
	goto dc
H:
	f6 = de + sm
	if uint32(f6) < uint32(de) {
		goto bB
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kl == -1 {
		goto bA
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	f7 = b + 188
	sw = m.G0
	bz = sw - 16
	m.G0 = bz
	cl = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(f7)))
	Z = *(*int32)(unsafe.Add(a, uint32(sx)+80))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = Z
	if Z == 0 {
		goto I
	}
	if uint32(Z) < uint32(cl) {
		goto df
	}
	if Z == cl {
		goto I
	}
dg:
	sD = m.G1
	Fn258(m, f8, cl, Z, cl, sD+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	if 2048 <= uint32(by) {
		goto di
	}
	de = 2
	goto H
dj:
	if 128 <= uint32(by) {
		goto dh
	}
	de = 1
	goto H
t:
	if Y == cj {
		goto dk
	}
	dd = f4 + Y
	ck = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	if ck <= -1 {
		goto dl
	}
	by = ck & 255
J:
	m.G0 = bx + 16
	goto dj
cf:
	sp = int32(*(*int8)(unsafe.Add(a, uint32(f4+Y))))
	if sp < -64 {
		goto cg
	}
	goto t
dm:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+3)))
	by = ki<<6 | st&63 | f5<<18&1835008
	goto J
dk:
	ss = m.G2
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = base.I64_extend_i32_u(ss+32)<<32 | base.I64_extend_i32_u(bx+4)
	kj = m.G1
	Fn217(m, kj+1099, bx+8, kj+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	kh = sq & 63
	f5 = ck & 31
	if !(4294967263 < uint32(ck)) {
		by = f5<<6 | kh
		goto J
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+2)))
	ki = kh<<6 | sr&63
	if 4294967280 <= uint32(ck) {
		goto dm
	}
	by = ki | f5<<12
	goto J
di:
	if uint32(by) < 65536 {
		goto dn
	}
	kk = 4
do:
	de = kk
	goto H
dn:
	kk = 3
	goto do
dp:
	sE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = sE
	Cu = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = Cu
	co = b + 188
	bA = *(*int32)(unsafe.Add(a, uint32(co)))
	kp = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if kp == bB {
		goto k
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	ga = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	sF = Fn3196(m, co)
	a = m.M
	if sF != 10 {
		goto dq
	}
	if ga == -1 {
		goto dr
	}
	kr = 1
	ks = kr
	kt = ga + kr
ds:
	gb = Fn3196(m, co)
	a = m.M
	if 128 <= uint32(gb) {
		goto dt
	}
	gc = 1
au:
	*(*int32)(unsafe.Add(a, uint32(bA)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(bA)+84)) = kt
	aa = gc + kp
	*(*int32)(unsafe.Add(a, uint32(bA)+80)) = aa
	gd = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if aa == 0 {
		goto K
	}
	if uint32(aa) < uint32(bB) {
		goto du
	}
	if aa == bB {
		goto K
	}
dv:
	sK = m.G1
	Fn258(m, gd, bB, aa, bB, sK+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if Z == cl {
		goto dw
	}
	df = f8 + Z
	cm = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	if cm <= -1 {
		goto dx
	}
	cn = cm & 255
L:
	m.G0 = bz + 16
	goto dp
df:
	sy = int32(*(*int8)(unsafe.Add(a, uint32(f8+Z))))
	if sy < -64 {
		goto dg
	}
	goto I
dy:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(df)+3)))
	cn = kn<<6 | sC&63 | f9<<18&1835008
	goto L
dw:
	sB = m.G2
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = base.I64_extend_i32_u(sB+32)<<32 | base.I64_extend_i32_u(bz+4)
	ko = m.G1
	Fn217(m, ko+1099, bz+8, ko+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1)))
	km = sz & 63
	f9 = cm & 31
	if !(4294967263 < uint32(cm)) {
		cn = f9<<6 | km
		goto L
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(df)+2)))
	kn = km<<6 | sA&63
	if 4294967280 <= uint32(cm) {
		goto dy
	}
	cn = kn | f9<<12
	goto L
dz:
	sL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(sL)
	kv = 1
	sM = base.B2i32(cn == 10)
	if cn == 10 {
		goto dA
	}
	kw = kl + kv
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = sv + sM
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f6
	kx = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kx
	dj = f6
	dk = kx
	goto h
k:
	goto dz
dr:
	sH = m.G1
	Fn247(m, sH+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	if kq != -1 {
		ks = kq + 1
		kt = ga
		goto ds
	}
	sG = m.G1
	Fn247(m, sG+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	if !(2048 <= uint32(gb)) {
		gc = 2
		goto au
	}
	if uint32(gb) < 65536 {
		goto dC
	}
	ku = 4
dD:
	gc = ku
	goto au
dC:
	ku = 3
	goto dD
K:
	if aa == bB {
		goto k
	}
	sJ = int32(*(*int8)(unsafe.Add(a, uint32(gd+aa))))
	if -1 < sJ {
		goto k
	}
	goto k
du:
	sI = int32(*(*int8)(unsafe.Add(a, uint32(gd+aa))))
	if sI < -64 {
		goto dv
	}
	goto K
dA:
	kw = kv
	goto dB
M:
	gh = dh + sN
	if uint32(gh) < uint32(dh) {
		goto bz
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kC == -1 {
		goto by
	}
	sW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gi = b + 188
	sX = m.G0
	bE = sX - 16
	m.G0 = bE
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(gi)))
	ac = *(*int32)(unsafe.Add(a, uint32(sY)+80))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ac
	if ac == 0 {
		goto N
	}
	if uint32(ac) < uint32(cr) {
		goto dE
	}
	if ac == cr {
		goto N
	}
dF:
	s4 = m.G1
	Fn258(m, gj, cr, ac, cr, s4+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	if 2048 <= uint32(bD) {
		goto dH
	}
	dh = 2
	goto M
dI:
	if 128 <= uint32(bD) {
		goto dG
	}
	dh = 1
	goto M
s:
	if ab == cp {
		goto dJ
	}
	dg = gf + ab
	cq = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	if cq <= -1 {
		goto dK
	}
	bD = cq & 255
O:
	m.G0 = bC + 16
	goto dI
cc:
	sQ = int32(*(*int8)(unsafe.Add(a, uint32(gf+ab))))
	if sQ < -64 {
		goto cd
	}
	goto s
dL:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+3)))
	bD = kz<<6 | sU&63 | gg<<18&1835008
	goto O
dJ:
	sT = m.G2
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = base.I64_extend_i32_u(sT+32)<<32 | base.I64_extend_i32_u(bC+4)
	kA = m.G1
	Fn217(m, kA+1099, bC+8, kA+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+1)))
	ky = sR & 63
	gg = cq & 31
	if !(4294967263 < uint32(cq)) {
		bD = gg<<6 | ky
		goto O
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	kz = ky<<6 | sS&63
	if 4294967280 <= uint32(cq) {
		goto dL
	}
	bD = kz | gg<<12
	goto O
dH:
	if uint32(bD) < 65536 {
		goto dM
	}
	kB = 4
dN:
	dh = kB
	goto M
dM:
	kB = 3
	goto dN
dO:
	s5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = s5
	Cv = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = Cv
	cu = b + 188
	bF = *(*int32)(unsafe.Add(a, uint32(cu)))
	kG = *(*int32)(unsafe.Add(a, uint32(bF)+80))
	bG = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if kG == bG {
		goto l
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	gl = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	s6 = Fn3196(m, cu)
	a = m.M
	if s6 != 10 {
		goto dP
	}
	if gl == -1 {
		goto dQ
	}
	kI = 1
	kJ = kI
	kK = gl + kI
dR:
	gm = Fn3196(m, cu)
	a = m.M
	if 128 <= uint32(gm) {
		goto dS
	}
	gn = 1
av:
	*(*int32)(unsafe.Add(a, uint32(bF)+88)) = kJ
	*(*int32)(unsafe.Add(a, uint32(bF)+84)) = kK
	ad = gn + kG
	*(*int32)(unsafe.Add(a, uint32(bF)+80)) = ad
	gp = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ad == 0 {
		goto P
	}
	if uint32(ad) < uint32(bG) {
		goto dT
	}
	if ad == bG {
		goto P
	}
dU:
	tb = m.G1
	Fn258(m, gp, bG, ad, bG, tb+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if ac == cr {
		goto dV
	}
	di = gj + ac
	cs = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	if cs <= -1 {
		goto dW
	}
	ct = cs & 255
Q:
	m.G0 = bE + 16
	goto dO
dE:
	sZ = int32(*(*int8)(unsafe.Add(a, uint32(gj+ac))))
	if sZ < -64 {
		goto dF
	}
	goto N
dX:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+3)))
	ct = kE<<6 | s3&63 | gk<<18&1835008
	goto Q
dV:
	s2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = base.I64_extend_i32_u(s2+32)<<32 | base.I64_extend_i32_u(bE+4)
	kF = m.G1
	Fn217(m, kF+1099, bE+8, kF+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	kD = s0 & 63
	gk = cs & 31
	if !(4294967263 < uint32(cs)) {
		ct = gk<<6 | kD
		goto Q
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+2)))
	kE = kD<<6 | s1&63
	if 4294967280 <= uint32(cs) {
		goto dX
	}
	ct = kE | gk<<12
	goto Q
dY:
	tc = base.B2i32(ct == 10)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = sW + tc
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gh
	kM = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kM
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(gq)
	if ct == 10 {
		goto dZ
	}
	kN = kC + gq
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kN
	dj = gh
	dk = kM
	goto h
l:
	goto dY
dQ:
	s8 = m.G1
	Fn247(m, s8+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	if kH != -1 {
		kJ = kH + 1
		kK = gl
		goto dR
	}
	s7 = m.G1
	Fn247(m, s7+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	if !(2048 <= uint32(gm)) {
		gn = 2
		goto av
	}
	if uint32(gm) < 65536 {
		goto d1
	}
	kL = 4
d2:
	gn = kL
	goto av
d1:
	kL = 3
	goto d2
P:
	if ad == bG {
		goto l
	}
	ta = int32(*(*int8)(unsafe.Add(a, uint32(gp+ad))))
	if -1 < ta {
		goto l
	}
	goto l
dT:
	s9 = int32(*(*int8)(unsafe.Add(a, uint32(gp+ad))))
	if s9 < -64 {
		goto dU
	}
	goto P
dZ:
	kN = gq
	goto d0
b2:
	CG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = CH
	a6 = kT
	a7 = kX
	ay = kV
	az = kW
	a8 = kU
	goto b
b0:
	CS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = CT
	a6 = kZ
	a7 = k3
	ay = k1
	az = k2
	a8 = k0
	goto b
bY:
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = C5
	a6 = k5
	a7 = k9
	ay = k7
	az = k8
	a8 = k6
	goto b
aq:
	ll = gt + D<<3
	*(*int32)(unsafe.Add(a, uint32(ll)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ll))) = 7
	qP = gt
	goto ah
d3:
	tx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gt = tx
	goto aq
bU:
	gs = lk
	goto bV
bW:
	tw = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(dl))) = gs
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = tw
	m.G0 = aD + 16
	goto d3
bS:
	DE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = DF
	a6 = lm
	a7 = lq
	ay = lo
	az = lp
	a8 = ln
	goto b
bQ:
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = DR
	a6 = ls
	a7 = lw
	ay = lu
	az = lv
	a8 = lt
	goto b
bO:
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = D3
	a6 = ly
	a7 = lC
	ay = lA
	az = lB
	a8 = lz
	goto b
bM:
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(j))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Ef
	a6 = lE
	a7 = lI
	ay = lG
	az = lH
	a8 = lF
	goto b
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gC
	Fn3208(m, b+280, b+188, b+496)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if gD != -1 {
		Es = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = Es
		Et = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = Et
		Eu = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = Eu
		Ev = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ev
		tO = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = tO
		tP = *(*int32)(unsafe.Add(a, uint32(b)+300))
		tQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
		tR = *(*int32)(unsafe.Add(a, uint32(b)+292))
		tS = *(*int32)(unsafe.Add(a, uint32(b)+288))
		tT = *(*int32)(unsafe.Add(a, uint32(b)+284))
		tU = *(*int32)(unsafe.Add(a, uint32(b)+340))
		Fn3206(m, b+496)
		a = m.M
		fq = tP
		fr = tT
		fs = tS
		ft = tQ
		fu = gD
		fv = tR
		fw = tU
		goto g
	}
	tV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if tV == 0 {
		tW = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
		tX = *(*int32)(unsafe.Add(a, uint32(b)+88))
		tY = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = 17179869184
		gE = tW
		lO = gC
		lP = h
		lQ = gB
		gF = tX
		lR = gD
		qY = bh
		lS = tY
		goto an
	}
	tZ = m.G1
	t0 = m.G0
	dn = t0 - 16
	m.G0 = dn
	t1 = m.G2
	*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_extend_i32_u(t1+69)<<32 | base.I64_extend_i32_u(dn+15)
	t2 = m.G1
	Fn217(m, t2+3861, dn, tZ+536076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lY = 3
	lZ = gJ + gG<<(uint(lY)%32)
	*(*int32)(unsafe.Add(a, uint32(lZ)+4)) = lQ
	*(*int32)(unsafe.Add(a, uint32(lZ))) = lO
	l4 = gG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	us = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+83)))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	l5 = 0
	i = l0
	f = l1
	d = b
	cv = gJ
	l6 = lP
	gK = j
	gL = l5
	l7 = b + 284
	dq = b + 568
	l8 = lR
	qZ = qY
	dr = l5
	l9 = b + 412
	ds = l1 + 77
	dt = gJ + l4<<(uint(lY)%32)
	gM = us
	gN = ut
	ma = C
d4:
	mb = d + 536
	if dr != 8 {
		goto d5
	}
	du = mb
	gO = 0
	gP = gL
	gQ = cv
	gR = 8
aw:
	*(*int32)(unsafe.Add(a, uint32(du))) = gO
	mf = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if mf == 0 {
		goto d6
	}
	uu = *(*int32)(unsafe.Add(a, uint32(d)+496))
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+4)))
	*(*uint16)(unsafe.Add(a, uint32(dq)+4)) = uint16(uv)
	uw = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = uw
	*(*uint8)(unsafe.Add(a, uint32(d)+575)) = uint8(gN)
	q0 = 4
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = q0
	q1 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = q1
	*(*uint8)(unsafe.Add(a, uint32(d)+574)) = uint8(gM)
	Ew = *(*int64)(unsafe.Add(a, uint32(mf)))
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = Ew
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = d + 552
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = q0
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = q1
	cw = i
	cx = f
	c = d
	bH = 4
	aF = uu
	E = gK
	cy = gP
	cz = gQ
	e = l7
	cA = dq
	bI = 0
	F = l8
	Ex = qZ
	cB = gR
	G = l9
	cC = ds
	cD = dt
	cE = gM
	cF = gN
	s = ma
ax:
	gS = aF + 4
	dv = *(*int32)(unsafe.Add(a, uint32(gS)))
	ux = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch ux + -7 {
	case 0:
		goto d7
	case 1:
		goto d8
	case 2:
		goto d9
	case 3:
		goto ea
	case 4:
		goto eb
	default:
		aO = E
		aP = F
		aQ = s
	}
ay:
	z = *(*int32)(unsafe.Add(a, uint32(gS)))
	wf = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch wf + -7 {
	case 0:
		goto ec
	case 1:
		goto ed
	case 2:
		goto ee
	case 3:
		goto ef
	case 4:
		goto eg
	default:
		bS = bH
		bT = aO
		av = aP
		aw = aQ
	}
m:
	AP = *(*int32)(unsafe.Add(a, uint32(aF)))
	AQ = *(*int32)(unsafe.Add(a, uint32(gS)))
	Fn3223(m, c+280, c+512, AP, AQ)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if pv != -1 {
		e8 = cw
		e9 = cx
		A = c
		fa = pv
		fb = bS
		fc = bT
		fd = cy
		fe = cz
		ff = e
		fg = cA
		fh = av
		fi = cB
		fj = G
		fk = cC
		fl = cD
		fm = cE
		fn = cF
		fo = aw
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if iZ == 0 {
		p8 = bS
		p9 = bT
		goto eh
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+404))
	i0 = iZ * 20
	eY = iZ
ei:
	i1 = eY + -1
	eZ = eX + i0
	i2 = *(*int32)(unsafe.Add(a, uint32(eZ+-4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(eZ+-8)))
	L = eZ + -20
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	pw = *(*int32)(unsafe.Add(a, uint32(eZ+-16)))
	switch pw {
	default:
	case 2:
		goto ej
	case 3:
		goto ek
	}
az:
	AR = *(*int32)(unsafe.Add(a, uint32(i4)))
	AS = *(*int32)(unsafe.Add(a, uint32(i4+4)))
	Fn3223(m, c+280, c+512, AR, AS)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if px != -1 {
		e8 = cw
		e9 = cx
		A = c
		fa = px
		fb = eX
		fc = L
		fd = cy
		fe = cz
		ff = e
		fg = cA
		fh = av
		fi = cB
		fj = G
		fk = cC
		fl = cD
		fm = cE
		fn = cF
		fo = aw
		goto n
	}
	if i1 != 0 {
		i0 = i0 + -20
		eY = i1
		goto ei
	}
	p8 = eX
	p9 = L
eh:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if 2147483647 <= uint32(e4) {
		goto el
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+564))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = qa
	qb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = e4 + qb
	if qa != qb {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = e4
	if e4 != 0 {
		goto en
	}
	qc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = qc
	qd = -1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = qd
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	cX = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = qc
	if cX == qd {
		goto eo
	}
	FF = *(*int64)(unsafe.Add(a, uint32(e5)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(e5)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(e5)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = FH
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cX
	qe = cX + -7
	if uint32(cX) < uint32(qe) {
		goto ep
	}
	qf = qe
eq:
	switch qf {
	case 0:
		goto er
	case 1:
		goto es
	default:
	}
	BD = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(BD+357)<<32 | base.I64_extend_i32_u(c+280)
	qg = m.G1
	BE = m.G0
	ax = BE - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = qg + 2398
	BF = 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+28)) = uint16(BF)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = qg + 534828
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ax + 12
	Fn2772(m, ax+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	goto ao
bu:
	gI = lX
	goto bv
bw:
	ur = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(dp))) = gI
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = ur
	m.G0 = aE + 16
	goto et
aA:
	BZ = *(*int32)(unsafe.Add(a, uint32(l)+400))
	if BZ == 0 {
		goto eu
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(l)+404))
	m.Env.Free(m, B0)
	a = m.M
eu:
	B1 = *(*int32)(unsafe.Add(a, uint32(l)+412))
	if B1 == 0 {
		goto ev
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(l)+416))
	m.Env.Free(m, B2)
	a = m.M
ev:
	if jl == -1 {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = jz
	*(*int64)(unsafe.Add(a, uint32(B)+36)) = jx
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = jj
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = jy
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = jk
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = base.I64_extend_i32_u(jm)<<32 | base.I64_extend_i32_u(jl)
	Fn3232(m, l+552)
	a = m.M
	O = l
	goto am
n:
	FN = *(*int64)(unsafe.Add(a, uint32(A)+312))
	FO = *(*int64)(unsafe.Add(a, uint32(A)+304))
	BW = *(*int32)(unsafe.Add(a, uint32(A)+300))
	FP = *(*int64)(unsafe.Add(a, uint32(A)+292))
	BX = *(*int32)(unsafe.Add(a, uint32(A)+288))
	BY = *(*int32)(unsafe.Add(a, uint32(A)+284))
	B = e8
	qj = e9
	l = A
	jj = BW
	jk = BX
	jl = fa
	jx = FO
	qk = fb
	ql = fc
	qm = fd
	qn = fe
	qo = ff
	qp = fg
	jm = BY
	qq = fh
	jy = FP
	jz = FN
	qr = fi
	qs = fj
	qt = fk
	qu = fl
	qv = fm
	qw = fn
	qx = fo
	goto aA
ex:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	p7 = 4
	Fn2748(m, p7, p7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	Fn194(m, 4, pK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	pB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if i8 == 255 {
		goto aC
	}
	if i8 == 2 {
		goto aC
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	pC = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = pC + 1
	if pC <= -1 {
		goto aB
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Bd = *(*int32)(unsafe.Add(a, uint32(f)+52))
	pD = i9
	pE = Bd
	pF = Bc
eB:
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = pD
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = pE
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = pF
	*(*uint8)(unsafe.Add(a, uint32(d)+340)) = uint8(i8)
	*(*uint8)(unsafe.Add(a, uint32(d)+348)) = uint8(A9)
	*(*uint8)(unsafe.Add(a, uint32(d)+347)) = uint8(Ba)
	*(*uint8)(unsafe.Add(a, uint32(d)+346)) = uint8(Bb)
	Be = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = Bf
	Bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = Bg
	Bh = *(*int32)(unsafe.Add(a, uint32(f)+69))
	*(*int32)(unsafe.Add(a, uint32(d)+349)) = Bh
	Bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = Bj
	Bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+73)))
	*(*uint16)(unsafe.Add(a, uint32(d)+353)) = uint16(Bk)
	Bl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = Bn
	Bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = Bp
	pG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+65)))
	*(*uint8)(unsafe.Add(a, uint32(d)+345)) = uint8(Br)
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(Bq)
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = pH
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = pG
	if N != 0 {
		goto eC
	}
	ja = 4
	pI = 0
	pJ = Fn3224(m, d+280, ja, pI)
	a = m.M
	Fn3225(m, d+80, pJ, ja, pI)
	a = m.M
	cT = pJ
	pR = ja
eD:
	jf = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+84))
	pS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if pS == 2 {
		goto eE
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = Bs
	Fy = *(*int64)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(d)+132))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(d)+124))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = FE
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jf
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(i))) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = pT + -1
	if pT != 1 {
		goto eF
	}
	Fn1418(m, cT)
	a = m.M
eF:
	if N != 0 {
		goto aD
	}
aE:
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if p0 == 0 {
		goto eG
	}
	p1 = p0
	cW = pZ
eH:
	Fn3227(m, cW)
	a = m.M
	Fn3228(m, cW)
	a = m.M
	BA = *(*int32)(unsafe.Add(a, uint32(cW+24)))
	m.Env.Free(m, BA)
	a = m.M
	p2 = p1 + -1
	if p2 != 0 {
		p1 = p2
		cW = cW + 28
		goto eH
	}
eG:
	BB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if BB == 0 {
		goto eI
	}
	m.Env.Free(m, pZ)
	a = m.M
eI:
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p4 == 0 {
		goto eJ
	}
	p5 = p4
	jh = p3
eK:
	Fn3229(m, jh)
	a = m.M
	p6 = p5 + -1
	if p6 != 0 {
		p5 = p6
		jh = jh + 8
		goto eK
	}
eJ:
	BC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if BC == 0 {
		jr = d
		goto p
	}
	qJ = d
	qK = p3
	goto al
eL:
	A7 = m.G1
	A8 = m.G1
	Fn296(m, A8+76355, 43, A7+529048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	if gL != 0 {
		goto eL
	}
	mc = dr + 8
	md = 1
	if cv == dt {
		du = mb
		gO = 0
		gP = md
		gQ = dt
		gR = mc
		goto aw
	}
	me = 8
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = d + me + dr
	du = d + 496
	gO = cv
	gP = md
	gQ = cv + me
	gR = mc
	goto aw
eM:
	A3 = m.G1
	A4 = m.G0
	e1 = A4 - 16
	m.G0 = e1
	A5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(e1))) = base.I64_extend_i32_u(A5+69)<<32 | base.I64_extend_i32_u(e1+15)
	A6 = m.G1
	Fn217(m, A6+3861, e1, A3+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = bK
	we = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = we + 1
	aO = bL
	aP = bM
	aQ = bN
	goto ay
aF:
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if v1 != 0 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hm = *(*int32)(unsafe.Add(a, uint32(c)+564))
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hm != v2 {
		goto aG
	}
	hn = 4
	dJ = c + 556
	v3 = m.G0
	aM = v3 - 16
	m.G0 = aM
	mN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	v4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	mO = mN << 1
	if uint32(hn) < uint32(mO) {
		goto eO
	}
	ho = hn
eP:
	Fn3691(m, aM+hn, mN, v4, ho, 4, 28)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if v5 != 1 {
		goto eQ
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	v7 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn257(m, v6, v7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+570)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+569)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+571)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	mu = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	if mu == 0 {
		mD = hc
		mE = hd
		hj = he
		mF = hf
		mG = hg
		mH = hh
		goto eS
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	bJ = 2
	mv = mu * 28
	k = 1
	hi = vZ + 24
	ae = bJ
	af = bJ
	ag = bJ
	ah = bJ
	ai = bJ
	aj = bJ
eT:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	switch v0 {
	case 0:
		goto eU
	case 1:
		goto eV
	case 2:
		goto eW
	case 3:
		goto eX
	case 4:
		goto eY
	case 5:
		goto eZ
	case 6:
		ak = k
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		goto c
	default:
	}
	ak = 0
	t = ae
	u = af
	v = ag
	w = ah
	x = ai
	y = aj
c:
	mw = mv + -28
	if mw != 0 {
		mv = mw
		k = ak
		hi = hi + 28
		ae = t
		af = u
		ag = v
		ah = w
		ai = x
		aj = y
		goto eT
	}
	if t&255 == 2 {
		goto e0
	}
	mx = t
e1:
	if u&255 == 2 {
		goto e2
	}
	my = u
e3:
	if v&255 == 2 {
		goto e4
	}
	mz = v
e5:
	if w&255 == 2 {
		goto e6
	}
	mA = w
e7:
	if x&255 == 2 {
		goto e8
	}
	mB = x
e9:
	if y&255 == 2 {
		goto fa
	}
	mC = y
fb:
	mD = my
	mE = mA
	hj = mC
	mF = mB
	mG = mz
	mH = mx
eS:
	*(*uint8)(unsafe.Add(a, uint32(c)+573)) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(mD)
	*(*uint8)(unsafe.Add(a, uint32(c)+571)) = uint8(mG)
	*(*uint8)(unsafe.Add(a, uint32(c)+570)) = uint8(mE)
	*(*uint8)(unsafe.Add(a, uint32(c)+569)) = uint8(mF)
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(hj)
	mI = hf
	mJ = hc
	hk = he
	mK = hh
	mL = hd
	hl = hg
	mM = hj
	goto aF
fc:
	vV = m.G1
	vW = m.G0
	dI = vW - 16
	m.G0 = dI
	vX = m.G2
	*(*int64)(unsafe.Add(a, uint32(dI))) = base.I64_extend_i32_u(vX+69)<<32 | base.I64_extend_i32_u(dI+15)
	vY = m.G1
	Fn217(m, vY+3861, dI, vV+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	vR = m.G1
	vS = m.G0
	dH = vS - 16
	m.G0 = dH
	vT = m.G2
	*(*int64)(unsafe.Add(a, uint32(dH))) = base.I64_extend_i32_u(vT+69)<<32 | base.I64_extend_i32_u(dH+15)
	vU = m.G1
	Fn217(m, vU+3861, dH, vR+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	vN = m.G1
	vO = m.G0
	dG = vO - 16
	m.G0 = dG
	vP = m.G2
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(vP+69)<<32 | base.I64_extend_i32_u(dG+15)
	vQ = m.G1
	Fn217(m, vQ+3861, dG, vN+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	vJ = m.G1
	vK = m.G0
	dF = vK - 16
	m.G0 = dF
	vL = m.G2
	*(*int64)(unsafe.Add(a, uint32(dF))) = base.I64_extend_i32_u(vL+69)<<32 | base.I64_extend_i32_u(dF+15)
	vM = m.G1
	Fn217(m, vM+3861, dF, vJ+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	vF = m.G1
	vG = m.G0
	dE = vG - 16
	m.G0 = dE
	vH = m.G2
	*(*int64)(unsafe.Add(a, uint32(dE))) = base.I64_extend_i32_u(vH+69)<<32 | base.I64_extend_i32_u(dE+15)
	vI = m.G1
	Fn217(m, vI+3861, dE, vF+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	vB = m.G1
	vC = m.G0
	dD = vC - 16
	m.G0 = dD
	vD = m.G2
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(vD+69)<<32 | base.I64_extend_i32_u(dD+15)
	vE = m.G1
	Fn217(m, vE+3861, dD, vB+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	if ml != 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	vt = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if gY != vt {
		goto aH
	}
	ha = 4
	dC = c + 556
	vu = m.G0
	aL = vu - 16
	m.G0 = aL
	ms = *(*int32)(unsafe.Add(a, uint32(dC)))
	vv = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	mt = ms << 1
	if uint32(ha) < uint32(mt) {
		goto fj
	}
	hb = ha
fk:
	Fn3691(m, aL+ha, ms, vv, hb, 4, 28)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if vw != 1 {
		goto fl
	}
	vx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn257(m, vx, vy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	vm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if vm == -2147483646 {
		goto eR
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+571)))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+570)))
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+569)))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	mI = vr
	mJ = vo
	hk = vs
	mK = vn
	mL = vq
	hl = vp
	mM = s
	goto aF
d7:
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if u1 == 0 {
		goto fm
	}
	u2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(u2)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn3211(m, c+280)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if u3 != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if g2 != u4 {
		goto aI
	}
	g3 = 4
	dA = c + 556
	u5 = m.G0
	aJ = u5 - 16
	m.G0 = aJ
	mo = *(*int32)(unsafe.Add(a, uint32(dA)))
	u6 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	mp = mo << 1
	if uint32(g3) < uint32(mp) {
		goto fn
	}
	g4 = g3
fo:
	Fn3691(m, aJ+g3, mo, u6, g4, 4, 28)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if u7 != 1 {
		goto fp
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	u9 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, u8, u9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	uS = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if uS != 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+564))
	uT = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if gZ != uT {
		goto aJ
	}
	g0 = 4
	dz = c + 556
	uU = m.G0
	aI = uU - 16
	m.G0 = aI
	mm = *(*int32)(unsafe.Add(a, uint32(dz)))
	uV = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	mn = mm << 1
	if uint32(g0) < uint32(mn) {
		goto fq
	}
	g1 = g0
fr:
	Fn3691(m, aI+g0, mm, uV, g1, 4, 28)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if uW != 1 {
		goto fs
	}
	uX = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	uY = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, uX, uY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if uH != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	dx = *(*int32)(unsafe.Add(a, uint32(c)+564))
	uI = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if dx != uI {
		goto aK
	}
	gW = 4
	dy = c + 556
	uJ = m.G0
	aH = uJ - 16
	m.G0 = aH
	mi = *(*int32)(unsafe.Add(a, uint32(dy)))
	uK = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	mj = mi << 1
	if uint32(gW) < uint32(mj) {
		goto ft
	}
	gX = gW
fu:
	Fn3691(m, aH+gW, mi, uK, gX, 4, 28)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if uL != 1 {
		goto fv
	}
	uM = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	uN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, uM, uN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	uy = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if uy != 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	gT = *(*int32)(unsafe.Add(a, uint32(c)+564))
	uz = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if gT != uz {
		goto aL
	}
	gU = 4
	dw = c + 556
	uA = m.G0
	aG = uA - 16
	m.G0 = aG
	mg = *(*int32)(unsafe.Add(a, uint32(dw)))
	uB = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	mh = mg << 1
	if uint32(gU) < uint32(mh) {
		goto fw
	}
	gV = gU
fx:
	Fn3691(m, aG+gU, mg, uB, gV, 4, 28)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if uC != 1 {
		goto fy
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn257(m, uD, uE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	uG = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(uG+gT*28))) = 11
	bK = gT + 1
	bL = E
	bM = F
	bN = s
	goto d
fw:
	gV = mh
	goto fx
fy:
	uF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(dw))) = gV
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = uF
	m.G0 = aG + 16
	goto aL
aK:
	uP = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(uP+dx*28))) = 14
	mk = 1
	gY = dx + mk
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = gY
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ml = uQ + mk
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = ml
	uR = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if uR != 0 {
		goto fi
	}
	aO = E
	aP = F
	aQ = s
	goto ay
ft:
	gX = mj
	goto fu
fv:
	uO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = gX
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = uO
	m.G0 = aH + 16
	goto aK
aJ:
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(u0+gZ*28))) = 13
	bK = gZ + 1
	bL = E
	bM = F
	bN = s
	goto d
fq:
	g1 = mn
	goto fr
fs:
	uZ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(dz))) = g1
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = uZ
	m.G0 = aI + 16
	goto aJ
fm:
	vc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(vc)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn3212(m, c+280)
	a = m.M
	vd = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if vd != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	ve = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if g6 != ve {
		goto aM
	}
	g7 = 4
	dB = c + 556
	vf = m.G0
	aK = vf - 16
	m.G0 = aK
	mq = *(*int32)(unsafe.Add(a, uint32(dB)))
	vg = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	mr = mq << 1
	if uint32(g7) < uint32(mr) {
		goto fz
	}
	g8 = g7
fA:
	Fn3691(m, aK+g7, mq, vg, g8, 4, 28)
	a = m.M
	vh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if vh != 1 {
		goto fB
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, vi, vj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+560))
	g5 = vb + g2*28
	*(*int32)(unsafe.Add(a, uint32(g5))) = 9
	Ey = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(g5)+4)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(g5)+12)) = Ez
	bK = g2 + 1
	bL = E
	bM = F
	bN = s
	goto d
fn:
	g4 = mp
	goto fo
fp:
	va = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(dA))) = g4
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = va
	m.G0 = aJ + 16
	goto aI
aM:
	vl = *(*int32)(unsafe.Add(a, uint32(c)+560))
	g9 = vl + g6*28
	*(*int32)(unsafe.Add(a, uint32(g9))) = 10
	EA = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(g9)+4)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(g9)+12)) = EB
	bK = g6 + 1
	bL = E
	bM = F
	bN = s
	goto d
fz:
	g8 = mr
	goto fA
fB:
	vk = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(dB))) = g8
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = vk
	m.G0 = aK + 16
	goto aM
aH:
	vA = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(vA+gY*28))) = 15
	bK = dx + 2
	bL = E
	bM = F
	bN = s
	goto d
fj:
	hb = mt
	goto fk
fl:
	vz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = hb
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = vz
	m.G0 = aL + 16
	goto aH
eZ:
	ak = k
	t = k
	u = af
	v = ag
	w = ah
	x = ai
	y = aj
	goto c
eY:
	ak = k
	t = ae
	u = k
	v = ag
	w = ah
	x = ai
	y = aj
	goto c
eX:
	ak = k
	t = ae
	u = af
	v = k
	w = ah
	x = ai
	y = aj
	goto c
eW:
	ak = k
	t = ae
	u = af
	v = ag
	w = k
	x = ai
	y = aj
	goto c
eV:
	ak = k
	t = ae
	u = af
	v = ag
	w = ah
	x = k
	y = aj
	goto c
eU:
	ak = k
	t = ae
	u = af
	v = ag
	w = ah
	x = ai
	y = k
	goto c
e0:
	mx = hh
	goto e1
e2:
	my = hc
	goto e3
e4:
	mz = hg
	goto e5
e6:
	mA = hd
	goto e7
e8:
	mB = hf
	goto e9
fa:
	mC = he
	goto fb
eN:
	wa = m.G1
	wb = m.G0
	dK = wb - 16
	m.G0 = dK
	wc = m.G2
	*(*int64)(unsafe.Add(a, uint32(dK))) = base.I64_extend_i32_u(wc+69)<<32 | base.I64_extend_i32_u(dK+15)
	wd = m.G1
	Fn217(m, wd+3861, dK, wa+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	aN = v9 + hm*28
	*(*uint8)(unsafe.Add(a, uint32(aN)+9)) = uint8(mK)
	*(*uint8)(unsafe.Add(a, uint32(aN)+8)) = uint8(mJ)
	*(*uint8)(unsafe.Add(a, uint32(aN)+7)) = uint8(hl)
	*(*uint8)(unsafe.Add(a, uint32(aN)+6)) = uint8(mL)
	*(*uint8)(unsafe.Add(a, uint32(aN)+5)) = uint8(mI)
	*(*uint8)(unsafe.Add(a, uint32(aN)+4)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(aN))) = 12
	bK = hm + 1
	bL = hk
	bM = hl
	bN = mM
	goto d
eO:
	ho = mO
	goto eP
eQ:
	v8 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ho
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = v8
	m.G0 = aM + 16
	goto aG
R:
	AH = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bI != AH {
		iY = bH
		goto aN
	}
	eV = c + 400
	AI = m.G0
	a3 = AI - 16
	m.G0 = a3
	iW = 4
	ps = *(*int32)(unsafe.Add(a, uint32(eV)))
	AJ = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	pt = ps << 1
	if uint32(iW) < uint32(pt) {
		goto fC
	}
	iX = iW
fD:
	Fn3691(m, a3+iW, ps, AJ, iX, 4, 20)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if AK != 1 {
		goto fE
	}
	AL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	AM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, AL, AM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	AG = *(*int32)(unsafe.Add(a, uint32(z)+36))
	iT = AG
	iU = 0
	iV = z
	jw = 0
	goto R
ee:
	AF = *(*int32)(unsafe.Add(a, uint32(z)+44))
	iT = AF
	iU = 1
	iV = z
	jw = 0
	goto R
aO:
	iT = iS
	iU = pr
	iV = iS
	jw = q4
	goto R
eg:
	pp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if pp == 0 {
		bS = bH
		bT = aO
		av = aP
		aw = aQ
		goto m
	}
	pq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pr = 2
	iS = pq
	q4 = base.I64_extend_i32_u(pp+-1)<<32 | base.I64_extend_i32_u(pq+8)
	goto aO
ef:
	pn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if pn == 0 {
		bS = bH
		bT = aO
		av = aP
		aw = aQ
		goto m
	}
	po = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pr = 3
	iS = po
	q4 = base.I64_extend_i32_u(pn+-1)<<32 | base.I64_extend_i32_u(po+8)
	goto aO
ec:
	mP = *(*int32)(unsafe.Add(a, uint32(z)))
	wg = base.B2i32(mP == -1)
	if mP == -1 {
		goto fF
	}
	mQ = 0
fG:
	p = z + mQ
	dL = aO
	mR = bI
	hp = wg
	bO = aP
	bP = aQ
aP:
	dM = hp & 1
	if dM == 0 {
		goto fH
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wh == 0 {
		goto fI
	}
	wi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wi)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn3211(m, c+280)
	a = m.M
	wj = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wj != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	mS = c + 280
	mT = 9
	hq = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wk = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hq != wk {
		eQ = hq
		eR = mS
		iJ = mT
		goto S
	}
	pd = hq
	pe = mS
	pf = mT
fK:
	iH = 4
	eP = c + 556
	An = m.G0
	a1 = An - 16
	m.G0 = a1
	pg = *(*int32)(unsafe.Add(a, uint32(eP)))
	Ao = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	ph = pg << 1
	if uint32(iH) < uint32(ph) {
		goto fL
	}
	iI = iH
fM:
	Fn3691(m, a1+iH, pg, Ao, iI, 4, 28)
	a = m.M
	Ap = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if Ap != 1 {
		goto fN
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Ar = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, Aq, Ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	mQ = 4
	goto fG
T:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+420))
	Ax = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if iP != Ax {
		goto aQ
	}
	Ay = m.G0
	a2 = Ay - 16
	m.G0 = a2
	iQ = 4
	pl = *(*int32)(unsafe.Add(a, uint32(G)))
	Az = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pm = pl << 1
	if uint32(iQ) < uint32(pm) {
		goto fO
	}
	iR = iQ
fP:
	Fn3691(m, a2+iQ, pl, Az, iR, 4, 24)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if AA != 1 {
		goto fQ
	}
	AB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	AC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, AB, AC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	At = *(*int32)(unsafe.Add(a, uint32(c)+560))
	iK = At + eQ*28
	*(*int32)(unsafe.Add(a, uint32(iK))) = iJ
	Fw = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	*(*int64)(unsafe.Add(a, uint32(iK)+12)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(iK)+4)) = Fx
	pi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = eQ + pi
	Au = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = Au + pi
	iL = *(*int32)(unsafe.Add(a, uint32(p)))
	pj = *(*int32)(unsafe.Add(a, uint32(iL)))
	Av = base.B2i32(pj == -1)
	if pj == -1 {
		goto fR
	}
	pk = 0
fS:
	Aw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iM = iL + pk
	iN = p
	eS = 2
	eT = iL
	iO = Av
	eU = Aw
	goto T
fH:
	ww = *(*int32)(unsafe.Add(a, uint32(p)))
	if ww != 1114118 {
		goto aR
	}
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wx == 0 {
		goto fT
	}
	wy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wy)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn3211(m, c+280)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wz != 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	mW = c + 280
	mX = 9
	hs = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wA = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hs != wA {
		dS = hs
		dT = mW
		hw = mX
		goto U
	}
	m0 = hs
	m1 = mW
	m2 = mX
fV:
	hu = 4
	dR = c + 556
	wM = m.G0
	aR = wM - 16
	m.G0 = aR
	m3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	wN = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	m4 = m3 << 1
	if uint32(hu) < uint32(m4) {
		goto fW
	}
	hv = hu
fX:
	Fn3691(m, aR+hu, m3, wN, hv, 4, 28)
	a = m.M
	wO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if wO != 1 {
		goto fY
	}
	wP = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	wQ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn257(m, wP, wQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	wp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wp)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn3212(m, c+280)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wq != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	mU = c + 280
	mV = 10
	hr = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wr = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hr == wr {
		pd = hr
		pe = mU
		pf = mV
		goto fK
	}
	eQ = hr
	eR = mU
	iJ = mV
	goto S
fJ:
	wl = m.G1
	wm = m.G0
	dN = wm - 16
	m.G0 = dN
	wn = m.G2
	*(*int64)(unsafe.Add(a, uint32(dN))) = base.I64_extend_i32_u(wn+69)<<32 | base.I64_extend_i32_u(dN+15)
	wo = m.G1
	Fn217(m, wo+3861, dN, wl+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	ws = m.G1
	wt = m.G0
	dO = wt - 16
	m.G0 = dO
	wu = m.G2
	*(*int64)(unsafe.Add(a, uint32(dO))) = base.I64_extend_i32_u(wu+69)<<32 | base.I64_extend_i32_u(dO+15)
	wv = m.G1
	Fn217(m, wv+3861, dO, ws+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1114111 < uint32(m6) {
		goto f0
	}
	m7 = 2
f1:
	switch m7 + -6 {
	case 0:
		goto f2
	case 1:
		goto f3
	default:
	}
f4:
	Fn3213(m, c+280, c+512, p)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if nd != -1 {
		e8 = cw
		e9 = cx
		A = c
		fa = nd
		fb = dM
		fc = dL
		fd = cy
		fe = cz
		ff = e
		fg = cA
		fh = bO
		fi = cB
		fj = G
		fk = cC
		fl = cD
		fm = cE
		fn = cF
		fo = bP
		goto n
	}
	ne = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if ne == 0 {
		bS = dM
		bT = dL
		av = bO
		aw = bP
		goto m
	}
	wV = *(*int32)(unsafe.Add(a, uint32(c)+416))
	hz = ne
f5:
	hA = hz + -1
	q = wV + hA*24
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	wW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch wW {
	default:
	case 1, 3:
		goto f6
	case 2:
		goto f7
	}
	if cG != 0 {
		goto f8
	}
f6:
	if cI != 1 {
		goto f9
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(cH+32))))
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wX == 0 {
		goto ga
	}
	wY = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wY != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	dU = *(*int32)(unsafe.Add(a, uint32(c)+564))
	if dU != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gd:
	xa = m.G1
	xb = m.G1
	Fn296(m, xb+76355, 43, xa+594468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	wS = *(*int32)(unsafe.Add(a, uint32(c)+560))
	hx = wS + dS*28
	*(*int32)(unsafe.Add(a, uint32(hx))) = hw
	EC = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(hx)+12)) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(hx)+4)) = ED
	m5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = dS + m5
	wT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = wT + m5
	goto aR
fT:
	wF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wF)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn3212(m, c+280)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wG != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	mY = c + 280
	mZ = 10
	ht = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wH = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if ht == wH {
		m0 = ht
		m1 = mY
		m2 = mZ
		goto fV
	}
	dS = ht
	dT = mY
	hw = mZ
	goto U
fU:
	wB = m.G1
	wC = m.G0
	dP = wC - 16
	m.G0 = dP
	wD = m.G2
	*(*int64)(unsafe.Add(a, uint32(dP))) = base.I64_extend_i32_u(wD+69)<<32 | base.I64_extend_i32_u(dP+15)
	wE = m.G1
	Fn217(m, wE+3861, dP, wB+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	wI = m.G1
	wJ = m.G0
	dQ = wJ - 16
	m.G0 = dQ
	wK = m.G2
	*(*int64)(unsafe.Add(a, uint32(dQ))) = base.I64_extend_i32_u(wK+69)<<32 | base.I64_extend_i32_u(dQ+15)
	wL = m.G1
	Fn217(m, wL+3861, dQ, wI+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	dS = m0
	dT = m1
	hw = m2
	goto U
fW:
	hv = m4
	goto fX
fY:
	wR = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(dR))) = hv
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = wR
	m.G0 = aR + 16
	goto gf
aS:
	iM = iG
	iN = iG
	eS = pa
	eT = pb
	iO = 0
	eU = pc
	goto T
gg:
	nb = 1
	nc = hy + 4
	iM = nc
	iN = nc
	eS = nb
	eT = mR
	iO = nb
	eU = bO
	goto T
f3:
	m9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if m9 == 0 {
		goto f4
	}
	na = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iG = na
	pa = 0
	pb = na + 88
	pc = m9 + -1
	goto aS
f2:
	hy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	wU = *(*int32)(unsafe.Add(a, uint32(hy)))
	if wU == -1 {
		goto gg
	}
	m8 = 0
	iG = hy
	pa = m8
	pb = 4
	pc = m8
	goto aS
f0:
	m7 = m6 + -1114112
	goto f1
aT:
	Al = m.G1
	Am = m.G1
	Fn296(m, Am+76355, 43, Al+594420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	Ah = m.G1
	Ai = m.G0
	eO = Ai - 16
	m.G0 = eO
	Aj = m.G2
	*(*int64)(unsafe.Add(a, uint32(eO))) = base.I64_extend_i32_u(Aj+69)<<32 | base.I64_extend_i32_u(eO+15)
	Ak = m.G1
	Fn217(m, Ak+3861, eO, Ah+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	Fn194(m, 1, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	Ae = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(Ae+357)<<32 | base.I64_extend_i32_u(c+280)
	o9 = m.G1
	Af = m.G0
	au = Af - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = o9 + 2295
	Ag = 1
	*(*uint16)(unsafe.Add(a, uint32(au)+28)) = uint16(Ag)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = o9 + 534876
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 12
	Fn2772(m, au+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 0
	bS = cR
	bT = cS
	av = bO
	aw = bP
	goto m
e:
	if hA != 0 {
		hz = hA
		goto f5
	}
	goto gk
gl:
	Fh = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Fj
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = hE
	if hE != 10 {
		goto gm
	}
	Fk = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = Fl
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if hD != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gp:
	y0 = m.G1
	y1 = m.G1
	Fn296(m, y1+76355, 43, y0+594452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	EU = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EW
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = hG
	if hG != 9 {
		goto gr
	}
	EX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = EY
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if hF != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gt:
	xE = m.G1
	xF = m.G1
	Fn296(m, xF+76355, 43, xE+594484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = hO
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = nx
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ny
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = nz
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = hz
	p = nw
	dL = cI
	hp = nA
	bP = hO
	goto aP
V:
	xB = *(*int32)(unsafe.Add(a, uint32(c)+560))
	hN = xB + d5*28
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM
	ES = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(hN)+12)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(hN)+4)) = ET
	nt = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = d5 + nt
	xC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = xC + nt
	nu = *(*int32)(unsafe.Add(a, uint32(cG)))
	xD = base.B2i32(nu == -1)
	if nu == -1 {
		goto gu
	}
	nv = 0
gv:
	nw = cG + nv
	nx = cG
	ny = xc
	nz = 3
	nA = xD
	hO = bP
	goto aU
aV:
	hK = 4
	d3 = c + 556
	xv = m.G0
	aS = xv - 16
	m.G0 = aS
	nr = *(*int32)(unsafe.Add(a, uint32(d3)))
	xw = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	ns = nr << 1
	if uint32(hK) < uint32(ns) {
		goto gw
	}
	hL = hK
gx:
	Fn3691(m, aS+hK, nr, xw, hL, 4, 28)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if xx != 1 {
		goto gy
	}
	xy = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	xz = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, xy, xz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	xs = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(xs+357)<<32 | base.I64_extend_i32_u(c+280)
	nn = m.G1
	xt = m.G0
	al = xt - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = nn + 2295
	xu = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(xu)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = nn + 534876
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 12
	Fn2772(m, al+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	hJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	nm = 0
	nw = hJ
	nx = hJ + 88
	ny = hJ
	nz = nm
	nA = nm
	hO = cG + -1
	goto aU
f7:
	xc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if xd == 0 {
		goto gA
	}
	xe = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(xe)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn3211(m, c+280)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if xf != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	ni = c + 280
	nj = 9
	hH = *(*int32)(unsafe.Add(a, uint32(c)+564))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hH != xg {
		d4 = ni
		d5 = hH
		hM = nj
		goto V
	}
	no = ni
	np = hH
	nq = nj
	goto aV
f9:
	Fn3213(m, c+280, c+512, cH)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if nh != -1 {
		e8 = cw
		e9 = cx
		A = c
		fa = nh
		fb = cH
		fc = cI
		fd = cy
		fe = cz
		ff = e
		fg = cA
		fh = bO
		fi = cB
		fj = G
		fk = cC
		fl = cD
		fm = cE
		fn = cF
		fo = bP
		goto n
	}
	cR = cH
	cS = cI
	goto e
gc:
	ng = -1
	hF = dU + ng
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hF
	cK = *(*int32)(unsafe.Add(a, uint32(c)+560))
	d0 = cK + hF*28
	hG = *(*int32)(unsafe.Add(a, uint32(d0)))
	EP = *(*int64)(unsafe.Add(a, uint32(d0)+20))
	EQ = *(*int64)(unsafe.Add(a, uint32(d0)+12))
	ER = *(*int64)(unsafe.Add(a, uint32(d0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ER
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = EQ
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = EP
	if hG != ng {
		goto gq
	}
	goto gd
ga:
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if w3 != 0 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+564))
	if dW != 0 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	goto aT
gb:
	wZ = m.G1
	w0 = m.G0
	dV = w0 - 16
	m.G0 = dV
	w1 = m.G2
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_extend_i32_u(w1+69)<<32 | base.I64_extend_i32_u(dV+15)
	w2 = m.G1
	Fn217(m, w2+3861, dV, wZ+571700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	nf = -1
	hB = dW + nf
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hB
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+560))
	dY = cJ + hB*28
	hC = *(*int32)(unsafe.Add(a, uint32(dY)))
	EE = *(*int64)(unsafe.Add(a, uint32(dY)+20))
	EF = *(*int64)(unsafe.Add(a, uint32(dY)+12))
	EG = *(*int64)(unsafe.Add(a, uint32(dY)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = EG
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = EF
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = EE
	if hC == nf {
		goto aT
	}
	EH = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EJ
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = hC
	if hC != 10 {
		goto gz
	}
	EK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = EL
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if hB != 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gF:
	w8 = m.G1
	w9 = m.G1
	Fn296(m, w9+76355, 43, w8+594436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	w4 = m.G1
	w5 = m.G0
	dX = w5 - 16
	m.G0 = dX
	w6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(dX))) = base.I64_extend_i32_u(w6+69)<<32 | base.I64_extend_i32_u(dX+15)
	w7 = m.G1
	Fn217(m, w7+3861, dX, w4+571700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	hD = dW + -2
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hD
	dZ = cJ + hD*28
	EM = *(*int64)(unsafe.Add(a, uint32(dZ)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(dZ)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(dZ)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = EO
	hE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if hE != -1 {
		goto gl
	}
	goto gF
gA:
	xl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(xl)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn3212(m, c+280)
	a = m.M
	xm = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if xm != 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nk = c + 280
	nl = 10
	hI = *(*int32)(unsafe.Add(a, uint32(c)+564))
	xn = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hI == xn {
		no = nk
		np = hI
		nq = nl
		goto aV
	}
	d4 = nk
	d5 = hI
	hM = nl
	goto V
gB:
	xh = m.G1
	xi = m.G0
	d1 = xi - 16
	m.G0 = d1
	xj = m.G2
	*(*int64)(unsafe.Add(a, uint32(d1))) = base.I64_extend_i32_u(xj+69)<<32 | base.I64_extend_i32_u(d1+15)
	xk = m.G1
	Fn217(m, xk+3861, d1, xh+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	xo = m.G1
	xp = m.G0
	d2 = xp - 16
	m.G0 = d2
	xq = m.G2
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(xq+69)<<32 | base.I64_extend_i32_u(d2+15)
	xr = m.G1
	Fn217(m, xr+3861, d2, xo+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	d4 = no
	d5 = np
	hM = nq
	goto V
gw:
	hL = ns
	goto gx
gy:
	xA = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(d3))) = hL
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = xA
	m.G0 = aS + 16
	goto gH
gu:
	nv = 4
	goto gv
gI:
	E2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E4
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = hQ
	if hQ != 9 {
		goto gJ
	}
	E5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = E6
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if hP != 0 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gL:
	xJ = m.G1
	xK = m.G1
	Fn296(m, xK+76355, 43, xJ+594500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	xG = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(xG+357)<<32 | base.I64_extend_i32_u(c+280)
	nB = m.G1
	xH = m.G0
	am = xH - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = nB + 2345
	xI = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(xI)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = nB + 534892
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn2772(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	hP = dU + -2
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hP
	d6 = cK + hP*28
	EZ = *(*int64)(unsafe.Add(a, uint32(d6)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(d6)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(d6)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = E1
	hQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if hQ != -1 {
		goto gI
	}
	goto gt
gM:
	Fa = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Fc
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = hR
	if hR != 9 {
		goto gN
	}
	Fd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Fe
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if xO&1 == 0 {
		goto aW
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if xP != 0 {
		goto gO
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if nE == 0 {
		goto gP
	}
	hS = 4
	d8 = 0
gQ:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if uint32(nF) <= uint32(d8) {
		goto gR
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	nG = xQ + hS
	xR = *(*int32)(unsafe.Add(a, uint32(nG+-4)))
	xS = *(*int32)(unsafe.Add(a, uint32(nG)))
	Fn3215(m, xR, xS, c+200)
	a = m.M
	nH = d8 + 1
	if nE != nH {
		hS = hS + 8
		d8 = nH
		goto gQ
	}
gP:
	Fn3211(m, c+200)
	a = m.M
	xT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(xT)
gO:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if xU != 0 {
		goto aW
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if nI == 0 {
		goto gS
	}
	hT = 4
	d9 = 0
gT:
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if uint32(nJ) <= uint32(d9) {
		goto gU
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+244))
	nK = xV + hT
	xW = *(*int32)(unsafe.Add(a, uint32(nK+-4)))
	xX = *(*int32)(unsafe.Add(a, uint32(nK)))
	Fn3215(m, xW, xX, c+240)
	a = m.M
	nL = d9 + 1
	if nI != nL {
		hT = hT + 8
		d9 = nL
		goto gT
	}
gS:
	Fn3211(m, c+240)
	a = m.M
	xY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(xY)
aW:
	switch bQ {
	default:
	case 1:
		goto gV
	case 2:
		goto gW
	}
	Fn3216(m, c+240, c+200)
	a = m.M
	eg = bQ
	eh = cK
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ao == 0 {
		en = eg
		eo = eh
		goto X
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+244))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cM != ao {
		goto Y
	}
	yh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ej = ei
	nW = ao
	ek = yh
gX:
	yi = *(*int32)(unsafe.Add(a, uint32(ek)))
	yj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if yi != yj {
		goto Y
	}
	nX = 4
	yk = *(*int32)(unsafe.Add(a, uint32(ek+nX)))
	yl = *(*int32)(unsafe.Add(a, uint32(ej+nX)))
	if yk != yl {
		goto Y
	}
	nY = 8
	nZ = nW + -1
	if nZ == 0 {
		en = cM
		eo = ei
		goto X
	}
	ej = ej + nY
	nW = nZ
	ek = ek + nY
	goto gX
gJ:
	xL = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(xL+357)<<32 | base.I64_extend_i32_u(c+280)
	nD = m.G1
	xM = m.G0
	an = xM - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = nD + 2345
	xN = 1
	*(*uint16)(unsafe.Add(a, uint32(an)+28)) = uint16(xN)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = nD + 534892
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = an + 12
	Fn2772(m, an+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	nC = dU + -3
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = nC
	d7 = cK + nC*28
	E7 = *(*int64)(unsafe.Add(a, uint32(d7)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(d7)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(d7)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = E9
	hR = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if hR != -1 {
		goto gM
	}
	goto gL
gY:
	yW = m.G1
	yX = m.G0
	eq = yX - 16
	m.G0 = eq
	yY = m.G2
	*(*int64)(unsafe.Add(a, uint32(eq))) = base.I64_extend_i32_u(yY+69)<<32 | base.I64_extend_i32_u(eq+15)
	yZ = m.G1
	Fn217(m, yZ+3861, eq, yW+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	Fn194(m, 4, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	yS = m.G1
	yT = m.G0
	oa = 32
	ar = yT - oa
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = nJ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d9
	yU = m.G2
	q3 = base.I64_extend_i32_u(yU+oa) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = q3 | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = q3 | base.I64_extend_i32_u(ar+12)
	yV = m.G1
	Fn217(m, yV+1375, ar+16, yS+534716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	yO = m.G1
	yP = m.G0
	n9 = 32
	aq = yP - n9
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = nF
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = d8
	yQ = m.G2
	q2 = base.I64_extend_i32_u(yQ+n9) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = q2 | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = q2 | base.I64_extend_i32_u(aq+12)
	yR = m.G1
	Fn217(m, yR+1375, aq+16, yO+534716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	yL = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(yL+357)<<32 | base.I64_extend_i32_u(c+280)
	n8 = m.G1
	yM = m.G0
	ap = yM - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = n8 + 2345
	yN = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+28)) = uint16(yN)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = n8 + 534892
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ap + 12
	Fn2772(m, ap+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+244))
	H = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if H != 0 {
		goto g0
	}
	hU = 4
aX:
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(xZ)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = hU
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = H
	Fn3216(m, c+280, c+200)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if I == 0 {
		ef = cL
		goto Z
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if H != I {
		goto aa
	}
	ec = nM
	nN = H
	ed = cL
g1:
	x0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	x1 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if x0 != x1 {
		goto aa
	}
	nO = 4
	x2 = *(*int32)(unsafe.Add(a, uint32(ed+nO)))
	x3 = *(*int32)(unsafe.Add(a, uint32(ec+nO)))
	if x2 != x3 {
		goto aa
	}
	nP = 8
	nQ = nN + -1
	if nQ == 0 {
		ef = cL
		goto Z
	}
	ec = ec + nP
	nN = nQ
	ed = ed + nP
	goto g1
gV:
	Fn3217(m, c+240, c+200)
	a = m.M
	eg = bQ
	eh = cK
	goto W
g0:
	ea = H << 3
	eb = m.Env.Malloc(m, ea)
	a = m.M
	if eb == 0 {
		goto gZ
	}
	if ea == 0 {
		hU = eb
		goto aX
	}
	base.MemoryCopy(m, eb, cL, ea)
	hU = eb
	goto aX
Z:
	Fn3217(m, c+240, c+280)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if yf == 0 {
		eg = I
		eh = ef
		goto W
	}
	yg = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.Env.Free(m, yg)
	a = m.M
	eg = I
	eh = ef
	goto W
aa:
	nR = I << 3
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if uint32(I) <= uint32(x4-H) {
		hZ = cL
		h0 = H
		goto aY
	}
	ee = c + 240
	x5 = m.G0
	aT = x5 - 16
	m.G0 = aT
	hV = I + H
	if uint32(I) <= uint32(hV) {
		goto g2
	}
	nS = 0
	Fn257(m, nS, nS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if nR == 0 {
		goto g3
	}
	base.MemoryCopy(m, hZ+h0<<3, nM, nR)
g3:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = h0 + I
	Fn3211(m, c+240)
	a = m.M
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if ye != 0 {
		goto g4
	}
	nV = 0
g5:
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(nV)
	ef = hZ
	goto Z
g6:
	yb = *(*int32)(unsafe.Add(a, uint32(c)+244))
	yc = *(*int32)(unsafe.Add(a, uint32(c)+248))
	hZ = yb
	h0 = yc
	goto aY
g2:
	hW = 4
	nT = *(*int32)(unsafe.Add(a, uint32(ee)))
	x6 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	nU = nT << 1
	if uint32(hV) < uint32(nU) {
		goto g7
	}
	hX = hV
g8:
	if uint32(hX) < uint32(hW) {
		goto g9
	}
	hY = hX
ha:
	Fn3691(m, aT+hW, nT, x6, hY, 4, 8)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if x7 != 1 {
		goto hb
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	x9 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn257(m, x8, x9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	hX = nU
	goto g8
g9:
	hY = hW
	goto ha
hb:
	ya = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(ee))) = hY
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = ya
	m.G0 = aT + 16
	goto g6
g4:
	nV = yd
	goto g5
X:
	yx = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if yx != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	yy = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if h5 != yy {
		goto aZ
	}
	h6 = 4
	ep = c + 556
	yz = m.G0
	aV = yz - 16
	m.G0 = aV
	n5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	yA = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	n6 = n5 << 1
	if uint32(h6) < uint32(n6) {
		goto hc
	}
	h7 = h6
hd:
	Fn3691(m, aV+h6, n5, yA, h7, 4, 28)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if yB != 1 {
		goto he
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	yD = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn257(m, yC, yD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	n0 = ao << 3
	ym = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ao) <= uint32(ym-cM) {
		em = cM
		goto a0
	}
	el = c + 40
	yn = m.G0
	aU = yn - 16
	m.G0 = aU
	h1 = ao + cM
	if uint32(ao) <= uint32(h1) {
		goto hf
	}
	n1 = 0
	Fn257(m, n1, n1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if n0 == 0 {
		goto hg
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryCopy(m, yu+em<<3, ei, n0)
hg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = em + ao
	Fn3211(m, c+40)
	a = m.M
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if yw != 0 {
		goto hh
	}
	n4 = 0
hi:
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(n4)
	en = em
	eo = ei
	goto X
hj:
	yt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	em = yt
	goto a0
hf:
	h2 = 4
	n2 = *(*int32)(unsafe.Add(a, uint32(el)))
	yo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	n3 = n2 << 1
	if uint32(h1) < uint32(n3) {
		goto hk
	}
	h3 = h1
hl:
	if uint32(h3) < uint32(h2) {
		goto hm
	}
	h4 = h3
hn:
	Fn3691(m, aU+h2, n2, yo, h4, 4, 8)
	a = m.M
	yp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if yp != 1 {
		goto ho
	}
	yq = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	yr = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, yq, yr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	h3 = n3
	goto hl
hm:
	h4 = h2
	goto hn
ho:
	ys = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(el))) = h4
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ys
	m.G0 = aU + 16
	goto hj
hh:
	n4 = yv
	goto hi
aZ:
	yF = *(*int32)(unsafe.Add(a, uint32(c)+560))
	h8 = yF + h5*28
	Ff = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(h8)+4)) = Ff
	*(*int32)(unsafe.Add(a, uint32(h8))) = 9
	Fg = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(h8)+12)) = Fg
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = h5 + n7
	yG = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = yG + n7
	yH = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if yH == 0 {
		goto hp
	}
	yI = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.Env.Free(m, yI)
	a = m.M
hp:
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if yJ == 0 {
		cR = en
		cS = eo
		goto e
	}
	yK = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.Env.Free(m, yK)
	a = m.M
	cR = en
	cS = eo
	goto e
hc:
	h7 = n6
	goto hd
he:
	yE = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(ep))) = h7
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = yE
	m.G0 = aV + 16
	goto aZ
hq:
	Fp = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Fr
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h9
	if h9 != 10 {
		goto gj
	}
	Fs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = Ft
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if y5&1 == 0 {
		goto a1
	}
	n = c + 200
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if y6 != 0 {
		goto hr
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ia == 0 {
		goto hs
	}
	es = 0
	ib = 1
	aW = ia
ht:
	if uint32(aW) <= uint32(es) {
		goto hu
	}
	ic = *(*int32)(unsafe.Add(a, uint32(n)+4))
	od = ic + ib
	et = int32(*(*uint8)(unsafe.Add(a, uint32(od+-1))))
	oe = 97
	if uint32(oe) < uint32(et) {
		goto hv
	}
	id = oe
hw:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	of = 122
	if uint32(eu) < uint32(of) {
		goto hx
	}
	ie = of
hy:
	if uint32(id) <= uint32(ie) {
		goto hz
	}
	ok = ic
	cN = aW
hA:
	ol = 65
	if uint32(ol) < uint32(et) {
		goto hB
	}
	ih = ol
hC:
	om = 90
	if uint32(eu) < uint32(om) {
		goto hD
	}
	ii = om
hE:
	if uint32(ih) <= uint32(ii) {
		goto hF
	}
	os = cN
hG:
	ot = es + 1
	if ia != ot {
		es = ot
		ib = ib + 2
		aW = os
		goto ht
	}
hs:
	Fn3212(m, n)
	a = m.M
	zf = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(zf)
hr:
	o = c + 240
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if zh != 0 {
		goto a1
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ij == 0 {
		goto hH
	}
	ev = 0
	ik = 1
	aX = ij
hI:
	if uint32(aX) <= uint32(ev) {
		goto hJ
	}
	il = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ou = il + ik
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ou+-1))))
	ov = 97
	if uint32(ov) < uint32(ew) {
		goto hK
	}
	im = ov
hL:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ou))))
	ow = 122
	if uint32(ex) < uint32(ow) {
		goto hM
	}
	in = ow
hN:
	if uint32(im) <= uint32(in) {
		goto hO
	}
	oB = il
	cO = aX
hP:
	oC = 65
	if uint32(oC) < uint32(ew) {
		goto hQ
	}
	ip = oC
hR:
	oD = 90
	if uint32(ex) < uint32(oD) {
		goto hS
	}
	iq = oD
hT:
	if uint32(ip) <= uint32(iq) {
		goto hU
	}
	oJ = cO
hV:
	oK = ev + 1
	if ij != oK {
		ev = oK
		ik = ik + 2
		aX = oJ
		goto hI
	}
hH:
	Fn3212(m, o)
	a = m.M
	zq = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(zq)
a1:
	switch bQ {
	default:
	case 1:
		goto hW
	case 2:
		goto hX
	}
	Fn3219(m, c+240, c+200)
	a = m.M
	eE = bQ
	eF = cJ
ab:
	at = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if at == 0 {
		eL = eE
		eM = eF
		goto ac
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+244))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if cQ != at {
		goto ad
	}
	zK = *(*int32)(unsafe.Add(a, uint32(c)+452))
	eH = eG
	oW = at
	eI = zK
hY:
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if zL != zM {
		goto ad
	}
	oX = 1
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(eI+oX))))
	oY = 255
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(eH+oX))))
	if zN&oY != zO&oY {
		goto ad
	}
	oZ = 2
	o0 = oW + -1
	if o0 == 0 {
		eL = cQ
		eM = eG
		goto ac
	}
	eH = eH + oZ
	oW = o0
	eI = eI + oZ
	goto hY
gm:
	y2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(y2+357)<<32 | base.I64_extend_i32_u(c+280)
	oc = m.G1
	y3 = m.G0
	as = y3 - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = oc + 2295
	y4 = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(y4)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = oc + 534876
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn2772(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	ob = dW + -3
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = ob
	er = cJ + ob*28
	Fm = *(*int64)(unsafe.Add(a, uint32(er)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(er)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(er)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Fo
	h9 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if h9 != -1 {
		goto hq
	}
	goto gp
hu:
	zg = m.G1
	Fn234(m, es, aW, zg+534716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	og = -32
	y7 = ie + og
	y8 = id + og
	y9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW != y9 {
		ig = ic
		goto hZ
	}
	Fn3550(m, n)
	a = m.M
	za = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ig = za
hZ:
	oh = 1
	oi = aW + oh
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oi
	oj = ig + aW<<(uint(oh)%32)
	*(*uint8)(unsafe.Add(a, uint32(oj)+1)) = uint8(y7)
	*(*uint8)(unsafe.Add(a, uint32(oj))) = uint8(y8)
	ok = ig
	cN = oi
	goto hA
hv:
	id = et
	goto hw
hx:
	ie = eu
	goto hy
hF:
	on = 32
	zb = ii + on
	zc = ih + on
	zd = *(*int32)(unsafe.Add(a, uint32(n)))
	if cN != zd {
		oo = ok
		goto h0
	}
	Fn3550(m, n)
	a = m.M
	ze = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oo = ze
h0:
	op = 1
	oq = cN + op
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oq
	or = oo + cN<<(uint(op)%32)
	*(*uint8)(unsafe.Add(a, uint32(or)+1)) = uint8(zb)
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(zc)
	os = oq
	goto hG
hB:
	ih = et
	goto hC
hD:
	ii = eu
	goto hE
hJ:
	zr = m.G1
	Fn234(m, ev, aX, zr+534716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	ox = -32
	zi = in + ox
	zj = im + ox
	zk = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX != zk {
		io = il
		goto h1
	}
	Fn3550(m, o)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	io = zl
h1:
	oy = 1
	oz = aX + oy
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = oz
	oA = io + aX<<(uint(oy)%32)
	*(*uint8)(unsafe.Add(a, uint32(oA)+1)) = uint8(zi)
	*(*uint8)(unsafe.Add(a, uint32(oA))) = uint8(zj)
	oB = io
	cO = oz
	goto hP
hK:
	im = ew
	goto hL
hM:
	in = ex
	goto hN
hU:
	oE = 32
	zm = iq + oE
	zn = ip + oE
	zo = *(*int32)(unsafe.Add(a, uint32(o)))
	if cO != zo {
		oF = oB
		goto h2
	}
	Fn3550(m, o)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oF = zp
h2:
	oG = 1
	oH = cO + oG
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = oH
	oI = oF + cO<<(uint(oG)%32)
	*(*uint8)(unsafe.Add(a, uint32(oI)+1)) = uint8(zm)
	*(*uint8)(unsafe.Add(a, uint32(oI))) = uint8(zn)
	oJ = oH
	goto hV
hQ:
	ip = ew
	goto hR
hS:
	iq = ex
	goto hT
hX:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+244))
	J = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if J == 0 {
		ir = 1
		goto a2
	}
	ey = J << 1
	ez = m.Env.Malloc(m, ey)
	a = m.M
	if ez == 0 {
		goto gi
	}
	if ey == 0 {
		ir = ez
		goto a2
	}
	base.MemoryCopy(m, ez, cP, ey)
	ir = ez
a2:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(zs)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = ir
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = J
	Fn3219(m, c+280, c+200)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if K == 0 {
		eD = cP
		goto ae
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if J != K {
		goto af
	}
	eA = oL
	oM = J
	eB = cP
h3:
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if zt != zu {
		goto af
	}
	oN = 1
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(eB+oN))))
	oO = 255
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(eA+oN))))
	if zv&oO != zw&oO {
		goto af
	}
	oP = 2
	oQ = oM + -1
	if oQ == 0 {
		eD = cP
		goto ae
	}
	eA = eA + oP
	oM = oQ
	eB = eB + oP
	goto h3
hW:
	Fn3220(m, c+240, c+200)
	a = m.M
	eE = bQ
	eF = cJ
	goto ab
ae:
	Fn3220(m, c+240, c+280)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if zI == 0 {
		eE = K
		eF = eD
		goto ab
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.Env.Free(m, zJ)
	a = m.M
	eE = K
	eF = eD
	goto ab
af:
	oR = K << 1
	zx = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if uint32(K) <= uint32(zx-J) {
		iw = cP
		ix = J
		goto a3
	}
	eC = c + 240
	zy = m.G0
	aY = zy - 16
	m.G0 = aY
	is = K + J
	if uint32(K) <= uint32(is) {
		goto h4
	}
	oS = 0
	Fn257(m, oS, oS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if oR == 0 {
		goto h5
	}
	base.MemoryCopy(m, iw+ix<<1, oL, oR)
h5:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = ix + K
	Fn3212(m, c+240)
	a = m.M
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if zH != 0 {
		goto h6
	}
	oV = 0
h7:
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(oV)
	eD = iw
	goto ae
h8:
	zE = *(*int32)(unsafe.Add(a, uint32(c)+244))
	zF = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iw = zE
	ix = zF
	goto a3
h4:
	it = 4
	oT = *(*int32)(unsafe.Add(a, uint32(eC)))
	zz = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	oU = oT << 1
	if uint32(is) < uint32(oU) {
		goto h9
	}
	iu = is
ia:
	if uint32(iu) < uint32(it) {
		goto ib
	}
	iv = iu
ic:
	Fn3691(m, aY+it, oT, zz, iv, 1, 2)
	a = m.M
	zA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if zA != 1 {
		goto id
	}
	zB = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	zC = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn257(m, zB, zC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	iu = oU
	goto ia
ib:
	iv = it
	goto ic
id:
	zD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(eC))) = iv
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = zD
	m.G0 = aY + 16
	goto h8
h6:
	oV = zG
	goto h7
ac:
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if z0 != 0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	iC = *(*int32)(unsafe.Add(a, uint32(c)+564))
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if iC != z1 {
		goto a4
	}
	iD = 4
	eN = c + 556
	z2 = m.G0
	a0 = z2 - 16
	m.G0 = a0
	o6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	z3 = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	o7 = o6 << 1
	if uint32(iD) < uint32(o7) {
		goto ie
	}
	iE = iD
ig:
	Fn3691(m, a0+iD, o6, z3, iE, 4, 28)
	a = m.M
	z4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if z4 != 1 {
		goto ih
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	z6 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, z5, z6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	o1 = at << 1
	zP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if uint32(at) <= uint32(zP-cQ) {
		eK = cQ
		goto a5
	}
	eJ = c + 448
	zQ = m.G0
	aZ = zQ - 16
	m.G0 = aZ
	iy = at + cQ
	if uint32(at) <= uint32(iy) {
		goto ii
	}
	o2 = 0
	Fn257(m, o2, o2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if o1 == 0 {
		goto ij
	}
	zX = *(*int32)(unsafe.Add(a, uint32(c)+452))
	base.MemoryCopy(m, zX+eK<<1, eG, o1)
ij:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = eK + at
	Fn3212(m, c+448)
	a = m.M
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+460)))
	if zZ != 0 {
		goto ik
	}
	o5 = 0
il:
	*(*uint8)(unsafe.Add(a, uint32(c)+460)) = uint8(o5)
	eL = eK
	eM = eG
	goto ac
im:
	zW = *(*int32)(unsafe.Add(a, uint32(c)+456))
	eK = zW
	goto a5
ii:
	iz = 4
	o3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	zR = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	o4 = o3 << 1
	if uint32(iy) < uint32(o4) {
		goto in
	}
	iA = iy
io:
	if uint32(iA) < uint32(iz) {
		goto ip
	}
	iB = iA
iq:
	Fn3691(m, aZ+iz, o3, zR, iB, 1, 2)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if zS != 1 {
		goto ir
	}
	zT = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	zU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, zT, zU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	iA = o4
	goto io
ip:
	iB = iz
	goto iq
ir:
	zV = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iB
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = zV
	m.G0 = aZ + 16
	goto im
ik:
	o5 = zY
	goto il
a4:
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	iF = z8 + iC*28
	Fu = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(iF)+4)) = Fu
	*(*int32)(unsafe.Add(a, uint32(iF))) = 10
	Fv = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(iF)+12)) = Fv
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = iC + o8
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = z9 + o8
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if Aa == 0 {
		goto is
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.Env.Free(m, Ab)
	a = m.M
is:
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if Ac == 0 {
		cR = eL
		cS = eM
		goto e
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.Env.Free(m, Ad)
	a = m.M
	cR = eL
	cS = eM
	goto e
ie:
	iE = o7
	goto ig
ih:
	z7 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(eN))) = iE
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = z7
	m.G0 = a0 + 16
	goto a4
it:
	eQ = pd
	eR = pe
	iJ = pf
	goto S
fL:
	iI = ph
	goto fM
fN:
	As = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(eP))) = iI
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = As
	m.G0 = a1 + 16
	goto it
fR:
	pk = 4
	goto fS
aQ:
	AE = *(*int32)(unsafe.Add(a, uint32(c)+416))
	bR = AE + iP*24
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = eT
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bR))) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = iP + 1
	p = iM
	dL = eS
	mR = eT
	hp = iO
	bO = eU
	goto aP
fO:
	iR = pm
	goto fP
fQ:
	AD = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = iR
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = AD
	m.G0 = a2 + 16
	goto aQ
aN:
	eW = iY + bI*20
	*(*int64)(unsafe.Add(a, uint32(eW)+12)) = jw
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(eW))) = aF
	pu = bI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = pu
	bH = iY
	aF = iT
	E = aO
	bI = pu
	F = aP
	s = aQ
	goto ax
iu:
	AO = *(*int32)(unsafe.Add(a, uint32(c)+404))
	iY = AO
	goto aN
fC:
	iX = pt
	goto fD
fE:
	AN = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(eV))) = iX
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = AN
	m.G0 = a3 + 16
	goto iu
a6:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = pw
	*(*int32)(unsafe.Add(a, uint32(L))) = i4
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i3 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = eY
	bH = eX
	aF = i3
	E = L
	bI = eY
	F = av
	s = aw
	goto ax
iv:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = i1
	AT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if AT != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	AU = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if i5 != AU {
		goto a7
	}
	i6 = 4
	e0 = c + 556
	AV = m.G0
	a4 = AV - 16
	m.G0 = a4
	py = *(*int32)(unsafe.Add(a, uint32(e0)))
	AW = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	pz = py << 1
	if uint32(i6) < uint32(pz) {
		goto iw
	}
	i7 = i6
ix:
	Fn3691(m, a4+i6, py, AW, i7, 4, 28)
	a = m.M
	AX = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if AX != 1 {
		goto iy
	}
	AY = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	AZ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, AY, AZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	if i2 != 0 {
		goto iv
	}
	goto az
ej:
	if i2 == 0 {
		goto az
	}
	goto a6
a7:
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(A1+i5*28))) = 15
	pA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = i5 + pA
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = A2 + pA
	goto a6
iw:
	i7 = pz
	goto ix
iy:
	A0 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(e0))) = i7
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = A0
	m.G0 = a4 + 16
	goto a7
aC:
	pD = du
	pE = l6
	pF = gK
	goto eB
eC:
	pK = N << 2
	bU = m.Env.Malloc(m, pK)
	a = m.M
	if bU == 0 {
		goto eA
	}
	pL = N & 3
	if uint32(N) < 4 {
		jc = 0
		goto iz
	}
	bV = bU
	pM = 0
	bW = pB + 84
iA:
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = bW + -28
	pN = 4
	*(*int32)(unsafe.Add(a, uint32(bV+pN))) = bW + -56
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW + -84
	jb = pM + pN
	if N&-4 != jb {
		bV = bV + 16
		pM = jb
		bW = bW + 112
		goto iA
	}
	if pL == 0 {
		goto iB
	}
	jc = jb
iz:
	jd = bU + jc<<2
	pO = pL
	je = pB + jc*28
iC:
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	pP = pO + -1
	if pP != 0 {
		jd = jd + 4
		pO = pP
		je = je + 28
		goto iC
	}
iB:
	pQ = Fn3224(m, d+280, bU, N)
	a = m.M
	Fn3225(m, d+80, pQ, bU, N)
	a = m.M
	cT = pQ
	pR = bU
	goto eD
aD:
	m.Env.Free(m, pR)
	a = m.M
	goto aE
eE:
	pU = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = pU + 1
	if pU < 0 {
		goto aB
	}
	e2 = m.Env.Malloc(m, int32(8))
	a = m.M
	if e2 == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(e2))) = cU
	if pH != 0 {
		pY = pG
		goto iD
	}
	Bt = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[68])))
	if pV != 0 {
		jg = pV
		goto a8
	}
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[69])))
	Bw = m.T0[Bv].(func(*base.Module) int32)(m)
	a = m.M
	cV = m.Env.Malloc(m, int32(4))
	a = m.M
	if cV == 0 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = Bw
	pW = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[68])))
	if e3 != 0 {
		goto iE
	}
	pX = cV
iF:
	*(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[68]))) = pX
	if e3 != 0 {
		goto iG
	}
	jg = cV
a8:
	Bx = *(*int32)(unsafe.Add(a, uint32(jg)))
	pY = Bx
iD:
	By = m.G1
	Bz = Fn3226(m, pY, e2, By+527584)
	a = m.M
	bX = m.Env.Malloc(m, int32(20))
	a = m.M
	if bX == 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = jf
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(bX))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Bz
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	if N == 0 {
		goto aE
	}
	goto aD
iE:
	pX = e3
	goto iF
iG:
	m.Env.Free(m, cV)
	a = m.M
	jg = e3
	goto a8
eo:
	BU = m.G1
	BV = m.G1
	Fn296(m, BV+76355, 43, BU+594532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	qh = 0
	ji = m.G1
	BS = m.G0
	cY = BS - 16
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = ji + 461916
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = c + 280
	BT = m.G1
	qi = BT + 521820
	Fn784(m, qh, cY+8, qi, cY+12, qi, qh, ji, ji+594548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	BO = m.G1
	BP = m.G0
	e7 = BP - 16
	m.G0 = e7
	BQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(e7))) = base.I64_extend_i32_u(BQ+69)<<32 | base.I64_extend_i32_u(e7+15)
	BR = m.G1
	Fn217(m, BR+3861, e7, BO+571700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	BK = m.G1
	BL = m.G0
	e6 = BL - 16
	m.G0 = e6
	BM = m.G2
	*(*int64)(unsafe.Add(a, uint32(e6))) = base.I64_extend_i32_u(BM+340)<<32 | base.I64_extend_i32_u(e6+15)
	BN = m.G1
	Fn217(m, BN+3861, e6, BK+594516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if uint32(cX) < 9 {
		goto iH
	}
	Fn3231(m, c+280)
	a = m.M
iH:
	BH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	BI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	FL = *(*int64)(unsafe.Add(a, uint32(c)+88))
	BJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	FM = *(*int64)(unsafe.Add(a, uint32(c)+100))
	B = cw
	qj = cx
	l = c
	jj = BJ
	jk = BI
	jl = -1
	jx = FM
	qk = p8
	ql = p9
	qm = cy
	qn = cz
	qo = e
	qp = cA
	jm = BH
	qq = av
	jy = FL
	jz = Ex
	qr = cB
	qs = G
	qt = cC
	qu = cD
	qv = cE
	qw = cF
	qx = aw
	goto aA
es:
	Fn3230(m, c+80, e)
	a = m.M
	goto a9
er:
	BG = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = BG
	FI = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = FK
	goto a9
ep:
	qf = 0
	goto eq
ew:
	Fn3232(m, l+552)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(l)+36))
	B3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if jn != B3 {
		goto ba
	}
	fp = l + 28
	B4 = m.G0
	a5 = B4 - 16
	m.G0 = a5
	jo = 4
	qy = *(*int32)(unsafe.Add(a, uint32(fp)))
	B5 = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	qz = qy << 1
	if uint32(jo) < uint32(qz) {
		goto iI
	}
	jp = jo
iJ:
	Fn3691(m, a5+jo, qy, B5, jp, 4, 28)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if B6 != 1 {
		goto iK
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	B8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, B7, B8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Ca = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cZ = Ca + jn*28
	*(*int64)(unsafe.Add(a, uint32(cZ)+20)) = jx
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = jj
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = jy
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jm
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = jn + 1
	i = B
	f = qj
	d = l
	cv = qn
	l6 = qk
	gK = ql
	gL = qm
	l7 = qo
	dq = qp
	l8 = qq
	qZ = jz
	dr = qr
	l9 = qs
	ds = qt
	dt = qu
	gM = qv
	gN = qw
	ma = qx
	goto d4
iI:
	jp = qz
	goto iJ
iK:
	B9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(fp))) = jp
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = B9
	m.G0 = a5 + 16
	goto ba
iL:
	Fn2748(m, 56, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iN:
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iO:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2748(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	r = m.Env.Malloc(m, int32(56))
	a = m.M
	if r == 0 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(r))) = fx
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(r)+44)) = F2
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = Ci
	c3 = r
	c4 = 5
	goto f
bg:
	aC = m.Env.Malloc(m, int32(28))
	a = m.M
	if aC == 0 {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(aC))) = bZ
	FY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = FY
	Ch = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = Ch
	c3 = aC
	c4 = 6
	goto f
bf:
	bf = m.Env.Malloc(m, int32(24))
	a = m.M
	if bf == 0 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(bf))) = bZ
	FX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = FX
	c3 = bf
	c4 = 3
	goto f
be:
	aB = m.Env.Malloc(m, int32(28))
	a = m.M
	if aB == 0 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(aB))) = bZ
	FW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = FW
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = Cg
	c3 = aB
	c4 = 4
	goto f
ak:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qO = qN + D<<3
	*(*int32)(unsafe.Add(a, uint32(qO)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(qO))) = c4
	qP = qN
	goto ah
bi:
	jt = qM
	goto bj
bk:
	Cp = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(fy))) = jt
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = Cp
	m.G0 = bg + 16
	goto ak
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == 0)
}
