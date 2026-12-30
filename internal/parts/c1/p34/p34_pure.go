//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p33"
	"unsafe"
)

func Fn327(m *base.Module, l0 int32) int32 {
	a := m.M
	var hQ, c, hR, cb, hS, hT, hU, cc, cd, bf, bC, ce, cf, cg, ch, ci int32
	var cj, bD, hV, hW, hX, hY, bE, ck, bF, cl, hZ, cm, bG, h0, cn, h1 int32
	var co, cp, cq, cr, cs, ct, cu, bH, s, aZ, cv, cw, bI, h2, h3, aw int32
	var bg, Z, h4, h5, cx, cy, h6, cz, cA, bJ, a0, h7, h8, bK, bh, bL int32
	var bM, bi, bj, bN, bk, bO, bP, h9, ia, cB, cC, bl, ib, bm, cD, cE int32
	var ic, cF, cG, id, y, cH, ie, cI, ig, cJ, ih, cK, ii, cL, ij, cM int32
	var ik, cN, il, cO, im, cP, cQ, cR, bQ, cS, in, io, ip, cT, cU, iq int32
	var cV, ir, is, cW, a1, cX, cY, cZ, c0, it, iu, c1, iv, iw, bR, ix int32
	var c2, iy, iz, iA, bS, iB, iC, iD, iE, bT, iF, iG, c3, iH, iI, iJ int32
	var iK, iL, iM, iN, E, iO, bU, iP, iQ, ax, c4, iR, iS, iT, c5, c6 int32
	var bn, iU, iV, ay, c7, iW, iX, iY, c8, c9, az, iZ, i0, i1, i2, i3 int32
	var i4, q, a2, da, db, dc, dd, w, de, aA, df, i5, i6, i7, dg, dh int32
	var aB, di, i8, i9, ja, dj, dk, aC, dl, jb, jc, jd, dm, dn, aD, do int32
	var je, jf, jg, dp, dq, aE, dr, jh, ji, jj, ds, dt, du, dv, dw, jk int32
	var jl, aa, dx, jm, dy, aF, dz, jn, jo, jp, dA, dB, dC, dD, dE, jq int32
	var jr, ab, dF, js, dG, aG, dH, jt, ju, jv, dI, dJ, dK, dL, dM, jw int32
	var jx, ac, dN, jy, dO, aH, dP, jz, jA, jB, dQ, dR, dS, dT, dU, jC int32
	var jD, ad, dV, jE, dW, aI, dX, jF, jG, jH, dY, dZ, d0, d1, F, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, aJ, d2, d3, jQ, jR, jS, d4, d5, jT int32
	var jU, G, jV, d6, jW, d7, jX, jY, aK, bV, d8, d9, jZ, j0, aL, ea int32
	var eb, bo, ec, j1, j2, j3, ed, ee, j4, j5, aM, ef, r, eg, eh, ei int32
	var f, bW, ej, ek, g, a3, bX, el, j6, j7, b, em, en, eo, ep, eq int32
	var er, j8, j9, es, et, bY, p, eu, ka, kb, ae, kc, kd, ke, ev, kf int32
	var kg, ew, ex, ey, ez, kh, ki, kj, eA, kk, kl, km, kn, eB, eC, ko int32
	var kp, eD, eE, eF, kq, kr, eG, bZ, ks, kt, a4, af, eH, eI, ku, kv int32
	var kw, eJ, kx, ky, eK, eL, eM, eN, kz, kA, ag, eO, kB, kC, kD, eP int32
	var kE, kF, eQ, eR, eS, eT, a5, kG, kH, kI, kJ, z, eU, kK, kL, kM int32
	var kN, kO, eV, kP, kQ, eW, eX, eY, eZ, a6, kR, kS, kT, kU, H, e0 int32
	var kV, kW, kX, kY, e1, kZ, k0, e2, e3, e4, e5, a7, k1, k2, k3, k4 int32
	var I, e6, k5, k6, k7, k8, e7, k9, la, e8, e9, fa, fb, a8, lb, lc int32
	var ld, le, J, fc, lf, lg, lh, li, fd, lj, lk, fe, ff, fg, fh, a9 int32
	var ll, lm, ln, lo, K, fi, lp, lq, lr, ls, fj, lt, lu, fk, fl, fm int32
	var fn, ba, lv, lw, lx, ly, L, fo, lz, lA, lB, lC, fp, lD, lE, fq int32
	var fr, fs, ft, bb, lF, lG, lH, lI, N, fu, lJ, lK, lL, lM, fv, lN int32
	var lO, fw, fx, fy, fz, bc, lP, lQ, lR, lS, A, fA, lT, lU, b0, fB int32
	var lV, lW, lX, fC, lY, lZ, fD, fE, fF, fG, fH, l1, l2, x, l3, l4 int32
	var l5, bd, aN, fI, fJ, fK, fL, fM, fN, l6, l7, l8, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, l9, ma, be, aO, fZ, f0, f1, f2, mb int32
	var mc, md, f3, f4, me, mf, O, mg, f5, mh, f6, mi, mj, f7, f8, f9 int32
	var ga, mk, ml, P, mm, gb, mn, gc, mo, mp, ah, gd, ge, mq, b1, mr int32
	var ai, gf, aP, gg, gh, gi, gj, gk, gl, gm, ms, mt, mu, gn, gp, mv int32
	var mw, Q, mx, gq, my, gr, mz, mA, aj, gs, gt, b2, gu, mB, ak, gv int32
	var aQ, gw, gx, gy, gz, gA, gB, gC, mC, mD, mE, gD, gE, mF, mG, R int32
	var mH, gF, mI, gG, mJ, mK, al, gH, gI, b3, mL, gJ, mM, am, gK, aR int32
	var gL, gM, gN, gO, gP, gQ, gR, mN, mO, mP, gS, gT, mQ, mR, S, mS int32
	var gU, mT, gV, mU, mV, an, gW, gX, mW, b4, mX, ao, gY, aS, gZ, g0 int32
	var g1, g2, g3, g4, g5, mY, mZ, m0, g6, g7, aT, g8, g9, m1, m2, m3 int32
	var ha, hb, hc, hd, he, hf, ap, aq, ar, hg, hh, hi, hj, hk, T, U int32
	var V, W, X, Y, hl, hm, hn, ho, hp, hq, hr, t, u, v, bp, i int32
	var h, j, k, l, n, o, hs, ht, bq, br, bs, bt, bu, bv, hu, hv int32
	var aU, aV, aW, aX, aY, bw, bx, by, bz, bA, hw, hx, as, at, au, av int32
	var hy, hz, B, C, D, hA, hB, hC, hD, hE, b5, b6, hF, hG, m4, m5 int32
	var m6, b7, b8, hH, hI, hJ, hK, d, e, m7, hL, m8, m9, b9, hM, bB int32
	var na, hN, hO, nb, nc, nd, ne, nf, ng, hP, ca int32
	_, _, _, _, _, _, _, _, _, _, _ = hZ, kK, kL, kV, k5, lf, lp, lz, lJ, lT, l3
	hQ = m.G0
	c = hQ - 256
	m.G0 = c
	hR = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[0])))
	if cb == 0 {
		goto aK
	}
	if cb != l0 {
		goto aL
	}
	ca = 0
n:
	m.G0 = c + 256
	return ca
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
aM:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0]))) = l0
	bf = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1]))) = bf
	bC = 0
	if bf != 0 {
		goto aN
	}
	d = 1
	e = bC
a:
	m7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[0])))
	if hL == 0 {
		goto aO
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	if e^1|base.B2i32(m9 == 0) != 0 {
		bB = hL
		goto aP
	}
	b9 = m.G1
	Fn346(m, b9+5286, d, b9+903)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[0])))
	if hM == 0 {
		goto f
	}
	bB = hM
aP:
	na = m.G1
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[0]))) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
f:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[0])))
	if ng != 0 {
		goto aQ
	}
	hP = -1
aR:
	ca = hP
	goto n
aL:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+87174)
	a = m.M
	ca = -1
	goto n
aN:
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
aS:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[2]))) = cg
	if cg == 0 {
		d = 1
		e = bC
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[3]))) = ci
	if ci == 0 {
		d = 1
		e = bC
		goto a
	}
	cj = 0
	bD = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[0])))
	hW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	hX = m.Env.PyObject_SetAttrString(m, hV, bD+76223, hW)
	a = m.M
	if !(cj <= hX) {
		d = 1
		e = cj
		goto a
	}
	hY = m.G7
	bE = *(*int32)(unsafe.Add(a, uint32(hY)))
	if bE&-65536 == 51314688 {
		goto aT
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bE)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 5291
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF + 49329
	cl = c + 48
	hZ = m.Env.PyOS_snprintf(m, cl, int32(200), bF+66380, c+ck)
	a = m.M
	cm = 1
	bG = 0
	h0 = m.Env.PyErr_WarnEx(m, bG, cl, cm)
	a = m.M
	if h0 < bG {
		d = cm
		e = bG
		goto a
	}
aT:
	cn = 0
	h1 = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[4]))) = co
	if co == 0 {
		d = 1
		e = cn
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+95378, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[5]))) = cr
	if cr == 0 {
		d = 1
		e = cp
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+95378, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[6]))) = cu
	if cu == 0 {
		d = 1
		e = cs
		goto a
	}
	bH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5009))
	a = m.M
	if s == bH {
		d = 1
		e = bH
		goto a
	}
	aZ = s + 16
	cv = 0
	cw = cv
	bI = cv
aU:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+100224+bI))))
	aw = cw
	bg = h3 | 65280
	Z = bI + 1
aV:
	if bg&1 == 0 {
		goto aW
	}
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+100224+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aw))) = uint8(h5)
	cx = 1
	bi = aw + cx
	bj = Z + cx
aX:
	if 5009 <= uint32(bi) {
		goto aY
	}
	if bg&512 == 0 {
		cw = bi
		bI = bj
		goto aU
	}
	aw = bi
	bg = int32(uint32(bg) >> 1)
	Z = bj
	goto aV
aY:
	if bj != 2952 {
		goto aZ
	}
	bN = 0
	bk = bN
	bO = bN
	bP = bN
a0:
	h9 = m.G1
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(h9+99728+bk))))
	cB = ia & 4095
	cC = 0
	bl = m.Env.PyUnicode_DecodeUTF8(m, aZ+bO, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	if bl == cC {
		bm = bl
		goto o
	}
	if uint32(bP) < 16 {
		bm = bl
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = ib
o:
	if bm != 0 {
		goto a1
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	d = 1
	e = 0
	goto a
aW:
	cy = Z + 2
	h6 = m.G1
	cz = h6 + 100224 + Z
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bJ = cA & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto a2
	}
	bK = cy
	bh = a0
	bL = bJ
q:
	bM = bh + 3
	if bM == 0 {
		goto a3
	}
	base.MemoryCopy(m, aZ+aw, aZ+(aw-(bL+bh))+-3, bM)
a3:
	bi = bM + aw
	bj = bK
	goto aX
a2:
	if !(base.I32_extend8_s(a0) < 0) {
		bK = cy
		bh = a0 & 31
		bL = a0<<2&384 + bJ
		goto q
	}
	h7 = m.G1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7+100224+Z+2))))
	bK = Z + 3
	bh = h8
	bL = a0<<7&16256 + bJ
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = hJ
	e = hK
	goto a
aZ:
	m4 = m.G1
	m5 = m.G6
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+64509)
	a = m.M
	b7 = 0
	b8 = 1
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		d = b8
		e = b7
		goto a
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		d = b8
		e = b7
		goto a
	}
	hJ = b8
	hK = b7
	goto r
a4:
	id = m.G1
	y = aZ + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, y, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[7]))) = cH
	if cH == 0 {
		goto e
	}
	ie = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, y+41, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[8]))) = cI
	if cI == 0 {
		goto e
	}
	ig = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, y+58, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[9]))) = cJ
	if cJ == 0 {
		goto e
	}
	ih = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, y+109, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[10]))) = cK
	if cK == 0 {
		goto e
	}
	ii = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, y+168, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[11]))) = cL
	if cL == 0 {
		goto e
	}
	ij = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, y+268, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[12]))) = cM
	if cM == 0 {
		goto e
	}
	ik = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, y+319, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[13]))) = cN
	if cN == 0 {
		goto e
	}
	il = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, y+340, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[14]))) = cO
	if cO == 0 {
		goto e
	}
	im = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, y+342, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[15]))) = cP
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bQ = 172
a5:
	cS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in+815268+bQ)))
	ip = m.Env.PyObject_Hash(m, io)
	a = m.M
	if ip == -1 {
		goto a6
	}
	cT = bQ + 4
	if cT == 704 {
		goto a7
	}
	bQ = cT
	goto a5
a1:
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(ic+815268+bk+172))) = bm
	cF = bO + cB
	cG = bP + 1
	if cG != 124 {
		bk = bk + 4
		bO = cF
		bP = cG
		goto a0
	}
	goto a4
e:
	b5 = 0
	b6 = 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		d = b6
		e = b5
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG == 0 {
		hJ = b6
		hK = b5
		goto r
	}
	d = b6
	e = b5
	goto a
a7:
	cU = 1
	iq = m.G1
	cV = m.Env.PyLong_FromLong(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[16]))) = cV
	if cV == 0 {
		d = cU
		e = cS
		goto a
	}
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir != 0 {
		goto c
	}
	is = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = is
	cW = 1
	a1 = m.Env.PyTuple_Pack(m, cW, c)
	a = m.M
	if a1 == 0 {
		goto a8
	}
	cX = m.G1
	cY = Fn328(m, 0, cX+633936, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cZ {
		c1 = cY
		goto a9
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	if c0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ba:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[17])))
	c1 = iu
a9:
	if c1 != 0 {
		goto t
	}
a8:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto t
	}
	d = cW
	e = 1
	goto a
a6:
	d = 1
	e = cS
	goto a
c:
	hE = 1
	d = hE
	e = hE
	goto a
t:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw != 0 {
		goto c
	}
	bR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[17])))
	c2 = Fn328(m, ix, bR+634024, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18]))) = c2
	if c2 != 0 {
		goto bb
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto c
	}
bb:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[19])))
	if iA == 0 {
		goto bc
	}
	bS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	iC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[20])))
	iD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[21])))
	iE = m.Env.PyObject_SetAttr(m, iB, iC, iD)
	a = m.M
	if iE < 0 {
		goto c
	}
bc:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		goto c
	}
	iF = m.G1
	iG = m.Env.PyDict_GetItemString(m, bT, iF+5291)
	a = m.M
	if iG != 0 {
		goto bd
	}
	c3 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	iI = m.Env.PyDict_SetItemString(m, bT, c3+5291, iH)
	a = m.M
	if iI < 0 {
		goto c
	}
bd:
	iJ = Fn329(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn330(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn331(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn332(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn333(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	E = 1
	iO = Fn334(m)
	a = m.M
	if !(0 <= iO) {
		d = 1
		e = E
		goto a
	}
	bU = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[22])))
	ax = Fn335(m, iQ, bU, bU)
	a = m.M
	if ax == 0 {
		d = 5
		e = E
		goto a
	}
	c4 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	iS = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[22])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ax)
	a = m.M
	if 0 <= iT {
		goto be
	}
	t = 5
	u = ax
	v = bU
d:
	bp = 0
	i = t
	h = u
	j = v
	k = bp
	l = bp
	n = bp
	o = bp
b:
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		aU = i
		aV = j
		aW = k
		aX = n
		aY = o
		goto k
	}
	bq = i
	br = j
	bs = k
	bt = l
	bu = n
	bv = o
bf:
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hv
	if hv != 0 {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aU = bq
	aV = br
	aW = bs
	aX = bu
	aY = bv
k:
	if aX == 0 {
		as = aU
		at = aV
		au = aW
		av = aY
		goto l
	}
	bw = aU
	bx = aV
	by = aW
	bz = aX
	bA = aY
bg:
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	as = bw
	at = bx
	au = by
	av = bA
l:
	if av == 0 {
		B = as
		C = at
		D = au
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hy {
		B = as
		C = at
		D = au
		goto j
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hz
	if hz != 0 {
		B = as
		C = at
		D = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = as
	C = at
	D = au
j:
	if D == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		d = B
		e = E
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hC {
		d = B
		e = E
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hD
	if hD != 0 {
		d = B
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = E
	goto a
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	bn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[23])))
	ay = Fn335(m, iV, bn, bn)
	a = m.M
	if ay == 0 {
		d = 6
		e = E
		goto a
	}
	c7 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	iX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[23])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, ay)
	a = m.M
	if !(0 <= iY) {
		t = 6
		u = ay
		v = bn
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	q = Fn335(m, i4, c+48, 5)
	a = m.M
	if q == 0 {
		d = 7
		e = E
		goto a
	}
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
	db = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[27])))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	w = 7
	de = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	aA = Fn336(m, q, de)
	a = m.M
	if aA == 0 {
		t = w
		u = q
		v = bn
		goto d
	}
	df = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	i7 = m.Env.PyDict_SetItem(m, i6, de, aA)
	a = m.M
	if i7 < df {
		V = w
		W = q
		X = df
		Y = aA
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	aB = Fn336(m, q, dd)
	a = m.M
	if aB == 0 {
		T = w
		U = q
		goto h
	}
	di = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	ja = m.Env.PyDict_SetItem(m, i9, dd, aB)
	a = m.M
	if ja < di {
		V = w
		W = q
		X = di
		Y = aB
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	aC = Fn336(m, q, dc)
	a = m.M
	if aC == 0 {
		T = w
		U = q
		goto h
	}
	dl = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	jd = m.Env.PyDict_SetItem(m, jc, dc, aC)
	a = m.M
	if jd < dl {
		V = w
		W = q
		X = dl
		Y = aC
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	aD = Fn336(m, q, db)
	a = m.M
	if aD == 0 {
		T = w
		U = q
		goto h
	}
	do = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	jg = m.Env.PyDict_SetItem(m, jf, db, aD)
	a = m.M
	if jg < do {
		V = w
		W = q
		X = do
		Y = aD
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto A
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dq
	if dq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = Fn336(m, q, da)
	a = m.M
	if aE == 0 {
		T = w
		U = q
		goto h
	}
	dr = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	jj = m.Env.PyDict_SetItem(m, ji, da, aE)
	a = m.M
	if jj < dr {
		V = w
		W = q
		X = dr
		Y = aE
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[31])))
	aa = Fn335(m, jl, c+48, 1)
	a = m.M
	if aa != 0 {
		goto bh
	}
	d = 14
	e = 1
	goto a
D:
	i = hm
	h = hn
	j = ho
	k = hp
	l = hq
	n = 0
	o = hr
	goto b
g:
	hl = 0
	hm = V
	hn = W
	ho = X
	hp = hl
	hq = Y
	hr = hl
	goto D
h:
	t = T
	u = U
	v = 0
	goto d
bh:
	dx = 14
	jm = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[30])))
	aF = Fn336(m, aa, dy)
	a = m.M
	if aF == 0 {
		T = dx
		U = aa
		goto h
	}
	dz = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	jp = m.Env.PyDict_SetItem(m, jo, dy, aF)
	a = m.M
	if jp < dz {
		V = dx
		W = aa
		X = dz
		Y = aF
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[33])))
	ab = Fn335(m, jr, c+48, 1)
	a = m.M
	if ab == 0 {
		d = 15
		e = 1
		goto a
	}
	dF = 15
	js = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[32])))
	aG = Fn336(m, ab, dG)
	a = m.M
	if aG == 0 {
		T = dF
		U = ab
		goto h
	}
	dH = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	jv = m.Env.PyDict_SetItem(m, ju, dG, aG)
	a = m.M
	if jv < dH {
		V = dF
		W = ab
		X = dH
		Y = aG
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dM = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[35])))
	ac = Fn335(m, jx, c+48, 1)
	a = m.M
	if ac == 0 {
		d = 16
		e = 1
		goto a
	}
	dN = 16
	jy = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[34])))
	aH = Fn336(m, ac, dO)
	a = m.M
	if aH == 0 {
		T = dN
		U = ac
		goto h
	}
	dP = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	jB = m.Env.PyDict_SetItem(m, jA, dO, aH)
	a = m.M
	if jB < dP {
		V = dN
		W = ac
		X = dP
		Y = aH
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	dU = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[37])))
	ad = Fn335(m, jD, c+48, 1)
	a = m.M
	if ad == 0 {
		d = 17
		e = 1
		goto a
	}
	dV = 17
	jE = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[36])))
	aI = Fn336(m, ad, dW)
	a = m.M
	if aI == 0 {
		T = dV
		U = ad
		goto h
	}
	dX = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	jH = m.Env.PyDict_SetItem(m, jG, dW, aI)
	a = m.M
	if jH < dX {
		em = dV
		en = ad
		eo = aI
		ep = dX
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	F = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jP
	aJ = Fn337(m, c+48, 8)
	a = m.M
	if aJ != 0 {
		goto bi
	}
	d = 19
	e = 1
	goto a
N:
	d = 30
	e = 1
	goto a
O:
	i = 96
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
P:
	hk = 0
	bq = hg
	br = hk
	bs = hk
	bt = hh
	bu = hi
	bv = hj
	goto bf
bj:
	if f == r {
		goto Q
	}
	er = 0
	j8 = m.G1
	j9 = m.Env.PyDict_SetItemString(m, b, j8+76538, r)
	a = m.M
	if er <= j9 {
		goto Q
	}
	i = a3
	h = g
	j = er
	k = 0
	l = f
	n = b
	o = r
	goto b
K:
	eq = 0
	hm = em
	hn = en
	ho = eq
	hp = eq
	hq = eo
	hr = ep
	goto D
bi:
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aJ)
	a = m.M
	if !(d2 <= jS) {
		t = 19
		u = aJ
		v = d2
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto R
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[22])))
	G = Fn338(m, jU)
	a = m.M
	if G == 0 {
		goto N
	}
	jV = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[44])))
	jW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if d7 == 0 {
		goto bk
	}
	jX = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, G, d6)
	a = m.M
	aK = jX
bl:
	if aK != 0 {
		goto bm
	}
	bV = 0
	bw = 30
	bx = bV
	by = bV
	bz = G
	bA = bV
	goto bg
bk:
	jY = m.Env.PyObject_GetAttr(m, G, d6)
	a = m.M
	aK = jY
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	aL = Fn339(m, aK, c+52, -2147483647)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if aL == 0 {
		goto N
	}
	bo = 0
	ec = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[46])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aL)
	a = m.M
	if !(bo <= j3) {
		t = 30
		u = aL
		v = bo
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[25])))
	aM = Fn338(m, j5)
	a = m.M
	if aM == 0 {
		d = 33
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	ef = 33
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		t = ef
		u = aM
		v = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
bn:
	f = Fn340(m, r)
	a = m.M
	if f == 0 {
		bW = 0
		i = ef
		h = r
		j = bo
		k = bW
		l = bW
		n = bW
		o = r
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	g = Fn341(m, f)
	a = m.M
	if g == 0 {
		hg = 33
		hh = f
		hi = 0
		hj = r
		goto P
	}
	a3 = 33
	bX = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[38])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[47])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[48])))
	b = Fn342(m, g, f, el, el, j6, j7)
	a = m.M
	if b != 0 {
		goto bj
	}
	em = a3
	en = g
	eo = f
	ep = r
	goto K
Q:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto X
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bY = 0
	p = m.Env.PyList_New(m, bY)
	a = m.M
	if p == 0 {
		eu = 0
		i = a3
		h = g
		j = bY
		k = eu
		l = f
		n = b
		o = eu
		goto b
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[36])))
	ae = Fn338(m, kb)
	a = m.M
	if ae == 0 {
		i = 93
		h = g
		j = bY
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kd = m.G9
	ke = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[49])))
	if kc != kd {
		goto bo
	}
	kf = m.Env.PyDict_SetItem(m, b, ev, ae)
	a = m.M
	ew = kf
bp:
	ex = 0
	if ex <= ew {
		goto bq
	}
	i = 93
	h = g
	j = ex
	k = ae
	l = f
	n = b
	o = p
	goto b
bo:
	kg = m.Env.PyObject_SetItem(m, b, ev, ae)
	a = m.M
	ew = kg
	goto bp
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G9
	kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[50])))
	if kh != ki {
		goto br
	}
	kk = m.G11
	kl = m.Env.PyDict_SetItem(m, b, eA, kk)
	a = m.M
	eB = kl
bs:
	eC = 0
	if eC <= eB {
		goto bt
	}
	i = 94
	h = g
	j = eC
	k = 0
	l = f
	n = b
	o = p
	goto b
br:
	km = m.G11
	kn = m.Env.PyObject_SetItem(m, b, eA, km)
	a = m.M
	eB = kn
	goto bs
bt:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kp = m.G9
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[51])))
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[52])))
	if ko != kp {
		goto bu
	}
	kq = m.Env.PyDict_SetItem(m, b, eF, eE)
	a = m.M
	eG = kq
bv:
	bZ = 0
	if bZ <= eG {
		goto bw
	}
	i = 95
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
bu:
	kr = m.Env.PyObject_SetItem(m, b, eF, eE)
	a = m.M
	eG = kr
	goto bv
bw:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[32])))
	a4 = Fn338(m, kt)
	a = m.M
	if a4 == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	af = Fn339(m, a4, c+52, -2147483648)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto Z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if af == 0 {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G9
	kw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[53])))
	if ku != kv {
		goto bx
	}
	kx = m.Env.PyDict_SetItem(m, b, eJ, af)
	a = m.M
	eK = kx
by:
	eL = 0
	if eL <= eK {
		goto bz
	}
	i = 96
	h = g
	j = eL
	k = af
	l = f
	n = b
	o = p
	goto b
bx:
	ky = m.Env.PyObject_SetItem(m, b, eJ, af)
	a = m.M
	eK = ky
	goto by
bz:
	eM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[34])))
	ag = Fn338(m, kA)
	a = m.M
	if ag == 0 {
		eO = 0
		i = 97
		h = g
		j = eO
		k = eO
		l = f
		n = b
		o = p
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kC = m.G9
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[54])))
	if kB != kC {
		goto bA
	}
	kE = m.Env.PyDict_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kE
bB:
	eR = 0
	if eR <= eQ {
		goto bC
	}
	i = 97
	h = g
	j = eR
	k = ag
	l = f
	n = b
	o = p
	goto b
bA:
	kF = m.Env.PyObject_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kF
	goto bB
bC:
	eS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a5 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	z = Fn343(m, a5+633808, kG, kH, kI, kJ)
	a = m.M
	if z == 0 {
		eU = 0
		i = 99
		h = g
		j = eU
		k = eU
		l = f
		n = b
		o = p
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kL = m.Env.PyList_Append(m, p, z)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = m.G9
	kO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[57])))
	if kM != kN {
		goto bD
	}
	kP = m.Env.PyDict_SetItem(m, b, eV, z)
	a = m.M
	eW = kP
bE:
	eX = 0
	if eX <= eW {
		goto bF
	}
	i = 99
	h = g
	j = eX
	k = z
	l = f
	n = b
	o = p
	goto b
bD:
	kQ = m.Env.PyObject_SetItem(m, b, eV, z)
	a = m.M
	eW = kQ
	goto bE
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	a6 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[58])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[47])))
	kT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	kU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[59])))
	H = Fn343(m, a6+633824, kR, kS, kT, kU)
	a = m.M
	if H == 0 {
		e0 = 0
		i = 106
		h = g
		j = e0
		k = e0
		l = f
		n = b
		o = p
		goto b
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kX = m.G9
	kY = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[60])))
	if kW != kX {
		goto bG
	}
	kZ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kZ
bH:
	e3 = 0
	if e3 <= e2 {
		goto bI
	}
	i = 106
	h = g
	j = e3
	k = H
	l = f
	n = b
	o = p
	goto b
bG:
	k0 = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = k0
	goto bH
bI:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	a7 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[61])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	k3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[62])))
	I = Fn343(m, a7+633840, k1, k2, k3, k4)
	a = m.M
	if I == 0 {
		e6 = 0
		i = 124
		h = g
		j = e6
		k = e6
		l = f
		n = b
		o = p
		goto b
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = m.G9
	k8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[63])))
	if k6 != k7 {
		goto bJ
	}
	k9 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k9
bK:
	e9 = 0
	if e9 <= e8 {
		goto bL
	}
	i = 124
	h = g
	j = e9
	k = I
	l = f
	n = b
	o = p
	goto b
bJ:
	la = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = la
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	a8 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[64])))
	lc = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[47])))
	ld = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	le = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	J = Fn343(m, a8+633856, lb, lc, ld, le)
	a = m.M
	if J == 0 {
		fc = 0
		i = 137
		h = g
		j = fc
		k = fc
		l = f
		n = b
		o = p
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G9
	li = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[66])))
	if lg != lh {
		goto bM
	}
	lj = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = lj
bN:
	ff = 0
	if ff <= fe {
		goto bO
	}
	i = 137
	h = g
	j = ff
	k = J
	l = f
	n = b
	o = p
	goto b
bM:
	lk = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lk
	goto bN
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	a9 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	lm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	ln = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	lo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	K = Fn343(m, a9+633872, ll, lm, ln, lo)
	a = m.M
	if K == 0 {
		fi = 0
		i = 157
		h = g
		j = fi
		k = fi
		l = f
		n = b
		o = p
		goto b
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[69])))
	if lq != lr {
		goto bP
	}
	lt = m.Env.PyDict_SetItem(m, b, fj, K)
	a = m.M
	fk = lt
bQ:
	fl = 0
	if fl <= fk {
		goto bR
	}
	i = 157
	h = g
	j = fl
	k = K
	l = f
	n = b
	o = p
	goto b
bP:
	lu = m.Env.PyObject_SetItem(m, b, fj, K)
	a = m.M
	fk = lu
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	ba = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[47])))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[71])))
	L = Fn343(m, ba+633888, lv, lw, lx, ly)
	a = m.M
	if L == 0 {
		fo = 0
		i = 172
		h = g
		j = fo
		k = fo
		l = f
		n = b
		o = p
		goto b
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[72])))
	if lA != lB {
		goto bS
	}
	lD = m.Env.PyDict_SetItem(m, b, fp, L)
	a = m.M
	fq = lD
bT:
	fr = 0
	if fr <= fq {
		goto bU
	}
	i = 172
	h = g
	j = fr
	k = L
	l = f
	n = b
	o = p
	goto b
bS:
	lE = m.Env.PyObject_SetItem(m, b, fp, L)
	a = m.M
	fq = lE
	goto bT
bU:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bb = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[73])))
	lG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	lI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[74])))
	N = Fn343(m, bb+633904, lF, lG, lH, lI)
	a = m.M
	if N == 0 {
		fu = 0
		i = 193
		h = g
		j = fu
		k = fu
		l = f
		n = b
		o = p
		goto b
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lL = m.G9
	lM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[75])))
	if lK != lL {
		goto bV
	}
	lN = m.Env.PyDict_SetItem(m, b, fv, N)
	a = m.M
	fw = lN
bW:
	fx = 0
	if fx <= fw {
		goto bX
	}
	i = 193
	h = g
	j = fx
	k = N
	l = f
	n = b
	o = p
	goto b
bV:
	lO = m.Env.PyObject_SetItem(m, b, fv, N)
	a = m.M
	fw = lO
	goto bW
bX:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto ai
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bc = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[47])))
	lR = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	lS = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[77])))
	A = Fn343(m, bc+633920, lP, lQ, lR, lS)
	a = m.M
	if A == 0 {
		fA = 0
		i = 211
		h = g
		j = fA
		k = fA
		l = f
		n = b
		o = p
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	lU = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = b0
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fB + 1
bY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lW = m.G9
	lX = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[79])))
	if lV != lW {
		goto bZ
	}
	lY = m.Env.PyDict_SetItem(m, b, fC, A)
	a = m.M
	fD = lY
b0:
	fE = 0
	if fE <= fD {
		goto b1
	}
	i = 211
	h = g
	j = fE
	k = A
	l = f
	n = b
	o = p
	goto b
bZ:
	lZ = m.Env.PyObject_SetItem(m, b, fC, A)
	a = m.M
	fD = lZ
	goto b0
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fH = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[38])))
	x = Fn344(m, g, l2, f, b)
	a = m.M
	if x == 0 {
		i = a3
		h = g
		j = fH
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[26])))
	bd = Fn338(m, l5)
	a = m.M
	if bd == 0 {
		i = 32
		h = g
		j = fH
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aN = Fn339(m, bd, c+52, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	if aN == 0 {
		i = 32
		h = g
		j = 0
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	Fn345(m, p, x)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	fM = 0
	fN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[38])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, aN)
	a = m.M
	if l8 < fM {
		i = a3
		h = g
		j = aN
		k = x
		l = f
		n = b
		o = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fO {
		goto am
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fP
	if fP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fS {
		goto ao
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	if fT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	fU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	fY = 233
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[38])))
	be = Fn338(m, ma)
	a = m.M
	if be == 0 {
		d = fY
		e = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aO = Fn339(m, be, c+52, -2147483648)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	if aO == 0 {
		d = fY
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[39])))
	md = m.Env.PyDict_SetItem(m, mb, mc, aO)
	a = m.M
	if f1 <= md {
		goto b2
	}
	ap = 233
	aq = aO
	ar = f1
i:
	hg = ap
	hh = aq
	hi = ar
	hj = 0
	goto P
b2:
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[39])))
	O = Fn338(m, mf)
	a = m.M
	if O == 0 {
		d = 235
		e = 1
		goto a
	}
	mg = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[53])))
	mh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if f6 == 0 {
		goto b3
	}
	mi = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, O, f5, 0)
	a = m.M
	f7 = mi
b4:
	f8 = 0
	if f8 <= f7 {
		goto b5
	}
	ap = 235
	aq = O
	ar = f8
	goto i
b3:
	mj = m.Env.PyObject_SetAttr(m, O, f5, int32(0))
	a = m.M
	f7 = mj
	goto b4
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f9 {
		goto at
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ga
	if ga != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[39])))
	P = Fn338(m, ml)
	a = m.M
	if P == 0 {
		d = 236
		e = 1
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[80])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto b6
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, P, gb)
	a = m.M
	ah = mo
b7:
	if ah != 0 {
		goto b8
	}
	t = 236
	u = P
	v = 0
	goto d
b6:
	mp = m.Env.PyObject_GetAttr(m, P, gb)
	a = m.M
	ah = mp
	goto b7
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	mq = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b1
	mr = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[81])))
	if ai == b1 {
		gk = ah
		goto b9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gf {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf + 1
ca:
	aP = m.Env.PyObject_Vectorcall(m, ah, c+52, int32(-2147483648), ai)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	gi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	if aP != 0 {
		goto cb
	}
	gk = 0
b9:
	B = 236
	C = b1
	D = gk
	goto j
cb:
	gl = 0
	gm = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	mt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[40])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aP)
	a = m.M
	if !(gl <= mu) {
		ap = 236
		aq = aP
		ar = gl
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto ax
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp
	if gp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[39])))
	Q = Fn338(m, mw)
	a = m.M
	if Q == 0 {
		d = 237
		e = 1
		goto a
	}
	mx = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[80])))
	my = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gr == 0 {
		goto cc
	}
	mz = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, Q, gq)
	a = m.M
	aj = mz
cd:
	if aj != 0 {
		goto ce
	}
	t = 237
	u = Q
	v = 0
	goto d
cc:
	mA = m.Env.PyObject_GetAttr(m, Q, gq)
	a = m.M
	aj = mA
	goto cd
ce:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	gu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mB
	ak = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[83])))
	if ak == b2 {
		gA = aj
		goto cf
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv + 1
cg:
	aQ = m.Env.PyObject_Vectorcall(m, aj, c+52, int32(-2147483648), ak)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto az
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	if aQ != 0 {
		goto ch
	}
	gA = 0
cf:
	hc = 237
	hd = gA
	he = b2
ci:
	hf = 0
	aU = hc
	aV = hf
	aW = hf
	aX = hd
	aY = he
	goto k
ch:
	gB = 0
	gC = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[1])))
	mD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[41])))
	mE = m.Env.PyDict_SetItem(m, mC, mD, aQ)
	a = m.M
	if !(gB <= mE) {
		ap = 237
		aq = aQ
		ar = gB
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[39])))
	R = Fn338(m, mG)
	a = m.M
	if R == 0 {
		d = 238
		e = 1
		goto a
	}
	mH = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[80])))
	mI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gG == 0 {
		goto cj
	}
	mJ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, R, gF)
	a = m.M
	al = mJ
ck:
	if al != 0 {
		goto cl
	}
	t = 238
	u = R
	v = 0
	goto d
cj:
	mK = m.Env.PyObject_GetAttr(m, R, gF)
	a = m.M
	al = mK
	goto ck
cl:
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mL
	gJ = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mM
	am = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[84])))
	if am == b3 {
		gP = al
		goto cm
	}
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gK + 1
cn:
	aR = m.Env.PyObject_Vectorcall(m, al, c+52, int32(-2147483648), am)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aD
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	gN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if aR != 0 {
		goto co
	}
	gP = 0
cm:
	B = 238
	C = b3
	D = gP
	goto j
co:
	gQ = 0
	gR = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[42])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aR)
	a = m.M
	if !(gQ <= mP) {
		ap = 238
		aq = aR
		ar = gQ
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto aF
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gT
	if gT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[41])))
	S = Fn338(m, mR)
	a = m.M
	if S == 0 {
		d = 239
		e = 1
		goto a
	}
	mS = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[80])))
	mT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gV == 0 {
		goto cp
	}
	mU = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, S, gU)
	a = m.M
	an = mU
cq:
	if an != 0 {
		goto cr
	}
	t = 239
	u = S
	v = 0
	goto d
cp:
	mV = m.Env.PyObject_GetAttr(m, S, gU)
	a = m.M
	an = mV
	goto cq
cr:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto aG
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	mW = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	mX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[85])))
	if ao == b4 {
		g3 = an
		goto cs
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY + 1
ct:
	aS = m.Env.PyObject_Vectorcall(m, an, c+52, int32(-2147483648), ao)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gZ {
		goto aH
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g0
	if g0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aI
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if aS != 0 {
		goto cu
	}
	g3 = 0
cs:
	hc = 239
	hd = g3
	he = b4
	goto ci
cu:
	g4 = 0
	g5 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[1])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[86])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, aS)
	a = m.M
	if !(g4 <= m0) {
		ap = 239
		aq = aS
		ar = g4
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	g8 = 0
	g9 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	m2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, aT)
	a = m.M
	if !(g8 <= m3) {
		ap = 1
		aq = aT
		ar = g8
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ha {
		goto f
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hb
	if hb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
aO:
	nb = m.Env.PyErr_Occurred(m)
	a = m.M
	if nb != 0 {
		goto f
	}
	nc = m.G1
	nd = m.G3
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+5286)
	a = m.M
	goto f
aQ:
	hP = 0
	goto aR
}
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fz, b, fA, c, fB, b7, fC, fD, fE, bj, b8, fF, fG, b9, fH, fI int32
	var fJ, l, fK, aj, fL, fM, bk, fN, fO, fP, ca, z, fQ, fR, fS, fT int32
	var fU, bl, cb, cc, cd, fV, ak, ce, cf, fW, j, fX, cg, bm, fY, ch int32
	var fZ, f0, p, aR, D, f1, ci, f2, cj, f3, f4, bn, ck, f5, f6, f7 int32
	var f8, bo, cl, q, cm, cn, co, f9, ga, cp, cq, cr, aS, cs, gb, ct int32
	var cu, gc, bp, aT, aU, aV, cv, i, aW, al, E, gd, ge, cw, gf, bq int32
	var cx, br, cy, cz, bs, bt, cA, cB, gg, gh, gi, cC, cD, cE, cF, gj int32
	var bu, gk, am, cG, cH, gl, gm, gn, cI, k, gp, gq, cJ, gr, gs, gt int32
	var bv, cK, v, bw, cL, gu, gv, cM, gw, gx, gy, O, cN, gz, gA, gB int32
	var cO, cP, cQ, gC, gD, gE, gF, gG, gH, an, ao, cR, cS, bx, by, cT int32
	var cU, F, P, aX, aY, gI, gJ, gK, gL, cV, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, h, bz, c4, gM, gN, c5, c6, a0, c7, gO, c8, bA, c9 int32
	var da, ap, gP, gQ, gR, gS, bB, db, dc, gT, gU, gV, a1, dd, bC, de int32
	var bD, df, dg, aq, ar, dh, di, r, dj, dk, gW, bE, G, as, dl, gX int32
	var gY, dm, dn, do, dp, dq, at, au, a2, dr, ds, a3, dt, du, Y, dv int32
	var dw, gZ, g0, a4, dx, dy, av, Z, dz, dA, g1, g2, bF, dB, dC, H int32
	var dD, g3, bG, g4, g5, dE, dF, bH, dG, g6, g7, dH, g8, g9, ha, n int32
	var hb, aw, hc, hd, bI, he, hf, hg, dI, A, hh, hi, hj, hk, hl, bJ int32
	var dJ, dK, dL, hm, ax, dM, dN, hn, dO, bK, ho, dP, hp, hq, s, hr int32
	var dQ, hs, dR, bL, ht, hu, bM, dS, hv, bN, bO, bP, hw, hx, hy, dT int32
	var dU, o, dV, dW, dX, hz, hA, hB, hC, dY, dZ, d0, d1, d2, d3, hD int32
	var bQ, hE, ay, d4, d5, hF, hG, hH, d6, w, hI, hJ, d7, hK, hL, hM int32
	var hN, hO, bR, bS, d8, d9, ea, eb, az, aa, ec, ed, hP, hQ, hR, hS int32
	var hT, hU, ee, a5, ef, eg, eh, ei, ej, ek, hV, el, bT, hW, em, hX int32
	var hY, t, hZ, en, h0, eo, bU, h1, h2, bV, ep, h3, h4, h5, h6, eq int32
	var er, x, es, et, h7, h8, h9, ia, eu, ev, ew, ex, ey, ez, ib, eA int32
	var ic, id, B, ie, ig, eB, ih, ii, ij, eC, ik, il, bW, bX, eD, eE int32
	var eF, eG, bY, eH, eI, aA, im, in, io, ip, a6, eJ, eK, eL, eM, iq int32
	var a7, eN, ir, is, it, iu, eO, iv, eP, iw, ix, u, eQ, eR, eS, iy int32
	var iz, a8, eT, bZ, eU, eV, eW, eX, eY, eZ, e0, e1, e2, Q, R, S int32
	var e3, e4, e5, e6, iA, e7, e8, iB, iC, iD, b0, b1, e9, aB, aC, fa int32
	var b2, b3, a9, ba, bb, fb, b4, b5, fc, ab, ac, ad, ae, fd, fe, ff int32
	var fg, fh, fi, fj, I, J, K, L, C, N, y, fk, fl, fm, fn, bc int32
	var bd, be, bf, bg, fo, fp, aD, aE, aF, aG, af, ag, ah, ai, fq, fr int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, fs, ft, T, U, V, W, X int32
	var fu, fv, d, f, e, g, b6, iE, fw, aQ, bh, bi, fx, fy int32
	_, _, _, _, _, _, _ = gt, gS, gV, hM, ij, it, iD
	fz = m.G0
	b = fz - 144
	m.G0 = b
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fA != 0 {
		fx = b
		fy = 0
		goto aB
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fB = m.G5
	if l2 == fB {
		goto aC
	}
	b7 = 150
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = b7
		goto a
	}
	fC = m.G1
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+56311)
	a = m.M
	d = l0
	f = l1
	e = b
	g = b7
a:
	b6 = 0
	iE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if iE == b6 {
		aQ = d
		bh = e
		bi = b6
		goto s
	}
	fw = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, fw+62405, g, fw+1187)
	a = m.M
	aQ = d
	bh = e
	bi = b6
s:
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = -1
	Fn4481(m, aQ)
	a = m.M
	fx = bh
	fy = bi
aB:
	m.G0 = fx + 144
	return fy
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = m.G9
	fG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[88])))
	if b8 == fF {
		goto aD
	}
	fH = m.G32
	if b8 != fH {
		goto aE
	}
aD:
	fI = Fn4655(m, bj, b9)
	a = m.M
	l = fI
aF:
	if l != 0 {
		goto aG
	}
	d = l0
	f = l1
	e = b
	g = 152
	goto a
aE:
	fJ = m.Env.PyObject_GetItem(m, bj, b9)
	a = m.M
	l = fJ
	goto aF
aG:
	fK = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[89])))
	fL = m.G5
	if aj != fL {
		goto aH
	}
	fM = m.G5
	if l != fM {
		goto g
	}
	ak = 1
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ak == 0 {
		goto aI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fW)+52)) = 1
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto aJ
	}
	d = l0
	f = l1
	e = b
	g = 154
	goto a
i:
	if X == 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = T
	f = U
	e = V
	g = W
	goto a
t:
	fs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fs {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft
	if ft != 0 {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	T = aK
	U = aL
	V = aN
	W = aO
	X = aP
	goto i
j:
	if aH == 0 {
		T = l0
		U = l1
		V = b
		W = aI
		X = aJ
		goto i
	}
	aK = l0
	aL = l1
	aM = aH
	aN = b
	aO = aI
	aP = aJ
	goto t
k:
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aH = af
	aI = ag
	aJ = ai
	goto j
l:
	if aF == 0 {
		aH = aD
		aI = aE
		aJ = aG
		goto j
	}
	af = aD
	ag = aE
	ah = aF
	ai = aG
	goto k
H:
	fo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fo {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fp
	if fp != 0 {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aD = bc
	aE = be
	aF = bf
	aG = bg
	goto l
c:
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if y == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if J == 0 {
		aD = I
		aE = K
		aF = L
		aG = N
		goto l
	}
	bc = I
	bd = J
	be = K
	bf = L
	bg = N
	goto H
J:
	I = fe
	J = ff
	K = fg
	L = fh
	C = fi
	N = fj
	y = 0
	goto c
e:
	fd = 0
	fe = ab
	ff = fd
	fg = ac
	fh = fd
	fi = ad
	fj = ae
	goto J
v:
	fc = 0
	ab = fc
	ac = b4
	ad = b5
	ae = fc
	goto e
m:
	fb = 0
	I = a9
	J = fb
	K = D
	L = fb
	C = j
	N = ba
	y = bb
	goto c
w:
	a9 = 0
	ba = b2
	bb = b3
	goto m
f:
	fa = 0
	I = fa
	J = aB
	K = D
	L = fa
	C = j
	N = aC
	y = i
	goto c
x:
	e9 = 0
	I = e9
	J = e9
	K = D
	L = b0
	C = j
	N = b1
	y = i
	goto c
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	e6 = 0
	iA = Fn4656(m)
	a = m.M
	if iA != 0 {
		b0 = G
		b1 = e6
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e3
	e7 = m.G1
	if G != 0 {
		goto aK
	}
	e8 = 24961
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7 + e8
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, e7+48057, b+80)
	a = m.M
	b0 = G
	b1 = e6
	goto x
d:
	af = 0
	ag = Q
	ah = R
	ai = S
	goto k
b:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		aQ = l0
		bh = b
		bi = e0
		goto s
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	aQ = l0
	bh = b
	bi = e2
	goto s
M:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
N:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	hz = m.G12
	if o == hz {
		goto P
	}
	hA = m.G11
	if o == hA {
		goto P
	}
	hB = m.G5
	if o != hB {
		goto aN
	}
P:
	hC = m.G12
	d0 = base.B2i32(o == hC)
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if d0 == 0 {
		goto n
	}
	d3 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[91])))
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bQ, hE)
	a = m.M
	if ay == 0 {
		goto aP
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		w = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4 + 1
	w = ay
R:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+36))
	if hJ != 0 {
		goto aQ
	}
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7 + 63039
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, d7+55760, b+32)
	a = m.M
	aK = l0
	aL = l1
	aM = w
	aN = b
	aO = 158
	aP = 0
	goto t
aR:
	dT = 0
	dU = m.Env.PyObject_Call(m, s, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto N
	}
	ab = 0
	ac = 157
	ad = s
	ae = dT
	goto e
aS:
	hw = m.G1
	hx = m.G14
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.Env.PyErr_SetString(m, hy, hw+45831)
	a = m.M
	ab = 0
	ac = bL
	ad = s
	ae = bM
	goto e
y:
	ab = 0
	ac = bN
	ad = bO
	ae = bP
	goto e
aT:
	fV = m.Env.PyUnicode_Equal(m, l, aj)
	a = m.M
	ak = base.B2i32(fV != 0)
	goto h
g:
	ca = 152
	z = m.Env.PyObject_RichCompare(m, l, aj, int32(2))
	a = m.M
	if z == 0 {
		b4 = ca
		b5 = l
		goto v
	}
	fQ = m.G12
	if z == fQ {
		goto S
	}
	fR = m.G11
	if z == fR {
		goto S
	}
	fS = m.G5
	if z != fS {
		goto aU
	}
S:
	fT = m.G12
	bl = base.B2i32(z == fT)
aV:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cd = 0
	if cd <= bl {
		ak = bl
		goto h
	}
	bN = ca
	bO = l
	bP = cd
	goto y
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fN = m.G33
	if bk == fN {
		goto g
	}
	fO = m.G34
	if bk != fO {
		goto aW
	}
	if l != aj {
		goto g
	}
	ak = 1
	goto h
aW:
	fP = m.G20
	if bk != fP {
		goto g
	}
	if l != aj {
		goto aT
	}
	ak = 1
	goto h
aU:
	fU = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bl = fU
	goto aV
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g6 = m.G9
	g7 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[88])))
	if dG == g6 {
		goto aX
	}
	g8 = m.G32
	if dG != g8 {
		goto aY
	}
aX:
	g9 = Fn4655(m, bH, dH)
	a = m.M
	n = g9
aZ:
	if n != 0 {
		goto a0
	}
	d = l0
	f = l1
	e = b
	g = 156
	goto a
aJ:
	fX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[92])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if ch == 0 {
		goto a1
	}
	fZ = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bm, cg)
	a = m.M
	p = fZ
a2:
	aR = 0
	D = 154
	if p != 0 {
		goto a3
	}
	ab = aR
	ac = D
	ad = j
	ae = 0
	goto e
a1:
	f0 = m.Env.PyObject_GetAttr(m, bm, cg)
	a = m.M
	p = f0
	goto a2
a3:
	f1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[93])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(f2)+64))
	if cj == 0 {
		goto a4
	}
	f3 = m.G1
	f4 = m.Env.Py_EnterRecursiveCall(m, f3+12646)
	a = m.M
	if f4 == 0 {
		goto a5
	}
	a9 = aR
	ba = 0
	bb = p
	goto m
U:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f9 = m.G30
	if co == f9 {
		goto a6
	}
	ga = m.G31
	if co != ga {
		goto a7
	}
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp <= 1073741823 {
		goto a8
	}
	i = q
	aW = 0
	al = 0
z:
	E = aW
W:
	if al != 0 {
		goto a9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ge = m.G30
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gd != ge {
		goto ba
	}
	if cw <= E {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cx < 1073741824 {
		cz = cx
		bs = bq
		goto X
	}
	bt = bq
Y:
	h = bt
	bz = E + 1
bb:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gM = m.G31
	if c4 == gM {
		goto bc
	}
	gN = m.G30
	if c4 != gN {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 2 {
		ap = c5
		goto Z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		c8 = c6
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = gO
be:
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c9 <= 1073741823 {
		bD = bA
		df = a0
		dg = c9
		goto aa
	}
	aq = bA
	ar = a0
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		at = aq
		au = ar
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di == 0 {
		do = aq
		dp = h
		dq = ar
		goto ac
	}
	at = aq
	au = ar
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if a2 == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	if a3 == 0 {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dt {
		goto B
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = du
	if du != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv + 1
bf:
	dw = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a4 = m.Env.PyObject_VectorcallMethod(m, g0, b+112, int32(-2147483646), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	av = 0
	if a4 == av {
		b2 = av
		b3 = i
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz + 1
bg:
	dA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bF = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	if bF == 0 {
		aB = a4
		aC = av
		goto f
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto bh
	}
	I = bF
	J = a4
	K = D
	L = 0
	C = j
	N = av
	y = i
	goto c
a4:
	bo = 0
	cl = m.Env.PyObject_Call(m, p, ci, bo)
	a = m.M
	if cl == bo {
		b2 = bo
		b3 = p
		goto w
	}
	q = cl
	goto U
a5:
	bn = 0
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, p, ci, bn)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		q = ck
		goto U
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 != 0 {
		b2 = bn
		b3 = p
		goto w
	}
	f6 = m.G1
	f7 = m.G14
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.Env.PyErr_SetString(m, f8, f6+45831)
	a = m.M
	a9 = 0
	ba = bn
	bb = p
	goto m
af:
	if 1073741823 < bp {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	cv = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = aT
	aW = aU
	al = aV
	goto z
a7:
	aS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aS != 0 {
		goto bi
	}
	cs = 0
	fe = aR
	ff = q
	fg = D
	fh = cs
	fi = j
	fj = cs
	goto J
a8:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	cr = 0
	bp = cq
	aT = q
	aU = cr
	aV = cr
	goto af
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if ct == 0 {
		cu = 0
		I = aR
		J = q
		K = D
		L = cu
		C = j
		N = cu
		y = aS
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = gc
	aT = aS
	aU = -1
	aV = ct
	goto af
o:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	cF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[90])))
	bu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[91])))
	gk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bu, gk)
	a = m.M
	if am == 0 {
		goto bj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		k = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	k = am
ah:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+36))
	if gq != 0 {
		goto bk
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ + 63039
	gr = m.G16
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, cJ+55760, b+96)
	a = m.M
	Q = 155
	R = k
	S = 0
	goto d
a9:
	cA = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cA != 0 {
		h = cA
		bz = E
		goto bb
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto o
	}
	gg = m.G25
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn4504(m, cB, gh)
	a = m.M
	if gi != 0 {
		goto bl
	}
	cC = 0
	a9 = cC
	ba = cC
	bb = i
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
	bt = bs
	goto Y
ba:
	if cw <= E {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		bt = br
		goto Y
	}
	cz = cy
	bs = br
	goto X
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto ai
	}
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cH, gm)
	a = m.M
	if gn != 0 {
		goto bm
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
ai:
	cI = Fn4473(m, bu)
	a = m.M
	if cI != 0 {
		k = cI
		goto ah
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bk:
	bv = 0
	cK = 155
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bv {
		Q = cK
		R = k
		S = bv
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gu = m.G9
	gv = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[96])))
	if cL == gu {
		goto bn
	}
	gw = m.G32
	if cL != gw {
		goto bo
	}
bn:
	gx = Fn4655(m, bw, cM)
	a = m.M
	O = gx
bp:
	if O == 0 {
		af = v
		ag = cK
		ah = k
		ai = bv
		goto k
	}
	cN = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[96])))
	gB = m.Env.PyDict_SetItem(m, v, gA, O)
	a = m.M
	if cN <= gB {
		goto bq
	}
	bc = v
	bd = O
	be = 155
	bf = k
	bg = cN
	goto H
bo:
	gy = m.Env.PyObject_GetItem(m, bw, cM)
	a = m.M
	O = gy
	goto bp
bq:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cQ = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[97])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.Env.PyDict_SetItem(m, v, gD, gE)
	a = m.M
	if !(cQ <= gF) {
		af = v
		ag = 155
		ah = k
		ai = cQ
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gH = m.G21
	if gG == gH {
		goto br
	}
	F = 0
	P = k
	aX = -2147483645
	aY = b + 112 | 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	cV = 0
	aZ = Fn4463(m, P, aY, aX, cV)
	a = m.M
	if F == cV {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if aZ != 0 {
		goto bs
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
br:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR + 1
bt:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cS + 1
bu:
	bx = 4
	by = b + 112
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = ao
	P = an
	aX = bx
	aY = by
	goto C
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c2 {
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c3
	if c3 == 0 {
		eZ = aZ
		goto M
	}
	goto b
ac:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	at = do
	au = dq
	goto p
bd:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto bv
	}
	aB = h
	aC = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
	aq = bD
	ar = df
	goto ab
bw:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dd + 1
bx:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= de {
		aq = bC
		ar = a1
		goto ab
	}
	bD = bC
	df = a1
	dg = de
	goto aa
Z:
	if ap < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gP = m.G1
	gQ = m.G24
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+94881, b+48)
	a = m.M
	aB = h
	aC = 0
	goto f
bc:
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if da == 2 {
		goto bw
	}
	ap = da
	goto Z
by:
	bB = 0
	if ap < bB {
		aB = h
		aC = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	db = m.G1
	if ap == 1 {
		goto bz
	}
	dc = 24961
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db + dc
	gT = m.G24
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, db+48057, b+64)
	a = m.M
	aB = h
	aC = bB
	goto f
bz:
	dc = 95378
	goto bA
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	G = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if G == 0 {
		e3 = 0
		goto K
	}
	as = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		e3 = 1
		goto K
	}
	dl = 0
	gX = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gY = Fn4653(m, gX, 2)
	a = m.M
	if gY < dl {
		I = as
		J = dl
		K = D
		L = G
		C = j
		N = r
		y = i
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		at = as
		au = G
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		at = as
		au = G
		goto p
	}
	do = as
	dp = r
	dq = G
	goto ac
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if !(g3 <= bG) {
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG + 1
		g4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
		*(*int32)(unsafe.Add(a, uint32(g4+bG<<2))) = H
		E = bz
		goto W
	}
	g5 = m.Env.PyList_Append(m, j, H)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	if g5 == 0 {
		E = bz
		goto W
	}
	b0 = H
	b1 = av
	goto x
aY:
	ha = m.Env.PyObject_GetItem(m, bH, dH)
	a = m.M
	n = ha
	goto aZ
a0:
	hb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[99])))
	hc = m.G5
	if aw != hc {
		goto bB
	}
	hd = m.G5
	if n != hd {
		goto q
	}
	ax = 1
r:
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if ax == 0 {
		goto b
	}
	hn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[92])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dP == 0 {
		goto bC
	}
	hp = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, bK, dO)
	a = m.M
	s = hp
bD:
	if s != 0 {
		goto bE
	}
	d = l0
	f = l1
	e = b
	g = 157
	goto a
bF:
	hm = m.Env.PyUnicode_Equal(m, n, aw)
	a = m.M
	ax = base.B2i32(hm != 0)
	goto r
q:
	dI = 156
	A = m.Env.PyObject_RichCompare(m, n, aw, int32(2))
	a = m.M
	if A == 0 {
		b4 = dI
		b5 = n
		goto v
	}
	hh = m.G12
	if A == hh {
		goto ap
	}
	hi = m.G11
	if A == hi {
		goto ap
	}
	hj = m.G5
	if A != hj {
		goto bG
	}
ap:
	hk = m.G12
	bJ = base.B2i32(A == hk)
bH:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	dL = 0
	if dL <= bJ {
		ax = bJ
		goto r
	}
	bN = dI
	bO = n
	bP = dL
	goto y
bB:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	he = m.G33
	if bI == he {
		goto q
	}
	hf = m.G34
	if bI != hf {
		goto bI
	}
	if n != aw {
		goto q
	}
	ax = 1
	goto r
bI:
	hg = m.G20
	if bI != hg {
		goto q
	}
	if n != aw {
		goto bF
	}
	ax = 1
	goto r
bG:
	hl = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bJ = hl
	goto bH
bC:
	hq = m.Env.PyObject_GetAttr(m, bK, dO)
	a = m.M
	s = hq
	goto bD
bE:
	hr = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[100])))
	hs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dR == 0 {
		goto aR
	}
	bL = 157
	ht = m.G1
	hu = m.Env.Py_EnterRecursiveCall(m, ht+12646)
	a = m.M
	if hu != 0 {
		b4 = bL
		b5 = s
		goto v
	}
	bM = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, s, dQ, bM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto N
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto aS
	}
	bN = bL
	bO = s
	bP = bM
	goto y
aN:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto aO
	}
	Q = 157
	R = o
	S = dY
	goto d
n:
	hV = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[92])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if em == 0 {
		goto bJ
	}
	hX = m.T0[em].(func(*base.Module, int32, int32) int32)(m, bT, el)
	a = m.M
	t = hX
bK:
	if t != 0 {
		goto bL
	}
	d = l0
	f = l1
	e = b
	g = 159
	goto a
aP:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ar
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, d5, hG)
	a = m.M
	if hH != 0 {
		goto bM
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
ar:
	d6 = Fn4473(m, bQ)
	a = m.M
	if d6 != 0 {
		w = d6
		goto R
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aQ:
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G21
	if hN == hO {
		goto bN
	}
	az = w
	aa = 0
	ec = b + 112 | 4
	ed = -2147483644
bO:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hU
	ee = 0
	a5 = Fn4463(m, az, ec, ed, ee)
	a = m.M
	if aa == ee {
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto E
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
as:
	if a5 != 0 {
		goto bP
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
bN:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d9 + 1
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	az = bR
	aa = bS
	ec = b + 112
	ed = 5
	goto bO
bP:
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
bJ:
	hY = m.Env.PyObject_GetAttr(m, bT, el)
	a = m.M
	t = hY
	goto bK
bL:
	hZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[102])))
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+64))
	if eo == 0 {
		goto bS
	}
	bU = 159
	h1 = m.G1
	h2 = m.Env.Py_EnterRecursiveCall(m, h1+12646)
	a = m.M
	if h2 == 0 {
		goto bT
	}
	Q = bU
	R = t
	S = 0
	goto d
au:
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto av
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	h7 = m.G12
	if x == h7 {
		goto aw
	}
	h8 = m.G11
	if x == h8 {
		goto aw
	}
	h9 = m.G5
	if x != h9 {
		goto bU
	}
aw:
	ia = m.G12
	ew = base.B2i32(x == ia)
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if ew != 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	if ib != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = 1
	eA = 161
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[91])))
	B = Fn4462(m, id)
	a = m.M
	if B == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+36))
	if ig != 0 {
		goto bW
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB + 63039
	ih = m.G16
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, eB+55760, b)
	a = m.M
	eC = 0
	ab = eC
	ac = 161
	ad = B
	ae = eC
	goto e
bS:
	eq = 0
	er = m.Env.PyObject_Call(m, t, en, eq)
	a = m.M
	if er != 0 {
		x = er
		goto au
	}
	Q = 159
	R = t
	S = eq
	goto d
bT:
	bV = 0
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, t, en, bV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ep != 0 {
		x = ep
		goto au
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 != 0 {
		Q = bU
		R = t
		S = bV
		goto d
	}
	h4 = m.G1
	h5 = m.G14
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+45831)
	a = m.M
	Q = bU
	R = t
	S = bV
	goto d
bU:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eu <= ev {
		ew = ev
		goto bV
	}
	aK = l0
	aL = l1
	aM = x
	aN = b
	aO = 159
	aP = eu
	goto t
bW:
	ik = *(*int32)(unsafe.Add(a, uint32(B)+4))
	il = m.G21
	if ik == il {
		goto bX
	}
	bY = 0
	eH = b + 116
	eI = -2147483646
	aA = B
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ip
	a6 = Fn4463(m, aA, eH, eI, 0)
	a = m.M
	Fn4440(m, bY)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	if a6 == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eL {
		goto az
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM
	if eM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
az:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(iq)+32))
	if a7 != 0 {
		goto bZ
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eN + 39571
	ir = m.G16
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, eN+55760, b+16)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 162
	goto a
bX:
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eE + 1
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	bY = bX
	eH = b + 112
	eI = 3
	aA = bW
	goto bY
bZ:
	iu = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[104])))
	iv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eP == 0 {
		goto b2
	}
	iw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, a7, eO)
	a = m.M
	u = iw
b3:
	eQ = 162
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b4:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	a8 = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		goto F
	}
	bZ = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		eV = bZ
		goto b5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eU {
		goto F
	}
	eV = eU
b5:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if a8 == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eX {
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eY
	if eY != 0 {
		goto b
	}
	eZ = a8
	goto M
b2:
	ix = m.Env.PyObject_GetAttr(m, a7, eO)
	a = m.M
	u = ix
	goto b3
aK:
	e8 = 95378
	goto aL
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mF, b, gf, gg, eJ, eK, gh, eL, gi, eM, gj, mG, mH, gk, cb int32
	var gl, cc, mI, eN, mJ, cd, gm, eO, eP, gn, eQ, gp, ce, gq, a2, mK int32
	var gr, gs, mL, mM, mN, F, mO, gt, q, eR, gu, mP, mQ, eS, o, gv int32
	var gw, c, gx, gy, X, eT, gz, gA, gB, gC, gD, f, k, l, r, E int32
	var mR, Y, mS, gE, mT, a3, eU, gF, eV, gG, gH, gI, gJ, a4, gK, gL int32
	var eW, eX, eY, mU, mV, eZ, gM, mW, mX, mY, mZ, e0, gN, m0, m1, a5 int32
	var gO, cf, gP, cg, t, m2, e1, gQ, m3, e2, gR, m4, gS, e3, H, m5 int32
	var m6, m7, m8, m9, ch, gT, gU, na, a6, e4, gV, e5, gW, gX, gY, gZ int32
	var a7, g0, g1, e6, e7, e8, nb, nc, e9, g2, nd, ne, a8, g3, nf, ng int32
	var a9, g4, g5, g6, ci, w, g7, g8, g9, nh, ni, e, ha, hb, hc, hd int32
	var nj, nk, nl, nm, he, hf, hg, hh, hi, nn, no, d, hj, hk, hl, hm int32
	var hn, ho, hp, hq, np, nq, g, hr, hs, cj, ht, hu, hv, hw, hx, hy int32
	var nr, ns, h, hz, hA, ck, hB, hC, ba, p, hD, nt, hE, nu, nv, nw int32
	var nx, bb, fa, hF, hG, ny, hH, nz, nA, nB, nC, nD, hI, nE, hJ, nF int32
	var bc, hK, nG, hL, cl, cm, hM, hN, hO, cn, hP, hQ, hR, nH, nI, nJ int32
	var nK, nL, nM, nN, fb, x, co, hS, hT, cp, hU, nO, nP, cq, hV, hW int32
	var nQ, nR, Q, hX, hY, hZ, nS, fc, nT, bd, h0, h1, nU, nV, nW, h2 int32
	var I, nX, h3, nY, h4, nZ, n0, Z, be, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, n1, ih, ii, n2, n3, J, ij, ik, n4, cr, il, n5 int32
	var fd, n6, bf, im, in, n7, n8, n9, oa, R, ob, io, S, cs, ip, oc int32
	var fe, od, bg, iq, ir, oe, of, og, is, K, oh, oi, ff, fg, it, iu int32
	var iv, iw, bh, aF, ix, iy, fh, iz, iA, iB, iC, y, ct, iD, iE, cu int32
	var iF, oj, ok, iG, ol, cv, iH, om, on, fi, iI, iJ, iK, iL, iM, iN int32
	var iO, cw, z, aa, iP, iQ, cx, iR, oo, op, cy, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, L, oq, i0, or, i1, os, ot, ab, ou, ac, i2, i3, i4 int32
	var i5, ov, fj, i6, i7, i8, i9, ow, fk, cz, ox, A, cA, ja, oy, jb int32
	var oz, oA, jc, cB, jd, oB, oC, oD, T, je, jf, fl, fm, jg, jh, ji int32
	var jj, jk, fn, jl, jm, jn, cC, jo, jp, jq, jr, js, jt, fo, ju, jv int32
	var jw, cD, jx, jy, cE, fp, fq, fr, fs, ft, fu, cF, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, fv, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, jI, jJ, jK int32
	var fw, N, oE, jL, oF, fx, jM, jN, oG, oH, fy, oI, bv, ad, ae, af int32
	var fz, B, C, i, jO, oJ, n, jP, jQ, oK, oL, jR, jS, cQ, jT, oM int32
	var fA, cR, jU, oN, jV, fB, jW, jX, bw, oO, oP, oQ, oR, fC, jY, jZ int32
	var j0, oS, oT, oU, cS, j1, cT, j2, fD, j3, j4, fE, j5, j6, bx, by int32
	var bz, j7, j8, u, j9, ka, oV, oW, cU, bA, kb, oX, aG, oY, bB, oZ int32
	var o0, kc, kd, ke, kf, kg, kh, v, j, s, ki, kj, kk, kl, km, kn int32
	var aH, ko, kp, kq, kr, o1, ks, o2, fF, o3, o4, o5, kt, o6, aI, ku int32
	var kv, kw, kx, fG, o7, o8, ky, o9, pa, kz, kA, cV, kB, pb, kC, cW int32
	var kD, kE, bC, pc, pd, pe, pf, fH, kF, kG, kH, pg, ph, pi, cX, kI int32
	var cY, kJ, D, pj, fI, ag, bD, kK, pk, pl, kL, kM, O, P, kN, kO int32
	var kP, kQ, kR, pm, pn, cZ, kS, kT, kU, kV, kW, kX, kY, kZ, po, pp int32
	var pq, pr, c0, k0, k1, fJ, fK, fL, k2, ps, pt, fM, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, pu, lu, lv, pv, pw, px, U, V, W int32
	var fN, lw, lx, ly, fO, fP, fQ, lz, lA, py, pz, pA, pB, pC, lB, lC int32
	var lD, lE, fR, fS, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var lF, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, ah, dd, de, aJ, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, lG, lH, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, f3 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, lI, lJ, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, lK, lL, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, lM, lN, ee, ef, eg, eh, ei, ai, ej, ek, el, em, en int32
	var eo, ep, aj, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, l8 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, l9, ma, aw, ax, ay, G, az, aA, aB, aC int32
	var aD, aE, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, eB, mr, ms, eC, mt, mu, eD, mv, mw, mx, eE, pD, pE, pF int32
	var eF, my, mz, eG, mA, mB, eH, mC, mD, mE, b9, ca int32
	var pG, pH int64
	var a1 float64
	_, _, _, _, _, _, _, _, _, _ = mK, mN, nL, oR, oU, pf, pi, px, pC, pF
	eI = 0
	mF = m.G0
	b = mF - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	gf = m.G1
	pG = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pH
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == eI {
		goto ag
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eJ < 0 {
		goto v
	}
	if eJ == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 50280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 24961
	mK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bE
	}
	gr = a2 + 7248
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	if l2 < 2 {
		goto bG
	}
	gs = 3
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	mL = m.G10
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, a2+94797, b)
	a = m.M
i:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if eG == 0 {
		goto w
	}
	mA = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mA {
		goto w
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mB
	if mB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
w:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eH == 0 {
		goto x
	}
	mC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < mC {
		goto x
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = mD
	if mD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
x:
	mE = m.G1
	Fn6578(m, mE+50256, 579, mE+2443)
	a = m.M
	b9 = b
	ca = 0
j:
	m.G0 = b9 + 208
	return ca
v:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eF == 0 {
		goto i
	}
	my = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < my {
		goto i
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mz
	if mz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eE + 50280
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eE + 24961
	pD = m.G10
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, eE+94797, b+144)
	a = m.M
	goto v
f:
	mO = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eR = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[108])))
	gu = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < gu {
		eS = eR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = gu + 1
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[108])))
	eS = mQ
bI:
	o = 0
	gv = m.Env.PyObject_Size(m, gt)
	a = m.M
	if gv != -1 {
		goto bJ
	}
	gx = 581
	gy = 0
bK:
	X = 0
	ak = X
	al = X
	am = X
	an = b
	ao = X
	ap = gx
	aq = eS
	ar = o
	as = gy
	at = X
	au = X
	av = X
d:
	l8 = m.G1
	Fn6578(m, l8+50256, ap, l8+2443)
	a = m.M
	f4 = ak
	f5 = al
	f6 = am
	f7 = an
	f8 = ao
	f9 = aq
	ga = ar
	gb = as
	gc = at
	gd = au
	ge = av
bL:
	if f9 == 0 {
		aw = f4
		ax = f5
		ay = f6
		G = f7
		az = f8
		aA = ga
		aB = gb
		aC = gc
		aD = gd
		aE = ge
		goto y
	}
	eq = f4
	er = f5
	es = f6
	et = f7
	eu = f8
	ev = f9
	ew = ga
	ex = gb
	ey = gc
	ez = gd
	eA = ge
bM:
	l9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < l9 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ma
	if ma != 0 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	aw = eq
	ax = er
	ay = es
	G = et
	az = eu
	aA = ew
	aB = ex
	aC = ey
	aD = ez
	aE = eA
y:
	if aC == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	if aw == 0 {
		goto A
	}
	md = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < md {
		goto A
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = me
	if me != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mf {
		goto B
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mg
	if mg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if ay == 0 {
		goto C
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mh {
		goto C
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mi
	if mi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	if aE == 0 {
		goto D
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mj {
		goto D
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mk
	if mk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	ml = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ml {
		goto E
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mm
	if mm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if aD == 0 {
		goto F
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mn {
		goto F
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mo
	if mo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	if aB == 0 {
		goto G
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mp {
		goto G
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mq
	if mq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	eB = *(*int32)(unsafe.Add(a, uint32(G)+176))
	if eB == 0 {
		goto H
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mr {
		goto H
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = ms
	if ms != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
H:
	eC = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if eC == 0 {
		goto I
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mt {
		goto I
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mu
	if mu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(G)+184))
	if eD == 0 {
		b9 = G
		ca = aA
		goto j
	}
	mv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mv {
		b9 = G
		ca = aA
		goto j
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mw
	if mw != 0 {
		b9 = G
		ca = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	b9 = G
	ca = aA
	goto j
ag:
	switch l2 + -2 {
	case 0:
		eO = eI
		goto al
	case 1:
		goto bN
	default:
		goto bD
	}
ah:
	mG = m.G1
	mH = Fn6669(m, l3, l1+l2<<2, b+192, b+176, l2, eJ, mG+50280)
	a = m.M
	if mH < 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != 0 {
		cc = gk
		goto bO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gl {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gl + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	cc = cb
bO:
	if 1 < uint32(l2) {
		F = cc
		goto f
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if mI == 0 {
		mx = l2
		goto ak
	}
	eN = l2 + 1
	if eN == 2 {
		F = cc
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b+176+eN<<2)))
	if mJ == 0 {
		mx = eN
		goto ak
	}
	F = cc
	goto f
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	gj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < gj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = gj + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	goto ah
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < gi {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = gi + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	goto ai
bC:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < gh {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = gh + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eK
	goto aj
al:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < gn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = gn + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < gp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gp + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	if eO != 0 {
		F = eO
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	F = ce
	goto f
bN:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gm {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gm + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	eO = cd
	goto al
bE:
	gr = a2 + 7675
	goto bF
bG:
	gs = 2
	goto bH
bX:
	eT = 0
	gz = eT
	gA = eT
	gB = eS
	gC = eT
	gD = 1
bY:
	f = gB
	k = gz
	l = gA
	r = gC
	E = gD
b:
	mR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[108])))
	mS = m.G5
	if Y == mS {
		goto am
	}
	if Y == f {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mT = m.G34
	if gE != mT {
		goto bZ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a3 != eU {
		goto b0
	}
	a4 = int32(uint32(a3) >> 3)
b1:
	if a4 == 0 {
		goto J
	}
	if a4 == 1 {
		goto b2
	}
	gK = a4 << 2
	gL = 8
	eW = Y + gK + gL
	eX = a4
	eY = f + gK + gL
b3:
	mU = *(*int32)(unsafe.Add(a, uint32(eW)))
	mV = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = mU - mV
	if uint32(eX) < 2 {
		a5 = eZ
		goto an
	}
	gM = -4
	if eZ == 0 {
		eW = eW + gM
		eX = eX + -1
		eY = eY + gM
		goto b3
	}
	a5 = eZ
an:
	if a5 == 0 {
		goto J
	}
	if a3&2 != 0 {
		goto b4
	}
	gO = a5
b5:
	cf = gO
K:
	gP = base.B2i32(cf < 1)
b6:
	if gP == 0 {
		goto ao
	}
J:
	cg = 0
	t = m.Env.PyLong_FromSsize_t(m, gv)
	a = m.M
	if t == cg {
		jI = cg
		goto ap
	}
	m2 = m.G5
	if t == m2 {
		goto aq
	}
	e1 = 0
	if f == t {
		w = e1
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m3 = m.G33
	if gQ != m3 {
		goto b7
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(e2) {
		goto b8
	}
	gR = 1
	m4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_lt(a1, base.F64_convert_i32_s(m4*(gR-e2&3))) != 0 {
		w = gR
		goto a
	}
L:
	w = 0
a:
	g7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g7 {
		goto ar
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g8
	if g8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if w == 0 {
		goto ao
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = g9 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = F
	e = m.Env.PyObject_VectorcallMethod(m, ni, b+192, int32(-2147483645), int32(0))
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ha {
		goto as
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hb
	if hb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	if e != 0 {
		goto ca
	}
	jJ = 593
	jK = cg
cb:
	fw = 0
	ak = r
	al = l
	am = k
	an = b
	ao = fw
	ap = jJ
	aq = f
	ar = o
	as = jK
	at = c
	au = fw
	av = fw
	goto d
bJ:
	gw = 0
	c = m.Env.PyList_New(m, gw)
	a = m.M
	if c != 0 {
		goto bX
	}
	gx = 582
	gy = gw
	goto bK
at:
	ak = lT
	al = lX
	am = lU
	an = lV
	ao = lW
	ap = lY
	aq = lS
	ar = lZ
	as = l4
	at = l5
	au = l6
	av = l7
	goto d
k:
	if aj == 0 {
		goto M
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lO {
		goto M
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lP
	if lP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if ai == 0 {
		goto N
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lQ {
		goto N
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lR
	if lR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	lS = ee
	lT = ef
	lU = eg
	lV = eh
	lW = ep
	lX = ei
	lY = ej
	lZ = ek
	l4 = el
	l5 = em
	l6 = en
	l7 = eo
	goto at
au:
	lM = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lM {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = lN
	if lN != 0 {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ai = d4
	ej = d5
	ek = d6
	el = d7
	em = d8
	en = d9
	eo = ea
	ep = eb
	aj = ec
	goto k
l:
	if b8 == 0 {
		ee = bU
		ef = bV
		eg = bW
		eh = bX
		ei = bY
		ai = bZ
		ej = b0
		ek = b1
		el = b2
		em = b3
		en = b4
		eo = b5
		ep = b6
		aj = b7
		goto k
	}
	dZ = bU
	d0 = bV
	d1 = bW
	d2 = bX
	d3 = bY
	d4 = bZ
	d5 = b0
	d6 = b1
	d7 = b2
	d8 = b3
	d9 = b4
	ea = b5
	eb = b6
	ec = b7
	ed = b8
	goto au
av:
	lK = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lK {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lL
	if lL != 0 {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bU = dJ
	bV = dK
	bW = dL
	bX = dM
	bY = dN
	bZ = dO
	b0 = dP
	b1 = dQ
	b2 = dR
	b3 = dS
	b4 = dT
	b5 = dU
	b6 = dW
	b7 = dX
	b8 = dY
	goto l
m:
	if bQ == 0 {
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
		b6 = bR
		b7 = bS
		b8 = bT
		goto l
	}
	dJ = bE
	dK = bF
	dL = bG
	dM = bH
	dN = bI
	dO = bJ
	dP = bK
	dQ = bL
	dR = bM
	dS = bN
	dT = bO
	dU = bP
	dV = bQ
	dW = bR
	dX = bS
	dY = bT
	goto av
n:
	lI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lI {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lJ
	if lJ != 0 {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bE = aK
	bF = aL
	bG = aM
	bH = aN
	bI = aO
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	goto m
O:
	f3 = 0
	if dy == f3 {
		bE = dt
		bF = du
		bG = dv
		bH = dw
		bI = dx
		bJ = f3
		bK = dz
		bL = dA
		bM = dB
		bN = dC
		bO = dD
		bP = dE
		bQ = dF
		bR = dG
		bS = dH
		bT = dI
		goto m
	}
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = f3
	aR = dz
	aS = dA
	aT = dB
	aU = dC
	aV = dD
	aW = dE
	aX = dF
	aY = dG
	aZ = dH
	a0 = dI
	goto n
o:
	lG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lG {
		goto aw
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lH
	if lH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dk
	dA = dm
	dB = dn
	dC = do
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dl
	dI = dj
	goto O
ax:
	ah = 0
	if fU == ah {
		dt = f
		du = fT
		dv = fV
		dw = b
		dx = fW
		dy = fX
		dz = fY
		dA = o
		dB = fZ
		dC = c
		dD = f0
		dE = f1
		dF = ah
		dG = f2
		dH = ah
		dI = ah
		goto O
	}
	dd = f
	de = fT
	aJ = fU
	df = fV
	dg = b
	dh = fW
	di = fX
	dj = ah
	dk = fY
	dl = ah
	dm = o
	dn = fZ
	do = c
	dp = f0
	dq = f1
	dr = ah
	ds = f2
	goto o
p:
	lF = 0
	dd = c1
	de = c2
	aJ = c3
	df = c4
	dg = b
	dh = c5
	di = c6
	dj = lF
	dk = c7
	dl = lF
	dm = o
	dn = c8
	do = c
	dp = c9
	dq = da
	dr = db
	ds = dc
	goto o
P:
	c1 = f
	c2 = N
	c3 = n
	c4 = ae
	c5 = af
	c6 = c
	c7 = fR
	c8 = B
	c9 = C
	da = i
	db = fS
	dc = ad
	goto p
ay:
	aK = f
	aL = N
	aM = ae
	aN = b
	aO = af
	aP = c
	aQ = lC
	aR = lD
	aS = o
	aT = B
	aU = c
	aV = C
	aW = i
	aX = lB
	aY = ad
	aZ = lE
	a0 = bA
	goto n
Q:
	lz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lz {
		goto az
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lA
	if lA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	py = Fn6689(m)
	a = m.M
	if py != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO
	pz = m.G1
	pA = m.G24
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+48057, b+112)
	a = m.M
cc:
	lB = fP
	lC = 0
	lD = 629
	lE = 0
	goto ay
aA:
	c1 = f
	c2 = N
	c3 = lw
	c4 = j
	c5 = s
	c6 = c
	c7 = lx
	c8 = B
	c9 = C
	da = i
	db = ly
	dc = v
	goto p
c:
	fN = 0
	aK = f
	aL = N
	aM = j
	aN = b
	aO = s
	aP = c
	aQ = fN
	aR = U
	aS = o
	aT = B
	aU = c
	aV = C
	aW = V
	aX = fN
	aY = v
	aZ = W
	a0 = fN
	goto n
aB:
	ls = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ls {
		goto aC
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lt
	if lt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	pu = Fn6689(m)
	a = m.M
	if pu != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	lu = m.G1
	if ag != 0 {
		goto ce
	}
	lv = 24961
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lu + lv
	pv = m.G24
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, lu+48057, b+64)
	a = m.M
cd:
	fT = N
	fU = ag
	fV = j
	fW = s
	fX = c
	fY = 635
	fZ = B
	f0 = C
	f1 = i
	f2 = v
	goto ax
aD:
	lq = 0
	dt = lf
	du = lg
	dv = lh
	dw = b
	dx = li
	dy = lj
	dz = lk
	dA = o
	dB = ll
	dC = c
	dD = lm
	dE = ln
	dF = lo
	dG = lp
	dH = lq
	dI = lq
	goto O
aE:
	oE = m.G5
	jL = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < jL {
		goto cg
	}
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(oF))) = jL + 1
cg:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		jN = fx
		goto ch
	}
	jM = fx + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jM
	jN = jM
ch:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oH = m.G5
	if 1 <= oG {
		goto ci
	}
	fy = 0
	fM = jN
	k3 = fy
	k4 = k
	k5 = l
	k6 = fy
	k7 = fy
	k8 = oH
cj:
	if 1073741823 < fM {
		goto aF
	}
	k9 = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k9
	if k9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	la = m.G5
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < lb {
		ld = la
		goto ck
	}
	lc = m.G5
	*(*int32)(unsafe.Add(a, uint32(lc))) = lb + 1
	ld = lc
ck:
	f4 = N
	f5 = k5
	f6 = k4
	f7 = b
	f8 = k3
	f9 = f
	ga = ld
	gb = k6
	gc = c
	gd = k7
	ge = k8
	goto bL
ao:
	N = r
	goto aE
ap:
	jJ = 591
	jK = jI
	goto cb
q:
	c1 = cG
	c2 = e
	c3 = cH
	c4 = cI
	c5 = cJ
	c6 = cK
	c7 = cL
	c8 = cM
	c9 = cN
	da = cO
	db = 0
	dc = cP
	goto p
aG:
	cG = jz
	cH = jA
	cI = jB
	cJ = jC
	cK = 0
	cL = jD
	cM = jE
	cN = jF
	cO = jG
	cP = jH
	goto q
g:
	fv = 0
	ak = e
	al = d
	am = g
	an = b
	ao = fv
	ap = bt
	aq = h
	ar = o
	as = bu
	at = c
	au = fv
	av = fv
	goto d
h:
	aK = h
	aL = e
	aM = bi
	aN = b
	aO = d
	aP = bj
	aQ = bk
	aR = bl
	aS = o
	aT = bm
	aU = c
	aV = bn
	aW = bo
	aX = bp
	aY = bq
	aZ = br
	a0 = bs
	goto n
R:
	cF = 0
	bi = g
	bj = fp
	bk = fq
	bl = fr
	bm = cF
	bn = cF
	bo = cF
	bp = fs
	bq = cF
	br = ft
	bs = fu
	goto h
cl:
	cE = 0
	fp = jx
	fq = cE
	fr = jy
	fs = cE
	ft = cE
	fu = cE
	goto R
aH:
	goto cl
cm:
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	gz = g
	gA = d
	gB = h
	gC = e
	gD = 0
	goto bY
b2:
	m0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = m0 - m1
	goto an
aI:
	gN = 0
	if gN <= e0 {
		gP = e0
		goto b6
	}
	jI = gN
	goto ap
am:
	mY = m.Env.PyObject_RichCompare(m, Y, f, int32(1))
	a = m.M
	mZ = Fn6682(m, mY)
	a = m.M
	e0 = mZ
	goto aI
bZ:
	mW = m.G33
	if gE != mW {
		goto am
	}
	mX = Fn6729(m, Y, f)
	a = m.M
	e0 = mX
	goto aI
b0:
	gF = 3
	eV = a3 & gF
	gG = eU & gF
	if !(uint32(eV) <= uint32(gG)) {
		cf = -1
		goto K
	}
	if !(uint32(gG) <= uint32(eV)) {
		cf = 1
		goto K
	}
	gH = 3
	gI = int32(uint32(a3) >> (uint(gH) % 32))
	gJ = (gI - int32(uint32(eU)>>(uint(gH)%32))) * (1 - eV)
	if gJ != 0 {
		cf = gJ
		goto K
	}
	a4 = gI
	goto b1
b4:
	gO = 0 - a5
	goto b5
aJ:
	ci = 0
	fT = r
	fU = t
	fV = k
	fW = l
	fX = g6
	fY = 591
	fZ = ci
	f0 = ci
	f1 = ci
	f2 = ci
	goto ax
aK:
	w = int32(uint32(g5) >> 31)
	goto a
S:
	if a9 == 0 {
		w = e1
		goto a
	}
	if a6&2 != 0 {
		goto cn
	}
	g4 = a9
co:
	g5 = g4
	goto aK
cp:
	nf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = nf - ng
	goto S
r:
	g3 = 0
	if a8 < g3 {
		g6 = g3
		goto aJ
	}
	w = a8
	goto a
aq:
	nd = m.Env.PyObject_RichCompare(m, f, t, int32(0))
	a = m.M
	ne = Fn6682(m, nd)
	a = m.M
	a8 = ne
	goto r
b7:
	na = m.G34
	if gQ != na {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a6 != e4 {
		goto cq
	}
	a7 = int32(uint32(a6) >> 3)
cr:
	if a7 == 0 {
		w = e1
		goto a
	}
	if a7 == 1 {
		goto cp
	}
	g0 = a7 << 2
	g1 = 8
	e6 = a7
	e7 = f + g0 + g1
	e8 = t + g0 + g1
cs:
	nb = *(*int32)(unsafe.Add(a, uint32(e7)))
	nc = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = nb - nc
	if uint32(e6) < 2 {
		a9 = e9
		goto S
	}
	g2 = -4
	if e9 == 0 {
		e6 = e6 + -1
		e7 = e7 + g2
		e8 = e8 + g2
		goto cs
	}
	a9 = e9
	goto S
b8:
	if uint64(base.I64_reinterpret_f64(a1)<<1) < 18437736874454810624 {
		goto ct
	}
	if base.F64_lt(a1, float64(0)) == 0 {
		goto L
	}
	w = 1
	goto a
ct:
	gS = e2 & 3
	if base.F64_ge(a1, float64(0)) == 0 {
		goto cu
	}
	if 1 < uint32(gS) {
		goto L
	}
	if base.F64_lt(a1, float64(1.073741824e+09)) != 0 {
		w = 1
		goto a
	}
cv:
	e3 = 0
	H = m.Env.PyObject_RichCompare(m, f, t, e3)
	a = m.M
	if H == e3 {
		g6 = e3
		goto aJ
	}
	m5 = m.G12
	if H == m5 {
		goto aL
	}
	m6 = m.G11
	if H == m6 {
		goto aL
	}
	m7 = m.G5
	if H != m7 {
		goto cw
	}
aL:
	m8 = m.G12
	ch = base.B2i32(H == m8)
cx:
	gT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gT {
		a8 = ch
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gU
	if gU != 0 {
		a8 = ch
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a8 = ch
	goto r
cu:
	if gS == 0 {
		w = 1
		goto a
	}
	if base.F64_gt(a1, float64(-1.073741824e+09)) != 0 {
		goto L
	}
	goto cv
cw:
	m9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ch = m9
	goto cx
cq:
	gV = 3
	e5 = a6 & gV
	gW = e4 & gV
	if !(uint32(e5) <= uint32(gW)) {
		w = 1
		goto a
	}
	if !(uint32(gW) <= uint32(e5)) {
		w = 0
		goto a
	}
	gX = 3
	gY = int32(uint32(a6) >> (uint(gX) % 32))
	gZ = (gY - int32(uint32(e4)>>(uint(gX)%32))) * (1 - e5)
	if gZ != 0 {
		g5 = gZ
		goto aK
	}
	a7 = gY
	goto cr
cn:
	g4 = 0 - a9
	goto co
ca:
	if r == 0 {
		goto T
	}
	hc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hc {
		goto T
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hd
	if hd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	nj = m.G12
	if e == nj {
		goto aM
	}
	nk = m.G11
	if e == nk {
		goto aM
	}
	nl = m.G5
	if e != nl {
		goto cy
	}
aM:
	nm = m.G12
	hg = base.B2i32(e == nm)
cz:
	if hg == 0 {
		N = e
		goto aE
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hh + 1
cA:
	hi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	d = m.Env.PyObject_VectorcallMethod(m, no, b+192, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hj {
		goto aN
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hk
	if hk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	if d != 0 {
		goto cB
	}
	hl = 598
	hm = cg
	hn = 0
cC:
	ho = 0
	lS = f
	lT = e
	lU = k
	lV = b
	lW = ho
	lX = l
	lY = hl
	lZ = o
	l4 = hm
	l5 = c
	l6 = hn
	l7 = ho
	goto at
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hp + 1
cD:
	hq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	g = m.Env.PyObject_VectorcallMethod(m, nq, b+192, int32(-2147483646), int32(0))
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if g != 0 {
		goto cE
	}
	cj = 0
	jz = f
	jA = d
	jB = k
	jC = l
	jD = 598
	jE = cj
	jF = cj
	jG = cj
	jH = cj
	goto aG
cy:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if he <= hf {
		hg = hf
		goto cz
	}
	hl = 594
	hm = 0
	hn = he
	goto cC
cE:
	if l == 0 {
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto U
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto V
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
cF:
	hy = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	h = m.Env.PyObject_VectorcallMethod(m, ns, b+192, int32(-2147483646), int32(0))
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hz {
		goto aP
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hA
	if hA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	if h == 0 {
		ck = 0
		ak = e
		al = d
		am = g
		an = b
		ao = ck
		ap = 599
		aq = f
		ar = o
		as = ck
		at = c
		au = ck
		av = ck
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	ba = 0
	p = Fn6675(m, d, ba, ba)
	a = m.M
	if p == 0 {
		bt = 601
		bu = ba
		goto g
	}
	hD = 1
	nt = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[114])))
	if p == hE {
		cm = hD
		goto W
	}
	nu = m.G5
	if p == nu {
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nw = m.G20
	if nv != nw {
		goto cG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nx != 1 {
		goto aR
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fa = bb & 32
	hF = int32(uint32(bb)>>2) & 7
	if hF == 1 {
		goto cH
	}
	if hF != 2 {
		goto cI
	}
	if fa == 0 {
		goto cJ
	}
	if bb&64 != 0 {
		goto cK
	}
	hG = 28
cL:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(p+hG))))
	bc = ny
s:
	if bc == 36 {
		cm = hD
		goto W
	}
aR:
	cm = 0
W:
	hM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	if cm == 0 {
		goto cM
	}
	hO = 1
	if E&hO != 0 {
		f = h
		k = g
		l = d
		r = e
		E = hO
		goto b
	}
	cn = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cn != 0 {
		goto cN
	}
	bt = 607
	bu = ba
	goto g
cG:
	hK = 0
	nG = m.Env.PyObject_RichCompare(m, p, hE, int32(2))
	a = m.M
	hL = Fn6682(m, nG)
	a = m.M
	if hK <= hL {
		cm = hL
		goto W
	}
	cl = 0
	lf = h
	lg = e
	lh = g
	li = d
	lj = p
	lk = 601
	ll = cl
	lm = cl
	ln = hK
	lo = cl
	lp = cl
	goto aD
cI:
	if fa == 0 {
		goto cO
	}
	if bb&64 != 0 {
		goto cP
	}
	hI = 28
cQ:
	hJ = p + hI
cR:
	nF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	bc = nF
	goto s
cJ:
	nC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(nC))))
	bc = nD
	goto s
cH:
	if fa == 0 {
		goto cS
	}
	if bb&64 != 0 {
		goto cT
	}
	hH = 28
cU:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(p+hH))))
	bc = nz
	goto s
cK:
	hG = 20
	goto cL
cS:
	nA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	bc = nB
	goto s
cT:
	hH = 20
	goto cU
cO:
	nE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hJ = nE
	goto cR
cP:
	hI = 20
	goto cQ
t:
	goto cm
aT:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jv {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jw
	if jw != 0 {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	cD = x
	goto t
aU:
	fo = 0
	dJ = h
	dK = e
	dL = g
	dM = b
	dN = d
	dO = fo
	dP = jo
	dQ = o
	dR = jp
	dS = c
	dT = jq
	dU = jr
	dV = js
	dW = jt
	dX = fo
	dY = fo
	goto av
cM:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hV + 1
cV:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hW
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, nR, b+192, int32(-2147483647), hW)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		goto aV
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	if hY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	if Q != 0 {
		goto cW
	}
	bt = 608
	bu = ba
	goto g
cN:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+56))
	if hQ == 0 {
		goto cX
	}
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	if hR != 0 {
		goto cY
	}
cX:
	nH = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nH
	nI = m.G1
	nJ = m.G10
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+58379, b+128)
	a = m.M
cZ:
	jx = cn
	jy = 607
	goto aH
c0:
	x = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if x != 0 {
		goto c1
	}
	co = 0
	cG = h
	cH = fb
	cI = g
	cJ = d
	cK = cn
	cL = 607
	cM = co
	cN = co
	cO = co
	cP = co
	goto q
cY:
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[116])))
	fb = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, d, nN)
	a = m.M
	if fb != 0 {
		goto c0
	}
	goto cZ
c1:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	hS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hS + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = g
	hT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= cp {
		goto aW
	}
	if cp <= hT>>1 {
		goto aW
	}
	hU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hU + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nO+cp<<2))) = x
	goto aT
aW:
	nP = m.Env.PyList_Append(m, c, x)
	a = m.M
	if nP != -1 {
		goto aT
	}
	cq = 0
	jo = 607
	jp = cq
	jq = cq
	jr = cq
	js = x
	jt = cq
	goto aU
cW:
	hZ = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[117])))
	fc = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[118])))
	nT = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, nS, fc, nT)
	a = m.M
	if bd == 0 {
		goto c4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		I = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h0 + 1
	I = bd
aX:
	nX = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[119])))
	nY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if h4 == 0 {
		goto c5
	}
	nZ = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, I, h3)
	a = m.M
	Z = nZ
c6:
	if Z != 0 {
		goto c7
	}
	be = 0
	c1 = h
	c2 = e
	c3 = I
	c4 = g
	c5 = d
	c6 = be
	c7 = 608
	c8 = be
	c9 = be
	da = be
	db = Q
	dc = be
	goto p
aY:
	cC = 0
	jo = 608
	jp = cC
	jq = cC
	jr = cC
	js = Q
	jt = cC
	goto aU
c4:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto c8
	}
	nU = m.G15
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, h1, nV)
	a = m.M
	if nW == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	h2 = Fn6571(m, fc)
	a = m.M
	if h2 == 0 {
		goto aY
	}
	I = h2
	goto aX
c5:
	n0 = m.Env.PyObject_GetAttr(m, I, h3)
	a = m.M
	Z = n0
	goto c6
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		goto aZ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	h7 = 0
	h8 = m.Env.PySequence_Contains(m, Z, Q)
	a = m.M
	if !(h7 <= h8) {
		h9 = 0
		fp = Z
		fq = h9
		fr = 608
		fs = Q
		ft = h7
		fu = h9
		goto R
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto a0
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	ic = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	if h8 != 1 {
		goto c9
	}
	if E&1 == 0 {
		goto da
	}
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ig < 1073741824 {
		fm = ig
		goto X
	}
	jh = ie
db:
	ji = g
	jj = jh
	jk = 0
dc:
	fn = 0
	eq = e
	er = d
	es = ji
	et = b
	eu = fn
	ev = h
	ew = jj
	ex = fn
	ey = c
	ez = fn
	eA = jk
	goto bM
a2:
	jl = 0
	jm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jm {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jn
	if jn != 0 {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	cD = A
	goto t
X:
	jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(jg))) = fm + 1
	jh = jg
	goto db
a3:
	ji = fl
	jj = fl
	jk = 0
	goto dc
Y:
	oq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[120])))
	or = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if i1 == 0 {
		goto dd
	}
	os = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, L, i0)
	a = m.M
	ab = os
de:
	ou = m.G5
	if ab != 0 {
		goto df
	}
	ac = 0
	bi = ou
	bj = J
	bk = ac
	bl = 613
	bm = ac
	bn = ac
	bo = ac
	bp = L
	bq = ac
	br = ac
	bs = ac
	goto h
Z:
	jx = cs
	jy = 619
	goto aH
a4:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iY {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iZ
	if iZ != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	cD = y
	goto t
a5:
	iU = 0
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	cD = z
	goto t
dg:
	iS = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741824 <= iT {
		fl = iS
		goto a3
	}
	fm = iT
	goto X
dh:
	z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if z != 0 {
		goto di
	}
	aa = 0
	dd = h
	de = e
	aJ = fi
	df = g
	dg = b
	dh = d
	di = aa
	dj = cv
	dk = 621
	dl = aa
	dm = o
	dn = aa
	do = c
	dp = aa
	dq = aa
	dr = aa
	ds = aa
	goto o
a6:
	cw = 0
	dZ = h
	d0 = e
	d1 = g
	d2 = b
	d3 = d
	d4 = iL
	d5 = iM
	d6 = o
	d7 = cw
	d8 = c
	d9 = cw
	ea = cw
	eb = cw
	ec = iN
	ed = iO
	goto au
c9:
	ol = m.G5
	if g == ol {
		goto dg
	}
	cv = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dj
	}
	bt = 621
	bu = 0
	goto g
da:
	n1 = m.G5
	if g != n1 {
		goto dk
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
dl:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ii
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	J = m.Env.PyObject_VectorcallMethod(m, n3, b+192, int32(-2147483647), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto a7
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	n4 = m.G5
	if J != 0 {
		goto dm
	}
	cr = 0
	ak = e
	al = d
	am = n4
	an = b
	ao = cr
	ap = 613
	aq = h
	ar = o
	as = cr
	at = c
	au = cr
	av = cr
	goto d
dk:
	cs = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cs != 0 {
		goto dn
	}
	bt = 619
	bu = 0
	goto g
dm:
	il = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[117])))
	fd = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[118])))
	n6 = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, n5, fd, n6)
	a = m.M
	if bf == 0 {
		goto do
	}
	im = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < im {
		L = bf
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = im + 1
	L = bf
	goto Y
do:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto a8
	}
	n7 = m.G15
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.G5
	oa = m.Env.PyErr_GivenExceptionMatches(m, in, n8)
	a = m.M
	if oa != 0 {
		goto dp
	}
	R = 0
	bi = n9
	bj = J
	bk = R
	bl = 613
	bm = R
	bn = R
	bo = R
	bp = R
	bq = R
	br = R
	bs = R
	goto h
a8:
	ob = m.G5
	io = Fn6571(m, fd)
	a = m.M
	if io != 0 {
		L = io
		goto Y
	}
	S = 0
	bi = ob
	bj = J
	bk = S
	bl = 613
	bm = S
	bn = S
	bo = S
	bp = S
	bq = S
	br = S
	bs = S
	goto h
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dn:
	ip = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[117])))
	fe = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[121])))
	od = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oc, fe, od)
	a = m.M
	if bg == 0 {
		goto dq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		K = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iq + 1
	K = bg
a9:
	oh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oi = m.G21
	if oh == oi {
		goto dr
	}
	bh = K
	aF = 0
	ix = -2147483647
	iy = b + 196
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	fh = Fn6570(m, bh, iy, ix)
	a = m.M
	if aF == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	iB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	if fh == 0 {
		goto Z
	}
	y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if y != 0 {
		goto dt
	}
	ct = 0
	cG = h
	cH = fh
	cI = g
	cJ = d
	cK = cs
	cL = 619
	cM = ct
	cN = ct
	cO = ct
	cP = ct
	goto q
dq:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto du
	}
	oe = m.G15
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, ir, of)
	a = m.M
	if og == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	is = Fn6571(m, fe)
	a = m.M
	if is == 0 {
		goto Z
	}
	K = is
	goto a9
dr:
	ff = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	it = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < it {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = it + 1
dv:
	iu = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < iu {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = iu + 1
dw:
	iv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iv {
		goto bb
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iw
	if iw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	bh = ff
	aF = fg
	ix = 2
	iy = b + 192
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cs
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = fh
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	iE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iE <= cu {
		goto bc
	}
	if cu <= iE>>1 {
		goto bc
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = iF + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oj+cu<<2))) = y
	goto a4
bc:
	ok = m.Env.PyList_Append(m, c, y)
	a = m.M
	if ok != -1 {
		goto a4
	}
	iG = 0
	iL = iG
	iM = 619
	iN = iG
	iO = y
	goto a6
dj:
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = iH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	fi = m.Env.PyObject_VectorcallMethod(m, on, b+192, int32(-2147483646), int32(0))
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bd
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	if fi != 0 {
		goto dh
	}
	iK = 0
	iL = iK
	iM = 621
	iN = iK
	iO = cv
	goto a6
di:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cv
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iP {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iP + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iQ <= cx {
		goto be
	}
	if cx <= iQ>>1 {
		goto be
	}
	iR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oo+cx<<2))) = z
	goto a5
be:
	op = m.Env.PyList_Append(m, c, z)
	a = m.M
	if op != -1 {
		goto a5
	}
	cy = 0
	fp = z
	fq = cy
	fr = 621
	fs = cy
	ft = cy
	fu = cy
	goto R
dd:
	ot = m.Env.PyObject_GetAttr(m, L, i0)
	a = m.M
	ab = ot
	goto de
df:
	i2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i2 {
		goto bf
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i3
	if i3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bf:
	i4 = 0
	i5 = m.Env.PySequence_Contains(m, ab, J)
	a = m.M
	ov = m.G5
	if !(i4 <= i5) {
		fj = 0
		cG = h
		cH = ab
		cI = ov
		cJ = d
		cK = J
		cL = 613
		cM = fj
		cN = fj
		cO = i4
		cP = fj
		goto q
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i6 {
		goto bg
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i7
	if i7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i8 {
		goto bh
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i9
	if i9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bh:
	if i5 != 1 {
		goto dC
	}
	ow = m.G5
	fk = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if fk != 0 {
		goto dD
	}
	cz = 0
	ak = e
	al = d
	am = ow
	an = b
	ao = cz
	ap = 614
	aq = h
	ar = o
	as = cz
	at = c
	au = cz
	av = cz
	goto d
dC:
	je = m.G5
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf < 1073741824 {
		fm = jf
		goto X
	}
	fl = je
	goto a3
dD:
	ox = m.G5
	A = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if A == 0 {
		cA = 0
		jz = h
		jA = fk
		jB = ox
		jC = d
		jD = 614
		jE = cA
		jF = cA
		jG = cA
		jH = cA
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fk
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d
	oy = m.G12
	jb = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < jb {
		goto dF
	}
	oz = m.G12
	*(*int32)(unsafe.Add(a, uint32(oz))) = jb + 1
dF:
	oA = m.G12
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = oA
	jc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jc <= cB {
		goto bi
	}
	if cB <= jc>>1 {
		goto bi
	}
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jd + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oB+cB<<2))) = A
	goto a2
bi:
	oC = m.Env.PyList_Append(m, c, A)
	a = m.M
	oD = m.G5
	if oC != -1 {
		goto a2
	}
	T = 0
	bi = oD
	bj = A
	bk = T
	bl = 614
	bm = T
	bn = T
	bo = T
	bp = T
	bq = T
	br = T
	bs = T
	goto h
bj:
	lf = f
	lg = N
	lh = j
	li = s
	lj = c
	lk = le
	ll = P
	lm = O
	ln = i
	lo = 0
	lp = v
	goto aD
ci:
	oI = m.G5
	bv = 0
	ad = bv
	ae = k
	af = l
	fz = bv
	B = bv
	C = bv
	i = oI
	jO = bv
dH:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(oJ+fz)))
	jP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jP + 1
dI:
	jQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oK = m.G31
	if jQ == oK {
		goto dJ
	}
	oL = m.G30
	if jQ != oL {
		goto dK
	}
	jR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jR != 3 {
		bw = jR
		goto bk
	}
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jT {
		fA = jS
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jT + 1
	oM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = oM
dL:
	cR = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jU {
		jV = fA
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = jU + 1
	oN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jV = oN
dM:
	fB = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if jW <= 1073741823 {
		j4 = cQ
		fE = fB
		j5 = cR
		j6 = jW
		goto bl
	}
	bx = cQ
	by = fB
	bz = cR
bm:
	j7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j7 {
		v = bx
		j = by
		s = bz
		goto u
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = j8
	if j8 == 0 {
		ke = n
		kf = bx
		kg = by
		kh = bz
		goto bn
	}
	v = bx
	j = by
	s = bz
u:
	if ad == 0 {
		goto ab
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ki {
		goto ab
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kj
	if kj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	if af == 0 {
		goto ac
	}
	kk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kk {
		goto ac
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kl
	if kl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if ae == 0 {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	aH = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if aH != 0 {
		goto dN
	}
	U = 630
	V = i
	W = 0
	goto c
dO:
	pt = *(*int32)(unsafe.Add(a, uint32(c)))
	fM = pt
	k3 = v
	k4 = j
	k5 = s
	k6 = fJ
	k7 = fK
	k8 = fL
	goto cj
bn:
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
	v = kf
	j = kg
	s = kh
	goto u
dP:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j9 {
		goto bo
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ka
	if ka != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bo:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	bA = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bA != 0 {
		goto dQ
	}
	kb = 0
	fO = oV + 24961
	fP = kb
	fQ = kb
	goto Q
bp:
	fR = 629
	fS = 0
	goto P
dK:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dP
	}
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(fE))) = j6 + 1
	bx = j4
	by = fE
	bz = j5
	goto bm
dR:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < j1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = j1 + 1
dS:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = j2 + 1
dT:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741824 <= j3 {
		bx = cS
		by = fD
		bz = cT
		goto bm
	}
	j4 = cS
	fE = fD
	j5 = cT
	j6 = j3
	goto bl
bk:
	if bw < 4 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	oO = m.G1
	oP = m.G24
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+94881, b+80)
	a = m.M
	goto bp
dJ:
	jX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jX == 3 {
		goto dR
	}
	bw = jX
	goto bk
dU:
	fC = 0
	jY = 629
	if bw < fC {
		fR = jY
		fS = fC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	jZ = m.G1
	if bw == 1 {
		goto dV
	}
	j0 = 24961
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jZ + j0
	oS = m.G24
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, jZ+48057, b+96)
	a = m.M
	fR = jY
	fS = fC
	goto P
dV:
	j0 = 95378
	goto dW
dQ:
	oX = m.G1
	aG = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aG == 0 {
		fO = oX + 95378
		fP = 0
		fQ = 1
		goto Q
	}
	oY = m.G1
	bB = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bB == 0 {
		fO = oY + 24961
		fP = aG
		fQ = 2
		goto Q
	}
	oZ = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	o0 = Fn6684(m, oZ, 3)
	a = m.M
	if !(0 <= o0) {
		lB = aG
		lC = u
		lD = 629
		lE = bB
		goto ay
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kc {
		v = bA
		j = bB
		s = aG
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kd
	if kd != 0 {
		v = bA
		j = bB
		s = aG
		goto u
	}
	ke = u
	kf = bA
	kg = bB
	kh = aG
	goto bn
dN:
	ko = 0
	kp = Fn6730(m, v, aH)
	a = m.M
	if !(ko <= kp) {
		lw = aH
		lx = 630
		ly = ko
		goto aA
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	o1 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[123])))
	if kp == 0 {
		goto dX
	}
	if ks == 0 {
		goto br
	}
	o2 = m.G5
	if i != o2 {
		goto br
	}
	fF = 0
	o3 = m.G51
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	Fn6609(m, o4, fF, fF)
	a = m.M
	o5 = m.G5
	U = 631
	V = o5
	W = fF
	goto c
bs:
	k2 = jO + 1
	ps = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k2 < ps {
		ad = v
		ae = j
		af = s
		fz = fz + 4
		B = fJ
		C = fK
		i = fL
		jO = k2
		goto dH
	}
	goto dO
dX:
	if ks == 0 {
		goto bt
	}
	aI = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if aI != 0 {
		goto dY
	}
	U = 634
	V = i
	W = 0
	goto c
br:
	kt = 0
	o6 = m.Env.PyObject_SetItem(m, i, s, j)
	a = m.M
	if kt <= o6 {
		fJ = B
		fK = C
		fL = i
		goto bs
	}
	U = 632
	V = i
	W = kt
	goto c
bt:
	ky = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o9 = m.G31
	if ky == o9 {
		goto dZ
	}
	pa = m.G30
	if ky != pa {
		goto d0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kz != 2 {
		bC = kz
		goto bu
	}
	kA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kB {
		kC = kA
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kB + 1
	pb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kC = pb
d1:
	cW = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kD {
		O = cV
		P = cW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kD + 1
	O = cV
	P = cW
e:
	if C == 0 {
		goto ae
	}
	kN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kN {
		goto ae
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kO
	if kO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if B == 0 {
		goto af
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto af
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	kR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kR + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	cZ = m.Env.PyObject_VectorcallMethod(m, pn, b+192, int32(-2147483644), int32(0))
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto bv
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bv:
	if cZ != 0 {
		goto d3
	}
	le = 636
	goto bj
dY:
	ku = 0
	kv = Fn6730(m, v, aI)
	a = m.M
	if !(ku <= kv) {
		lw = aI
		lx = 634
		ly = ku
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kw {
		goto bw
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kx
	if kx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bw:
	if kv != 0 {
		goto bt
	}
	fG = 0
	o7 = m.G51
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	Fn6609(m, o8, fG, fG)
	a = m.M
	U = 634
	V = i
	W = fG
	goto c
d4:
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	ag = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto d5
	}
	lr = 0
	goto aB
bx:
	U = 635
	V = i
	W = 0
	goto c
d0:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto d4
	}
	goto bx
d6:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kI + 1
d7:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kJ {
		O = cX
		P = cY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kJ + 1
	O = cX
	P = cY
	goto e
bu:
	if bC < 3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pc = m.G1
	pd = m.G24
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+94881, b+32)
	a = m.M
	goto bx
dZ:
	kE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kE == 2 {
		goto d6
	}
	bC = kE
	goto bu
d8:
	fH = 0
	kF = 635
	if bC < fH {
		U = kF
		V = i
		W = fH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	kG = m.G1
	if bC == 1 {
		goto d9
	}
	kH = 24961
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG + kH
	pg = m.G24
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, kG+48057, b+48)
	a = m.M
	U = kF
	V = i
	W = fH
	goto c
d9:
	kH = 95378
	goto ea
d5:
	bD = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bD == 0 {
		lr = 1
		goto aB
	}
	kK = 0
	pk = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pl = Fn6684(m, pk, 2)
	a = m.M
	if !(kK <= pl) {
		dd = f
		de = N
		aJ = ag
		df = j
		dg = b
		dh = s
		di = c
		dj = kK
		dk = 635
		dl = bD
		dm = o
		dn = B
		do = c
		dp = C
		dq = i
		dr = D
		ds = v
		goto o
	}
	kL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kL {
		O = ag
		P = bD
		goto e
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kM
	if kM != 0 {
		O = ag
		P = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = ag
	P = bD
	goto e
d3:
	kU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+52))
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+56))
	if kY == 0 {
		goto bz
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if kZ == 0 {
		goto bz
	}
	po = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, q, s)
	a = m.M
	c0 = po
bA:
	if c0 != 0 {
		goto eb
	}
	le = 637
	goto bj
bz:
	if kX == 0 {
		goto ec
	}
	pp = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if pp != 0 {
		pq = Fn6685(m, q, s)
		a = m.M
		c0 = pq
		goto bA
	}
ec:
	pr = Fn6686(m, q, s)
	a = m.M
	c0 = pr
	goto bA
eb:
	k0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k0 {
		goto bB
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k1
	if k1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	fJ = P
	fK = O
	fL = c0
	goto bs
ce:
	lv = 95378
	goto cf
}
func Fn7849(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, c, i2, dL, i3, i4, i5, dM, dN, ck, cQ, dO, dP, dQ, dR, dS int32
	var dT, cR, i6, i7, i8, i9, cS, dU, cT, dV, ja, dW, cU, jb, dX, jc int32
	var dY, dZ, d0, d1, d2, d3, d4, cV, A, bm, d5, d6, cW, jd, je, aX int32
	var cl, aC, jf, jg, d7, d8, jh, d9, ea, cX, bn, ji, jj, cY, cm, cZ int32
	var c0, cn, co, c1, c2, cp, c3, jk, jl, eb, ec, cq, jm, cr, ed, ee int32
	var jn, ef, eg, c4, cs, eh, jo, ei, ej, c5, c6, ek, el, em, en, eo int32
	var c7, jp, jq, jr, ep, js, eq, bo, er, es, et, eu, jt, ju, ev, jv int32
	var jw, jx, jy, c8, jz, jA, jB, jC, c9, jD, jE, ew, jF, jG, jH, jI int32
	var ex, jJ, ey, jK, aY, jL, ct, jM, jN, aZ, ez, jO, jP, jQ, eA, eB int32
	var eC, jR, jS, aD, eD, jT, eE, a0, eF, jU, jV, jW, eG, eH, eI, eJ int32
	var bp, jX, jY, jZ, j0, j1, B, cu, eK, eL, eM, bq, eN, a1, eO, j2 int32
	var j3, j4, eP, eQ, a2, eR, j5, j6, j7, eS, eT, a3, eU, j8, j9, ka int32
	var eV, eW, a4, eX, kb, kc, kd, eY, eZ, e0, e1, e2, ke, kf, br, kg int32
	var kh, a5, e3, e4, cv, e5, ki, kj, kk, e6, e7, kl, km, a6, e8, r int32
	var e9, fa, fb, e, bs, fc, fd, f, da, fe, ff, fg, kn, b, cw, fh int32
	var ko, kp, fi, fj, cx, W, db, fk, kq, kr, ks, bt, kt, ku, kv, kw int32
	var X, kx, bu, ky, kz, kA, fl, kB, kC, fm, fn, fo, fp, bv, L, fq int32
	var fr, kD, kE, kF, dc, fs, kG, kH, kI, bw, kJ, kK, kL, kM, Y, kN int32
	var bx, kO, kP, kQ, ft, kR, kS, fu, fv, fw, fx, by, N, fy, fz, kT int32
	var kU, kV, dd, fA, kW, kX, kY, bz, kZ, k0, k1, k2, Z, k3, bA, k4 int32
	var k5, k6, fB, k7, k8, fC, fD, fE, fF, cy, aa, de, fG, k9, la, lb int32
	var bB, lc, ld, le, lf, ab, lg, bC, lh, li, lj, fH, lk, ll, fI, fJ int32
	var fK, fL, df, au, lm, ln, Q, C, fM, fN, lo, lp, lq, fO, fP, lr int32
	var ls, lt, dg, fQ, lu, lv, lw, bD, lx, ly, lz, lA, av, lB, lC, dh int32
	var fR, bE, aE, fS, fT, fU, fV, lD, lE, lF, fW, lG, lH, fX, fY, fZ int32
	var f0, f1, aw, lI, lJ, R, f2, D, f3, f4, lK, lL, lM, f5, f6, lN int32
	var lO, lP, di, f7, lQ, lR, lS, bF, lT, lU, lV, lW, aF, lX, bG, aG int32
	var f8, f9, ga, gb, lY, lZ, l1, gc, l2, l3, gd, ge, gf, gg, dj, ax int32
	var l4, l5, S, E, gh, gi, l6, l7, l8, gj, gk, l9, ma, mb, dk, gl int32
	var mc, md, me, bH, mf, mg, mh, mi, ay, mj, mk, dl, gm, bI, aH, gn int32
	var gp, gq, gr, ml, mm, mn, gs, mo, mp, gt, gu, gv, gw, dm, bJ, mq int32
	var mr, aI, T, gx, gy, ms, mt, mu, gz, gA, mv, mw, mx, dn, gB, my int32
	var mz, mA, bK, mB, mC, mD, mE, aJ, mF, bL, aK, gC, gD, gE, gF, mG int32
	var mH, mI, gG, mJ, mK, gH, gI, gJ, gK, bM, ac, do, gL, mL, mM, mN int32
	var bN, mO, mP, mQ, mR, aL, mS, bO, gM, mT, mU, aM, gN, gO, mV, mW int32
	var mX, gP, mY, mZ, gQ, gR, gS, gT, m0, m1, aN, dp, m2, gU, gV, m3 int32
	var m4, m5, gW, gX, gY, gZ, g0, g1, g2, g3, m6, m7, a7, s, cz, g4 int32
	var g5, g6, cA, g, a8, g7, g8, g9, h, dq, dr, ha, m8, m9, d, hb int32
	var na, nb, hc, hd, O, he, hf, ds, hg, nc, nd, ne, dt, hh, nf, ng int32
	var nh, bP, ni, nj, nk, nl, ad, nm, bQ, nn, no, np, hi, nq, nr, hj int32
	var hk, hl, hm, cB, P, hn, ho, ns, nt, nu, du, hp, nv, nw, nx, bR int32
	var ny, nz, nA, nB, ae, nC, bS, nD, nE, nF, hq, nG, nH, hr, hs, ht int32
	var hu, cC, af, dv, hv, nI, nJ, nK, bT, nL, nM, nN, nO, aO, nP, bU int32
	var hw, nQ, nR, aP, hx, hy, nS, nT, nU, hz, nV, nW, hA, hB, hC, hD int32
	var ag, hE, dw, hF, hG, nX, nY, nZ, bV, n0, n1, n2, n3, U, n4, n5 int32
	var dx, hH, bW, n6, n7, n8, hI, n9, oa, hJ, hK, hL, hM, dy, ah, dz int32
	var hN, ob, oc, od, bX, oe, of, og, oh, ai, oi, bY, oj, ok, ol, hO int32
	var om, on, hP, hQ, hR, hS, aj, hT, dA, hU, hV, oo, op, oq, bZ, or int32
	var os, ot, ou, ak, ov, b0, ow, ox, oy, hW, oz, oA, hX, hY, hZ, h0 int32
	var h1, oB, oC, aQ, oD, h2, h3, oE, oF, oG, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, a9, id, ie, oH, oI, oJ, dB, ig, ih, cD, cE, cF, ii int32
	var cG, ij, F, G, H, I, J, K, ik, cH, il, im, in, dC, dD, dE int32
	var b1, b2, b3, b4, b5, io, az, aA, aB, ba, bb, bc, bd, ip, al, dF int32
	var t, u, v, w, x, y, z, iq, ir, is, k, l, n, o, p, q int32
	var dG, b6, b7, b8, b9, ca, cb, cc, cd, cI, it, iu, iv, iw, ix, iy int32
	var iz, iA, am, V, an, ao, ap, aq, ar, as, at, iB, iC, be, bf, bg int32
	var bh, bi, bj, bk, bl, iD, iE, ce, cf, cg, ch, aR, ci, cj, iF, iG int32
	var cJ, cK, cL, cM, cN, cO, iH, iI, aS, aT, aU, aV, aW, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, oK, oL, oM, dH, dI, iS, iT, iU, iV, i int32
	var j, oN, iW, oO, oP, dJ, iX, cP, oQ, iY, iZ, oR, oS, oT, oU, oV int32
	var oW, i0, dK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, kx, kN, k3, lg, lB, lX, mj, mF, mS, m2, nm, nC, nP, n4, oi
	_, _ = ov, oD
	i1 = m.G0
	c = i1 - 256
	m.G0 = c
	i2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[125])))
	if dL == 0 {
		goto aV
	}
	if dL != l0 {
		goto aW
	}
	dK = 0
P:
	m.G0 = c + 256
	return dK
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
aX:
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[125]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126]))) = ck
	cQ = 0
	if ck != 0 {
		goto aY
	}
	i = cQ
	j = 1
a:
	oN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[125])))
	if iW == 0 {
		goto aZ
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[126])))
	if i^1|base.B2i32(oP == 0) != 0 {
		cP = iW
		goto a0
	}
	dJ = m.G1
	Fn7863(m, dJ+67059, j, dJ+3424)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[125])))
	if iX == 0 {
		goto f
	}
	cP = iX
a0:
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[125]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto f
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
f:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[125])))
	if oW != 0 {
		goto a1
	}
	i0 = -1
a2:
	dK = i0
	goto P
aW:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+94396)
	a = m.M
	dK = -1
	goto P
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dO + 1
a3:
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[127]))) = dQ
	if dQ == 0 {
		i = cQ
		j = 1
		goto a
	}
	dR = m.G1
	dS = m.Env.PyImport_AddModuleRef(m, dR+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[128]))) = dS
	if dS == 0 {
		i = cQ
		j = 1
		goto a
	}
	dT = 0
	cR = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[125])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cR+76223, i7)
	a = m.M
	if !(dT <= i8) {
		i = dT
		j = 1
		goto a
	}
	i9 = m.G7
	cS = *(*int32)(unsafe.Add(a, uint32(i9)))
	if cS&-65536 == 51314688 {
		goto a4
	}
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cS)>>(uint(dU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT + 67064
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cT + 49329
	dV = c + 48
	ja = m.Env.PyOS_snprintf(m, dV, int32(200), cT+66380, c+dU)
	a = m.M
	dW = 1
	cU = 0
	jb = m.Env.PyErr_WarnEx(m, cU, dV, dW)
	a = m.M
	if jb < cU {
		i = cU
		j = dW
		goto a
	}
a4:
	dX = 0
	jc = m.G1
	dY = m.Env.PyTuple_New(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[129]))) = dY
	if dY == 0 {
		i = dX
		j = 1
		goto a
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyBytes_FromStringAndSize(m, d0+95378, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[130]))) = d1
	if d1 == 0 {
		i = dZ
		j = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyUnicode_FromStringAndSize(m, d3+95378, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[131]))) = d4
	if d4 == 0 {
		i = d2
		j = 1
		goto a
	}
	cV = 0
	A = m.Env.PyBytes_FromStringAndSize(m, cV, int32(1066))
	a = m.M
	if A == cV {
		i = cV
		j = 1
		goto a
	}
	bm = A + 16
	d5 = 0
	d6 = d5
	cW = d5
a5:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+415632+cW))))
	aX = d6
	cl = je | 65280
	aC = cW + 1
a6:
	if cl&1 == 0 {
		goto a7
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+415632+aC))))
	*(*uint8)(unsafe.Add(a, uint32(bm+aX))) = uint8(jg)
	d7 = 1
	cn = aX + d7
	co = aC + d7
a8:
	if 1066 <= uint32(cn) {
		goto a9
	}
	if cl&512 == 0 {
		d6 = cn
		cW = co
		goto a5
	}
	aX = cn
	cl = int32(uint32(cl) >> 1)
	aC = co
	goto a6
a9:
	if co != 748 {
		goto ba
	}
	c1 = 0
	c2 = c1
	cp = c1
	c3 = c1
bb:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+415232+cp))))
	eb = jl & 127
	ec = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bm+c2, eb, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	if cq == ec {
		cr = cq
		goto Q
	}
	if uint32(c3) < 11 {
		cr = cq
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = jm
Q:
	if cr != 0 {
		goto bc
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	i = 0
	j = 1
	goto a
a7:
	d8 = aC + 2
	jh = m.G1
	d9 = jh + 415632 + aC
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	cX = ea & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d9+1))))
	if ea <= -1 {
		goto bd
	}
	cY = d8
	cm = bn
	cZ = cX
R:
	c0 = cm + 3
	if c0 == 0 {
		goto be
	}
	base.MemoryCopy(m, bm+aX, bm+(aX-(cZ+cm))+-3, c0)
be:
	cn = c0 + aX
	co = cY
	goto a8
bd:
	if !(base.I32_extend8_s(bn) < 0) {
		cY = d8
		cm = bn & 31
		cZ = bn<<2&384 + cX
		goto R
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+415632+aC+2))))
	cY = aC + 3
	cm = jj
	cZ = bn<<7&16256 + cX
	goto R
S:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = iU
	j = iV
	goto a
ba:
	oK = m.G1
	oL = m.G6
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	m.Env.PyErr_SetString(m, oM, oK+64509)
	a = m.M
	dH = 0
	dI = 1
	iS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iS {
		i = dH
		j = dI
		goto a
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iT
	if iT != 0 {
		i = dH
		j = dI
		goto a
	}
	iU = dH
	iV = dI
	goto S
bf:
	c4 = ef
	cs = -52
bg:
	eh = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eh+415568+cs+52))))
	ei = jo & 15
	ej = m.Env.PyBytes_FromStringAndSize(m, bm+c4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh+896372+cs+528))) = ej
	if ej != 0 {
		goto bh
	}
	c5 = 0
	c6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		i = c5
		j = c6
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el == 0 {
		iU = c5
		iV = c6
		goto S
	}
	i = c5
	j = c6
	goto a
bc:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+896372+cp+148))) = cr
	ef = c2 + eb
	eg = c3 + 1
	if eg != 82 {
		c2 = ef
		cp = cp + 4
		c3 = eg
		goto bb
	}
	goto bf
bi:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c7 = 148
bj:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+896372+c7)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto q
	}
	ep = c7 + 4
	if ep != 528 {
		c7 = ep
		goto bj
	}
	js = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	eq = 1
	bo = m.Env.PyTuple_Pack(m, eq, c)
	a = m.M
	if bo == 0 {
		goto bk
	}
	er = m.G1
	es = Fn7850(m, 0, er+754192, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[132]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		ev = es
		goto bl
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[132])))
	ev = ju
bl:
	if ev != 0 {
		goto U
	}
bk:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto U
	}
	i = 1
	j = eq
	goto a
bh:
	em = cs + 4
	if em != 0 {
		c4 = c4 + ei
		cs = em
		goto bg
	}
	goto bi
U:
	jw = m.Env.PyErr_Occurred(m)
	a = m.M
	if jw != 0 {
		goto h
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[133])))
	if jy == 0 {
		goto bn
	}
	c8 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[125])))
	jA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[134])))
	jB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[135])))
	jC = m.Env.PyObject_SetAttr(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		goto h
	}
bn:
	c9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c9 == 0 {
		goto h
	}
	jD = m.G1
	jE = m.Env.PyDict_GetItemString(m, c9, jD+67064)
	a = m.M
	if jE != 0 {
		goto bo
	}
	ew = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[125])))
	jG = m.Env.PyDict_SetItemString(m, c9, ew+67064, jF)
	a = m.M
	if jG < 0 {
		goto h
	}
bo:
	jH = Fn7851(m)
	a = m.M
	if jH < 0 {
		goto h
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	ex = 1
	jJ = m.G1
	ey = m.Env.PyTuple_FromArray(m, c+48, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[136]))) = ey
	if ey != 0 {
		goto bp
	}
	i = 1
	j = ex
	goto a
h:
	iR = 1
	i = iR
	j = iR
	goto a
bp:
	jK = Fn7852(m)
	a = m.M
	if jK < 0 {
		goto h
	}
	aY = 1
	jL = Fn7853(m)
	a = m.M
	if !(0 <= jL) {
		i = aY
		j = 1
		goto a
	}
	ct = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[137])))
	aZ = Fn7854(m, jN, ct, ct)
	a = m.M
	if aZ == 0 {
		i = aY
		j = 3
		goto a
	}
	ez = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[126])))
	jP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[137])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aZ)
	a = m.M
	if 0 <= jQ {
		goto bq
	}
	cb = 3
	cc = aZ
	cd = ct
m:
	cI = 0
	it = cb
	iu = cc
	iv = cI
	iw = cI
	ix = cd
	iy = cI
	iz = cI
br:
	iA = 0
	am = it
	V = iu
	an = iv
	ao = iA
	ap = iw
	aq = ix
	ar = iA
	as = iy
	at = iz
i:
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iB {
		goto V
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iC
	if iC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if ao == 0 {
		ce = am
		cf = an
		cg = ap
		ch = aq
		aR = ar
		ci = as
		cj = at
		goto r
	}
	be = am
	bf = an
	bg = ao
	bh = ap
	bi = aq
	bj = ar
	bk = as
	bl = at
s:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iE
	if iE != 0 {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ce = be
	cf = bf
	cg = bh
	ch = bi
	aR = bj
	ci = bk
	cj = bl
r:
	if aR == 0 {
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto t
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if cg == 0 {
		aS = ce
		aT = cf
		aU = ch
		aV = ci
		aW = cj
		goto u
	}
	cJ = ce
	cK = cf
	cL = cg
	cM = ch
	cN = ci
	cO = cj
bs:
	iH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iH {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iI
	if iI != 0 {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	aS = cJ
	aT = cK
	aU = cM
	aV = cN
	aW = cO
u:
	if aV == 0 {
		goto v
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iJ {
		goto v
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iK
	if iK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iL {
		goto w
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iM
	if iM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aT == 0 {
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iN {
		goto x
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iO
	if iO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if aU == 0 {
		i = aY
		j = aS
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iP {
		i = aY
		j = aS
		goto a
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iQ
	if iQ != 0 {
		i = aY
		j = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	i = aY
	j = aS
	goto a
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[139])))
	aD = Fn7854(m, jS, c+48, 1)
	a = m.M
	if aD == 0 {
		i = 1
		j = 4
		goto a
	}
	eD = 4
	jT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[138])))
	a0 = Fn7855(m, aD, eE)
	a = m.M
	if a0 == 0 {
		cb = eD
		cc = aD
		cd = ct
		goto m
	}
	eF = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[126])))
	jW = m.Env.PyDict_SetItem(m, jV, eE, a0)
	a = m.M
	if jW < eF {
		b6 = eD
		b7 = aD
		b8 = a0
		b9 = eF
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	bp = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[144])))
	B = Fn7854(m, j1, c+48, 4)
	a = m.M
	if B != 0 {
		goto bt
	}
	i = 1
	j = 5
	goto a
n:
	cb = bq
	cc = B
	cd = 0
	goto m
k:
	ca = 0
	am = b6
	V = b7
	an = ca
	ao = b8
	ap = ca
	aq = b9
	ar = ca
	as = ca
	at = ca
	goto i
bt:
	cu = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[143])))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[142])))
	eM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[141])))
	bq = 5
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[140])))
	a1 = Fn7855(m, B, eN)
	a = m.M
	if a1 == 0 {
		goto n
	}
	eO = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[126])))
	j4 = m.Env.PyDict_SetItem(m, j3, eN, a1)
	a = m.M
	if j4 < eO {
		b6 = bq
		b7 = B
		b8 = a1
		b9 = eO
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	a2 = Fn7855(m, B, eM)
	a = m.M
	if a2 == 0 {
		goto n
	}
	eR = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[126])))
	j7 = m.Env.PyDict_SetItem(m, j6, eM, a2)
	a = m.M
	if j7 < eR {
		b6 = bq
		b7 = B
		b8 = a2
		b9 = eR
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eS {
		goto aa
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eT
	if eT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	a3 = Fn7855(m, B, eL)
	a = m.M
	if a3 == 0 {
		goto n
	}
	eU = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[126])))
	ka = m.Env.PyDict_SetItem(m, j9, eL, a3)
	a = m.M
	if ka < eU {
		b6 = bq
		b7 = B
		b8 = a3
		b9 = eU
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto ab
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	a4 = Fn7855(m, B, eK)
	a = m.M
	if a4 == 0 {
		goto n
	}
	eX = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[126])))
	kd = m.Env.PyDict_SetItem(m, kc, eK, a4)
	a = m.M
	if kd < eX {
		b6 = bq
		b7 = B
		b8 = a4
		b9 = eX
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	e2 = 12
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[142])))
	br = Fn7856(m, kf)
	a = m.M
	if br == 0 {
		i = 1
		j = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	a5 = Fn7857(m, br, c+52, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if a5 == 0 {
		i = 1
		j = e2
		goto a
	}
	cv = 0
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[126])))
	kj = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[145])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, a5)
	a = m.M
	if !(cv <= kk) {
		cb = 12
		cc = a5
		cd = cv
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e6 {
		goto af
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e7
	if e7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[141])))
	a6 = Fn7856(m, km)
	a = m.M
	if a6 == 0 {
		i = 1
		j = 15
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	e8 = 15
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		cb = e8
		cc = a6
		cd = cv
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e9 {
		goto ag
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fa
	if fa != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ag:
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fb + 1
bu:
	e = Fn7858(m, r)
	a = m.M
	if e == 0 {
		bs = 0
		am = e8
		V = r
		an = bs
		ao = bs
		ap = bs
		aq = cv
		ar = r
		as = bs
		at = bs
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	f = Fn7859(m, e)
	a = m.M
	if f != 0 {
		goto bv
	}
	da = 0
	F = 15
	G = e
	H = da
	I = r
	J = da
	K = da
d:
	ik = 0
	be = F
	bf = ik
	bg = G
	bh = H
	bi = ik
	bj = I
	bk = J
	bl = K
	goto s
b:
	dG = 0
	am = k
	V = l
	an = dG
	ao = n
	ap = o
	aq = p
	ar = q
	as = dG
	at = dG
	goto i
ai:
	k = 15
	l = f
	n = e
	o = b
	p = ir
	q = is
	goto b
c:
	iq = 0
	am = t
	V = u
	an = v
	ao = w
	ap = x
	aq = y
	ar = iq
	as = iq
	at = z
	goto i
e:
	dF = 0
	t = al
	u = f
	v = dF
	w = e
	x = b
	y = dF
	z = dF
	goto c
j:
	ip = 0
	am = ba
	V = f
	an = bb
	ao = e
	ap = b
	aq = bc
	ar = ip
	as = bd
	at = ip
	goto i
g:
	ba = az
	bb = 0
	bc = aA
	bd = aB
	goto j
l:
	io = 0
	t = b1
	u = b2
	v = io
	w = b3
	x = b4
	y = b5
	z = io
	goto c
y:
	t = dC
	u = f
	v = 0
	w = e
	x = b
	y = dD
	z = dE
	goto c
aj:
	t = il
	u = f
	v = im
	w = e
	x = b
	y = in
	z = 0
	goto c
o:
	ba = bJ
	bb = cH
	bc = T
	bd = aI
	goto j
bv:
	fe = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[146])))
	kn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[147])))
	b = Fn7860(m, f, e, fg, fg, kn, fe)
	a = m.M
	if b == 0 {
		cw = 0
		am = 15
		V = f
		an = cw
		ao = e
		ap = cw
		aq = fe
		ar = r
		as = cw
		at = cw
		goto i
	}
	if e == r {
		goto bw
	}
	fh = 0
	ko = m.G1
	kp = m.Env.PyDict_SetItemString(m, b, ko+76538, r)
	a = m.M
	if kp < fh {
		ir = fh
		is = r
		goto ai
	}
bw:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cx = 16
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		al = cx
		goto e
	}
	db = 0
	fk = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[148])))
	kr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[149])))
	ks = m.Env.PyDict_SetItem(m, W, kq, kr)
	a = m.M
	if ks < db {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	bt = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[150])))
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[147])))
	kv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[126])))
	kw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[151])))
	X = Fn7861(m, bt+753952, kt, ku, kv, kw)
	a = m.M
	if X == 0 {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = m.G9
	kA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[152])))
	if ky != kz {
		goto bx
	}
	kB = m.Env.PyDict_SetItem(m, b, fl, X)
	a = m.M
	fm = kB
by:
	fn = 0
	if fm < fn {
		az = cx
		aA = fn
		aB = X
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto al
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	bv = 18
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		al = bv
		goto e
	}
	fq = 0
	fr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[153])))
	kE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[154])))
	kF = m.Env.PyDict_SetItem(m, L, kD, kE)
	a = m.M
	if kF < fq {
		az = bv
		aA = fq
		aB = L
		goto g
	}
	dc = 0
	fs = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[148])))
	kH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[155])))
	kI = m.Env.PyDict_SetItem(m, L, kG, kH)
	a = m.M
	if kI < dc {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	bw = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[156])))
	kK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	kL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[126])))
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	Y = Fn7861(m, bw+753968, kJ, kK, kL, kM)
	a = m.M
	if Y == 0 {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = L
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	if bx == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kP = m.G9
	kQ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[158])))
	if kO != kP {
		goto bz
	}
	kR = m.Env.PyDict_SetItem(m, b, ft, Y)
	a = m.M
	fu = kR
bA:
	fv = 0
	if fu < fv {
		k = bv
		l = f
		n = e
		o = b
		p = fv
		q = Y
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	by = 20
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		al = by
		goto e
	}
	fy = 0
	fz = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[159])))
	kU = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[154])))
	kV = m.Env.PyDict_SetItem(m, N, kT, kU)
	a = m.M
	if kV < fy {
		k = by
		l = f
		n = e
		o = b
		p = fy
		q = N
		goto b
	}
	dd = 0
	fA = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[148])))
	kX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[154])))
	kY = m.Env.PyDict_SetItem(m, N, kW, kX)
	a = m.M
	if kY < dd {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	bz = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[160])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[147])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[161])))
	Z = Fn7861(m, bz+753984, kZ, k0, k1, k2)
	a = m.M
	if Z == 0 {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	k3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = N
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k5 = m.G9
	k6 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[162])))
	if k4 != k5 {
		goto bB
	}
	k7 = m.Env.PyDict_SetItem(m, b, fB, Z)
	a = m.M
	fC = k7
bC:
	fD = 0
	if fC < fD {
		az = by
		aA = fD
		aB = Z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	cy = 22
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		al = cy
		goto e
	}
	de = 0
	fG = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[148])))
	la = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[163])))
	lb = m.Env.PyDict_SetItem(m, aa, k9, la)
	a = m.M
	if lb < de {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	bB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[164])))
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[147])))
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[165])))
	ab = Fn7861(m, bB+754000, lc, ld, le, lf)
	a = m.M
	if ab == 0 {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	lg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	li = m.G9
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[166])))
	if lh != li {
		goto bD
	}
	lk = m.Env.PyDict_SetItem(m, b, fH, ab)
	a = m.M
	fI = lk
bE:
	fJ = 0
	if fI < fJ {
		k = cy
		l = f
		n = e
		o = b
		p = fJ
		q = ab
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto ao
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	df = 0
	au = 24
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[143])))
	Q = Fn7856(m, ln)
	a = m.M
	if Q == df {
		b1 = au
		b2 = f
		b3 = e
		b4 = b
		b5 = df
		goto l
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		dC = au
		dD = df
		dE = Q
		goto y
	}
	fM = 0
	fN = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[167])))
	lp = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[154])))
	lq = m.Env.PyDict_SetItem(m, C, lo, lp)
	a = m.M
	if lq < fM {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fM
		z = Q
		goto c
	}
	fO = 0
	fP = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[168])))
	ls = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[169])))
	lt = m.Env.PyDict_SetItem(m, C, lr, ls)
	a = m.M
	if lt < fO {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fO
		z = Q
		goto c
	}
	dg = 0
	fQ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[148])))
	lv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[170])))
	lw = m.Env.PyDict_SetItem(m, C, lu, lv)
	a = m.M
	if lw < dg {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	bD = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
	ly = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[147])))
	lz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[126])))
	lA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[172])))
	av = Fn7861(m, bD+754016, lx, ly, lz, lA)
	a = m.M
	if av == 0 {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	lC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = dh
	fR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fR {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fR + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	if bE == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	aE = Fn7857(m, Q, c+52, -2147483647)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto aq
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if aE == 0 {
		al = au
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[173])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, fW, aE)
	a = m.M
	fX = lG
bH:
	fY = 0
	if fX < fY {
		k = au
		l = f
		n = e
		o = b
		p = fY
		q = aE
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	f1 = 0
	aw = 29
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[143])))
	R = Fn7856(m, lJ)
	a = m.M
	if R != 0 {
		goto bI
	}
	f2 = 0
	t = aw
	u = f
	v = f1
	w = e
	x = b
	y = f2
	z = f2
	goto c
bx:
	kC = m.Env.PyObject_SetItem(m, b, fl, X)
	a = m.M
	fm = kC
	goto by
bz:
	kS = m.Env.PyObject_SetItem(m, b, ft, Y)
	a = m.M
	fu = kS
	goto bA
bB:
	k8 = m.Env.PyObject_SetItem(m, b, fB, Z)
	a = m.M
	fC = k8
	goto bC
bD:
	ll = m.Env.PyObject_SetItem(m, b, fH, ab)
	a = m.M
	fI = ll
	goto bE
bG:
	lH = m.Env.PyObject_SetItem(m, b, fW, aE)
	a = m.M
	fX = lH
	goto bH
bI:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		il = aw
		im = f1
		in = R
		goto aj
	}
	f3 = 0
	f4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[167])))
	lL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[154])))
	lM = m.Env.PyDict_SetItem(m, D, lK, lL)
	a = m.M
	if lM < f3 {
		ba = aw
		bb = f3
		bc = R
		bd = D
		goto j
	}
	f5 = 0
	f6 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[168])))
	lO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[145])))
	lP = m.Env.PyDict_SetItem(m, D, lN, lO)
	a = m.M
	if lP < f5 {
		ba = aw
		bb = f5
		bc = R
		bd = D
		goto j
	}
	di = 0
	f7 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[148])))
	lR = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[174])))
	lS = m.Env.PyDict_SetItem(m, D, lQ, lR)
	a = m.M
	if lS < di {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	bF = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[171])))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[147])))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[126])))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[175])))
	aF = Fn7861(m, bF+754032, lT, lU, lV, lW)
	a = m.M
	if aF == 0 {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
	if bG == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	aG = Fn7857(m, R, c+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	if aG == 0 {
		al = aw
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lZ = m.G9
	l1 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[173])))
	if lY != lZ {
		goto bJ
	}
	l2 = m.Env.PyDict_SetItem(m, b, gc, aG)
	a = m.M
	gd = l2
bK:
	ge = 0
	if gd < ge {
		k = aw
		l = f
		n = e
		o = b
		p = ge
		q = aG
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	dj = 0
	ax = 33
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[143])))
	S = Fn7856(m, l5)
	a = m.M
	if S == dj {
		b1 = ax
		b2 = f
		b3 = e
		b4 = b
		b5 = dj
		goto l
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		il = ax
		im = S
		in = dj
		goto aj
	}
	gh = 0
	gi = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[167])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[154])))
	l8 = m.Env.PyDict_SetItem(m, E, l6, l7)
	a = m.M
	if l8 < gh {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gh
		z = E
		goto c
	}
	gj = 0
	gk = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[168])))
	ma = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[169])))
	mb = m.Env.PyDict_SetItem(m, E, l9, ma)
	a = m.M
	if mb < gj {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gj
		z = E
		goto c
	}
	dk = 0
	gl = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[148])))
	md = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[176])))
	me = m.Env.PyDict_SetItem(m, E, mc, md)
	a = m.M
	if me < dk {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	bH = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[177])))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[147])))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[126])))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[178])))
	ay = Fn7861(m, bH+754048, mf, mg, mh, mi)
	a = m.M
	if ay == 0 {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dl
	gm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gm + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = E
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI + 1
	if bI == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	aH = Fn7857(m, S, c+52, -2147483647)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gn {
		goto av
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gp
	if gp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto aw
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if aH == 0 {
		al = ax
		goto e
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mm = m.G9
	mn = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[179])))
	if ml != mm {
		goto bM
	}
	mo = m.Env.PyDict_SetItem(m, b, gs, aH)
	a = m.M
	gt = mo
bN:
	gu = 0
	if gt < gu {
		k = ax
		l = f
		n = e
		o = b
		p = gu
		q = aH
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto ax
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	dm = 0
	bJ = 38
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[143])))
	aI = Fn7856(m, mr)
	a = m.M
	if aI == dm {
		b1 = bJ
		b2 = f
		b3 = e
		b4 = b
		b5 = dm
		goto l
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		az = bJ
		aA = dm
		aB = aI
		goto g
	}
	gx = 0
	gy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[167])))
	mt = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[154])))
	mu = m.Env.PyDict_SetItem(m, T, ms, mt)
	a = m.M
	if mu < gx {
		cH = gx
		goto o
	}
	gz = 0
	gA = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[168])))
	mw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[145])))
	mx = m.Env.PyDict_SetItem(m, T, mv, mw)
	a = m.M
	if mx < gz {
		cH = gz
		goto o
	}
	dn = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[148])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[180])))
	mA = m.Env.PyDict_SetItem(m, T, my, mz)
	a = m.M
	if mA < dn {
		cH = dn
		goto o
	}
	bK = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	mC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[147])))
	mD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[126])))
	mE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[181])))
	aJ = Fn7861(m, bK+754064, mB, mC, mD, mE)
	a = m.M
	if aJ == 0 {
		cH = dn
		goto o
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = T
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL + 1
	if bL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn7857(m, aI, c+52, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gC {
		goto ay
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gD
	if gD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gE {
		goto az
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF
	if gF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if aK == 0 {
		al = bJ
		goto e
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[179])))
	if mG != mH {
		goto bO
	}
	mJ = m.Env.PyDict_SetItem(m, b, gG, aK)
	a = m.M
	gH = mJ
bP:
	gI = 0
	if gH < gI {
		k = bJ
		l = f
		n = e
		o = b
		p = gI
		q = aK
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	bM = 44
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		al = bM
		goto e
	}
	do = 0
	gL = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[148])))
	mM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[182])))
	mN = m.Env.PyDict_SetItem(m, ac, mL, mM)
	a = m.M
	if mN < do {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	bN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[183])))
	mP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[126])))
	mR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[184])))
	aL = Fn7861(m, bN+754080, mO, mP, mQ, mR)
	a = m.M
	if aL == 0 {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn7857(m, mU, c+52, -2147483647)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	if aM == 0 {
		b1 = bM
		b2 = f
		b3 = e
		b4 = b
		b5 = gM
		goto l
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G9
	mX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[186])))
	if mV != mW {
		goto bQ
	}
	mY = m.Env.PyDict_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mY
bR:
	gR = 0
	if gQ < gR {
		k = bM
		l = f
		n = e
		o = b
		p = gR
		q = aM
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto aC
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[146])))
	aN = Fn7862(m, f, m1, e, b)
	a = m.M
	if aN != 0 {
		goto bS
	}
	dp = 0
	t = 15
	u = f
	v = dp
	w = e
	x = b
	y = dp
	z = dp
	goto c
bJ:
	l3 = m.Env.PyObject_SetItem(m, b, gc, aG)
	a = m.M
	gd = l3
	goto bK
bM:
	mp = m.Env.PyObject_SetItem(m, b, gs, aH)
	a = m.M
	gt = mp
	goto bN
bO:
	mK = m.Env.PyObject_SetItem(m, b, gG, aK)
	a = m.M
	gH = mK
	goto bP
bQ:
	mZ = m.Env.PyObject_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mZ
	goto bR
bS:
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	gU = 0
	gV = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[126])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[146])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, aN)
	a = m.M
	if m5 < gU {
		ir = gU
		is = aN
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gW {
		goto aD
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gX
	if gX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	gY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gY {
		goto aE
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	if gZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aE:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto aG
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	if g3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[141])))
	a7 = Fn7856(m, m7)
	a = m.M
	if a7 == 0 {
		i = 1
		j = 51
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	s = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if s == 0 {
		cz = 0
		F = 51
		G = a7
		H = cz
		I = cz
		J = cz
		K = cz
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g4 {
		goto aH
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g5
	if g5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g6 + 1
bT:
	cA = 51
	g = Fn7858(m, s)
	a = m.M
	if g == 0 {
		a8 = 0
		am = cA
		V = s
		an = a8
		ao = s
		ap = a8
		aq = a8
		ar = a8
		as = a8
		at = a8
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto aI
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	g9 = 0
	h = Fn7859(m, g)
	a = m.M
	if h == 0 {
		dq = 0
		it = cA
		iu = s
		iv = dq
		iw = g
		ix = g9
		iy = dq
		iz = dq
		goto br
	}
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[187])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[147])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[188])))
	d = Fn7860(m, h, g, ha, ha, m8, m9)
	a = m.M
	if d == 0 {
		b1 = cA
		b2 = s
		b3 = h
		b4 = g
		b5 = g9
		goto l
	}
	if g == s {
		goto bU
	}
	hb = 0
	na = m.G1
	nb = m.Env.PyDict_SetItemString(m, d, na+76538, s)
	a = m.M
	if nb < hb {
		k = cA
		l = s
		n = h
		o = g
		p = hb
		q = d
		goto b
	}
bU:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto aJ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		he = 0
		F = 56
		G = h
		H = g
		I = d
		J = he
		K = he
		goto d
	}
	hf = 0
	ds = 56
	hg = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[189])))
	nd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[190])))
	ne = m.Env.PyDict_SetItem(m, O, nc, nd)
	a = m.M
	if ne < hf {
		k = ds
		l = O
		n = h
		o = g
		p = hf
		q = d
		goto b
	}
	dt = 0
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[148])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[187])))
	nh = m.Env.PyDict_SetItem(m, O, nf, ng)
	a = m.M
	if nh < dt {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	bP = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[191])))
	nj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[147])))
	nk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[126])))
	nl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[192])))
	ad = Fn7861(m, bP+754096, ni, nj, nk, nl)
	a = m.M
	if ad == 0 {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	nn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G9
	np = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[193])))
	if nn != no {
		goto bV
	}
	nq = m.Env.PyDict_SetItem(m, d, hi, ad)
	a = m.M
	hj = nq
bW:
	hk = 0
	if hk <= hj {
		goto bX
	}
	cD = 56
	cE = ad
	cF = hk
J:
	ii = 0
	be = cD
	bf = cE
	bg = h
	bh = g
	bi = ii
	bj = d
	bk = cF
	bl = ii
	goto s
bV:
	nr = m.Env.PyObject_SetItem(m, d, hi, ad)
	a = m.M
	hj = nr
	goto bW
p:
	ij = 0
	F = cG
	G = h
	H = g
	I = d
	J = ij
	K = ij
	goto d
bX:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		goto aK
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	cB = 60
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		cG = cB
		goto p
	}
	hn = 0
	ho = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[189])))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[190])))
	nu = m.Env.PyDict_SetItem(m, P, ns, nt)
	a = m.M
	if nu < hn {
		cD = cB
		cE = P
		cF = hn
		goto J
	}
	du = 0
	hp = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[148])))
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[187])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < du {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	bR = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[194])))
	nz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[147])))
	nA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	nB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[195])))
	ae = Fn7861(m, bR+754112, ny, nz, nA, nB)
	a = m.M
	if ae == 0 {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nE = m.G9
	nF = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[196])))
	if nD != nE {
		goto bY
	}
	nG = m.Env.PyDict_SetItem(m, d, hq, ae)
	a = m.M
	hr = nG
bZ:
	hs = 0
	if hs <= hr {
		goto b0
	}
	k = 60
	l = ae
	n = h
	o = g
	p = hs
	q = d
	goto b
bY:
	nH = m.Env.PyObject_SetItem(m, d, hq, ae)
	a = m.M
	hr = nH
	goto bZ
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ht {
		goto aL
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hu
	if hu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	cC = 64
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		cG = cC
		goto p
	}
	dv = 0
	hv = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[148])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[187])))
	nK = m.Env.PyDict_SetItem(m, af, nI, nJ)
	a = m.M
	if nK < dv {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	bT = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[197])))
	nM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[147])))
	nN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[126])))
	nO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[198])))
	aO = Fn7861(m, bT+754128, nL, nM, nN, nO)
	a = m.M
	if aO == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = af
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	if bU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hw
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = Fn7857(m, nR, c+52, -2147483647)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aM:
	if aP == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = hw
		K = 0
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nT = m.G9
	nU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[199])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, d, hz, aP)
	a = m.M
	hA = nV
b2:
	hB = 0
	if hB <= hA {
		goto b3
	}
	k = 64
	l = aP
	n = h
	o = g
	p = hB
	q = d
	goto b
b1:
	nW = m.Env.PyObject_SetItem(m, d, hz, aP)
	a = m.M
	hA = nW
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hC {
		goto aN
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hE = 0
		F = 67
		G = h
		H = g
		I = d
		J = hE
		K = hE
		goto d
	}
	dw = 0
	hF = 67
	hG = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[148])))
	nY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[154])))
	nZ = m.Env.PyDict_SetItem(m, ag, nX, nY)
	a = m.M
	if nZ < dw {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	bV = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[200])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[147])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[201])))
	U = Fn7861(m, bV+754144, n0, n1, n2, n3)
	a = m.M
	if U == 0 {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	n5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = dx
	hH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = ag
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
	if bW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n7 = m.G9
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[202])))
	if n6 != n7 {
		goto b5
	}
	n9 = m.Env.PyDict_SetItem(m, d, hI, U)
	a = m.M
	hJ = n9
b6:
	hK = 0
	if hK <= hJ {
		goto b7
	}
	F = 67
	G = h
	H = g
	I = d
	J = hK
	K = U
	goto d
b5:
	oa = m.Env.PyObject_SetItem(m, d, hI, U)
	a = m.M
	hJ = oa
	goto b6
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	dy = 69
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cG = dy
		goto p
	}
	dz = 0
	hN = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[148])))
	oc = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[203])))
	od = m.Env.PyDict_SetItem(m, ah, ob, oc)
	a = m.M
	if od < dz {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	bX = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[204])))
	of = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[147])))
	og = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[126])))
	oh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[205])))
	ai = Fn7861(m, bX+754160, oe, of, og, oh)
	a = m.M
	if ai == 0 {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY + 1
	if bY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G9
	ol = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[206])))
	if oj != ok {
		goto b8
	}
	om = m.Env.PyDict_SetItem(m, d, hO, ai)
	a = m.M
	hP = om
b9:
	hQ = 0
	if hQ <= hP {
		goto ca
	}
	k = 69
	l = ai
	n = h
	o = g
	p = hQ
	q = d
	goto b
b8:
	on = m.Env.PyObject_SetItem(m, d, hO, ai)
	a = m.M
	hP = on
	goto b9
ca:
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		hT = 0
		F = 71
		G = h
		H = g
		I = d
		J = hT
		K = hT
		goto d
	}
	dA = 0
	hU = 71
	hV = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[148])))
	op = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[155])))
	oq = m.Env.PyDict_SetItem(m, aj, oo, op)
	a = m.M
	if oq < dA {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	bZ = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[207])))
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[147])))
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[126])))
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[208])))
	ak = Fn7861(m, bZ+754176, or, os, ot, ou)
	a = m.M
	if ak == 0 {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aj
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0 + 1
	if b0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ox = m.G9
	oy = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[209])))
	if ow != ox {
		goto cb
	}
	oz = m.Env.PyDict_SetItem(m, d, hW, ak)
	a = m.M
	hX = oz
cc:
	hY = 0
	if hY <= hX {
		goto cd
	}
	F = 71
	G = h
	H = g
	I = d
	J = hY
	K = ak
	goto d
cb:
	oA = m.Env.PyObject_SetItem(m, d, hW, ak)
	a = m.M
	hX = oA
	goto cc
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	h1 = 51
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[187])))
	aQ = Fn7862(m, h, oC, g, d)
	a = m.M
	if aQ == 0 {
		cG = h1
		goto p
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h2 = 0
	h3 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[126])))
	oF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[187])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, aQ)
	a = m.M
	if !(h2 <= oG) {
		h4 = 0
		be = h1
		bf = h4
		bg = h
		bh = g
		bi = h2
		bj = d
		bk = h4
		bl = aQ
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto h
	}
	id = 0
	ie = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[126])))
	oI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[210])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, a9)
	a = m.M
	if !(id <= oJ) {
		dB = 0
		cJ = 1
		cK = dB
		cL = a9
		cM = dB
		cN = id
		cO = dB
		goto bs
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ig {
		goto f
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ih
	if ih != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
aZ:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR != 0 {
		goto f
	}
	oS = m.G1
	oT = m.G3
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	m.Env.PyErr_SetString(m, oU, oS+67059)
	a = m.M
	goto f
a1:
	i0 = 0
	goto a2
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, h1, b, b9, aO, ca, bt, cb, bu, cc, bv, cd, h2, h3, bw, ce int32
	var bx, cf, by, cg, aP, h4, h5, h6, h7, h8, ch, ci, bz, bA, h9, bB int32
	var bC, ad, ae, ia, ib, ic, id, cj, ie, A, c, ck, cl, cm, ig, ih int32
	var aw, cn, co, cp, cq, cr, ii, cs, ij, ct, ik, il, F, cu, cv, cw int32
	var im, in, cx, io, cy, ip, iq, p, ir, cz, cA, is, it, iu, cB, iv int32
	var cC, aQ, cD, cE, cF, iw, cG, ix, cH, iy, iz, t, iA, cI, cJ, G int32
	var iB, cK, cL, iC, iD, cM, f, cN, iE, cO, cP, H, cQ, cR, cS, aR int32
	var iF, I, cT, iG, aS, aT, cU, cV, cW, cX, ax, af, cY, cZ, c0, ay int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, az, iH, bD, J, iI, da, bE int32
	var db, bF, dc, iJ, aU, j, k, iK, dd, iL, de, iM, iN, h, df, iO int32
	var iP, ag, bG, dg, dh, di, iQ, iR, iS, iT, iU, iV, iW, iX, dj, dk int32
	var iY, K, ah, dl, dm, dn, iZ, do, i0, dp, i1, i2, dq, dr, ds, i3 int32
	var dt, i4, du, aV, dv, dw, dx, dy, dz, dA, i5, dB, i6, dC, i7, dD int32
	var aW, dE, dF, aX, dG, dH, dI, ai, aj, ak, L, i8, dJ, i9, ja, jb int32
	var dK, jc, jd, je, jf, q, dL, dM, dN, dO, dP, jg, jh, ji, jj, jk int32
	var bH, dQ, dR, jl, bI, dS, aY, dT, dU, dV, dW, aA, aZ, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, a0, d8, d9, ea, eb, ec, ed, ee int32
	var jm, jn, ef, jo, jp, jq, jr, al, eg, eh, ei, js, ej, jt, ju, jv int32
	var jw, bJ, bK, ek, el, jx, jy, jz, jA, em, en, eo, jB, jC, ep, eq int32
	var jD, bL, jE, aB, er, es, jF, jG, jH, et, bM, eu, ev, jI, bN, jJ int32
	var aC, ew, ex, jK, jL, jM, ey, bO, B, jN, ez, jO, eA, jP, jQ, N int32
	var jR, jS, a1, a2, eB, eC, eD, eE, aD, eF, am, eG, l, eH, eI, eJ int32
	var eK, eL, eM, jT, eN, jU, eO, jV, jW, u, C, jX, eP, eQ, O, jY int32
	var eR, eS, jZ, j0, eT, n, eU, j1, eV, eW, P, eX, eY, eZ, a3, j2 int32
	var Q, e0, j3, a4, a5, e1, e2, e3, e4, aE, an, e5, e6, e7, aF, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, a6, j4, bP, R, j5, fh, bQ, fi int32
	var bR, fj, j6, S, T, U, fk, j7, j8, a7, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, j9, ka, a8, fx, fy, fz, fA, fB, bS, bT int32
	var bU, ao, z, fC, fD, fE, fF, fG, kb, kc, kd, ke, kf, bV, fH, fI int32
	var kg, bW, kh, ki, fJ, fK, bX, fL, fM, fN, V, kj, fO, kk, fP, kl int32
	var km, v, fQ, fR, fS, fT, kn, ko, a9, ba, fU, fV, fW, fX, aG, ap int32
	var fY, fZ, kp, kq, aH, f0, f1, aI, f2, f3, f4, f5, f6, kr, f7, ks int32
	var f8, kt, ku, w, r, kv, f9, ga, W, kw, gb, gc, gd, g, ge, kx int32
	var gf, gg, X, gh, gi, gj, bb, ky, Y, gk, kz, bc, bd, gl, gm, gn int32
	var gp, aJ, aq, gq, gr, gs, aK, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var be, kA, bY, Z, kB, gC, bZ, gD, b0, gE, kC, aa, x, y, kD, gF int32
	var kE, gG, kF, kG, i, gH, kH, kI, ar, b1, gI, gJ, gK, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, gL, gM, kR, ab, as, gN, gO, gP, kS, gQ, kT int32
	var gR, kU, kV, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, kW, g2, kX int32
	var g3, kY, bf, g4, g5, bg, g6, g7, g8, b2, b3, b4, ac, kZ, g9, k0 int32
	var k1, k2, ha, k3, k4, k5, k6, s, hb, hc, hd, he, hf, k7, k8, k9 int32
	var la, lb, b5, hg, hh, lc, b6, hi, bh, hj, hk, hl, hm, aL, hn, ho int32
	var ld, le, hp, lf, lg, lh, li, at, hq, hr, hs, ht, lj, lk, b7, hu int32
	var hv, hw, hx, hy, ll, lm, d, e, bi, hz, hA, D, E, bj, hB, hC int32
	var bk, hD, hE, bl, hF, hG, hH, au, av, hI, hJ, o, bm, hK, hL, bn int32
	var hM, hN, bo, hO, hP, aM, bp, ln, lo, lp, bq, hQ, hR, br, hS, hT int32
	var bs, hU, hV, hW, aN int32
	var lq, lr, ls, lt, hX, hY, lu, lv, hZ, h0 int64
	var lw, lx, ly float64
	_, _ = h6, lp
	b8 = 0
	h1 = m.G0
	b = h1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b9 = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lr
	if l3 == b8 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto k
	}
	if aO == 0 {
		goto ad
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 24961
	h4 = m.G10
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, aP+94797, b)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if br == 0 {
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hS {
		goto p
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hT
	if hT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bs == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	hW = m.G1
	Fn9351(m, hW+79488, 176, hW+3646)
	a = m.M
	aN = 0
m:
	m.G0 = b + 112
	return aN
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bq == 0 {
		goto l
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hQ {
		goto l
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hR
	if hR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp + 24961
	ln = m.G10
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, bp+94797, b+32)
	a = m.M
	goto k
bi:
	aM = ae + 2
	goto e
bj:
	aM = ae + 3
	goto e
bk:
	aM = l2 + bA
	goto e
n:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bl:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, ih, b+64, int32(-2147483647), cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ag
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if aw != 0 {
		goto bm
	}
	d = cp
	e = 177
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		D = d
		E = e
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		D = d
		E = e
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		D = d
		E = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	D = d
	E = e
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bk == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bl == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	hH = m.G1
	Fn9351(m, hH+79488, E, hH+3646)
	a = m.M
	au = 0
	av = D
ah:
	if av == 0 {
		o = au
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hI {
		o = au
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hJ
	if hJ != 0 {
		o = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = au
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto u
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hK {
		goto u
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hL
	if hL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bn == 0 {
		goto v
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto v
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hN
	if hN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		aN = o
		goto m
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hO {
		aN = o
		goto m
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP
	if hP != 0 {
		aN = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aN = o
	goto m
ai:
	ch = 3
	ci = l2 & ch
	if ci == ch {
		bC = l2
		goto bn
	}
	bz = b + 80 + l2<<2
	bA = 0
bo:
	h9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if h9 == 0 {
		goto bk
	}
	bB = bA + 1
	if ci^bB != 3 {
		bz = bz + 4
		bA = bB
		goto bo
	}
	bC = l2 + bB
bn:
	if uint32(l2) < 3 {
		goto n
	}
	ad = b + 80 + bC<<2
	ae = bC
bp:
	ia = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ia == 0 {
		aM = ae
		goto e
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ib != 0 {
		goto bq
	}
	aM = ae + 1
	goto e
bf:
	h7 = m.G1
	h8 = Fn9438(m, l3, ca, b+64, b+80, l2, aO, h7+79599)
	a = m.M
	if h8 < 0 {
		goto k
	}
	goto ai
ad:
	if l2 != 3 {
		goto bh
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto n
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	h2 = m.G1
	h3 = Fn9438(m, l3, ca, b+64, b+80, l2, aO, h2+79599)
	a = m.M
	if h3 < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto ai
af:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cc + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	goto ae
bg:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cb {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cb + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	goto af
bq:
	ic = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if ic == 0 {
		goto bi
	}
	id = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if id == 0 {
		goto bj
	}
	cj = ae + 4
	if cj != 3 {
		ad = ad + 16
		ae = cj
		goto bp
	}
	goto n
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	ii = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[214])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if ct == 0 {
		goto bx
	}
	ik = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	F = ik
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	cu = 178
	if F != 0 {
		goto bz
	}
	D = 0
	E = cu
	goto c
bx:
	il = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	F = il
	goto by
bz:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	im = m.G5
	if F == im {
		goto d
	}
	in = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[214])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if cy == 0 {
		goto bA
	}
	ip = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	p = ip
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto bC
	}
	D = 0
	E = cu
	goto c
d:
	jx = m.G12
	if A == jx {
		goto al
	}
	jy = m.G11
	if A == jy {
		goto al
	}
	jz = m.G5
	if A != jz {
		goto bD
	}
al:
	jA = m.G12
	eo = base.B2i32(A == jA)
bE:
	if eo == 0 {
		goto bF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+87)))
	if jC&16 != 0 {
		goto bG
	}
bF:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	eq = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[215])))
	bL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[216])))
	jE = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jD, bL, jE)
	a = m.M
	if aB == ep {
		goto bH
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = er + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	V = aB
bJ:
	kj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[217])))
	kk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fP == 0 {
		goto bK
	}
	kl = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	v = kl
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	fQ = 183
	if v != 0 {
		goto bM
	}
	d = 0
	e = fQ
	goto a
bA:
	iq = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	p = iq
	goto bB
bC:
	ir = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[218])))
	if p != cz {
		goto bN
	}
	aQ = 1
w:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto am
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if aQ == cF {
		goto d
	}
	iw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[219])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if cH == 0 {
		goto bO
	}
	iy = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	t = iy
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto bQ
	}
	D = 0
	E = 179
	goto c
bN:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = m.G34
	if cA == is {
		it = *(*int32)(unsafe.Add(a, uint32(p)+8))
		aQ = it & 1
		goto w
	}
	iu = m.G33
	if cA == iu {
		lw = *(*float64)(unsafe.Add(a, uint32(p)+8))
		aQ = base.F64_eq(lw, float64(0))
		goto w
	}
	cB = 0
	iv = m.Env.PyObject_RichCompare(m, p, cz, int32(2))
	a = m.M
	cC = Fn9452(m, iv)
	a = m.M
	if cB <= cC {
		aQ = cC
		goto w
	}
	d = cB
	e = 178
	goto a
bO:
	iz = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	t = iz
	goto bP
bQ:
	iA = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[220])))
	G = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if G == 0 {
		goto bR
	}
	iB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(iB)+136))
	if cK != 0 {
		goto bS
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		f = G
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cL + 1
	f = G
an:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cN
	iE = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[221])))
	H = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if H == cN {
		goto bT
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = H
	cT = cQ
bW:
	iG = m.G21
	if cT == iG {
		goto bX
	}
	ax = I
	af = 0
	cY = b + 68
	cZ = -2147483648
bY:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ay = Fn9344(m, ax, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if af == c0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c5
	if ay == c5 {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bD = iH
bZ:
	J = *(*int32)(unsafe.Add(a, uint32(bD)))
	if J == 0 {
		goto b0
	}
	iI = m.G5
	if J != iI {
		goto b1
	}
b0:
	da = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if da != 0 {
		bD = da
		goto bZ
	}
	bE = 0
	aU = bE
	j = bE
	k = bE
b2:
	iK = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[222])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if de == 0 {
		goto b3
	}
	iM = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	h = iM
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iO = m.G34
	iP = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[223])))
	if df != iO {
		goto b5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bG&1 == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = ag
b8:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	iZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[222])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(i0)+76))
	if dp == dn {
		goto b9
	}
	i1 = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, ah)
	a = m.M
	dq = i1
ca:
	if dq < 0 {
		goto cb
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i3 = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < dt {
		goto cc
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = dt + 1
cc:
	du = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aU
	if aV == 0 {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dv {
		goto z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	i5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[224])))
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(i6)+64))
	if dC != 0 {
		goto cd
	}
	i7 = m.Env.PyObject_Call(m, f, dB, int32(0))
	a = m.M
	al = i7
at:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	if al == 0 {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	js = m.G5
	if 1073741823 < ei {
		o = js
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	jt = m.G5
	if ej != 0 {
		o = jt
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ju = m.G5
	o = ju
	goto b
C:
	d = 0
	e = 179
	goto a
bS:
	cM = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, G, t, cI)
	a = m.M
	if cM == 0 {
		goto C
	}
	f = cM
	goto an
bR:
	iC = m.G4
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	m.Env.PyErr_SetObject(m, iD, cJ)
	a = m.M
	goto C
y:
	bJ = 0
	bK = 179
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		d = bJ
		e = bK
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		d = bJ
		e = bK
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = bJ
	e = bK
	goto a
bT:
	jv = m.G4
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.Env.PyErr_SetObject(m, jw, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto y
bU:
	aR = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, H, t, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	if aR == 0 {
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	I = aR
	cT = iF
	goto bW
bX:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cU + 1
ce:
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cV {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cV + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ax = aT
	af = aS
	cY = b + 64
	cZ = 1
	goto bY
b1:
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db + 1
cg:
	bF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dc {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc + 1
ch:
	iJ = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aU = J
	j = bF
	k = iJ
	goto b2
b3:
	iN = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	h = iN
	goto b4
cd:
	jm = m.G1
	jn = m.Env.Py_EnterRecursiveCall(m, jm+12646)
	a = m.M
	if jn != 0 {
		goto aw
	}
	ef = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, f, dB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ef != 0 {
		al = ef
		goto at
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo != 0 {
		goto aw
	}
	jp = m.G1
	jq = m.G14
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+45831)
	a = m.M
aw:
	al = 0
	goto at
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dG {
		goto D
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dH
	if dH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	dI = m.G1
	Fn9351(m, dI+79488, 180, dI+3646)
	a = m.M
	Fn9457(m, az, b+104, b+108, b+96)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	L = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	if L == 0 {
		goto E
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(i8)+64))
	if dJ != 0 {
		goto ci
	}
	i9 = m.Env.PyObject_Call(m, f, L, int32(0))
	a = m.M
	q = i9
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	if q == dP {
		goto E
	}
	jg = m.G12
	if q == jg {
		goto aA
	}
	jh = m.G11
	if q == jh {
		goto aA
	}
	ji = m.G5
	if q != ji {
		goto cj
	}
aA:
	jj = m.G12
	bH = base.B2i32(q == jj)
ck:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto aB
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	if bH < 0 {
		goto E
	}
	if bH != 0 {
		goto cl
	}
	jl = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, jl, ai, aj, ak)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
E:
	dS = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aU
	if aY == 0 {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto G
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	aA = 0
	aZ = 179
	if k == aA {
		d = aA
		e = aZ
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		d = aA
		e = aZ
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		d = aA
		e = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = aA
	e = aZ
	goto a
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		aW = h
		goto aC
	}
	ah = K
	goto b8
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dh != 0 {
		goto cn
	}
	dk = dj
co:
	iY = m.Env.PyLong_FromLong(m, dk+1)
	a = m.M
	K = iY
	goto g
b5:
	iV = m.G33
	if df != iV {
		goto cp
	}
	lx = *(*float64)(unsafe.Add(a, uint32(h)+8))
	iW = m.Env.PyFloat_FromDouble(m, base.F64_add(lx, float64(1)))
	a = m.M
	K = iW
	goto g
b6:
	dh = bG & 2
	di = int32(uint32(bG) >> 3)
	if di == 1 {
		goto cm
	}
	if di != 2 {
		goto cq
	}
	ls = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hX = ls<<30 | lt
	if dh != 0 {
		goto cr
	}
	hY = hX
cs:
	iQ = m.Env.PyLong_FromLongLong(m, hY+1)
	a = m.M
	K = iQ
	goto g
cq:
	iR = m.G34
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+48))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	K = iU
	goto g
cr:
	hY = 0 - hX
	goto cs
cp:
	iX = m.Env.PyNumber_InPlaceAdd(m, h, ag)
	a = m.M
	K = iX
	goto g
cn:
	dk = 0 - dj
	goto co
b9:
	i2 = m.Env.PyObject_SetAttr(m, c, do, ah)
	a = m.M
	dq = i2
	goto ca
cb:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dD == 0 {
		goto f
	}
	aW = dD
	goto aC
cl:
	if ai == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	if aj == d1 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if ak == d4 {
		goto J
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aU
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	if a0 == d8 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if k == 0 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
ci:
	ja = m.G1
	jb = m.Env.Py_EnterRecursiveCall(m, ja+12646)
	a = m.M
	if jb != 0 {
		goto aD
	}
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, f, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dK != 0 {
		q = dK
		goto ax
	}
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto aD
	}
	jd = m.G1
	je = m.G14
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+45831)
	a = m.M
aD:
	q = 0
	goto ax
cj:
	jk = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bH = jk
	goto ck
bD:
	em = 0
	en = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if em <= en {
		eo = en
		goto bE
	}
	d = em
	e = 182
	goto a
bG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[215])))
	bN = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[225])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bN, jJ)
	a = m.M
	if aC == eu {
		goto ct
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ew + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	B = aC
cv:
	jN = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[226])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eA == 0 {
		goto cw
	}
	jP = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	N = jP
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if N != 0 {
		goto cy
	}
	D = 0
	E = 190
	goto c
bH:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto aE
	}
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, es, jG)
	a = m.M
	if jH != 0 {
		goto cz
	}
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	d = et
	e = 183
	goto a
aE:
	bM = Fn9354(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	if bM != 0 {
		V = bM
		goto bJ
	}
	d = 0
	e = 183
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ct:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto aF
	}
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, ex, jL)
	a = m.M
	if jM != 0 {
		goto cA
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	d = ey
	e = 190
	goto a
aF:
	bO = Fn9354(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	if bO != 0 {
		B = bO
		goto cv
	}
	d = 0
	e = 190
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cw:
	jQ = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	N = jQ
	goto cx
cy:
	jR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jS = m.G21
	if jR == jS {
		goto cB
	}
	aD = B
	eF = b + 68
	am = 0
	eG = -2147483646
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	l = Fn9344(m, aD, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if am == 0 {
		goto M
	}
	eH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if l != 0 {
		goto cD
	}
	d = 0
	e = 190
	goto a
cB:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eB + 1
cE:
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eC + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	aD = a2
	eF = b + 64
	am = a1
	eG = 3
	goto cC
cD:
	jT = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[219])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if eO == 0 {
		goto cG
	}
	jV = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	u = jV
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = 191
	if u == 0 {
		d = l
		e = C
		goto a
	}
	jX = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[220])))
	O = m.Env.X_PyType_Lookup(m, eP, eQ)
	a = m.M
	if O == 0 {
		goto cI
	}
	jY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jY)+136))
	if eR != 0 {
		goto cJ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		n = O
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eS + 1
	n = O
aJ:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eU
	j1 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[221])))
	P = m.Env.X_PyType_Lookup(m, eV, eW)
	a = m.M
	if P == eU {
		goto cK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+136))
	if eY != 0 {
		goto cL
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eZ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = P
	e0 = eX
cN:
	j3 = m.G21
	if e0 == j3 {
		goto cO
	}
	aE = Q
	an = 0
	e5 = b + 68
	e6 = -2147483648
cP:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aF = Fn9344(m, aE, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	if an == e7 {
		goto N
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e8 {
		goto N
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e9
	if e9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	if aF == fc {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto aL
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto aM
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bP = j4
cQ:
	R = *(*int32)(unsafe.Add(a, uint32(bP)))
	if R == 0 {
		goto cR
	}
	j5 = m.G5
	if R != j5 {
		goto cS
	}
cR:
	fh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if fh != 0 {
		bP = fh
		goto cQ
	}
	bQ = 0
	S = bQ
	T = bQ
	U = bQ
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a7 = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483645), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aN
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn
	if a7 == fn {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fo {
		goto aO
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fp
	if fp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aO:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fq
	if T == fq {
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if S == 0 {
		goto Q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ft {
		goto Q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fu
	if fu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if U == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[224])))
	a8 = Fn9387(m, n, ka)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fx {
		goto aP
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fy
	if fy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	if a8 == 0 {
		d = l
		e = C
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
S:
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		au = fL
		av = l
		goto ah
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	au = fN
	av = l
	goto ah
cG:
	jW = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	u = jW
	goto cH
cJ:
	eT = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, O, u, eP)
	a = m.M
	if eT == 0 {
		d = l
		e = C
		goto a
	}
	n = eT
	goto aJ
cI:
	jZ = m.G4
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetObject(m, j0, eQ)
	a = m.M
	d = l
	e = C
	goto a
cW:
	Fn9332(m, bS)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	Fn9332(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	Fn9332(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	Fn9469(m, a6, T, S, U)
	a = m.M
	goto S
O:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fJ {
		d = l
		e = C
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fK
	if fK != 0 {
		d = l
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = l
	e = C
	goto a
cK:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto O
cL:
	a3 = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, P, u, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	if a3 == 0 {
		goto O
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Q = a3
	e0 = j2
	goto cN
cO:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1 + 1
cX:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = e2 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aQ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	aE = a5
	an = a4
	e5 = b + 64
	e6 = 1
	goto cP
cS:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fi + 1
cZ:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fj + 1
c0:
	j6 = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = R
	T = bR
	U = j6
	goto cT
cV:
	fB = m.G1
	Fn9351(m, fB+79488, 192, fB+3646)
	a = m.M
	Fn9457(m, a6, b+104, b+100, b+96)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	ao = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao == 0 {
		goto T
	}
	z = Fn9387(m, n, ao)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fC {
		goto aR
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fD
	if fD != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	fE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG
	if z == fG {
		goto T
	}
	kb = m.G12
	if z == kb {
		goto aT
	}
	kc = m.G11
	if z == kc {
		goto aT
	}
	kd = m.G5
	if z != kd {
		goto c1
	}
aT:
	ke = m.G12
	bV = base.B2i32(z == ke)
c2:
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fH {
		goto aU
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fI
	if fI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if bV < 0 {
		goto T
	}
	if bV != 0 {
		goto cW
	}
	kg = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, kg, bS, bT, bU)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
T:
	Fn9469(m, a6, T, S, U)
	a = m.M
	d = l
	e = C
	goto a
c1:
	kf = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bV = kf
	goto c2
bK:
	km = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	v = km
	goto bL
bM:
	fR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fR {
		goto aV
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fS
	if fS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fT
	kn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ko = m.G21
	if kn == ko {
		goto c3
	}
	aG = v
	ap = fT
	fY = b + 68
	fZ = -2147483646
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kq
	aH = Fn9344(m, aG, fY, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if ap == 0 {
		goto U
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f0 {
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f1
	if f1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	if aH == f4 {
		d = aI
		e = fQ
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	kr = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[219])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if f8 == 0 {
		goto c5
	}
	kt = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, c, f7)
	a = m.M
	w = kt
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	r = 187
	if w == 0 {
		d = aI
		e = r
		goto a
	}
	kv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[220])))
	W = m.Env.X_PyType_Lookup(m, f9, ga)
	a = m.M
	if W == 0 {
		goto c7
	}
	kw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kw)+136))
	if gb != 0 {
		goto c8
	}
	gc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gc {
		g = W
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gc + 1
	g = W
aY:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	kx = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[221])))
	X = m.Env.X_PyType_Lookup(m, gf, gg)
	a = m.M
	if X == ge {
		goto c9
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+136))
	if gi != 0 {
		goto da
	}
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gj {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gj + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = X
	gk = gh
dc:
	kz = m.G21
	if gk == kz {
		goto dd
	}
	aJ = Y
	aq = 0
	gq = b + 68
	gr = -2147483648
de:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aK = Fn9344(m, aJ, gq, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if aq == gs {
		goto V
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		goto V
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gu
	if gu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gx
	if aK == gx {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bY = kA
df:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto dg
	}
	kB = m.G5
	if Z != kB {
		goto dh
	}
dg:
	gC = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gC != 0 {
		bY = gC
		goto df
	}
	bZ = 0
	aa = bZ
	x = bZ
	y = bZ
di:
	kD = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[222])))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if gG == 0 {
		goto dj
	}
	kF = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, c, gF)
	a = m.M
	i = kF
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	if i == 0 {
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kH = m.G34
	kI = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[223])))
	if gH != kH {
		goto dl
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b1&1 == 0 {
		goto dm
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gI {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gI + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = ar
do:
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto a2
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gO
	if gO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gP
	kS = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[222])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kT)+76))
	if gR == gP {
		goto dp
	}
	kU = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, c, gQ, as)
	a = m.M
	gS = kU
dq:
	if gS < 0 {
		goto dr
	}
	gT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gV
	if x == gV {
		goto X
	}
	gW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gW {
		goto X
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gX
	if gX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if aa == 0 {
		goto Y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gY {
		goto Y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gZ
	if gZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	if y == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto Z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g1
	if g1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	kW = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[224])))
	kX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(kX)+64))
	if g3 != 0 {
		goto ds
	}
	kY = m.Env.PyObject_Call(m, g, g2, int32(0))
	a = m.M
	at = kY
a4:
	hq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hq {
		goto a5
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hr
	if hr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	if at != 0 {
		goto dt
	}
	d = 0
	e = r
	goto a
c3:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fU + 1
du:
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fW {
		goto a6
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fX
	if fX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a6:
	aG = ba
	ap = a9
	fY = b + 64
	fZ = 3
	goto c4
c5:
	ku = m.Env.PyObject_GetAttr(m, c, f7)
	a = m.M
	w = ku
	goto c6
c7:
	ll = m.G4
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	m.Env.PyErr_SetObject(m, lm, ga)
	a = m.M
	d = aI
	e = r
	goto a
c8:
	gd = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, W, w, f9)
	a = m.M
	if gd == 0 {
		d = aI
		e = r
		goto a
	}
	g = gd
	goto aY
o:
	hw = m.G5
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < hx {
		o = hw
		goto b
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = hx + 1
	o = hy
	goto b
dw:
	Fn9332(m, b2)
	a = m.M
	Fn9332(m, b3)
	a = m.M
	Fn9332(m, b4)
	a = m.M
	Fn9469(m, be, x, aa, y)
	a = m.M
	goto o
W:
	b7 = 0
	hu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hu {
		d = b7
		e = r
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hv
	if hv != 0 {
		d = b7
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b7
	e = r
	goto a
c9:
	lj = m.G4
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetObject(m, lk, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto W
da:
	bb = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, X, w, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	if bb == 0 {
		goto W
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Y = bb
	gk = ky
	goto dc
dd:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gl + 1
dx:
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gm + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto a7
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	aJ = bd
	aq = bc
	gq = b + 64
	gr = 1
	goto de
dh:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gD + 1
dz:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gE {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gE + 1
dA:
	kC = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = Z
	x = b0
	y = kC
	goto di
dj:
	kG = m.Env.PyObject_GetAttr(m, c, gF)
	a = m.M
	i = kG
	goto dk
ds:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+12646)
	a = m.M
	if le != 0 {
		goto a8
	}
	hp = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, g, g2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hp != 0 {
		at = hp
		goto a4
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto a8
	}
	lg = m.G1
	lh = m.G14
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+45831)
	a = m.M
a8:
	at = 0
	goto a4
h:
	g8 = m.G1
	Fn9351(m, g8+79488, 188, g8+3646)
	a = m.M
	Fn9457(m, be, b+100, b+96, b+104)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	ac = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	if ac == 0 {
		goto aa
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(kZ)+64))
	if g9 != 0 {
		goto dB
	}
	k0 = m.Env.PyObject_Call(m, g, ac, int32(0))
	a = m.M
	s = k0
a9:
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ba
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hc
	if hc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ba:
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hf
	if s == hf {
		goto aa
	}
	k7 = m.G12
	if s == k7 {
		goto bc
	}
	k8 = m.G11
	if s == k8 {
		goto bc
	}
	k9 = m.G5
	if s != k9 {
		goto dC
	}
bc:
	la = m.G12
	b5 = base.B2i32(s == la)
dD:
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hg {
		goto bd
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hh
	if hh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bd:
	if b5 < 0 {
		goto aa
	}
	if b5 != 0 {
		goto dw
	}
	lc = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, lc, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
aa:
	hi = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = aa
	if bh == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ab:
	if x == 0 {
		goto ac
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hl {
		goto ac
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	if hm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aL = 0
	if y == aL {
		d = aL
		e = r
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hn {
		d = aL
		e = r
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ho
	if ho != 0 {
		d = aL
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = aL
	e = r
	goto a
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bg == 0 {
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g6 {
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g7
	if g7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		goto i
	}
	as = ab
	goto do
dE:
	gL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gJ != 0 {
		goto dF
	}
	gM = gL
dG:
	kR = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	ab = kR
	goto j
dl:
	kO = m.G33
	if gH != kO {
		goto dH
	}
	ly = *(*float64)(unsafe.Add(a, uint32(i)+8))
	kP = m.Env.PyFloat_FromDouble(m, base.F64_add(ly, float64(1)))
	a = m.M
	ab = kP
	goto j
dm:
	gJ = b1 & 2
	gK = int32(uint32(b1) >> 3)
	if gK == 1 {
		goto dE
	}
	if gK != 2 {
		goto dI
	}
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	lv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	hZ = lu<<30 | lv
	if gJ != 0 {
		goto dJ
	}
	h0 = hZ
dK:
	kJ = m.Env.PyLong_FromLongLong(m, h0+1)
	a = m.M
	ab = kJ
	goto j
dI:
	kK = m.G34
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+48))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, i, ar)
	a = m.M
	ab = kN
	goto j
dJ:
	h0 = 0 - hZ
	goto dK
dH:
	kQ = m.Env.PyNumber_InPlaceAdd(m, i, ar)
	a = m.M
	ab = kQ
	goto j
dF:
	gM = 0 - gL
	goto dG
dp:
	kV = m.Env.PyObject_SetAttr(m, c, gQ, as)
	a = m.M
	gS = kV
	goto dq
dr:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g4 {
		goto i
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g5
	if g5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto i
dB:
	k1 = m.G1
	k2 = m.Env.Py_EnterRecursiveCall(m, k1+12646)
	a = m.M
	if k2 != 0 {
		goto be
	}
	ha = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, g, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ha != 0 {
		s = ha
		goto a9
	}
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		goto be
	}
	k4 = m.G1
	k5 = m.G14
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	m.Env.PyErr_SetString(m, k6, k4+45831)
	a = m.M
be:
	s = 0
	goto a9
dC:
	lb = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b5 = lb
	goto dD
dt:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto o
}
func Fn10982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oi, b, ff, oj, gF, fg, fh, gG, fi, gH, fj, gI, fk, gJ, ok, ol int32
	var gK, om, gL, on, gM, c8, gN, c9, gO, da, oo, fl, op, fm, db, gP int32
	var gQ, dc, gR, fn, fo, fp, gS, fq, gT, oq, gU, or, gV, fr, dd, gW int32
	var aX, os, gX, gY, ot, ou, ov, k, T, gZ, l, g0, ow, g1, ox, fs int32
	var oy, aY, g2, g3, oz, oA, oB, oC, oD, g4, K, oE, oF, ft, fu, g5 int32
	var g6, g7, g8, an, aZ, g9, ha, hb, de, hc, hd, he, hf, oG, oH, hg int32
	var oI, hh, oJ, d, hi, oK, hj, oL, hk, oM, oN, ao, oO, oP, e, hl int32
	var hm, hn, ho, hp, U, oQ, oR, oS, oT, hq, hr, hs, ht, hu, ap, hv int32
	var hw, hx, A, oU, hy, oV, hz, oW, oX, B, oY, fv, hA, oZ, a0, fw int32
	var hB, fx, hC, hD, hE, hF, a1, hG, fy, fz, fA, o0, o1, fB, hH, o2 int32
	var o3, o4, o5, fC, hI, L, o6, o7, a2, hJ, df, a3, hK, hL, hM, hN int32
	var o8, hO, o9, fD, pa, a4, hP, hQ, pb, pc, pd, hR, N, pe, hS, pf int32
	var hT, pg, ph, G, hU, hV, hW, aq, hX, hY, pi, hZ, pj, h0, pk, pl int32
	var ar, C, pm, pn, fE, fF, h1, h2, h3, h4, h5, as, h6, a5, po, pp int32
	var dg, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, pq, fG, pr, a6, ii int32
	var ij, ps, pt, pu, ik, O, pv, il, pw, im, px, py, E, V, in, io int32
	var pz, ip, pA, iq, pB, pC, ae, ir, fH, a7, af, pD, pE, fI, fJ, is int32
	var it, iu, iv, iw, a8, at, ix, c, iy, iz, iA, iB, iC, iD, iE, iF int32
	var pF, pG, pH, pI, iG, iH, iI, iJ, iK, iL, pJ, pK, iM, f, iN, iO int32
	var iP, iQ, pL, pM, iR, g, iS, iT, a9, iU, iV, pN, pO, iW, h, iX int32
	var iY, dh, iZ, i0, pP, pQ, i1, i, i2, i3, fK, i4, i5, pR, pS, i6 int32
	var i7, pT, pU, i8, i9, ja, jb, pV, pW, jc, jd, je, pX, pY, jf, H int32
	var jg, jh, pZ, p0, p1, p2, ji, jj, ba, jk, jl, jm, jn, jo, jp, p3 int32
	var p4, jq, jr, js, jt, p5, ju, p6, jv, p7, p8, au, jw, p9, qa, j int32
	var jx, jy, jz, jA, fL, qb, jB, jC, jD, bb, jE, qc, qd, W, jF, jG int32
	var jH, jI, jJ, av, aw, jK, jL, jM, jN, qe, qf, ag, bc, jO, jP, jQ int32
	var qg, qh, ax, jR, jS, di, jT, jU, jV, jW, qi, qj, X, qk, jX, ql int32
	var jY, qm, qn, I, jZ, j0, qo, qp, bd, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, qq, qr, fM, fN, ka, kb, kc, kd, be, ke, fO, kf, qs, qt int32
	var dj, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, qu, qv, Y, qw, kq int32
	var qx, kr, qy, qz, P, ks, kt, qA, qB, fP, fQ, ku, kv, kw, kx, fR int32
	var bf, ky, kz, kA, kB, kC, n, qC, qD, Z, qE, kD, qF, kE, qG, qH int32
	var D, kF, kG, kH, qI, qJ, qK, kI, aa, bg, dk, qL, qM, qN, ah, dl int32
	var qO, qP, ab, qQ, kJ, qR, kK, qS, qT, J, kL, kM, kN, qU, qV, qW int32
	var bh, qX, qY, fS, fT, kO, kP, kQ, kR, bi, fU, kS, kT, ay, kU, kV int32
	var kW, kX, kY, qZ, q0, fV, fW, kZ, k0, k1, k2, dm, k3, k4, az, q1 int32
	var q2, ai, k5, aj, k6, k7, k8, k9, la, lb, lc, ld, le, lf, bj, lg int32
	var lh, li, lj, lk, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, q3, q4, ac, q5, ll, q6, lm, q7, q8, F, ln, lo, q9, ra int32
	var ad, rb, lp, rc, lq, rd, re, Q, lr, ls, lt, rf, rg, gb, gc, lu int32
	var lv, lw, lx, bk, gd, ly, lz, bl, lA, lB, rh, ri, ge, gf, lC, lD int32
	var lE, lF, gg, lG, lH, bm, lI, lJ, lK, lL, lM, lN, dn, do, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, gh, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, dp, dq, dr, aA, aB, mx, aC, aD int32
	var my, mz, mA, aE, aF, ds, ak, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var mB, mC, mD, mE, bn, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, gi, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var nk, nl, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, al, bU, bV, bW, nm, nn, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, no, np, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, nq int32
	var nr, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, ns, nt, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, nu, nv, am, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, nw, nx, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ny, nz, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, nA, gC int32
	var gD, nB, nC, nD, aW, gE, R, o, p, q, r, s, t, u, v, w int32
	var x, y, z, nE, cW, cX, cY, S, e5, cZ, c0, c1, c2, c3, c4, c5 int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var nV, nW, nX, nY, e6, nZ, n0, e7, n1, n2, e8, n3, n4, e9, n5, n6 int32
	var n7, fa, rj, rk, rl, fb, n8, n9, fc, oa, ob, fd, oc, od, fe, oe int32
	var of, og, c6, c7 int32
	var oh, rm, rn int64
	_, _, _ = os, ov, rl
	oi = m.G0
	b = oi - 112
	m.G0 = b
	oh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oh
	ff = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oj
	rm = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rn
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto U
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg < 0 {
		goto o
	}
	if fg == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 13199
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 24961
	os = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	gX = aX + 7248
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	if l2 < 2 {
		goto bE
	}
	gY = 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	ot = m.G10
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, aX+94797, b)
	a = m.M
g:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fc == 0 {
		goto p
	}
	oa = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oa {
		goto p
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ob
	if ob != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
p:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fd == 0 {
		goto q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oc {
		goto q
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = od
	if od != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
q:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fe == 0 {
		goto r
	}
	oe = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oe {
		goto r
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = of
	if of != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
r:
	og = m.G1
	Fn10900(m, og+12905, 31, og+926)
	a = m.M
	c6 = 0
	c7 = b
h:
	m.G0 = c7 + 112
	return c6
o:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fb == 0 {
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < n8 {
		goto g
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n9
	if n9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fa + 13199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fa + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa + 24961
	rj = m.G10
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_Format(m, rk, fa+94797, b+32)
	a = m.M
	goto o
d:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = g0 + 1
bG:
	ow = m.G5
	if T != ow {
		d = T
		goto s
	}
	g1 = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[232])))
	fs = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[233])))
	oy = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ox, fs, oy)
	a = m.M
	if aY == 0 {
		goto bH
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g2 {
		K = aY
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g2 + 1
	K = aY
aa:
	oE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oF = m.G21
	if oE == oF {
		goto bI
	}
	an = 0
	aZ = K
	g9 = b + 84
	ha = -2147483648
bJ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	de = Fn10892(m, aZ, g9, ha)
	a = m.M
	if an == hb {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	he = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	oG = m.G5
	if de == 0 {
		gE = oG
		goto u
	}
	oH = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < hg {
		d = de
		goto s
	}
	oI = m.G5
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = hh
	if hh != 0 {
		d = de
		goto s
	}
	oJ = m.G5
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
	d = de
s:
	hi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hi + 1
bK:
	oK = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[234])))
	oL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if hk == 0 {
		goto bL
	}
	oM = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l, hj)
	a = m.M
	ao = oM
bM:
	if ao != 0 {
		goto bN
	}
	hU = 0
	hV = k
	hW = 44
bO:
	aq = 0
	j1 = aq
	j2 = hU
	j3 = hV
	j4 = hW
	j5 = aq
	j6 = aq
	j7 = aq
	j8 = aq
	j9 = aq
bP:
	lQ = j1
	lR = j2
	lS = j3
	lT = 0
	lU = j4
	lV = j5
	lW = j6
	lX = j7
	lY = j8
	lZ = j9
bQ:
	l4 = lQ
	l5 = lR
	l6 = lS
	l7 = 0
	l8 = lT
	l9 = lU
	ma = lV
	mb = lW
	mc = lX
	md = lY
	me = lZ
bR:
	gh = 0
	mf = l4
	mg = l5
	mh = l6
	mi = b
	mj = d
	mk = l7
	ml = gh
	mm = l8
	mn = l9
	mo = ma
	mp = mb
	mq = mc
	mr = md
	ms = me
	mt = gh
	mu = gh
bS:
	mv = 0
	dC = mv
	dD = mf
	dE = mg
	dF = mh
	dG = mi
	dH = mj
	dI = mk
	dJ = ml
	dK = mm
	dL = mn
	dM = mo
	dN = mp
	dO = mq
	dP = mr
	dQ = ms
	dR = mt
	dS = mv
	dT = mu
bT:
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	bX = dC
	bY = dD
	bZ = dE
	b0 = dG
	b1 = dH
	b2 = dI
	b3 = dJ
	b4 = dK
	b5 = dL
	b6 = dM
	b7 = dN
	b8 = dO
	b9 = dP
	ca = dQ
	cb = dR
	cc = dS
	cd = dT
v:
	if b3 == 0 {
		ce = bX
		cf = bY
		cg = bZ
		ch = b0
		ci = b1
		cj = b2
		ck = b4
		cl = b5
		cm = b6
		cn = b7
		co = b8
		cp = b9
		cq = ca
		cr = cb
		cs = cc
		ct = cd
		goto w
	}
	dU = bX
	dV = bY
	dW = bZ
	dX = b0
	dY = b1
	dZ = b2
	d0 = b3
	d1 = b4
	d2 = b5
	d3 = b6
	d4 = b7
	d5 = b8
	d6 = b9
	d7 = ca
	d8 = cb
	d9 = cc
	ea = cd
bU:
	nq = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nq {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nr
	if nr != 0 {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	ce = dU
	cf = dV
	cg = dW
	ch = dX
	ci = dY
	cj = dZ
	ck = d1
	cl = d2
	cm = d3
	cn = d4
	co = d5
	cp = d6
	cq = d7
	cr = d8
	cs = d9
	ct = ea
w:
	if ct == 0 {
		cu = ce
		cv = cf
		cw = cg
		cx = ch
		cy = ci
		cz = cj
		cA = ck
		cB = cl
		cC = cm
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		goto x
	}
	eb = ce
	ec = cf
	ed = cg
	ee = ch
	ef = ci
	eg = cj
	eh = ck
	ei = cl
	ej = cm
	ek = cn
	el = co
	em = cp
	en = cq
	eo = cr
	ep = cs
	eq = ct
bV:
	ns = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ns {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = nt
	if nt != 0 {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cu = eb
	cv = ec
	cw = ed
	cx = ee
	cy = ef
	cz = eg
	cA = eh
	cB = ei
	cC = ej
	cD = ek
	cE = el
	cF = em
	cG = en
	cH = eo
	cI = ep
x:
	if cH == 0 {
		am = cu
		cJ = cv
		cK = cw
		cL = cx
		cM = cy
		cN = cz
		cO = cA
		cP = cB
		cQ = cC
		cR = cD
		cS = cE
		cT = cF
		cU = cG
		cV = cI
		goto y
	}
	er = cu
	es = cv
	et = cw
	eu = cx
	ev = cy
	ew = cz
	ex = cA
	ey = cB
	ez = cC
	eA = cD
	eB = cE
	eC = cF
	eD = cG
	eE = cH
	eF = cI
bW:
	nu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < nu {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = nv
	if nv != 0 {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	am = er
	cJ = es
	cK = et
	cL = eu
	cM = ev
	cN = ew
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eB
	cT = eC
	cU = eD
	cV = eF
y:
	if am == 0 {
		goto z
	}
	nw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nw {
		goto z
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nx
	if nx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if cV == 0 {
		eT = cJ
		eU = cK
		eV = cL
		eW = cM
		eX = cN
		eY = cO
		eZ = cP
		e0 = cQ
		e1 = cR
		e2 = cS
		e3 = cT
		e4 = cU
		goto A
	}
	eG = cJ
	eH = cK
	eI = cL
	eJ = cM
	eK = cN
	eL = cO
	eM = cP
	eN = cQ
	eO = cR
	eP = cS
	eQ = cT
	eR = cU
	eS = cV
bX:
	ny = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ny {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nz
	if nz != 0 {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
A:
	o = eT
	p = eU
	q = eV
	r = eW
	s = eX
	t = eY
	u = eZ
	v = e0
	w = e1
	x = e2
	y = e3
	z = e4
a:
	nE = m.G1
	Fn10900(m, nE+12905, u, nE+926)
	a = m.M
	cW = o
	cX = p
	cY = 0
	S = q
	e5 = r
	cZ = s
	c0 = t
	c1 = v
	c2 = w
	c3 = x
	c4 = y
	c5 = z
bY:
	if cX == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
B:
	if cW == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
C:
	if c5 == 0 {
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nJ {
		goto D
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nK
	if nK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
D:
	if c4 == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nL {
		goto E
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nM
	if nM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
E:
	if c3 == 0 {
		goto F
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nN {
		goto F
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nO
	if nO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	if c2 == 0 {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nP {
		goto G
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nQ
	if nQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
G:
	if c1 == 0 {
		goto H
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nR {
		goto H
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nS
	if nS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
H:
	if c0 == 0 {
		goto I
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nT {
		goto I
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nU
	if nU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
I:
	if cZ == 0 {
		goto J
	}
	nV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nV {
		goto J
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nW
	if nW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
J:
	nX = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nX {
		goto ac
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = nY
	if nY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if e6 == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
K:
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+68))
	if e7 == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if e8 == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
M:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if e9 == 0 {
		c6 = cY
		c7 = S
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < n5 {
		c6 = cY
		c7 = S
		goto h
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = n6
	if n6 != 0 {
		c6 = cY
		c7 = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	c6 = cY
	c7 = S
	goto h
U:
	fm = 0
	switch l2 + -2 {
	case 0:
		fn = fm
		fo = fm
		goto ad
	case 1:
		gQ = fm
		goto ae
	case 2:
		goto bZ
	default:
		goto bB
	}
V:
	ok = m.G1
	ol = Fn10983(m, l3, l1+l2<<2, b+80, b+64, l2, fg, ok+13199)
	a = m.M
	if ol < 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gK != 0 {
		c8 = gK
		goto b0
	}
	om = m.G5
	gL = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < gL {
		goto b1
	}
	on = m.G5
	*(*int32)(unsafe.Add(a, uint32(on))) = gL + 1
b1:
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	c8 = gM
b0:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gN != 0 {
		da = gN
		goto b2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gO + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = c9
b2:
	if 1 < uint32(l2) {
		k = da
		T = c8
		goto d
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if oo == 0 {
		n7 = l2
		goto Z
	}
	fl = l2 + 1
	if fl == 2 {
		k = da
		T = c8
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(b+64+fl<<2)))
	if op == 0 {
		n7 = fl
		goto Z
	}
	k = da
	T = c8
	goto d
W:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < gJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = gJ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	goto V
X:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < gI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = gI + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	goto W
Y:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = gH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fi
	goto X
bA:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < gG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = gG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	goto Y
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < gS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = gS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < gT {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = gT + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fq
	if fo != 0 {
		fr = fo
		goto ca
	}
	oq = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < gU {
		goto cb
	}
	or = m.G5
	*(*int32)(unsafe.Add(a, uint32(or))) = gU + 1
cb:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	fr = gV
ca:
	if fn != 0 {
		k = fn
		T = fr
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	k = dd
	T = fr
	goto d
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gR {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gR + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	fn = gQ
	fo = dc
	goto ad
bZ:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gP + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	gQ = db
	goto ae
bC:
	gX = aX + 7675
	goto bD
bE:
	gY = 2
	goto bF
u:
	R = 0
	o = R
	p = R
	q = b
	r = gE
	s = R
	t = R
	u = 42
	v = R
	w = R
	x = R
	y = R
	z = R
	goto a
bH:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cf
	}
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.G5
	oC = m.Env.PyErr_GivenExceptionMatches(m, g3, oA)
	a = m.M
	if oC == 0 {
		gE = oB
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	oD = m.G5
	g4 = Fn10903(m, fs)
	a = m.M
	if g4 == 0 {
		gE = oD
		goto u
	}
	K = g4
	goto aa
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < g5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = g5 + 1
cg:
	g6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < g6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = g6 + 1
ch:
	g7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g7 {
		goto af
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g8
	if g8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	an = fu
	aZ = ft
	g9 = b + 80
	ha = 1
	goto bJ
bL:
	oN = m.Env.PyObject_GetAttr(m, l, hj)
	a = m.M
	ao = oN
	goto bM
ag:
	aW = 0
	o = aW
	p = e
	q = b
	r = d
	s = nB
	t = nC
	u = nD
	v = aW
	w = aW
	x = aW
	y = aW
	z = aW
	goto a
N:
	nB = gC
	nC = 0
	nD = gD
	goto ag
ah:
	gC = nA
	gD = 49
	goto N
ai:
	gB = 0
	if gm == gB {
		bX = gj
		bY = gk
		bZ = gl
		b0 = gn
		b1 = gp
		b2 = gB
		b3 = gq
		b4 = gr
		b5 = gs
		b6 = gt
		b7 = gu
		b8 = gv
		b9 = gw
		ca = gx
		cb = gy
		cc = gz
		cd = gA
		goto v
	}
	dC = gj
	dD = gk
	dE = gl
	dF = gm
	dG = gn
	dH = gp
	dI = gB
	dJ = gq
	dK = gr
	dL = gs
	dM = gt
	dN = gu
	dO = gv
	dP = gw
	dQ = gx
	dR = gy
	dS = gz
	dT = gA
	goto bT
e:
	nm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nm {
		goto aj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nn
	if nn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	gj = bL
	gk = bG
	gl = bH
	gm = bI
	gn = bJ
	gp = bK
	gq = bM
	gr = bN
	gs = bO
	gt = bP
	gu = bQ
	gv = bR
	gw = bS
	gx = bT
	gy = bU
	gz = bV
	gA = bW
	goto ai
f:
	bF = 0
	if aT == bF {
		gj = bF
		gk = aG
		gl = aH
		gm = aI
		gn = aJ
		gp = aK
		gq = aL
		gr = aM
		gs = aN
		gt = aO
		gu = aP
		gv = aQ
		gw = aR
		gx = aS
		gy = aU
		gz = bF
		gA = aV
		goto ai
	}
	bG = aG
	bH = aH
	bI = aI
	bJ = aJ
	bK = aK
	bL = bF
	bM = aL
	bN = aM
	bO = aN
	bP = aO
	bQ = aP
	bR = aQ
	bS = aR
	bT = aS
	al = aT
	bU = aU
	bV = bF
	bW = aV
	goto e
O:
	nk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nk {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nl
	if nl != 0 {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = bo
	aH = bp
	aI = bq
	aJ = br
	aK = bs
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto f
ak:
	gi = 0
	bo = m6
	bp = m7
	bq = m8
	br = m9
	bs = na
	bt = nb
	bu = gi
	bv = nc
	bw = nd
	bx = ne
	by = nf
	bz = ng
	bA = nh
	bB = ni
	bC = nj
	bD = gi
	bE = gi
	goto O
al:
	m6 = mW
	m7 = e
	m8 = 0
	m9 = b
	na = d
	nb = mX
	nc = mY
	nd = mZ
	ne = m0
	nf = m1
	ng = m2
	nh = m3
	ni = m4
	nj = m5
	goto ak
am:
	mW = mN
	mX = mO
	mY = mP
	mZ = mQ
	m0 = mR
	m1 = mS
	m2 = mT
	m3 = mU
	m4 = mV
	m5 = 0
	goto al
an:
	mN = mF
	mO = mG
	mP = 0
	mQ = mH
	mR = mI
	mS = mJ
	mT = mK
	mU = mL
	mV = mM
	goto am
ao:
	bn = 0
	mF = mC
	mG = mD
	mH = mE
	mI = bn
	mJ = bn
	mK = bn
	mL = bn
	mM = bn
	goto an
ap:
	mC = 0
	mD = mB
	mE = 49
	goto ao
P:
	gC = 0
	gD = 50
	goto N
i:
	cW = dt
	cX = e
	cY = du
	S = b
	e5 = d
	cZ = dv
	c0 = dw
	c1 = dx
	c2 = dy
	c3 = dz
	c4 = dA
	c5 = dB
	goto bY
j:
	ak = 0
	dt = ak
	du = d
	dv = ds
	dw = ak
	dx = ak
	dy = ak
	dz = ak
	dA = ak
	dB = ak
	goto i
Q:
	gC = 0
	gD = 56
	goto N
aq:
	aF = 0
	dt = c
	du = d
	dv = 0
	dw = aF
	dx = aF
	dy = aF
	dz = aF
	dA = aF
	dB = aF
	goto i
ar:
	aE = 0
	o = c
	p = e
	q = b
	r = d
	s = mz
	t = aE
	u = mA
	v = aE
	w = aE
	x = aE
	y = aE
	z = aE
	goto a
b:
	my = 0
	o = c
	p = e
	q = b
	r = d
	s = aC
	t = my
	u = aD
	v = my
	w = i
	x = h
	y = g
	z = f
	goto a
c:
	mx = 0
	dt = c
	du = d
	dv = aB
	dw = mx
	dx = mx
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
k:
	aA = 0
	bG = c
	bH = e
	bI = aA
	bJ = b
	bK = d
	bL = aA
	bM = aA
	bN = aA
	bO = dp
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = dq
	bU = aA
	bV = dr
	bW = aA
	goto e
as:
	mw = 0
	o = c
	p = e
	q = b
	r = d
	s = mw
	t = mw
	u = 82
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
at:
	lP = 0
	o = c
	p = e
	q = b
	r = d
	s = lP
	t = lP
	u = 88
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
l:
	lO = 0
	bG = c
	bH = e
	bI = aa
	bJ = b
	bK = d
	bL = dn
	bM = ah
	bN = n
	bO = 94
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = D
	bU = lO
	bV = do
	bW = lO
	goto e
ci:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[235])))
	ac = Fn10891(m, q4)
	a = m.M
	if ac == 0 {
		goto au
	}
	q5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[236])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if lm == 0 {
		goto cj
	}
	q7 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ac, ll)
	a = m.M
	F = q7
ck:
	if F != 0 {
		goto cl
	}
	eG = c
	eH = e
	eI = b
	eJ = d
	eK = aj
	eL = n
	eM = 97
	eN = j
	eO = i
	eP = h
	eQ = g
	eR = f
	eS = ac
	goto bX
av:
	ga = 0
	if fZ == ga {
		aG = fX
		aH = e
		aI = fY
		aJ = b
		aK = d
		aL = f0
		aM = f1
		aN = f2
		aO = f3
		aP = f4
		aQ = f5
		aR = f6
		aS = f7
		aT = f8
		aU = f9
		aV = ga
		goto f
	}
	bo = fX
	bp = e
	bq = fY
	br = b
	bs = d
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	bx = f3
	by = f4
	bz = f5
	bA = f6
	bB = f7
	bC = f8
	bD = f9
	bE = ga
	goto O
m:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[235])))
	Z = Fn10891(m, qD)
	a = m.M
	if Z != 0 {
		goto cm
	}
	o = c
	p = e
	q = b
	r = d
	s = fL
	t = n
	u = 90
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cn:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[237])))
	Y = Fn10891(m, qv)
	a = m.M
	if Y == 0 {
		goto at
	}
	qw = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[238])))
	qx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if kr == 0 {
		goto co
	}
	qy = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, Y, kq)
	a = m.M
	P = qy
cp:
	if P != 0 {
		goto cq
	}
	dp = 88
	dq = Y
	dr = 0
	goto k
aw:
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = ko + 1
	n = kp
	goto m
cr:
	qq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qr = m.G21
	if qq == qr {
		goto cs
	}
	be = I
	ke = b + 84
	fO = 0
	kf = -2147483646
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fO
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qt
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	dj = Fn10892(m, be, ke, kf)
	a = m.M
	Fn10880(m, fO)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kg {
		goto ax
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kh
	if kh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ax:
	ki = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ki {
		goto ay
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kj
	if kj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	if dj == 0 {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kk {
		goto az
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kl
	if kl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
az:
	km = m.G5
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= kn {
		n = km
		goto m
	}
	ko = kn
	goto aw
cu:
	pq = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[240])))
	pr = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fG, pr)
	a = m.M
	if a6 == 0 {
		goto cv
	}
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		O = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ii + 1
	O = a6
aA:
	pv = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[241])))
	pw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if im == 0 {
		goto cw
	}
	px = m.T0[im].(func(*base.Module, int32, int32) int32)(m, O, il)
	a = m.M
	E = px
cx:
	if E != 0 {
		goto cy
	}
	V = 0
	l4 = V
	l5 = e
	l6 = O
	l7 = V
	l8 = V
	l9 = 56
	ma = V
	mb = V
	mc = V
	md = V
	me = V
	goto bR
cz:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		goto aB
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	pi = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[242])))
	pj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if h0 == 0 {
		goto cA
	}
	pk = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l, hZ)
	a = m.M
	ar = pk
cB:
	if ar != 0 {
		goto cC
	}
	C = 0
	dU = C
	dV = C
	dW = e
	dX = b
	dY = d
	dZ = C
	d0 = G
	d1 = C
	d2 = 52
	d3 = C
	d4 = C
	d5 = C
	d6 = C
	d7 = C
	d8 = C
	d9 = C
	ea = C
	goto bU
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, oP, b+80, int32(-2147483645), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto aC
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	hn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hn {
		goto aD
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ho
	if ho != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	hp = 0
	if e == 0 {
		U = 0
		o = U
		p = U
		q = b
		r = d
		s = hp
		t = U
		u = 44
		v = U
		w = U
		x = U
		y = U
		z = U
		goto a
	}
	oQ = m.G12
	if e == oQ {
		goto aE
	}
	oR = m.G11
	if e == oR {
		goto aE
	}
	oS = m.G5
	if e != oS {
		goto cD
	}
aE:
	oT = m.G12
	hs = base.B2i32(e == oT)
cE:
	if hs != 0 {
		goto cF
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ds = ht
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ds = ht
	goto j
cD:
	hq = 0
	hr = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hq <= hr {
		hs = hr
		goto cE
	}
	nB = 0
	nC = hq
	nD = 46
	goto ag
cF:
	ap = Fn10984(m, e)
	a = m.M
	if ap == 0 {
		nA = hp
		goto ah
	}
	hv = m.Env.PyObject_Size(m, ap)
	a = m.M
	if hv == -1 {
		mB = ap
		goto ap
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	A = m.Env.PyLong_FromSsize_t(m, hv)
	a = m.M
	if A == 0 {
		nA = 0
		goto ah
	}
	oU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[242])))
	oV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if hz == 0 {
		goto cG
	}
	oW = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, l, hy)
	a = m.M
	B = oW
cH:
	if B == 0 {
		mB = A
		goto ap
	}
	oY = m.G5
	if A == oY {
		goto aG
	}
	fv = 0
	if A == B {
		a3 = fv
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oZ = m.G34
	if hA != oZ {
		goto cI
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a0 != fw {
		goto cJ
	}
	a1 = int32(uint32(a0) >> 3)
cK:
	if a1 == 0 {
		a3 = fv
		goto n
	}
	if a1 == 1 {
		goto cL
	}
	hG = a1<<2 + 8
	fy = a1
	fz = A + hG
	fA = B + hG
cM:
	o0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	o1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = o0 - o1
	if uint32(fy) < 2 {
		a2 = fB
		goto aH
	}
	hH = -4
	if fB == 0 {
		fy = fy + -1
		fz = fz + hH
		fA = fA + hH
		goto cM
	}
	a2 = fB
aH:
	if a2 == 0 {
		a3 = fv
		goto n
	}
	if a0&2 != 0 {
		goto cN
	}
	hJ = a2
cO:
	df = hJ
R:
	a3 = base.B2i32(0 < df)
n:
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hK {
		goto aI
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	if hL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	hM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hM {
		goto aJ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hN
	if hN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	o8 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[232])))
	if a3 == 0 {
		goto cu
	}
	o9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[244])))
	pa = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fD, pa)
	a = m.M
	if a4 == 0 {
		goto cP
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		N = a4
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hP + 1
	N = a4
aK:
	pe = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[245])))
	pf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if hT == 0 {
		goto cQ
	}
	pg = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	G = pg
cR:
	if G != 0 {
		goto cz
	}
	hU = e
	hV = N
	hW = 50
	goto bO
cG:
	oX = m.Env.PyObject_GetAttr(m, l, hy)
	a = m.M
	B = oX
	goto cH
cL:
	o6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = o6 - o7
	goto aH
aL:
	hI = 0
	if hI <= fC {
		a3 = fC
		goto n
	}
	L = 0
	fX = L
	fY = L
	fZ = A
	f0 = L
	f1 = L
	f2 = 49
	f3 = L
	f4 = L
	f5 = L
	f6 = L
	f7 = L
	f8 = B
	f9 = hI
	goto av
aG:
	o4 = m.Env.PyObject_RichCompare(m, A, B, int32(4))
	a = m.M
	o5 = Fn10986(m, o4)
	a = m.M
	fC = o5
	goto aL
cI:
	o2 = m.G33
	if hA != o2 {
		goto aG
	}
	o3 = Fn10985(m, A, B)
	a = m.M
	fC = o3
	goto aL
cJ:
	hB = 3
	fx = a0 & hB
	hC = fw & hB
	if !(uint32(fx) <= uint32(hC)) {
		df = -1
		goto R
	}
	if !(uint32(hC) <= uint32(fx)) {
		df = 1
		goto R
	}
	hD = 3
	hE = int32(uint32(a0) >> (uint(hD) % 32))
	hF = (hE - int32(uint32(fw)>>(uint(hD)%32))) * (1 - fx)
	if hF != 0 {
		df = hF
		goto R
	}
	a1 = hE
	goto cK
cN:
	hJ = 0 - a2
	goto cO
cP:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto cS
	}
	pb = m.G15
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, hQ, pc)
	a = m.M
	if pd == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	hR = Fn10903(m, fD)
	a = m.M
	if hR == 0 {
		goto P
	}
	N = hR
	goto aK
cQ:
	ph = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	G = ph
	goto cR
cA:
	pl = m.Env.PyObject_GetAttr(m, l, hZ)
	a = m.M
	ar = pl
	goto cB
cC:
	pm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pn = m.G21
	if pm == pn {
		goto cT
	}
	h5 = b + 84
	as = 0
	h6 = -2147483646
	a5 = G
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pp
	dg = Fn10892(m, a5, h5, h6)
	a = m.M
	if as == 0 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto aM
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	ib = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	if dg == 0 {
		goto P
	}
	id = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < id {
		goto aO
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ie
	if ie != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aO:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		ds = ig
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
	ds = ig
	goto j
cT:
	fE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < h1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = h1 + 1
cV:
	h2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < h2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = h2 + 1
cW:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h3 {
		goto aP
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h4
	if h4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	h5 = b + 80
	as = fF
	h6 = 3
	a5 = fE
	goto cU
cv:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto cX
	}
	ps = m.G15
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, ij, pt)
	a = m.M
	if pu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	ik = Fn10903(m, fG)
	a = m.M
	if ik == 0 {
		goto Q
	}
	O = ik
	goto aA
cw:
	py = m.Env.PyObject_GetAttr(m, O, il)
	a = m.M
	E = py
	goto cx
cy:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto aQ
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	pz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[247])))
	pA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iq == 0 {
		goto cY
	}
	pB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, l, ip)
	a = m.M
	ae = pB
cZ:
	ir = 56
	fH = 0
	if ae == fH {
		mC = fH
		mD = E
		mE = ir
		goto ao
	}
	a7 = Fn10984(m, e)
	a = m.M
	if a7 != 0 {
		goto c0
	}
	af = 0
	m6 = fH
	m7 = e
	m8 = ae
	m9 = b
	na = d
	nb = E
	nc = af
	nd = ir
	ne = af
	nf = af
	ng = af
	nh = af
	ni = af
	nj = af
	goto ak
cY:
	pC = m.Env.PyObject_GetAttr(m, l, ip)
	a = m.M
	ae = pC
	goto cZ
c0:
	pD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pE = m.G21
	if pD == pE {
		goto c1
	}
	iw = b + 84
	a8 = E
	at = 0
	ix = -2147483646
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	c = Fn10892(m, a8, iw, ix)
	a = m.M
	if at == 0 {
		goto T
	}
	iy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iy {
		goto T
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iz
	if iz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	iA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iA {
		goto aR
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iB
	if iB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	iC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iC {
		goto aS
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iD
	if iD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	iE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iE {
		goto aT
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iF
	if iF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aT:
	if c == 0 {
		goto Q
	}
	pF = m.G12
	if c == pF {
		goto aU
	}
	pG = m.G11
	if c == pG {
		goto aU
	}
	pH = m.G5
	if c != pH {
		goto c3
	}
aU:
	pI = m.G12
	iI = base.B2i32(c == pI)
c4:
	if iI != 0 {
		goto c5
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ + 1
	goto aq
c1:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	is = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < it {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = it + 1
c7:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	iw = b + 80
	a8 = fI
	at = fJ
	ix = 3
	goto c2
c3:
	iG = 0
	iH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iG <= iH {
		iI = iH
		goto c4
	}
	mz = iG
	mA = 57
	goto ar
c5:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
c8:
	iL = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iM = 0
	f = m.Env.PyObject_VectorcallMethod(m, pK, b+80, int32(-2147483646), iM)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iN {
		goto aW
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	if iO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	if f == 0 {
		mz = iM
		mA = 60
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iP {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iP + 1
c9:
	iQ = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iR = 0
	g = m.Env.PyObject_VectorcallMethod(m, pM, b+80, int32(-2147483646), iR)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if g == 0 {
		a9 = 0
		o = c
		p = e
		q = b
		r = d
		s = iR
		t = a9
		u = 61
		v = a9
		w = a9
		x = a9
		y = a9
		z = f
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iU + 1
da:
	iV = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iW = 0
	h = m.Env.PyObject_VectorcallMethod(m, pO, b+80, int32(-2147483646), iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if h == 0 {
		dh = 0
		o = c
		p = e
		q = b
		r = d
		s = iW
		t = dh
		u = 62
		v = dh
		w = dh
		x = dh
		y = g
		z = f
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
db:
	i0 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	i1 = 0
	i = m.Env.PyObject_VectorcallMethod(m, pQ, b+80, int32(-2147483646), i1)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	if i == 0 {
		fK = 0
		o = c
		p = e
		q = b
		r = d
		s = i1
		t = fK
		u = 63
		v = fK
		w = fK
		x = h
		y = g
		z = f
		goto a
	}
	i4 = 0
	i5 = 65
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[253])))
	i6 = Fn10987(m, g, pS)
	a = m.M
	if i6 < i4 {
		aC = i4
		aD = i5
		goto b
	}
	if i6 != 0 {
		goto dc
	}
	i7 = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[254])))
	i8 = Fn10987(m, h, pU)
	a = m.M
	if i8 < i7 {
		aC = i7
		aD = i5
		goto b
	}
	if i8 == 0 {
		goto dd
	}
dc:
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		aB = i9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
	aB = i9
	goto c
dd:
	jb = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[255])))
	jc = Fn10987(m, f, pW)
	a = m.M
	if !(jb <= jc) {
		aC = jb
		aD = 68
		goto b
	}
	if jc == 0 {
		goto a0
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
de:
	je = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	jf = 0
	H = m.Env.PyObject_VectorcallMethod(m, pY, b+80, int32(-2147483646), jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jg {
		goto a1
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jh
	if jh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if H != 0 {
		goto df
	}
	aC = jf
	aD = 69
	goto b
a0:
	jp = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[257])))
	jq = Fn10987(m, f, p4)
	a = m.M
	if jp <= jq {
		goto dg
	}
	aC = jp
	aD = 71
	goto b
df:
	pZ = m.G12
	if H == pZ {
		goto a2
	}
	p0 = m.G11
	if H == p0 {
		goto a2
	}
	p1 = m.G5
	if H != p1 {
		goto dh
	}
a2:
	p2 = m.G12
	jk = base.B2i32(H == p2)
di:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	if jk == 0 {
		goto a0
	}
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jo {
		aB = jn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jo + 1
	aB = jn
	goto c
dh:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if ji <= jj {
		jk = jj
		goto di
	}
	ba = 0
	aG = c
	aH = e
	aI = ba
	aJ = b
	aK = d
	aL = ba
	aM = ba
	aN = 69
	aO = ji
	aP = i
	aQ = h
	aR = g
	aS = f
	aT = H
	aU = ba
	aV = ba
	goto f
dg:
	if jq == 0 {
		goto dj
	}
	jr = 0
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		aB = jr
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
	aB = jr
	goto c
dj:
	jt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jt {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jt + 1
dk:
	p5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[258])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jv == 0 {
		goto dl
	}
	p7 = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l, ju)
	a = m.M
	au = p7
dm:
	if au != 0 {
		goto dn
	}
	jw = 0
	mN = c
	mO = k
	mP = jw
	mQ = 74
	mR = jw
	mS = i
	mT = h
	mU = g
	mV = f
	goto am
dl:
	p8 = m.Env.PyObject_GetAttr(m, l, ju)
	a = m.M
	au = p8
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	j = m.Env.PyObject_VectorcallMethod(m, qa, b+80, int32(-2147483645), int32(0))
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	fL = 0
	if j == 0 {
		aC = fL
		aD = 74
		goto b
	}
	qb = m.G5
	if j != qb {
		goto do
	}
	jB = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	if jC < 1073741824 {
		ko = jC
		goto aw
	}
	n = jB
	goto m
do:
	jD = 79
	bb = Fn10988(m, j)
	a = m.M
	if bb == 0 {
		o = c
		p = e
		q = b
		r = d
		s = fL
		t = 0
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jE
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	W = Fn10892(m, qd, b+84, -2147483647)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	if W == 0 {
		o = c
		p = e
		q = b
		r = d
		s = 0
		t = jE
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jH = 0
	jI = 79
	jJ = m.Env.PyObject_Size(m, j)
	a = m.M
	if jJ == -1 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	av = m.Env.PyLong_FromSsize_t(m, jJ)
	a = m.M
	if av == 0 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	aw = Fn10989(m, W, av)
	a = m.M
	if aw == 0 {
		mW = c
		mX = av
		mY = 0
		mZ = 79
		m0 = j
		m1 = i
		m2 = h
		m3 = g
		m4 = f
		m5 = W
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jK {
		goto a7
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jL
	if jL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	jM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jM {
		goto a8
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jN
	if jN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[248])))
	ag = Fn10990(m, aw, qf)
	a = m.M
	if ag == 0 {
		bc = 0
		eb = bc
		ec = c
		ed = e
		ee = b
		ef = d
		eg = bc
		eh = bc
		ei = 79
		ej = j
		ek = i
		el = h
		em = g
		en = f
		eo = bc
		ep = bc
		eq = aw
		goto bV
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a9
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	jQ = 80
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[260])))
	ax = Fn10891(m, qh)
	a = m.M
	if ax == 0 {
		mF = c
		mG = ag
		mH = jQ
		mI = j
		mJ = i
		mK = h
		mL = g
		mM = f
		goto an
	}
	jR = 0
	jS = Fn10991(m, ag, ax)
	a = m.M
	if !(jR <= jS) {
		di = 0
		bo = c
		bp = e
		bq = di
		br = b
		bs = d
		bt = ag
		bu = di
		bv = jR
		bw = jQ
		bx = j
		by = i
		bz = h
		bA = g
		bB = f
		bC = di
		bD = di
		bE = ax
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	jV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jV {
		goto bb
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jW
	if jW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bb:
	if jS == 0 {
		goto cn
	}
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[244])))
	X = Fn10891(m, qj)
	a = m.M
	if X == 0 {
		goto as
	}
	qk = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[245])))
	ql = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if jY == 0 {
		goto dp
	}
	qm = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, X, jX)
	a = m.M
	I = qm
dq:
	if I != 0 {
		goto dr
	}
	dp = 82
	dq = X
	dr = 0
	goto k
dp:
	qn = m.Env.PyObject_GetAttr(m, X, jX)
	a = m.M
	I = qn
	goto dq
dr:
	jZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jZ {
		goto bc
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j0
	if j0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bc:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[260])))
	bd = Fn10891(m, qp)
	a = m.M
	if bd != 0 {
		goto cr
	}
	j1 = c
	j2 = e
	j3 = I
	j4 = 84
	j5 = j
	j6 = i
	j7 = h
	j8 = g
	j9 = f
	goto bP
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ka {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = ka + 1
ds:
	kb = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kb {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kb + 1
dt:
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto bd
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	be = fM
	ke = b + 80
	fO = fN
	kf = 3
	goto ct
co:
	qz = m.Env.PyObject_GetAttr(m, Y, kq)
	a = m.M
	P = qz
	goto cp
cq:
	ks = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ks {
		goto be
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kt
	if kt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	qA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qB = m.G21
	if qA == qB {
		goto du
	}
	fR = 0
	bf = P
	ky = b + 84
	kz = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	kA = Fn10892(m, bf, ky, kz)
	a = m.M
	Fn10880(m, fR)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto bf
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bf:
	if kA == 0 {
		goto at
	}
	n = kA
	goto m
du:
	fP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < ku {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ku + 1
dw:
	kv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < kv {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = kv + 1
dx:
	kw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kw {
		goto bg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kx
	if kx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fR = fQ
	bf = fP
	ky = b + 80
	kz = 2
	goto dv
cm:
	qE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[261])))
	qF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kE == 0 {
		goto dy
	}
	qG = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, Z, kD)
	a = m.M
	D = qG
dz:
	if D != 0 {
		goto dA
	}
	lQ = c
	lR = e
	lS = Z
	lT = n
	lU = 90
	lV = j
	lW = i
	lX = h
	lY = g
	lZ = f
	goto bQ
dy:
	qH = m.Env.PyObject_GetAttr(m, Z, kD)
	a = m.M
	D = qH
	goto dz
dA:
	kF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kF {
		goto bh
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kG
	if kG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kH
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qJ
	qK = m.G34
	kI = b + 84
	aa = Fn10892(m, qK, kI, -2147483646)
	a = m.M
	if aa == 0 {
		bg = 0
		bG = c
		bH = e
		bI = bg
		bJ = b
		bK = d
		bL = bg
		bM = bg
		bN = n
		bO = 91
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = bg
		bV = kH
		bW = bg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qM
	qN = m.G34
	ah = Fn10892(m, qN, kI, -2147483646)
	a = m.M
	if ah == 0 {
		dl = 0
		bG = c
		bH = e
		bI = aa
		bJ = b
		bK = d
		bL = dl
		bM = dl
		bN = n
		bO = 92
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = dl
		bV = dk
		bW = dl
		goto e
	}
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[235])))
	ab = Fn10891(m, qP)
	a = m.M
	if ab == 0 {
		dn = 0
		do = dk
		goto l
	}
	qQ = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[263])))
	qR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if kK == 0 {
		goto dB
	}
	qS = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, ab, kJ)
	a = m.M
	J = qS
dC:
	if J == 0 {
		dn = ab
		do = dk
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kN
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qV
	qW = m.G34
	bh = Fn10892(m, qW, b+84, -2147483646)
	a = m.M
	if bh != 0 {
		goto dD
	}
	dn = kN
	do = J
	goto l
dB:
	qT = m.Env.PyObject_GetAttr(m, ab, kJ)
	a = m.M
	J = qT
	goto dC
dD:
	qX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qY = m.G21
	if qX == qY {
		goto dE
	}
	bi = J
	fU = 0
	kS = -2147483647
	kT = b + 84
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ay = Fn10892(m, bi, kT, kS)
	a = m.M
	Fn10880(m, fU)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	kW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kW {
		goto bk
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX
	if kX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	if ay != 0 {
		goto dG
	}
	kY = 0
	dn = kY
	do = kY
	goto l
dE:
	fS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < kO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = kO + 1
dH:
	kP = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kP + 1
dI:
	kQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kQ {
		goto bl
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kR
	if kR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	bi = fS
	fU = fT
	kS = 2
	kT = b + 80
	goto dF
dG:
	qZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q0 = m.G21
	if qZ == q0 {
		goto dJ
	}
	dm = 0
	k3 = b + 80 | 4
	k4 = -2147483648
	az = D
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	q1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	q2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[264])))
	if ai == 0 {
		lg = aa
		lh = dm
		li = ah
		lj = az
		lk = ay
		goto dL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = k5 + 1
dM:
	aj = m.Env.PyObject_Vectorcall(m, az, k3, k4, ai)
	a = m.M
	Fn10880(m, dm)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	k8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	la = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < la {
		goto bo
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lb
	if lb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	lc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bq:
	if aj != 0 {
		goto ci
	}
	bj = 0
	lg = bj
	lh = bj
	li = bj
	lj = bj
	lk = bj
dL:
	fX = c
	fY = lg
	fZ = lh
	f0 = li
	f1 = n
	f2 = 90
	f3 = j
	f4 = i
	f5 = h
	f6 = g
	f7 = f
	f8 = lj
	f9 = lk
	goto av
dJ:
	fV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < kZ {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = kZ + 1
dN:
	k0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < k0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = k0 + 1
dO:
	k1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
br:
	dm = fW
	k3 = b + 80
	k4 = 1
	az = fV
	goto dK
au:
	o = c
	p = e
	q = b
	r = d
	s = aj
	t = n
	u = 97
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cj:
	q8 = m.Env.PyObject_GetAttr(m, ac, ll)
	a = m.M
	F = q8
	goto ck
cl:
	ln = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ln {
		goto bs
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lo
	if lo != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bs:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[235])))
	ad = Fn10891(m, ra)
	a = m.M
	if ad == 0 {
		goto bt
	}
	rb = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[265])))
	rc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if lq == 0 {
		goto dP
	}
	rd = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, ad, lp)
	a = m.M
	Q = rd
dQ:
	if Q != 0 {
		goto dR
	}
	lr = 0
	mf = c
	mg = e
	mh = ad
	mi = b
	mj = d
	mk = aj
	ml = lr
	mm = n
	mn = 97
	mo = j
	mp = i
	mq = h
	mr = g
	ms = f
	mt = F
	mu = lr
	goto bS
bt:
	lN = 0
	er = lN
	es = c
	et = e
	eu = b
	ev = d
	ew = aj
	ex = n
	ey = 97
	ez = j
	eA = i
	eB = h
	eC = g
	eD = f
	eE = F
	eF = lN
	goto bW
dP:
	re = m.Env.PyObject_GetAttr(m, ad, lp)
	a = m.M
	Q = re
	goto dQ
dR:
	ls = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ls {
		goto bu
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lt
	if lt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bu:
	rf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rg = m.G21
	if rf == rg {
		goto dS
	}
	bk = Q
	gd = 0
	ly = b + 84
	lz = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	bl = Fn10892(m, bk, ly, lz)
	a = m.M
	Fn10880(m, gd)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lA {
		goto bv
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lB
	if lB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bv:
	if bl == 0 {
		goto bt
	}
	rh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ri = m.G21
	if rh == ri {
		goto dU
	}
	gg = 0
	lG = b + 84
	lH = -2147483646
	bm = F
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	lI = Fn10892(m, bm, lG, lH)
	a = m.M
	Fn10880(m, gg)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	lL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lL {
		goto bx
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lM
	if lM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bx:
	if lI == 0 {
		goto au
	}
	dt = c
	du = lI
	dv = aj
	dw = n
	dx = j
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
dS:
	gb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lu {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lu + 1
dW:
	lv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < lv {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = lv + 1
dX:
	lw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lw {
		goto by
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lx
	if lx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
by:
	bk = gb
	gd = gc
	ly = b + 80
	lz = 2
	goto dT
dU:
	ge = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = lC + 1
dY:
	lD = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = lD + 1
dZ:
	lE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lE {
		goto bz
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lF
	if lF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	gg = gf
	lG = b + 80
	lH = 3
	bm = ge
	goto dV
}
