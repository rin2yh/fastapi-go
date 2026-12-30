//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p51"
	"unsafe"
)

func Fn402(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G24
	d = m.G23
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1181(m *base.Module, l0 int32) int32 {
	a := m.M
	var in, b, io, cP, ip, iq, ir, cQ, cR, bS, b5, cS, cT, cU, cV, cW int32
	var cX, b6, is, it, iu, iv, b7, cY, b8, cZ, iw, c0, b9, ix, c1, iy int32
	var c2, c3, c4, c5, c6, c7, c8, ca, y, bo, c9, da, cb, iz, iA, aQ int32
	var bT, ap, iB, iC, db, dc, iD, dd, de, cc, bp, iE, iF, cd, bU, ce int32
	var cf, bV, bW, cg, bX, ch, ci, iG, iH, df, dg, bY, iI, bZ, dh, di int32
	var iJ, dj, dk, iK, aq, dl, iL, dm, dn, iM, do, iN, dp, iO, dq, iP int32
	var dr, iQ, ds, dt, du, cj, dv, dw, iR, iS, iT, dx, iU, dy, iV, iW int32
	var dz, bq, dA, dB, dC, dD, iX, iY, dE, iZ, i0, i1, i2, ck, i3, i4 int32
	var i5, i6, cl, i7, i8, dF, i9, ja, U, cm, jb, jc, jd, je, br, jf int32
	var jg, aR, dG, jh, ji, jj, dH, dI, dJ, jk, dK, jl, ar, dL, jm, dM int32
	var aS, dN, jn, jo, jp, dO, dP, dQ, dR, dS, jq, b0, jr, as, dT, js int32
	var dU, aT, dV, jt, ju, jv, dW, dX, dY, dZ, aU, jw, jx, jy, jz, aV int32
	var bs, jA, jB, jC, cn, d0, aW, jD, jE, jF, d1, d2, d3, d4, d5, co int32
	var jG, jH, z, cp, d6, d7, aX, d8, aY, d9, jI, jJ, jK, ea, eb, aZ int32
	var ec, jL, jM, jN, ed, ee, a0, ef, jO, jP, jQ, eg, eh, ei, ej, ek int32
	var jR, el, jS, at, em, jT, en, a1, eo, jU, jV, jW, ep, eq, er, es int32
	var et, jX, b1, jY, au, eu, jZ, ev, a2, ew, j0, j1, j2, ex, ey, ez int32
	var eA, cq, j3, j4, j5, j6, j7, j8, v, N, V, j9, ka, A, kb, kc int32
	var av, kd, ke, a3, eB, a4, eC, eD, eE, eF, a5, eG, eH, kf, a6, eI int32
	var eJ, a7, eK, eL, eM, eN, kg, a8, eO, eP, a9, eQ, eR, eS, eT, cr int32
	var eU, kh, ki, kj, eV, eW, B, kk, kl, O, km, kn, ko, kp, eX, eY int32
	var eZ, e0, e1, e2, e3, kq, kr, aw, e4, ks, e5, ba, e6, kt, ku, kv int32
	var e7, e8, e9, fa, C, fb, cs, fc, kw, kx, ky, ct, fd, kz, kA, kB int32
	var bt, kC, kD, kE, kF, af, kG, bu, fe, ff, kH, kI, kJ, fg, fh, kK int32
	var kL, bb, cu, fi, kM, ax, fj, ay, fk, fl, fm, fn, fo, fp, fq, W int32
	var fr, kN, kO, kP, kQ, D, fs, ft, kR, kS, kT, fu, fv, kU, kV, kW int32
	var cv, fw, kX, kY, kZ, bv, k0, k1, k2, k3, ag, k4, fx, fy, fz, fA int32
	var fB, fC, bc, fD, fE, fF, fG, fH, fI, k5, k6, k7, fJ, fK, fL, k8 int32
	var k9, bw, la, lb, bd, fM, fN, fO, fP, lc, ld, le, fQ, fR, p, cw int32
	var fS, lf, lg, lh, li, h, fT, bx, fU, lj, lk, ll, fV, fW, lm, ln int32
	var lo, fX, fY, lp, lq, lr, cx, fZ, ls, lt, lu, by, lv, lw, lx, ly int32
	var X, lz, f0, f1, f2, f3, f4, f5, f6, f7, lA, lB, lC, f8, f9, ga int32
	var f, gb, E, gc, lD, lE, lF, gd, ge, lG, lH, lI, gf, gg, lJ, lK int32
	var lL, gh, gi, lM, lN, lO, gj, gk, lP, lQ, lR, gl, gm, lS, lT, lU int32
	var gn, gp, lV, lW, lX, gq, gr, lY, lZ, l1, cy, gs, l2, l3, l4, bz int32
	var l5, l6, l7, l8, w, l9, bA, ma, mb, gt, gu, mc, md, ah, me, gv int32
	var mf, gw, mg, mh, cz, gx, gy, mi, mj, bB, gz, gA, mk, ml, mm, gB int32
	var gC, g, gD, P, gE, mn, mo, mp, gF, gG, mq, mr, ms, gH, gI, mt int32
	var mu, mv, gJ, gK, mw, mx, my, gL, gM, mz, mA, mB, gN, gO, mC, mD int32
	var mE, gP, gQ, mF, mG, mH, gR, gS, mI, mJ, mK, cA, gT, mL, mM, mN int32
	var bC, mO, mP, mQ, mR, x, mS, bD, mT, mU, gU, gV, mV, mW, ai, mX int32
	var gW, mY, gX, mZ, m0, cB, gY, gZ, m1, m2, bE, g0, g1, m3, m4, m5 int32
	var g2, g3, q, cC, az, m6, m7, m8, m9, i, g4, g5, na, nb, nc, g6 int32
	var g7, nd, ne, nf, g8, g9, ng, nh, ni, cD, ha, nj, nk, nl, bF, nm int32
	var nn, no, np, Y, nq, hb, hc, hd, he, hf, hg, hh, hi, nr, ns, nt int32
	var hj, hk, r, cE, hl, nu, nv, nw, nx, j, hm, bG, hn, ny, nz, nA int32
	var ho, hp, nB, nC, nD, hq, hr, nE, nF, nG, cF, hs, nH, nI, nJ, bH int32
	var nK, nL, nM, nN, Z, nO, ht, hu, hv, hw, hx, hy, hz, hA, nP, nQ int32
	var nR, hB, hC, hD, be, hE, hF, nS, nT, nU, hG, hH, F, G, H, cG int32
	var Q, R, S, T, hI, b2, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, k int32
	var l, n, o, bf, bg, bh, bi, bj, hS, aA, aB, cH, s, t, u, hT int32
	var hU, hV, hW, aC, aD, aE, aF, aG, hX, aj, aH, aI, aJ, aK, aL, aM int32
	var hY, hZ, bI, bJ, bK, bL, bM, bN, h0, h1, ak, al, am, an, ao, h2 int32
	var h3, bk, bl, bm, bn, aa, ab, ac, ad, h4, h5, bO, bP, bQ, bR, I int32
	var J, K, L, h6, h7, aN, aO, aP, b3, h8, h9, ia, cI, cJ, ib, ic int32
	var nV, nW, nX, cK, cL, id, ie, ig, ih, c, d, e, nY, ii, nZ, n0 int32
	var cM, ij, b4, n1, ik, il, n2, n3, n4, n5, ae, n6, n7, im, cN, cO int32
	var n8, n9, oa, ob, oc int64
	_, _, _, _, _, _, _, _ = iw, kG, k4, lz, l9, mS, nq, nO
	in = m.G0
	b = in - 256
	m.G0 = b
	io = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[0])))
	if cP == 0 {
		goto aL
	}
	if cP != l0 {
		goto aM
	}
	cN = 0
	cO = b
y:
	m.G0 = cO + 256
	return cN
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aN:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[0]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1]))) = bS
	b5 = 0
	if bS != 0 {
		goto aO
	}
	c = b
	d = b5
	e = 1
a:
	nY = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[0])))
	if ii == 0 {
		goto aP
	}
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	if d^1|base.B2i32(n0 == 0) != 0 {
		b4 = ii
		goto aQ
	}
	cM = m.G1
	Fn1196(m, cM+16553, e, cM+1522)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[0])))
	if ij == 0 {
		ae = c
		goto h
	}
	b4 = ij
aQ:
	n1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[0]))) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ik {
		ae = c
		goto h
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = il
	if il != 0 {
		ae = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	ae = c
h:
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[0])))
	if n7 != 0 {
		goto aR
	}
	im = -1
aS:
	cN = im
	cO = ae
	goto y
aM:
	ip = m.G1
	iq = m.G6
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.Env.PyErr_SetString(m, ir, ip+98613)
	a = m.M
	cN = -1
	cO = b
	goto y
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + 1
aT:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[2]))) = cU
	if cU == 0 {
		c = b
		d = b5
		e = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[3]))) = cW
	if cW == 0 {
		c = b
		d = b5
		e = 1
		goto a
	}
	cX = 0
	b6 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	it = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	iu = m.Env.PyObject_SetAttrString(m, is, b6+82552, it)
	a = m.M
	if !(cX <= iu) {
		c = b
		d = cX
		e = 1
		goto a
	}
	iv = m.G7
	b7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if b7&-65536 == 51314688 {
		goto aU
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b7)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8 + 16558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8 + 45249
	cZ = b + 48
	iw = m.Env.PyOS_snprintf(m, cZ, int32(200), b8+66868, b+cY)
	a = m.M
	c0 = 1
	b9 = 0
	ix = m.Env.PyErr_WarnEx(m, b9, cZ, c0)
	a = m.M
	if ix < b9 {
		c = b
		d = b9
		e = c0
		goto a
	}
aU:
	c1 = 0
	iy = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[4]))) = c2
	if c2 == 0 {
		c = b
		d = c1
		e = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+102944, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[5]))) = c5
	if c5 == 0 {
		c = b
		d = c3
		e = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+102944, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[6]))) = c8
	if c8 == 0 {
		c = b
		d = c6
		e = 1
		goto a
	}
	ca = 0
	y = m.Env.PyBytes_FromStringAndSize(m, ca, int32(1245))
	a = m.M
	if y == ca {
		c = b
		d = ca
		e = 1
		goto a
	}
	bo = y + 16
	c9 = 0
	da = c9
	cb = c9
aV:
	iz = m.G1
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+149056+cb))))
	aQ = da
	bT = iA | 65280
	ap = cb + 1
aW:
	if bT&1 == 0 {
		goto aX
	}
	iB = m.G1
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+149056+ap))))
	*(*uint8)(unsafe.Add(a, uint32(bo+aQ))) = uint8(iC)
	db = 1
	bV = aQ + db
	bW = ap + db
aY:
	if 1245 <= uint32(bV) {
		goto aZ
	}
	if bT&512 == 0 {
		da = bV
		cb = bW
		goto aV
	}
	aQ = bV
	bT = int32(uint32(bT) >> 1)
	ap = bW
	goto aW
aZ:
	if bW != 915 {
		goto a0
	}
	cg = 0
	bX = cg
	ch = cg
	ci = cg
a1:
	iG = m.G1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+148704+bX))))
	df = iH & 31
	dg = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, bo+ch, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	if bY == dg {
		bZ = bY
		goto z
	}
	if uint32(ci) < 14 {
		bZ = bY
		goto z
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bZ = iI
z:
	if bZ != 0 {
		goto a2
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	c = b
	d = 0
	e = 1
	goto a
aX:
	dc = ap + 2
	iD = m.G1
	dd = iD + 149056 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	cc = de & 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto a3
	}
	cd = dc
	bU = bp
	ce = cc
B:
	cf = bU + 3
	if cf == 0 {
		goto a4
	}
	base.MemoryCopy(m, bo+aQ, bo+(aQ-(ce+bU))+-3, cf)
a4:
	bV = cf + aQ
	bW = cd
	goto aY
a3:
	if !(base.I32_extend8_s(bp) < 0) {
		cd = dc
		bU = bp & 31
		ce = bp<<2&384 + cc
		goto B
	}
	iE = m.G1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE+149056+ap+2))))
	cd = ap + 3
	bU = iF
	ce = bp<<7&16256 + cc
	goto B
C:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = b
	d = ig
	e = ih
	goto a
a0:
	nV = m.G1
	nW = m.G6
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	m.Env.PyErr_SetString(m, nX, nV+66037)
	a = m.M
	cK = 0
	cL = 1
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		c = b
		d = cK
		e = cL
		goto a
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		c = b
		d = cK
		e = cL
		goto a
	}
	ig = cK
	ih = cL
	goto C
a5:
	iK = m.G1
	aq = bo + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[7]))) = dl
	if dl == 0 {
		goto i
	}
	iL = m.G1
	dm = 93
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+dm, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[8]))) = dn
	if dn == 0 {
		goto i
	}
	iM = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+186, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[9]))) = do
	if do == 0 {
		goto i
	}
	iN = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+258, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[10]))) = dp
	if dp == 0 {
		goto i
	}
	iO = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+291, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[11]))) = dq
	if dq == 0 {
		goto i
	}
	iP = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+333, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[12]))) = dr
	if dr == 0 {
		goto i
	}
	iQ = m.G1
	ds = m.Env.PyBytes_FromStringAndSize(m, aq+366, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[13]))) = ds
	if ds == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	cj = 140
a6:
	dv = 0
	dw = 1
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR+869572+cj)))
	iT = m.Env.PyObject_Hash(m, iS)
	a = m.M
	if iT == -1 {
		c = b
		d = dv
		e = dw
		goto a
	}
	dx = cj + 4
	if dx != 520 {
		cj = dx
		goto a6
	}
	iU = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[14]))) = dy
	if dy == 0 {
		c = b
		d = dv
		e = dw
		goto a
	}
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV != 0 {
		goto d
	}
	iW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iW
	dz = 1
	bq = m.Env.PyTuple_Pack(m, dz, b)
	a = m.M
	if bq == 0 {
		goto a7
	}
	dA = m.G1
	dB = Fn1182(m, 0, dA+687072, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[15]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		dE = dB
		goto a8
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dD
	if dD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[15])))
	dE = iY
a8:
	if dE != 0 {
		goto E
	}
a7:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ == 0 {
		goto E
	}
	c = b
	d = 1
	e = dz
	goto a
a2:
	iJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iJ+869572+bX+140))) = bZ
	dj = ch + df
	dk = ci + 1
	if dk != 88 {
		bX = bX + 4
		ch = dj
		ci = dk
		goto a1
	}
	goto a5
i:
	cI = 0
	cJ = 1
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ib {
		c = b
		d = cI
		e = cJ
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ic
	if ic == 0 {
		ig = cI
		ih = cJ
		goto C
	}
	c = b
	d = cI
	e = cJ
	goto a
d:
	ia = 1
	c = b
	d = ia
	e = ia
	goto a
E:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 != 0 {
		goto d
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[16])))
	if i2 == 0 {
		goto ba
	}
	ck = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[0])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[18])))
	i6 = m.Env.PyObject_SetAttr(m, i3, i4, i5)
	a = m.M
	if i6 < 0 {
		goto d
	}
ba:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	i7 = m.G1
	i8 = m.Env.PyDict_GetItemString(m, cl, i7+16558)
	a = m.M
	if i8 != 0 {
		goto bb
	}
	dF = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
	ja = m.Env.PyDict_SetItemString(m, cl, dF+16558, i9)
	a = m.M
	if ja < 0 {
		goto d
	}
bb:
	U = m.G1
	cm = m.G9
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22]))) = U + 870060
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23]))) = U + 869976
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24]))) = U + 869916
	jb = Fn1183(m)
	a = m.M
	if jb < 0 {
		goto d
	}
	jc = Fn1184(m)
	a = m.M
	if jc < 0 {
		goto d
	}
	jd = Fn1185(m)
	a = m.M
	if jd < 0 {
		goto d
	}
	je = Fn1186(m)
	a = m.M
	if je < 0 {
		goto d
	}
	br = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[25])))
	aR = Fn1187(m, jg, br, br)
	a = m.M
	if aR == br {
		goto d
	}
	dG = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	ji = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
	jj = m.Env.PyDict_SetItem(m, jh, ji, aR)
	a = m.M
	if jj < 0 {
		hU = aR
		hV = br
		goto F
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	dJ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jk
	dK = 1
	jl = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[27])))
	ar = Fn1187(m, jl, b+48, dK)
	a = m.M
	if ar != 0 {
		goto bc
	}
	c = b
	d = dK
	e = 2
	goto a
q:
	b3 = 1
	if aP == 0 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h8 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h9
	if h9 != 0 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	c = aN
	d = b3
	e = aO
	goto a
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h6 {
		aN = I
		aO = J
		aP = K
		goto q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h7
	if h7 != 0 {
		aN = I
		aO = J
		aP = K
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aN = I
	aO = J
	aP = K
	goto q
r:
	if bR == 0 {
		aN = bO
		aO = bP
		aP = bQ
		goto q
	}
	I = bO
	J = bP
	K = bQ
	L = bR
	goto g
j:
	h4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h4 {
		bO = b
		bP = aa
		bQ = ab
		bR = ad
		goto r
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h5
	if h5 != 0 {
		bO = b
		bP = aa
		bQ = ab
		bR = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	bO = b
	bP = aa
	bQ = ab
	bR = ad
	goto r
o:
	if bm == 0 {
		bO = b
		bP = bk
		bQ = bl
		bR = bn
		goto r
	}
	aa = bk
	ab = bl
	ac = bm
	ad = bn
	goto j
p:
	if am == 0 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h2 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h3
	if h3 != 0 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bk = ak
	bl = al
	bm = an
	bn = ao
	goto o
u:
	h0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h0 {
		ak = bI
		al = bJ
		am = bK
		an = bM
		ao = bN
		goto p
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h1
	if h1 != 0 {
		ak = bI
		al = bJ
		am = bK
		an = bM
		ao = bN
		goto p
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	ak = bI
	al = bJ
	am = bK
	an = bM
	ao = bN
	goto p
m:
	hY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hY {
		goto H
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hZ
	if hZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if aK == 0 {
		ak = aH
		al = aI
		am = aJ
		an = aL
		ao = aM
		goto p
	}
	bI = aH
	bJ = aI
	bK = aJ
	bL = aK
	bM = aL
	bN = aM
	goto u
k:
	hX = 0
	aj = aC
	aH = aD
	aI = aE
	aJ = hX
	aK = hX
	aL = aF
	aM = aG
	goto m
F:
	hW = 0
	aC = hU
	aD = 1
	aE = hV
	aF = hW
	aG = hW
	goto k
bc:
	dL = 2
	jm = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[26])))
	aS = Fn1188(m, ar, dM)
	a = m.M
	if aS == 0 {
		s = ar
		t = dL
		u = br
		goto c
	}
	dN = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	jp = m.Env.PyDict_SetItem(m, jo, dM, aS)
	a = m.M
	if jp < dN {
		k = ar
		l = dL
		n = dN
		o = aS
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dO {
		goto I
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dP
	if dP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dQ {
		goto J
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dR
	if dR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	dS = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	b0 = 1
	jr = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[29])))
	as = Fn1187(m, jr, b+48, b0)
	a = m.M
	if as != 0 {
		goto bd
	}
	c = b
	d = b0
	e = 3
	goto a
c:
	hT = 0
	aC = s
	aD = t
	aE = u
	aF = hT
	aG = hT
	goto k
l:
	cH = 0
	aC = aA
	aD = aB
	aE = cH
	aF = cH
	aG = cH
	goto k
n:
	hS = 0
	aj = bf
	aH = bg
	aI = bh
	aJ = hS
	aK = bi
	aL = hS
	aM = bj
	goto m
b:
	bf = k
	bg = l
	bh = n
	bi = o
	bj = 0
	goto n
bd:
	dT = 3
	js = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[28])))
	aT = Fn1188(m, as, dU)
	a = m.M
	if aT == 0 {
		aA = as
		aB = dT
		goto l
	}
	dV = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	jv = m.Env.PyDict_SetItem(m, ju, dU, aT)
	a = m.M
	if jv < dV {
		k = as
		l = dT
		n = dV
		o = aT
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	dY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	aU = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jw
	n8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n8
	jx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy
	n9 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = n9
	jz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	aV = Fn1187(m, jz, b+48, 7)
	a = m.M
	if aV == 0 {
		c = b
		d = b0
		e = 4
		goto a
	}
	bs = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jA
	oa = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = oa
	jB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jC
	ob = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ob
	cn = 0
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(b+48+cn)))
	aW = Fn1188(m, aV, d0)
	a = m.M
	if aW == 0 {
		goto M
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	jF = m.Env.PyDict_SetItem(m, jE, d0, aW)
	a = m.M
	if jF < 0 {
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	d3 = cn + 4
	if d3 != 28 {
		cn = d3
		goto be
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
O:
	co = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jG
	oc = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = oc
	jH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[38])))
	z = Fn1187(m, jH, b+48, 3)
	a = m.M
	if z != 0 {
		goto bf
	}
	c = b
	d = b0
	e = 6
	goto a
P:
	hR = 0
	aj = hM
	aH = hN
	aI = hO
	aJ = hR
	aK = hP
	aL = hQ
	aM = hR
	goto m
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if e0 == 0 {
		goto s
	}
	e3 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[40])))
	aw = Fn1187(m, kr, b+48, 1)
	a = m.M
	if aw != 0 {
		goto bg
	}
	c = b
	d = 1
	e = 15
	goto a
M:
	eZ = 0
	bf = aV
	bg = 4
	bh = eZ
	bi = aW
	bj = eZ
	goto n
bf:
	cp = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[41])))
	d7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	aX = 6
	d8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	aY = Fn1188(m, z, d8)
	a = m.M
	if aY == 0 {
		aA = z
		aB = aX
		goto l
	}
	d9 = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	jK = m.Env.PyDict_SetItem(m, jJ, d8, aY)
	a = m.M
	if jK < d9 {
		k = z
		l = aX
		n = d9
		o = aY
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
S:
	aZ = Fn1188(m, z, d7)
	a = m.M
	if aZ == 0 {
		aA = z
		aB = aX
		goto l
	}
	ec = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	jN = m.Env.PyDict_SetItem(m, jM, d7, aZ)
	a = m.M
	if jN < ec {
		k = z
		l = aX
		n = ec
		o = aZ
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
T:
	a0 = Fn1188(m, z, d6)
	a = m.M
	if a0 == 0 {
		aA = z
		aB = aX
		goto l
	}
	ef = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	jQ = m.Env.PyDict_SetItem(m, jP, d6, a0)
	a = m.M
	if jQ < ef {
		k = z
		l = aX
		n = ef
		o = a0
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ek = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jR
	el = 1
	jS = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[43])))
	at = Fn1187(m, jS, b+48, el)
	a = m.M
	if at == 0 {
		c = b
		d = el
		e = 7
		goto a
	}
	em = 7
	jT = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[42])))
	a1 = Fn1188(m, at, en)
	a = m.M
	if a1 == 0 {
		aA = at
		aB = em
		goto l
	}
	eo = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	jW = m.Env.PyDict_SetItem(m, jV, en, a1)
	a = m.M
	if jW < eo {
		k = at
		l = em
		n = eo
		o = a1
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	et = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jX
	b1 = 1
	jY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[40])))
	au = Fn1187(m, jY, b+48, b1)
	a = m.M
	if au == 0 {
		c = b
		d = b1
		e = 8
		goto a
	}
	eu = 8
	jZ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[44])))
	a2 = Fn1188(m, au, ev)
	a = m.M
	if a2 == 0 {
		aA = au
		aB = eu
		goto l
	}
	ew = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	j2 = m.Env.PyDict_SetItem(m, j1, ev, a2)
	a = m.M
	if j2 < ew {
		k = au
		l = eu
		n = ew
		o = a2
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	cq = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[45])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	j6 = m.Env.PyDict_SetItem(m, j3, j4, j5)
	a = m.M
	if !(0 <= j6) {
		c = b
		d = b1
		e = 10
		goto a
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[47])))
	v = Fn1189(m, j8)
	a = m.M
	if v == 0 {
		c = b
		d = b1
		e = 12
		goto a
	}
	N = 0
	V = 12
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[48])))
	A = Fn1189(m, ka)
	a = m.M
	if A == N {
		s = v
		t = V
		u = N
		goto c
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[33])))
	av = Fn1189(m, kc)
	a = m.M
	if av == 0 {
		k = v
		l = V
		n = N
		o = A
		goto b
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[31])))
	a3 = Fn1189(m, ke)
	a = m.M
	if a3 == 0 {
		eB = 0
		aj = v
		aH = V
		aI = N
		aJ = av
		aK = A
		aL = eB
		aM = eB
		goto m
	}
	a4 = Fn1190(m, av, a3)
	a = m.M
	if a4 == 0 {
		aj = v
		aH = V
		aI = N
		aJ = av
		aK = A
		aL = a3
		aM = 0
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = Fn1191(m, b+48, 1)
	a = m.M
	if a5 == 0 {
		bf = v
		bg = V
		bh = N
		bi = A
		bj = a4
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	kf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a6 == 0 {
		hM = v
		hN = V
		hO = N
		hP = A
		hQ = a5
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eI {
		goto ad
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eJ
	if eJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ad:
	a7 = Fn1190(m, A, a6)
	a = m.M
	if a7 == 0 {
		bf = v
		bg = V
		bh = N
		bi = A
		bj = a6
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	kg = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		aC = v
		aD = V
		aE = N
		aF = a7
		aG = 0
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eO {
		goto ag
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eP
	if eP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	a9 = Fn1190(m, v, a8)
	a = m.M
	if a9 == 0 {
		aC = v
		aD = V
		aE = N
		aF = 0
		aG = a8
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ai:
	cr = 0
	eU = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	ki = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[49])))
	kj = m.Env.PyDict_SetItem(m, kh, ki, a9)
	a = m.M
	if !(cr <= kj) {
		aa = 12
		ab = 0
		ac = a9
		ad = cr
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eV {
		goto aj
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eW
	if eW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	B = 1
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[30])))
	O = Fn1189(m, kl)
	a = m.M
	if O == 0 {
		c = b
		d = B
		e = 14
		goto a
	}
	km = m.G23
	if O == km {
		goto ak
	}
	kn = m.G24
	if O == kn {
		goto ak
	}
	ko = m.G5
	if O != ko {
		goto bh
	}
ak:
	kp = m.G23
	e0 = base.B2i32(O == kp)
	goto Q
bh:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if eX <= eY {
		e0 = eY
		goto Q
	}
	bk = 14
	bl = eX
	bm = O
	bn = 0
	goto o
s:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bi
	}
	c = b
	d = B
	e = 18
	goto a
bg:
	e4 = 15
	ks = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[39])))
	ba = Fn1188(m, aw, e5)
	a = m.M
	if ba == 0 {
		aa = e4
		ab = 0
		ac = aw
		ad = cr
		goto j
	}
	e6 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	kv = m.Env.PyDict_SetItem(m, ku, e5, ba)
	a = m.M
	if !(e6 <= kv) {
		aa = e4
		ab = e6
		ac = aw
		ad = ba
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e7 {
		goto al
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8
	if e8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	e9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e9 {
		goto s
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fa
	if fa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto s
bi:
	fb = 0
	cs = 18
	fc = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[50])))
	kx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[31])))
	ky = m.Env.PyDict_SetItem(m, C, kw, kx)
	a = m.M
	if !(fb <= ky) {
		aa = cs
		ab = 0
		ac = C
		ad = fb
		goto j
	}
	ct = 0
	fd = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[51])))
	kA = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[52])))
	kB = m.Env.PyDict_SetItem(m, C, kz, kA)
	a = m.M
	if !(ct <= kB) {
		aa = cs
		ab = ct
		ac = C
		ad = 0
		goto j
	}
	bt = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[53])))
	kD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[54])))
	kE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	kF = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[55])))
	af = Fn1192(m, bt+686960, kC, kD, kE, kF)
	a = m.M
	if af == 0 {
		aa = cs
		ab = ct
		ac = C
		ad = 0
		goto j
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = C
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	fe = 0
	ff = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[53])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, af)
	a = m.M
	if !(fe <= kJ) {
		I = b
		J = 18
		K = fe
		L = af
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fg {
		goto am
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fh
	if fh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[26])))
	bb = Fn1189(m, kL)
	a = m.M
	if bb == 0 {
		c = b
		d = B
		e = 22
		goto a
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	fi = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	ax = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[56])))
	if ax == cu {
		fo = bb
		goto bj
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj + 1
bk:
	ay = m.Env.PyObject_Vectorcall(m, bb, b+52, int32(-2147483648), ax)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	fm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fm {
		goto ao
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fn
	if fn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	if ay != 0 {
		goto bl
	}
	fo = 0
bj:
	fp = 0
	ak = 22
	al = fp
	am = fo
	an = cu
	ao = fp
	goto p
bl:
	fq = 22
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		aA = ay
		aB = fq
		goto l
	}
	fr = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[57])))
	kP = m.G5
	kQ = m.Env.PyDict_SetItem(m, W, kO, kP)
	a = m.M
	if kQ < fr {
		goto ap
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		goto ap
	}
	fs = 0
	ft = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[50])))
	kS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	kT = m.Env.PyDict_SetItem(m, D, kR, kS)
	a = m.M
	if kT < fs {
		b2 = fs
		goto t
	}
	fu = 0
	fv = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[57])))
	kV = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[58])))
	kW = m.Env.PyDict_SetItem(m, D, kU, kV)
	a = m.M
	if kW < fu {
		b2 = fu
		goto t
	}
	cv = 0
	fw = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[51])))
	kY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[31])))
	kZ = m.Env.PyDict_SetItem(m, D, kX, kY)
	a = m.M
	if kZ < cv {
		b2 = cv
		goto t
	}
	bv = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[59])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[54])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[60])))
	ag = Fn1192(m, bv+686976, k0, k1, k2, k3)
	a = m.M
	if ag == 0 {
		b2 = cv
		goto t
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = W
	fx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fx {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fx + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = D
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fy + 1
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		goto ar
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	if fC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	bc = Fn1193(m, ay, b+52, -2147483647)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
as:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if bc != 0 {
		goto bo
	}
	c = b
	d = B
	e = 22
	goto a
au:
	hL = 0
	aj = ay
	aH = fq
	aI = hJ
	aJ = W
	aK = hL
	aL = hL
	aM = hK
	goto m
ap:
	hJ = fr
	hK = 0
	goto au
t:
	hJ = D
	hK = b2
	goto au
bo:
	fH = 0
	fI = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[59])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, bc)
	a = m.M
	if !(fH <= k7) {
		I = b
		J = 22
		K = fH
		L = bc
		goto g
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fJ {
		goto av
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fK
	if fK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	fL = 33
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[34])))
	bw = Fn1189(m, k9)
	a = m.M
	if bw == 0 {
		c = b
		d = B
		e = fL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lb
	bd = Fn1193(m, bw, b+52, -2147483647)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aw:
	if bd == 0 {
		c = b
		d = B
		e = fL
		goto a
	}
	fO = 0
	fP = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	ld = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[61])))
	le = m.Env.PyDict_SetItem(m, lc, ld, bd)
	a = m.M
	if !(fO <= le) {
		I = b
		J = 33
		K = fO
		L = bd
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		goto ax
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fR
	if fR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ax:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		c = b
		d = B
		e = 36
		goto a
	}
	cw = 0
	fS = 36
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[57])))
	lh = m.G5
	li = m.Env.PyDict_SetItem(m, p, lg, lh)
	a = m.M
	if li < cw {
		I = b
		J = fS
		K = cw
		L = p
		goto g
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		I = b
		J = fS
		K = cw
		L = p
		goto g
	}
	fT = 0
	bx = 36
	fU = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[50])))
	lk = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[62])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fT {
		Q = bx
		R = fT
		S = h
		T = p
		goto e
	}
	fV = 0
	fW = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[63])))
	ln = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < fV {
		Q = bx
		R = fV
		S = h
		T = p
		goto e
	}
	fX = 0
	fY = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[57])))
	lq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[58])))
	lr = m.Env.PyDict_SetItem(m, h, lp, lq)
	a = m.M
	if lr < fX {
		Q = bx
		R = fX
		S = h
		T = p
		goto e
	}
	cx = 0
	fZ = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[51])))
	lt = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[61])))
	lu = m.Env.PyDict_SetItem(m, h, ls, lt)
	a = m.M
	if lu < cx {
		Q = bx
		R = cx
		S = h
		T = p
		goto e
	}
	by = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[64])))
	lw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	lx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	ly = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[65])))
	X = Fn1192(m, by+686992, lv, lw, lx, ly)
	a = m.M
	if X == 0 {
		Q = bx
		R = cx
		S = h
		T = p
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = p
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f0 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = h
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f1 + 1
bq:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f2 {
		goto ay
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f3
	if f3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f4 {
		goto az
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	f6 = 0
	f7 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[64])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, X)
	a = m.M
	if f6 <= lC {
		goto br
	}
	f8 = 0
	aC = X
	aD = 36
	aE = f6
	aF = f8
	aG = f8
	goto k
e:
	hI = 0
	bI = Q
	bJ = hI
	bK = R
	bL = S
	bM = hI
	bN = T
	goto u
br:
	f9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f9 {
		goto aA
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ga
	if ga != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	f = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if f == 0 {
		c = b
		d = B
		e = 41
		goto a
	}
	gb = 0
	E = 41
	gc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[50])))
	lE = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[62])))
	lF = m.Env.PyDict_SetItem(m, f, lD, lE)
	a = m.M
	if lF < gb {
		s = f
		t = E
		u = gb
		goto c
	}
	gd = 0
	ge = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[66])))
	lH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[67])))
	lI = m.Env.PyDict_SetItem(m, f, lG, lH)
	a = m.M
	if lI < gd {
		s = f
		t = E
		u = gd
		goto c
	}
	gf = 0
	gg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[68])))
	lK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[52])))
	lL = m.Env.PyDict_SetItem(m, f, lJ, lK)
	a = m.M
	if lL < gf {
		s = f
		t = E
		u = gf
		goto c
	}
	gh = 0
	gi = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[69])))
	lN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[52])))
	lO = m.Env.PyDict_SetItem(m, f, lM, lN)
	a = m.M
	if lO < gh {
		s = f
		t = E
		u = gh
		goto c
	}
	gj = 0
	gk = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[70])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[36])))
	lR = m.Env.PyDict_SetItem(m, f, lP, lQ)
	a = m.M
	if lR < gj {
		s = f
		t = E
		u = gj
		goto c
	}
	gl = 0
	gm = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[71])))
	lT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[72])))
	lU = m.Env.PyDict_SetItem(m, f, lS, lT)
	a = m.M
	if lU < gl {
		s = f
		t = E
		u = gl
		goto c
	}
	gn = 0
	gp = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[73])))
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[74])))
	lX = m.Env.PyDict_SetItem(m, f, lV, lW)
	a = m.M
	if lX < gn {
		s = f
		t = E
		u = gn
		goto c
	}
	gq = 0
	gr = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[57])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[58])))
	l1 = m.Env.PyDict_SetItem(m, f, lY, lZ)
	a = m.M
	if l1 < gq {
		s = f
		t = E
		u = gq
		goto c
	}
	cy = 0
	gs = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[51])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[61])))
	l4 = m.Env.PyDict_SetItem(m, f, l2, l3)
	a = m.M
	if l4 < cy {
		s = f
		t = E
		u = cy
		goto c
	}
	bz = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[76])))
	w = Fn1192(m, bz+687008, l5, l6, l7, l8)
	a = m.M
	if w == 0 {
		s = f
		t = E
		u = cy
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bA = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[77])))
	gt = m.Env.PyObject_CallObject(m, mb, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = gt
	if gt == bA {
		k = f
		l = E
		n = bA
		o = w
		goto b
	}
	gu = 49
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[25])))
	ah = Fn1189(m, md)
	a = m.M
	if ah == 0 {
		k = f
		l = gu
		n = bA
		o = w
		goto b
	}
	me = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[78])))
	mf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if gw == 0 {
		goto bs
	}
	mg = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ah, gv)
	a = m.M
	cz = mg
bt:
	if cz == 0 {
		bf = f
		bg = gu
		bh = bA
		bi = w
		bj = ah
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gx {
		goto aB
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gy
	if gy != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = f
	mi = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(mi)+8)) = cz
	mj = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = mj + 527
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	if bB == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	gz = 0
	gA = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	ml = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[75])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, w)
	a = m.M
	if gz <= mm {
		goto bu
	}
	F = 41
	G = gz
	H = w
f:
	cG = 0
	bI = F
	bJ = cG
	bK = G
	bL = H
	bM = cG
	bN = cG
	goto u
bs:
	mh = m.Env.PyObject_GetAttr(m, ah, gv)
	a = m.M
	cz = mh
	goto bt
bu:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto aC
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	g = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if g == 0 {
		c = b
		d = B
		e = 63
		goto a
	}
	gD = 0
	P = 63
	gE = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[50])))
	mo = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[62])))
	mp = m.Env.PyDict_SetItem(m, g, mn, mo)
	a = m.M
	if mp < gD {
		F = P
		G = gD
		H = g
		goto f
	}
	gF = 0
	gG = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[79])))
	mr = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[42])))
	ms = m.Env.PyDict_SetItem(m, g, mq, mr)
	a = m.M
	if ms < gF {
		F = P
		G = gF
		H = g
		goto f
	}
	gH = 0
	gI = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[68])))
	mu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[52])))
	mv = m.Env.PyDict_SetItem(m, g, mt, mu)
	a = m.M
	if mv < gH {
		F = P
		G = gH
		H = g
		goto f
	}
	gJ = 0
	gK = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[69])))
	mx = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[52])))
	my = m.Env.PyDict_SetItem(m, g, mw, mx)
	a = m.M
	if my < gJ {
		F = P
		G = gJ
		H = g
		goto f
	}
	gL = 0
	gM = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[70])))
	mA = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[36])))
	mB = m.Env.PyDict_SetItem(m, g, mz, mA)
	a = m.M
	if mB < gL {
		F = P
		G = gL
		H = g
		goto f
	}
	gN = 0
	gO = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[71])))
	mD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[72])))
	mE = m.Env.PyDict_SetItem(m, g, mC, mD)
	a = m.M
	if mE < gN {
		F = P
		G = gN
		H = g
		goto f
	}
	gP = 0
	gQ = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[73])))
	mG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	mH = m.Env.PyDict_SetItem(m, g, mF, mG)
	a = m.M
	if mH < gP {
		F = P
		G = gP
		H = g
		goto f
	}
	gR = 0
	gS = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[57])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[58])))
	mK = m.Env.PyDict_SetItem(m, g, mI, mJ)
	a = m.M
	if mK < gR {
		F = P
		G = gR
		H = g
		goto f
	}
	cA = 0
	gT = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[51])))
	mM = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[61])))
	mN = m.Env.PyDict_SetItem(m, g, mL, mM)
	a = m.M
	if mN < cA {
		F = P
		G = cA
		H = g
		goto f
	}
	bC = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[80])))
	mP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[54])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	mR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[81])))
	x = Fn1192(m, bC+687024, mO, mP, mQ, mR)
	a = m.M
	if x == 0 {
		F = P
		G = cA
		H = g
		goto f
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bD = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[77])))
	gU = m.Env.PyObject_CallObject(m, mU, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = gU
	gV = 63
	if gU == bD {
		k = x
		l = gV
		n = bD
		o = g
		goto b
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[25])))
	ai = Fn1189(m, mW)
	a = m.M
	if ai == 0 {
		bf = x
		bg = 71
		bh = bD
		bi = g
		bj = 0
		goto n
	}
	mX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[78])))
	mY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if gX == 0 {
		goto bv
	}
	mZ = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ai, gW)
	a = m.M
	cB = mZ
bw:
	if cB != 0 {
		goto bx
	}
	hM = x
	hN = 71
	hO = bD
	hP = g
	hQ = ai
	goto P
bv:
	m0 = m.Env.PyObject_GetAttr(m, ai, gW)
	a = m.M
	cB = m0
	goto bw
bx:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aD
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = g
	m1 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(m1)+8)) = cB
	m2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = m2 + 528
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
	if bE == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	g0 = 0
	g1 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	m4 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[80])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, x)
	a = m.M
	if m5 < g0 {
		s = x
		t = gV
		u = g0
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = B
		e = 85
		goto a
	}
	cC = 0
	az = 85
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[82])))
	m8 = m.G5
	m9 = m.Env.PyDict_SetItem(m, q, m7, m8)
	a = m.M
	if m9 < cC {
		s = q
		t = az
		u = cC
		goto c
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		s = q
		t = az
		u = cC
		goto c
	}
	g4 = 0
	g5 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[50])))
	nb = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[31])))
	nc = m.Env.PyDict_SetItem(m, i, na, nb)
	a = m.M
	if nc < g4 {
		k = q
		l = az
		n = g4
		o = i
		goto b
	}
	g6 = 0
	g7 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[82])))
	ne = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[58])))
	nf = m.Env.PyDict_SetItem(m, i, nd, ne)
	a = m.M
	if nf < g6 {
		k = q
		l = az
		n = g6
		o = i
		goto b
	}
	g8 = 0
	g9 = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[83])))
	nh = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[31])))
	ni = m.Env.PyDict_SetItem(m, i, ng, nh)
	a = m.M
	if ni < g8 {
		k = q
		l = az
		n = g8
		o = i
		goto b
	}
	cD = 0
	ha = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[51])))
	nk = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[84])))
	nl = m.Env.PyDict_SetItem(m, i, nj, nk)
	a = m.M
	if nl < cD {
		k = q
		l = az
		n = cD
		o = i
		goto b
	}
	bF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[85])))
	nn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[54])))
	no = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	np = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[86])))
	Y = Fn1192(m, bF+687040, nm, nn, no, np)
	a = m.M
	if Y == 0 {
		k = q
		l = az
		n = cD
		o = i
		goto b
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = q
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hb + 1
by:
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bz:
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		goto aF
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	hh = 0
	hi = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
	ns = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[85])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, Y)
	a = m.M
	if !(hh <= nt) {
		I = b
		J = 85
		K = hh
		L = Y
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aH
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = b
		d = B
		e = 90
		goto a
	}
	cE = 0
	hl = 90
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[82])))
	nw = m.G5
	nx = m.Env.PyDict_SetItem(m, r, nv, nw)
	a = m.M
	if nx < cE {
		I = b
		J = hl
		K = cE
		L = r
		goto g
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		I = b
		J = hl
		K = cE
		L = r
		goto g
	}
	hm = 0
	bG = 90
	hn = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[50])))
	nz = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[31])))
	nA = m.Env.PyDict_SetItem(m, j, ny, nz)
	a = m.M
	if nA < hm {
		Q = bG
		R = hm
		S = j
		T = r
		goto e
	}
	ho = 0
	hp = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[82])))
	nC = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[58])))
	nD = m.Env.PyDict_SetItem(m, j, nB, nC)
	a = m.M
	if nD < ho {
		Q = bG
		R = ho
		S = j
		T = r
		goto e
	}
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[87])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[31])))
	nG = m.Env.PyDict_SetItem(m, j, nE, nF)
	a = m.M
	if nG < hq {
		Q = bG
		R = hq
		S = j
		T = r
		goto e
	}
	cF = 0
	hs = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[51])))
	nI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[52])))
	nJ = m.Env.PyDict_SetItem(m, j, nH, nI)
	a = m.M
	if nJ < cF {
		Q = bG
		R = cF
		S = j
		T = r
		goto e
	}
	bH = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[88])))
	nL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	nM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	nN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[89])))
	Z = Fn1192(m, bH+687056, nK, nL, nM, nN)
	a = m.M
	if Z == 0 {
		Q = bG
		R = cF
		S = j
		T = r
		goto e
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = r
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ht {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ht + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = j
	hu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hu + 1
bB:
	hv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hv {
		goto aI
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hw
	if hw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hx {
		goto aJ
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hy
	if hy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aJ:
	hz = 0
	hA = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	nQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[88])))
	nR = m.Env.PyDict_SetItem(m, nP, nQ, Z)
	a = m.M
	if !(hz <= nR) {
		hB = 0
		aC = Z
		aD = 90
		aE = hz
		aF = hB
		aG = hB
		goto k
	}
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto d
	}
	hE = 0
	hF = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	nT = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[90])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, be)
	a = m.M
	if nU < hE {
		hU = be
		hV = hE
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hG {
		ae = b
		goto h
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hH
	if hH != 0 {
		ae = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = b
	goto h
aP:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		ae = c
		goto h
	}
	n3 = m.G1
	n4 = m.G3
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	m.Env.PyErr_SetString(m, n5, n3+16553)
	a = m.M
	ae = c
	goto h
aR:
	im = 0
	goto aS
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, ii, ij, ik, il, cA, cB int64
	var im, b, bK, in, bL, bM, cC, bN, cD, bO, cE, bP, cF, io, ip, cG int32
	var iq, cH, ir, cI, bb, cJ, is, cK, it, cL, bc, iu, bQ, iv, bR, bd int32
	var cM, cN, be, cO, bS, bT, bU, cP, bV, cQ, iw, cR, ix, cS, bW, iy int32
	var cT, iz, cU, aS, iA, cV, cW, iB, iC, iD, C, W, iE, c, bX, iF int32
	var cX, iG, cY, iH, iI, z, bY, iJ, cZ, c0, X, iK, c1, c2, iL, iM int32
	var c3, h, iN, c4, c5, Y, c6, c7, c8, bf, iO, Z, c9, iP, bg, bZ int32
	var da, db, dc, dd, aT, aq, de, df, dg, aU, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, bh, iQ, b0, aa, iR, dr, b1, ds, b2, dt, iS, ab int32
	var n, o, iT, du, iU, dv, iV, iW, r, b3, iX, iY, iZ, i0, i1, dw int32
	var dx, i2, i3, b4, dy, dz, aV, dA, dB, dC, dD, bi, i4, i5, aW, dE int32
	var dF, i6, dG, i7, dH, i8, i9, ac, ja, dI, jb, jc, dJ, dK, dL, bj int32
	var jd, je, jf, jg, dM, dN, dO, dP, bk, jh, ji, ar, dQ, dR, b5, jj int32
	var dS, jk, dT, jl, jm, ad, b6, dU, dV, dW, dX, dY, dZ, d0, jn, jo int32
	var as, d1, d2, d3, jp, d4, d5, jq, jr, ae, d6, d7, d8, d9, js, ea int32
	var jt, eb, ju, jv, af, ec, ed, ee, ef, eg, eh, ei, ej, jw, ek, jx int32
	var el, jy, jz, s, em, en, eo, ep, jA, jB, bl, eq, b7, er, es, et int32
	var eu, ev, jC, ew, jD, ex, jE, jF, t, ey, b8, ez, eA, jG, jH, jI int32
	var jJ, eB, aX, bm, aY, eC, eD, eE, ag, bn, jK, jL, aZ, eF, eG, eH int32
	var eI, bo, eJ, eK, jM, jN, eL, bp, jO, jP, jQ, jR, a0, bq, eM, eN int32
	var eO, eP, jS, b9, jT, a1, eQ, eR, jU, jV, jW, eS, ca, eT, I, jX int32
	var jY, at, au, eU, eV, cb, cc, eW, eX, J, br, ah, bs, eY, av, eZ int32
	var e0, cd, e1, e2, e3, i, e4, e5, e6, ce, jZ, A, cf, e7, e8, j0 int32
	var j1, K, e9, fa, j2, fb, j3, fc, j4, j5, ai, fd, fe, ff, fg, fh int32
	var fi, j6, cg, j7, a2, fj, fk, j8, j9, ka, fl, fm, fn, D, kb, kc int32
	var ch, ci, fo, fp, fq, fr, a3, aw, fs, ft, fu, ax, fv, fw, fx, fy int32
	var fz, bt, d, fA, fB, fC, fD, kd, a4, ke, fE, kf, kg, kh, ki, kj int32
	var cj, fF, fG, kk, kl, ay, fH, fI, fJ, fK, km, fL, kn, fM, ko, kp int32
	var u, fN, fO, kq, kr, bu, fP, ck, fQ, fR, fS, fT, fU, ks, fV, kt int32
	var fW, ku, kv, v, fX, kw, kx, ky, kz, fY, fZ, f0, f1, f2, f3, f4 int32
	var kA, kB, az, f5, f6, f7, f8, cl, cm, cn, co, cp, L, N, O, P int32
	var cq, cr, cs, Q, aA, aj, ak, f9, aB, aC, kC, ga, gb, p, q, gc int32
	var kD, kE, a5, gd, ge, gf, gg, kF, gh, kG, gi, kH, kI, l, ct, gj int32
	var kJ, kK, aD, cu, gk, gl, gm, kL, kM, kN, kO, kP, kQ, kR, kS, gn int32
	var gp, kT, al, aE, gq, gr, gs, kU, gt, kV, gu, kW, kX, gv, gw, gx int32
	var gy, kY, gz, kZ, gA, k0, k1, w, gB, gC, gD, k2, k3, a6, gE, cv int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, k4, gS, k5 int32
	var gT, k6, e, f, g, gU, k7, k8, gV, k9, la, lb, lc, aF, gW, gX int32
	var gY, gZ, cw, g0, g1, g2, g3, g4, aG, aH, aI, aJ, g5, g6, ld, R int32
	var S, T, le, aK, cx, lf, x, j, k, U, g7, g8, g9, bv, ha, hb int32
	var hc, aL, aM, E, aN, lg, hd, lh, li, lj, he, lk, ll, lm, ln, y int32
	var hf, hg, hh, hi, lo, lp, lq, lr, ls, cy, hj, hk, lt, bw, am, hl int32
	var bx, hm, hn, ho, hp, hq, hr, F, G, H, by, hs, ht, V, aO, a7 int32
	var a8, bz, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var bA, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, an, ao, ap, hS, hT int32
	var hU, aP, B, aQ, aR, hV, hW, hX, hY, bB, hZ, h0, bC, h1, h2, bD int32
	var h3, h4, bE, h5, h6, h7, bF, lu, lv, lw, bG, h8, h9, bH, ia, ib int32
	var bI, ic, id, bJ, ie, ig, ih, a9, ba int32
	var lx, ly, lz float64
	_, _, _ = iA, iD, lw
	cz = 0
	im = m.G0
	b = im - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	bK = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	ii = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	if l3 == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto q
	}
	if bL == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 4884
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 21592
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bh
	}
	cV = aS + 4913
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 2 {
		goto bj
	}
	cW = 4
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	iB = m.G15
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aS+102398, b)
	a = m.M
m:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH == 0 {
		goto r
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ia {
		goto r
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ib
	if ib != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
r:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto s
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ic {
		goto s
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = id
	if id != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ == 0 {
		goto t
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ie {
		goto t
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ig
	if ig != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
t:
	ih = m.G1
	Fn3449(m, ih+4872, 137, ih+2393)
	a = m.M
	a9 = 0
	ba = b
n:
	m.G0 = ba + 128
	return a9
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bG == 0 {
		goto m
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h8 {
		goto m
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h9
	if h9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF + 4884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF + 21592
	lu = m.G15
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bF+102398, b+32)
	a = m.M
	goto q
i:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	iF = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[94])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cY == bX {
		goto bl
	}
	iH = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	z = iH
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto bn
	}
	bY = 0
	V = bY
	aO = b
	a7 = bY
	a8 = bY
o:
	bz = *(*int32)(unsafe.Add(a, uint32(aO)+120))
	if bz == 0 {
		goto u
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hu {
		goto u
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hv
	if hv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if V == 0 {
		goto v
	}
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hw {
		goto v
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hx
	if hx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	hy = m.G1
	Fn3449(m, hy+4872, 150, hy+2393)
	a = m.M
	aP = 0
	B = aO
	aQ = a7
	aR = a8
ak:
	if aR == 0 {
		goto w
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		goto w
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hW
	if hW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hX {
		goto x
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hY
	if hY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if bB == 0 {
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hZ {
		goto y
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h0
	if h0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if bC == 0 {
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h1 {
		goto z
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = h2
	if h2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if bD == 0 {
		goto A
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h3 {
		goto A
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = h4
	if h4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
A:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if bE == 0 {
		a9 = aP
		ba = B
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h5 {
		a9 = aP
		ba = B
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h6
	if h6 != 0 {
		a9 = aP
		ba = B
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a9 = aP
	ba = B
	goto n
ae:
	bR = 0
	switch l2 + -2 {
	case 0:
		bS = bR
		bT = bR
		goto al
	case 1:
		cN = bR
		goto am
	case 2:
		goto bo
	default:
		goto bg
	}
af:
	io = m.G1
	ip = Fn3504(m, l3, l1+l2<<2, b+64, b+96, l2, bL, io+4884)
	a = m.M
	if ip < 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cG != 0 {
		bb = cG
		goto bp
	}
	iq = m.G23
	cH = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < cH {
		goto bq
	}
	ir = m.G23
	*(*int32)(unsafe.Add(a, uint32(ir))) = cH + 1
bq:
	cI = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	bb = cI
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cJ != 0 {
		bc = cJ
		goto br
	}
	is = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < cK {
		goto bs
	}
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(it))) = cK + 1
bs:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	bc = cL
br:
	if 1 < uint32(l2) {
		C = bb
		W = bc
		goto i
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if iu == 0 {
		h7 = l2
		goto aj
	}
	bQ = l2 + 1
	if bQ == 2 {
		C = bb
		W = bc
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+96+bQ<<2)))
	if iv == 0 {
		h7 = bQ
		goto aj
	}
	C = bb
	W = bc
	goto i
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cF {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cF + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	goto af
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	goto ag
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	goto ah
bf:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	goto ai
al:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cQ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cQ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	if bS != 0 {
		bW = bS
		goto bz
	}
	iw = m.G23
	cR = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < cR {
		goto bA
	}
	ix = m.G23
	*(*int32)(unsafe.Add(a, uint32(ix))) = cR + 1
bA:
	cS = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	bW = cS
bz:
	if bT != 0 {
		C = bW
		W = bT
		goto i
	}
	iy = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < cT {
		goto bB
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = cT + 1
bB:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	C = bW
	W = cU
	goto i
am:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cO + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bS = be
	bT = cN
	goto al
bo:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	cN = bd
	goto am
bh:
	cV = aS + 5666
	goto bi
bj:
	cW = 2
	goto bk
bl:
	iI = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	z = iI
	goto bm
e:
	hS = m.G5
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < hT {
		aP = hS
		B = an
		aQ = ao
		aR = ap
		goto ak
	}
	hU = m.G5
	*(*int32)(unsafe.Add(a, uint32(hU))) = hT + 1
	aP = hU
	B = an
	aQ = ao
	aR = ap
	goto ak
an:
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	an = b
	ao = hP
	ap = hQ
	goto e
bE:
	if aL == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
B:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hB
	if aM == hB {
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hC {
		goto C
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hD
	if hD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hE
	if E == hE {
		goto D
	}
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto D
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hG
	if hG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	hH = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = ab
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hI
	if bA == hI {
		goto E
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hJ {
		goto E
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hK
	if hK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto F
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		an = b
		ao = j
		ap = k
		goto e
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hN {
		an = b
		ao = j
		ap = k
		goto e
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hO
	if hO != 0 {
		an = b
		ao = j
		ap = k
		goto e
	}
	hP = j
	hQ = k
	hR = n
	goto an
bn:
	iJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[95])))
	X = m.Env.X_PyType_Lookup(m, cZ, c0)
	a = m.M
	if X == 0 {
		goto bF
	}
	iK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(iK)+136))
	if c1 != 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c2 {
		h = X
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c2 + 1
	h = X
ao:
	iN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[96])))
	Y = m.Env.X_PyType_Lookup(m, c4, c5)
	a = m.M
	if Y == 0 {
		goto bH
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	if c7 != 0 {
		goto bI
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	Z = Y
	c9 = c6
bK:
	iP = m.G28
	if c9 == iP {
		goto bL
	}
	aT = Z
	aq = 0
	de = b + 68
	df = -2147483648
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aU = Fn3463(m, aT, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	if aq == dg {
		goto G
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		goto G
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	if di != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	dj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dj {
		goto ap
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dk
	if dk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	if aU == dl {
		goto H
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dq = b + 68
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	b0 = iQ
bN:
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	if aa == 0 {
		goto bO
	}
	iR = m.G5
	if aa != iR {
		goto bP
	}
bO:
	dr = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if dr != 0 {
		b0 = dr
		goto bN
	}
	b1 = 0
	ab = b1
	n = b1
	o = b1
bQ:
	iT = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[97])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dv == 0 {
		goto bR
	}
	iV = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	r = iV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	b3 = 0
	if r != 0 {
		goto bT
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = iX
	j = 0
	k = b3
	U = 151
d:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g7
	if x == g7 {
		goto I
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto I
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto J
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto J
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hb
	if hb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	hc = m.G1
	Fn3449(m, hc+4872, U, hc+2393)
	a = m.M
	Fn3450(m, bh, b+120, b+124, b+116)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aN = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aN == 0 {
		am = E
		goto K
	}
	lg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(lg)+64))
	if hd != 0 {
		goto bU
	}
	lh = m.Env.PyObject_Call(m, h, aN, int32(0))
	a = m.M
	y = lh
as:
	hf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hf {
		goto at
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	hh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hh {
		goto au
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hi
	if hi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	if y == 0 {
		am = E
		goto K
	}
	lo = m.G23
	if y == lo {
		goto av
	}
	lp = m.G24
	if y == lp {
		goto av
	}
	lq = m.G5
	if y != lq {
		goto bV
	}
av:
	lr = m.G23
	cy = base.B2i32(y == lr)
bW:
	hj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hj {
		goto aw
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hk
	if hk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	if cy < 0 {
		am = E
		goto K
	}
	if cy != 0 {
		goto bE
	}
	lt = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3502(m, lt, aL, aM, E)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	am = bw
K:
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ab
	if bx == 0 {
		goto L
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hm {
		goto L
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hn
	if hn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ho {
		goto M
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hp
	if hp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if n == 0 {
		F = am
		G = j
		H = k
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		F = am
		G = j
		H = k
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr != 0 {
		F = am
		G = j
		H = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = am
	G = j
	H = k
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == 0 {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hs {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ht
	if ht != 0 {
		V = F
		aO = b
		a7 = G
		a8 = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	V = F
	aO = b
	a7 = G
	a8 = H
	goto o
f:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = lf
	j = cx
	k = cx
	U = aK
	goto d
b:
	le = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = le
	j = R
	k = S
	U = T
	goto d
p:
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g5 {
		R = aH
		S = aI
		T = aJ
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g6
	if g6 != 0 {
		R = aH
		S = aI
		T = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = ld
	j = aH
	k = aI
	U = aJ
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g4
	aG = cw
	aH = g1
	aI = g2
	aJ = g3
	goto p
N:
	gW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gW {
		goto ay
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gX
	if gX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if aF != 0 {
		goto bX
	}
	F = 0
	G = p
	H = q
	goto j
bY:
	k7 = m.G1
	k8 = m.Env.Py_EnterRecursiveCall(m, k7+10679)
	a = m.M
	if k8 != 0 {
		goto az
	}
	gV = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, h, gS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gV != 0 {
		aF = gV
		goto N
	}
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 != 0 {
		goto az
	}
	la = m.G1
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetString(m, lc, la+42561)
	a = m.M
az:
	aF = 0
	goto N
a:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gU == 0 {
		R = e
		S = f
		T = g
		goto b
	}
	aG = gU
	aH = e
	aI = f
	aJ = g
	goto p
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto aB
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	if dB == 0 {
		goto bZ
	}
	bi = 152
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[98])))
	aW = Fn3458(m, i5)
	a = m.M
	if aW == 0 {
		aB = b3
		aC = bi
		goto g
	}
	Fn3512(m, aW)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		aK = bi
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		aK = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aK = bi
	goto f
k:
	dA = 0
	F = aV
	G = dA
	H = dA
	goto j
bG:
	c3 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, X, z, cZ)
	a = m.M
	if c3 != 0 {
		h = c3
		goto ao
	}
	aV = 0
	goto k
bF:
	iL = m.G4
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetObject(m, iM, c0)
	a = m.M
	aV = 0
	goto k
H:
	b4 = 0
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		aV = b4
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		aV = b4
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aV = b4
	goto k
bH:
	i2 = m.G4
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetObject(m, i3, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto H
bI:
	bf = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, Y, z, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	if bf == 0 {
		goto H
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Z = bf
	c9 = iO
	goto bK
bL:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = da + 1
b0:
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < db {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = db + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto aC
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dd
	if dd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	aT = bg
	aq = bZ
	de = b + 64
	df = 1
	goto bM
bP:
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ds {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds + 1
b2:
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dt + 1
b3:
	iS = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	n = iS
	o = b2
	goto bQ
bR:
	iW = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	r = iW
	goto bS
bT:
	iY = m.G23
	if r == iY {
		goto aD
	}
	iZ = m.G24
	if r == iZ {
		goto aD
	}
	i0 = m.G5
	if r != i0 {
		goto b4
	}
aD:
	i1 = m.G23
	dB = base.B2i32(r == i1)
	goto aA
b4:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dw <= dx {
		dB = dx
		goto aA
	}
	e = dw
	f = 0
	g = 151
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.Env.PyObject_VectorcallMethod(m, kE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto aE
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a5 != 0 {
		goto b6
	}
	e = p
	f = q
	g = 173
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	p = ga
	q = gb
	goto O
g:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = kC
	j = 0
	k = aB
	U = aC
	goto d
bZ:
	i6 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[100])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dH == 0 {
		goto b7
	}
	i8 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	ac = i8
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	if ac != 0 {
		goto b9
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = ja
	j = 0
	k = b3
	U = 153
	goto d
b7:
	i9 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	ac = i9
	goto b8
b9:
	dI = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[101])))
	dJ = Fn3523(m, ac, jc)
	a = m.M
	if !(dI <= dJ) {
		e = dI
		f = 0
		g = 153
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto aG
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	if dJ == bj {
		p = bj
		q = bj
		goto O
	}
	jd = m.G23
	if C == jd {
		goto aH
	}
	je = m.G24
	if C == je {
		goto aH
	}
	jf = m.G5
	if C != jf {
		goto ca
	}
aH:
	jg = m.G23
	dO = base.B2i32(C == jg)
cb:
	if dO != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
cd:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, ji, b+64, int32(-2147483647), bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto aI
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b5 = 155
	if ar != 0 {
		goto ce
	}
	e = bk
	f = 0
	g = b5
	goto a
ca:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dM <= dN {
		dO = dN
		goto cb
	}
	e = dM
	f = 0
	g = 154
	goto a
h:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if Q == f9 {
		R = aj
		S = i
		T = ak
		goto b
	}
	aG = Q
	aH = aj
	aI = i
	aJ = ak
	goto p
P:
	Q = cq
	aA = cr
	aj = A
	ak = cs
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	e = N
	f = O
	g = P
	goto a
Q:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	L = cl
	N = cn
	O = co
	P = cp
	goto c
cf:
	eK = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[101])))
	eL = Fn3511(m, W, jN)
	a = m.M
	if eK <= eL {
		goto cg
	}
	e = eK
	f = 0
	g = 162
	goto a
ch:
	eH = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eH
	eI = b + 120
	bo = 0
	eJ = 156
	if eH != 0 {
		L = eI
		N = bo
		O = bo
		P = eJ
		goto c
	}
	cl = eI
	cm = as
	cn = bo
	co = bo
	cp = eJ
	goto Q
cc:
	jp = m.G5
	if W != jp {
		goto cf
	}
ci:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d4 + 1
cj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, jr, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	d8 = 158
	d9 = 0
	if ae == d9 {
		ey = d8
		goto aK
	}
	js = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[100])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eb == 0 {
		goto ck
	}
	ju = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	af = ju
cl:
	if af == 0 {
		b8 = ae
		ez = d8
		goto aL
	}
	ec = 0
	ed = Fn3524(m, ae, af)
	a = m.M
	if ec <= ed {
		goto cm
	}
	ee = 0
	cw = af
	g0 = ae
	g1 = ee
	g2 = ee
	g3 = 158
	g4 = ec
	goto ax
ce:
	jj = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[100])))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if dT == 0 {
		goto cn
	}
	jl = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	ad = jl
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if ad != 0 {
		goto cp
	}
	e = bk
	f = 0
	g = b5
	goto a
cn:
	jm = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	ad = jm
	goto co
cp:
	b6 = 0
	dU = Fn3524(m, ar, ad)
	a = m.M
	if dU < b6 {
		e = b6
		f = b6
		g = b5
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dV {
		goto aM
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dW
	if dW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	d0 = 0
	if dU == d0 {
		p = dX
		q = d0
		goto O
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[103])))
	as = Fn3458(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	if as == 0 {
		d1 = 0
		e = d1
		f = d1
		g = 156
		goto a
	}
	Fn3512(m, as)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if d2 <= 1073741823 {
		goto ch
	}
	d3 = 0
	L = b + 120
	N = d3
	O = d3
	P = 156
	goto c
cq:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	bn = 161
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[98])))
	aZ = Fn3458(m, jL)
	a = m.M
	if aZ == ag {
		aB = ag
		aC = bn
		goto g
	}
	Fn3512(m, aZ)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eF {
		aB = ag
		aC = bn
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eG
	if eG != 0 {
		aB = ag
		aC = bn
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aB = ag
	aC = bn
	goto g
aO:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eD {
		goto aP
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eE
	if eE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aP:
	if eC == 0 {
		goto ci
	}
	goto cq
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	if aX == aY {
		R = aY
		S = en
		T = bm
		goto b
	}
	aG = aX
	aH = aY
	aI = en
	aJ = bm
	goto p
cr:
	jG = m.G23
	if t == jG {
		goto aQ
	}
	jH = m.G24
	if t == jH {
		goto aQ
	}
	jI = m.G5
	if t != jI {
		goto cs
	}
aQ:
	jJ = m.G23
	eC = base.B2i32(t == jJ)
	goto aO
aL:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	x = b8
	j = d9
	k = eA
	U = ez
	goto d
aK:
	b8 = 0
	ez = ey
	goto aL
ck:
	jv = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	af = jv
	goto cl
cm:
	ef = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ef {
		goto aR
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg
	if eg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto aS
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	if ed == 0 {
		ej = 0
		ga = ej
		gb = ej
		goto aF
	}
	jw = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[94])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if el == 0 {
		goto ct
	}
	jy = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	s = jy
cu:
	em = 159
	en = 0
	if s != 0 {
		goto cv
	}
	aX = 0
	bm = em
	goto R
ct:
	jz = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	s = jz
	goto cu
cv:
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eo + 1
cw:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bl = m.Env.PyObject_VectorcallMethod(m, jB, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto S
	}
	b7 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		es = b7
		goto cx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto S
	}
	es = er
cx:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if bl == 0 {
		aX = 0
		bm = em
		goto R
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eu {
		goto aT
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ev
	if ev != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	jC = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[97])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if ex == 0 {
		goto cy
	}
	jE = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	t = jE
cz:
	if t != 0 {
		goto cr
	}
	ey = 160
	goto aK
cy:
	jF = m.Env.PyObject_GetAttr(m, c, ew)
	a = m.M
	t = jF
	goto cz
cs:
	eB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto aO
	}
	aX = t
	bm = 160
	goto R
cg:
	if eL == 0 {
		goto cA
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jP
	jQ = m.G35
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	a0 = Fn3463(m, jR, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = 163
	if a0 == bp {
		aB = bp
		aC = bq
		goto g
	}
	Fn3512(m, a0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		aK = bq
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		aK = bq
		goto f
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aK = bq
	goto f
cA:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	eP = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[106])))
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[107])))
	jT = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, b9, jT)
	a = m.M
	if a1 == eO {
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	I = a1
cD:
	jX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jY = m.G28
	if jX == jY {
		goto cE
	}
	J = 0
	br = -2147483648
	ah = I
	bs = dq
T:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	av = Fn3463(m, ah, bs, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	if J == eY {
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto aU
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e2
	if e2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e3 = 165
	if av != 0 {
		goto cF
	}
	e = cd
	f = 0
	g = e3
	goto a
cB:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aV
	}
	jU = m.G17
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, eR, jV)
	a = m.M
	if jW != 0 {
		goto cG
	}
	eS = 0
	L = b + 120
	N = eS
	O = eS
	P = 165
	goto c
aV:
	ca = Fn3468(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if ca != 0 {
		I = ca
		goto cD
	}
	eT = 0
	e = eT
	f = eT
	g = 165
	goto a
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cE:
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eU + 1
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eV {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eV + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	cb = 1
	cc = b + 64
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		J = at
		br = cb
		ah = au
		bs = cc
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		J = at
		br = cb
		ah = au
		bs = cc
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = at
	br = cb
	ah = au
	bs = cc
	goto T
cF:
	i = Fn3525(m, av, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	e4 = 0
	if i == e4 {
		e = cd
		f = e4
		g = e3
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aW
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aW:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	A = ce
	cf = jZ
cJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cK:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, j1, b+64, int32(-2147483647), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if K == 0 {
		goto aY
	}
	j2 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[100])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if fc == 0 {
		goto cL
	}
	j4 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ai = j4
cM:
	if ai == 0 {
		goto aY
	}
	fd = Fn3524(m, K, ai)
	a = m.M
	if 0 <= fd {
		goto cN
	}
	cw = ai
	g0 = K
	g1 = A
	g2 = i
	g3 = 166
	g4 = cf
	goto ax
cO:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f4
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[98])))
	az = Fn3458(m, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	if az != 0 {
		goto cP
	}
	e = d
	f = i
	g = 172
	goto a
V:
	kb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kc = m.G28
	if kb == kc {
		goto cQ
	}
	a3 = D
	aw = 0
	fs = -2147483648
	ft = dq
cR:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = Fn3463(m, a3, ft, fs)
	a = m.M
	if aw == fu {
		goto W
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fv {
		goto W
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fw
	if fw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	fx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fx {
		goto aZ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fy
	if fy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aZ:
	fz = 167
	bt = 0
	if ax != 0 {
		goto cS
	}
	cq = bt
	cr = 0
	cs = fz
	goto P
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	x = K
	j = A
	k = i
	U = 166
	goto d
cL:
	j5 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ai = j5
	goto cM
cN:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto a0
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	fg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fg {
		goto a1
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fh
	if fh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	if fd == 0 {
		ga = A
		gb = i
		goto aF
	}
	fi = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[106])))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[107])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cg, j7)
	a = m.M
	if a2 == 0 {
		goto cT
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		D = a2
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fj + 1
	D = a2
	goto V
cT:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto a2
	}
	j8 = m.G17
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, fk, j9)
	a = m.M
	if ka != 0 {
		goto cU
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fl
	R = A
	S = i
	T = 167
	goto b
a2:
	fm = Fn3468(m, cg)
	a = m.M
	if fm != 0 {
		D = fm
		goto V
	}
	fn = 0
	cq = fn
	cr = fn
	cs = 167
	goto P
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cQ:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fo {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fo + 1
cV:
	fp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fp {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fp + 1
cW:
	fq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fq {
		goto a3
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fr
	if fr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	a3 = ch
	aw = ci
	fs = 1
	ft = b + 64
	goto cR
cS:
	d = Fn3526(m, i, ax)
	a = m.M
	if d == 0 {
		cq = ax
		cr = 0
		cs = fz
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	if A == 0 {
		goto X
	}
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto X
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	kd = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[108])))
	ke = m.G5
	if a4 == ke {
		goto a5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kf = m.G22
	if fE != kf {
		goto cX
	}
	lx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ly = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	if base.F64_le(lx, ly) != 0 {
		goto Y
	}
cY:
	km = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[94])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fM == 0 {
		goto cZ
	}
	ko = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c, fL)
	a = m.M
	u = ko
c0:
	fN = 170
	if u != 0 {
		goto c1
	}
	Q = bt
	aA = 0
	aj = d
	ak = fN
	goto h
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[103])))
	ay = Fn3458(m, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	if ay != 0 {
		goto c2
	}
	e = d
	f = i
	g = 169
	goto a
a6:
	fF = 0
	if fF <= cj {
		goto c3
	}
	Q = 0
	aA = fF
	aj = d
	ak = 168
	goto h
a5:
	ki = m.Env.PyObject_RichCompare(m, d, a4, int32(1))
	a = m.M
	kj = Fn3510(m, ki)
	a = m.M
	cj = kj
	goto a6
cX:
	kg = m.G25
	if fE != kg {
		goto a5
	}
	if d == a4 {
		goto Y
	}
	kh = Fn3527(m, d, a4)
	a = m.M
	cj = kh
	goto a6
c3:
	if cj == 0 {
		goto cY
	}
	goto Y
c2:
	Fn3512(m, ay)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if !(fH <= 1073741823) {
		L = b + 116
		N = d
		O = i
		P = 169
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI
	fJ = b + 116
	fK = 169
	if fI == 0 {
		cl = fJ
		cm = ay
		cn = d
		co = i
		cp = fK
		goto Q
	}
	L = fJ
	N = d
	O = i
	P = fK
	goto c
cZ:
	kp = m.Env.PyObject_GetAttr(m, c, fL)
	a = m.M
	u = kp
	goto c0
c1:
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fO {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fO + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bu = m.Env.PyObject_VectorcallMethod(m, kr, b+64, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fP {
		goto Z
	}
	ck = fP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		fR = ck
		goto c5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fQ {
		goto Z
	}
	fR = fQ
c5:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fS
	if fS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if bu == 0 {
		Q = bt
		aA = 0
		aj = d
		ak = fN
		goto h
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a7:
	ks = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[97])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fW == 0 {
		goto c6
	}
	ku = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	v = ku
c7:
	fX = 171
	if v != 0 {
		goto c8
	}
	Q = bt
	aA = 0
	aj = d
	ak = fX
	goto h
c6:
	kv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	v = kv
	goto c7
c8:
	kw = m.G23
	if v == kw {
		goto a8
	}
	kx = m.G24
	if v == kx {
		goto a8
	}
	ky = m.G5
	if v != ky {
		goto c9
	}
a8:
	kz = m.G23
	f0 = base.B2i32(v == kz)
da:
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		goto a9
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	f3 = 0
	if f0 == f3 {
		A = d
		cf = f3
		goto cJ
	}
	goto cO
c9:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fZ < fY {
		Q = fY
		aA = v
		aj = d
		ak = fX
		goto h
	}
	f0 = fZ
	goto da
cP:
	Fn3512(m, az)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(f5 <= 1073741823) {
		L = b + 116
		N = d
		O = i
		P = 172
		goto c
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f6
	f7 = b + 116
	f8 = 172
	if f6 != 0 {
		L = f7
		N = d
		O = i
		P = f8
		goto c
	}
	cl = f7
	cm = az
	cn = d
	co = i
	cp = f8
	goto Q
b6:
	gf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	kF = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[109])))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if gi == 0 {
		goto db
	}
	kH = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	l = kH
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	ct = 174
	if l == 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kJ = m.G25
	kK = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[110])))
	if gj != kJ {
		goto dd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cu&1 == 0 {
		goto de
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gk + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = aD
dg:
	gq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gq {
		goto bb
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gr
	if gr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gs
	kU = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[109])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if gu == gs {
		goto dh
	}
	kW = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, c, gt, aE)
	a = m.M
	gv = kW
di:
	if gv < 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto bc
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bc:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gy
	kY = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[111])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if gA == gy {
		goto dj
	}
	k0 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	w = k0
dk:
	gB = 175
	if w == 0 {
		R = p
		S = q
		T = gB
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gC + 1
dl:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gD
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	a6 = m.Env.PyObject_VectorcallMethod(m, k3, b+64, int32(-2147483647), gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	if gE < 1073741824 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
aa:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	if a6 == gI {
		R = p
		S = q
		T = gB
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gJ {
		goto bd
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gK
	if gK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	if o == gL {
		goto ab
	}
	gM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gM {
		goto ab
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gN
	if gN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	if ab == 0 {
		goto ac
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto ac
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	k4 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[113])))
	k5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(k5)+64))
	if gT != 0 {
		goto bY
	}
	k6 = m.Env.PyObject_Call(m, h, gS, int32(0))
	a = m.M
	aF = k6
	goto N
db:
	kI = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	l = kI
	goto dc
l:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if al == 0 {
		e = p
		f = q
		g = ct
		goto a
	}
	aE = al
	goto dg
dn:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gl != 0 {
		goto do
	}
	gp = gn
dp:
	kT = m.Env.PyLong_FromLong(m, gp+1)
	a = m.M
	al = kT
	goto l
dd:
	kQ = m.G22
	if gj != kQ {
		goto dq
	}
	lz = *(*float64)(unsafe.Add(a, uint32(l)+8))
	kR = m.Env.PyFloat_FromDouble(m, base.F64_add(lz, float64(1)))
	a = m.M
	al = kR
	goto l
de:
	gl = cu & 2
	gm = int32(uint32(cu) >> 3)
	if gm == 1 {
		goto dn
	}
	if gm != 2 {
		goto dr
	}
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	il = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	cA = ik<<30 | il
	if gl != 0 {
		goto ds
	}
	cB = cA
dt:
	kL = m.Env.PyLong_FromLongLong(m, cB+1)
	a = m.M
	al = kL
	goto l
dr:
	kM = m.G25
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+48))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l, aD)
	a = m.M
	al = kP
	goto l
ds:
	cB = 0 - cA
	goto dt
dq:
	kS = m.Env.PyNumber_InPlaceAdd(m, l, aD)
	a = m.M
	al = kS
	goto l
do:
	gp = 0 - gn
	goto dp
dh:
	kX = m.Env.PyObject_SetAttr(m, c, gt, aE)
	a = m.M
	gv = kX
	goto di
dj:
	k1 = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	w = k1
	goto dk
dm:
	cv = gE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gG = cv
dv:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gH
	if gH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto aa
du:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF
	goto dv
bX:
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		an = b
		ao = p
		ap = q
		goto e
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		an = b
		ao = p
		ap = q
		goto e
	}
	hP = p
	hQ = q
	hR = aF
	goto an
bU:
	li = m.G1
	lj = m.Env.Py_EnterRecursiveCall(m, li+10679)
	a = m.M
	if lj != 0 {
		goto be
	}
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, h, aN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if he != 0 {
		y = he
		goto as
	}
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto be
	}
	ll = m.G1
	lm = m.G16
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+42561)
	a = m.M
be:
	y = 0
	goto as
bV:
	ls = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	cy = ls
	goto bW
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, jS, jT, jU, jV, d2, d3, jW, jX, d4, d5 int64
	var jY, b, cQ, jZ, cR, cS, d6, cT, d7, cU, d8, cV, d9, j0, j1, ea int32
	var j2, eb, j3, ec, a1, j4, cW, j5, cX, j6, b8, ed, cY, cZ, ee, c0 int32
	var ef, c1, eg, j7, eh, j8, ei, a2, j9, ej, ek, ka, kb, kc, K, el int32
	var em, P, I, kd, c2, ke, a3, en, kf, eo, ep, kg, kh, ki, c3, kj int32
	var a4, c4, eq, kk, kl, er, c5, km, kn, aF, es, et, eu, ko, c6, kp int32
	var a5, ev, ew, kq, kr, ks, ex, Q, kt, ku, c7, c8, ey, ez, eA, eB int32
	var aa, eC, eD, as, kv, at, eE, b9, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var kw, kx, ca, eN, eO, eP, eQ, eR, eS, eT, eU, n, eV, aG, eW, eX int32
	var eY, eZ, ab, a6, ky, kz, kA, kB, d, c9, da, aH, e0, kC, kD, db int32
	var R, e1, kE, e2, kF, kG, e3, kH, cb, e4, kI, kJ, e5, a7, D, c int32
	var o, h, p, ac, e6, e7, kK, kL, e, e8, e9, fa, fb, fc, kM, kN int32
	var kO, kP, fd, fe, ff, fg, fh, f, fi, fj, kQ, dc, fk, kR, kS, S int32
	var fl, fm, fn, dd, fo, fp, kT, kU, aI, a8, kV, kW, fq, fr, fs, ft int32
	var de, fu, fv, kX, kY, cc, fw, fx, kZ, df, fy, k0, k1, cd, fz, fA int32
	var k, j, fB, k2, k3, fC, fD, fE, ce, k4, fF, k5, T, fG, dg, ad int32
	var fH, fI, k6, k7, k8, fJ, fK, k9, la, lb, cf, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, cg, ch, lc, ld, le, lf, lg, fU, l, ci, dh, i int32
	var U, lh, li, fV, lj, di, fW, dj, fX, dk, fY, dl, fZ, f0, lk, ll int32
	var lm, f1, f2, ln, cj, f3, f4, f5, lo, dm, lp, a9, f6, f7, lq, lr int32
	var ls, f8, V, lt, f9, lu, ga, lv, lw, W, gb, gc, gd, lx, ly, dn int32
	var do, ge, gf, gg, gh, gi, ba, aJ, gj, ck, gk, gl, gm, gn, gp, gq int32
	var gr, gs, g, gt, E, gu, lz, dp, lA, bb, gv, gw, lB, lC, lD, gx int32
	var F, lE, dq, gy, lF, bc, dr, gz, ds, gA, gB, gC, gD, bd, gE, gF int32
	var dt, du, dv, lG, lH, dw, gG, lI, lJ, lK, lL, dx, gH, lM, lN, be int32
	var gI, cl, bf, gJ, gK, gL, gM, gN, lO, dy, lP, bg, gO, gP, lQ, lR int32
	var lS, gQ, q, gR, lT, lU, gS, dz, lV, gT, gU, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, gV, gW, gX, gY, gZ, l8, G, g0, g1, g2, dA, l9, g3 int32
	var dB, g4, bh, ma, dC, g5, g6, g7, g8, X, g9, ae, ha, hb, mb, mc int32
	var md, me, hc, mf, mg, hd, mh, mi, mj, mk, he, cm, hf, hg, hh, hi int32
	var hj, hk, hl, ml, dD, mm, bi, hm, hn, mn, mo, mp, ho, r, hp, mq int32
	var mr, hq, dE, ms, hr, hs, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, ht, hu, mG, J, hv, hw, hx, hy, dF, mH, hz, bj, mI int32
	var cn, hA, hB, hC, hD, hE, hF, hG, mJ, mK, mL, mM, mN, hH, hI, hJ int32
	var hK, hL, af, co, hM, hN, aK, hO, mO, N, hP, hQ, hR, hS, hT, mP int32
	var dG, mQ, bk, hU, hV, mR, mS, mT, hW, Y, mU, mV, dH, dI, hX, hY int32
	var hZ, h0, bl, aL, h1, h2, O, h3, h4, h5, h6, h7, dJ, mW, mX, mY int32
	var mZ, h8, h9, ia, ib, ic, m0, dK, m1, bm, id, ie, m2, m3, m4, ig int32
	var Z, m5, m6, dL, dM, ih, ii, ij, ik, il, bn, aM, im, cp, in, io int32
	var ip, iq, ir, is, H, it, iu, m7, m8, iv, iw, cq, m9, cr, ix, na int32
	var iy, cs, iz, nb, dN, iA, iB, dO, ct, nc, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, iC, iD, iE, au, av, aw, iF, iG, iH, iI, iJ int32
	var iK, iL, aN, aO, aP, aQ, aR, dP, dQ, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, iM, s, t, u, v, w, x, y, z, A, B, C, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var je, jf, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, jg, jh, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, cF, b4, ji, cG, dR, a0, dS, dT, dU, dV, dW, dX, b5, dY int32
	var dZ, jj, jk, jl, jm, ax, ay, L, az, aA, aB, aC, aD, aE, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cH, jB, jC, cI int32
	var jD, jE, cJ, jF, jG, cK, jH, jI, d0, cL, nd, ne, nf, cM, jJ, jK int32
	var cN, jL, jM, cO, jN, jO, cP, jP, jQ, jR, b6, b7 int32
	var ng, nh float64
	_, _, _, _, _, _, _ = j9, kc, k8, lg, mF, mN, nf
	d1 = 0
	jY = m.G0
	b = jY - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	cQ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jZ
	jS = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jT
	if l3 == 0 {
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR < 0 {
		goto t
	}
	if cR == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto bH
	default:
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 61614
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 21592
	j9 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bJ
	}
	ej = a2 + 4913
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	if l2 < 3 {
		goto bL
	}
	ek = 4
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	ka = m.G15
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, a2+102398, b)
	a = m.M
j:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cN == 0 {
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jL {
		goto u
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jM
	if jM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cO == 0 {
		goto v
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jN {
		goto v
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jO
	if jO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
v:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cP == 0 {
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jP {
		goto w
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jQ
	if jQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
w:
	jR = m.G1
	Fn3575(m, jR+61607, 42, jR+2254)
	a = m.M
	b6 = 0
	b7 = b
k:
	m.G0 = b7 + 176
	return b6
t:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cM == 0 {
		goto j
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jJ {
		goto j
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jK
	if jK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL + 61614
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL + 21592
	nd = m.G15
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, cL+102398, b+96)
	a = m.M
	goto t
c:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b)+168))
	P = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[117])))
	c2 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	ke = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kd, c2, ke)
	a = m.M
	if a3 == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if en < 1073741824 {
		goto bO
	}
	kf = m.G5
	if a3 != kf {
		goto y
	}
aj:
	a6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[119])))
	kz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[120])))
	kA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[117])))
	kB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[121])))
	d = Fn3578(m, a6+726820, ky, kz, kA, kB)
	a = m.M
	if d != 0 {
		goto bP
	}
	c9 = 0
	da = 57
ak:
	aH = 0
	aS = aH
	aT = aH
	aU = aH
	aV = aH
	aW = c9
	aX = da
	aY = aH
	aZ = aH
g:
	iM = m.G1
	Fn3575(m, iM+61607, aX, iM+2254)
	a = m.M
	ax = 0
	ay = aS
	L = b
	az = aT
	aA = aU
	aB = aV
	aC = aW
	aD = aY
	aE = aZ
z:
	if aD == 0 {
		goto A
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jn {
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jo
	if jo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jp {
		goto B
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jq
	if jq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aB == 0 {
		goto C
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto C
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if aA == 0 {
		goto D
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jt {
		goto D
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ju
	if ju != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	jv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jv {
		goto E
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jw
	if jw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if ay == 0 {
		goto F
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jx {
		goto F
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jy
	if jy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	if aC == 0 {
		goto G
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jz {
		goto G
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jA
	if jA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	cH = *(*int32)(unsafe.Add(a, uint32(L)+160))
	if cH == 0 {
		goto H
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jB {
		goto H
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jC
	if jC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(L)+164))
	if cI == 0 {
		goto I
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jD {
		goto I
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jE
	if jE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+168))
	if cJ == 0 {
		goto J
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jF {
		goto J
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jG
	if jG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
J:
	cK = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cK == 0 {
		b6 = ax
		b7 = L
		goto k
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jH {
		b6 = ax
		b7 = L
		goto k
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jI
	if jI != 0 {
		b6 = ax
		b7 = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	b6 = ax
	b7 = L
	goto k
ae:
	switch l2 + -3 {
	case 0:
		cY = 0
		goto al
	case 1:
		goto bQ
	default:
		goto bI
	}
af:
	j0 = m.G1
	j1 = Fn3631(m, l3, l1+l2<<2, b+128, b+160, l2, cR, j0+61614)
	a = m.M
	if j1 < 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ea != 0 {
		a1 = ea
		goto bR
	}
	j2 = m.G24
	eb = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eb {
		goto bS
	}
	j3 = m.G24
	*(*int32)(unsafe.Add(a, uint32(j3))) = eb + 1
bS:
	ec = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ec
	a1 = ec
bR:
	if 2 < uint32(l2) {
		K = a1
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if j4 != 0 {
		goto bT
	}
	d0 = l2
	goto x
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = d9 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	goto af
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < d8 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = d8 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	goto ag
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < d7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = d7 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	goto ah
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < d6 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = d6 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	goto ai
bT:
	cW = l2 + 1
	if cW == 3 {
		K = a1
		goto c
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b+160+cW<<2)))
	if j5 == 0 {
		d0 = cW
		goto x
	}
	cX = l2 + 2
	if cX == 3 {
		K = a1
		goto c
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b+160+cX<<2)))
	if j6 == 0 {
		d0 = cX
		goto x
	}
	K = a1
	goto c
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ef {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = ef + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eg + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	if cY != 0 {
		K = cY
		goto c
	}
	j7 = m.G24
	eh = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < eh {
		goto b1
	}
	j8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(j8))) = eh + 1
b1:
	ei = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	K = ei
	goto c
bQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ed {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ed + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	cY = b8
	goto al
bJ:
	ej = a2 + 5666
	goto bK
bL:
	ek = 3
	goto bM
K:
	jj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jj {
		goto am
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jk
	if jk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
am:
	if a0 == 0 {
		goto L
	}
	jl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jl {
		goto L
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm
	if jm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
L:
	ax = dR
	ay = dS
	L = dT
	az = dU
	aA = dV
	aB = dW
	aC = dX
	aD = dY
	aE = dZ
	goto z
l:
	ji = m.G1
	Fn3575(m, ji+61607, cF, ji+2254)
	a = m.M
	cG = 0
	if b2 == cG {
		ax = cG
		ay = bW
		L = bX
		az = bY
		aA = bZ
		aB = b0
		aC = b1
		aD = b3
		aE = b4
		goto z
	}
	dR = cG
	a0 = cG
	dS = bW
	dT = bX
	dU = bY
	dV = bZ
	dW = b0
	dX = b1
	b5 = b2
	dY = b3
	dZ = b4
	goto K
M:
	jg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jg {
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		cF = bU
		b4 = bV
		goto l
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jh
	if jh != 0 {
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		cF = bU
		b4 = bV
		goto l
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bW = bM
	bX = bN
	bY = bO
	bZ = bP
	b0 = bQ
	b1 = bR
	b2 = bS
	b3 = bT
	cF = bU
	b4 = bV
	goto l
m:
	if bA == 0 {
		bW = bB
		bX = bC
		bY = bD
		bZ = bE
		b0 = bF
		b1 = bG
		b2 = bH
		b3 = bI
		cF = bJ
		b4 = bK
		goto l
	}
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
	bS = bH
	bT = bI
	bU = bJ
	bV = bK
	goto M
d:
	je = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < je {
		bA = ag
		bB = ah
		bC = ai
		bD = aj
		bE = ak
		bF = al
		bG = am
		bH = an
		bI = ap
		bJ = aq
		bK = ar
		goto m
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jf
	if jf != 0 {
		bA = ag
		bB = ah
		bC = ai
		bD = aj
		bE = ak
		bF = al
		bG = am
		bH = an
		bI = ap
		bJ = aq
		bK = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bA = ag
	bB = ah
	bC = ai
	bD = aj
	bE = ak
	bF = al
	bG = am
	bH = an
	bI = ap
	bJ = aq
	bK = ar
	goto m
n:
	if bw == 0 {
		bA = bo
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		goto m
	}
	ag = bo
	ah = bp
	ai = bq
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	goto d
an:
	bo = i2
	bp = i3
	bq = i4
	br = jc
	bs = jb
	bt = i5
	bu = i6
	bv = i7
	bw = i8
	bx = ja
	by = i9
	bz = jd
	goto n
ao:
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
	i2 = iR
	i3 = iS
	i4 = b
	i5 = iT
	i6 = iU
	i7 = iV
	i8 = iW
	i9 = iX
	ja = iY
	jb = iZ
	jc = i0
	jd = i1
	goto an
a:
	iN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iN {
		i2 = t
		i3 = u
		i4 = b
		i5 = v
		i6 = w
		i7 = e0
		i8 = x
		i9 = y
		ja = z
		jb = A
		jc = B
		jd = C
		goto an
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iO
	iP = 0
	if iO != 0 {
		bo = t
		bp = u
		bq = b
		br = B
		bs = A
		bt = v
		bu = w
		bv = iP
		bw = x
		bx = z
		by = y
		bz = C
		goto n
	}
	iQ = s
	iR = t
	iS = u
	iT = v
	iU = w
	iV = iP
	iW = x
	iX = y
	iY = z
	iZ = A
	i0 = B
	i1 = C
	goto ao
N:
	aS = o
	aT = dP
	aU = p
	aV = D
	aW = h
	aX = dQ
	aY = d
	aZ = c
	goto g
e:
	s = aN
	t = 0
	u = aO
	v = f
	w = aP
	x = aQ
	y = aR
	z = d
	A = k
	B = j
	C = c
	goto a
ap:
	aN = iK
	aO = iL
	aP = h
	aQ = a8
	aR = 76
	goto e
aq:
	s = l
	t = 0
	u = af
	v = f
	w = h
	x = a8
	y = 77
	z = d
	A = k
	B = j
	C = c
	goto a
ar:
	s = l
	t = 0
	u = N
	v = f
	w = h
	x = iI
	y = iJ
	z = d
	A = k
	B = j
	C = c
	goto a
as:
	iI = a8
	iJ = 78
	goto ar
at:
	s = l
	t = dJ
	u = N
	v = f
	w = h
	x = 0
	y = iH
	z = d
	A = k
	B = j
	C = c
	goto a
au:
	iH = 79
	goto at
av:
	iG = 0
	s = l
	t = iG
	u = H
	v = f
	w = h
	x = iG
	y = iF
	z = d
	A = k
	B = j
	C = c
	goto a
aw:
	iF = 80
	goto av
b:
	aS = au
	aT = j
	aU = k
	aV = f
	aW = av
	aX = aw
	aY = d
	aZ = c
	goto g
ax:
	iC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if iC <= 1073741823 {
		goto b3
	}
	bo = 0
	bp = cx
	bq = b
	br = cE
	bs = cD
	bt = cv
	bu = cw
	bv = cy
	bw = cz
	bx = cA
	by = cB
	bz = cC
	goto n
bP:
	e0 = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[122])))
	db = m.Env.PyObject_CallObject(m, kD, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = db
	if db != 0 {
		goto b4
	}
	R = 0
	s = d
	t = R
	u = R
	v = R
	w = R
	x = R
	y = 57
	z = R
	A = R
	B = R
	C = R
	goto a
ay:
	c9 = 0
	da = 51
	goto ak
y:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = er + 1
b5:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c5
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	aF = m.Env.PyObject_VectorcallMethod(m, kn, b+128, int32(-2147483647), c5)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	if aF != 0 {
		goto b6
	}
	c9 = c5
	da = 52
	goto ak
aA:
	if 1073741823 < c4 {
		goto aB
	}
	eq = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	kk = m.G5
	if a4 == kk {
		goto aj
	}
	goto y
bN:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	kg = m.G17
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, ep, kh)
	a = m.M
	if ki == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	c3 = Fn3589(m, c2)
	a = m.M
	if c3 == 0 {
		goto ay
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c3
	c4 = kj
	goto aA
bO:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	a4 = a3
	c4 = eo
	goto aA
aB:
	kl = m.G5
	if a4 == kl {
		goto aj
	}
	goto y
b6:
	eu = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	c6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[118])))
	kp = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ko, c6, kp)
	a = m.M
	if a5 == 0 {
		goto b8
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		Q = a5
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ev + 1
	Q = a5
aC:
	kt = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ku = m.G28
	if kt == ku {
		goto b9
	}
	aa = 0
	eC = b + 128 | 4
	eD = -2147483647
	as = Q
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	kv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[124])))
	if at == 0 {
		goto cb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eE + 1
cc:
	b9 = m.Env.PyObject_Vectorcall(m, as, eC, eD, at)
	a = m.M
	if aa == 0 {
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	if b9 != 0 {
		goto cd
	}
	eL = m.G1
	Fn3575(m, eL+61607, 53, eL+2254)
	a = m.M
	eZ = 0
ce:
	ab = 0
	dR = ab
	a0 = eZ
	dS = ab
	dT = b
	dU = ab
	dV = ab
	dW = ab
	dX = ab
	b5 = aF
	dY = ab
	dZ = ab
	goto K
aF:
	eY = m.G1
	Fn3575(m, eY+61607, eW, eY+2254)
	a = m.M
	eZ = eX
	goto ce
aG:
	eW = 53
	eX = 0
	goto aF
b8:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cf
	}
	kq = m.G17
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, ew, kr)
	a = m.M
	if ks == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	ex = Fn3589(m, c6)
	a = m.M
	if ex == 0 {
		goto aG
	}
	Q = ex
	goto aC
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ey {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ey + 1
cg:
	ez = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ez {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ez + 1
ch:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aH:
	aa = c8
	eC = b + 128
	eD = 2
	as = c7
	goto ca
aI:
	aG = 0
	dR = eV
	a0 = b9
	dS = aG
	dT = b
	dU = aG
	dV = aG
	dW = aG
	dX = aG
	b5 = aF
	dY = 0
	dZ = aG
	goto K
cb:
	eU = 53
	n = 0
	if aa == n {
		ag = n
		ah = n
		ai = b
		aj = n
		ak = n
		al = n
		am = n
		an = aF
		ao = as
		ap = n
		aq = eU
		ar = n
		goto d
	}
	cu = aa
	cv = n
	cw = n
	cx = n
	cy = aF
	cz = as
	cA = n
	cB = eU
	cC = n
	cD = n
	cE = n
	goto ax
cd:
	eM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eM + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	ca = m.Env.PyObject_VectorcallMethod(m, kx, b+128, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	if ca == 0 {
		eW = 54
		eX = b9
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aK:
	eR = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < eS {
		eV = eR
		goto aI
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS + 1
	eV = eT
	goto aI
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		e2 = db
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = e1 + 1
	kE = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e2 = kE
cj:
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = P
	kF = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = kF + 1939
	kG = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < e3 {
		goto ck
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = e3 + 1
ck:
	cb = b + 132
	e4 = m.G5
	kI = m.G24
	kJ = m.G23
	e5 = base.B2i32(K == kJ)
	a7 = 0
	D = a7
	c = e4
	o = a7
	h = a7
	p = a7
	ac = a7
P:
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e6 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e6 + 1
cl:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e7
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	e = m.Env.PyObject_VectorcallMethod(m, kL, b+128, int32(-2147483647), e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	if e == 0 {
		dP = ac
		dQ = 68
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fa + 1
cm:
	if ac == 0 {
		goto Q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto Q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	kM = m.G23
	if e == kM {
		goto aM
	}
	kN = m.G24
	if e == kN {
		goto aM
	}
	kO = m.G5
	if e != kO {
		goto cn
	}
aM:
	kP = m.G23
	ff = base.B2i32(e == kP)
co:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto aN
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	if ff == 0 {
		goto cp
	}
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto cq
	}
	dP = e
	dQ = 69
	goto N
cn:
	fd = 0
	fe = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fd <= fe {
		ff = fe
		goto co
	}
	s = e
	t = 0
	u = o
	v = D
	w = h
	x = fd
	y = 68
	z = d
	A = p
	B = e
	C = c
	goto a
R:
	i = o
	U = dh
S:
	if ci != 0 {
		goto cr
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	li = m.G12
	fV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lh != li {
		goto cs
	}
	if fV <= U {
		goto o
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	di = *(*int32)(unsafe.Add(a, uint32(lj+U<<2)))
	fW = *(*int32)(unsafe.Add(a, uint32(di)))
	if fW < 1073741824 {
		dk = di
		fY = fW
		goto aO
	}
	dl = di
aP:
	af = dl
	co = U + 1
ct:
	if i == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	aK = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aK == 0 {
		goto aq
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	mO = m.G10
	N = Fn3581(m, mO, cb, -2147483647)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hP {
		goto aQ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hQ
	if hQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aQ:
	if N == 0 {
		goto aq
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto aR
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	hT = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[117])))
	dG = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[127])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, mP, dG, mQ)
	a = m.M
	if bk == 0 {
		goto cv
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hU {
		Y = bk
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU + 1
	Y = bk
aS:
	mU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mV = m.G28
	if mU == mV {
		goto cw
	}
	bl = Y
	aL = 0
	h1 = -2147483645
	h2 = b + 128 | 4
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	O = Fn3581(m, bl, h2, h1)
	a = m.M
	if aL == 0 {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h3 {
		goto U
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h4
	if h4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	h5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	h7 = 78
	dJ = 0
	if O == dJ {
		iH = h7
		goto at
	}
	mW = m.G23
	if O == mW {
		goto aU
	}
	mX = m.G24
	if O == mX {
		goto aU
	}
	mY = m.G5
	if O != mY {
		goto cy
	}
aU:
	mZ = m.G23
	h9 = base.B2i32(O == mZ)
cz:
	ia = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ia {
		goto aV
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ib
	if ib != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	if h9 != 0 {
		goto cA
	}
	H = N
V:
	if e5|(base.B2i32(K == kI)|base.B2i32(K == e4)) != 0 {
		iu = e5
		goto cB
	}
	it = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if it < 0 {
		goto aw
	}
	iu = it
cB:
	if iu == 0 {
		goto aW
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[128])))
	iv = Fn3633(m, H, m8)
	a = m.M
	if iv < 0 {
		goto aw
	}
	if iv == 0 {
		goto aW
	}
	iw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m9 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[129])))
	if iw <= cq {
		goto aX
	}
	if cq <= iw>>1 {
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ix {
		dO = cr
		ct = cq
		goto aY
	}
	dN = cr
	iA = cq
	iB = ix
cC:
	*(*int32)(unsafe.Add(a, uint32(dN))) = iB + 1
	dO = dN
	ct = iA
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ct + 1
	nc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(nc+ct<<2))) = dO
	i = H
	U = co
	goto S
aZ:
	ag = ad
	ah = o
	ai = b
	aj = e
	ak = p
	al = D
	am = h
	an = fK
	ao = T
	ap = d
	aq = dg
	ar = c
	goto d
a0:
	ax = fU
	ay = o
	L = b
	az = e
	aA = p
	aB = D
	aC = h
	aD = d
	aE = c
	goto z
p:
	lc = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	ld = m.G1
	le = m.G15
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, ld+60018, b+48)
	a = m.M
	aS = o
	aT = e
	aU = S
	aV = f
	aW = h
	aX = ch
	aY = d
	aZ = c
	goto g
cp:
	k5 = m.G5
	if c == k5 {
		goto q
	}
	T = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto cD
	}
	dP = e
	dQ = 99
	goto N
cq:
	if D == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	kQ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[130])))
	fk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fk {
		S = dc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fk + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[130])))
	S = kS
cE:
	if p == 0 {
		goto X
	}
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto X
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	fn = 72
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if fo == 0 {
		cg = dd
		ch = fn
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		cg = dd
		ch = fn
		goto p
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[131])))
	aI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	if aI == 0 {
		aS = o
		aT = e
		aU = S
		aV = f
		aW = h
		aX = 72
		aY = d
		aZ = c
		goto g
	}
	a8 = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[132])))
	fq = Fn3633(m, aI, kW)
	a = m.M
	if !(a8 <= fq) {
		s = aI
		t = 0
		u = o
		v = f
		w = h
		x = a8
		y = 72
		z = d
		A = S
		B = e
		C = c
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto a1
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a1:
	if fq != 0 {
		goto cF
	}
	k = S
	j = e
Y:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k2 = m.G12
	if fB == k2 {
		goto cG
	}
	k3 = m.G29
	if fB != k3 {
		goto cH
	}
cG:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fD {
		l = j
		ci = fC
		dh = fC
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fD + 1
	fE = 0
	l = j
	ci = fE
	dh = fE
	goto R
cF:
	ft = 73
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if fu == 0 {
		cg = de
		ch = ft
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		cg = de
		ch = ft
		goto p
	}
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[133])))
	cc = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, e, kY)
	a = m.M
	if cc == 0 {
		aS = o
		aT = e
		aU = S
		aV = f
		aW = h
		aX = 73
		aY = d
		aZ = c
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	kZ = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[132])))
	fy = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fy {
		cd = df
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fy + 1
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[132])))
	cd = k1
cI:
	fz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fz {
		k = cd
		j = cc
		goto Y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fA
	if fA != 0 {
		k = cd
		j = cc
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = cd
	j = cc
	goto Y
cH:
	ce = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ce == 0 {
		au = o
		av = h
		aw = 76
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(k4)+112))
	if fF != 0 {
		l = ce
		ci = fF
		dh = -1
		goto R
	}
	iK = ce
	iL = o
	goto ap
q:
	fR = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < fS {
		fU = fR
		goto a0
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = fS + 1
	fU = fT
	goto a0
cD:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = c
	dg = 99
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		fH = 0
		ag = fH
		ah = o
		ai = b
		aj = e
		ak = p
		al = D
		am = h
		an = fH
		ao = T
		ap = d
		aq = dg
		ar = c
		goto d
	}
	if p == 0 {
		fI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI + 65807
		k6 = m.G43
		k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
		k8 = m.Env.PyErr_Format(m, k7, fI+7274, b+32)
		a = m.M
		fJ = 0
		ag = ad
		ah = o
		ai = b
		aj = e
		ak = fJ
		al = D
		am = h
		an = fJ
		ao = T
		ap = d
		aq = dg
		ar = c
		goto d
	}
	fK = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[134])))
	lb = m.Env.PyDict_SetItem(m, ad, la, p)
	a = m.M
	if lb < fK {
		goto aZ
	}
	cf = Fn3654(m, d, T, ad)
	a = m.M
	if cf == 0 {
		goto aZ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fL {
		goto a3
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fM
	if fM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a3:
	fN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto q
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a5:
	ln = m.G5
	if c == ln {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cj = Fn3581(m, d, cb, -2147483647)
	a = m.M
	if cj != 0 {
		goto cK
	}
	au = i
	av = h
	aw = 86
	goto b
cr:
	fZ = m.T0[ci].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fZ != 0 {
		af = fZ
		co = U
		goto ct
	}
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto o
	}
	lk = m.G30
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = Fn3629(m, f0, ll)
	a = m.M
	if lm == 0 {
		iK = l
		iL = i
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aO:
	*(*int32)(unsafe.Add(a, uint32(dk))) = fY + 1
	dl = dk
	goto aP
cs:
	if fV <= U {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l+16+U<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fX {
		dl = dj
		goto aP
	}
	dk = dj
	fY = fX
	goto aO
r:
	f5 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[117])))
	dm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[135])))
	lp = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, dm, lp)
	a = m.M
	if a9 == 0 {
		goto cL
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		V = a9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
	V = a9
a6:
	lt = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[136])))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if ga == 0 {
		goto cM
	}
	lv = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, V, f9)
	a = m.M
	W = lv
cN:
	if W != 0 {
		goto cO
	}
	gb = 0
	cu = V
	cv = f
	cw = h
	cx = i
	cy = gb
	cz = gb
	cA = d
	cB = 89
	cC = c
	cD = k
	cE = j
	goto ax
cK:
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		goto r
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4
	if f4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto r
Z:
	au = i
	av = h
	aw = 89
	goto b
cL:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cP
	}
	lq = m.G17
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, f7, lr)
	a = m.M
	if ls == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	f8 = Fn3589(m, dm)
	a = m.M
	if f8 == 0 {
		goto Z
	}
	V = f8
	goto a6
cM:
	lw = m.Env.PyObject_GetAttr(m, V, f9)
	a = m.M
	W = lw
	goto cN
cO:
	gc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gc {
		goto a7
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gd
	if gd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	lx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ly = m.G28
	if lx == ly {
		goto cQ
	}
	gi = -2147483647
	ba = W
	aJ = 0
	gj = cb
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	ck = Fn3581(m, ba, gj, gi)
	a = m.M
	if aJ == 0 {
		goto aa
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto aa
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a8:
	if ck == 0 {
		goto Z
	}
	if h == 0 {
		goto ab
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gp {
		goto ab
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gq
	if gq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	gr = 90
	gs = m.Env.PyObject_Size(m, ck)
	a = m.M
	if gs == -1 {
		hL = ck
		goto a9
	}
	g = ck
	gt = gs
cS:
	E = m.Env.PyLong_FromSsize_t(m, gt)
	a = m.M
	if E == 0 {
		au = i
		av = g
		aw = gr
		goto b
	}
	gu = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[117])))
	dp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[137])))
	lA = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lz, dp, lA)
	a = m.M
	if bb == 0 {
		goto cT
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gv {
		F = bb
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gv + 1
	F = bb
ba:
	lE = m.G5
	if E == lE {
		goto bb
	}
	dq = 0
	if E == F {
		bf = dq
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lF = m.G25
	if gy != lF {
		goto cU
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bc != dr {
		goto cV
	}
	bd = int32(uint32(bc) >> 3)
cW:
	if bd == 0 {
		bf = dq
		goto s
	}
	if bd == 1 {
		goto cX
	}
	gE = bd << 2
	gF = 8
	dt = bd
	du = E + gE + gF
	dv = F + gE + gF
cY:
	lG = *(*int32)(unsafe.Add(a, uint32(du)))
	lH = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = lG - lH
	if uint32(dt) < 2 {
		be = dw
		goto bc
	}
	gG = -4
	if dw == 0 {
		dt = dt + -1
		du = du + gG
		dv = dv + gG
		goto cY
	}
	be = dw
bc:
	if be == 0 {
		bf = dq
		goto s
	}
	if bc&2 != 0 {
		goto cZ
	}
	gI = be
c0:
	cl = gI
ac:
	bf = base.B2i32(0 < cl)
s:
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gJ {
		goto bd
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	if gK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gL {
		goto be
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gM
	if gM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	if bf == 0 {
		goto c1
	}
	gN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[117])))
	dy = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[137])))
	lP = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lO, dy, lP)
	a = m.M
	if bg == 0 {
		goto c2
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gO {
		q = bg
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gO + 1
	q = bg
bf:
	gR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lT = m.G25
	lU = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[138])))
	if gR != lT {
		goto c3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dz&1 == 0 {
		goto c4
	}
	lV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	G = lV
h:
	if G == 0 {
		hH = q
		goto bg
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto bh
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(g2)+56))
	if dA == 0 {
		goto bi
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if l9 == 0 {
		goto bi
	}
	g3 = 93
	dB = 0
	g4 = m.G5
	bh = m.Env.PySlice_New(m, g4, G, g4)
	a = m.M
	if bh == dB {
		aN = G
		aO = i
		aP = g
		aQ = dB
		aR = g3
		goto e
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dC = m.T0[ma].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g5 {
		goto bj
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = g6
	if g6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	if dC == 0 {
		aN = G
		aO = i
		aP = g
		aQ = dB
		aR = g3
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < g7 {
		goto bk
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g8
	if g8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	X = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if X == 0 {
		hH = dC
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dC
	g9 = 93
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto c5
	}
	aN = X
	aO = i
	aP = g
	aQ = 0
	aR = g9
	goto e
cQ:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	do = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ge {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ge + 1
c6:
	gf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gf {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gf + 1
c7:
	gg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bl:
	gi = 2
	ba = dn
	aJ = do
	gj = b + 128
	goto cR
a9:
	au = i
	av = hL
	aw = gr
	goto b
bm:
	aN = E
	aO = i
	aP = g
	aQ = 0
	aR = 90
	goto e
bn:
	au = i
	av = g
	aw = 93
	goto b
bo:
	bL = hI
	bM = i
	bN = b
	bO = j
	bP = k
	bQ = f
	bR = g
	bS = hJ
	bT = d
	bU = hK
	bV = c
	goto M
bg:
	hI = hH
	hJ = 0
	hK = 93
	goto bo
i:
	s = X
	t = ae
	u = i
	v = f
	w = g
	x = ha
	y = g9
	z = d
	A = k
	B = j
	C = c
	goto a
bp:
	au = i
	av = g
	aw = 94
	goto b
bq:
	bL = J
	bM = i
	bN = b
	bO = j
	bP = k
	bQ = f
	bR = g
	bS = 0
	bT = d
	bU = 94
	bV = c
	goto M
c8:
	mJ = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mJ
	mK = m.G1
	mL = m.G15
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+60018, b+80)
	a = m.M
	hI = J
	hJ = 0
	hK = 94
	goto bo
cT:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto c9
	}
	lB = m.G17
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, gw, lC)
	a = m.M
	if lD == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gx = Fn3589(m, dp)
	a = m.M
	if gx == 0 {
		goto bm
	}
	F = gx
	goto ba
cX:
	lM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	be = lM - lN
	goto bc
br:
	gH = 0
	if gH <= dx {
		bf = dx
		goto s
	}
	s = E
	t = F
	u = i
	v = f
	w = g
	x = gH
	y = 90
	z = d
	A = k
	B = j
	C = c
	goto a
bb:
	lK = m.Env.PyObject_RichCompare(m, E, F, int32(4))
	a = m.M
	lL = Fn3639(m, lK)
	a = m.M
	dx = lL
	goto br
cU:
	lI = m.G22
	if gy != lI {
		goto bb
	}
	lJ = Fn3655(m, E, F)
	a = m.M
	dx = lJ
	goto br
cV:
	gz = 3
	ds = bc & gz
	gA = dr & gz
	if !(uint32(ds) <= uint32(gA)) {
		cl = -1
		goto ac
	}
	if !(uint32(gA) <= uint32(ds)) {
		cl = 1
		goto ac
	}
	gB = 3
	gC = int32(uint32(bc) >> (uint(gB) % 32))
	gD = (gC - int32(uint32(dr)>>(uint(gB)%32))) * (1 - ds)
	if gD != 0 {
		cl = gD
		goto ac
	}
	bd = gC
	goto cW
cZ:
	gI = 0 - be
	goto c0
da:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gT != 0 {
		goto db
	}
	gZ = gY
dc:
	l8 = m.Env.PyLong_FromLong(m, gZ+-1)
	a = m.M
	G = l8
	goto h
c1:
	gV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gV + 1
dd:
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		D = f
		c = g
		o = i
		h = g
		p = k
		ac = j
		goto P
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		D = f
		c = g
		o = i
		h = g
		p = k
		ac = j
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = f
	c = g
	o = i
	h = g
	p = k
	ac = j
	goto P
c2:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto de
	}
	lQ = m.G17
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_GivenExceptionMatches(m, gP, lR)
	a = m.M
	if lS == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gQ = Fn3589(m, dy)
	a = m.M
	if gQ == 0 {
		goto bn
	}
	q = gQ
	goto bf
c3:
	l5 = m.G22
	if gR != l5 {
		goto df
	}
	ng = *(*float64)(unsafe.Add(a, uint32(q)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(ng, float64(-1)))
	a = m.M
	G = l6
	goto h
c4:
	gT = dz & 2
	gU = int32(uint32(dz) >> 3)
	if gU == 1 {
		goto da
	}
	if gU != 2 {
		goto dg
	}
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	jV = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	d2 = jU<<30 | jV
	if gT != 0 {
		goto dh
	}
	d3 = d2
di:
	lW = m.Env.PyLong_FromLongLong(m, d3+-1)
	a = m.M
	G = lW
	goto h
dg:
	lX = m.G25
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, q, gS)
	a = m.M
	G = l4
	goto h
dh:
	d3 = 0 - d2
	goto di
df:
	l7 = m.Env.PyNumber_Subtract(m, q, gS)
	a = m.M
	G = l7
	goto h
db:
	gZ = 0 - gY
	goto dc
f:
	if J != 0 {
		goto dj
	}
	hv = 0
	ag = hv
	ah = i
	ai = b
	aj = j
	ak = k
	al = f
	am = g
	an = hv
	ao = r
	ap = d
	aq = 94
	ar = c
	goto d
dk:
	ht = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if hr != 0 {
		goto dl
	}
	hu = ht
dm:
	mG = m.Env.PyLong_FromLong(m, hu+-1)
	a = m.M
	J = mG
	goto f
bi:
	mB = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mB
	mC = m.G1
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, mC+60018, b+64)
	a = m.M
	aN = G
	aO = i
	aP = g
	aQ = 0
	aR = 93
	goto e
c5:
	ha = 0
	hb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[134])))
	mc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[139])))
	md = m.Env.PyDict_SetItem(m, ae, mb, mc)
	a = m.M
	if md < ha {
		goto i
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(me)+64))
	if hc == 0 {
		goto dn
	}
	mf = m.G1
	mg = m.Env.Py_EnterRecursiveCall(m, mf+10679)
	a = m.M
	if mg != 0 {
		goto i
	}
	hd = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, d, X, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hd != 0 {
		cm = hd
		goto bs
	}
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto i
	}
	mi = m.G1
	mj = m.G16
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+42561)
	a = m.M
	goto i
bs:
	hf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hf {
		goto bt
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hg
	if hg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bt:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		goto bu
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	hj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hj {
		goto bv
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hk
	if hk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bv:
	hl = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[117])))
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[137])))
	mm = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dD, mm)
	a = m.M
	if bi == 0 {
		goto do
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		r = bi
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
	r = bi
bw:
	hp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mq = m.G25
	mr = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[138])))
	if hp != mq {
		goto dp
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dE&1 == 0 {
		goto dq
	}
	ms = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = ms
	goto f
dn:
	he = m.Env.PyObject_Call(m, d, X, ae)
	a = m.M
	if he == 0 {
		goto i
	}
	cm = he
	goto bs
do:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto dr
	}
	mn = m.G17
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, hn, mo)
	a = m.M
	if mp == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	ho = Fn3589(m, dD)
	a = m.M
	if ho == 0 {
		goto bp
	}
	r = ho
	goto bw
dp:
	my = m.G22
	if hp != my {
		goto ds
	}
	nh = *(*float64)(unsafe.Add(a, uint32(r)+8))
	mz = m.Env.PyFloat_FromDouble(m, base.F64_add(nh, float64(-1)))
	a = m.M
	J = mz
	goto f
dq:
	hr = dE & 2
	hs = int32(uint32(dE) >> 3)
	if hs == 1 {
		goto dk
	}
	if hs != 2 {
		goto dt
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	d4 = jW<<30 | jX
	if hr != 0 {
		goto du
	}
	d5 = d4
dv:
	mt = m.Env.PyLong_FromLongLong(m, d5+-1)
	a = m.M
	J = mt
	goto f
dt:
	mu = m.G25
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+48))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	mx = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, r, hq)
	a = m.M
	J = mx
	goto f
du:
	d5 = 0 - d4
	goto dv
ds:
	mA = m.Env.PyNumber_Subtract(m, r, hq)
	a = m.M
	J = mA
	goto f
dl:
	hu = 0 - ht
	goto dm
dj:
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		goto bx
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hx
	if hx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bx:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hy)+56))
	if dF == 0 {
		goto by
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mH == 0 {
		goto by
	}
	hz = m.G5
	bj = m.Env.PySlice_New(m, J, hz, hz)
	a = m.M
	if bj == 0 {
		goto bq
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	cn = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hA {
		goto bz
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hB
	if hB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bz:
	if cn == 0 {
		goto bq
	}
	hC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hC {
		goto bA
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hD
	if hD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bA:
	hE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hE {
		goto bB
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hF
	if hF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bB:
	hG = m.Env.PyObject_Size(m, cn)
	a = m.M
	if hG == -1 {
		hL = cn
		goto a9
	}
	g = cn
	gt = hG
	goto cS
by:
	goto c8
cv:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto dw
	}
	mR = m.G17
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, hV, mS)
	a = m.M
	if mT == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hW = Fn3589(m, dG)
	a = m.M
	if hW == 0 {
		goto as
	}
	Y = hW
	goto aS
cw:
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hX {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hX + 1
dx:
	hY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hY {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hY + 1
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bC
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	bl = dH
	aL = dI
	h1 = 4
	h2 = b + 128
	goto cx
cy:
	h8 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= h8 {
		h9 = h8
		goto cz
	}
	s = l
	t = 0
	u = N
	v = f
	w = h
	x = O
	y = h7
	z = d
	A = k
	B = j
	C = c
	goto a
cA:
	ic = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[117])))
	dK = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[140])))
	m1 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, m0, dK, m1)
	a = m.M
	if bm == 0 {
		goto dz
	}
	id = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < id {
		Z = bm
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = id + 1
	Z = bm
bD:
	m5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m6 = m.G28
	if m5 == m6 {
		goto dA
	}
	il = -2147483647
	bn = Z
	aM = 0
	im = cb
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cp = Fn3581(m, bn, im, il)
	a = m.M
	if aM == 0 {
		goto ad
	}
	in = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < in {
		goto ad
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = io
	if io != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto bE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bE:
	if cp != 0 {
		goto dC
	}
	iI = 0
	iJ = 79
	goto ar
dz:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto dD
	}
	m2 = m.G17
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, ie, m3)
	a = m.M
	if m4 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ig = Fn3589(m, dK)
	a = m.M
	if ig == 0 {
		goto au
	}
	Z = ig
	goto bD
dA:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ih {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ih + 1
dE:
	ii = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ii {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ii + 1
dF:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ij {
		goto bF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ik
	if ik != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bF:
	il = 2
	bn = dL
	aM = dM
	im = b + 128
	goto dB
dC:
	ir = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ir {
		H = cp
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = is
	if is != 0 {
		H = cp
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = cp
	goto V
aW:
	iy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iy <= cs {
		goto bG
	}
	if cs <= iy>>1 {
		goto bG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(H)))
	if iz < 1073741824 {
		dN = H
		iA = cs
		iB = iz
		goto cC
	}
	dO = H
	ct = cs
	goto aY
aX:
	na = m.Env.PyList_Append(m, f, cr)
	a = m.M
	if na != -1 {
		i = H
		U = co
		goto S
	}
	iF = 81
	goto av
bG:
	nb = m.Env.PyList_Append(m, f, H)
	a = m.M
	if nb != -1 {
		i = H
		U = co
		goto S
	}
	s = l
	t = dJ
	u = H
	v = f
	w = h
	x = 0
	y = 83
	z = d
	A = k
	B = j
	C = c
	goto a
b3:
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iD
	iE = 0
	if iD != 0 {
		bo = iE
		bp = cx
		bq = b
		br = cE
		bs = cD
		bt = cv
		bu = cw
		bv = cy
		bw = cz
		bx = cA
		by = cB
		bz = cC
		goto n
	}
	iQ = cu
	iR = iE
	iS = cx
	iT = cv
	iU = cw
	iV = cy
	iW = cz
	iX = cB
	iY = cA
	iZ = cD
	i0 = cE
	i1 = cC
	goto ao
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cP, iK, b, c, iL, iM, cQ, iN, iO, iP, iQ, iR, bI, cR, iS, iT int32
	var cS, iU, iV, iW, n, cT, bJ, iX, iY, cU, cV, iZ, i0, cW, cX, i1 int32
	var i2, cY, cZ, c0, i3, i4, c1, c2, c3, i5, i6, i7, c4, i8, i9, ja int32
	var jb, jc, bK, c5, jd, je, c6, jf, jg, jh, p, ji, ax, jj, jk, bL int32
	var jl, jm, jn, c7, L, jo, jp, jq, jr, js, bM, c8, c9, da, jt, ay int32
	var db, dc, aj, dd, ju, jv, jw, jx, jy, az, de, df, dg, dh, di, dj int32
	var bN, dk, dl, a6, dm, dn, jz, do, jA, jB, jC, dp, bO, jD, dq, jE int32
	var jF, q, dr, jG, jH, ds, dt, du, dv, bP, a7, jI, dw, jJ, a8, bQ int32
	var a9, ba, dx, bb, f, ak, bR, x, jK, jL, dy, jM, bS, dz, bT, dA int32
	var dB, bU, bV, dC, dD, jN, jO, jP, dE, dF, dG, jQ, jR, jS, jT, jU int32
	var aA, dH, dI, dJ, jV, jW, jX, jY, jZ, bc, dK, dL, bd, dM, j0, j1 int32
	var j2, j3, j4, dN, aB, dO, dP, dQ, dR, bW, dS, dT, dU, j5, j6, R int32
	var j7, j8, aC, aD, dV, dW, bX, bY, dX, dY, be, ab, aE, bf, j9, dZ int32
	var d0, d1, bZ, d2, ka, kb, d3, kc, kd, ke, ac, d4, kf, kg, d5, d6 int32
	var d7, kh, d8, b0, ki, d9, kj, kk, B, ea, kl, km, kn, ko, eb, ec int32
	var ed, ee, ef, kp, y, eg, kq, kr, ks, kt, aF, b1, eh, ei, ku, ej int32
	var kv, kw, kx, ky, kz, ek, kA, el, kB, aG, em, kC, en, eo, ep, kD int32
	var kE, eq, bg, er, es, kF, kG, C, kH, kI, kJ, kK, et, eu, ev, ew int32
	var ex, kL, kM, kN, i, ey, ez, eA, kO, kP, al, eB, b2, eC, eD, eE int32
	var kQ, eF, kR, kS, kT, eG, eH, kU, kV, am, b3, eI, eJ, kW, eK, kX int32
	var kY, kZ, eL, eM, eN, eO, k0, eP, b4, k1, eQ, k2, k3, r, eR, k4 int32
	var k5, eS, eT, eU, eV, b5, bh, k6, eW, k7, bi, b6, bj, bk, eX, bl int32
	var e, an, ad, k8, k9, eY, la, b7, eZ, b8, e0, b9, e1, ca, e2, e3 int32
	var lb, lc, ld, e4, e5, cb, e6, le, bm, e7, lf, cc, lg, lh, g, e8 int32
	var li, lj, e9, fa, bn, fb, lk, fc, cd, fd, fe, aH, ll, lm, ln, lo int32
	var ce, ff, fg, fh, lp, lq, lr, bo, fi, cf, fj, fk, fl, cg, aI, aJ int32
	var fm, fn, z, fo, fp, fq, ls, ch, S, aK, lt, lu, fr, fs, ft, fu int32
	var fv, aL, aM, lv, lw, lx, ly, T, lz, fw, lA, fx, lB, lC, ao, fy int32
	var fz, fA, lD, fB, fC, lE, lF, U, lG, lH, ci, cj, fD, fE, fF, fG int32
	var bp, fH, ap, fI, lI, lJ, ae, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, lK, lL, N, fU, aq, lM, lN, fV, fW, bq, fX, lO, lP, lQ int32
	var lR, lS, fY, aN, fZ, f0, f1, f2, ck, f3, f4, af, lT, lU, cl, cm int32
	var f5, f6, f7, f8, br, f9, ga, ar, lV, ag, gb, aO, gc, gd, ge, gf int32
	var gg, gh, cn, gi, gj, gk, co, cp, cq, cr, gl, lW, V, lX, lY, aP int32
	var aQ, gm, gn, cs, ct, gp, gq, ah, aR, bs, bt, lZ, l3, l4, aS, gr int32
	var gs, cu, gt, gu, gv, gw, cv, gx, gy, gz, gA, gB, gC, gD, l5, W int32
	var gE, bu, gF, gG, as, gH, l6, l7, l8, h, gI, gJ, gK, gL, l9, ma int32
	var gM, gN, bv, gO, mb, gP, cw, gQ, gR, aT, mc, md, me, mf, cx, gS int32
	var gT, gU, mg, mh, mi, bw, gV, cy, gW, gX, cz, gY, aU, aV, gZ, g0 int32
	var A, g1, g2, g3, mj, cA, X, aW, mk, ml, g4, g5, g6, g7, g8, aX int32
	var aY, bx, g9, ha, by, hb, hc, hd, mm, cB, mn, aZ, he, hf, mo, mp int32
	var mq, hg, O, mr, hh, ms, hi, mt, mu, at, hj, hk, hl, mv, hm, hn int32
	var mw, ho, mx, my, mz, mA, bz, hp, mB, hq, mC, mD, bA, hr, hs, bB int32
	var ht, mE, mF, mG, bC, mH, mI, a0, hu, hv, hw, hx, cC, hy, hz, hA int32
	var mJ, cD, mK, a1, hB, hC, mL, mM, mN, hD, P, mO, hE, mP, hF, mQ int32
	var mR, au, hG, hH, mS, hI, hJ, mT, mU, cE, hK, mV, mW, mX, bD, hL int32
	var hM, hN, cF, hO, mY, hP, bE, hQ, hR, hS, hT, mZ, hU, hV, av, hW int32
	var hX, m0, hY, hZ, h0, h1, m1, h2, h3, h4, aw, h5, h6, m2, h7, h8 int32
	var j, k, l, h9, ia, ib, ic, id, ie, m3, ig, ih, ii, ij, ik, il int32
	var im, in, m4, m5, m6, cG, cH, cI, cJ, a2, a3, a4, a5, io, ip, iq int32
	var ir, is, it, m7, iu, iv, cK, bF, bG, bH, iw, s, t, u, v, w int32
	var ix, iy, D, E, F, G, cL, cM, cN, cO, H, I, Q, J, K, iz int32
	var iA, iB, iC, Y, Z, aa, iD, iE, iF, iG, d, m8, iH, o, ai, m9 int32
	var iI, iJ int32
	_, _, _, _, _, _ = jX, lo, lr, mf, mi, m6
	cP = 0
	iK = m.G0
	b = iK - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iL {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	default:
		iI = b
		iJ = cP
	}
ba:
	m.G0 = iI + 128
	return iJ
h:
	m9 = *(*int32)(unsafe.Add(a, uint32(ai)+124))
	iI = ai
	iJ = m9
	goto ba
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8126(m, l0)
	a = m.M
	ai = o
	goto h
a:
	m8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if m8 == 0 {
		o = b
		goto c
	}
	iH = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, iH+34498, d, iH+2298)
	a = m.M
	o = b
	goto c
j:
	if Z == 0 {
		goto A
	}
	iD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iD {
		goto A
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iE
	if iE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if aa == 0 {
		d = Y
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iF {
		d = Y
		goto a
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iG
	if iG != 0 {
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Y
	goto a
f:
	iz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iz {
		goto N
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iA
	if iA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	if J == 0 {
		Y = H
		Z = I
		aa = K
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iB {
		Y = H
		Z = I
		aa = K
		goto j
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iC
	if iC != 0 {
		Y = H
		Z = I
		aa = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Y = H
	Z = I
	aa = K
	goto j
B:
	H = cL
	I = cM
	Q = cN
	J = 0
	K = cO
	goto f
e:
	if F == 0 {
		Y = D
		Z = E
		aa = G
		goto j
	}
	cL = D
	cM = E
	cN = F
	cO = G
	goto B
d:
	ix = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ix {
		D = t
		E = u
		F = v
		G = w
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iy
	if iy != 0 {
		D = t
		E = u
		F = v
		G = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = t
	E = u
	F = v
	G = w
	goto e
n:
	iw = 0
	s = bF
	t = bG
	u = iw
	v = bH
	w = iw
	goto d
O:
	cK = 0
	s = iu
	t = iv
	u = cK
	v = cK
	w = cK
	goto d
o:
	is = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = is
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < it {
		o = b
		goto c
	}
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m7))) = it + 1
	o = b
	goto c
P:
	ir = 0
	s = io
	t = ip
	u = iq
	v = ir
	w = ir
	goto d
k:
	s = a2
	t = a3
	u = a4
	v = a5
	w = 0
	goto d
C:
	H = cG
	I = cH
	Q = cI
	J = cJ
	K = 0
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ih
	im = m.G1
	if ig != 0 {
		goto bb
	}
	in = 102944
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = im + in
	m4 = m.G35
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_Format(m, m5, im+44210, b+32)
	a = m.M
	cG = ii
	cH = ij
	cI = ik
	cJ = il
	goto C
R:
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ib {
		goto S
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ic
	if ic != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	id = 0
	ie = 714
	m3 = Fn8344(m)
	a = m.M
	if m3 != 0 {
		cG = ie
		cH = id
		cI = f
		cJ = X
		goto C
	}
	ig = base.B2i32(X == 0)
	ih = ia
	ii = ie
	ij = id
	ik = f
	il = X
	goto Q
b:
	h9 = 0
	H = j
	I = h9
	Q = k
	J = h9
	K = l
	goto f
T:
	j = 715
	k = f
	l = gK
	goto b
p:
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < h6 {
		goto bd
	}
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m2))) = h6 + 1
bd:
	h7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h7 {
		o = b
		goto c
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = h8
	if h8 != 0 {
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	o = b
	goto c
a6:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h4
	if l2 != 0 {
		aw = h3
		goto p
	}
	D = 718
	E = h4
	F = h3
	G = 0
	goto e
U:
	h2 = 0
	D = 720
	E = h2
	F = f
	G = h2
	goto e
q:
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < h1 {
		o = b
		goto c
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = h1 + 1
	o = b
	goto c
a7:
	if l2 != 0 {
		goto q
	}
	d = 730
	goto a
r:
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < hX {
		goto be
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = hX + 1
be:
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hY {
		o = b
		goto c
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hZ
	if hZ != 0 {
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = b
	goto c
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hV
	if l2 != 0 {
		av = hU
		goto r
	}
	D = 746
	E = hV
	F = hU
	G = 0
	goto e
s:
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < hT {
		o = b
		goto c
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = hT + 1
	o = b
	goto c
a9:
	if l2 != 0 {
		goto s
	}
	d = 749
	goto a
bf:
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bg
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bg:
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	jC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[141])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jD = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dq == 0 {
		goto bh
	}
	jE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bO, dp)
	a = m.M
	q = jE
bi:
	if q != 0 {
		goto bj
	}
	d = 711
	goto a
a5:
	if l2 != 0 {
		goto o
	}
	d = 706
	goto a
a4:
	iM = m.G5
	if l2 == iM {
		goto bk
	}
	cQ = 699
	if l2 == 0 {
		d = cQ
		goto a
	}
	iN = m.G1
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.Env.PyErr_SetString(m, iP, iN+56199)
	a = m.M
	d = cQ
	goto a
bk:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[142])))
	if iR == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iS = m.G9
	iT = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[143])))
	if cR == iS {
		goto bl
	}
	iU = m.G33
	if cR != iU {
		goto bm
	}
bl:
	iV = Fn8354(m, bI, cS)
	a = m.M
	n = iV
bn:
	if n != 0 {
		goto bo
	}
	d = 700
	goto a
l:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[144])))
	c4 = m.Env.PySequence_Contains(m, i6, i7)
	a = m.M
	if 0 <= c4 {
		goto bp
	}
	d = 702
	goto a
bm:
	iW = m.Env.PyObject_GetItem(m, bI, cS)
	a = m.M
	n = iW
	goto bn
bo:
	cT = 0
	bJ = 700
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[145])))
	cU = Fn8346(m, n, iY)
	a = m.M
	if cU < cT {
		bF = n
		bG = bJ
		bH = cT
		goto n
	}
	if cU != 0 {
		goto V
	}
	cV = 0
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[146])))
	cW = Fn8346(m, n, i0)
	a = m.M
	if cW < cV {
		bF = n
		bG = bJ
		bH = cV
		goto n
	}
	if cW != 0 {
		goto V
	}
	cX = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[147])))
	cY = Fn8346(m, n, i2)
	a = m.M
	if cY < cX {
		bF = n
		bG = bJ
		bH = cX
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cY != 0 {
		goto l
	}
	i3 = m.G44
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	c1 = 0
	Fn8148(m, i4, c1, c1)
	a = m.M
	d = 700
	goto a
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
bp:
	if c4 != 0 {
		goto bq
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ja = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[144])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jc = m.Env.PyObject_SetItem(m, i9, ja, jb)
	a = m.M
	if !(0 <= jc) {
		d = 703
		goto a
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	jd = m.G9
	je = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[143])))
	if c5 == jd {
		goto br
	}
	jf = m.G33
	if c5 != jf {
		goto bs
	}
br:
	jg = Fn8354(m, bK, c6)
	a = m.M
	p = jg
bt:
	if p != 0 {
		goto bu
	}
	d = 705
	goto a
bs:
	jh = m.Env.PyObject_GetItem(m, bK, c6)
	a = m.M
	p = jh
	goto bt
bu:
	ji = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[147])))
	jj = m.G5
	if ax != jj {
		goto bv
	}
	jk = m.G5
	if p != jk {
		goto t
	}
	ay = 1
u:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto X
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if ay == 0 {
		goto bf
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
bw:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jw
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	az = m.Env.PyObject_VectorcallMethod(m, jy, b+96, int32(-2147483644), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	dg = 706
	if az == 0 {
		d = dg
		goto a
	}
	dh = Fn8321(m, l0, az, b+124)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto Z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if dh == 1 {
		goto bx
	}
	if dh != 0 {
		d = dg
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto o
by:
	jt = m.Env.PyUnicode_Equal(m, p, ax)
	a = m.M
	ay = base.B2i32(jt != 0)
	goto u
t:
	c7 = 705
	L = m.Env.PyObject_RichCompare(m, p, ax, int32(2))
	a = m.M
	if L == 0 {
		iu = p
		iv = c7
		goto O
	}
	jo = m.G23
	if L == jo {
		goto aa
	}
	jp = m.G24
	if L == jp {
		goto aa
	}
	jq = m.G5
	if L != jq {
		goto bz
	}
aa:
	jr = m.G23
	bM = base.B2i32(L == jr)
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	da = 0
	if bM < da {
		bF = p
		bG = c7
		bH = da
		goto n
	}
	ay = bM
	goto u
bv:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jl = m.G22
	if bL == jl {
		goto t
	}
	jm = m.G25
	if bL != jm {
		goto bB
	}
	if p != ax {
		goto t
	}
	ay = 1
	goto u
bB:
	jn = m.G11
	if bL != jn {
		goto t
	}
	if p != ax {
		goto by
	}
	ay = 1
	goto u
bz:
	js = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	bM = js
	goto bA
bx:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ai = b
	goto h
bh:
	jF = m.Env.PyObject_GetAttr(m, bO, dp)
	a = m.M
	q = jF
	goto bi
bj:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jG = m.G12
	if dr == jG {
		goto bC
	}
	jH = m.G29
	if dr != jH {
		goto bD
	}
bC:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if ds <= 1073741823 {
		goto bE
	}
	bb = 0
	f = q
	ak = 0
E:
	bR = b + 100
	x = bb
i:
	if ak != 0 {
		goto bF
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jL = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jK != jL {
		goto bG
	}
	if dy <= x {
		goto v
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(jM+x<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dz < 1073741824 {
		dB = dz
		bU = bS
		goto ac
	}
	bV = bS
ad:
	W = x + 1
	gE = bV
bH:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gE
	if bu == 0 {
		goto F
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		goto F
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gH + 1
bI:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l6
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	h = m.Env.PyObject_VectorcallMethod(m, l8, b+96, int32(-2147483646), int32(0))
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gI {
		goto ae
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gJ
	if gJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	gK = 0
	if h != 0 {
		goto bJ
	}
	j = 714
	k = f
	l = gK
	goto b
af:
	if 1073741823 < bQ {
		bb = a8
		f = a9
		ak = ba
		goto E
	}
	dx = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		bb = a8
		f = a9
		ak = ba
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bb = a8
	f = a9
	ak = ba
	goto E
bD:
	dv = 711
	bP = 0
	a7 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if a7 == bP {
		io = q
		ip = dv
		iq = bP
		goto P
	}
	jI = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jI)+112))
	if dw == 0 {
		a2 = q
		a3 = dv
		a4 = bP
		a5 = a7
		goto k
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = -1
	bQ = jJ
	a9 = a7
	ba = dw
	goto af
bE:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	du = 0
	a8 = du
	bQ = dt
	a9 = q
	ba = du
	goto af
v:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = m.G5
	if dG == jQ {
		goto bK
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[149])))
	jU = m.Env.PyObject_SetItem(m, jS, jT, dG)
	a = m.M
	if 0 <= jU {
		goto bL
	}
	d = 728
	goto a
bF:
	dC = m.T0[ak].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dC != 0 {
		W = x
		gE = dC
		goto bH
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto v
	}
	jN = m.G30
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = Fn8149(m, dD, jO)
	a = m.M
	if jP != 0 {
		goto bM
	}
	j = 711
	k = f
	l = 0
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dB + 1
	bV = bU
	goto ad
bG:
	if dy <= x {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	dA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dA {
		bV = bT
		goto ad
	}
	dB = dA
	bU = bT
	goto ac
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
bK:
	dU = 733
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[150])))
	R = Fn8110(m, j6)
	a = m.M
	if R == 0 {
		d = dU
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j8 = m.G28
	if j7 == j8 {
		goto bN
	}
	be = -2147483647
	ab = R
	aE = 0
	bf = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j9
	dZ = Fn8111(m, ab, bf, be, 0)
	a = m.M
	Fn8074(m, aE)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	if dZ == 0 {
		d = dU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dZ
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d2 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ka = m.G9
	kb = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[143])))
	if d2 == ka {
		goto bO
	}
	kc = m.G33
	if d2 != kc {
		goto bP
	}
bO:
	kd = Fn8354(m, bZ, d3)
	a = m.M
	ac = kd
bQ:
	if ac != 0 {
		goto bR
	}
	d = 734
	goto a
bL:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dI == 0 {
		dJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ + 55566
		jV = m.G43
		jW = *(*int32)(unsafe.Add(a, uint32(jV)))
		jX = m.Env.PyErr_Format(m, jW, dJ+7274, b+80)
		a = m.M
		iu = aA
		iv = 729
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[151])))
	bc = m.Env.PyObject_VectorcallMethod(m, jZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8074(m, aA)
	a = m.M
	if bc == 0 {
		d = 729
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j2
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[152])))
	dN = 0
	aB = m.Env.PyObject_VectorcallMethod(m, j4, b+96, int32(-2147483644), dN)
	a = m.M
	Fn8074(m, bd)
	a = m.M
	dO = 730
	if aB == dN {
		d = dO
		goto a
	}
	dP = Fn8321(m, l0, aB, b+124)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if dP == 1 {
		goto bU
	}
	if dP != 0 {
		d = dO
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto q
bU:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ai = b
	goto h
bN:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV + 1
bV:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dW + 1
bW:
	bX = 2
	bY = b + 96
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dX {
		be = bX
		ab = aC
		aE = aD
		bf = bY
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dY
	if dY != 0 {
		be = bX
		ab = aC
		aE = aD
		bf = bY
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	be = bX
	ab = aC
	aE = aD
	bf = bY
	goto G
bP:
	ke = m.Env.PyObject_GetItem(m, bZ, d3)
	a = m.M
	ac = ke
	goto bQ
bR:
	d4 = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[145])))
	d5 = Fn8346(m, ac, kg)
	a = m.M
	if !(d4 <= d5) {
		j = 734
		k = ac
		l = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	if d5 == 0 {
		goto g
	}
	kh = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[153])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if d9 == 0 {
		goto bX
	}
	kj = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b0, d8)
	a = m.M
	B = kj
bY:
	ea = 734
	if B == 0 {
		d = ea
		goto a
	}
	kl = m.G23
	if B == kl {
		goto al
	}
	km = m.G24
	if B == km {
		goto al
	}
	kn = m.G5
	if B != kn {
		goto bZ
	}
al:
	ko = m.G23
	ed = base.B2i32(B == ko)
b0:
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		goto am
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ef
	if ef != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if ed == 0 {
		goto g
	}
	kp = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[154])))
	if y == eg {
		goto g
	}
	kq = m.G5
	if y == kq {
		goto b1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ks = m.G11
	if kr != ks {
		goto b2
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if kt != 1 {
		goto b3
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b1 = aF & 32
	eh = int32(uint32(aF)>>2) & 7
	if eh == 1 {
		goto b4
	}
	if eh != 2 {
		goto b5
	}
	if b1 == 0 {
		goto b6
	}
	if aF&64 != 0 {
		goto b7
	}
	ei = 28
b8:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(y+ei))))
	aG = ku
w:
	if aG == 47 {
		em = 0
		goto b9
	}
b3:
	em = 1
b9:
	eo = em
ca:
	if eo == 0 {
		goto g
	}
b1:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ep
	kD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kD
	kE = m.G9
	eq = Fn8111(m, kE, b+100, -2147483647, ep)
	a = m.M
	if eq != 0 {
		goto cb
	}
	d = 735
	goto a
an:
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gA {
		goto ao
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gB
	if gB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	gC = 0
	gD = 742
	l5 = Fn8344(m)
	a = m.M
	if l5 != 0 {
		cG = gD
		cH = S
		cI = e
		cJ = gC
		goto C
	}
	ig = base.B2i32(S == 0)
	ih = gz
	ii = gD
	ij = S
	ik = e
	il = gC
	goto Q
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		V = aO
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gl + 1
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = lW
cd:
	lX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lY = m.G28
	if lX == lY {
		goto ce
	}
	ah = V
	aR = 0
	bs = -2147483645
	bt = b + 96 | 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lZ
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l4
	aS = Fn8111(m, ah, bt, bs, 0)
	a = m.M
	Fn8074(m, aR)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gr {
		goto ap
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gs
	if gs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	cu = 0
	gt = 746
	if aS == cu {
		j = gt
		k = e
		l = cu
		goto b
	}
	gu = Fn8321(m, l0, aS, b+124)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aq:
	if gu == 1 {
		goto cf
	}
	if gu != 0 {
		j = gt
		k = e
		l = cu
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gx {
		av = e
		goto r
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gy
	if gy != 0 {
		av = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	av = e
	goto r
ar:
	if co == 0 {
		cL = cp
		cM = cq
		cN = e
		cO = cr
		goto B
	}
	s = co
	t = cp
	u = cq
	v = e
	w = cr
	goto d
I:
	lT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lU = m.G28
	if lT == lU {
		goto cg
	}
	br = 0
	f9 = bR
	ga = -2147483648
	ar = N
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	lV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[155])))
	if ag == 0 {
		gi = af
		gj = br
		gk = ar
		goto ci
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gb + 1
cj:
	aO = m.Env.PyObject_Vectorcall(m, ar, f9, ga, ag)
	a = m.M
	Fn8074(m, br)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gc {
		goto as
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gd
	if gd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	ge = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ge {
		goto at
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gf
	if gf != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	gg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gg {
		goto au
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gh
	if gh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if aO != 0 {
		goto cc
	}
	cn = 0
	gi = cn
	gj = cn
	gk = cn
ci:
	co = gi
	cp = 745
	cq = gj
	cr = gk
	goto ar
g:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fX + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	lO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lQ
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[156])))
	fY = 0
	aN = m.Env.PyObject_VectorcallMethod(m, lS, b+96, int32(-2147483644), fY)
	a = m.M
	Fn8074(m, bq)
	a = m.M
	fZ = 749
	if aN == fY {
		d = fZ
		goto a
	}
	f0 = Fn8321(m, l0, aN, b+124)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f1 {
		goto av
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f2
	if f2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
av:
	if f0 == 1 {
		goto cl
	}
	if f0 != 0 {
		d = fZ
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto s
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = f4
	if f4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto s
bX:
	kk = m.Env.PyObject_GetAttr(m, b0, d8)
	a = m.M
	B = kk
	goto bY
bZ:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eb <= ec {
		ed = ec
		goto b0
	}
	D = 734
	E = eb
	F = B
	G = 0
	goto e
b2:
	kC = m.Env.PyObject_RichCompare(m, y, eg, int32(3))
	a = m.M
	en = Fn8347(m, kC)
	a = m.M
	if en < 0 {
		d = ea
		goto a
	}
	eo = en
	goto ca
b5:
	if b1 == 0 {
		goto cm
	}
	if aF&64 != 0 {
		goto cn
	}
	ek = 28
co:
	el = y + ek
cp:
	kB = *(*int32)(unsafe.Add(a, uint32(el)))
	aG = kB
	goto w
b6:
	ky = *(*int32)(unsafe.Add(a, uint32(y)+28))
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	aG = kz
	goto w
b4:
	if b1 == 0 {
		goto cq
	}
	if aF&64 != 0 {
		goto cr
	}
	ej = 28
cs:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(y+ej))))
	aG = kv
	goto w
b7:
	ei = 20
	goto b8
cq:
	kw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	aG = kx
	goto w
cr:
	ej = 20
	goto cs
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	el = kA
	goto cp
cn:
	ek = 20
	goto co
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < er {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = er + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	es = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	C = m.Env.PyObject_VectorcallMethod(m, kG, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8074(m, bg)
	a = m.M
	if C == 0 {
		d = 736
		goto a
	}
	kH = m.G23
	if C == kH {
		goto aw
	}
	kI = m.G24
	if C == kI {
		goto aw
	}
	kJ = m.G5
	if C != kJ {
		goto cu
	}
aw:
	kK = m.G23
	ev = base.B2i32(C == kK)
cv:
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto ax
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[158])))
	i = Fn8354(m, kM, kN)
	a = m.M
	if ev == 0 {
		goto cw
	}
	ey = 737
	if i == 0 {
		d = ey
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ez + 1
cx:
	eA = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	al = m.Env.PyObject_VectorcallMethod(m, kP, b+96, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto J
	}
	b2 = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		eD = b2
		goto cy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto J
	}
	eD = eC
cy:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if al == 0 {
		d = ey
		goto a
	}
	kQ = m.G1
	eF = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[158])))
	kT = m.Env.PyDict_SetItem(m, kR, kS, al)
	a = m.M
	if eF <= kT {
		goto cz
	}
	j = 737
	k = al
	l = eF
	goto b
cu:
	et = 0
	eu = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if et <= eu {
		ev = eu
		goto cv
	}
	D = 736
	E = et
	F = C
	G = 0
	goto e
m:
	k0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[141])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k1 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if eQ == 0 {
		goto cA
	}
	k2 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, b4, eP)
	a = m.M
	r = k2
cB:
	if r != 0 {
		goto cC
	}
	d = 741
	goto a
ay:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	goto m
cw:
	if i != 0 {
		goto cD
	}
	d = 739
	goto a
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eH
	if eH == 0 {
		eO = al
		goto ay
	}
	goto m
cD:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[154])))
	am = m.Env.PyNumber_Add(m, i, kV)
	a = m.M
	if am == 0 {
		b3 = 0
		H = 739
		I = b3
		Q = i
		J = b3
		K = b3
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eI {
		goto az
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eJ
	if eJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	kW = m.G1
	eK = 0
	kX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[158])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, am)
	a = m.M
	if !(eK <= kZ) {
		eL = 0
		s = am
		t = 739
		u = eK
		v = eL
		w = eL
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eN
	if eN != 0 {
		goto m
	}
	eO = am
	goto ay
cA:
	k3 = m.Env.PyObject_GetAttr(m, b4, eP)
	a = m.M
	r = k3
	goto cB
cC:
	eR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k4 = m.G12
	if eR == k4 {
		goto cE
	}
	k5 = m.G29
	if eR != k5 {
		goto cF
	}
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if eS <= 1073741823 {
		goto cG
	}
	bl = 0
	e = r
	an = 0
K:
	ad = bl
cH:
	if an != 0 {
		goto cI
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k9 = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k8 != k9 {
		goto cJ
	}
	if eY <= ad {
		goto x
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(la+ad<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eZ < 1073741824 {
		b9 = b7
		e1 = eZ
		goto aA
	}
	ca = b7
aB:
	cb = ad + 1
	e6 = ca
cK:
	le = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	Fn8074(m, le)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = e7 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	lf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lf
	cc = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[148])))
	g = m.Env.PyObject_VectorcallMethod(m, lh, b+96, int32(-2147483646), cc)
	a = m.M
	Fn8074(m, bm)
	a = m.M
	if g != 0 {
		goto cM
	}
	j = 742
	k = e
	l = cc
	goto b
aC:
	if 1073741823 < b6 {
		bl = bi
		e = bj
		an = bk
		goto K
	}
	eX = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eX
	if eX != 0 {
		bl = bi
		e = bj
		an = bk
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bl = bi
	e = bj
	an = bk
	goto K
cF:
	eV = 741
	b5 = 0
	bh = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if bh == b5 {
		io = r
		ip = eV
		iq = b5
		goto P
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if eW == 0 {
		a2 = r
		a3 = eV
		a4 = b5
		a5 = bh
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = -1
	b6 = k7
	bj = bh
	bk = eW
	goto aC
cG:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	eU = 0
	bi = eU
	b6 = eT
	bj = r
	bk = eU
	goto aC
cN:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[160])))
	U = Fn8110(m, lF)
	a = m.M
	if U != 0 {
		goto cO
	}
	j = 744
	k = e
	l = 0
	goto b
x:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
cI:
	e2 = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if e2 != 0 {
		cb = ad
		e6 = e2
		goto cK
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto x
	}
	lb = m.G30
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn8149(m, e3, lc)
	a = m.M
	if ld != 0 {
		goto cP
	}
	j = 741
	k = e
	l = 0
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b9))) = e1 + 1
	ca = b9
	goto aB
cJ:
	if eY <= ad {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+16+ad<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e0 {
		ca = b8
		goto aB
	}
	b9 = b8
	e1 = e0
	goto aA
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
cM:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	li = m.G29
	if e8 == li {
		goto cQ
	}
	lj = m.G12
	if e8 != lj {
		goto cR
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e9 != 2 {
		aH = e9
		goto aD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fb {
		fc = fa
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb + 1
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fc = lk
cS:
	cd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fd <= 1073741823 {
		fk = fd
		fl = bn
		cg = cd
		goto aE
	}
	aI = bn
	aJ = cd
aF:
	fm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fm {
		aL = aI
		aM = aJ
		goto y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fn
	if fn == 0 {
		ft = g
		fu = aI
		fv = aJ
		goto aG
	}
	aL = aI
	aM = aJ
y:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	Fn8074(m, lv)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	Fn8074(m, lw)
	a = m.M
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[161])))
	T = Fn8110(m, ly)
	a = m.M
	if T != 0 {
		goto cT
	}
	j = 743
	k = e
	l = cc
	goto b
aG:
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	aL = fu
	aM = fv
	goto y
cU:
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto aH
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	ls = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ls)+112))
	S = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if S != 0 {
		goto cV
	}
	gz = 0
	goto an
aI:
	fo = 0
	s = g
	t = 742
	u = fo
	v = e
	w = fo
	goto d
cR:
	z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if z != 0 {
		goto cU
	}
	goto aI
aE:
	*(*int32)(unsafe.Add(a, uint32(cg))) = fk + 1
	aI = fl
	aJ = cg
	goto aF
cW:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fi {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fi + 1
cX:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741824 <= fj {
		aI = bo
		aJ = cf
		goto aF
	}
	fk = fj
	fl = bo
	cg = cf
	goto aE
aD:
	if aH < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ll = m.G1
	lm = m.G35
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_Format(m, ln, ll+102482, b+48)
	a = m.M
	goto aI
cQ:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe == 2 {
		goto cW
	}
	aH = fe
	goto aD
cY:
	ce = 0
	ff = 742
	if aH < ce {
		a2 = g
		a3 = ff
		a4 = ce
		a5 = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	fg = m.G1
	if aH == 1 {
		goto cZ
	}
	fh = 21592
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg + fh
	lp = m.G35
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_Format(m, lq, fg+44210, b+64)
	a = m.M
	s = g
	t = ff
	u = ce
	v = e
	w = 0
	goto d
cZ:
	fh = 102944
	goto c0
cV:
	aK = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aK == 0 {
		gz = 1
		goto an
	}
	lt = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	lu = Fn8343(m, lt, 2)
	a = m.M
	if !(0 <= lu) {
		H = 742
		I = S
		Q = e
		J = aK
		K = z
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fr {
		aL = S
		aM = aK
		goto y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fs
	if fs != 0 {
		aL = S
		aM = aK
		goto y
	}
	ft = z
	fu = S
	fv = aK
	goto aG
cT:
	lz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[162])))
	lA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fx == 0 {
		goto c1
	}
	lB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, T, fw)
	a = m.M
	ao = lB
c2:
	if ao != 0 {
		goto c3
	}
	fy = 0
	s = T
	t = 743
	u = fy
	v = e
	w = fy
	goto d
c1:
	lC = m.Env.PyObject_GetAttr(m, T, fw)
	a = m.M
	ao = lC
	goto c2
c3:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aK:
	if lD == ao {
		ad = cb
		goto cH
	}
	goto cN
cO:
	lG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lH = m.G28
	if lG == lH {
		goto c4
	}
	bp = 0
	fH = -2147483648
	ap = U
	fI = bR
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	lI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lI
	lJ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[163])))
	if ae == 0 {
		fQ = bp
		fR = ap
		goto c6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fJ + 1
c7:
	fK = m.Env.PyObject_Vectorcall(m, ap, fI, fH, ae)
	a = m.M
	Fn8074(m, bp)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	fN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	if fK != 0 {
		goto c8
	}
	fP = 0
	fQ = fP
	fR = fP
c6:
	co = fQ
	cp = 744
	cq = fR
	cr = 0
	goto ar
c4:
	ci = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fD {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fD + 1
c9:
	fE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fE {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fE + 1
da:
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fF {
		goto aN
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fG
	if fG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	bp = cj
	fH = 1
	ap = ci
	fI = b + 96
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fK
	fS = 0
	fT = 745
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[164])))
	N = Fn8110(m, lL)
	a = m.M
	if N == 0 {
		fU = 0
		H = fT
		I = fS
		Q = e
		J = fU
		K = fU
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lN = m.G11
	if lM != lN {
		goto db
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		af = aq
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV + 1
	af = aq
	goto I
db:
	fW = m.Env.PyObject_Str(m, aq)
	a = m.M
	if fW != 0 {
		af = fW
		goto I
	}
	cL = fT
	cM = fS
	cN = e
	cO = N
	goto B
cl:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ai = b
	goto h
cg:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f5 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = f5 + 1
dc:
	f6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < f6 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = f6 + 1
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f7 {
		goto aO
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f8
	if f8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	br = cm
	f9 = b + 96
	ga = 1
	ar = cl
	goto ch
ce:
	aP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gm {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gm + 1
de:
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gn + 1
df:
	cs = 4
	ct = b + 96
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		ah = aP
		aR = aQ
		bs = cs
		bt = ct
		goto H
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		ah = aP
		aR = aQ
		bs = cs
		bt = ct
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	ah = aP
	aR = aQ
	bs = cs
	bt = ct
	goto H
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ai = b
	goto h
bJ:
	gL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l9 = m.G29
	if gL == l9 {
		goto dg
	}
	ma = m.G12
	if gL != ma {
		goto dh
	}
	gM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gM != 2 {
		aT = gM
		goto aP
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gO {
		gP = gN
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gO + 1
	mb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gP = mb
di:
	cw = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gQ <= 1073741823 {
		gX = gQ
		cz = cw
		gY = bv
		goto aQ
	}
	aU = cw
	aV = bv
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gZ {
		aX = aU
		aY = aV
		goto z
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g0
	if g0 == 0 {
		g6 = h
		g7 = aU
		g8 = aV
		goto aS
	}
	aX = aU
	aY = aV
z:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	if bx == 0 {
		goto L
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto L
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	if by == 0 {
		goto M
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto M
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	hd = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[165])))
	cB = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[161])))
	mn = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cB, mn)
	a = m.M
	if aZ == 0 {
		goto dj
	}
	he = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < he {
		O = aZ
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he + 1
	O = aZ
aT:
	mr = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[166])))
	ms = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hi == 0 {
		goto dk
	}
	mt = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, O, hh)
	a = m.M
	at = mt
dl:
	if at != 0 {
		goto dm
	}
	hj = 0
	s = O
	t = 715
	u = hj
	v = f
	w = hj
	goto d
aS:
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	aX = g7
	aY = g8
	goto z
dn:
	g2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g2 {
		goto aU
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g3
	if g3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	mj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(mj)+112))
	X = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if X != 0 {
		goto do
	}
	ia = 0
	goto R
aV:
	g1 = 0
	s = h
	t = 714
	u = g1
	v = f
	w = g1
	goto d
dh:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A != 0 {
		goto dn
	}
	goto aV
aQ:
	*(*int32)(unsafe.Add(a, uint32(cz))) = gX + 1
	aU = cz
	aV = gY
	goto aR
dp:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gV {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gV + 1
dq:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= gW {
		aU = cy
		aV = bw
		goto aR
	}
	gX = gW
	cz = cy
	gY = bw
	goto aQ
aP:
	if aT < 3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mc = m.G1
	md = m.G35
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_Format(m, me, mc+102482, b)
	a = m.M
	goto aV
dg:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR == 2 {
		goto dp
	}
	aT = gR
	goto aP
dr:
	cx = 0
	gS = 714
	if aT < cx {
		a2 = h
		a3 = gS
		a4 = cx
		a5 = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	gT = m.G1
	if aT == 1 {
		goto ds
	}
	gU = 21592
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mg = m.G35
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, gT+44210, b+16)
	a = m.M
	a2 = h
	a3 = gS
	a4 = cx
	a5 = f
	goto k
ds:
	gU = 102944
	goto dt
do:
	aW = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aW == 0 {
		ia = 1
		goto R
	}
	mk = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ml = Fn8343(m, mk, 2)
	a = m.M
	if !(0 <= ml) {
		H = 714
		I = aW
		Q = f
		J = X
		K = A
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g4 {
		aX = aW
		aY = X
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g5
	if g5 != 0 {
		aX = aW
		aY = X
		goto z
	}
	g6 = A
	g7 = aW
	g8 = X
	goto aS
dj:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto du
	}
	mo = m.G17
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, hf, mp)
	a = m.M
	if mq == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	hg = Fn8120(m, cB)
	a = m.M
	if hg == 0 {
		goto T
	}
	O = hg
	goto aT
dk:
	mu = m.Env.PyObject_GetAttr(m, O, hh)
	a = m.M
	at = mu
	goto dl
dm:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hm {
		goto aX
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hn
	if hn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	if mv != at {
		goto dv
	}
	mw = m.G1
	ho = 0
	mx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	my = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[149])))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mA = m.Env.PyObject_SetItem(m, mx, my, mz)
	a = m.M
	if ho <= mA {
		goto dw
	}
	j = 716
	k = f
	l = ho
	goto b
dv:
	hA = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[165])))
	cD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[161])))
	mK = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, cD, mK)
	a = m.M
	if a1 == 0 {
		goto dx
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hB {
		P = a1
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hB + 1
	P = a1
aY:
	mO = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[167])))
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hF == 0 {
		goto dy
	}
	mQ = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, P, hE)
	a = m.M
	au = mQ
dz:
	if au != 0 {
		goto dA
	}
	D = 720
	E = P
	F = f
	G = 0
	goto e
dw:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hp {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hp + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	mB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	hq = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[151])))
	bA = m.Env.PyObject_VectorcallMethod(m, mD, b+96, int32(-2147483646), hq)
	a = m.M
	Fn8074(m, bz)
	a = m.M
	if bA == 0 {
		j = 717
		k = f
		l = hq
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aZ:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ht = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ht {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	mE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mG
	bC = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[152])))
	a0 = m.Env.PyObject_VectorcallMethod(m, mI, b+96, int32(-2147483644), bC)
	a = m.M
	Fn8074(m, bB)
	a = m.M
	hu = 718
	if a0 == bC {
		j = hu
		k = f
		l = bC
		goto b
	}
	hv = Fn8321(m, l0, a0, b+124)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hw {
		goto a0
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hx
	if hx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	if hv == 1 {
		goto dD
	}
	if hv != 0 {
		j = hu
		k = f
		l = bC
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hy {
		aw = f
		goto p
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hz
	if hz != 0 {
		aw = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aw = f
	goto p
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ai = b
	goto h
dx:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto dE
	}
	mL = m.G17
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, hC, mM)
	a = m.M
	if mN == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	hD = Fn8120(m, cD)
	a = m.M
	if hD == 0 {
		goto U
	}
	P = hD
	goto aY
dy:
	mR = m.Env.PyObject_GetAttr(m, P, hE)
	a = m.M
	au = mR
	goto dz
dA:
	hG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hG {
		goto a1
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hH
	if hH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a1:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hI {
		goto a2
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ
	if hJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	if mS != au {
		x = W
		goto i
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mU = m.G5
	if mT != mU {
		x = W
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hK = *(*int32)(unsafe.Add(a, uint32(cE)))
	mV = m.G5
	if 1073741823 < hK {
		bD = mV
		hL = cE
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hK + 1
	mW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = mX
	hL = mW
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		goto a3
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hN
	if hN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		hP = cF
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hP = mY
dG:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hP
	if bE == 0 {
		x = W
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hQ {
		x = W
		goto i
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hR
	if hR != 0 {
		x = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	x = W
	goto i
bb:
	in = 21592
	goto bc
}
func Fn10307(m *base.Module) int32 {
	a := m.M
	var ch, b, aM, c, af, ci, cj, ck, cl, cm, aN, ag, cn, co, cp, cq int32
	var cr, aO, ah, cs, ct, cu, cv, cw, aP, t, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aQ, ai, cI, cJ, cK, cL, cM, aR, aj, cN, cO int32
	var cP, cQ, cR, aS, aT, aI, cS, cT, cU, cV, aU, ak, cW, cX, cY, cZ int32
	var c0, aV, L, c1, c2, c3, c4, c5, c6, c7, aW, E, c8, c9, da, aX int32
	var db, dc, dd, de, aY, N, df, dg, dh, di, dj, dk, dl, aZ, x, dm int32
	var dn, do, dp, a0, dq, dr, ds, dt, a1, y, du, dv, dw, dx, a2, dy int32
	var dz, dA, dB, a3, al, dC, dD, dE, dF, dG, a4, am, dH, dI, dJ, dK int32
	var dL, a5, F, dM, a6, dN, dO, dP, dQ, dR, dS, a7, an, dT, a8, dU int32
	var dV, dW, a9, n, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var ba, o, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bb, p int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, bc, q, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bd, O, eJ, eK, eL, eM int32
	var eN, eO, eP, be, P, eQ, eR, eS, eT, eU, eV, eW, bf, ao, eX, eY int32
	var eZ, e0, e1, bg, Z, e2, e3, e4, e5, e6, e7, bh, aa, e8, e9, fa int32
	var fb, fc, fd, bi, ap, fe, ff, fg, fh, fi, bj, aq, fj, fk, fl, fm int32
	var fn, bk, ar, fo, fp, fq, fr, fs, bl, Q, ft, fu, fv, fw, fx, fy int32
	var fz, bm, h, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, bn, u, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bo, R int32
	var fZ, f0, f1, f2, f3, f4, f5, bp, z, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, bq, A, gf, gg, gh, gi, gj, gk, gl, gm, gn, br, r, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bs, ab, gB, gC, gD int32
	var gE, gF, gG, bt, j, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, bu, k, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, bv, l, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var bw, s, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, bx, B int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, by, d, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bz int32
	var i, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, bA int32
	var as, id, ie, ig, ih, ii, bB, v, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, bC, S, iu, iv, iw, ix, iy, iz, iA, bD, f, iB, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bE, e, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, aJ, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, bF, T, i9, ja, jb, jc, jd, je, jf, bG, ac, jg, jh int32
	var ji, jj, jk, jl, bH, at, jm, jn, jo, jp, jq, bI, U, jr, js, jt int32
	var ju, jv, jw, jx, bJ, G, jy, jz, jA, jB, jC, jD, jE, jF, bK, C int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, bL, au, jP, jQ, jR, jS, jT int32
	var bM, w, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, bN, g, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, bO, av, kj int32
	var kk, kl, km, kn, bP, aw, ko, kp, kq, kr, ks, bQ, ax, kt, ku, kv int32
	var kw, kx, bR, ay, ky, kz, kA, kB, kC, bS, H, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, bT, az, kL, kM, kN, kO, kP, bU, I, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, bV, aA, kY, kZ, k0, k1, k2, bW, V, k3, k4, k5 int32
	var k6, k7, k8, k9, bX, aB, la, lb, lc, ld, le, bY, W, lf, lg, lh int32
	var li, lj, lk, ll, bZ, aC, lm, ln, lo, lp, lq, b0, X, lr, ls, lt int32
	var lu, lv, lw, lx, b1, ad, ly, lz, lA, lB, lC, lD, b2, D, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, b3, aD, lN, lO, lP, lQ, lR, b4, J int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, b5, aE, l0, l1, l2, l3, l4, b6 int32
	var K, l5, l6, l7, l8, l9, ma, mb, mc, b7, aF, md, me, mf, mg, mh int32
	var b8, ae, mi, mj, mk, ml, mm, mn, b9, aG, mo, mp, mq, mr, ms, ca int32
	var Y, mt, mu, mv, mw, mx, my, mz, cb, cc, cd, aK, ce, aL, cf, cg int32
	var aH int32
	var mA, mB int64
	ch = m.G0
	b = ch - 416
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aH = aM
		goto b
	}
	af = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171])))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[172])))
	aN = Fn10341(m, b+332, b+336, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[173]))) = aN
	if aN == 0 {
		goto a
	}
	ag = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[171])))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[175])))
	aO = Fn10341(m, b+328, b+336, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[176]))) = aO
	if aO == 0 {
		goto a
	}
	ah = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[171])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	aP = Fn10341(m, b+324, b+336, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178]))) = aP
	if aP == 0 {
		goto a
	}
	t = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cH
	aQ = Fn10341(m, b+320, b+336, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189]))) = aQ
	if aQ == 0 {
		goto a
	}
	ai = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[170])))
	cL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[192])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[193])))
	aR = Fn10341(m, b+316, b+336, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[194]))) = aR
	if aR == 0 {
		goto a
	}
	aj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[170])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[192])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[196])))
	aS = Fn10341(m, b+312, b+336, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[197]))) = aS
	if aS == 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aT
	aI = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[170])))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[199])))
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[200])))
	aU = Fn10341(m, b+308, b+336, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[201]))) = aU
	if aU == aT {
		goto a
	}
	ak = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[204])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[205])))
	aV = Fn10341(m, b+304, b+336, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[206]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[170])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[208])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	aW = Fn10341(m, b+300, b+336, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[210]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = da
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aX
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	aY = Fn10341(m, b+296, b+336, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[215]))) = aY
	if aY == 0 {
		goto a
	}
	N = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[170])))
	dk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	dl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[220])))
	aZ = Fn10341(m, b+292, b+336, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[221]))) = aZ
	if aZ == 0 {
		goto a
	}
	x = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dp
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	a1 = Fn10341(m, b+288, b+336, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227]))) = a1
	if a1 == 0 {
		goto a
	}
	y = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dx
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a2
	dy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	a3 = Fn10341(m, b+284, b+336, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170])))
	dF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[232])))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[233])))
	a4 = Fn10341(m, b+280, b+336, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[234]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[236])))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[233])))
	a5 = Fn10341(m, b+276, b+336, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[237]))) = a5
	if a5 == 0 {
		goto a
	}
	F = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dM
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a6
	dN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[243])))
	a7 = Fn10341(m, b+272, b+336, dR, a6, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244]))) = a7
	if a7 == 0 {
		goto a
	}
	an = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dT
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a8
	dU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[170])))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[247])))
	a9 = Fn10341(m, b+268, b+336, dV, a8, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[248]))) = a9
	if a9 == 0 {
		goto a
	}
	n = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d8
	ba = Fn10341(m, b+264, b+336, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257]))) = ba
	if ba == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	bb = Fn10341(m, b+260, b+336, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264]))) = bb
	if bb == 0 {
		goto a
	}
	p = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = el
	em = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = em
	en = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	ev = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	bc = Fn10341(m, b+256, b+336, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266]))) = bc
	if bc == 0 {
		goto a
	}
	q = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eI
	bd = Fn10341(m, b+252, b+336, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268]))) = bd
	if bd == 0 {
		goto a
	}
	O = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[272])))
	be = Fn10341(m, b+248, b+336, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[273]))) = be
	if be == 0 {
		goto a
	}
	P = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	eV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[275])))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[276])))
	bf = Fn10341(m, b+244, b+336, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[277]))) = bf
	if bf == 0 {
		goto a
	}
	ao = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[170])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[279])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[280])))
	bg = Fn10341(m, b+240, b+336, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[281]))) = bg
	if bg == 0 {
		goto a
	}
	Z = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[170])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[284])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[280])))
	bh = Fn10341(m, b+236, b+336, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[285]))) = bh
	if bh == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[288])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[289])))
	bi = Fn10341(m, b+232, b+336, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[290]))) = bi
	if bi == 0 {
		goto a
	}
	ap = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[170])))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[292])))
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[293])))
	bj = Fn10341(m, b+228, b+336, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[294]))) = bj
	if bj == 0 {
		goto a
	}
	aq = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[170])))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[292])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[296])))
	bk = Fn10341(m, b+224, b+336, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[297]))) = bk
	if bk == 0 {
		goto a
	}
	ar = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[170])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[292])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[296])))
	bl = Fn10341(m, b+220, b+336, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[299]))) = bl
	if bl == 0 {
		goto a
	}
	Q = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305])))
	bm = Fn10341(m, b+216, b+336, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[306]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	bn = Fn10341(m, b+212, b+336, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318]))) = bn
	if bn == 0 {
		goto a
	}
	u = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	fW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[319])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[320])))
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fY
	bo = Fn10341(m, b+208, b+336, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[322]))) = bo
	if bo == 0 {
		goto a
	}
	R = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[326])))
	bp = Fn10341(m, b+204, b+336, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[327]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	gd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[332])))
	ge = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[333])))
	bq = Fn10341(m, b+200, b+336, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[334]))) = bq
	if bq == 0 {
		goto a
	}
	A = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170])))
	gm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[339])))
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[340])))
	br = Fn10341(m, b+196, b+336, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[341]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[344])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[345])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gA
	bs = Fn10341(m, b+192, b+336, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347]))) = bs
	if bs == 0 {
		goto a
	}
	ab = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[170])))
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[350])))
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[351])))
	bt = Fn10341(m, b+188, b+336, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[352]))) = bt
	if bt == 0 {
		goto a
	}
	j = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[354])))
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[355])))
	bu = Fn10341(m, b+184, b+336, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[356]))) = bu
	if bu == 0 {
		goto a
	}
	k = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	bv = Fn10341(m, b+180, b+336, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361]))) = bv
	if bv == 0 {
		goto a
	}
	l = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	hi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[365])))
	hj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[366])))
	bw = Fn10341(m, b+176, b+336, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[367]))) = bw
	if bw == 0 {
		goto a
	}
	s = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	ht = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[368])))
	hu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[369])))
	hv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hv
	bx = Fn10341(m, b+172, b+336, hs, ht, hu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[371]))) = bx
	if bx == 0 {
		goto a
	}
	B = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	hD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[373])))
	hE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[374])))
	by = Fn10341(m, b+168, b+336, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[375]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hK
	mA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mA
	hL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	hX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY
	bz = Fn10341(m, b+164, b+336, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389]))) = bz
	if bz == 0 {
		goto a
	}
	i = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	ib = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	bA = Fn10341(m, b+160, b+336, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397]))) = bA
	if bA == 0 {
		goto a
	}
	as = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[170])))
	ih = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[399])))
	ii = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[400])))
	bB = Fn10341(m, b+156, b+336, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[401]))) = bB
	if bB == 0 {
		goto a
	}
	v = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = im
	in = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[407])))
	is = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[408])))
	it = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = it
	bC = Fn10341(m, b+152, b+336, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[410]))) = bC
	if bC == 0 {
		goto a
	}
	S = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[170])))
	iz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[412])))
	iA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[413])))
	bD = Fn10341(m, b+148, b+336, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[414]))) = bD
	if bD == 0 {
		goto a
	}
	f = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	iO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[424])))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[425])))
	bE = Fn10341(m, b+144, b+336, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[426]))) = bE
	if bE == 0 {
		goto a
	}
	e = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iY
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aJ
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434])))
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i8
	bF = Fn10341(m, b+140, b+336, i5, i6, i7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436]))) = bF
	if bF == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[170])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[438])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[439])))
	bG = Fn10341(m, b+136, b+336, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[440]))) = bG
	if bG == 0 {
		goto a
	}
	ac = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[170])))
	jk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[443])))
	jl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[444])))
	bH = Fn10341(m, b+132, b+336, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[445]))) = bH
	if bH == 0 {
		goto a
	}
	at = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	jp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[447])))
	jq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[448])))
	bI = Fn10341(m, b+128, b+336, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[449]))) = bI
	if bI == 0 {
		goto a
	}
	U = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	jw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[451])))
	jx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[452])))
	bJ = Fn10341(m, b+124, b+336, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[453]))) = bJ
	if bJ == 0 {
		goto a
	}
	G = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[170])))
	jE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[455])))
	jF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[456])))
	bK = Fn10341(m, b+120, b+336, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[457]))) = bK
	if bK == 0 {
		goto a
	}
	C = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[460])))
	jO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[461])))
	bL = Fn10341(m, b+116, b+336, jM, jN, jO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[462]))) = bL
	if bL == 0 {
		goto a
	}
	au = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[170])))
	jS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[464])))
	jT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[465])))
	bM = Fn10341(m, b+112, b+336, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[466]))) = bM
	if bM == 0 {
		goto a
	}
	w = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jW
	mB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = mB
	jX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[471])))
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[472])))
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j3
	bN = Fn10341(m, b+108, b+336, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[474]))) = bN
	if bN == 0 {
		goto a
	}
	g = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[483])))
	ki = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[484])))
	bO = Fn10341(m, b+104, b+336, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[485]))) = bO
	if bO == 0 {
		goto a
	}
	av = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170])))
	km = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[487])))
	kn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[488])))
	bP = Fn10341(m, b+100, b+336, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[489]))) = bP
	if bP == 0 {
		goto a
	}
	aw = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	kr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[491])))
	ks = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[492])))
	bQ = Fn10341(m, b+96, b+336, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[493]))) = bQ
	if bQ == 0 {
		goto a
	}
	ax = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[170])))
	kw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[495])))
	kx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[496])))
	bR = Fn10341(m, b+92, b+336, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[497]))) = bR
	if bR == 0 {
		goto a
	}
	ay = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[170])))
	kB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[499])))
	kC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[500])))
	bS = Fn10341(m, b+88, b+336, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[501]))) = bS
	if bS == 0 {
		goto a
	}
	H = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	kJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[505])))
	kK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[506])))
	bT = Fn10341(m, b+84, b+336, kI, kJ, kK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[507]))) = bT
	if bT == 0 {
		goto a
	}
	az = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[170])))
	kO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[509])))
	kP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[500])))
	bU = Fn10341(m, b+80, b+336, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[510]))) = bU
	if bU == 0 {
		goto a
	}
	I = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	kW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[513])))
	kX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[514])))
	bV = Fn10341(m, b+76, b+336, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[515]))) = bV
	if bV == 0 {
		goto a
	}
	aA = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[170])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[518])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[500])))
	bW = Fn10341(m, b+72, b+336, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[519]))) = bW
	if bW == 0 {
		goto a
	}
	V = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[170])))
	k8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[522])))
	k9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[523])))
	bX = Fn10341(m, b+68, b+336, k7, k8, k9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[524]))) = bX
	if bX == 0 {
		goto a
	}
	aB = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[170])))
	ld = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[526])))
	le = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[527])))
	bY = Fn10341(m, b+64, b+336, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[528]))) = bY
	if bY == 0 {
		goto a
	}
	W = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[170])))
	lk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[531])))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[532])))
	bZ = Fn10341(m, b+60, b+336, lj, lk, ll, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[533]))) = bZ
	if bZ == 0 {
		goto a
	}
	aC = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[170])))
	lp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[535])))
	lq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[500])))
	b0 = Fn10341(m, b+56, b+336, lo, lp, lq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[536]))) = b0
	if b0 == 0 {
		goto a
	}
	X = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[170])))
	lw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[538])))
	lx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[539])))
	b1 = Fn10341(m, b+52, b+336, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[540]))) = b1
	if b1 == 0 {
		goto a
	}
	ad = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170])))
	lC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[543])))
	lD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[544])))
	b2 = Fn10341(m, b+48, b+336, lB, lC, lD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[545]))) = b2
	if b2 == 0 {
		goto a
	}
	D = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	lL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[548])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[549])))
	b3 = Fn10341(m, b+44, b+336, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[550]))) = b3
	if b3 == 0 {
		goto a
	}
	aD = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[170])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[552])))
	lR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[553])))
	b4 = Fn10341(m, b+40, b+336, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[554]))) = b4
	if b4 == 0 {
		goto a
	}
	J = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	lY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[556])))
	lZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[557])))
	b5 = Fn10341(m, b+36, b+336, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[558]))) = b5
	if b5 == 0 {
		goto a
	}
	aE = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[170])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[560])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[561])))
	b6 = Fn10341(m, b+32, b+336, l2, l3, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[562]))) = b6
	if b6 == 0 {
		goto a
	}
	K = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	mb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[565])))
	mc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[566])))
	b7 = Fn10341(m, b+28, b+336, ma, mb, mc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[567]))) = b7
	if b7 == 0 {
		goto a
	}
	aF = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[170])))
	mg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[569])))
	mh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[500])))
	b8 = Fn10341(m, b+24, b+336, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[570]))) = b8
	if b8 == 0 {
		goto a
	}
	ae = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[170])))
	mm = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[573])))
	mn = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[574])))
	b9 = Fn10341(m, b+20, b+336, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[575]))) = b9
	if b9 == 0 {
		goto a
	}
	aG = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[170])))
	mr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[578])))
	ms = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[553])))
	ca = Fn10341(m, b+16, b+336, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[579]))) = ca
	if ca == 0 {
		goto a
	}
	Y = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170])))
	my = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[581])))
	mz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[582])))
	cb = Fn10341(m, b+12, b+336, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[583]))) = cb
	if cb == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		aH = 0
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	aK = 0
	if cd == aK {
		cg = aK
		goto c
	}
	aH = aK
b:
	m.G0 = b + 416
	return aH
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aH = cg
	goto b
a:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		aH = aM
		goto b
	}
	aL = -1
	cf = ce + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		aH = aL
		goto b
	}
	cg = aL
	goto c
}
func Fn10871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kg, b, eE, kh, cP, ki, a8, eF, eG, kj, kk, kl, eH, A, km, eI int32
	var kn, eJ, ko, kp, B, y, eK, eL, kq, kr, cQ, cR, eM, eN, eO, eP int32
	var a9, eQ, aD, eR, eS, e, eT, eU, eV, eW, ks, kt, ku, eX, cS, eY int32
	var eZ, e0, kv, kw, kx, ky, kz, kA, e1, e2, cT, e3, e4, kB, ba, d int32
	var e5, kC, cU, kD, bb, e6, kE, e7, e8, kF, kG, kH, cV, kI, bc, cW int32
	var e9, kJ, kK, fa, kL, cX, kM, bd, fb, fc, kN, kO, kP, fd, f, be int32
	var kQ, fe, kR, kS, kT, kU, ff, kV, bf, cY, fg, cZ, fh, fi, fj, fk int32
	var bg, c0, fl, c1, c2, c3, kW, kX, c4, fm, kY, c5, fn, kZ, fo, fp int32
	var C, k0, k1, k2, k3, k4, co, fq, fr, k5, k6, k7, fs, k8, k9, ft int32
	var la, lb, lc, ld, le, fu, lf, lg, lh, li, D, lj, lk, ll, lm, ln int32
	var cp, fv, fw, ak, fx, lo, lp, bh, fy, cq, s, fz, fA, fB, lq, c6 int32
	var lr, bi, fC, fD, ls, lt, lu, fE, ao, c7, fF, fG, fH, fI, lv, c8 int32
	var lw, bj, fJ, fK, lx, ly, lz, fL, t, fM, lA, lB, aE, c9, fN, fO int32
	var fP, lC, lD, lE, lF, lG, lH, lI, lJ, fQ, fR, lK, aF, bk, fS, fT int32
	var fU, fV, i, fW, lL, da, lM, bl, fX, fY, lN, lO, lP, fZ, u, f0 int32
	var lQ, lR, aG, db, f1, f2, f3, lS, lT, lU, lV, lW, lX, lY, lZ, f4 int32
	var f5, l2, aH, al, h, f6, f7, l3, ap, l4, f8, l5, l6, l7, bm, dc int32
	var f9, dd, ga, gb, gc, gd, bn, ge, de, df, dg, l8, l9, dh, gf, ma int32
	var mb, di, gg, mc, md, bo, gh, cr, gi, gj, me, mf, aI, dj, gk, gl int32
	var gm, mg, mh, mi, mj, mk, ml, mm, mn, gn, gp, mo, aJ, z, gq, gr int32
	var gs, mp, dk, mq, bp, gt, gu, mr, ms, mt, gv, E, mu, mv, dl, dm int32
	var gw, gx, gy, gz, aK, bq, gA, gB, gC, p, gD, gE, gF, gG, gH, mw int32
	var mx, gI, gJ, cs, gK, my, gL, dn, gM, gN, br, mz, mA, mB, mC, do int32
	var gO, gP, gQ, mD, mE, mF, ct, gR, dp, gS, gT, dq, gU, bs, bt, gV int32
	var gW, w, gX, gY, mG, dr, aq, bu, gZ, mH, mI, bv, g0, g1, g2, g3 int32
	var g4, ar, as, g5, g6, g7, g8, g9, ha, mJ, ds, dt, bw, mK, hb, mL int32
	var hc, mM, du, mN, bx, hd, he, mO, mP, mQ, mR, mS, hf, F, mT, hg int32
	var mU, hh, mV, mW, G, mX, hi, hj, hk, mY, mZ, dv, dw, hl, hm, hn int32
	var ho, hp, aL, hq, by, m0, m1, bz, hr, hs, ht, hu, m2, m3, m4, hv int32
	var hw, hx, m5, hy, m6, hz, hA, hB, dx, dy, dz, aM, hC, hD, m7, dA int32
	var m8, bA, hE, hF, m9, na, nb, hG, H, nc, nd, dB, dC, hH, hI, hJ int32
	var hK, hL, aN, bB, hM, hN, k, hO, hP, hQ, hR, hS, ne, nf, hT, hU int32
	var cu, hV, ng, hW, dD, hX, hY, bC, nh, ni, nj, nk, dE, hZ, h0, h1 int32
	var nl, nm, nn, cv, h2, dF, h3, h4, dG, h5, bD, bE, h6, h7, x, h8 int32
	var h9, no, dH, at, bF, ia, np, nq, aO, ib, ic, dI, dJ, dK, dL, v int32
	var g, c, au, nr, ns, j, nt, nu, nv, id, bG, ie, ig, ih, nw, nx int32
	var ny, nz, nA, ii, dM, nB, nC, I, ij, ik, nD, nE, nF, cw, am, il int32
	var im, in, nG, nH, nI, nJ, dN, dO, o, l, nK, nL, io, ip, iq, ir int32
	var nM, nN, nO, nP, dP, is, n, nQ, nR, q, it, iu, nS, nT, av, nU int32
	var nV, aP, aw, iv, iw, ix, iy, nW, nX, aQ, aR, iz, iA, iB, iC, iD int32
	var dQ, ax, iE, iF, iG, nY, dR, nZ, bH, iH, iI, n0, n1, n2, iJ, ay int32
	var an, iK, iL, iM, iN, iO, n3, dS, n4, bI, iP, iQ, n5, n6, n7, iR int32
	var J, n8, iS, n9, iT, oa, ob, K, iU, iV, oc, od, dT, dU, iW, iX int32
	var iY, iZ, bJ, i0, aS, i1, az, i2, i3, i4, i5, i6, oe, of, og, i7 int32
	var oh, oi, oj, i8, i9, ja, jb, dV, jc, jd, je, jf, dW, ok, jg, jh int32
	var ji, jj, dX, jk, jl, ol, om, on, cx, cy, cz, cA, r, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, aT, jm, jn, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, jo, jp, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, dY, dZ, aU, b7, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var jD, jE, jF, jG, d9, ea, eb, jH, ec, ed, ee, ef, eg, eh, ei, jI int32
	var cO, aA, aB, aC, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ej int32
	var jJ, jK, L, N, O, P, Q, R, S, T, U, V, W, X, b8, b9 int32
	var ek, el, em, en, eo, ep, eq, a6, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, jL, er, es, et, ca, eu, ev, ew, ex, ey, ez, eA int32
	var eB, jM, jN, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var cm, cn int32
	var oo, op, j6, eC, j7, j8, oq, or, j9, ka, os, ot, kb, kc, ou, ov int64
	var kd, ke, ow, ox, kf, eD int64
	var oy, oz, a7, oA, oB, oC float64
	_, _, _, _, _ = mC, mF, nk, nn, on
	kg = m.G0
	b = kg - 80
	m.G0 = b
	eE = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[584])))
	cP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[585])))
	ki = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cP, ki)
	a = m.M
	if a8 == 0 {
		goto bv
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		A = a8
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
	A = a8
ad:
	km = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[586])))
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if eJ == 0 {
		goto bw
	}
	ko = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, A, eI)
	a = m.M
	B = ko
bx:
	if B != 0 {
		goto by
	}
	y = 0
	cB = b
	cC = y
	cD = A
	cE = y
	cF = 866
	cG = y
	cH = y
	cI = y
	cJ = y
	cK = y
	cL = y
	cM = y
	cN = y
bz:
	jo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jo {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jp
	if jp != 0 {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bV = cB
	bW = cC
	bX = cE
	bY = cF
	bZ = cG
	b0 = cH
	b1 = cI
	b2 = cJ
	b3 = cK
	b4 = cL
	b5 = cM
	b6 = cN
w:
	if bX != 0 {
		goto bA
	}
	d9 = bV
	ea = bW
	eb = b1
	jH = bY
	ec = bZ
	ed = b0
	ee = b6
	ef = b3
	eg = b5
	eh = b4
	ei = b2
bB:
	jI = m.G1
	Fn10645(m, jI+94526, jH, jI+2510)
	a = m.M
	cO = 0
	if ec != 0 {
		er = d9
		es = ea
		et = eb
		ca = ec
		eu = ed
		ev = ee
		ew = cO
		ex = cO
		ey = ef
		ez = eg
		eA = eh
		eB = ei
		goto x
	}
	cb = d9
	cc = ea
	cd = cO
	ce = eb
	cf = ed
	cg = ee
	ch = cO
	ci = ef
	cj = eg
	ck = eh
	cl = ei
bC:
	if cf == 0 {
		goto y
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jO {
		goto y
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jP
	if jP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
y:
	if cc == 0 {
		goto z
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jQ {
		goto z
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jR
	if jR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
z:
	if ce == 0 {
		goto A
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jS {
		goto A
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jT
	if jT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
A:
	if cl == 0 {
		goto B
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jU {
		goto B
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jV
	if jV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
B:
	if ci == 0 {
		goto C
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jW {
		goto C
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jX
	if jX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
C:
	if ck == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	if cj == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
E:
	if cg == 0 {
		goto F
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j2 {
		goto F
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j3
	if j3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
F:
	if ch == 0 {
		cm = cb
		cn = cd
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j4 {
		cm = cb
		cn = cd
		goto m
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j5
	if j5 != 0 {
		cm = cb
		cn = cd
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	cm = cb
	cn = cd
m:
	m.G0 = cm + 80
	return cn
x:
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto ae
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	cb = er
	cc = es
	cd = ex
	ce = et
	cf = eu
	cg = ev
	ch = ew
	ci = ey
	cj = ez
	ck = eA
	cl = eB
	goto bC
b:
	jL = m.G1
	Fn10645(m, jL+94526, ab, jL+2510)
	a = m.M
	er = Y
	es = Z
	et = aa
	ca = ac
	eu = ad
	ev = ae
	ew = af
	ex = 0
	ey = ag
	ez = ah
	eA = ai
	eB = aj
	goto x
G:
	a6 = 0
	Y = b
	Z = en
	aa = eo
	ab = ep
	ac = e
	ad = eq
	ae = a6
	af = a6
	ag = a6
	ah = a6
	ai = a6
	aj = a6
	goto b
H:
	en = ek
	eo = 0
	ep = el
	eq = em
	goto G
i:
	ek = 0
	el = b8
	em = b9
	goto H
I:
	b8 = 870
	b9 = d
	goto i
c:
	Y = L
	Z = T
	aa = Q
	ab = N
	ac = O
	ad = P
	ae = R
	af = S
	ag = U
	ah = V
	ai = W
	aj = X
	goto b
n:
	ej = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jJ {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jK
	if jK != 0 {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	L = b
	N = aX
	O = e
	P = aY
	Q = aZ
	R = a0
	S = ej
	T = a1
	U = a2
	V = a3
	W = a4
	X = a5
	goto c
e:
	aV = 0
	aW = aA
	aX = aB
	aY = d
	aZ = aV
	a0 = aV
	a1 = aC
	a2 = aV
	a3 = aV
	a4 = aV
	a5 = aV
	goto n
J:
	jD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jD {
		goto af
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE
	if jE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
af:
	if aU == 0 {
		goto K
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jF {
		goto K
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jG
	if jG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	d9 = dY
	ea = dZ
	eb = d2
	jH = d0
	ec = d1
	ed = d4
	ee = d3
	ef = d5
	eg = d6
	eh = d7
	ei = d8
	goto bB
ag:
	dY = jq
	dZ = jr
	aU = js
	b7 = jt
	d0 = ju
	d1 = jv
	d2 = jx
	d3 = jy
	d4 = jw
	d5 = jz
	d6 = jA
	d7 = jB
	d8 = jC
	goto J
L:
	e5 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[584])))
	cU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[587])))
	kD = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cU, kD)
	a = m.M
	if bb == 0 {
		goto bD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if e6 < 1073741824 {
		goto bE
	}
	kE = m.G5
	if bb != kE {
		goto M
	}
N:
	hD = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[584])))
	dA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[588])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dA, m8)
	a = m.M
	if bA == 0 {
		goto bF
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hE {
		H = bA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE + 1
	H = bA
ah:
	nc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nd = m.G28
	if nc == nd {
		goto bG
	}
	hL = b + 76
	aN = 0
	bB = H
	hM = -2147483648
bH:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	k = Fn10635(m, bB, hL, hM)
	a = m.M
	if aN == hN {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	hQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hQ {
		goto ai
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hR
	if hR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ai:
	if k == 0 {
		goto I
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ne = m.G29
	if hS == ne {
		goto bI
	}
	nf = m.G12
	if hS != nf {
		goto bJ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hT != 2 {
		bC = hT
		goto aj
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hV {
		hW = hU
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hV + 1
	ng = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hW = ng
bK:
	dD = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hX <= 1073741823 {
		h4 = hX
		dG = dD
		h5 = cu
		goto ak
	}
	bD = dD
	bE = cu
al:
	h6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h6 {
		v = bD
		g = d
		c = bE
		goto f
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h7
	if h7 != 0 {
		v = bD
		g = d
		c = bE
		goto f
	}
	dI = k
	dJ = bD
	dK = d
	dL = bE
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	v = dJ
	g = dK
	c = dL
f:
	au = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[589])))
	j = Fn10831(m, g, ns, au)
	a = m.M
	if j != 0 {
		goto bL
	}
	ij = 884
	ik = 0
bM:
	i9 = ij
	ja = 0
	jb = ik
bN:
	dV = 0
	Y = b
	Z = c
	aa = v
	ab = i9
	ac = e
	ad = g
	ae = dV
	af = au
	ag = ja
	ah = dV
	ai = dV
	aj = jb
	goto b
o:
	if ba != 0 {
		d = ba
		goto L
	}
	b8 = 867
	b9 = 0
	goto i
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eZ != 0 {
		goto bP
	}
	cT = e2
bQ:
	e3 = 1000000
	e4 = base.I32_div_s(cT, e3)
	kB = m.Env.PyLong_FromLong(m, e4-base.B2i32(cT < e4*e3))
	a = m.M
	ba = kB
	goto o
P:
	e1 = m.G1
	Fn10645(m, e1+94526, 866, e1+2510)
	a = m.M
	cm = b
	cn = 0
	goto m
bv:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto bR
	}
	kj = m.G17
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, eG, kk)
	a = m.M
	if kl == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	eH = Fn10651(m, cP)
	a = m.M
	if eH == 0 {
		goto P
	}
	A = eH
	goto ad
bw:
	kp = m.Env.PyObject_GetAttr(m, A, eI)
	a = m.M
	B = kp
	goto bx
by:
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto an
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	kq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kr = m.G28
	if kq == kr {
		goto bS
	}
	a9 = B
	eQ = b + 76
	aD = 0
	eR = -2147483648
bT:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	e = Fn10635(m, a9, eQ, eR)
	a = m.M
	if aD == eS {
		goto Q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto Q
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ao:
	if e == 0 {
		goto P
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G25
	ku = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[590])))
	if ks != kt {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS&1 == 0 {
		goto bV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		d = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eY + 1
	d = e
	goto L
bS:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eN + 1
bX:
	eO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eO {
		goto ap
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eP
	if eP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	a9 = cQ
	eQ = b + 72
	aD = cR
	eR = 1
	goto bT
bU:
	kA = m.Env.PyNumber_FloorDivide(m, e, eX)
	a = m.M
	ba = kA
	goto o
bV:
	eZ = cS & 2
	e0 = int32(uint32(cS) >> 3)
	if e0 == 1 {
		goto bO
	}
	if e0 != 2 {
		goto bY
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	j6 = oo<<30 | op
	if eZ != 0 {
		goto bZ
	}
	eC = j6
b0:
	j7 = 1000000
	j8 = base.I64_div_s(eC, j7)
	kv = m.Env.PyLong_FromLongLong(m, j8-base.I64_extend_i32_u(base.B2i32(eC < j8*j7)))
	a = m.M
	ba = kv
	goto o
bY:
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+116))
	kz = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, eX)
	a = m.M
	ba = kz
	goto o
bZ:
	eC = 0 - j6
	goto b0
bP:
	cT = 0 - e2
	goto bQ
p:
	jm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jm {
		goto aq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jn
	if jn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if bL == 0 {
		bV = b
		bW = bK
		bX = bM
		bY = bN
		bZ = e
		b0 = bO
		b1 = bP
		b2 = bQ
		b3 = bR
		b4 = bS
		b5 = bT
		b6 = bU
		goto w
	}
	cB = b
	cC = bK
	cD = bL
	cE = bM
	cF = bN
	cG = e
	cH = bO
	cI = bP
	cJ = bQ
	cK = bR
	cL = bS
	cM = bT
	cN = bU
	goto bz
R:
	r = 0
	if cA == r {
		Y = b
		Z = cx
		aa = r
		ab = cy
		ac = e
		ad = cz
		ae = r
		af = r
		ag = r
		ah = r
		ai = r
		aj = r
		goto b
	}
	bK = cx
	bL = r
	bM = r
	bN = cy
	bO = cz
	bP = r
	bQ = r
	bR = r
	bS = r
	bT = r
	bU = r
	aT = cA
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jh
	jk = m.G1
	if dX == 0 {
		goto b1
	}
	jl = 102944
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jk + jl
	ol = m.G35
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, jk+44210, b+32)
	a = m.M
	cx = jg
	cy = ji
	cz = jj
	cA = dX
	goto R
as:
	jd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jd {
		goto at
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = je
	if je != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	jf = 870
	dW = 0
	ok = Fn10754(m)
	a = m.M
	if ok == dW {
		jg = dW
		jh = jc
		ji = jf
		jj = d
		dX = at
		goto ar
	}
	cx = dW
	cy = jf
	cz = d
	cA = at
	goto R
q:
	b8 = 869
	b9 = d
	goto i
M:
	fa = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[584])))
	cX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[587])))
	kM = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cX, kM)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fb {
		f = bd
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb + 1
	f = bd
au:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kQ = m.G22
	if be != kQ {
		goto b4
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kR = m.G22
	if fe != kR {
		goto b5
	}
	oy = *(*float64)(unsafe.Add(a, uint32(d)+8))
	oz = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(oy, oz) == 0 {
		goto d
	}
	s = 1
a:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		goto av
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	if s != 0 {
		goto N
	}
	fB = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[584])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[587])))
	lr = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c6, lr)
	a = m.M
	if bi == 0 {
		goto b6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		ao = bi
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC + 1
	ao = bi
aw:
	c7 = 0
	fF = Fn10756(m, d, ao)
	a = m.M
	if c7 <= fF {
		goto b7
	}
	aA = ao
	aB = 872
	aC = c7
	goto e
ax:
	if 1073741823 < cW {
		goto ay
	}
	e9 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	kJ = m.G5
	if bc == kJ {
		goto N
	}
	goto M
bD:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto b8
	}
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, e8, kG)
	a = m.M
	if kH == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	cV = Fn10651(m, cU)
	a = m.M
	if cV == 0 {
		goto q
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = cV
	cW = kI
	goto ax
bE:
	e7 = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	bc = bb
	cW = e7
	goto ax
ay:
	kK = m.G5
	if bc == kK {
		goto N
	}
	goto M
b3:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto b9
	}
	kN = m.G17
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fc, kO)
	a = m.M
	if kP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fd = Fn10651(m, cX)
	a = m.M
	if fd == 0 {
		goto q
	}
	f = fd
	goto au
r:
	s = base.B2i32(0 < cq)
	goto a
S:
	if bh == 0 {
		s = c0
		goto a
	}
	if bf&2 != 0 {
		goto ca
	}
	fy = bh
cb:
	cq = fy
	goto r
d:
	s = 0
	goto a
T:
	aA = f
	aB = 869
	aC = 0
	goto e
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = lo - lp
	goto S
g:
	fx = 0
	if fx <= ak {
		s = ak
		goto a
	}
	aA = f
	aB = 869
	aC = fx
	goto e
h:
	D = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if D == 0 {
		goto T
	}
	lj = m.G23
	if D == lj {
		goto az
	}
	lk = m.G24
	if D == lk {
		goto az
	}
	ll = m.G5
	if D != ll {
		goto cd
	}
az:
	lm = m.G23
	cp = base.B2i32(D == lm)
ce:
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		ak = cp
		goto g
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fw
	if fw != 0 {
		ak = cp
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cp
	goto g
b4:
	kU = m.G25
	if be != kU {
		goto cf
	}
	if d == f {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G25
	if ff != kV {
		goto cg
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bf != cY {
		goto ch
	}
	bg = int32(uint32(bf) >> 3)
ci:
	c0 = 0
	if bg == c0 {
		s = c0
		goto a
	}
	if bg == 1 {
		goto cc
	}
	fl = bg<<2 + 8
	c1 = bg
	c2 = d + fl
	c3 = f + fl
cj:
	kW = *(*int32)(unsafe.Add(a, uint32(c2)))
	kX = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = kW - kX
	if uint32(c1) < 2 {
		bh = c4
		goto S
	}
	fm = -4
	if c4 == 0 {
		c1 = c1 + -1
		c2 = c2 + fm
		c3 = c3 + fm
		goto cj
	}
	bh = c4
	goto S
b5:
	kS = m.G25
	if fe != kS {
		goto h
	}
	kT = Fn10872(m, d, f)
	a = m.M
	ak = kT
	goto g
cf:
	k5 = m.G11
	if be != k5 {
		goto ck
	}
	if d == f {
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k7 = m.G11
	if k6 != k7 {
		goto h
	}
	fs = m.Env.PyUnicode_Compare(m, d, f)
	a = m.M
	if fs != -1 {
		goto cl
	}
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto T
	}
cl:
	s = base.B2i32(0 < fs)
	goto a
cg:
	kY = m.G22
	if ff != kY {
		goto h
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto cm
	}
	fn = 1
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(a7, base.F64_convert_i32_s(kZ*(fn-c5&3))) != 0 {
		s = fn
		goto a
	}
	goto d
ch:
	fg = 3
	cZ = bf & fg
	fh = cY & fg
	if !(uint32(cZ) <= uint32(fh)) {
		cq = -1
		goto r
	}
	if !(uint32(fh) <= uint32(cZ)) {
		cq = 1
		goto r
	}
	fi = 3
	fj = int32(uint32(bf) >> (uint(fi) % 32))
	fk = (fj - int32(uint32(cY)>>(uint(fi)%32))) * (1 - cZ)
	if fk != 0 {
		cq = fk
		goto r
	}
	bg = fj
	goto ci
cm:
	if uint64(base.I64_reinterpret_f64(a7)<<1) < 18437736874454810624 {
		goto cn
	}
	if base.F64_lt(a7, float64(0)) == 0 {
		goto d
	}
	s = 1
	goto a
cn:
	fo = c5 & 3
	if base.F64_ge(a7, float64(0)) == 0 {
		goto co
	}
	fp = 1
	if uint32(fp) < uint32(fo) {
		goto d
	}
	if base.F64_lt(a7, float64(1.073741824e+09)) != 0 {
		s = fp
		goto a
	}
cp:
	C = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if C == 0 {
		goto T
	}
	k0 = m.G23
	if C == k0 {
		goto aA
	}
	k1 = m.G24
	if C == k1 {
		goto aA
	}
	k2 = m.G5
	if C != k2 {
		goto cq
	}
aA:
	k3 = m.G23
	co = base.B2i32(C == k3)
cr:
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		ak = co
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		ak = co
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = co
	goto g
co:
	if fo == 0 {
		s = 1
		goto a
	}
	if base.F64_gt(a7, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto cp
cq:
	k4 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	co = k4
	goto cr
ck:
	k9 = m.G10
	if be != k9 {
		goto cs
	}
	if d == f {
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	la = m.G10
	if ft != la {
		goto ct
	}
	lb = Fn10873(m, d, f)
	a = m.M
	s = lb
	goto a
cs:
	le = m.G26
	if be != le {
		goto h
	}
	if d == f {
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lf = m.G26
	if fu != lf {
		goto cu
	}
	lg = Fn10875(m, d, f)
	a = m.M
	s = lg
	goto a
ct:
	lc = m.G26
	if ft != lc {
		goto h
	}
	ld = Fn10874(m, d, f)
	a = m.M
	s = ld
	goto a
cu:
	lh = m.G10
	if fu != lh {
		goto h
	}
	li = Fn10876(m, d, f)
	a = m.M
	s = li
	goto a
cd:
	ln = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	cp = ln
	goto ce
ca:
	fy = 0 - bh
	goto cb
aB:
	b8 = 872
	b9 = d
	goto i
b6:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cv
	}
	ls = m.G17
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fD, lt)
	a = m.M
	if lu == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fE = Fn10651(m, c6)
	a = m.M
	if fE == 0 {
		goto aB
	}
	ao = fE
	goto aw
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	if fF != 0 {
		goto cw
	}
	i = d
U:
	fW = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[584])))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[591])))
	lM = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lL, da, lM)
	a = m.M
	if bl == 0 {
		goto cx
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		u = bl
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX + 1
	u = bl
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lQ = m.G25
	lR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[592])))
	if f0 != lQ {
		goto cy
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if db&1 == 0 {
		goto cz
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f1 {
		h = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f1 + 1
	h = aG
aE:
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	l3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[593])))
	l4 = m.G5
	if ap == l4 {
		goto aG
	}
	if h == ap {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l5 = m.G22
	if f8 != l5 {
		goto cA
	}
	l6 = Fn10872(m, h, ap)
	a = m.M
	di = l6
cB:
	gg = 0
	if gg <= di {
		gi = di
		goto aH
	}
	en = h
	eo = gg
	ep = 876
	eq = i
	goto G
aI:
	b8 = 873
	b9 = d
	goto i
cw:
	fI = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[584])))
	c8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[587])))
	lw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lv, c8, lw)
	a = m.M
	if bj == 0 {
		goto cC
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		t = bj
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ + 1
	t = bj
aJ:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lA = m.G25
	lB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[592])))
	if fM != lA {
		goto cD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c9&1 == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fN {
		bk = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN + 1
	bk = aE
aK:
	fS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		i = bk
		goto U
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		i = bk
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = bk
	goto U
cC:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cF
	}
	lx = m.G17
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fK, ly)
	a = m.M
	if lz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fL = Fn10651(m, c8)
	a = m.M
	if fL == 0 {
		goto aI
	}
	t = fL
	goto aJ
j:
	if aF != 0 {
		bk = aF
		goto aK
	}
	aA = t
	aB = 873
	aC = c7
	goto e
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fO != 0 {
		goto cH
	}
	fR = fQ
cI:
	lK = m.Env.PyLong_FromLong(m, fR+1)
	a = m.M
	aF = lK
	goto j
cD:
	lH = m.G22
	if fM != lH {
		goto cJ
	}
	oA = *(*float64)(unsafe.Add(a, uint32(t)+8))
	lI = m.Env.PyFloat_FromDouble(m, base.F64_add(oA, float64(1)))
	a = m.M
	aF = lI
	goto j
cE:
	fO = c9 & 2
	fP = int32(uint32(c9) >> 3)
	if fP == 1 {
		goto cG
	}
	if fP != 2 {
		goto cK
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	j9 = oq<<30 | or
	if fO != 0 {
		goto cL
	}
	ka = j9
cM:
	lC = m.Env.PyLong_FromLongLong(m, ka+1)
	a = m.M
	aF = lC
	goto j
cK:
	lD = m.G25
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+48))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, t, aE)
	a = m.M
	aF = lG
	goto j
cL:
	ka = 0 - j9
	goto cM
cJ:
	lJ = m.Env.PyNumber_Add(m, t, aE)
	a = m.M
	aF = lJ
	goto j
cH:
	fR = 0 - fQ
	goto cI
aM:
	ek = 0
	el = 875
	em = i
	goto H
cx:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cN
	}
	lN = m.G17
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fY, lO)
	a = m.M
	if lP == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fZ = Fn10651(m, da)
	a = m.M
	if fZ == 0 {
		goto aM
	}
	u = fZ
	goto aD
k:
	if aH != 0 {
		h = aH
		goto aE
	}
	al = 0
	dY = b
	dZ = al
	aU = al
	b7 = u
	d0 = 875
	d1 = e
	d2 = al
	d3 = al
	d4 = i
	d5 = al
	d6 = al
	d7 = al
	d8 = al
	goto J
cO:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if f2 != 0 {
		goto cP
	}
	f5 = f4
cQ:
	l2 = m.Env.PyLong_FromLong(m, f5+1)
	a = m.M
	aH = l2
	goto k
cy:
	lX = m.G22
	if f0 != lX {
		goto cR
	}
	oB = *(*float64)(unsafe.Add(a, uint32(u)+8))
	lY = m.Env.PyFloat_FromDouble(m, base.F64_add(oB, float64(1)))
	a = m.M
	aH = lY
	goto k
cz:
	f2 = db & 2
	f3 = int32(uint32(db) >> 3)
	if f3 == 1 {
		goto cO
	}
	if f3 != 2 {
		goto cS
	}
	os = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	kb = os<<30 | ot
	if f2 != 0 {
		goto cT
	}
	kc = kb
cU:
	lS = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aH = lS
	goto k
cS:
	lT = m.G25
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, u, aG)
	a = m.M
	aH = lW
	goto k
cT:
	kc = 0 - kb
	goto cU
cR:
	lZ = m.Env.PyNumber_Add(m, u, aG)
	a = m.M
	aH = lZ
	goto k
cP:
	f5 = 0 - f4
	goto cQ
aN:
	en = h
	eo = 0
	ep = hC
	eq = i
	goto G
s:
	mK = m.G25
	hb = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < hb {
		goto cV
	}
	mL = m.G25
	*(*int32)(unsafe.Add(a, uint32(mL))) = hb + 1
cV:
	hc = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[584])))
	du = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[594])))
	mN = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mM, du, mN)
	a = m.M
	if bx == 0 {
		goto cW
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		F = bx
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd + 1
	F = bx
aO:
	mT = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[595])))
	mU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if hh == 0 {
		goto cX
	}
	mV = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, F, hg)
	a = m.M
	G = mV
cY:
	mX = m.G25
	hi = 882
	if G == 0 {
		dx = F
		dy = mX
		dz = hi
		goto aP
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto aQ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	mY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mZ = m.G28
	if mY == mZ {
		goto cZ
	}
	hp = b + 76
	aL = 0
	hq = -2147483647
	by = G
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m1
	bz = Fn10635(m, by, hp, hq)
	a = m.M
	if aL == 0 {
		goto V
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto V
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	m2 = m.G25
	if bz != 0 {
		goto c1
	}
	dx = 0
	dy = m2
	dz = hi
aP:
	aM = 0
	dY = b
	dZ = h
	aU = dx
	b7 = dy
	d0 = dz
	d1 = e
	d2 = aM
	d3 = aM
	d4 = i
	d5 = aM
	d6 = aM
	d7 = aM
	d8 = aM
	goto J
aH:
	if gi == 0 {
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	me = m.G25
	mf = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[592])))
	if gj != me {
		goto c2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dj&1 == 0 {
		goto c3
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gk {
		z = aI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gk + 1
	z = aI
aS:
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	gs = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[584])))
	dk = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[588])))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dk, mq)
	a = m.M
	if bp == 0 {
		goto c4
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		E = bp
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gt + 1
	E = bp
aU:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mv = m.G28
	if mu == mv {
		goto c5
	}
	aK = 0
	bq = E
	gA = b + 76
	gB = -2147483648
c6:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	p = Fn10635(m, bq, gA, gB)
	a = m.M
	if aK == gC {
		goto W
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gD {
		goto W
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gE
	if gE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	gF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gF {
		goto aV
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gG
	if gG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aV:
	if p == 0 {
		goto X
	}
	gH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G29
	if gH == mw {
		goto c7
	}
	mx = m.G12
	if gH != mx {
		goto c8
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gI != 2 {
		br = gI
		goto aW
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		gL = gJ
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gK + 1
	my = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gL = my
c9:
	dn = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(dn)))
	if gM <= 1073741823 {
		gT = gM
		dq = dn
		gU = cs
		goto aX
	}
	bs = dn
	bt = cs
aY:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		ar = bs
		as = bt
		goto t
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW == 0 {
		g2 = bs
		g3 = p
		g4 = bt
		goto aZ
	}
	ar = bs
	as = bt
t:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		v = ar
		g = z
		c = as
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		v = ar
		g = z
		c = as
		goto f
	}
	dI = h
	dJ = ar
	dK = z
	dL = as
	goto am
u:
	gi = base.B2i32(0 < cr)
	goto aH
Y:
	if bo == 0 {
		goto s
	}
	if bm&2 != 0 {
		goto da
	}
	gh = bo
db:
	cr = gh
	goto u
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	md = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bo = mc - md
	goto Y
aG:
	ma = m.Env.PyObject_RichCompare(m, h, ap, int32(4))
	a = m.M
	mb = Fn10743(m, ma)
	a = m.M
	di = mb
	goto cB
cA:
	l7 = m.G25
	if f8 != l7 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bm != dc {
		goto dd
	}
	bn = int32(uint32(bm) >> 3)
de:
	if bn == 0 {
		goto s
	}
	if bn == 1 {
		goto dc
	}
	ge = bn<<2 + 8
	de = h + ge
	df = bn
	dg = ap + ge
df:
	l8 = *(*int32)(unsafe.Add(a, uint32(de)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l8 - l9
	if uint32(df) < 2 {
		bo = dh
		goto Y
	}
	gf = -4
	if dh == 0 {
		de = de + gf
		df = df + -1
		dg = dg + gf
		goto df
	}
	bo = dh
	goto Y
dd:
	f9 = 3
	dd = bm & f9
	ga = dc & f9
	if !(uint32(dd) <= uint32(ga)) {
		cr = -1
		goto u
	}
	if !(uint32(ga) <= uint32(dd)) {
		cr = 1
		goto u
	}
	gb = 3
	gc = int32(uint32(bm) >> (uint(gb) % 32))
	gd = (gc - int32(uint32(dc)>>(uint(gb)%32))) * (1 - dd)
	if gd != 0 {
		cr = gd
		goto u
	}
	bn = gc
	goto de
da:
	gh = 0 - bo
	goto db
l:
	if aJ != 0 {
		z = aJ
		goto aS
	}
	hC = 878
	goto aN
dg:
	gn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gl != 0 {
		goto dh
	}
	gp = gn
di:
	mo = m.Env.PyLong_FromLong(m, gp+1)
	a = m.M
	aJ = mo
	goto l
c2:
	ml = m.G22
	if gj != ml {
		goto dj
	}
	oC = *(*float64)(unsafe.Add(a, uint32(i)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(1)))
	a = m.M
	aJ = mm
	goto l
c3:
	gl = dj & 2
	gm = int32(uint32(dj) >> 3)
	if gm == 1 {
		goto dg
	}
	if gm != 2 {
		goto dk
	}
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	kd = ou<<30 | ov
	if gl != 0 {
		goto dl
	}
	ke = kd
dm:
	mg = m.Env.PyLong_FromLongLong(m, ke+1)
	a = m.M
	aJ = mg
	goto l
dk:
	mh = m.G25
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	aJ = mk
	goto l
dl:
	ke = 0 - kd
	goto dm
dj:
	mn = m.Env.PyNumber_InPlaceAdd(m, i, aI)
	a = m.M
	aJ = mn
	goto l
dh:
	gp = 0 - gn
	goto di
X:
	ek = h
	el = 879
	em = z
	goto H
c4:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dn
	}
	mr = m.G17
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gu, ms)
	a = m.M
	if mt == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	gv = Fn10651(m, dk)
	a = m.M
	if gv == 0 {
		goto X
	}
	E = gv
	goto aU
c5:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gw + 1
do:
	gx = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gx {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gx + 1
dp:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	aK = dm
	bq = dl
	gA = b + 72
	gB = 1
	goto c6
Z:
	bw = 0
	aW = p
	aX = ds
	aY = z
	aZ = dt
	a0 = bw
	a1 = h
	a2 = bw
	a3 = bw
	a4 = bw
	a5 = bw
	goto n
a1:
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		goto a2
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g9
	if g9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	ha = 879
	mJ = Fn10754(m)
	a = m.M
	if mJ == 0 {
		jg = h
		jh = g7
		ji = ha
		jj = z
		dX = aq
		goto ar
	}
	cx = h
	cy = ha
	cz = z
	cA = aq
	goto R
aZ:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	ar = g2
	as = g4
	goto t
dq:
	gX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	mG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aq = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aq != 0 {
		goto dr
	}
	g7 = 0
	goto a1
a4:
	ds = 879
	dt = 0
	goto Z
c8:
	w = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if w != 0 {
		goto dq
	}
	goto a4
aX:
	*(*int32)(unsafe.Add(a, uint32(dq))) = gT + 1
	bs = dq
	bt = gU
	goto aY
ds:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gR {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gR + 1
dt:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741824 <= gS {
		bs = dp
		bt = ct
		goto aY
	}
	gT = gS
	dq = dp
	gU = ct
	goto aX
aW:
	if br < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mz = m.G1
	mA = m.G35
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+102482, b+48)
	a = m.M
	goto a4
c7:
	gN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gN == 2 {
		goto ds
	}
	br = gN
	goto aW
du:
	do = 0
	gO = 879
	if br < do {
		ds = gO
		dt = do
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	gP = m.G1
	if br == 1 {
		goto dv
	}
	gQ = 21592
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP + gQ
	mD = m.G35
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gP+44210, b+64)
	a = m.M
	ds = gO
	dt = do
	goto Z
dv:
	gQ = 102944
	goto dw
dr:
	bu = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bu == 0 {
		g7 = 1
		goto a1
	}
	gZ = 0
	mH = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mI = Fn10753(m, mH, 2)
	a = m.M
	if !(gZ <= mI) {
		bv = 0
		bK = h
		bL = w
		bM = bu
		bN = 879
		bO = z
		bP = bv
		bQ = bv
		bR = bv
		bS = bv
		bT = bv
		bU = gZ
		aT = aq
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g0 {
		ar = bu
		as = aq
		goto t
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g1
	if g1 != 0 {
		ar = bu
		as = aq
		goto t
	}
	g2 = bu
	g3 = w
	g4 = aq
	goto aZ
a5:
	dx = 0
	dy = hB
	dz = 882
	goto aP
cW:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dx
	}
	mO = m.G17
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.G25
	mR = m.Env.PyErr_GivenExceptionMatches(m, he, mP)
	a = m.M
	if mR == 0 {
		hB = mQ
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	mS = m.G25
	hf = Fn10651(m, du)
	a = m.M
	if hf == 0 {
		hB = mS
		goto a5
	}
	F = hf
	goto aO
cX:
	mW = m.Env.PyObject_GetAttr(m, F, hg)
	a = m.M
	G = mW
	goto cY
cZ:
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
dy:
	hm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hm {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hm + 1
dz:
	hn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	hp = b + 72
	aL = dw
	hq = 2
	by = dv
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[597])))
	hv = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = m.Env.PyObject_VectorcallMethod(m, m4, b+72, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < hx {
		goto a7
	}
	m5 = m.G25
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = hy
	if hy != 0 {
		goto a7
	}
	m6 = m.G25
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
a7:
	hz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hz {
		goto a8
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hA
	if hA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a8:
	if hw != 0 {
		v = hw
		g = i
		c = h
		goto f
	}
	hC = 882
	goto aN
bF:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto dA
	}
	m9 = m.G17
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, hF, na)
	a = m.M
	if nb == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	hG = Fn10651(m, dA)
	a = m.M
	if hG == 0 {
		goto I
	}
	H = hG
	goto ah
bG:
	dB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hH {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hH + 1
dB:
	hI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hI {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hI + 1
dC:
	hJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	hL = b + 72
	aN = dC
	bB = dB
	hM = 1
	goto bH
dD:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	no = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(no)+112))
	at = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if at != 0 {
		goto dE
	}
	jc = 0
	goto as
bb:
	aA = k
	aB = 870
	aC = 0
	goto e
bJ:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x != 0 {
		goto dD
	}
	goto bb
ak:
	*(*int32)(unsafe.Add(a, uint32(dG))) = h4 + 1
	bD = dG
	bE = h5
	goto al
dF:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = h2 + 1
dG:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= h3 {
		bD = dF
		bE = cv
		goto al
	}
	h4 = h3
	dG = dF
	h5 = cv
	goto ak
aj:
	if bC < 3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nh = m.G1
	ni = m.G35
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+102482, b)
	a = m.M
	goto bb
bI:
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY == 2 {
		goto dF
	}
	bC = hY
	goto aj
dH:
	dE = 0
	hZ = 870
	if bC < dE {
		aA = k
		aB = hZ
		aC = dE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	h0 = m.G1
	if bC == 1 {
		goto dI
	}
	h1 = 21592
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h0 + h1
	nl = m.G35
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, h0+44210, b+16)
	a = m.M
	aA = k
	aB = hZ
	aC = dE
	goto e
dI:
	h1 = 102944
	goto dJ
dE:
	bF = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bF == 0 {
		jc = 1
		goto as
	}
	ia = 0
	np = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	nq = Fn10753(m, np, 2)
	a = m.M
	if !(ia <= nq) {
		aO = 0
		bK = aO
		bL = x
		bM = bF
		bN = 870
		bO = d
		bP = aO
		bQ = aO
		bR = aO
		bS = aO
		bT = aO
		bU = ia
		aT = at
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ib {
		v = bF
		g = d
		c = at
		goto f
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		v = bF
		g = d
		c = at
		goto f
	}
	dI = x
	dJ = bF
	dK = d
	dL = at
	goto am
bc:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G25
	if nK != nL {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if io&1 == 0 {
		goto dL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		n = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
	n = c
bd:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[598])))
	q = Fn10831(m, v, nR, 1)
	a = m.M
	if q != 0 {
		goto dM
	}
	Y = b
	Z = c
	aa = v
	ab = 893
	ac = e
	ad = g
	ae = 0
	af = au
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
be:
	if dO != 0 {
		o = dN
		l = dO
		goto bc
	}
	i9 = 887
	ja = dN
	jb = j
	goto bN
dN:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[599])))
	nJ = m.Env.PyNumber_And(m, I, nI)
	a = m.M
	dN = I
	dO = nJ
	goto be
aa:
	if cw&1 == 0 {
		goto dO
	}
	il = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < il {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = il + 1
dP:
	o = am
	l = am
	goto bc
dQ:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nE = m.G25
	if nD != nE {
		goto dN
	}
	nF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = nF
	am = I
	goto aa
bL:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nu = m.G25
	nv = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[600])))
	if nt != nu {
		goto ab
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto dR
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if ie <= 1073741823 {
		goto dS
	}
	cw = bG
	am = c
	goto aa
v:
	if I != 0 {
		goto dQ
	}
	ij = 885
	ik = j
	goto bM
dT:
	nC = m.Env.PyLong_FromLong(m, int32(uint32(dM)>>30))
	a = m.M
	I = nC
	goto v
ab:
	nB = m.Env.PyNumber_Rshift(m, c, id)
	a = m.M
	I = nB
	goto v
dR:
	ig = bG & 2
	ih = int32(uint32(bG) >> 3)
	if ih == 1 {
		goto dU
	}
	if ih != 2 {
		goto dV
	}
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kf = ow<<30 | ox
	if ig != 0 {
		goto dW
	}
	eD = kf
dX:
	if eD < 0 {
		goto ab
	}
	nw = m.Env.PyLong_FromLongLong(m, int64(uint64(eD)>>30))
	a = m.M
	I = nw
	goto v
dS:
	*(*int32)(unsafe.Add(a, uint32(c))) = ie + 1
	cw = bG
	am = c
	goto aa
dU:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ig != 0 {
		goto dY
	}
	dM = ii
dZ:
	if 0 <= dM {
		goto dT
	}
	goto ab
dV:
	nx = m.G25
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+48))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, c, id)
	a = m.M
	I = nA
	goto v
dW:
	eD = 0 - kf
	goto dX
dY:
	dM = 0 - ii
	goto dZ
dO:
	im = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cw&2 == 0 {
		in = im
		goto d0
	}
	in = 1073741824 - im
d0:
	nG = m.Env.PyLong_FromLong(m, in&4095)
	a = m.M
	dN = am
	dO = nG
	goto be
bf:
	if dP != 0 {
		n = dP
		goto bd
	}
	is = 0
	Y = b
	Z = c
	aa = v
	ab = 889
	ac = e
	ad = g
	ae = is
	af = au
	ag = o
	ah = is
	ai = l
	aj = j
	goto b
dK:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[601])))
	nP = m.Env.PyNumber_And(m, c, nO)
	a = m.M
	dP = nP
	goto bf
dL:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if io&2 == 0 {
		ir = iq
		goto d1
	}
	ir = 1073741824 - iq
d1:
	nM = m.Env.PyLong_FromLong(m, ir&1073741823)
	a = m.M
	dP = nM
	goto bf
dM:
	it = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < it {
		goto bg
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iu
	if iu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[602])))
	av = m.Env.PyNumber_Lshift(m, j, nT)
	a = m.M
	if av == 0 {
		Y = b
		Z = c
		aa = q
		ab = 895
		ac = e
		ad = g
		ae = 0
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[603])))
	aP = m.Env.PyNumber_Lshift(m, l, nV)
	a = m.M
	if aP == 0 {
		L = b
		N = 896
		O = e
		P = g
		Q = q
		R = av
		S = au
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	aw = Fn10759(m, av, aP, 1)
	a = m.M
	if aw == 0 {
		aW = aP
		aX = 896
		aY = g
		aZ = q
		a0 = av
		a1 = c
		a2 = o
		a3 = n
		a4 = l
		a5 = j
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bi:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[604])))
	aQ = Fn10758(m, n, nX, 32)
	a = m.M
	if aQ == 0 {
		Y = b
		Z = c
		aa = q
		ab = 897
		ac = e
		ad = g
		ae = aw
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	aR = Fn10759(m, aw, aQ, 1)
	a = m.M
	if aR == 0 {
		iz = 0
		bK = c
		bL = iz
		bM = iz
		bN = 897
		bO = g
		bP = q
		bQ = j
		bR = o
		bS = l
		bT = n
		bU = aw
		aT = aQ
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto bj
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	iC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iC {
		goto bk
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iD
	if iD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bk:
	dQ = 0
	ax = Fn10759(m, aR, q, 1)
	a = m.M
	if ax == 0 {
		L = b
		N = 898
		O = e
		P = g
		Q = q
		R = aR
		S = dQ
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	iG = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[584])))
	dR = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[605])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dR, nZ)
	a = m.M
	if bH == 0 {
		goto d2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iH {
		ay = bH
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iH + 1
	ay = bH
bm:
	an = Fn10759(m, ax, ay, 1)
	a = m.M
	if an != 0 {
		goto d3
	}
	aW = ay
	aX = 900
	aY = g
	aZ = q
	a0 = ax
	a1 = c
	a2 = o
	a3 = n
	a4 = l
	a5 = j
	goto n
bn:
	Y = b
	Z = c
	aa = q
	ab = 900
	ac = e
	ad = g
	ae = ax
	af = dQ
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
d2:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto d4
	}
	n0 = m.G17
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, iI, n1)
	a = m.M
	if n2 == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iJ = Fn10651(m, dR)
	a = m.M
	if iJ == 0 {
		goto bn
	}
	ay = iJ
	goto bm
d3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto bo
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto bp
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	iO = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[584])))
	dS = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[606])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dS, n4)
	a = m.M
	if bI == 0 {
		goto d5
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iP {
		J = bI
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iP + 1
	J = bI
bq:
	n8 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[607])))
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if iT == 0 {
		goto d6
	}
	oa = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, J, iS)
	a = m.M
	K = oa
d7:
	if K != 0 {
		goto d8
	}
	jq = b
	jr = c
	js = 0
	jt = J
	ju = 901
	jv = e
	jw = g
	jx = q
	jy = an
	jz = o
	jA = n
	jB = l
	jC = j
	goto ag
br:
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = dQ
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
d5:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto d9
	}
	n5 = m.G17
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, iQ, n6)
	a = m.M
	if n7 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	iR = Fn10651(m, dS)
	a = m.M
	if iR == 0 {
		goto br
	}
	J = iR
	goto bq
d6:
	ob = m.Env.PyObject_GetAttr(m, J, iS)
	a = m.M
	K = ob
	goto d7
d8:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		goto bs
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bs:
	oc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	od = m.G28
	if oc == od {
		goto ea
	}
	bJ = K
	i0 = b + 76
	aS = 0
	i1 = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	az = Fn10635(m, bJ, i0, i1)
	a = m.M
	if aS == 0 {
		goto ac
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i2 {
		goto ac
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i3
	if i3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	i4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i4 {
		goto bt
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i5
	if i5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	if az != 0 {
		goto ec
	}
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = 0
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
ea:
	dT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iW {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iW + 1
ed:
	iX = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iX {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iX + 1
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iY {
		goto bu
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iZ
	if iZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bu:
	bJ = dT
	i0 = b + 72
	aS = dU
	i1 = 2
	goto eb
ec:
	i6 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[584])))
	of = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[587])))
	og = m.Env.PyDict_SetItem(m, oe, of, g)
	a = m.M
	if !(0 <= og) {
		L = b
		N = 904
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i7 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[584])))
	oi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[591])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, c)
	a = m.M
	if !(0 <= oj) {
		L = b
		N = 905
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i8 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = i8 + 1
ef:
	er = b
	es = c
	et = q
	ca = e
	eu = g
	ev = an
	ew = az
	ex = az
	ey = o
	ez = n
	eA = l
	eB = j
	goto x
b1:
	jl = 21592
	goto b2
bA:
	jq = bV
	jr = bW
	js = 0
	jt = bX
	ju = bY
	jv = bZ
	jw = b0
	jx = b1
	jy = b6
	jz = b3
	jA = b5
	jB = b4
	jC = b2
	goto ag
}
