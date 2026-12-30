//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p33"
	"unsafe"
)

func Fn1614(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, b, hJ, ck, hK, hL, hM, cl, cm, bp, bG, cn, co, cp, cq, cr int32
	var cs, bH, hN, hO, hP, hQ, bI, ct, bJ, cu, hR, cv, bK, hS, cw, hT int32
	var cx, cy, cz, cA, cB, cC, cD, bL, y, aU, cE, cF, bM, hU, hV, am int32
	var bq, X, hW, hX, cG, cH, hY, cI, cJ, bN, aV, hZ, h0, bO, br, bP int32
	var bQ, bs, bt, bR, bS, bu, bT, h1, h2, cK, cL, bv, h3, bw, cM, cN int32
	var h4, cO, cP, bU, bx, cQ, h5, cR, cS, bV, bW, cT, cU, cV, cW, cX int32
	var bX, cY, h6, h7, h8, cZ, by, h9, c0, c1, ia, c2, ib, c3, aW, c4 int32
	var c5, c6, c7, ic, id, bY, ie, ig, ih, c8, c9, da, db, dc, dd, de int32
	var ii, ij, ik, il, bZ, im, df, in, b0, io, dg, dh, di, b1, dj, dk int32
	var b2, dl, dm, dn, do, ip, iq, ir, b3, is, it, iu, iv, b4, iw, ix int32
	var dp, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, dq, iR, P, iS, dr, Y, ds, iT, dt, an, iU, iV int32
	var iW, du, dv, dw, dx, b5, iX, iY, iZ, i0, bz, i1, i2, dy, l, aX int32
	var dz, dA, dB, dC, J, dD, ao, i3, i4, i5, dE, dF, ap, i6, i7, i8 int32
	var dG, dH, aq, i9, ja, jb, dI, dJ, ar, jc, jd, je, dK, dL, as, jf int32
	var jg, jh, dM, dN, dO, dP, dQ, ji, b6, jj, Z, dR, jk, dS, at, jl int32
	var jm, jn, dT, dU, dV, dW, aY, jo, jp, jq, jr, b7, js, s, bA, dX int32
	var dY, dZ, T, d0, au, jt, ju, jv, d1, d2, av, jw, jx, jy, d3, d4 int32
	var aw, jz, jA, jB, d5, d6, ax, jC, jD, jE, d7, d8, d9, ea, b8, jF int32
	var jG, jH, aa, eb, jI, ec, ay, jJ, jK, jL, ed, ee, ef, eg, b9, jM int32
	var jN, eh, jO, ab, ei, jP, ej, az, jQ, jR, jS, ek, el, em, en, ca int32
	var jT, jU, eo, jV, ac, ep, jW, eq, aA, jX, jY, jZ, er, es, et, eu int32
	var bB, j0, j1, j2, j3, K, ev, ew, bC, ex, aB, j4, j5, j6, ey, ez int32
	var aC, j7, j8, j9, eA, eB, eC, eD, ka, kb, L, kc, kd, ke, kf, eE int32
	var eF, eG, eH, eI, eJ, cb, kg, N, eK, eL, bD, eM, aD, kh, ki, kj int32
	var eN, eO, aE, kk, kl, km, eP, eQ, eR, eS, eT, kn, ko, aZ, kp, kq int32
	var aF, eU, eV, eW, eX, kr, ks, kt, eY, eZ, e0, ku, kv, a0, kw, kx int32
	var aG, e1, e2, e3, e4, ky, kz, kA, e5, e6, e7, kB, kC, a1, kD, kE int32
	var aH, e8, e9, fa, fb, kF, kG, kH, fc, fd, fe, kI, kJ, a2, kK, kL int32
	var aI, ff, fg, fh, fi, kM, kN, kO, fj, fk, fl, kP, kQ, a3, kR, kS int32
	var aJ, fm, fn, fo, fp, kT, kU, kV, fq, fr, fs, kW, kX, a4, kY, kZ int32
	var aK, ft, fu, fv, fw, k0, k1, k2, fx, fy, k3, k4, O, a5, z, fz int32
	var k5, k6, k7, fA, k8, k9, la, fB, lb, lc, ld, a6, le, fC, lf, lg int32
	var lh, ad, li, a7, aL, fD, fE, fF, fG, fH, fI, lj, lk, ll, fJ, fK int32
	var lm, ln, D, u, a8, fL, lo, lp, lq, fM, lr, ls, lt, fN, lu, lv int32
	var lw, fO, lx, ly, lz, a9, lA, fP, lB, lC, lD, ae, lE, ba, aM, fQ int32
	var fR, fS, fT, fU, fV, lF, lG, lH, fW, fX, lI, lJ, C, p, aN, fY int32
	var lK, lL, lM, fZ, lN, lO, lP, f0, lQ, lR, lS, f1, lT, lU, lV, f2 int32
	var lW, lX, lY, bb, lZ, f3, l1, l2, l3, af, l4, bc, aO, f4, f5, f6 int32
	var f7, f8, f9, l5, l6, l7, ga, gb, l8, l9, A, U, n, gc, ma, mb int32
	var mc, gd, md, me, mf, ge, mg, mh, mi, gf, mj, mk, ml, gg, mm, mn int32
	var mo, gh, mp, mq, mr, bd, ms, gi, mt, mu, mv, ag, mw, be, aP, gj int32
	var gk, gl, gm, gn, gp, mx, my, mz, gq, gr, mA, mB, x, Q, k, gs int32
	var mC, mD, mE, gt, mF, mG, mH, gu, mI, mJ, mK, gv, mL, mM, mN, gw int32
	var mO, mP, mQ, gx, mR, mS, mT, gy, mU, mV, mW, bf, mX, gz, mY, mZ int32
	var m0, ah, m1, bg, aQ, gA, gB, gC, gD, gE, gF, m2, m3, m4, gG, gH int32
	var m5, m6, R, E, cc, gI, m7, m8, m9, gJ, na, nb, nc, bh, nd, gK int32
	var ne, nf, ng, ai, nh, bi, aR, gL, gM, gN, gO, gP, gQ, ni, nj, nk int32
	var gR, gS, F, gT, cd, gU, nl, nm, nn, gV, gW, no, np, nq, ce, bj int32
	var nr, ns, nt, nu, V, nv, bk, gX, nw, nx, ny, gY, gZ, nz, nA, S int32
	var G, cf, g0, nB, nC, nD, g1, nE, nF, nG, bl, nH, g2, nI, nJ, nK int32
	var aj, nL, bm, aS, g3, g4, g5, g6, g7, nM, nN, nO, g8, g9, B, bE int32
	var ha, nP, nQ, nR, hb, nS, nT, nU, hc, nV, nW, nX, bn, nY, hd, nZ int32
	var n0, n1, W, n2, bo, he, n3, n4, n5, hf, hg, aT, hh, n6, n7, n8 int32
	var hi, hj, hk, hl, i, j, h, hm, hn, ak, al, ho, hp, t, v, w int32
	var f, g, e, hq, hr, hs, ht, q, o, r, hu, hv, H, I, hw, hx int32
	var hy, n9, oa, ob, cg, ch, hz, hA, hB, hC, c, d, oc, hD, od, oe int32
	var ci, hE, bF, of, hF, hG, og, oh, oi, oj, ok, ol, hH, cj int32
	var om, on, oo int64
	_, _, _, _, _, _, _, _, _, _ = hR, li, lE, l4, mw, m1, nh, nv, nL, n2
	hI = m.G0
	b = hI - 256
	m.G0 = b
	hJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[0])))
	if ck == 0 {
		goto a0
	}
	if ck != l0 {
		goto a1
	}
	cj = 0
v:
	m.G0 = b + 256
	return cj
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl + 1
a2:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[0]))) = l0
	bp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1]))) = bp
	bG = 0
	if bp != 0 {
		goto a3
	}
	c = bG
	d = 1
a:
	oc = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[0])))
	if hD == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[1])))
	if c^1|base.B2i32(oe == 0) != 0 {
		bF = hD
		goto a5
	}
	ci = m.G1
	Fn1638(m, ci+26260, d, ci+1586)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[0])))
	if hE == 0 {
		goto i
	}
	bF = hE
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[0]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
i:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[0])))
	if ol != 0 {
		goto a6
	}
	hH = -1
a7:
	cj = hH
	goto v
a1:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+121078)
	a = m.M
	cj = -1
	goto v
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
a8:
	co = m.G1
	cp = m.Env.PyImport_AddModuleRef(m, co+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2]))) = cp
	if cp == 0 {
		c = bG
		d = 1
		goto a
	}
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[3]))) = cr
	if cr == 0 {
		c = bG
		d = 1
		goto a
	}
	cs = 0
	bH = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[0])))
	hO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bH+106005, hO)
	a = m.M
	if !(cs <= hP) {
		c = cs
		d = 1
		goto a
	}
	hQ = m.G7
	bI = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bI&-65536 == 51314688 {
		goto a9
	}
	ct = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bI)>>(uint(ct)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ + 26265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ + 61814
	cu = b + 48
	hR = m.Env.PyOS_snprintf(m, cu, int32(200), bJ+92658, b+ct)
	a = m.M
	cv = 1
	bK = 0
	hS = m.Env.PyErr_WarnEx(m, bK, cu, cv)
	a = m.M
	if hS < bK {
		c = bK
		d = cv
		goto a
	}
a9:
	cw = 0
	hT = m.G1
	cx = m.Env.PyTuple_New(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[4]))) = cx
	if cx == 0 {
		c = cw
		d = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, cz+125401, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[5]))) = cA
	if cA == 0 {
		c = cy
		d = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyUnicode_FromStringAndSize(m, cC+125401, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[6]))) = cD
	if cD == 0 {
		c = cB
		d = 1
		goto a
	}
	bL = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bL, int32(1653))
	a = m.M
	if y == bL {
		c = bL
		d = 1
		goto a
	}
	aU = y + 16
	cE = 0
	cF = cE
	bM = cE
ba:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+278640+bM))))
	am = cF
	bq = hV | 65280
	X = bM + 1
bb:
	if bq&1 == 0 {
		goto bc
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+278640+X))))
	*(*uint8)(unsafe.Add(a, uint32(aU+am))) = uint8(hX)
	cG = 1
	bs = am + cG
	bt = X + cG
bd:
	if 1653 <= uint32(bs) {
		goto be
	}
	if bq&512 == 0 {
		cF = bs
		bM = bt
		goto ba
	}
	am = bs
	bq = int32(uint32(bq) >> 1)
	X = bt
	goto bb
be:
	if bt != 1011 {
		goto bf
	}
	bR = 0
	bS = bR
	bu = bR
	bT = bR
bg:
	h1 = m.G1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+278048+bu))))
	cK = h2 & 63
	cL = 0
	bv = m.Env.PyUnicode_DecodeUTF8(m, aU+bS, cK, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if bv == cL {
		bw = bv
		goto w
	}
	if uint32(bT) < 32 {
		bw = bv
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = h3
w:
	if bw != 0 {
		goto bh
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	c = 0
	d = 1
	goto a
bc:
	cH = X + 2
	hY = m.G1
	cI = hY + 278640 + X
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	bN = cJ & 255
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cI+1))))
	if cJ <= -1 {
		goto bi
	}
	bO = cH
	br = aV
	bP = bN
y:
	bQ = br + 3
	if bQ == 0 {
		goto bj
	}
	base.MemoryCopy(m, aU+am, aU+(am-(bP+br))+-3, bQ)
bj:
	bs = bQ + am
	bt = bO
	goto bd
bi:
	if !(base.I32_extend8_s(aV) < 0) {
		bO = cH
		br = aV & 31
		bP = aV<<2&384 + bN
		goto y
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+278640+X+2))))
	bO = X + 3
	br = h0
	bP = aV<<7&16256 + bN
	goto y
z:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = hB
	d = hC
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+90949)
	a = m.M
	cg = 1
	ch = 0
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		c = ch
		d = cg
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		c = ch
		d = cg
		goto a
	}
	hB = ch
	hC = cg
	goto z
bk:
	bU = cO
	bx = -52
bl:
	cQ = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+278576+bx+52))))
	cR = h5 & 31
	cS = m.Env.PyBytes_FromStringAndSize(m, aU+bU, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ+929412+bx+828))) = cS
	if cS != 0 {
		goto bm
	}
	bV = 1
	bW = 0
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		c = bW
		d = bV
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU == 0 {
		hB = bW
		hC = bV
		goto z
	}
	c = bW
	d = bV
	goto a
bh:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+929412+bu+252))) = bw
	cO = bS + cK
	cP = bT + 1
	if cP != 131 {
		bS = cO
		bu = bu + 4
		bT = cP
		goto bg
	}
	goto bk
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bX = 252
bo:
	cY = 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+929412+bX)))
	h8 = m.Env.PyObject_Hash(m, h7)
	a = m.M
	if h8 == -1 {
		goto bp
	}
	cZ = bX + 4
	if cZ != 828 {
		bX = cZ
		goto bo
	}
	by = 0
	h9 = m.G1
	c0 = m.Env.PyLong_FromLong(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[7]))) = c0
	if c0 == by {
		c = by
		d = cY
		goto a
	}
	c1 = 1
	ia = m.G1
	c2 = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[8]))) = c2
	if c2 == 0 {
		c = by
		d = c1
		goto a
	}
	ib = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	c3 = 1
	aW = m.Env.PyTuple_Pack(m, c3, b)
	a = m.M
	if aW == 0 {
		goto bq
	}
	c4 = m.G1
	c5 = Fn1615(m, 0, c4+675760, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[9]))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c6 {
		bY = c5
		goto br
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7
	if c7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[9])))
	bY = id
br:
	if bY != 0 {
		c8 = bY
		goto B
	}
bq:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto bt
	}
	c = c3
	d = 1
	goto a
bm:
	cV = bx + 4
	if cV != 0 {
		bU = bU + cR
		bx = cV
		goto bl
	}
	goto bn
c:
	hy = 1
	c = hy
	d = hy
	goto a
h:
	hw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hw {
		c = P
		d = H
		goto a
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hx
	if hx != 0 {
		c = P
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = P
	d = H
	goto a
e:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hu {
		goto C
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	if hv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if r == 0 {
		c = P
		d = q
		goto a
	}
	H = q
	I = r
	goto h
D:
	q = hs
	o = ht
	r = 0
	goto e
b:
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hq {
		goto E
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hr
	if hr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if g == 0 {
		c = P
		d = f
		goto a
	}
	hs = f
	ht = g
	goto D
g:
	f = v
	g = 0
	e = w
	goto b
F:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if eG == 0 {
		goto k
	}
	eJ = m.G1
	oo = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oo
	cb = 0
	kg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[11])))
	N = Fn1633(m, kg, b+48, 2, cb, cb)
	a = m.M
	if N != 0 {
		goto bu
	}
	c = 1
	d = 17
	goto a
bp:
	c = 0
	d = cY
	goto a
B:
	c9 = m.G1
	da = 0
	db = Fn1615(m, c8, c9+675848, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[12]))) = db
	if db == da {
		goto bv
	}
	dc = m.G1
	dd = 0
	de = Fn1615(m, dd, dc+675868, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[13]))) = de
	if de != 0 {
		goto bw
	}
bv:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto c
	}
bw:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij != 0 {
		goto c
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik != 0 {
		goto c
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto c
	}
	bZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[9])))
	df = Fn1615(m, im, bZ+676448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[14]))) = df
	if df != 0 {
		goto bx
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto c
	}
bx:
	b0 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[9])))
	dg = 0
	dh = Fn1615(m, io, b0+676872, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[15]))) = dh
	if dh == dg {
		goto l
	}
	di = m.G1
	b1 = 0
	dj = Fn1615(m, b1, di+676892, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[16]))) = dj
	if dj == b1 {
		goto l
	}
	dk = m.G1
	b2 = 0
	dl = Fn1615(m, b2, dk+676912, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[17]))) = dl
	if dl == b2 {
		goto l
	}
	dm = m.G1
	dn = 0
	do = Fn1615(m, dn, dm+676932, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18]))) = do
	if do != 0 {
		goto by
	}
l:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip != 0 {
		goto c
	}
by:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[19])))
	if ir == 0 {
		goto bz
	}
	b3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[0])))
	it = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[20])))
	iu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[21])))
	iv = m.Env.PyObject_SetAttr(m, is, it, iu)
	a = m.M
	if iv < 0 {
		goto c
	}
bz:
	b4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b4 == 0 {
		goto c
	}
	iw = m.G1
	ix = m.Env.PyDict_GetItemString(m, b4, iw+26265)
	a = m.M
	if ix != 0 {
		goto bA
	}
	dp = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[0])))
	iz = m.Env.PyDict_SetItemString(m, b4, dp+26265, iy)
	a = m.M
	if iz < 0 {
		goto c
	}
bA:
	iA = Fn1616(m)
	a = m.M
	if iA < 0 {
		goto c
	}
	iB = Fn1617(m)
	a = m.M
	if iB < 0 {
		goto c
	}
	iC = Fn1618(m)
	a = m.M
	if iC < 0 {
		goto c
	}
	iD = Fn1619(m)
	a = m.M
	if iD < 0 {
		goto c
	}
	iE = Fn1620(m)
	a = m.M
	if iE < 0 {
		goto c
	}
	iF = Fn1621(m)
	a = m.M
	if iF < 0 {
		goto c
	}
	iG = Fn1622(m)
	a = m.M
	if iG < 0 {
		goto c
	}
	iH = Fn1623(m)
	a = m.M
	if iH < 0 {
		goto c
	}
	iI = Fn1624(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn1625(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn1626(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn1627(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn1628(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn1629(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	iO = Fn1630(m)
	a = m.M
	if iO < 0 {
		goto c
	}
	iP = Fn1631(m)
	a = m.M
	if iP < 0 {
		goto c
	}
	iQ = Fn1632(m)
	a = m.M
	if iQ < 0 {
		goto c
	}
	dq = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iR
	P = 1
	iS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[23])))
	dr = 0
	Y = Fn1633(m, iS, b+48, P, dr, dr)
	a = m.M
	if Y != 0 {
		goto bB
	}
	c = P
	d = 3
	goto a
bt:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[9])))
	c8 = ih
	goto B
bB:
	ds = 3
	iT = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[22])))
	an = Fn1634(m, Y, dt)
	a = m.M
	if an == 0 {
		v = ds
		w = Y
		goto g
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	iW = m.Env.PyDict_SetItem(m, iV, dt, an)
	a = m.M
	if iW < 0 {
		f = ds
		g = an
		e = Y
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	b5 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	iY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[24])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[25])))
	i0 = m.Env.PyDict_SetItem(m, iX, iY, iZ)
	a = m.M
	if !(0 <= i0) {
		c = P
		d = 5
		goto a
	}
	bz = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = om
	i1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i1
	on = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = on
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[29])))
	dy = 0
	l = Fn1633(m, i2, b+48, 5, dy, dy)
	a = m.M
	if l == 0 {
		c = P
		d = 7
		goto a
	}
	aX = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[30])))
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[27])))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
	J = 7
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	ao = Fn1634(m, l, dD)
	a = m.M
	if ao == 0 {
		v = J
		w = l
		goto g
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	i5 = m.Env.PyDict_SetItem(m, i4, dD, ao)
	a = m.M
	if i5 < 0 {
		f = J
		g = ao
		e = l
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	ap = Fn1634(m, l, dC)
	a = m.M
	if ap == 0 {
		v = J
		w = l
		goto g
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	i8 = m.Env.PyDict_SetItem(m, i7, dC, ap)
	a = m.M
	if i8 < 0 {
		f = J
		g = ap
		e = l
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	aq = Fn1634(m, l, dB)
	a = m.M
	if aq == 0 {
		v = J
		w = l
		goto g
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	jb = m.Env.PyDict_SetItem(m, ja, dB, aq)
	a = m.M
	if jb < 0 {
		f = J
		g = aq
		e = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	ar = Fn1634(m, l, dA)
	a = m.M
	if ar == 0 {
		v = J
		w = l
		goto g
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	je = m.Env.PyDict_SetItem(m, jd, dA, ar)
	a = m.M
	if je < 0 {
		f = J
		g = ar
		e = l
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	as = Fn1634(m, l, dz)
	a = m.M
	if as == 0 {
		v = J
		w = l
		goto g
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	jh = m.Env.PyDict_SetItem(m, jg, dz, as)
	a = m.M
	if jh < 0 {
		f = J
		g = as
		e = l
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dQ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	b6 = 0
	jj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[33])))
	Z = Fn1633(m, jj, b+48, 1, b6, b6)
	a = m.M
	if Z == 0 {
		c = 1
		d = 8
		goto a
	}
	dR = 8
	jk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[32])))
	at = Fn1634(m, Z, dS)
	a = m.M
	if at == 0 {
		f = dR
		g = b6
		e = Z
		goto b
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	jn = m.Env.PyDict_SetItem(m, jm, dS, at)
	a = m.M
	if !(0 <= jn) {
		f = dR
		g = at
		e = Z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW
	if dW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	aY = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jr
	b7 = 0
	js = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	s = Fn1633(m, js, b+48, 4, b7, b7)
	a = m.M
	if s == 0 {
		c = 1
		d = 9
		goto a
	}
	bA = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	dY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	T = 9
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	au = Fn1634(m, s, d0)
	a = m.M
	if au == 0 {
		f = T
		g = b7
		e = s
		goto b
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	jv = m.Env.PyDict_SetItem(m, ju, d0, au)
	a = m.M
	if !(0 <= jv) {
		f = T
		g = au
		e = s
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	av = Fn1634(m, s, dZ)
	a = m.M
	if av == 0 {
		v = T
		w = s
		goto g
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	jy = m.Env.PyDict_SetItem(m, jx, dZ, av)
	a = m.M
	if jy < 0 {
		f = T
		g = av
		e = s
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	aw = Fn1634(m, s, dY)
	a = m.M
	if aw == 0 {
		v = T
		w = s
		goto g
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	jB = m.Env.PyDict_SetItem(m, jA, dY, aw)
	a = m.M
	if jB < 0 {
		f = T
		g = aw
		e = s
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		goto T
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	ax = Fn1634(m, s, dX)
	a = m.M
	if ax == 0 {
		v = T
		w = s
		goto g
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	jE = m.Env.PyDict_SetItem(m, jD, dX, ax)
	a = m.M
	if jE < 0 {
		f = T
		g = ax
		e = s
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	b8 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
	jH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[41])))
	aa = Fn1633(m, jG, b+48, 1, jH, 2)
	a = m.M
	if aa == 0 {
		c = 1
		d = 11
		goto a
	}
	eb = 11
	jI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[39])))
	ay = Fn1634(m, aa, ec)
	a = m.M
	if ay == 0 {
		v = eb
		w = aa
		goto g
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	jL = m.Env.PyDict_SetItem(m, jK, ec, ay)
	a = m.M
	if jL < 0 {
		f = eb
		g = ay
		e = aa
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	b9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[43])))
	eh = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[44])))
	ab = Fn1633(m, jN, b+48, eh, jO, eh)
	a = m.M
	if ab == 0 {
		c = 1
		d = 12
		goto a
	}
	ei = 12
	jP = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[42])))
	az = Fn1634(m, ab, ej)
	a = m.M
	if az == 0 {
		v = ei
		w = ab
		goto g
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	jS = m.Env.PyDict_SetItem(m, jR, ej, az)
	a = m.M
	if jS < 0 {
		f = ei
		g = az
		e = ab
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	ca = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[46])))
	eo = 1
	jV = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[47])))
	ac = Fn1633(m, jU, b+48, eo, jV, eo)
	a = m.M
	if ac == 0 {
		c = 1
		d = 13
		goto a
	}
	ep = 13
	jW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[45])))
	aA = Fn1634(m, ac, eq)
	a = m.M
	if aA == 0 {
		v = ep
		w = ac
		goto g
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	jZ = m.Env.PyDict_SetItem(m, jY, eq, aA)
	a = m.M
	if jZ < 0 {
		f = ep
		g = aA
		e = ac
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ab
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	bB = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[50])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[51])))
	K = Fn1633(m, j2, b+48, 2, j3, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 14
		goto a
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[49])))
	bC = 14
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[48])))
	aB = Fn1634(m, K, ex)
	a = m.M
	if aB == 0 {
		v = bC
		w = K
		goto g
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	j6 = m.Env.PyDict_SetItem(m, j5, ex, aB)
	a = m.M
	if j6 < 0 {
		f = bC
		g = aB
		e = K
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	aC = Fn1634(m, K, ew)
	a = m.M
	if aC == 0 {
		v = bC
		w = K
		goto g
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	j9 = m.Env.PyDict_SetItem(m, j8, ew, aC)
	a = m.M
	if j9 < 0 {
		f = bC
		g = aC
		e = K
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto ae
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[34])))
	L = Fn1635(m, kb)
	a = m.M
	if L == 0 {
		c = 1
		d = 16
		goto a
	}
	kc = m.G31
	if L == kc {
		goto af
	}
	kd = m.G30
	if L == kd {
		goto af
	}
	ke = m.G5
	if L != ke {
		goto bC
	}
af:
	kf = m.G31
	eG = base.B2i32(L == kf)
	goto F
bC:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eE <= eF {
		eG = eF
		goto F
	}
	f = 16
	g = eE
	e = L
	goto b
k:
	eT = 19
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[36])))
	aZ = Fn1635(m, ko)
	a = m.M
	if aZ == 0 {
		t = eT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kq
	aF = Fn1636(m, aZ, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aF == 0 {
		t = eT
		goto f
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[52])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aF)
	a = m.M
	if eW <= kt {
		goto bD
	}
	f = 19
	g = eW
	e = aF
	goto b
bu:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	bD = 17
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[10])))
	aD = Fn1634(m, N, eM)
	a = m.M
	if aD == 0 {
		f = bD
		g = cb
		e = N
		goto b
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	kj = m.Env.PyDict_SetItem(m, ki, eM, aD)
	a = m.M
	if !(0 <= kj) {
		f = bD
		g = aD
		e = N
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	aE = Fn1634(m, N, eL)
	a = m.M
	if aE == 0 {
		v = bD
		w = N
		goto g
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	km = m.Env.PyDict_SetItem(m, kl, eL, aE)
	a = m.M
	if km < 0 {
		f = bD
		g = aE
		e = N
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto k
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto k
aj:
	c = 1
	d = 27
	goto a
f:
	c = 1
	d = t
	goto a
bD:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ak:
	e0 = 20
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[36])))
	a0 = Fn1635(m, kv)
	a = m.M
	if a0 == 0 {
		t = e0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx
	aG = Fn1636(m, a0, b+52, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if aG == 0 {
		t = e0
		goto f
	}
	e3 = 0
	e4 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	kz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[54])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, aG)
	a = m.M
	if !(e3 <= kA) {
		f = 20
		g = e3
		e = aG
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	e7 = 21
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[36])))
	a1 = Fn1635(m, kC)
	a = m.M
	if a1 == 0 {
		t = e7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE
	aH = Fn1636(m, a1, b+52, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto an
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if aH == 0 {
		t = e7
		goto f
	}
	fa = 0
	fb = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	kG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fa <= kH) {
		f = 21
		g = fa
		e = aH
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fc {
		goto ao
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fd
	if fd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	fe = 22
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[36])))
	a2 = Fn1635(m, kJ)
	a = m.M
	if a2 == 0 {
		t = fe
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	aI = Fn1636(m, a2, b+52, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if aI == 0 {
		t = fe
		goto f
	}
	fh = 0
	fi = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	kN = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[56])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aI)
	a = m.M
	if !(fh <= kO) {
		f = 22
		g = fh
		e = aI
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fl = 23
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[36])))
	a3 = Fn1635(m, kQ)
	a = m.M
	if a3 == 0 {
		t = fl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kS
	aJ = Fn1636(m, a3, b+52, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto ar
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	if aJ == 0 {
		t = fl
		goto f
	}
	fo = 0
	fp = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	kU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[57])))
	kV = m.Env.PyDict_SetItem(m, kT, kU, aJ)
	a = m.M
	if !(fo <= kV) {
		f = 23
		g = fo
		e = aJ
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fr
	if fr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	fs = 24
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[36])))
	a4 = Fn1635(m, kX)
	a = m.M
	if a4 == 0 {
		t = fs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	aK = Fn1636(m, a4, b+52, -2147483647)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
at:
	if aK == 0 {
		t = fs
		goto f
	}
	fv = 0
	fw = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[58])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aK)
	a = m.M
	if !(fv <= k2) {
		f = 24
		g = fv
		e = aK
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fx {
		goto au
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fy
	if fy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[37])))
	O = Fn1635(m, k4)
	a = m.M
	if O == 0 {
		goto aj
	}
	a5 = 27
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		hk = a5
		hl = O
		goto av
	}
	fz = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[59])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[60])))
	k7 = m.Env.PyDict_SetItem(m, z, k5, k6)
	a = m.M
	if k7 < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fA = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[61])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	la = m.Env.PyDict_SetItem(m, z, k8, k9)
	a = m.M
	if la < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fB = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[63])))
	lc = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[64])))
	ld = m.Env.PyDict_SetItem(m, z, lb, lc)
	a = m.M
	if ld < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	a6 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65])))
	fC = 0
	lf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[66])))
	lg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	lh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[67])))
	ad = Fn1637(m, a6+675616, le, fC, lf, lg, lh)
	a = m.M
	if ad == fC {
		i = a5
		j = z
		h = O
		goto d
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = z
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	if a7 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	aL = Fn1636(m, O, b+52, -2147483647)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto ax
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ax:
	if aL == 0 {
		goto aj
	}
	fH = 0
	fI = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	lk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[65])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, aL)
	a = m.M
	if fH <= ll {
		goto bE
	}
	f = 27
	g = fH
	e = aL
	goto b
j:
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		t = ak
		goto f
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		t = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = ak
	goto f
d:
	hm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hm {
		goto ay
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hn
	if hn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if j == 0 {
		t = i
		goto f
	}
	ak = i
	al = j
	goto j
av:
	i = hk
	j = 0
	h = hl
	goto d
bE:
	fJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[37])))
	D = Fn1635(m, ln)
	a = m.M
	if D == 0 {
		goto aA
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bF
	}
	H = 33
	I = D
	goto h
aA:
	c = 1
	d = 33
	goto a
bF:
	a8 = 33
	fL = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[59])))
	lp = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[60])))
	lq = m.Env.PyDict_SetItem(m, u, lo, lp)
	a = m.M
	if lq < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fM = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[61])))
	ls = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[62])))
	lt = m.Env.PyDict_SetItem(m, u, lr, ls)
	a = m.M
	if lt < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fN = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[68])))
	lv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[69])))
	lw = m.Env.PyDict_SetItem(m, u, lu, lv)
	a = m.M
	if lw < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fO = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[63])))
	ly = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[70])))
	lz = m.Env.PyDict_SetItem(m, u, lx, ly)
	a = m.M
	if lz < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	a9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[65])))
	fP = 0
	lB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[66])))
	lC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	lD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[71])))
	ae = Fn1637(m, a9+675632, lA, fP, lB, lC, lD)
	a = m.M
	if ae == fP {
		q = a8
		o = u
		r = D
		goto e
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba + 1
	if ba == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	aM = Fn1636(m, D, b+52, -2147483647)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	if aM == 0 {
		goto aA
	}
	fU = 0
	fV = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	lG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[65])))
	lH = m.Env.PyDict_SetItem(m, lF, lG, aM)
	a = m.M
	if !(fU <= lH) {
		f = 33
		g = fU
		e = aM
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fW {
		goto aD
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[37])))
	C = Fn1635(m, lJ)
	a = m.M
	if C == 0 {
		goto aE
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto bG
	}
	ak = 42
	al = C
	goto j
aE:
	c = 1
	d = 42
	goto a
bG:
	aN = 42
	fY = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[59])))
	lL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[60])))
	lM = m.Env.PyDict_SetItem(m, p, lK, lL)
	a = m.M
	if lM < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	fZ = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[61])))
	lO = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[62])))
	lP = m.Env.PyDict_SetItem(m, p, lN, lO)
	a = m.M
	if lP < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f0 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[68])))
	lR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[69])))
	lS = m.Env.PyDict_SetItem(m, p, lQ, lR)
	a = m.M
	if lS < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f1 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[72])))
	lU = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[73])))
	lV = m.Env.PyDict_SetItem(m, p, lT, lU)
	a = m.M
	if lV < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f2 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[63])))
	lX = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[74])))
	lY = m.Env.PyDict_SetItem(m, p, lW, lX)
	a = m.M
	if lY < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	bb = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[65])))
	f3 = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[75])))
	af = Fn1637(m, bb+675648, lZ, f3, l1, l2, l3)
	a = m.M
	if af == f3 {
		i = aN
		j = C
		h = p
		goto d
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
	if bc == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	aO = Fn1636(m, C, b+52, -2147483647)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aF
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto aG
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aG:
	if aO == 0 {
		goto aE
	}
	f8 = 0
	f9 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	l6 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[65])))
	l7 = m.Env.PyDict_SetItem(m, l5, l6, aO)
	a = m.M
	if !(f8 <= l7) {
		f = 42
		g = f8
		e = aO
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto aH
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[37])))
	A = Fn1635(m, l9)
	a = m.M
	if A == 0 {
		goto aI
	}
	U = 52
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		hs = U
		ht = A
		goto D
	}
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[59])))
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[60])))
	mc = m.Env.PyDict_SetItem(m, n, ma, mb)
	a = m.M
	if mc < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gd = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[61])))
	me = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[62])))
	mf = m.Env.PyDict_SetItem(m, n, md, me)
	a = m.M
	if mf < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	ge = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[68])))
	mh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[69])))
	mi = m.Env.PyDict_SetItem(m, n, mg, mh)
	a = m.M
	if mi < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gf = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[72])))
	mk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[73])))
	ml = m.Env.PyDict_SetItem(m, n, mj, mk)
	a = m.M
	if ml < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gg = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[76])))
	mn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[77])))
	mo = m.Env.PyDict_SetItem(m, n, mm, mn)
	a = m.M
	if mo < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gh = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[63])))
	mq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[78])))
	mr = m.Env.PyDict_SetItem(m, n, mp, mq)
	a = m.M
	if mr < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	bd = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	gi = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[66])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	mv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79])))
	ag = Fn1637(m, bd+675664, ms, gi, mt, mu, mv)
	a = m.M
	if ag == gi {
		q = U
		o = A
		r = n
		goto e
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = n
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be + 1
	if be == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	aP = Fn1636(m, A, b+52, -2147483647)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aJ:
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gl {
		goto aK
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	if aP == 0 {
		goto aI
	}
	gn = 0
	gp = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	my = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[65])))
	mz = m.Env.PyDict_SetItem(m, mx, my, aP)
	a = m.M
	if gn <= mz {
		goto bH
	}
	f = 52
	g = gn
	e = aP
	goto b
aI:
	c = 1
	d = 52
	goto a
bH:
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto aL
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[37])))
	x = Fn1635(m, mB)
	a = m.M
	if x == 0 {
		goto aM
	}
	Q = 63
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		hk = Q
		hl = x
		goto av
	}
	gs = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[59])))
	mD = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[60])))
	mE = m.Env.PyDict_SetItem(m, k, mC, mD)
	a = m.M
	if mE < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gt = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[61])))
	mG = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[62])))
	mH = m.Env.PyDict_SetItem(m, k, mF, mG)
	a = m.M
	if mH < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gu = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[68])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[69])))
	mK = m.Env.PyDict_SetItem(m, k, mI, mJ)
	a = m.M
	if mK < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gv = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[72])))
	mM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[73])))
	mN = m.Env.PyDict_SetItem(m, k, mL, mM)
	a = m.M
	if mN < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gw = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[76])))
	mP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[77])))
	mQ = m.Env.PyDict_SetItem(m, k, mO, mP)
	a = m.M
	if mQ < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[80])))
	mS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[81])))
	mT = m.Env.PyDict_SetItem(m, k, mR, mS)
	a = m.M
	if mT < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gy = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[63])))
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[82])))
	mW = m.Env.PyDict_SetItem(m, k, mU, mV)
	a = m.M
	if mW < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	bf = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	gz = 0
	mY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	ah = Fn1637(m, bf+675680, mX, gz, mY, mZ, m0)
	a = m.M
	if ah == gz {
		i = Q
		j = k
		h = x
		goto d
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = k
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
	if bg == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	aQ = Fn1636(m, x, b+52, -2147483647)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto aN
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gB
	if gB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	gC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gC {
		goto aO
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gD
	if gD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if aQ == 0 {
		goto aM
	}
	gE = 0
	gF = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[65])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, aQ)
	a = m.M
	if gE <= m4 {
		goto bI
	}
	f = 63
	g = gE
	e = aQ
	goto b
aM:
	c = 1
	d = 63
	goto a
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gG {
		goto aP
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[37])))
	R = Fn1635(m, m6)
	a = m.M
	if R == 0 {
		goto aQ
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bJ
	}
	H = 76
	I = R
	goto h
aQ:
	c = 1
	d = 76
	goto a
bJ:
	cc = 76
	gI = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[84])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[60])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if m9 < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	gJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[63])))
	nb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[85])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[65])))
	gK = 0
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	ai = Fn1637(m, bh+675696, nd, gK, ne, nf, ng)
	a = m.M
	if ai == gK {
		q = cc
		o = E
		r = R
		goto e
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = E
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi + 1
	if bi == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aR = Fn1636(m, R, b+52, -2147483647)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	if aR == 0 {
		goto aQ
	}
	gP = 0
	gQ = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[1])))
	nj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[65])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, aR)
	a = m.M
	if !(gP <= nk) {
		f = 76
		g = gP
		e = aR
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aT:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = 1
		d = 80
		goto a
	}
	gT = 0
	cd = 80
	gU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[84])))
	nm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[87])))
	nn = m.Env.PyDict_SetItem(m, F, nl, nm)
	a = m.M
	if nn < gT {
		f = cd
		g = gT
		e = F
		goto b
	}
	gV = 0
	gW = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[63])))
	np = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[88])))
	nq = m.Env.PyDict_SetItem(m, F, no, np)
	a = m.M
	if nq < gV {
		f = cd
		g = gV
		e = F
		goto b
	}
	ce = 0
	bj = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[65])))
	ns = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
	nt = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	nu = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	V = Fn1637(m, bj+675712, nr, ce, ns, nt, nu)
	a = m.M
	if V == ce {
		f = cd
		g = ce
		e = F
		goto b
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	gX = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[1])))
	nx = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[65])))
	ny = m.Env.PyDict_SetItem(m, nw, nx, V)
	a = m.M
	if !(0 <= ny) {
		H = 80
		I = V
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[32])))
	S = Fn1635(m, nA)
	a = m.M
	if S == 0 {
		goto aV
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bK
	}
	ak = 96
	al = S
	goto j
aV:
	c = 1
	d = 96
	goto a
bK:
	cf = 96
	g0 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[90])))
	nC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[91])))
	nD = m.Env.PyDict_SetItem(m, G, nB, nC)
	a = m.M
	if nD < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	g1 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[63])))
	nF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[92])))
	nG = m.Env.PyDict_SetItem(m, G, nE, nF)
	a = m.M
	if nG < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	bl = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[93])))
	g2 = 0
	nI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	nK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[94])))
	aj = Fn1637(m, bl+675728, nH, g2, nI, nJ, nK)
	a = m.M
	if aj == g2 {
		i = cf
		j = S
		h = G
		goto d
	}
	nL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = G
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	if bm == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aS = Fn1636(m, S, b+52, -2147483647)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g3 {
		goto aW
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g4
	if g4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto aX
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	if aS == 0 {
		goto aV
	}
	g7 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	nN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[93])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, aS)
	a = m.M
	if !(0 <= nO) {
		H = 96
		I = aS
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g8 {
		goto aY
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g9
	if g9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aY:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = 1
		d = 141
		goto a
	}
	bE = 141
	ha = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[95])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[96])))
	nR = m.Env.PyDict_SetItem(m, B, nP, nQ)
	a = m.M
	if nR < 0 {
		H = bE
		I = B
		goto h
	}
	hb = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[97])))
	nT = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[98])))
	nU = m.Env.PyDict_SetItem(m, B, nS, nT)
	a = m.M
	if nU < 0 {
		H = bE
		I = B
		goto h
	}
	hc = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[63])))
	nW = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[99])))
	nX = m.Env.PyDict_SetItem(m, B, nV, nW)
	a = m.M
	if nX < 0 {
		H = bE
		I = B
		goto h
	}
	bn = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[100])))
	hd = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[66])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101])))
	W = Fn1637(m, bn+675744, nY, hd, nZ, n0, n1)
	a = m.M
	if W == hd {
		H = bE
		I = B
		goto h
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
	if bo == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	he = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	n4 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[100])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, W)
	a = m.M
	if !(0 <= n5) {
		ak = 141
		al = W
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	hh = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[102])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, aT)
	a = m.M
	if !(0 <= n8) {
		ak = 1
		al = aT
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hi {
		goto i
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hj
	if hj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto i
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+26260)
	a = m.M
	goto i
a6:
	hH = 0
	goto a7
}
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, jc, b, c, jd, je, db, jf, jg, jh, ji, dc, b5, jj, dd, jk int32
	var jl, w, jm, jn, jo, jp, de, df, dg, dh, jq, b6, di, dj, dk, jr int32
	var js, jt, ju, jv, jw, b7, dl, dm, dn, jx, jy, jz, jA, jB, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, bd, jC, jD, aH int32
	var b8, dC, dD, aI, aJ, aK, aL, aM, aN, aO, aP, dE, an, D, r, E int32
	var s, dF, dG, dH, jE, b9, Y, jF, dI, ca, dJ, cb, dK, jG, e, f int32
	var g, dL, cc, jH, dM, jI, jJ, dN, cd, jK, jL, jM, jN, dO, be, aQ int32
	var dP, ao, dQ, ap, dR, aR, bf, jO, jP, P, dS, jQ, dT, jR, dU, jS int32
	var jT, Z, dV, dW, jU, dX, dY, bg, dZ, aS, d0, ce, jV, jW, aT, cf int32
	var d1, d2, d3, cg, d4, d5, jX, d6, ch, jY, d7, jZ, j0, j1, j2, j3 int32
	var j4, j5, bh, d8, d9, j6, t, ea, eb, ec, j7, j8, aq, ed, ci, ee int32
	var ef, eg, Q, R, cj, eh, ei, ej, ek, el, j9, ka, kb, kc, kd, ke int32
	var kf, kg, em, kh, en, ck, ki, eo, kj, kk, u, cl, ep, kl, km, kn int32
	var aU, eq, cm, er, es, et, eu, ev, ew, ex, bi, ey, ez, eA, bj, eB int32
	var eC, eD, bk, eE, eF, ar, eG, as, eH, J, n, eI, ko, cn, kp, aV int32
	var eJ, eK, kq, kr, ks, eL, o, kt, ku, kv, kw, eM, kx, eN, co, eO int32
	var cp, cq, eP, eQ, cr, eR, ky, aW, eS, cs, ct, eT, kz, eU, cu, at int32
	var kA, kB, kC, bl, cv, eV, cw, eW, kD, eX, cx, eY, kE, eZ, aX, cy int32
	var kF, bm, e0, e1, kG, kH, bn, e2, e3, e4, e5, e6, e7, bo, cz, e8 int32
	var cA, kI, e9, kJ, kK, x, au, fa, fb, kL, kM, bp, fc, cB, fd, fe int32
	var ff, fg, fh, bq, fi, fj, fk, br, fl, fm, fn, bs, fo, fp, fq, bt int32
	var kN, fr, bu, bv, fs, ft, fu, fv, fw, fx, S, bw, fy, fz, fA, bx int32
	var fB, fC, fD, by, fE, fF, kO, kP, kQ, fG, cC, fH, kR, fI, cD, kS int32
	var fJ, kT, kU, y, fK, fL, fM, kV, kW, bz, fN, cE, fO, fP, fQ, fR int32
	var fS, kX, fT, cF, kY, fU, kZ, k0, z, fV, fW, fX, k1, k2, bA, fY int32
	var cG, fZ, f0, f1, f2, f3, bB, k3, k4, aY, f4, k5, f5, f6, T, aZ int32
	var bC, cH, f7, f8, aa, k6, k7, k8, k9, la, lb, v, A, f9, bD, lc int32
	var bE, bF, ga, gb, gc, gd, ge, gf, a0, gg, gh, av, gi, aw, gj, a1 int32
	var bG, ld, le, U, gk, lf, gl, lg, gm, lh, li, ab, gn, gp, lj, gq int32
	var gr, cI, gs, bH, gt, bI, lk, ll, ax, cJ, gu, gv, gw, cK, gx, gy int32
	var lm, ln, lo, gz, a2, gA, bJ, gB, gC, gD, gE, gF, gG, gH, lp, lq int32
	var lr, a3, gI, gJ, ay, gK, az, gL, bK, a4, ls, lt, V, gM, lu, gN int32
	var lv, gO, lw, lx, ac, gP, gQ, ly, gR, gS, bL, gT, cL, gU, lz, gV int32
	var cM, lA, gW, lB, lC, F, gX, gY, cN, lD, lE, a5, gZ, g0, g1, g2 int32
	var g3, g4, lF, g5, cO, lG, g6, lH, lI, K, g7, g8, cP, lJ, lK, a6 int32
	var g9, ha, hb, hc, lL, lM, aA, hd, he, lN, hf, hg, aB, a7, a8, lO int32
	var lP, cQ, hh, hi, ad, lQ, lR, lS, lT, lU, lV, a9, hj, hk, aC, hl int32
	var aD, hm, bM, ba, lW, lX, W, hn, lY, ho, lZ, hp, l3, l4, ae, hq int32
	var hr, l5, hs, ht, bN, hu, bO, hv, l6, hw, cR, l7, hx, l8, l9, L int32
	var hy, hz, bP, ma, mb, bQ, hA, hB, hC, hD, hE, mc, hF, cS, md, hG int32
	var me, mf, G, hH, hI, bR, mg, mh, bS, hJ, hK, hL, hM, hN, cT, mi int32
	var mj, X, mk, hO, ml, hP, mm, mn, af, hQ, hR, mo, hS, hT, hU, mp int32
	var hV, cU, mq, hW, mr, ms, B, bT, mt, mu, mv, mw, hX, hY, hZ, h0 int32
	var h1, h2, mx, h3, cV, my, h4, mz, mA, ag, h5, mB, mC, h6, h7, h8 int32
	var mD, h9, cW, mE, ia, mF, mG, C, ib, mH, mI, mJ, mK, ic, id, ie int32
	var ig, ih, mL, mM, aE, ii, mN, cX, cY, ij, ik, mO, mP, aF, il, mQ int32
	var cZ, c0, im, in, mR, mS, mT, io, ah, ai, ip, p, q, bb, bc, mU int32
	var c1, iq, ir, aj, mV, mW, mX, mY, mZ, m0, c2, c3, c4, c5, is, bU int32
	var it, iu, ak, iv, iw, m1, m2, aG, ix, iy, iz, iA, iB, iC, iD, c6 int32
	var iE, iF, al, bV, am, c7, iG, m3, iH, iI, bW, iJ, iK, iL, iM, iN int32
	var iO, bX, iP, iQ, h, i, j, l, k, iR, bY, iS, iT, iU, iV, iW int32
	var iX, H, I, bZ, iY, iZ, N, O, b0, i0, i1, b1, i2, i3, b2, i4 int32
	var i5, b3, i6, i7, b4, i8, i9, m4, ja, m5, jb int32
	var c8, c9, da int64
	_ = kH
	d = 0
	jc = m.G0
	b = jc - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jd {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	default:
		jb = d
	}
bf:
	m.G0 = b + 80
	return jb
j:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jb = m5
	goto bf
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8211(m, l0)
	a = m.M
	goto j
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b0 == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	m4 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if m4 == 0 {
		goto h
	}
	ja = m.G1
	Fn8376(m)
	a = m.M
	Fn8198(m, ja+85810, O, ja+1478)
	a = m.M
	goto h
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bZ == 0 {
		N = H
		O = I
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iY {
		N = H
		O = I
		goto c
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iZ
	if iZ != 0 {
		N = H
		O = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	N = H
	O = I
	goto c
a:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = l
	if bY == 0 {
		goto A
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		goto A
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto B
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iV
	if iV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		H = h
		I = i
		goto e
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iW {
		H = h
		I = i
		goto e
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iX
	if iX != 0 {
		H = h
		I = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = h
	I = i
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bX == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
r:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iG {
		iH = c7
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iG + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iH = m3
bh:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iH
	if bW == 0 {
		goto D
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iJ {
		goto D
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iK
	if iK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto E
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if am == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto h
k:
	dE = l2
	an = aI
	D = aJ
	r = aK
	E = aL
	s = aM
	dF = aN
	dG = aO
	dH = aP
l:
	switch an {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	default:
	}
	Fn8164(m, dG)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gz
	Fn8164(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	Fn8164(m, dF)
	a = m.M
	a2 = D
s:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = E
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	if bJ == gB {
		goto F
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gC {
		goto F
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gD
	if gD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto G
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	gG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gG {
		goto H
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gH
	if gH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	an = 0
	D = a2
	goto l
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if dz == 0 {
		goto bm
	}
	bd = 199
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[103])))
	aH = Fn8188(m, jD)
	a = m.M
	if aH == 0 {
		N = l1
		O = bd
		goto c
	}
	b8 = 0
	Fn8233(m, aH, b8, b8, b8)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		N = l1
		O = bd
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		N = l1
		O = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	N = l1
	O = bd
	goto c
am:
	aI = 2
	aJ = dv
	aK = dw
	aL = dx
	aM = dy
	aN = d
	aO = d
	aP = d
	goto k
bn:
	aI = 4
	aJ = d
	aK = dp
	aL = ds
	aM = dr
	aN = dq
	aO = dt
	aP = du
	goto k
bo:
	aI = 1
	aJ = d
	aK = dj
	aL = di
	aM = dk
	aN = d
	aO = d
	aP = d
	goto k
be:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	da = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = da
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = da
	dt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt
	if l2 != 0 {
		goto bn
	}
	h = l1
	i = 219
	j = dp
	l = ds
	k = dr
	goto a
bd:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c9
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c9
	jy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	if l2 != 0 {
		goto bp
	}
	dv = 209
	dw = dm
	dx = dl
	dy = dn
	goto am
bc:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b6
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c8
	js = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = js
	ju = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	if l2 != 0 {
		goto bo
	}
	dv = 207
	dw = dj
	dx = di
	dy = dk
	goto am
bb:
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		al = dg
		bV = df
		am = dh
		goto r
	}
	h = l1
	i = 238
	j = dg
	l = df
	k = dh
	goto a
ba:
	je = m.G5
	if l2 == je {
		goto bq
	}
	db = 195
	if l2 == 0 {
		H = l1
		I = db
		goto e
	}
	jf = m.G1
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	m.Env.PyErr_SetString(m, jh, jf+79133)
	a = m.M
	H = l1
	I = db
	goto e
bq:
	ji = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[104])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dd == 0 {
		goto br
	}
	jk = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, b5, dc)
	a = m.M
	w = jk
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w != 0 {
		goto bt
	}
	N = l1
	O = 198
	goto c
br:
	jl = m.Env.PyObject_GetAttr(m, b5, dc)
	a = m.M
	w = jl
	goto bs
bt:
	jm = m.G31
	if w == jm {
		goto an
	}
	jn = m.G30
	if w == jn {
		goto an
	}
	jo = m.G5
	if w != jo {
		goto bu
	}
an:
	jp = m.G31
	dz = base.B2i32(w == jp)
	goto ak
bu:
	de = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= de {
		dz = de
		goto ak
	}
	H = l1
	I = 198
	goto e
bp:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
bv:
	aI = 3
	aJ = d
	aK = dm
	aL = dl
	aM = dn
	aN = d
	aO = d
	aP = d
	goto k
bm:
	aI = 0
	aJ = d
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	goto k
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = is
	if bU == 0 {
		goto I
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		goto I
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iv + 1
bw:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iw
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	aG = m.Env.PyObject_VectorcallMethod(m, m2, b+8, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	ix = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ix {
		goto ap
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iy
	if iy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = 238
	if aG == iz {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	iB = Fn8375(m, l0, aG, b+76)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iC {
		goto aq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iD
	if iD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if iB == 1 {
		goto bg
	}
	if iB != 0 {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iE {
		al = e
		bV = f
		am = g
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iF
	if iF != 0 {
		al = e
		bV = f
		am = g
		goto r
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	al = e
	bV = f
	am = g
	goto r
bx:
	dE = j9
	an = 3
	D = el
	goto l
J:
	an = 2
	D = c2
	r = c3
	E = c4
	s = c5
	goto l
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if a3 != 0 {
		goto bz
	}
	gJ = 0
	bK = gJ
	a4 = gJ
K:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[106])))
	V = Fn8188(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	gM = 220
	if V == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	lu = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[107])))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gO == 0 {
		goto bA
	}
	lw = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, V, gN)
	a = m.M
	ac = lw
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	if ac == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ar
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ly = Fn8234(m, a4, ac)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gR {
		goto as
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gS
	if gS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn8228(m, l1, a4, a3, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if ly == bL {
		goto bC
	}
	gT = m.G1
	Fn8198(m, gT+85782, 203, gT+1478)
	a = m.M
	Fn8378(m, l1, b+64, b+68, b+72)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	lz = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[108])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if gW == 0 {
		goto bE
	}
	lB = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, cM, gV)
	a = m.M
	F = lB
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	gX = 221
	if F == 0 {
		aB = gX
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gY + 1
bG:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[109])))
	a5 = m.Env.PyObject_VectorcallMethod(m, lE, b+8, int32(-2147483647), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn8164(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g1
	if a5 == g1 {
		aB = gX
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g2 {
		goto au
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g3
	if g3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g4
	lF = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[110])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if g6 == g4 {
		goto bH
	}
	lH = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, cO, g5)
	a = m.M
	K = lH
bI:
	g7 = 222
	if K == 0 {
		aB = g7
		goto m
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g8 + 1
bJ:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[109])))
	a6 = m.Env.PyObject_VectorcallMethod(m, lK, b+8, int32(-2147483647), cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn8164(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	g9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if a6 == 0 {
		aB = g7
		goto m
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hb {
		goto aw
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hc
	if hc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aw:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[103])))
	aA = Fn8188(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	hd = 223
	if aA == 0 {
		aB = hd
		goto m
	}
	he = 0
	lN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn8233(m, aA, he, he, lN)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hf {
		goto ax
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hg
	if hg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aB = hd
m:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	Fn8164(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	lO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8164(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	lP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8164(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn8387(m, a7, b+16, b+20, b+24)
	a = m.M
	Fn8378(m, a7, b+44, b+48, b+52)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hh {
		goto ay
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hi
	if hi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8384(m, a7, lQ, lR, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8228(m, a7, lT, lU, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	h = a7
	i = aB
	j = e
	l = f
	k = g
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	lp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto j
bL:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if a0 != 0 {
		goto bM
	}
	gh = 0
	a1 = gh
	bG = gh
L:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[106])))
	U = Fn8188(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	gk = 218
	if U == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	lf = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[111])))
	lg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gm == 0 {
		goto bN
	}
	lh = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, U, gl)
	a = m.M
	ab = lh
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lj = Fn8234(m, a1, ab)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gq {
		goto aA
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gr
	if gr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	Fn8228(m, l1, a1, a0, bG)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	if lj == cI {
		goto by
	}
	gs = m.G1
	Fn8198(m, gs+85782, 203, gs+1478)
	a = m.M
	Fn8378(m, l1, b+64, b+68, b+72)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gt {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gt + 1
bP:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[105])))
	ax = m.Env.PyObject_VectorcallMethod(m, ll, b+8, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn8164(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	cJ = 219
	if ax == bI {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	gu = Fn8375(m, l0, ax, b+76)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if gu == 1 {
		goto bK
	}
	if gu != 0 {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = 4
	D = cJ
	r = e
	E = f
	s = g
	dF = lm
	dG = lo
	dH = ln
	goto l
d:
	f9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(f9)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f9))) = lc
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD == 0 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if bF == 0 {
		goto N
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gc {
		goto N
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gd
	if gd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	if bE == 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h = v
	i = A
	j = r
	l = E
	k = s
	goto a
bQ:
	kO = m.G67
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = Fn8383(m, l1, kP)
	a = m.M
	if kQ == 0 {
		v = l1
		A = Q
		goto d
	}
	fG = m.G1
	Fn8198(m, fG+85782, Q, fG+1478)
	a = m.M
	Fn8378(m, l1, b+56, b+60, b+40)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC
	kR = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[108])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if fJ == 0 {
		goto bS
	}
	kT = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, cD, fI)
	a = m.M
	y = kT
bT:
	fK = 213
	if y == 0 {
		T = fK
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
bU:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fM
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	bz = m.Env.PyObject_VectorcallMethod(m, kW, b+8, int32(-2147483647), fM)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto O
	}
	cE = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		fP = cE
		goto bV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO
bV:
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if bz == 0 {
		T = fK
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	kX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[110])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fU == 0 {
		goto bW
	}
	kZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, cF, fT)
	a = m.M
	z = kZ
bX:
	fV = 214
	if z == 0 {
		T = fV
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fW + 1
bY:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fX
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+8, int32(-2147483647), fX)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto P
	}
	cG = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		f0 = cG
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ
bZ:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bA == 0 {
		T = fV
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f2 {
		goto aE
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f3
	if f3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aE:
	bB = 215
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[103])))
	aY = Fn8188(m, k4)
	a = m.M
	if aY == 0 {
		T = bB
		goto f
	}
	f4 = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn8233(m, aY, f4, f4, k5)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		T = bB
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f6
	if f6 != 0 {
		T = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	T = bB
f:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	Fn8164(m, bC)
	a = m.M
	Fn8164(m, bC)
	a = m.M
	Fn8164(m, bC)
	a = m.M
	Fn8387(m, aZ, b+24, b+20, b+16)
	a = m.M
	Fn8378(m, aZ, b+36, b+32, b+28)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aF:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8384(m, aZ, k6, k7, k8)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	la = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8228(m, aZ, k9, la, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	v = aZ
	A = T
	goto d
n:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto Q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
Q:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == fA {
		goto R
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto R
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
R:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == fD {
		a2 = S
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fE {
		a2 = S
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fF
	if fF != 0 {
		a2 = S
		goto s
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a2 = S
	goto s
t:
	eI = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[112])))
	cn = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[113])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cn, kp)
	a = m.M
	if aV == 0 {
		goto b0
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eJ {
		o = aV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eJ + 1
	o = aV
aG:
	if n == o {
		bm = 1
		goto S
	}
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+84))
	if -1 < ku {
		goto T
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kv&64 == 0 {
		goto T
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kw)+84))
	if -1 < eM {
		goto aH
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if kx&64 == 0 {
		goto aH
	}
	eN = 1
	if n == o {
		aW = eN
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if co == 0 {
		goto b1
	}
	eO = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if 1 <= eO {
		goto b2
	}
	eS = 0
b3:
	bm = eS
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	if R == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if kG == J {
		goto aJ
	}
	kH = m.Env.PyException_SetTraceback(m, R, J)
	a = m.M
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	if bn == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if J == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto W
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bm == bo {
		goto bQ
	}
	cz = m.G1
	Fn8198(m, cz+85782, Q, cz+1478)
	a = m.M
	Fn8378(m, l1, b+40, b+60, b+56)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[108])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kI = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e9 == 0 {
		goto b4
	}
	kJ = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cA, e8)
	a = m.M
	x = kJ
b5:
	au = 211
	if x == 0 {
		v = l1
		A = au
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fa + 1
b6:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, kM, b+8, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fc {
		goto X
	}
	cB = fc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		fe = cB
		goto b7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto X
	}
	fe = fd
b7:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if bp == 0 {
		v = l1
		A = au
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == 0 {
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Y:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br == fk {
		goto Z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto Z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
Z:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == fn {
		goto aa
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(fq)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fq))) = kN
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == fr {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ab:
	if bv == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fu {
		goto ac
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fv
	if fv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	if bu == 0 {
		S = au
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fw {
		S = au
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fx
	if fx != 0 {
		S = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	S = au
	goto n
b8:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	eG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eG {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eG + 1
b9:
	as = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	if as != 0 {
		goto ca
	}
	J = 0
	n = ar
	goto t
bl:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dE
	Fn8164(m, kg)
	a = m.M
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	kh = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[108])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if eo == em {
		goto cb
	}
	kj = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, ck, en)
	a = m.M
	u = kj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cl = 217
	if u == 0 {
		v = l1
		A = cl
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ep + 1
cd:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aU = m.Env.PyObject_VectorcallMethod(m, kn, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if eq < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
ad:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eu
	if aU == eu {
		v = l1
		A = cl
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto aL
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == ex {
		goto ae
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ae:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	bj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bj == eA {
		goto af
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
af:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == eD {
		goto ag
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	S = cl
	goto n
cf:
	ei = Fn8375(m, l0, aq, b+76)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aM
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	if ei == 1 {
		goto cg
	}
	el = 209
	if ei != 0 {
		c2 = el
		c3 = r
		c4 = E
		c5 = s
		goto J
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bx
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	if R != 0 {
		goto b8
	}
	eh = 0
	J = eh
	n = eh
	goto t
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	ea = 209
	if t == 0 {
		Q = ea
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eb + 1
ch:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	aq = m.Env.PyObject_VectorcallMethod(m, j8, b+8, int32(-2147483647), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aq != 0 {
		goto cf
	}
	Q = ea
	goto i
cj:
	j6 = m.Env.PyObject_GetAttr(m, ch, d6)
	a = m.M
	t = j6
	goto aN
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh == 0 {
		Q = D
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d8 {
		Q = D
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d9
	if d9 != 0 {
		Q = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	Q = D
	goto i
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
bj:
	jX = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[116])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jY = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d7 == 0 {
		goto cj
	}
	jZ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, ch, d6)
	a = m.M
	t = jZ
	goto aN
bi:
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = jE
cl:
	Y = *(*int32)(unsafe.Add(a, uint32(b9)))
	if Y == 0 {
		goto cm
	}
	jF = m.G5
	if Y != jF {
		goto cn
	}
cm:
	dI = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dI != 0 {
		b9 = dI
		goto cl
	}
	ca = 0
	e = ca
	f = ca
	g = ca
co:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+64))
	if dM == 0 {
		goto cp
	}
	jI = m.G1
	jJ = m.Env.Py_EnterRecursiveCall(m, jI+19531)
	a = m.M
	if jJ != 0 {
		goto u
	}
	dN = 0
	cd = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, cc, dL, dN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd == dN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	is = cd
	goto ao
cn:
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dJ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ + 1
cr:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dK {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK + 1
cs:
	jG = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	e = cb
	f = Y
	g = jG
	goto co
u:
	be = 0
	Fn8164(m, be)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if aQ != 0 {
		goto ct
	}
	dP = 0
	aR = dP
	bf = dP
ai:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[106])))
	P = Fn8188(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	dS = 204
	if P == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	jQ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[117])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dU == 0 {
		goto cu
	}
	jS = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, P, dT)
	a = m.M
	Z = jS
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Z == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		goto aO
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jU = Fn8234(m, aR, Z)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn8228(m, l1, aR, aQ, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	if jU == bg {
		goto bL
	}
	dZ = m.G1
	Fn8198(m, dZ+85782, 203, dZ+1478)
	a = m.M
	Fn8378(m, l1, b+64, b+68, b+72)
	a = m.M
	Fn8382(m, l1, b+52, b+48, b+44)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0 + 1
cw:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[105])))
	aT = m.Env.PyObject_VectorcallMethod(m, jW, b+8, int32(-2147483647), ce)
	a = m.M
	Fn8164(m, aS)
	a = m.M
	cf = 207
	if aT == ce {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	d1 = Fn8375(m, l0, aT, b+76)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	if d1 == 1 {
		goto ck
	}
	if d1 != 0 {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	an = 1
	D = cf
	r = e
	E = f
	s = g
	goto l
cp:
	dO = m.Env.PyObject_Call(m, cc, dL, int32(0))
	a = m.M
	if dO != 0 {
		is = dO
		goto ao
	}
	goto u
cq:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		goto u
	}
	jL = m.G1
	jM = m.G12
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+56327)
	a = m.M
	goto u
ct:
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
cx:
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ap == 0 {
		aR = ao
		bf = 0
		goto ai
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		aR = ao
		bf = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	aR = ao
	bf = ap
	goto ai
cu:
	jT = m.Env.PyObject_GetAttr(m, P, dT)
	a = m.M
	Z = jT
	goto cv
ci:
	ci = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ef = ci
cz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto ah
cy:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto ah
	}
	ef = ee
	goto cz
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	ka = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
cb:
	kk = m.Env.PyObject_GetAttr(m, ck, en)
	a = m.M
	u = kk
	goto cc
ce:
	cm = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	es = cm
cB:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto ad
cA:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		goto ad
	}
	es = er
	goto cB
ca:
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eH {
		J = as
		n = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eH + 1
	J = as
	n = ar
	goto t
T:
	kF = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	bm = kF
	goto S
aH:
	if eM&67108864 == 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= cs {
		goto cC
	}
	cy = 0
aS:
	bm = cy
	goto S
cD:
	v = l1
	A = 210
	goto d
b0:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aT
	}
	kq = m.G11
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eK, kr)
	a = m.M
	if ks != 0 {
		goto cE
	}
	v = l1
	A = 210
	goto d
aT:
	eL = Fn8201(m, cn)
	a = m.M
	if eL == 0 {
		goto cD
	}
	o = eL
	goto aG
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
o:
	eS = aW
	goto b3
b1:
	cr = n
cF:
	if cr == 0 {
		goto cG
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eR != o {
		cr = eR
		goto cF
	}
	aW = eN
	goto o
b2:
	cp = co + 16
	cq = eO + -1
cH:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	eQ = base.B2i32(eP == o)
	if eP == o {
		aW = eQ
		goto o
	}
	if cq != 0 {
		cp = cp + 4
		cq = cq + -1
		goto cH
	}
	aW = eQ
	goto o
cG:
	ky = m.G14
	aW = base.B2i32(o == ky)
	goto o
cC:
	ct = o + 16
	eT = cs
cI:
	kz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n == kz {
		goto cJ
	}
	eU = eT + -1
	if eU != 0 {
		ct = ct + 4
		eT = eU
		goto cI
	}
	cu = 0
cK:
	at = *(*int32)(unsafe.Add(a, uint32(o+16+cu<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < kB {
		goto p
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if kC&64 == 0 {
		goto p
	}
	bl = 1
	if n == at {
		aX = bl
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cv == 0 {
		goto cL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if eV < 1 {
		goto p
	}
	cw = cv + 16
	eW = eV
cM:
	kD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if kD == at {
		aX = bl
		goto q
	}
	eX = eW + -1
	if eX == 0 {
		goto p
	}
	cw = cw + 4
	eW = eX
	goto cM
cJ:
	cy = 1
	goto aS
q:
	cy = aX
	goto aS
cN:
	aX = 0
	goto q
p:
	eZ = cu + 1
	if eZ != cs {
		cu = eZ
		goto cK
	}
	goto cN
cL:
	cx = n
cO:
	if cx == 0 {
		goto cP
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if eY != at {
		cx = eY
		goto cO
	}
	aX = bl
	goto q
cP:
	kE = m.G14
	if at == kE {
		aX = bl
		goto q
	}
	goto p
b4:
	kK = m.Env.PyObject_GetAttr(m, cA, e8)
	a = m.M
	x = kK
	goto b5
bS:
	kU = m.Env.PyObject_GetAttr(m, cD, fI)
	a = m.M
	y = kU
	goto bT
bW:
	k0 = m.Env.PyObject_GetAttr(m, cF, fT)
	a = m.M
	z = k0
	goto bX
bM:
	av = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	gi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gi + 1
cQ:
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	if aw == 0 {
		a1 = av
		bG = 0
		goto L
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gj {
		a1 = av
		bG = aw
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj + 1
	a1 = av
	bG = aw
	goto L
bN:
	li = m.Env.PyObject_GetAttr(m, U, gl)
	a = m.M
	ab = li
	goto bO
bz:
	ay = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK + 1
cR:
	az = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	if az == 0 {
		bK = 0
		a4 = ay
		goto K
	}
	gL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gL {
		bK = az
		a4 = ay
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gL + 1
	bK = az
	a4 = ay
	goto K
bA:
	lx = m.Env.PyObject_GetAttr(m, V, gN)
	a = m.M
	ac = lx
	goto bB
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 != 0 {
		goto cS
	}
	hk = 0
	bM = hk
	ba = hk
aj:
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[106])))
	W = Fn8188(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	hn = 224
	if W == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	lY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[118])))
	lZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hp == 0 {
		goto cT
	}
	l3 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, W, ho)
	a = m.M
	ae = l3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	if ae == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l5 = Fn8234(m, ba, ae)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aV
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	Fn8228(m, l1, ba, a9, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	if l5 != 0 {
		goto cV
	}
	h = l1
	i = 203
	j = e
	l = f
	k = g
	goto a
bE:
	lC = m.Env.PyObject_GetAttr(m, cM, gV)
	a = m.M
	F = lC
	goto bF
bH:
	lI = m.Env.PyObject_GetAttr(m, cO, g5)
	a = m.M
	K = lI
	goto bI
cS:
	aC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hl + 1
cW:
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD == 0 {
		bM = 0
		ba = aC
		goto aj
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		bM = aD
		ba = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hm + 1
	bM = aD
	ba = aC
	goto aj
cT:
	l4 = m.Env.PyObject_GetAttr(m, W, ho)
	a = m.M
	ae = l4
	goto cU
cV:
	hu = m.G1
	Fn8198(m, hu+85782, 203, hu+1478)
	a = m.M
	Fn8378(m, l1, b+64, b+68, b+72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hv {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hv + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	l6 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[108])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l7 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if hx == 0 {
		goto cY
	}
	l8 = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, cR, hw)
	a = m.M
	L = l8
cZ:
	hy = 225
	if L != 0 {
		goto c0
	}
	p = 0
	q = hy
b:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn8164(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	Fn8164(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8164(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn8387(m, bb, b+52, b+48, b+44)
	a = m.M
	Fn8378(m, bb, b+24, b+20, b+16)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aW:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	mV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8384(m, bb, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8228(m, bb, mY, mZ, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	h = bb
	i = q
	j = e
	l = f
	k = g
	goto a
cY:
	l9 = m.Env.PyObject_GetAttr(m, cR, hw)
	a = m.M
	L = l9
	goto cZ
c0:
	hz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hz + 1
c1:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[109])))
	bQ = m.Env.PyObject_VectorcallMethod(m, mb, b+8, int32(-2147483647), bP)
	a = m.M
	Fn8164(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	hA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hA {
		goto aX
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hB
	if hB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if bQ == 0 {
		p = bP
		q = hy
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aY
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	mc = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[110])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	md = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if hG == hE {
		goto c2
	}
	me = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, cS, hF)
	a = m.M
	G = me
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	hH = 226
	if G != 0 {
		goto c4
	}
	p = 0
	q = hH
	goto b
c2:
	mf = m.Env.PyObject_GetAttr(m, cS, hF)
	a = m.M
	G = mf
	goto c3
c4:
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hI + 1
c5:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[109])))
	bS = m.Env.PyObject_VectorcallMethod(m, mh, b+8, int32(-2147483647), bR)
	a = m.M
	Fn8164(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR
	hJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if bS == hL {
		p = bR
		q = hH
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hM {
		goto a0
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hN
	if hN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cT = 227
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[106])))
	X = Fn8188(m, mj)
	a = m.M
	if X == 0 {
		p = 0
		q = cT
		goto b
	}
	mk = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[119])))
	ml = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hP == 0 {
		goto c6
	}
	mm = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, X, hO)
	a = m.M
	af = mm
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		p = X
		q = cT
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hQ {
		goto a1
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hR
	if hR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = m.Env.PyObject_IsInstance(m, mo, af)
	a = m.M
	if hS != -1 {
		goto c8
	}
	p = 0
	q = cT
	goto b
c6:
	mn = m.Env.PyObject_GetAttr(m, X, hO)
	a = m.M
	af = mn
	goto c7
c8:
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	if hS != 0 {
		goto a3
	}
	mp = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[120])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if hW == 0 {
		goto c9
	}
	mr = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, cU, hV)
	a = m.M
	B = mr
da:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bT = 228
	if B != 0 {
		goto db
	}
	p = 0
	q = bT
	goto b
g:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	p = ip
	q = ah
	goto b
a4:
	mR = m.Env.PyThreadState_Get(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8228(m, mR, mS, bO, mT)
	a = m.M
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = io
	ah = 235
	ai = b + 72
	goto g
a3:
	mD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[121])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if ia == 0 {
		goto dc
	}
	mF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, cW, h9)
	a = m.M
	C = mF
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ib = 230
	if C != 0 {
		goto de
	}
	p = 0
	q = ib
	goto b
c9:
	ms = m.Env.PyObject_GetAttr(m, cU, hV)
	a = m.M
	B = ms
	goto da
db:
	mt = m.G31
	if B == mt {
		goto a5
	}
	mu = m.G30
	if B == mu {
		goto a5
	}
	mv = m.G5
	if B != mv {
		goto df
	}
a5:
	mw = m.G31
	hZ = base.B2i32(B == mw)
dg:
	h0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a6:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	if hZ == h2 {
		goto a4
	}
	mx = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[120])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	my = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if h4 == 0 {
		goto dh
	}
	mz = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, cV, h3)
	a = m.M
	ag = mz
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if ag != 0 {
		goto dj
	}
	p = 0
	q = bT
	goto b
df:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hY < hX {
		p = hX
		q = bT
		goto b
	}
	hZ = hY
	goto dg
dh:
	mA = m.Env.PyObject_GetAttr(m, cV, h3)
	a = m.M
	ag = mA
	goto di
dj:
	h5 = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[122])))
	h6 = m.Env.PySequence_Contains(m, ag, mC)
	a = m.M
	if h6 < h5 {
		p = h5
		q = bT
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h7 {
		goto a7
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h8
	if h8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if h6 != 1 {
		goto a4
	}
	goto a3
dc:
	mG = m.Env.PyObject_GetAttr(m, cW, h9)
	a = m.M
	C = mG
	goto dd
de:
	mH = m.G31
	if C == mH {
		goto a8
	}
	mI = m.G30
	if C == mI {
		goto a8
	}
	mJ = m.G5
	if C != mJ {
		goto dk
	}
a8:
	mK = m.G31
	ie = base.B2i32(C == mK)
dl:
	ig = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ig {
		goto a9
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ih
	if ih != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	if ie == 0 {
		goto dm
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[103])))
	aE = Fn8188(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	if aE != 0 {
		goto dn
	}
	p = 0
	q = 231
	goto b
dk:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if id < ic {
		p = ic
		q = ib
		goto b
	}
	ie = id
	goto dl
dm:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[113])))
	aF = Fn8188(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF != 0 {
		goto do
	}
	p = 0
	q = 233
	goto b
dn:
	ii = 0
	mN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn8233(m, aE, ii, ii, mN)
	a = m.M
	cX = 231
	cY = b + 40
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		ah = cX
		ai = cY
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		ah = cX
		ai = cY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = cX
	ai = cY
	goto g
do:
	il = 0
	mQ = m.G5
	Fn8233(m, aF, il, il, mQ)
	a = m.M
	cZ = 233
	c0 = b + 40
	im = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < im {
		ah = cZ
		ai = c0
		goto g
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = in
	if in != 0 {
		ah = cZ
		ai = c0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = cZ
	ai = c0
	goto g
}
func Fn9006(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, jY, b, dp, jZ, ch, j0, bd, dq, dr, j1, j2, j3, ds, ae, ci int32
	var dt, du, dv, j4, dw, j5, dx, j6, j7, cj, dy, dz, j8, ck, j9, be int32
	var dA, dB, ka, kb, kc, dC, af, dD, dE, dF, kd, dG, ke, dH, kf, kg int32
	var ag, dI, dJ, dK, kh, dL, ki, dM, kj, kk, ah, dN, dO, dP, dQ, kl int32
	var cl, km, bf, dR, dS, kn, ko, kp, dT, F, kq, dU, kr, dV, ks, kt int32
	var aD, dW, dX, bQ, cm, ku, kv, kw, dY, dZ, kx, ky, G, d0, d1, d2 int32
	var d3, cn, d4, kz, co, kA, bg, d5, d6, kB, kC, kD, d7, ai, kE, d8 int32
	var kF, d9, kG, kH, aE, ea, eb, bR, cp, kI, kJ, kK, ec, ed, kL, kM int32
	var aF, ee, ef, eg, eh, ei, ej, bS, cq, kN, kO, kP, ek, el, kQ, kR int32
	var aG, em, en, eo, ep, eq, bT, kS, er, es, et, aH, eu, kT, cr, kU int32
	var bh, ev, ew, kV, kW, kX, ex, aj, ey, ez, eA, kY, eB, kZ, cs, k0 int32
	var bi, eC, eD, k1, k2, k3, eE, ak, k4, eF, k5, eG, k6, k7, aI, eH int32
	var eI, bU, ct, k8, k9, la, eJ, eK, lb, lc, w, eL, eM, eN, eO, ld int32
	var le, eP, eQ, eR, lf, cu, cv, eS, eT, lg, cw, lh, bj, eU, eV, li int32
	var lj, lk, eW, al, eX, eY, eZ, ll, e0, lm, cx, ln, bk, e1, e2, lo int32
	var lp, lq, e3, am, lr, e4, ls, e5, lt, lu, aJ, e6, e7, bV, cy, lv int32
	var lw, lx, e8, e9, ly, lz, q, fa, fb, fc, fd, lA, lB, lC, fe, ff int32
	var fg, lD, cz, cA, fh, fi, lE, cB, lF, bl, fj, fk, lG, lH, lI, fl int32
	var an, fm, fn, fo, fp, lJ, cC, lK, bm, fq, fr, lL, lM, lN, fs, ao int32
	var lO, ft, lP, fu, lQ, lR, aK, fv, fw, bW, cD, lS, lT, lU, fx, fy int32
	var lV, lW, ap, fz, fA, fB, fC, bX, cE, fD, fE, lX, lY, aL, fF, fG int32
	var fH, lZ, fI, l1, fJ, l2, l3, R, fK, fL, l4, l5, aM, fM, fN, fO int32
	var fP, fQ, l6, fR, l7, fS, l8, l9, H, ma, fT, mb, fU, mc, md, aq int32
	var fV, fW, fX, me, mf, fY, fZ, f0, mg, f1, mh, f2, mi, mj, r, mk int32
	var f3, ml, f4, mm, mn, s, bY, f5, f6, cF, aN, f7, mo, f8, cG, f9 int32
	var ga, gb, gc, gd, ge, cH, gf, gg, gh, gi, gj, mp, mq, aO, gk, gl int32
	var gm, cI, mr, gn, ms, gp, mt, mu, x, mv, mw, I, mx, my, S, mz int32
	var mA, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, mB, gC, mC int32
	var gD, mD, mE, T, mF, mG, aP, gE, gF, gG, gH, gI, mH, gJ, mI, gK int32
	var mJ, mK, J, mL, gL, mM, gM, mN, mO, f, gN, gO, gP, cJ, gQ, gR int32
	var cK, gS, mP, mQ, K, cL, gT, gU, mR, mS, gV, gW, mT, mU, gX, mV int32
	var mW, gY, bZ, gZ, g0, mX, g1, mY, g2, mZ, m0, U, g3, cM, m1, m2 int32
	var aQ, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, L, he, hf, hg, hh int32
	var hi, hj, hk, d, m3, m4, aR, hl, hm, hn, m5, ho, m6, hp, m7, m8 int32
	var y, m9, na, N, nb, nc, V, nd, ne, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, nf, hC, ng, hD, nh, ni, z, nj, nk, O, nl int32
	var nm, W, nn, no, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var np, hQ, nq, hR, nr, ns, X, nt, nu, aS, hS, hT, hU, hV, hW, nv int32
	var nw, P, nx, hX, ny, hY, nz, nA, aT, bn, nB, nC, cN, cO, hZ, h0 int32
	var h1, h2, cP, h3, h4, bo, e, h5, h6, h7, h8, cQ, h9, ia, cR, ib int32
	var nD, nE, cS, A, ic, id, nF, nG, ie, ig, nH, nI, ih, ii, ij, ik int32
	var il, nJ, nK, Q, im, nL, in, nM, io, nN, nO, aU, ip, nP, nQ, cT int32
	var cU, iq, ir, is, it, bp, iu, cV, iv, l, iw, ix, iy, iz, iA, bq int32
	var nR, nS, iB, nT, nU, nV, iC, nW, iD, nX, nY, ar, nZ, n0, aV, iE int32
	var iF, iG, iH, iI, iJ, b0, iK, cW, iL, iM, iN, cX, cY, cZ, b1, iO int32
	var n, o, n1, c0, iP, n2, n3, iQ, n4, n5, n6, c, c1, iR, iS, n7 int32
	var n8, n9, oa, iT, ob, c2, iU, iV, c3, oc, iW, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, b2, as, oo, op, aW, iX, iY, iZ, i0, i1 int32
	var i2, c4, i3, i4, oq, i5, b3, or, os, ot, i6, aX, ou, ov, aY, i7 int32
	var i8, ow, br, i9, ja, jb, jc, ox, oy, bs, jd, je, b4, jf, jg, jh int32
	var b5, b6, ji, jj, jk, jl, c5, c6, c7, c8, b7, b8, b9, ca, cb, c9 int32
	var aZ, a0, jm, jn, jo, jp, jq, da, jr, js, cc, jt, Y, Z, db, dc int32
	var dd, de, bt, bu, ju, jv, jw, jx, jy, jz, cd, ce, jA, aa, ab, ac int32
	var ad, cf, bv, at, bw, bx, by, bz, bA, bB, jB, jC, df, dg, dh, di int32
	var dj, dk, dl, dm, au, av, aw, ax, ay, az, aA, aB, jD, jE, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, jF, jG, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, jH, jI, jJ, jK, dn, p int32
	var jL, t, u, v, jM, g, h, i, j, k, jN, aC, B, C, D, E int32
	var cg, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	do = 0
	jY = m.G0
	b = jY - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = do
	dp = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[123])))
	ch = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[124])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, ch, j0)
	a = m.M
	if bd == do {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dq {
		ae = bd
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq + 1
	ae = bd
N:
	ci = 0
	dt = m.Env.PyObject_IsInstance(m, l0, ae)
	a = m.M
	if dt != -1 {
		goto bX
	}
	aa = ae
	ab = ci
	ac = 71
	ad = 0
e:
	cf = 0
	bv = cf
	at = aa
	bw = ab
	bx = ac
	by = ad
	bz = cf
	bA = cf
	bB = cf
i:
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	df = bw
	dg = bB
	dh = bx
	di = by
	dj = bv
	dk = bz
	dl = bA
bY:
	dm = 0
	if dk == dm {
		bC = dm
		bD = df
		bE = dg
		bF = dh
		bG = di
		bH = dj
		bI = dl
		goto s
	}
	au = dm
	av = df
	aw = dg
	ax = dh
	ay = di
	az = dj
	aA = dk
	aB = dl
j:
	jD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jD {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jE
	if jE != 0 {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bC = au
	bD = av
	bE = aw
	bF = ax
	bG = ay
	bH = az
	bI = aB
s:
	if bI == 0 {
		a1 = bC
		a2 = bD
		a3 = bE
		a4 = bF
		a5 = bG
		a6 = bH
		goto k
	}
	bJ = bC
	bK = bD
	bL = bE
	bM = bF
	bN = bG
	bO = bH
	bP = bI
P:
	jF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jF {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jG
	if jG != 0 {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a1 = bJ
	a2 = bK
	a3 = bL
	a4 = bM
	a5 = bN
	a6 = bO
k:
	if a1 == 0 {
		g = a2
		h = a3
		i = a4
		j = a5
		k = a6
		goto a
	}
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
t:
	jH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jH {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jI
	if jI != 0 {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	g = a8
	h = a9
	i = ba
	j = bb
	k = bc
a:
	jN = m.G1
	Fn8873(m, jN+57425, i, jN+775)
	a = m.M
	aC = 0
	B = g
	C = h
	D = j
	E = k
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cg == 0 {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jO {
		goto u
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jP
	if jP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jQ {
		goto v
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jR
	if jR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jS {
		goto w
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jT
	if jT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jU {
		goto x
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jV
	if jV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jW {
		goto y
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jX
	if jX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	m.G0 = b + 16
	return aC
c:
	jM = 0
	g = t
	h = jM
	i = u
	j = v
	k = jM
	goto a
b:
	jL = 0
	t = jL
	u = p
	v = jL
	goto c
Q:
	p = 71
	goto b
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bZ
	}
	j1 = m.G11
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, dr, j2)
	a = m.M
	if j3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ds = Fn8880(m, ch)
	a = m.M
	if ds == 0 {
		goto Q
	}
	ae = ds
	goto N
R:
	dn = 0
	aC = jJ
	B = jK
	C = dn
	D = dn
	E = dn
	goto g
l:
	p = 73
	goto b
bX:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if dt == 0 {
		goto b0
	}
	j4 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[126])))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if dx == 0 {
		goto b1
	}
	j6 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l0, dw)
	a = m.M
	cj = j6
b2:
	dy = 0
	if cj != 0 {
		jJ = cj
		jK = dy
		goto R
	}
	t = dy
	u = 72
	v = 0
	goto c
b0:
	dz = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[123])))
	ck = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[125])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, j8, ck, j9)
	a = m.M
	if be == 0 {
		goto b3
	}
	dA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dA {
		af = be
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dA + 1
	af = be
T:
	dD = m.Env.PyObject_IsInstance(m, l0, af)
	a = m.M
	if dD != -1 {
		goto b4
	}
	aa = af
	ab = ci
	ac = 73
	ad = 0
	goto e
b1:
	j7 = m.Env.PyObject_GetAttr(m, l0, dw)
	a = m.M
	cj = j7
	goto b2
b3:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b5
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, dB, kb)
	a = m.M
	if kc == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dC = Fn8880(m, ck)
	a = m.M
	if dC == 0 {
		goto l
	}
	af = dC
	goto T
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if dD == 0 {
		goto V
	}
	kd = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[127])))
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if dH == 0 {
		goto b6
	}
	kf = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, l0, dG)
	a = m.M
	ag = kf
b7:
	if ag == 0 {
		goto l
	}
	dI = m.Env.PyObject_Size(m, ag)
	a = m.M
	if dI == -1 {
		jz = ag
		goto W
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	kh = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[128])))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if dM == 0 {
		goto b8
	}
	kj = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, l0, dL)
	a = m.M
	ah = kj
b9:
	if ah == 0 {
		goto l
	}
	dN = m.Env.PyObject_Size(m, ah)
	a = m.M
	if dN == -1 {
		jz = ah
		goto W
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		goto Y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dP
	if dP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	if dI != dN {
		goto V
	}
	dQ = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
	cl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[129])))
	km = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cl, km)
	a = m.M
	if bf == 0 {
		goto ca
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dR {
		F = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dR + 1
	F = bf
Z:
	kq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[127])))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dV == 0 {
		goto cb
	}
	ks = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, l0, dU)
	a = m.M
	aD = ks
cc:
	if aD == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dW = b + 4
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[130])))
	cm = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[131])))
	if cm != ku {
		goto ce
	}
	dY = 24
cf:
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ+dY)))
	if dZ == 0 {
		goto aa
	}
	kx = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bQ, dW, -2147483646, 0)
	a = m.M
	G = kx
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ac:
	cn = 0
	if G != 0 {
		goto ch
	}
	t = cn
	u = 75
	v = 0
	goto c
m:
	jA = 0
	aa = cd
	ab = jA
	ac = ce
	ad = jA
	goto e
W:
	cd = jz
	ce = 73
	goto m
ad:
	p = 75
	goto b
ae:
	ju = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ju {
		goto af
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jv
	if jv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	jw = 76
	if bu == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	t = cn
	u = jw
	v = 0
	goto c
A:
	bu = 0
	goto ae
ag:
	p = 78
	goto b
B:
	p = 79
	goto b
C:
	bt = 0
	au = dc
	av = bt
	aw = bt
	ax = dd
	ay = bt
	az = bt
	aA = de
	aB = bt
	goto j
d:
	db = 0
	aC = Y
	B = db
	C = Z
	D = db
	E = db
	goto g
ah:
	Y = jt
	Z = 0
	goto d
ai:
	Y = cv
	Z = eS
	goto d
aj:
	p = 80
	goto b
ak:
	cc = 0
	a7 = jr
	a8 = cc
	a9 = cc
	ba = js
	bb = cc
	bc = cc
	goto t
D:
	p = 81
	goto b
al:
	Y = cA
	Z = fh
	goto d
am:
	p = 82
	goto b
an:
	da = 0
	bJ = da
	bK = jn
	bL = da
	bM = jo
	bN = jp
	bO = da
	bP = jq
	goto P
h:
	jm = 0
	jn = jm
	jo = aZ
	jp = jm
	jq = a0
	goto an
E:
	p = 83
	goto b
ao:
	p = 85
	goto b
n:
	c9 = 0
	bv = c9
	at = b7
	bw = b8
	bx = b9
	by = ca
	bz = c9
	bA = cb
	bB = c9
	goto i
F:
	b7 = c5
	b8 = 0
	b9 = c6
	ca = c7
	cb = c8
	goto n
ap:
	p = 86
	goto b
aq:
	jl = 0
	b7 = ji
	b8 = jl
	b9 = jj
	ca = jl
	cb = jk
	goto n
o:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[132])))
	aR = Fn8869(m, m4)
	a = m.M
	if aR != 0 {
		goto ci
	}
	t = d
	u = 100
	v = cI
	goto c
ar:
	d = 0
	goto o
as:
	hk = 0
	aC = hi
	B = f
	C = hk
	D = hj
	E = hk
	goto g
cd:
	he = 75
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto at
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	if hh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = 0
	u = he
	v = hf
	goto c
V:
	eu = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[123])))
	cr = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[133])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cr, kU)
	a = m.M
	if bh == 0 {
		goto cj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ev {
		aj = bh
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ev + 1
	aj = bh
au:
	ey = m.Env.PyObject_IsInstance(m, l0, aj)
	a = m.M
	if ey != -1 {
		goto ck
	}
	aa = aj
	ab = ci
	ac = 78
	ad = 0
	goto e
b6:
	kg = m.Env.PyObject_GetAttr(m, l0, dG)
	a = m.M
	ag = kg
	goto b7
b8:
	kk = m.Env.PyObject_GetAttr(m, l0, dL)
	a = m.M
	ah = kk
	goto b9
ca:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto cl
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, dS, ko)
	a = m.M
	if kp == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dT = Fn8880(m, cl)
	a = m.M
	if dT == 0 {
		goto ad
	}
	F = dT
	goto Z
cb:
	kt = m.Env.PyObject_GetAttr(m, l0, dU)
	a = m.M
	aD = kt
	goto cc
aa:
	ky = m.Env.PyObject_VectorcallDict(m, bQ, dW, int32(-2147483646), int32(0))
	a = m.M
	G = ky
	goto cg
ce:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+85)))
	if kv&8 == 0 {
		goto aa
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	dY = kw
	goto cf
ch:
	d4 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[123])))
	co = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[129])))
	kA = *(*int32)(unsafe.Add(a, uint32(co)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kz, co, kA)
	a = m.M
	if bg == 0 {
		goto cm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		ai = bg
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
	ai = bg
av:
	kE = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[128])))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if d9 == 0 {
		goto cn
	}
	kG = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, l0, d8)
	a = m.M
	aE = kG
co:
	if aE == 0 {
		bu = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ea = b + 4
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[130])))
	cp = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[131])))
	if cp != kI {
		goto cp
	}
	ec = 24
cq:
	ed = *(*int32)(unsafe.Add(a, uint32(bR+ec)))
	if ed == 0 {
		goto aw
	}
	kL = m.T0[ed].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, ea, -2147483646, 0)
	a = m.M
	aF = kL
cr:
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto ay
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	if aF == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ei = b + 4
	ej = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[134])))
	cq = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[131])))
	if cq != kN {
		goto cs
	}
	ek = 24
ct:
	el = *(*int32)(unsafe.Add(a, uint32(bS+ek)))
	if el == 0 {
		goto az
	}
	kQ = m.T0[el].(func(*base.Module, int32, int32, int32, int32) int32)(m, bS, ei, -2147483646, 0)
	a = m.M
	aG = kQ
cu:
	em = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	eq = 74
	if aG == 0 {
		p = eq
		goto b
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	kS = m.G9
	er = Fn8871(m, kS, b+4, -2147483647, bT)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	aH = 0
	if er != 0 {
		aC = er
		B = bT
		C = aH
		D = aH
		E = aH
		goto g
	}
	g = bT
	h = aH
	i = eq
	j = aH
	k = aH
	goto a
cm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cv
	}
	kB = m.G11
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d6, kC)
	a = m.M
	if kD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	d7 = Fn8880(m, co)
	a = m.M
	if d7 == 0 {
		goto A
	}
	ai = d7
	goto av
cn:
	kH = m.Env.PyObject_GetAttr(m, l0, d8)
	a = m.M
	aE = kH
	goto co
aw:
	kM = m.Env.PyObject_VectorcallDict(m, bR, ea, int32(-2147483646), int32(0))
	a = m.M
	aF = kM
	goto cr
cp:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+85)))
	if kJ&8 == 0 {
		goto aw
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	ec = kK
	goto cq
az:
	kR = m.Env.PyObject_VectorcallDict(m, bS, ei, int32(-2147483646), int32(0))
	a = m.M
	aG = kR
	goto cu
cs:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kO&8 == 0 {
		goto az
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	ek = kP
	goto ct
cj:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, ew, kW)
	a = m.M
	if kX == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn8880(m, cr)
	a = m.M
	if ex == 0 {
		goto ag
	}
	aj = ex
	goto au
ck:
	ez = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	kY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[123])))
	if ey == 0 {
		goto cx
	}
	kZ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[129])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cs, k0)
	a = m.M
	if bi == 0 {
		goto cy
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eC {
		ak = bi
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eC + 1
	ak = bi
aE:
	k4 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[135])))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if eG == 0 {
		goto cz
	}
	k6 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	aI = k6
cA:
	if aI != 0 {
		goto cB
	}
	dc = 0
	dd = 79
	de = ak
	goto C
cx:
	lg = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[136])))
	lh = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cw, lh)
	a = m.M
	if bj == 0 {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eU {
		al = bj
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU + 1
	al = bj
aF:
	eX = m.Env.PyObject_IsInstance(m, l0, al)
	a = m.M
	if eX != -1 {
		goto cD
	}
	jr = al
	js = 80
	goto ak
cy:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cE
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	eE = Fn8880(m, cs)
	a = m.M
	if eE == 0 {
		goto B
	}
	ak = eE
	goto aE
cz:
	k7 = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	aI = k7
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	eH = b + 4
	eI = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[130])))
	ct = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131])))
	if ct != k8 {
		goto cF
	}
	eJ = 24
cG:
	eK = *(*int32)(unsafe.Add(a, uint32(bU+eJ)))
	if eK == 0 {
		goto aG
	}
	lb = m.T0[eK].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, eH, -2147483646, 0)
	a = m.M
	w = lb
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aI:
	if w == 0 {
		goto B
	}
	ld = *(*int32)(unsafe.Add(a, uint32(w)+4))
	le = m.G21
	if ld != le {
		goto cI
	}
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eP {
		jt = w
		goto ah
	}
	eQ = eP + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eQ
	cu = eQ
	cv = w
cJ:
	eS = 0
	if 1073741823 < cu {
		goto ai
	}
	eT = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = cv
	Z = eS
	goto d
aG:
	lc = m.Env.PyObject_VectorcallDict(m, bU, eH, int32(-2147483646), int32(0))
	a = m.M
	w = lc
	goto cH
cF:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if k9&8 == 0 {
		goto aG
	}
	la = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eJ = la
	goto cG
cI:
	eR = m.Env.PySequence_Tuple(m, w)
	a = m.M
	if eR == 0 {
		cd = w
		ce = 79
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = lf
	cv = eR
	goto cJ
cC:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto cK
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eV, lj)
	a = m.M
	if lk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eW = Fn8880(m, cw)
	a = m.M
	if eW == 0 {
		goto aj
	}
	al = eW
	goto aF
cD:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	ll = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[123])))
	if eX == 0 {
		goto cL
	}
	lm = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[129])))
	ln = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cx, ln)
	a = m.M
	if bk == 0 {
		goto cM
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		am = bk
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e1 + 1
	am = bk
aK:
	lr = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[135])))
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if e5 == 0 {
		goto cN
	}
	lt = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	aJ = lt
cO:
	if aJ != 0 {
		goto cP
	}
	dc = 0
	dd = 81
	de = am
	goto C
cL:
	lE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[137])))
	lF = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cB, lF)
	a = m.M
	if bl == 0 {
		goto cQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fj {
		an = bl
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj + 1
	an = bl
aL:
	fm = m.Env.PyObject_IsInstance(m, l0, an)
	a = m.M
	if fm != -1 {
		goto cR
	}
	aZ = 82
	a0 = an
	goto h
cM:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	lo = m.G11
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e2, lp)
	a = m.M
	if lq == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn8880(m, cx)
	a = m.M
	if e3 == 0 {
		goto D
	}
	am = e3
	goto aK
cN:
	lu = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	aJ = lu
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e6 = b + 4
	e7 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[130])))
	cy = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[131])))
	if cy != lv {
		goto cT
	}
	e8 = 24
cU:
	e9 = *(*int32)(unsafe.Add(a, uint32(bV+e8)))
	if e9 == 0 {
		goto aM
	}
	ly = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bV, e6, -2147483646, 0)
	a = m.M
	q = ly
cV:
	fa = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto aO
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	if q == 0 {
		goto D
	}
	lA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lB = m.G20
	if lA != lB {
		goto aP
	}
	lC = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if lC == 0 {
		goto aP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		jt = q
		goto ah
	}
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	cz = ff
	cA = q
cW:
	fh = 0
	if 1073741823 < cz {
		goto al
	}
	fi = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = cA
	Z = fh
	goto d
aM:
	lz = m.Env.PyObject_VectorcallDict(m, bV, e6, int32(-2147483646), int32(0))
	a = m.M
	q = lz
	goto cV
cT:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if lw&8 == 0 {
		goto aM
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	e8 = lx
	goto cU
aP:
	fg = m.Env.PySequence_List(m, q)
	a = m.M
	if fg == 0 {
		jr = q
		js = 81
		goto ak
	}
	lD = *(*int32)(unsafe.Add(a, uint32(q)))
	cz = lD
	cA = fg
	goto cW
cQ:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cX
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, fk, lH)
	a = m.M
	if lI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fl = Fn8880(m, cB)
	a = m.M
	if fl == 0 {
		goto am
	}
	an = fl
	goto aL
cR:
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fn {
		goto aQ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	if fo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	if fm == 0 {
		goto cY
	}
	fp = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[123])))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[129])))
	lK = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, cC, lK)
	a = m.M
	if bm == 0 {
		goto cZ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fq {
		ao = bm
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fq + 1
	ao = bm
aR:
	lO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[135])))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fu == 0 {
		goto c0
	}
	lQ = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, l0, ft)
	a = m.M
	aK = lQ
c1:
	if aK != 0 {
		goto c2
	}
	dc = 0
	dd = 83
	de = ao
	goto C
cY:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[138])))
	aL = Fn8869(m, lY)
	a = m.M
	if aL == 0 {
		goto ao
	}
	fF = m.Env.PyObject_IsInstance(m, l0, aL)
	a = m.M
	if fF != -1 {
		goto c3
	}
	cd = aL
	ce = 85
	goto m
cZ:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c4
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, fr, lM)
	a = m.M
	if lN == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fs = Fn8880(m, cC)
	a = m.M
	if fs == 0 {
		goto E
	}
	ao = fs
	goto aR
c0:
	lR = m.Env.PyObject_GetAttr(m, l0, ft)
	a = m.M
	aK = lR
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fv = b + 4
	fw = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[130])))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[131])))
	if cD != lS {
		goto c5
	}
	fx = 24
c6:
	fy = *(*int32)(unsafe.Add(a, uint32(bW+fx)))
	if fy == 0 {
		goto aS
	}
	lV = m.T0[fy].(func(*base.Module, int32, int32, int32, int32) int32)(m, bW, fv, -2147483646, 0)
	a = m.M
	ap = lV
c7:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto aT
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	fB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	if ap == 0 {
		goto E
	}
	bX = m.Env.PySet_New(m, ap)
	a = m.M
	if bX != 0 {
		goto c8
	}
	aZ = 83
	a0 = ap
	goto h
aS:
	lW = m.Env.PyObject_VectorcallDict(m, bW, fv, int32(-2147483646), int32(0))
	a = m.M
	ap = lW
	goto c7
c5:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+85)))
	if lT&8 == 0 {
		goto aS
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	fx = lU
	goto c6
c8:
	cE = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		Y = bX
		Z = cE
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		Y = bX
		Z = cE
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Y = bX
	Z = cE
	goto d
c3:
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if fF == 0 {
		goto f
	}
	lZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[139])))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fJ == 0 {
		goto c9
	}
	l2 = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, l0, fI)
	a = m.M
	R = l2
da:
	if R == 0 {
		goto ao
	}
	fK = 85
	fL = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[140])))
	aM = Fn8869(m, l5)
	a = m.M
	if aM != 0 {
		goto db
	}
	aa = R
	ab = 0
	ac = fK
	ad = fL
	goto e
f:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[141])))
	aO = Fn8869(m, mq)
	a = m.M
	if aO != 0 {
		goto dc
	}
	p = 90
	goto b
c9:
	l3 = m.Env.PyObject_GetAttr(m, l0, fI)
	a = m.M
	R = l3
	goto da
db:
	fM = m.Env.PyObject_IsInstance(m, R, aM)
	a = m.M
	if fM == -1 {
		c5 = R
		c6 = fK
		c7 = fL
		c8 = aM
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		goto aW
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fO
	if fO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fP {
		goto aX
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fQ
	if fQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	if fM == 0 {
		goto f
	}
	l6 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[139])))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fS == 0 {
		goto dd
	}
	l8 = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l0, fR)
	a = m.M
	H = l8
de:
	if H == 0 {
		goto ap
	}
	ma = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[142])))
	mb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fU == 0 {
		goto df
	}
	mc = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, H, fT)
	a = m.M
	aq = mc
dg:
	if aq != 0 {
		goto dh
	}
	aZ = 86
	a0 = H
	goto h
dd:
	l9 = m.Env.PyObject_GetAttr(m, l0, fR)
	a = m.M
	H = l9
	goto de
df:
	md = m.Env.PyObject_GetAttr(m, H, fT)
	a = m.M
	aq = md
	goto dg
dh:
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fV {
		goto aY
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fW
	if fW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	fX = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[143])))
	fY = Fn8872(m, aq, mf)
	a = m.M
	if !(fX <= fY) {
		aa = aq
		ab = fX
		ac = 86
		ad = 0
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aZ:
	if fY == 0 {
		goto f
	}
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[144])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f2 == 0 {
		goto di
	}
	mi = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, l0, f1)
	a = m.M
	r = mi
dj:
	if r == 0 {
		goto ap
	}
	mk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[145])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if f4 == 0 {
		goto dk
	}
	mm = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l0, f3)
	a = m.M
	s = mm
dl:
	bY = 86
	if s == 0 {
		cd = r
		ce = bY
		goto m
	}
	f5 = 0
	f6 = Fn9007(m, r, s)
	a = m.M
	if f6 < f5 {
		c5 = r
		c6 = bY
		c7 = f5
		c8 = s
		goto F
	}
	if f6 == 0 {
		goto dm
	}
	cF = 0
	aN = m.Env.PyList_New(m, cF)
	a = m.M
	if aN == cF {
		c5 = r
		c6 = bY
		c7 = cF
		c8 = s
		goto F
	}
	f7 = 0
	mo = m.Env.PyObject_RichCompare(m, s, aN, int32(2))
	a = m.M
	f8 = Fn8994(m, mo)
	a = m.M
	if f7 <= f8 {
		goto dn
	}
	cG = 0
	bv = cG
	at = r
	bw = cG
	bx = bY
	by = f7
	bz = aN
	bA = s
	bB = cG
	goto i
di:
	mj = m.Env.PyObject_GetAttr(m, l0, f1)
	a = m.M
	r = mj
	goto dj
dk:
	mn = m.Env.PyObject_GetAttr(m, l0, f3)
	a = m.M
	s = mn
	goto dl
dm:
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto a0
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gi {
		goto f
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
dn:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a2:
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	if f8 == 0 {
		goto f
	}
	cH = 0
	gf = m.Env.PySet_New(m, cH)
	a = m.M
	if gf != 0 {
		jJ = gf
		jK = cH
		goto R
	}
	t = cH
	u = 88
	v = 0
	goto c
dc:
	gk = m.Env.PyObject_IsInstance(m, l0, aO)
	a = m.M
	if gk == -1 {
		aZ = 90
		a0 = aO
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	cI = 0
	if gk == cI {
		d = cI
		goto o
	}
	mr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[146])))
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gp == 0 {
		goto do
	}
	mt = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l0, gn)
	a = m.M
	x = mt
dp:
	if x != 0 {
		goto dq
	}
	p = 91
	goto b
do:
	mu = m.Env.PyObject_GetAttr(m, l0, gn)
	a = m.M
	x = mu
	goto dp
dq:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[147])))
	I = Fn8869(m, mw)
	a = m.M
	if I == 0 {
		aZ = 91
		a0 = x
		goto h
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[148])))
	S = Fn8869(m, my)
	a = m.M
	if S == 0 {
		ji = I
		jj = 91
		jk = x
		goto aq
	}
	mz = m.Env.PyObject_IsInstance(m, x, I)
	a = m.M
	if mz != 0 {
		goto dr
	}
	mA = m.Env.PyObject_IsInstance(m, x, S)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto a5
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto a6
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	if mA == 0 {
		goto ar
	}
G:
	mB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[149])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if gD == 0 {
		goto ds
	}
	mD = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	T = mD
dt:
	if T != 0 {
		goto du
	}
	p = 92
	goto b
dr:
	gw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a8:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gy {
		goto a9
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gz
	if gz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto G
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto G
ds:
	mE = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	T = mE
	goto dt
du:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[124])))
	aP = Fn8869(m, mG)
	a = m.M
	if aP == 0 {
		aZ = 92
		a0 = T
		goto h
	}
	gE = m.Env.PyObject_IsInstance(m, T, aP)
	a = m.M
	if gE == -1 {
		ji = aP
		jj = 92
		jk = T
		goto aq
	}
	gF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bb:
	if gE == 0 {
		goto ar
	}
	mH = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[149])))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gK == 0 {
		goto dv
	}
	mJ = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, l0, gJ)
	a = m.M
	J = mJ
dw:
	if J != 0 {
		goto dx
	}
	p = 93
	goto b
dv:
	mK = m.Env.PyObject_GetAttr(m, l0, gJ)
	a = m.M
	J = mK
	goto dw
dx:
	mL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[126])))
	mM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if gM == 0 {
		goto dy
	}
	mN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, J, gL)
	a = m.M
	f = mN
dz:
	if f != 0 {
		goto dA
	}
	gN = 0
	aa = J
	ab = gN
	ac = 93
	ad = gN
	goto e
dy:
	mO = m.Env.PyObject_GetAttr(m, J, gL)
	a = m.M
	f = mO
	goto dz
dA:
	gO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		gR = cJ
		goto dB
	}
	gQ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gQ
	gR = gQ
dB:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gS {
		K = cK
		cL = gR
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gS + 1
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = mQ
	cL = mP
dC:
	if 1073741823 < cL {
		goto bd
	}
	gT = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	gU = 0
	mR = m.G36
	mS = m.Env.PyObject_RichCompare(m, K, mR, int32(2))
	a = m.M
	gV = Fn8994(m, mS)
	a = m.M
	if gV < gU {
		goto H
	}
	if gV != 0 {
		bZ = gU
		goto be
	}
	gW = 0
	mT = m.G35
	mU = m.Env.PyObject_RichCompare(m, K, mT, int32(2))
	a = m.M
	gX = Fn8994(m, mU)
	a = m.M
	if gX < gW {
		goto H
	}
	if gX != 0 {
		bZ = gW
		goto be
	}
	mV = m.G52
	mW = m.Env.PyObject_RichCompare(m, K, mV, int32(2))
	a = m.M
	gY = Fn8994(m, mW)
	a = m.M
	if gY < 0 {
		goto H
	}
	bZ = base.B2i32(gY == 0)
be:
	gZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
H:
	hd = 93
	L = 0
	if K == L {
		g = f
		h = L
		i = hd
		j = L
		k = L
		goto a
	}
	bv = L
	at = K
	bw = f
	bx = hd
	by = L
	bz = L
	bA = L
	bB = L
	goto i
bg:
	mX = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[146])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if g2 == 0 {
		goto dD
	}
	mZ = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	U = mZ
dE:
	if U != 0 {
		goto dF
	}
	t = f
	u = 95
	v = 0
	goto c
bf:
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
dD:
	m0 = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	U = m0
	goto dE
dF:
	g3 = 95
	cM = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[147])))
	aQ = Fn8869(m, m2)
	a = m.M
	if aQ == cM {
		aa = U
		ab = f
		ac = g3
		ad = cM
		goto e
	}
	g4 = m.Env.PyObject_IsInstance(m, U, aQ)
	a = m.M
	if g4 == -1 {
		b7 = U
		b8 = f
		b9 = g3
		ca = cM
		cb = aQ
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bi:
	if g4 == 0 {
		goto dG
	}
	g9 = 0
	ha = m.Env.PyNumber_Positive(m, f)
	a = m.M
	if ha != 0 {
		hi = ha
		hj = g9
		goto as
	}
	t = f
	u = 96
	v = g9
	goto c
dG:
	hb = 0
	hc = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if hc != 0 {
		hi = hc
		hj = hb
		goto as
	}
	t = f
	u = 98
	v = hb
	goto c
at:
	t = 0
	u = he
	v = hf
	goto c
ci:
	hl = m.Env.PyObject_IsInstance(m, l0, aR)
	a = m.M
	if hl != -1 {
		goto dH
	}
	b5 = 100
	b6 = aR
I:
	jn = d
	jo = b5
	jp = 0
	jq = b6
	goto an
dH:
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hm {
		goto bj
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn
	if hn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	if hl == 0 {
		goto p
	}
	m5 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[146])))
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hp == 0 {
		goto dI
	}
	m7 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l0, ho)
	a = m.M
	y = m7
dJ:
	if y != 0 {
		goto dK
	}
	b1 = 101
J:
	t = d
	u = b1
	v = 0
	goto c
q:
	n1 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[150])))
	iP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iP {
		iQ = c0
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iP + 1
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[150])))
	iQ = n3
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[151])))
	n6 = m.G5
	c = Fn9010(m, l0, n5, n6)
	a = m.M
	if c != 0 {
		goto dM
	}
	g = d
	h = 0
	i = 112
	j = n
	k = o
	goto a
bk:
	n = iO
	o = 0
	goto q
p:
	iO = 0
	goto bk
dI:
	m8 = m.Env.PyObject_GetAttr(m, l0, ho)
	a = m.M
	y = m8
	goto dJ
dK:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[152])))
	N = Fn8869(m, na)
	a = m.M
	if N == 0 {
		b5 = 101
		b6 = y
		goto I
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[153])))
	V = Fn8869(m, nc)
	a = m.M
	if V != 0 {
		goto dN
	}
	cX = N
	cY = 101
	cZ = y
bl:
	b7 = cX
	b8 = d
	b9 = cY
	ca = 0
	cb = cZ
	goto n
dN:
	nd = m.Env.PyObject_IsInstance(m, y, N)
	a = m.M
	if nd != 0 {
		goto dO
	}
	ne = m.Env.PyObject_IsInstance(m, y, V)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hq {
		goto bm
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hr
	if hr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	if ne == 0 {
		goto p
	}
K:
	nf = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[154])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hD == 0 {
		goto dP
	}
	nh = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	z = nh
dQ:
	if z != 0 {
		goto dR
	}
	b1 = 102
	goto J
dO:
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	hy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hy {
		goto bq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hz
	if hz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bq:
	hA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hA {
		goto K
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hB
	if hB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto K
dP:
	ni = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	z = ni
	goto dQ
dR:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[124])))
	O = Fn8869(m, nk)
	a = m.M
	if O == 0 {
		b5 = 102
		b6 = z
		goto I
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[141])))
	W = Fn8869(m, nm)
	a = m.M
	if W == 0 {
		cX = O
		cY = 102
		cZ = z
		goto bl
	}
	nn = m.Env.PyObject_IsInstance(m, z, O)
	a = m.M
	if nn != 0 {
		goto dS
	}
	no = m.Env.PyObject_IsInstance(m, z, W)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
br:
	hG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hG {
		goto bs
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hH
	if hH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bt:
	if no == 0 {
		goto p
	}
L:
	np = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[155])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if hR == 0 {
		goto dT
	}
	nr = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l0, hQ)
	a = m.M
	X = nr
dU:
	if X != 0 {
		goto dV
	}
	b1 = 103
	goto J
dS:
	hK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hK {
		goto bu
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hL
	if hL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bu:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bv
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bv:
	hO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hO {
		goto L
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hP
	if hP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto L
dT:
	ns = m.Env.PyObject_GetAttr(m, l0, hQ)
	a = m.M
	X = ns
	goto dU
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[124])))
	aS = Fn8869(m, nu)
	a = m.M
	if aS == 0 {
		b5 = 103
		b6 = X
		goto I
	}
	hS = m.Env.PyObject_IsInstance(m, X, aS)
	a = m.M
	if hS == -1 {
		cX = aS
		cY = 103
		cZ = X
		goto bl
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bw:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto bx
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hW
	if hW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	if hS == 0 {
		goto p
	}
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[129])))
	P = Fn8869(m, nw)
	a = m.M
	if P == 0 {
		goto by
	}
	nx = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[154])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hY == 0 {
		goto dW
	}
	nz = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l0, hX)
	a = m.M
	aT = nz
dX:
	if aT != 0 {
		goto dY
	}
	bn = 0
	au = bn
	av = d
	aw = bn
	ax = 104
	ay = bn
	az = bn
	aA = P
	aB = bn
	goto j
by:
	b1 = 104
	goto J
dW:
	nA = m.Env.PyObject_GetAttr(m, l0, hX)
	a = m.M
	aT = nA
	goto dX
dY:
	nB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nC = m.G43
	if nB == nC {
		goto dZ
	}
	cP = 0
	h3 = b + 4
	h4 = -2147483647
	bo = P
d0:
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	e = Fn8871(m, bo, h3, h4, 0)
	a = m.M
	Fn8847(m, cP)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto bz
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto bA
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bA:
	if e == 0 {
		goto by
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		ia = cQ
		goto d1
	}
	h9 = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h9
	ia = h9
d1:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ib {
		cS = ia
		A = cR
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ib + 1
	nD = *(*int32)(unsafe.Add(a, uint32(e)))
	nE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = nD
	A = nE
d2:
	if 1073741823 < cS {
		goto bB
	}
	ic = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bB:
	id = 0
	nF = m.G36
	nG = m.Env.PyObject_RichCompare(m, A, nF, int32(2))
	a = m.M
	ie = Fn8994(m, nG)
	a = m.M
	if ie < id {
		iM = id
		goto bC
	}
	if ie != 0 {
		goto d3
	}
	ig = 0
	nH = m.G35
	nI = m.Env.PyObject_RichCompare(m, A, nH, int32(2))
	a = m.M
	ih = Fn8994(m, nI)
	a = m.M
	if ih < ig {
		iM = ig
		goto bC
	}
	ii = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ii {
		goto bD
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ij
	if ij != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bD:
	if ih == 0 {
		iO = e
		goto bk
	}
M:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[129])))
	Q = Fn8869(m, nK)
	a = m.M
	if Q != 0 {
		goto d4
	}
	im = 0
	g = d
	h = im
	i = 105
	j = e
	k = im
	goto a
dZ:
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hZ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hZ + 1
d5:
	h0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h0 + 1
d6:
	h1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h1 {
		goto bE
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h2
	if h2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bE:
	cP = cO
	h3 = b
	h4 = 2
	bo = cN
	goto d0
bC:
	iN = 0
	df = d
	dg = iN
	dh = 104
	di = e
	dj = iM
	dk = A
	dl = iN
	goto bY
d3:
	ik = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ik {
		goto M
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = il
	if il != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto M
d4:
	nL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[155])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if io == 0 {
		goto d7
	}
	nN = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	aU = nN
d8:
	if aU != 0 {
		goto d9
	}
	ip = 0
	a7 = Q
	a8 = d
	a9 = ip
	ba = 105
	bb = e
	bc = ip
	goto t
d7:
	nO = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	aU = nO
	goto d8
d9:
	nP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nQ = m.G43
	if nP == nQ {
		goto ea
	}
	bp = Q
	iu = b + 4
	cV = 0
	iv = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	l = Fn8871(m, bp, iu, iv, 0)
	a = m.M
	Fn8847(m, cV)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iw {
		goto bF
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ix
	if ix != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bF:
	iy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iy {
		goto bG
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iz
	if iz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bG:
	iA = 0
	if l != 0 {
		goto ec
	}
	g = d
	h = iA
	i = 105
	j = e
	k = 0
	goto a
ea:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iq + 1
ed:
	ir = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ir + 1
ee:
	is = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < is {
		goto bH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = it
	if it != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	bp = cT
	iu = b
	cV = cU
	iv = 2
	goto eb
ec:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq < 1073741824 {
		goto ef
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nS = m.G52
	if nR != nS {
		n = e
		o = l
		goto q
	}
bI:
	nV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[146])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if iD == 0 {
		goto eg
	}
	nX = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, l0, iC)
	a = m.M
	ar = nX
eh:
	if ar != 0 {
		goto ei
	}
	g = d
	h = iA
	i = 107
	j = e
	k = l
	goto a
ef:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq + 1
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	nT = m.G52
	if iB != nT {
		n = e
		o = l
		goto q
	}
	goto bI
bJ:
	nU = m.G52
	if iB != nU {
		n = e
		o = l
		goto q
	}
	goto bI
eg:
	nY = m.Env.PyObject_GetAttr(m, l0, iC)
	a = m.M
	ar = nY
	goto eh
ei:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[152])))
	aV = Fn8869(m, n0)
	a = m.M
	if aV != 0 {
		goto ej
	}
	iF = 0
ek:
	au = iF
	av = d
	aw = 0
	ax = 107
	ay = e
	az = l
	aA = ar
	aB = 0
	goto j
el:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iI {
		goto bL
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iJ
	if iJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bL:
	if iE == 0 {
		goto em
	}
	b0 = 0
	iK = Fn9008(m, e, l, b0)
	a = m.M
	if iK == b0 {
		goto en
	}
	aC = iK
	B = d
	C = b0
	D = e
	E = l
	goto g
ej:
	iE = m.Env.PyObject_IsInstance(m, ar, aV)
	a = m.M
	if iE != -1 {
		goto el
	}
	iF = aV
	goto ek
em:
	cW = 0
	iL = Fn9009(m, e, l)
	a = m.M
	if iL == cW {
		goto eo
	}
	aC = iL
	B = d
	C = cW
	D = e
	E = l
	goto g
en:
	g = d
	h = b0
	i = 108
	j = e
	k = l
	goto a
eo:
	g = d
	h = cW
	i = 110
	j = e
	k = l
	goto a
dM:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		iS = c1
		goto ep
	}
	iR = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = iR
	iS = iR
ep:
	n7 = m.G31
	if c == n7 {
		goto bM
	}
	n8 = m.G30
	if c == n8 {
		goto bM
	}
	n9 = m.G5
	if c != n9 {
		goto eq
	}
bM:
	oa = m.G31
	c2 = iS
	iU = base.B2i32(c != oa)
er:
	if 1073741823 < c2 {
		goto bN
	}
	iV = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iV
	if iV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	if iU != 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G17
	if c3 != oc {
		goto es
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		as = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
	as = c
bO:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[156])))
	aW = m.Env.PyUnicode_Concat(m, op, as)
	a = m.M
	if aW != 0 {
		goto et
	}
	a7 = as
	a8 = d
	a9 = c
	ba = 113
	bb = n
	bc = o
	goto t
eq:
	iT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(0 <= iT) {
		a1 = c
		a2 = d
		a3 = c
		a4 = 112
		a5 = n
		a6 = o
		goto k
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = ob
	iU = base.B2i32(iT == 0)
	goto er
r:
	oq = m.G1
	i5 = 114
	b3 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if b3 != 0 {
		goto eu
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
es:
	od = m.G36
	if c3 != od {
		goto ev
	}
	oe = m.G36
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b2 = og
bP:
	if b2 != 0 {
		as = b2
		goto bO
	}
	g = d
	h = c
	i = 113
	j = n
	k = o
	goto a
ev:
	oh = m.G35
	if c3 == oh {
		oi = m.G35
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b2 = ok
		goto bP
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[157])))
	on = m.Env.PyObject_Format(m, c, om)
	a = m.M
	b2 = on
	goto bP
et:
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iX {
		goto bQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iY
	if iY != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	iZ = Fn9011(m, b+12, aW)
	a = m.M
	if iZ == 0 {
		i0 = 0
		au = i0
		av = d
		aw = c
		ax = 113
		ay = n
		az = o
		aA = aW
		aB = i0
		goto j
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i1 {
		goto bR
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i2
	if i2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iZ
	i3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < i3 {
		goto r
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = i4
	if i4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto r
eu:
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[157])))
	os = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ot = m.G17
	if os == ot {
		aX = b3
		goto bS
	}
	i6 = Fn9012(m, b3, or)
	a = m.M
	if i6 != 0 {
		aX = i6
		goto bS
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
bS:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[158])))
	aY = m.Env.PyUnicode_Concat(m, ov, aX)
	a = m.M
	if aY == 0 {
		bJ = 0
		bK = d
		bL = c
		bM = 114
		bN = n
		bO = o
		bP = aX
		goto P
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bT:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = m.Env.PyUnicode_Concat(m, ow, aY)
	a = m.M
	if br == 0 {
		i9 = 0
		bv = o
		at = aY
		bw = d
		bx = 114
		by = n
		bz = i9
		bA = i9
		bB = c
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ja {
		goto bU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jb
	if jb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bU:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	ox = m.G25
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	bs = Fn8871(m, oy, b+4, -2147483647, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jd {
		goto bV
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = je
	if je != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bV:
	b4 = 114
	if bs == 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jf = 0
	Fn8906(m, bs, jf, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(jg <= 1073741823) {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jh
	if jh != 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	g = d
	h = c
	i = b4
	j = n
	k = o
	goto a
z:
	t = cn
	u = jw
	v = 0
	goto c
}
func Fn10548(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, b, bE, ac, bF, bG, bH, ad, ae, C, J, af, ag, ah, ai, aj int32
	var ak, K, bI, bJ, bK, bL, L, al, N, am, bM, an, O, bN, ao, bO int32
	var ap, aq, ar, as, P, at, au, Q, D, R, S, av, bP, aw, ax, E int32
	var bQ, F, bR, ay, az, aA, aB, T, aC, U, bS, bT, bU, aD, bV, aE int32
	var A, aF, aG, aH, aI, bW, bX, aJ, bY, bZ, b0, b1, V, b2, b3, b4 int32
	var b5, W, b6, b7, aK, b8, b9, f, X, ca, aL, cb, s, cc, t, cd int32
	var ce, u, aM, cf, cg, ch, aN, aO, Y, ci, cj, aP, ck, j, aQ, cl int32
	var aR, v, aS, cm, cn, co, aT, aU, aV, aW, B, cp, cq, g, cr, aX int32
	var cs, aY, ct, cu, w, G, aZ, x, a0, a1, a2, a3, cv, cw, cx, a4 int32
	var a5, a6, cy, cz, e, cA, cB, cC, a7, cD, cE, cF, cG, a8, Z, a9 int32
	var H, cH, cI, cJ, cK, i, cL, cM, cN, cO, ba, cP, cQ, bb, bc, bd int32
	var be, bf, bg, cR, cS, k, cT, bh, bi, cU, cV, cW, bj, bk, bl, bm int32
	var y, bn, bo, cX, cY, cZ, bp, bq, br, l, n, o, z, p, q, r int32
	var bs, bt, bu, bv, bw, bx, h, c, d, c0, by, c1, c2, aa, bz, I int32
	var c3, bA, bB, c4, c5, c6, c7, c8, c9, bC, ab int32
	var da int64
	_, _, _ = bM, cL, cT
	bD = m.G0
	b = bD - 256
	m.G0 = b
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[159])))
	if ac == 0 {
		goto t
	}
	if ac != l0 {
		goto u
	}
	ab = 0
h:
	m.G0 = b + 256
	return ab
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
v:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[159]))) = l0
	C = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160]))) = C
	J = 0
	if C != 0 {
		goto w
	}
	c = J
	d = 1
a:
	c0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[159])))
	if by == 0 {
		goto x
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[160])))
	if c^1|base.B2i32(c2 == 0) != 0 {
		I = by
		goto y
	}
	aa = m.G1
	Fn10559(m, aa+25027, d, aa+1354)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	if bz == 0 {
		goto c
	}
	I = bz
y:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[159]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[159])))
	if c9 != 0 {
		goto z
	}
	bC = -1
A:
	ab = bC
	goto h
u:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+120596)
	a = m.M
	ab = -1
	goto h
w:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
B:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161]))) = ah
	if ah == 0 {
		c = J
		d = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[162]))) = aj
	if aj == 0 {
		c = J
		d = 1
		goto a
	}
	ak = 0
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	bK = m.Env.PyObject_SetAttrString(m, bI, K+106005, bJ)
	a = m.M
	if !(ak <= bK) {
		c = ak
		d = 1
		goto a
	}
	bL = m.G7
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	if L&-65536 == 51314688 {
		goto C
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(L) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(L)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N + 25032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 61814
	am = b + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), N+92658, b+al)
	a = m.M
	an = 1
	O = 0
	bN = m.Env.PyErr_WarnEx(m, O, am, an)
	a = m.M
	if bN < O {
		c = O
		d = an
		goto a
	}
C:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[163]))) = ap
	if ap == 0 {
		c = ao
		d = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+125401, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[164]))) = as
	if as == 0 {
		c = aq
		d = 1
		goto a
	}
	P = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+125401, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[165]))) = au
	if au == P {
		c = P
		d = 1
		goto a
	}
	Q = 0
	D = Q
	R = Q
	S = Q
D:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+499984+D))))
	aw = bP & 63
	ax = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, av+500144+R, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	if E == ax {
		F = E
		goto i
	}
	if uint32(S) < 5 {
		F = E
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = bQ
i:
	if F != 0 {
		goto E
	}
	c = 0
	d = 1
	goto a
F:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+500144+ay, int32(73))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166]))) = aB
	T = 0
	aC = 1
	if aB == T {
		c = T
		d = aC
		goto a
	}
	U = 92
G:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS+993060+U)))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = T
		d = aC
		goto a
	}
	aD = U + 4
	if aD != 248 {
		U = aD
		goto G
	}
	bV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	aE = 1
	A = m.Env.PyTuple_Pack(m, aE, b)
	a = m.M
	if A == 0 {
		goto H
	}
	aF = m.G1
	aG = Fn10549(m, 0, aF+846928, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[167]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		aJ = aG
		goto I
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[167])))
	aJ = bX
I:
	if aJ != 0 {
		goto K
	}
H:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		h = aE
		goto b
	}
K:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		goto d
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[168])))
	if b1 == 0 {
		goto L
	}
	V = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[170])))
	b5 = m.Env.PyObject_SetAttr(m, b2, b3, b4)
	a = m.M
	if b5 < 0 {
		goto d
	}
L:
	W = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if W == 0 {
		goto d
	}
	b6 = m.G1
	b7 = m.Env.PyDict_GetItemString(m, W, b6+25032)
	a = m.M
	if b7 != 0 {
		goto M
	}
	aK = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	b9 = m.Env.PyDict_SetItemString(m, W, aK+25032, b8)
	a = m.M
	if b9 < 0 {
		goto d
	}
M:
	f = m.G1
	X = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174]))) = f + 993300
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))) = f + 993284
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))) = f + 993276
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	da = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = aL
	if aL == 0 {
		goto d
	}
	cb = Fn10550(m)
	a = m.M
	if cb < 0 {
		goto d
	}
	s = 1
	cc = Fn10551(m)
	a = m.M
	if 0 <= cc {
		goto N
	}
	c = s
	d = 1
	goto a
E:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+993060+D+92))) = F
	ay = R + aw
	az = S + 1
	if az != 38 {
		D = D + 4
		R = ay
		S = az
		goto D
	}
	goto F
b:
	c = 1
	d = h
	goto a
d:
	h = 1
	goto b
N:
	t = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[180])))
	u = Fn10552(m, ce, t, t, t, t)
	a = m.M
	if u == 0 {
		c = s
		d = 3
		goto a
	}
	aM = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[160])))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[180])))
	ch = m.Env.PyDict_SetItem(m, cf, cg, u)
	a = m.M
	if 0 <= ch {
		goto O
	}
	l = u
	n = 3
	o = t
e:
	z = l
	p = n
	q = o
	r = 0
f:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if q == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if r == 0 {
		c = s
		d = p
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		c = s
		d = p
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		c = s
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	d = p
	goto a
O:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	Y = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[182])))
	aP = 1
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[183])))
	j = Fn10552(m, cj, b+48, aP, ck, aP)
	a = m.M
	if j == 0 {
		h = 4
		goto b
	}
	aQ = 4
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[181])))
	v = Fn10553(m, j, aR)
	a = m.M
	if v == 0 {
		l = j
		n = aQ
		o = t
		goto e
	}
	aS = 0
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[160])))
	co = m.Env.PyDict_SetItem(m, cn, aR, v)
	a = m.M
	if !(aS <= co) {
		z = j
		p = aQ
		q = v
		r = aS
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	B = 6
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[180])))
	g = Fn10554(m, cq)
	a = m.M
	if g == 0 {
		h = B
		goto b
	}
	cr = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[184])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aY == 0 {
		goto P
	}
	ct = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	w = ct
Q:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 0 {
		goto R
	}
	if 1073741823 < G {
		goto n
	}
	aZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	x = Fn10555(m, w, b+52, -2147483648)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if x == 0 {
		h = B
		goto b
	}
	a2 = 0
	a3 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[160])))
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[185])))
	cx = m.Env.PyDict_SetItem(m, cv, cw, x)
	a = m.M
	if a2 <= cx {
		goto S
	}
	l = x
	n = 6
	o = a2
	goto e
P:
	cu = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	w = cu
	goto Q
R:
	if 1073741823 < G {
		h = B
		goto b
	}
	br = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		h = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = B
	goto b
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[186])))
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[187])))
	e = Fn10556(m, cy, cz)
	a = m.M
	if e == 0 {
		h = 9
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G9
	cC = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[188])))
	if cA != cB {
		goto T
	}
	cD = m.G5
	cE = m.Env.PyDict_SetItem(m, e, a7, cD)
	a = m.M
	a8 = cE
U:
	Z = 0
	if Z <= a8 {
		goto V
	}
	l = e
	n = 10
	o = Z
	goto e
T:
	cF = m.G5
	cG = m.Env.PyObject_SetItem(m, e, a7, cF)
	a = m.M
	a8 = cG
	goto U
V:
	a9 = 12
	H = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	i = Fn10557(m, cH, cI, cJ, cK)
	a = m.M
	if i == 0 {
		l = e
		n = a9
		o = Z
		goto e
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = m.G9
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[191])))
	if cM != cN {
		goto W
	}
	cP = m.Env.PyDict_SetItem(m, e, ba, i)
	a = m.M
	bb = cP
X:
	bc = 0
	if bb < bc {
		z = e
		p = a9
		q = bc
		r = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bf = 9
	bg = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[186])))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[163])))
	k = Fn10558(m, cR, cS, e)
	a = m.M
	if k != 0 {
		goto Y
	}
	l = e
	n = bf
	o = 0
	goto e
W:
	cQ = m.Env.PyObject_SetItem(m, e, ba, i)
	a = m.M
	bb = cQ
	goto X
Y:
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bh = 0
	bi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[160])))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[186])))
	cW = m.Env.PyDict_SetItem(m, cU, cV, k)
	a = m.M
	if cW < bh {
		z = e
		p = bf
		q = bh
		r = k
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bn = 0
	bo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[160])))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[192])))
	cZ = m.Env.PyDict_SetItem(m, cX, cY, y)
	a = m.M
	if !(bn <= cZ) {
		l = y
		n = 1
		o = bn
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
x:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto c
	}
	c5 = m.G1
	c6 = m.G3
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+25027)
	a = m.M
	goto c
z:
	bC = 0
	goto A
}
func Fn12155(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, kk, b, cV, cW, kl, cd, km, aG, cX, cY, kn, ko, kp, cZ, c int32
	var kq, c0, kr, c1, ks, kt, Z, ku, kv, ce, cf, c2, c3, c4, c5, aH int32
	var aa, c6, c7, c8, ab, c9, da, db, dc, dd, de, df, kw, cg, kx, aI int32
	var dg, dh, ky, kz, kA, di, dj, dk, dl, dm, o, kB, kC, ch, ci, dn int32
	var do, dp, dq, aJ, ac, dr, ds, dt, ba, du, dv, dw, dx, dy, dz, kD int32
	var dA, kE, dB, kF, kG, d, dC, dD, kH, dE, kI, dF, kJ, kK, ad, kL int32
	var kM, kN, bb, dG, dH, dI, dJ, dK, dL, p, ae, L, dM, cj, dN, dO int32
	var dP, dQ, q, kO, kP, dR, dS, dT, kQ, ck, kR, aK, dU, dV, kS, kT int32
	var kU, dW, dX, dY, cl, dZ, aL, d0, cm, r, kV, kW, cn, co, d1, d2 int32
	var d3, d4, aM, af, d5, d6, d7, bc, d8, d9, ea, eb, ec, ed, ee, kX int32
	var cp, kY, aN, ef, eg, kZ, k0, k1, eh, ei, e, k2, ej, k3, ek, k4 int32
	var k5, ag, el, k6, k7, cq, cr, em, en, eo, ep, aO, eq, ah, er, es int32
	var s, et, eu, ev, ew, ex, ey, ez, k8, k9, bd, la, lb, N, C, be int32
	var ai, O, eA, eB, eC, t, lc, ld, eD, eE, le, lf, f, eF, eG, lg int32
	var lh, li, lj, eH, eI, eJ, cs, eK, aP, eL, ct, eM, eN, eO, lk, eP int32
	var ll, eQ, lm, ln, lo, lp, eR, lq, eS, lr, eT, ls, eU, eV, eW, lt int32
	var cu, lu, aQ, eX, eY, lv, lw, lx, eZ, u, ly, lz, cv, cw, e0, e1 int32
	var e2, e3, aR, aj, e4, e5, e6, bf, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ak, ff, fg, fh, fi, g, h, bg, fj, bh, lA, lB, i, fk, fl, fm int32
	var lC, lD, lE, lF, fn, fo, fp, fq, lG, fr, lH, fs, lI, lJ, lK, lL int32
	var ft, fu, lM, fv, lN, fw, lO, fx, fy, fz, lP, lQ, D, lR, lS, cx int32
	var cy, fA, fB, fC, fD, cz, aS, fE, fF, bi, fG, fH, fI, fJ, fK, fL int32
	var aT, fM, bj, fN, fO, fP, fQ, fR, fS, al, bk, bl, lT, lU, bm, fT int32
	var fU, fV, fW, fX, fY, am, E, F, fZ, bn, f0, f1, f2, f3, f4, f5 int32
	var bo, f6, f7, f8, bp, f9, ga, gb, gc, gd, ge, gf, bq, gg, gh, gi int32
	var gj, gk, gl, gm, br, bs, bt, gn, lV, cA, lW, aU, gp, gq, lX, lY int32
	var lZ, gr, v, l1, l2, cB, cC, gs, gt, gu, gv, aV, an, gw, gx, gy int32
	var bu, gz, gA, gB, gC, l3, l4, l5, ao, ap, cD, gD, bv, gE, gF, gG int32
	var gH, gI, gJ, bw, gK, gL, gM, bx, gN, gO, gP, by, bz, gQ, gR, gS int32
	var gT, gU, bA, l6, bB, bC, gV, gW, gX, gY, gZ, g0, aq, bD, bE, l7 int32
	var l8, bF, g1, g2, g3, g4, g5, g6, g7, aW, bG, P, ar, g8, w, cE int32
	var l9, g9, ha, cF, hb, aX, hc, cG, hd, he, hf, hg, hh, ma, cH, mb int32
	var aY, hi, hj, mc, md, me, hk, j, mf, hl, mg, hm, mh, mi, as, hn int32
	var mj, mk, cI, cJ, ho, hp, hq, hr, aZ, hs, at, ht, hu, G, hv, hw int32
	var hx, hy, hz, hA, hB, ml, mm, bH, mn, mo, hC, a0, mp, mq, k, hD int32
	var hE, hF, mr, ms, mt, mu, hG, hH, hI, hJ, mv, hK, mw, hL, mx, my int32
	var mz, mA, hM, hN, mB, hO, mC, hP, mD, hQ, hR, hS, mE, cK, mF, a1 int32
	var hT, hU, mG, mH, mI, hV, x, mJ, mK, cL, cM, hW, hX, hY, hZ, au int32
	var a2, h0, h1, h2, bI, h3, h4, h5, h6, h7, h8, h9, ia, a3, ib, bJ int32
	var mL, bK, bL, ic, id, ie, ig, ih, ii, av, bM, bN, mM, mN, bO, ij int32
	var ik, il, im, in, io, aw, cN, ip, Q, bP, bQ, ax, bR, iq, ir, is int32
	var y, it, mO, iu, iv, iw, cO, ix, a4, iy, cP, iz, z, A, cQ, iA int32
	var a5, mP, mQ, l, iB, iC, mR, mS, mT, mU, iD, iE, iF, iG, mV, iH int32
	var mW, iI, mX, mY, mZ, m0, iJ, iK, m1, iL, m2, iM, m3, iN, iO, iP int32
	var m4, cR, m5, a6, iQ, iR, m6, m7, m8, iS, B, m9, na, cS, cT, iT int32
	var iU, iV, iW, ay, a7, iX, iY, iZ, bS, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, a8, i8, bT, i9, ja, jb, jc, jd, je, az, bU, bV, nb, nc, bW int32
	var jf, jg, jh, ji, jj, jk, cU, aA, aB, jl, bX, jm, jn, jo, jp, jq int32
	var jr, bY, js, jt, ju, bZ, jv, jw, jx, b0, jy, jz, jA, jB, jC, H int32
	var I, J, K, jD, b1, nd, b2, b3, jE, jF, jG, jH, jI, jJ, b4, jK int32
	var jL, jM, b5, jN, jO, jP, jQ, jR, jS, b6, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, R, S, T, U, V, W, X int32
	var Y, b7, j8, a9, j9, ka, kb, kc, aC, aD, aE, kd, b8, aF, b9, ke int32
	var kf, kg, kh, ca, cb, ki, kj, cc int32
	_, _, _, _ = lU, l8, mN, nc
	n = 0
	kk = m.G0
	b = kk - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
bQ:
	cW = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[193])))
	cd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[194])))
	km = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cd, km)
	a = m.M
	if aG == 0 {
		goto bR
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		c = aG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cX + 1
	c = aG
aD:
	kq = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[195])))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if c1 == 0 {
		goto bS
	}
	ks = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, l0, c0)
	a = m.M
	Z = ks
bT:
	if Z == 0 {
		goto bU
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G43
	if ku == kv {
		goto bV
	}
	aH = c
	aa = 0
	c6 = b + 4
	c7 = -2147483646
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	c8 = 0
	ab = Fn11940(m, aH, c6, c7, c8)
	a = m.M
	if aa == c8 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	db = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < db {
		goto aE
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc
	if dc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dd {
		goto aF
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = de
	if de != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if ab == 0 {
		goto n
	}
	df = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[193])))
	cg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[196])))
	kx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cg, kx)
	a = m.M
	if aI == 0 {
		goto bX
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dg {
		o = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dg + 1
	o = aI
aG:
	kB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kC = m.G43
	if kB == kC {
		goto bY
	}
	aJ = o
	ac = 0
	dr = b + 4
	ds = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dt = 0
	ba = Fn11940(m, aJ, dr, ds, dt)
	a = m.M
	if ac == dt {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	dw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dw {
		goto aH
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dx
	if dx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aH:
	if ba != 0 {
		goto b0
	}
	P = 259
a:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	w = *(*int32)(unsafe.Add(a, uint32(g8)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(g8))) = cE
	if w == cE {
		goto b1
	}
	l9 = m.G5
	if w != l9 {
		goto b2
	}
b1:
	if w == 0 {
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g9 {
		goto p
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ha
	if ha != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	hd = 0
	he = hd
	hf = cE
	hg = hd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = he
	Fn12132(m, ar, b+44, b+40, b+36)
	a = m.M
	hh = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[193])))
	cH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[194])))
	mb = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ma, cH, mb)
	a = m.M
	if aY == 0 {
		goto b4
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hi {
		j = aY
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hi + 1
	j = aY
aI:
	mf = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[195])))
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hm == 0 {
		goto b5
	}
	mh = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, l0, hl)
	a = m.M
	as = mh
b6:
	hn = 266
	if as != 0 {
		goto b7
	}
	Q = j
	bP = 0
	bQ = hn
q:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	if Q == bR {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	is = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	y = *(*int32)(unsafe.Add(a, uint32(is)))
	it = 0
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	if y == it {
		goto b8
	}
	mO = m.G5
	if y != mO {
		goto b9
	}
b8:
	iu = 0
	if y == iu {
		goto s
	}
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		goto s
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	iz = 0
	z = iz
	A = iz
	cQ = iu
ca:
	Fn12132(m, ax, b+20, b+16, b+12)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iA + 1
cb:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = m.Env.PyObject_VectorcallMethod(m, mQ, b, int32(-2147483647), a5)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aJ:
	if l != 0 {
		goto cc
	}
	aA = a5
	aB = 269
c:
	jl = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = cQ
	if bX == 0 {
		goto t
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jm {
		goto t
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jn
	if jn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jo {
		goto u
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jp
	if jp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
w:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ju
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ == ju {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
x:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jx
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b0 == jx {
		goto y
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jy {
		goto y
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jz
	if jz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	jA = aA
	jB = aB
	jC = l0
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = jA
	I = bP
	J = jB
	K = jC
i:
	jD = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jD)))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(jD))) = nd
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b1 == 0 {
		goto z
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jE {
		goto z
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jF
	if jF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
z:
	if b3 == 0 {
		goto A
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jG {
		goto A
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jH
	if jH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
A:
	if b2 == 0 {
		goto B
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jI {
		goto B
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jJ
	if jJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b4 == 0 {
		goto C
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jK {
		goto C
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jL
	if jL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
C:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jM
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b5 == jM {
		goto D
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jN {
		goto D
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jO
	if jO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jP = b + 24
	jQ = b + 28
	jR = b + 32
	jS = b + 36
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b6 != 0 {
		goto ce
	}
	R = K
	S = H
	T = I
	U = jP
	V = jQ
	W = jR
	X = jS
	Y = J
b:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	j8 = R
	a9 = S
	j9 = T
	ka = Y
cf:
	if a9 == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	aC = j8
	aD = j9
	aE = ka
d:
	kd = m.G1
	Fn11952(m, kd+9357, aE, kd+1743)
	a = m.M
	b8 = aC
	aF = aD
	b9 = 0
aK:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ke {
		goto aL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kf
	if kf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	if aF == 0 {
		goto F
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kg {
		goto F
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kh
	if kh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if b8 == 0 {
		cc = b9
		goto G
	}
	ca = b8
	cb = b9
cg:
	ki = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ki {
		cc = cb
		goto G
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kj
	if kj != 0 {
		cc = cb
		goto G
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cc = cb
G:
	m.G0 = b + 48
	return cc
ch:
	R = K
	S = H
	T = I
	U = jV
	V = jW
	W = jX
	X = jY
	Y = J
	goto b
aM:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	R = jZ
	S = j0
	T = j1
	U = j2
	V = j3
	W = j4
	X = j5
	Y = j6
	goto b
aN:
	ca = l0
	cb = 0
	goto cg
n:
	dm = m.G1
	Fn11952(m, dm+9357, 257, dm+1743)
	a = m.M
	goto aN
bR:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ci
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, cY, ko)
	a = m.M
	if kp == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cZ = Fn11955(m, cd)
	a = m.M
	if cZ == 0 {
		goto n
	}
	c = cZ
	goto aD
bS:
	kt = m.Env.PyObject_GetAttr(m, l0, c0)
	a = m.M
	Z = kt
	goto bT
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto aO
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	dl = m.G1
	Fn11952(m, dl+9357, 257, dl+1743)
	a = m.M
	goto aN
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < c2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = c2 + 1
cj:
	c3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c3 + 1
ck:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aP
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	aH = ce
	aa = cf
	c6 = b
	c7 = 3
	goto bW
bX:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	ky = m.G11
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, dh, kz)
	a = m.M
	if kA != 0 {
		goto cl
	}
	P = 259
	goto a
aQ:
	di = Fn11955(m, cg)
	a = m.M
	if di != 0 {
		o = di
		goto aG
	}
	P = 259
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
bY:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dn {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dn + 1
cm:
	do = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < do {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = do + 1
cn:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aR
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	aJ = ch
	ac = ci
	dr = b
	ds = 2
	goto bZ
b0:
	dy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dy {
		goto aS
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz
	if dz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aS:
	kD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[198])))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if dB == 0 {
		goto co
	}
	kF = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, l0, dA)
	a = m.M
	d = kF
cp:
	dC = 0
	if d == dC {
		p = dC
		goto aT
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
cq:
	kH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[199])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if dF == 0 {
		goto cr
	}
	kJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, l0, dE)
	a = m.M
	ad = kJ
cs:
	if ad != 0 {
		goto ct
	}
	p = d
aT:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if p == L {
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dM {
		goto j
	}
	cj = dM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		dO = cj
		goto cu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dN {
		goto j
	}
	dO = dN
cu:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kO
	if q == 0 {
		goto cv
	}
	kP = m.G5
	if q != kP {
		goto cw
	}
cv:
	if q != 0 {
		goto cx
	}
H:
	gm = 0
	br = gm
	bs = gm
	bt = 0
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn12132(m, ae, b+44, b+40, b+36)
	a = m.M
	gn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[193])))
	cA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[200])))
	lW = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cA, lW)
	a = m.M
	if aU == 0 {
		goto cz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gp {
		v = aU
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gp + 1
	v = aU
aU:
	l1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l2 = m.G43
	if l1 == l2 {
		goto cA
	}
	aV = v
	an = 0
	gw = b + 4
	gx = -2147483647
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	gy = 0
	bu = Fn11940(m, aV, gw, gx, gy)
	a = m.M
	if an == gy {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	gB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aV:
	if bu != 0 {
		goto cC
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = l3
	ap = l5
	cD = l4
aW:
	gD = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cD
	if bv == 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gF
	if gF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	if ap == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	if ao == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw == 0 {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gK {
		goto M
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gL
	if gL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
M:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx == gM {
		goto N
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gN {
		goto N
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gO
	if gO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
N:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	by = 263
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bz == gP {
		aW = by
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gQ {
		aW = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gR
	if gR != 0 {
		aW = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aW = by
k:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	P = aW
	goto a
co:
	kG = m.Env.PyObject_GetAttr(m, l0, dA)
	a = m.M
	d = kG
	goto cp
O:
	kV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kW = m.G43
	if kV == kW {
		goto cD
	}
	aM = r
	af = 0
	d5 = b + 4
	d6 = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	d7 = 0
	bc = Fn11940(m, aM, d5, d6, d7)
	a = m.M
	if af == d7 {
		goto P
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d8 {
		goto P
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d9
	if d9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	if bc != 0 {
		goto cF
	}
	P = 263
	goto a
cw:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dZ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dZ + 1
cG:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aL != 0 {
		goto cH
	}
	cm = 0
aY:
	br = cm
	bs = cl
	bt = q
	goto cy
cx:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto H
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto H
cI:
	dR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dR {
		goto aZ
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dS
	if dS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	dT = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[193])))
	ck = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[200])))
	kR = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, ck, kR)
	a = m.M
	if aK == 0 {
		goto cJ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		r = aK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU + 1
	r = aK
	goto O
cr:
	kK = m.Env.PyObject_GetAttr(m, l0, dE)
	a = m.M
	ad = kK
	goto cs
ct:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	bb = m.Env.PyObject_VectorcallMethod(m, kN, b, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto a0
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dI {
		goto a1
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dJ
	if dJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto a2
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if bb != 0 {
		goto cI
	}
	p = 0
	goto aT
cJ:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto a3
	}
	kS = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, dV, kT)
	a = m.M
	if kU != 0 {
		goto cK
	}
	P = 263
	goto a
a3:
	dW = Fn11955(m, ck)
	a = m.M
	if dW != 0 {
		r = dW
		goto O
	}
	P = 263
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cH:
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		cm = aL
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0 + 1
	cm = aL
	goto aY
cD:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d1 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d1 + 1
cL:
	d2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < d2 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = d2 + 1
cM:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto a4
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	aM = cn
	af = co
	d5 = b
	d6 = 2
	goto cE
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ec {
		goto a5
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ed
	if ed != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a5:
	ee = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[193])))
	cp = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[194])))
	kY = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kX, cp, kY)
	a = m.M
	if aN == 0 {
		goto cN
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		e = aN
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef + 1
	e = aN
a6:
	k2 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[195])))
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if ek == 0 {
		goto cO
	}
	k4 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, l0, ej)
	a = m.M
	ag = k4
cP:
	el = 266
	if ag != 0 {
		goto cQ
	}
	N = e
	C = 0
	be = el
Q:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	if N == O {
		goto R
	}
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto R
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	t = *(*int32)(unsafe.Add(a, uint32(eC)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eC))) = lc
	if t == 0 {
		goto cR
	}
	ld = m.G5
	if t != ld {
		goto cS
	}
cR:
	if t != 0 {
		goto cT
	}
S:
	fi = 0
	g = fi
	h = fi
	bg = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Fn12132(m, ai, b+24, b+28, b+32)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj + 1
cV:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = m.Env.PyObject_VectorcallMethod(m, lB, b, int32(-2147483647), bh)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fk {
		goto a7
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fl
	if fl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a7:
	fm = 269
	if i == 0 {
		E = bh
		F = fm
		goto l
	}
	lC = m.G31
	if i == lC {
		goto a8
	}
	lD = m.G30
	if i == lD {
		goto a8
	}
	lE = m.G5
	if i != lE {
		goto cW
	}
a8:
	lF = m.G31
	fo = base.B2i32(i == lF)
cX:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fp {
		goto a9
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	if fq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	if fo == 0 {
		goto cY
	}
	lG = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[202])))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lH)+76))
	if fs == 0 {
		goto cZ
	}
	lI = m.G5
	lJ = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, l0, fr, lI)
	a = m.M
	ft = lJ
c0:
	fu = 0
	if fu <= ft {
		goto c1
	}
	E = fu
	F = 270
l:
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bg
	if bn == 0 {
		goto T
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto T
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f1
	if f1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	if h == 0 {
		goto U
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto U
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f4 {
		goto V
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f5
	if f5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bo == 0 {
		goto W
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f6 {
		goto W
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f7
	if f7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
W:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f8
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bp == f8 {
		goto X
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f9 {
		goto X
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ga
	if ga != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
X:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gb
	gc = b + 44
	gd = b + 40
	ge = b + 36
	gf = b + 32
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bq == gb {
		R = l0
		S = E
		T = C
		U = gc
		V = gd
		W = ge
		X = gf
		Y = F
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gg {
		R = l0
		S = E
		T = C
		U = gc
		V = gd
		W = ge
		X = gf
		Y = F
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gh
	gi = b + 44
	gj = b + 40
	gk = b + 36
	gl = b + 32
	if gh == 0 {
		jZ = l0
		j0 = E
		j1 = C
		j2 = gi
		j3 = gj
		j4 = gk
		j5 = gl
		j6 = F
		j7 = bq
		goto aM
	}
	R = l0
	S = E
	T = C
	U = gi
	V = gj
	W = gk
	X = gl
	Y = F
	goto b
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto bb
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bb:
	if eM == 0 {
		goto c2
	}
	lk = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[202])))
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ll)+76))
	if eQ == 0 {
		goto c3
	}
	lm = m.G5
	ln = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eP, lm)
	a = m.M
	eR = ln
c4:
	if 0 <= eR {
		goto c5
	}
	aC = l0
	aD = s
	aE = 270
	goto d
cS:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eK + 1
c6:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP != 0 {
		goto c7
	}
	ct = 0
bc:
	g = ct
	h = cs
	bg = t
	goto cU
cT:
	eI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto S
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eD + 1
c8:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	f = m.Env.PyObject_VectorcallMethod(m, lf, b, int32(-2147483647), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto be
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
be:
	if f != 0 {
		goto c9
	}
	aC = l0
	aD = s
	aE = 269
	goto d
cN:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto da
	}
	kZ = m.G11
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, eg, k0)
	a = m.M
	if k1 == 0 {
		goto db
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	eh = Fn11955(m, cp)
	a = m.M
	if eh != 0 {
		e = eh
		goto a6
	}
db:
	ei = 0
	N = ei
	C = ei
	be = 266
	goto Q
cO:
	k5 = m.Env.PyObject_GetAttr(m, l0, ej)
	a = m.M
	ag = k5
	goto cP
cQ:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k7 = m.G43
	if k6 == k7 {
		goto dc
	}
	aO = e
	eq = b + 4
	ah = 0
	er = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	es = 0
	s = Fn11940(m, aO, eq, er, es)
	a = m.M
	if ah == es {
		goto Y
	}
	et = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto bf
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		goto bg
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ey
	if ey != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bg:
	if s != 0 {
		goto de
	}
	ez = 0
	N = ez
	C = ez
	be = el
	goto Q
dc:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < em {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = em + 1
df:
	en = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < en {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = en + 1
dg:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto bh
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	aO = cq
	eq = b
	ah = cr
	er = 3
	goto dd
de:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[203])))
	if k9 == 0 {
		goto bd
	}
	if s == l0 {
		goto bd
	}
	bd = 0
	la = m.G23
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	Fn11986(m, lb, bd, bd, bd)
	a = m.M
	N = bd
	C = s
	be = 267
	goto Q
c9:
	lg = m.G31
	if f == lg {
		goto bi
	}
	lh = m.G30
	if f == lh {
		goto bi
	}
	li = m.G5
	if f != li {
		goto dh
	}
bi:
	lj = m.G31
	eM = base.B2i32(f == lj)
	goto ba
dh:
	eH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eH {
		eM = eH
		goto ba
	}
	j8 = l0
	a9 = f
	j9 = s
	ka = 269
	goto cf
c7:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		ct = aP
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL + 1
	ct = aP
	goto bc
Z:
	aC = l0
	aD = s
	aE = 273
	goto d
e:
	ff = m.G5
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < fg {
		b8 = ak
		aF = s
		b9 = ff
		goto aK
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = fg + 1
	b8 = ak
	aF = s
	b9 = fh
	goto aK
bj:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	ak = fd
	goto e
c2:
	eW = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[193])))
	cu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[204])))
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lt, cu, lu)
	a = m.M
	if aQ == 0 {
		goto di
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eX {
		u = aQ
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eX + 1
	u = aQ
bk:
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lz = m.G43
	if ly == lz {
		goto dj
	}
	aR = u
	aj = 0
	e4 = b + 4
	e5 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	e6 = 0
	bf = Fn11940(m, aR, e4, e5, e6)
	a = m.M
	if aj == e6 {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e9 {
		goto bl
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fa
	if fa != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	if bf == 0 {
		goto Z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fb <= 1073741823 {
		goto dl
	}
	ak = l0
	goto e
c3:
	lo = m.G5
	lp = m.Env.PyObject_SetAttr(m, l0, eP, lo)
	a = m.M
	eR = lp
	goto c4
c5:
	lq = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < eS {
		goto dm
	}
	lr = m.G5
	*(*int32)(unsafe.Add(a, uint32(lr))) = eS + 1
dm:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ls = m.G5
	if 1073741823 < eT {
		ak = ls
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eU
	eV = m.G5
	if eU == 0 {
		fd = eV
		fe = l0
		goto bj
	}
	ak = eV
	goto e
di:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto dn
	}
	lv = m.G11
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_GivenExceptionMatches(m, eY, lw)
	a = m.M
	if lx == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	eZ = Fn11955(m, cu)
	a = m.M
	if eZ == 0 {
		goto Z
	}
	u = eZ
	goto bk
dj:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e0 + 1
do:
	e1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e1 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e1 + 1
dp:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto bm
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	aR = cv
	aj = cw
	e4 = b
	e5 = 2
	goto dk
dl:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		ak = l0
		goto e
	}
	fd = l0
	fe = bf
	goto bj
cW:
	fn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cX
	}
	E = i
	F = fm
	goto l
f:
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bg
	if bj == 0 {
		goto ab
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fN {
		goto ab
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fO
	if fO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ab:
	if h == 0 {
		goto ac
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto ac
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fR {
		goto ad
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fS
	if fS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bl == 0 {
		goto bn
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if lT == al {
		goto bn
	}
	lU = m.Env.PyException_SetTraceback(m, bl, al)
	a = m.M
bn:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = bl
	if bm == 0 {
		goto ae
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fT {
		goto ae
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fU
	if fU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ae:
	if bk == 0 {
		goto af
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fV {
		goto af
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fW
	if fW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
af:
	if al == 0 {
		goto ag
	}
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto ag
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ag:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	aC = aT
	aD = C
	aE = be
	goto d
bo:
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	aT = fK
	goto f
cY:
	fz = 273
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[204])))
	D = Fn11939(m, lQ)
	a = m.M
	if D == 0 {
		E = bh
		F = fz
		goto l
	}
	lR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lS = m.G43
	if lR == lS {
		goto dq
	}
	cz = 0
	aS = D
	fE = b + 4
	fF = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	bi = Fn11940(m, aS, fE, fF, 0)
	a = m.M
	Fn11915(m, cz)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fG {
		goto bp
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	if fH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if bi != 0 {
		goto ds
	}
	E = 0
	F = fz
	goto l
cZ:
	lK = m.G5
	lL = m.Env.PyObject_SetAttr(m, l0, fr, lK)
	a = m.M
	ft = lL
	goto c0
c1:
	lM = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < fv {
		goto dt
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = fv + 1
dt:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	lO = m.G5
	if 1073741823 < fw {
		aT = lO
		goto f
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx
	fy = m.G5
	if fx == 0 {
		fK = fy
		fL = l0
		goto bo
	}
	aT = fy
	goto f
dq:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fA + 1
du:
	fB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fB {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fB + 1
dv:
	fC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fC {
		goto bq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fD
	if fD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bq:
	cz = cy
	aS = cx
	fE = b
	fF = 2
	goto dr
ds:
	fI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if !(fI <= 1073741823) {
		aT = l0
		goto f
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fJ
	if fJ != 0 {
		aT = l0
		goto f
	}
	fK = l0
	fL = bi
	goto bo
cC:
	gS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gS {
		goto br
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gT
	if gT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
br:
	gU = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(gU)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(gU))) = l6
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bA == 0 {
		goto ah
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gV {
		goto ah
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gW
	if gW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if bC == 0 {
		goto ai
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto ai
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ai:
	if bB == 0 {
		goto aj
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bE == 0 {
		goto bs
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if l7 == aq {
		goto bs
	}
	l8 = m.Env.PyException_SetTraceback(m, bE, aq)
	a = m.M
bs:
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = bE
	if bF == 0 {
		goto ak
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g1 {
		goto ak
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g2
	if g2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	if bD == 0 {
		goto al
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g3 {
		goto al
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g4
	if g4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
al:
	if aq == 0 {
		goto am
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g7
	aW = 261
	goto k
cz:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto dw
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, gq, lY)
	a = m.M
	if lZ == 0 {
		ao = br
		ap = bs
		cD = bt
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	gr = Fn11955(m, cA)
	a = m.M
	if gr == 0 {
		ao = br
		ap = bs
		cD = bt
		goto aW
	}
	v = gr
	goto aU
cA:
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gs {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gs + 1
dx:
	gt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gt {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gt + 1
dy:
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		goto bt
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gv
	if gv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bt:
	aV = cB
	an = cC
	gw = b
	gx = 2
	goto cB
b2:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hb {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hb + 1
dz:
	aX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aX != 0 {
		goto dA
	}
	cG = 0
bu:
	he = cG
	hf = w
	hg = cF
	goto b3
dA:
	hc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hc {
		cG = aX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hc + 1
	cG = aX
	goto bu
bv:
	ip = 0
	Q = ip
	bP = ip
	bQ = 266
	goto q
b4:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto dB
	}
	mc = m.G11
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, hj, md)
	a = m.M
	if me == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hk = Fn11955(m, cH)
	a = m.M
	if hk == 0 {
		goto bv
	}
	j = hk
	goto aI
b5:
	mi = m.Env.PyObject_GetAttr(m, l0, hl)
	a = m.M
	as = mi
	goto b6
b7:
	mj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mk = m.G43
	if mj == mk {
		goto dC
	}
	aZ = j
	hs = b + 4
	at = 0
	ht = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	hu = 0
	G = Fn11940(m, aZ, hs, ht, hu)
	a = m.M
	if at == hu {
		goto an
	}
	hv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hv {
		goto an
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hw
	if hw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	hx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hx {
		goto bw
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hy
	if hy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		goto bx
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bx:
	if G != 0 {
		goto dE
	}
	hB = 0
	Q = hB
	bP = hB
	bQ = hn
	goto q
dC:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ho {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ho + 1
dF:
	hp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hp {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hp + 1
dG:
	hq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hq {
		goto by
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hr
	if hr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
by:
	aZ = cI
	hs = b
	at = cJ
	ht = 3
	goto dD
dE:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[203])))
	if mm == 0 {
		goto dH
	}
	if G != l0 {
		bH = 0
		mn = m.G23
		mo = *(*int32)(unsafe.Add(a, uint32(mn)))
		Fn11986(m, mo, bH, bH, bH)
		a = m.M
		Q = bH
		bP = G
		bQ = 267
		goto q
	}
dH:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dI:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	k = m.Env.PyObject_VectorcallMethod(m, mq, b, int32(-2147483647), a0)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto bz
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hE
	if hE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bz:
	hF = 269
	if k == 0 {
		H = a0
		I = G
		J = hF
		K = l0
		goto i
	}
	mr = m.G31
	if k == mr {
		goto bA
	}
	ms = m.G30
	if k == ms {
		goto bA
	}
	mt = m.G5
	if k != mt {
		goto dJ
	}
bA:
	mu = m.G31
	hH = base.B2i32(k == mu)
dK:
	hI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hI {
		goto bB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hJ
	if hJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bB:
	if hH == 0 {
		goto dL
	}
	mv = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[202])))
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if hL == 0 {
		goto dM
	}
	mx = m.G5
	my = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, l0, hK, mx)
	a = m.M
	hM = my
dN:
	hN = 0
	if hN <= hM {
		goto dO
	}
	H = hN
	I = G
	J = 270
	K = l0
	goto i
dJ:
	hG = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= hG {
		hH = hG
		goto dK
	}
	H = k
	I = G
	J = hF
	K = l0
	goto i
ao:
	H = cN
	I = G
	J = 273
	K = l0
	goto i
g:
	ib = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ib))) = mL
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bJ == 0 {
		goto ap
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ic {
		goto ap
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = id
	if id != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ap:
	if bL == 0 {
		goto aq
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ie {
		goto aq
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ig
	if ig != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aq:
	if bK == 0 {
		goto ar
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ih {
		goto ar
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ii
	if ii != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ar:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bN == 0 {
		goto bC
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if mM == av {
		goto bC
	}
	mN = m.Env.PyException_SetTraceback(m, bN, av)
	a = m.M
bC:
	bO = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = bN
	if bO == 0 {
		goto as
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto as
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ik
	if ik != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
as:
	if bM == 0 {
		goto at
	}
	il = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < il {
		goto at
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = im
	if im != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
at:
	if av == 0 {
		goto au
	}
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		goto au
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	aC = a3
	aD = G
	aE = P
	goto d
bD:
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	a3 = h9
	goto g
dL:
	hS = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[193])))
	cK = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[204])))
	mF = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mE, cK, mF)
	a = m.M
	if a1 == 0 {
		goto dP
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hT {
		x = a1
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hT + 1
	x = a1
bE:
	mJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mK = m.G43
	if mJ == mK {
		goto dQ
	}
	au = 0
	a2 = x
	h0 = b + 4
	h1 = -2147483647
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	h2 = 0
	bI = Fn11940(m, a2, h0, h1, h2)
	a = m.M
	if au == h2 {
		goto av
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h3 {
		goto av
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h4
	if h4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h5 {
		goto bF
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h6
	if h6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bF:
	if bI != 0 {
		goto dS
	}
	cN = 0
	goto ao
dM:
	mz = m.G5
	mA = m.Env.PyObject_SetAttr(m, l0, hK, mz)
	a = m.M
	hM = mA
	goto dN
dO:
	mB = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < hO {
		goto dT
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = hO + 1
dT:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	mD = m.G5
	if 1073741823 < hP {
		a3 = mD
		goto g
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	hR = m.G5
	if hQ == 0 {
		h9 = hR
		ia = l0
		goto bD
	}
	a3 = hR
	goto g
dP:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto dU
	}
	mG = m.G11
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hU, mH)
	a = m.M
	if mI == 0 {
		cN = a0
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hV = Fn11955(m, cK)
	a = m.M
	if hV == 0 {
		cN = a0
		goto ao
	}
	x = hV
	goto bE
dQ:
	cL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hW {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hW + 1
dV:
	hX = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hX {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hX + 1
dW:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto bG
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bG:
	au = cM
	a2 = cL
	h0 = b
	h1 = 2
	goto dR
dS:
	h7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if !(h7 <= 1073741823) {
		a3 = l0
		goto g
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h8
	if h8 != 0 {
		a3 = l0
		goto g
	}
	h9 = l0
	ia = bI
	goto bD
b9:
	cO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ix {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ix + 1
dX:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if a4 != 0 {
		goto dY
	}
	cP = 0
bH:
	z = cP
	A = cO
	cQ = y
	goto ca
dY:
	iy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iy {
		cP = a4
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = iy + 1
	cP = a4
	goto bH
cc:
	mR = m.G31
	if l == mR {
		goto bI
	}
	mS = m.G30
	if l == mS {
		goto bI
	}
	mT = m.G5
	if l != mT {
		goto dZ
	}
bI:
	mU = m.G31
	iE = base.B2i32(l == mU)
d0:
	iF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iF {
		goto bJ
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iG
	if iG != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bJ:
	if iE == 0 {
		goto d1
	}
	mV = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[202])))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(mW)+76))
	if iI == 0 {
		goto d2
	}
	mX = m.G5
	mY = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, l0, iH, mX)
	a = m.M
	iJ = mY
d3:
	iK = 0
	if iK <= iJ {
		goto d4
	}
	aA = iK
	aB = 270
	goto c
dZ:
	iD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= iD {
		iE = iD
		goto d0
	}
	aA = l
	aB = 269
	goto c
h:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = cQ
	if bT == 0 {
		goto aw
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i9 {
		goto aw
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ja
	if ja != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	if A == 0 {
		goto ax
	}
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jb {
		goto ax
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jc
	if jc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if z == 0 {
		goto ay
	}
	jd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jd {
		goto ay
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = je
	if je != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bV == 0 {
		goto bK
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if nb == az {
		goto bK
	}
	nc = m.Env.PyException_SetTraceback(m, bV, az)
	a = m.M
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = bV
	if bW == 0 {
		goto az
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
az:
	if bU == 0 {
		goto aA
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jh {
		goto aA
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ji
	if ji != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aA:
	if az == 0 {
		goto aB
	}
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	jA = cU
	jB = bQ
	jC = a8
	goto cd
bL:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	a8 = i6
	goto h
d1:
	iP = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[193])))
	cR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[204])))
	m5 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, m4, cR, m5)
	a = m.M
	if a6 == 0 {
		goto d5
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iQ {
		B = a6
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iQ + 1
	B = a6
bM:
	m9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	na = m.G43
	if m9 == na {
		goto d6
	}
	ay = 0
	a7 = B
	iX = b + 4
	iY = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	iZ = 0
	bS = Fn11940(m, a7, iX, iY, iZ)
	a = m.M
	if ay == iZ {
		goto aC
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i0 {
		goto aC
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i1
	if i1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	i2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i2 {
		goto bN
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i3
	if i3 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bN:
	if bS != 0 {
		goto d8
	}
	aA = 0
	aB = 273
	goto c
d2:
	mZ = m.G5
	m0 = m.Env.PyObject_SetAttr(m, l0, iH, mZ)
	a = m.M
	iJ = m0
	goto d3
d4:
	m1 = m.G5
	iL = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < iL {
		goto d9
	}
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m2))) = iL + 1
d9:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m3 = m.G5
	if 1073741823 < iM {
		a8 = m3
		goto h
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iN
	iO = m.G5
	if iN == 0 {
		i6 = iO
		i7 = l0
		goto bL
	}
	a8 = iO
	goto h
d5:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto bO
	}
	m6 = m.G11
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_GivenExceptionMatches(m, iR, m7)
	a = m.M
	if m8 != 0 {
		goto ea
	}
	aA = a5
	aB = 273
	goto c
bO:
	iS = Fn11955(m, cR)
	a = m.M
	if iS != 0 {
		B = iS
		goto bM
	}
	aA = a5
	aB = 273
	goto c
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
d6:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = iT + 1
eb:
	iU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iU {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iU + 1
ec:
	iV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iV {
		goto bP
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iW
	if iW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	ay = cT
	a7 = cS
	iX = b
	iY = 2
	goto d7
d8:
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if !(i4 <= 1073741823) {
		a8 = l0
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = i5
	if i5 != 0 {
		a8 = l0
		goto h
	}
	i6 = l0
	i7 = bS
	goto bL
ce:
	jT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(jT <= 1073741823) {
		R = K
		S = H
		T = I
		U = jP
		V = jQ
		W = jR
		X = jS
		Y = J
		goto b
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jU
	jV = b + 24
	jW = b + 28
	jX = b + 32
	jY = b + 36
	if jU != 0 {
		goto ch
	}
	jZ = K
	j0 = H
	j1 = I
	j2 = jV
	j3 = jW
	j4 = jX
	j5 = jY
	j6 = J
	j7 = b6
	goto aM
}
func Fn12839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, jl, b, df, jm, ca, jn, aN, dg, dh, jo, jp, jq, di, cb, Q int32
	var jr, dj, js, dk, jt, ju, n, cc, dl, dm, jv, jw, bn, bo, dn, do int32
	var dp, dq, dr, aO, aj, ds, dt, o, du, dv, dw, dx, dy, dz, jx, jy int32
	var jz, jA, dA, dB, dC, dD, dE, dF, dG, dH, jB, cd, jC, aP, dI, dJ int32
	var jD, jE, jF, dK, ce, R, jG, dL, jH, dM, jI, jJ, p, cf, dN, dO int32
	var jK, jL, bp, bq, dP, dQ, dR, dS, dT, aQ, ak, dU, dV, q, dW, dX int32
	var dY, dZ, d0, d1, jM, jN, jO, jP, d2, d3, d4, d5, d6, aR, jQ, jR int32
	var jS, jT, al, d7, br, d8, d9, ea, jU, jV, eb, aS, ec, ed, ee, ef int32
	var eg, cg, jW, jX, aT, eh, ei, ej, ek, aU, bs, jY, ch, S, jZ, el int32
	var ci, em, cj, en, j0, am, B, C, eo, ep, j1, ck, j2, aV, eq, er int32
	var j3, j4, j5, cl, T, j6, es, j7, et, j8, j9, r, eu, ev, ew, ka int32
	var ex, kb, ey, kc, kd, j, ez, eA, ke, kf, an, eB, cm, eC, eD, eE int32
	var kg, kh, ao, ap, eF, eG, cn, co, eH, eI, G, U, bt, bu, eJ, aW int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, ki, cp, kj, aX, e2, e3, kk, kl, km, e4, cq, V, kn, e5 int32
	var ko, e6, kp, kq, s, e7, e8, e9, kr, ks, aq, ar, fa, fb, cr, cs int32
	var fc, fd, H, bv, W, bw, kt, fe, as, ff, fg, fh, fi, fj, fk, ku int32
	var fl, kv, fm, kw, kx, X, fn, ky, fo, fp, bx, kz, ct, Y, kA, fq int32
	var cu, fr, cv, fs, kB, at, cw, au, ft, fu, kC, cx, kD, aY, fv, fw int32
	var kE, kF, kG, cy, Z, kH, fx, kI, fy, kJ, kK, t, cz, fz, fA, fB int32
	var kL, cA, kM, aZ, fC, fD, kN, kO, kP, cB, a0, kQ, kR, av, aw, fE int32
	var fF, cC, cD, fG, fH, I, aa, by, bz, fI, a1, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, cE, fS, kS, cF, kT, a2, fT, fU, kU, kV, kW, cG int32
	var ab, kX, fV, kY, fW, kZ, k0, u, fX, fY, fZ, k1, k2, ax, ay, f0 int32
	var f1, cH, cI, f2, f3, ac, J, bA, bB, k3, f4, a3, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, v, bC, gg, gh, gi, bD, gj, gk, gl int32
	var bE, gm, gn, gp, bF, gq, gr, gs, bG, gt, gu, gv, gw, k4, K, w int32
	var k5, gx, k6, k7, k8, k9, la, gy, cJ, gz, cK, cL, gA, gB, cM, gC int32
	var lb, a4, gD, lc, cN, gE, L, gF, ld, gG, le, gH, lf, lg, ad, gI int32
	var cO, lh, gJ, gK, li, gL, lj, gM, lk, ll, k, gN, lm, ln, lo, lp int32
	var gO, gP, gQ, gR, gS, a5, lq, lr, N, ls, lt, gT, lu, gU, lv, lw int32
	var x, gV, gW, gX, lx, ly, az, aA, gY, gZ, cP, cQ, g0, g1, ae, a6 int32
	var bH, bI, lz, lA, g2, a7, g3, g4, g5, lB, g6, g7, g8, g9, ha, aB int32
	var lC, hb, lD, hc, lE, lF, lG, lH, lI, hd, he, bJ, lJ, lK, lL, hf int32
	var D, hg, hh, lM, lN, O, lO, hi, lP, hj, lQ, lR, E, hk, hl, lS int32
	var lT, a8, a9, hm, hn, cR, cS, ho, hp, af, ba, bK, bL, lU, lV, bM int32
	var hq, hr, cT, bN, cU, hs, ht, lW, lX, lY, lZ, l4, l5, aC, l6, hu int32
	var hv, l7, l8, l9, hw, hx, hy, hz, ma, hA, mb, mc, md, me, mf, mg int32
	var hB, mh, hC, mi, mj, y, bO, mk, ml, P, mm, hD, mn, hE, mo, mp int32
	var ag, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cV, mq, hO, mr, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, bb, mC, mD, mE, mF, bP, ah, hP int32
	var mG, mH, cW, mI, hQ, bc, hR, hS, aD, mJ, mK, aE, hT, hU, bQ, hV int32
	var hW, g, h, bR, z, mL, mM, hX, hY, mN, mO, mP, mQ, mR, mS, aF int32
	var aG, hZ, bS, h0, h1, h2, h3, h4, h5, aH, bT, h6, h7, h8, bU, h9 int32
	var ia, ib, bV, ic, id, ie, bW, ig, ih, ii, bX, ij, ik, cX, il, mT int32
	var f, mU, ai, mV, l, mW, mX, mY, bd, cY, cZ, im, in, c0, c1, io int32
	var c2, mZ, c3, ip, m0, iq, c4, ir, c5, c6, is, it, c7, iu, m1, i int32
	var bY, m2, m3, iv, iw, A, c8, ix, c9, m4, m5, iy, be, iz, m6, m7 int32
	var bf, iA, iB, da, iC, iD, bg, iE, F, bh, m8, iF, iG, db, iH, bi int32
	var iI, dc, iJ, dd, aI, aJ, iK, iL, iM, bZ, iN, iO, iP, iQ, iR, iS int32
	var aK, b0, b1, m9, na, b2, iT, iU, iV, iW, iX, iY, aL, bj, iZ, b3 int32
	var i0, i1, i2, i3, bk, i4, i5, c, d, b4, i6, i7, bl, bm, b5, i8 int32
	var i9, b6, ja, jb, b7, jc, jd, b8, je, jf, b9, jg, jh, ji, de, aM int32
	var jj, jk int32
	_ = na
	e = 0
	jl = m.G0
	b = jl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	df = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[205])))
	ca = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[206])))
	jn = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jm, ca, jn)
	a = m.M
	if aN == e {
		goto bi
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Q = aN
bk:
	jr = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[207])))
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if dk == 0 {
		goto bl
	}
	jt = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, Q, dj)
	a = m.M
	n = jt
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cc = 97
	if n != 0 {
		goto bn
	}
	c = 0
	d = cc
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b4 == 0 {
		goto l
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto l
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
l:
	bl = d
	bm = c
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b5 == 0 {
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i8 {
		goto m
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i9
	if i9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b6 == 0 {
		goto n
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		goto n
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto o
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jc {
		goto o
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jd
	if jd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 == 0 {
		goto p
	}
	je = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < je {
		goto p
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jf
	if jf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == 0 {
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jg {
		goto q
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jh
	if jh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
q:
	ji = m.G1
	Fn12702(m, ji+40395, bl, ji+903)
	a = m.M
	de = 0
	aM = bm
af:
	if aM == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	m.G0 = b + 96
	return de
bi:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ag
	}
	jo = m.G11
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dh, jp)
	a = m.M
	if jq != 0 {
		goto bo
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	c = di
	d = 97
	goto a
ag:
	cb = Fn12705(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if cb != 0 {
		Q = cb
		goto bk
	}
	c = 0
	d = 97
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bl:
	ju = m.Env.PyObject_GetAttr(m, Q, dj)
	a = m.M
	n = ju
	goto bm
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jw = m.G43
	if jv == jw {
		goto bp
	}
	dr = b + 20
	aO = n
	aj = 0
	ds = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	dt = 0
	o = Fn12691(m, aO, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if aj == dt {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	if o == dz {
		c = dw
		d = cc
		goto a
	}
	jx = m.G31
	if o == jx {
		goto aj
	}
	jy = m.G30
	if o == jy {
		goto aj
	}
	jz = m.G5
	if o != jz {
		goto br
	}
aj:
	jA = m.G31
	dC = base.B2i32(o == jA)
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	if dC != 0 {
		goto al
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[205])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[206])))
	jC = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cd, jC)
	a = m.M
	if aP == dG {
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	R = aP
bv:
	jG = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[208])))
	jH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dM == 0 {
		goto bw
	}
	jI = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, R, dL)
	a = m.M
	p = jI
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cf = 98
	if p != 0 {
		goto by
	}
	c = 0
	d = cf
	goto a
bp:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dn {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dn + 1
bz:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	dr = b + 16
	aO = bo
	aj = bn
	ds = 2
	goto bq
br:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dB < dA {
		c = dA
		d = cc
		goto a
	}
	dC = dB
	goto bs
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eb = 0
	aS = m.Env.PyObject_VectorcallMethod(m, jV, b+16, int32(-2147483646), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto an
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ed
	if ed != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aS != 0 {
		goto bD
	}
	c = eb
	d = 101
	goto a
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jR
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	al = Fn12691(m, jT, b+20, -2147483647, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	Fn12674(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	d7 = 99
	if al == aR {
		bl = d7
		bm = dF
		goto h
	}
	br = 0
	Fn12692(m, al, br, br, br)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = d7
	bm = br
	goto h
bt:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ap
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dJ, jE)
	a = m.M
	if jF != 0 {
		goto bE
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	c = dK
	d = 98
	goto a
ap:
	ce = Fn12705(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	if ce != 0 {
		R = ce
		goto bv
	}
	c = 0
	d = 98
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bw:
	jJ = m.Env.PyObject_GetAttr(m, R, dL)
	a = m.M
	p = jJ
	goto bx
by:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G43
	if jK == jL {
		goto bF
	}
	dT = b + 20
	aQ = p
	ak = 0
	dU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	dV = 0
	q = Fn12691(m, aQ, dT, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if ak == dV {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d1
	if q == d1 {
		c = dY
		d = cf
		goto a
	}
	jM = m.G31
	if q == jM {
		goto as
	}
	jN = m.G30
	if q == jN {
		goto as
	}
	jO = m.G5
	if q != jO {
		goto bH
	}
as:
	jP = m.G31
	d4 = base.B2i32(q == jP)
bI:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if d4 == 0 {
		goto bB
	}
	goto al
bF:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dP {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dP + 1
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	dT = b + 16
	aQ = bq
	ak = bp
	dU = 2
	goto bG
bH:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if d3 < d2 {
		c = d2
		d = cf
		goto a
	}
	d4 = d3
	goto bI
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aT = m.Env.PyObject_VectorcallMethod(m, jX, b+16, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if aT == 0 {
		c = cg
		d = 102
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ej {
		goto ax
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek
	if ek != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ax:
	aU = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	ch = jY
bM:
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	if S == 0 {
		goto bN
	}
	jZ = m.G5
	if S != jZ {
		goto bO
	}
bN:
	el = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if el != 0 {
		ch = el
		goto bM
	}
	ci = 0
	am = ci
	B = ci
	C = ci
bP:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	ep = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[205])))
	ck = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[212])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, j1, ck, j2)
	a = m.M
	if aV == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	T = aV
bS:
	j6 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[213])))
	j7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	et = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if et == 0 {
		goto bT
	}
	j8 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, T, es)
	a = m.M
	r = j8
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if r == 0 {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	ka = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[214])))
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ey == ew {
		goto bV
	}
	kc = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, l0, ex)
	a = m.M
	j = kc
bW:
	if j == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ez + 1
bX:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eA
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	an = m.Env.PyObject_VectorcallMethod(m, kf, b+16, int32(-2147483647), eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if eB < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
u:
	if an == 0 {
		goto e
	}
	kg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kh = m.G43
	if kg == kh {
		goto bZ
	}
	G = 0
	U = r
	bt = aU
	bu = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eJ = 0
	aW = Fn12691(m, U, bt, bu, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	if G == eJ {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eQ
	if aW == eQ {
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eR {
		goto aB
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eS
	if eS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	if B == eT {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto y
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eY {
		goto z
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[205])))
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[216])))
	kj = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cp, kj)
	a = m.M
	if aX == e0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	V = aX
b2:
	kn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[217])))
	ko = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if e6 == 0 {
		goto b3
	}
	kp = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, V, e5)
	a = m.M
	s = kp
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	e7 = 112
	if s != 0 {
		goto b5
	}
	c = 0
	d = e7
	goto a
bO:
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = em + 1
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < en {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = en + 1
b7:
	j0 = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = S
	B = cj
	C = j0
	goto bP
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT == 0 {
		goto A
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == h8 {
		goto B
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h9 {
		goto B
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia
	if ia != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ib
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bV == ib {
		goto C
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto C
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = id
	if id != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bW == ie {
		goto D
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ig {
		goto D
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ih
	if ih != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ii
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bX == ii {
		goto E
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto E
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
E:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	il = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	if il == cX {
		f = cX
		goto b8
	}
	mT = *(*int32)(unsafe.Add(a, uint32(il)+4))
	f = mT
b8:
	mU = m.G25
	ai = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = m.G67
	if f == ai {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(mV)))
	if f == l {
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+84))
	if -1 < mX {
		goto aC
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if mY&64 == 0 {
		goto aC
	}
	if ai == 0 {
		goto b9
	}
	bd = 1
	if f == ai {
		i = bd
		goto c
	}
	if f == l {
		i = bd
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY != 0 {
		goto ca
	}
	cZ = f
cb:
	if cZ == 0 {
		goto cc
	}
	im = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if im != ai {
		cZ = im
		goto cb
	}
	i = bd
c:
	bY = i
F:
	iv = bY
cd:
	if iv != 0 {
		goto i
	}
	bj = 108
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = am
	if b3 == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bk = 0
	if C == bk {
		c = bk
		d = bj
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		c = bk
		d = bj
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		c = bk
		d = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = bk
	d = bj
	goto a
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aD
	}
	j3 = m.G11
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, er, j4)
	a = m.M
	if j5 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto e
aD:
	cl = Fn12705(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	if cl == 0 {
		goto e
	}
	T = cl
	goto bS
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bT:
	j9 = m.Env.PyObject_GetAttr(m, T, es)
	a = m.M
	r = j9
	goto bU
bV:
	kd = m.Env.PyObject_GetAttr(m, l0, ex)
	a = m.M
	j = kd
	goto bW
bY:
	cm = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eD = cm
ch:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto u
cg:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC
	goto ch
bZ:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eF + 1
ci:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	cn = 2
	co = b + 16
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		G = ao
		U = ap
		bt = co
		bu = cn
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = ao
	U = ap
	bt = co
	bu = cn
	goto v
b0:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aE
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e3, kl)
	a = m.M
	if km != 0 {
		goto ck
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	bl = 112
	bm = e4
	goto h
aE:
	cq = Fn12705(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cq != 0 {
		V = cq
		goto b2
	}
	bl = 112
	bm = 0
	goto h
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b3:
	kq = m.Env.PyObject_GetAttr(m, V, e5)
	a = m.M
	s = kq
	goto b4
b5:
	e8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ks = m.G43
	if kr == ks {
		goto cl
	}
	H = 0
	bv = -2147483644
	W = s
	bw = b + 16 | 4
I:
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fe = 0
	as = Fn12691(m, W, bw, bv, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if H == fe {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk
	if as == fk {
		c = fh
		d = e7
		goto a
	}
	ku = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[218])))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fm == 0 {
		goto cm
	}
	kw = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	X = kw
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	fn = 113
	if X == 0 {
		aH = fn
		goto f
	}
	ky = m.Env.PyObject_SetItem(m, X, l1, as)
	a = m.M
	if ky < 0 {
		aH = fn
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	ct = kz
co:
	Y = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Y == 0 {
		goto cp
	}
	kA = m.G5
	if Y != kA {
		goto cq
	}
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if fq != 0 {
		ct = fq
		goto co
	}
	cu = 0
	at = cu
	cw = cu
	au = cu
cr:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[205])))
	cx = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[212])))
	kD = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cx, kD)
	a = m.M
	if aY == ft {
		goto cs
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	Z = aY
cu:
	kH = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[212])))
	kI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if fy == 0 {
		goto cv
	}
	kJ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, Z, fx)
	a = m.M
	t = kJ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	cz = 119
	if t == 0 {
		v = cz
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	fB = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[205])))
	cA = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[219])))
	kM = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cA, kM)
	a = m.M
	if aZ == 0 {
		goto cx
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = aZ
cz:
	kQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G43
	if kQ == kR {
		goto cA
	}
	I = 0
	aa = t
	by = -2147483646
	bz = aU
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	fI = 0
	a1 = Fn12691(m, aa, bz, by, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if I == fI {
		goto L
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto L
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fL {
		goto aJ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	if a1 == fP {
		v = cz
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	fS = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[205])))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[212])))
	kT = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cF, kT)
	a = m.M
	if a2 == cE {
		goto cB
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	ab = a2
cD:
	kX = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[220])))
	kY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fW == 0 {
		goto cE
	}
	kZ = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, ab, fV)
	a = m.M
	u = kZ
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fX = 122
	if u == 0 {
		v = fX
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aM
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cG
	}
	ac = u
	J = 0
	bA = -2147483646
	bB = aU
M:
	k3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	f4 = 0
	a3 = Fn12691(m, ac, bB, bA, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	if J == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	if a3 == f9 {
		v = fX
		goto d
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn12674(m, at)
	a = m.M
	Fn12674(m, cw)
	a = m.M
	Fn12674(m, au)
	a = m.M
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		de = gc
		aM = as
		goto af
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	de = ge
	aM = as
	goto af
cl:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa + 1
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fb + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	cr = 5
	cs = b + 16
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		H = aq
		bv = cr
		W = ar
		bw = cs
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = aq
	bv = cr
	W = ar
	bw = cs
	goto I
cm:
	kx = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	X = kx
	goto cn
f:
	c = as
	d = aH
	goto a
cq:
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr + 1
cJ:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fs + 1
cK:
	kB = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	at = cv
	cw = Y
	au = kB
	goto cr
d:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
O:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == gi {
		goto P
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gj {
		goto P
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gk
	if gk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
P:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gl
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE == gl {
		goto Q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gp
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == gp {
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto R
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
R:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == gs {
		goto S
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gt {
		goto S
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gu
	if gu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
S:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	k4 = m.G67
	if gw == gv {
		aG = v
		goto aP
	}
	K = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k4)))
	if K == w {
		goto cL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if gx&67108864 == 0 {
		goto cM
	}
	k6 = Fn12829(m, K, w)
	a = m.M
	cN = k6
aQ:
	if cN == 0 {
		aG = v
		goto aP
	}
cL:
	gE = m.G1
	Fn12702(m, gE+40395, v, gE+903)
	a = m.M
	Fn12840(m, bx, b+80, b+84, b+92)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gF + 1
cN:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[218])))
	le = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if gH == 0 {
		goto cO
	}
	lf = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	ad = lf
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	gI = 124
	if ad != 0 {
		goto cQ
	}
	g = 0
	h = gI
b:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	Fn12674(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	Fn12674(m, z)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12674(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	mM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12674(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Fn12841(m, bR, b+36, b+40, b+44)
	a = m.M
	Fn12840(m, bR, b+60, b+56, b+52)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hX {
		goto aR
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hY
	if hY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12832(m, bR, mN, mO, mP)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12730(m, bR, mQ, mR, mS)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	aG = h
aP:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cw
	if bS == 0 {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h0 {
		goto T
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h1
	if h1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	if at == 0 {
		goto U
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h2 {
		goto U
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h3
	if h3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if au == 0 {
		aH = aG
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		aH = aG
		goto f
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		aH = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aH = aG
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	v = gf
	goto d
aT:
	gf = 119
	goto aS
cs:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cR
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fw, kF)
	a = m.M
	if kG == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	cy = Fn12705(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if cy != 0 {
		Z = cy
		goto cu
	}
	v = 119
	goto d
cv:
	kK = m.Env.PyObject_GetAttr(m, Z, fx)
	a = m.M
	t = kK
	goto cw
cx:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cS
	}
	kN = m.G11
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fD, kO)
	a = m.M
	if kP == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	cB = Fn12705(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB == 0 {
		v = cz
		goto d
	}
	a0 = cB
	goto cz
cA:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fE {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fE + 1
cT:
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fF + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	cC = 3
	cD = b + 16
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		I = av
		aa = aw
		by = cC
		bz = cD
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = av
	aa = aw
	by = cC
	bz = cD
	goto K
cB:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aU
	}
	kU = m.G11
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, fU, kV)
	a = m.M
	if kW != 0 {
		goto cV
	}
	gf = 122
	goto aS
aU:
	cG = Fn12705(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if cG != 0 {
		ab = cG
		goto cD
	}
	v = 122
	goto d
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cE:
	k0 = m.Env.PyObject_GetAttr(m, ab, fV)
	a = m.M
	u = k0
	goto cF
cG:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f0 + 1
cW:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f1 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	cH = 3
	cI = b + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f2 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f3
	if f3 != 0 {
		ac = ay
		J = ax
		bA = cH
		bB = cI
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = ay
	J = ax
	bA = cH
	bB = cI
	goto M
cM:
	k7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto j
	}
	if -1 < gx {
		goto j
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if k9&1073741824 == 0 {
		goto j
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if la&64 == 0 {
		goto j
	}
	gy = 1
	if K == w {
		a4 = gy
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if cJ == 0 {
		goto cY
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= gz {
		goto cZ
	}
	gD = 0
c0:
	cN = gD
	goto aQ
j:
	lc = m.Env.PyErr_GivenExceptionMatches(m, K, w)
	a = m.M
	cN = lc
	goto aQ
g:
	gD = a4
	goto c0
cY:
	cM = K
c1:
	if cM == 0 {
		goto c2
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if gC != w {
		cM = gC
		goto c1
	}
	a4 = gy
	goto g
cZ:
	cK = cJ + 16
	cL = gz + -1
c3:
	gA = *(*int32)(unsafe.Add(a, uint32(cK)))
	gB = base.B2i32(gA == w)
	if gA == w {
		a4 = gB
		goto g
	}
	if cL != 0 {
		cK = cK + 4
		cL = cL + -1
		goto c3
	}
	a4 = gB
	goto g
c2:
	lb = m.G14
	a4 = base.B2i32(w == lb)
	goto g
cO:
	lg = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	ad = lg
	goto cP
cQ:
	cO = 0
	lh = m.Env.PyObject_DelItem(m, ad, l1)
	a = m.M
	if lh < cO {
		g = cO
		h = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aV:
	li = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[218])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gM == 0 {
		goto c4
	}
	lk = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l0, gL)
	a = m.M
	k = lk
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	gN = 125
	if k == 0 {
		g = cO
		h = gN
		goto b
	}
	lm = m.G31
	if k == lm {
		goto aW
	}
	ln = m.G30
	if k == ln {
		goto aW
	}
	lo = m.G5
	if k != lo {
		goto c6
	}
aW:
	lp = m.G31
	gQ = base.B2i32(k == lp)
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gR {
		goto aX
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gS
	if gS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if gQ != 0 {
		goto V
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12830(m, a5, b+52, b+56, b+60)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[212])))
	N = Fn12689(m, lr)
	a = m.M
	if N != 0 {
		goto c8
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g6 = 0
	g7 = ls
c9:
	g8 = 0
	g9 = g6
	ha = g7
da:
	Fn12674(m, g9)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	Fn12674(m, g8)
	a = m.M
	Fn12674(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	lC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12674(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	hb = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	if hb == aB {
		hc = aB
		goto db
	}
	lD = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	hc = lD
db:
	lE = m.G67
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.G25
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = Fn12738(m, hc, lH, lF)
	a = m.M
	if lI != 0 {
		goto dc
	}
	hu = aB
	hv = 127
dd:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12832(m, a5, l7, l8, l9)
	a = m.M
	g = hu
	h = hv
	goto b
c4:
	ll = m.Env.PyObject_GetAttr(m, l0, gL)
	a = m.M
	k = ll
	goto c5
c6:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gP < gO {
		g = gO
		h = gN
		goto b
	}
	gQ = gP
	goto c7
V:
	mg = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[221])))
	mh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hC == 0 {
		goto de
	}
	mi = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, L, hB)
	a = m.M
	y = mi
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	bO = 131
	if y != 0 {
		goto dg
	}
	g = 0
	h = bO
	goto b
dh:
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12674(m, ma)
	a = m.M
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hA
	mb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12674(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	mc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12674(m, mc)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+52))
	me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12832(m, a5, md, me, mf)
	a = m.M
	goto V
dc:
	hf = m.G1
	Fn12702(m, hf+40395, 127, hf+903)
	a = m.M
	Fn12840(m, a5, b+88, b+48, b+76)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hg + 1
di:
	hh = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[222])))
	O = Fn12689(m, lN)
	a = m.M
	if O == hh {
		cT = hh
		goto a0
	}
	lO = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[223])))
	lP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if hj == 0 {
		goto dj
	}
	lQ = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, O, hi)
	a = m.M
	E = lQ
dk:
	if E != 0 {
		goto dl
	}
	cT = O
a0:
	bN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn12674(m, cU)
	a = m.M
	Fn12674(m, cT)
	a = m.M
	Fn12674(m, cU)
	a = m.M
	Fn12841(m, bN, b+44, b+40, b+36)
	a = m.M
	Fn12840(m, bN, b+64, b+68, b+72)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hs {
		goto a1
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ht
	if ht != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn12832(m, bN, lW, lX, lY)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12730(m, bN, lZ, l4, l5)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hu = l6
	hv = 129
	goto dd
dm:
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto a2
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12674(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12674(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	lL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12674(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	goto V
c8:
	lt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[213])))
	lu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gU == 0 {
		goto dn
	}
	lv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, N, gT)
	a = m.M
	x = lv
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x != 0 {
		goto dp
	}
	gV = 0
	g8 = N
	g9 = gV
	ha = gV
	goto da
dn:
	lw = m.Env.PyObject_GetAttr(m, N, gT)
	a = m.M
	x = lw
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a3:
	lx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ly = m.G43
	if lx == ly {
		goto dq
	}
	ae = x
	a6 = 0
	bH = -2147483647
	bI = aU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lA
	g2 = 0
	a7 = Fn12691(m, ae, bI, bH, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn12674(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g5
	if a7 != 0 {
		goto dm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g6 = lB
	g7 = g5
	goto c9
dq:
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gY + 1
dr:
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gZ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cP = 2
	cQ = b + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	if g1 != 0 {
		ae = aA
		a6 = az
		bH = cP
		bI = cQ
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = aA
	a6 = az
	bH = cP
	bI = cQ
	goto W
dj:
	lR = m.Env.PyObject_GetAttr(m, O, hi)
	a = m.M
	E = lR
	goto dk
dl:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto a5
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	lS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lT = m.G43
	if lS == lT {
		goto dt
	}
	af = E
	ba = 0
	bK = -2147483646
	bL = aU
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lV
	bM = Fn12691(m, af, bL, bK, 0)
	a = m.M
	Fn12674(m, ba)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a6:
	if bM != 0 {
		goto dh
	}
	cT = 0
	goto a0
dt:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn + 1
dv:
	cR = 3
	cS = b + 16
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ho {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hp
	if hp != 0 {
		af = a8
		ba = a9
		bK = cR
		bL = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	af = a8
	ba = a9
	bK = cR
	bL = cS
	goto X
de:
	mj = m.Env.PyObject_GetAttr(m, L, hB)
	a = m.M
	y = mj
	goto df
dg:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[221])))
	P = Fn12689(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	if P == 0 {
		g = y
		h = bO
		goto b
	}
	mm = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[226])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if hE == 0 {
		goto dw
	}
	mo = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, P, hD)
	a = m.M
	ag = mo
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	if ag == 0 {
		g = y
		h = bO
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = Fn12842(m, y, ag)
	a = m.M
	if hI < hH {
		g = y
		h = bO
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto a8
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	if hI == hN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mq = m.G17
	if cV != mq {
		goto dz
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hO {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hO + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ah = l1
dB:
	hP = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	cW = 132
	mI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bc = Fn12836(m, b+16, mI+21, hQ<<25>>31+int32(uint32(hQ)>>2)&7)
	a = m.M
	if bc != 0 {
		goto dC
	}
	g = 0
	h = cW
	goto b
dw:
	mp = m.Env.PyObject_GetAttr(m, P, hD)
	a = m.M
	ag = mp
	goto dx
dy:
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12730(m, mC, mD, mE, mF)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	g = bP
	h = 134
	goto b
dz:
	mr = m.G36
	if cV != mr {
		goto dD
	}
	ms = m.G36
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+44))
	mu = m.T0[mt].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bb = mu
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	if bb != 0 {
		ah = bb
		goto dB
	}
	g = 0
	h = 132
	goto b
dD:
	mv = m.G35
	if cV == mv {
		mw = m.G35
		mx = *(*int32)(unsafe.Add(a, uint32(mw)+44))
		my = m.T0[mx].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		bb = my
		goto ba
	}
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[229])))
	mB = m.Env.PyObject_Format(m, l1, mA)
	a = m.M
	bb = mB
	goto ba
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		goto bb
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	mJ = m.G6
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	aE = Fn12691(m, mK, b+12, -2147483647, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn12674(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	if aE == 0 {
		g = aD
		h = cW
		goto b
	}
	bQ = 0
	Fn12692(m, aE, bQ, bQ, bQ)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = bQ
	h = cW
	goto b
i:
	iw = m.G1
	Fn12702(m, iw+40395, 108, iw+903)
	a = m.M
	Fn12840(m, bs, b+92, b+88, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		c9 = c8
		goto dE
	}
	ix = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	c9 = ix
dE:
	m4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m5 = m.G17
	if m4 != m5 {
		goto dF
	}
	if 1073741823 < c9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c9 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	be = A
dH:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	m6 = m.G6
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	bf = Fn12691(m, m7, b+20, -2147483647, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iA {
		goto be
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iB
	if iB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
be:
	if bf == 0 {
		goto k
	}
	da = 0
	Fn12692(m, bf, da, da, da)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	F = *(*int32)(unsafe.Add(a, uint32(iE)))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(iE))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if F == bh {
		goto dI
	}
	m8 = m.G5
	if F != m8 {
		goto dJ
	}
dI:
	if F == 0 {
		goto Y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iF {
		goto Y
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iG
	if iG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	iJ = 0
	dd = bh
	aI = iJ
	aJ = iJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	Fn12840(m, bg, b+72, b+68, b+64)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iK {
		goto bf
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iL
	if iL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = dd
	if bZ == 0 {
		goto Z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iN {
		goto Z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iO
	if iO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	if aI == 0 {
		goto aa
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iP {
		goto aa
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iQ
	if iQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	if aJ == 0 {
		goto ab
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iR {
		goto ab
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iS
	if iS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b1 == 0 {
		goto bg
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if m9 == aK {
		goto bg
	}
	na = m.Env.PyException_SetTraceback(m, b1, aK)
	a = m.M
bg:
	b2 = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = b1
	if b2 == 0 {
		goto ac
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iT {
		goto ac
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iU
	if iU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ac:
	if b0 == 0 {
		goto ad
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iV {
		goto ad
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iW
	if iW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iX {
		goto ae
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iY
	if iY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	bj = 110
	goto ce
aC:
	m2 = m.Env.PyErr_GivenExceptionMatches(m, f, ai)
	a = m.M
	if m2 != 0 {
		goto i
	}
	m3 = m.Env.PyErr_GivenExceptionMatches(m, f, l)
	a = m.M
	iv = m3
	goto cd
b9:
	iq = 1
	if f == l {
		i = iq
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c4 == 0 {
		goto dL
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if 1 <= ir {
		goto dM
	}
	bY = 0
	goto F
cc:
	mZ = m.G14
	if ai == mZ {
		i = bd
		goto c
	}
	c3 = f
dN:
	if c3 == 0 {
		goto dO
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if ip != l {
		c3 = ip
		goto dN
	}
	i = bd
	goto c
ca:
	in = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if !(1 <= in) {
		bY = 0
		goto F
	}
	c0 = cY + 16
	c1 = in + -1
dP:
	io = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = base.B2i32(io == ai) | base.B2i32(io == l)
	if c2 != 0 {
		i = c2
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dP
	}
	i = c2
	goto c
dO:
	m0 = m.G14
	bY = base.B2i32(l == m0)
	goto F
dL:
	c7 = f
dQ:
	if c7 == 0 {
		goto dR
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if iu != l {
		c7 = iu
		goto dQ
	}
	i = iq
	goto c
dM:
	c5 = c4 + 16
	c6 = ir + -1
dS:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	it = base.B2i32(is == l)
	if is == l {
		i = it
		goto c
	}
	if c6 != 0 {
		c5 = c5 + 4
		c6 = c6 + -1
		goto dS
	}
	i = it
	goto c
dR:
	m1 = m.G14
	i = base.B2i32(l == m1)
	goto c
dF:
	iy = m.Env.PyObject_Str(m, A)
	a = m.M
	if iy == 0 {
		goto k
	}
	be = iy
	goto dH
dJ:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iH + 1
dT:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bi != 0 {
		goto dU
	}
	dc = 0
bh:
	dd = F
	aI = db
	aJ = dc
	goto dK
dU:
	iI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iI {
		dc = bi
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iI + 1
	dc = bi
	goto bh
}
