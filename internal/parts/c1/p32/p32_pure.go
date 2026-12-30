//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p31"
	"unsafe"
)

func Fn1472(m *base.Module, l0 int32) int32 {
	a := m.M
	var i2, n, i3, cU, i4, i5, i6, cV, cW, bz, bX, cX, cY, cZ, c0, c1 int32
	var c2, bY, i7, i8, i9, ja, bZ, c3, b0, c4, jb, c5, b1, jc, c6, jd int32
	var c7, c8, c9, da, db, dc, dd, b2, x, aZ, de, df, b3, je, jf, aA int32
	var bA, ai, jg, jh, dg, dh, ji, di, dj, b4, a0, jj, jk, b5, bB, b6 int32
	var b7, bC, bD, b8, b9, bE, ca, jl, jm, dk, dl, bF, jn, bG, dm, dn int32
	var jo, do, dp, cb, bH, dq, jp, dr, ds, cc, cd, dt, du, dv, dw, dx int32
	var ce, dy, dz, jq, jr, js, dA, jt, dB, ju, dC, a1, dD, dE, dF, dG int32
	var jv, jw, cf, jx, jy, jz, dH, dI, dJ, dK, dL, dM, dN, jA, jB, jC int32
	var jD, jE, cg, jF, jG, jH, jI, ch, jJ, jK, dO, jL, jM, jN, dP, jO int32
	var dQ, dR, jP, jQ, jR, jS, jT, jU, ci, jV, jW, bI, jX, L, dS, dT int32
	var bJ, dU, aB, dV, jY, jZ, j0, dW, dX, aC, dY, j1, j2, j3, dZ, d0 int32
	var d1, d2, a2, j4, j5, j6, cj, j7, r, a3, d3, d4, d5, d6, N, d7 int32
	var aD, d8, j8, j9, ka, d9, ea, aE, eb, kb, kc, kd, ec, ed, aF, ee int32
	var ke, kf, kg, ef, eg, aG, eh, kh, ki, kj, ei, ej, aH, ek, kk, kl int32
	var km, el, em, en, eo, ep, kn, ck, eq, ko, aj, er, kp, es, aI, et int32
	var kq, kr, ks, eu, ev, ew, ex, ey, kt, cl, ez, ku, ak, eA, kv, eB int32
	var aJ, eC, kw, kx, ky, eD, eE, eF, eG, eH, kz, cm, eI, kA, al, eJ int32
	var kB, eK, aK, eL, kC, kD, kE, eM, eN, eO, eP, eQ, kF, cn, eR, kG int32
	var am, eS, kH, eT, aL, eU, kI, kJ, kK, eV, eW, eX, eY, eZ, kL, co int32
	var e0, kM, an, e1, kN, e2, aM, e3, kO, kP, kQ, e4, e5, e6, e7, e8 int32
	var kR, cp, e9, kS, ao, fa, kT, fb, aN, fc, kU, kV, kW, fd, fe, ff int32
	var fg, fh, kX, cq, fi, kY, ap, fj, kZ, fk, aO, fl, k0, k1, k2, fm int32
	var fn, fo, fp, fq, k3, cr, fr, k4, aq, fs, k5, ft, aP, fu, k6, k7 int32
	var k8, fv, fw, fx, fy, fz, k9, cs, ct, la, ar, fA, lb, lc, aQ, fB int32
	var fC, ld, le, lf, fD, fE, fF, fG, lg, lh, aR, cu, fH, s, fI, fJ int32
	var fK, c, cv, fL, fM, d, cw, C, cx, fN, li, lj, b, cy, fO, lk int32
	var ll, fP, fQ, cz, f, fR, t, fS, fT, lm, ln, lo, fU, fV, lp, lq int32
	var lr, fW, fX, ls, lt, lu, fY, fZ, lv, lw, lx, f0, f1, ly, lz, lA int32
	var lB, lC, lD, f2, lE, lF, f3, f4, f5, f6, G, f7, f8, f9, lG, lH int32
	var lI, cA, ga, lJ, lK, lL, a4, lM, lN, lO, lP, O, lQ, lR, a5, lS int32
	var lT, lU, gb, lV, lW, gc, gd, ge, gf, H, gg, gh, gi, lX, lY, lZ int32
	var cB, gj, l1, l2, l3, a6, l4, l5, l6, l7, I, l8, l9, ma, cC, gk int32
	var a7, mb, mc, md, gl, me, mf, gm, gn, gp, gq, J, gr, gs, gt, mg int32
	var mh, mi, cD, gu, mj, mk, ml, a8, mm, mn, mo, mp, P, mq, mr, a9 int32
	var ms, mt, mu, gv, mv, mw, gw, gx, gy, gz, W, gA, cE, gB, mx, my int32
	var mz, ba, mA, mB, mC, mD, Q, mE, mF, bb, mG, mH, mI, gC, mJ, mK int32
	var gD, gE, gF, gG, D, gH, gI, gJ, mL, mM, mN, gK, gL, mO, mP, mQ int32
	var gM, mR, mS, mT, bc, mU, mV, mW, mX, ad, mY, bd, as, gN, gO, mZ int32
	var m0, m1, gP, m2, m3, gQ, gR, gS, gT, E, gU, gV, gW, m4, m5, m6 int32
	var gX, gY, m7, m8, m9, gZ, na, nb, nc, be, nd, ne, nf, ng, ae, nh int32
	var bf, at, g0, g1, ni, nj, nk, g2, nl, nm, g3, g4, g5, g6, F, g7 int32
	var g8, g9, nn, no, np, ha, hb, nq, nr, ns, hc, nt, nu, nv, bg, nw int32
	var nx, ny, nz, af, nA, bh, au, hd, he, nB, nC, nD, hf, nE, nF, hg int32
	var hh, hi, hj, nG, nH, ag, hk, nI, hl, hm, hn, ho, nJ, nK, nL, hp int32
	var hq, hr, hs, ht, hu, hv, hw, aS, hx, bK, nM, hy, nN, nO, q, X int32
	var hz, hA, hB, nP, nQ, nR, cF, bi, nS, nT, nU, nV, Y, nW, bj, nX int32
	var nY, nZ, hC, n0, n1, hD, hE, hF, hG, cG, Z, hH, hI, n2, n3, n4 int32
	var hJ, bk, n5, n6, n7, n8, aa, n9, bl, oa, ob, oc, hK, od, oe, hL int32
	var hM, hN, hO, K, hP, cH, hQ, of, og, oh, hR, hS, oi, oj, ok, cI int32
	var bm, ol, om, on, oo, ab, op, bn, oq, or, os, hT, ot, ou, hU, hV int32
	var hW, hX, hY, ov, ow, hZ, ox, av, oy, h0, h1, oz, oA, oB, h2, h3 int32
	var h4, h5, h6, oC, oD, bo, oE, oF, aT, h7, h8, h9, ia, oG, oH, oI int32
	var ib, ic, ac, id, ie, oJ, oK, oL, ig, ih, oM, oN, oO, cJ, bp, oP int32
	var oQ, oR, oS, ah, oT, bq, ii, ij, oU, oV, oW, ik, il, im, oX, oY int32
	var br, oZ, aU, in, io, ip, iq, o0, o1, o2, ir, is, aV, it, iu, o3 int32
	var o4, o5, iv, iw, cK, ix, iy, aW, aX, aY, cL, bL, bM, bN, iz, cM int32
	var cN, cO, cP, bs, bt, y, z, A, B, iA, iB, iC, iD, iE, iF, u int32
	var v, w, bO, g, h, e, i, j, k, l, iG, iH, bP, bQ, bR, bS int32
	var bT, bU, iI, iJ, bu, bv, bw, bx, by, R, S, T, U, V, iK, iL int32
	var aw, ax, ay, az, iM, iN, iO, iP, bV, iQ, iR, iS, o6, o7, o8, cQ int32
	var cR, iT, iU, iV, iW, o, p, o9, iX, pa, pb, cS, iY, bW, pc, iZ int32
	var i0, pd, pe, pf, pg, ph, pi, i1, cT int32
	var pj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jb, lQ, lR, l8, l9, mq, mr, mE, mF, mY, nh, nA, nI, nW, n9, op
	_, _ = oy, oT
	i2 = m.G0
	n = i2 - 256
	m.G0 = n
	i3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[0])))
	if cU == 0 {
		goto aT
	}
	if cU != l0 {
		goto aU
	}
	cT = 0
B:
	m.G0 = n + 256
	return cT
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
aV:
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[0]))) = l0
	bz = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1]))) = bz
	bX = 0
	if bz != 0 {
		goto aW
	}
	o = bX
	p = 1
b:
	o9 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[0])))
	if iX == 0 {
		goto aX
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[1])))
	if o^1|base.B2i32(pb == 0) != 0 {
		bW = iX
		goto aY
	}
	cS = m.G1
	Fn1492(m, cS+21549, p, cS+2307)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[0])))
	if iY == 0 {
		goto f
	}
	bW = iY
aY:
	pc = m.G1
	*(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[0]))) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iZ {
		goto f
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0
	if i0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
f:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[0])))
	if pi != 0 {
		goto aZ
	}
	i1 = -1
a0:
	cT = i1
	goto B
aU:
	i4 = m.G1
	i5 = m.G6
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetString(m, i6, i4+90383)
	a = m.M
	cT = -1
	goto B
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cX + 1
a1:
	cY = m.G1
	cZ = m.Env.PyImport_AddModuleRef(m, cY+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2]))) = cZ
	if cZ == 0 {
		o = bX
		p = 1
		goto b
	}
	c0 = m.G1
	c1 = m.Env.PyImport_AddModuleRef(m, c0+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[3]))) = c1
	if c1 == 0 {
		o = bX
		p = 1
		goto b
	}
	c2 = 0
	bY = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[0])))
	i8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	i9 = m.Env.PyObject_SetAttrString(m, i7, bY+76223, i8)
	a = m.M
	if !(c2 <= i9) {
		o = c2
		p = 1
		goto b
	}
	ja = m.G7
	bZ = *(*int32)(unsafe.Add(a, uint32(ja)))
	if bZ&-65536 == 51314688 {
		goto a2
	}
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(bZ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(bZ)>>(uint(c3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b0 + 21554
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b0 + 49329
	c4 = n + 48
	jb = m.Env.PyOS_snprintf(m, c4, int32(200), b0+66380, n+c3)
	a = m.M
	c5 = 1
	b1 = 0
	jc = m.Env.PyErr_WarnEx(m, b1, c4, c5)
	a = m.M
	if jc < b1 {
		o = b1
		p = c5
		goto b
	}
a2:
	c6 = 0
	jd = m.G1
	c7 = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[4]))) = c7
	if c7 == 0 {
		o = c6
		p = 1
		goto b
	}
	c8 = 0
	c9 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, c9+95378, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[5]))) = da
	if da == 0 {
		o = c8
		p = 1
		goto b
	}
	db = 0
	dc = m.G1
	dd = m.Env.PyUnicode_FromStringAndSize(m, dc+95378, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[6]))) = dd
	if dd == 0 {
		o = db
		p = 1
		goto b
	}
	b2 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, b2, int32(3161))
	a = m.M
	if x == b2 {
		o = b2
		p = 1
		goto b
	}
	aZ = x + 16
	de = 0
	df = de
	b3 = de
a3:
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+130672+b3))))
	aA = df
	bA = jf | 65280
	ai = b3 + 1
a4:
	if bA&1 == 0 {
		goto a5
	}
	jg = m.G1
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+130672+ai))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aA))) = uint8(jh)
	dg = 1
	bC = aA + dg
	bD = ai + dg
a6:
	if 3161 <= uint32(bC) {
		goto a7
	}
	if bA&512 == 0 {
		df = bC
		b3 = bD
		goto a3
	}
	aA = bC
	bA = int32(uint32(bA) >> 1)
	ai = bD
	goto a4
a7:
	if bD != 2021 {
		goto a8
	}
	b8 = 0
	b9 = b8
	bE = b8
	ca = b8
a9:
	jl = m.G1
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl+130112+bE))))
	dk = jm & 1023
	dl = 0
	bF = m.Env.PyUnicode_DecodeUTF8(m, aZ+b9, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bF
	if bF == dl {
		bG = bF
		goto C
	}
	if uint32(ca) < 25 {
		bG = bF
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bG = jn
C:
	if bG != 0 {
		goto ba
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	o = 0
	p = 1
	goto b
a5:
	dh = ai + 2
	ji = m.G1
	di = ji + 130672 + ai
	dj = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	b4 = dj & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+1))))
	if dj <= -1 {
		goto bb
	}
	b5 = dh
	bB = a0
	b6 = b4
E:
	b7 = bB + 3
	if b7 == 0 {
		goto bc
	}
	base.MemoryCopy(m, aZ+aA, aZ+(aA-(b6+bB))+-3, b7)
bc:
	bC = b7 + aA
	bD = b5
	goto a6
bb:
	if !(base.I32_extend8_s(a0) < 0) {
		b5 = dh
		bB = a0 & 31
		b6 = a0<<2&384 + b4
		goto E
	}
	jj = m.G1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj+130672+ai+2))))
	b5 = ai + 3
	bB = jk
	b6 = a0<<7&16256 + b4
	goto E
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = iV
	p = iW
	goto b
a8:
	o6 = m.G1
	o7 = m.G6
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	m.Env.PyErr_SetString(m, o8, o6+64509)
	a = m.M
	cQ = 0
	cR = 1
	iT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iT {
		o = cQ
		p = cR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iU
	if iU != 0 {
		o = cQ
		p = cR
		goto b
	}
	iV = cQ
	iW = cR
	goto F
bd:
	cb = do
	bH = -44
be:
	dq = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(dq+130624+bH+44))))
	dr = jp & 63
	ds = m.Env.PyBytes_FromStringAndSize(m, aZ+cb, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq+824148+bH+712))) = ds
	if ds != 0 {
		goto bf
	}
	cc = 0
	cd = 1
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		o = cc
		p = cd
		goto b
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du == 0 {
		iV = cc
		iW = cd
		goto F
	}
	o = cc
	p = cd
	goto b
ba:
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(jo+824148+bE+164))) = bG
	do = b9 + dk
	dp = ca + 1
	if dp != 126 {
		b9 = do
		bE = bE + 4
		ca = dp
		goto a9
	}
	goto bd
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	ce = 164
bh:
	dy = 0
	dz = 1
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+824148+ce)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		o = dy
		p = dz
		goto b
	}
	dA = ce + 4
	if dA != 712 {
		ce = dA
		goto bh
	}
	jt = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[7]))) = dB
	if dB == 0 {
		o = dy
		p = dz
		goto b
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = ju
	dC = 1
	a1 = m.Env.PyTuple_Pack(m, dC, n)
	a = m.M
	if a1 == 0 {
		goto bi
	}
	dD = m.G1
	dE = Fn1473(m, 0, dD+652160, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[8]))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		cf = dE
		goto bj
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dG
	if dG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bk:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[8])))
	cf = jw
bj:
	if cf != 0 {
		dH = cf
		goto H
	}
bi:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto bl
	}
	o = 1
	p = dC
	goto b
bf:
	dv = bH + 4
	if dv != 0 {
		cb = cb + dr
		bH = dv
		goto be
	}
	goto bg
H:
	dI = m.G1
	dJ = 0
	dK = Fn1473(m, dH, dI+652248, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[9]))) = dK
	if dK == dJ {
		goto bm
	}
	dL = m.G1
	dM = 0
	dN = Fn1473(m, dM, dL+652268, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[10]))) = dN
	if dN != 0 {
		goto bn
	}
bm:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto d
	}
bn:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB != 0 {
		goto d
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto d
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[11])))
	if jE == 0 {
		goto bo
	}
	cg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	jG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[12])))
	jH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[13])))
	jI = m.Env.PyObject_SetAttr(m, jF, jG, jH)
	a = m.M
	if jI < 0 {
		goto d
	}
bo:
	ch = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ch == 0 {
		goto d
	}
	jJ = m.G1
	jK = m.Env.PyDict_GetItemString(m, ch, jJ+21554)
	a = m.M
	if jK != 0 {
		goto bp
	}
	dO = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[0])))
	jM = m.Env.PyDict_SetItemString(m, ch, dO+21554, jL)
	a = m.M
	if jM < 0 {
		goto d
	}
bp:
	jN = Fn1474(m)
	a = m.M
	if jN < 0 {
		goto d
	}
	dP = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jO
	dQ = 1
	dR = m.Env.PyTuple_FromArray(m, n+48, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14]))) = dR
	if dR != 0 {
		goto bq
	}
	o = 1
	p = dQ
	goto b
bl:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[8])))
	dH = jz
	goto H
d:
	iS = 1
	o = iS
	p = iS
	goto b
bq:
	jP = Fn1475(m)
	a = m.M
	if jP < 0 {
		goto d
	}
	jQ = Fn1476(m)
	a = m.M
	if jQ < 0 {
		goto d
	}
	jR = Fn1477(m)
	a = m.M
	if jR < 0 {
		goto d
	}
	jS = Fn1478(m)
	a = m.M
	if jS < 0 {
		goto d
	}
	jT = Fn1479(m)
	a = m.M
	if jT < 0 {
		goto d
	}
	jU = Fn1480(m)
	a = m.M
	if jU < 0 {
		goto d
	}
	ci = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = jW
	bI = 0
	jX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[17])))
	L = Fn1481(m, jX, n+48, 2, bI, bI)
	a = m.M
	if L == bI {
		goto d
	}
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[16])))
	bJ = 1
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[15])))
	aB = Fn1482(m, L, dU)
	a = m.M
	if aB == 0 {
		u = bJ
		v = L
		w = bI
		goto c
	}
	dV = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	j0 = m.Env.PyDict_SetItem(m, jZ, dU, aB)
	a = m.M
	if j0 < dV {
		y = aB
		z = bJ
		A = L
		B = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
I:
	aC = Fn1482(m, L, dT)
	a = m.M
	if aC == 0 {
		bs = bJ
		bt = L
		goto i
	}
	dY = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	j3 = m.Env.PyDict_SetItem(m, j2, dT, aC)
	a = m.M
	if j3 < dY {
		y = aC
		z = bJ
		A = L
		B = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	a2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j4
	pj = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = pj
	j5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = j6
	cj = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[22])))
	r = Fn1481(m, j7, n+48, 5, cj, cj)
	a = m.M
	if r != 0 {
		goto br
	}
	o = 1
	p = 2
	goto b
j:
	if ax == 0 {
		goto l
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto l
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	if az == 0 {
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iO {
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iP
	if iP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	bV = 1
	if ay == 0 {
		o = bV
		p = aw
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iQ {
		o = bV
		p = aw
		goto b
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iR
	if iR != 0 {
		o = bV
		p = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = bV
	p = aw
	goto b
g:
	iK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iK {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iL
	if iL != 0 {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aw = R
	ax = S
	ay = T
	az = U
	goto j
k:
	if by == 0 {
		aw = bu
		ax = bv
		ay = bw
		az = bx
		goto j
	}
	R = bu
	S = bv
	T = bw
	U = bx
	V = by
	goto g
L:
	iI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iI {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iJ
	if iJ != 0 {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bu = bQ
	bv = bR
	bw = bS
	bx = bT
	by = bU
	goto k
a:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iG {
		goto M
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iH
	if iH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		bu = h
		bv = i
		bw = j
		bx = k
		by = l
		goto k
	}
	bP = g
	bQ = h
	bR = i
	bS = j
	bT = k
	bU = l
	goto L
c:
	bO = 0
	g = bO
	h = u
	e = v
	i = bO
	j = w
	k = bO
	l = bO
	goto a
N:
	iF = 0
	g = iA
	h = iB
	e = iC
	i = iF
	j = iD
	k = iE
	l = iF
	goto a
e:
	iA = y
	iB = z
	iC = A
	iD = B
	iE = 0
	goto N
i:
	u = bs
	v = bt
	w = 0
	goto c
br:
	a3 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[21])))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[20])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	N = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	aD = Fn1482(m, r, d7)
	a = m.M
	if aD == 0 {
		u = N
		v = r
		w = cj
		goto c
	}
	d8 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	ka = m.Env.PyDict_SetItem(m, j9, d7, aD)
	a = m.M
	if ka < d8 {
		y = aD
		z = N
		A = r
		B = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	aE = Fn1482(m, r, d6)
	a = m.M
	if aE == 0 {
		bs = N
		bt = r
		goto i
	}
	eb = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	kd = m.Env.PyDict_SetItem(m, kc, d6, aE)
	a = m.M
	if kd < eb {
		y = aE
		z = N
		A = r
		B = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	aF = Fn1482(m, r, d5)
	a = m.M
	if aF == 0 {
		bs = N
		bt = r
		goto i
	}
	ee = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	kg = m.Env.PyDict_SetItem(m, kf, d5, aF)
	a = m.M
	if kg < ee {
		y = aF
		z = N
		A = r
		B = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto Q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	aG = Fn1482(m, r, d4)
	a = m.M
	if aG == 0 {
		bs = N
		bt = r
		goto i
	}
	eh = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	kj = m.Env.PyDict_SetItem(m, ki, d4, aG)
	a = m.M
	if kj < eh {
		y = aG
		z = N
		A = r
		B = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto R
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	aH = Fn1482(m, r, d3)
	a = m.M
	if aH == 0 {
		bs = N
		bt = r
		goto i
	}
	ek = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	km = m.Env.PyDict_SetItem(m, kl, d3, aH)
	a = m.M
	if km < ek {
		y = aH
		z = N
		A = r
		B = ek
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto S
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ep = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kn
	ck = 0
	eq = 1
	ko = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	aj = Fn1481(m, ko, n+48, eq, ck, ck)
	a = m.M
	if aj == 0 {
		o = eq
		p = 10
		goto b
	}
	er = 10
	kp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[24])))
	aI = Fn1482(m, aj, es)
	a = m.M
	if aI == 0 {
		u = er
		v = aj
		w = ck
		goto c
	}
	et = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	ks = m.Env.PyDict_SetItem(m, kr, es, aI)
	a = m.M
	if ks < et {
		y = aI
		z = er
		A = aj
		B = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	ey = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kt
	cl = 0
	ez = 1
	ku = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[27])))
	ak = Fn1481(m, ku, n+48, ez, cl, cl)
	a = m.M
	if ak == 0 {
		o = ez
		p = 11
		goto b
	}
	eA = 11
	kv = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[26])))
	aJ = Fn1482(m, ak, eB)
	a = m.M
	if aJ == 0 {
		u = eA
		v = ak
		w = cl
		goto c
	}
	eC = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	ky = m.Env.PyDict_SetItem(m, kx, eB, aJ)
	a = m.M
	if ky < eC {
		y = aJ
		z = eA
		A = ak
		B = eC
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto W
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
X:
	eH = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kz
	cm = 0
	eI = 1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[29])))
	al = Fn1481(m, kA, n+48, eI, cm, cm)
	a = m.M
	if al == 0 {
		o = eI
		p = 12
		goto b
	}
	eJ = 12
	kB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[28])))
	aK = Fn1482(m, al, eK)
	a = m.M
	if aK == 0 {
		u = eJ
		v = al
		w = cm
		goto c
	}
	eL = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	kE = m.Env.PyDict_SetItem(m, kD, eK, aK)
	a = m.M
	if kE < eL {
		y = aK
		z = eJ
		A = al
		B = eL
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto Y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	eQ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kF
	cn = 0
	eR = 1
	kG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[29])))
	am = Fn1481(m, kG, n+48, eR, cn, cn)
	a = m.M
	if am == 0 {
		o = eR
		p = 13
		goto b
	}
	eS = 13
	kH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[30])))
	aL = Fn1482(m, am, eT)
	a = m.M
	if aL == 0 {
		u = eS
		v = am
		w = cn
		goto c
	}
	eU = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	kK = m.Env.PyDict_SetItem(m, kJ, eT, aL)
	a = m.M
	if kK < eU {
		y = aL
		z = eS
		A = am
		B = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto aa
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eX {
		goto ab
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eY
	if eY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	eZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kL
	co = 0
	e0 = 1
	kM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[29])))
	an = Fn1481(m, kM, n+48, e0, co, co)
	a = m.M
	if an == 0 {
		o = e0
		p = 14
		goto b
	}
	e1 = 14
	kN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[31])))
	aM = Fn1482(m, an, e2)
	a = m.M
	if aM == 0 {
		u = e1
		v = an
		w = co
		goto c
	}
	e3 = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	kQ = m.Env.PyDict_SetItem(m, kP, e2, aM)
	a = m.M
	if kQ < e3 {
		y = aM
		z = e1
		A = an
		B = e3
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ac
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	e8 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kR
	cp = 0
	e9 = 1
	kS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[29])))
	ao = Fn1481(m, kS, n+48, e9, cp, cp)
	a = m.M
	if ao == 0 {
		o = e9
		p = 15
		goto b
	}
	fa = 15
	kT = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[32])))
	aN = Fn1482(m, ao, fb)
	a = m.M
	if aN == 0 {
		u = fa
		v = ao
		w = cp
		goto c
	}
	fc = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	kW = m.Env.PyDict_SetItem(m, kV, fb, aN)
	a = m.M
	if kW < fc {
		y = aN
		z = fa
		A = ao
		B = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto af
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	fh = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kX
	cq = 0
	fi = 1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29])))
	ap = Fn1481(m, kY, n+48, fi, cq, cq)
	a = m.M
	if ap == 0 {
		o = fi
		p = 16
		goto b
	}
	fj = 16
	kZ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[33])))
	aO = Fn1482(m, ap, fk)
	a = m.M
	if aO == 0 {
		u = fj
		v = ap
		w = cq
		goto c
	}
	fl = 0
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	k2 = m.Env.PyDict_SetItem(m, k1, fk, aO)
	a = m.M
	if k2 < fl {
		cM = aO
		cN = fj
		cO = ap
		cP = fl
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ag:
	fo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fo {
		goto ah
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fp
	if fp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k3
	cr = 0
	fr = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[29])))
	aq = Fn1481(m, k4, n+48, fr, cr, cr)
	a = m.M
	if aq != 0 {
		goto bs
	}
	o = fr
	p = 17
	goto b
n:
	iA = cM
	iB = cN
	iC = cO
	iD = 0
	iE = cP
	goto N
bs:
	fs = 17
	k5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[34])))
	aP = Fn1482(m, aq, ft)
	a = m.M
	if aP == 0 {
		u = fs
		v = aq
		w = cr
		goto c
	}
	fu = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	k8 = m.Env.PyDict_SetItem(m, k7, ft, aP)
	a = m.M
	if k8 < fu {
		cM = aP
		cN = fs
		cO = aq
		cP = fu
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	fx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fx {
		goto aj
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fy
	if fy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	fz = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k9
	cs = 0
	ct = 1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[29])))
	ar = Fn1481(m, la, n+48, ct, cs, cs)
	a = m.M
	if ar == 0 {
		o = ct
		p = 18
		goto b
	}
	fA = 18
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[35])))
	aQ = Fn1482(m, ar, lc)
	a = m.M
	if aQ == 0 {
		u = fA
		v = ar
		w = cs
		goto c
	}
	fB = 0
	fC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	le = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[36])))
	lf = m.Env.PyDict_SetItem(m, ld, le, aQ)
	a = m.M
	if lf < fB {
		cM = aQ
		cN = fA
		cO = ar
		cP = fB
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto al
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[36])))
	aR = Fn1483(m, lh)
	a = m.M
	if aR == 0 {
		o = ct
		p = 21
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aR
	cu = 0
	fH = 21
	s = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if s == cu {
		u = fH
		v = aR
		w = cu
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto am
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fK + 1
bt:
	c = Fn1484(m, s)
	a = m.M
	if c == 0 {
		cv = 0
		g = s
		h = fH
		e = s
		i = cv
		j = cu
		k = cv
		l = cv
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	d = Fn1485(m, c)
	a = m.M
	if d == 0 {
		cw = 0
		bP = s
		bQ = 21
		bR = cw
		bS = cw
		bT = cw
		bU = c
		goto L
	}
	C = 21
	cx = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[35])))
	li = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[37])))
	lj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[38])))
	b = Fn1486(m, d, c, fN, fN, li, lj)
	a = m.M
	if b == 0 {
		cy = 0
		g = s
		h = C
		e = d
		i = cy
		j = cy
		k = cy
		l = c
		goto a
	}
	if c == s {
		goto bu
	}
	fO = 0
	lk = m.G1
	ll = m.Env.PyDict_SetItemString(m, b, lk+76538, s)
	a = m.M
	if !(fO <= ll) {
		g = s
		h = C
		e = d
		i = b
		j = fO
		k = 0
		l = c
		goto a
	}
bu:
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto ao
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cz = 0
	f = m.Env.PyList_New(m, cz)
	a = m.M
	if f == 0 {
		fR = 0
		g = fR
		h = C
		e = d
		i = b
		j = cz
		k = fR
		l = c
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		g = f
		h = C
		e = d
		i = b
		j = cz
		k = 0
		l = c
		goto a
	}
	fS = 0
	fT = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[39])))
	ln = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[40])))
	lo = m.Env.PyDict_SetItem(m, t, lm, ln)
	a = m.M
	if lo < fS {
		g = f
		h = C
		e = d
		i = b
		j = fS
		k = t
		l = c
		goto a
	}
	fU = 0
	fV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[41])))
	lq = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[42])))
	lr = m.Env.PyDict_SetItem(m, t, lp, lq)
	a = m.M
	if lr < fU {
		g = f
		h = C
		e = d
		i = b
		j = fU
		k = t
		l = c
		goto a
	}
	fW = 0
	fX = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[43])))
	lt = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[44])))
	lu = m.Env.PyDict_SetItem(m, t, ls, lt)
	a = m.M
	if lu < fW {
		g = f
		h = C
		e = d
		i = b
		j = fW
		k = t
		l = c
		goto a
	}
	fY = 0
	fZ = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[45])))
	lw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[46])))
	lx = m.Env.PyDict_SetItem(m, t, lv, lw)
	a = m.M
	if lx < fY {
		g = f
		h = C
		e = d
		i = b
		j = fY
		k = t
		l = c
		goto a
	}
	f0 = 0
	f1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[47])))
	lz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[48])))
	lA = m.Env.PyDict_SetItem(m, t, ly, lz)
	a = m.M
	if lA < f0 {
		g = f
		h = C
		e = d
		i = b
		j = f0
		k = t
		l = c
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[49])))
	if lB != lC {
		goto bv
	}
	lE = m.Env.PyDict_SetItem(m, b, f2, t)
	a = m.M
	f3 = lE
bw:
	f4 = 0
	if f3 < f4 {
		g = f
		h = C
		e = d
		i = b
		j = f4
		k = t
		l = c
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f5 {
		goto ap
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f6
	if f6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bx
	}
	f7 = 0
	g = f
	h = 66
	e = d
	i = b
	j = f7
	k = f7
	l = c
	goto a
bv:
	lF = m.Env.PyObject_SetItem(m, b, f2, t)
	a = m.M
	f3 = lF
	goto bw
bx:
	f8 = 0
	f9 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[50])))
	lH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[51])))
	lI = m.Env.PyDict_SetItem(m, G, lG, lH)
	a = m.M
	if !(f8 <= lI) {
		g = f
		h = 66
		e = d
		i = b
		j = f8
		k = G
		l = c
		goto a
	}
	cA = 0
	ga = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[52])))
	lK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[53])))
	lL = m.Env.PyDict_SetItem(m, G, lJ, lK)
	a = m.M
	if !(cA <= lL) {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[54])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[55])))
	O = Fn1487(m, a4+651984, 8, lM, lN, lO, lP)
	a = m.M
	if O == 0 {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lR = m.Env.PyList_Append(m, f, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lT = m.G9
	lU = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[56])))
	if lS != lT {
		goto by
	}
	lV = m.Env.PyDict_SetItem(m, b, gb, O)
	a = m.M
	gc = lV
bz:
	gd = 0
	if gd <= gc {
		goto bA
	}
	g = f
	h = 66
	e = d
	i = b
	j = O
	k = gd
	l = c
	goto a
by:
	lW = m.Env.PyObject_SetItem(m, b, gb, O)
	a = m.M
	gc = lW
	goto bz
bA:
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto aq
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gf
	if gf != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		gg = 0
		g = f
		h = 86
		e = d
		i = b
		j = gg
		k = gg
		l = c
		goto a
	}
	gh = 0
	gi = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[43])))
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[57])))
	lZ = m.Env.PyDict_SetItem(m, H, lX, lY)
	a = m.M
	if !(gh <= lZ) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = gh
		l = c
		goto a
	}
	cB = 0
	gj = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[52])))
	l2 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[58])))
	l3 = m.Env.PyDict_SetItem(m, H, l1, l2)
	a = m.M
	if !(cB <= l3) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	a6 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[59])))
	l5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[60])))
	I = Fn1487(m, a6+652000, 8, l4, l5, l6, l7)
	a = m.M
	if I == 0 {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	l8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l9 = m.Env.PyList_Append(m, f, I)
	a = m.M
	ma = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gk {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gk + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = H
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mc = m.G9
	md = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[61])))
	if mb != mc {
		goto bC
	}
	me = m.Env.PyDict_SetItem(m, b, gl, I)
	a = m.M
	gm = me
bD:
	gn = 0
	if gn <= gm {
		goto bE
	}
	g = f
	h = 86
	e = d
	i = b
	j = gn
	k = I
	l = c
	goto a
bC:
	mf = m.Env.PyObject_SetItem(m, b, gl, I)
	a = m.M
	gm = mf
	goto bD
bE:
	gp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gp {
		goto ar
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gq
	if gq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		gr = 0
		g = f
		h = 104
		e = d
		i = b
		j = gr
		k = gr
		l = c
		goto a
	}
	gs = 0
	gt = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[62])))
	mh = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[63])))
	mi = m.Env.PyDict_SetItem(m, J, mg, mh)
	a = m.M
	if !(gs <= mi) {
		g = f
		h = 104
		e = d
		i = b
		j = gs
		k = J
		l = c
		goto a
	}
	cD = 0
	gu = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[52])))
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[53])))
	ml = m.Env.PyDict_SetItem(m, J, mj, mk)
	a = m.M
	if !(cD <= ml) {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	a8 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[64])))
	mn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	mo = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	mp = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	P = Fn1487(m, a8+652016, 8, mm, mn, mo, mp)
	a = m.M
	if P == 0 {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mr = m.Env.PyList_Append(m, f, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = J
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G9
	mu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[66])))
	if ms != mt {
		goto bF
	}
	mv = m.Env.PyDict_SetItem(m, b, gv, P)
	a = m.M
	gw = mv
bG:
	gx = 0
	if gx <= gw {
		goto bH
	}
	g = f
	h = 104
	e = d
	i = b
	j = P
	k = gx
	l = c
	goto a
bF:
	mw = m.Env.PyObject_SetItem(m, b, gv, P)
	a = m.M
	gw = mw
	goto bG
bH:
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gy {
		goto as
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gz
	if gz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		gA = 0
		g = f
		h = 124
		e = d
		i = b
		j = gA
		k = gA
		l = c
		goto a
	}
	cE = 0
	gB = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[53])))
	mz = m.Env.PyDict_SetItem(m, W, mx, my)
	a = m.M
	if !(cE <= mz) {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	ba = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	mB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	mC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	mD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	Q = Fn1487(m, ba+652032, 8, mA, mB, mC, mD)
	a = m.M
	if Q == 0 {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	mE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mF = m.Env.PyList_Append(m, f, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = W
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[69])))
	if mG != mH {
		goto bI
	}
	mJ = m.Env.PyDict_SetItem(m, b, gC, Q)
	a = m.M
	gD = mJ
bJ:
	gE = 0
	if gE <= gD {
		goto bK
	}
	g = f
	h = 124
	e = d
	i = b
	j = gE
	k = Q
	l = c
	goto a
bI:
	mK = m.Env.PyObject_SetItem(m, b, gC, Q)
	a = m.M
	gD = mK
	goto bJ
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		gH = 0
		g = f
		h = 132
		e = d
		i = b
		j = gH
		k = gH
		l = c
		goto a
	}
	gI = 0
	gJ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[70])))
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[19])))
	mN = m.Env.PyDict_SetItem(m, D, mL, mM)
	a = m.M
	if !(gI <= mN) {
		g = f
		h = 132
		e = d
		i = b
		j = gI
		k = D
		l = c
		goto a
	}
	gK = 0
	gL = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[71])))
	mP = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[19])))
	mQ = m.Env.PyDict_SetItem(m, D, mO, mP)
	a = m.M
	if !(gK <= mQ) {
		g = f
		h = 132
		e = d
		i = b
		j = gK
		k = D
		l = c
		goto a
	}
	gM = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[52])))
	mS = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[72])))
	mT = m.Env.PyDict_SetItem(m, D, mR, mS)
	a = m.M
	if mT < 0 {
		goto au
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[74])))
	ad = Fn1487(m, bc+652048, 2, mU, mV, mW, mX)
	a = m.M
	if ad == 0 {
		goto au
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = D
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	as = Fn1488(m, ad)
	a = m.M
	if as != 0 {
		goto bL
	}
	g = f
	h = 132
	e = d
	i = b
	j = ad
	k = 0
	l = c
	goto a
au:
	g = f
	h = 132
	e = d
	i = b
	j = 0
	k = D
	l = c
	goto a
bL:
	gN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gN {
		goto av
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gO
	if gO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = m.G9
	m1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[75])))
	if mZ != m0 {
		goto bM
	}
	m2 = m.Env.PyDict_SetItem(m, b, gP, as)
	a = m.M
	gQ = m2
bN:
	gR = 0
	if gR <= gQ {
		goto bO
	}
	g = f
	h = 132
	e = d
	i = b
	j = gR
	k = as
	l = c
	goto a
bM:
	m3 = m.Env.PyObject_SetItem(m, b, gP, as)
	a = m.M
	gQ = m3
	goto bN
bO:
	gS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gS {
		goto aw
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gT
	if gT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		gU = 0
		g = f
		h = 138
		e = d
		i = b
		j = gU
		k = gU
		l = c
		goto a
	}
	gV = 0
	gW = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[76])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[77])))
	m6 = m.Env.PyDict_SetItem(m, E, m4, m5)
	a = m.M
	if !(gV <= m6) {
		g = f
		h = 138
		e = d
		i = b
		j = gV
		k = E
		l = c
		goto a
	}
	gX = 0
	gY = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[78])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[26])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if !(gX <= m9) {
		g = f
		h = 138
		e = d
		i = b
		j = gX
		k = E
		l = c
		goto a
	}
	gZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[52])))
	nb = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[79])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		goto ax
	}
	be = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	ne = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	nf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	ng = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	ae = Fn1487(m, be+652064, 2, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		goto ax
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	if bf == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	at = Fn1488(m, ae)
	a = m.M
	if at != 0 {
		goto bP
	}
	g = f
	h = 138
	e = d
	i = b
	j = ae
	k = 0
	l = c
	goto a
ax:
	g = f
	h = 138
	e = d
	i = b
	j = 0
	k = E
	l = c
	goto a
bP:
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g0 {
		goto ay
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g1
	if g1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nj = m.G9
	nk = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[82])))
	if ni != nj {
		goto bQ
	}
	nl = m.Env.PyDict_SetItem(m, b, g2, at)
	a = m.M
	g3 = nl
bR:
	g4 = 0
	if g4 <= g3 {
		goto bS
	}
	g = f
	h = 138
	e = d
	i = b
	j = g4
	k = at
	l = c
	goto a
bQ:
	nm = m.Env.PyObject_SetItem(m, b, g2, at)
	a = m.M
	g3 = nm
	goto bR
bS:
	g5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g5 {
		goto az
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g7 = 0
		g = f
		h = 149
		e = d
		i = b
		j = g7
		k = g7
		l = c
		goto a
	}
	g8 = 0
	g9 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[83])))
	no = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[84])))
	np = m.Env.PyDict_SetItem(m, F, nn, no)
	a = m.M
	if !(g8 <= np) {
		g = f
		h = 149
		e = d
		i = b
		j = g8
		k = F
		l = c
		goto a
	}
	ha = 0
	hb = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[78])))
	nr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[85])))
	ns = m.Env.PyDict_SetItem(m, F, nq, nr)
	a = m.M
	if !(ha <= ns) {
		g = f
		h = 149
		e = d
		i = b
		j = ha
		k = F
		l = c
		goto a
	}
	hc = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[52])))
	nu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[77])))
	nv = m.Env.PyDict_SetItem(m, F, nt, nu)
	a = m.M
	if nv < 0 {
		goto aA
	}
	bg = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[86])))
	nx = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	ny = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	nz = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[87])))
	af = Fn1487(m, bg+652080, 2, nw, nx, ny, nz)
	a = m.M
	if af == 0 {
		goto aA
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = F
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
	if bh == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	au = Fn1488(m, af)
	a = m.M
	if au != 0 {
		goto bT
	}
	g = f
	h = 149
	e = d
	i = b
	j = af
	k = 0
	l = c
	goto a
aA:
	g = f
	h = 149
	e = d
	i = b
	j = 0
	k = F
	l = c
	goto a
bT:
	hd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hd {
		goto aB
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = he
	if he != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nC = m.G9
	nD = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[88])))
	if nB != nC {
		goto bU
	}
	nE = m.Env.PyDict_SetItem(m, b, hf, au)
	a = m.M
	hg = nE
bV:
	hh = 0
	if hh <= hg {
		goto bW
	}
	g = f
	h = 149
	e = d
	i = b
	j = hh
	k = au
	l = c
	goto a
bU:
	nF = m.Env.PyObject_SetItem(m, b, hf, au)
	a = m.M
	hg = nF
	goto bV
bW:
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto aC
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[35])))
	ag = Fn1489(m, d, nH, c, b)
	a = m.M
	if ag == 0 {
		hk = 0
		g = f
		h = C
		e = d
		i = b
		j = hk
		k = hk
		l = c
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn1490(m, f, ag)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	hn = 0
	ho = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[1])))
	nK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[35])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, ag)
	a = m.M
	if !(hn <= nL) {
		g = 0
		h = C
		e = d
		i = b
		j = hn
		k = ag
		l = c
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hr {
		goto aF
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	if hs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aF:
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	aS = 1
	hx = 0
	bK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	hy = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[89])))
	nN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	nO = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[90])))
	q = Fn1486(m, hx, nM, hy, hy, nN, nO)
	a = m.M
	if q == 0 {
		o = aS
		p = 158
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto bX
	}
	bL = 166
	bM = hx
	bN = q
v:
	iz = 0
	R = bL
	S = iz
	T = bM
	U = iz
	V = bN
	goto g
bX:
	hz = 0
	hA = 166
	hB = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[91])))
	nQ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[19])))
	nR = m.Env.PyDict_SetItem(m, X, nP, nQ)
	a = m.M
	if nR < hz {
		aW = hA
		aX = X
		aY = hz
		goto h
	}
	cF = 0
	bi = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	nT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	nU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	nV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	Y = Fn1487(m, bi+652096, cF, nS, nT, nU, nV)
	a = m.M
	if Y == cF {
		aW = hA
		aX = X
		aY = cF
		goto h
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = X
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	if bj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	nX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nY = m.G9
	nZ = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[94])))
	if nX != nY {
		goto bY
	}
	n0 = m.Env.PyDict_SetItem(m, q, hC, Y)
	a = m.M
	hD = n0
bZ:
	hE = 0
	if hE <= hD {
		goto b0
	}
	R = 166
	S = Y
	T = hE
	U = 0
	V = q
	goto g
h:
	cL = 0
	g = cL
	h = aW
	e = aX
	i = cL
	j = aY
	k = cL
	l = q
	goto a
bY:
	n1 = m.Env.PyObject_SetItem(m, q, hC, Y)
	a = m.M
	hD = n1
	goto bZ
b0:
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto aI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	cG = 169
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		iy = cG
		goto aJ
	}
	hH = 0
	hI = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[52])))
	n3 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[95])))
	n4 = m.Env.PyDict_SetItem(m, Z, n2, n3)
	a = m.M
	if hH <= n4 {
		goto b1
	}
	R = cG
	S = Z
	T = 0
	U = hH
	V = q
	goto g
aJ:
	bL = iy
	bM = 0
	bN = q
	goto v
b1:
	hJ = 0
	bk = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[96])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[97])))
	aa = Fn1487(m, bk+652112, hJ, n5, n6, n7, n8)
	a = m.M
	if aa == 0 {
		R = cG
		S = Z
		T = 0
		U = hJ
		V = q
		goto g
	}
	n9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	if bl == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	oa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ob = m.G9
	oc = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[98])))
	if oa != ob {
		goto b2
	}
	od = m.Env.PyDict_SetItem(m, q, hK, aa)
	a = m.M
	hL = od
b3:
	hM = 0
	if hM <= hL {
		goto b4
	}
	aW = 169
	aX = aa
	aY = hM
	goto h
b2:
	oe = m.Env.PyObject_SetItem(m, q, hK, aa)
	a = m.M
	hL = oe
	goto b3
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		bL = 172
		bM = 0
		bN = q
		goto v
	}
	hP = 0
	cH = 172
	hQ = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[99])))
	og = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[100])))
	oh = m.Env.PyDict_SetItem(m, K, of, og)
	a = m.M
	if oh < hP {
		aW = cH
		aX = K
		aY = hP
		goto h
	}
	hR = 0
	hS = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[52])))
	oj = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[95])))
	ok = m.Env.PyDict_SetItem(m, K, oi, oj)
	a = m.M
	if ok < hR {
		aW = cH
		aX = K
		aY = hR
		goto h
	}
	cI = 0
	bm = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	ab = Fn1487(m, bm+652128, cI, ol, om, on, oo)
	a = m.M
	if ab == cI {
		aW = cH
		aX = K
		aY = cI
		goto h
	}
	op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = K
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	if bn == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	oq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	or = m.G9
	os = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[103])))
	if oq != or {
		goto b5
	}
	ot = m.Env.PyDict_SetItem(m, q, hT, ab)
	a = m.M
	hU = ot
b6:
	hV = 0
	if hV <= hU {
		goto b7
	}
	R = 172
	S = ab
	T = hV
	U = 0
	V = q
	goto g
b5:
	ou = m.Env.PyObject_SetItem(m, q, hT, ab)
	a = m.M
	hU = ou
	goto b6
b7:
	hW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hW {
		goto aL
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hX
	if hX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	hY = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[4])))
	ow = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[89])))
	hZ = 158
	ox = m.G8
	av = Fn1489(m, ox, ow, ov, q)
	a = m.M
	if av == 0 {
		iy = hZ
		goto aJ
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	h0 = 0
	h1 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	oA = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[89])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, av)
	a = m.M
	if !(h0 <= oB) {
		R = hZ
		S = av
		T = 0
		U = h0
		V = q
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h2 {
		goto aM
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h3
	if h3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto aN
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	h6 = 176
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[20])))
	bo = Fn1483(m, oD)
	a = m.M
	if bo == 0 {
		o = aS
		p = h6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oF
	aT = Fn1491(m, bo, n+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto aO
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aO:
	if aT == 0 {
		o = aS
		p = h6
		goto b
	}
	h9 = 0
	ia = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	oH = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[104])))
	oI = m.Env.PyDict_SetItem(m, oG, oH, aT)
	a = m.M
	if !(h9 <= oI) {
		bL = 176
		bM = h9
		bN = aT
		goto v
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto aP
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		o = aS
		p = 179
		goto b
	}
	id = 0
	ie = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[91])))
	oK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[104])))
	oL = m.Env.PyDict_SetItem(m, ac, oJ, oK)
	a = m.M
	if oL < id {
		cK = id
		goto z
	}
	ig = 0
	ih = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[52])))
	oN = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[104])))
	oO = m.Env.PyDict_SetItem(m, ac, oM, oN)
	a = m.M
	if oO < ig {
		cK = ig
		goto z
	}
	cJ = 0
	bp = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[105])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	oR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	oS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[106])))
	ah = Fn1487(m, bp+652144, cJ, oP, oQ, oR, oS)
	a = m.M
	if ah == cJ {
		cK = cJ
		goto z
	}
	oT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
	if bq == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ii = 0
	ij = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	oV = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[105])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, ah)
	a = m.M
	if ii <= oW {
		goto b8
	}
	u = 179
	v = ah
	w = ii
	goto c
z:
	ix = 0
	R = 179
	S = ix
	T = ix
	U = cK
	V = ac
	goto g
b8:
	ik = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	im = 191
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[105])))
	br = Fn1483(m, oY)
	a = m.M
	if br == 0 {
		o = aS
		p = im
		goto b
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oZ
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	aU = Fn1491(m, br, n+52, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < in {
		goto aR
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = io
	if io != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aR:
	if aU == 0 {
		o = aS
		p = im
		goto b
	}
	ip = 0
	iq = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[107])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, aU)
	a = m.M
	if !(ip <= o2) {
		u = 191
		v = aU
		w = ip
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ir {
		goto aS
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = is
	if is != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	it = 0
	iu = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	o4 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[108])))
	o5 = m.Env.PyDict_SetItem(m, o3, o4, aV)
	a = m.M
	if !(it <= o5) {
		u = 1
		v = aV
		w = it
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iv {
		goto f
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw
	if iw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto f
aX:
	pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if pd != 0 {
		goto f
	}
	pe = m.G1
	pf = m.G3
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, pe+21549)
	a = m.M
	goto f
aZ:
	i1 = 0
	goto a0
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fG, lK, b, fH, co, fI, dB, fJ, dC, fK, dD, fL, lL, lM, dE, fM int32
	var dF, fN, dG, fO, cp, lN, lO, lP, lQ, lR, fP, fQ, dH, dI, lS, dJ int32
	var dK, bh, bi, lT, lU, lV, lW, fR, lX, lY, r, fS, fT, lZ, l4, bj int32
	var bK, fU, fV, dL, dM, fW, fX, aL, aj, cq, cr, fY, s, fZ, f0, f1 int32
	var f2, f3, f4, l5, l6, dN, c, f5, f6, f7, bL, f8, l7, l8, A, f9 int32
	var ga, gb, gc, gd, ge, bk, aa, gf, l9, ma, j, gg, gh, gi, gj, dO int32
	var ab, n, ak, gk, gl, mb, dP, mc, bM, gm, gn, md, me, mf, gp, ac int32
	var mg, mh, cs, dQ, gq, gr, gs, gt, bN, gu, gv, gw, gx, B, ct, gy int32
	var gz, gA, gB, gC, gD, mi, mj, gE, gF, gG, gH, cu, bO, mk, gI, cv int32
	var t, dR, gJ, gK, dS, cw, g, f, e, l, ml, mm, gL, bl, mn, dT int32
	var gM, dU, gN, gO, dV, mo, dW, dX, gP, gQ, mp, mq, mr, cx, gR, gS int32
	var ms, gT, gU, dY, mt, mu, al, mv, mw, bP, bQ, gV, gW, dZ, d0, gX int32
	var gY, aM, bR, cy, cz, gZ, d, g0, g1, g2, g3, am, g4, mx, my, g5 int32
	var mz, mA, mB, an, d1, cA, mC, g6, mD, mE, mF, g7, mG, mH, ao, g8 int32
	var g9, cB, mI, mJ, aN, aO, mK, bm, ha, hb, hc, d2, hd, he, aP, hf int32
	var mL, hg, mM, ap, hh, hi, hj, d3, bn, hk, hl, mN, hm, hn, ho, hp int32
	var hq, mO, mP, mQ, hr, hs, ht, bo, hu, mR, mS, mT, hv, hw, hx, mU int32
	var mV, hy, hz, cC, mW, hA, i, d4, d5, d6, aQ, bS, mX, mY, hB, bT int32
	var mZ, d7, hC, d8, hD, hE, d9, ea, hF, hG, m0, m1, m2, eb, hH, hI int32
	var hJ, k, aR, ec, hK, m3, h, hL, hM, bU, hN, hO, m4, m5, hP, m6 int32
	var m7, m8, ed, hQ, cD, bp, cE, m9, hR, hS, hT, hU, hV, ee, bq, hW int32
	var hX, na, nb, v, hY, hZ, h0, h1, ef, h2, cF, h3, br, h4, nc, nd int32
	var h5, h6, cG, ne, h7, w, eg, aS, nf, ng, h8, bs, nh, eh, h9, ei int32
	var ia, ib, ej, ni, ek, el, ic, id, nj, nk, nl, ie, ig, nm, ih, bV int32
	var nn, cH, no, ii, ij, ik, il, np, im, in, io, ip, ad, iq, ir, em int32
	var V, aT, is, nq, nr, ns, nt, it, iu, bW, nu, en, nv, eo, iv, iw int32
	var cI, ix, iy, iz, ep, cJ, cK, iA, iB, iC, eq, er, es, et, eu, ev int32
	var ew, iD, iE, iF, ex, ey, ez, eA, eB, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, eC, eD, eE, eF, eG, eH, eI, eJ, iG, eK, p, iH, iI, nw int32
	var iJ, nx, iK, ny, nz, ae, cL, nA, iL, nB, iM, nC, nD, q, iN, iO int32
	var iP, iQ, iR, iS, iT, nE, eL, nF, bX, iU, iV, nG, nH, nI, iW, a3 int32
	var iX, iY, iZ, nJ, i0, nK, i1, nL, nM, a4, eM, bY, i2, i3, i4, nN int32
	var eN, nO, bZ, i5, i6, nP, nQ, nR, i7, af, nS, nT, eO, eP, i8, i9 int32
	var ja, jb, b0, jc, bt, jd, je, nU, jf, jg, jh, ji, jj, o, jk, jl int32
	var jm, b1, jn, jo, nV, eQ, nW, b2, jp, jq, nX, nY, nZ, jr, ag, n0 int32
	var n1, eR, eS, js, jt, ju, jv, b3, jw, bu, jx, jy, n2, jz, jA, jB int32
	var jC, eT, ah, jD, n3, n4, eU, jE, jF, jG, cM, n5, jH, n6, W, eV int32
	var eW, jI, eX, x, y, n7, n8, jJ, b4, n9, eY, jK, eZ, jL, e0, jM int32
	var cN, e1, jN, oa, ob, oc, jO, jP, jQ, jR, jS, jT, ai, jU, jV, jW int32
	var od, oe, jX, jY, cO, bv, cP, e2, jZ, j0, j1, e3, j2, j3, j4, of int32
	var bw, bx, e4, u, j5, og, oh, j6, j7, cQ, j8, oi, j9, e5, ka, kb int32
	var b5, oj, ok, ol, om, e6, kc, kd, on, oo, op, cR, ke, e7, kf, kg int32
	var e8, kh, e9, fa, ki, kj, z, kk, kl, fb, oq, fc, a5, b6, km, kn int32
	var ko, or, kp, kq, os, ot, ou, ov, ow, kr, ks, X, by, kt, ku, kv int32
	var kw, b7, ox, fd, kx, oy, oz, fe, cS, ky, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, kz, kA, c1, a6, c2, c3, kB, kC, kD, b8, ff, kE, kF, kG int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, kH, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var kI, kJ, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, fq, fr, fs int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, kX, kY, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, kZ, bg, k0, Y, k1, k2, Q, aq int32
	var R, Z, ar, as, at, S, T, au, av, aw, ax, ay, az, aA, dg, k3 int32
	var k4, dh, k5, k6, k7, k8, k9, la, lb, lc, ld, ft, fu, fv, fw, di int32
	var fx, fy, fz, fA, fB, fC, fD, oA, dj, fE, dk, dl, dm, fF, dn, do int32
	var dp, dq, dr, ds, dt, le, aB, U, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, lw, du, lx, ly, dv, lz, lA, dw, lB, lC, cl, dx, oB, oC int32
	var oD, dy, lD, lE, dz, lF, lG, dA, lH, lI, lJ, cm, cn int32
	var oE, oF int64
	_, _, _, _, _, _ = lP, mF, om, op, ou, oD
	fG = 0
	lK = m.G0
	b = lK - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	fH = m.G1
	oE = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oF
	if l3 == fG {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto j
	}
	if co == 0 {
		goto aq
	}
	fI = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp + 67602
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp + 24961
	lN = m.G10
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, cp+94797, b+64)
	a = m.M
k:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dz == 0 {
		goto x
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lF {
		goto x
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lG
	if lG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
x:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dA == 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lH {
		goto y
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lI
	if lI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
y:
	lJ = m.G1
	Fn1806(m, lJ+67575, 1376, lJ+2056)
	a = m.M
	cm = b
	cn = 0
l:
	m.G0 = cm + 176
	return cn
j:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dy == 0 {
		goto k
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lD {
		goto k
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lE
	if lE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx + 67602
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx + 24961
	oB = m.G10
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = m.Env.PyErr_Format(m, oC, dx+94797, b+96)
	a = m.M
	goto j
bI:
	cl = bi + 2
	goto e
bJ:
	cl = bi + 3
	goto e
bK:
	cl = l2 + dI
	goto e
m:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fT {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fT + 1
bL:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l4 = m.G21
	if lZ == l4 {
		goto bM
	}
	aL = r
	aj = fS
	cq = b + 132
	cr = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	fY = 0
	s = Fn1802(m, aL, cq, cr, fY)
	a = m.M
	if aj == fY {
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fZ {
		goto A
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f0
	if f0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	f1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	if s != 0 {
		goto bN
	}
	k1 = 1379
	k2 = f3
bO:
	Q = 0
	aq = Q
	R = Q
	Z = b
	ar = Q
	as = Q
	at = k1
	S = k2
	T = Q
	au = s
	av = Q
	aw = Q
	ax = Q
	ay = Q
	az = Q
	aA = Q
b:
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if dg == 0 {
		goto B
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k3 {
		goto B
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k4
	if k4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+164))
	if dh == 0 {
		goto C
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto C
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k7 {
		goto D
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k8
	if k8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k9 {
		goto E
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = la
	if la != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if S == 0 {
		goto F
	}
	lb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lb {
		goto F
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lc
	if lc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	ld = m.G1
	Fn1806(m, ld+67575, at, ld+2056)
	a = m.M
	ft = aq
	fu = Z
	fv = ar
	fw = as
	di = au
	fx = av
	fy = aw
	fz = ax
	fA = ay
	fB = az
	fC = 0
	fD = aA
bP:
	if di == 0 {
		aB = ft
		U = fu
		aC = fv
		aD = fw
		aE = fx
		aF = fy
		aG = fz
		aH = fA
		aI = fB
		aJ = fC
		aK = fD
		goto n
	}
	oA = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = ft
	fE = oA
	dk = fu
	dl = fv
	dm = fw
	fF = di
	dn = fx
	do = fy
	dp = fz
	dq = fA
	dr = fB
	ds = fC
	dt = fD
bQ:
	if 1073741823 < fE {
		aB = dj
		U = dk
		aC = dl
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dq
		aI = dr
		aJ = ds
		aK = dt
		goto n
	}
	le = fE + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = le
	if le != 0 {
		aB = dj
		U = dk
		aC = dl
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dq
		aI = dr
		aJ = ds
		aK = dt
		goto n
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	aB = dj
	U = dk
	aC = dl
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dq
	aI = dr
	aJ = ds
	aK = dt
n:
	if aE == 0 {
		goto G
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lf {
		goto G
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lg
	if lg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if aF == 0 {
		goto H
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lh {
		goto H
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = li
	if li != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lj {
		goto I
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lk
	if lk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ll {
		goto J
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lm
	if lm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aB == 0 {
		goto K
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ln {
		goto K
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lo
	if lo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
K:
	if aC == 0 {
		goto L
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lp {
		goto L
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lq
	if lq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lr {
		goto M
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ls
	if ls != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	if aG == 0 {
		goto N
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lt {
		goto N
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lu
	if lu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	if aK == 0 {
		goto O
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lv {
		goto O
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lw
	if lw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(U)+144))
	if du == 0 {
		goto P
	}
	lx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lx {
		goto P
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ly
	if ly != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(U)+148))
	if dv == 0 {
		goto Q
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lz {
		goto Q
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lA
	if lA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(U)+152))
	if dw == 0 {
		cm = U
		cn = aJ
		goto l
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lB {
		cm = U
		cn = aJ
		goto l
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lC
	if lC != 0 {
		cm = U
		cn = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	cm = U
	cn = aJ
	goto l
au:
	fP = 3
	fQ = l2 & fP
	if fQ == fP {
		dK = l2
		goto bR
	}
	dH = b + 144 + l2<<2
	dI = 0
bS:
	lS = *(*int32)(unsafe.Add(a, uint32(dH)))
	if lS == 0 {
		goto bK
	}
	dJ = dI + 1
	if fQ^dJ != 3 {
		dH = dH + 4
		dI = dJ
		goto bS
	}
	dK = l2 + dJ
bR:
	if uint32(l2) < 3 {
		goto m
	}
	bh = b + 144 + dK<<2
	bi = dK
bT:
	lT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if lT == 0 {
		cl = bi
		goto e
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if lU != 0 {
		goto bU
	}
	cl = bi + 1
	goto e
bF:
	lQ = m.G1
	lR = Fn2072(m, l3, fI, b+128, b+144, l2, co, lQ+67602)
	a = m.M
	if lR < 0 {
		goto j
	}
	goto au
aq:
	if l2 != 3 {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	fM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fM {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fM + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = fN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = fO + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	goto m
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fL {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fL + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dD
	lL = m.G1
	lM = Fn2072(m, l3, fI, b+128, b+144, l2, co, lL+67602)
	a = m.M
	if lM < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto au
as:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fK {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fK + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	goto ar
bG:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fJ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fJ + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dB
	goto as
bU:
	lV = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if lV == 0 {
		goto bI
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	if lW == 0 {
		goto bJ
	}
	fR = bi + 4
	if fR != 3 {
		bh = bh + 16
		bi = fR
		goto bT
	}
	goto m
bM:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fU {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fU + 1
b1:
	fV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fV {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fV + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	dL = 2
	dM = b + 128
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		aL = bj
		aj = bK
		cq = dM
		cr = dL
		goto z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		aL = bj
		aj = bK
		cq = dM
		cr = dL
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aL = bj
	aj = bK
	cq = dM
	cr = dL
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f4 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dN = 0
	c = m.Env.PyObject_VectorcallMethod(m, l6, b+128, int32(-2147483646), dN)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto av
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c == 0 {
		k1 = 1380
		k2 = dN
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
b4:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		k0 = dN
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	f8 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	A = m.Env.PyObject_VectorcallMethod(m, l8, b+128, int32(-2147483645), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aw
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gb {
		goto ax
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gc
	if gc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	if A != 0 {
		goto b6
	}
	k0 = 0
b5:
	Y = 0
	aq = Y
	R = Y
	Z = b
	ar = Y
	as = Y
	at = 1381
	S = k0
	T = Y
	au = s
	av = c
	aw = Y
	ax = Y
	ay = Y
	az = Y
	aA = Y
	goto b
b6:
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gd + 1
b7:
	ge = 0
	bk = m.Env.PyList_New(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	if bk != 0 {
		goto b8
	}
	aa = 0
	C = aa
	D = aa
	E = aa
	F = aa
	G = 1382
	H = ge
	I = aa
	J = c
	K = aa
	L = aa
	N = aa
	O = aa
	P = c
a:
	kX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kX {
		c4 = C
		c5 = D
		c6 = E
		c7 = F
		c8 = G
		c9 = H
		da = I
		db = K
		dc = L
		dd = N
		de = O
		df = P
		goto R
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kY
	if kY != 0 {
		c4 = C
		c5 = D
		c6 = E
		c7 = F
		c8 = G
		c9 = H
		da = I
		db = K
		dc = L
		dd = N
		de = O
		df = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c4 = C
	c5 = D
	c6 = E
	c7 = F
	c8 = G
	c9 = H
	da = I
	db = K
	dc = L
	dd = N
	de = O
	df = P
R:
	aq = c4
	R = c5
	Z = b
	ar = c6
	as = c7
	at = c8
	S = c9
	T = da
	au = s
	av = df
	aw = A
	ax = dc
	ay = dd
	az = de
	aA = db
	goto b
ay:
	bg = 0
	aq = bg
	R = bg
	Z = b
	ar = bg
	as = bg
	at = 1384
	S = kZ
	T = bg
	au = s
	av = c
	aw = A
	ax = bg
	ay = n
	az = j
	aA = bg
	goto b
az:
	kZ = 0
	goto ay
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	gf = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ma, b+128, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto aA
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gh
	if gh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto aB
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aB:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	if j == 0 {
		ab = 0
		aq = ab
		R = ab
		Z = b
		ar = ab
		as = ab
		at = 1382
		S = dO
		T = ab
		au = s
		av = c
		aw = A
		ax = ab
		ay = ab
		az = ab
		aA = ab
		goto b
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ak = 0
		aq = ak
		R = ak
		Z = b
		ar = ak
		as = ak
		at = 1383
		S = dO
		T = ak
		au = s
		av = c
		aw = A
		ax = ak
		ay = ak
		az = j
		aA = ak
		goto b
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gk
	gl = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[115])))
	dP = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[116])))
	mc = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, mb, dP, mc)
	a = m.M
	if bM == gk {
		goto b9
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gm {
		ac = bM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gm + 1
	ac = bM
aC:
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G21
	if mg == mh {
		goto ca
	}
	bN = ac
	gu = b + 132
	gv = 0
	gw = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	gx = 0
	B = Fn1802(m, bN, gu, gw, gx)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ct == gx {
		goto S
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gy {
		goto S
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gz
	if gz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gB {
		goto aD
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gC
	if gC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aD:
	if B == 0 {
		kZ = gA
		goto ay
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mi = m.G30
	if gD == mi {
		goto cc
	}
	mj = m.G31
	if gD != mj {
		goto cd
	}
cc:
	gE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gE + 1
ce:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	t = B
	dR = gF
cf:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gJ {
		goto aE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gK
	if gK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	dS = b + 132
	cw = 0
	g = cw
	f = cw
	e = cw
	l = cw
f:
	if dR != 0 {
		goto cg
	}
	ml = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mm = m.G30
	gL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ml != mm {
		goto ch
	}
	if gL <= bl {
		goto o
	}
	mn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(mn+bl<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gM < 1073741824 {
		gO = gM
		dV = dT
		goto aF
	}
	dW = bl
	dX = dT
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW + 1
	p = dX
ci:
	if g == 0 {
		goto T
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iH {
		goto T
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iI
	if iI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	nw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[117])))
	nx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if iK == 0 {
		goto cj
	}
	ny = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, p, iJ)
	a = m.M
	ae = ny
ck:
	if ae != 0 {
		goto cl
	}
	cL = 0
	kQ = cL
	kR = f
	kS = e
	kT = 1385
	kU = cL
	kV = cL
	kW = cL
cm:
	C = p
	D = kQ
	E = kR
	F = kS
	G = kT
	H = kU
	I = kV
	J = t
	K = kW
	L = l
	N = n
	O = j
	P = c
	goto a
b9:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cn
	}
	md = m.G15
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, gn, me)
	a = m.M
	if mf == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	gp = Fn1813(m, dP)
	a = m.M
	if gp == 0 {
		goto az
	}
	ac = gp
	goto aC
ca:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gq + 1
co:
	gr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gr {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gr + 1
cp:
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	bN = dQ
	gu = b + 128
	gv = cs
	gw = 2
	goto cb
aI:
	kQ = kK
	kR = q
	kS = kL
	kT = kM
	kU = kN
	kV = kO
	kW = kP
	goto cm
U:
	fs = 0
	kK = fs
	kL = e
	kM = fq
	kN = fr
	kO = fs
	kP = fs
	goto aI
aJ:
	fq = 1388
	fr = 0
	goto U
g:
	if bG == 0 {
		c4 = bz
		c5 = bA
		c6 = bB
		c7 = bC
		c8 = bD
		c9 = bE
		da = bF
		db = bH
		dc = bI
		dd = n
		de = j
		df = bJ
		goto R
	}
	C = bz
	D = bA
	E = bB
	F = bC
	G = bD
	H = bE
	I = bF
	J = bG
	K = bH
	L = bI
	N = n
	O = j
	P = bJ
	goto a
V:
	kI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kI {
		bz = b9
		bA = cb
		bB = cc
		bC = cd
		bD = ce
		bE = cf
		bF = cg
		bG = ch
		bH = ci
		bI = cj
		bJ = ck
		goto g
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kJ
	if kJ != 0 {
		bz = b9
		bA = cb
		bB = cc
		bC = cd
		bD = ce
		bE = cf
		bF = cg
		bG = ch
		bH = ci
		bI = cj
		bJ = ck
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bz = b9
	bA = cb
	bB = cc
	bC = cd
	bD = ce
	bE = cf
	bF = cg
	bG = ch
	bH = ci
	bI = cj
	bJ = ck
	goto g
W:
	kH = 0
	b9 = fg
	ca = fh
	cb = fi
	cc = fj
	cd = fk
	ce = fl
	cf = kH
	cg = kH
	ch = fm
	ci = fn
	cj = fo
	ck = fp
	goto V
c:
	fg = a7
	fh = a8
	fi = 0
	fj = a9
	fk = ba
	fl = bb
	fm = bc
	fn = bd
	fo = be
	fp = bf
	goto W
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	gG = 1384
	gH = 0
	cu = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if cu == 0 {
		bO = 0
		a7 = gH
		a8 = B
		a9 = bO
		ba = bO
		bb = gG
		bc = bO
		bd = bO
		be = bO
		bf = c
		goto c
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(mk)+112))
	if gI != 0 {
		t = cu
		dR = gI
		goto cf
	}
	cv = 0
	a7 = gH
	a8 = B
	a9 = cv
	ba = cv
	bb = gG
	bc = cu
	bd = cv
	be = cv
	bf = c
	goto c
aK:
	a7 = p
	a8 = kE
	a9 = q
	ba = e
	bb = kF
	bc = t
	bd = kG
	be = l
	bf = c
	goto c
X:
	fq = 1389
	fr = 0
	goto U
h:
	ff = 0
	kK = ff
	kL = o
	kM = 1391
	kN = b8
	kO = ff
	kP = ff
	goto aI
p:
	kB = 0
	if a6 == kB {
		goto Y
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kC {
		goto Y
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kD
	if kD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	b9 = p
	ca = W
	cb = c1
	cc = q
	cd = o
	ce = 1391
	cf = c2
	cg = c3
	ch = t
	ci = kB
	cj = l
	ck = c
	goto V
aL:
	kz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kz {
		c1 = cW
		a6 = cY
		c2 = cZ
		c3 = c0
		goto p
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kA
	if kA != 0 {
		c1 = cW
		a6 = cY
		c2 = cZ
		c3 = c0
		goto p
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	c1 = cW
	a6 = cY
	c2 = cZ
	c3 = c0
	goto p
Z:
	if x == 0 {
		c1 = cT
		a6 = y
		c2 = cU
		c3 = cV
		goto p
	}
	cW = cT
	cX = x
	cY = y
	cZ = cU
	c0 = cV
	goto aL
q:
	ky = 0
	cT = ky
	cU = cS
	cV = ky
	goto Z
aM:
	cS = 0
	goto q
aN:
	fe = 0
	cW = fe
	cX = by
	cY = X
	cZ = fe
	c0 = fe
	goto aL
o:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aO
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	ms = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ms != 0 {
		goto cq
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if gT <= 1073741823 {
		goto cr
	}
	aB = g
	U = b
	aC = f
	aD = e
	aE = c
	aF = A
	aG = l
	aH = n
	aI = j
	aJ = s
	aK = 0
	goto n
cg:
	gP = m.T0[dR].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if gP != 0 {
		p = gP
		goto ci
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto o
	}
	mp = m.G25
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn1841(m, gQ, mq)
	a = m.M
	if mr != 0 {
		goto cs
	}
	cx = 0
	C = g
	D = cx
	E = f
	F = e
	G = 1384
	H = cx
	I = cx
	J = t
	K = cx
	L = l
	N = n
	O = j
	P = c
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(dV))) = gO + 1
	mo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dW = mo
	dX = dV
	goto aG
ch:
	if gL <= bl {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t+16+bl<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gN {
		dW = bl
		dX = dU
		goto aG
	}
	gO = gN
	dV = dU
	goto aF
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cq:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[118])))
	al = Fn1801(m, mu)
	a = m.M
	if al == dY {
		iG = dY
		goto ct
	}
	mv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	mw = m.G21
	if mv == mw {
		goto cu
	}
	aM = al
	bR = 0
	cy = -2147483647
	cz = dS
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	gZ = 0
	d = Fn1802(m, aM, cz, cy, gZ)
	a = m.M
	Fn1763(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g0 {
		goto aP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g1
	if g1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	if d != 0 {
		goto cv
	}
	iG = 0
ct:
	eK = 0
	aq = g
	R = eK
	Z = b
	ar = f
	as = e
	at = 1403
	S = iG
	T = eK
	au = s
	av = c
	aw = A
	ax = l
	ay = n
	az = j
	aA = eK
	goto b
cr:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	dj = g
	fE = gU
	dk = b
	dl = f
	dm = e
	fF = s
	dn = c
	do = A
	dp = l
	dq = n
	dr = j
	ds = s
	dt = 0
	goto bQ
cu:
	bP = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gV + 1
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gW + 1
cx:
	dZ = 2
	d0 = b + 128
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gX {
		aM = bP
		bR = bQ
		cy = dZ
		cz = d0
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gY
	if gY != 0 {
		aM = bP
		bR = bQ
		cy = dZ
		cz = d0
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aM = bP
	bR = bQ
	cy = dZ
	cz = d0
	goto aa
cv:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am != 0 {
		goto cy
	}
	ev = 0
	ew = 1404
aR:
	iD = ev
	iE = ew
	iF = 0
cz:
	ex = iD
	ey = 0
	ez = iE
	eA = iF
aS:
	Fn1763(m, ey)
	a = m.M
	eB = 0
	aU = ex
	aV = eB
	aW = ez
	aX = 0
	aY = eB
	aZ = am
	a0 = eB
	a1 = l
	a2 = eA
d:
	Fn1763(m, a2)
	a = m.M
	eC = aU
	eD = aV
	eE = aW
	eF = aX
	eG = aY
	eH = aZ
	eI = a0
	eJ = a1
cA:
	if eC == 0 {
		bz = g
		bA = eD
		bB = f
		bC = e
		bD = eE
		bE = eF
		bF = eG
		bG = eH
		bH = eI
		bI = eJ
		bJ = d
		goto g
	}
	b9 = g
	ca = eC
	cb = eD
	cc = f
	cd = e
	ce = eE
	cf = eF
	cg = eG
	ch = eH
	ci = eI
	cj = eJ
	ck = d
	goto V
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G9
	my = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[112])))
	if g4 == mx {
		goto cB
	}
	mz = m.G32
	if g4 != mz {
		goto cC
	}
cB:
	mA = Fn2139(m, d, g5)
	a = m.M
	an = mA
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	d1 = 0
	cA = 1406
	if an == d1 {
		ev = d1
		ew = cA
		goto aR
	}
	mC = m.G5
	if an != mC {
		goto cE
	}
	g6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6 + 18391
	mD = m.G4
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, g6+95018, b+48)
	a = m.M
	ev = d1
	ew = cA
	goto aR
cC:
	mB = m.Env.PyObject_GetItem(m, d, g5)
	a = m.M
	an = mB
	goto cD
cE:
	g7 = 0
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[119])))
	ao = Fn2105(m, an, g7, mH, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ao
	if ao == 0 {
		iD = 0
		iE = cA
		iF = g7
		goto cz
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g8 {
		goto aT
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g9
	if g9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	mI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aN = cB
	aO = cB
cF:
	mK = Fn2103(m, ao, mJ, b+168, b+164, b+172, mI)
	a = m.M
	switch mK + 1 {
	case 0:
		ex = ao
		ey = aN
		ez = cA
		eA = aO
		goto aS
	case 1:
		goto cG
	default:
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto ab
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto ab
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hb
	if hb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ab:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hc
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == hc {
		goto ac
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hd {
		goto ac
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = he
	if he != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ac:
	aP = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP == 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hf {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hf + 1
cH:
	mL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(mL))) = bm
	hg = m.Env.PyDict_GetItemWithError(m, n, bm)
	a = m.M
	if hg != 0 {
		ap = hg
		goto cI
	}
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM != 0 {
		goto cJ
	}
	ap = aP
cI:
	hh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hh {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hh + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	hi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	d3 = 0
	bn = Fn2111(m, ap, d3, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	if bn == d3 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto aV
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mN = m.Env.PyDict_SetItem(m, am, bn, d2)
	a = m.M
	if mN != 0 {
		goto r
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hm {
		goto aW
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hn
	if hn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aN = bm
	aO = d2
	goto cF
r:
	ex = ao
	ey = bm
	ez = 1405
	eA = d2
	goto aS
ad:
	eu = 0
	C = g
	D = eu
	E = f
	F = e
	G = er
	H = es
	I = eu
	J = et
	K = eu
	L = l
	N = n
	O = j
	P = d
	goto a
aX:
	eq = 0
	aq = g
	R = eq
	Z = b
	ar = f
	as = e
	at = iB
	S = iC
	T = eq
	au = s
	av = d
	aw = A
	ax = l
	ay = n
	az = j
	aA = eq
	goto b
aY:
	d5 = l
	d6 = 0
aZ:
	aQ = d5
	bS = d6
a0:
	if d4 != 0 {
		goto cL
	}
	mX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mY = m.G30
	hB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if mX != mY {
		goto cM
	}
	if hB <= bT {
		goto s
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(mZ+bT<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(d7)))
	if hC < 1073741824 {
		hE = hC
		d9 = d7
		goto a1
	}
	ea = d7
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT + 1
	k = ea
cN:
	Fn1763(m, bS)
	a = m.M
	aR = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aR != 0 {
		goto cO
	}
	ec = 0
	C = g
	D = ec
	E = f
	F = e
	G = 1410
	H = ec
	I = ec
	J = i
	K = k
	L = aQ
	N = n
	O = j
	P = d
	goto a
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto r
cG:
	ho = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ho {
		goto a3
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hp
	if hp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a3:
	Fn1763(m, aN)
	a = m.M
	Fn1763(m, aO)
	a = m.M
	hq = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[112])))
	mQ = m.Env.PyObject_SetItem(m, d, mP, am)
	a = m.M
	if !(hq <= mQ) {
		er = 1404
		es = hq
		et = am
		goto ad
	}
	hr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hr {
		goto a4
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hs
	if hs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a4:
	ht = 0
	bo = m.Env.PyList_New(m, ht)
	a = m.M
	if bo == 0 {
		iB = 1408
		iC = ht
		goto aX
	}
	hu = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[114])))
	mT = m.Env.PyObject_SetItem(m, d, mS, bo)
	a = m.M
	if !(hu <= mT) {
		er = 1408
		es = hu
		et = bo
		goto ad
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hv {
		goto a5
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hw
	if hw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mU = m.G30
	if hx == mU {
		goto cP
	}
	mV = m.G31
	if hx != mV {
		goto cQ
	}
cP:
	hy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hy + 1
cR:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hz
	i = j
	d4 = hz
	goto aY
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cC = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if cC == 0 {
		iB = 1409
		iC = 0
		goto aX
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mW)+112))
	if hA != 0 {
		i = cC
		d4 = hA
		goto aY
	}
	er = 1409
	es = 0
	et = cC
	goto ad
t:
	iA = 0
	C = g
	D = iA
	E = f
	F = e
	G = cJ
	H = cK
	I = iA
	J = i
	K = k
	L = h
	N = n
	O = j
	P = d
	goto a
a6:
	ep = 0
	aU = v
	aV = ep
	aW = br
	aX = ep
	aY = ep
	aZ = i
	a0 = k
	a1 = h
	a2 = cF
	goto d
a7:
	iz = 0
	aU = v
	aV = iz
	aW = br
	aX = iz
	aY = ix
	aZ = i
	a0 = k
	a1 = h
	a2 = iy
	goto d
cS:
	aU = v
	aV = V
	aW = br
	aX = em
	aY = w
	aZ = i
	a0 = k
	a1 = h
	a2 = ad
	goto d
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hV + 1
cU:
	ee = 0
	bq = m.Env.PyList_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	hW = 1414
	if bq == ee {
		cJ = hW
		cK = ee
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	hX = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	v = m.Env.PyObject_VectorcallMethod(m, nb, b+128, int32(-2147483645), int32(0))
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h0 {
		goto a9
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h1
	if h1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ef
	if v == ef {
		cJ = hW
		cK = ef
		goto t
	}
	h2 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	if h2 != 0 {
		goto cV
	}
	a7 = g
	a8 = v
	a9 = f
	ba = e
	bb = 1415
	bc = i
	bd = k
	be = h
	bf = d
	goto c
cW:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	d5 = h
	d6 = k
	goto aZ
s:
	hH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hH {
		goto ba
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	if hI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ba:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hJ + 1
cX:
	ft = g
	fu = b
	fv = f
	fw = e
	di = s
	fx = d
	fy = A
	fz = aQ
	fA = n
	fB = j
	fC = d
	fD = bS
	goto bP
cL:
	hF = m.T0[d4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if hF != 0 {
		k = hF
		goto cN
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto s
	}
	m0 = m.G25
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = Fn1841(m, hG, m1)
	a = m.M
	if m2 != 0 {
		goto cY
	}
	eb = 0
	C = g
	D = eb
	E = f
	F = e
	G = 1409
	H = eb
	I = eb
	J = i
	K = bS
	L = aQ
	N = n
	O = j
	P = d
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(d9))) = hE + 1
	ea = d9
	goto a2
cM:
	if hB <= bT {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i+16+bT<<2)))
	hD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hD {
		ea = d8
		goto a2
	}
	hE = hD
	d9 = d8
	goto a1
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
cO:
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hK {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hK + 1
cZ:
	m3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(m3))) = k
	h = Fn2187(m, n, k, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h == 0 {
		fg = g
		fh = aR
		fi = 0
		fj = f
		fk = e
		fl = 1410
		fm = i
		fn = k
		fo = aQ
		fp = d
		goto W
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hL {
		goto bb
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hM
	if hM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	Fn1763(m, aQ)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	hN = m.Env.PyObject_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	switch hN + 1 {
	case 0:
		C = g
		D = bU
		E = f
		F = e
		G = 1411
		H = bU
		I = bU
		J = i
		K = k
		L = h
		N = n
		O = j
		P = d
		goto a
	default:
		goto cT
	case 2:
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m4 = m.G9
	m5 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[114])))
	if hO == m4 {
		goto c0
	}
	m6 = m.G32
	if hO != m6 {
		goto c1
	}
c0:
	m7 = Fn2139(m, d, hP)
	a = m.M
	ed = m7
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	hQ = 1412
	if ed == 0 {
		cJ = hQ
		cK = bU
		goto t
	}
	cD = 0
	bp = Fn2111(m, h, cD, cD)
	a = m.M
	if bp == cD {
		cJ = hQ
		cK = cD
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m9 = Fn2129(m, cE, bp)
	a = m.M
	if m9 != -1 {
		goto c3
	}
	a7 = g
	a8 = bp
	a9 = f
	ba = e
	bb = 1412
	bc = i
	bd = k
	be = h
	bf = d
	goto c
c1:
	m8 = m.Env.PyObject_GetItem(m, d, hP)
	a = m.M
	ed = m8
	goto c2
c3:
	hR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hR {
		goto bc
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hS
	if hS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hT {
		aQ = h
		bS = k
		goto a0
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hU
	if hU != 0 {
		aQ = h
		bS = k
		goto a0
	}
	goto cW
cV:
	cF = 0
	h3 = m.Env.PyList_New(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h3
	br = 1415
	if h3 == cF {
		goto a6
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nc = m.G30
	if h4 == nc {
		goto c4
	}
	nd = m.G31
	if h4 != nd {
		goto c5
	}
c4:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h5 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h5 + 1
c6:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h6
	w = h
	eg = h6
c7:
	aS = 0
c8:
	if eg != 0 {
		goto c9
	}
	nf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ng = m.G30
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if nf != ng {
		goto da
	}
	if h8 <= bs {
		goto u
	}
	nh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(nh+bs<<2)))
	h9 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if h9 < 1073741824 {
		ib = h9
		ej = eh
		goto bd
	}
	ek = bs
	el = eh
be:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ek + 1
	ad = el
db:
	if aS == 0 {
		goto ae
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iq {
		goto ae
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ir
	if ir != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	em = 0
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		goto dc
	}
	aU = v
	aV = 0
	aW = br
	aX = em
	aY = w
	aZ = i
	a0 = k
	a1 = h
	a2 = ad
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	cG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if cG == 0 {
		goto a6
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(ne)+112))
	if h7 == 0 {
		ix = cG
		iy = cF
		goto a7
	}
	w = cG
	eg = h7
	goto c7
u:
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bf:
	Fn1763(m, aS)
	a = m.M
	nm = m.G1
	ih = 0
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	no = m.Env.PyDict_SetItem(m, bV, nn, cH)
	a = m.M
	if ih <= no {
		goto dd
	}
	ii = 0
	eC = v
	eD = ii
	eE = 1415
	eF = ih
	eG = ii
	eH = i
	eI = k
	eJ = h
	goto cA
c9:
	ic = m.T0[eg].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ic != 0 {
		ad = ic
		goto db
	}
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto u
	}
	nj = m.G25
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn1841(m, id, nk)
	a = m.M
	if nl == 0 {
		ix = w
		iy = aS
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
bd:
	*(*int32)(unsafe.Add(a, uint32(ej))) = ib + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ek = ni
	el = ej
	goto be
da:
	if h8 <= bs {
		goto u
	}
	ei = *(*int32)(unsafe.Add(a, uint32(w+16+bs<<2)))
	ia = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ia {
		ek = bs
		el = ei
		goto be
	}
	ib = ia
	ej = ei
	goto bd
dd:
	ij = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ij {
		goto bg
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ik
	if ik != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bg:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = il
	np = Fn2129(m, v, bV)
	a = m.M
	if np == -1 {
		fg = g
		fh = v
		fi = il
		fj = f
		fk = e
		fl = 1414
		fm = i
		fn = k
		fo = h
		fp = d
		goto W
	}
	im = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < im {
		goto bh
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = in
	if in != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bh:
	io = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < io {
		goto bi
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ip
	if ip != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d5 = h
	d6 = k
	goto aZ
dc:
	aT = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aT == 0 {
		aU = v
		aV = V
		aW = br
		aX = em
		aY = w
		aZ = i
		a0 = k
		a1 = h
		a2 = ad
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < is {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = is + 1
de:
	nq = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ad
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[114])))
	nt = m.Env.PyDict_SetItem(m, V, ns, aT)
	a = m.M
	if !(0 <= nt) {
		aU = v
		aV = V
		aW = br
		aX = aT
		aY = w
		aZ = i
		a0 = k
		a1 = h
		a2 = ad
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bj:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nu = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if nu <= en {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = en + 1
	nv = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(nv+en<<2))) = V
	cI = 0
af:
	if cI == 0 {
		aS = ad
		goto c8
	}
	goto cS
df:
	eo = m.Env.PyList_Append(m, bW, V)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iv {
		cI = eo
		goto af
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iw
	if iw != 0 {
		cI = eo
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cI = eo
	goto af
cj:
	nz = m.Env.PyObject_GetAttr(m, p, iJ)
	a = m.M
	ae = nz
	goto ck
cl:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[123])))
	nB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if iM == 0 {
		goto dg
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, ae, iL)
	a = m.M
	q = nC
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	iN = 0
	if q != 0 {
		goto di
	}
	a7 = p
	a8 = ae
	a9 = f
	ba = e
	bb = 1385
	bc = t
	bd = iN
	be = l
	bf = c
	goto c
dg:
	nD = m.Env.PyObject_GetAttr(m, ae, iL)
	a = m.M
	q = nD
	goto dh
di:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	if f == 0 {
		goto ag
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iQ {
		goto ag
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iR
	if iR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iS
	iT = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[115])))
	eL = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[124])))
	nF = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, nE, eL, nF)
	a = m.M
	if bX == iS {
		goto dj
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iU {
		a3 = bX
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = iU + 1
	a3 = bX
bl:
	iX = m.Env.PyObject_IsInstance(m, q, a3)
	a = m.M
	if iX != -1 {
		goto dk
	}
	kE = a3
	kF = 1388
	kG = iN
	goto aK
dj:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto dl
	}
	nG = m.G15
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, iV, nH)
	a = m.M
	if nI == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	iW = Fn1813(m, eL)
	a = m.M
	if iW == 0 {
		goto aJ
	}
	a3 = iW
	goto bl
dk:
	iY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iY {
		goto bm
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iZ
	if iZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bm:
	if iX == 0 {
		goto dm
	}
	nJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[125])))
	nK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if i1 == 0 {
		goto dn
	}
	nL = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, q, i0)
	a = m.M
	a4 = nL
do:
	if a4 != 0 {
		goto dp
	}
	fq = 1387
	fr = 0
	goto U
v:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	if e == jk {
		goto ah
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jl {
		goto ah
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jm
	if jm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	b1 = 0
	jn = m.Env.PyList_New(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jn
	if jn == b1 {
		b8 = b1
		goto h
	}
	jo = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[115])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[126])))
	nW = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nV, eQ, nW)
	a = m.M
	if b2 == 0 {
		goto dq
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jp {
		ag = b2
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jp + 1
	ag = b2
bn:
	n0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	n1 = m.G21
	if n0 == n1 {
		goto dr
	}
	b3 = ag
	jw = -2147483647
	bu = 0
	jx = dS
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	jy = 0
	n2 = Fn1802(m, b3, jx, jw, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n2
	if bu == jy {
		goto ai
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jz {
		goto ai
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jA
	if jA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ai:
	jB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bo:
	eT = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ah == eT {
		b8 = eT
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n3 = m.G30
	if jD == n3 {
		goto dt
	}
	n4 = m.G31
	if jD != n4 {
		goto du
	}
dt:
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		jF = eU
		goto dv
	}
	jE = eU + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jE
	jF = jE
dv:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jG
	W = ah
	eV = jF
	eW = jG
dw:
	if 1073741823 < eV {
		goto bp
	}
	jI = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jI
	if jI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	x = eX
	y = eX
bq:
	if eW != 0 {
		goto dx
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n8 = m.G30
	jJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n7 != n8 {
		goto dy
	}
	if jJ <= b4 {
		goto w
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(n9+b4<<2)))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)))
	if jK < 1073741824 {
		e0 = eY
		jM = jK
		goto br
	}
	cN = eY
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4 + 1
	u = cN
dz:
	j5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	og = m.G31
	if j5 == og {
		goto dA
	}
	oh = m.G30
	if j5 != oh {
		goto dB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if j6 != 2 {
		b5 = j6
		goto bt
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j8 {
		j9 = j7
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j8 + 1
	oi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j9 = oi
dC:
	e5 = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ka <= 1073741823 {
		kg = cQ
		e8 = e5
		kh = ka
		goto bu
	}
	e9 = cQ
	fa = e5
bv:
	ki = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ki {
		goto bw
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kj
	if kj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	X = e9
	by = fa
aj:
	if y == 0 {
		goto ak
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kt {
		goto ak
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ku
	if ku != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if x == 0 {
		goto al
	}
	kv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kv {
		goto al
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kw
	if kw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ox = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if ox <= fd {
		goto dD
	}
	kx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kx {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = kx + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = fd + 1
	oy = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(oy+fd<<2))) = X
	x = by
	y = X
	goto bq
dm:
	i4 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[115])))
	eN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[127])))
	nO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, nN, eN, nO)
	a = m.M
	if bZ == 0 {
		goto dF
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < i5 {
		af = bZ
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i5 + 1
	af = bZ
bx:
	nS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nT = m.G21
	if nS == nT {
		goto dG
	}
	b0 = af
	jc = -2147483647
	bt = 0
	jd = dS
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	je = 0
	nU = Fn1802(m, b0, jd, jc, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nU
	if bt == je {
		goto am
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jf {
		goto am
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jg
	if jg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
am:
	jh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jh {
		goto by
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ji
	if ji != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
by:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if jj == 0 {
		goto X
	}
	o = jj
	goto v
dn:
	nM = m.Env.PyObject_GetAttr(m, q, i0)
	a = m.M
	a4 = nM
	goto do
dp:
	eM = 0
	bY = Fn2111(m, a4, eM, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	if bY == 0 {
		kE = a4
		kF = 1387
		kG = eM
		goto aK
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i2 {
		o = bY
		goto v
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i3
	if i3 != 0 {
		o = bY
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	o = bY
	goto v
dF:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto dI
	}
	nP = m.G15
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_GivenExceptionMatches(m, i6, nQ)
	a = m.M
	if nR == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	i7 = Fn1813(m, eN)
	a = m.M
	if i7 == 0 {
		goto X
	}
	af = i7
	goto bx
dG:
	eO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i8 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i8 + 1
dJ:
	i9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i9 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i9 + 1
dK:
	ja = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ja {
		goto bz
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jb
	if jb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bz:
	b0 = eO
	jc = 2
	bt = eP
	jd = b + 128
	goto dH
dq:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto dL
	}
	nX = m.G15
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, jq, nY)
	a = m.M
	if nZ == 0 {
		b8 = b1
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	jr = Fn1813(m, eQ)
	a = m.M
	if jr == 0 {
		b8 = b1
		goto h
	}
	ag = jr
	goto bn
dr:
	eR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	js = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < js {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = js + 1
dM:
	jt = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jt {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jt + 1
dN:
	ju = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ju {
		goto bA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jv
	if jv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bA:
	b3 = eR
	jw = 2
	bu = eS
	jx = b + 128
	goto ds
du:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cM = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	if cM == 0 {
		b8 = eT
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(n5)+112))
	if jH == 0 {
		a7 = p
		a8 = cM
		a9 = q
		ba = o
		bb = 1391
		bc = t
		bd = 0
		be = l
		bf = c
		goto c
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	W = cM
	eV = n6
	eW = jH
	goto dw
w:
	jO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jO {
		goto bB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jP
	if jP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bB:
	if x == 0 {
		goto an
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto an
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	if y == 0 {
		goto ao
	}
	jS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jS {
		goto ao
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jT
	if jT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l == 0 {
		goto ap
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jU {
		goto ap
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	if jV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	od = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(od)+87)))
	if oe&16 == jW {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	jX = 0
	jY = m.Env.PySequence_Contains(m, A, o)
	a = m.M
	if jX <= jY {
		goto dO
	}
	bw = 1394
	bx = jX
i:
	e4 = 0
	bz = p
	bA = e4
	bB = q
	bC = o
	bD = bw
	bE = e4
	bF = e4
	bG = t
	bH = bx
	bI = ai
	bJ = c
	goto g
dx:
	e1 = m.T0[eW].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e1
	if e1 != 0 {
		u = e1
		goto dz
	}
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto w
	}
	oa = m.G25
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = Fn1841(m, jN, ob)
	a = m.M
	if oc == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
br:
	*(*int32)(unsafe.Add(a, uint32(e0))) = jM + 1
	cN = e0
	goto bs
dy:
	if jJ <= b4 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W+16+b4<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jL {
		cN = eZ
		goto bs
	}
	e0 = eZ
	jM = jL
	goto br
dO:
	if jY != 1 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	cO = 0
	bv = Fn2111(m, ai, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	cP = 1396
	if bv == cO {
		bw = cP
		bx = cO
		goto i
	}
	e2 = 0
	jZ = Fn2159(m, bv, o)
	a = m.M
	if jZ < e2 {
		bw = cP
		bx = e2
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < j0 {
		goto bC
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = j1
	if j1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if jZ != 0 {
		goto dP
	}
	e3 = m.Env.PyObject_Size(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e3
	if e3 == -1 {
		bw = cP
		bx = e2
		goto i
	}
	if e3 < 2 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	j2 = 0
	j3 = m.Env.PySequence_Contains(m, j, o)
	a = m.M
	if j3 < j2 {
		bw = cP
		bx = j2
		goto i
	}
	if j3 != 1 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
dP:
	j4 = 0
	of = m.Env.PyDict_SetItem(m, n, o, ai)
	a = m.M
	if j4 <= of {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	bw = 1399
	bx = j4
	goto i
dB:
	z = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if z == 0 {
		goto aM
	}
	kk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kk {
		goto bD
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kl
	if kl != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bD:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	oq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(oq)+112))
	a5 = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a5 == fb {
		km = fb
		goto dQ
	}
	b6 = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b6 != 0 {
		goto dR
	}
	km = 1
dQ:
	kn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kn {
		goto bE
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ko
	if ko != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	or = Fn2077(m)
	a = m.M
	if or != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km
	kp = m.G1
	if a5 != 0 {
		goto dT
	}
	kq = 24961
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kp + kq
	os = m.G24
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, kp+48057, b+32)
	a = m.M
dS:
	cT = a5
	cU = 0
	cV = 0
	goto Z
bu:
	*(*int32)(unsafe.Add(a, uint32(e8))) = kh + 1
	e9 = kg
	fa = e8
	goto bv
dV:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ke {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ke + 1
dW:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	kf = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741824 <= kf {
		e9 = cR
		fa = e7
		goto bv
	}
	kg = cR
	e8 = e7
	kh = kf
	goto bu
bt:
	if b5 < 3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oj = m.G1
	ok = m.G24
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+94881, b)
	a = m.M
	cS = 0
	goto q
dA:
	kb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kb == 2 {
		goto dV
	}
	b5 = kb
	goto bt
dX:
	e6 = 0
	if b5 < e6 {
		cS = e6
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	kc = m.G1
	if b5 == 1 {
		goto dY
	}
	kd = 24961
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kc + kd
	on = m.G24
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, kc+48057, b+16)
	a = m.M
	cS = e6
	goto q
dY:
	kd = 95378
	goto dZ
dR:
	ov = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ow = Fn2080(m, ov, 2)
	a = m.M
	if 0 <= ow {
		goto d0
	}
	cT = a5
	cU = z
	cV = b6
	goto Z
dT:
	kq = 95378
	goto dU
d0:
	kr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kr {
		X = a5
		by = b6
		goto aj
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ks
	if ks != 0 {
		X = a5
		by = b6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	X = a5
	by = b6
	goto aj
dD:
	oz = m.Env.PyList_Append(m, b7, X)
	a = m.M
	if oz == 0 {
		x = by
		y = X
		goto bq
	}
	goto aN
	goto aN
}
func Fn3309(m *base.Module, l0 int32) int32 {
	a := m.M
	var jc, b, jd, dd, je, jf, jg, de, df, b4, cs, dg, dh, di, dj, dk int32
	var dl, ct, jh, ji, jj, jk, cu, dm, cv, dn, jl, do, cw, jm, dp, jn int32
	var dq, dr, ds, dt, du, dv, dw, cx, ah, bj, dx, dy, cy, jo, jp, aZ int32
	var b5, aP, jq, jr, dz, dA, js, dB, dC, cz, bk, jt, ju, cA, b6, cB int32
	var cC, b7, b8, cD, b9, cE, cF, jv, jw, dD, dE, ca, jx, cb, dF, dG int32
	var jy, dH, dI, jz, a0, dJ, jA, dK, jB, dL, jC, dM, jD, dN, jE, dO int32
	var dP, dQ, cG, jF, jG, jH, dR, jI, dS, bl, dT, dU, dV, dW, jJ, jK int32
	var dX, jL, jM, cH, jN, dY, dZ, d0, d1, d2, jO, jP, jQ, cI, jR, jS int32
	var jT, jU, cJ, jV, jW, d3, jX, jY, jZ, j0, j1, j2, j3, j4, j5, d4 int32
	var j6, d5, j7, aQ, d6, j8, d7, a1, d8, j9, ka, kb, d9, ea, eb, ec int32
	var ed, kc, cK, kd, aR, ee, ke, ef, a2, eg, kf, kg, kh, eh, ei, ej int32
	var ek, cL, ki, kj, kk, av, el, em, cc, en, a3, eo, kl, km, kn, ep int32
	var eq, a4, er, ko, kp, kq, es, et, eu, ev, ew, kr, ex, ks, aS, ey int32
	var kt, ez, a5, eA, ku, kv, kw, eB, eC, eD, eE, eF, kx, eG, ky, aT int32
	var eH, kz, eI, a6, eJ, kA, kB, kC, eK, eL, eM, eN, eO, kD, eP, kE int32
	var aU, eQ, kF, eR, a7, eS, kG, kH, kI, eT, eU, eV, eW, eX, kJ, cM int32
	var kK, aV, eY, kL, eZ, a8, e0, kM, kN, kO, e1, e2, e3, e4, kP, kQ int32
	var a9, cN, e5, S, e6, e7, e8, A, cd, e9, fa, W, ce, fb, ba, fc int32
	var fd, kR, k, cO, fe, kS, kT, ff, fg, aw, fh, fi, kU, kV, kW, kX int32
	var kY, kZ, fj, k0, k1, fk, fl, fm, fn, an, fo, fp, k2, k3, k4, fq int32
	var fr, k5, k6, k7, fs, ft, k8, k9, la, fu, fv, lb, lc, ld, fw, fx int32
	var le, lf, lg, cP, bm, lh, li, lj, lk, ax, ll, bn, lm, ln, lo, fy int32
	var lp, lq, fz, fA, fB, fC, aF, fD, fE, lr, ls, lt, cQ, bo, lu, lv int32
	var lw, lx, ay, ly, bp, lz, lA, lB, fF, lC, lD, fG, fH, fI, fJ, az int32
	var fK, fL, lE, lF, lG, fM, fN, lH, lI, lJ, cR, bq, lK, lL, lM, lN int32
	var aA, lO, br, lP, lQ, lR, fO, lS, lT, fP, fQ, fR, fS, lU, lV, aW int32
	var lW, fT, fU, lX, lY, lZ, fV, fW, fX, fY, fZ, f0, f1, f2, l1, l2 int32
	var bb, T, cf, f3, f4, f5, cg, j, ch, f6, f7, f8, o, cS, cT, f9 int32
	var l3, l4, g, ga, l5, l6, gb, gc, gd, y, ao, B, ge, l7, l8, l9 int32
	var ma, gf, mb, mc, md, me, cU, mf, mg, mh, mi, X, gg, gh, mj, mk int32
	var ml, gi, gj, mm, mn, mo, gk, gl, mp, mq, mr, gm, gn, ms, mt, mu int32
	var cV, bs, mv, mw, mx, my, ap, mz, mA, gp, gq, gr, gs, gt, gu, mB int32
	var mC, mD, gv, mE, mF, gw, gx, gy, gz, bt, aq, gA, gB, mG, mH, mI int32
	var cW, gC, mJ, mK, mL, bu, mM, mN, mO, mP, aB, mQ, bv, mR, mS, mT int32
	var gD, mU, mV, gE, gF, gG, gH, mW, mX, aG, gI, mY, gJ, gK, gL, gM int32
	var mZ, m0, m1, gN, gO, gP, gQ, gR, gS, gT, gU, m2, m3, bc, U, cX int32
	var gV, gW, gX, ci, h, cY, gY, gZ, l, cZ, c0, g0, m4, m5, c, g1 int32
	var m6, m7, g2, g3, g4, w, C, g5, aC, m8, m9, na, nb, g6, nc, nd int32
	var ne, nf, c1, ng, nh, ni, nj, Y, g7, g8, nk, nl, nm, g9, ha, nn int32
	var no, np, hb, hc, nq, nr, ns, hd, he, nt, nu, nv, bw, nw, nx, ny int32
	var nz, ar, nA, nB, hf, hg, hh, hi, hj, hk, nC, nD, nE, hl, nF, nG int32
	var hm, hn, ho, hp, as, hq, c2, hr, nH, nI, nJ, hs, nK, nL, nM, bx int32
	var nN, nO, nP, nQ, aD, nR, by, nS, nT, nU, ht, nV, nW, hu, hv, hw int32
	var nX, nY, aH, nZ, hx, hy, hz, n0, n1, n2, hA, hB, hC, hD, hE, hF int32
	var hG, hH, n3, n4, bd, V, hI, hJ, hK, hL, cj, i, hM, hN, hO, n int32
	var hP, c3, hQ, n5, n6, d, n7, n8, hR, hS, x, D, ck, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, Z, bz, hT, ol, om, on, hU int32
	var oo, op, oq, hV, or, os, ot, hW, ou, ov, ow, bA, hX, ox, oy, oz int32
	var oA, at, oB, oC, hY, hZ, h0, h1, h2, h3, oD, oE, oF, h4, oG, oH int32
	var h5, h6, h7, h8, au, h9, c4, ia, oI, oJ, oK, c5, ib, oL, oM, oN int32
	var bB, oO, oP, oQ, oR, aE, oS, bC, oT, oU, oV, ic, oW, oX, id, ie int32
	var ig, ih, oY, oZ, aI, o0, ii, ij, ik, il, o1, o2, o3, im, in, io int32
	var ip, iq, ir, is, it, be, iu, iv, o4, o5, o6, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, c6, iG, bf, bD, bE, bF, bG, bH, iH, bg, bh int32
	var bi, iI, aJ, aK, aL, aM, cl, aN, aO, iJ, iK, iL, cm, p, q, r int32
	var s, t, u, v, E, z, F, G, H, I, J, K, iM, iN, aa, ab int32
	var ac, ad, ae, af, ag, iO, iP, bI, bJ, bK, bL, bM, bN, L, N, O int32
	var P, Q, R, iQ, iR, bO, bP, bQ, bR, bS, ai, aj, ak, al, am, iS int32
	var iT, bT, bU, bV, bW, bX, bY, bZ, b0, iU, iV, b1, b2, b3, cn, co int32
	var cp, iW, iX, aX, aY, cq, iY, iZ, i0, c7, c8, i1, i2, o7, o8, o9 int32
	var c9, da, i3, i4, i5, i6, e, f, pa, i7, pb, pc, db, i8, cr, pd int32
	var i9, ja, pe, pf, pg, ph, pi, pj, jb, dc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, ll, ly, lO, lW, mz, mA, mQ, mY, nA, nB, nR, nZ, oB, oC, oS
	_ = o0
	jc = m.G0
	b = jc - 256
	m.G0 = b
	jd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[128])))
	if dd == 0 {
		goto aZ
	}
	if dd != l0 {
		goto a0
	}
	dc = 0
C:
	m.G0 = b + 256
	return dc
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < de {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = de + 1
a1:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[128]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[129]))) = b4
	cs = 0
	if b4 != 0 {
		goto a2
	}
	e = cs
	f = 1
a:
	pa = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[128])))
	if i7 == 0 {
		goto a3
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[129])))
	if e^1|base.B2i32(pc == 0) != 0 {
		cr = i7
		goto a4
	}
	db = m.G1
	Fn3327(m, db+4594, f, db+838)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[128])))
	if i8 == 0 {
		goto h
	}
	cr = i8
a4:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[128]))) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto h
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ja
	if ja != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
h:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[128])))
	if pj != 0 {
		goto a5
	}
	jb = -1
a6:
	dc = jb
	goto C
a0:
	je = m.G1
	jf = m.G6
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	m.Env.PyErr_SetString(m, jg, je+87010)
	a = m.M
	dc = -1
	goto C
a2:
	dg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dg + 1
a7:
	dh = m.G1
	di = m.Env.PyImport_AddModuleRef(m, dh+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[130]))) = di
	if di == 0 {
		e = cs
		f = 1
		goto a
	}
	dj = m.G1
	dk = m.Env.PyImport_AddModuleRef(m, dj+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[131]))) = dk
	if dk == 0 {
		e = cs
		f = 1
		goto a
	}
	dl = 0
	ct = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[128])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[130])))
	jj = m.Env.PyObject_SetAttrString(m, jh, ct+76223, ji)
	a = m.M
	if !(dl <= jj) {
		e = dl
		f = 1
		goto a
	}
	jk = m.G7
	cu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if cu&-65536 == 51314688 {
		goto a8
	}
	dm = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cu)>>(uint(dm)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cv + 4599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv + 49329
	dn = b + 48
	jl = m.Env.PyOS_snprintf(m, dn, int32(200), cv+66380, b+dm)
	a = m.M
	do = 1
	cw = 0
	jm = m.Env.PyErr_WarnEx(m, cw, dn, do)
	a = m.M
	if jm < cw {
		e = cw
		f = do
		goto a
	}
a8:
	dp = 0
	jn = m.G1
	dq = m.Env.PyTuple_New(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[132]))) = dq
	if dq == 0 {
		e = dp
		f = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyBytes_FromStringAndSize(m, ds+95378, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[133]))) = dt
	if dt == 0 {
		e = dr
		f = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyUnicode_FromStringAndSize(m, dv+95378, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[134]))) = dw
	if dw == 0 {
		e = du
		f = 1
		goto a
	}
	cx = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, cx, int32(6421))
	a = m.M
	if ah == cx {
		e = cx
		f = 1
		goto a
	}
	bj = ah + 16
	dx = 0
	dy = dx
	cy = dx
a9:
	jo = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo+195232+cy))))
	aZ = dy
	b5 = jp | 65280
	aP = cy + 1
ba:
	if b5&1 == 0 {
		goto bb
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+195232+aP))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aZ))) = uint8(jr)
	dz = 1
	b7 = aZ + dz
	b8 = aP + dz
bc:
	if 6421 <= uint32(b7) {
		goto bd
	}
	if b5&512 == 0 {
		dy = b7
		cy = b8
		goto a9
	}
	aZ = b7
	b5 = int32(uint32(b5) >> 1)
	aP = b8
	goto ba
bd:
	if b8 != 2202 {
		goto be
	}
	cD = 0
	b9 = cD
	cE = cD
	cF = cD
bf:
	jv = m.G1
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+194816+b9))))
	dD = jw & 1023
	dE = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bj+cE, dD, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	if ca == dE {
		cb = ca
		goto D
	}
	if uint32(cF) < 21 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = jx
D:
	if cb != 0 {
		goto bg
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	e = 0
	f = 1
	goto a
bb:
	dA = aP + 2
	js = m.G1
	dB = js + 195232 + aP
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	cz = dC & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dB+1))))
	if dC <= -1 {
		goto bh
	}
	cA = dA
	b6 = bk
	cB = cz
E:
	cC = b6 + 3
	if cC == 0 {
		goto bi
	}
	base.MemoryCopy(m, bj+aZ, bj+(aZ-(cB+b6))+-3, cC)
bi:
	b7 = cC + aZ
	b8 = cA
	goto bc
bh:
	if !(base.I32_extend8_s(bk) < 0) {
		cA = dA
		b6 = bk & 31
		cB = bk<<2&384 + cz
		goto E
	}
	jt = m.G1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt+195232+aP+2))))
	cA = aP + 3
	b6 = ju
	cB = bk<<7&16256 + cz
	goto E
F:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = i5
	f = i6
	goto a
be:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+64509)
	a = m.M
	c9 = 1
	da = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i3 {
		e = da
		f = c9
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i4
	if i4 != 0 {
		e = da
		f = c9
		goto a
	}
	i5 = da
	i6 = c9
	goto F
bj:
	jz = m.G1
	a0 = bj + dH
	dJ = m.Env.PyBytes_FromStringAndSize(m, a0, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[135]))) = dJ
	if dJ == 0 {
		goto k
	}
	jA = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, a0+63, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[136]))) = dK
	if dK == 0 {
		goto k
	}
	jB = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, a0+127, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[137]))) = dL
	if dL == 0 {
		goto k
	}
	jC = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, a0+193, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[138]))) = dM
	if dM == 0 {
		goto k
	}
	jD = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, a0+234, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[139]))) = dN
	if dN == 0 {
		goto k
	}
	jE = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, a0+266, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[140]))) = dO
	if dO == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto G
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	cG = 156
bk:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF+841748+cG)))
	jH = m.Env.PyObject_Hash(m, jG)
	a = m.M
	if jH == -1 {
		goto t
	}
	dR = cG + 4
	if dR != 592 {
		cG = dR
		goto bk
	}
	jI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	dS = 1
	bl = m.Env.PyTuple_Pack(m, dS, b)
	a = m.M
	if bl == 0 {
		goto bl
	}
	dT = m.G1
	dU = Fn3310(m, 0, dT+683008, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[141]))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		dX = dU
		goto bm
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dW
	if dW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bn:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[141])))
	dX = jK
bm:
	if dX != 0 {
		goto H
	}
bl:
	jL = m.Env.PyErr_Occurred(m)
	a = m.M
	if jL == 0 {
		goto H
	}
	e = dS
	f = 1
	goto a
bg:
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(jy+841748+b9+156))) = cb
	dH = cE + dD
	dI = cF + 1
	if dI != 103 {
		b9 = b9 + 4
		cE = dH
		cF = dI
		goto bf
	}
	goto bj
k:
	c7 = 1
	c8 = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i1 {
		e = c8
		f = c7
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i2
	if i2 == 0 {
		i5 = c8
		i6 = c7
		goto F
	}
	e = c8
	f = c7
	goto a
H:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto e
	}
	cH = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[141])))
	dY = 0
	dZ = Fn3310(m, jN, cH+683096, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142]))) = dZ
	if dZ == dY {
		goto bo
	}
	d0 = m.G1
	d1 = 0
	d2 = Fn3310(m, d1, d0+683116, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[143]))) = d2
	if d2 != 0 {
		goto bp
	}
bo:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		goto e
	}
bp:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[144])))
	if jQ == 0 {
		goto bq
	}
	cI = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[128])))
	jS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[145])))
	jT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[146])))
	jU = m.Env.PyObject_SetAttr(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		goto e
	}
bq:
	cJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cJ == 0 {
		goto e
	}
	jV = m.G1
	jW = m.Env.PyDict_GetItemString(m, cJ, jV+4599)
	a = m.M
	if jW != 0 {
		goto br
	}
	d3 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[128])))
	jY = m.Env.PyDict_SetItemString(m, cJ, d3+4599, jX)
	a = m.M
	if jY < 0 {
		goto e
	}
br:
	jZ = Fn3311(m)
	a = m.M
	if jZ < 0 {
		goto e
	}
	j0 = Fn3312(m)
	a = m.M
	if j0 < 0 {
		goto e
	}
	j1 = Fn3313(m)
	a = m.M
	if j1 < 0 {
		goto e
	}
	j2 = Fn3314(m)
	a = m.M
	if j2 < 0 {
		goto e
	}
	j3 = Fn3315(m)
	a = m.M
	if j3 < 0 {
		goto e
	}
	j4 = Fn3316(m)
	a = m.M
	if j4 < 0 {
		goto e
	}
	j5 = Fn3317(m)
	a = m.M
	if j5 < 0 {
		goto e
	}
	d4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	d5 = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[148])))
	aQ = Fn3318(m, j7, b+48, d5)
	a = m.M
	if aQ != 0 {
		goto bs
	}
	e = d5
	f = 1
	goto a
e:
	i0 = 1
	e = i0
	f = i0
	goto a
bs:
	d6 = 1
	j8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[147])))
	a1 = Fn3319(m, aQ, d7)
	a = m.M
	if a1 == 0 {
		aN = aQ
		aO = d6
		goto i
	}
	d8 = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[129])))
	kb = m.Env.PyDict_SetItem(m, ka, d7, a1)
	a = m.M
	if kb < d8 {
		aJ = aQ
		aK = d6
		aL = d8
		aM = a1
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		goto I
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	ed = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	cK = 1
	kd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[150])))
	aR = Fn3318(m, kd, b+48, cK)
	a = m.M
	if aR != 0 {
		goto bt
	}
	e = cK
	f = 3
	goto a
n:
	cq = 1
	if aY == 0 {
		e = cq
		f = aX
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		e = cq
		f = aX
		goto a
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		e = cq
		f = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = cq
	f = aX
	goto a
K:
	iW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iW {
		aX = cn
		aY = co
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iX
	if iX != 0 {
		aX = cn
		aY = co
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aX = cn
	aY = co
	goto n
o:
	if b3 == 0 {
		aX = b1
		aY = b2
		goto n
	}
	cn = b1
	co = b2
	cp = b3
	goto K
u:
	iU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iU {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iV
	if iV != 0 {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b1 = bX
	b2 = bY
	b3 = bZ
	goto o
p:
	if bW == 0 {
		b1 = bT
		b2 = bU
		b3 = bV
		goto o
	}
	bX = bT
	bY = bU
	bZ = bV
	b0 = bW
	goto u
g:
	iS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iS {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iT
	if iT != 0 {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bT = ai
	bU = aj
	bV = ak
	bW = am
	goto p
q:
	if bR == 0 {
		bT = bO
		bU = bP
		bV = bQ
		bW = bS
		goto p
	}
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto g
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iQ {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iR
	if iR != 0 {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	goto q
r:
	if bI == 0 {
		bO = bJ
		bP = bK
		bQ = bL
		bR = bM
		bS = bN
		goto q
	}
	L = bI
	N = bJ
	O = bK
	P = bL
	Q = bM
	R = bN
	goto d
f:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = af
	bN = ag
	goto r
c:
	iM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if I == 0 {
		bI = E
		bJ = F
		bK = G
		bL = H
		bM = J
		bN = K
		goto r
	}
	aa = E
	ab = F
	ac = G
	ad = H
	ae = I
	af = J
	ag = K
	goto f
b:
	E = p
	z = q
	F = r
	G = s
	H = t
	I = 0
	J = u
	K = v
	goto c
M:
	cm = 0
	p = cm
	q = iJ
	r = iK
	s = iL
	t = cm
	u = cm
	v = cm
	goto b
i:
	iJ = aN
	iK = aO
	iL = 0
	goto M
j:
	cl = 0
	E = cl
	z = aJ
	F = aK
	G = aL
	H = cl
	I = aM
	J = cl
	K = cl
	goto c
bt:
	ee = 3
	ke = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[149])))
	a2 = Fn3319(m, aR, ef)
	a = m.M
	if a2 == 0 {
		aN = aR
		aO = ee
		goto i
	}
	eg = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[129])))
	kh = m.Env.PyDict_SetItem(m, kg, ef, a2)
	a = m.M
	if kh < eg {
		aJ = aR
		aK = ee
		aL = eg
		aM = a2
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eh {
		goto N
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ei
	if ei != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto O
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	cL = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[153])))
	av = Fn3318(m, kk, b+48, 2)
	a = m.M
	if av == 0 {
		e = cK
		f = 4
		goto a
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[152])))
	cc = 4
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[151])))
	a3 = Fn3319(m, av, en)
	a = m.M
	if a3 == 0 {
		aN = av
		aO = cc
		goto i
	}
	eo = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[129])))
	kn = m.Env.PyDict_SetItem(m, km, en, a3)
	a = m.M
	if kn < eo {
		aJ = av
		aK = cc
		aL = eo
		aM = a3
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ep {
		goto P
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eq
	if eq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn3319(m, av, em)
	a = m.M
	if a4 == 0 {
		aN = av
		aO = cc
		goto i
	}
	er = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[129])))
	kq = m.Env.PyDict_SetItem(m, kp, em, a4)
	a = m.M
	if kq < er {
		aJ = av
		aK = cc
		aL = er
		aM = a4
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto Q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = et
	if et != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	ew = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kr
	ex = 1
	ks = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[155])))
	aS = Fn3318(m, ks, b+48, ex)
	a = m.M
	if aS == 0 {
		e = ex
		f = 5
		goto a
	}
	ey = 5
	kt = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[154])))
	a5 = Fn3319(m, aS, ez)
	a = m.M
	if a5 == 0 {
		aN = aS
		aO = ey
		goto i
	}
	eA = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[129])))
	kw = m.Env.PyDict_SetItem(m, kv, ez, a5)
	a = m.M
	if kw < eA {
		aJ = aS
		aK = ey
		aL = eA
		aM = a5
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	eF = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	eG = 1
	ky = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[157])))
	aT = Fn3318(m, ky, b+48, eG)
	a = m.M
	if aT == 0 {
		e = eG
		f = 6
		goto a
	}
	eH = 6
	kz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[156])))
	a6 = Fn3319(m, aT, eI)
	a = m.M
	if a6 == 0 {
		aN = aT
		aO = eH
		goto i
	}
	eJ = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[129])))
	kC = m.Env.PyDict_SetItem(m, kB, eI, a6)
	a = m.M
	if kC < eJ {
		aJ = aT
		aK = eH
		aL = eJ
		aM = a6
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	eO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	eP = 1
	kE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[159])))
	aU = Fn3318(m, kE, b+48, eP)
	a = m.M
	if aU == 0 {
		e = eP
		f = 7
		goto a
	}
	eQ = 7
	kF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[158])))
	a7 = Fn3319(m, aU, eR)
	a = m.M
	if a7 == 0 {
		aN = aU
		aO = eQ
		goto i
	}
	eS = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[129])))
	kI = m.Env.PyDict_SetItem(m, kH, eR, a7)
	a = m.M
	if kI < eS {
		aJ = aU
		aK = eQ
		aL = eS
		aM = a7
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
X:
	eX = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	cM = 1
	kK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[161])))
	aV = Fn3318(m, kK, b+48, cM)
	a = m.M
	if aV == 0 {
		e = cM
		f = 8
		goto a
	}
	eY = 8
	kL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[160])))
	a8 = Fn3319(m, aV, eZ)
	a = m.M
	if a8 == 0 {
		aN = aV
		aO = eY
		goto i
	}
	e0 = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[129])))
	kO = m.Env.PyDict_SetItem(m, kN, eZ, a8)
	a = m.M
	if kO < e0 {
		aJ = aV
		aK = eY
		aL = e0
		aM = a8
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Z:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[154])))
	a9 = Fn3320(m, kQ)
	a = m.M
	if a9 == 0 {
		e = cM
		f = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	cN = 0
	e5 = 11
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == cN {
		iJ = a9
		iK = e5
		iL = cN
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e8 + 1
bu:
	A = Fn3321(m, S)
	a = m.M
	if A == 0 {
		cd = 0
		E = cd
		z = S
		F = e5
		G = cN
		H = cd
		I = S
		J = cd
		K = cd
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	W = Fn3322(m, A)
	a = m.M
	if W == 0 {
		ce = 0
		aa = A
		ab = 11
		ac = ce
		ad = ce
		ae = S
		af = ce
		ag = ce
		goto f
	}
	fb = 0
	ba = 11
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[162])))
	kR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[163])))
	k = Fn3323(m, W, A, fd, fd, kR, fb)
	a = m.M
	if k == 0 {
		cO = 0
		E = A
		z = W
		F = ba
		G = fb
		H = cO
		I = S
		J = cO
		K = cO
		goto c
	}
	if A == S {
		goto bv
	}
	fe = 0
	kS = m.G1
	kT = m.Env.PyDict_SetItemString(m, k, kS+76538, S)
	a = m.M
	if kT < fe {
		bg = ba
		bh = fe
		bi = S
		goto l
	}
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	fh = 0
	fi = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[164])))
	kV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[151])))
	kW = m.Env.PyDict_SetItem(m, aw, kU, kV)
	a = m.M
	if kW < fh {
		bg = ba
		bh = fh
		bi = aw
		goto l
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kY = m.G9
	kZ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[165])))
	if kX != kY {
		goto bw
	}
	k0 = m.Env.PyDict_SetItem(m, k, fj, aw)
	a = m.M
	fk = k0
bx:
	fl = 0
	if fk < fl {
		bg = ba
		bh = fl
		bi = aw
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		goto ae
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an != 0 {
		goto by
	}
	bD = A
	bE = W
	bF = 14
	bG = 0
	bH = k
s:
	iH = 0
	p = bD
	q = bE
	r = bF
	s = bG
	t = iH
	u = bH
	v = iH
	goto b
l:
	iI = 0
	E = A
	z = W
	F = bg
	G = bh
	H = iI
	I = bi
	J = k
	K = iI
	goto c
ad:
	bD = A
	bE = W
	bF = ba
	bG = 0
	bH = k
	goto s
bw:
	k1 = m.Env.PyObject_SetItem(m, k, fj, aw)
	a = m.M
	fk = k1
	goto bx
by:
	fo = 0
	fp = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[166])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[152])))
	k4 = m.Env.PyDict_SetItem(m, an, k2, k3)
	a = m.M
	if k4 < fo {
		bf = fo
		goto m
	}
	fq = 0
	fr = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[167])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[168])))
	k7 = m.Env.PyDict_SetItem(m, an, k5, k6)
	a = m.M
	if k7 < fq {
		bf = fq
		goto m
	}
	fs = 0
	ft = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[169])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[170])))
	la = m.Env.PyDict_SetItem(m, an, k8, k9)
	a = m.M
	if la < fs {
		bf = fs
		goto m
	}
	fu = 0
	fv = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[171])))
	lc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[170])))
	ld = m.Env.PyDict_SetItem(m, an, lb, lc)
	a = m.M
	if ld < fu {
		bf = fu
		goto m
	}
	fw = 0
	fx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[172])))
	lf = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[173])))
	lg = m.Env.PyDict_SetItem(m, an, le, lf)
	a = m.M
	if lg < fw {
		bf = fw
		goto m
	}
	cP = 0
	bm = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[174])))
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[163])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[129])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[175])))
	ax = Fn3324(m, bm+682864, cP, lh, li, lj, lk)
	a = m.M
	if ax == cP {
		bf = cP
		goto m
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
	if bn == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	lm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ln = m.G9
	lo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[176])))
	if lm != ln {
		goto bz
	}
	lp = m.Env.PyDict_SetItem(m, k, fy, ax)
	a = m.M
	fz = lp
bA:
	fA = 0
	if fA <= fz {
		goto bB
	}
	p = A
	q = W
	r = 14
	s = fA
	t = 0
	u = k
	v = ax
	goto b
m:
	bg = 14
	bh = bf
	bi = an
	goto l
bz:
	lq = m.Env.PyObject_SetItem(m, k, fy, ax)
	a = m.M
	fz = lq
	goto bA
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto af
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		bD = A
		bE = W
		bF = 31
		bG = 0
		bH = k
		goto s
	}
	fD = 0
	fE = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[177])))
	ls = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[156])))
	lt = m.Env.PyDict_SetItem(m, aF, lr, ls)
	a = m.M
	if lt < fD {
		iG = fD
		goto ag
	}
	cQ = 0
	bo = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[178])))
	lv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[163])))
	lw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[129])))
	lx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[179])))
	ay = Fn3324(m, bo+682880, cQ, lu, lv, lw, lx)
	a = m.M
	if ay == cQ {
		iG = cQ
		goto ag
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
	if bp == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	lz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lA = m.G9
	lB = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[180])))
	if lz != lA {
		goto bC
	}
	lC = m.Env.PyDict_SetItem(m, k, fF, ay)
	a = m.M
	fG = lC
bD:
	fH = 0
	if fH <= fG {
		goto bE
	}
	bg = 31
	bh = fH
	bi = ay
	goto l
ag:
	p = A
	q = W
	r = 31
	s = iG
	t = 0
	u = k
	v = aF
	goto b
bC:
	lD = m.Env.PyObject_SetItem(m, k, fF, ay)
	a = m.M
	fG = lD
	goto bD
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto ah
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fJ
	if fJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bD = A
		bE = W
		bF = 47
		bG = 0
		bH = k
		goto s
	}
	fK = 0
	fL = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[181])))
	lF = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[170])))
	lG = m.Env.PyDict_SetItem(m, az, lE, lF)
	a = m.M
	if lG < fK {
		c6 = fK
		goto x
	}
	fM = 0
	fN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[177])))
	lI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[170])))
	lJ = m.Env.PyDict_SetItem(m, az, lH, lI)
	a = m.M
	if lJ < fM {
		c6 = fM
		goto x
	}
	cR = 0
	bq = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[182])))
	lL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[163])))
	lM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[129])))
	lN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[183])))
	aA = Fn3324(m, bq+682896, cR, lK, lL, lM, lN)
	a = m.M
	if aA == cR {
		c6 = cR
		goto x
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
	if br == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	lP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lQ = m.G9
	lR = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[184])))
	if lP != lQ {
		goto bF
	}
	lS = m.Env.PyDict_SetItem(m, k, fO, aA)
	a = m.M
	fP = lS
bG:
	fQ = 0
	if fQ <= fP {
		goto bH
	}
	p = A
	q = W
	r = 47
	s = fQ
	t = 0
	u = k
	v = aA
	goto b
x:
	bg = 47
	bh = c6
	bi = az
	goto l
bF:
	lT = m.Env.PyObject_SetItem(m, k, fO, aA)
	a = m.M
	fP = lT
	goto bG
bH:
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[162])))
	aW = Fn3325(m, W, lV, A, k)
	a = m.M
	if aW == 0 {
		goto ad
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fT = 0
	fU = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[129])))
	lY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[162])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aW)
	a = m.M
	if lZ < fT {
		iA = A
		iB = W
		iC = ba
		iD = fT
		iE = k
		iF = aW
		goto aj
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fZ {
		goto am
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f0
	if f0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto an
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[162])))
	bb = Fn3320(m, l2)
	a = m.M
	if bb != 0 {
		goto bI
	}
	e = 1
	f = 55
	goto a
aj:
	p = iA
	q = iB
	r = iC
	s = iD
	t = 0
	u = iE
	v = iF
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		cf = 0
		L = bb
		N = 55
		O = cf
		P = cf
		Q = cf
		R = cf
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f5 + 1
bJ:
	cg = 55
	j = Fn3321(m, T)
	a = m.M
	if j == 0 {
		ch = 0
		p = T
		q = T
		r = cg
		s = ch
		t = ch
		u = ch
		v = ch
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	f8 = 0
	o = Fn3322(m, j)
	a = m.M
	if o == 0 {
		cS = 0
		p = cS
		q = T
		r = cg
		s = f8
		t = cS
		u = j
		v = cS
		goto b
	}
	cT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[185])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[163])))
	l4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[186])))
	g = Fn3323(m, o, j, f9, f9, l3, l4)
	a = m.M
	if g == 0 {
		bD = o
		bE = T
		bF = cg
		bG = f8
		bH = j
		goto s
	}
	if j == T {
		goto bK
	}
	ga = 0
	l5 = m.G1
	l6 = m.Env.PyDict_SetItemString(m, g, l5+76538, T)
	a = m.M
	if l6 < ga {
		iA = o
		iB = T
		iC = cg
		iD = ga
		iE = j
		iF = g
		goto aj
	}
bK:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto aq
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	gd = 0
	y = m.Env.PyList_New(m, gd)
	a = m.M
	if y == 0 {
		L = o
		N = 55
		O = gd
		P = 0
		Q = j
		R = g
		goto d
	}
	ao = 87
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		iy = ao
		goto ar
	}
	ge = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[171])))
	l9 = m.G5
	ma = m.Env.PyDict_SetItem(m, B, l8, l9)
	a = m.M
	if ge <= ma {
		goto bL
	}
	E = o
	z = y
	F = ao
	G = ge
	H = 0
	I = B
	J = j
	K = g
	goto c
ar:
	iz = 0
	p = o
	q = y
	r = iy
	s = iz
	t = iz
	u = j
	v = g
	goto b
bL:
	gf = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[169])))
	md = m.G5
	me = m.Env.PyDict_SetItem(m, B, mc, md)
	a = m.M
	if !(gf <= me) {
		E = o
		z = y
		F = ao
		G = gf
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	cU = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[172])))
	mh = m.G12
	mi = m.Env.PyDict_SetItem(m, B, mg, mh)
	a = m.M
	if !(cU <= mi) {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	gg = 0
	gh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[167])))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[187])))
	ml = m.Env.PyDict_SetItem(m, X, mj, mk)
	a = m.M
	if ml < gg {
		E = o
		z = y
		F = ao
		G = gg
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gi = 0
	gj = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[171])))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[188])))
	mo = m.Env.PyDict_SetItem(m, X, mm, mn)
	a = m.M
	if mo < gi {
		E = o
		z = y
		F = ao
		G = gi
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gk = 0
	gl = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[169])))
	mq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[189])))
	mr = m.Env.PyDict_SetItem(m, X, mp, mq)
	a = m.M
	if mr < gk {
		E = o
		z = y
		F = ao
		G = gk
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gm = 0
	gn = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[172])))
	mt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[190])))
	mu = m.Env.PyDict_SetItem(m, X, ms, mt)
	a = m.M
	if mu < gm {
		E = o
		z = y
		F = ao
		G = gm
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	cV = 0
	bs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[191])))
	mw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[163])))
	mx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[129])))
	my = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[192])))
	ap = Fn3324(m, bs+682912, cV, mv, mw, mx, my)
	a = m.M
	if ap == cV {
		E = o
		z = y
		F = ao
		G = cV
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	mA = m.Env.PyList_Append(m, y, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = B
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = X
	gq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gq + 1
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mC = m.G9
	mD = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[176])))
	if mB != mC {
		goto bO
	}
	mE = m.Env.PyDict_SetItem(m, g, gv, ap)
	a = m.M
	gw = mE
bP:
	gx = 0
	if gx <= gw {
		goto bQ
	}
	p = o
	q = y
	r = ao
	s = ap
	t = gx
	u = j
	v = g
	goto b
bO:
	mF = m.Env.PyObject_SetItem(m, g, gv, ap)
	a = m.M
	gw = mF
	goto bP
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gy {
		goto au
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gz
	if gz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bt = 142
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		iy = bt
		goto ar
	}
	gA = 0
	gB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[193])))
	mH = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[158])))
	mI = m.Env.PyDict_SetItem(m, aq, mG, mH)
	a = m.M
	if mI < gA {
		p = o
		q = y
		r = bt
		s = aq
		t = gA
		u = j
		v = g
		goto b
	}
	cW = 0
	gC = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[177])))
	mK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[170])))
	mL = m.Env.PyDict_SetItem(m, aq, mJ, mK)
	a = m.M
	if mL < cW {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	bu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[194])))
	mN = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[163])))
	mO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	mP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[195])))
	aB = Fn3324(m, bu+682928, 8, mM, mN, mO, mP)
	a = m.M
	if aB == 0 {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	if bv == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[196])))
	if mR != mS {
		goto bR
	}
	mU = m.Env.PyDict_SetItem(m, g, gD, aB)
	a = m.M
	gE = mU
bS:
	gF = 0
	if gF <= gE {
		goto bT
	}
	p = o
	q = y
	r = bt
	s = gF
	t = aB
	u = j
	v = g
	goto b
bR:
	mV = m.Env.PyObject_SetItem(m, g, gD, aB)
	a = m.M
	gE = mV
	goto bS
bT:
	gG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[185])))
	aG = Fn3325(m, o, mX, j, g)
	a = m.M
	if aG == 0 {
		gI = 0
		p = o
		q = y
		r = 55
		s = gI
		t = gI
		u = j
		v = g
		goto b
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn3326(m, y, aG)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gJ {
		goto aw
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gK
	if gK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gL = 0
	gM = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[129])))
	m0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[185])))
	m1 = m.Env.PyDict_SetItem(m, mZ, m0, aG)
	a = m.M
	if !(gL <= m1) {
		L = o
		N = 55
		O = gL
		P = aG
		Q = j
		R = g
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		goto ay
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto az
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto aA
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	if gU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[162])))
	bc = Fn3320(m, m3)
	a = m.M
	if bc == 0 {
		e = 1
		f = 147
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		cX = 0
		ai = 147
		aj = cX
		ak = cX
		al = bc
		am = cX
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gV {
		goto aB
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gW
	if gW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gX + 1
bU:
	ci = 147
	h = Fn3321(m, U)
	a = m.M
	if h == 0 {
		cY = 0
		L = U
		N = ci
		O = cY
		P = cY
		Q = U
		R = cY
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	l = Fn3322(m, h)
	a = m.M
	if l == 0 {
		cZ = 0
		L = U
		N = ci
		O = cZ
		P = cZ
		Q = cZ
		R = h
		goto d
	}
	c0 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[197])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[163])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[198])))
	c = Fn3323(m, l, h, g0, g0, m4, m5)
	a = m.M
	if c == 0 {
		g1 = 0
		L = U
		N = ci
		O = g1
		P = g1
		Q = l
		R = h
		goto d
	}
	if h == U {
		goto bV
	}
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, c, m6+76538, U)
	a = m.M
	if !(0 <= m7) {
		L = U
		N = ci
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
bV:
	g2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	g4 = 0
	w = m.Env.PyList_New(m, g4)
	a = m.M
	if w == 0 {
		ai = 147
		aj = g4
		ak = c
		al = l
		am = h
		goto g
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		L = w
		N = 179
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	g5 = 0
	aC = 179
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[171])))
	na = m.G5
	nb = m.Env.PyDict_SetItem(m, C, m9, na)
	a = m.M
	if nb < g5 {
		p = w
		q = C
		r = aC
		s = g5
		t = c
		u = l
		v = h
		goto b
	}
	g6 = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[169])))
	ne = m.G5
	nf = m.Env.PyDict_SetItem(m, C, nd, ne)
	a = m.M
	if nf < g6 {
		p = w
		q = C
		r = aC
		s = g6
		t = c
		u = l
		v = h
		goto b
	}
	c1 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[172])))
	ni = m.G12
	nj = m.Env.PyDict_SetItem(m, C, nh, ni)
	a = m.M
	if nj < c1 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	g7 = 0
	g8 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[167])))
	nl = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[199])))
	nm = m.Env.PyDict_SetItem(m, Y, nk, nl)
	a = m.M
	if !(g7 <= nm) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g7
		J = l
		K = h
		goto c
	}
	g9 = 0
	ha = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[171])))
	no = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[188])))
	np = m.Env.PyDict_SetItem(m, Y, nn, no)
	a = m.M
	if !(g9 <= np) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g9
		J = l
		K = h
		goto c
	}
	hb = 0
	hc = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[169])))
	nr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[189])))
	ns = m.Env.PyDict_SetItem(m, Y, nq, nr)
	a = m.M
	if !(hb <= ns) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hb
		J = l
		K = h
		goto c
	}
	hd = 0
	he = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[172])))
	nu = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[200])))
	nv = m.Env.PyDict_SetItem(m, Y, nt, nu)
	a = m.M
	if !(hd <= nv) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hd
		J = l
		K = h
		goto c
	}
	bw = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[201])))
	nx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
	ny = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[129])))
	nz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[202])))
	ar = Fn3324(m, bw+682944, 0, nw, nx, ny, nz)
	a = m.M
	if ar == 0 {
		p = w
		q = C
		r = aC
		s = Y
		t = c
		u = l
		v = h
		goto b
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nB = m.Env.PyList_Append(m, w, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = C
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hf + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hg + 1
bX:
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nD = m.G9
	nE = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[176])))
	if nC != nD {
		goto bY
	}
	nF = m.Env.PyDict_SetItem(m, c, hl, ar)
	a = m.M
	hm = nF
bZ:
	hn = 0
	if hn <= hm {
		goto b0
	}
	aa = w
	ab = 179
	ac = hn
	ad = c
	ae = ar
	af = l
	ag = h
	goto f
bY:
	nG = m.Env.PyObject_SetItem(m, c, hl, ar)
	a = m.M
	hm = nG
	goto bZ
b0:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto aG
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		L = w
		N = 230
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	hq = 0
	c2 = 230
	hr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[193])))
	nI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[158])))
	nJ = m.Env.PyDict_SetItem(m, as, nH, nI)
	a = m.M
	if nJ < hq {
		aa = w
		ab = c2
		ac = hq
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	hs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[177])))
	nL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[170])))
	nM = m.Env.PyDict_SetItem(m, as, nK, nL)
	a = m.M
	if !(0 <= nM) {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	bx = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[203])))
	nO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[163])))
	nP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[129])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[204])))
	aD = Fn3324(m, bx+682960, 8, nN, nO, nP, nQ)
	a = m.M
	if aD == 0 {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = as
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nT = m.G9
	nU = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[196])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, c, ht, aD)
	a = m.M
	hu = nV
b2:
	if 0 <= hu {
		goto b3
	}
	L = w
	N = 230
	O = aD
	P = c
	Q = l
	R = h
	goto d
b1:
	nW = m.Env.PyObject_SetItem(m, c, ht, aD)
	a = m.M
	hu = nW
	goto b2
b3:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[197])))
	aH = Fn3325(m, l, nY, h, c)
	a = m.M
	if aH == 0 {
		L = w
		N = 147
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn3326(m, w, aH)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	hz = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[129])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[197])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, aH)
	a = m.M
	if !(0 <= n2) {
		ai = 147
		aj = aH
		ak = c
		al = l
		am = h
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hE {
		goto aL
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hF
	if hF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	hG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hG {
		goto aM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hH
	if hH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[162])))
	bd = Fn3320(m, n4)
	a = m.M
	if bd == 0 {
		e = 1
		f = 235
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hI = 0
		bX = 235
		bY = hI
		bZ = hI
		b0 = bd
		goto u
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
b4:
	cj = 235
	i = Fn3321(m, V)
	a = m.M
	if i == 0 {
		hM = 0
		ai = cj
		aj = hM
		ak = hM
		al = V
		am = V
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	n = Fn3322(m, i)
	a = m.M
	if n == 0 {
		hP = 0
		ai = cj
		aj = hP
		ak = i
		al = V
		am = hP
		goto g
	}
	c3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[205])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[163])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[206])))
	d = Fn3323(m, n, i, hQ, hQ, n5, n6)
	a = m.M
	if d == 0 {
		ai = cj
		aj = 0
		ak = i
		al = V
		am = n
		goto g
	}
	if i == V {
		goto b5
	}
	n7 = m.G1
	n8 = m.Env.PyDict_SetItemString(m, d, n7+76538, V)
	a = m.M
	if n8 < 0 {
		ai = cj
		aj = d
		ak = i
		al = V
		am = n
		goto g
	}
b5:
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	if x == 0 {
		bX = 235
		bY = d
		bZ = i
		b0 = n
		goto u
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ai = 267
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	ck = 267
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[171])))
	ob = m.G5
	oc = m.Env.PyDict_SetItem(m, D, oa, ob)
	a = m.M
	if oc < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[169])))
	of = m.G5
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if og < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[172])))
	oj = m.G12
	ok = m.Env.PyDict_SetItem(m, D, oi, oj)
	a = m.M
	if ok < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	bz = 267
	hT = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[167])))
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[207])))
	on = m.Env.PyDict_SetItem(m, Z, ol, om)
	a = m.M
	if on < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hU = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[171])))
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[188])))
	oq = m.Env.PyDict_SetItem(m, Z, oo, op)
	a = m.M
	if oq < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hV = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[169])))
	os = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[189])))
	ot = m.Env.PyDict_SetItem(m, Z, or, os)
	a = m.M
	if ot < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hW = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[172])))
	ov = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[208])))
	ow = m.Env.PyDict_SetItem(m, Z, ou, ov)
	a = m.M
	if ow < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	bA = m.G1
	hX = 0
	ox = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[209])))
	oy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[163])))
	oz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[129])))
	oA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[210])))
	at = Fn3324(m, bA+682976, hX, ox, oy, oz, oA)
	a = m.M
	if at == hX {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	oC = m.Env.PyList_Append(m, x, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = D
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hY + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Z
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hZ + 1
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h0 {
		goto aQ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h1
	if h1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto aR
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h3
	if h3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	oD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oE = m.G9
	oF = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[176])))
	if oD != oE {
		goto b8
	}
	oG = m.Env.PyDict_SetItem(m, d, h4, at)
	a = m.M
	h5 = oG
b9:
	h6 = 0
	if h6 <= h5 {
		goto ca
	}
	p = h6
	q = at
	r = 267
	s = d
	t = i
	u = x
	v = n
	goto b
b8:
	oH = m.Env.PyObject_SetItem(m, d, h4, at)
	a = m.M
	h5 = oH
	goto b9
ca:
	h7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		ai = 318
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	h9 = 0
	c4 = 318
	ia = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[193])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[158])))
	oK = m.Env.PyDict_SetItem(m, au, oI, oJ)
	a = m.M
	if oK < h9 {
		p = h9
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	c5 = 0
	ib = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[177])))
	oM = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[170])))
	oN = m.Env.PyDict_SetItem(m, au, oL, oM)
	a = m.M
	if oN < c5 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	bB = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[211])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[163])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[129])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[212])))
	aE = Fn3324(m, bB+682992, 8, oO, oP, oQ, oR)
	a = m.M
	if aE == 0 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
	if bC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	oT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oU = m.G9
	oV = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[196])))
	if oT != oU {
		goto cb
	}
	oW = m.Env.PyDict_SetItem(m, d, ic, aE)
	a = m.M
	id = oW
cc:
	ie = 0
	if ie <= id {
		goto cd
	}
	aa = ie
	ab = 318
	ac = d
	ad = i
	ae = aE
	af = x
	ag = n
	goto f
cb:
	oX = m.Env.PyObject_SetItem(m, d, ic, aE)
	a = m.M
	id = oX
	goto cc
cd:
	ig = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ig {
		goto aT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ih
	if ih != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[205])))
	aI = Fn3325(m, n, oZ, i, d)
	a = m.M
	if aI == 0 {
		ai = 235
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Fn3326(m, x, aI)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	ik = 0
	il = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[129])))
	o2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[205])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aI)
	a = m.M
	if !(ik <= o3) {
		aa = ik
		ab = 235
		ac = d
		ad = i
		ae = aI
		af = 0
		ag = n
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < is {
		goto aY
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto e
	}
	iu = 0
	iv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[129])))
	o5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[213])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, be)
	a = m.M
	if !(iu <= o6) {
		cn = 1
		co = iu
		cp = be
		goto K
	}
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto h
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
a3:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto h
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+4594)
	a = m.M
	goto h
a5:
	jb = 0
	goto a6
}
func Fn5402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var m0, b, fq, m1, dQ, dR, fr, dS, fs, dT, m2, m3, ft, m4, fu, m5 int32
	var fv, dU, m6, cM, m7, m8, m9, cN, fw, fx, cO, fy, dV, dW, fz, na int32
	var fA, nb, fB, l, fC, cP, n, fD, nc, fE, fF, bh, nd, aE, ne, fG int32
	var fH, fI, nf, ng, nh, cQ, fJ, fK, fL, fM, ni, fN, fO, fP, fQ, fR int32
	var ad, g, fS, nj, dX, fT, nk, nl, aF, nm, fU, nn, fV, no, np, aG int32
	var fW, dY, cR, nq, nr, u, fX, fY, fZ, f0, ns, nt, f1, f2, f3, cS int32
	var nu, f4, nv, cT, dZ, cU, cV, f5, q, cW, bi, cX, f, d0, ae, d1 int32
	var af, d2, nw, nx, f6, ny, d3, f7, d4, f8, d5, f9, d6, ga, gb, nz int32
	var nA, nB, gc, gd, nC, d7, ge, nD, nE, gf, gg, gh, cY, gi, gj, gk int32
	var gl, gm, gn, nF, nG, aH, d8, gp, gq, gr, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, gs, gt, nP, aI, bj, X, gu, gv, ag, gw, nQ, nR, gx, gy int32
	var gz, nS, gA, nT, gB, nU, nV, ah, bk, aJ, gC, gD, gE, i, nW, d9 int32
	var nX, gF, gG, nY, gH, gI, nZ, n0, n1, gJ, n2, gK, gL, n3, n4, gM int32
	var n5, n6, n7, gN, gO, n8, gP, n9, gQ, oa, gR, ob, oc, od, oe, of int32
	var og, oh, oi, oj, ok, ol, v, gS, gT, gU, gV, aK, k, j, gW, gX int32
	var om, on, oo, op, gY, gZ, g0, g1, ea, g2, e, g3, g4, oq, g5, or int32
	var g6, os, ot, Y, aL, g7, eb, ou, g8, ec, g9, bl, ov, w, ha, hb int32
	var hc, hd, ow, ox, oy, he, hf, hg, Z, oz, ed, cZ, hh, d, ee, c int32
	var c0, oA, hi, oB, hj, oC, oD, aa, ef, hk, eg, oE, hl, eh, hm, bm int32
	var oF, x, hn, ho, hp, hq, oG, oH, oI, hr, hs, ht, aM, oJ, ei, c1 int32
	var hu, h, hv, oK, oL, hw, hx, hy, c2, oM, hz, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, s, c3, ej, z, oX, oY, hA, oZ, ek, hB, el int32
	var hC, hD, em, en, hE, hF, o0, o1, o2, hG, hH, eo, hI, hJ, o3, hK int32
	var ep, hL, o4, eq, hM, c4, hN, hO, hP, o5, o6, o7, c5, hQ, hR, hS int32
	var hT, hU, hV, o8, o9, er, hW, hX, o, hY, hZ, es, P, h0, h1, pa int32
	var pb, ai, h2, h3, h4, h5, pc, et, pd, bn, h6, h7, pe, pf, pg, h8 int32
	var Q, ph, pi, eu, ev, h9, ia, ib, ic, aj, id, aN, ie, pj, ak, ig int32
	var al, ih, ii, ij, ik, il, im, in, io, ip, pk, ew, pl, ex, iq, ir int32
	var c6, is, it, iu, iv, iw, ix, r, iy, iz, R, iA, ey, iB, pm, pn int32
	var am, iC, iD, iE, iF, po, ez, pp, bo, iG, iH, pq, pr, ps, iI, S int32
	var pt, pu, eA, eB, iJ, iK, iL, iM, iN, iO, an, aO, pv, ao, iP, ap int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, pw, eC, px, eD, iZ, i0, c7 int32
	var i1, i2, i3, i4, i5, i6, t, i7, i8, i9, eE, T, ja, py, pz, aq int32
	var jb, jc, jd, je, pA, eF, pB, bp, jf, jg, pC, pD, pE, jh, U, pF int32
	var pG, eG, eH, ji, jj, jk, jl, aP, jm, jn, ar, pH, as, jo, at, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, pI, eI, pJ, eJ, jy, jz, c8, jA int32
	var jB, jC, jD, jE, jF, pK, eK, pL, bq, jG, jH, pM, pN, pO, jI, y int32
	var c9, jJ, jK, pP, au, pQ, aQ, jL, jM, aR, jN, jO, av, jP, jQ, jR int32
	var aw, jS, pR, aS, jT, jU, jV, jW, ax, jX, pS, ay, jY, jZ, j0, j1 int32
	var j2, j3, j4, az, da, db, dc, j5, pT, br, j6, j7, j8, j9, ka, kb int32
	var kc, kd, ke, kf, kg, kh, pU, pV, eL, eM, ki, kj, kk, kl, aT, km int32
	var bs, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, eN, eO int32
	var eP, eQ, kA, kB, kC, kD, kE, kF, kG, eR, eS, eT, eU, kH, kI, kJ int32
	var kK, aU, dd, kL, kM, aA, kN, kO, kP, kQ, pW, kR, pX, kS, pY, pZ int32
	var A, eV, bt, kT, de, kU, p0, kV, kW, aV, p1, p2, kX, kY, kZ, k0 int32
	var ab, k1, k2, p3, bu, p4, p5, p6, p7, p8, V, k3, k4, k5, k6, p9 int32
	var qa, k7, qb, qc, qd, bv, df, k8, k9, la, qe, qf, lb, B, lc, ld int32
	var le, lf, qg, qh, qi, qj, lg, lh, li, lj, lk, W, eW, ll, eX, lm int32
	var dg, qk, ql, aW, aX, aY, eY, ln, lo, lp, lq, lr, ls, eZ, e0, e1 int32
	var e2, lt, lu, lv, lw, lx, ly, e3, e4, e5, e6, e7, e8, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l4, e9, bw, bx, by, bz, dh, di int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, dj int32
	var aZ, a0, a1, a2, mk, p, ac, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, ml, mm, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, mn, mo, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, mp, mq, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, mr, ms, dB, dC, dD, dE, aB int32
	var dF, dG, dH, aC, dI, dJ, dK, dL, dM, mt, mu, mv, mw, C, D, E int32
	var F, G, H, I, J, K, L, N, O, mx, cA, cB, cC, aD, cD, dN int32
	var cE, cF, cG, cH, cI, cJ, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, dO, mS, mT, dP, mU, mV int32
	var cK, cL int32
	var qm, qn, qo, mW, mX, mY int64
	var qp, mZ, fp, qq float64
	_, _, _, _, _, _, _, _, _ = m9, nd, ne, nh, oj, oR, oW, p1, qf
	m0 = m.G0
	b = m0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fq = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m1
	qm = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == 0 {
		goto ai
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ < 0 {
		goto p
	}
	if dQ == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto bU
	default:
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 40559
	ne = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bW
	}
	fG = aE + 7248
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	if l2 < 1 {
		goto bY
	}
	fH = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	if l2 < 1 {
		goto b0
	}
	fI = aE + 24961
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fI
	nf = m.G10
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, aE+94797, b)
	a = m.M
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ == 0 {
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fJ {
		goto q
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fK
	if fK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	fL = m.G1
	Fn5134(m, fL+40549, 783, fL+2003)
	a = m.M
	cK = 0
	cL = b
h:
	m.G0 = cL + 128
	return cK
al:
	if cD == 0 {
		goto r
	}
	my = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < my {
		goto r
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mz
	if mz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
r:
	if cF == 0 {
		goto s
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mA {
		goto s
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mB
	if mB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if cJ == 0 {
		goto t
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mC {
		goto t
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mD
	if mD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
t:
	if cI == 0 {
		goto u
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mE {
		goto u
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mF
	if mF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
u:
	if cH == 0 {
		goto v
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mG {
		goto v
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mH
	if mH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	if cA == 0 {
		goto w
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mI {
		goto w
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mJ
	if mJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
w:
	if cG == 0 {
		goto x
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mK {
		goto x
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mL
	if mL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
x:
	if cB == 0 {
		goto y
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mM {
		goto y
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mN
	if mN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
y:
	if cE == 0 {
		goto z
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mO {
		goto z
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mP
	if mP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
z:
	mQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mQ {
		goto am
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mR
	if mR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
am:
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+104))
	if dO == 0 {
		goto A
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mS {
		goto A
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = mT
	if mT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
A:
	dP = *(*int32)(unsafe.Add(a, uint32(aD)+108))
	if dP == 0 {
		cK = cC
		cL = aD
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < mU {
		cK = cC
		cL = aD
		goto h
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mV
	if mV != 0 {
		cK = cC
		cL = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	cK = cC
	cL = aD
	goto h
a:
	mx = m.G1
	Fn5134(m, mx+40549, J, mx+2003)
	a = m.M
	cA = C
	cB = D
	cC = 0
	aD = E
	cD = F
	dN = G
	cE = H
	cF = I
	cG = K
	cH = L
	cI = N
	cJ = O
	goto al
an:
	fS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fS + 1
b2:
	nj = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[216])))
	fT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fT {
		aF = dX
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fT + 1
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[216])))
	aF = nl
b3:
	nm = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[217])))
	nn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if fV == 0 {
		goto b4
	}
	no = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, n, fU)
	a = m.M
	aG = no
b5:
	fW = 0
	if aG != 0 {
		goto b6
	}
	dY = 0
	aZ = aF
	a0 = dY
	a1 = dY
	a2 = dY
i:
	mk = 800
	p = 0
	if aZ == p {
		fa = a0
		fb = a1
		fc = a2
		fd = l
		fe = p
		ff = mk
		fg = p
		fh = fW
		fi = p
		fj = p
		fk = p
		fl = p
		fm = p
		fn = p
		goto b7
	}
	ac = aZ
	a3 = a0
	a4 = a1
	a5 = a2
	a6 = p
	a7 = l
	a8 = p
	a9 = mk
	ba = p
	bb = p
	bc = fW
	bd = p
	be = p
	bf = p
	bg = p
c:
	ml = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ml {
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mm
	if mm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	fa = a3
	fb = a4
	fc = a5
	fd = a7
	fe = bd
	ff = a9
	fg = bg
	fh = bc
	fi = a6
	fj = be
	fk = bb
	fl = ba
	fm = a8
	fn = bf
b7:
	fo = 0
	if fb == fo {
		bA = fa
		bB = b
		bC = fc
		bD = g
		bE = fd
		bF = fe
		bG = ff
		bH = fg
		bI = fh
		bJ = fi
		bK = fj
		bL = fk
		bM = fl
		bN = fm
		bO = fo
		bP = fn
		goto B
	}
	dk = fa
	dl = fb
	dm = b
	dn = fc
	do = g
	dp = fd
	dq = fe
	dr = ff
	ds = fg
	dt = fh
	du = fi
	dv = fj
	dw = fk
	dx = fl
	dy = fm
	dz = fo
	dA = fn
b8:
	mn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mn {
		bA = dk
		bB = dm
		bC = dn
		bD = do
		bE = dp
		bF = dq
		bG = dr
		bH = ds
		bI = dt
		bJ = du
		bK = dv
		bL = dw
		bM = dx
		bN = dy
		bO = dz
		bP = dA
		goto B
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mo
	if mo != 0 {
		bA = dk
		bB = dm
		bC = dn
		bD = do
		bE = dp
		bF = dq
		bG = dr
		bH = ds
		bI = dt
		bJ = du
		bK = dv
		bL = dw
		bM = dx
		bN = dy
		bO = dz
		bP = dA
		goto B
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	bA = dk
	bB = dm
	bC = dn
	bD = do
	bE = dp
	bF = dq
	bG = dr
	bH = ds
	bI = dt
	bJ = du
	bK = dv
	bL = dw
	bM = dx
	bN = dy
	bO = dz
	bP = dA
B:
	if bJ == 0 {
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		ca = bE
		cb = bF
		cc = bG
		cd = bH
		ce = bI
		cf = bK
		cg = bL
		ch = bM
		ci = bN
		cj = bO
		ck = bP
		goto C
	}
	bQ = bA
	bR = bB
	bS = bC
	bT = bD
	bU = bE
	bV = bF
	bW = bG
	bX = bH
	bY = bI
	bZ = bJ
	b0 = bK
	b1 = bL
	b2 = bM
	b3 = bN
	b4 = bO
	b5 = bP
ap:
	mp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mp {
		b6 = bQ
		b7 = bR
		b8 = bS
		b9 = bT
		ca = bU
		cb = bV
		cc = bW
		cd = bX
		ce = bY
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		goto C
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mq
	if mq != 0 {
		b6 = bQ
		b7 = bR
		b8 = bS
		b9 = bT
		ca = bU
		cb = bV
		cc = bW
		cd = bX
		ce = bY
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		goto C
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	b6 = bQ
	b7 = bR
	b8 = bS
	b9 = bT
	ca = bU
	cb = bV
	cc = bW
	cd = bX
	ce = bY
	cf = b0
	cg = b1
	ch = b2
	ci = b3
	cj = b4
	ck = b5
C:
	if b6 == 0 {
		dB = b7
		dC = b8
		dD = b9
		dE = ca
		aB = cb
		dF = cc
		dG = cd
		dH = ce
		aC = cf
		dI = cg
		dJ = ch
		dK = ci
		dL = cj
		dM = ck
		goto D
	}
	cl = b6
	cm = b7
	cn = b8
	co = b9
	cp = ca
	cq = cb
	cr = cc
	cs = cd
	ct = ce
	cu = cf
	cv = cg
	cw = ch
	cx = ci
	cy = cj
	cz = ck
aq:
	mr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mr {
		dB = cm
		dC = cn
		dD = co
		dE = cp
		aB = cq
		dF = cr
		dG = cs
		dH = ct
		aC = cu
		dI = cv
		dJ = cw
		dK = cx
		dL = cy
		dM = cz
		goto D
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ms
	if ms != 0 {
		dB = cm
		dC = cn
		dD = co
		dE = cp
		aB = cq
		dF = cr
		dG = cs
		dH = ct
		aC = cu
		dI = cv
		dJ = cw
		dK = cx
		dL = cy
		dM = cz
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	dB = cm
	dC = cn
	dD = co
	dE = cp
	aB = cq
	dF = cr
	dG = cs
	dH = ct
	aC = cu
	dI = cv
	dJ = cw
	dK = cx
	dL = cy
	dM = cz
D:
	if aB == 0 {
		goto E
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mt {
		goto E
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mu
	if mu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	if aC == 0 {
		goto F
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mv {
		goto F
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mw
	if mw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	C = dM
	D = dL
	E = dB
	F = dC
	G = dD
	H = dE
	I = dK
	J = dF
	K = dG
	L = dJ
	N = dI
	O = dH
	goto a
ar:
	fM = 0
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+152))
	fN = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cP, fM)
	a = m.M
	if fN != 0 {
		g = fN
		goto an
	}
	fO = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < fP {
		fR = fO
		goto b9
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP + 1
	fR = fQ
b9:
	ad = 0
	C = ad
	D = ad
	E = b
	F = ad
	G = fR
	H = l
	I = fM
	J = 783
	K = ad
	L = ad
	N = ad
	O = ad
	goto a
j:
	fC = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[218])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[219])))
	if fD < 1 {
		goto ar
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if nc != 12 {
		goto ar
	}
	fE = m.G1
	fF = fD + -1
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[219]))) = fF
	bh = *(*int32)(unsafe.Add(a, uint32(fE+855796+fF<<2)+2760))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	nd = m.Env.PyObject_Init(m, bh, cP)
	a = m.M
	m.Env.PyObject_GC_Track(m, bh)
	a = m.M
	g = bh
	goto an
ai:
	switch l2 + -1 {
	case 0:
		dV = 0
		goto as
	case 1:
		goto ca
	default:
		goto bV
	}
p:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cN == 0 {
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fw {
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fx
	if fx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto g
aj:
	dT = 0
	m2 = m.G1
	m3 = Fn5294(m, l3, l1+l2<<2, b+112, dT, b+104, l2, dQ, m2+40559, dT)
	a = m.M
	if m3 < dT {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ft != 0 {
		dU = ft
		goto cb
	}
	m4 = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < fu {
		goto cc
	}
	m5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m5))) = fu + 1
cc:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fv
	dU = fv
cb:
	if l2 != 0 {
		l = dU
		goto j
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if m6 != 0 {
		l = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM + 40559
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM + 95378
	m7 = m.G10
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, cM+94797, b+80)
	a = m.M
	goto p
ak:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fs = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fs {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fs + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aj
bU:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fr + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	goto ak
as:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fz = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fz {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fz + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	if dV != 0 {
		l = dV
		goto j
	}
	na = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < fA {
		goto cg
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = fA + 1
cg:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	l = fB
	goto j
ca:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fy + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO
	dV = cO
	goto as
bW:
	fG = aE + 7675
	goto bX
bY:
	fH = 1
	goto bZ
b0:
	fI = aE + 95378
	goto b1
b4:
	np = m.Env.PyObject_GetAttr(m, n, fU)
	a = m.M
	aG = np
	goto b5
b6:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	u = Fn5122(m, nr, b+116, -2147483647)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fX {
		goto at
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fY
	if fY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
at:
	if u == 0 {
		fZ = 0
		aZ = aF
		a0 = fZ
		a1 = fZ
		a2 = cR
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ns = m.G30
	if f0 == ns {
		goto ci
	}
	nt = m.G31
	if f0 != nt {
		goto cj
	}
ci:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f1 <= 1073741823 {
		goto ck
	}
	q = u
	cW = 0
	bi = 0
G:
	cX = b + 116
	d0 = aF
	d1 = 0
	d2 = cW
	f = d0
	ae = d1
	af = d2
cl:
	if bi != 0 {
		goto cm
	}
	nw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nx = m.G30
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nw != nx {
		goto cn
	}
	if f6 <= af {
		goto k
	}
	ny = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ny+af<<2)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if f7 < 1073741824 {
		d5 = d3
		f9 = f7
		goto au
	}
	d6 = d3
av:
	gg = d6
	gh = af + 1
co:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gg
	if cY == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
H:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gk + 1
cp:
	if ae == 0 {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gl {
		goto I
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gm
	if gm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nF = m.G34
	nG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[221])))
	if gn != nF {
		goto cq
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d8&1 == 0 {
		goto cr
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gp {
		X = aH
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp + 1
	X = aH
aw:
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gu {
		goto ax
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gv
	if gv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gw {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gw + 1
cs:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[222])))
	gx = m.Env.PyObject_HasAttrWithError(m, ag, nR)
	a = m.M
	if gx != -1 {
		goto ct
	}
	bx = ag
	by = 801
	bz = 0
l:
	dh = 0
	mc = X
	md = bx
	me = by
	mf = dh
	mg = dh
	mh = bz
	mi = dh
	mj = dh
cu:
	dj = 0
	ac = mc
	a3 = q
	a4 = md
	a5 = f
	a6 = dj
	a7 = l
	a8 = dj
	a9 = me
	ba = mf
	bb = mg
	bc = mh
	bd = dj
	be = dj
	bf = mi
	bg = mj
	goto c
ay:
	if 1073741823 < dZ {
		q = cT
		cW = cU
		bi = cV
		goto G
	}
	f5 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f5
	if f5 != 0 {
		q = cT
		cW = cU
		bi = cV
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = cT
	cW = cU
	bi = cV
	goto G
cj:
	cS = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if cS != 0 {
		goto cv
	}
	aZ = aF
	a0 = 0
	a1 = u
	a2 = cR
	goto i
ck:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = f2
	f3 = 0
	cT = u
	dZ = f2
	cU = f3
	cV = f3
	goto ay
cv:
	nu = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nu)+112))
	if f4 == 0 {
		aZ = aF
		a0 = cS
		a1 = u
		a2 = cR
		goto i
	}
	nv = *(*int32)(unsafe.Add(a, uint32(u)))
	cT = cS
	dZ = nv
	cU = -1
	cV = f4
	goto ay
az:
	mc = l5
	md = 0
	me = l6
	mf = l7
	mg = l8
	mh = l9
	mi = ma
	mj = mb
	goto cu
aA:
	di = 0
	l5 = X
	l6 = bk
	l7 = di
	l8 = di
	l9 = aJ
	ma = di
	mb = di
	goto az
m:
	gW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gW {
		goto aB
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gX
	if gX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	om = m.G12
	if l == om {
		goto aC
	}
	on = m.G11
	if l == on {
		goto aC
	}
	oo = m.G5
	if l != oo {
		goto cw
	}
aC:
	op = m.G12
	g0 = base.B2i32(l == op)
cx:
	if g0 == 0 {
		goto cy
	}
	g1 = m.Env.PySequence_List(m, l)
	a = m.M
	if g1 != 0 {
		e = g1
		goto aD
	}
	e9 = 0
aE:
	bw = 0
	C = bw
	D = e9
	E = b
	F = k
	G = g
	H = l
	I = j
	J = 806
	K = bw
	L = bw
	N = bw
	O = bw
	goto a
cz:
	nS = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[217])))
	nT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if gB == 0 {
		goto cA
	}
	nU = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, n, gA)
	a = m.M
	ah = nU
cB:
	bk = 802
	aJ = 0
	if ah == aJ {
		goto aA
	}
	gC = m.Env.PyObject_Size(m, ah)
	a = m.M
	if gC == -1 {
		bx = ah
		by = bk
		bz = aJ
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gD {
		goto aF
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gE
	if gE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	i = m.Env.PyLong_FromSsize_t(m, gC)
	a = m.M
	if i == 0 {
		goto aA
	}
	nW = m.G5
	if i == nW {
		goto cC
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nX = m.G34
	if d9 != nX {
		goto cD
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gF) {
		goto cE
	}
	gG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gG) {
		goto aG
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gH = nY * (1 - gG&3)
	if gH != 0 {
		goto cF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		v = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
	v = i
b:
	if v == 0 {
		bx = i
		by = bk
		bz = aJ
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto aH
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gU {
		aK = X
		k = f
		j = v
		goto m
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gV
	if gV != 0 {
		aK = X
		k = f
		j = v
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aK = X
	k = f
	j = v
	goto m
k:
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	nC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[216])))
	ge = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ge {
		gf = d7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ge + 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[216])))
	gf = nE
cG:
	aK = f
	k = ae
	j = gf
	goto m
cm:
	ga = m.T0[bi].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ga != 0 {
		gg = ga
		gh = af
		goto co
	}
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto k
	}
	nz = m.G25
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = Fn5158(m, gb, nA)
	a = m.M
	if nB != 0 {
		goto cH
	}
	aZ = f
	a0 = q
	a1 = 0
	a2 = ae
	goto i
au:
	*(*int32)(unsafe.Add(a, uint32(d5))) = f9 + 1
	d6 = d5
	goto av
cn:
	if f6 <= af {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q+16+af<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < f8 {
		d6 = d4
		goto av
	}
	d5 = d4
	f9 = f8
	goto au
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
d:
	if aI != 0 {
		X = aI
		goto aw
	}
	bj = 0
	l5 = f
	l6 = 800
	l7 = bj
	l8 = bj
	l9 = bj
	ma = bj
	mb = bj
	goto az
cI:
	gs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gq != 0 {
		goto cJ
	}
	gt = gs
cK:
	nP = m.Env.PyLong_FromLong(m, gt+1)
	a = m.M
	aI = nP
	goto d
cq:
	nM = m.G33
	if gn != nM {
		goto cL
	}
	qp = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nN = m.Env.PyFloat_FromDouble(m, base.F64_add(qp, float64(1)))
	a = m.M
	aI = nN
	goto d
cr:
	gq = d8 & 2
	gr = int32(uint32(d8) >> 3)
	if gr == 1 {
		goto cI
	}
	if gr != 2 {
		goto cM
	}
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	qo = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	mW = qn<<30 | qo
	if gq != 0 {
		goto cN
	}
	mX = mW
cO:
	nH = m.Env.PyLong_FromLongLong(m, mX+1)
	a = m.M
	aI = nH
	goto d
cM:
	nI = m.G34
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+48))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, f, aH)
	a = m.M
	aI = nL
	goto d
cN:
	mX = 0 - mW
	goto cO
cL:
	nO = m.Env.PyNumber_Add(m, f, aH)
	a = m.M
	aI = nO
	goto d
cJ:
	gt = 0 - gs
	goto cK
ct:
	gy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aJ:
	if gx == 0 {
		d0 = X
		d1 = f
		d2 = gh
		f = d0
		ae = d1
		af = d2
		goto cl
	}
	goto cz
cA:
	nV = m.Env.PyObject_GetAttr(m, n, gA)
	a = m.M
	ah = nV
	goto cB
cC:
	ok = m.G5
	ol = m.Env.PyNumber_Subtract(m, ok, f)
	a = m.M
	v = ol
	goto b
J:
	gN = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if gN == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if gO == 0 {
		goto n
	}
	n8 = m.G38
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	if n8 != gP {
		v = gP
		goto b
	}
	n9 = m.G38
	gQ = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < gQ {
		goto n
	}
	oa = m.G38
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = gR
	if gR != 0 {
		goto n
	}
	ob = m.G38
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 45
	oc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(i)+4))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = of
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = od
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	oh = m.G10
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, og+95158, b+64)
	a = m.M
	bx = i
	by = bk
	bz = aJ
	goto l
cD:
	n4 = m.G33
	if d9 != n4 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gM) {
		goto cP
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fp = base.F64_convert_i32_s(n5 * (1 - gM&3))
aK:
	qq = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(fp, qq))
	a = m.M
	v = n7
	goto b
aG:
	n2 = m.G34
	gK = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	if gK == 0 {
		goto J
	}
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if gL == 0 {
		goto J
	}
	n3 = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	v = n3
	goto b
cE:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n1&1 == 0 {
		goto aG
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		v = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gJ + 1
	v = i
	goto b
cF:
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n0 = m.Env.PyLong_FromSsize_t(m, nZ*(1-gF&3)-gH)
	a = m.M
	v = n0
	goto b
cP:
	mZ = m.Env.PyLong_AsDouble(m, i)
	a = m.M
	if base.F64_ne(mZ, float64(-1)) != 0 {
		fp = mZ
		goto aK
	}
	n6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n6 != 0 {
		bx = i
		by = bk
		bz = aJ
		goto l
	}
	fp = float64(-1)
	goto aK
cw:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gZ < gY {
		e9 = gY
		goto aE
	}
	g0 = gZ
	goto cx
aD:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto aL
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	oq = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[217])))
	or = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if g6 == 0 {
		goto cQ
	}
	os = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, n, g5)
	a = m.M
	Y = os
cR:
	if Y != 0 {
		goto cS
	}
	aL = 0
	C = aL
	D = aL
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 807
	K = aL
	L = aL
	N = aL
	O = aL
	goto a
cy:
	ea = 0
	g2 = m.Env.PyList_New(m, ea)
	a = m.M
	if g2 == ea {
		e9 = ea
		goto aE
	}
	e = g2
	goto aD
cQ:
	ot = m.Env.PyObject_GetAttr(m, n, g5)
	a = m.M
	Y = ot
	goto cR
cS:
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g7)+56))
	if eb == 0 {
		goto aM
	}
	ou = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ou == 0 {
		goto aM
	}
	g8 = 807
	ec = 0
	g9 = m.G5
	bl = m.Env.PySlice_New(m, g9, j, g9)
	a = m.M
	if bl == ec {
		e1 = g8
		e2 = ec
		goto K
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	w = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, Y, bl)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aN:
	if w == 0 {
		e1 = g8
		e2 = ec
		goto K
	}
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aO:
	ow = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ox = m.G30
	if ow != ox {
		goto aP
	}
	oy = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if oy == 0 {
		goto aP
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)))
	if he <= 1073741823 {
		goto cT
	}
	d = w
L:
	ee = 0
	c = m.Env.PyList_New(m, ee)
	a = m.M
	if c != 0 {
		goto cU
	}
	c0 = 0
	C = c0
	D = ee
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 808
	K = c0
	L = c0
	N = c0
	O = d
	goto a
aQ:
	l4 = 0
	ac = lQ
	a3 = lR
	a4 = lS
	a5 = k
	a6 = lT
	a7 = e
	a8 = j
	a9 = lU
	ba = lV
	bb = lW
	bc = lX
	bd = l4
	be = l4
	bf = lY
	bg = lZ
	goto c
aR:
	lQ = lH
	lR = 0
	lS = lI
	lT = lJ
	lU = lK
	lV = lL
	lW = lM
	lX = lN
	lY = lO
	lZ = lP
	goto aQ
aS:
	lG = 0
	lH = lz
	lI = lG
	lJ = lG
	lK = lA
	lL = lB
	lM = lC
	lN = lD
	lO = lE
	lP = lF
	goto aR
M:
	lz = e3
	lA = e4
	lB = e5
	lC = e6
	lD = e7
	lE = e8
	lF = 0
	goto aS
aT:
	e3 = lu
	e4 = lv
	e5 = lw
	e6 = lx
	e7 = ly
	e8 = 0
	goto M
K:
	lt = 0
	lu = Y
	lv = e1
	lw = lt
	lx = lt
	ly = e2
	goto aT
N:
	lu = aa
	lv = eZ
	lw = e0
	lx = c
	ly = d
	goto aT
aU:
	e3 = ls
	e4 = 810
	e5 = h
	e6 = c
	e7 = d
	e8 = 0
	goto M
aV:
	lr = 0
	C = lr
	D = lp
	E = b
	F = k
	G = g
	H = e
	I = j
	J = lq
	K = lr
	L = h
	N = c
	O = d
	goto a
O:
	z = ej
e:
	if c3 != 0 {
		goto cV
	}
	oX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oY = m.G30
	hA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if oX != oY {
		goto cW
	}
	if hA <= z {
		goto o
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(oZ+z<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hB < 1073741824 {
		hD = hB
		em = ek
		goto aW
	}
	en = ek
aX:
	kK = en
	aU = z + 1
cX:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kK
	if dd == 0 {
		goto P
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < kL {
		goto P
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kM
	if kM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
P:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kN + 1
cY:
	kO = m.Env.PyObject_IsSubclass(m, n, aA)
	a = m.M
	if kO != -1 {
		goto cZ
	}
	aW = aA
	aX = 811
	aY = 0
f:
	eY = 0
	lQ = s
	lR = aW
	lS = eY
	lT = eY
	lU = aX
	lV = h
	lW = c
	lX = d
	lY = aY
	lZ = eY
	goto aQ
aY:
	oS = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oS
	oT = m.G1
	oU = m.G10
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, oT+58379, b+48)
	a = m.M
	eZ = 809
	e0 = 0
	goto N
aM:
	oN = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oN
	oO = m.G1
	oP = m.G10
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+58379, b+32)
	a = m.M
	e1 = 807
	e2 = 0
	goto K
aZ:
	if 1073741823 < ed {
		d = cZ
		goto L
	}
	hh = ed + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		d = cZ
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = cZ
	goto L
aP:
	hg = m.Env.PySequence_List(m, w)
	a = m.M
	if hg != 0 {
		goto c0
	}
	Z = 0
	cl = w
	cm = b
	cn = k
	co = g
	cp = e
	cq = Z
	cr = 807
	cs = Z
	ct = Z
	cu = Z
	cv = Z
	cw = Z
	cx = j
	cy = Z
	cz = Z
	goto aq
cT:
	hf = he + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = hf
	ed = hf
	cZ = w
	goto aZ
c0:
	oz = *(*int32)(unsafe.Add(a, uint32(w)))
	ed = oz
	cZ = hg
	goto aZ
cU:
	oA = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[217])))
	oB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hj == 0 {
		goto c1
	}
	oC = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, n, hi)
	a = m.M
	aa = oC
c2:
	if aa != 0 {
		goto c3
	}
	ef = 0
	C = ef
	D = ee
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 809
	K = ef
	L = ef
	N = c
	O = d
	goto a
c1:
	oD = m.Env.PyObject_GetAttr(m, n, hi)
	a = m.M
	aa = oD
	goto c2
c3:
	hk = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hk)+56))
	if eg == 0 {
		goto aY
	}
	oE = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if oE == 0 {
		goto aY
	}
	hl = 809
	eh = 0
	hm = m.G5
	bm = m.Env.PySlice_New(m, j, hm, hm)
	a = m.M
	if bm == eh {
		eZ = hl
		e0 = eh
		goto N
	}
	oF = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	x = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, aa, bm)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hn {
		goto a0
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ho
	if ho != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if x == 0 {
		eZ = hl
		e0 = eh
		goto N
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hp {
		goto a1
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hq
	if hq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a1:
	oG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	oH = m.G30
	if oG != oH {
		goto a2
	}
	oI = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if oI == 0 {
		goto a2
	}
	hr = *(*int32)(unsafe.Add(a, uint32(x)))
	if hr <= 1073741823 {
		goto c4
	}
	h = x
Q:
	hv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = m.G30
	if hv == oK {
		goto c5
	}
	oL = m.G31
	if hv != oL {
		goto c6
	}
c5:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		s = e
		c3 = hw
		ej = hw
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
	hy = 0
	s = e
	c3 = hy
	ej = hy
	goto O
a3:
	if 1073741823 < ei {
		h = c1
		goto Q
	}
	hu = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		h = c1
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = c1
	goto Q
a2:
	ht = m.Env.PySequence_List(m, x)
	a = m.M
	if ht != 0 {
		goto c7
	}
	aM = 0
	cl = x
	cm = b
	cn = k
	co = g
	cp = e
	cq = aM
	cr = 809
	cs = aM
	ct = d
	cu = aM
	cv = c
	cw = aM
	cx = j
	cy = aM
	cz = aM
	goto aq
c4:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hs
	ei = hs
	c1 = x
	goto a3
c7:
	oJ = *(*int32)(unsafe.Add(a, uint32(x)))
	ei = oJ
	c1 = ht
	goto a3
c6:
	c2 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if c2 == 0 {
		lp = 0
		lq = 810
		goto aV
	}
	oM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	if hz != 0 {
		s = c2
		c3 = hz
		ej = -1
		goto O
	}
	ls = c2
	goto aU
o:
	hG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hG {
		goto a4
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hH
	if hH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		hJ = eo
		goto c8
	}
	hI = eo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	hJ = hI
c8:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o3 < 1 {
		er = hJ
		goto a5
	}
	hK = 0
	ep = hK
	hL = hK
c9:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(o4+ep)))
	hM = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hM + 1
da:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eq
	if c4 == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
R:
	hP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hP {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hP + 1
db:
	o5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o5
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	c5 = m.Env.PyObject_VectorcallMethod(m, o7, b+112, int32(-2147483646), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	if c5 != 0 {
		goto dc
	}
	hS = 0
	lz = c
	lA = 818
	lB = h
	lC = c
	lD = d
	lE = hS
	lF = hS
	goto aS
cV:
	hE = m.T0[c3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if hE != 0 {
		kK = hE
		aU = z
		goto cX
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto o
	}
	o0 = m.G25
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = Fn5158(m, hF, o1)
	a = m.M
	if o2 == 0 {
		ls = s
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aW:
	*(*int32)(unsafe.Add(a, uint32(em))) = hD + 1
	en = em
	goto aX
cW:
	if hA <= z {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(s+16+z<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hC {
		en = el
		goto aX
	}
	hD = hC
	em = el
	goto aW
a5:
	if 1073741823 < er {
		goto a7
	}
	hW = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	hX = 0
	o = m.Env.PyList_New(m, hX)
	a = m.M
	if o != 0 {
		goto dd
	}
	lp = hX
	lq = 819
	goto aV
de:
	o9 = *(*int32)(unsafe.Add(a, uint32(c)))
	er = o9
	goto a5
dc:
	hT = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hT {
		goto a8
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hU
	if hU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a8:
	hV = hL + 1
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hV < o8 {
		ep = ep + 4
		hL = hV
		goto c9
	}
	goto de
dd:
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hY + 1
df:
	hZ = 0
	es = hZ
	P = hZ
	h0 = -1
dg:
	h1 = h0 + 1
	pa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pa <= h1 {
		goto dh
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(pb+es)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h2 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = h2 + 1
di:
	if P == 0 {
		goto S
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h3 {
		goto S
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h4
	if h4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	h5 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[224])))
	et = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[225])))
	pd = *(*int32)(unsafe.Add(a, uint32(et)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, pc, et, pd)
	a = m.M
	if bn == 0 {
		goto dj
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h6 {
		Q = bn
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h6 + 1
	Q = bn
a9:
	ph = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pi = m.G21
	if ph == pi {
		goto dk
	}
	aj = 0
	id = -2147483647
	aN = Q
	ie = cX
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	pj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[226])))
	if ak == 0 {
		io = aj
		ip = aN
		goto dm
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ig {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ig + 1
dn:
	al = m.Env.PyObject_Vectorcall(m, aN, ie, id, ak)
	a = m.M
	if aj == 0 {
		goto T
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ih {
		goto T
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ii
	if ii != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	ij = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ij {
		goto ba
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ik
	if ik != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ba:
	il = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < il {
		goto bb
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = im
	if im != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	if al != 0 {
		goto do
	}
	in = 0
	io = in
	ip = in
dm:
	eS = io
	eT = 0
	eU = ip
bc:
	kH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kH {
		goto bd
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kI
	if kI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	kJ = 0
	ac = o
	a3 = d
	a4 = eS
	a5 = k
	a6 = eT
	a7 = e
	a8 = j
	a9 = 819
	ba = h
	bb = c
	bc = d
	bd = eU
	be = kJ
	bf = 0
	bg = kJ
	goto c
be:
	eR = 0
	eS = eR
	eT = eR
	eU = eR
	goto bc
dh:
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < it {
		goto bf
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iu
	if iu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	if P == 0 {
		goto U
	}
	iv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iv {
		goto U
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iw
	if iw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	ix = 0
	r = m.Env.PyList_New(m, ix)
	a = m.M
	if r != 0 {
		goto dp
	}
	C = o
	D = ix
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 820
	K = 0
	L = h
	N = c
	O = d
	goto a
dq:
	is = 0
	eS = is
	eT = al
	eU = is
	goto bc
dj:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto dr
	}
	pe = m.G15
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_GivenExceptionMatches(m, h7, pf)
	a = m.M
	if pg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	h8 = Fn5132(m, et)
	a = m.M
	if h8 == 0 {
		goto be
	}
	Q = h8
	goto a9
dk:
	eu = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h9 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h9 + 1
ds:
	ia = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ia {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ia + 1
dt:
	ib = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ib {
		goto bg
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ic
	if ic != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	aj = ev
	id = 2
	aN = eu
	ie = b + 112
	goto dl
do:
	pk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pk <= ew {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ew + 1
	pl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(pl+ew<<2))) = al
	c6 = 0
V:
	if c6 == 0 {
		es = es + 4
		P = ai
		h0 = h1
		goto dg
	}
	goto dq
du:
	ex = m.Env.PyList_Append(m, o, al)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iq {
		c6 = ex
		goto V
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ir
	if ir != 0 {
		c6 = ex
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c6 = ex
	goto V
dp:
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iy {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iy + 1
dv:
	iz = 0
	R = iz
	iA = -1
	ey = iz
dw:
	iB = iA + 1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pm <= iB {
		goto dx
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(pn+ey)))
	iC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iC {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = iC + 1
dy:
	if R == 0 {
		goto W
	}
	iD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iD {
		goto W
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iE
	if iE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	iF = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[224])))
	ez = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[225])))
	pp = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, po, ez, pp)
	a = m.M
	if bo == 0 {
		goto dz
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iG {
		S = bo
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iG + 1
	S = bo
bh:
	pt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pu = m.G21
	if pt == pu {
		goto dA
	}
	iN = -2147483647
	iO = cX
	an = 0
	aO = S
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	pv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[226])))
	if ao == 0 {
		iX = an
		iY = aO
		goto dC
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iP + 1
dD:
	ap = m.Env.PyObject_Vectorcall(m, aO, iO, iN, ao)
	a = m.M
	if an == 0 {
		goto X
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iQ {
		goto X
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iR
	if iR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iS {
		goto bi
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iT
	if iT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bi:
	iU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iU {
		goto bj
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iV
	if iV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	if ap != 0 {
		goto dE
	}
bk:
	iW = 0
	iX = iW
	iY = iW
dC:
	kC = 0
	kD = iX
	kE = iY
dF:
	kF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kF {
		goto bl
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kG
	if kG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ac = r
	a3 = c
	a4 = 0
	a5 = k
	a6 = kC
	a7 = e
	a8 = j
	a9 = 820
	ba = h
	bb = c
	bc = d
	bd = kD
	be = kE
	bf = o
	bg = 0
	goto c
dx:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bm
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	if R == 0 {
		goto Y
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i4 {
		goto Y
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i5
	if i5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	i6 = 0
	t = m.Env.PyList_New(m, i6)
	a = m.M
	if t != 0 {
		goto dG
	}
	C = o
	D = i6
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 821
	K = r
	L = h
	N = c
	O = d
	goto a
dH:
	i1 = 0
	kC = ap
	kD = i1
	kE = i1
	goto dF
dE:
	pw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pw <= eC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eC + 1
	px = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(px+eC<<2))) = ap
	c7 = 0
Z:
	if c7 == 0 {
		R = am
		iA = iB
		ey = ey + 4
		goto dw
	}
	goto dH
dz:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto dJ
	}
	pq = m.G15
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, iH, pr)
	a = m.M
	if ps == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iI = Fn5132(m, ez)
	a = m.M
	if iI == 0 {
		goto bk
	}
	S = iI
	goto bh
dA:
	eA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iJ {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iJ + 1
dK:
	iK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < iK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = iK + 1
dL:
	iL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iL {
		goto bn
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iM
	if iM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	iN = 2
	iO = b + 112
	an = eB
	aO = eA
	goto dB
dI:
	eD = m.Env.PyList_Append(m, r, ap)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iZ {
		c7 = eD
		goto Z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i0
	if i0 != 0 {
		c7 = eD
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	c7 = eD
	goto Z
dG:
	i7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i7 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i7 + 1
dM:
	i8 = 0
	i9 = -1
	eE = i8
	T = i8
dN:
	ja = i9 + 1
	py = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if py <= ja {
		goto dO
	}
	pz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(pz+eE)))
	jb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jb + 1
dP:
	if T == 0 {
		goto aa
	}
	jc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jc {
		goto aa
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jd
	if jd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	je = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[224])))
	eF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[225])))
	pB = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pA, eF, pB)
	a = m.M
	if bp == 0 {
		goto dQ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jf {
		U = bp
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jf + 1
	U = bp
bo:
	pF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pG = m.G21
	if pF == pG {
		goto dR
	}
	aP = U
	jm = -2147483647
	jn = cX
	ar = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	pH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[226])))
	if as == 0 {
		jw = aP
		jx = ar
		goto dT
	}
	jo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jo {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = jo + 1
dU:
	at = m.Env.PyObject_Vectorcall(m, aP, jn, jm, as)
	a = m.M
	if ar == 0 {
		goto ab
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jp {
		goto ab
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jq
	if jq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	jr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jr {
		goto bp
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = js
	if js != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bp:
	jt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jt {
		goto bq
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ju
	if ju != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if at != 0 {
		goto dV
	}
	jv = 0
	jw = jv
	jx = jv
dT:
	eO = jw
	eP = 0
	eQ = jx
br:
	kA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kA {
		goto bs
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kB
	if kB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bs:
	ac = t
	a3 = h
	a4 = eO
	a5 = k
	a6 = eP
	a7 = e
	a8 = j
	a9 = 821
	ba = h
	bb = c
	bc = d
	bd = 0
	be = eQ
	bf = o
	bg = r
	goto c
bt:
	eN = 0
	eO = eN
	eP = eN
	eQ = eN
	goto br
dO:
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		goto bu
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jC
	if jC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	if T == 0 {
		goto ac
	}
	jD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jD {
		goto ac
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jE
	if jE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jF = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[224])))
	eK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[227])))
	pL = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, pK, eK, pL)
	a = m.M
	if bq == 0 {
		goto dW
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jG {
		y = bq
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = jG + 1
	y = bq
bv:
	c9 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c9 != 0 {
		goto dX
	}
	jJ = 0
	kx = jJ
	ky = jJ
	kz = 823
dY:
	bQ = kx
	bR = b
	bS = k
	bT = g
	bU = e
	bV = ky
	bW = kz
	bX = r
	bY = d
	bZ = y
	b0 = 0
	b1 = c
	b2 = h
	b3 = j
	b4 = t
	b5 = o
	goto ap
dZ:
	jA = 0
	eO = jA
	eP = at
	eQ = jA
	goto br
dQ:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto d0
	}
	pC = m.G15
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_GivenExceptionMatches(m, jg, pD)
	a = m.M
	if pE == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	jh = Fn5132(m, eF)
	a = m.M
	if jh == 0 {
		goto bt
	}
	U = jh
	goto bo
dR:
	eG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ji {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ji + 1
d1:
	jj = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jj {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jj + 1
d2:
	jk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bw:
	aP = eG
	jm = 2
	jn = b + 112
	ar = eH
	goto dS
dV:
	pI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if pI <= eI {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eI + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(pJ+eI<<2))) = at
	c8 = 0
ad:
	if c8 == 0 {
		i9 = ja
		eE = eE + 4
		T = aq
		goto dN
	}
	goto dZ
d3:
	eJ = m.Env.PyList_Append(m, t, at)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jy {
		c8 = eJ
		goto ad
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jz
	if jz != 0 {
		c8 = eJ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c8 = eJ
	goto ad
ae:
	C = o
	D = t
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 822
	K = r
	L = h
	N = c
	O = d
	goto a
dW:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto d4
	}
	pM = m.G15
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, jH, pN)
	a = m.M
	if pO == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	jI = Fn5132(m, eK)
	a = m.M
	if jI == 0 {
		goto ae
	}
	y = jI
	goto bv
dX:
	jK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jK {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jK + 1
d5:
	pP = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(pP))) = n
	au = m.Env.PyList_New(m, int32(1))
	a = m.M
	if au != 0 {
		goto d6
	}
	da = c9
	db = 823
	dc = 0
af:
	ka = da
	kb = 0
	kc = db
	kd = dc
d7:
	dk = 0
	dl = ka
	dm = b
	dn = k
	do = g
	dp = e
	dq = kb
	dr = kc
	ds = r
	dt = d
	du = y
	dv = kd
	dw = c
	dx = h
	dy = j
	dz = t
	dA = o
	goto b8
bx:
	kx = 0
	ky = kv
	kz = kw
	goto dY
d8:
	ke = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ke {
		goto by
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kf
	if kf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	kg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kg {
		goto bz
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kh
	if kh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bz:
	pU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pV = m.G21
	if pU == pV {
		goto d9
	}
	aT = 0
	km = -2147483647
	bs = y
	kn = cX
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	ko = Fn5122(m, bs, kn, km)
	a = m.M
	if aT == 0 {
		goto ag
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kp {
		goto ag
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kq
	if kq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	kr = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kr {
		goto bA
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ks
	if ks != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bA:
	kt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kt {
		goto bB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ku
	if ku != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bB:
	if ko == 0 {
		goto ae
	}
	cA = o
	cB = t
	cC = ko
	aD = b
	cD = k
	dN = g
	cE = e
	cF = j
	cG = r
	cH = h
	cI = c
	cJ = d
	goto al
bC:
	ka = j6
	kb = j7
	kc = j8
	kd = j9
	goto d7
eb:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j5 + 1
ec:
	pT = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(pT))) = h
	br = m.Env.PyNumber_Add(m, ay, az)
	a = m.M
	if br != 0 {
		goto d8
	}
	j6 = ay
	j7 = az
	j8 = j4
	j9 = j3
	goto bC
d6:
	pQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = c9
	aQ = m.Env.PyNumber_Add(m, au, o)
	a = m.M
	if aQ == 0 {
		kv = au
		kw = 823
		goto bx
	}
	jL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jL {
		goto bD
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jM
	if jM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bD:
	aR = m.Env.PyNumber_Add(m, aQ, r)
	a = m.M
	if aR == 0 {
		da = aQ
		db = 824
		dc = 0
		goto af
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bE
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bE:
	av = m.Env.PyNumber_Add(m, aR, t)
	a = m.M
	if av == 0 {
		kv = aR
		kw = 824
		goto bx
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jP {
		goto bF
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jQ
	if jQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bF:
	jR = 0
	aw = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aw == 0 {
		da = av
		db = 825
		dc = jR
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jS + 1
ed:
	pR = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(pR))) = d
	aS = m.Env.PyNumber_Add(m, av, aw)
	a = m.M
	if aS == 0 {
		j6 = av
		j7 = aw
		j8 = 824
		j9 = jR
		goto bC
	}
	jT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jT {
		goto bG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jU
	if jU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bH:
	ax = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ax != 0 {
		goto ee
	}
	jY = 0
ef:
	bQ = 0
	bR = b
	bS = k
	bT = g
	bU = e
	bV = jY
	bW = 825
	bX = r
	bY = d
	bZ = y
	b0 = aS
	b1 = c
	b2 = h
	b3 = j
	b4 = t
	b5 = o
	goto ap
eg:
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto bI
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto bJ
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j2
	if j2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bJ:
	j3 = 0
	j4 = 825
	az = m.Env.PyList_New(m, int32(1))
	a = m.M
	if az != 0 {
		goto eb
	}
	da = ay
	db = j4
	dc = j3
	goto af
ee:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jX {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jX + 1
eh:
	pS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(pS))) = c
	ay = m.Env.PyNumber_Add(m, aS, ax)
	a = m.M
	if ay != 0 {
		goto eg
	}
	jY = ax
	goto ef
d9:
	eL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ki {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = ki + 1
ei:
	kj = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kj {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kj + 1
ej:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bK
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bK:
	aT = eM
	km = 2
	bs = eL
	kn = b + 112
	goto ea
bL:
	ln = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ln {
		z = aU
		goto e
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lo
	if lo != 0 {
		z = aU
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = aU
	goto e
cZ:
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kQ
	if kQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bM:
	if kO == 0 {
		z = aU
		goto e
	}
	pW = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[217])))
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(pX)+72))
	if kS == 0 {
		goto ek
	}
	pY = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, n, kR)
	a = m.M
	A = pY
el:
	eV = 812
	bt = 0
	if A != 0 {
		goto em
	}
	e3 = s
	e4 = eV
	e5 = h
	e6 = c
	e7 = d
	e8 = bt
	goto M
ek:
	pZ = m.Env.PyObject_GetAttr(m, n, kR)
	a = m.M
	A = pZ
	goto el
em:
	kT = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[228])))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[229])))
	if kU < 1 {
		goto bN
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if p0 != 20 {
		goto bN
	}
	kV = m.G1
	kW = kU + -1
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[229]))) = kW
	aV = *(*int32)(unsafe.Add(a, uint32(kV+855796+kW<<2)+2796))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 0
	mY = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = mY
	*(*int64)(unsafe.Add(a, uint32(aV))) = mY
	p1 = m.Env.PyObject_Init(m, aV, de)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	ab = aV
en:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	k1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k1 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k1 + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	k2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k2 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = k2 + 1
ep:
	p3 = m.G2
	bu = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[230])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[231])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[232])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[233])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	V = Fn5367(m, p4, p3+2764, p5, ab, p6, p7, p8)
	a = m.M
	if V == 0 {
		bv = ab
		goto ah
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k3 {
		goto bO
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k4
	if k4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	k5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k5 {
		goto bP
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k6
	if k6 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+60)))
	qa = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+60)) = uint8(qa)
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k7
	if p9 == k7 {
		goto eq
	}
	qb = m.G1
	qc = m.G24
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	m.Env.PyErr_SetString(m, qd, qb+49784)
	a = m.M
	lc = bt
er:
	ld = 0
	lH = s
	lI = ld
	lJ = V
	lK = eV
	lL = h
	lM = c
	lN = d
	lO = lc
	lP = ld
	goto aR
es:
	le = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < le {
		goto bQ
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lf
	if lf != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	qg = m.G12
	if B == qg {
		goto bR
	}
	qh = m.G11
	if B == qh {
		goto bR
	}
	qi = m.G5
	if B != qi {
		goto et
	}
bR:
	qj = m.G12
	li = base.B2i32(B == qj)
eu:
	lj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lj {
		goto bS
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lk
	if lk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bS:
	if li != 0 {
		z = aU
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		eX = eW
		goto ev
	}
	ll = eW + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ll
	eX = ll
ev:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lm <= dg {
		goto bT
	}
	if dg <= lm>>1 {
		goto bT
	}
	if 1073741823 < eX {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eX + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg + 1
	qk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qk+dg<<2))) = W
	goto bL
eq:
	qe = m.G5
	qf = Fn5152(m, V, qe, b+112)
	a = m.M
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+60)) = uint8(lb)
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B != 0 {
		goto es
	}
	lc = lb
	goto er
ah:
	df = 812
	k8 = m.G1
	Fn5134(m, k8+30411, df, k8+2003)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k9 {
		aW = A
		aX = df
		aY = bt
		goto f
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = la
	if la != 0 {
		aW = A
		aX = df
		aY = bt
		goto f
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aW = A
	aX = df
	aY = bt
	goto f
bN:
	p2 = *(*int32)(unsafe.Add(a, uint32(de)+152))
	kX = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, de, 0)
	a = m.M
	if kX != 0 {
		ab = kX
		goto en
	}
	kY = m.G5
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < kZ {
		bv = kY
		goto ah
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = kZ + 1
	bv = k0
	goto ah
et:
	lg = 0
	lh = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if lh < lg {
		aW = B
		aX = eV
		aY = lg
		goto f
	}
	li = lh
	goto eu
bT:
	ql = m.Env.PyList_Append(m, c, W)
	a = m.M
	if ql != -1 {
		goto bL
	}
	aW = W
	aX = 816
	aY = 0
	goto f
}
func Fn5920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 4393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+94797, b)
	a = m.M
b:
	bu = m.G1
	Fn5816(m, bu+4387, 171, bu+2650)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn5816(m, bv+4387, ap, bv+2650)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G34
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[236])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G62
	w = Fn5815(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 179
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 173
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn5894(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+4393)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 4393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 95378
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+94797, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 179
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn5921(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 173
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G34
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[236])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn5815(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G30
	if aP == b6 {
		goto W
	}
	b7 = m.G31
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G34
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn5921(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn5842(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[238])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[239])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G21
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn5815(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 180
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
B:
	bd = Fn5825(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn6970(m *base.Module) int32 {
	a := m.M
	var dz, b, bj, c, aq, dA, dB, dC, dD, dE, bk, e, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, bl, ar, dP, dQ, dR, dS, dT, bm, as, dU int32
	var dV, dW, dX, dY, bn, at, dZ, d0, d1, d2, d3, bo, au, d4, d5, d6 int32
	var d7, d8, bp, av, d9, ea, eb, ec, ed, bq, aw, ee, ef, eg, eh, ei int32
	var br, ax, ej, ek, el, em, en, bs, l, eo, ep, eq, er, es, et, eu int32
	var ev, bt, F, ew, ex, ey, ez, eA, eB, bu, ay, eC, eD, eE, eF, eG int32
	var bv, az, eH, eI, eJ, eK, eL, bw, f, eM, bx, by, bz, eN, eO, eP int32
	var eQ, eR, eS, bA, aA, eT, eU, eV, eW, eX, bB, h, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, bC, aB, e7, e8, e9, fa, fb, bD, aC, fc, fd int32
	var fe, ff, fg, bE, aD, fh, fi, fj, fk, fl, bF, aE, fm, fn, fo, fp int32
	var fq, bG, aF, fr, fs, ft, fu, fv, bH, aG, fw, fx, fy, fz, fA, bI int32
	var aH, fB, fC, fD, fE, fF, bJ, aI, fG, bK, fH, fI, fJ, bL, t, fK int32
	var fL, bM, fM, fN, fO, fP, bN, aJ, fQ, fR, fS, fT, fU, bO, n, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bP, u, f3, f4, f5, f6, f7, f8, f9 int32
	var bQ, aK, ga, gb, gc, gd, ge, bR, aL, gf, gg, gh, gi, gj, bS, aM int32
	var gk, gl, gm, gn, gp, bT, G, gq, gr, gs, gt, gu, gv, bU, H, gw int32
	var gx, gy, gz, gA, gB, bV, o, gC, gD, gE, bW, gF, gG, gH, gI, bX int32
	var aN, gJ, gK, gL, gM, gN, bY, aO, gO, gP, gQ, gR, gS, bZ, I, gT int32
	var gU, gV, gW, gX, gY, b0, J, gZ, g0, g1, g2, g3, g4, b1, v, g5 int32
	var g6, g7, g8, g9, ha, hb, b2, aP, hc, hd, he, hf, hg, b3, aQ, hh int32
	var hi, hj, hk, hl, b4, K, hm, hn, ho, hp, hq, hr, b5, aR, hs, ht int32
	var hu, hv, hw, b6, w, hx, hy, b7, hz, hA, hB, hC, b8, L, hD, hE int32
	var hF, hG, hH, hI, b9, N, hJ, hK, hL, hM, hN, hO, ca, p, hP, hQ int32
	var hR, cb, hS, hT, hU, hV, cc, O, hW, cd, hX, hY, hZ, h0, ce, P int32
	var h1, h2, h3, h4, h5, h6, cf, aS, h7, h8, h9, ia, ib, cg, aT, ic int32
	var id, ie, ig, ih, ch, x, ii, ij, ik, il, im, in, io, ci, aU, ip int32
	var iq, ir, is, it, cj, Q, iu, iv, iw, ix, iy, iz, ck, R, iA, iB int32
	var iC, iD, iE, iF, cl, S, iG, iH, iI, iJ, iK, iL, cm, q, iM, iN int32
	var iO, cn, iP, iQ, iR, iS, co, y, iT, iU, iV, iW, iX, iY, iZ, cp int32
	var aV, i0, i1, i2, i3, i4, cq, T, i5, cr, i6, i7, i8, i9, cs, U int32
	var ja, jb, jc, jd, je, jf, ct, V, jg, jh, ji, jj, jk, jl, cu, W int32
	var jm, jn, jo, jp, jq, jr, cv, aW, js, jt, ju, jv, jw, cw, aX, jx int32
	var jy, jz, jA, jB, cx, aY, jC, jD, jE, jF, jG, cy, aZ, jH, jI, jJ int32
	var jK, jL, cz, r, jM, cA, cB, cC, jN, jO, jP, jQ, cD, X, jR, jS int32
	var jT, jU, jV, jW, cE, i, jX, jY, jZ, j0, cF, j1, j2, j3, j4, cG int32
	var Y, j5, j6, j7, j8, j9, ka, cH, Z, kb, kc, kd, ke, kf, kg, cI int32
	var a0, kh, ki, kj, kk, kl, cJ, aa, km, kn, ko, kp, kq, kr, cK, ab int32
	var ks, kt, ku, kv, kw, kx, cL, a1, ky, kz, kA, kB, kC, cM, z, kD int32
	var kE, kF, kG, kH, kI, kJ, cN, ac, kK, kL, kM, kN, kO, kP, cO, a2 int32
	var kQ, kR, kS, kT, kU, cP, ad, kV, kW, kX, kY, kZ, k0, cQ, a3, k1 int32
	var k2, k3, k4, k5, cR, ae, k6, k7, k8, k9, la, lb, cS, af, lc, ld int32
	var le, lf, lg, lh, cT, ag, li, lj, lk, ll, lm, ln, cU, a4, lo, lp int32
	var lq, lr, ls, cV, j, lt, lu, lv, lw, cW, lx, ly, lz, lA, cX, ah int32
	var lB, lC, lD, lE, lF, lG, cY, a5, lH, lI, lJ, lK, lL, cZ, ai, lM int32
	var lN, lO, lP, lQ, lR, c0, d, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int32
	var l1, l2, c1, s, l3, l4, l5, l6, l7, l8, l9, ma, c2, aj, mb, mc int32
	var md, me, mf, mg, c3, ak, mh, mi, mj, mk, ml, mm, c4, a6, mn, mo int32
	var mp, mq, mr, c5, a7, ms, mt, mu, mv, mw, c6, A, mx, my, mz, mA int32
	var mB, mC, mD, c7, k, mE, mF, mG, mH, c8, mI, mJ, mK, mL, c9, a8 int32
	var mM, mN, mO, mP, mQ, da, al, mR, mS, mT, mU, mV, mW, db, am, mX int32
	var mY, mZ, m0, m1, m2, dc, an, m3, m4, m5, m6, m7, m8, dd, ao, m9 int32
	var na, nb, nc, nd, ne, de, g, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, df, a9, np, nq, nr, ns, nt, dg, ba, nu, nv, nw, nx, ny, dh int32
	var bb, nz, nA, nB, nC, nD, di, bc, nE, nF, nG, nH, nI, dj, B, nJ int32
	var nK, dk, nL, nM, nN, nO, dl, bd, nP, nQ, nR, nS, nT, dm, be, nU int32
	var nV, nW, nX, nY, dn, C, nZ, n0, n1, n2, n3, n4, n5, do, bf, n6 int32
	var n7, n8, n9, oa, dp, D, ob, oc, od, oe, of, og, oh, dq, ap, oi int32
	var oj, ok, ol, om, on, dr, E, oo, op, ds, oq, or, os, ot, dt, du int32
	var dv, bh, dw, bi, dx, dy, bg int32
	var ou int64
	dz = m.G0
	b = dz - 512
	m.G0 = b
	bj = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bg = bj
		goto b
	}
	aq = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[242])))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[243])))
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[244])))
	bk = Fn7009(m, b+460, b+464, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[245]))) = bk
	if bk == 0 {
		goto a
	}
	e = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	bl = Fn7009(m, b+456, b+464, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[242])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[243])))
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[258])))
	bm = Fn7009(m, b+452, b+464, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[259]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[242])))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[243])))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[262])))
	bn = Fn7009(m, b+448, b+464, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[263]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[242])))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[243])))
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[265])))
	bo = Fn7009(m, b+444, b+464, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[266]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[242])))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[243])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[269])))
	bp = Fn7009(m, b+440, b+464, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[270]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[242])))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[273])))
	bq = Fn7009(m, b+436, b+464, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[274]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[242])))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[243])))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	br = Fn7009(m, b+432, b+464, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[278]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[242])))
	em = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[281])))
	en = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[282])))
	bs = Fn7009(m, b+428, b+464, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[283]))) = bs
	if bs == 0 {
		goto a
	}
	l = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	bt = Fn7009(m, b+424, b+464, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290]))) = bt
	if bt == 0 {
		goto a
	}
	F = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293])))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	bu = Fn7009(m, b+420, b+464, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[295]))) = bu
	if bu == 0 {
		goto a
	}
	ay = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[298])))
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[299])))
	bv = Fn7009(m, b+416, b+464, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[300]))) = bv
	if bv == 0 {
		goto a
	}
	az = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[242])))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[243])))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[302])))
	bw = Fn7009(m, b+412, b+464, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[303]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eM
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eS
	bA = Fn7009(m, b+408, b+464, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312]))) = bA
	if bA == 0 {
		goto a
	}
	aA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[305])))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[314])))
	bB = Fn7009(m, b+404, b+464, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[315]))) = bB
	if bB == 0 {
		goto a
	}
	h = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	bC = Fn7009(m, b+400, b+464, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322]))) = bC
	if bC == 0 {
		goto a
	}
	aB = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[242])))
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[307])))
	fb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[325])))
	bD = Fn7009(m, b+396, b+464, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[326]))) = bD
	if bD == 0 {
		goto a
	}
	aC = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[242])))
	ff = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[281])))
	fg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[329])))
	bE = Fn7009(m, b+392, b+464, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[330]))) = bE
	if bE == 0 {
		goto a
	}
	aD = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[242])))
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[243])))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[333])))
	bF = Fn7009(m, b+388, b+464, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[334]))) = bF
	if bF == 0 {
		goto a
	}
	aE = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[242])))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[243])))
	fq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[336])))
	bG = Fn7009(m, b+384, b+464, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[337]))) = bG
	if bG == 0 {
		goto a
	}
	aF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[242])))
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[340])))
	bH = Fn7009(m, b+380, b+464, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[341]))) = bH
	if bH == 0 {
		goto a
	}
	aG = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[343])))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[344])))
	bI = Fn7009(m, b+376, b+464, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[345]))) = bI
	if bI == 0 {
		goto a
	}
	aH = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[242])))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[348])))
	fF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[349])))
	bJ = Fn7009(m, b+372, b+464, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[350]))) = bJ
	if bJ == 0 {
		goto a
	}
	aI = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fG
	bK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bK
	fH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[242])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[352])))
	bL = Fn7009(m, b+368, b+464, fI, bK, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[353]))) = bL
	if bL == 0 {
		goto a
	}
	t = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	fM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[356])))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[357])))
	bN = Fn7009(m, b+364, b+464, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[358]))) = bN
	if bN == 0 {
		goto a
	}
	aJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[242])))
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[361])))
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[362])))
	bO = Fn7009(m, b+360, b+464, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[363]))) = bO
	if bO == 0 {
		goto a
	}
	n = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[366])))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[367])))
	bP = Fn7009(m, b+356, b+464, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[368]))) = bP
	if bP == 0 {
		goto a
	}
	u = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[372])))
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[373])))
	bQ = Fn7009(m, b+352, b+464, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[374]))) = bQ
	if bQ == 0 {
		goto a
	}
	aK = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[242])))
	gd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[369])))
	ge = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[376])))
	bR = Fn7009(m, b+348, b+464, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[377]))) = bR
	if bR == 0 {
		goto a
	}
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[242])))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[379])))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[380])))
	bS = Fn7009(m, b+344, b+464, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[381]))) = bS
	if bS == 0 {
		goto a
	}
	aM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[242])))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[383])))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[384])))
	bT = Fn7009(m, b+340, b+464, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[385]))) = bT
	if bT == 0 {
		goto a
	}
	G = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[388])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[389])))
	bU = Fn7009(m, b+336, b+464, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[390]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[242])))
	gA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[392])))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[393])))
	bV = Fn7009(m, b+332, b+464, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[394]))) = bV
	if bV == 0 {
		goto a
	}
	o = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gE
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bW
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[397])))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[398])))
	bX = Fn7009(m, b+328, b+464, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[399]))) = bX
	if bX == 0 {
		goto a
	}
	aN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[242])))
	gM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[401])))
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[402])))
	bY = Fn7009(m, b+324, b+464, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[403]))) = bY
	if bY == 0 {
		goto a
	}
	aO = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[242])))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[405])))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[406])))
	bZ = Fn7009(m, b+320, b+464, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[407]))) = bZ
	if bZ == 0 {
		goto a
	}
	I = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[410])))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[411])))
	b0 = Fn7009(m, b+316, b+464, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[412]))) = b0
	if b0 == 0 {
		goto a
	}
	J = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[242])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[414])))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[415])))
	b1 = Fn7009(m, b+312, b+464, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[416]))) = b1
	if b1 == 0 {
		goto a
	}
	v = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	ha = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[418])))
	hb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[419])))
	b2 = Fn7009(m, b+308, b+464, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[420]))) = b2
	if b2 == 0 {
		goto a
	}
	aP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[242])))
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[422])))
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[423])))
	b3 = Fn7009(m, b+304, b+464, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[424]))) = b3
	if b3 == 0 {
		goto a
	}
	aQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[242])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[426])))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[427])))
	b4 = Fn7009(m, b+300, b+464, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[428]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	hq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[430])))
	hr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[431])))
	b5 = Fn7009(m, b+296, b+464, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[432]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[242])))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[422])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[434])))
	b6 = Fn7009(m, b+292, b+464, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[435]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hy
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b7
	hz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[437])))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[438])))
	b8 = Fn7009(m, b+288, b+464, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[439]))) = b8
	if b8 == 0 {
		goto a
	}
	L = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[242])))
	hH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[441])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[442])))
	b9 = Fn7009(m, b+284, b+464, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[443]))) = b9
	if b9 == 0 {
		goto a
	}
	N = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[242])))
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[445])))
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[446])))
	ca = Fn7009(m, b+280, b+464, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[447]))) = ca
	if ca == 0 {
		goto a
	}
	p = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hR
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cb
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[449])))
	hV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[450])))
	cc = Fn7009(m, b+276, b+464, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[451]))) = cc
	if cc == 0 {
		goto a
	}
	O = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hW
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cd
	hX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[242])))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[453])))
	h0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[454])))
	ce = Fn7009(m, b+272, b+464, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[455]))) = ce
	if ce == 0 {
		goto a
	}
	P = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[242])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[458])))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[459])))
	cf = Fn7009(m, b+268, b+464, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[460]))) = cf
	if cf == 0 {
		goto a
	}
	aS = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[242])))
	ia = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[462])))
	ib = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[463])))
	cg = Fn7009(m, b+264, b+464, h9, ia, ib, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[464]))) = cg
	if cg == 0 {
		goto a
	}
	aT = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[242])))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[466])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[467])))
	ch = Fn7009(m, b+260, b+464, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[468]))) = ch
	if ch == 0 {
		goto a
	}
	x = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[366])))
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[472])))
	ci = Fn7009(m, b+256, b+464, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[473]))) = ci
	if ci == 0 {
		goto a
	}
	aU = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[242])))
	is = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[422])))
	it = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[475])))
	cj = Fn7009(m, b+252, b+464, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[476]))) = cj
	if cj == 0 {
		goto a
	}
	Q = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[242])))
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[458])))
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[479])))
	ck = Fn7009(m, b+248, b+464, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[480]))) = ck
	if ck == 0 {
		goto a
	}
	R = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242])))
	iE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[482])))
	iF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[483])))
	cl = Fn7009(m, b+244, b+464, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[484]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[242])))
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[486])))
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[487])))
	cm = Fn7009(m, b+240, b+464, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[488]))) = cm
	if cm == 0 {
		goto a
	}
	q = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cn
	iP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[492])))
	iS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[493])))
	co = Fn7009(m, b+236, b+464, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[494]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	iY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[499])))
	iZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[500])))
	cp = Fn7009(m, b+232, b+464, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[501]))) = cp
	if cp == 0 {
		goto a
	}
	aV = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[242])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[503])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[504])))
	cq = Fn7009(m, b+228, b+464, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[505]))) = cq
	if cq == 0 {
		goto a
	}
	T = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i5
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cr
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[508])))
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[509])))
	cs = Fn7009(m, b+224, b+464, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[510]))) = cs
	if cs == 0 {
		goto a
	}
	U = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
	je = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	jf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[513])))
	ct = Fn7009(m, b+220, b+464, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[514]))) = ct
	if ct == 0 {
		goto a
	}
	V = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[242])))
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[517])))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[518])))
	cu = Fn7009(m, b+216, b+464, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[519]))) = cu
	if cu == 0 {
		goto a
	}
	W = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	jq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[521])))
	jr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[522])))
	cv = Fn7009(m, b+212, b+464, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[523]))) = cv
	if cv == 0 {
		goto a
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[242])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[249])))
	jw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[525])))
	cw = Fn7009(m, b+208, b+464, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[526]))) = cw
	if cw == 0 {
		goto a
	}
	aX = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[242])))
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[528])))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[529])))
	cx = Fn7009(m, b+204, b+464, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[530]))) = cx
	if cx == 0 {
		goto a
	}
	aY = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[242])))
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[532])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[533])))
	cy = Fn7009(m, b+200, b+464, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[534]))) = cy
	if cy == 0 {
		goto a
	}
	aZ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[242])))
	jK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[536])))
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[537])))
	cz = Fn7009(m, b+196, b+464, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[538]))) = cz
	if cz == 0 {
		goto a
	}
	r = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jM
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	jN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	jP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[540])))
	jQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[541])))
	cD = Fn7009(m, b+192, b+464, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[542]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[242])))
	jV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[544])))
	jW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[545])))
	cE = Fn7009(m, b+188, b+464, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[546]))) = cE
	if cE == 0 {
		goto a
	}
	i = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j0
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cF
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[550])))
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[551])))
	cG = Fn7009(m, b+184, b+464, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[552]))) = cG
	if cG == 0 {
		goto a
	}
	Y = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[242])))
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[554])))
	ka = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[555])))
	cH = Fn7009(m, b+180, b+464, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[556]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[242])))
	kf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[559])))
	kg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[560])))
	cI = Fn7009(m, b+176, b+464, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[561]))) = cI
	if cI == 0 {
		goto a
	}
	a0 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[242])))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[563])))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[564])))
	cJ = Fn7009(m, b+172, b+464, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[565]))) = cJ
	if cJ == 0 {
		goto a
	}
	aa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[242])))
	kq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[568])))
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[569])))
	cK = Fn7009(m, b+168, b+464, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[570]))) = cK
	if cK == 0 {
		goto a
	}
	ab = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[242])))
	kw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[572])))
	kx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[573])))
	cL = Fn7009(m, b+164, b+464, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[574]))) = cL
	if cL == 0 {
		goto a
	}
	a1 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[242])))
	kB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[576])))
	kC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[577])))
	cM = Fn7009(m, b+160, b+464, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[578]))) = cM
	if cM == 0 {
		goto a
	}
	z = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	kI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[581])))
	kJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[582])))
	cN = Fn7009(m, b+156, b+464, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[583]))) = cN
	if cN == 0 {
		goto a
	}
	ac = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[242])))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[366])))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[585])))
	cO = Fn7009(m, b+152, b+464, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[586]))) = cO
	if cO == 0 {
		goto a
	}
	a2 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[242])))
	kT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[279])))
	kU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[588])))
	cP = Fn7009(m, b+148, b+464, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[589]))) = cP
	if cP == 0 {
		goto a
	}
	ad = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[242])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[591])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[592])))
	cQ = Fn7009(m, b+144, b+464, kY, kZ, k0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[593]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[242])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[596])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[597])))
	cR = Fn7009(m, b+140, b+464, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[598]))) = cR
	if cR == 0 {
		goto a
	}
	ae = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[242])))
	la = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[601])))
	lb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[602])))
	cS = Fn7009(m, b+136, b+464, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[603]))) = cS
	if cS == 0 {
		goto a
	}
	af = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[242])))
	lg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[366])))
	lh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[605])))
	cT = Fn7009(m, b+132, b+464, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[606]))) = cT
	if cT == 0 {
		goto a
	}
	ag = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[242])))
	lm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[608])))
	ln = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[609])))
	cU = Fn7009(m, b+128, b+464, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[610]))) = cU
	if cU == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[242])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[612])))
	ls = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[613])))
	cV = Fn7009(m, b+124, b+464, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[614]))) = cV
	if cV == 0 {
		goto a
	}
	j = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = lw
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cW
	lx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	lz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[618])))
	lA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[619])))
	cX = Fn7009(m, b+120, b+464, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[620]))) = cX
	if cX == 0 {
		goto a
	}
	ah = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[242])))
	lF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[622])))
	lG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[623])))
	cY = Fn7009(m, b+116, b+464, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[624]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[242])))
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[626])))
	lL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[627])))
	cZ = Fn7009(m, b+112, b+464, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[628]))) = cZ
	if cZ == 0 {
		goto a
	}
	ai = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[630])))
	lR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[631])))
	c0 = Fn7009(m, b+108, b+464, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[632]))) = c0
	if c0 == 0 {
		goto a
	}
	d = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lT
	ou = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ou
	lU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[636])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[637])))
	l0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	c1 = Fn7009(m, b+104, b+464, l1, l0, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[639]))) = c1
	if c1 == 0 {
		goto a
	}
	s = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	l9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[622])))
	ma = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[644])))
	c2 = Fn7009(m, b+100, b+464, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[645]))) = c2
	if c2 == 0 {
		goto a
	}
	aj = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[242])))
	mf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[366])))
	mg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[647])))
	c3 = Fn7009(m, b+96, b+464, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[648]))) = c3
	if c3 == 0 {
		goto a
	}
	ak = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[242])))
	ml = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[650])))
	mm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[651])))
	c4 = Fn7009(m, b+92, b+464, mk, ml, mm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[652]))) = c4
	if c4 == 0 {
		goto a
	}
	a6 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[242])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[654])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[655])))
	c5 = Fn7009(m, b+88, b+464, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[656]))) = c5
	if c5 == 0 {
		goto a
	}
	a7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[242])))
	mv = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[658])))
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[659])))
	c6 = Fn7009(m, b+84, b+464, mu, mv, mw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[660]))) = c6
	if c6 == 0 {
		goto a
	}
	A = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	mC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[591])))
	mD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[663])))
	c7 = Fn7009(m, b+80, b+464, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[664]))) = c7
	if c7 == 0 {
		goto a
	}
	k = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = mH
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c8
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	mK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[666])))
	mL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[667])))
	c9 = Fn7009(m, b+76, b+464, mJ, mK, mL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[668]))) = c9
	if c9 == 0 {
		goto a
	}
	a8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[242])))
	mP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[670])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[671])))
	da = Fn7009(m, b+72, b+464, mO, mP, mQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[672]))) = da
	if da == 0 {
		goto a
	}
	al = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[242])))
	mV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[366])))
	mW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[674])))
	db = Fn7009(m, b+68, b+464, mU, mV, mW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[675]))) = db
	if db == 0 {
		goto a
	}
	am = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[242])))
	m1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[458])))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[677])))
	dc = Fn7009(m, b+64, b+464, m0, m1, m2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[678]))) = dc
	if dc == 0 {
		goto a
	}
	an = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[242])))
	m7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[482])))
	m8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[680])))
	dd = Fn7009(m, b+60, b+464, m6, m7, m8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[681]))) = dd
	if dd == 0 {
		goto a
	}
	ao = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
	nd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[528])))
	ne = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[684])))
	de = Fn7009(m, b+56, b+464, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[685]))) = de
	if de == 0 {
		goto a
	}
	g = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	nn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[689])))
	no = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[690])))
	df = Fn7009(m, b+52, b+464, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[691]))) = df
	if df == 0 {
		goto a
	}
	a9 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[242])))
	ns = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[694])))
	nt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[695])))
	dg = Fn7009(m, b+48, b+464, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[696]))) = dg
	if dg == 0 {
		goto a
	}
	ba = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[242])))
	nx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[698])))
	ny = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[699])))
	dh = Fn7009(m, b+44, b+464, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[700]))) = dh
	if dh == 0 {
		goto a
	}
	bb = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[242])))
	nC = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[512])))
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[702])))
	di = Fn7009(m, b+40, b+464, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[703]))) = di
	if di == 0 {
		goto a
	}
	bc = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[242])))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[532])))
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[705])))
	dj = Fn7009(m, b+36, b+464, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[706]))) = dj
	if dj == 0 {
		goto a
	}
	B = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = nK
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dk
	nL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[708])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	nN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[536])))
	nO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[709])))
	dl = Fn7009(m, b+32, b+464, nM, nN, nO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[710]))) = dl
	if dl == 0 {
		goto a
	}
	bd = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[711])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[242])))
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[540])))
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[712])))
	dm = Fn7009(m, b+28, b+464, nR, nS, nT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[713]))) = dm
	if dm == 0 {
		goto a
	}
	be = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[242])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[559])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[715])))
	dn = Fn7009(m, b+24, b+464, nW, nX, nY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[716]))) = dn
	if dn == 0 {
		goto a
	}
	C = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[717])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	n4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[720])))
	n5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[721])))
	do = Fn7009(m, b+20, b+464, n3, n4, n5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[722]))) = do
	if do == 0 {
		goto a
	}
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[723])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[242])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[724])))
	oa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[725])))
	dp = Fn7009(m, b+16, b+464, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[726]))) = dp
	if dp == 0 {
		goto a
	}
	D = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[727])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[242])))
	og = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[729])))
	oh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[730])))
	dq = Fn7009(m, b+12, b+464, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[731]))) = dq
	if dq == 0 {
		goto a
	}
	ap = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[733])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[242])))
	om = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[734])))
	on = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[735])))
	dr = Fn7009(m, b+8, b+464, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[736]))) = dr
	if dr == 0 {
		goto a
	}
	E = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[737])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = op
	ds = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ds
	oq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[738])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	os = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[739])))
	ot = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[740])))
	dt = Fn7009(m, b+4, b+464, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[741]))) = dt
	if dt == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		bg = 0
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	bh = 0
	if dv == bh {
		dy = bh
		goto c
	}
	bg = bh
b:
	m.G0 = b + 512
	return bg
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bg = dy
	goto b
a:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		bg = bj
		goto b
	}
	bi = -1
	dx = dw + bi
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		bg = bi
		goto b
	}
	dy = bi
	goto c
}
