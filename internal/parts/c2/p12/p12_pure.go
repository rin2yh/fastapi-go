//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p11"
	"unsafe"
)

func Fn1562(m *base.Module, l0 int32) int32 {
	a := m.M
	var hw, k, hx, ch, hy, hz, hA, ci, cj, bh, bx, ck, cl, cm, cn, co int32
	var cp, by, hB, hC, hD, hE, bz, cq, bA, cr, hF, cs, bB, hG, ct, hH int32
	var cu, cv, cw, cx, cy, cz, cA, bC, v, aV, cB, cC, bD, hI, hJ, aC int32
	var bi, as, hK, hL, cD, cE, hM, cF, cG, bE, aW, hN, hO, bF, bj, bG int32
	var bH, bk, bl, bI, bm, bJ, bK, hP, hQ, cH, cI, bn, hR, bo, cJ, cK int32
	var hS, cL, cM, hT, aD, cN, hU, cO, hV, cP, hW, cQ, hX, cR, hY, cS int32
	var cT, cU, bL, hZ, h0, h1, cV, h2, h3, cW, aX, cX, cY, cZ, c0, h4 int32
	var h5, c1, h6, h7, h8, h9, bM, ia, ib, ic, id, bN, ie, ig, c2, ih int32
	var ii, K, bO, ij, ik, il, l, im, in, c3, aE, bP, c4, io, ip, iq int32
	var c5, c6, bQ, ir, is, it, G, c7, c8, bp, c9, aF, da, iu, iv, iw int32
	var db, dc, aG, dd, ix, iy, iz, de, df, dg, dh, bq, iA, iB, iC, s int32
	var br, di, dj, dk, T, dl, aH, dm, iD, iE, iF, dn, do, aI, dp, iG int32
	var iH, iI, dq, dr, aJ, ds, iJ, iK, iL, dt, du, aK, dv, iM, iN, iO int32
	var dw, dx, dy, dz, bR, iP, iQ, iR, H, dA, dB, bs, dC, aL, dD, iS int32
	var iT, iU, dE, dF, aM, dG, iV, iW, iX, dH, dI, dJ, dK, iY, iZ, I int32
	var i0, i1, i2, i3, dL, dM, dN, dO, dP, dQ, i4, i5, at, dR, i6, dS int32
	var aN, dT, i7, i8, i9, dU, dV, dW, dX, ja, jb, U, jc, dY, jd, dZ int32
	var je, jf, L, d0, d1, jg, jh, V, ji, d2, jj, d3, jk, jl, au, d4 int32
	var d5, W, d6, d7, d8, d9, ea, bS, jm, jn, X, jo, eb, jp, ec, jq int32
	var jr, av, ed, ee, Y, ef, eg, eh, ei, js, jt, Z, ju, ej, jv, ek int32
	var jw, jx, aw, el, em, aO, en, eo, ep, eq, bT, er, jy, jz, jA, es int32
	var et, jB, jC, aa, jD, eu, jE, ev, jF, jG, N, ew, ex, bU, jH, jI int32
	var ab, jJ, ey, jK, ez, jL, jM, ax, eA, eB, ac, eC, eD, eE, eF, eG int32
	var jN, jO, ad, jP, eH, jQ, eI, jR, jS, ay, eJ, eK, aP, eL, eM, eN int32
	var eO, eP, jT, jU, jV, eQ, eR, jW, jX, ae, jY, eS, jZ, eT, j0, j1 int32
	var O, eU, eV, eW, bV, j2, j3, af, j4, eX, j5, eY, j6, j7, az, eZ int32
	var e0, ag, e1, e2, e3, e4, j8, j9, ah, ka, e5, kb, e6, kc, kd, aA int32
	var e7, e8, ai, e9, fa, fb, fc, ke, kf, aj, kg, fd, kh, fe, ki, kj int32
	var aB, ff, fg, aQ, fh, fi, fj, fk, bt, fl, kk, kl, km, fm, fn, kn int32
	var ko, ak, kp, fo, kq, fp, kr, ks, al, fq, fr, kt, ku, aR, aS, fs int32
	var ft, fu, fv, fw, fx, kv, kw, kx, fy, fz, fA, t, aY, ky, kz, kA int32
	var fB, kB, kC, kD, fC, kE, kF, kG, fD, kH, kI, kJ, fE, fF, kK, kL int32
	var kM, fG, fH, fI, x, bu, kN, kO, kP, fJ, kQ, kR, kS, fK, kT, kU int32
	var kV, fL, fM, kW, kX, kY, fN, fO, fP, u, aZ, kZ, k0, k1, fQ, k2 int32
	var k3, k4, fR, k5, k6, k7, fS, k8, k9, la, fT, fU, lb, lc, ld, fV int32
	var fW, y, fX, bW, fY, le, lf, lg, bX, fZ, lh, li, lj, a0, lk, ll int32
	var lm, ln, am, lo, a1, f0, f1, lp, lq, lr, f2, f3, z, f4, bY, f5 int32
	var ls, lt, lu, bZ, f6, lv, lw, lx, a2, ly, lz, lA, lB, an, lC, a3 int32
	var f7, f8, lD, lE, lF, f9, ga, A, gb, b0, gc, lG, lH, lI, b1, gd int32
	var lJ, lK, lL, a4, lM, lN, lO, lP, ao, lQ, a5, ge, gf, lR, lS, lT int32
	var gg, gh, B, gi, b2, gj, lU, lV, lW, b3, gk, lX, lY, lZ, a6, l1 int32
	var l2, l3, l4, ap, l5, a7, gl, gm, l6, l7, l8, gn, gp, C, gq, b4 int32
	var gr, l9, ma, mb, b5, gs, mc, md, me, a8, mf, mg, mh, mi, aq, mj int32
	var a9, gt, gu, mk, ml, mm, gv, gw, D, gx, b6, gy, mn, mo, mp, b7 int32
	var gz, mq, mr, ms, ba, mt, mu, mv, mw, ar, mx, bb, gA, gB, my, mz int32
	var mA, gC, gD, w, gE, bv, gF, mB, mC, mD, gG, gH, mE, mF, mG, b8 int32
	var gI, mH, mI, mJ, bc, mK, mL, mM, mN, P, mO, mP, b9, gJ, bd, gK int32
	var gL, mQ, mR, mS, gM, gN, q, gO, J, mT, mU, mV, mW, gP, mX, mY int32
	var mZ, m0, ca, m1, m2, m3, m4, r, gQ, gR, m5, m6, m7, gS, gT, m8 int32
	var m9, na, gU, gV, nb, nc, nd, gW, gX, ne, nf, ng, gY, nh, ni, nj int32
	var be, nk, nl, nm, nn, Q, no, gZ, g0, g1, g2, g3, g4, g5, np, nq int32
	var nr, g6, g7, ns, nt, aT, g8, nu, nv, nw, g9, ha, aU, hb, nx, ny int32
	var nz, hc, hd, R, S, n, o, p, g, h, i, j, he, hf, b, c int32
	var d, hg, hh, bf, bg, E, F, hi, hj, hk, cb, cc, hl, hm, nA, nB int32
	var nC, cd, ce, hn, ho, hp, hq, e, f, nD, hr, nE, nF, cf, hs, bw int32
	var nG, ht, hu, nH, nI, nJ, nK, nL, nM, hv, cg int32
	var nN int64
	_, _, _, _, _, _, _, _, _ = hF, lo, lC, lQ, l5, mj, mx, mO, no
	hw = m.G0
	k = hw - 256
	m.G0 = k
	hx = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[0])))
	if ch == 0 {
		goto aL
	}
	if ch != l0 {
		goto aM
	}
	cg = 0
t:
	m.G0 = k + 256
	return cg
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
aN:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[0]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1]))) = bh
	bx = 0
	if bh != 0 {
		goto aO
	}
	e = bx
	f = 1
a:
	nD = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[0])))
	if hr == 0 {
		goto aP
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[1])))
	if e^1|base.B2i32(nF == 0) != 0 {
		bw = hr
		goto aQ
	}
	cf = m.G1
	Fn1572(m, cf+15409, f, cf+1155)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[0])))
	if hs == 0 {
		goto g
	}
	bw = hs
aQ:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[0]))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ht {
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hu
	if hu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
g:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[0])))
	if nM != 0 {
		goto aR
	}
	hv = -1
aS:
	cg = hv
	goto t
aM:
	hy = m.G1
	hz = m.G6
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+100666)
	a = m.M
	cg = -1
	goto t
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ck + 1
aT:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2]))) = cm
	if cm == 0 {
		e = bx
		f = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[3]))) = co
	if co == 0 {
		e = bx
		f = 1
		goto a
	}
	cp = 0
	by = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[0])))
	hC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	hD = m.Env.PyObject_SetAttrString(m, hB, by+79008, hC)
	a = m.M
	if !(cp <= hD) {
		e = cp
		f = 1
		goto a
	}
	hE = m.G7
	bz = *(*int32)(unsafe.Add(a, uint32(hE)))
	if bz&-65536 == 51314688 {
		goto aU
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(bz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(bz)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bA + 15414
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bA + 43003
	cr = k + 48
	hF = m.Env.PyOS_snprintf(m, cr, int32(200), bA+57353, k+cq)
	a = m.M
	cs = 1
	bB = 0
	hG = m.Env.PyErr_WarnEx(m, bB, cr, cs)
	a = m.M
	if hG < bB {
		e = bB
		f = cs
		goto a
	}
aU:
	ct = 0
	hH = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[4]))) = cu
	if cu == 0 {
		e = ct
		f = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+104795, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[5]))) = cx
	if cx == 0 {
		e = cv
		f = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+104795, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[6]))) = cA
	if cA == 0 {
		e = cy
		f = 1
		goto a
	}
	bC = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bC, int32(2170))
	a = m.M
	if v == bC {
		e = bC
		f = 1
		goto a
	}
	aV = v + 16
	cB = 0
	cC = cB
	bD = cB
aV:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+175920+bD))))
	aC = cC
	bi = hJ | 65280
	as = bD + 1
aW:
	if bi&1 == 0 {
		goto aX
	}
	hK = m.G1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+175920+as))))
	*(*uint8)(unsafe.Add(a, uint32(aV+aC))) = uint8(hL)
	cD = 1
	bk = aC + cD
	bl = as + cD
aY:
	if 2170 <= uint32(bk) {
		goto aZ
	}
	if bi&512 == 0 {
		cC = bk
		bD = bl
		goto aV
	}
	aC = bk
	bi = int32(uint32(bi) >> 1)
	as = bl
	goto aW
aZ:
	if bl != 1484 {
		goto a0
	}
	bI = 0
	bm = bI
	bJ = bI
	bK = bI
a1:
	hP = m.G1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP+175440+bm))))
	cH = hQ & 127
	cI = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aV+bJ, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bn
	if bn == cI {
		bo = bn
		goto u
	}
	if uint32(bK) < 21 {
		bo = bn
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(k)+48))
	bo = hR
u:
	if bo != 0 {
		goto a2
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	e = 0
	f = 1
	goto a
aX:
	cE = as + 2
	hM = m.G1
	cF = hM + 175920 + as
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bE = cG & 255
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto a3
	}
	bF = cE
	bj = aW
	bG = bE
v:
	bH = bj + 3
	if bH == 0 {
		goto a4
	}
	base.MemoryCopy(m, aV+aC, aV+(aC-(bG+bj))+-3, bH)
a4:
	bk = bH + aC
	bl = bF
	goto aY
a3:
	if !(base.I32_extend8_s(aW) < 0) {
		bF = cE
		bj = aW & 31
		bG = aW<<2&384 + bE
		goto v
	}
	hN = m.G1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN+175920+as+2))))
	bF = as + 3
	bj = hO
	bG = aW<<7&16256 + bE
	goto v
w:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = hp
	f = hq
	goto a
a0:
	nA = m.G1
	nB = m.G6
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	m.Env.PyErr_SetString(m, nC, nA+56996)
	a = m.M
	cd = 1
	ce = 0
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		e = ce
		f = cd
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		e = ce
		f = cd
		goto a
	}
	hp = ce
	hq = cd
	goto w
a5:
	hT = m.G1
	aD = aV + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, aD, int32(140))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[7]))) = cN
	if cN == 0 {
		goto i
	}
	hU = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, aD+140, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[8]))) = cO
	if cO == 0 {
		goto i
	}
	hV = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, aD+161, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[9]))) = cP
	if cP == 0 {
		goto i
	}
	hW = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, aD+182, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[10]))) = cQ
	if cQ == 0 {
		goto i
	}
	hX = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, aD+204, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[11]))) = cR
	if cR == 0 {
		goto i
	}
	hY = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, aD+304, int32(241))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[12]))) = cS
	if cS == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bL = 132
a6:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+797700+bL)))
	h1 = m.Env.PyObject_Hash(m, h0)
	a = m.M
	if h1 == -1 {
		goto k
	}
	cV = bL + 4
	if cV != 628 {
		bL = cV
		goto a6
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		goto e
	}
	h3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = h3
	cW = 1
	aX = m.Env.PyTuple_Pack(m, cW, k)
	a = m.M
	if aX == 0 {
		goto a7
	}
	cX = m.G1
	cY = Fn1563(m, 0, cX+662032, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[13]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		c1 = cY
		goto a8
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c0
	if c0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	c1 = h5
a8:
	if c1 != 0 {
		goto y
	}
a7:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto y
	}
	e = cW
	f = 1
	goto a
a2:
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(hS+797700+bm+132))) = bo
	cL = bJ + cH
	cM = bK + 1
	if cM != 118 {
		bm = bm + 4
		bJ = cL
		bK = cM
		goto a1
	}
	goto a5
i:
	cb = 1
	cc = 0
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		e = cc
		f = cb
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm == 0 {
		hp = cc
		hq = cb
		goto w
	}
	e = cc
	f = cb
	goto a
e:
	hk = 1
	e = hk
	f = hk
	goto a
y:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto e
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[14])))
	if h9 == 0 {
		goto ba
	}
	bM = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[0])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	ic = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	id = m.Env.PyObject_SetAttr(m, ia, ib, ic)
	a = m.M
	if id < 0 {
		goto e
	}
ba:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto e
	}
	ie = m.G1
	ig = m.Env.PyDict_GetItemString(m, bN, ie+15414)
	a = m.M
	if ig != 0 {
		goto bb
	}
	c2 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[0])))
	ii = m.Env.PyDict_SetItemString(m, bN, c2+15414, ih)
	a = m.M
	if ii < 0 {
		goto e
	}
bb:
	K = m.G1
	bO = m.G10
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20]))) = K + 798300
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21]))) = K + 798196
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22]))) = K + 798148
	ij = Fn1564(m)
	a = m.M
	if ij < 0 {
		goto e
	}
	ik = Fn1565(m)
	a = m.M
	if ik < 0 {
		goto e
	}
	il = Fn1566(m)
	a = m.M
	if il < 0 {
		goto e
	}
	l = 1
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[23])))
	c3 = 0
	aE = Fn1567(m, in, c3, c3)
	a = m.M
	if aE == 0 {
		e = l
		f = 3
		goto a
	}
	bP = 0
	c4 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	ip = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[23])))
	iq = m.Env.PyDict_SetItem(m, io, ip, aE)
	a = m.M
	if bP <= iq {
		goto bc
	}
	n = aE
	o = 3
	p = bP
d:
	g = n
	h = o
	i = p
	j = 0
c:
	he = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < he {
		goto z
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if j == 0 {
		bf = h
		bg = i
		goto l
	}
	b = h
	c = i
	d = j
b:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hg {
		bf = b
		bg = c
		goto l
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hh
	if hh != 0 {
		bf = b
		bg = c
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bf = b
	bg = c
l:
	if bg == 0 {
		e = l
		f = bf
		goto a
	}
	E = bf
	F = bg
h:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		e = l
		f = E
		goto a
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		e = l
		f = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = l
	f = E
	goto a
bc:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	bQ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[26])))
	G = Fn1567(m, it, k+48, 2)
	a = m.M
	if G == 0 {
		e = l
		f = 4
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[25])))
	bp = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	aF = Fn1568(m, G, c9)
	a = m.M
	if aF == 0 {
		n = G
		o = bp
		p = bP
		goto d
	}
	da = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	iw = m.Env.PyDict_SetItem(m, iv, c9, aF)
	a = m.M
	if iw < da {
		g = G
		h = bp
		i = da
		j = aF
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = Fn1568(m, G, c8)
	a = m.M
	if aG == 0 {
		R = G
		S = bp
		goto f
	}
	dd = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[1])))
	iz = m.Env.PyDict_SetItem(m, iy, c8, aG)
	a = m.M
	if iz < dd {
		g = G
		h = bp
		i = dd
		j = aG
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < de {
		goto C
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = df
	if df != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	bq = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iB
	nN = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = nN
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	s = Fn1567(m, iC, k+48, 4)
	a = m.M
	if s != 0 {
		goto bd
	}
	e = l
	f = 5
	goto a
f:
	n = R
	o = S
	p = 0
	goto d
bd:
	br = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
	dj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[29])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[28])))
	T = 5
	dl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[27])))
	aH = Fn1568(m, s, dl)
	a = m.M
	if aH == 0 {
		R = s
		S = T
		goto f
	}
	dm = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	iF = m.Env.PyDict_SetItem(m, iE, dl, aH)
	a = m.M
	if iF < dm {
		g = s
		h = T
		i = dm
		j = aH
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	aI = Fn1568(m, s, dk)
	a = m.M
	if aI == 0 {
		R = s
		S = T
		goto f
	}
	dp = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	iI = m.Env.PyDict_SetItem(m, iH, dk, aI)
	a = m.M
	if iI < dp {
		g = s
		h = T
		i = dp
		j = aI
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
F:
	aJ = Fn1568(m, s, dj)
	a = m.M
	if aJ == 0 {
		R = s
		S = T
		goto f
	}
	ds = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[1])))
	iL = m.Env.PyDict_SetItem(m, iK, dj, aJ)
	a = m.M
	if iL < ds {
		g = s
		h = T
		i = ds
		j = aJ
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	aK = Fn1568(m, s, di)
	a = m.M
	if aK == 0 {
		R = s
		S = T
		goto f
	}
	dv = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	iO = m.Env.PyDict_SetItem(m, iN, di, aK)
	a = m.M
	if iO < dv {
		g = s
		h = T
		i = dv
		j = aK
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto I
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bR = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[34])))
	H = Fn1567(m, iR, k+48, 2)
	a = m.M
	if H == 0 {
		e = l
		f = 7
		goto a
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	bs = 7
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[32])))
	aL = Fn1568(m, H, dC)
	a = m.M
	if aL == 0 {
		R = H
		S = bs
		goto f
	}
	dD = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[1])))
	iU = m.Env.PyDict_SetItem(m, iT, dC, aL)
	a = m.M
	if iU < dD {
		g = H
		h = bs
		i = dD
		j = aL
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	aM = Fn1568(m, H, dB)
	a = m.M
	if aM == 0 {
		R = H
		S = bs
		goto f
	}
	dG = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	iX = m.Env.PyDict_SetItem(m, iW, dB, aM)
	a = m.M
	if iX < dG {
		g = H
		h = bs
		i = dG
		j = aM
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto L
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[27])))
	I = Fn1569(m, iZ)
	a = m.M
	if I == 0 {
		e = l
		f = 9
		goto a
	}
	i0 = m.G12
	if I == i0 {
		goto M
	}
	i1 = m.G11
	if I == i1 {
		goto M
	}
	i2 = m.G5
	if I != i2 {
		goto be
	}
M:
	i3 = m.G12
	dN = base.B2i32(I == i3)
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto N
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if dN == 0 {
		goto j
	}
	dQ = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[36])))
	at = Fn1567(m, i5, k+48, 1)
	a = m.M
	if at != 0 {
		goto bg
	}
	e = 1
	f = 10
	goto a
be:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bf
	}
	n = I
	o = 9
	p = dL
	goto d
j:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[33])))
	U = Fn1569(m, jb)
	a = m.M
	if U != 0 {
		goto bh
	}
	e = l
	f = 13
	goto a
bg:
	dR = 10
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[35])))
	aN = Fn1568(m, at, dS)
	a = m.M
	if aN == 0 {
		R = at
		S = dR
		goto f
	}
	dT = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	i9 = m.Env.PyDict_SetItem(m, i8, dS, aN)
	a = m.M
	if i9 < dT {
		g = at
		h = dR
		i = dT
		j = aN
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		goto O
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dV
	if dV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto j
bh:
	jc = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[37])))
	jd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if dZ == 0 {
		goto bi
	}
	je = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, U, dY)
	a = m.M
	L = je
bj:
	if L != 0 {
		goto bk
	}
	n = U
	o = 13
	p = 0
	goto d
bi:
	jf = m.Env.PyObject_GetAttr(m, U, dY)
	a = m.M
	L = jf
	goto bj
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[33])))
	V = Fn1569(m, jh)
	a = m.M
	if V == 0 {
		b = 14
		c = 0
		d = L
		goto b
	}
	ji = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[38])))
	jj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if d3 == 0 {
		goto bl
	}
	jk = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, V, d2)
	a = m.M
	au = jk
bm:
	if au != 0 {
		goto bn
	}
	g = V
	h = 14
	i = 0
	j = L
	goto c
bl:
	jl = m.Env.PyObject_GetAttr(m, V, d2)
	a = m.M
	au = jl
	goto bm
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	W = Fn1570(m, L, au)
	a = m.M
	if W == 0 {
		b = 14
		c = au
		d = L
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto R
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	ea = 0
	bS = 15
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[33])))
	X = Fn1569(m, jn)
	a = m.M
	if X == 0 {
		g = W
		h = bS
		i = 0
		j = ea
		goto c
	}
	jo = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[39])))
	jp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ec == 0 {
		goto bo
	}
	jq = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, X, eb)
	a = m.M
	av = jq
bp:
	if av == 0 {
		g = W
		h = bS
		i = X
		j = ea
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	Y = Fn1570(m, W, av)
	a = m.M
	if Y != 0 {
		goto bq
	}
	g = W
	h = bS
	i = 0
	j = av
	goto c
bo:
	jr = m.Env.PyObject_GetAttr(m, X, eb)
	a = m.M
	av = jr
	goto bp
bq:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ef {
		goto U
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	if eg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[33])))
	Z = Fn1569(m, jt)
	a = m.M
	if Z == 0 {
		E = 16
		F = Y
		goto h
	}
	ju = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[40])))
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ek == 0 {
		goto br
	}
	jw = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, Z, ej)
	a = m.M
	aw = jw
bs:
	if aw != 0 {
		goto bt
	}
	b = 16
	c = Y
	d = Z
	goto b
br:
	jx = m.Env.PyObject_GetAttr(m, Z, ej)
	a = m.M
	aw = jx
	goto bs
bt:
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < el {
		goto W
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = em
	if em != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aO = Fn1570(m, Y, aw)
	a = m.M
	if aO == 0 {
		n = aw
		o = 16
		p = Y
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Y:
	bT = 0
	er = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	jz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[41])))
	jA = m.Env.PyDict_SetItem(m, jy, jz, aO)
	a = m.M
	if !(bT <= jA) {
		b = 12
		c = bT
		d = aO
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto Z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[33])))
	aa = Fn1569(m, jC)
	a = m.M
	if aa == 0 {
		e = l
		f = 21
		goto a
	}
	jD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[37])))
	jE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ev == 0 {
		goto bu
	}
	jF = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aa, eu)
	a = m.M
	N = jF
bv:
	if N != 0 {
		goto bw
	}
	b = 21
	c = bT
	d = aa
	goto b
bu:
	jG = m.Env.PyObject_GetAttr(m, aa, eu)
	a = m.M
	N = jG
	goto bv
bw:
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		goto aa
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	if ex != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	bU = 22
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[33])))
	ab = Fn1569(m, jI)
	a = m.M
	if ab == 0 {
		R = N
		S = bU
		goto f
	}
	jJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[38])))
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if ez == 0 {
		goto bx
	}
	jL = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, ab, ey)
	a = m.M
	ax = jL
by:
	if ax != 0 {
		goto bz
	}
	g = N
	h = bU
	i = 0
	j = ab
	goto c
bx:
	jM = m.Env.PyObject_GetAttr(m, ab, ey)
	a = m.M
	ax = jM
	goto by
bz:
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eB
	if eB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	ac = Fn1570(m, N, ax)
	a = m.M
	if ac == 0 {
		n = N
		o = bU
		p = ax
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eD
	if eD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	eG = 23
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[33])))
	ad = Fn1569(m, jO)
	a = m.M
	if ad == 0 {
		b = eG
		c = 0
		d = ac
		goto b
	}
	jP = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[39])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if eI == 0 {
		goto bA
	}
	jR = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ad, eH)
	a = m.M
	ay = jR
bB:
	if ay == 0 {
		b = eG
		c = ad
		d = ac
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eJ {
		goto ae
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eK
	if eK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	aP = Fn1570(m, ac, ay)
	a = m.M
	if aP != 0 {
		goto bC
	}
	g = ay
	h = 23
	i = 0
	j = ac
	goto c
bA:
	jS = m.Env.PyObject_GetAttr(m, ad, eH)
	a = m.M
	ay = jS
	goto bB
bC:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto ag
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	eP = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	jU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[42])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, aP)
	a = m.M
	if !(0 <= jV) {
		E = 20
		F = aP
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[33])))
	ae = Fn1569(m, jX)
	a = m.M
	if ae == 0 {
		e = l
		f = 28
		goto a
	}
	jY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[43])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eT == 0 {
		goto bD
	}
	j0 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, ae, eS)
	a = m.M
	O = j0
bE:
	if O != 0 {
		goto bF
	}
	E = 28
	F = ae
	goto h
bD:
	j1 = m.Env.PyObject_GetAttr(m, ae, eS)
	a = m.M
	O = j1
	goto bE
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	eW = 0
	bV = 28
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[33])))
	af = Fn1569(m, j3)
	a = m.M
	if af == 0 {
		g = O
		h = bV
		i = 0
		j = eW
		goto c
	}
	j4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[44])))
	j5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eY == 0 {
		goto bG
	}
	j6 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, af, eX)
	a = m.M
	az = j6
bH:
	if az == 0 {
		g = O
		h = bV
		i = af
		j = eW
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto aj
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	ag = Fn1570(m, O, az)
	a = m.M
	if ag != 0 {
		goto bI
	}
	g = O
	h = bV
	i = 0
	j = az
	goto c
bG:
	j7 = m.Env.PyObject_GetAttr(m, af, eX)
	a = m.M
	az = j7
	goto bH
bI:
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto ak
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto al
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[33])))
	ah = Fn1569(m, j9)
	a = m.M
	if ah == 0 {
		E = 28
		F = ag
		goto h
	}
	ka = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[45])))
	kb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e6 == 0 {
		goto bJ
	}
	kc = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, ah, e5)
	a = m.M
	aA = kc
bK:
	if aA != 0 {
		goto bL
	}
	b = 28
	c = ag
	d = ah
	goto b
bJ:
	kd = m.Env.PyObject_GetAttr(m, ah, e5)
	a = m.M
	aA = kd
	goto bK
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	ai = Fn1570(m, ag, aA)
	a = m.M
	if ai == 0 {
		n = aA
		o = 28
		p = ag
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[33])))
	aj = Fn1569(m, kf)
	a = m.M
	if aj == 0 {
		b = 28
		c = 0
		d = ai
		goto b
	}
	kg = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[46])))
	kh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fe == 0 {
		goto bM
	}
	ki = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aj, fd)
	a = m.M
	aB = ki
bN:
	if aB != 0 {
		goto bO
	}
	g = aj
	h = 28
	i = 0
	j = ai
	goto c
bM:
	kj = m.Env.PyObject_GetAttr(m, aj, fd)
	a = m.M
	aB = kj
	goto bN
bO:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	aQ = Fn1570(m, ai, aB)
	a = m.M
	if aQ == 0 {
		b = 28
		c = aB
		d = ai
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ar:
	bt = 0
	fl = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	kl = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[47])))
	km = m.Env.PyDict_SetItem(m, kk, kl, aQ)
	a = m.M
	if !(bt <= km) {
		g = aQ
		h = 27
		i = 0
		j = bt
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fm {
		goto as
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fn
	if fn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[33])))
	ak = Fn1569(m, ko)
	a = m.M
	if ak == 0 {
		e = l
		f = 31
		goto a
	}
	kp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[32])))
	kq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fp == 0 {
		goto bP
	}
	kr = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ak, fo)
	a = m.M
	al = kr
bQ:
	if al != 0 {
		goto bR
	}
	g = ak
	h = 31
	i = 0
	j = bt
	goto c
bP:
	ks = m.Env.PyObject_GetAttr(m, ak, fo)
	a = m.M
	al = ks
	goto bQ
bR:
	fq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fq {
		goto at
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fr
	if fr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[47])))
	aR = Fn1569(m, ku)
	a = m.M
	if aR == 0 {
		E = 31
		F = al
		goto h
	}
	aS = Fn1570(m, al, aR)
	a = m.M
	if aS == 0 {
		g = aR
		h = 31
		i = al
		j = bt
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto au
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	fu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	fw = 0
	fx = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	kw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[48])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aS)
	a = m.M
	if !(fw <= kx) {
		b = 31
		c = fw
		d = aS
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	fA = 0
	t = m.Env.PySet_New(m, fA)
	a = m.M
	if t == 0 {
		e = l
		f = 33
		goto a
	}
	aY = 33
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[49])))
	kA = m.Env.PySet_Add(m, t, kz)
	a = m.M
	if kA < 0 {
		b = aY
		c = fA
		d = t
		goto b
	}
	fB = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[50])))
	kD = m.Env.PySet_Add(m, t, kC)
	a = m.M
	if kD < fB {
		b = aY
		c = fB
		d = t
		goto b
	}
	fC = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[51])))
	kG = m.Env.PySet_Add(m, t, kF)
	a = m.M
	if kG < fC {
		b = aY
		c = fC
		d = t
		goto b
	}
	fD = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[52])))
	kJ = m.Env.PySet_Add(m, t, kI)
	a = m.M
	if kJ < fD {
		b = aY
		c = fD
		d = t
		goto b
	}
	fE = 0
	fF = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	kL = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[53])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, t)
	a = m.M
	if kM < fE {
		b = aY
		c = fE
		d = t
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		goto ax
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	fI = 0
	x = m.Env.PySet_New(m, fI)
	a = m.M
	if x == 0 {
		e = l
		f = 34
		goto a
	}
	bu = 34
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[54])))
	kP = m.Env.PySet_Add(m, x, kO)
	a = m.M
	if kP < 0 {
		b = bu
		c = fI
		d = x
		goto b
	}
	fJ = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[55])))
	kS = m.Env.PySet_Add(m, x, kR)
	a = m.M
	if kS < fJ {
		b = bu
		c = fJ
		d = x
		goto b
	}
	fK = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[56])))
	kV = m.Env.PySet_Add(m, x, kU)
	a = m.M
	if kV < fK {
		b = bu
		c = fK
		d = x
		goto b
	}
	fL = 0
	fM = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	kX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[57])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, x)
	a = m.M
	if kY < fL {
		b = bu
		c = fL
		d = x
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto ay
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	fP = 0
	u = m.Env.PySet_New(m, fP)
	a = m.M
	if u == 0 {
		e = l
		f = 35
		goto a
	}
	aZ = 35
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[58])))
	k1 = m.Env.PySet_Add(m, u, k0)
	a = m.M
	if k1 < 0 {
		b = aZ
		c = fP
		d = u
		goto b
	}
	fQ = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[59])))
	k4 = m.Env.PySet_Add(m, u, k3)
	a = m.M
	if k4 < fQ {
		b = aZ
		c = fQ
		d = u
		goto b
	}
	fR = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[60])))
	k7 = m.Env.PySet_Add(m, u, k6)
	a = m.M
	if k7 < fR {
		b = aZ
		c = fR
		d = u
		goto b
	}
	fS = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[61])))
	la = m.Env.PySet_Add(m, u, k9)
	a = m.M
	if la < fS {
		b = aZ
		c = fS
		d = u
		goto b
	}
	fT = 0
	fU = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	lc = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[62])))
	ld = m.Env.PyDict_SetItem(m, lb, lc, u)
	a = m.M
	if ld < fT {
		b = aZ
		c = fT
		d = u
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto az
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		e = l
		f = 38
		goto a
	}
	fX = 0
	bW = 38
	fY = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[63])))
	lf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[48])))
	lg = m.Env.PyDict_SetItem(m, y, le, lf)
	a = m.M
	if lg < fX {
		b = bW
		c = fX
		d = y
		goto b
	}
	bX = 0
	fZ = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[64])))
	li = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[65])))
	lj = m.Env.PyDict_SetItem(m, y, lh, li)
	a = m.M
	if lj < bX {
		b = bW
		c = bX
		d = y
		goto b
	}
	a0 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	ll = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
	lm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	ln = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[68])))
	am = Fn1571(m, a0+661904, lk, ll, lm, ln)
	a = m.M
	if am == 0 {
		b = bW
		c = bX
		d = y
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
	if a1 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	f0 = 0
	f1 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	lq = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[66])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, am)
	a = m.M
	if !(f0 <= lr) {
		n = am
		o = 38
		p = f0
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f2 {
		goto aA
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f3
	if f3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		e = l
		f = 44
		goto a
	}
	f4 = 0
	bY = 44
	f5 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	lt = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[48])))
	lu = m.Env.PyDict_SetItem(m, z, ls, lt)
	a = m.M
	if lu < f4 {
		n = z
		o = bY
		p = f4
		goto d
	}
	bZ = 0
	f6 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[64])))
	lw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[69])))
	lx = m.Env.PyDict_SetItem(m, z, lv, lw)
	a = m.M
	if lx < bZ {
		n = z
		o = bY
		p = bZ
		goto d
	}
	a2 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[70])))
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[71])))
	an = Fn1571(m, a2+661920, ly, lz, lA, lB)
	a = m.M
	if an == 0 {
		n = z
		o = bY
		p = bZ
		goto d
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
	if a3 == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	f7 = 0
	f8 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	lE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[70])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, an)
	a = m.M
	if !(f7 <= lF) {
		b = 44
		c = f7
		d = an
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		e = l
		f = 50
		goto a
	}
	gb = 0
	b0 = 50
	gc = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[63])))
	lH = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[48])))
	lI = m.Env.PyDict_SetItem(m, A, lG, lH)
	a = m.M
	if lI < gb {
		b = b0
		c = gb
		d = A
		goto b
	}
	b1 = 0
	gd = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[64])))
	lK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[72])))
	lL = m.Env.PyDict_SetItem(m, A, lJ, lK)
	a = m.M
	if lL < b1 {
		b = b0
		c = b1
		d = A
		goto b
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[67])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	ao = Fn1571(m, a4+661936, lM, lN, lO, lP)
	a = m.M
	if ao == 0 {
		b = b0
		c = b1
		d = A
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ge = 0
	gf = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	lS = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[73])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, ao)
	a = m.M
	if !(ge <= lT) {
		n = ao
		o = 50
		p = ge
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		e = l
		f = 56
		goto a
	}
	gi = 0
	b2 = 56
	gj = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[63])))
	lV = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[32])))
	lW = m.Env.PyDict_SetItem(m, B, lU, lV)
	a = m.M
	if lW < gi {
		n = B
		o = b2
		p = gi
		goto d
	}
	b3 = 0
	gk = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[64])))
	lY = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[75])))
	lZ = m.Env.PyDict_SetItem(m, B, lX, lY)
	a = m.M
	if lZ < b3 {
		n = B
		o = b2
		p = b3
		goto d
	}
	a6 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[76])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[67])))
	l3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[77])))
	ap = Fn1571(m, a6+661952, l1, l2, l3, l4)
	a = m.M
	if ap == 0 {
		n = B
		o = b2
		p = b3
		goto d
	}
	l5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = B
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	gl = 0
	gm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[76])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, ap)
	a = m.M
	if !(gl <= l8) {
		b = 56
		c = gl
		d = ap
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gn {
		goto aD
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gp
	if gp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		e = l
		f = 79
		goto a
	}
	gq = 0
	b4 = 79
	gr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[63])))
	ma = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[32])))
	mb = m.Env.PyDict_SetItem(m, C, l9, ma)
	a = m.M
	if mb < gq {
		b = b4
		c = gq
		d = C
		goto b
	}
	b5 = 0
	gs = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[64])))
	md = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[78])))
	me = m.Env.PyDict_SetItem(m, C, mc, md)
	a = m.M
	if me < b5 {
		b = b4
		c = b5
		d = C
		goto b
	}
	a8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[79])))
	mg = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67])))
	mh = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	mi = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[80])))
	aq = Fn1571(m, a8+661968, mf, mg, mh, mi)
	a = m.M
	if aq == 0 {
		b = b4
		c = b5
		d = C
		goto b
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	gt = 0
	gu = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	ml = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[79])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, aq)
	a = m.M
	if !(gt <= mm) {
		n = aq
		o = 79
		p = gt
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gv {
		goto aE
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gw
	if gw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		e = l
		f = 85
		goto a
	}
	gx = 0
	b6 = 85
	gy = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[81])))
	mo = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[82])))
	mp = m.Env.PyDict_SetItem(m, D, mn, mo)
	a = m.M
	if mp < gx {
		n = D
		o = b6
		p = gx
		goto d
	}
	b7 = 0
	gz = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[64])))
	mr = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[83])))
	ms = m.Env.PyDict_SetItem(m, D, mq, mr)
	a = m.M
	if ms < b7 {
		n = D
		o = b6
		p = b7
		goto d
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[84])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	ar = Fn1571(m, ba+661984, mt, mu, mv, mw)
	a = m.M
	if ar == 0 {
		n = D
		o = b6
		p = b7
		goto d
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = D
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	gA = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[84])))
	mA = m.Env.PyDict_SetItem(m, my, mz, ar)
	a = m.M
	if !(gA <= mA) {
		b = 85
		c = gA
		d = ar
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto aF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gD
	if gD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		e = l
		f = 92
		goto a
	}
	gE = 0
	bv = 92
	gF = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[86])))
	mC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[28])))
	mD = m.Env.PyDict_SetItem(m, w, mB, mC)
	a = m.M
	if mD < gE {
		b = bv
		c = gE
		d = w
		goto b
	}
	gG = 0
	gH = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[87])))
	mF = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[88])))
	mG = m.Env.PyDict_SetItem(m, w, mE, mF)
	a = m.M
	if mG < gG {
		b = bv
		c = gG
		d = w
		goto b
	}
	b8 = 0
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[64])))
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[28])))
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < b8 {
		b = bv
		c = b8
		d = w
		goto b
	}
	bc = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[89])))
	mL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[67])))
	mM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	mN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[90])))
	P = Fn1571(m, bc+662000, mK, mL, mM, mN)
	a = m.M
	if P == 0 {
		b = bv
		c = b8
		d = w
		goto b
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = b9
	gJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gJ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = w
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	gK = 0
	gL = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	mR = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[89])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, P)
	a = m.M
	if !(gK <= mS) {
		n = P
		o = 92
		p = gK
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		e = l
		f = 123
		goto a
	}
	gO = 0
	J = 123
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[92])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, q, mU, mV)
	a = m.M
	if mW < gO {
		n = q
		o = J
		p = gO
		goto d
	}
	gP = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[93])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, q, mY, mZ)
	a = m.M
	if m0 < gP {
		n = q
		o = J
		p = gP
		goto d
	}
	ca = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[87])))
	m3 = m.G12
	m4 = m.Env.PyDict_SetItem(m, q, m2, m3)
	a = m.M
	if m4 < ca {
		n = q
		o = J
		p = ca
		goto d
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = q
		o = J
		p = ca
		goto d
	}
	gQ = 0
	gR = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[94])))
	m6 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[28])))
	m7 = m.Env.PyDict_SetItem(m, r, m5, m6)
	a = m.M
	if m7 < gQ {
		g = q
		h = J
		i = gQ
		j = r
		goto c
	}
	gS = 0
	gT = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[92])))
	m9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[95])))
	na = m.Env.PyDict_SetItem(m, r, m8, m9)
	a = m.M
	if na < gS {
		g = q
		h = J
		i = gS
		j = r
		goto c
	}
	gU = 0
	gV = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[93])))
	nc = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[96])))
	nd = m.Env.PyDict_SetItem(m, r, nb, nc)
	a = m.M
	if nd < gU {
		g = q
		h = J
		i = gU
		j = r
		goto c
	}
	gW = 0
	gX = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[87])))
	nf = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[88])))
	ng = m.Env.PyDict_SetItem(m, r, ne, nf)
	a = m.M
	if ng < gW {
		g = q
		h = J
		i = gW
		j = r
		goto c
	}
	gY = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[64])))
	ni = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[97])))
	nj = m.Env.PyDict_SetItem(m, r, nh, ni)
	a = m.M
	if !(0 <= nj) {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	be = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	nl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[67])))
	nm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	nn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	Q = Fn1571(m, be+662016, nk, nl, nm, nn)
	a = m.M
	if Q == 0 {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	no = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = q
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = r
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g0 + 1
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aH
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	g5 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[1])))
	nq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[98])))
	nr = m.Env.PyDict_SetItem(m, np, nq, Q)
	a = m.M
	if !(0 <= nr) {
		E = 123
		F = Q
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[98])))
	aT = Fn1569(m, nt)
	a = m.M
	if aT == 0 {
		e = l
		f = 156
		goto a
	}
	g8 = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	nv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[100])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, aT)
	a = m.M
	if !(0 <= nw) {
		E = 156
		F = aT
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		goto e
	}
	hb = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[1])))
	ny = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[101])))
	nz = m.Env.PyDict_SetItem(m, nx, ny, aU)
	a = m.M
	if !(0 <= nz) {
		E = 1
		F = aU
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hc {
		goto g
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hd
	if hd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto g
aP:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		goto g
	}
	nI = m.G1
	nJ = m.G3
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+15409)
	a = m.M
	goto g
aR:
	hv = 0
	goto aS
}
func Fn8881(m *base.Module, l0 int32) int32 {
	a := m.M
	var Qb, b, Qc, qh, Qd, Qe, Qf, qi, qj, jX, l3, qk, ql, qm, qn, qo int32
	var qp, l4, Qg, Qh, Qi, Qj, l5, qq, l6, qr, Qk, qs, l7, Ql, qt, Qm int32
	var qu, qv, qw, qx, qy, qz, qA, l8, bH, hi, qB, qC, l9, Qn, Qo, f0 int32
	var jY, ej, Qp, Qq, qD, qE, Qr, qF, qG, ma, hj, Qs, Qt, mb, jZ, mc int32
	var md, j0, j1, me, mf, j2, mg, Qu, qH, qI, j3, Qv, j4, qJ, qK, Qw int32
	var qL, qM, mh, j5, qN, Qx, qO, qP, mi, mj, qQ, qR, qS, qT, qU, mk int32
	var f1, Qy, Qz, QA, qV, f2, QB, qW, QC, qX, QD, qY, QE, qZ, QF, q0 int32
	var QG, q1, QH, hk, hl, q2, q3, q4, q5, q6, QI, q7, QJ, QK, QL, q8 int32
	var hm, q9, ra, rb, rc, QM, QN, rd, QO, QP, ml, QQ, re, QR, QS, QT int32
	var mm, QU, QV, QW, QX, mn, QY, QZ, rf, Q0, Q1, Q2, Q3, Q4, Q5, Q6 int32
	var Q7, Q8, Q9, Ra, Rb, Rc, Rd, j6, Re, Rf, f3, rg, Rg, Rh, Ri, rh int32
	var ri, hn, rj, Rj, f4, j7, mo, rk, f5, Rk, Rl, Rm, rl, rm, rn, ro int32
	var rp, bI, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, f6, bL int32
	var Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, mp, rq, f7, RK, RL int32
	var RM, rr, rs, rt, ru, rv, rw, RN, ah, RO, ek, rx, RP, ry, f8, rz int32
	var RQ, RR, RS, f9, rA, rB, rC, rD, mq, RT, RU, RV, cw, rE, rF, j8 int32
	var rG, ga, rH, RW, RX, RY, rI, rJ, gb, rK, RZ, R0, R1, gc, rL, rM int32
	var rN, rO, mr, R2, R3, R4, cx, rP, rQ, j9, rR, gd, rS, R5, R6, R7 int32
	var rT, rU, ge, rV, R8, R9, Sa, gf, rW, rX, rY, rZ, Sb, Sc, cy, Sd int32
	var Se, Sf, Sg, r0, r1, r2, r3, r4, ka, Sh, Si, gg, r5, Sj, Sk, Sl int32
	var r6, r7, r8, Sm, Sn, el, r9, So, sa, gh, sb, Sp, Sq, Sr, gi, sc int32
	var sd, se, sf, sg, Ss, St, em, sh, Su, si, gj, sj, Sv, Sw, Sx, gk int32
	var sk, sl, sm, sn, so, Sy, Sz, en, sp, SA, sq, gl, sr, SB, SC, SD int32
	var gm, ss, st, su, sv, sw, SE, SF, eo, sx, SG, sy, gn, sz, SH, SI int32
	var SJ, gp, sA, sB, sC, sD, SK, SL, di, kb, ms, SM, SN, gq, sE, gr int32
	var sF, sG, gs, gt, sH, sI, sJ, sK, mt, sL, SO, SP, SQ, sM, sN, SR int32
	var SS, gu, sO, aO, sP, sQ, sR, ai, sS, sT, aS, ar, ho, mu, ST, SU int32
	var SV, SW, aC, sU, sV, SX, aw, kc, sW, SY, SZ, sX, sY, V, sZ, s0 int32
	var S0, S1, S2, s1, s2, S3, S4, S5, s3, s4, S6, S7, S8, s5, s6, S9 int32
	var Ta, Tb, s7, s8, Tc, Td, Te, s9, ta, Tf, Tg, Th, tb, tc, Ti, Tj int32
	var Tk, td, te, Tl, Tm, Tn, tf, tg, To, Tp, Tq, th, ti, Tr, Ts, Tt int32
	var Tu, Tv, Tw, tj, Tx, Ty, tk, tl, tm, tn, Tz, TA, ep, TB, to, TC int32
	var TD, TE, kd, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, TF, TG, gv int32
	var mv, tz, aT, tA, tB, tC, bM, gw, tD, tE, b8, tF, ke, TH, TI, TJ int32
	var TK, cz, tG, tH, TL, b9, mw, tI, TM, TN, tJ, tK, aU, mx, tL, tM int32
	var TO, TP, TQ, tN, tO, TR, TS, TT, tP, tQ, TU, TV, TW, tR, tS, TX int32
	var TY, TZ, tT, tU, T1, T2, T3, T4, T5, T6, tV, T7, T8, tW, tX, tY int32
	var tZ, T9, Ua, t0, eq, t1, t2, t3, t4, t5, Ub, t6, Uc, Ud, Ue, kf int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, Uf, Ug, Uh, Ui, Uj int32
	var aV, ui, bN, er, uj, uk, ul, cA, my, um, kg, un, uo, Uk, cN, mz int32
	var up, Ul, Um, kh, uq, ur, us, Un, Uo, es, mA, Up, ut, Uq, Ur, Us int32
	var hp, uu, uv, uw, ux, uy, uz, uA, uB, uC, Ut, Uu, a8, Uv, Uw, bO int32
	var dj, dk, Ux, Uy, et, mB, uD, Uz, gx, mC, cO, ki, uE, uF, uG, uH int32
	var UA, UB, eu, UC, gy, uI, gz, uJ, uK, uL, uM, gA, uN, uO, uP, uQ int32
	var gB, hq, uR, uS, uT, uU, UD, UE, UF, gC, uV, uW, gD, uX, uY, uZ int32
	var u0, u1, u2, UG, UH, UI, u3, u4, aW, UJ, UK, UL, UM, UN, UO, UP int32
	var UQ, UR, US, UT, UU, UV, UW, UX, UY, UZ, gE, u5, u6, U0, U1, U2 int32
	var u7, u8, u9, U3, U4, U5, U6, va, U7, U8, U9, Va, vb, Vb, Vc, Vd int32
	var Ve, vc, Vf, Vg, Vh, Vi, vd, Vj, Vk, Vl, Vm, mD, Vn, Vo, Vp, Vq int32
	var mE, Vr, Vs, Vt, Vu, mF, Vv, Vw, Vx, Vy, mG, Vz, VA, VB, VC, mH int32
	var VD, VE, VF, VG, mI, VH, VI, VJ, VK, dl, ve, VL, VM, VN, hr, vf int32
	var VO, VP, VQ, VR, dm, VS, hs, vg, vh, VT, VU, VV, vi, vj, dn, vk int32
	var vl, VW, VX, VY, mJ, ht, VZ, V0, V1, V2, do, V3, hu, vm, vn, V4 int32
	var V5, V6, vo, vp, dp, vq, V7, V8, V9, hv, vr, Wa, Wb, Wc, Wd, dq int32
	var We, hw, vs, vt, Wf, Wg, Wh, vu, vv, dr, vw, vx, Wi, Wj, Wk, mK int32
	var hx, Wl, Wm, Wn, Wo, ds, Wp, hy, vy, vz, Wq, Wr, Ws, vA, vB, dt int32
	var vC, Wt, Wu, Wv, hz, vD, Ww, Wx, Wy, Wz, du, WA, hA, mL, vE, WB int32
	var WC, WD, vF, vG, WE, vH, aX, vI, mM, s, vJ, vK, vL, t, vM, vN int32
	var vO, vP, kj, vQ, vR, WF, c, kk, vS, WG, WH, vT, vU, mN, r, mO int32
	var ca, vV, vW, WI, WJ, WK, vX, vY, WL, WM, WN, vZ, v0, WO, WP, WQ int32
	var v1, v2, WR, WS, WT, v3, v4, WU, WV, WW, WX, WY, WZ, v5, W0, W1 int32
	var v6, v7, v8, v9, W2, W3, W4, wa, W5, W6, W7, W8, wb, wc, W9, Xa int32
	var wd, we, wf, Xb, Xc, wg, wh, Xd, Xe, wi, wj, wk, Xf, Xg, wl, wm int32
	var Xh, Xi, Xj, wn, Xk, Xl, Xm, Xn, wo, wp, Xo, Xp, Xq, wq, Xr, Xs int32
	var Xt, Xu, wr, ws, Xv, Xw, Xx, wt, Xy, Xz, XA, XB, wu, wv, XC, XD int32
	var XE, ww, XF, XG, XH, XI, wx, wy, wz, wA, ev, wB, wC, XJ, XK, XL int32
	var wD, XM, XN, wE, kl, wF, wG, XO, XP, wH, wI, wJ, XQ, XR, wK, km int32
	var hB, XS, XT, ew, cP, wL, wM, XU, XV, XW, mP, wN, XX, XY, XZ, hC int32
	var X0, X1, X2, X3, ex, X4, hD, wO, gF, wP, wQ, wR, wS, X5, X6, X7 int32
	var kn, wT, wU, bP, W, wV, X8, X9, Ya, Yb, wW, Yc, Yd, Ye, Yf, wX int32
	var Yg, Yh, Yi, Yj, wY, Yk, Yl, Ym, Yn, wZ, w0, Yo, Yp, Yq, w1, Yr int32
	var Ys, Yt, Yu, w2, Yv, Yw, Yx, Yy, w3, Yz, YA, YB, YC, mQ, YD, YE int32
	var YF, YG, aD, w4, w5, YH, YI, YJ, w6, w7, YK, YL, YM, w8, w9, YN int32
	var YO, YP, xa, xb, YQ, YR, YS, xc, xd, YT, YU, YV, xe, xf, YW, YX int32
	var YY, xg, xh, YZ, Y0, Y1, xi, xj, Y2, Y3, Y4, xk, xl, Y5, Y6, Y7 int32
	var xm, xn, Y8, Y9, Za, xo, xp, Zb, Zc, Zd, xq, xr, Ze, Zf, Zg, mR int32
	var hE, Zh, Zi, Zj, Zk, cB, Zl, xs, xt, xu, xv, xw, xx, Zm, Zn, Zo int32
	var xy, Zp, Zq, xz, xA, mS, xB, xC, hF, bE, xD, Zr, Zs, Zt, Zu, xE int32
	var Zv, Zw, Zx, Zy, xF, Zz, ZA, ZB, ZC, xG, ZD, ZE, ZF, ZG, xH, ZH int32
	var ZI, ZJ, ZK, mT, ZL, ZM, ZN, ZO, aP, xI, xJ, ZP, ZQ, ZR, xK, xL int32
	var ZS, ZT, ZU, xM, xN, ZV, ZW, ZX, xO, xP, ZY, ZZ, Z0, xQ, xR, Z1 int32
	var Z2, Z3, xS, xT, Z4, Z5, Z6, xU, xV, Z7, Z8, Z9, xW, xX, aaa, aab int32
	var aac, xY, xZ, aad, aae, aaf, mU, x0, aag, aah, aai, hG, aaj, aak, aal, aam int32
	var cQ, aan, x1, x2, x3, x4, x5, x6, ey, x7, x8, aao, aap, aaq, x9, aar int32
	var aas, ya, yb, mV, yc, yd, ko, cR, ye, yf, aat, aau, aav, mW, yg, aaw int32
	var aax, aay, hH, aaz, aaA, aaB, aaC, dv, aaD, hI, ez, yh, yi, aaE, aaF, aaG int32
	var yj, aaH, aaI, yk, yl, ym, yn, kp, dw, yo, yp, aaJ, aaK, aaL, hJ, aaM int32
	var aaN, aaO, aaP, dx, aaQ, hK, eA, yq, yr, aaR, aaS, aaT, ys, aaU, aaV, yt int32
	var yu, yv, yw, gG, bQ, yx, yy, aaW, aaX, aaY, mX, yz, yA, aaZ, aa0, aa1 int32
	var yB, yC, aa2, aa3, aa4, yD, aa5, aa6, aa7, hL, aa8, aa9, aba, abb, dy, abc int32
	var hM, eB, yE, yF, abd, abe, abf, yG, abg, abh, yH, yI, yJ, yK, hN, cb int32
	var yL, yM, abi, abj, abk, yN, yO, abl, abm, abn, yP, yQ, abo, abp, abq, yR int32
	var abr, abs, abt, hO, abu, abv, abw, abx, dz, aby, hP, eC, yS, yT, abz, abA int32
	var abB, yU, abC, abD, yV, yW, yX, yY, kq, cS, yZ, y0, abE, abF, abG, mY int32
	var y1, abH, abI, abJ, hQ, abK, abL, abM, abN, eD, abO, hR, mZ, abP, abQ, eE int32
	var y2, y3, abR, abS, abT, y4, abU, abV, y5, y6, y7, y8, gH, cd, y9, abW int32
	var abX, abY, za, abZ, ab0, ab1, hS, ab2, ab3, ab4, ab5, eF, ab6, hT, m0, ab7 int32
	var ab8, eG, zb, zc, ab9, aca, acb, zd, acc, acd, ze, zf, zg, zh, kr, cC int32
	var zi, zj, ace, acf, acg, zk, zl, ach, aci, acj, m1, zm, ack, acl, acm, hU int32
	var acn, aco, acp, acq, cT, acr, acs, m2, zn, hV, eH, zo, zp, act, acu, acv int32
	var zq, acw, acx, zr, zs, zt, zu, ks, cU, zv, zw, acy, acz, acA, m3, zx int32
	var acB, acC, acD, hW, acE, acF, acG, acH, dA, acI, hX, eI, zy, zz, acJ, acK int32
	var acL, zA, acM, acN, zB, zC, zD, zE, kt, cV, zF, zG, acO, acP, acQ, m4 int32
	var zH, acR, acS, acT, hY, acU, acV, acW, acX, eJ, acY, hZ, m5, acZ, ac0, eK int32
	var zI, zJ, ac1, ac2, ac3, zK, ac4, ac5, zL, zM, zN, zO, h0, cD, zP, zQ int32
	var ac6, ac7, ac8, m6, zR, ac9, ada, adb, h1, adc, add, ade, adf, dB, adg, h2 int32
	var eL, zS, zT, adh, adi, adj, zU, adk, adl, zV, zW, zX, zY, m7, dC, zZ int32
	var z0, adm, adn, ado, m8, h3, adp, adq, adr, ads, cE, adt, adu, h4, adv, adw int32
	var adx, z1, ady, adz, z2, ku, z3, z4, z5, adA, adB, dD, adC, z6, z7, z8 int32
	var adD, adE, adF, h5, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, adG, adH, gI, Ah int32
	var a9, Ai, Aj, Ak, aY, Al, Am, m9, h6, bJ, na, An, Ao, adI, aJ, Ap int32
	var adJ, adK, Aq, Ar, As, cF, At, adL, adM, adN, Au, adO, adP, adQ, adR, adS int32
	var adT, Av, adU, adV, Aw, nb, Ax, Ay, adW, adX, Az, AA, AB, adY, adZ, AC int32
	var AD, nc, nd, ad0, ad1, eM, ad2, AE, ad3, ad4, ad5, ne, AF, AG, AH, AI int32
	var AJ, AK, AL, AM, ad6, ad7, gJ, AN, AO, ba, kv, AP, AQ, AR, aE, AS int32
	var AT, AU, aZ, AV, AW, AX, ad8, U, h7, AY, ad9, aea, AZ, A0, aeb, aec int32
	var aed, A1, aee, aef, aeg, aeh, A2, A3, aei, aej, A4, A5, A6, aek, ael, A7 int32
	var A8, nf, ng, cW, A9, aem, aen, aeo, kw, aep, aeq, aer, Ba, aes, aet, Bb int32
	var nh, Bc, Bd, kx, cX, Be, Bf, aeu, aev, aew, ni, Bg, aex, aey, aez, h8 int32
	var aeA, aeB, aeC, aeD, eN, aeE, h9, nj, aeF, aeG, eO, Bh, Bi, aeH, aeI, aeJ int32
	var Bj, aeK, aeL, Bk, nk, Bl, Bm, Bn, aeM, aeN, eP, aeO, Bo, aeP, aeQ, aeR int32
	var nl, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, aeS, aeT, gK, bb, Bx, By, Bz int32
	var ky, a0, nm, BA, BB, BC, bK, nn, BD, BE, BF, aeU, az, ia, aeV, aeW int32
	var BG, BH, BI, cY, BJ, BK, aeX, aeY, aeZ, ae0, ae1, ae2, BL, ae3, ae4, BM int32
	var BN, BO, ae5, ae6, ae7, BP, ae8, ae9, afa, afb, BQ, BR, afc, afd, BS, BT int32
	var BU, afe, aff, BV, BW, BX, afg, afh, eQ, afi, BY, BZ, afj, afk, afl, B0 int32
	var B1, B2, B3, B4, B5, B6, B7, afm, afn, gL, a1, B8, B9, Ca, no, S int32
	var np, Cb, Cc, X, Cd, Ce, Cf, afo, C, Cg, Ch, afp, afq, Ci, Cj, kz int32
	var as, kA, afr, afs, dE, aft, Ck, afu, Cl, afv, afw, eR, Cm, Cn, afx, afy int32
	var eS, kB, Co, Cp, afz, afA, afB, Cq, afC, afD, Cr, Cs, Ct, kC, cG, Cu int32
	var afE, afF, afG, afH, ce, Cv, afI, afJ, afK, Cw, afL, afM, afN, Cx, afO, afP int32
	var afQ, ib, Cy, afR, afS, afT, afU, cf, afV, afW, Cz, CA, CB, CC, CD, CE int32
	var afX, afY, afZ, CF, af0, af1, CG, CH, CI, CJ, kD, cZ, CK, CL, af2, af3 int32
	var af4, nq, CM, af5, af6, af7, ic, af8, af9, aga, agb, eT, agc, id, nr, agd int32
	var age, eU, CN, CO, agf, agg, agh, CP, agi, agj, CQ, CR, CS, CT, kE, cH int32
	var CU, CV, agk, agl, agm, CW, CX, agn, ago, agp, ns, CY, agq, agr, ags, ie int32
	var agt, agu, agv, agw, cI, agx, agy, agz, nt, CZ, ig, eV, C0, C1, agA, agB int32
	var agC, C2, agD, agE, C3, C4, C5, C6, kF, cg, C7, C8, agF, agG, agH, C9 int32
	var Da, agI, agJ, agK, Db, Dc, agL, agM, agN, nu, Dd, agO, agP, agQ, ih, agR int32
	var agS, agT, agU, dF, agV, ii, eW, De, Df, agW, agX, agY, Dg, agZ, ag0, Dh int32
	var Di, Dj, Dk, Dl, ag1, ag2, dG, ag3, Dm, Dn, Do, ag4, ag5, ag6, Dp, Dq int32
	var Dr, Ds, Dt, Du, Dv, Dw, Dx, ag7, ag8, gM, Dy, bc, Dz, DA, DB, aK int32
	var DC, DD, nv, ij, bd, nw, DE, DF, ag9, at, DG, aha, ahb, DH, DI, DJ int32
	var aL, nx, DK, ahc, ahd, ahe, DL, ahf, ahg, ahh, DM, ahi, ahj, ahk, DN, ahl int32
	var ahm, ahn, DO, aho, ahp, ahq, DP, ahr, ahs, aht, DQ, ahu, ahv, ahw, DR, ahx int32
	var ahy, ahz, ahA, ahB, ahC, ahD, ahE, ahF, DS, ahG, ahH, DT, DU, DV, DW, ahI int32
	var ahJ, ahK, DX, ahL, ahM, ahN, ahO, DY, DZ, ahP, ahQ, D0, D1, D2, ahR, ahS int32
	var D3, D4, ny, ahT, ahU, eX, ahV, D5, ahW, ahX, ahY, D6, D7, D8, D9, Ea int32
	var Eb, Ec, Ed, Ee, ahZ, ah0, gN, nz, Ef, be, Eg, Eh, Ei, aQ, Ej, Ek int32
	var El, bF, Em, kG, En, Eo, ah1, aF, nA, Ep, ah2, ah3, Eq, Er, Es, cc int32
	var Et, ah4, ah5, ah6, Eu, ah7, ah8, ah9, aia, aib, aic, aid, aie, aif, Ev, aig int32
	var aih, Ew, Ex, Ey, Ez, aii, aij, aik, EA, ail, aim, ain, aio, EB, EC, nB int32
	var aip, aiq, eY, air, ED, ais, ait, aiu, EE, EF, EG, EH, EI, EJ, EK, EL int32
	var EM, aiv, aiw, gO, a2, EN, EO, EP, EQ, kH, aR, kI, ER, ES, ET, bG int32
	var nC, EU, EV, EW, aix, aG, EX, EY, EZ, E0, E1, nD, aiy, aiz, E2, E3 int32
	var E4, ch, E5, nE, aiA, aiB, aiC, E6, aiD, aiE, aiF, aiG, aiH, aiI, E7, aiJ int32
	var aiK, E8, E9, Fa, aiL, aiM, aiN, Fb, aiO, aiP, aiQ, aiR, Fc, Fd, Fe, aiS int32
	var aiT, eZ, aiU, Ff, Fg, aiV, aiW, aiX, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo int32
	var aiY, aiZ, gP, Fp, a3, Fq, Fr, Fs, aM, Ft, Fu, Fv, Fw, bf, Fx, Fy int32
	var Fz, ai0, Y, FA, ai1, ai2, FB, FC, ai3, ai4, FD, FE, FF, ai5, ai6, FG int32
	var FH, nF, nG, cJ, FI, ai7, ai8, ai9, FJ, aja, ajb, ajc, ajd, aje, ajf, FK int32
	var ajg, ajh, FL, FM, FN, FO, aji, ajj, ajk, FP, ajl, ajm, ajn, ajo, FQ, nH int32
	var kJ, c0, FR, FS, FT, ajp, ajq, ajr, nI, FU, ajs, ajt, aju, ik, ajv, ajw int32
	var ajx, ajy, e0, ajz, il, nJ, ajA, ajB, e1, FV, FW, ajC, ajD, ajE, FX, ajF int32
	var ajG, FY, FZ, F0, F1, nK, F2, ajH, ajI, e2, ajJ, F3, ajK, ajL, ajM, F4 int32
	var F5, F6, F7, F8, F9, Ga, Gb, Gc, ajN, ajO, gQ, Gd, bg, Ge, Gf, Gg int32
	var aA, Gh, Gi, Gj, aN, nL, Gk, Gl, Gm, ajP, au, Gn, ajQ, ajR, Go, Gp int32
	var nM, nN, c1, Gq, ajS, ajT, ajU, Gr, ajV, ajW, ajX, Gs, ajY, ajZ, Gt, Gu int32
	var Gv, Gw, gR, ci, Gx, Gy, aj0, aj1, aj2, nO, Gz, aj3, aj4, aj5, im, aj6 int32
	var aj7, aj8, aj9, e3, aka, in, nP, akb, akc, e4, GA, GB, akd, ake, akf, GC int32
	var akg, akh, GD, GE, GF, GG, GH, aki, akj, e5, akk, GI, akl, akm, akn, GJ int32
	var GK, GL, GM, GN, GO, GP, GQ, GR, ako, akp, gS, nQ, GS, bh, GT, GU int32
	var GV, aH, GW, GX, GY, a4, GZ, G2, G4, akq, aB, G9, akr, aks, Ha, Hb int32
	var nR, nS, c2, Hc, akt, aku, akv, Hd, akw, akx, aky, He, akz, akA, Hf, Hg int32
	var Hh, Hi, kK, c3, Hj, Hk, akB, akC, akD, nT, Hl, akE, akF, akG, io, akH int32
	var akI, akJ, akK, e6, akL, ip, nU, akM, akN, e7, Hm, Hn, akO, akP, akQ, Ho int32
	var akR, akS, Hp, Hq, Hr, Hs, Ht, akT, akU, e8, akV, Hu, akW, akX, akY, Hv int32
	var Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, bi, akZ, ak0, ak1, ak2, HF, ak3 int32
	var ak4, ak5, HG, ak6, ak7, ak8, ak9, ala, alb, alc, ald, ale, alf, alg, alh, ali int32
	var alj, alk, bj, HH, HI, HJ, all, alm, aln, HK, HL, alo, alp, alq, HM, HN int32
	var alr, als, alt, HO, HP, alu, alv, alw, HQ, HR, alx, aly, alz, HS, HT, alA int32
	var alB, alC, HU, HV, alD, alE, alF, HW, iq, alG, alH, alI, alJ, c4, nV, alK int32
	var HX, HY, HZ, H0, H1, H2, H3, H4, alL, alM, alN, H5, H6, dH, H7, alO int32
	var alP, alQ, ir, H8, alR, alS, alT, alU, dI, alV, is, nW, H9, alW, alX, alY int32
	var Ia, Ib, alZ, nX, a5, Ic, kL, T, nY, Id, Ie, nZ, Z, n0, If, Ig int32
	var al0, E, al1, al2, Ih, Ii, cj, Ij, Ik, n1, Il, al3, al4, al5, Im, al6 int32
	var al7, al8, it, al9, ama, amb, amc, dJ, amd, iu, e9, In, Io, ame, amf, amg int32
	var Ip, amh, ami, Iq, Ir, Is, It, c5, Iu, Iv, Iw, amj, amk, aml, iv, amm int32
	var amn, amo, amp, dK, amq, iw, fa, Ix, Iy, amr, ams, amt, Iz, amu, amv, IA int32
	var IB, IC, ID, ck, IE, IF, n2, IG, amw, amx, amy, IH, amz, amA, amB, ix int32
	var amC, amD, amE, amF, dL, amG, iy, fb, II, IJ, amH, amI, amJ, IK, amK, amL int32
	var IL, IM, IN, IO, amM, amN, fc, amO, IP, IQ, amP, amQ, amR, IR, IS, IT int32
	var IU, IV, IW, IX, IY, amS, amT, gT, a6, IZ, I0, I1, D, I2, I3, I4 int32
	var P, I5, I6, I7, I8, I9, Ja, Jb, Jc, amU, u, Jd, amV, amW, Je, Jf int32
	var amX, amY, Jg, Jh, Ji, amZ, am0, Jj, n3, n4, c6, Jk, Jl, am1, am2, am3 int32
	var Jm, Jn, am4, am5, am6, n5, iz, am7, am8, am9, ana, c7, anb, iA, anc, and int32
	var ane, Jo, anf, ang, Jp, iB, Jq, Jr, iC, cl, Js, Jt, anh, ani, anj, Ju int32
	var Jv, ank, anl, anm, n6, iD, ann, ano, anp, anq, c8, anr, iE, ans, ant, anu int32
	var Jw, anv, anw, Jx, Jy, Jz, JA, gU, cm, JB, JC, anx, anz, anA, JD, anB int32
	var anC, anD, iF, anE, anF, anG, anH, dM, anI, iG, fd, JE, JF, anJ, anK, anL int32
	var JG, anM, anN, JH, JI, JJ, JK, iH, c9, JL, anO, anP, anQ, iI, anR, anS int32
	var anT, anU, dN, anV, iJ, fe, JM, JN, anW, anX, anY, JO, anZ, an0, JP, JQ int32
	var JR, JS, gV, cn, JT, JU, an1, an2, an3, JV, an4, an5, an6, iK, an7, an8 int32
	var an9, aoa, dO, aob, iL, ff, JW, JX, aoc, aod, aoe, JY, aof, aog, JZ, J0 int32
	var J1, J2, kM, da, J3, J4, aoh, aoi, aoj, n7, iM, aok, aol, aom, aon, db int32
	var aoo, iN, aop, aoq, aor, J5, aos, aot, J6, iO, J7, J8, n8, J9, aou, aov int32
	var fg, aow, Ka, aox, aoy, aoz, iP, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, aoA int32
	var aoB, gW, Kj, a7, Kk, Kl, Km, ax, n9, Kn, Ko, Kp, aI, oa, Kq, Kr int32
	var Ks, aoC, R, Kt, aoD, aoE, ob, Ku, Kv, aoF, aoG, Kw, Kx, Ky, aoH, aoI int32
	var Kz, oc, kN, dc, KA, aoJ, aoK, aoL, KB, aoM, aoN, aoO, iQ, aoP, aoQ, aoR int32
	var aoS, dP, aoT, iR, fh, KC, KD, aoU, aoV, aoW, KE, aoX, aoY, KF, od, KG int32
	var KH, kO, dQ, KI, aoZ, ao0, ao1, iS, ao2, ao3, ao4, ao5, dR, ao6, iT, fi int32
	var KJ, KK, ao7, ao8, ao9, KL, apa, apb, KM, oe, KN, KO, kP, dd, KP, apc int32
	var apd, ape, KQ, apf, apg, aph, iU, api, apj, apk, apl, dS, apm, iV, fj, KR int32
	var KS, apn, apo, app, KT, apq, apr, KU, of, KV, KW, aps, apt, fk, apu, KX int32
	var apv, apw, apx, og, KY, KZ, K0, K1, K2, K3, K4, K5, apy, apz, gX, K6 int32
	var bk, iW, K7, K8, K9, ag, kQ, La, Lb, Lc, ay, Ld, Le, apA, F, apB int32
	var apC, Lf, Lg, apD, apE, Lh, Li, Lj, apF, apG, Lk, oh, gY, co, Ll, apH int32
	var apI, apJ, Lm, apK, apL, apM, iX, apN, apO, apP, apQ, dT, apR, iY, fl, Ln int32
	var Lo, apS, apT, apU, Lp, apV, apW, Lq, Lr, Ls, iZ, de, Lt, apX, apY, apZ int32
	var i0, ap0, ap1, ap2, ap3, dU, ap4, i1, fm, Lu, Lv, ap5, ap6, ap7, Lw, ap8 int32
	var ap9, Lx, Ly, Lz, gZ, cp, LA, aqa, aqb, aqc, LB, aqd, aqe, aqf, i2, aqg int32
	var aqh, aqi, aqj, dV, aqk, i3, fn, LC, LD, aql, aqm, aqn, LE, aqo, aqp, LF int32
	var LG, LH, oi, aqq, aqr, fo, aqs, LI, aqt, aqu, aqv, oj, LJ, LK, LL, LM int32
	var LN, LO, LP, LQ, aqw, aqx, g0, bl, LR, LS, LT, kR, aa, ok, LU, LV int32
	var ol, av, LW, LX, aqy, Q, om, aqz, aqA, LY, LZ, cq, on, L0, aqB, aqC int32
	var aqD, L3, aqE, aqF, aqG, i4, aqH, aqI, aqJ, aqK, dW, aqL, i5, fp, L5, L7 int32
	var aqM, aqN, aqO, Ma, aqP, aqQ, Mb, Mc, Md, Me, df, Mf, Mg, aqR, aqS, aqT int32
	var i6, aqU, aqV, aqW, aqX, dX, aqY, i7, fq, Mh, Mi, aqZ, aq0, aq1, Mj, aq2 int32
	var aq3, Mk, Ml, Mm, Mn, cr, oo, Mo, aq4, aq5, aq6, Mp, aq7, aq8, aq9, i8 int32
	var ara, arb, arc, ard, dY, are, i9, fr, Mq, Mr, arf, arg, arh, Ms, ari, arj int32
	var Mt, Mu, Mv, Mw, Mx, ark, arl, fs, arm, My, Mz, arn, aro, arp, MA, MB int32
	var MC, MD, ME, MF, MG, MH, kS, arq, arr, dZ, ars, MI, art, MJ, aru, arv int32
	var g1, MK, ML, MM, arw, arx, g2, MN, MO, MP, ary, arz, arA, MQ, MR, op int32
	var arB, arC, arD, arE, dg, MS, arF, arG, arH, MT, arI, arJ, arK, ja, MU, arL int32
	var arM, arN, arO, d0, arP, jb, MV, MW, arQ, arR, arS, MX, MY, g3, MZ, M0 int32
	var arT, arU, arV, M1, M2, M3, oq, M4, M5, M6, M7, ft, fu, fv, fw, fx int32
	var or, os, ot, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, kT, ou, ov, Ng, ow int32
	var ox, oy, bm, bn, bo, bp, bq, oz, oA, oB, jc, oC, Nh, Ni, Nj, Nk int32
	var Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, g4, g5, g6, g7, g8, Nv int32
	var Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, oD, fy, oE, NG, oF, kU int32
	var oG, kV, NH, NI, oH, oI, NJ, NK, NL, oJ, oK, oL, oM, NM, NN, NO int32
	var NP, oN, br, bs, bt, bu, bv, bw, NQ, NR, NS, NT, NU, NV, NW, NX int32
	var oO, oP, oQ, oR, oS, oT, NY, NZ, N0, N1, N2, N3, N4, N5, N6, kW int32
	var ab, ac, ad, ae, af, N7, oU, oV, oW, oX, oY, N8, fz, N9, Oa, Ob int32
	var Oc, jd, oZ, Od, Oe, kX, kY, o0, o1, o2, kZ, o3, o4, o5, o6, o7 int32
	var o8, Of, Og, Oh, k0, k1, k2, k3, k4, k5, Oi, Oj, o9, Ok, Ol, Om int32
	var k6, On, Oo, Op, pa, Oq, pb, pc, Or, pd, pe, pf, pg, Os, Ot, ph int32
	var Ou, Ov, Ow, pi, je, jf, jg, jh, ji, pj, Ox, k7, Oy, Oz, OA, OB int32
	var OC, OD, OE, OF, OG, k8, pk, k9, pl, la, lb, OH, OI, OJ, pm, OK int32
	var pn, OL, po, pp, pq, pr, lc, ps, bR, bS, bT, bU, bV, bW, OM, pt int32
	var ON, pu, pv, d1, OO, pw, px, OP, OQ, OR, py, pz, pA, pB, pC, pD int32
	var OS, fA, fB, fC, fD, fE, fF, fG, fH, OT, cs, OU, fI, bX, OV, g9 int32
	var pE, OW, pF, pG, pH, pI, pJ, pK, OX, OY, OZ, O0, pL, ha, ct, cu int32
	var cv, pM, cK, cL, cM, ld, le, lf, lg, aj, ak, al, am, an, ao, ap int32
	var aq, O1, O2, jj, O3, jk, pN, pO, pP, pQ, O4, O5, O6, O7, O8, O9 int32
	var Pa, bY, bZ, b0, Pb, d2, d3, d4, d5, d6, d7, Pc, pR, pS, pT, pU int32
	var pV, pW, fJ, fK, pX, lh, Pd, Pe, Pf, Pg, pY, Ph, Pi, Pj, Pk, Pl int32
	var Pm, Pn, Po, Pp, b1, b2, b3, b4, b5, b6, b7, pZ, jl, Pq, Pr, li int32
	var lj, lk, ll, lm, ln, lo, lp, lq, fL, fM, fN, fO, fP, fQ, p0, p1 int32
	var p2, p3, p4, p5, p6, Ps, lr, ls, lt, lu, p7, p8, p9, qa, Pt, d8 int32
	var d9, jm, jn, jo, Pu, Pv, Pw, Px, qb, v, w, x, y, z, A, B int32
	var lv, lw, lx, ly, lz, lA, lB, lC, Py, Pz, PA, PB, PC, PD, PE, PF int32
	var PG, PH, PI, PJ, hb, hc, hd, he, hf, hg, hh, G, H, I, J, K int32
	var L, N, O, PK, h, i, j, g, k, l, n, o, p, q, PL, PM int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, PN, PO, jp, jq, jr, js, jt int32
	var ju, jv, jw, ea, eb, ec, ed, ee, ef, eg, eh, ei, PP, PQ, jx, jy int32
	var jz, jA, jB, jC, jD, jE, lM, lN, lO, lP, lQ, lR, lS, lT, PR, PS int32
	var jF, jG, jH, jI, jJ, jK, jL, bx, by, bz, bA, bB, bC, bD, PT, PU int32
	var jM, jN, jO, jP, jQ, jR, lU, lV, lW, lX, lY, lZ, PV, PW, jS, jT int32
	var jU, jV, jW, fR, fS, fT, fU, fV, PX, PY, fW, fX, fY, fZ, PZ, P0 int32
	var l1, P1, P2, P3, arW, arX, arY, qc, qd, P4, P5, e, d, f, arZ, P6 int32
	var ar0, ar1, qe, P7, l2, ar2, P8, P9, ar3, ar4, ar5, ar6, dh, ar7, ar8, Qa int32
	var qf, qg int32
	var ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, asj, ask, asl, asm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qk, TB, Ub, Up, VS, V3, We, Wp, WA, X4, Zl, aan, aaD, aaQ, abc, aby
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abO, ab6, acr, acI, acY, adg, adt, adu, adC, ad2, aeE, aeO, afi, afV, afW, agc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agx, agy, agV, ag3, ahV, air, aiU, ajz, ajJ, aka, akk, akL, akV, alK, alV, amd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amq, amG, amO, anb, anr, anI, anV, aob, aoo, aow, aoT, ao6, apm, apu, apR, ap4
	_, _, _, _, _, _, _ = aqk, aqs, aqL, aqY, are, arm, arP
	Qb = m.G0
	b = Qb - 256
	m.G0 = b
	Qc = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[102])))
	if qh == 0 {
		goto g6
	}
	if qh != l0 {
		goto g7
	}
	qf = 0
	qg = b
bv:
	m.G0 = qg + 256
	return qf
g6:
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qi {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qi + 1
g8:
	qj = m.G1
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[102]))) = l0
	jX = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[103]))) = jX
	l3 = 0
	if jX != 0 {
		goto g9
	}
	e = 1
	d = b
	f = l3
a:
	arZ = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[102])))
	if P6 == 0 {
		goto ha
	}
	ar0 = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[103])))
	if f^1|base.B2i32(ar1 == 0) != 0 {
		l2 = P6
		goto hb
	}
	qe = m.G1
	Fn8910(m, qe+15891, e, qe+1306)
	a = m.M
	P7 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[102])))
	if P7 == 0 {
		dh = d
		goto r
	}
	l2 = P7
hb:
	ar2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[102]))) = 0
	P8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P8 {
		dh = d
		goto r
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = P9
	if P9 != 0 {
		dh = d
		goto r
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	dh = d
r:
	ar7 = m.G1
	ar8 = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[102])))
	if ar8 != 0 {
		goto hc
	}
	Qa = -1
hd:
	qf = Qa
	qg = dh
	goto bv
g7:
	Qd = m.G1
	Qe = m.G6
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)))
	m.Env.PyErr_SetString(m, Qf, Qd+100918)
	a = m.M
	qf = -1
	qg = b
	goto bv
g9:
	qk = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < qk {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = qk + 1
he:
	ql = m.G1
	qm = m.Env.PyImport_AddModuleRef(m, ql+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[104]))) = qm
	if qm == 0 {
		e = 1
		d = b
		f = l3
		goto a
	}
	qn = m.G1
	qo = m.Env.PyImport_AddModuleRef(m, qn+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[105]))) = qo
	if qo == 0 {
		e = 1
		d = b
		f = l3
		goto a
	}
	qp = 0
	l4 = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[102])))
	Qh = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[104])))
	Qi = m.Env.PyObject_SetAttrString(m, Qg, l4+79008, Qh)
	a = m.M
	if !(qp <= Qi) {
		e = 1
		d = b
		f = qp
		goto a
	}
	Qj = m.G7
	l5 = *(*int32)(unsafe.Add(a, uint32(Qj)))
	if l5&-65536 == 51314688 {
		goto hf
	}
	qq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(l5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(l5)>>(uint(qq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6 + 15896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6 + 43003
	qr = b + 48
	Qk = m.Env.PyOS_snprintf(m, qr, int32(200), l6+57353, b+qq)
	a = m.M
	qs = 1
	l7 = 0
	Ql = m.Env.PyErr_WarnEx(m, l7, qr, qs)
	a = m.M
	if Ql < l7 {
		e = qs
		d = b
		f = l7
		goto a
	}
hf:
	qt = 0
	Qm = m.G1
	qu = m.Env.PyTuple_New(m, qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[106]))) = qu
	if qu == 0 {
		e = 1
		d = b
		f = qt
		goto a
	}
	qv = 0
	qw = m.G1
	qx = m.Env.PyBytes_FromStringAndSize(m, qw+104795, qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[107]))) = qx
	if qx == 0 {
		e = 1
		d = b
		f = qv
		goto a
	}
	qy = 0
	qz = m.G1
	qA = m.Env.PyUnicode_FromStringAndSize(m, qz+104795, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[108]))) = qA
	if qA == 0 {
		e = 1
		d = b
		f = qy
		goto a
	}
	l8 = 0
	bH = m.Env.PyBytes_FromStringAndSize(m, l8, int32(7605))
	a = m.M
	if bH == l8 {
		e = 1
		d = b
		f = l8
		goto a
	}
	hi = bH + 16
	qB = 0
	qC = qB
	l9 = qB
hg:
	Qn = m.G1
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(Qn+616144+l9))))
	f0 = qC
	jY = Qo | 65280
	ej = l9 + 1
hh:
	if jY&1 == 0 {
		goto hi
	}
	Qp = m.G1
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(Qp+616144+ej))))
	*(*uint8)(unsafe.Add(a, uint32(hi+f0))) = uint8(Qq)
	qD = 1
	j0 = f0 + qD
	j1 = ej + qD
hj:
	if 7605 <= uint32(j0) {
		goto hk
	}
	if jY&512 == 0 {
		qC = j0
		l9 = j1
		goto hg
	}
	f0 = j0
	jY = int32(uint32(jY) >> 1)
	ej = j1
	goto hh
hk:
	if j1 != 4892 {
		goto hl
	}
	me = 0
	mf = me
	j2 = me
	mg = me
hm:
	Qu = m.G1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(Qu+614496+j2))))
	qI = 0
	j3 = m.Env.PyUnicode_DecodeUTF8(m, hi+mf, qH, qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	if j3 == qI {
		j4 = j3
		goto bw
	}
	if uint32(mg) < 75 {
		j4 = j3
		goto bw
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j4 = Qv
bw:
	if j4 != 0 {
		goto hn
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qJ {
		goto bx
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qK
	if qK != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bx:
	e = 1
	d = b
	f = 0
	goto a
hi:
	qE = ej + 2
	Qr = m.G1
	qF = Qr + 616144 + ej
	qG = int32(*(*int8)(unsafe.Add(a, uint32(qF))))
	ma = qG & 255
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(qF+1))))
	if qG <= -1 {
		goto ho
	}
	mb = qE
	jZ = hj
	mc = ma
by:
	md = jZ + 3
	if md == 0 {
		goto hp
	}
	base.MemoryCopy(m, hi+f0, hi+(f0-(mc+jZ))+-3, md)
hp:
	j0 = md + f0
	j1 = mb
	goto hj
ho:
	if !(base.I32_extend8_s(hj) < 0) {
		mb = qE
		jZ = hj & 31
		mc = hj<<2&384 + ma
		goto by
	}
	Qs = m.G1
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(Qs+616144+ej+2))))
	mb = ej + 3
	jZ = Qt
	mc = hj<<7&16256 + ma
	goto by
hl:
	arW = m.G1
	arX = m.G6
	arY = *(*int32)(unsafe.Add(a, uint32(arX)))
	m.Env.PyErr_SetString(m, arY, arW+56996)
	a = m.M
	qc = 1
	qd = 0
	P4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < P4 {
		e = qc
		d = b
		f = qd
		goto a
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = P5
	if P5 != 0 {
		e = qc
		d = b
		f = qd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = qc
	d = b
	f = qd
	goto a
hq:
	mh = qL
	j5 = -160
hr:
	qN = m.G1
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(qN+615984+j5+160))))
	qO = Qx & 511
	qP = m.Env.PyBytes_FromStringAndSize(m, hi+mh, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qN+876260+j5+2040))) = qP
	if qP != 0 {
		goto hs
	}
	mi = 1
	mj = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qQ {
		e = mi
		d = b
		f = mj
		goto a
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qR
	if qR != 0 {
		e = mi
		d = b
		f = mj
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = mi
	d = b
	f = mj
	goto a
hn:
	Qw = m.G1
	*(*int32)(unsafe.Add(a, uint32(Qw+876260+j2+392))) = j4
	qL = mf + qH
	qM = mg + 1
	if qM != 372 {
		mf = qL
		j2 = j2 + 4
		mg = qM
		goto hm
	}
	goto hq
ht:
	qT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qT {
		goto bz
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qU
	if qU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bz:
	mk = 392
hu:
	f1 = 0
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy+876260+mk)))
	QA = m.Env.PyObject_Hash(m, Qz)
	a = m.M
	if QA == -1 {
		goto hv
	}
	qV = mk + 4
	if qV == 2040 {
		goto hw
	}
	mk = qV
	goto hu
hs:
	qS = j5 + 4
	if qS != 0 {
		mh = mh + qO
		j5 = qS
		goto hr
	}
	goto ht
hw:
	f2 = 1
	QB = m.G1
	qW = m.Env.PyLong_FromLong(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[109]))) = qW
	if qW == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QC = m.G1
	qX = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[110]))) = qX
	if qX == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QD = m.G1
	qY = m.Env.PyLong_FromLong(m, int32(2083))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[111]))) = qY
	if qY == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QE = m.G1
	qZ = m.Env.PyLong_FromLong(m, int32(65535))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[112]))) = qZ
	if qZ == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QF = m.G1
	q0 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[113]))) = q0
	if q0 == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QG = m.Env.PyErr_Occurred(m)
	a = m.M
	if QG != 0 {
		goto g
	}
	q1 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if q1 == 0 {
		goto M
	}
	QH = m.G1
	hk = m.Env.PyUnicode_FromStringAndSize(m, QH+86943, int32(9))
	a = m.M
	if hk == 0 {
		goto M
	}
	hl = m.Env.PyObject_GetItem(m, q1, hk)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < q2 {
		goto bA
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = q3
	if q3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bA:
	if hl == 0 {
		goto M
	}
	q4 = m.Env.PyObject_IsTrue(m, hl)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < q5 {
		goto bB
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = q6
	if q6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bB:
	if q4 == -1 {
		goto M
	}
	QI = m.G1
	*(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[114]))) = q4
hx:
	QL = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = QL
	q8 = 1
	hm = m.Env.PyTuple_Pack(m, q8, b)
	a = m.M
	if hm == 0 {
		goto hy
	}
	q9 = m.G1
	ra = Fn8882(m, 0, q9+774440, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[115]))) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < rb {
		rd = ra
		goto hz
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = rc
	if rc != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
hA:
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[115])))
	rd = QN
hz:
	if rd != 0 {
		goto bC
	}
hy:
	QO = m.Env.PyErr_Occurred(m)
	a = m.M
	if QO == 0 {
		goto bC
	}
	e = 1
	d = b
	f = q8
	goto a
hv:
	e = 1
	d = b
	f = f1
	goto a
g:
	P3 = 1
	e = P3
	d = b
	f = P3
	goto a
M:
	q7 = 1
	QJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[114]))) = q7
	QK = m.Env.PyErr_Occurred(m)
	a = m.M
	if QK == 0 {
		goto hx
	}
	e = 1
	d = b
	f = q7
	goto a
bC:
	QP = m.Env.PyErr_Occurred(m)
	a = m.M
	if QP != 0 {
		goto g
	}
	ml = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[115])))
	re = Fn8882(m, QQ, ml+774520, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[116]))) = re
	if re != 0 {
		goto hB
	}
	QR = m.Env.PyErr_Occurred(m)
	a = m.M
	if QR != 0 {
		goto g
	}
hB:
	QS = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[117])))
	if QT == 0 {
		goto hC
	}
	mm = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[102])))
	QV = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[118])))
	QW = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[119])))
	QX = m.Env.PyObject_SetAttr(m, QU, QV, QW)
	a = m.M
	if QX < 0 {
		goto g
	}
hC:
	mn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if mn == 0 {
		goto g
	}
	QY = m.G1
	QZ = m.Env.PyDict_GetItemString(m, mn, QY+15896)
	a = m.M
	if QZ != 0 {
		goto hD
	}
	rf = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[102])))
	Q1 = m.Env.PyDict_SetItemString(m, mn, rf+15896, Q0)
	a = m.M
	if Q1 < 0 {
		goto g
	}
hD:
	Q2 = Fn8883(m)
	a = m.M
	if Q2 < 0 {
		goto g
	}
	Q3 = Fn8884(m)
	a = m.M
	if Q3 < 0 {
		goto g
	}
	Q4 = Fn8885(m)
	a = m.M
	if Q4 < 0 {
		goto g
	}
	Q5 = Fn8886(m)
	a = m.M
	if Q5 < 0 {
		goto g
	}
	Q6 = Fn8887(m)
	a = m.M
	if Q6 < 0 {
		goto g
	}
	Q7 = Fn8888(m)
	a = m.M
	if Q7 < 0 {
		goto g
	}
	Q8 = Fn8889(m)
	a = m.M
	if Q8 < 0 {
		goto g
	}
	Q9 = Fn8890(m)
	a = m.M
	if Q9 < 0 {
		goto g
	}
	Ra = Fn8891(m)
	a = m.M
	if Ra < 0 {
		goto g
	}
	Rb = Fn8892(m)
	a = m.M
	if Rb < 0 {
		goto g
	}
	Rc = Fn8893(m)
	a = m.M
	if Rc < 0 {
		goto g
	}
	Rd = Fn8894(m)
	a = m.M
	if Rd < 0 {
		goto g
	}
	j6 = 0
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[120])))
	f3 = Fn8895(m, Rf, j6, j6)
	a = m.M
	if f3 == j6 {
		goto g
	}
	rg = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[103])))
	Rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[120])))
	Ri = m.Env.PyDict_SetItem(m, Rg, Rh, f3)
	a = m.M
	if 0 <= Ri {
		goto hE
	}
	jm = 1
	jn = f3
	jo = j6
N:
	Pu = jm
	Pv = jn
	Pw = jo
	Px = 0
hF:
	qb = 0
	v = Pu
	w = Pv
	x = Pw
	y = qb
	z = qb
	A = Px
	B = qb
c:
	lv = v
	lw = w
	lx = 0
	ly = x
	lz = y
	lA = z
	lB = A
	lC = B
Z:
	Py = 0
	h = lv
	i = Py
	j = Py
	g = lw
	k = lx
	l = ly
	n = lz
	o = lA
	p = lB
	q = lC
b:
	PL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < PL {
		goto bD
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = PM
	if PM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	if i == 0 {
		jp = h
		jq = j
		jr = k
		js = l
		jt = n
		ju = o
		jv = p
		jw = q
		goto aa
	}
	lD = h
	lE = i
	lF = j
	lG = k
	lH = l
	lI = n
	lJ = o
	lK = p
	lL = q
hG:
	PN = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < PN {
		jp = lD
		jq = lF
		jr = lG
		js = lH
		jt = lI
		ju = lJ
		jv = lK
		jw = lL
		goto aa
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = PO
	if PO != 0 {
		jp = lD
		jq = lF
		jr = lG
		js = lH
		jt = lI
		ju = lJ
		jv = lK
		jw = lL
		goto aa
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	jp = lD
	jq = lF
	jr = lG
	js = lH
	jt = lI
	ju = lJ
	jv = lK
	jw = lL
aa:
	if jq == 0 {
		jx = jp
		jy = b
		jz = jr
		jA = js
		jB = jt
		jC = ju
		jD = jv
		jE = jw
		goto ab
	}
	ea = jp
	eb = b
	ec = jq
	ed = jr
	ee = js
	ef = jt
	eg = ju
	eh = jv
	ei = jw
H:
	PP = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < PP {
		jx = ea
		jy = eb
		jz = ed
		jA = ee
		jB = ef
		jC = eg
		jD = eh
		jE = ei
		goto ab
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = PQ
	if PQ != 0 {
		jx = ea
		jy = eb
		jz = ed
		jA = ee
		jB = ef
		jC = eg
		jD = eh
		jE = ei
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	jx = ea
	jy = eb
	jz = ed
	jA = ee
	jB = ef
	jC = eg
	jD = eh
	jE = ei
ab:
	if jz == 0 {
		jF = jx
		jG = jy
		jH = jA
		jI = jB
		jJ = jC
		jK = jD
		jL = jE
		goto ac
	}
	lM = jx
	lN = jy
	lO = jz
	lP = jA
	lQ = jB
	lR = jC
	lS = jD
	lT = jE
hH:
	PR = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < PR {
		jF = lM
		jG = lN
		jH = lP
		jI = lQ
		jJ = lR
		jK = lS
		jL = lT
		goto ac
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = PS
	if PS != 0 {
		jF = lM
		jG = lN
		jH = lP
		jI = lQ
		jJ = lR
		jK = lS
		jL = lT
		goto ac
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	jF = lM
	jG = lN
	jH = lP
	jI = lQ
	jJ = lR
	jK = lS
	jL = lT
ac:
	if jI == 0 {
		jM = jF
		jN = jG
		jO = jH
		jP = jJ
		jQ = jK
		jR = jL
		goto ad
	}
	bx = jF
	by = jG
	bz = jH
	bA = jI
	bB = jJ
	bC = jK
	bD = jL
j:
	PT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < PT {
		jM = bx
		jN = by
		jO = bz
		jP = bB
		jQ = bC
		jR = bD
		goto ad
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = PU
	if PU != 0 {
		jM = bx
		jN = by
		jO = bz
		jP = bB
		jQ = bC
		jR = bD
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	jM = bx
	jN = by
	jO = bz
	jP = bB
	jQ = bC
	jR = bD
ad:
	if jR == 0 {
		jS = jM
		jT = jN
		jU = jO
		jV = jP
		jW = jQ
		goto ae
	}
	lU = jM
	lV = jN
	lW = jO
	lX = jP
	lY = jQ
	lZ = jR
hI:
	PV = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < PV {
		jS = lU
		jT = lV
		jU = lW
		jV = lX
		jW = lY
		goto ae
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = PW
	if PW != 0 {
		jS = lU
		jT = lV
		jU = lW
		jV = lX
		jW = lY
		goto ae
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
	jS = lU
	jT = lV
	jU = lW
	jV = lX
	jW = lY
ae:
	if jV == 0 {
		fW = jS
		fX = jT
		fY = jU
		fZ = jW
		goto af
	}
	fR = jS
	fS = jT
	fT = jU
	fU = jV
	fV = jW
O:
	PX = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < PX {
		fW = fR
		fX = fS
		fY = fT
		fZ = fV
		goto af
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = PY
	if PY != 0 {
		fW = fR
		fX = fS
		fY = fT
		fZ = fV
		goto af
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	fW = fR
	fX = fS
	fY = fT
	fZ = fV
af:
	if fZ == 0 {
		goto ag
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < PZ {
		goto ag
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = P0
	if P0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
ag:
	l1 = 1
	if fY == 0 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < P1 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = P2
	if P2 != 0 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	e = fW
	d = fX
	f = l1
	goto a
d:
	PK = 0
	h = G
	i = H
	j = PK
	g = I
	k = PK
	l = J
	n = K
	o = L
	p = N
	q = O
	goto b
D:
	G = hb
	H = hc
	I = hd
	J = he
	K = 0
	L = hf
	N = hg
	O = hh
	goto d
bE:
	hb = PE
	hc = PF
	hd = PG
	he = PH
	hf = PI
	hg = PJ
	hh = 0
	goto D
bF:
	PD = 0
	PE = Pz
	PF = PA
	PG = PB
	PH = PC
	PI = PD
	PJ = PD
	goto bE
hE:
	rh = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rh {
		goto bG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = ri
	if ri != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bG:
	hn = m.G1
	ar9 = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar9
	asa = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = asa
	asb = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = asb
	asc = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = asc
	rj = 1
	Rj = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[125])))
	f4 = Fn8895(m, Rj, b+48, 8)
	a = m.M
	if f4 == 0 {
		e = 2
		d = b
		f = rj
		goto a
	}
	j7 = m.G1
	asd = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asd
	ase = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ase
	asf = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = asf
	asg = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = asg
	mo = 0
hJ:
	rk = *(*int32)(unsafe.Add(a, uint32(b+48+mo)))
	f5 = Fn8896(m, f4, rk)
	a = m.M
	if f5 == 0 {
		goto bH
	}
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[103])))
	Rm = m.Env.PyDict_SetItem(m, Rl, rk, f5)
	a = m.M
	if Rm < 0 {
		goto bH
	}
	rl = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < rl {
		goto bI
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = rm
	if rm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bI:
	rn = mo + 4
	if rn != 32 {
		mo = rn
		goto hJ
	}
	ro = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ro {
		goto bJ
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = rp
	if rp != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bJ:
	bI = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rn
	Ro = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ro
	ash = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ash
	Rp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Rp
	Rq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Rq
	Rr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rr
	Rs = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Rs
	Rt = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Rt
	Ru = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ru
	asi = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = asi
	Rv = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rv
	Rw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Rw
	Rx = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Rx
	Ry = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	f6 = Fn8895(m, Ry, b+48, 15)
	a = m.M
	if f6 == 0 {
		e = 12
		d = b
		f = rj
		goto a
	}
	bL = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rz
	RA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RA
	asj = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = asj
	RB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RB
	RC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RC
	RD = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RD
	RE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = RE
	RF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RF
	RG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = RG
	ask = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ask
	RH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = RH
	RI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = RI
	RJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = RJ
	mp = 0
hK:
	rq = *(*int32)(unsafe.Add(a, uint32(b+48+mp)))
	f7 = Fn8896(m, f6, rq)
	a = m.M
	if f7 == 0 {
		goto bK
	}
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[103])))
	RM = m.Env.PyDict_SetItem(m, RL, rq, f7)
	a = m.M
	if RM < 0 {
		goto bK
	}
	rr = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rr {
		goto bL
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rs
	if rs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bL:
	rt = mp + 4
	if rt != 60 {
		mp = rt
		goto hK
	}
	ru = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ru {
		goto bM
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = rv
	if rv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bM:
	rw = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RN
	ah = 1
	RO = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[141])))
	ek = Fn8895(m, RO, b+48, ah)
	a = m.M
	if ek != 0 {
		goto hL
	}
	e = 30
	d = b
	f = ah
	goto a
bH:
	Pz = 2
	PA = f5
	PB = f4
	PC = 0
	goto bF
s:
	jm = d8
	jn = d9
	jo = 0
	goto N
ah:
	Pt = 0
	PE = p7
	PF = p8
	PG = p9
	PH = Pt
	PI = qa
	PJ = Pt
	goto bE
bN:
	r3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < r3 {
		goto bO
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = r4
	if r4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bO:
	if r2 == 0 {
		goto hM
	}
	ka = 0
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[142])))
	gg = Fn8895(m, Si, ka, ka)
	a = m.M
	if gg != 0 {
		goto hN
	}
	e = 35
	d = b
	f = ah
	goto a
bK:
	Pz = 12
	PA = f7
	PB = f6
	PC = 0
	goto bF
hL:
	rx = 30
	RP = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[140])))
	f8 = Fn8896(m, ek, ry)
	a = m.M
	if f8 == 0 {
		d8 = rx
		d9 = ek
		goto s
	}
	rz = 0
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[103])))
	RS = m.Env.PyDict_SetItem(m, RR, ry, f8)
	a = m.M
	if !(rz <= RS) {
		f9 = 0
		h = rx
		i = f8
		j = f9
		g = ek
		k = f9
		l = f9
		n = rz
		o = f9
		p = f9
		q = f9
		goto b
	}
	rA = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < rA {
		goto bP
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = rB
	if rB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bP:
	rC = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rC {
		goto bQ
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = rD
	if rD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bQ:
	mq = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RT
	RU = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RU
	RV = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[145])))
	cw = Fn8895(m, RV, b+48, 2)
	a = m.M
	if cw == 0 {
		e = 31
		d = b
		f = ah
		goto a
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[144])))
	j8 = 31
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[143])))
	ga = Fn8896(m, cw, rG)
	a = m.M
	if ga == 0 {
		d8 = j8
		d9 = cw
		goto s
	}
	rH = 0
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[103])))
	RY = m.Env.PyDict_SetItem(m, RX, rG, ga)
	a = m.M
	if RY < rH {
		p7 = j8
		p8 = ga
		p9 = cw
		qa = rH
		goto ah
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rI {
		goto bR
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rJ
	if rJ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bR:
	gb = Fn8896(m, cw, rF)
	a = m.M
	if gb == 0 {
		d8 = j8
		d9 = cw
		goto s
	}
	rK = 0
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[103])))
	R1 = m.Env.PyDict_SetItem(m, R0, rF, gb)
	a = m.M
	if !(rK <= R1) {
		gc = 0
		h = j8
		i = gb
		j = gc
		g = cw
		k = gc
		l = gc
		n = rK
		o = gc
		p = gc
		q = gc
		goto b
	}
	rL = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < rL {
		goto bS
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = rM
	if rM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bS:
	rN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rN {
		goto bT
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rO
	if rO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bT:
	mr = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R2
	R3 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R3
	R4 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[148])))
	cx = Fn8895(m, R4, b+48, 2)
	a = m.M
	if cx == 0 {
		e = 32
		d = b
		f = ah
		goto a
	}
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[147])))
	j9 = 32
	rR = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[146])))
	gd = Fn8896(m, cx, rR)
	a = m.M
	if gd == 0 {
		d8 = j9
		d9 = cx
		goto s
	}
	rS = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[103])))
	R7 = m.Env.PyDict_SetItem(m, R6, rR, gd)
	a = m.M
	if R7 < rS {
		p7 = j9
		p8 = gd
		p9 = cx
		qa = rS
		goto ah
	}
	rT = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rT {
		goto bU
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rU
	if rU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bU:
	ge = Fn8896(m, cx, rQ)
	a = m.M
	if ge == 0 {
		d8 = j9
		d9 = cx
		goto s
	}
	rV = 0
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[103])))
	Sa = m.Env.PyDict_SetItem(m, R9, rQ, ge)
	a = m.M
	if !(rV <= Sa) {
		gf = 0
		h = j9
		i = ge
		j = gf
		g = cx
		k = gf
		l = gf
		n = rV
		o = gf
		p = gf
		q = gf
		goto b
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < rW {
		goto bV
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = rX
	if rX != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bV:
	rY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rY {
		goto bW
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = rZ
	if rZ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bW:
	Sb = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[126])))
	cy = Fn8897(m, Sc)
	a = m.M
	if cy == 0 {
		e = 34
		d = b
		f = ah
		goto a
	}
	Sd = m.G12
	if cy == Sd {
		goto bX
	}
	Se = m.G11
	if cy == Se {
		goto bX
	}
	Sf = m.G5
	if cy != Sf {
		goto hO
	}
bX:
	Sg = m.G12
	r2 = base.B2i32(cy == Sg)
	goto bN
hO:
	r0 = 0
	r1 = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	if r0 <= r1 {
		r2 = r1
		goto bN
	}
	jm = 34
	jn = cy
	jo = r0
	goto N
P:
	lu = 0
	v = lr
	w = ls
	x = lu
	y = lu
	z = lt
	A = lu
	B = lu
	goto c
ai:
	Ps = 0
	lD = p0
	lE = p1
	lF = p2
	lG = p3
	lH = Ps
	lI = p4
	lJ = p5
	lK = Ps
	lL = p6
	goto hG
v:
	p0 = fL
	p1 = fM
	p2 = fN
	p3 = fO
	p4 = fP
	p5 = 0
	p6 = fQ
	goto ai
Q:
	fL = lm
	fM = ln
	fN = lo
	fO = lp
	fP = lq
	fQ = 0
	goto v
R:
	lm = li
	ln = lj
	lo = lk
	lp = ll
	lq = 0
	goto Q
bY:
	li = Pq
	lj = Pr
	lk = 0
	ll = mt
	goto R
bZ:
	jl = 0
	h = aS
	i = ar
	j = aO
	g = ai
	k = jl
	l = jl
	n = jl
	o = mu
	p = jl
	q = jl
	goto b
k:
	pZ = 0
	h = b1
	i = b2
	j = b3
	g = b4
	k = b5
	l = pZ
	n = b6
	o = b7
	p = pZ
	q = pZ
	goto b
b0:
	Pp = 0
	h = Ph
	i = Pi
	j = Pp
	g = Pj
	k = Pk
	l = Pl
	n = Pm
	o = Pn
	p = Po
	q = Pp
	goto b
b1:
	pY = 0
	Ph = aS
	Pi = ar
	Pj = ai
	Pk = aC
	Pl = pY
	Pm = aw
	Pn = pY
	Po = pY
	goto b0
b2:
	h = ke
	i = aT
	j = 0
	g = b8
	k = bM
	l = Pd
	n = Pe
	o = tF
	p = Pf
	q = Pg
	goto b
b3:
	lh = 0
	Pd = lh
	Pe = lh
	Pf = lh
	Pg = lh
	goto b2
w:
	pX = 0
	h = ke
	i = fJ
	j = b9
	g = b8
	k = bM
	l = pX
	n = cz
	o = fK
	p = pX
	q = pX
	goto b
aj:
	pW = 0
	G = pR
	H = pS
	I = pT
	J = pW
	K = pU
	L = pV
	N = pW
	O = pW
	goto d
t:
	Pc = 0
	G = d2
	H = d3
	I = d4
	J = Pc
	K = d5
	L = d6
	N = Pc
	O = d7
	goto d
l:
	Pb = 0
	lU = bY
	lV = b
	lW = Pb
	lX = bZ
	lY = Pb
	lZ = b0
	goto hI
b4:
	bY = 113
	bZ = 0
	b0 = dl
	goto l
b5:
	Pa = 0
	ea = O4
	eb = b
	ec = O5
	ed = Pa
	ee = O6
	ef = Pa
	eg = O7
	eh = O8
	ei = O9
	goto H
ak:
	pQ = 0
	O4 = pN
	O5 = pO
	O6 = pP
	O7 = pQ
	O8 = pQ
	O9 = pQ
	goto b5
b6:
	jk = 0
	ea = 123
	eb = b
	ec = dn
	ed = jk
	ee = jk
	ef = O3
	eg = jk
	eh = jk
	ei = jk
	goto H
b7:
	bY = 141
	bZ = 0
	b0 = dp
	goto l
b8:
	jj = 0
	ea = 152
	eb = b
	ec = dr
	ed = jj
	ee = jj
	ef = O2
	eg = jj
	eh = jj
	ei = jj
	goto H
b9:
	bY = 161
	bZ = 0
	b0 = dt
	goto l
f:
	O1 = 0
	h = aj
	i = O1
	j = ak
	g = al
	k = O1
	l = am
	n = an
	o = ao
	p = ap
	q = aq
	goto b
I:
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[136])))
	a8 = Fn8897(m, Uu)
	a = m.M
	if a8 != 0 {
		goto hP
	}
	e = 70
	d = b
	f = ah
	goto a
ca:
	m.Env.X_Py_Dealloc(m, uC)
	a = m.M
	goto I
hM:
	uh = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[103])))
	Ug = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[142])))
	Uh = m.G5
	Ui = m.Env.PyDict_SetItem(m, Uf, Ug, Uh)
	a = m.M
	if 0 <= Ui {
		goto hQ
	}
	e = 64
	d = b
	f = ah
	goto a
hN:
	r5 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[103])))
	Sk = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[142])))
	Sl = m.Env.PyDict_SetItem(m, Sj, Sk, gg)
	a = m.M
	if !(0 <= Sl) {
		jm = 35
		jn = gg
		jo = ka
		goto N
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < r6 {
		goto cb
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = r7
	if r7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cb:
	r8 = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sm
	Sn = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[150])))
	el = Fn8895(m, Sn, b+48, 1)
	a = m.M
	if el == 0 {
		e = 36
		d = b
		f = 1
		goto a
	}
	r9 = 36
	So = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[149])))
	gh = Fn8896(m, el, sa)
	a = m.M
	if gh == 0 {
		jm = r9
		jn = el
		jo = ka
		goto N
	}
	sb = 0
	Sp = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[103])))
	Sr = m.Env.PyDict_SetItem(m, Sq, sa, gh)
	a = m.M
	if !(sb <= Sr) {
		gi = 0
		h = r9
		i = gh
		j = gi
		g = el
		k = gi
		l = gi
		n = sb
		o = gi
		p = gi
		q = gi
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < sc {
		goto cc
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = sd
	if sd != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cc:
	se = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < se {
		goto cd
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sf
	if sf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cd:
	sg = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ss
	St = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[152])))
	em = Fn8895(m, St, b+48, 1)
	a = m.M
	if em == 0 {
		e = 38
		d = b
		f = 1
		goto a
	}
	sh = 38
	Su = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[151])))
	gj = Fn8896(m, em, si)
	a = m.M
	if gj == 0 {
		d8 = sh
		d9 = em
		goto s
	}
	sj = 0
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[103])))
	Sx = m.Env.PyDict_SetItem(m, Sw, si, gj)
	a = m.M
	if !(sj <= Sx) {
		gk = 0
		h = sh
		i = gj
		j = gk
		g = em
		k = gk
		l = gk
		n = sj
		o = gk
		p = gk
		q = gk
		goto b
	}
	sk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < sk {
		goto ce
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = sl
	if sl != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ce:
	sm = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sm {
		goto cf
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sn
	if sn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cf:
	so = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sy
	Sz = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[154])))
	en = Fn8895(m, Sz, b+48, 1)
	a = m.M
	if en == 0 {
		e = 39
		d = b
		f = 1
		goto a
	}
	sp = 39
	SA = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[153])))
	gl = Fn8896(m, en, sq)
	a = m.M
	if gl == 0 {
		d8 = sp
		d9 = en
		goto s
	}
	sr = 0
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[103])))
	SD = m.Env.PyDict_SetItem(m, SC, sq, gl)
	a = m.M
	if !(sr <= SD) {
		gm = 0
		h = sp
		i = gl
		j = gm
		g = en
		k = gm
		l = gm
		n = sr
		o = gm
		p = gm
		q = gm
		goto b
	}
	ss = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < ss {
		goto cg
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = st
	if st != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
cg:
	su = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < su {
		goto ch
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sv
	if sv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
ch:
	sw = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SE
	SF = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[156])))
	eo = Fn8895(m, SF, b+48, 1)
	a = m.M
	if eo == 0 {
		e = 40
		d = b
		f = 1
		goto a
	}
	sx = 40
	SG = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[155])))
	gn = Fn8896(m, eo, sy)
	a = m.M
	if gn == 0 {
		d8 = sx
		d9 = eo
		goto s
	}
	sz = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[103])))
	SJ = m.Env.PyDict_SetItem(m, SI, sy, gn)
	a = m.M
	if !(sz <= SJ) {
		gp = 0
		h = sx
		i = gn
		j = gp
		g = eo
		k = gp
		l = gp
		n = sz
		o = gp
		p = gp
		q = gp
		goto b
	}
	sA = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sA {
		goto ci
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sB
	if sB != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ci:
	sC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sC {
		goto cj
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sD
	if sD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cj:
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[129])))
	di = Fn8897(m, SL)
	a = m.M
	if di == 0 {
		e = 42
		d = b
		f = 1
		goto a
	}
	kb = 0
	ms = 42
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[155])))
	gq = Fn8897(m, SN)
	a = m.M
	if gq == kb {
		lr = ms
		ls = di
		lt = kb
		goto P
	}
	sE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gq
	gr = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if gr == 0 {
		p7 = ms
		p8 = gq
		p9 = di
		qa = kb
		goto ah
	}
	sF = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < sF {
		goto ck
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = sG
	if sG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
ck:
	gs = Fn8898(m, di, gr)
	a = m.M
	if gs == 0 {
		gt = 0
		h = ms
		i = gt
		j = gr
		g = di
		k = gt
		l = gt
		n = gt
		o = kb
		p = gt
		q = gt
		goto b
	}
	sH = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < sH {
		goto cl
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = sI
	if sI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cl:
	sJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sJ {
		goto cm
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = sK
	if sK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cm:
	mt = 0
	sL = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[103])))
	SP = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[157])))
	SQ = m.Env.PyDict_SetItem(m, SO, SP, gs)
	a = m.M
	if !(mt <= SQ) {
		Pq = 42
		Pr = gs
		goto bY
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sM {
		goto cn
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sN
	if sN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cn:
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[149])))
	gu = Fn8897(m, SS)
	a = m.M
	if gu == 0 {
		e = 44
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	sO = 44
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aO == 0 {
		Pq = sO
		Pr = gu
		goto bY
	}
	sP = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sP {
		goto co
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sQ
	if sQ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
co:
	sR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sR {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = sR + 1
hR:
	ai = Fn8899(m, aO)
	a = m.M
	if ai == 0 {
		li = sO
		lj = aO
		lk = aO
		ll = mt
		goto R
	}
	sS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sS {
		goto cp
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sT
	if sT != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cp:
	aS = 44
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ho = 0
		aj = aS
		ak = aO
		al = ai
		am = ho
		an = ho
		ao = ho
		ap = ho
		aq = ho
		goto f
	}
	mu = 0
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[158])))
	SV = m.G11
	SW = m.Env.PyDict_SetItem(m, ar, SU, SV)
	a = m.M
	if SW < mu {
		goto bZ
	}
	aC = Fn8900(m, ai, ar)
	a = m.M
	if aC == 0 {
		goto bZ
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[159])))
	SX = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[160])))
	aw = Fn8901(m, aC, ai, sV, sV, ar, SX)
	a = m.M
	if aw == 0 {
		kc = 0
		h = aS
		i = ar
		j = aO
		g = ai
		k = aC
		l = kc
		n = kc
		o = mu
		p = kc
		q = kc
		goto b
	}
	if ai == aO {
		goto hS
	}
	sW = 0
	SY = m.G1
	SZ = m.Env.PyDict_SetItemString(m, aw, SY+79956, aO)
	a = m.M
	if SZ < sW {
		b1 = aS
		b2 = ar
		b3 = aO
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = sW
		goto k
	}
hS:
	sX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sX {
		goto cq
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sY
	if sY != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cq:
	V = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if V == 0 {
		goto b1
	}
	sZ = 0
	s0 = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[161])))
	S1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[162])))
	S2 = m.Env.PyDict_SetItem(m, V, S0, S1)
	a = m.M
	if S2 < sZ {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = sZ
		goto k
	}
	s1 = 0
	s2 = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[163])))
	S4 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[164])))
	S5 = m.Env.PyDict_SetItem(m, V, S3, S4)
	a = m.M
	if S5 < s1 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s1
		goto k
	}
	s3 = 0
	s4 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[165])))
	S7 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[164])))
	S8 = m.Env.PyDict_SetItem(m, V, S6, S7)
	a = m.M
	if S8 < s3 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s3
		goto k
	}
	s5 = 0
	s6 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[166])))
	Ta = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[164])))
	Tb = m.Env.PyDict_SetItem(m, V, S9, Ta)
	a = m.M
	if Tb < s5 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s5
		goto k
	}
	s7 = 0
	s8 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[167])))
	Td = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[164])))
	Te = m.Env.PyDict_SetItem(m, V, Tc, Td)
	a = m.M
	if Te < s7 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s7
		goto k
	}
	s9 = 0
	ta = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[168])))
	Tg = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[164])))
	Th = m.Env.PyDict_SetItem(m, V, Tf, Tg)
	a = m.M
	if Th < s9 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s9
		goto k
	}
	tb = 0
	tc = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[169])))
	Tj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[164])))
	Tk = m.Env.PyDict_SetItem(m, V, Ti, Tj)
	a = m.M
	if Tk < tb {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tb
		goto k
	}
	td = 0
	te = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[170])))
	Tm = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[164])))
	Tn = m.Env.PyDict_SetItem(m, V, Tl, Tm)
	a = m.M
	if Tn < td {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = td
		goto k
	}
	tf = 0
	tg = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[171])))
	Tp = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[164])))
	Tq = m.Env.PyDict_SetItem(m, V, To, Tp)
	a = m.M
	if Tq < tf {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tf
		goto k
	}
	th = 0
	ti = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[172])))
	Ts = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[164])))
	Tt = m.Env.PyDict_SetItem(m, V, Tr, Ts)
	a = m.M
	if Tt < th {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = th
		goto k
	}
	Tu = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Tv = m.G10
	Tw = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[173])))
	if Tu != Tv {
		goto hT
	}
	Tx = m.Env.PyDict_SetItem(m, aw, tj, V)
	a = m.M
	tk = Tx
hU:
	tl = 0
	if tk < tl {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tl
		goto k
	}
	tm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < tm {
		goto cr
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = tn
	if tn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cr:
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[159])))
	ep = Fn8902(m, aC, TA, ai, aw, ar)
	a = m.M
	if ep == 0 {
		goto b1
	}
	TB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ep)
	a = m.M
	to = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[103])))
	TD = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[159])))
	TE = m.Env.PyDict_SetItem(m, TC, TD, ep)
	a = m.M
	if 0 <= TE {
		goto hV
	}
	kd = 0
	h = aS
	i = ar
	j = ep
	g = ai
	k = aC
	l = kd
	n = aw
	o = kd
	p = kd
	q = kd
	goto b
hT:
	Ty = m.Env.PyObject_SetItem(m, aw, tj, V)
	a = m.M
	tk = Ty
	goto hU
hV:
	tp = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tp {
		goto cs
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tq
	if tq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cs:
	tr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tr {
		goto ct
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ts
	if ts != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ct:
	tt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tt {
		goto cu
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = tu
	if tu != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cu:
	tv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tv {
		goto cv
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tw
	if tw != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cv:
	tx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tx {
		goto cw
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ty
	if ty != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cw:
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[149])))
	gv = Fn8897(m, TG)
	a = m.M
	if gv == 0 {
		e = 56
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gv
	mv = 0
	tz = 56
	aT = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aT == mv {
		lr = tz
		ls = gv
		lt = mv
		goto P
	}
	tA = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tA {
		goto cx
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = tB
	if tB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cx:
	tC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tC {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = tC + 1
hW:
	bM = Fn8899(m, aT)
	a = m.M
	if bM == 0 {
		gw = 0
		h = tz
		i = aT
		j = gw
		g = aT
		k = gw
		l = gw
		n = gw
		o = mv
		p = gw
		q = gw
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tD {
		goto cy
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = tE
	if tE != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cy:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		li = 56
		lj = aT
		lk = 0
		ll = bM
		goto R
	}
	tF = 0
	ke = 56
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[158])))
	TJ = m.G11
	TK = m.Env.PyDict_SetItem(m, b8, TI, TJ)
	a = m.M
	if TK < tF {
		goto b3
	}
	cz = Fn8900(m, bM, b8)
	a = m.M
	if cz == 0 {
		goto b3
	}
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[174])))
	TL = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[160])))
	b9 = Fn8901(m, cz, bM, tH, tH, b8, TL)
	a = m.M
	if b9 == 0 {
		mw = 0
		Pd = mw
		Pe = cz
		Pf = mw
		Pg = mw
		goto b2
	}
	if bM == aT {
		goto hX
	}
	tI = 0
	TM = m.G1
	TN = m.Env.PyDict_SetItemString(m, b9, TM+79956, aT)
	a = m.M
	if TN < tI {
		fJ = aT
		fK = tI
		goto w
	}
hX:
	tJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tJ {
		goto cz
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = tK
	if tK != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cz:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU != 0 {
		goto hY
	}
	mx = 0
	t2 = mx
	t3 = mx
	t4 = mx
hZ:
	t5 = 0
	h = ke
	i = t5
	j = b9
	g = b8
	k = bM
	l = t2
	n = cz
	o = t3
	p = t4
	q = t5
	goto b
h0:
	Ub = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	t6 = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[103])))
	Ud = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[174])))
	Ue = m.Env.PyDict_SetItem(m, Uc, Ud, eq)
	a = m.M
	if 0 <= Ue {
		goto h1
	}
	kf = 0
	h = ke
	i = eq
	j = b9
	g = b8
	k = bM
	l = kf
	n = cz
	o = kf
	p = kf
	q = kf
	goto b
hY:
	tL = 0
	tM = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[175])))
	TP = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[162])))
	TQ = m.Env.PyDict_SetItem(m, aU, TO, TP)
	a = m.M
	if TQ < tL {
		fJ = aU
		fK = tL
		goto w
	}
	tN = 0
	tO = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[176])))
	TS = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[164])))
	TT = m.Env.PyDict_SetItem(m, aU, TR, TS)
	a = m.M
	if TT < tN {
		fJ = aU
		fK = tN
		goto w
	}
	tP = 0
	tQ = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[177])))
	TV = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[164])))
	TW = m.Env.PyDict_SetItem(m, aU, TU, TV)
	a = m.M
	if TW < tP {
		fJ = aU
		fK = tP
		goto w
	}
	tR = 0
	tS = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[169])))
	TY = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[164])))
	TZ = m.Env.PyDict_SetItem(m, aU, TX, TY)
	a = m.M
	if TZ < tR {
		fJ = aU
		fK = tR
		goto w
	}
	tT = 0
	tU = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[178])))
	T2 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[179])))
	T3 = m.Env.PyDict_SetItem(m, aU, T1, T2)
	a = m.M
	if T3 < tT {
		fJ = aU
		fK = tT
		goto w
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	T5 = m.G10
	T6 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[173])))
	if T4 != T5 {
		goto h2
	}
	T7 = m.Env.PyDict_SetItem(m, b9, tV, aU)
	a = m.M
	tW = T7
h3:
	tX = 0
	if tW < tX {
		fJ = aU
		fK = tX
		goto w
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < tY {
		goto cA
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = tZ
	if tZ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cA:
	T9 = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ua
	t0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t0
	eq = m.Env.PyObject_VectorcallDict(m, cz, b+48|4, int32(-2147483645), b8)
	a = m.M
	if eq != 0 {
		goto h0
	}
	t1 = 0
	t2 = t1
	t3 = t0
	t4 = t1
	goto hZ
h2:
	T8 = m.Env.PyObject_SetItem(m, b9, tV, aU)
	a = m.M
	tW = T8
	goto h3
h1:
	t7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < t7 {
		goto cB
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = t8
	if t8 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cB:
	t9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < t9 {
		goto cC
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ua
	if ua != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cC:
	ub = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ub {
		goto cD
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uc
	if uc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cD:
	ud = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ud {
		goto cE
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ue
	if ue != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cE:
	uf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < uf {
		goto I
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ug
	if ug == 0 {
		uC = bM
		goto ca
	}
	goto I
hQ:
	Uj = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uj
	aV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aV == 0 {
		e = 66
		d = b
		f = 1
		goto a
	}
	ui = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ui {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ui + 1
h4:
	bN = Fn8899(m, aV)
	a = m.M
	if bN == 0 {
		er = 0
		h = 66
		i = er
		j = er
		g = aV
		k = aV
		l = er
		n = er
		o = er
		p = er
		q = er
		goto b
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uj {
		goto cF
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uk
	if uk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cF:
	ul = 0
	cA = Fn8903(m, ul, bN)
	a = m.M
	if cA == 0 {
		my = 0
		lM = 66
		lN = b
		lO = aV
		lP = my
		lQ = bN
		lR = my
		lS = my
		lT = ul
		goto hH
	}
	um = 0
	kg = 66
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[159])))
	Uk = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[160])))
	cN = Fn8901(m, cA, bN, uo, uo, um, Uk)
	a = m.M
	if cN == 0 {
		mz = 0
		lv = kg
		lw = cA
		lx = aV
		ly = mz
		lz = bN
		lA = um
		lB = mz
		lC = mz
		goto Z
	}
	if bN == aV {
		goto h5
	}
	up = 0
	Ul = m.G1
	Um = m.Env.PyDict_SetItemString(m, cN, Ul+79956, aV)
	a = m.M
	if !(up <= Um) {
		kh = 0
		h = kg
		i = kh
		j = cN
		g = cA
		k = aV
		l = kh
		n = bN
		o = up
		p = kh
		q = kh
		goto b
	}
h5:
	uq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uq {
		goto cG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ur
	if ur != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cG:
	us = 0
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[159])))
	es = Fn8902(m, cA, Uo, bN, cN, us)
	a = m.M
	if es == 0 {
		mA = 0
		aj = kg
		ak = cN
		al = cA
		am = mA
		an = bN
		ao = us
		ap = mA
		aq = mA
		goto f
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	ut = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[103])))
	Ur = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[159])))
	Us = m.Env.PyDict_SetItem(m, Uq, Ur, es)
	a = m.M
	if !(0 <= Us) {
		hp = 0
		h = kg
		i = hp
		j = cN
		g = cA
		k = es
		l = hp
		n = bN
		o = hp
		p = hp
		q = hp
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uu {
		goto cH
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uv
	if uv != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cH:
	uw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uw {
		goto cI
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ux
	if ux != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cI:
	uy = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uy {
		goto cJ
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = uz
	if uz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cJ:
	uA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uA {
		goto I
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uB
	if uB != 0 {
		goto I
	}
	uC = bN
	goto ca
hP:
	Uv = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[135])))
	bO = Fn8897(m, Uw)
	a = m.M
	if bO != 0 {
		goto h6
	}
	OH = 70
	OI = 0
	OJ = a8
h7:
	pm = 0
	bx = OH
	by = b
	bz = OI
	bA = OJ
	bB = pm
	bC = pm
	bD = pm
	goto j
S:
	aj = ld
	ak = le
	al = c
	am = lf
	an = s
	ao = 0
	ap = lg
	aq = t
	goto f
q:
	ld = cK
	le = cL
	lf = cM
	lg = 0
	goto S
o:
	pM = 0
	h = ct
	i = cu
	j = r
	g = c
	k = cv
	l = pM
	n = s
	o = pM
	p = pM
	q = t
	goto b
E:
	ct = 171
	cu = ca
	cv = ha
	goto o
cK:
	pL = 0
	h = OY
	i = pL
	j = r
	g = c
	k = OZ
	l = O0
	n = s
	o = pL
	p = pL
	q = t
	goto b
al:
	OX = 0
	aj = pF
	ak = pG
	al = pH
	am = pI
	an = pJ
	ao = OX
	ap = OX
	aq = pK
	goto f
am:
	OW = 0
	h = hB
	i = OW
	j = r
	g = c
	k = pE
	l = OW
	n = s
	o = ew
	p = cP
	q = t
	goto b
F:
	cK = g9
	cL = r
	cM = 0
	goto q
m:
	OV = 0
	h = bP
	i = W
	j = r
	g = c
	k = bX
	l = OV
	n = s
	o = aD
	p = OV
	q = t
	goto b
x:
	OY = hF
	OZ = fI
	O0 = bE
	goto cK
p:
	OU = 0
	h = hF
	i = OU
	j = r
	g = c
	k = cs
	l = bE
	n = s
	o = aP
	p = OU
	q = t
	goto b
y:
	OT = 0
	h = fA
	i = fB
	j = fC
	g = fD
	k = OT
	l = fE
	n = fF
	o = OT
	p = fG
	q = fH
	goto b
an:
	OS = 0
	fA = pC
	fB = pD
	fC = r
	fD = c
	fE = OS
	fF = s
	fG = OS
	fH = t
	goto y
ao:
	pB = 0
	h = ko
	i = pB
	j = r
	g = c
	k = pA
	l = pB
	n = s
	o = cR
	p = pB
	q = t
	goto b
cL:
	pz = 0
	h = kp
	i = pz
	j = r
	g = c
	k = yo
	l = pz
	n = s
	o = dw
	p = pz
	q = t
	goto b
cM:
	py = 0
	h = gG
	i = OR
	j = r
	g = c
	k = py
	l = py
	n = s
	o = bQ
	p = py
	q = t
	goto b
cN:
	OQ = 0
	aj = gG
	ak = r
	al = c
	am = OQ
	an = s
	ao = bQ
	ap = OQ
	aq = t
	goto f
ap:
	OP = 0
	fA = pw
	fB = px
	fC = r
	fD = c
	fE = OP
	fF = s
	fG = OP
	fH = t
	goto y
u:
	OO = 0
	ld = d1
	le = r
	lf = OO
	lg = OO
	goto S
aq:
	pv = 0
	h = hN
	i = pu
	j = r
	g = c
	k = pv
	l = pv
	n = s
	o = cb
	p = pv
	q = t
	goto b
cO:
	ON = 0
	aj = hN
	ak = r
	al = c
	am = ON
	an = s
	ao = cb
	ap = ON
	aq = t
	goto f
ar:
	fA = kq
	fB = pt
	fC = r
	fD = c
	fE = cS
	fF = s
	fG = 0
	fH = t
	goto y
n:
	OM = 0
	fA = bR
	fB = bS
	fC = bT
	fD = bU
	fE = OM
	fF = bV
	fG = OM
	fH = bW
	goto y
T:
	ps = 0
	h = kr
	i = lc
	j = r
	g = c
	k = ps
	l = ps
	n = s
	o = cC
	p = ps
	q = t
	goto b
as:
	pr = 0
	h = ks
	i = pq
	j = r
	g = c
	k = pr
	l = pr
	n = s
	o = cU
	p = pr
	q = t
	goto b
at:
	pp = 0
	h = kt
	i = po
	j = r
	g = c
	k = cV
	l = pp
	n = s
	o = pp
	p = pp
	q = t
	goto b
cP:
	OL = 0
	aj = h0
	ak = r
	al = c
	am = OL
	an = s
	ao = cD
	ap = OL
	aq = t
	goto f
cQ:
	pn = 0
	h = m7
	i = OK
	j = r
	g = c
	k = pn
	l = pn
	n = s
	o = dC
	p = pn
	q = t
	goto b
h6:
	dj = 0
	dk = 70
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[136])))
	et = Fn8897(m, Uy)
	a = m.M
	if et == 0 {
		mB = 0
		v = dk
		w = bO
		x = mB
		y = a8
		z = dj
		A = mB
		B = mB
		goto c
	}
	uD = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uz
	asl = *(*int64)(unsafe.Add(a, uint32(uD)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asl
	gx = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if gx == 0 {
		mC = 0
		aj = dk
		ak = et
		al = bO
		am = mC
		an = a8
		ao = dj
		ap = mC
		aq = mC
		goto f
	}
	cO = Fn8898(m, et, gx)
	a = m.M
	if cO == 0 {
		ki = 0
		h = dk
		i = ki
		j = et
		g = bO
		k = gx
		l = ki
		n = a8
		o = dj
		p = ki
		q = ki
		goto b
	}
	uE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < uE {
		goto cR
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uF
	if uF != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
cR:
	uG = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < uG {
		goto cS
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = uH
	if uH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cS:
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[136])))
	eu = Fn8897(m, UB)
	a = m.M
	if eu == 0 {
		pR = dk
		pS = cO
		pT = bO
		pU = a8
		pV = dj
		goto aj
	}
	UC = m.G1
	asm = *(*int64)(unsafe.Add(a, uint32(UC)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asm
	gy = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gy == 0 {
		uI = 0
		Ph = dk
		Pi = cO
		Pj = bO
		Pk = eu
		Pl = uI
		Pm = a8
		Pn = dj
		Po = uI
		goto b0
	}
	gz = Fn8898(m, eu, gy)
	a = m.M
	if gz == 0 {
		b1 = dk
		b2 = cO
		b3 = gy
		b4 = bO
		b5 = eu
		b6 = a8
		b7 = dj
		goto k
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uJ {
		goto cT
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = uK
	if uK != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cT:
	uL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < uL {
		goto cU
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = uM
	if uM != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	gA = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gA == 0 {
		d2 = dk
		d3 = cO
		d4 = bO
		d5 = a8
		d6 = dj
		d7 = gz
		goto t
	}
	uN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < uN {
		goto cV
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uO
	if uO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cV:
	uP = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < uP {
		goto cW
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = uQ
	if uQ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cW:
	gB = Fn8898(m, bO, gA)
	a = m.M
	if gB == 0 {
		hq = 0
		h = dk
		i = hq
		j = gA
		g = bO
		k = hq
		l = hq
		n = a8
		o = dj
		p = hq
		q = hq
		goto b
	}
	uR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < uR {
		goto cX
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = uS
	if uS != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cX:
	uT = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < uT {
		goto cY
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = uU
	if uU != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gB
	UD = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UD
	UE = m.G39
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = UE
	UF = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UF
	gC = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if gC != 0 {
		goto h8
	}
	I5 = 70
	I6 = 0
	I7 = a8
	I8 = gB
h9:
	I9 = 0
	bx = I5
	by = b
	bz = I6
	bA = I7
	bB = I9
	bC = I9
	bD = I8
	goto j
U:
	OH = la
	OI = 0
	OJ = lb
	goto h7
au:
	pl = 0
	bx = pk
	by = b
	bz = pl
	bA = k9
	bB = pl
	bC = pl
	bD = k9
	goto j
cZ:
	k8 = 0
	aj = OD
	ak = OE
	al = OF
	am = k8
	an = k8
	ao = k8
	ap = k8
	aq = OG
	goto f
c0:
	pF = Oy
	pG = Oz
	pH = OA
	pI = 0
	pJ = OB
	pK = OC
	goto al
c1:
	k7 = 0
	h = 400
	i = aJ
	j = Ox
	g = aY
	k = k7
	l = k7
	n = bJ
	o = k7
	p = k7
	q = cF
	goto b
J:
	pj = 0
	G = je
	H = jf
	I = jg
	J = pj
	K = jh
	L = pj
	N = pj
	O = ji
	goto d
c2:
	pi = 0
	h = Os
	i = pi
	j = pi
	g = ph
	k = pi
	l = Ot
	n = ph
	o = Ou
	p = Ov
	q = Ow
	goto b
av:
	pg = 0
	Os = pd
	Ot = pg
	ph = pe
	Ou = pg
	Ov = pg
	Ow = pf
	goto c2
aw:
	Or = 0
	hb = pb
	hc = aE
	hd = aZ
	he = Or
	hf = Or
	hg = pc
	hh = U
	goto D
ax:
	Oq = 0
	G = kx
	H = aE
	I = aZ
	J = Oq
	K = pa
	L = cX
	N = Oq
	O = U
	goto d
c3:
	Op = 0
	li = On
	lj = Oo
	lk = Op
	ll = Op
	goto R
c4:
	k6 = 0
	h = Oj
	i = o9
	j = k6
	g = o9
	k = k6
	l = Ok
	n = k6
	o = Ol
	p = Om
	q = k6
	goto b
V:
	Oi = 0
	G = k0
	H = k1
	I = k2
	J = k3
	K = k4
	L = Oi
	N = Oi
	O = k5
	goto d
c5:
	k0 = Og
	k1 = bK
	k2 = Oh
	k3 = 0
	k4 = az
	k5 = a0
	goto V
ay:
	Of = 0
	G = o3
	H = o4
	I = o5
	J = Of
	K = o6
	L = Of
	N = o7
	O = o8
	goto d
W:
	o3 = kZ
	o4 = as
	o5 = C
	o6 = S
	o7 = 0
	o8 = X
	goto ay
c6:
	fA = kC
	fB = as
	fC = Cu
	fD = C
	fE = cG
	fF = S
	fG = 0
	fH = X
	goto y
X:
	o2 = 0
	h = kC
	i = as
	j = ce
	g = C
	k = o2
	l = cG
	n = S
	o = o2
	p = o2
	q = X
	goto b
az:
	fA = kD
	fB = as
	fC = o1
	fD = C
	fE = cZ
	fF = S
	fG = 0
	fH = X
	goto y
Y:
	o0 = 0
	h = kE
	i = as
	j = kY
	g = C
	k = o0
	l = o0
	n = S
	o = cH
	p = o0
	q = X
	goto b
c7:
	kX = 0
	h = Od
	i = as
	j = kX
	g = C
	k = Oe
	l = kX
	n = S
	o = kX
	p = kX
	q = X
	goto b
K:
	oZ = 0
	h = kF
	i = as
	j = jd
	g = C
	k = oZ
	l = oZ
	n = S
	o = cg
	p = oZ
	q = X
	goto b
c8:
	Oc = 0
	aj = N9
	ak = Oa
	al = aK
	am = Oc
	an = bd
	ao = at
	ap = Oc
	aq = Ob
	goto f
z:
	N9 = 489
	Oa = fz
	Ob = aL
	goto c8
aA:
	N8 = 0
	v = oU
	w = oV
	x = N8
	y = oW
	z = oX
	A = oY
	B = N8
	goto c
e:
	N7 = 0
	v = ab
	w = ac
	x = N7
	y = ad
	z = ae
	A = N7
	B = af
	goto c
c9:
	kW = 0
	v = N4
	w = N5
	x = kW
	y = kW
	z = kW
	A = kW
	B = N6
	goto c
da:
	N3 = 0
	bx = NZ
	by = b
	bz = N3
	bA = N0
	bB = N1
	bC = N2
	bD = N3
	goto j
aB:
	NY = 0
	aj = oO
	ak = oP
	al = oQ
	am = NY
	an = oR
	ao = oS
	ap = NY
	aq = oT
	goto f
db:
	oO = 506
	oP = NX
	oQ = bF
	oR = cc
	oS = aQ
	oT = aF
	goto aB
dc:
	NW = 0
	v = NR
	w = NS
	x = NW
	y = NW
	z = NT
	A = NU
	B = NV
	goto c
h:
	NQ = 0
	G = br
	H = bs
	I = bt
	J = NQ
	K = bu
	L = bv
	N = NQ
	O = bw
	goto d
dd:
	oN = 0
	bx = NN
	by = b
	bz = oN
	bA = NO
	bB = NP
	bC = oN
	bD = oN
	goto j
aC:
	NM = 0
	bx = oJ
	by = b
	bz = NM
	bA = oK
	bB = oL
	bC = NM
	bD = oM
	goto j
de:
	NL = 0
	v = NJ
	w = Y
	x = NL
	y = aM
	z = NL
	A = NK
	B = bf
	goto c
aD:
	k0 = oH
	k1 = oI
	k2 = Y
	k3 = 0
	k4 = aM
	k5 = bf
	goto V
df:
	NI = 0
	G = nG
	H = NH
	I = Y
	J = NI
	K = aM
	L = cJ
	N = NI
	O = bf
	goto d
aE:
	kV = 0
	h = kJ
	i = oG
	j = kV
	g = Y
	k = c0
	l = kV
	n = aM
	o = kV
	p = kV
	q = bf
	goto b
aF:
	kU = 0
	h = kK
	i = kU
	j = c3
	g = a4
	k = kU
	l = kU
	n = oF
	o = aH
	p = kU
	q = aB
	goto b
A:
	NG = 0
	fR = 554
	fS = b
	fT = NG
	fU = bi
	fV = NG
	goto O
B:
	oE = 0
	v = HI
	w = bj
	x = oE
	y = oE
	z = bi
	A = oE
	B = fy
	goto c
dg:
	bY = 575
	bZ = 0
	b0 = dH
	goto l
dh:
	oD = 0
	v = NC
	w = ND
	x = oD
	y = NE
	z = NF
	A = oD
	B = oD
	goto c
di:
	NB = 0
	hb = Nw
	hc = Nx
	hd = Ny
	he = NB
	hf = Nz
	hg = NB
	hh = NA
	goto D
G:
	Nv = 0
	p0 = g4
	p1 = g5
	p2 = Nv
	p3 = Nv
	p4 = g6
	p5 = g7
	p6 = g8
	goto ai
dj:
	Nu = 0
	lv = No
	lw = Np
	lx = Nq
	ly = Nu
	lz = Nr
	lA = Ns
	lB = Nu
	lC = Nt
	goto Z
dk:
	Nn = 0
	fR = Nl
	fS = b
	fT = Nn
	fU = Nm
	fV = Nn
	goto O
dl:
	Nk = 0
	v = Ni
	w = u
	x = Nk
	y = D
	z = P
	A = Nk
	B = Nj
	goto c
aG:
	Nh = 0
	G = n4
	H = oC
	I = u
	J = Nh
	K = D
	L = P
	N = Nh
	O = c6
	goto d
L:
	Ni = jc
	Nj = 0
	goto dl
aH:
	d2 = oA
	d3 = oB
	d4 = u
	d5 = D
	d6 = P
	d7 = 0
	goto t
i:
	oz = 0
	G = bm
	H = bn
	I = bo
	J = oz
	K = bp
	L = bq
	N = oz
	O = oz
	goto d
ia:
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[183])))
	Jc = 0
	amU = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[160])))
	u = Fn8901(m, P, D, Jb, Jb, Jc, amU)
	a = m.M
	if u == Jc {
		oJ = I4
		oK = D
		oL = P
		oM = a6
		goto aC
	}
	if D == a6 {
		goto dm
	}
	Jd = 0
	amV = m.G1
	amW = m.Env.PyDict_SetItemString(m, u, amV+79956, a6)
	a = m.M
	if Jd <= amW {
		goto dm
	}
	No = 601
	Np = u
	Nq = Jd
	Nr = D
	Ns = P
	Nt = a6
	goto dj
h8:
	uV = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < uV {
		goto dn
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uW
	if uW != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
dn:
	gD = Fn8898(m, a8, gC)
	a = m.M
	if gD != 0 {
		goto ib
	}
	vM = 70
	vN = gC
	vO = 0
	vP = a8
ic:
	kj = 0
	ea = vM
	eb = b
	ec = vN
	ed = kj
	ee = vO
	ef = vP
	eg = kj
	eh = kj
	ei = kj
	goto H
id:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[184])))
	WF = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[160])))
	c = Fn8901(m, t, s, vR, vR, 0, WF)
	a = m.M
	if c != 0 {
		goto ie
	}
	kk = 0
	ea = mM
	eb = b
	ec = aX
	ed = kk
	ee = kk
	ef = s
	eg = kk
	eh = kk
	ei = t
	goto H
ib:
	uX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < uX {
		goto do
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = uY
	if uY != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
do:
	uZ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < uZ {
		goto dp
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = u0
	if u0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
dp:
	u1 = 0
	u2 = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[103])))
	UH = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[185])))
	UI = m.Env.PyDict_SetItem(m, UG, UH, gD)
	a = m.M
	if !(u1 <= UI) {
		bY = 70
		bZ = u1
		b0 = gD
		goto l
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < u3 {
		goto dq
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = u4
	if u4 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
dq:
	aW = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UJ
	UK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = UK
	UL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UL
	UM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = UM
	UN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UN
	UO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UO
	UP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UP
	UQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = UQ
	UR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = UR
	US = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = US
	UT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = UT
	UU = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = UU
	UV = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = UV
	UW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = UW
	UX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = UX
	UY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = UY
	UZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = UZ
	gE = Fn8904(m, b+48, 17)
	a = m.M
	if gE == 0 {
		e = 72
		d = b
		f = ah
		goto a
	}
	u5 = 0
	u6 = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[103])))
	U1 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[201])))
	U2 = m.Env.PyDict_SetItem(m, U0, U1, gE)
	a = m.M
	if !(u5 <= U2) {
		bY = 72
		bZ = u5
		b0 = gE
		goto l
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < u7 {
		goto dr
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = u8
	if u8 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
dr:
	u9 = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[103])))
	U4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[202])))
	U5 = m.G5
	U6 = m.Env.PyDict_SetItem(m, U3, U4, U5)
	a = m.M
	if !(0 <= U6) {
		e = 92
		d = b
		f = ah
		goto a
	}
	va = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[103])))
	U8 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[203])))
	U9 = m.G5
	Va = m.Env.PyDict_SetItem(m, U7, U8, U9)
	a = m.M
	if !(0 <= Va) {
		e = 93
		d = b
		f = ah
		goto a
	}
	vb = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[103])))
	Vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[204])))
	Vd = m.G5
	Ve = m.Env.PyDict_SetItem(m, Vb, Vc, Vd)
	a = m.M
	if !(0 <= Ve) {
		e = 94
		d = b
		f = ah
		goto a
	}
	vc = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[103])))
	Vg = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[205])))
	Vh = m.G5
	Vi = m.Env.PyDict_SetItem(m, Vf, Vg, Vh)
	a = m.M
	if !(0 <= Vi) {
		e = 95
		d = b
		f = ah
		goto a
	}
	vd = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[103])))
	Vk = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[206])))
	Vl = m.G5
	Vm = m.Env.PyDict_SetItem(m, Vj, Vk, Vl)
	a = m.M
	if !(0 <= Vm) {
		e = 96
		d = b
		f = ah
		goto a
	}
	mD = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[103])))
	Vo = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[207])))
	Vp = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[208])))
	Vq = m.Env.PyDict_SetItem(m, Vn, Vo, Vp)
	a = m.M
	if !(0 <= Vq) {
		e = 98
		d = b
		f = ah
		goto a
	}
	mE = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[103])))
	Vs = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[209])))
	Vt = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[210])))
	Vu = m.Env.PyDict_SetItem(m, Vr, Vs, Vt)
	a = m.M
	if !(0 <= Vu) {
		e = 106
		d = b
		f = ah
		goto a
	}
	mF = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[103])))
	Vw = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[211])))
	Vx = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[212])))
	Vy = m.Env.PyDict_SetItem(m, Vv, Vw, Vx)
	a = m.M
	if !(0 <= Vy) {
		e = 107
		d = b
		f = ah
		goto a
	}
	mG = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[103])))
	VA = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[213])))
	VB = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[214])))
	VC = m.Env.PyDict_SetItem(m, Vz, VA, VB)
	a = m.M
	if !(0 <= VC) {
		e = 108
		d = b
		f = ah
		goto a
	}
	mH = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[103])))
	VE = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[215])))
	VF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[216])))
	VG = m.Env.PyDict_SetItem(m, VD, VE, VF)
	a = m.M
	if !(0 <= VG) {
		e = 109
		d = b
		f = ah
		goto a
	}
	mI = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[103])))
	VI = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[217])))
	VJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[218])))
	VK = m.Env.PyDict_SetItem(m, VH, VI, VJ)
	a = m.M
	if !(0 <= VK) {
		e = 110
		d = b
		f = ah
		goto a
	}
	dl = m.Env.PyDict_New(m)
	a = m.M
	if dl == 0 {
		e = 113
		d = b
		f = ah
		goto a
	}
	ve = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[219])))
	VM = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[220])))
	VN = m.Env.PyDict_SetItem(m, dl, VL, VM)
	a = m.M
	if VN < 0 {
		goto b4
	}
	hr = m.G1
	vf = 0
	VO = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[221])))
	VP = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[160])))
	VQ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[103])))
	VR = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[222])))
	dm = Fn8905(m, hr+773672, vf, VO, VP, VQ, VR)
	a = m.M
	if dm == vf {
		goto b4
	}
	VS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = dl
	hs = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hs + 1
	if hs == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hs
	if hs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aI:
	vg = 0
	vh = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[103])))
	VU = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[221])))
	VV = m.Env.PyDict_SetItem(m, VT, VU, dm)
	a = m.M
	if !(vg <= VV) {
		pN = 113
		pO = dm
		pP = vg
		goto ak
	}
	vi = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vi {
		goto ds
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vj
	if vj != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ds:
	dn = m.Env.PyDict_New(m)
	a = m.M
	if dn == 0 {
		e = 123
		d = b
		f = ah
		goto a
	}
	vk = 0
	vl = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[219])))
	VX = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[220])))
	VY = m.Env.PyDict_SetItem(m, dn, VW, VX)
	a = m.M
	if VY < vk {
		O3 = vk
		goto b6
	}
	mJ = 0
	ht = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[223])))
	V0 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[160])))
	V1 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[103])))
	V2 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[224])))
	do = Fn8905(m, ht+773688, mJ, VZ, V0, V1, V2)
	a = m.M
	if do == mJ {
		O3 = mJ
		goto b6
	}
	V3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = dn
	hu = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hu + 1
	if hu == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hu
	if hu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aJ:
	vm = 0
	vn = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[103])))
	V5 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[223])))
	V6 = m.Env.PyDict_SetItem(m, V4, V5, do)
	a = m.M
	if !(vm <= V6) {
		bY = 123
		bZ = vm
		b0 = do
		goto l
	}
	vo = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vo {
		goto dt
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vp
	if vp != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dt:
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		e = 141
		d = b
		f = ah
		goto a
	}
	vq = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[219])))
	V8 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[220])))
	V9 = m.Env.PyDict_SetItem(m, dp, V7, V8)
	a = m.M
	if V9 < 0 {
		goto b7
	}
	hv = m.G1
	vr = 0
	Wa = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[225])))
	Wb = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[160])))
	Wc = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[103])))
	Wd = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[226])))
	dq = Fn8905(m, hv+773704, vr, Wa, Wb, Wc, Wd)
	a = m.M
	if dq == vr {
		goto b7
	}
	We = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = dp
	hw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hw + 1
	if hw == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hw
	if hw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aK:
	vs = 0
	vt = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[103])))
	Wg = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[225])))
	Wh = m.Env.PyDict_SetItem(m, Wf, Wg, dq)
	a = m.M
	if !(vs <= Wh) {
		pN = 141
		pO = dq
		pP = vs
		goto ak
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < vu {
		goto du
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = vv
	if vv != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
du:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr == 0 {
		e = 152
		d = b
		f = ah
		goto a
	}
	vw = 0
	vx = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[219])))
	Wj = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[220])))
	Wk = m.Env.PyDict_SetItem(m, dr, Wi, Wj)
	a = m.M
	if Wk < vw {
		O2 = vw
		goto b8
	}
	mK = 0
	hx = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[227])))
	Wm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[160])))
	Wn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[103])))
	Wo = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[228])))
	ds = Fn8905(m, hx+773720, mK, Wl, Wm, Wn, Wo)
	a = m.M
	if ds == mK {
		O2 = mK
		goto b8
	}
	Wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = dr
	hy = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hy {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hy + 1
	if hy == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hy
	if hy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aL:
	vy = 0
	vz = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[103])))
	Wr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[227])))
	Ws = m.Env.PyDict_SetItem(m, Wq, Wr, ds)
	a = m.M
	if !(vy <= Ws) {
		bY = 152
		bZ = vy
		b0 = ds
		goto l
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < vA {
		goto dv
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = vB
	if vB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dv:
	dt = m.Env.PyDict_New(m)
	a = m.M
	if dt == 0 {
		e = 161
		d = b
		f = ah
		goto a
	}
	vC = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[219])))
	Wu = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[220])))
	Wv = m.Env.PyDict_SetItem(m, dt, Wt, Wu)
	a = m.M
	if Wv < 0 {
		goto b9
	}
	hz = m.G1
	vD = 0
	Ww = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[229])))
	Wx = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[160])))
	Wy = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[103])))
	Wz = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[230])))
	du = Fn8905(m, hz+773736, vD, Ww, Wx, Wy, Wz)
	a = m.M
	if du == vD {
		goto b9
	}
	WA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = dt
	hA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hA + 1
	if hA == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hA
	if hA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aM:
	mL = 0
	vE = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[103])))
	WC = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[229])))
	WD = m.Env.PyDict_SetItem(m, WB, WC, du)
	a = m.M
	if !(mL <= WD) {
		pN = 161
		pO = du
		pP = mL
		goto ak
	}
	vF = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < vF {
		goto dw
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = vG
	if vG != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dw:
	WE = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WE
	vH = 1
	aX = m.Env.PyTuple_FromArray(m, b+48, vH)
	a = m.M
	if aX == 0 {
		e = 171
		d = b
		f = vH
		goto a
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vI {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = vI + 1
ig:
	mM = 171
	s = Fn8899(m, aX)
	a = m.M
	if s == 0 {
		vJ = 0
		O4 = mM
		O5 = aX
		O6 = mL
		O7 = vJ
		O8 = vJ
		O9 = aX
		goto b5
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vK {
		goto dx
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vL
	if vL != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dx:
	t = Fn8903(m, 0, s)
	a = m.M
	if t != 0 {
		goto id
	}
	vM = mM
	vN = aX
	vO = 0
	vP = s
	goto ic
ie:
	if s == aX {
		goto ih
	}
	vS = 0
	WG = m.G1
	WH = m.Env.PyDict_SetItemString(m, c, WG+79956, aX)
	a = m.M
	if !(vS <= WH) {
		cK = 171
		cL = aX
		cM = vS
		goto q
	}
ih:
	vT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vT {
		goto dy
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vU
	if vU != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dy:
	mN = 0
	r = m.Env.PyList_New(m, mN)
	a = m.M
	if r == 0 {
		mO = 0
		lv = 171
		lw = c
		lx = mN
		ly = mO
		lz = s
		lA = mO
		lB = mO
		lC = t
		goto Z
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca != 0 {
		goto ii
	}
	wB = 171
	wC = mN
ij:
	OY = wB
	OZ = wC
	O0 = 0
	goto cK
ik:
	XJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XK = m.G10
	XL = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[231])))
	if XJ != XK {
		goto il
	}
	XM = m.Env.PyDict_SetItem(m, c, wD, ev)
	a = m.M
	wE = XM
im:
	if 0 <= wE {
		goto in
	}
	kl = 0
	h = wA
	i = ev
	j = r
	g = c
	k = kl
	l = kl
	n = s
	o = kl
	p = kl
	q = t
	goto b
ii:
	vV = 0
	vW = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[232])))
	WJ = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[233])))
	WK = m.Env.PyDict_SetItem(m, ca, WI, WJ)
	a = m.M
	if WK < vV {
		ha = vV
		goto E
	}
	vX = 0
	vY = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[234])))
	WM = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[179])))
	WN = m.Env.PyDict_SetItem(m, ca, WL, WM)
	a = m.M
	if WN < vX {
		ha = vX
		goto E
	}
	vZ = 0
	v0 = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[235])))
	WP = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[179])))
	WQ = m.Env.PyDict_SetItem(m, ca, WO, WP)
	a = m.M
	if WQ < vZ {
		ha = vZ
		goto E
	}
	v1 = 0
	v2 = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[236])))
	WS = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[179])))
	WT = m.Env.PyDict_SetItem(m, ca, WR, WS)
	a = m.M
	if WT < v1 {
		ha = v1
		goto E
	}
	v3 = 0
	v4 = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[231])))
	WV = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[237])))
	WW = m.Env.PyDict_SetItem(m, ca, WU, WV)
	a = m.M
	if WW < v3 {
		ha = v3
		goto E
	}
	WX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WY = m.G10
	WZ = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[173])))
	if WX != WY {
		goto io
	}
	W0 = m.Env.PyDict_SetItem(m, c, v5, ca)
	a = m.M
	v6 = W0
ip:
	v7 = 0
	if v6 < v7 {
		ha = v7
		goto E
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < v8 {
		goto dz
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = v9
	if v9 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dz:
	W2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W3 = m.G10
	W4 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[238])))
	if W2 != W3 {
		goto iq
	}
	W5 = m.G12
	W6 = m.Env.PyDict_SetItem(m, c, wa, W5)
	a = m.M
	wb = W6
ir:
	wc = 0
	if wc <= wb {
		goto is
	}
	cK = 172
	cL = r
	cM = wc
	goto q
io:
	W1 = m.Env.PyObject_SetItem(m, c, v5, ca)
	a = m.M
	v6 = W1
	goto ip
iq:
	W7 = m.G12
	W8 = m.Env.PyObject_SetItem(m, c, wa, W7)
	a = m.M
	wb = W8
	goto ir
is:
	W9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xa = m.G10
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[109])))
	wf = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[239])))
	if W9 != Xa {
		goto it
	}
	Xb = m.Env.PyDict_SetItem(m, c, wf, we)
	a = m.M
	wg = Xb
iu:
	wh = 0
	if wh <= wg {
		goto iv
	}
	cK = 173
	cL = r
	cM = wh
	goto q
it:
	Xc = m.Env.PyObject_SetItem(m, c, wf, we)
	a = m.M
	wg = Xc
	goto iu
iv:
	Xd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xe = m.G10
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[113])))
	wk = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[240])))
	if Xd != Xe {
		goto iw
	}
	Xf = m.Env.PyDict_SetItem(m, c, wk, wj)
	a = m.M
	wl = Xf
ix:
	wm = 0
	if wm <= wl {
		goto iy
	}
	cK = 174
	cL = r
	cM = wm
	goto q
iw:
	Xg = m.Env.PyObject_SetItem(m, c, wk, wj)
	a = m.M
	wl = Xg
	goto ix
iy:
	Xh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xi = m.G10
	Xj = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[232])))
	if Xh != Xi {
		goto iz
	}
	Xk = m.G5
	Xl = m.Env.PyDict_SetItem(m, c, wn, Xk)
	a = m.M
	wo = Xl
iA:
	wp = 0
	if wp <= wo {
		goto iB
	}
	cK = 175
	cL = r
	cM = wp
	goto q
iz:
	Xm = m.G5
	Xn = m.Env.PyObject_SetItem(m, c, wn, Xm)
	a = m.M
	wo = Xn
	goto iA
iB:
	Xo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xp = m.G10
	Xq = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[234])))
	if Xo != Xp {
		goto iC
	}
	Xr = m.G11
	Xs = m.Env.PyDict_SetItem(m, c, wq, Xr)
	a = m.M
	wr = Xs
iD:
	ws = 0
	if ws <= wr {
		goto iE
	}
	cK = 176
	cL = r
	cM = ws
	goto q
iC:
	Xt = m.G11
	Xu = m.Env.PyObject_SetItem(m, c, wq, Xt)
	a = m.M
	wr = Xu
	goto iD
iE:
	Xv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xw = m.G10
	Xx = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[235])))
	if Xv != Xw {
		goto iF
	}
	Xy = m.G11
	Xz = m.Env.PyDict_SetItem(m, c, wt, Xy)
	a = m.M
	wu = Xz
iG:
	wv = 0
	if wv <= wu {
		goto iH
	}
	cK = 177
	cL = r
	cM = wv
	goto q
iF:
	XA = m.G11
	XB = m.Env.PyObject_SetItem(m, c, wt, XA)
	a = m.M
	wu = XB
	goto iG
iH:
	XC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XD = m.G10
	XE = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[236])))
	if XC != XD {
		goto iI
	}
	XF = m.G12
	XG = m.Env.PyDict_SetItem(m, c, ww, XF)
	a = m.M
	wx = XG
iJ:
	wy = 0
	if wy <= wx {
		goto iK
	}
	cK = 178
	cL = r
	cM = wy
	goto q
iI:
	XH = m.G12
	XI = m.Env.PyObject_SetItem(m, c, ww, XH)
	a = m.M
	wx = XI
	goto iJ
iK:
	wz = 0
	wA = 179
	ev = m.Env.PySet_New(m, wz)
	a = m.M
	if ev != 0 {
		goto ik
	}
	wB = wA
	wC = wz
	goto ij
il:
	XN = m.Env.PyObject_SetItem(m, c, wD, ev)
	a = m.M
	wE = XN
	goto im
in:
	wF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wF {
		goto dA
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wG
	if wG != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
dA:
	XO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XP = m.G10
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[241])))
	wJ = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[242])))
	if XO != XP {
		goto iL
	}
	XQ = m.Env.PyDict_SetItem(m, c, wJ, wI)
	a = m.M
	wK = XQ
iM:
	km = 0
	if km <= wK {
		goto iN
	}
	cK = 181
	cL = r
	cM = km
	goto q
iL:
	XR = m.Env.PyObject_SetItem(m, c, wJ, wI)
	a = m.M
	wK = XR
	goto iM
iN:
	hB = 183
	XS = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[138])))
	ew = Fn8897(m, XT)
	a = m.M
	if ew == 0 {
		pF = hB
		pG = r
		pH = c
		pI = km
		pJ = s
		pK = t
		goto al
	}
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		aj = hB
		ak = r
		al = c
		am = km
		an = s
		ao = ew
		ap = 0
		aq = t
		goto f
	}
	wL = 0
	wM = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[243])))
	XV = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[164])))
	XW = m.Env.PyDict_SetItem(m, cP, XU, XV)
	a = m.M
	if XW < wL {
		pE = wL
		goto am
	}
	mP = 0
	wN = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[219])))
	XY = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[244])))
	XZ = m.Env.PyDict_SetItem(m, cP, XX, XY)
	a = m.M
	if XZ < mP {
		pE = mP
		goto am
	}
	hC = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[245])))
	X1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[160])))
	X2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[103])))
	X3 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[246])))
	ex = Fn8905(m, hC+773752, 1, X0, X1, X2, X3)
	a = m.M
	if ex == 0 {
		pE = mP
		goto am
	}
	X4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+76)) = cP
	hD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hD + 1
	if hD == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aN:
	wO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	gF = Fn8906(m, ew, b+52, -2147483647, wO)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < wP {
		goto dB
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = wQ
	if wQ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
dB:
	wR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < wR {
		goto dC
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = wS
	if wS != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
dC:
	if gF == 0 {
		g9 = hB
		goto F
	}
	X5 = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[247])))
	X7 = Fn8907(m, c, X6, gF)
	a = m.M
	if !(0 <= X7) {
		kn = 0
		h = hB
		i = gF
		j = r
		g = c
		k = kn
		l = kn
		n = s
		o = kn
		p = kn
		q = t
		goto b
	}
	wT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < wT {
		goto dD
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = wU
	if wU != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
dD:
	bP = 187
	W = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if W == 0 {
		g9 = bP
		goto F
	}
	wV = 0
	X8 = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[163])))
	Ya = m.G5
	Yb = m.Env.PyDict_SetItem(m, W, X9, Ya)
	a = m.M
	if Yb < wV {
		ct = bP
		cu = W
		cv = wV
		goto o
	}
	wW = 0
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[165])))
	Ye = m.G5
	Yf = m.Env.PyDict_SetItem(m, W, Yd, Ye)
	a = m.M
	if Yf < wW {
		ct = bP
		cu = W
		cv = wW
		goto o
	}
	wX = 0
	Yg = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[175])))
	Yi = m.G5
	Yj = m.Env.PyDict_SetItem(m, W, Yh, Yi)
	a = m.M
	if Yj < wX {
		ct = bP
		cu = W
		cv = wX
		goto o
	}
	wY = 0
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[176])))
	Ym = m.G5
	Yn = m.Env.PyDict_SetItem(m, W, Yl, Ym)
	a = m.M
	if Yn < wY {
		ct = bP
		cu = W
		cv = wY
		goto o
	}
	wZ = 0
	w0 = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[177])))
	Yp = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[168])))
	Yq = m.Env.PyDict_SetItem(m, W, Yo, Yp)
	a = m.M
	if Yq < wZ {
		ct = bP
		cu = W
		cv = wZ
		goto o
	}
	w1 = 0
	Yr = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[169])))
	Yt = m.G5
	Yu = m.Env.PyDict_SetItem(m, W, Ys, Yt)
	a = m.M
	if Yu < w1 {
		ct = bP
		cu = W
		cv = w1
		goto o
	}
	w2 = 0
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[170])))
	Yx = m.G5
	Yy = m.Env.PyDict_SetItem(m, W, Yw, Yx)
	a = m.M
	if Yy < w2 {
		ct = bP
		cu = W
		cv = w2
		goto o
	}
	w3 = 0
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[171])))
	YB = m.G5
	YC = m.Env.PyDict_SetItem(m, W, YA, YB)
	a = m.M
	if YC < w3 {
		ct = bP
		cu = W
		cv = w3
		goto o
	}
	mQ = 0
	YD = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[172])))
	YF = m.G5
	YG = m.Env.PyDict_SetItem(m, W, YE, YF)
	a = m.M
	if YG < mQ {
		ct = bP
		cu = W
		cv = mQ
		goto o
	}
	aD = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if aD == 0 {
		ct = bP
		cu = W
		cv = mQ
		goto o
	}
	w4 = 0
	w5 = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[243])))
	YI = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[162])))
	YJ = m.Env.PyDict_SetItem(m, aD, YH, YI)
	a = m.M
	if YJ < w4 {
		bX = w4
		goto m
	}
	w6 = 0
	w7 = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[161])))
	YL = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[162])))
	YM = m.Env.PyDict_SetItem(m, aD, YK, YL)
	a = m.M
	if YM < w6 {
		bX = w6
		goto m
	}
	w8 = 0
	w9 = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[163])))
	YO = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[164])))
	YP = m.Env.PyDict_SetItem(m, aD, YN, YO)
	a = m.M
	if YP < w8 {
		bX = w8
		goto m
	}
	xa = 0
	xb = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[165])))
	YR = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[164])))
	YS = m.Env.PyDict_SetItem(m, aD, YQ, YR)
	a = m.M
	if YS < xa {
		bX = xa
		goto m
	}
	xc = 0
	xd = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[175])))
	YU = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[164])))
	YV = m.Env.PyDict_SetItem(m, aD, YT, YU)
	a = m.M
	if YV < xc {
		bX = xc
		goto m
	}
	xe = 0
	xf = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[176])))
	YX = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[164])))
	YY = m.Env.PyDict_SetItem(m, aD, YW, YX)
	a = m.M
	if YY < xe {
		bX = xe
		goto m
	}
	xg = 0
	xh = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[177])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[162])))
	Y1 = m.Env.PyDict_SetItem(m, aD, YZ, Y0)
	a = m.M
	if Y1 < xg {
		bX = xg
		goto m
	}
	xi = 0
	xj = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[169])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[164])))
	Y4 = m.Env.PyDict_SetItem(m, aD, Y2, Y3)
	a = m.M
	if Y4 < xi {
		bX = xi
		goto m
	}
	xk = 0
	xl = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[170])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[164])))
	Y7 = m.Env.PyDict_SetItem(m, aD, Y5, Y6)
	a = m.M
	if Y7 < xk {
		bX = xk
		goto m
	}
	xm = 0
	xn = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[171])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[164])))
	Za = m.Env.PyDict_SetItem(m, aD, Y8, Y9)
	a = m.M
	if Za < xm {
		bX = xm
		goto m
	}
	xo = 0
	xp = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[172])))
	Zc = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[164])))
	Zd = m.Env.PyDict_SetItem(m, aD, Zb, Zc)
	a = m.M
	if Zd < xo {
		bX = xo
		goto m
	}
	xq = 0
	xr = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[219])))
	Zf = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[248])))
	Zg = m.Env.PyDict_SetItem(m, aD, Ze, Zf)
	a = m.M
	if Zg < xq {
		bX = xq
		goto m
	}
	mR = 0
	hE = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[249])))
	Zi = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[160])))
	Zj = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[103])))
	Zk = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[250])))
	cB = Fn8905(m, hE+773768, mR, Zh, Zi, Zj, Zk)
	a = m.M
	if cB == mR {
		bX = mR
		goto m
	}
	Zl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+68)) = W
	xs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xs {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = xs + 1
iO:
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = aD
	xt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xt {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = xt + 1
iP:
	xu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xu {
		goto dE
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = xv
	if xv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dE:
	xw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xw {
		goto dF
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = xx
	if xx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dF:
	Zm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zn = m.G10
	Zo = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[251])))
	if Zm != Zn {
		goto iQ
	}
	Zp = m.Env.PyDict_SetItem(m, c, xy, cB)
	a = m.M
	xz = Zp
iR:
	xA = 0
	if xA <= xz {
		goto iS
	}
	mS = 0
	h = bP
	i = xA
	j = r
	g = c
	k = mS
	l = cB
	n = s
	o = mS
	p = mS
	q = t
	goto b
iQ:
	Zq = m.Env.PyObject_SetItem(m, c, xy, cB)
	a = m.M
	xz = Zq
	goto iR
iS:
	xB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < xB {
		goto dG
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = xC
	if xC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dG:
	hF = 214
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		g9 = hF
		goto F
	}
	xD = 0
	Zr = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[163])))
	Zt = m.G5
	Zu = m.Env.PyDict_SetItem(m, bE, Zs, Zt)
	a = m.M
	if Zu < xD {
		fI = xD
		goto x
	}
	xE = 0
	Zv = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[165])))
	Zx = m.G5
	Zy = m.Env.PyDict_SetItem(m, bE, Zw, Zx)
	a = m.M
	if Zy < xE {
		fI = xE
		goto x
	}
	xF = 0
	Zz = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[169])))
	ZB = m.G5
	ZC = m.Env.PyDict_SetItem(m, bE, ZA, ZB)
	a = m.M
	if ZC < xF {
		fI = xF
		goto x
	}
	xG = 0
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[170])))
	ZF = m.G5
	ZG = m.Env.PyDict_SetItem(m, bE, ZE, ZF)
	a = m.M
	if ZG < xG {
		fI = xG
		goto x
	}
	xH = 0
	ZH = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[171])))
	ZJ = m.G5
	ZK = m.Env.PyDict_SetItem(m, bE, ZI, ZJ)
	a = m.M
	if ZK < xH {
		fI = xH
		goto x
	}
	mT = 0
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[172])))
	ZN = m.G5
	ZO = m.Env.PyDict_SetItem(m, bE, ZM, ZN)
	a = m.M
	if ZO < mT {
		fI = mT
		goto x
	}
	aP = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aP == 0 {
		fI = mT
		goto x
	}
	xI = 0
	xJ = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[161])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[162])))
	ZR = m.Env.PyDict_SetItem(m, aP, ZP, ZQ)
	a = m.M
	if ZR < xI {
		cs = xI
		goto p
	}
	xK = 0
	xL = m.G1
	ZS = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[163])))
	ZT = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[164])))
	ZU = m.Env.PyDict_SetItem(m, aP, ZS, ZT)
	a = m.M
	if ZU < xK {
		cs = xK
		goto p
	}
	xM = 0
	xN = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[165])))
	ZW = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[164])))
	ZX = m.Env.PyDict_SetItem(m, aP, ZV, ZW)
	a = m.M
	if ZX < xM {
		cs = xM
		goto p
	}
	xO = 0
	xP = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[175])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[162])))
	Z0 = m.Env.PyDict_SetItem(m, aP, ZY, ZZ)
	a = m.M
	if Z0 < xO {
		cs = xO
		goto p
	}
	xQ = 0
	xR = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[169])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[164])))
	Z3 = m.Env.PyDict_SetItem(m, aP, Z1, Z2)
	a = m.M
	if Z3 < xQ {
		cs = xQ
		goto p
	}
	xS = 0
	xT = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[170])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[164])))
	Z6 = m.Env.PyDict_SetItem(m, aP, Z4, Z5)
	a = m.M
	if Z6 < xS {
		cs = xS
		goto p
	}
	xU = 0
	xV = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[171])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[164])))
	Z9 = m.Env.PyDict_SetItem(m, aP, Z7, Z8)
	a = m.M
	if Z9 < xU {
		cs = xU
		goto p
	}
	xW = 0
	xX = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[172])))
	aab = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[164])))
	aac = m.Env.PyDict_SetItem(m, aP, aaa, aab)
	a = m.M
	if aac < xW {
		cs = xW
		goto p
	}
	xY = 0
	xZ = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[252])))
	aae = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[162])))
	aaf = m.Env.PyDict_SetItem(m, aP, aad, aae)
	a = m.M
	if aaf < xY {
		cs = xY
		goto p
	}
	mU = 0
	x0 = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[219])))
	aah = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[162])))
	aai = m.Env.PyDict_SetItem(m, aP, aag, aah)
	a = m.M
	if aai < mU {
		cs = mU
		goto p
	}
	hG = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[253])))
	aak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[160])))
	aal = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[103])))
	aam = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[254])))
	cQ = Fn8905(m, hG+773784, 2, aaj, aak, aal, aam)
	a = m.M
	if cQ == 0 {
		cs = mU
		goto p
	}
	aan = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+68)) = bE
	x1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < x1 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = x1 + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = aP
	x2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < x2 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = x2 + 1
iU:
	x3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < x3 {
		goto dH
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = x4
	if x4 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dH:
	x5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < x5 {
		goto dI
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = x6
	if x6 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dI:
	ey = Fn8908(m, cQ)
	a = m.M
	if ey == 0 {
		pC = hF
		pD = cQ
		goto an
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < x7 {
		goto dJ
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = x8
	if x8 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dJ:
	aao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aap = m.G10
	aaq = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[255])))
	if aao != aap {
		goto iV
	}
	aar = m.Env.PyDict_SetItem(m, c, x9, ey)
	a = m.M
	ya = aar
iW:
	yb = 0
	if yb <= ya {
		goto iX
	}
	mV = 0
	h = hF
	i = yb
	j = r
	g = c
	k = mV
	l = mV
	n = s
	o = ey
	p = mV
	q = t
	goto b
iV:
	aas = m.Env.PyObject_SetItem(m, c, x9, ey)
	a = m.M
	ya = aas
	goto iW
iX:
	yc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < yc {
		goto dK
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = yd
	if yd != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dK:
	ko = 258
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		g9 = ko
		goto F
	}
	ye = 0
	yf = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[256])))
	aau = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[257])))
	aav = m.Env.PyDict_SetItem(m, cR, aat, aau)
	a = m.M
	if aav < ye {
		pA = ye
		goto ao
	}
	mW = 0
	yg = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[219])))
	aax = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[248])))
	aay = m.Env.PyDict_SetItem(m, cR, aaw, aax)
	a = m.M
	if aay < mW {
		pA = mW
		goto ao
	}
	hH = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[258])))
	aaA = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[160])))
	aaB = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[103])))
	aaC = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[259])))
	dv = Fn8905(m, hH+773800, 2, aaz, aaA, aaB, aaC)
	a = m.M
	if dv == 0 {
		pA = mW
		goto ao
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = cR
	hI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hI + 1
	if hI == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hI
	if hI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aO:
	ez = Fn8908(m, dv)
	a = m.M
	if ez == 0 {
		pC = ko
		pD = dv
		goto an
	}
	yh = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < yh {
		goto dL
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = yi
	if yi != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dL:
	aaE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaF = m.G10
	aaG = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[260])))
	if aaE != aaF {
		goto iY
	}
	aaH = m.Env.PyDict_SetItem(m, c, yj, ez)
	a = m.M
	yk = aaH
iZ:
	if 0 <= yk {
		goto i0
	}
	yl = 0
	aj = ko
	ak = r
	al = c
	am = yl
	an = s
	ao = ez
	ap = yl
	aq = t
	goto f
iY:
	aaI = m.Env.PyObject_SetItem(m, c, yj, ez)
	a = m.M
	yk = aaI
	goto iZ
i0:
	ym = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ym {
		goto dM
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = yn
	if yn != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
dM:
	kp = 262
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		g9 = kp
		goto F
	}
	yo = 0
	yp = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[219])))
	aaK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[261])))
	aaL = m.Env.PyDict_SetItem(m, dw, aaJ, aaK)
	a = m.M
	if aaL < yo {
		goto cL
	}
	hJ = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[262])))
	aaN = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[160])))
	aaO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[103])))
	aaP = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[263])))
	dx = Fn8905(m, hJ+773816, 2, aaM, aaN, aaO, aaP)
	a = m.M
	if dx == 0 {
		goto cL
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+76)) = dw
	hK = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hK + 1
	if hK == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hK
	if hK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aP:
	eA = Fn8908(m, dx)
	a = m.M
	if eA == 0 {
		pC = kp
		pD = dx
		goto an
	}
	yq = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < yq {
		goto dN
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = yr
	if yr != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dN:
	aaR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaS = m.G10
	aaT = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[264])))
	if aaR != aaS {
		goto i1
	}
	aaU = m.Env.PyDict_SetItem(m, c, ys, eA)
	a = m.M
	yt = aaU
i2:
	if 0 <= yt {
		goto i3
	}
	yu = 0
	aj = kp
	ak = r
	al = c
	am = yu
	an = s
	ao = eA
	ap = yu
	aq = t
	goto f
i1:
	aaV = m.Env.PyObject_SetItem(m, c, ys, eA)
	a = m.M
	yt = aaV
	goto i2
i3:
	yv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < yv {
		goto dO
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = yw
	if yw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dO:
	gG = 266
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		g9 = gG
		goto F
	}
	yx = 0
	yy = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[265])))
	aaX = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[127])))
	aaY = m.Env.PyDict_SetItem(m, bQ, aaW, aaX)
	a = m.M
	if !(yx <= aaY) {
		mX = 0
		h = gG
		i = mX
		j = r
		g = c
		k = yx
		l = mX
		n = s
		o = bQ
		p = mX
		q = t
		goto b
	}
	yz = 0
	yA = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[266])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[267])))
	aa1 = m.Env.PyDict_SetItem(m, bQ, aaZ, aa0)
	a = m.M
	if aa1 < yz {
		OR = yz
		goto cM
	}
	yB = 0
	yC = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[268])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[269])))
	aa4 = m.Env.PyDict_SetItem(m, bQ, aa2, aa3)
	a = m.M
	if aa4 < yB {
		OR = yB
		goto cM
	}
	yD = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[219])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[270])))
	aa7 = m.Env.PyDict_SetItem(m, bQ, aa5, aa6)
	a = m.M
	if aa7 < 0 {
		goto cN
	}
	hL = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[271])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[160])))
	aba = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[103])))
	abb = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[272])))
	dy = Fn8905(m, hL+773832, 2, aa8, aa9, aba, abb)
	a = m.M
	if dy == 0 {
		goto cN
	}
	abc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = bQ
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM + 1
	if hM == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aQ:
	eB = Fn8908(m, dy)
	a = m.M
	if eB == 0 {
		pw = gG
		px = dy
		goto ap
	}
	yE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < yE {
		goto dP
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = yF
	if yF != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dP:
	abd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abe = m.G10
	abf = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[273])))
	if abd != abe {
		goto i4
	}
	abg = m.Env.PyDict_SetItem(m, c, yG, eB)
	a = m.M
	yH = abg
i5:
	if 0 <= yH {
		goto i6
	}
	yI = 0
	aj = gG
	ak = r
	al = c
	am = yI
	an = s
	ao = eB
	ap = yI
	aq = t
	goto f
i4:
	abh = m.Env.PyObject_SetItem(m, c, yG, eB)
	a = m.M
	yH = abh
	goto i5
i6:
	yJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < yJ {
		goto dQ
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = yK
	if yK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dQ:
	hN = 288
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		d1 = hN
		goto u
	}
	yL = 0
	yM = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[274])))
	abj = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[275])))
	abk = m.Env.PyDict_SetItem(m, cb, abi, abj)
	a = m.M
	if abk < yL {
		pu = yL
		goto aq
	}
	yN = 0
	yO = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[243])))
	abm = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[162])))
	abn = m.Env.PyDict_SetItem(m, cb, abl, abm)
	a = m.M
	if abn < yN {
		pu = yN
		goto aq
	}
	yP = 0
	yQ = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[276])))
	abp = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[277])))
	abq = m.Env.PyDict_SetItem(m, cb, abo, abp)
	a = m.M
	if abq < yP {
		pu = yP
		goto aq
	}
	yR = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[219])))
	abs = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[270])))
	abt = m.Env.PyDict_SetItem(m, cb, abr, abs)
	a = m.M
	if abt < 0 {
		goto cO
	}
	hO = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[278])))
	abv = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[160])))
	abw = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[103])))
	abx = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[279])))
	dz = Fn8905(m, hO+773848, 2, abu, abv, abw, abx)
	a = m.M
	if dz == 0 {
		goto cO
	}
	aby = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+76)) = cb
	hP = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hP {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hP + 1
	if hP == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hP
	if hP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aR:
	eC = Fn8908(m, dz)
	a = m.M
	if eC == 0 {
		pw = hN
		px = dz
		goto ap
	}
	yS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < yS {
		goto dR
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = yT
	if yT != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dR:
	abz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abA = m.G10
	abB = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[280])))
	if abz != abA {
		goto i7
	}
	abC = m.Env.PyDict_SetItem(m, c, yU, eC)
	a = m.M
	yV = abC
i8:
	if 0 <= yV {
		goto i9
	}
	yW = 0
	aj = hN
	ak = r
	al = c
	am = yW
	an = s
	ao = eC
	ap = yW
	aq = t
	goto f
i7:
	abD = m.Env.PyObject_SetItem(m, c, yU, eC)
	a = m.M
	yV = abD
	goto i8
i9:
	yX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < yX {
		goto dS
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = yY
	if yY != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dS:
	kq = 310
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		d1 = kq
		goto u
	}
	yZ = 0
	y0 = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[243])))
	abF = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[162])))
	abG = m.Env.PyDict_SetItem(m, cS, abE, abF)
	a = m.M
	if abG < yZ {
		pt = yZ
		goto ar
	}
	mY = 0
	y1 = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[219])))
	abI = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[281])))
	abJ = m.Env.PyDict_SetItem(m, cS, abH, abI)
	a = m.M
	if abJ < mY {
		pt = mY
		goto ar
	}
	hQ = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[282])))
	abL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[160])))
	abM = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[103])))
	abN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[283])))
	eD = Fn8905(m, hQ+773864, 1, abK, abL, abM, abN)
	a = m.M
	if eD == 0 {
		pt = mY
		goto ar
	}
	abO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = cS
	hR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hR + 1
	if hR == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aS:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mZ
	abP = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = Fn8906(m, abQ, b+52, -2147483647, mZ)
	a = m.M
	y2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < y2 {
		goto dT
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = y3
	if y3 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dT:
	if eE == 0 {
		bR = kq
		bS = mZ
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	abR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abS = m.G10
	abT = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[285])))
	if abR != abS {
		goto ja
	}
	abU = m.Env.PyDict_SetItem(m, c, y4, eE)
	a = m.M
	y5 = abU
jb:
	if 0 <= y5 {
		goto jc
	}
	y6 = 0
	aj = kq
	ak = r
	al = c
	am = y6
	an = s
	ao = eE
	ap = y6
	aq = t
	goto f
ja:
	abV = m.Env.PyObject_SetItem(m, c, y4, eE)
	a = m.M
	y5 = abV
	goto jb
jc:
	y7 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < y7 {
		goto dU
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = y8
	if y8 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dU:
	gH = 314
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		d1 = gH
		goto u
	}
	y9 = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[169])))
	abX = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[164])))
	abY = m.Env.PyDict_SetItem(m, cd, abW, abX)
	a = m.M
	if abY < 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	za = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[219])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[248])))
	ab1 = m.Env.PyDict_SetItem(m, cd, abZ, ab0)
	a = m.M
	if ab1 < 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	hS = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[286])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[160])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[103])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[287])))
	eF = Fn8905(m, hS+773880, 1, ab2, ab3, ab4, ab5)
	a = m.M
	if eF == 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	ab6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = cd
	hT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hT + 1
	if hT == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hT
	if hT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aT:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	ab7 = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	eG = Fn8906(m, ab8, b+52, -2147483647, m0)
	a = m.M
	zb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < zb {
		goto dV
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = zc
	if zc != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dV:
	if eG == 0 {
		bR = gH
		bS = m0
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aca = m.G10
	acb = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[288])))
	if ab9 != aca {
		goto jd
	}
	acc = m.Env.PyDict_SetItem(m, c, zd, eG)
	a = m.M
	ze = acc
je:
	if 0 <= ze {
		goto jf
	}
	zf = 0
	aj = gH
	ak = r
	al = c
	am = zf
	an = s
	ao = eG
	ap = zf
	aq = t
	goto f
jd:
	acd = m.Env.PyObject_SetItem(m, c, zd, eG)
	a = m.M
	ze = acd
	goto je
jf:
	zg = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < zg {
		goto dW
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = zh
	if zh != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dW:
	kr = 319
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		d1 = kr
		goto u
	}
	zi = 0
	zj = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[276])))
	acf = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[277])))
	acg = m.Env.PyDict_SetItem(m, cC, ace, acf)
	a = m.M
	if acg < zi {
		lc = zi
		goto T
	}
	zk = 0
	zl = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[289])))
	aci = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[179])))
	acj = m.Env.PyDict_SetItem(m, cC, ach, aci)
	a = m.M
	if acj < zk {
		lc = zk
		goto T
	}
	m1 = 0
	zm = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[219])))
	acl = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[277])))
	acm = m.Env.PyDict_SetItem(m, cC, ack, acl)
	a = m.M
	if acm < m1 {
		lc = m1
		goto T
	}
	hU = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[290])))
	aco = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[160])))
	acp = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[103])))
	acq = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[291])))
	cT = Fn8905(m, hU+773896, 2, acn, aco, acp, acq)
	a = m.M
	if cT == 0 {
		lc = m1
		goto T
	}
	acr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	acs = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(cT)+64)) = m2
	zn = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < zn {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = zn + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = cC
	hV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV + 1
	if hV == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV
	if hV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aU:
	eH = Fn8908(m, cT)
	a = m.M
	if eH == 0 {
		ld = kr
		le = r
		lf = cT
		lg = 0
		goto S
	}
	zo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < zo {
		goto dX
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = zp
	if zp != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dX:
	act = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acu = m.G10
	acv = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[293])))
	if act != acu {
		goto jh
	}
	acw = m.Env.PyDict_SetItem(m, c, zq, eH)
	a = m.M
	zr = acw
ji:
	if 0 <= zr {
		goto jj
	}
	zs = 0
	aj = kr
	ak = r
	al = c
	am = zs
	an = s
	ao = eH
	ap = zs
	aq = t
	goto f
jh:
	acx = m.Env.PyObject_SetItem(m, c, zq, eH)
	a = m.M
	zr = acx
	goto ji
jj:
	zt = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < zt {
		goto dY
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = zu
	if zu != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dY:
	ks = 341
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		d1 = ks
		goto u
	}
	zv = 0
	zw = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[276])))
	acz = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[277])))
	acA = m.Env.PyDict_SetItem(m, cU, acy, acz)
	a = m.M
	if acA < zv {
		pq = zv
		goto as
	}
	m3 = 0
	zx = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[219])))
	acC = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[294])))
	acD = m.Env.PyDict_SetItem(m, cU, acB, acC)
	a = m.M
	if acD < m3 {
		pq = m3
		goto as
	}
	hW = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[295])))
	acF = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[160])))
	acG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[103])))
	acH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[296])))
	dA = Fn8905(m, hW+773912, 2, acE, acF, acG, acH)
	a = m.M
	if dA == 0 {
		pq = m3
		goto as
	}
	acI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = cU
	hX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX + 1
	if hX == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX
	if hX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aV:
	eI = Fn8908(m, dA)
	a = m.M
	if eI == 0 {
		ld = ks
		le = r
		lf = dA
		lg = 0
		goto S
	}
	zy = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < zy {
		goto dZ
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = zz
	if zz != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dZ:
	acJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acK = m.G10
	acL = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[297])))
	if acJ != acK {
		goto jk
	}
	acM = m.Env.PyDict_SetItem(m, c, zA, eI)
	a = m.M
	zB = acM
jl:
	if 0 <= zB {
		goto jm
	}
	zC = 0
	aj = ks
	ak = r
	al = c
	am = zC
	an = s
	ao = eI
	ap = zC
	aq = t
	goto f
jk:
	acN = m.Env.PyObject_SetItem(m, c, zA, eI)
	a = m.M
	zB = acN
	goto jl
jm:
	zD = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < zD {
		goto d0
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = zE
	if zE != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d0:
	kt = 383
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		d1 = kt
		goto u
	}
	zF = 0
	zG = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[276])))
	acP = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[277])))
	acQ = m.Env.PyDict_SetItem(m, cV, acO, acP)
	a = m.M
	if acQ < zF {
		po = zF
		goto at
	}
	m4 = 0
	zH = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[219])))
	acS = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[277])))
	acT = m.Env.PyDict_SetItem(m, cV, acR, acS)
	a = m.M
	if acT < m4 {
		po = m4
		goto at
	}
	hY = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[298])))
	acV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[160])))
	acW = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[103])))
	acX = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[299])))
	eJ = Fn8905(m, hY+773928, 1, acU, acV, acW, acX)
	a = m.M
	if eJ == 0 {
		po = m4
		goto at
	}
	acY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = cV
	hZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hZ + 1
	if hZ == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hZ
	if hZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aW:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m5
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	eK = Fn8906(m, ac0, b+52, -2147483647, m5)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zI {
		goto d1
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zJ
	if zJ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d1:
	if eK == 0 {
		bR = kt
		bS = m5
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	ac1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac2 = m.G10
	ac3 = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[300])))
	if ac1 != ac2 {
		goto jn
	}
	ac4 = m.Env.PyDict_SetItem(m, c, zK, eK)
	a = m.M
	zL = ac4
jo:
	if 0 <= zL {
		goto jp
	}
	zM = 0
	aj = kt
	ak = r
	al = c
	am = zM
	an = s
	ao = eK
	ap = zM
	aq = t
	goto f
jn:
	ac5 = m.Env.PyObject_SetItem(m, c, zK, eK)
	a = m.M
	zL = ac5
	goto jo
jp:
	zN = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < zN {
		goto d2
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = zO
	if zO != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d2:
	h0 = 387
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		d1 = h0
		goto u
	}
	zP = 0
	zQ = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[276])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[277])))
	ac8 = m.Env.PyDict_SetItem(m, cD, ac6, ac7)
	a = m.M
	if !(zP <= ac8) {
		m6 = 0
		h = h0
		i = zP
		j = r
		g = c
		k = m6
		l = m6
		n = s
		o = cD
		p = m6
		q = t
		goto b
	}
	zR = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[219])))
	ada = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[277])))
	adb = m.Env.PyDict_SetItem(m, cD, ac9, ada)
	a = m.M
	if adb < 0 {
		goto cP
	}
	h1 = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[301])))
	add = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[160])))
	ade = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[103])))
	adf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[302])))
	dB = Fn8905(m, h1+773944, 2, adc, add, ade, adf)
	a = m.M
	if dB == 0 {
		goto cP
	}
	adg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = cD
	h2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < h2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = h2 + 1
	if h2 == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = h2
	if h2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aX:
	eL = Fn8908(m, dB)
	a = m.M
	if eL == 0 {
		pw = h0
		px = dB
		goto ap
	}
	zS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < zS {
		goto d3
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = zT
	if zT != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d3:
	adh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adi = m.G10
	adj = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[303])))
	if adh != adi {
		goto jq
	}
	adk = m.Env.PyDict_SetItem(m, c, zU, eL)
	a = m.M
	zV = adk
jr:
	if 0 <= zV {
		goto js
	}
	zW = 0
	aj = h0
	ak = r
	al = c
	am = zW
	an = s
	ao = eL
	ap = zW
	aq = t
	goto f
jq:
	adl = m.Env.PyObject_SetItem(m, c, zU, eL)
	a = m.M
	zV = adl
	goto jr
js:
	zX = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < zX {
		goto d4
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = zY
	if zY != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
d4:
	m7 = 394
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		d1 = m7
		goto u
	}
	zZ = 0
	z0 = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[219])))
	adn = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[162])))
	ado = m.Env.PyDict_SetItem(m, dC, adm, adn)
	a = m.M
	if ado < zZ {
		OK = zZ
		goto cQ
	}
	m8 = 0
	h3 = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[304])))
	adq = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[160])))
	adr = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[103])))
	ads = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[305])))
	cE = Fn8905(m, h3+773960, m8, adp, adq, adr, ads)
	a = m.M
	if cE == m8 {
		OK = m8
		goto cQ
	}
	adt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	adu = m.Env.PyList_Append(m, r, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = dC
	h4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = h4 + 1
	if h4 == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = h4
	if h4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aY:
	adv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adw = m.G10
	adx = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[306])))
	if adv != adw {
		goto jt
	}
	ady = m.Env.PyDict_SetItem(m, c, z1, cE)
	a = m.M
	z2 = ady
ju:
	if 0 <= z2 {
		goto jv
	}
	ku = 0
	h = m7
	i = cE
	j = r
	g = c
	k = ku
	l = ku
	n = s
	o = ku
	p = ku
	q = t
	goto b
jt:
	adz = m.Env.PyObject_SetItem(m, c, z1, cE)
	a = m.M
	z2 = adz
	goto ju
jv:
	z3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < z3 {
		goto d5
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = z4
	if z4 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
d5:
	z5 = 0
	adA = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[184])))
	dD = Fn8902(m, t, adB, s, c, z5)
	a = m.M
	if dD == 0 {
		bR = 171
		bS = z5
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	adC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	Fn8909(m, r, dD)
	a = m.M
	z6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z6 {
		goto d6
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = z7
	if z7 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d6:
	z8 = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[103])))
	adE = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[184])))
	adF = m.Env.PyDict_SetItem(m, adD, adE, dD)
	a = m.M
	if !(0 <= adF) {
		h5 = 0
		h = 171
		i = dD
		j = h5
		g = c
		k = h5
		l = h5
		n = s
		o = h5
		p = h5
		q = t
		goto b
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < z9 {
		goto d7
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Aa
	if Aa != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d7:
	Ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ab {
		goto d8
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Ac
	if Ac != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d8:
	Ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Ad {
		goto d9
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Ae
	if Ae != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d9:
	Af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Af {
		goto ea
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Ag
	if Ag != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ea:
	adG = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[184])))
	gI = Fn8897(m, adH)
	a = m.M
	if gI == 0 {
		e = 399
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gI
	Ah = 399
	a9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a9 == 0 {
		la = Ah
		lb = gI
		goto U
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Ai {
		goto eb
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Aj
	if Aj != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
eb:
	Ak = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Ak {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ak + 1
jw:
	aY = Fn8899(m, a9)
	a = m.M
	if aY == 0 {
		pk = Ah
		k9 = a9
		goto au
	}
	Al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Al {
		goto ec
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Am
	if Am != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ec:
	m9 = 0
	h6 = 399
	bJ = Fn8903(m, m9, aY)
	a = m.M
	if bJ == m9 {
		OD = h6
		OE = m9
		OF = aY
		OG = a9
		goto cZ
	}
	na = 0
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[186])))
	adI = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[160])))
	aJ = Fn8901(m, bJ, aY, Ao, Ao, na, adI)
	a = m.M
	if aJ == na {
		Oy = h6
		Oz = na
		OA = aY
		OB = bJ
		OC = a9
		goto c0
	}
	if aY == a9 {
		goto jx
	}
	Ap = 0
	adJ = m.G1
	adK = m.Env.PyDict_SetItemString(m, aJ, adJ+79956, a9)
	a = m.M
	if adK < Ap {
		bR = h6
		bS = aJ
		bT = Ap
		bU = aY
		bV = bJ
		bW = a9
		goto n
	}
jx:
	Aq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Aq {
		goto ed
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ar
	if Ar != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ed:
	As = 0
	cF = m.Env.PySet_New(m, As)
	a = m.M
	if cF == 0 {
		je = 400
		jf = aJ
		jg = aY
		jh = bJ
		ji = As
		goto J
	}
	At = 0
	adL = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[307])))
	adN = m.Env.PySet_Add(m, cF, adM)
	a = m.M
	if adN < At {
		Ox = At
		goto c1
	}
	Au = 0
	adO = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[308])))
	adQ = m.Env.PySet_Add(m, cF, adP)
	a = m.M
	if adQ < Au {
		Ox = Au
		goto c1
	}
	adR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	adS = m.G10
	adT = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[232])))
	if adR != adS {
		goto jy
	}
	adU = m.Env.PyDict_SetItem(m, aJ, Av, cF)
	a = m.M
	Aw = adU
jz:
	if 0 <= Aw {
		goto jA
	}
	nb = 0
	G = 400
	H = aJ
	I = aY
	J = nb
	K = bJ
	L = nb
	N = nb
	O = cF
	goto d
jy:
	adV = m.Env.PyObject_SetItem(m, aJ, Av, cF)
	a = m.M
	Aw = adV
	goto jz
jA:
	Ax = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ax {
		goto ee
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Ay
	if Ay != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ee:
	adW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	adX = m.G10
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[106])))
	AB = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[242])))
	if adW != adX {
		goto jB
	}
	adY = m.Env.PyDict_SetItem(m, aJ, AB, AA)
	a = m.M
	AC = adY
jC:
	AD = 0
	if AD <= AC {
		goto jD
	}
	nc = 0
	G = 402
	H = aJ
	I = aY
	J = nc
	K = bJ
	L = nc
	N = AD
	O = nc
	goto d
jB:
	adZ = m.Env.PyObject_SetItem(m, aJ, AB, AA)
	a = m.M
	AC = adZ
	goto jC
jD:
	nd = 0
	ad0 = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[186])))
	eM = Fn8902(m, bJ, ad1, aY, aJ, nd)
	a = m.M
	if eM == nd {
		je = h6
		jf = aJ
		jg = aY
		jh = bJ
		ji = nd
		goto J
	}
	ad2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	AE = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[103])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[186])))
	ad5 = m.Env.PyDict_SetItem(m, ad3, ad4, eM)
	a = m.M
	if !(0 <= ad5) {
		ne = 0
		G = h6
		H = aJ
		I = aY
		J = ne
		K = bJ
		L = ne
		N = ne
		O = eM
		goto d
	}
	AF = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < AF {
		goto ef
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = AG
	if AG != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ef:
	AH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < AH {
		goto eg
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = AI
	if AI != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eg:
	AJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < AJ {
		goto eh
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = AK
	if AK != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
eh:
	AL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < AL {
		goto ei
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = AM
	if AM != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ei:
	ad6 = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[186])))
	gJ = Fn8897(m, ad7)
	a = m.M
	if gJ == 0 {
		e = 405
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	AN = 0
	AO = 405
	ba = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ba == 0 {
		kv = 0
		v = AO
		w = gJ
		x = kv
		y = kv
		z = kv
		A = kv
		B = AN
		goto c
	}
	AP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < AP {
		goto ej
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = AQ
	if AQ != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ej:
	AR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AR {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = AR + 1
jE:
	aE = Fn8899(m, ba)
	a = m.M
	if aE == 0 {
		pd = AO
		pe = ba
		pf = AN
		goto av
	}
	AS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AS {
		goto ek
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = AT
	if AT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ek:
	AU = 0
	aZ = Fn8903(m, AU, aE)
	a = m.M
	if aZ == 0 {
		lm = 405
		ln = aE
		lo = AU
		lp = 0
		lq = ba
		goto Q
	}
	AV = 0
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[188])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[160])))
	U = Fn8901(m, aZ, aE, AX, AX, AV, ad8)
	a = m.M
	if U == 0 {
		h7 = 0
		h = 405
		i = aE
		j = AV
		g = aZ
		k = h7
		l = h7
		n = ba
		o = h7
		p = h7
		q = h7
		goto b
	}
	if aE == ba {
		goto jF
	}
	AY = 0
	ad9 = m.G1
	aea = m.Env.PyDict_SetItemString(m, U, ad9+79956, ba)
	a = m.M
	if !(AY <= aea) {
		bR = 405
		bS = aE
		bT = AY
		bU = aZ
		bV = ba
		bW = U
		goto n
	}
jF:
	AZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AZ {
		goto el
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = A0
	if A0 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
el:
	aeb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aec = m.G10
	aed = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aed)+uint32(_consts[234])))
	if aeb != aec {
		goto jG
	}
	aee = m.G12
	aef = m.Env.PyDict_SetItem(m, U, A1, aee)
	a = m.M
	A2 = aef
jH:
	A3 = 0
	if A3 <= A2 {
		goto jI
	}
	pb = 406
	pc = A3
	goto aw
jG:
	aeg = m.G12
	aeh = m.Env.PyObject_SetItem(m, U, A1, aeg)
	a = m.M
	A2 = aeh
	goto jH
jI:
	aei = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aej = m.G10
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[111])))
	A6 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[240])))
	if aei != aej {
		goto jJ
	}
	aek = m.Env.PyDict_SetItem(m, U, A6, A5)
	a = m.M
	A7 = aek
jK:
	A8 = 0
	if A8 <= A7 {
		goto jL
	}
	pb = 408
	pc = A8
	goto aw
jJ:
	ael = m.Env.PyObject_SetItem(m, U, A6, A5)
	a = m.M
	A7 = ael
	goto jK
jL:
	nf = 0
	ng = 409
	cW = m.Env.PySet_New(m, nf)
	a = m.M
	if cW == nf {
		je = ng
		jf = aE
		jg = aZ
		jh = nf
		ji = U
		goto J
	}
	A9 = 0
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[169])))
	aeo = m.Env.PySet_Add(m, cW, aen)
	a = m.M
	if !(A9 <= aeo) {
		kw = 0
		h = ng
		i = aE
		j = A9
		g = aZ
		k = kw
		l = kw
		n = cW
		o = kw
		p = kw
		q = U
		goto b
	}
	aep = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aeq = m.G10
	aer = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[231])))
	if aep != aeq {
		goto jM
	}
	aes = m.Env.PyDict_SetItem(m, U, Ba, cW)
	a = m.M
	Bb = aes
jN:
	if 0 <= Bb {
		goto jO
	}
	nh = 0
	G = ng
	H = aE
	I = aZ
	J = nh
	K = cW
	L = nh
	N = nh
	O = U
	goto d
jM:
	aet = m.Env.PyObject_SetItem(m, U, Ba, cW)
	a = m.M
	Bb = aet
	goto jN
jO:
	Bc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Bc {
		goto em
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Bd
	if Bd != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
em:
	kx = 411
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		pb = kx
		pc = 0
		goto aw
	}
	Be = 0
	Bf = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[276])))
	aev = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[277])))
	aew = m.Env.PyDict_SetItem(m, cX, aeu, aev)
	a = m.M
	if aew < Be {
		pa = Be
		goto ax
	}
	ni = 0
	Bg = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[219])))
	aey = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[277])))
	aez = m.Env.PyDict_SetItem(m, cX, aex, aey)
	a = m.M
	if aez < ni {
		pa = ni
		goto ax
	}
	h8 = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[309])))
	aeB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[160])))
	aeC = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[103])))
	aeD = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[310])))
	eN = Fn8905(m, h8+773976, 1, aeA, aeB, aeC, aeD)
	a = m.M
	if eN == 0 {
		pa = ni
		goto ax
	}
	aeE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = cX
	h9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < h9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = h9 + 1
	if h9 == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = h9
	if h9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aZ:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nj
	aeF = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = Fn8906(m, aeG, b+52, -2147483647, nj)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Bh {
		goto en
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Bi
	if Bi != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
en:
	if eO == 0 {
		je = kx
		jf = aE
		jg = aZ
		jh = nj
		ji = U
		goto J
	}
	aeH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aeI = m.G10
	aeJ = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(aeJ)+uint32(_consts[300])))
	if aeH != aeI {
		goto jP
	}
	aeK = m.Env.PyDict_SetItem(m, U, Bj, eO)
	a = m.M
	Bk = aeK
jQ:
	if 0 <= Bk {
		goto jR
	}
	nk = 0
	G = kx
	H = aE
	I = aZ
	J = nk
	K = eO
	L = nk
	N = nk
	O = U
	goto d
jP:
	aeL = m.Env.PyObject_SetItem(m, U, Bj, eO)
	a = m.M
	Bk = aeL
	goto jQ
jR:
	Bl = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Bl {
		goto eo
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Bm
	if Bm != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
eo:
	Bn = 0
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[188])))
	eP = Fn8902(m, aZ, aeN, aE, U, Bn)
	a = m.M
	if eP == 0 {
		je = 405
		jf = aE
		jg = aZ
		jh = Bn
		ji = U
		goto J
	}
	aeO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	Bo = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[103])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[188])))
	aeR = m.Env.PyDict_SetItem(m, aeP, aeQ, eP)
	a = m.M
	if !(0 <= aeR) {
		nl = 0
		G = 405
		H = aE
		I = aZ
		J = nl
		K = eP
		L = nl
		N = nl
		O = U
		goto d
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Bp {
		goto ep
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Bq
	if Bq != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ep:
	Br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Br {
		goto eq
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Bs
	if Bs != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eq:
	Bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Bt {
		goto er
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Bu
	if Bu != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
er:
	Bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bv {
		goto es
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bw
	if Bw != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
es:
	aeS = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[184])))
	gK = Fn8897(m, aeT)
	a = m.M
	if gK == 0 {
		e = 416
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gK
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bb == 0 {
		On = 416
		Oo = gK
		goto c3
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Bx {
		goto et
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = By
	if By != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
et:
	Bz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Bz {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = Bz + 1
jS:
	ky = 416
	a0 = Fn8899(m, bb)
	a = m.M
	if a0 == 0 {
		nm = 0
		Oj = ky
		o9 = bb
		Ok = nm
		Ol = nm
		Om = nm
		goto c4
	}
	BA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < BA {
		goto eu
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = BB
	if BB != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eu:
	BC = 0
	bK = Fn8903(m, BC, a0)
	a = m.M
	if bK == 0 {
		nn = 0
		v = ky
		w = bb
		x = nn
		y = BC
		z = nn
		A = nn
		B = a0
		goto c
	}
	BD = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[187])))
	aeU = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[160])))
	az = Fn8901(m, bK, a0, BF, BF, BD, aeU)
	a = m.M
	if az == 0 {
		ia = 0
		h = ky
		i = bK
		j = BD
		g = bb
		k = ia
		l = ia
		n = ia
		o = ia
		p = ia
		q = a0
		goto b
	}
	if a0 == bb {
		goto jT
	}
	aeV = m.G1
	aeW = m.Env.PyDict_SetItemString(m, az, aeV+79956, bb)
	a = m.M
	if aeW < 0 {
		Og = ky
		Oh = bb
		goto c5
	}
jT:
	BG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < BG {
		goto ev
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = BH
	if BH != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ev:
	BI = 0
	cY = m.Env.PySet_New(m, BI)
	a = m.M
	if cY == 0 {
		fL = 417
		fM = bK
		fN = BI
		fO = 0
		fP = az
		fQ = a0
		goto v
	}
	BJ = 0
	BK = 417
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[311])))
	aeZ = m.Env.PySet_Add(m, cY, aeY)
	a = m.M
	if aeZ < BJ {
		bR = BK
		bS = bK
		bT = BJ
		bU = cY
		bV = az
		bW = a0
		goto n
	}
	ae0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ae1 = m.G10
	ae2 = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[232])))
	if ae0 != ae1 {
		goto jU
	}
	ae3 = m.Env.PyDict_SetItem(m, az, BL, cY)
	a = m.M
	BM = ae3
jV:
	if BM < 0 {
		Og = BK
		Oh = cY
		goto c5
	}
	BN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < BN {
		goto ew
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = BO
	if BO != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ew:
	ae5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ae6 = m.G10
	ae7 = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[236])))
	if ae5 != ae6 {
		goto jW
	}
	ae8 = m.G11
	ae9 = m.Env.PyDict_SetItem(m, az, BP, ae8)
	a = m.M
	BQ = ae9
jX:
	BR = 0
	if BR <= BQ {
		goto jY
	}
	fL = 418
	fM = bK
	fN = BR
	fO = 0
	fP = az
	fQ = a0
	goto v
jU:
	ae4 = m.Env.PyObject_SetItem(m, az, BL, cY)
	a = m.M
	BM = ae4
	goto jV
jW:
	afa = m.G11
	afb = m.Env.PyObject_SetItem(m, az, BP, afa)
	a = m.M
	BQ = afb
	goto jX
jY:
	afc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	afd = m.G10
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[106])))
	BU = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[242])))
	if afc != afd {
		goto jZ
	}
	afe = m.Env.PyDict_SetItem(m, az, BU, BT)
	a = m.M
	BV = afe
j0:
	BW = 0
	if BW <= BV {
		goto j1
	}
	fL = 420
	fM = bK
	fN = BW
	fO = 0
	fP = az
	fQ = a0
	goto v
jZ:
	aff = m.Env.PyObject_SetItem(m, az, BU, BT)
	a = m.M
	BV = aff
	goto j0
j1:
	BX = 0
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[187])))
	eQ = Fn8902(m, bK, afh, a0, az, BX)
	a = m.M
	if eQ == 0 {
		fL = 416
		fM = bK
		fN = BX
		fO = 0
		fP = az
		fQ = a0
		goto v
	}
	afi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	BY = 0
	BZ = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[103])))
	afk = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[187])))
	afl = m.Env.PyDict_SetItem(m, afj, afk, eQ)
	a = m.M
	if !(BY <= afl) {
		o3 = 416
		o4 = bK
		o5 = eQ
		o6 = az
		o7 = BY
		o8 = a0
		goto ay
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < B0 {
		goto ex
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = B1
	if B1 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ex:
	B2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < B2 {
		goto ey
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = B3
	if B3 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ey:
	B4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < B4 {
		goto ez
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = B5
	if B5 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ez:
	B6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < B6 {
		goto eA
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = B7
	if B7 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
eA:
	afm = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[184])))
	gL = Fn8897(m, afn)
	a = m.M
	if gL == 0 {
		e = 423
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a1 == 0 {
		bY = 423
		bZ = 0
		b0 = gL
		goto l
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < B8 {
		goto eB
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = B9
	if B9 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
eB:
	Ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Ca {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = Ca + 1
j2:
	no = 423
	S = Fn8899(m, a1)
	a = m.M
	if S == 0 {
		np = 0
		fL = no
		fM = a1
		fN = np
		fO = np
		fP = np
		fQ = a1
		goto v
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Cb {
		goto eC
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Cc
	if Cc != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eC:
	X = Fn8903(m, 0, S)
	a = m.M
	if X == 0 {
		Cd = 0
		lm = no
		ln = a1
		lo = Cd
		lp = Cd
		lq = S
		goto Q
	}
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[312])))
	afo = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[160])))
	C = Fn8901(m, X, S, Cf, Cf, 0, afo)
	a = m.M
	if C == 0 {
		Cg = 0
		fL = no
		fM = a1
		fN = Cg
		fO = Cg
		fP = S
		fQ = X
		goto v
	}
	if S == a1 {
		goto j3
	}
	Ch = 0
	afp = m.G1
	afq = m.Env.PyDict_SetItemString(m, C, afp+79956, a1)
	a = m.M
	if !(Ch <= afq) {
		o3 = 423
		o4 = a1
		o5 = C
		o6 = S
		o7 = Ch
		o8 = X
		goto ay
	}
j3:
	Ci = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Ci {
		goto eD
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Cj
	if Cj != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eD:
	kz = 0
	as = m.Env.PyList_New(m, kz)
	a = m.M
	if as == 0 {
		pF = 423
		pG = kz
		pH = C
		pI = 0
		pJ = S
		pK = X
		goto al
	}
	kA = 424
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[184])))
	dE = Fn8897(m, afs)
	a = m.M
	if dE == 0 {
		bR = kA
		bS = as
		bT = kz
		bU = C
		bV = S
		bW = X
		goto n
	}
	aft = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[242])))
	afu = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Cl = *(*int32)(unsafe.Add(a, uint32(afu)+72))
	if Cl == 0 {
		goto j4
	}
	afv = m.T0[Cl].(func(*base.Module, int32, int32) int32)(m, dE, Ck)
	a = m.M
	eR = afv
j5:
	if eR != 0 {
		goto j6
	}
	fA = kA
	fB = as
	fC = kz
	fD = C
	fE = dE
	fF = S
	fG = 0
	fH = X
	goto y
j4:
	afw = m.Env.PyObject_GetAttr(m, dE, Ck)
	a = m.M
	eR = afw
	goto j5
j6:
	Cm = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Cm {
		goto eE
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Cn
	if Cn != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
eE:
	afx = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[313])))
	eS = m.Env.PyNumber_Add(m, eR, afy)
	a = m.M
	if eS == 0 {
		kB = 0
		h = kA
		i = as
		j = eR
		g = C
		k = kB
		l = kB
		n = S
		o = kB
		p = kB
		q = X
		goto b
	}
	Co = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Co {
		goto eF
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Cp
	if Cp != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
eF:
	afz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	afA = m.G10
	afB = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[242])))
	if afz != afA {
		goto j7
	}
	afC = m.Env.PyDict_SetItem(m, C, Cq, eS)
	a = m.M
	Cr = afC
j8:
	if 0 <= Cr {
		goto j9
	}
	k0 = kA
	k1 = as
	k2 = C
	k3 = eS
	k4 = S
	k5 = X
	goto V
j7:
	afD = m.Env.PyObject_SetItem(m, C, Cq, eS)
	a = m.M
	Cr = afD
	goto j8
j9:
	Cs = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < Cs {
		goto eG
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = Ct
	if Ct != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
eG:
	kC = 426
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		kZ = kC
		goto W
	}
	Cu = 0
	afE = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[314])))
	afG = m.G5
	afH = m.Env.PyDict_SetItem(m, cG, afF, afG)
	a = m.M
	if afH < Cu {
		goto c6
	}
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		goto c6
	}
	Cv = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[314])))
	afJ = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[315])))
	afK = m.Env.PyDict_SetItem(m, ce, afI, afJ)
	a = m.M
	if afK < 0 {
		goto X
	}
	Cw = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[316])))
	afM = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[127])))
	afN = m.Env.PyDict_SetItem(m, ce, afL, afM)
	a = m.M
	if afN < 0 {
		goto X
	}
	Cx = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[317])))
	afP = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[127])))
	afQ = m.Env.PyDict_SetItem(m, ce, afO, afP)
	a = m.M
	if afQ < 0 {
		goto X
	}
	ib = m.G1
	Cy = 0
	afR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[318])))
	afS = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[160])))
	afT = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[103])))
	afU = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[319])))
	cf = Fn8905(m, ib+773992, Cy, afR, afS, afT, afU)
	a = m.M
	if cf == Cy {
		goto X
	}
	afV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	afW = m.Env.PyList_Append(m, as, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+68)) = cG
	Cz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Cz {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = Cz + 1
ka:
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = ce
	CA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < CA {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = CA + 1
kb:
	CB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < CB {
		goto eH
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = CC
	if CC != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eH:
	CD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < CD {
		goto eI
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = CE
	if CE != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eI:
	afX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	afY = m.G10
	afZ = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[251])))
	if afX != afY {
		goto kc
	}
	af0 = m.Env.PyDict_SetItem(m, C, CF, cf)
	a = m.M
	CG = af0
kd:
	if 0 <= CG {
		goto ke
	}
	CH = 0
	G = kC
	H = as
	I = C
	J = CH
	K = S
	L = cf
	N = CH
	O = X
	goto d
kc:
	af1 = m.Env.PyObject_SetItem(m, C, CF, cf)
	a = m.M
	CG = af1
	goto kd
ke:
	CI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < CI {
		goto eJ
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = CJ
	if CJ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
eJ:
	kD = 430
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		kZ = kD
		goto W
	}
	CK = 0
	CL = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[243])))
	af3 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[162])))
	af4 = m.Env.PyDict_SetItem(m, cZ, af2, af3)
	a = m.M
	if af4 < CK {
		o1 = CK
		goto az
	}
	nq = 0
	CM = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[219])))
	af6 = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[281])))
	af7 = m.Env.PyDict_SetItem(m, cZ, af5, af6)
	a = m.M
	if af7 < nq {
		o1 = nq
		goto az
	}
	ic = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[320])))
	af9 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[160])))
	aga = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[103])))
	agb = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[321])))
	eT = Fn8905(m, ic+774008, 1, af8, af9, aga, agb)
	a = m.M
	if eT == 0 {
		o1 = nq
		goto az
	}
	agc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = cZ
	id = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < id {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = id + 1
	if id == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = id
	if id != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
a0:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nr
	agd = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	eU = Fn8906(m, age, b+52, -2147483647, nr)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < CN {
		goto eK
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = CO
	if CO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
eK:
	if eU == 0 {
		bR = kD
		bS = as
		bT = nr
		bU = C
		bV = S
		bW = X
		goto n
	}
	agf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agg = m.G10
	agh = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[285])))
	if agf != agg {
		goto kf
	}
	agi = m.Env.PyDict_SetItem(m, C, CP, eU)
	a = m.M
	CQ = agi
kg:
	if 0 <= CQ {
		goto kh
	}
	CR = 0
	G = kD
	H = as
	I = C
	J = CR
	K = S
	L = eU
	N = CR
	O = X
	goto d
kf:
	agj = m.Env.PyObject_SetItem(m, C, CP, eU)
	a = m.M
	CQ = agj
	goto kg
kh:
	CS = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < CS {
		goto eL
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = CT
	if CT != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
eL:
	kE = 434
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		kZ = kE
		goto W
	}
	CU = 0
	CV = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[276])))
	agl = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[277])))
	agm = m.Env.PyDict_SetItem(m, cH, agk, agl)
	a = m.M
	if agm < CU {
		kY = CU
		goto Y
	}
	CW = 0
	CX = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[289])))
	ago = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[179])))
	agp = m.Env.PyDict_SetItem(m, cH, agn, ago)
	a = m.M
	if agp < CW {
		kY = CW
		goto Y
	}
	ns = 0
	CY = m.G1
	agq = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[219])))
	agr = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[277])))
	ags = m.Env.PyDict_SetItem(m, cH, agq, agr)
	a = m.M
	if ags < ns {
		kY = ns
		goto Y
	}
	ie = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[322])))
	agu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[160])))
	agv = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[103])))
	agw = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[323])))
	cI = Fn8905(m, ie+774024, 2, agt, agu, agv, agw)
	a = m.M
	if cI == 0 {
		kY = ns
		goto Y
	}
	agx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	agy = m.Env.PyList_Append(m, as, cI)
	a = m.M
	agz = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = nt
	CZ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < CZ {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = CZ + 1
ki:
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = cH
	ig = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ig {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ig + 1
	if ig == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ig
	if ig != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a1:
	eV = Fn8908(m, cI)
	a = m.M
	if eV == 0 {
		Od = kE
		Oe = cI
		goto c7
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < C0 {
		goto eM
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = C1
	if C1 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eM:
	agA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agB = m.G10
	agC = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(agC)+uint32(_consts[293])))
	if agA != agB {
		goto kj
	}
	agD = m.Env.PyDict_SetItem(m, C, C2, eV)
	a = m.M
	C3 = agD
kk:
	if 0 <= C3 {
		goto kl
	}
	C4 = 0
	G = kE
	H = as
	I = C
	J = C4
	K = S
	L = eV
	N = C4
	O = X
	goto d
kj:
	agE = m.Env.PyObject_SetItem(m, C, C2, eV)
	a = m.M
	C3 = agE
	goto kk
kl:
	C5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < C5 {
		goto eN
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = C6
	if C6 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
eN:
	kF = 438
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		kZ = kF
		goto W
	}
	C7 = 0
	C8 = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[274])))
	agG = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[275])))
	agH = m.Env.PyDict_SetItem(m, cg, agF, agG)
	a = m.M
	if agH < C7 {
		jd = C7
		goto K
	}
	C9 = 0
	Da = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[243])))
	agJ = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[162])))
	agK = m.Env.PyDict_SetItem(m, cg, agI, agJ)
	a = m.M
	if agK < C9 {
		jd = C9
		goto K
	}
	Db = 0
	Dc = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[276])))
	agM = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[277])))
	agN = m.Env.PyDict_SetItem(m, cg, agL, agM)
	a = m.M
	if agN < Db {
		jd = Db
		goto K
	}
	nu = 0
	Dd = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[219])))
	agP = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[324])))
	agQ = m.Env.PyDict_SetItem(m, cg, agO, agP)
	a = m.M
	if agQ < nu {
		jd = nu
		goto K
	}
	ih = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[325])))
	agS = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[160])))
	agT = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[103])))
	agU = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[326])))
	dF = Fn8905(m, ih+774040, 2, agR, agS, agT, agU)
	a = m.M
	if dF == 0 {
		jd = nu
		goto K
	}
	agV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = cg
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii + 1
	if ii == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii
	if ii != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a2:
	eW = Fn8908(m, dF)
	a = m.M
	if eW == 0 {
		Od = kF
		Oe = dF
		goto c7
	}
	De = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < De {
		goto eO
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Df
	if Df != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eO:
	agW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agX = m.G10
	agY = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(agY)+uint32(_consts[280])))
	if agW != agX {
		goto km
	}
	agZ = m.Env.PyDict_SetItem(m, C, Dg, eW)
	a = m.M
	Dh = agZ
kn:
	if 0 <= Dh {
		goto ko
	}
	Di = 0
	G = kF
	H = as
	I = C
	J = Di
	K = S
	L = eW
	N = Di
	O = X
	goto d
km:
	ag0 = m.Env.PyObject_SetItem(m, C, Dg, eW)
	a = m.M
	Dh = ag0
	goto kn
ko:
	Dj = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Dj {
		goto eP
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Dk
	if Dk != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
eP:
	Dl = 0
	ag1 = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[312])))
	dG = Fn8902(m, X, ag2, S, C, Dl)
	a = m.M
	if dG == 0 {
		bR = 423
		bS = as
		bT = Dl
		bU = C
		bV = S
		bW = X
		goto n
	}
	ag3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	Fn8909(m, as, dG)
	a = m.M
	Dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Dm {
		goto eQ
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Dn
	if Dn != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
eQ:
	Do = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[103])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[312])))
	ag6 = m.Env.PyDict_SetItem(m, ag4, ag5, dG)
	a = m.M
	if !(0 <= ag6) {
		Dp = 0
		v = 423
		w = C
		x = Dp
		y = S
		z = dG
		A = Dp
		B = X
		goto c
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Dq {
		goto eR
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Dr
	if Dr != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
eR:
	Ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Ds {
		goto eS
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Dt
	if Dt != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
eS:
	Du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Du {
		goto eT
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Dv
	if Dv != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
eT:
	Dw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Dw {
		goto eU
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Dx
	if Dx != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
eU:
	ag7 = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[312])))
	gM = Fn8897(m, ag8)
	a = m.M
	if gM == 0 {
		e = 487
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	Dy = 487
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bc == 0 {
		la = Dy
		lb = gM
		goto U
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Dz {
		goto eV
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = DA
	if DA != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
eV:
	DB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DB {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = DB + 1
kp:
	aK = Fn8899(m, bc)
	a = m.M
	if aK == 0 {
		pk = Dy
		k9 = bc
		goto au
	}
	DC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DC {
		goto eW
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = DD
	if DD != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eW:
	nv = 0
	ij = 487
	bd = Fn8903(m, nv, aK)
	a = m.M
	if bd == nv {
		OD = ij
		OE = nv
		OF = aK
		OG = bc
		goto cZ
	}
	nw = 0
	DE = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[194])))
	ag9 = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[160])))
	at = Fn8901(m, bd, aK, DF, DF, nw, ag9)
	a = m.M
	if at == nw {
		Oy = ij
		Oz = nw
		OA = aK
		OB = bd
		OC = bc
		goto c0
	}
	if aK == bc {
		goto kq
	}
	DG = 0
	aha = m.G1
	ahb = m.Env.PyDict_SetItemString(m, at, aha+79956, bc)
	a = m.M
	if ahb < DG {
		N9 = ij
		Oa = DG
		Ob = bc
		goto c8
	}
kq:
	DH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DH {
		goto eX
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = DI
	if DI != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eX:
	DJ = 0
	aL = m.Env.PySet_New(m, DJ)
	a = m.M
	if aL == 0 {
		nx = 0
		aj = 489
		ak = DJ
		al = aK
		am = nx
		an = bd
		ao = at
		ap = nx
		aq = nx
		goto f
	}
	DK = 0
	ahc = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[327])))
	ahe = m.Env.PySet_Add(m, aL, ahd)
	a = m.M
	if ahe < DK {
		fz = DK
		goto z
	}
	DL = 0
	ahf = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[328])))
	ahh = m.Env.PySet_Add(m, aL, ahg)
	a = m.M
	if ahh < DL {
		fz = DL
		goto z
	}
	DM = 0
	ahi = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[329])))
	ahk = m.Env.PySet_Add(m, aL, ahj)
	a = m.M
	if ahk < DM {
		fz = DM
		goto z
	}
	DN = 0
	ahl = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[330])))
	ahn = m.Env.PySet_Add(m, aL, ahm)
	a = m.M
	if ahn < DN {
		fz = DN
		goto z
	}
	DO = 0
	aho = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[331])))
	ahq = m.Env.PySet_Add(m, aL, ahp)
	a = m.M
	if ahq < DO {
		fz = DO
		goto z
	}
	DP = 0
	ahr = m.G1
	ahs = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[332])))
	aht = m.Env.PySet_Add(m, aL, ahs)
	a = m.M
	if aht < DP {
		fz = DP
		goto z
	}
	DQ = 0
	ahu = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[333])))
	ahw = m.Env.PySet_Add(m, aL, ahv)
	a = m.M
	if ahw < DQ {
		fz = DQ
		goto z
	}
	DR = 0
	ahx = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[334])))
	ahz = m.Env.PySet_Add(m, aL, ahy)
	a = m.M
	if !(DR <= ahz) {
		oO = 489
		oP = DR
		oQ = aK
		oR = bd
		oS = at
		oT = aL
		goto aB
	}
	ahA = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[335])))
	ahC = m.Env.PySet_Add(m, aL, ahB)
	a = m.M
	if !(0 <= ahC) {
		ab = 489
		ac = aK
		ad = bd
		ae = at
		af = aL
		goto e
	}
	ahD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahE = m.G10
	ahF = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[232])))
	if ahD != ahE {
		goto kr
	}
	ahG = m.Env.PyDict_SetItem(m, at, DS, aL)
	a = m.M
	DT = ahG
ks:
	DU = 0
	if DU <= DT {
		goto kt
	}
	v = 488
	w = aK
	x = 0
	y = bd
	z = at
	A = DU
	B = aL
	goto c
kr:
	ahH = m.Env.PyObject_SetItem(m, at, DS, aL)
	a = m.M
	DT = ahH
	goto ks
kt:
	DV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < DV {
		goto eY
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = DW
	if DW != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eY:
	ahI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahJ = m.G10
	ahK = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[235])))
	if ahI != ahJ {
		goto ku
	}
	ahL = m.G12
	ahM = m.Env.PyDict_SetItem(m, at, DX, ahL)
	a = m.M
	DY = ahM
kv:
	DZ = 0
	if DZ <= DY {
		goto kw
	}
	oU = 499
	oV = aK
	oW = bd
	oX = at
	oY = DZ
	goto aA
ku:
	ahN = m.G12
	ahO = m.Env.PyObject_SetItem(m, at, DX, ahN)
	a = m.M
	DY = ahO
	goto kv
kw:
	ahP = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahQ = m.G10
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[106])))
	D2 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[242])))
	if ahP != ahQ {
		goto kx
	}
	ahR = m.Env.PyDict_SetItem(m, at, D2, D1)
	a = m.M
	D3 = ahR
ky:
	D4 = 0
	if D4 <= D3 {
		goto kz
	}
	oU = 501
	oV = aK
	oW = bd
	oX = at
	oY = D4
	goto aA
kx:
	ahS = m.Env.PyObject_SetItem(m, at, D2, D1)
	a = m.M
	D3 = ahS
	goto ky
kz:
	ny = 0
	ahT = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[194])))
	eX = Fn8902(m, bd, ahU, aK, at, ny)
	a = m.M
	if eX == ny {
		ab = ij
		ac = aK
		ad = bd
		ae = at
		af = ny
		goto e
	}
	ahV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	D5 = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[103])))
	ahX = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[194])))
	ahY = m.Env.PyDict_SetItem(m, ahW, ahX, eX)
	a = m.M
	if !(0 <= ahY) {
		D6 = 0
		v = ij
		w = aK
		x = D6
		y = bd
		z = at
		A = D6
		B = eX
		goto c
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < D7 {
		goto eZ
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = D8
	if D8 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
eZ:
	D9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < D9 {
		goto e0
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ea
	if Ea != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
e0:
	Eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Eb {
		goto e1
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Ec
	if Ec != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
e1:
	Ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ed {
		goto e2
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Ee
	if Ee != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
e2:
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[184])))
	gN = Fn8897(m, ah0)
	a = m.M
	if gN == 0 {
		e = 504
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	nz = 0
	Ef = 504
	be = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if be == nz {
		N4 = Ef
		N5 = gN
		N6 = nz
		goto c9
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Eg {
		goto e3
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Eh
	if Eh != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
e3:
	Ei = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ei {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = Ei + 1
kA:
	aQ = Fn8899(m, be)
	a = m.M
	if aQ == 0 {
		pd = Ef
		pe = be
		pf = nz
		goto av
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ej {
		goto e4
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ek
	if Ek != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
e4:
	El = 0
	bF = Fn8903(m, El, aQ)
	a = m.M
	if bF == 0 {
		NZ = 504
		N0 = be
		N1 = aQ
		N2 = El
		goto da
	}
	Em = 0
	kG = 504
	En = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[195])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[160])))
	aF = Fn8901(m, bF, aQ, Eo, Eo, Em, ah1)
	a = m.M
	if aF == 0 {
		nA = 0
		aj = kG
		ak = Em
		al = bF
		am = nA
		an = be
		ao = aQ
		ap = nA
		aq = nA
		goto f
	}
	if aQ == be {
		goto kB
	}
	Ep = 0
	ah2 = m.G1
	ah3 = m.Env.PyDict_SetItemString(m, aF, ah2+79956, be)
	a = m.M
	if ah3 < Ep {
		oO = kG
		oP = Ep
		oQ = bF
		oR = be
		oS = aQ
		oT = aF
		goto aB
	}
kB:
	Eq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Eq {
		goto e5
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Er
	if Er != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
e5:
	Es = 0
	cc = m.Env.PySet_New(m, Es)
	a = m.M
	if cc != 0 {
		goto kC
	}
	EX = 506
	EY = Es
	EZ = bF
	E0 = aQ
	E1 = aF
kD:
	nD = 0
	aj = EX
	ak = EY
	al = EZ
	am = nD
	an = nD
	ao = E0
	ap = nD
	aq = E1
	goto f
kE:
	if aR == a2 {
		goto kF
	}
	aiy = m.G1
	aiz = m.Env.PyDict_SetItemString(m, aG, aiy+79956, a2)
	a = m.M
	if aiz < 0 {
		ab = kH
		ac = a2
		ad = aG
		ae = bG
		af = aR
		goto e
	}
kF:
	E2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < E2 {
		goto e6
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = E3
	if E3 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e6:
	E4 = 0
	ch = m.Env.PySet_New(m, E4)
	a = m.M
	if ch != 0 {
		goto kG
	}
	bx = 514
	by = b
	bz = 0
	bA = aG
	bB = bG
	bC = E4
	bD = aR
	goto j
kC:
	Et = 0
	ah4 = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[336])))
	ah6 = m.Env.PySet_Add(m, cc, ah5)
	a = m.M
	if ah6 < Et {
		NX = Et
		goto db
	}
	Eu = 0
	ah7 = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[337])))
	ah9 = m.Env.PySet_Add(m, cc, ah8)
	a = m.M
	if ah9 < Eu {
		NX = Eu
		goto db
	}
	aia = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[338])))
	aic = m.Env.PySet_Add(m, cc, aib)
	a = m.M
	if !(0 <= aic) {
		ab = 506
		ac = bF
		ad = cc
		ae = aQ
		af = aF
		goto e
	}
	aid = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aie = m.G10
	aif = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(aif)+uint32(_consts[232])))
	if aid != aie {
		goto kH
	}
	aig = m.Env.PyDict_SetItem(m, aF, Ev, cc)
	a = m.M
	Ew = aig
kI:
	Ex = 0
	if Ex <= Ew {
		goto kJ
	}
	v = 505
	w = bF
	x = 0
	y = cc
	z = aQ
	A = Ex
	B = aF
	goto c
kH:
	aih = m.Env.PyObject_SetItem(m, aF, Ev, cc)
	a = m.M
	Ew = aih
	goto kI
kJ:
	Ey = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Ey {
		goto e7
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Ez
	if Ez != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
e7:
	aii = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aij = m.G10
	aik = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[235])))
	if aii != aij {
		goto kK
	}
	ail = m.G12
	aim = m.Env.PyDict_SetItem(m, aF, EA, ail)
	a = m.M
	EB = aim
kL:
	EC = 0
	if EC <= EB {
		goto kM
	}
	NR = 510
	NS = bF
	NT = aQ
	NU = EC
	NV = aF
	goto dc
kK:
	ain = m.G12
	aio = m.Env.PyObject_SetItem(m, aF, EA, ain)
	a = m.M
	EB = aio
	goto kL
kM:
	nB = 0
	aip = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[195])))
	eY = Fn8902(m, bF, aiq, aQ, aF, nB)
	a = m.M
	if eY == nB {
		ab = kG
		ac = bF
		ad = nB
		ae = aQ
		af = aF
		goto e
	}
	air = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	ED = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[103])))
	ait = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[195])))
	aiu = m.Env.PyDict_SetItem(m, ais, ait, eY)
	a = m.M
	if !(0 <= aiu) {
		EE = 0
		v = kG
		w = bF
		x = EE
		y = eY
		z = aQ
		A = EE
		B = aF
		goto c
	}
	EF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < EF {
		goto e8
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = EG
	if EG != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
e8:
	EH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < EH {
		goto e9
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = EI
	if EI != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e9:
	EJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < EJ {
		goto fa
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = EK
	if EK != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
fa:
	EL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < EL {
		goto fb
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = EM
	if EM != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
fb:
	aiv = m.G1
	aiw = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[184])))
	gO = Fn8897(m, aiw)
	a = m.M
	if gO == 0 {
		e = 513
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gO
	a2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a2 == 0 {
		EN = 0
		fR = 513
		fS = b
		fT = EN
		fU = gO
		fV = EN
		goto O
	}
	EO = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < EO {
		goto fc
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = EP
	if EP != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
fc:
	EQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < EQ {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = EQ + 1
kN:
	kH = 513
	aR = Fn8899(m, a2)
	a = m.M
	if aR == 0 {
		kI = 0
		v = kH
		w = a2
		x = kI
		y = kI
		z = a2
		A = kI
		B = kI
		goto c
	}
	ER = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ER {
		goto fd
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ES
	if ES != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
fd:
	ET = 0
	bG = Fn8903(m, ET, aR)
	a = m.M
	if bG == 0 {
		nC = 0
		v = kH
		w = a2
		x = nC
		y = ET
		z = nC
		A = nC
		B = aR
		goto c
	}
	EU = 0
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[196])))
	aix = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[160])))
	aG = Fn8901(m, bG, aR, EW, EW, EU, aix)
	a = m.M
	if aG != 0 {
		goto kE
	}
	EX = kH
	EY = EU
	EZ = a2
	E0 = bG
	E1 = aR
	goto kD
kG:
	E5 = 0
	nE = 514
	aiA = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[339])))
	aiC = m.Env.PySet_Add(m, ch, aiB)
	a = m.M
	if aiC < E5 {
		br = nE
		bs = E5
		bt = ch
		bu = aG
		bv = bG
		bw = aR
		goto h
	}
	E6 = 0
	aiD = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[340])))
	aiF = m.Env.PySet_Add(m, ch, aiE)
	a = m.M
	if aiF < E6 {
		br = nE
		bs = E6
		bt = ch
		bu = aG
		bv = bG
		bw = aR
		goto h
	}
	aiG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aiH = m.G10
	aiI = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[232])))
	if aiG != aiH {
		goto kO
	}
	aiJ = m.Env.PyDict_SetItem(m, aG, E7, ch)
	a = m.M
	E8 = aiJ
kP:
	if E8 < 0 {
		ab = nE
		ac = ch
		ad = aG
		ae = bG
		af = aR
		goto e
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < E9 {
		goto fe
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Fa
	if Fa != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
fe:
	aiL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aiM = m.G10
	aiN = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[236])))
	if aiL != aiM {
		goto kQ
	}
	aiO = m.G11
	aiP = m.Env.PyDict_SetItem(m, aG, Fb, aiO)
	a = m.M
	Fc = aiP
kR:
	Fd = 0
	if Fd <= Fc {
		goto kS
	}
	bx = 515
	by = b
	bz = 0
	bA = aG
	bB = bG
	bC = Fd
	bD = aR
	goto j
kO:
	aiK = m.Env.PyObject_SetItem(m, aG, E7, ch)
	a = m.M
	E8 = aiK
	goto kP
kQ:
	aiQ = m.G11
	aiR = m.Env.PyObject_SetItem(m, aG, Fb, aiQ)
	a = m.M
	Fc = aiR
	goto kR
kS:
	Fe = 0
	aiS = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[196])))
	eZ = Fn8902(m, bG, aiT, aR, aG, Fe)
	a = m.M
	if eZ == 0 {
		bx = 513
		by = b
		bz = 0
		bA = aG
		bB = bG
		bC = Fe
		bD = aR
		goto j
	}
	aiU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	Ff = 0
	Fg = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[103])))
	aiW = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[196])))
	aiX = m.Env.PyDict_SetItem(m, aiV, aiW, eZ)
	a = m.M
	if !(Ff <= aiX) {
		v = 513
		w = eZ
		x = 0
		y = aG
		z = bG
		A = Ff
		B = aR
		goto c
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Fh {
		goto ff
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Fi
	if Fi != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ff:
	Fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Fj {
		goto fg
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Fk
	if Fk != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
fg:
	Fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Fl {
		goto fh
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Fm
	if Fm != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
fh:
	Fn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Fn {
		goto fi
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Fo
	if Fo != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fi:
	aiY = m.G1
	aiZ = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[184])))
	gP = Fn8897(m, aiZ)
	a = m.M
	if gP == 0 {
		e = 518
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	Fp = 518
	a3 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a3 == 0 {
		bY = Fp
		bZ = 0
		b0 = gP
		goto l
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Fq {
		goto fj
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Fr
	if Fr != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
fj:
	Fs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Fs {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = Fs + 1
kT:
	aM = Fn8899(m, a3)
	a = m.M
	if aM == 0 {
		bY = Fp
		bZ = a3
		b0 = a3
		goto l
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ft {
		goto fk
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Fu
	if Fu != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fk:
	Fv = 518
	Fw = 0
	bf = Fn8903(m, Fw, aM)
	a = m.M
	if bf == Fw {
		NN = Fv
		NO = aM
		NP = a3
		goto dd
	}
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[197])))
	Fz = 0
	ai0 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[160])))
	Y = Fn8901(m, bf, aM, Fy, Fy, Fz, ai0)
	a = m.M
	if Y == Fz {
		oJ = Fv
		oK = aM
		oL = a3
		oM = bf
		goto aC
	}
	if aM == a3 {
		goto kU
	}
	FA = 0
	ai1 = m.G1
	ai2 = m.Env.PyDict_SetItemString(m, Y, ai1+79956, a3)
	a = m.M
	if !(FA <= ai2) {
		v = 518
		w = Y
		x = 0
		y = aM
		z = a3
		A = FA
		B = bf
		goto c
	}
kU:
	FB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < FB {
		goto fl
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = FC
	if FC != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fl:
	ai3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ai4 = m.G10
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[106])))
	FF = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[242])))
	if ai3 != ai4 {
		goto kV
	}
	ai5 = m.Env.PyDict_SetItem(m, Y, FF, FE)
	a = m.M
	FG = ai5
kW:
	FH = 0
	if FH <= FG {
		goto kX
	}
	NJ = 519
	NK = FH
	goto de
kV:
	ai6 = m.Env.PyObject_SetItem(m, Y, FF, FE)
	a = m.M
	FG = ai6
	goto kW
kX:
	nF = 0
	nG = 520
	cJ = m.Env.PySet_New(m, nF)
	a = m.M
	if cJ == nF {
		oH = nG
		oI = nF
		goto aD
	}
	FI = 0
	ai7 = m.G1
	ai8 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[341])))
	ai9 = m.Env.PySet_Add(m, cJ, ai8)
	a = m.M
	if ai9 < FI {
		NH = FI
		goto df
	}
	FJ = 0
	aja = m.G1
	ajb = *(*int32)(unsafe.Add(a, uint32(aja)+uint32(_consts[342])))
	ajc = m.Env.PySet_Add(m, cJ, ajb)
	a = m.M
	if ajc < FJ {
		NH = FJ
		goto df
	}
	ajd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aje = m.G10
	ajf = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[232])))
	if ajd != aje {
		goto kY
	}
	ajg = m.Env.PyDict_SetItem(m, Y, FK, cJ)
	a = m.M
	FL = ajg
kZ:
	if 0 <= FL {
		goto k0
	}
	FM = 0
	v = nG
	w = Y
	x = FM
	y = aM
	z = cJ
	A = FM
	B = bf
	goto c
kY:
	ajh = m.Env.PyObject_SetItem(m, Y, FK, cJ)
	a = m.M
	FL = ajh
	goto kZ
k0:
	FN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < FN {
		goto fm
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = FO
	if FO != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fm:
	aji = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ajj = m.G10
	ajk = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(ajk)+uint32(_consts[236])))
	if aji != ajj {
		goto k1
	}
	ajl = m.G11
	ajm = m.Env.PyDict_SetItem(m, Y, FP, ajl)
	a = m.M
	FQ = ajm
k2:
	nH = 0
	if nH <= FQ {
		goto k3
	}
	NJ = 521
	NK = nH
	goto de
k1:
	ajn = m.G11
	ajo = m.Env.PyObject_SetItem(m, Y, FP, ajn)
	a = m.M
	FQ = ajo
	goto k2
k3:
	kJ = 523
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		FR = 0
		v = kJ
		w = Y
		x = FR
		y = aM
		z = FR
		A = nH
		B = bf
		goto c
	}
	FS = 0
	FT = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[276])))
	ajq = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[277])))
	ajr = m.Env.PyDict_SetItem(m, c0, ajp, ajq)
	a = m.M
	if ajr < FS {
		oG = FS
		goto aE
	}
	nI = 0
	FU = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[219])))
	ajt = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[277])))
	aju = m.Env.PyDict_SetItem(m, c0, ajs, ajt)
	a = m.M
	if aju < nI {
		oG = nI
		goto aE
	}
	ik = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[343])))
	ajw = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[160])))
	ajx = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[103])))
	ajy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[344])))
	e0 = Fn8905(m, ik+774056, 1, ajv, ajw, ajx, ajy)
	a = m.M
	if e0 == 0 {
		oG = nI
		goto aE
	}
	ajz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = c0
	il = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < il {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = il + 1
	if il == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = il
	if il != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
a3:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nJ
	ajA = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e0
	e1 = Fn8906(m, ajB, b+52, -2147483647, nJ)
	a = m.M
	FV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < FV {
		goto fn
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = FW
	if FW != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
fn:
	if e1 == 0 {
		oH = kJ
		oI = nJ
		goto aD
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ajD = m.G10
	ajE = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[300])))
	if ajC != ajD {
		goto k4
	}
	ajF = m.Env.PyDict_SetItem(m, Y, FX, e1)
	a = m.M
	FY = ajF
k5:
	if 0 <= FY {
		goto k6
	}
	FZ = 0
	v = kJ
	w = Y
	x = FZ
	y = aM
	z = e1
	A = FZ
	B = bf
	goto c
k4:
	ajG = m.Env.PyObject_SetItem(m, Y, FX, e1)
	a = m.M
	FY = ajG
	goto k5
k6:
	F0 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < F0 {
		goto fo
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = F1
	if F1 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
fo:
	nK = 0
	F2 = 518
	ajH = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[197])))
	e2 = Fn8902(m, bf, ajI, aM, Y, nK)
	a = m.M
	if e2 == nK {
		oH = F2
		oI = nK
		goto aD
	}
	ajJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	F3 = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[103])))
	ajL = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[197])))
	ajM = m.Env.PyDict_SetItem(m, ajK, ajL, e2)
	a = m.M
	if !(0 <= ajM) {
		F4 = 0
		v = F2
		w = Y
		x = F4
		y = aM
		z = e2
		A = F4
		B = bf
		goto c
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < F5 {
		goto fp
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = F6
	if F6 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
fp:
	F7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < F7 {
		goto fq
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = F8
	if F8 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
fq:
	F9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < F9 {
		goto fr
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Ga
	if Ga != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
fr:
	Gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < Gb {
		goto fs
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = Gc
	if Gc != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
fs:
	ajN = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[184])))
	gQ = Fn8897(m, ajO)
	a = m.M
	if gQ == 0 {
		e = 532
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ
	Gd = 532
	bg = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bg == 0 {
		la = Gd
		lb = gQ
		goto U
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Ge {
		goto ft
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Gf
	if Gf != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
ft:
	Gg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Gg {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gg + 1
k7:
	aA = Fn8899(m, bg)
	a = m.M
	if aA == 0 {
		pk = Gd
		k9 = bg
		goto au
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Gh {
		goto fu
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gi
	if Gi != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fu:
	Gj = 0
	aN = Fn8903(m, Gj, aA)
	a = m.M
	if aN == 0 {
		nL = 0
		hb = 532
		hc = Gj
		hd = aA
		he = nL
		hf = nL
		hg = nL
		hh = bg
		goto D
	}
	Gk = 0
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[198])))
	ajP = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[160])))
	au = Fn8901(m, aN, aA, Gm, Gm, Gk, ajP)
	a = m.M
	if au == 0 {
		k0 = 532
		k1 = Gk
		k2 = aA
		k3 = 0
		k4 = aN
		k5 = bg
		goto V
	}
	if aA == bg {
		goto k8
	}
	Gn = 0
	ajQ = m.G1
	ajR = m.Env.PyDict_SetItemString(m, au, ajQ+79956, bg)
	a = m.M
	if !(Gn <= ajR) {
		br = 532
		bs = Gn
		bt = aA
		bu = aN
		bv = au
		bw = bg
		goto h
	}
k8:
	Go = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Go {
		goto fv
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gp
	if Gp != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fv:
	nM = 0
	nN = 533
	c1 = m.Env.PySet_New(m, nM)
	a = m.M
	if c1 == nM {
		ab = nN
		ac = aA
		ad = aN
		ae = au
		af = nM
		goto e
	}
	Gq = 0
	ajS = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[345])))
	ajU = m.Env.PySet_Add(m, c1, ajT)
	a = m.M
	if !(Gq <= ajU) {
		Gr = 0
		G = nN
		H = Gq
		I = aA
		J = Gr
		K = aN
		L = au
		N = Gr
		O = c1
		goto d
	}
	ajV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ajW = m.G10
	ajX = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[232])))
	if ajV != ajW {
		goto k9
	}
	ajY = m.Env.PyDict_SetItem(m, au, Gs, c1)
	a = m.M
	Gt = ajY
la:
	if 0 <= Gt {
		goto lb
	}
	Gu = 0
	v = nN
	w = aA
	x = Gu
	y = aN
	z = au
	A = Gu
	B = c1
	goto c
k9:
	ajZ = m.Env.PyObject_SetItem(m, au, Gs, c1)
	a = m.M
	Gt = ajZ
	goto la
lb:
	Gv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Gv {
		goto fw
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Gw
	if Gw != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
fw:
	gR = 536
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		oU = gR
		oV = aA
		oW = aN
		oX = au
		oY = 0
		goto aA
	}
	Gx = 0
	Gy = m.G1
	aj0 = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[276])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[277])))
	aj2 = m.Env.PyDict_SetItem(m, ci, aj0, aj1)
	a = m.M
	if aj2 < Gx {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = Gx
		goto h
	}
	nO = 0
	Gz = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[219])))
	aj4 = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[277])))
	aj5 = m.Env.PyDict_SetItem(m, ci, aj3, aj4)
	a = m.M
	if aj5 < nO {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = nO
		goto h
	}
	im = m.G1
	aj6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[346])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[160])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[103])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[347])))
	e3 = Fn8905(m, im+774072, 1, aj6, aj7, aj8, aj9)
	a = m.M
	if e3 == 0 {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = nO
		goto h
	}
	aka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = ci
	in = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < in {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = in + 1
	if in == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a4:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nP
	akb = m.G1
	akc = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = Fn8906(m, akc, b+52, -2147483647, nP)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < GA {
		goto fx
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = GB
	if GB != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
fx:
	if e4 == 0 {
		ab = gR
		ac = aA
		ad = aN
		ae = au
		af = nP
		goto e
	}
	akd = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ake = m.G10
	akf = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[300])))
	if akd != ake {
		goto lc
	}
	akg = m.Env.PyDict_SetItem(m, au, GC, e4)
	a = m.M
	GD = akg
ld:
	if 0 <= GD {
		goto le
	}
	GE = 0
	v = gR
	w = aA
	x = GE
	y = aN
	z = au
	A = GE
	B = e4
	goto c
lc:
	akh = m.Env.PyObject_SetItem(m, au, GC, e4)
	a = m.M
	GD = akh
	goto ld
le:
	GF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < GF {
		goto fy
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = GG
	if GG != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
fy:
	GH = 0
	aki = m.G1
	akj = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[198])))
	e5 = Fn8902(m, aN, akj, aA, au, GH)
	a = m.M
	if e5 == 0 {
		ab = 532
		ac = aA
		ad = aN
		ae = au
		af = GH
		goto e
	}
	akk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	GI = m.G1
	akl = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[103])))
	akm = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[198])))
	akn = m.Env.PyDict_SetItem(m, akl, akm, e5)
	a = m.M
	if !(0 <= akn) {
		GJ = 0
		v = 532
		w = aA
		x = GJ
		y = aN
		z = au
		A = GJ
		B = e5
		goto c
	}
	GK = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < GK {
		goto fz
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = GL
	if GL != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
fz:
	GM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < GM {
		goto fA
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = GN
	if GN != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fA:
	GO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < GO {
		goto fB
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = GP
	if GP != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
fB:
	GQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < GQ {
		goto fC
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = GR
	if GR != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fC:
	ako = m.G1
	akp = *(*int32)(unsafe.Add(a, uint32(ako)+uint32(_consts[184])))
	gS = Fn8897(m, akp)
	a = m.M
	if gS == 0 {
		e = 543
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	nQ = 0
	GS = 543
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh == nQ {
		N4 = GS
		N5 = gS
		N6 = nQ
		goto c9
	}
	GT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < GT {
		goto fD
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = GU
	if GU != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
fD:
	GV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < GV {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = GV + 1
lf:
	aH = Fn8899(m, bh)
	a = m.M
	if aH == 0 {
		pd = GS
		pe = bh
		pf = nQ
		goto av
	}
	GW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < GW {
		goto fE
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = GX
	if GX != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fE:
	GY = 0
	a4 = Fn8903(m, GY, aH)
	a = m.M
	if a4 == 0 {
		NZ = 543
		N0 = bh
		N1 = aH
		N2 = GY
		goto da
	}
	GZ = 0
	G2 = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[199])))
	akq = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[160])))
	aB = Fn8901(m, a4, aH, G4, G4, GZ, akq)
	a = m.M
	if aB == 0 {
		bm = 543
		bn = GZ
		bo = a4
		bp = bh
		bq = aH
		goto i
	}
	if aH == bh {
		goto lg
	}
	G9 = 0
	akr = m.G1
	aks = m.Env.PyDict_SetItemString(m, aB, akr+79956, bh)
	a = m.M
	if !(G9 <= aks) {
		br = 543
		bs = G9
		bt = a4
		bu = bh
		bv = aH
		bw = aB
		goto h
	}
lg:
	Ha = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ha {
		goto fF
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Hb
	if Hb != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fF:
	nR = 0
	nS = 544
	c2 = m.Env.PySet_New(m, nR)
	a = m.M
	if c2 == nR {
		ab = nS
		ac = a4
		ad = nR
		ae = aH
		af = aB
		goto e
	}
	Hc = 0
	akt = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[348])))
	akv = m.Env.PySet_Add(m, c2, aku)
	a = m.M
	if !(Hc <= akv) {
		Hd = 0
		G = nS
		H = Hc
		I = a4
		J = Hd
		K = c2
		L = aH
		N = Hd
		O = aB
		goto d
	}
	akw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	akx = m.G10
	aky = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[232])))
	if akw != akx {
		goto lh
	}
	akz = m.Env.PyDict_SetItem(m, aB, He, c2)
	a = m.M
	Hf = akz
li:
	if 0 <= Hf {
		goto lj
	}
	Hg = 0
	v = nS
	w = a4
	x = Hg
	y = c2
	z = aH
	A = Hg
	B = aB
	goto c
lh:
	akA = m.Env.PyObject_SetItem(m, aB, He, c2)
	a = m.M
	Hf = akA
	goto li
lj:
	Hh = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Hh {
		goto fG
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Hi
	if Hi != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fG:
	kK = 546
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 == 0 {
		NR = kK
		NS = a4
		NT = aH
		NU = 0
		NV = aB
		goto dc
	}
	Hj = 0
	Hk = m.G1
	akB = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[276])))
	akC = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[277])))
	akD = m.Env.PyDict_SetItem(m, c3, akB, akC)
	a = m.M
	if akD < Hj {
		oF = Hj
		goto aF
	}
	nT = 0
	Hl = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[219])))
	akF = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[277])))
	akG = m.Env.PyDict_SetItem(m, c3, akE, akF)
	a = m.M
	if akG < nT {
		oF = nT
		goto aF
	}
	io = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[349])))
	akI = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[160])))
	akJ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[103])))
	akK = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[350])))
	e6 = Fn8905(m, io+774088, 1, akH, akI, akJ, akK)
	a = m.M
	if e6 == 0 {
		oF = nT
		goto aF
	}
	akL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = c3
	ip = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ip {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ip + 1
	if ip == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ip
	if ip != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a5:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nU
	akM = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	e7 = Fn8906(m, akN, b+52, -2147483647, nU)
	a = m.M
	Hm = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Hm {
		goto fH
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = Hn
	if Hn != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
fH:
	if e7 == 0 {
		ab = kK
		ac = a4
		ad = nU
		ae = aH
		af = aB
		goto e
	}
	akO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	akP = m.G10
	akQ = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[300])))
	if akO != akP {
		goto lk
	}
	akR = m.Env.PyDict_SetItem(m, aB, Ho, e7)
	a = m.M
	Hp = akR
ll:
	if 0 <= Hp {
		goto lm
	}
	Hq = 0
	v = kK
	w = a4
	x = Hq
	y = e7
	z = aH
	A = Hq
	B = aB
	goto c
lk:
	akS = m.Env.PyObject_SetItem(m, aB, Ho, e7)
	a = m.M
	Hp = akS
	goto ll
lm:
	Hr = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Hr {
		goto fI
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Hs
	if Hs != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
fI:
	Ht = 0
	akT = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[199])))
	e8 = Fn8902(m, a4, akU, aH, aB, Ht)
	a = m.M
	if e8 == 0 {
		ab = 543
		ac = a4
		ad = Ht
		ae = aH
		af = aB
		goto e
	}
	akV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	Hu = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[103])))
	akX = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[199])))
	akY = m.Env.PyDict_SetItem(m, akW, akX, e8)
	a = m.M
	if !(0 <= akY) {
		Hv = 0
		v = 543
		w = a4
		x = Hv
		y = e8
		z = aH
		A = Hv
		B = aB
		goto c
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Hw {
		goto fJ
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Hx
	if Hx != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
fJ:
	Hy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Hy {
		goto fK
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Hz
	if Hz != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
fK:
	HA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < HA {
		goto fL
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = HB
	if HB != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
fL:
	HC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HC {
		goto fM
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HD
	if HD != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fM:
	HE = 1
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		e = 554
		d = b
		f = HE
		goto a
	}
	akZ = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[238])))
	ak1 = m.G12
	ak2 = m.Env.PyDict_SetItem(m, bi, ak0, ak1)
	a = m.M
	if ak2 < 0 {
		goto A
	}
	HF = m.G1
	ak3 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[239])))
	ak4 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[109])))
	ak5 = m.Env.PyDict_SetItem(m, bi, ak3, ak4)
	a = m.M
	if ak5 < 0 {
		goto A
	}
	HG = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[240])))
	ak7 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[113])))
	ak8 = m.Env.PyDict_SetItem(m, bi, ak6, ak7)
	a = m.M
	if ak8 < 0 {
		goto A
	}
	ak9 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[234])))
	alb = m.G12
	alc = m.Env.PyDict_SetItem(m, bi, ala, alb)
	a = m.M
	if alc < 0 {
		goto A
	}
	ald = m.G1
	ale = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[236])))
	alf = m.G12
	alg = m.Env.PyDict_SetItem(m, bi, ale, alf)
	a = m.M
	if alg < 0 {
		goto A
	}
	alh = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[232])))
	alj = m.G5
	alk = m.Env.PyDict_SetItem(m, bi, ali, alj)
	a = m.M
	if alk < 0 {
		goto A
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto A
	}
	HH = 0
	HI = 554
	HJ = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[238])))
	alm = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[179])))
	aln = m.Env.PyDict_SetItem(m, bj, all, alm)
	a = m.M
	if aln < HH {
		fy = HH
		goto B
	}
	HK = 0
	HL = m.G1
	alo = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[239])))
	alp = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[351])))
	alq = m.Env.PyDict_SetItem(m, bj, alo, alp)
	a = m.M
	if alq < HK {
		fy = HK
		goto B
	}
	HM = 0
	HN = m.G1
	alr = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[240])))
	als = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[351])))
	alt = m.Env.PyDict_SetItem(m, bj, alr, als)
	a = m.M
	if alt < HM {
		fy = HM
		goto B
	}
	HO = 0
	HP = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[234])))
	alv = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[179])))
	alw = m.Env.PyDict_SetItem(m, bj, alu, alv)
	a = m.M
	if alw < HO {
		fy = HO
		goto B
	}
	HQ = 0
	HR = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[236])))
	aly = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[179])))
	alz = m.Env.PyDict_SetItem(m, bj, alx, aly)
	a = m.M
	if alz < HQ {
		fy = HQ
		goto B
	}
	HS = 0
	HT = m.G1
	alA = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[232])))
	alB = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[233])))
	alC = m.Env.PyDict_SetItem(m, bj, alA, alB)
	a = m.M
	if alC < HS {
		fy = HS
		goto B
	}
	HU = 0
	HV = m.G1
	alD = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[219])))
	alE = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[352])))
	alF = m.Env.PyDict_SetItem(m, bj, alD, alE)
	a = m.M
	if alF < HU {
		fy = HU
		goto B
	}
	HW = 0
	iq = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[189])))
	alH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[160])))
	alI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[103])))
	alJ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[353])))
	c4 = Fn8905(m, iq+774104, HW, alG, alH, alI, alJ)
	a = m.M
	if c4 == 0 {
		nV = 0
		v = HI
		w = bj
		x = nV
		y = HW
		z = bi
		A = nV
		B = nV
		goto c
	}
	alK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+68)) = bi
	HX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < HX {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = HX + 1
ln:
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bj
	HY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < HY {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = HY + 1
lo:
	HZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < HZ {
		goto fN
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = H0
	if H0 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
fN:
	H1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < H1 {
		goto fO
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = H2
	if H2 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
fO:
	H3 = 0
	H4 = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[103])))
	alM = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[189])))
	alN = m.Env.PyDict_SetItem(m, alL, alM, c4)
	a = m.M
	if !(H3 <= alN) {
		bY = 554
		bZ = H3
		b0 = c4
		goto l
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < H5 {
		goto fP
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = H6
	if H6 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fP:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		e = 575
		d = b
		f = HE
		goto a
	}
	H7 = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[219])))
	alP = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[248])))
	alQ = m.Env.PyDict_SetItem(m, dH, alO, alP)
	a = m.M
	if alQ < 0 {
		goto dg
	}
	ir = m.G1
	H8 = 0
	alR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[354])))
	alS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[160])))
	alT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[103])))
	alU = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[355])))
	dI = Fn8905(m, ir+774120, H8, alR, alS, alT, alU)
	a = m.M
	if dI == H8 {
		goto dg
	}
	alV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = dH
	is = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < is {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = is + 1
	if is == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = is
	if is != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
a6:
	nW = 0
	H9 = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[103])))
	alX = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[354])))
	alY = m.Env.PyDict_SetItem(m, alW, alX, dI)
	a = m.M
	if !(nW <= alY) {
		Pu = 575
		Pv = dI
		Pw = 0
		Px = nW
		goto hF
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Ia {
		goto fQ
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Ib
	if Ib != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
fQ:
	alZ = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = alZ
	nX = 1
	a5 = m.Env.PyTuple_FromArray(m, b+48, nX)
	a = m.M
	if a5 == 0 {
		e = 583
		d = b
		f = nX
		goto a
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ic {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ic + 1
lp:
	kL = 583
	T = Fn8899(m, a5)
	a = m.M
	if T == 0 {
		nY = 0
		v = kL
		w = a5
		x = nY
		y = nY
		z = nY
		A = nW
		B = a5
		goto c
	}
	Id = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Id {
		goto fR
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ie
	if Ie != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fR:
	nZ = 0
	Z = Fn8903(m, nZ, T)
	a = m.M
	if Z == nZ {
		NC = kL
		ND = a5
		NE = nZ
		NF = T
		goto dh
	}
	n0 = 0
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[190])))
	al0 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[160])))
	E = Fn8901(m, Z, T, Ig, Ig, n0, al0)
	a = m.M
	if E == n0 {
		Nw = kL
		Nx = n0
		Ny = a5
		Nz = T
		NA = Z
		goto di
	}
	if T == a5 {
		goto lq
	}
	al1 = m.G1
	al2 = m.Env.PyDict_SetItemString(m, E, al1+79956, a5)
	a = m.M
	if al2 < 0 {
		ab = kL
		ac = a5
		ad = E
		ae = T
		af = Z
		goto e
	}
lq:
	Ih = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ih {
		goto fS
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ii
	if Ii != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fS:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		Ij = 0
		bx = 584
		by = b
		bz = Ij
		bA = E
		bB = T
		bC = Ij
		bD = Z
		goto j
	}
	Ik = 0
	n1 = 584
	Il = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[256])))
	al4 = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[257])))
	al5 = m.Env.PyDict_SetItem(m, cj, al3, al4)
	a = m.M
	if al5 < Ik {
		br = n1
		bs = Ik
		bt = cj
		bu = E
		bv = T
		bw = Z
		goto h
	}
	Im = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[219])))
	al7 = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[248])))
	al8 = m.Env.PyDict_SetItem(m, cj, al6, al7)
	a = m.M
	if al8 < 0 {
		ab = n1
		ac = cj
		ad = E
		ae = T
		af = Z
		goto e
	}
	it = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[356])))
	ama = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[160])))
	amb = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[103])))
	amc = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[357])))
	dJ = Fn8905(m, it+774136, 2, al9, ama, amb, amc)
	a = m.M
	if dJ == 0 {
		ab = n1
		ac = cj
		ad = E
		ae = T
		af = Z
		goto e
	}
	amd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = cj
	iu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iu + 1
	if iu == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iu
	if iu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	e9 = Fn8908(m, dJ)
	a = m.M
	if e9 == 0 {
		g4 = 584
		g5 = dJ
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	In = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < In {
		goto fT
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Io
	if Io != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
fT:
	ame = *(*int32)(unsafe.Add(a, uint32(E)+4))
	amf = m.G10
	amg = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[260])))
	if ame != amf {
		goto lr
	}
	amh = m.Env.PyDict_SetItem(m, E, Ip, e9)
	a = m.M
	Iq = amh
ls:
	Ir = 0
	if Ir <= Iq {
		goto lt
	}
	v = 584
	w = e9
	x = 0
	y = E
	z = T
	A = Ir
	B = Z
	goto c
lr:
	ami = m.Env.PyObject_SetItem(m, E, Ip, e9)
	a = m.M
	Iq = ami
	goto ls
lt:
	Is = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Is {
		goto fU
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = It
	if It != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
fU:
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		Iu = 0
		bx = 588
		by = b
		bz = Iu
		bA = E
		bB = T
		bC = Iu
		bD = Z
		goto j
	}
	Iv = 588
	Iw = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[219])))
	amk = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[261])))
	aml = m.Env.PyDict_SetItem(m, c5, amj, amk)
	a = m.M
	if aml < 0 {
		ab = Iv
		ac = c5
		ad = E
		ae = T
		af = Z
		goto e
	}
	iv = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[358])))
	amn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[160])))
	amo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[103])))
	amp = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[359])))
	dK = Fn8905(m, iv+774152, 2, amm, amn, amo, amp)
	a = m.M
	if dK == 0 {
		ab = Iv
		ac = c5
		ad = E
		ae = T
		af = Z
		goto e
	}
	amq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = c5
	iw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < iw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iw + 1
	if iw == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iw
	if iw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a8:
	fa = Fn8908(m, dK)
	a = m.M
	if fa == 0 {
		g4 = 588
		g5 = dK
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Ix {
		goto fV
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Iy
	if Iy != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
fV:
	amr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ams = m.G10
	amt = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(amt)+uint32(_consts[264])))
	if amr != ams {
		goto lu
	}
	amu = m.Env.PyDict_SetItem(m, E, Iz, fa)
	a = m.M
	IA = amu
lv:
	IB = 0
	if IB <= IA {
		goto lw
	}
	v = 588
	w = fa
	x = 0
	y = E
	z = T
	A = IB
	B = Z
	goto c
lu:
	amv = m.Env.PyObject_SetItem(m, E, Iz, fa)
	a = m.M
	IA = amv
	goto lv
lw:
	IC = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < IC {
		goto fW
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = ID
	if ID != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
fW:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		IE = 0
		bx = 596
		by = b
		bz = IE
		bA = E
		bB = T
		bC = IE
		bD = Z
		goto j
	}
	IF = 0
	n2 = 596
	IG = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[265])))
	amx = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[360])))
	amy = m.Env.PyDict_SetItem(m, ck, amw, amx)
	a = m.M
	if amy < IF {
		br = n2
		bs = IF
		bt = ck
		bu = E
		bv = T
		bw = Z
		goto h
	}
	IH = m.G1
	amz = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[219])))
	amA = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[162])))
	amB = m.Env.PyDict_SetItem(m, ck, amz, amA)
	a = m.M
	if amB < 0 {
		ab = n2
		ac = ck
		ad = E
		ae = T
		af = Z
		goto e
	}
	ix = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[361])))
	amD = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[160])))
	amE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[103])))
	amF = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[362])))
	dL = Fn8905(m, ix+774168, 2, amC, amD, amE, amF)
	a = m.M
	if dL == 0 {
		ab = n2
		ac = ck
		ad = E
		ae = T
		af = Z
		goto e
	}
	amG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = ck
	iy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iy + 1
	if iy == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iy
	if iy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a9:
	fb = Fn8908(m, dL)
	a = m.M
	if fb == 0 {
		g4 = 596
		g5 = dL
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	II = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < II {
		goto fX
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = IJ
	if IJ != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
fX:
	amH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	amI = m.G10
	amJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[273])))
	if amH != amI {
		goto lx
	}
	amK = m.Env.PyDict_SetItem(m, E, IK, fb)
	a = m.M
	IL = amK
ly:
	IM = 0
	if IM <= IL {
		goto lz
	}
	v = 596
	w = fb
	x = 0
	y = E
	z = T
	A = IM
	B = Z
	goto c
lx:
	amL = m.Env.PyObject_SetItem(m, E, IK, fb)
	a = m.M
	IL = amL
	goto ly
lz:
	IN = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < IN {
		goto fY
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = IO
	if IO != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
fY:
	amM = m.G1
	amN = *(*int32)(unsafe.Add(a, uint32(amM)+uint32(_consts[190])))
	fc = Fn8902(m, Z, amN, T, E, 0)
	a = m.M
	if fc == 0 {
		oJ = 583
		oK = E
		oL = T
		oM = Z
		goto aC
	}
	amO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	IP = 0
	IQ = m.G1
	amP = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[103])))
	amQ = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[190])))
	amR = m.Env.PyDict_SetItem(m, amP, amQ, fc)
	a = m.M
	if !(IP <= amR) {
		No = 583
		Np = fc
		Nq = IP
		Nr = E
		Ns = T
		Nt = Z
		goto dj
	}
	IR = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < IR {
		goto fZ
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = IS
	if IS != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
fZ:
	IT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < IT {
		goto f0
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = IU
	if IU != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f0:
	IV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < IV {
		goto f1
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = IW
	if IW != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f1:
	IX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < IX {
		goto f2
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = IY
	if IY != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f2:
	amS = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(amS)+uint32(_consts[143])))
	gT = Fn8897(m, amT)
	a = m.M
	if gT == 0 {
		e = 601
		d = b
		f = nX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	a6 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a6 == 0 {
		Nl = 601
		Nm = gT
		goto dk
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < IZ {
		goto f3
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = I0
	if I0 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
f3:
	I1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < I1 {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = I1 + 1
lA:
	D = Fn8899(m, a6)
	a = m.M
	if D == 0 {
		bY = 601
		bZ = a6
		b0 = a6
		goto l
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < I2 {
		goto f4
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = I3
	if I3 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
f4:
	I4 = 601
	P = Fn8903(m, 0, D)
	a = m.M
	if P != 0 {
		goto ia
	}
	I5 = I4
	I6 = 0
	I7 = D
	I8 = a6
	goto h9
dm:
	Je = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Je {
		goto f5
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Jf
	if Jf != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
f5:
	amX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amY = m.G10
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[363])))
	Ji = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[242])))
	if amX != amY {
		goto lB
	}
	amZ = m.Env.PyDict_SetItem(m, u, Ji, Jh)
	a = m.M
	Jj = amZ
lC:
	n3 = 0
	if n3 <= Jj {
		goto lD
	}
	Ni = 602
	Nj = n3
	goto dl
lB:
	am0 = m.Env.PyObject_SetItem(m, u, Ji, Jh)
	a = m.M
	Jj = am0
	goto lC
lD:
	n4 = 604
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		ab = n4
		ac = u
		ad = D
		ae = P
		af = n3
		goto e
	}
	Jk = 0
	Jl = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[364])))
	am2 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[162])))
	am3 = m.Env.PyDict_SetItem(m, c6, am1, am2)
	a = m.M
	if am3 < Jk {
		oC = Jk
		goto aG
	}
	Jm = 0
	Jn = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[365])))
	am5 = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[162])))
	am6 = m.Env.PyDict_SetItem(m, c6, am4, am5)
	a = m.M
	if am6 < Jm {
		oC = Jm
		goto aG
	}
	n5 = 0
	iz = m.G1
	am7 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[366])))
	am8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[160])))
	am9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[103])))
	ana = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[367])))
	c7 = Fn8905(m, iz+774184, n5, am7, am8, am9, ana)
	a = m.M
	if c7 == n5 {
		oC = n5
		goto aG
	}
	anb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+76)) = c6
	iA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iA {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = iA + 1
	if iA == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = iA
	if iA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ba:
	anc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	and = m.G10
	ane = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[251])))
	if anc != and {
		goto lE
	}
	anf = m.Env.PyDict_SetItem(m, u, Jo, c7)
	a = m.M
	Jp = anf
lF:
	if 0 <= Jp {
		goto lG
	}
	iB = 0
	h = n4
	i = c7
	j = iB
	g = u
	k = iB
	l = iB
	n = D
	o = P
	p = iB
	q = iB
	goto b
lE:
	ang = m.Env.PyObject_SetItem(m, u, Jo, c7)
	a = m.M
	Jp = ang
	goto lF
lG:
	Jq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Jq {
		goto f6
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Jr
	if Jr != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
f6:
	iC = 608
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		jc = iC
		goto L
	}
	Js = 0
	Jt = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[368])))
	ani = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[127])))
	anj = m.Env.PyDict_SetItem(m, cl, anh, ani)
	a = m.M
	if anj < Js {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = Js
		goto h
	}
	Ju = 0
	Jv = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[219])))
	anl = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[179])))
	anm = m.Env.PyDict_SetItem(m, cl, ank, anl)
	a = m.M
	if anm < Ju {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = Ju
		goto h
	}
	n6 = 0
	iD = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[369])))
	ano = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[160])))
	anp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[103])))
	anq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[370])))
	c8 = Fn8905(m, iD+774200, n6, ann, ano, anp, anq)
	a = m.M
	if c8 == n6 {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = n6
		goto h
	}
	anr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = cl
	iE = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iE {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iE + 1
	if iE == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iE
	if iE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bb:
	ans = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ant = m.G10
	anu = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[371])))
	if ans != ant {
		goto lH
	}
	anv = m.Env.PyDict_SetItem(m, u, Jw, c8)
	a = m.M
	Jx = anv
lI:
	if 0 <= Jx {
		goto lJ
	}
	Jy = 0
	v = iC
	w = u
	x = Jy
	y = D
	z = P
	A = Jy
	B = c8
	goto c
lH:
	anw = m.Env.PyObject_SetItem(m, u, Jw, c8)
	a = m.M
	Jx = anw
	goto lI
lJ:
	Jz = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Jz {
		goto f7
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = JA
	if JA != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
f7:
	gU = 611
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		jc = gU
		goto L
	}
	JB = 0
	JC = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[256])))
	anz = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[257])))
	anA = m.Env.PyDict_SetItem(m, cm, anx, anz)
	a = m.M
	if anA < JB {
		br = gU
		bs = JB
		bt = u
		bu = D
		bv = P
		bw = cm
		goto h
	}
	JD = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[219])))
	anC = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[248])))
	anD = m.Env.PyDict_SetItem(m, cm, anB, anC)
	a = m.M
	if anD < 0 {
		ab = gU
		ac = u
		ad = D
		ae = P
		af = cm
		goto e
	}
	iF = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[372])))
	anF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[160])))
	anG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[103])))
	anH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[373])))
	dM = Fn8905(m, iF+774216, 2, anE, anF, anG, anH)
	a = m.M
	if dM == 0 {
		ab = gU
		ac = u
		ad = D
		ae = P
		af = cm
		goto e
	}
	anI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = cm
	iG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iG {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iG + 1
	if iG == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iG
	if iG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	fd = Fn8908(m, dM)
	a = m.M
	if fd == 0 {
		oA = gU
		oB = dM
		goto aH
	}
	JE = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < JE {
		goto f8
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = JF
	if JF != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
f8:
	anJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anK = m.G10
	anL = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(anL)+uint32(_consts[260])))
	if anJ != anK {
		goto lK
	}
	anM = m.Env.PyDict_SetItem(m, u, JG, fd)
	a = m.M
	JH = anM
lL:
	if 0 <= JH {
		goto lM
	}
	JI = 0
	v = gU
	w = u
	x = JI
	y = D
	z = P
	A = JI
	B = fd
	goto c
lK:
	anN = m.Env.PyObject_SetItem(m, u, JG, fd)
	a = m.M
	JH = anN
	goto lL
lM:
	JJ = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < JJ {
		goto f9
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = JK
	if JK != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
f9:
	iH = 615
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		jc = iH
		goto L
	}
	JL = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[219])))
	anP = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[261])))
	anQ = m.Env.PyDict_SetItem(m, c9, anO, anP)
	a = m.M
	if anQ < 0 {
		ab = iH
		ac = u
		ad = D
		ae = P
		af = c9
		goto e
	}
	iI = m.G1
	anR = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[374])))
	anS = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[160])))
	anT = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[103])))
	anU = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[375])))
	dN = Fn8905(m, iI+774232, 2, anR, anS, anT, anU)
	a = m.M
	if dN == 0 {
		ab = iH
		ac = u
		ad = D
		ae = P
		af = c9
		goto e
	}
	anV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = c9
	iJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iJ + 1
	if iJ == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iJ
	if iJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bd:
	fe = Fn8908(m, dN)
	a = m.M
	if fe == 0 {
		oA = iH
		oB = dN
		goto aH
	}
	JM = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < JM {
		goto ga
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = JN
	if JN != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ga:
	anW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anX = m.G10
	anY = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(anY)+uint32(_consts[264])))
	if anW != anX {
		goto lN
	}
	anZ = m.Env.PyDict_SetItem(m, u, JO, fe)
	a = m.M
	JP = anZ
lO:
	if 0 <= JP {
		goto lP
	}
	JQ = 0
	v = iH
	w = u
	x = JQ
	y = D
	z = P
	A = JQ
	B = fe
	goto c
lN:
	an0 = m.Env.PyObject_SetItem(m, u, JO, fe)
	a = m.M
	JP = an0
	goto lO
lP:
	JR = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < JR {
		goto gb
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = JS
	if JS != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
gb:
	gV = 621
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		jc = gV
		goto L
	}
	JT = 0
	JU = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[265])))
	an2 = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[127])))
	an3 = m.Env.PyDict_SetItem(m, cn, an1, an2)
	a = m.M
	if an3 < JT {
		br = gV
		bs = JT
		bt = u
		bu = D
		bv = P
		bw = cn
		goto h
	}
	JV = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[219])))
	an5 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[376])))
	an6 = m.Env.PyDict_SetItem(m, cn, an4, an5)
	a = m.M
	if an6 < 0 {
		ab = gV
		ac = u
		ad = D
		ae = P
		af = cn
		goto e
	}
	iK = m.G1
	an7 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[377])))
	an8 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[160])))
	an9 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[103])))
	aoa = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[378])))
	dO = Fn8905(m, iK+774248, 2, an7, an8, an9, aoa)
	a = m.M
	if dO == 0 {
		ab = gV
		ac = u
		ad = D
		ae = P
		af = cn
		goto e
	}
	aob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+76)) = cn
	iL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iL {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL + 1
	if iL == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL
	if iL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
be:
	ff = Fn8908(m, dO)
	a = m.M
	if ff == 0 {
		oA = gV
		oB = dO
		goto aH
	}
	JW = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < JW {
		goto gc
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = JX
	if JX != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gc:
	aoc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aod = m.G10
	aoe = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[273])))
	if aoc != aod {
		goto lQ
	}
	aof = m.Env.PyDict_SetItem(m, u, JY, ff)
	a = m.M
	JZ = aof
lR:
	if 0 <= JZ {
		goto lS
	}
	J0 = 0
	v = gV
	w = u
	x = J0
	y = D
	z = P
	A = J0
	B = ff
	goto c
lQ:
	aog = m.Env.PyObject_SetItem(m, u, JY, ff)
	a = m.M
	JZ = aog
	goto lR
lS:
	J1 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < J1 {
		goto gd
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = J2
	if J2 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
gd:
	kM = 628
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		jc = kM
		goto L
	}
	J3 = 0
	J4 = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[219])))
	aoi = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[162])))
	aoj = m.Env.PyDict_SetItem(m, da, aoh, aoi)
	a = m.M
	if aoj < J3 {
		br = kM
		bs = J3
		bt = u
		bu = D
		bv = P
		bw = da
		goto h
	}
	n7 = 0
	iM = m.G1
	aok = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[379])))
	aol = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[160])))
	aom = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[103])))
	aon = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[380])))
	db = Fn8905(m, iM+774264, n7, aok, aol, aom, aon)
	a = m.M
	if db == n7 {
		br = kM
		bs = n7
		bt = u
		bu = D
		bv = P
		bw = da
		goto h
	}
	aoo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = da
	iN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iN + 1
	if iN == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iN
	if iN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bf:
	aop = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aoq = m.G10
	aor = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[381])))
	if aop != aoq {
		goto lT
	}
	aos = m.Env.PyDict_SetItem(m, u, J5, db)
	a = m.M
	J6 = aos
lU:
	if 0 <= J6 {
		goto lV
	}
	iO = 0
	h = kM
	i = db
	j = iO
	g = u
	k = iO
	l = iO
	n = D
	o = P
	p = iO
	q = iO
	goto b
lT:
	aot = m.Env.PyObject_SetItem(m, u, J5, db)
	a = m.M
	J6 = aot
	goto lU
lV:
	J7 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < J7 {
		goto ge
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = J8
	if J8 != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ge:
	n8 = 0
	J9 = 601
	aou = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[183])))
	fg = Fn8902(m, P, aov, D, u, n8)
	a = m.M
	if fg == n8 {
		ab = J9
		ac = u
		ad = D
		ae = P
		af = n8
		goto e
	}
	aow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	Ka = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[103])))
	aoy = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[183])))
	aoz = m.Env.PyDict_SetItem(m, aox, aoy, fg)
	a = m.M
	if !(0 <= aoz) {
		iP = 0
		h = J9
		i = fg
		j = iP
		g = u
		k = iP
		l = iP
		n = D
		o = P
		p = iP
		q = iP
		goto b
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Kb {
		goto gf
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Kc
	if Kc != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
gf:
	Kd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Kd {
		goto gg
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Ke
	if Ke != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
gg:
	Kf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Kf {
		goto gh
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Kg
	if Kg != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
gh:
	Kh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Kh {
		goto gi
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Ki
	if Ki != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
gi:
	aoA = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[124])))
	gW = Fn8897(m, aoB)
	a = m.M
	if gW == 0 {
		e = 632
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gW
	Kj = 632
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a7 == 0 {
		la = Kj
		lb = gW
		goto U
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Kk {
		goto gj
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Kl
	if Kl != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
gj:
	Km = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Km {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = Km + 1
lW:
	ax = Fn8899(m, a7)
	a = m.M
	if ax == 0 {
		n9 = 0
		bx = Kj
		by = b
		bz = n9
		bA = a7
		bB = a7
		bC = n9
		bD = n9
		goto j
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Kn {
		goto gk
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Ko
	if Ko != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
gk:
	Kp = 0
	aI = Fn8903(m, Kp, ax)
	a = m.M
	if aI == 0 {
		oa = 0
		v = 632
		w = ax
		x = oa
		y = oa
		z = a7
		A = oa
		B = Kp
		goto c
	}
	Kq = 0
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[191])))
	aoC = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[160])))
	R = Fn8901(m, aI, ax, Ks, Ks, Kq, aoC)
	a = m.M
	if R == 0 {
		Kt = 0
		v = 632
		w = ax
		x = Kt
		y = aI
		z = a7
		A = Kt
		B = Kq
		goto c
	}
	if ax == a7 {
		goto lX
	}
	aoD = m.G1
	aoE = m.Env.PyDict_SetItemString(m, R, aoD+79956, a7)
	a = m.M
	if !(0 <= aoE) {
		ob = 0
		G = 632
		H = R
		I = ax
		J = ob
		K = aI
		L = a7
		N = ob
		O = ob
		goto d
	}
lX:
	Ku = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Ku {
		goto gl
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Kv
	if Kv != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
gl:
	aoF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aoG = m.G10
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[106])))
	Ky = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[242])))
	if aoF != aoG {
		goto lY
	}
	aoH = m.Env.PyDict_SetItem(m, R, Ky, Kx)
	a = m.M
	Kz = aoH
lZ:
	oc = 0
	if oc <= Kz {
		goto l0
	}
	pR = 633
	pS = R
	pT = ax
	pU = aI
	pV = oc
	goto aj
lY:
	aoI = m.Env.PyObject_SetItem(m, R, Ky, Kx)
	a = m.M
	Kz = aoI
	goto lZ
l0:
	kN = 635
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		bm = kN
		bn = R
		bo = ax
		bp = aI
		bq = oc
		goto i
	}
	KA = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[256])))
	aoK = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[257])))
	aoL = m.Env.PyDict_SetItem(m, dc, aoJ, aoK)
	a = m.M
	if aoL < 0 {
		goto bg
	}
	KB = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[219])))
	aoN = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[248])))
	aoO = m.Env.PyDict_SetItem(m, dc, aoM, aoN)
	a = m.M
	if aoO < 0 {
		goto bg
	}
	iQ = m.G1
	aoP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[382])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[160])))
	aoR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[103])))
	aoS = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[383])))
	dP = Fn8905(m, iQ+774280, 2, aoP, aoQ, aoR, aoS)
	a = m.M
	if dP == 0 {
		goto bg
	}
	aoT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = dc
	iR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iR {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iR + 1
	if iR == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iR
	if iR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bh:
	fh = Fn8908(m, dP)
	a = m.M
	if fh == 0 {
		ow = kN
		ox = dP
		goto bi
	}
	KC = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < KC {
		goto gm
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = KD
	if KD != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gm:
	aoU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aoV = m.G10
	aoW = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[260])))
	if aoU != aoV {
		goto l1
	}
	aoX = m.Env.PyDict_SetItem(m, R, KE, fh)
	a = m.M
	KF = aoX
l2:
	if 0 <= KF {
		goto l3
	}
	od = 0
	G = kN
	H = R
	I = ax
	J = od
	K = aI
	L = fh
	N = od
	O = od
	goto d
bg:
	oy = 0
	G = kN
	H = R
	I = ax
	J = oy
	K = aI
	L = dc
	N = oy
	O = oy
	goto d
bi:
	d2 = ow
	d3 = R
	d4 = ax
	d5 = aI
	d6 = 0
	d7 = ox
	goto t
l1:
	aoY = m.Env.PyObject_SetItem(m, R, KE, fh)
	a = m.M
	KF = aoY
	goto l2
l3:
	KG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < KG {
		goto gn
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = KH
	if KH != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
gn:
	kO = 639
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		Ng = kO
		goto gp
	}
	KI = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[219])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[261])))
	ao1 = m.Env.PyDict_SetItem(m, dQ, aoZ, ao0)
	a = m.M
	if ao1 < 0 {
		goto gq
	}
	iS = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[384])))
	ao3 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[160])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[103])))
	ao5 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[385])))
	dR = Fn8905(m, iS+774296, 2, ao2, ao3, ao4, ao5)
	a = m.M
	if dR == 0 {
		goto gq
	}
	ao6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = dQ
	iT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iT + 1
	if iT == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iT
	if iT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bj:
	fi = Fn8908(m, dR)
	a = m.M
	if fi == 0 {
		ow = kO
		ox = dR
		goto bi
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < KJ {
		goto gr
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = KK
	if KK != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
gr:
	ao7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao8 = m.G10
	ao9 = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[264])))
	if ao7 != ao8 {
		goto l4
	}
	apa = m.Env.PyDict_SetItem(m, R, KL, fi)
	a = m.M
	KM = apa
l5:
	if 0 <= KM {
		goto l6
	}
	oe = 0
	G = kO
	H = R
	I = ax
	J = oe
	K = aI
	L = fi
	N = oe
	O = oe
	goto d
gp:
	pR = Ng
	pS = R
	pT = ax
	pU = aI
	pV = 0
	goto aj
gq:
	ov = 0
	G = kO
	H = R
	I = ax
	J = ov
	K = aI
	L = dQ
	N = ov
	O = ov
	goto d
l4:
	apb = m.Env.PyObject_SetItem(m, R, KL, fi)
	a = m.M
	KM = apb
	goto l5
l6:
	KN = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < KN {
		goto gs
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = KO
	if KO != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
gs:
	kP = 643
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		Ng = kP
		goto gp
	}
	KP = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[265])))
	apd = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[386])))
	ape = m.Env.PyDict_SetItem(m, dd, apc, apd)
	a = m.M
	if ape < 0 {
		goto bk
	}
	KQ = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[219])))
	apg = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[387])))
	aph = m.Env.PyDict_SetItem(m, dd, apf, apg)
	a = m.M
	if aph < 0 {
		goto bk
	}
	iU = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[388])))
	apj = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[160])))
	apk = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[103])))
	apl = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[389])))
	dS = Fn8905(m, iU+774312, 2, api, apj, apk, apl)
	a = m.M
	if dS == 0 {
		goto bk
	}
	apm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = dd
	iV = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iV {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV + 1
	if iV == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV
	if iV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	fj = Fn8908(m, dS)
	a = m.M
	if fj == 0 {
		ow = kP
		ox = dS
		goto bi
	}
	KR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < KR {
		goto gt
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = KS
	if KS != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
gt:
	apn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	apo = m.G10
	app = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[273])))
	if apn != apo {
		goto l7
	}
	apq = m.Env.PyDict_SetItem(m, R, KT, fj)
	a = m.M
	KU = apq
l8:
	if 0 <= KU {
		goto l9
	}
	of = 0
	G = kP
	H = R
	I = ax
	J = of
	K = aI
	L = fj
	N = of
	O = of
	goto d
bk:
	ou = 0
	G = kP
	H = R
	I = ax
	J = ou
	K = aI
	L = dd
	N = ou
	O = ou
	goto d
l7:
	apr = m.Env.PyObject_SetItem(m, R, KT, fj)
	a = m.M
	KU = apr
	goto l8
l9:
	KV = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < KV {
		goto gu
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = KW
	if KW != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
gu:
	aps = m.G1
	apt = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[191])))
	fk = Fn8902(m, aI, apt, ax, R, 0)
	a = m.M
	if fk != 0 {
		goto ma
	}
	Nc = 632
	Nd = R
	Ne = ax
	Nf = aI
mb:
	kT = 0
	G = Nc
	H = Nd
	I = Ne
	J = kT
	K = Nf
	L = kT
	N = kT
	O = kT
	goto d
ma:
	apu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	KX = m.G1
	apv = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[103])))
	apw = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[191])))
	apx = m.Env.PyDict_SetItem(m, apv, apw, fk)
	a = m.M
	if !(0 <= apx) {
		og = 0
		G = 632
		H = R
		I = ax
		J = og
		K = aI
		L = fk
		N = og
		O = og
		goto d
	}
	KY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < KY {
		goto gv
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = KZ
	if KZ != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
gv:
	K0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < K0 {
		goto gw
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = K1
	if K1 != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
gw:
	K2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < K2 {
		goto gx
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = K3
	if K3 != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gx:
	K4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < K4 {
		goto gy
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = K5
	if K5 != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
gy:
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[124])))
	gX = Fn8897(m, apz)
	a = m.M
	if gX == 0 {
		e = 656
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	K6 = 656
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bk == 0 {
		iW = 0
		v = K6
		w = gX
		x = iW
		y = iW
		z = iW
		A = iW
		B = iW
		goto c
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < K7 {
		goto gz
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = K8
	if K8 != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gz:
	K9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < K9 {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = K9 + 1
mc:
	ag = Fn8899(m, bk)
	a = m.M
	if ag == 0 {
		kQ = 0
		Os = K6
		Ot = kQ
		ph = bk
		Ou = kQ
		Ov = kQ
		Ow = kQ
		goto c2
	}
	La = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < La {
		goto gA
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Lb
	if Lb != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gA:
	Lc = 0
	ay = Fn8903(m, Lc, ag)
	a = m.M
	if ay == 0 {
		lm = 656
		ln = ag
		lo = Lc
		lp = 0
		lq = bk
		goto Q
	}
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[192])))
	apA = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[160])))
	F = Fn8901(m, ay, ag, Le, Le, 0, apA)
	a = m.M
	if F == 0 {
		Nc = 656
		Nd = ag
		Ne = ay
		Nf = bk
		goto mb
	}
	if ag == bk {
		goto md
	}
	apB = m.G1
	apC = m.Env.PyDict_SetItemString(m, F, apB+79956, bk)
	a = m.M
	if apC < 0 {
		Nb = bk
		goto gB
	}
md:
	Lf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Lf {
		goto gC
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Lg
	if Lg != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gC:
	apD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	apE = m.G10
	Lh = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[106])))
	Lj = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[242])))
	if apD != apE {
		goto me
	}
	apF = m.Env.PyDict_SetItem(m, F, Lj, Li)
	a = m.M
	Lk = apF
mf:
	oh = 0
	if oh <= Lk {
		goto mg
	}
	M8 = 657
	M9 = oh
mh:
	Na = 0
	hb = M8
	hc = ag
	hd = ay
	he = Na
	hf = F
	hg = Na
	hh = M9
	goto D
gB:
	bm = 656
	bn = ag
	bo = ay
	bp = Nb
	bq = F
	goto i
me:
	apG = m.Env.PyObject_SetItem(m, F, Lj, Li)
	a = m.M
	Lk = apG
	goto mf
mg:
	gY = 659
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		Nw = gY
		Nx = ag
		Ny = ay
		Nz = F
		NA = oh
		goto di
	}
	Ll = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[256])))
	apI = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[257])))
	apJ = m.Env.PyDict_SetItem(m, co, apH, apI)
	a = m.M
	if apJ < 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	Lm = m.G1
	apK = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[219])))
	apL = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[248])))
	apM = m.Env.PyDict_SetItem(m, co, apK, apL)
	a = m.M
	if apM < 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	iX = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[390])))
	apO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[160])))
	apP = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[103])))
	apQ = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[391])))
	dT = Fn8905(m, iX+774328, 2, apN, apO, apP, apQ)
	a = m.M
	if dT == 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	apR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = co
	iY = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iY + 1
	if iY == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iY
	if iY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bm:
	fl = Fn8908(m, dT)
	a = m.M
	if fl == 0 {
		os = gY
		ot = dT
		goto bn
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Ln {
		goto gD
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Lo
	if Lo != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gD:
	apS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	apT = m.G10
	apU = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[260])))
	if apS != apT {
		goto mi
	}
	apV = m.Env.PyDict_SetItem(m, F, Lp, fl)
	a = m.M
	Lq = apV
mj:
	if Lq < 0 {
		ft = gY
		fu = ag
		fv = ay
		fw = fl
		fx = F
		goto C
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Lr {
		goto gE
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Ls
	if Ls != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
gE:
	iZ = 663
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		M7 = iZ
		goto gF
	}
	Lt = m.G1
	apX = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[219])))
	apY = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[261])))
	apZ = m.Env.PyDict_SetItem(m, de, apX, apY)
	a = m.M
	if apZ < 0 {
		bm = iZ
		bn = ag
		bo = ay
		bp = de
		bq = F
		goto i
	}
	i0 = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[392])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[160])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[103])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[393])))
	dU = Fn8905(m, i0+774344, 2, ap0, ap1, ap2, ap3)
	a = m.M
	if dU == 0 {
		bm = iZ
		bn = ag
		bo = ay
		bp = de
		bq = F
		goto i
	}
	ap4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = de
	i1 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = i1 + 1
	if i1 == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = i1
	if i1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bo:
	fm = Fn8908(m, dU)
	a = m.M
	if fm == 0 {
		os = iZ
		ot = dU
		goto bn
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Lu {
		goto gG
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Lv
	if Lv != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
gG:
	ap5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap6 = m.G10
	ap7 = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(ap7)+uint32(_consts[264])))
	if ap5 != ap6 {
		goto mk
	}
	ap8 = m.Env.PyDict_SetItem(m, F, Lw, fm)
	a = m.M
	Lx = ap8
ml:
	if Lx < 0 {
		ft = iZ
		fu = ag
		fv = ay
		fw = fm
		fx = F
		goto C
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Ly {
		goto gH
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Lz
	if Lz != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
gH:
	gZ = 667
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		M7 = gZ
		goto gF
	}
	LA = m.G1
	aqa = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[265])))
	aqb = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[185])))
	aqc = m.Env.PyDict_SetItem(m, cp, aqa, aqb)
	a = m.M
	if aqc < 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	LB = m.G1
	aqd = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[219])))
	aqe = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[394])))
	aqf = m.Env.PyDict_SetItem(m, cp, aqd, aqe)
	a = m.M
	if aqf < 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	i2 = m.G1
	aqg = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[395])))
	aqh = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[160])))
	aqi = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[103])))
	aqj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[396])))
	dV = Fn8905(m, i2+774360, 2, aqg, aqh, aqi, aqj)
	a = m.M
	if dV == 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	aqk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = cp
	i3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i3 + 1
	if i3 == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i3
	if i3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bp:
	fn = Fn8908(m, dV)
	a = m.M
	if fn == 0 {
		os = gZ
		ot = dV
		goto bn
	}
	LC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < LC {
		goto gI
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = LD
	if LD != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
gI:
	aql = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aqm = m.G10
	aqn = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(aqn)+uint32(_consts[273])))
	if aql != aqm {
		goto mm
	}
	aqo = m.Env.PyDict_SetItem(m, F, LE, fn)
	a = m.M
	LF = aqo
mn:
	if LF < 0 {
		ft = gZ
		fu = ag
		fv = ay
		fw = fn
		fx = F
		goto C
	}
	LG = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < LG {
		goto gJ
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = LH
	if LH != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
gJ:
	oi = 0
	aqq = m.G1
	aqr = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[192])))
	fo = Fn8902(m, ay, aqr, ag, F, oi)
	a = m.M
	if fo == oi {
		Nb = oi
		goto gB
	}
	aqs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	LI = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[103])))
	aqu = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[192])))
	aqv = m.Env.PyDict_SetItem(m, aqt, aqu, fo)
	a = m.M
	if 0 <= aqv {
		goto mo
	}
	oj = 0
	G = 656
	H = ag
	I = ay
	J = oj
	K = fo
	L = F
	N = oj
	O = oj
	goto d
bn:
	d2 = os
	d3 = ag
	d4 = ay
	d5 = 0
	d6 = F
	d7 = ot
	goto t
mi:
	apW = m.Env.PyObject_SetItem(m, F, Lp, fl)
	a = m.M
	Lq = apW
	goto mj
C:
	or = 0
	G = ft
	H = fu
	I = fv
	J = or
	K = fw
	L = fx
	N = or
	O = or
	goto d
gF:
	M8 = M7
	M9 = 0
	goto mh
mk:
	ap9 = m.Env.PyObject_SetItem(m, F, Lw, fm)
	a = m.M
	Lx = ap9
	goto ml
mm:
	aqp = m.Env.PyObject_SetItem(m, F, LE, fn)
	a = m.M
	LF = aqp
	goto mn
mo:
	LJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < LJ {
		goto gK
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = LK
	if LK != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
gK:
	LL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < LL {
		goto gL
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = LM
	if LM != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
gL:
	LN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < LN {
		goto gM
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = LO
	if LO != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
gM:
	LP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < LP {
		goto gN
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = LQ
	if LQ != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
gN:
	aqw = m.G1
	aqx = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[397])))
	g0 = Fn8897(m, aqx)
	a = m.M
	if g0 == 0 {
		e = 680
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g0
	bl = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bl == 0 {
		On = 680
		Oo = g0
		goto c3
	}
	LR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < LR {
		goto gO
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = LS
	if LS != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
gO:
	LT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LT {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = LT + 1
mp:
	kR = 680
	aa = Fn8899(m, bl)
	a = m.M
	if aa == 0 {
		ok = 0
		Oj = kR
		o9 = bl
		Ok = ok
		Ol = ok
		Om = ok
		goto c4
	}
	LU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LU {
		goto gP
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = LV
	if LV != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gP:
	ol = 0
	av = Fn8903(m, ol, aa)
	a = m.M
	if av == ol {
		NC = kR
		ND = bl
		NE = ol
		NF = aa
		goto dh
	}
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[193])))
	aqy = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[160])))
	Q = Fn8901(m, av, aa, LX, LX, 0, aqy)
	a = m.M
	if Q == 0 {
		om = 0
		hb = kR
		hc = av
		hd = bl
		he = om
		hf = aa
		hg = om
		hh = om
		goto D
	}
	if aa == bl {
		goto mq
	}
	aqz = m.G1
	aqA = m.Env.PyDict_SetItemString(m, Q, aqz+79956, bl)
	a = m.M
	if aqA < 0 {
		ft = kR
		fu = av
		fv = bl
		fw = Q
		fx = aa
		goto C
	}
mq:
	LY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LY {
		goto gQ
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = LZ
	if LZ != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gQ:
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto mr
	}
	oq = 681
gR:
	M4 = oq
	M5 = 0
ms:
	M6 = 0
	p0 = M4
	p1 = av
	p2 = M5
	p3 = M6
	p4 = Q
	p5 = aa
	p6 = M6
	goto ai
mr:
	on = 681
	L0 = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[256])))
	aqC = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[257])))
	aqD = m.Env.PyDict_SetItem(m, cq, aqB, aqC)
	a = m.M
	if aqD < 0 {
		bm = on
		bn = av
		bo = cq
		bp = Q
		bq = aa
		goto i
	}
	L3 = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[219])))
	aqF = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[248])))
	aqG = m.Env.PyDict_SetItem(m, cq, aqE, aqF)
	a = m.M
	if aqG < 0 {
		bm = on
		bn = av
		bo = cq
		bp = Q
		bq = aa
		goto i
	}
	i4 = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[398])))
	aqI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[160])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[103])))
	aqK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[399])))
	dW = Fn8905(m, i4+774376, 2, aqH, aqI, aqJ, aqK)
	a = m.M
	if dW == 0 {
		ft = on
		fu = av
		fv = cq
		fw = Q
		fx = aa
		goto C
	}
	aqL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = cq
	i5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i5 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i5 + 1
	if i5 == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i5
	if i5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bq:
	fp = Fn8908(m, dW)
	a = m.M
	if fp == 0 {
		g4 = 681
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dW
		goto G
	}
	L5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < L5 {
		goto gS
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = L7
	if L7 != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
gS:
	aqM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aqN = m.G10
	aqO = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[260])))
	if aqM != aqN {
		goto mt
	}
	aqP = m.Env.PyDict_SetItem(m, Q, Ma, fp)
	a = m.M
	Mb = aqP
mu:
	Mc = 0
	if Mc <= Mb {
		goto mv
	}
	d2 = 681
	d3 = av
	d4 = fp
	d5 = Q
	d6 = aa
	d7 = Mc
	goto t
mt:
	aqQ = m.Env.PyObject_SetItem(m, Q, Ma, fp)
	a = m.M
	Mb = aqQ
	goto mu
mv:
	Md = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Md {
		goto gT
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Me
	if Me != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
gT:
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		oq = 685
		goto gR
	}
	Mf = 685
	Mg = m.G1
	aqR = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[219])))
	aqS = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[261])))
	aqT = m.Env.PyDict_SetItem(m, df, aqR, aqS)
	a = m.M
	if aqT < 0 {
		bm = Mf
		bn = av
		bo = df
		bp = Q
		bq = aa
		goto i
	}
	i6 = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[400])))
	aqV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[160])))
	aqW = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[103])))
	aqX = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[401])))
	dX = Fn8905(m, i6+774392, 2, aqU, aqV, aqW, aqX)
	a = m.M
	if dX == 0 {
		ft = Mf
		fu = av
		fv = df
		fw = Q
		fx = aa
		goto C
	}
	aqY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+76)) = df
	i7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < i7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i7 + 1
	if i7 == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i7
	if i7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
br:
	fq = Fn8908(m, dX)
	a = m.M
	if fq == 0 {
		g4 = 685
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dX
		goto G
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Mh {
		goto gU
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Mi
	if Mi != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
gU:
	aqZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq0 = m.G10
	aq1 = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(aq1)+uint32(_consts[264])))
	if aqZ != aq0 {
		goto mw
	}
	aq2 = m.Env.PyDict_SetItem(m, Q, Mj, fq)
	a = m.M
	Mk = aq2
mx:
	Ml = 0
	if Ml <= Mk {
		goto my
	}
	d2 = 685
	d3 = av
	d4 = fq
	d5 = Q
	d6 = aa
	d7 = Ml
	goto t
mw:
	aq3 = m.Env.PyObject_SetItem(m, Q, Mj, fq)
	a = m.M
	Mk = aq3
	goto mx
my:
	Mm = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Mm {
		goto gV
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Mn
	if Mn != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
gV:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		oq = 689
		goto gR
	}
	oo = 689
	Mo = m.G1
	aq4 = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[265])))
	aq5 = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[185])))
	aq6 = m.Env.PyDict_SetItem(m, cr, aq4, aq5)
	a = m.M
	if aq6 < 0 {
		bm = oo
		bn = av
		bo = cr
		bp = Q
		bq = aa
		goto i
	}
	Mp = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[219])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[402])))
	aq9 = m.Env.PyDict_SetItem(m, cr, aq7, aq8)
	a = m.M
	if aq9 < 0 {
		bm = oo
		bn = av
		bo = cr
		bp = Q
		bq = aa
		goto i
	}
	i8 = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[403])))
	arb = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[160])))
	arc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[103])))
	ard = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[404])))
	dY = Fn8905(m, i8+774408, 2, ara, arb, arc, ard)
	a = m.M
	if dY == 0 {
		ft = oo
		fu = av
		fv = cr
		fw = Q
		fx = aa
		goto C
	}
	are = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = cr
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9 + 1
	if i9 == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9
	if i9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bs:
	fr = Fn8908(m, dY)
	a = m.M
	if fr == 0 {
		g4 = 689
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dY
		goto G
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Mq {
		goto gW
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Mr
	if Mr != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
gW:
	arf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	arg = m.G10
	arh = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[273])))
	if arf != arg {
		goto mz
	}
	ari = m.Env.PyDict_SetItem(m, Q, Ms, fr)
	a = m.M
	Mt = ari
mA:
	Mu = 0
	if Mu <= Mt {
		goto mB
	}
	d2 = 689
	d3 = av
	d4 = fr
	d5 = Q
	d6 = aa
	d7 = Mu
	goto t
mz:
	arj = m.Env.PyObject_SetItem(m, Q, Ms, fr)
	a = m.M
	Mt = arj
	goto mA
mB:
	Mv = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < Mv {
		goto gX
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = Mw
	if Mw != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
gX:
	Mx = 0
	ark = m.G1
	arl = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[193])))
	fs = Fn8902(m, av, arl, aa, Q, Mx)
	a = m.M
	if fs == 0 {
		M4 = 680
		M5 = Mx
		goto ms
	}
	arm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	My = 0
	Mz = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[103])))
	aro = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[193])))
	arp = m.Env.PyDict_SetItem(m, arn, aro, fs)
	a = m.M
	if !(My <= arp) {
		d2 = 680
		d3 = av
		d4 = fs
		d5 = Q
		d6 = aa
		d7 = My
		goto t
	}
	MA = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < MA {
		goto gY
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = MB
	if MB != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
gY:
	MC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < MC {
		goto gZ
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = MD
	if MD != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
gZ:
	ME = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ME {
		goto g0
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = MF
	if MF != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
g0:
	MG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < MG {
		goto g1
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = MH
	if MH != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g1:
	kS = 1
	arq = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[120])))
	dZ = Fn8897(m, arr)
	a = m.M
	if dZ == 0 {
		e = 704
		d = b
		f = kS
		goto a
	}
	ars = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[405])))
	art = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	MJ = *(*int32)(unsafe.Add(a, uint32(art)+72))
	if MJ == 0 {
		goto mC
	}
	aru = m.T0[MJ].(func(*base.Module, int32, int32) int32)(m, dZ, MI)
	a = m.M
	g1 = aru
mD:
	if g1 != 0 {
		goto mE
	}
	NN = 704
	NO = dZ
	NP = 0
	goto dd
mC:
	arv = m.Env.PyObject_GetAttr(m, dZ, MI)
	a = m.M
	g1 = arv
	goto mD
mE:
	MK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < MK {
		goto g2
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ML
	if ML != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
g2:
	MM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = MM
	arw = m.G1
	arx = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = arx
	g2 = Fn8906(m, g1, b+52, -2147483647, MM)
	a = m.M
	MN = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < MN {
		goto g3
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = MO
	if MO != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
g3:
	if g2 == 0 {
		e = 704
		d = b
		f = kS
		goto a
	}
	MP = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[103])))
	arz = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[407])))
	arA = m.Env.PyDict_SetItem(m, ary, arz, g2)
	a = m.M
	if !(0 <= arA) {
		Nl = 704
		Nm = g2
		goto dk
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < MQ {
		goto g4
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = MR
	if MR != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
g4:
	op = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[103])))
	arC = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[408])))
	arD = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[110])))
	arE = m.Env.PyDict_SetItem(m, arB, arC, arD)
	a = m.M
	if !(0 <= arE) {
		e = 705
		d = b
		f = kS
		goto a
	}
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		e = 711
		d = b
		f = kS
		goto a
	}
	MS = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[265])))
	arG = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[360])))
	arH = m.Env.PyDict_SetItem(m, dg, arF, arG)
	a = m.M
	if arH < 0 {
		goto bt
	}
	MT = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[219])))
	arJ = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[409])))
	arK = m.Env.PyDict_SetItem(m, dg, arI, arJ)
	a = m.M
	if arK < 0 {
		goto bt
	}
	ja = m.G1
	MU = 0
	arL = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[200])))
	arM = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[160])))
	arN = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[103])))
	arO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[410])))
	d0 = Fn8905(m, ja+774424, MU, arL, arM, arN, arO)
	a = m.M
	if d0 == MU {
		goto bt
	}
	arP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = dg
	jb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jb + 1
	if jb == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jb
	if jb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bu:
	MV = 0
	MW = m.G1
	arQ = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[103])))
	arR = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[200])))
	arS = m.Env.PyDict_SetItem(m, arQ, arR, d0)
	a = m.M
	if MV <= arS {
		goto mF
	}
	lr = 711
	ls = d0
	lt = MV
	goto P
bt:
	M3 = 0
	fR = 711
	fS = b
	fT = M3
	fU = dg
	fV = M3
	goto O
mF:
	MX = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < MX {
		goto g5
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = MY
	if MY != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
g5:
	g3 = m.Env.PyDict_New(m)
	a = m.M
	if g3 == 0 {
		goto g
	}
	MZ = 0
	M0 = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[103])))
	arU = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[411])))
	arV = m.Env.PyDict_SetItem(m, arT, arU, g3)
	a = m.M
	if !(MZ <= arV) {
		lr = 1
		ls = g3
		lt = MZ
		goto P
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < M1 {
		dh = b
		goto r
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = M2
	if M2 != 0 {
		dh = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	dh = b
	goto r
ha:
	ar3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar3 != 0 {
		dh = d
		goto r
	}
	ar4 = m.G1
	ar5 = m.G3
	ar6 = *(*int32)(unsafe.Add(a, uint32(ar5)))
	m.Env.PyErr_SetString(m, ar6, ar4+15891)
	a = m.M
	dh = d
	goto r
hc:
	Qa = 0
	goto hd
}
