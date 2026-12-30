//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p39"
	"unsafe"
)

func Fn291(m *base.Module, l0 int32) int32 {
	Fn285(m, l0)
	return 0
}
func Fn1872(m *base.Module, l0 int32) int32 {
	a := m.M
	var jb, b, jc, c7, jd, je, jf, c8, c9, bE, b7, da, db, dc, dd, de int32
	var df, b8, jg, jh, ji, jj, b9, ca, dg, jk, dh, cb, jl, di, jm, dj int32
	var dk, dl, dm, dn, do, dp, cc, p, cd, aQ, dq, dr, ce, jn, jo, aC int32
	var bF, ah, jp, jq, ds, dt, jr, du, dv, cf, aR, js, jt, cg, bG, ch int32
	var ci, bH, bI, cj, ck, bJ, cl, ju, jv, dw, dx, bK, jw, bL, dy, dz int32
	var jx, dA, dB, cm, bM, dC, jy, dD, dE, cn, co, dF, dG, dH, dI, dJ int32
	var cp, cq, jz, jA, jB, dK, bN, jC, dL, jD, dM, jE, jF, dN, aS, dO int32
	var dP, dQ, dR, jG, jH, dS, jI, jJ, jK, jL, cr, jM, jN, jO, jP, cs int32
	var jQ, jR, dT, jS, jT, jU, jV, jW, jX, jY, jZ, j0, ct, aD, dU, dV int32
	var j1, j2, j3, dW, dX, bO, cu, j4, j5, aE, dY, j6, j7, j8, dZ, d0 int32
	var cv, j9, ka, aF, d1, kb, kc, kd, d2, d3, cw, ke, kf, aG, d4, kg int32
	var kh, ki, d5, d6, bP, kj, kk, aH, d7, kl, km, kn, d8, d9, ea, ko int32
	var u, kp, ai, eb, kq, ec, aI, ed, kr, ks, kt, ee, ef, eg, eh, ei int32
	var ku, kv, f, ej, cx, aT, kw, kx, ky, kz, L, kA, kB, kC, kD, ek int32
	var kE, kF, el, em, en, eo, ep, cy, aU, kG, kH, kI, kJ, N, kK, kL int32
	var kM, kN, eq, kO, kP, er, es, et, eu, ev, cz, aV, kQ, kR, kS, kT int32
	var O, kU, kV, kW, kX, ew, kY, kZ, ex, ey, ez, eA, eB, cA, aW, k0 int32
	var k1, k2, k3, P, k4, k5, k6, k7, eC, k8, k9, eD, eE, eF, eG, eH int32
	var cB, aX, la, lb, lc, ld, Q, le, lf, lg, lh, eI, li, lj, eJ, eK int32
	var eL, eM, eN, cC, aY, lk, ll, lm, ln, R, lo, lp, lq, lr, eO, ls int32
	var lt, eP, eQ, eR, eS, eT, eU, lu, lv, aj, eV, lw, eW, eX, lx, ly int32
	var lz, eY, eZ, e0, e1, e2, lA, lB, aZ, aJ, e3, e4, e5, e6, lC, lD int32
	var lE, e7, e8, a0, lF, lG, lH, lI, S, lJ, lK, cD, e9, fa, fb, lL int32
	var lM, lN, fc, fd, lO, lP, T, lQ, fe, lR, ff, lS, lT, ak, cE, fg int32
	var fh, lU, lV, a1, lW, lX, bQ, fi, fj, fk, fl, fm, fn, fo, a2, lY int32
	var lZ, l1, l2, al, l3, fp, l4, l5, l6, fq, fr, fs, l7, l8, l, l9 int32
	var ft, fu, ma, a3, mb, fv, fw, cF, mc, v, fx, fy, md, me, mf, fz int32
	var fA, mg, mh, mi, fB, fC, fD, mj, mk, U, ml, fE, mm, fF, mn, mo int32
	var r, fG, fH, fI, mp, mq, aK, mr, ms, a4, mt, mu, cG, cH, fJ, fK int32
	var fL, fM, a5, fN, cI, fO, bR, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var mv, fY, fZ, f0, f1, cJ, mw, f2, mx, my, f3, cK, a6, mz, mA, mB int32
	var mC, am, mD, f4, f5, mE, mF, mG, f6, f7, mH, mI, k, f8, mJ, f9 int32
	var mK, mL, mM, mN, a7, mO, ga, cL, gb, mP, w, gc, gd, mQ, mR, mS int32
	var ge, gf, mT, mU, mV, gg, gh, gi, aL, cM, mW, mX, V, mY, gj, mZ int32
	var gk, m0, m1, q, cN, gl, gm, m2, m3, aM, gn, m4, m5, aN, gp, gq int32
	var gr, m6, m7, a8, m8, m9, cO, cP, gs, gt, gu, gv, gw, gx, a9, cQ int32
	var bS, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, na, gI, gJ, gK, gL int32
	var cR, nb, gM, nc, nd, gN, o, ba, ne, nf, ng, nh, an, ni, gO, gP int32
	var nj, nk, nl, gQ, gR, nm, nn, W, no, gS, np, gT, nq, nr, ao, gU int32
	var gV, ns, nt, bb, nu, nv, bT, gW, gX, gY, gZ, g0, g1, g2, bc, nw int32
	var nx, ny, nz, ap, nA, g3, nB, nC, nD, g4, g5, g6, bd, nE, nF, nG int32
	var nH, aq, nI, g7, nJ, nK, nL, g8, g9, ha, be, nM, nN, nO, nP, ar int32
	var nQ, hb, nR, nS, nT, hc, hd, bf, nU, nV, nW, nX, X, nY, nZ, cS int32
	var he, hf, hg, n0, n1, n2, hh, hi, n3, n4, Y, n5, hj, n6, hk, n7 int32
	var n8, as, hl, hm, n9, oa, bg, ob, bU, hn, ho, hp, hq, hr, hs, bh int32
	var oc, od, oe, of, Z, og, oh, cT, ht, hu, hv, oi, oj, ok, hw, hx int32
	var ol, om, aa, on, hy, oo, hz, op, oq, x, hA, hB, hC, or, os, ab int32
	var ot, hD, ou, hE, ov, ow, E, hF, hG, ox, hH, oy, hI, oz, oA, at int32
	var hJ, hK, hL, oB, oC, bi, bV, hM, hN, hO, hP, hQ, hR, hS, hT, bj int32
	var oD, oE, oF, oG, ac, oH, oI, cU, hU, hV, hW, oJ, oK, oL, hX, hY int32
	var hZ, oM, n, bk, cV, y, h0, h1, oN, oO, oP, h2, h3, oQ, oR, oS int32
	var h4, h5, oT, oU, ad, oV, h6, oW, h7, oX, oY, s, h8, h9, oZ, o0 int32
	var aO, o1, o2, bl, o3, o4, cW, cX, ia, ib, ic, id, ie, cY, ig, bm int32
	var bW, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cZ, o5 int32
	var iu, o6, o7, iv, aP, iw, o8, o9, pa, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bX, bY, bZ, iO, b0, b1 int32
	var b2, b3, b4, b5, pb, pc, pd, pe, pf, iP, au, av, aw, g, h, i int32
	var j, iQ, z, t, A, B, C, D, iR, iS, bn, bo, bp, bq, br, iT int32
	var iU, bs, bt, bu, bv, c0, F, G, H, I, J, iV, iW, ax, ay, az int32
	var aA, bw, bx, by, bz, bA, iX, iY, aB, bB, bC, bD, iZ, i0, ae, af int32
	var ag, c1, i1, i2, i3, pg, ph, pi, c2, c3, i4, i5, d, c, e, pj int32
	var i6, pk, pl, c4, i7, b6, pm, i8, i9, pn, po, pp, pq, K, pr, ps int32
	var ja, c5, c6 int32
	var pt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jk, kA, kK, kU, k4, le, lo, lw, lJ, l3, mD, mN, ni, nA, nI, nQ
	_, _, _, _ = nY, og, oH, pf
	jb = m.G0
	b = jb - 288
	m.G0 = b
	jc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[0])))
	if c7 == 0 {
		goto a3
	}
	if c7 != l0 {
		goto a4
	}
	c5 = 0
	c6 = b
t:
	m.G0 = c6 + 288
	return c5
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8 + 1
a5:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[0]))) = l0
	bE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1]))) = bE
	b7 = 0
	if bE != 0 {
		goto a6
	}
	d = b7
	c = b
	e = 1
a:
	pj = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[0])))
	if i6 == 0 {
		goto a7
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	if d^1|base.B2i32(pl == 0) != 0 {
		b6 = i6
		goto a8
	}
	c4 = m.G1
	Fn1886(m, c4+39490, e, c4+2462)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[0])))
	if i7 == 0 {
		K = c
		goto e
	}
	b6 = i7
a8:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[0]))) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		K = c
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		K = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = c
e:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[0])))
	if ps != 0 {
		goto a9
	}
	ja = -1
ba:
	c5 = ja
	c6 = K
	goto t
a4:
	jd = m.G1
	je = m.G6
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+95036)
	a = m.M
	c5 = -1
	c6 = b
	goto t
a6:
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = da + 1
bb:
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[2]))) = dc
	if dc == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	dd = m.G1
	de = m.Env.PyImport_AddModuleRef(m, dd+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3]))) = de
	if de == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	df = 0
	b8 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[0])))
	jh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2])))
	ji = m.Env.PyObject_SetAttrString(m, jg, b8+79331, jh)
	a = m.M
	if !(df <= ji) {
		d = df
		c = b
		e = 1
		goto a
	}
	jj = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if b9&-65536 == 51314688 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+68))) = int32(uint32(b9)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 39495
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 50919
	dg = b + 80
	jk = m.Env.PyOS_snprintf(m, dg, int32(200), ca+70480, b+48)
	a = m.M
	dh = 1
	cb = 0
	jl = m.Env.PyErr_WarnEx(m, cb, dg, dh)
	a = m.M
	if jl < cb {
		d = cb
		c = b
		e = dh
		goto a
	}
bc:
	di = 0
	jm = m.G1
	dj = m.Env.PyTuple_New(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4]))) = dj
	if dj == 0 {
		d = di
		c = b
		e = 1
		goto a
	}
	dk = 0
	dl = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, dl+99017, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[5]))) = dm
	if dm == 0 {
		d = dk
		c = b
		e = 1
		goto a
	}
	dn = 0
	do = m.G1
	dp = m.Env.PyUnicode_FromStringAndSize(m, do+99017, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[6]))) = dp
	if dp == 0 {
		d = dn
		c = b
		e = 1
		goto a
	}
	cc = 0
	p = m.Env.PyBytes_FromStringAndSize(m, cc, int32(3672))
	a = m.M
	if p == cc {
		d = cc
		c = b
		e = 1
		goto a
	}
	cd = b + 84
	aQ = p + 16
	dq = 0
	dr = dq
	ce = dq
bd:
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+195392+ce))))
	aC = dr
	bF = jo | 65280
	ah = ce + 1
be:
	if bF&1 == 0 {
		goto bf
	}
	jp = m.G1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+195392+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aC))) = uint8(jq)
	ds = 1
	bH = aC + ds
	bI = ah + ds
bg:
	if 3672 <= uint32(bH) {
		goto bh
	}
	if bF&512 == 0 {
		dr = bH
		ce = bI
		goto bd
	}
	aC = bH
	bF = int32(uint32(bF) >> 1)
	ah = bI
	goto be
bh:
	if bI != 2632 {
		goto bi
	}
	cj = 0
	ck = cj
	bJ = cj
	cl = cj
bj:
	ju = m.G1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+194608+bJ))))
	dw = jv & 63
	dx = 0
	bK = m.Env.PyUnicode_DecodeUTF8(m, aQ+ck, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	if bK == dx {
		bL = bK
		goto u
	}
	if uint32(cl) < 28 {
		bL = bK
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = jw
u:
	if bL != 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	d = 0
	c = b
	e = 1
	goto a
bf:
	dt = ah + 2
	jr = m.G1
	du = jr + 195392 + ah
	dv = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	cf = dv & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(du+1))))
	if dv <= -1 {
		goto bl
	}
	cg = dt
	bG = aR
	ch = cf
w:
	ci = bG + 3
	if ci == 0 {
		goto bm
	}
	base.MemoryCopy(m, aQ+aC, aQ+(aC-(ch+bG))+-3, ci)
bm:
	bH = ci + aC
	bI = cg
	goto bg
bl:
	if !(base.I32_extend8_s(aR) < 0) {
		cg = dt
		bG = aR & 31
		ch = aR<<2&384 + cf
		goto w
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+195392+ah+2))))
	cg = ah + 3
	bG = jt
	ch = aR<<7&16256 + cf
	goto w
bi:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+69012)
	a = m.M
	c2 = 0
	c3 = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		d = c2
		c = b
		e = c3
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		d = c2
		c = b
		e = c3
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c2
	c = b
	e = c3
	goto a
bn:
	cm = dA
	bM = -76
bo:
	dC = m.G1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dC+195312+bM+76))))
	dD = jy & 511
	dE = m.Env.PyBytes_FromStringAndSize(m, aQ+cm, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC+893092+bM+988))) = dE
	if dE != 0 {
		goto bp
	}
	cn = 0
	co = 1
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		d = cn
		c = b
		e = co
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		d = cn
		c = b
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = cn
	c = b
	e = co
	goto a
bk:
	jx = m.G1
	*(*int32)(unsafe.Add(a, uint32(jx+893092+bJ+220))) = bL
	dA = ck + dw
	dB = cl + 1
	if dB != 173 {
		ck = dA
		bJ = bJ + 4
		cl = dB
		goto bj
	}
	goto bn
bq:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cp = 220
br:
	cq = 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz+893092+cp)))
	jB = m.Env.PyObject_Hash(m, jA)
	a = m.M
	if jB == -1 {
		goto bs
	}
	dK = cp + 4
	if dK != 988 {
		cp = dK
		goto br
	}
	bN = 0
	jC = m.G1
	dL = m.Env.PyLong_FromLong(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[7]))) = dL
	if dL == bN {
		d = bN
		c = b
		e = cq
		goto a
	}
	jD = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[8]))) = dM
	if dM == 0 {
		d = bN
		c = b
		e = cq
		goto a
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		goto c
	}
	jF = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	dN = 1
	aS = m.Env.PyTuple_Pack(m, dN, b+32)
	a = m.M
	if aS == 0 {
		goto bt
	}
	dO = m.G1
	dP = Fn1873(m, 0, dO+714844, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[9]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		dS = dP
		goto bu
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[9])))
	dS = jH
bu:
	if dS != 0 {
		goto y
	}
bt:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto y
	}
	d = 1
	c = b
	e = dN
	goto a
bp:
	dH = bM + 4
	if dH != 0 {
		cm = cm + dD
		bM = dH
		goto bo
	}
	goto bq
c:
	i3 = 1
	d = i3
	c = b
	e = i3
	goto a
h:
	c1 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i1 {
		d = c1
		c = ae
		e = af
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2
	if i2 != 0 {
		d = c1
		c = ae
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = c1
	c = ae
	e = af
	goto a
j:
	if aB == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	if bD != 0 {
		ae = bB
		af = bC
		ag = bD
		goto h
	}
	d = 1
	c = bB
	e = bC
	goto a
o:
	iX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iX {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iY
	if iY != 0 {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aB = bw
	bB = bx
	bC = by
	bD = bA
	goto j
i:
	if az == 0 {
		aB = ax
		bB = b
		bC = ay
		bD = aA
		goto j
	}
	bw = ax
	bx = b
	by = ay
	bz = az
	bA = aA
	goto o
f:
	iV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iV {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iW
	if iW != 0 {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ax = F
	ay = G
	az = I
	aA = J
	goto i
k:
	c0 = 0
	if bt == c0 {
		ax = c0
		ay = bs
		az = bu
		aA = bv
		goto i
	}
	F = c0
	G = bs
	H = bt
	I = bu
	J = bv
	goto f
p:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bs = bn
	bt = bp
	bu = bq
	bv = br
	goto k
d:
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if A == 0 {
		bs = z
		bt = B
		bu = C
		bv = D
		goto k
	}
	bn = z
	bo = A
	bp = B
	bq = C
	br = D
	goto p
b:
	iQ = 0
	z = g
	t = h
	A = i
	B = j
	C = iQ
	D = iQ
	goto d
g:
	g = au
	h = av
	i = aw
	j = 0
	goto b
l:
	pb = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pb
	pc = m.G1
	pd = m.G26
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+26051, b)
	a = m.M
	iP = 0
	z = b1
	t = b2
	A = iP
	B = iP
	C = b4
	D = b5
	goto d
A:
	iO = 0
	ax = iO
	ay = 75
	az = l
	aA = iO
	goto i
m:
	bw = 0
	bx = b
	by = bX
	bz = bY
	bA = bZ
	goto o
B:
	iN = 0
	F = iN
	G = iK
	H = iL
	I = iM
	J = iN
	goto f
C:
	iK = iI
	iL = iJ
	iM = 0
	goto B
D:
	iH = 0
	F = iH
	G = iE
	H = iF
	I = iH
	J = iG
	goto f
E:
	iD = 0
	z = iz
	t = iA
	A = iB
	B = iD
	C = iD
	D = iC
	goto d
bs:
	d = 0
	c = b
	e = cq
	goto a
y:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto c
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[10])))
	if jL == 0 {
		goto bw
	}
	cr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[0])))
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	jO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	jP = m.Env.PyObject_SetAttr(m, jM, jN, jO)
	a = m.M
	if jP < 0 {
		goto c
	}
bw:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto c
	}
	jQ = m.G1
	jR = m.Env.PyDict_GetItemString(m, cs, jQ+39495)
	a = m.M
	if jR != 0 {
		goto bx
	}
	dT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	jT = m.Env.PyDict_SetItemString(m, cs, dT+39495, jS)
	a = m.M
	if jT < 0 {
		goto c
	}
bx:
	jU = Fn1874(m)
	a = m.M
	if jU < 0 {
		goto c
	}
	jV = Fn1875(m)
	a = m.M
	if jV < 0 {
		goto c
	}
	jW = Fn1876(m)
	a = m.M
	if jW < 0 {
		goto c
	}
	jX = Fn1877(m)
	a = m.M
	if jX < 0 {
		goto c
	}
	jY = Fn1878(m)
	a = m.M
	if jY < 0 {
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[13])))
	ct = 0
	aD = Fn1879(m, j0, ct, ct)
	a = m.M
	if aD == ct {
		goto c
	}
	dU = 0
	dV = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[13])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aD)
	a = m.M
	if !(dU <= j3) {
		g = 1
		h = aD
		i = dU
		j = 0
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	bO = 1
	cu = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[14])))
	aE = Fn1879(m, j5, cu, cu)
	a = m.M
	if aE == 0 {
		d = bO
		c = b
		e = 2
		goto a
	}
	dY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[15])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, aE)
	a = m.M
	if !(0 <= j8) {
		g = 2
		h = aE
		i = cu
		j = 0
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	cv = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[16])))
	aF = Fn1879(m, ka, cv, cv)
	a = m.M
	if aF == 0 {
		d = bO
		c = b
		e = 3
		goto a
	}
	d1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	kc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[15])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, aF)
	a = m.M
	if !(0 <= kd) {
		g = 3
		h = aF
		i = cv
		j = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	cw = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[17])))
	aG = Fn1879(m, kf, cw, cw)
	a = m.M
	if aG == 0 {
		d = bO
		c = b
		e = 4
		goto a
	}
	d4 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	kh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[15])))
	ki = m.Env.PyDict_SetItem(m, kg, kh, aG)
	a = m.M
	if !(0 <= ki) {
		g = 4
		h = aG
		i = cw
		j = 0
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	bP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[18])))
	aH = Fn1879(m, kk, bP, bP)
	a = m.M
	if aH == 0 {
		d = bO
		c = b
		e = 5
		goto a
	}
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	km = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[18])))
	kn = m.Env.PyDict_SetItem(m, kl, km, aH)
	a = m.M
	if !(0 <= kn) {
		g = 5
		h = aH
		i = bP
		j = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	ea = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	u = 1
	kp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[15])))
	ai = Fn1879(m, kp, b+80, u)
	a = m.M
	if ai == 0 {
		d = u
		c = b
		e = 6
		goto a
	}
	eb = 6
	kq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[19])))
	aI = Fn1880(m, ai, ec)
	a = m.M
	if aI == 0 {
		au = eb
		av = ai
		aw = bP
		goto g
	}
	ed = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	kt = m.Env.PyDict_SetItem(m, ks, ec, aI)
	a = m.M
	if !(ed <= kt) {
		g = eb
		h = ai
		i = aI
		j = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	ei = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[20])))
	kv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[21])))
	f = Fn1881(m, ku, kv)
	a = m.M
	if f == 0 {
		d = u
		c = b
		e = 8
		goto a
	}
	ej = 10
	cx = 0
	aT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	L = Fn1882(m, aT+714576, kw, cx, kx, ky, kz)
	a = m.M
	if L == cx {
		au = ej
		av = f
		aw = cx
		goto g
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kC = m.G23
	kD = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[24])))
	if kB != kC {
		goto by
	}
	kE = m.Env.PyDict_SetItem(m, f, ek, L)
	a = m.M
	el = kE
bz:
	em = 0
	if em <= el {
		goto bA
	}
	g = ej
	h = f
	i = L
	j = em
	goto b
by:
	kF = m.Env.PyObject_SetItem(m, f, ek, L)
	a = m.M
	el = kF
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	ep = 14
	cy = 0
	aU = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[25])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	N = Fn1882(m, aU+714592, kG, cy, kH, kI, kJ)
	a = m.M
	if N == cy {
		au = ep
		av = f
		aw = cy
		goto g
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kM = m.G23
	kN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[27])))
	if kL != kM {
		goto bB
	}
	kO = m.Env.PyDict_SetItem(m, f, eq, N)
	a = m.M
	er = kO
bC:
	es = 0
	if es <= er {
		goto bD
	}
	g = ep
	h = f
	i = N
	j = es
	goto b
bB:
	kP = m.Env.PyObject_SetItem(m, f, eq, N)
	a = m.M
	er = kP
	goto bC
bD:
	et = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < et {
		goto N
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eu
	if eu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = 17
	cz = 0
	aV = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[28])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	O = Fn1882(m, aV+714608, kQ, cz, kR, kS, kT)
	a = m.M
	if O == cz {
		au = ev
		av = f
		aw = cz
		goto g
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G23
	kX = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[30])))
	if kV != kW {
		goto bE
	}
	kY = m.Env.PyDict_SetItem(m, f, ew, O)
	a = m.M
	ex = kY
bF:
	ey = 0
	if ey <= ex {
		goto bG
	}
	g = ev
	h = f
	i = O
	j = ey
	goto b
bE:
	kZ = m.Env.PyObject_SetItem(m, f, ew, O)
	a = m.M
	ex = kZ
	goto bF
bG:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	eB = 28
	cA = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[21])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	P = Fn1882(m, aW+714624, k0, cA, k1, k2, k3)
	a = m.M
	if P == cA {
		au = eB
		av = f
		aw = cA
		goto g
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k6 = m.G23
	k7 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[33])))
	if k5 != k6 {
		goto bH
	}
	k8 = m.Env.PyDict_SetItem(m, f, eC, P)
	a = m.M
	eD = k8
bI:
	eE = 0
	if eE <= eD {
		goto bJ
	}
	g = eB
	h = f
	i = P
	j = eE
	goto b
bH:
	k9 = m.Env.PyObject_SetItem(m, f, eC, P)
	a = m.M
	eD = k9
	goto bI
bJ:
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	eH = 31
	cB = 0
	aX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[34])))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[21])))
	lc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	ld = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	Q = Fn1882(m, aX+714640, la, cB, lb, lc, ld)
	a = m.M
	if Q == cB {
		au = eH
		av = f
		aw = cB
		goto g
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lg = m.G23
	lh = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[36])))
	if lf != lg {
		goto bK
	}
	li = m.Env.PyDict_SetItem(m, f, eI, Q)
	a = m.M
	eJ = li
bL:
	eK = 0
	if eK <= eJ {
		goto bM
	}
	g = eH
	h = f
	i = Q
	j = eK
	goto b
bK:
	lj = m.Env.PyObject_SetItem(m, f, eI, Q)
	a = m.M
	eJ = lj
	goto bL
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eL {
		goto Q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eM
	if eM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	eN = 40
	cC = 0
	aY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	ll = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[21])))
	lm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	ln = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	R = Fn1882(m, aY+714656, lk, cC, ll, lm, ln)
	a = m.M
	if R == cC {
		au = eN
		av = f
		aw = cC
		goto g
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lq = m.G23
	lr = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[39])))
	if lp != lq {
		goto bN
	}
	ls = m.Env.PyDict_SetItem(m, f, eO, R)
	a = m.M
	eP = ls
bO:
	eQ = 0
	if eQ <= eP {
		goto bP
	}
	g = eN
	h = f
	i = R
	j = eQ
	goto b
bN:
	lt = m.Env.PyObject_SetItem(m, f, eO, R)
	a = m.M
	eP = lt
	goto bO
bP:
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	eT = 8
	eU = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[20])))
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[4])))
	aj = Fn1883(m, lu, lv, f)
	a = m.M
	if aj == 0 {
		eV = 0
		g = eT
		h = f
		i = eV
		j = eV
		goto b
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	eW = 0
	eX = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	ly = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[20])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aj)
	a = m.M
	if lz < eW {
		g = eT
		h = f
		i = aj
		j = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	e2 = 62
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[20])))
	aZ = Fn1884(m, lB)
	a = m.M
	if aZ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aJ = Fn1885(m, aZ, b+84, -2147483648)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	if aJ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	e5 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[40])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aJ)
	a = m.M
	if !(e5 <= lE) {
		g = 62
		h = aJ
		i = e5
		j = 0
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	a0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[41])))
	lG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	lH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	lI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	S = Fn1882(m, a0+714672, lF, 0, lG, lH, lI)
	a = m.M
	if S == 0 {
		d = u
		c = b
		e = 65
		goto a
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lK = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cD
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e9 + 1
bQ:
	fa = 0
	fb = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	lM = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[41])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, S)
	a = m.M
	if !(fa <= lN) {
		g = 65
		h = S
		i = fa
		j = 0
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[40])))
	T = Fn1884(m, lP)
	a = m.M
	if T == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	lQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[27])))
	lR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if ff == 0 {
		goto bR
	}
	lS = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, T, fe)
	a = m.M
	ak = lS
bS:
	if ak != 0 {
		goto bT
	}
	cE = 0
	bn = 69
	bo = T
	bp = cE
	bq = cE
	br = cE
	goto p
bR:
	lT = m.Env.PyObject_GetAttr(m, T, fe)
	a = m.M
	ak = lT
	goto bS
bT:
	fg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[41])))
	a1 = Fn1884(m, lV)
	a = m.M
	if a1 == 0 {
		bX = 69
		bY = ak
		bZ = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	bQ = Fn1885(m, ak, b+84, -2147483646)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	fk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fk {
		goto Z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl
	if fl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	if bQ == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fm {
		goto aa
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fn
	if fn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	fo = 0
	a2 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	al = Fn1882(m, a2+714688, lY, fo, lZ, l1, l2)
	a = m.M
	if al == 0 {
		d = u
		c = b
		e = 72
		goto a
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	fp = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[45])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, al)
	a = m.M
	if !(0 <= l6) {
		g = 72
		h = al
		i = fo
		j = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fq {
		goto ab
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fr
	if fr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	fs = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[47])))
	l = m.Env.PyUnicode_Split(m, l8, fs, int32(-1))
	a = m.M
	if l == 0 {
		d = u
		c = b
		e = 74
		goto a
	}
	l9 = m.G1
	ft = 74
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ma = m.G22
	if fu != ma {
		b0 = fu
		b1 = ft
		b2 = l
		b3 = l9 + 7338
		b4 = fs
		b5 = 0
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
	if a3 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mb < 1 {
		goto ac
	}
	fv = 0
	fw = fv
	cF = fv
bU:
	mc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(mc+cF)))
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fx + 1
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	md = m.G15
	if fy == md {
		goto ad
	}
	me = m.G1
	mf = m.G5
	if v == mf {
		goto ad
	}
	b0 = fy
	b1 = ft
	b2 = v
	b3 = me + 26609
	b4 = l
	b5 = 0
	goto l
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fY {
		goto ae
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fZ
	if fZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[0])))
	mw = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if f2 == 0 {
		goto bW
	}
	mx = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, cJ, f1, 0)
	a = m.M
	f3 = mx
bX:
	cK = 1
	if 0 <= f3 {
		goto bY
	}
	d = cK
	c = b
	e = 76
	goto a
ad:
	fz = 0
	fA = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	mh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[48])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, v)
	a = m.M
	if !(fz <= mi) {
		fB = 0
		z = 74
		t = v
		A = fz
		B = fB
		C = l
		D = fB
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[40])))
	U = Fn1884(m, mk)
	a = m.M
	if U == 0 {
		goto A
	}
	ml = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[27])))
	mm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if fF == 0 {
		goto bZ
	}
	mn = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, U, fE)
	a = m.M
	r = mn
b0:
	if r != 0 {
		goto b1
	}
	fG = 0
	F = fG
	G = 75
	H = U
	I = l
	J = fG
	goto f
bZ:
	mo = m.Env.PyObject_GetAttr(m, U, fE)
	a = m.M
	r = mo
	goto b0
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fH {
		goto ag
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[48])))
	aK = Fn1884(m, mq)
	a = m.M
	if aK == 0 {
		ax = r
		ay = 75
		az = l
		aA = 0
		goto i
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[45])))
	a4 = Fn1884(m, ms)
	a = m.M
	if a4 == 0 {
		F = r
		G = 75
		H = aK
		I = l
		J = 0
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mu = m.G32
	if mt == mu {
		goto b2
	}
	a5 = r
	fN = -2147483646
	cI = 0
	fO = cd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	bR = Fn1885(m, a5, fO, fN)
	a = m.M
	Fn1871(m, cI)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto ah
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fT {
		goto aj
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU
	if fU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aj:
	if bR == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	fX = fw + 1
	mv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fX < mv {
		fw = fX
		cF = cF + 4
		goto bU
	}
	goto ac
b2:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fK + 1
b5:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	a5 = cG
	fN = 3
	cI = cH
	fO = b + 80
	goto b3
bW:
	my = m.Env.PyObject_SetAttr(m, cJ, f1, int32(0))
	a = m.M
	f3 = my
	goto bX
bY:
	a6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[49])))
	mA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[21])))
	mB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	mC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[50])))
	am = Fn1882(m, a6+714704, mz, 0, mA, mB, mC)
	a = m.M
	if am == 0 {
		d = cK
		c = b
		e = 79
		goto a
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	f4 = 0
	f5 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[49])))
	mG = m.Env.PyDict_SetItem(m, mE, mF, am)
	a = m.M
	if !(f4 <= mG) {
		bX = 79
		bY = am
		bZ = f4
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto am
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[51])))
	k = m.Env.PyUnicode_Split(m, mI, int32(0), int32(-1))
	a = m.M
	if k == 0 {
		d = cK
		c = b
		e = 81
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mJ = m.G22
	if f8 != mJ {
		f9 = m.G1
		mK = *(*int32)(unsafe.Add(a, uint32(f8)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f9 + 7338
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK
		mL = m.G26
		mM = *(*int32)(unsafe.Add(a, uint32(mL)))
		mN = m.Env.PyErr_Format(m, mM, f9+26051, b+16)
		a = m.M
		bX = 81
		bY = k
		bZ = 0
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	if a7 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if mO < 1 {
		goto an
	}
	ga = 0
	cL = ga
	gb = ga
b6:
	mP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(mP+cL)))
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
b7:
	gd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mQ = m.G15
	if gd == mQ {
		goto ao
	}
	mR = m.G1
	mS = m.G5
	if w == mS {
		goto ao
	}
	b0 = gd
	b1 = 81
	b2 = k
	b3 = mR + 26609
	b4 = w
	b5 = 0
	goto l
an:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto ap
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[52])))
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[0])))
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gM == 0 {
		goto b8
	}
	nc = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, cR, gL, 0)
	a = m.M
	gN = nc
b9:
	o = 1
	if 0 <= gN {
		goto ca
	}
	d = o
	c = b
	e = 83
	goto a
ao:
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[52])))
	mV = m.Env.PyDict_SetItem(m, mT, mU, w)
	a = m.M
	if !(ge <= mV) {
		gg = 0
		z = 81
		t = k
		A = ge
		B = gg
		C = w
		D = gg
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto aq
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	aL = 82
	cM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[40])))
	V = Fn1884(m, mX)
	a = m.M
	if V == 0 {
		iz = aL
		iA = k
		iB = 0
		iC = cM
		goto E
	}
	mY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[27])))
	mZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gk == 0 {
		goto cb
	}
	m0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, V, gj)
	a = m.M
	q = m0
cc:
	if q != 0 {
		goto cd
	}
	cN = 0
	z = aL
	t = k
	A = cN
	B = cN
	C = cN
	D = V
	goto d
cb:
	m1 = m.Env.PyObject_GetAttr(m, V, gj)
	a = m.M
	q = m1
	goto cc
cd:
	gl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gl {
		goto ar
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gm
	if gm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[52])))
	aM = Fn1884(m, m3)
	a = m.M
	if aM == 0 {
		gn = 0
		z = aL
		t = k
		A = gn
		B = q
		C = gn
		D = cM
		goto d
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[53])))
	aN = m.Env.PyNumber_Add(m, m5, aM)
	a = m.M
	if aN == 0 {
		gp = 0
		z = aL
		t = k
		A = gp
		B = q
		C = gp
		D = aM
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto as
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gr
	if gr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[49])))
	a8 = Fn1884(m, m7)
	a = m.M
	if a8 == 0 {
		z = aL
		t = k
		A = aN
		B = q
		C = 0
		D = cM
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m9 = m.G32
	if m8 == m9 {
		goto ce
	}
	gw = -2147483646
	gx = cd
	a9 = q
	cQ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bS = Fn1885(m, a9, gx, gw)
	a = m.M
	Fn1871(m, cQ)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gy {
		goto at
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz
	if gz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
at:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	if bS != 0 {
		goto cg
	}
	gE = 0
	g = aL
	h = k
	i = gE
	j = gE
	goto b
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gs {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gs + 1
ch:
	gt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gt {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gt + 1
ci:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	gw = 3
	gx = b + 80
	a9 = cO
	cQ = cP
	goto cf
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	gH = gb + 1
	na = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gH < na {
		cL = cL + 4
		gb = gH
		goto b6
	}
	goto an
b8:
	nd = m.Env.PyObject_SetAttr(m, cR, gL, int32(0))
	a = m.M
	gN = nd
	goto b9
ca:
	ba = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[54])))
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	ng = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	nh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[55])))
	an = Fn1882(m, ba+714720, ne, 0, nf, ng, nh)
	a = m.M
	if an == 0 {
		d = o
		c = b
		e = 86
		goto a
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = 0
	gP = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[1])))
	nk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[54])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, an)
	a = m.M
	if !(gO <= nl) {
		g = 86
		h = an
		i = gO
		j = 0
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[40])))
	W = Fn1884(m, nn)
	a = m.M
	if W == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	no = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[27])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gT == 0 {
		goto cj
	}
	nq = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, W, gS)
	a = m.M
	ao = nq
ck:
	if ao != 0 {
		goto cl
	}
	iI = 94
	iJ = W
	goto C
cj:
	nr = m.Env.PyObject_GetAttr(m, W, gS)
	a = m.M
	ao = nr
	goto ck
cl:
	gU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gU {
		goto az
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gV
	if gV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[54])))
	bb = Fn1884(m, nt)
	a = m.M
	if bb == 0 {
		ae = b
		af = 95
		ag = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bT = Fn1885(m, ao, b+84, -2147483646)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aA
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto aB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	if bT == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	g2 = 0
	bc = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[57])))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21])))
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	nz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[58])))
	ap = Fn1882(m, bc+714736, nw, g2, nx, ny, nz)
	a = m.M
	if ap == 0 {
		d = o
		c = b
		e = 98
		goto a
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	g3 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[1])))
	nC = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[57])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, ap)
	a = m.M
	if !(0 <= nD) {
		g = 98
		h = ap
		i = g2
		j = 0
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	g6 = 0
	bd = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	nF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[21])))
	nG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	nH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[60])))
	aq = Fn1882(m, bd+714752, nE, g6, nF, nG, nH)
	a = m.M
	if aq == 0 {
		d = o
		c = b
		e = 115
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	g7 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	nK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[59])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, aq)
	a = m.M
	if !(0 <= nL) {
		g = 115
		h = aq
		i = g6
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g8 {
		goto aE
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g9
	if g9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	ha = 0
	be = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[61])))
	nN = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	nO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	nP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	ar = Fn1882(m, be+714768, nM, ha, nN, nO, nP)
	a = m.M
	if ar == 0 {
		d = o
		c = b
		e = 132
		goto a
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hb = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[1])))
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[61])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, ar)
	a = m.M
	if !(0 <= nT) {
		g = 132
		h = ar
		i = ha
		j = 0
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[63])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	nX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[64])))
	X = Fn1882(m, bf+714784, nU, 0, nV, nW, nX)
	a = m.M
	if X == 0 {
		d = o
		c = b
		e = 172
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cS
	he = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < he {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = he + 1
cm:
	hf = 0
	hg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[63])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, X)
	a = m.M
	if !(hf <= n2) {
		g = 172
		h = X
		i = hf
		j = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto aG
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[40])))
	Y = Fn1884(m, n4)
	a = m.M
	if Y == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	n5 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[33])))
	n6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hk == 0 {
		goto cn
	}
	n7 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, Y, hj)
	a = m.M
	as = n7
co:
	if as != 0 {
		goto cp
	}
	iI = 184
	iJ = Y
	goto C
cn:
	n8 = m.Env.PyObject_GetAttr(m, Y, hj)
	a = m.M
	as = n8
	goto co
cp:
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto aH
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hm
	if hm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[63])))
	bg = Fn1884(m, oa)
	a = m.M
	if bg == 0 {
		bX = 184
		bY = as
		bZ = 0
		goto m
	}
	ob = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bU = Fn1885(m, as, b+84, -2147483646)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		goto aI
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ho
	if ho != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	hp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hp {
		goto aJ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hq
	if hq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	if bU == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto aK
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aK:
	bh = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	od = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[21])))
	oe = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	Z = Fn1882(m, bh+714800, oc, 0, od, oe, of)
	a = m.M
	if Z == 0 {
		d = o
		c = b
		e = 187
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oh = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cT
	ht = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ht {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ht + 1
cq:
	hu = 0
	hv = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[1])))
	oj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[66])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, Z)
	a = m.M
	if !(hu <= ok) {
		g = 187
		h = Z
		i = hu
		j = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hw {
		goto aL
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hx
	if hx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[40])))
	aa = Fn1884(m, om)
	a = m.M
	if aa == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	on = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[33])))
	oo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hz == 0 {
		goto cr
	}
	op = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	x = op
cs:
	hA = 0
	if x != 0 {
		goto ct
	}
	iK = 217
	iL = aa
	iM = hA
	goto B
cr:
	oq = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	x = oq
	goto cs
ct:
	hB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hB {
		goto aM
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hC
	if hC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[15])))
	ab = Fn1884(m, os)
	a = m.M
	if ab == 0 {
		ae = b
		af = 217
		ag = x
		goto h
	}
	ot = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[56])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hE == 0 {
		goto cu
	}
	ov = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, ab, hD)
	a = m.M
	E = ov
cv:
	if E != 0 {
		goto cw
	}
	F = 0
	G = 217
	H = ab
	I = hA
	J = x
	goto f
cu:
	ow = m.Env.PyObject_GetAttr(m, ab, hD)
	a = m.M
	E = ow
	goto cv
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hF {
		goto aN
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hG
	if hG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	ox = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[69])))
	oy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hI == 0 {
		goto cx
	}
	oz = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, E, hH)
	a = m.M
	at = oz
cy:
	if at != 0 {
		goto cz
	}
	hJ = 0
	bn = 217
	bo = E
	bp = hJ
	bq = hJ
	br = x
	goto p
cx:
	oA = m.Env.PyObject_GetAttr(m, E, hH)
	a = m.M
	at = oA
	goto cy
cz:
	hK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[66])))
	bi = Fn1884(m, oC)
	a = m.M
	if bi == 0 {
		iE = 217
		iF = at
		iG = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bV = Fn1885(m, x, b+84, -2147483646)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto aP
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto aQ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto aR
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hR
	if hR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	if bV == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	bj = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	oE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	oG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
	ac = Fn1882(m, bj+714816, oD, 0, oE, oF, oG)
	a = m.M
	if ac == 0 {
		d = o
		c = b
		e = 220
		goto a
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oI = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	hU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU + 1
cA:
	hV = 0
	hW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	oK = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[70])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, ac)
	a = m.M
	if !(hV <= oL) {
		g = 220
		h = ac
		i = hV
		j = 0
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hX {
		goto aT
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hY
	if hY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	hZ = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oM
	pt = *(*int64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pt
	n = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if n == 0 {
		d = o
		c = b
		e = 240
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	cV = 16
cB:
	y = *(*int32)(unsafe.Add(a, uint32(n+cV)))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
cC:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oN = m.G10
	if h1 == oN {
		goto aU
	}
	oO = m.G1
	oP = m.G5
	if y == oP {
		goto aU
	}
	b0 = h1
	b1 = 240
	b2 = y
	b3 = oO + 59354
	b4 = 0
	b5 = n
	goto l
cD:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aV
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[75])))
	cZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[0])))
	o5 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+76))
	if iu == 0 {
		goto cE
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, cZ, it, 0)
	a = m.M
	iv = o6
cF:
	if 0 <= iv {
		goto cG
	}
	d = 1
	c = b
	e = 242
	goto a
aU:
	h2 = 0
	h3 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	oR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[75])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, y)
	a = m.M
	if !(h2 <= oS) {
		iz = 240
		iA = y
		iB = h2
		iC = n
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h4 {
		goto aW
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h5
	if h5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[40])))
	ad = Fn1884(m, oU)
	a = m.M
	if ad == 0 {
		ae = b
		af = 241
		ag = n
		goto h
	}
	oV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[33])))
	oW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h7 == 0 {
		goto cH
	}
	oX = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, h6)
	a = m.M
	s = oX
cI:
	if s != 0 {
		goto cJ
	}
	iE = 241
	iF = ad
	iG = n
	goto D
cH:
	oY = m.Env.PyObject_GetAttr(m, ad, h6)
	a = m.M
	s = oY
	goto cI
cJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aX
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[75])))
	aO = Fn1884(m, o0)
	a = m.M
	if aO == 0 {
		bw = 0
		bx = b
		by = 241
		bz = s
		bA = n
		goto o
	}
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[70])))
	bl = Fn1884(m, o2)
	a = m.M
	if bl == 0 {
		F = 0
		G = 241
		H = aO
		I = s
		J = n
		goto f
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o4 = m.G32
	if o3 == o4 {
		goto cK
	}
	ie = -2147483646
	cY = 0
	ig = cd
	bm = s
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	bW = Fn1885(m, bm, ig, ie)
	a = m.M
	Fn1871(m, cY)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	ij = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ij {
		goto aZ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ik
	if ik != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		goto a0
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = im
	if im != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if bW != 0 {
		goto cM
	}
	ae = b
	af = 241
	ag = n
	goto h
cK:
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ia {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ia + 1
cN:
	ib = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ib {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ib + 1
cO:
	ic = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	ie = 3
	cY = cX
	ig = b + 80
	bm = cW
	goto cL
cM:
	in = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < in {
		goto a2
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = io
	if io != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a2:
	ip = cV + 4
	if ip != 28 {
		cV = ip
		goto cB
	}
	goto cD
cE:
	o7 = m.Env.PyObject_SetAttr(m, cZ, it, int32(0))
	a = m.M
	iv = o7
	goto cF
cG:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto c
	}
	iw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[76])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, aP)
	a = m.M
	if !(0 <= pa) {
		ae = b
		af = 1
		ag = aP
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ix {
		K = b
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iy
	if iy != 0 {
		K = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	K = b
	goto e
a7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		K = c
		goto e
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+39490)
	a = m.M
	K = c
	goto e
a9:
	ja = 0
	goto ba
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lq, b, eo, lr, bJ, ep, cV, eq, cW, er, ls, lt, cX, es, cY, et int32
	var bK, lu, lv, lw, lx, ly, eu, cZ, c0, ev, lz, ew, ex, c1, aR, aS int32
	var lA, lB, lC, lD, ey, lE, aH, i, c2, ez, lF, lG, bL, aT, c3, aU int32
	var lH, c4, eA, lI, lJ, c5, eB, lK, lL, eC, eD, eE, bM, lM, eF, eG int32
	var bN, bO, c6, j, bP, bk, t, p, f, v, u, q, c, r, g, w int32
	var o, E, l, aI, e, z, y, s, lN, lO, eH, lP, c7, eI, c8, eJ int32
	var c9, eK, da, eL, eM, lQ, lR, lS, eN, eO, eP, eQ, lT, lU, lV, lW int32
	var eR, eS, lX, eT, lY, eU, lZ, l4, as, l5, eV, l6, eW, l7, l8, ae int32
	var eX, eY, eZ, l9, e0, ma, e1, mb, mc, Y, e2, e3, md, me, db, Z int32
	var e4, dc, e5, e6, e7, mf, mg, e8, e9, fa, mh, dd, bQ, fb, I, mi int32
	var fc, mj, mk, de, fd, ml, mm, mn, mo, df, fe, bR, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, aV, aW, fp, fq, d, C, fr, fs, ft, fu int32
	var fv, fw, mp, mq, aX, dg, fx, fy, fz, mr, ms, mt, mu, mv, mw, mx int32
	var my, fA, fB, mz, aY, h, fC, fD, fE, bS, aJ, mA, fF, fG, fH, fI int32
	var fJ, fK, mB, mC, mD, fL, mE, fM, fN, mF, fO, fP, fQ, mG, fR, mH int32
	var fS, mI, mJ, at, aZ, bl, mK, fT, mL, fU, mM, mN, J, fV, fW, mO int32
	var fX, mP, fY, mQ, mR, aa, fZ, mS, mT, ab, f0, dh, f1, f2, f3, mU int32
	var mV, f4, f5, f6, mW, bT, di, f7, af, mX, f8, mY, mZ, f9, m0, m1 int32
	var m2, m3, ga, gb, bU, gc, gd, ge, gf, gg, gh, m4, a0, gi, gj, bV int32
	var gk, gl, gm, gn, n, k, gp, gq, m5, m6, ag, gr, gs, gt, au, m7 int32
	var m8, m9, na, gu, gv, gw, gx, gy, nb, gz, gA, nc, nd, ne, gB, nf int32
	var gC, gD, gE, ng, nh, A, gF, gG, gH, gI, ni, gJ, gK, nj, nk, nl int32
	var gL, nm, gM, dj, nn, no, gN, gO, np, nq, gP, gQ, nr, dk, ns, bm int32
	var gR, gS, nt, nu, nv, gT, av, nw, gU, nx, gV, ny, nz, aw, gW, gX int32
	var gY, nA, nB, dl, dm, gZ, g0, g1, g2, bn, a1, g3, g4, nC, nD, aK int32
	var g5, g6, g7, g8, bW, g9, ha, nE, hb, nF, hc, nG, nH, F, hd, he int32
	var nI, hf, nJ, hg, nK, nL, a2, nM, nN, bX, hh, hi, hj, hk, hl, hm int32
	var hn, ho, nO, nP, hp, nQ, nR, hq, dn, nS, hr, bo, nT, bp, hs, ht int32
	var hu, hv, bq, hw, nU, hx, hy, nV, nW, nX, nY, nZ, bY, bZ, hz, hA int32
	var hB, b0, b1, hC, hD, hE, hF, do, dp, dq, dr, ds, dt, du, b2, hG int32
	var B, n0, n1, hH, n2, dv, n3, br, hI, hJ, n4, n5, n6, hK, ax, n7 int32
	var hL, n8, hM, n9, oa, ay, hN, hO, hP, ob, oc, dw, dx, hQ, hR, hS int32
	var hT, a3, bs, hU, hV, x, hW, hX, hY, hZ, a4, h0, h1, od, oe, of int32
	var og, h2, h3, h4, oh, dy, h5, oi, h6, az, h7, oj, ok, ol, om, on int32
	var b3, h8, h9, oo, b4, dz, ia, ib, ic, id, ie, bt, ig, ih, dA, dB int32
	var dC, op, oq, ii, ij, or, os, bu, ik, ot, ou, ah, il, im, ov, in int32
	var ow, io, ox, oy, ac, ip, iq, oz, oA, ir, b5, is, dD, it, iu, iv int32
	var iw, ix, oB, iy, oC, iz, iA, iB, oD, iC, oE, oF, dE, iD, oG, dF int32
	var oH, bv, iE, iF, oI, oJ, oK, iG, aA, oL, iH, oM, iI, oN, oO, aB int32
	var iJ, iK, iL, oP, oQ, dG, dH, iM, iN, iO, iP, bw, a5, iQ, iR, aL int32
	var iS, iT, iU, iV, b6, iW, iX, oR, iY, oS, iZ, oT, oU, G, i0, i1 int32
	var oV, i2, oW, i3, oX, oY, a6, oZ, o0, b7, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, b8, b9, je, jf, jg, o1, o2, a7, jh, ji, dI, jj int32
	var jk, jl, jm, dJ, o3, jn, bx, jo, by, jp, jq, o4, ca, jr, js, jt int32
	var ju, aF, o5, jv, o6, jw, o7, o8, ad, jx, o9, pa, cb, jy, dK, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, pb, pc, pd, pe, pf, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, cc, jQ, jR, jS, jT, jU, jV, bz, bA, bB, bC int32
	var jW, jX, pg, dL, ph, bD, jY, jZ, pi, pj, pk, j0, aC, pl, j1, pm int32
	var j2, pn, po, aD, j3, j4, j5, pp, pq, dM, dN, j6, j7, j8, j9, a8 int32
	var bE, ka, kb, aM, kc, kd, ke, kf, cd, kg, kh, pr, ki, ps, kj, pt int32
	var pu, H, kk, kl, pv, km, pw, kn, px, py, a9, pz, pA, ce, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, cf, kx, pB, dO, dP, dQ, dR, pC, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, kM, aE, ba, bb, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, kN int32
	var K, L, N, O, P, Q, D, R, S, T, U, V, W, X, kO, kP int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, kQ, kR, cG, cH int32
	var cI, aN, cJ, aO, cK, cL, cM, cN, cO, aP, cP, aQ, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, ee, ef, eg, eh, ei, ej, ek, el, em, en, k0, bc int32
	var bd, aG, be, bf, bg, bh, bi, bj, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, cQ, lf, lg, cR, lh, li, bF, cS, pD, pE int32
	var pF, cT, lj, lk, cU, ll, lm, ln, bG, bH int32
	var pG, pH, pI, lo, lp int64
	var pJ, pK, pL, bI float64
	_, _, _, _ = lw, nZ, pf, pF
	lq = m.G0
	b = lq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	eo = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	if l3 == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto k
	}
	if bJ == 0 {
		goto ag
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto ah
	case 2:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 17653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 26280
	lu = m.G26
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+98397, b+32)
	a = m.M
l:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU == 0 {
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto w
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
w:
	ln = m.G1
	Fn2141(m, ln+17625, 472, ln+2327)
	a = m.M
	bG = b
	bH = 0
m:
	m.G0 = bG + 112
	return bH
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == 0 {
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto l
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 17653
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 26280
	pD = m.G26
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+98397, b+64)
	a = m.M
	goto k
bR:
	bF = aR + 2
	goto h
bS:
	bF = aR + 3
	goto h
n:
	lE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[79])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[79])))
	bL = lG
bT:
	aT = 0
	c3 = m.Env.PyList_New(m, aT)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	aU = 0
	ee = aU
	ef = aU
	eg = b
	eh = bL
	ei = aT
	ej = 475
	ek = aU
	el = aU
	em = aU
	en = aU
ai:
	k0 = m.G1
	Fn2141(m, k0+17625, ej, k0+2327)
	a = m.M
	bc = ee
	bd = ef
	aG = eg
	be = eh
	bf = ei
	bg = ek
	bh = el
	bi = em
	bj = en
aj:
	if be == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bj == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if bc == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto B
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if bh == 0 {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lb {
		goto C
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lc
	if lc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
C:
	if bg == 0 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ld {
		goto D
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = le
	if le != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if cQ == 0 {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lf {
		goto E
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lg
	if lg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if cR == 0 {
		bG = aG
		bH = bf
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lh {
		bG = aG
		bH = bf
		goto m
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = li
	if li != 0 {
		bG = aG
		bH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bG = aG
	bH = bf
	goto m
ak:
	eu = (2 - l2) & 3
	if eu == 0 {
		c1 = l2
		goto bV
	}
	cZ = l2
	c0 = b + 88 + l2<<2
	ev = eu
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lz == 0 {
		bF = cZ
		goto h
	}
	ew = cZ + 1
	ex = ev + -1
	if ex != 0 {
		cZ = ew
		c0 = c0 + 4
		ev = ex
		goto bW
	}
	c1 = ew
bV:
	if uint32(l2+1) < 3 {
		goto n
	}
	aR = c1
	aS = b + 88 + c1<<2
bX:
	lA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lA == 0 {
		bF = aR
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if lB != 0 {
		goto bY
	}
	bF = aR + 1
	goto h
bO:
	lx = m.G1
	ly = Fn2227(m, l3, ep, b+96, b+88, l2, bJ, lx+17653)
	a = m.M
	if ly < 0 {
		goto k
	}
	goto ak
ag:
	if l2 != 2 {
		goto bQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < es {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = es + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = er + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ls = m.G1
	lt = Fn2227(m, l3, ep, b+96, b+88, l2, bJ, ls+17653)
	a = m.M
	if lt < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ak
bP:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eq + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	goto ah
bY:
	lC = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lC == 0 {
		goto bR
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if lD == 0 {
		goto bS
	}
	ey = aR + 4
	if ey != 2 {
		aR = ey
		aS = aS + 16
		goto bX
	}
	goto n
bU:
	lH = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[80])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[80])))
	c5 = lJ
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lK = m.G22
	if eB == lK {
		goto b4
	}
	lL = m.G16
	if eB != lL {
		goto b5
	}
b4:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		bO = eC
		c6 = eC
		j = aH
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD + 1
	eE = 0
	bO = eE
	c6 = eE
	j = aH
al:
	bP = b + 100
	bk = 0
	p = bk
	v = bL
	q = bk
	r = c5
	w = c3
	E = bk
	aI = bk
	z = bk
	s = c6
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
a:
	if bO != 0 {
		goto b6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lO = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lN != lO {
		goto b7
	}
	if eH <= y {
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(lP+y<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eI < 1073741824 {
		c9 = c7
		eK = eI
		goto am
	}
	da = c7
an:
	d = da
	C = y + 1
b8:
	if t == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b9:
	if u == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto G
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = m.G11
	mq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[81])))
	if fw != mp {
		goto ca
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dg&1 == 0 {
		goto cb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		h = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx + 1
	h = aX
ao:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fE = 478
	bS = 0
	aJ = Fn2244(m, d, bS, bS)
	a = m.M
	if aJ == bS {
		ba = bS
		bb = fE
		goto e
	}
	mA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[82])))
	if aJ != fF {
		goto cc
	}
	fI = 0
cd:
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	mB = m.G5
	mC = m.G34
	mD = m.G33
	fL = base.B2i32(f == mD) | (base.B2i32(f == mC) | base.B2i32(f == mB))
	if fI != 0 {
		goto ce
	}
	if fL == 0 {
		goto cf
	}
	mE = m.G33
	jW = base.B2i32(f == mE)
cg:
	if jW != 0 {
		goto ch
	}
	jX = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[83])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[84])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bD == 0 {
		goto ci
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jY {
		aC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY + 1
	aC = bD
ar:
	pl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[85])))
	pm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if j2 == 0 {
		goto cj
	}
	pn = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aC, j1)
	a = m.M
	aD = pn
ck:
	j3 = 483
	if aD != 0 {
		goto cl
	}
	ky = 0
	kz = j3
	kA = aC
cm:
	kB = ky
	kC = f
	kD = kz
	kE = g
	kF = kA
cn:
	kG = kB
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
co:
	kL = 0
	K = d
	L = kL
	N = c
	O = kG
	P = kH
	Q = kL
	D = h
	R = kI
	S = o
	T = e
	U = kJ
	V = j
	W = l
	X = kK
b:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto as
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	d1 = K
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
	d8 = T
	d9 = U
	ea = X
	eb = V
	ec = W
	ed = L
cp:
	if eb == 0 {
		cG = d1
		cH = d2
		cI = b
		aN = d3
		cJ = d4
		aO = d5
		cK = aT
		cL = d6
		cM = d7
		cN = d8
		cO = d9
		aP = ea
		cP = ec
		aQ = ed
		goto H
	}
	cr = d1
	cs = d2
	ct = b
	cu = d3
	cv = d4
	cw = d5
	cx = aT
	cy = d6
	cz = d7
	cA = d8
	cB = d9
	cC = ea
	cD = eb
	cE = ec
	cF = ed
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kQ {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kR
	if kR != 0 {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cG = cr
	cH = cs
	cI = ct
	aN = cu
	cJ = cv
	aO = cw
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	aP = cC
	cP = cE
	aQ = cF
H:
	if aN == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto I
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kU {
		goto J
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kV
	if kV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kW {
		goto K
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kX
	if kX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aO == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	ee = cG
	ef = cH
	eg = cI
	eh = cJ
	ei = cK
	ej = cL
	ek = cM
	el = cP
	em = cN
	en = cO
	goto ai
p:
	kN = 0
	K = cg
	L = ch
	N = ci
	O = cj
	P = ck
	Q = kN
	D = cl
	R = cm
	S = o
	T = cn
	U = co
	V = cp
	W = cq
	X = kN
	goto b
c:
	cg = ai
	ch = 0
	ci = aj
	cj = ak
	ck = al
	cl = am
	cm = an
	cn = ao
	co = ap
	cp = aq
	cq = ar
	goto p
e:
	ai = d
	aj = c
	ak = ba
	al = f
	am = h
	an = bb
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
at:
	kM = 476
	aE = 0
	if dV == aE {
		d1 = dS
		d2 = dT
		d3 = aE
		d4 = dU
		d5 = aE
		d6 = kM
		d7 = dX
		d8 = dY
		d9 = dW
		ea = aE
		eb = dZ
		ec = d0
		ed = aE
		goto cp
	}
	K = dS
	L = aE
	N = dT
	O = aE
	P = dU
	Q = aE
	D = dV
	R = kM
	S = dX
	T = dY
	U = dW
	V = dZ
	W = d0
	X = aE
	goto b
b5:
	bM = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if bM != 0 {
		goto cr
	}
	eG = 0
cs:
	bN = 0
	dS = bN
	dT = bN
	dU = bL
	dV = c5
	dW = c3
	dX = 0
	dY = bN
	dZ = eG
	d0 = bN
	goto at
cr:
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lM)+112))
	if eF != 0 {
		bO = eF
		c6 = -1
		j = bM
		goto al
	}
	eG = bM
	goto cs
au:
	ba = 0
	bb = 483
	goto e
av:
	ai = d
	aj = c
	ak = cd
	al = f
	am = h
	an = kk
	ao = aM
	ap = g
	aq = j
	ar = l
	goto c
ct:
	ba = 0
	bb = 486
	goto e
o:
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	lT = m.G33
	if f == lT {
		goto ay
	}
	lU = m.G34
	if f == lU {
		goto ay
	}
	lV = m.G5
	if f != lV {
		goto cu
	}
ay:
	lW = m.G33
	eS = base.B2i32(f == lW)
cv:
	if eS == 0 {
		goto q
	}
	lX = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[86])))
	lY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if eU == 0 {
		goto cw
	}
	lZ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, i, eT)
	a = m.M
	as = lZ
cx:
	if as != 0 {
		goto cy
	}
	fq = 529
cz:
	ee = t
	ef = u
	eg = b
	eh = f
	ei = aT
	ej = fq
	ek = o
	el = l
	em = e
	en = g
	goto ai
b6:
	eL = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eL != 0 {
		d = eL
		C = y
		goto b8
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto o
	}
	lQ = m.G37
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = Fn2164(m, eM, lR)
	a = m.M
	if lS != 0 {
		goto cA
	}
	dS = t
	dT = u
	dU = f
	dV = c
	dW = g
	dX = o
	dY = e
	dZ = j
	d0 = l
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c9))) = eK + 1
	da = c9
	goto an
b7:
	if eH <= y {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j+16+y<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eJ {
		da = c8
		goto an
	}
	c9 = c8
	eK = eJ
	goto am
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cu:
	eR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eR {
		eS = eR
		goto cv
	}
	fq = 528
	goto cz
f:
	fp = 0
	cr = t
	cs = u
	ct = b
	cu = fp
	cv = f
	cw = aV
	cx = aT
	cy = 529
	cz = o
	cA = e
	cB = g
	cC = aW
	cD = ae
	cE = l
	cF = fp
	goto cq
q:
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		fo = fl
		goto cB
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	fo = fn
cB:
	bc = t
	bd = u
	aG = b
	be = f
	bf = fo
	bg = o
	bh = l
	bi = e
	bj = g
	goto aj
cw:
	l4 = m.Env.PyObject_GetAttr(m, i, eT)
	a = m.M
	as = l4
	goto cx
cy:
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[87])))
	l6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if eW == 0 {
		goto cC
	}
	l7 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, as, eV)
	a = m.M
	ae = l7
cD:
	if ae != 0 {
		goto cE
	}
	eX = 0
	ai = t
	aj = u
	ak = eX
	al = f
	am = as
	an = 529
	ao = e
	ap = g
	aq = eX
	ar = l
	goto c
cC:
	l8 = m.Env.PyObject_GetAttr(m, as, eV)
	a = m.M
	ae = l8
	goto cD
cE:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	l9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[88])))
	ma = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e1 == 0 {
		goto cF
	}
	mb = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = mb
cG:
	if Y != 0 {
		goto cH
	}
	e2 = 0
	aV = e2
	aW = e2
	goto f
cF:
	mc = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = mc
	goto cG
cH:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	db = 0
	Z = m.Env.PyObject_VectorcallMethod(m, me, b+96, int32(-2147483646), db)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto M
	}
	dc = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		e6 = dc
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5
cJ:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if Z == 0 {
		aV = db
		aW = 0
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G16
	if mf != mg {
		goto cK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e8 <= 1073741823 {
		goto cL
	}
	I = Z
N:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	if fc == 0 {
		goto cM
	}
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+12836)
	a = m.M
	if mk != 0 {
		aV = db
		aW = I
		goto f
	}
	de = 0
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, de)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		bR = fd
		goto aA
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		aV = de
		aW = I
		goto f
	}
	mm = m.G1
	mn = m.G28
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+47128)
	a = m.M
	aV = de
	aW = I
	goto f
aB:
	if 1073741823 < dd {
		I = bQ
		goto N
	}
	fb = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		I = bQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = bQ
	goto N
cK:
	fa = m.Env.PySequence_Tuple(m, Z)
	a = m.M
	if fa != 0 {
		goto cN
	}
	ai = t
	aj = u
	ak = 0
	al = f
	am = Z
	an = 529
	ao = e
	ap = g
	aq = ae
	ar = l
	goto c
cL:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	dd = e9
	bQ = Z
	goto aB
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = mh
	bQ = fa
	goto aB
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto q
cM:
	df = 0
	fe = m.Env.PyObject_Call(m, ae, I, df)
	a = m.M
	if fe == df {
		aV = df
		aW = I
		goto f
	}
	bR = fe
	goto aA
i:
	if aY != 0 {
		h = aY
		goto ao
	}
	ai = d
	aj = c
	ak = 0
	al = f
	am = c
	an = 476
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
cO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy != 0 {
		goto cP
	}
	fB = fA
cQ:
	mz = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	aY = mz
	goto i
ca:
	mw = m.G12
	if fw != mw {
		goto cR
	}
	pJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mx = m.Env.PyFloat_FromDouble(m, base.F64_add(pJ, float64(1)))
	a = m.M
	aY = mx
	goto i
cb:
	fy = dg & 2
	fz = int32(uint32(dg) >> 3)
	if fz == 1 {
		goto cO
	}
	if fz != 2 {
		goto cS
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lo = pH<<30 | pI
	if fy != 0 {
		goto cT
	}
	lp = lo
cU:
	mr = m.Env.PyLong_FromLongLong(m, lp+1)
	a = m.M
	aY = mr
	goto i
cS:
	ms = m.G11
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	aY = mv
	goto i
cT:
	lp = 0 - lo
	goto cU
cR:
	my = m.Env.PyNumber_Add(m, c, aX)
	a = m.M
	aY = my
	goto i
cP:
	fB = 0 - fA
	goto cQ
cc:
	fG = 0
	fH = m.Env.PyUnicode_Contains(m, fF, aJ)
	a = m.M
	if !(fG <= fH) {
		cg = d
		ch = fG
		ci = c
		cj = aJ
		ck = f
		cl = h
		cm = fE
		cn = e
		co = g
		cp = j
		cq = l
		goto p
	}
	fI = base.B2i32(fH != 1)
	goto cd
aE:
	pC = m.Env.PyList_Append(m, g, d)
	a = m.M
	if pC != -1 {
		p = d
		q = c
		r = h
		s = C
		t = p
		u = q
		c = r
		y = s
		goto a
	}
	goto ct
O:
	p = d
	v = dO
	q = c
	r = h
	w = dP
	E = dQ
	z = dR
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	e = z
	y = s
	goto a
ce:
	if fL == 0 {
		goto cV
	}
	mF = m.G33
	fQ = base.B2i32(f == mF)
cW:
	if fQ != 0 {
		goto cX
	}
	n = g
	k = f
P:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp + 1
cY:
	gq = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ag = m.Env.PyObject_VectorcallMethod(m, m6, b+96, int32(-2147483646), int32(0))
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gt = 492
	au = 0
	if ag == au {
		cc = gt
		goto r
	}
	m7 = m.G33
	if ag == m7 {
		goto aG
	}
	m8 = m.G34
	if ag == m8 {
		goto aG
	}
	m9 = m.G5
	if ag != m9 {
		goto cZ
	}
aG:
	na = m.G33
	gw = base.B2i32(ag == na)
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	if gw == 0 {
		goto c1
	}
	nb = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[80])))
	if c == gz {
		goto aI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G11
	if gA != nc {
		goto c2
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = nd & 1
aJ:
	if du != 0 {
		goto aI
	}
	b2 = 500
	hG = m.Env.PyObject_Size(m, aH)
	a = m.M
	if hG == -1 {
		cc = b2
		goto r
	}
	B = m.Env.PyLong_FromSsize_t(m, hG+-1)
	a = m.M
	if B == 0 {
		cc = b2
		goto r
	}
	n0 = m.G5
	if B != n0 {
		goto c3
	}
	n1 = m.G5
	if c != n1 {
		goto aK
	}
	ah = 1
d:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	if ah == 0 {
		goto c4
	}
	ov = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[92])))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if io == 0 {
		goto c5
	}
	ox = m.T0[io].(func(*base.Module, int32, int32) int32)(m, i, in)
	a = m.M
	ac = ox
c6:
	ip = 504
	if ac == 0 {
		cc = ip
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ir = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, oA, b+96, int32(-2147483646), ir)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < is {
		goto Q
	}
	dD = is + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		iu = dD
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto Q
	}
	iu = it
c8:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if b5 == 0 {
		b8 = ir
		b9 = ip
		goto s
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	oB = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < iy {
		goto c9
	}
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(oC))) = iy + 1
c9:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	oD = m.G5
	if 1073741823 < iB {
		dE = oD
		goto aO
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	oE = m.G5
	if iC != 0 {
		dE = oE
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	oF = m.G5
	dE = oF
aO:
	bc = d
	bd = c
	aG = b
	be = k
	bf = dE
	bg = o
	bh = l
	bi = e
	bj = n
	goto aj
cf:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		jW = fN
		goto cg
	}
	ba = fM
	bb = 479
	goto e
cV:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cW
	}
	ba = fO
	bb = 488
	goto e
j:
	kG = 0
	kH = bz
	kI = bA
	kJ = bB
	kK = bC
	goto co
aP:
	jV = 0
	K = d
	L = jQ
	N = c
	O = jV
	P = jR
	Q = jV
	D = h
	R = jS
	S = o
	T = e
	U = jT
	V = j
	W = l
	X = jU
	goto b
aQ:
	jQ = J
	jR = f
	jS = aZ
	jT = g
	jU = bl
	goto aP
R:
	K = d
	L = J
	N = c
	O = 0
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
cX:
	mG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[86])))
	mH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if fS == 0 {
		goto da
	}
	mI = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	at = mI
db:
	aZ = 489
	bl = 0
	if at != 0 {
		goto dc
	}
	bz = f
	bA = aZ
	bB = g
	bC = bl
	goto j
da:
	mJ = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	at = mJ
	goto db
dc:
	mK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[87])))
	mL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fU == 0 {
		goto dd
	}
	mM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, at, fT)
	a = m.M
	J = mM
de:
	if J == 0 {
		ky = at
		kz = aZ
		kA = bl
		goto cm
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[88])))
	mP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fY == 0 {
		goto df
	}
	mQ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, i, fX)
	a = m.M
	aa = mQ
dg:
	if aa == 0 {
		goto aQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fZ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = m.Env.PyObject_VectorcallMethod(m, mT, b+96, int32(-2147483646), int32(0))
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f0 {
		goto S
	}
	dh = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		f2 = dh
		goto di
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1
di:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if ab == 0 {
		goto aQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mV = m.G16
	if mU != mV {
		goto dj
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f4 <= 1073741823 {
		goto dk
	}
	af = ab
T:
	mX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if f8 == 0 {
		goto dl
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+12836)
	a = m.M
	if mZ != 0 {
		goto R
	}
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, J, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f9 != 0 {
		bU = f9
		goto aS
	}
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 != 0 {
		goto R
	}
	m1 = m.G1
	m2 = m.G28
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m.Env.PyErr_SetString(m, m3, m1+47128)
	a = m.M
	goto R
dd:
	mN = m.Env.PyObject_GetAttr(m, at, fT)
	a = m.M
	J = mN
	goto de
df:
	mR = m.Env.PyObject_GetAttr(m, i, fX)
	a = m.M
	aa = mR
	goto dg
aT:
	if 1073741823 < di {
		af = bT
		goto T
	}
	f7 = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f7
	if f7 != 0 {
		af = bT
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	af = bT
	goto T
dj:
	f6 = m.Env.PySequence_Tuple(m, ab)
	a = m.M
	if f6 != 0 {
		goto dm
	}
	K = d
	L = J
	N = c
	O = ab
	P = f
	Q = 0
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
dk:
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	bT = ab
	di = f5
	goto aT
dm:
	mW = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = f6
	di = mW
	goto aT
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aW:
	m4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[79])))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gi + 1
dn:
	gj = 0
	bV = m.Env.PyList_New(m, gj)
	a = m.M
	if bV != 0 {
		goto do
	}
	cg = d
	ch = gj
	ci = c
	cj = a0
	ck = f
	cl = h
	cm = 490
	cn = e
	co = g
	cp = j
	cq = l
	goto p
dl:
	ga = 0
	gb = m.Env.PyObject_Call(m, J, af, ga)
	a = m.M
	if gb != 0 {
		bU = gb
		goto aS
	}
	K = d
	L = J
	N = c
	O = ga
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = 0
	goto b
do:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		n = bV
		k = a0
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		n = bV
		k = a0
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = bV
	k = a0
	goto P
r:
	bz = k
	bA = cc
	bB = n
	bC = au
	goto j
aY:
	jP = 0
	K = d
	L = jP
	N = c
	O = jL
	P = k
	Q = jM
	D = h
	R = jN
	S = o
	T = e
	U = n
	V = j
	W = jO
	X = jP
	goto b
aZ:
	jL = jI
	jM = jJ
	jN = jK
	jO = l
	goto aY
cZ:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if gv < gu {
		jI = gu
		jJ = ag
		jK = gt
		goto aZ
	}
	gw = gv
	goto c0
a0:
	bz = k
	bA = 495
	bB = n
	bC = au
	goto j
t:
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a1:
	ai = aF
	aj = c
	ak = a4
	al = k
	am = h
	an = 498
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a2:
	pb = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pb
	pc = m.G1
	pd = m.G26
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+62991, b+16)
	a = m.M
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a3:
	p = jE
	v = k
	q = c
	r = h
	w = n
	E = jF
	aI = jG
	z = jH
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
	goto a
a4:
	if je != 0 {
		goto dp
	}
	aF = d
U:
	o5 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[86])))
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jw == 0 {
		goto dq
	}
	o7 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, i, jv)
	a = m.M
	ad = o7
dr:
	if ad == 0 {
		goto a1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jx {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	cb = m.Env.PyObject_VectorcallMethod(m, pa, b+96, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto V
	}
	dK = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		jA = dK
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jz {
		goto V
	}
	jA = jz
dt:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if cb == 0 {
		goto a1
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	jE = aF
	jF = o
	jG = x
	jH = e
	goto a3
s:
	ai = d
	aj = c
	ak = b8
	al = k
	am = h
	an = b9
	ao = e
	ap = n
	aq = j
	ar = l
	goto c
a5:
	bz = k
	bA = 508
	bB = n
	bC = au
	goto j
a6:
	ai = d
	aj = c
	ak = b6
	al = k
	am = h
	an = i0
	ao = aL
	ap = n
	aq = j
	ar = l
	goto c
a7:
	jE = d
	jF = jc
	jG = l
	jH = jd
	goto a3
g:
	ah = 0
	goto d
du:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ah = base.B2i32(ot-ou == 0)
	goto d
u:
	ik = 0
	if bu < ik {
		jI = ik
		jJ = B
		jK = b2
		goto aZ
	}
	ah = bu
	goto d
aK:
	or = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	os = Fn2252(m, or)
	a = m.M
	bu = os
	goto u
c3:
	if c == B {
		ah = 1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G12
	if h4 != oh {
		goto dv
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(dy) {
		goto dw
	}
	h5 = 1
	oi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_eq(bI, base.F64_convert_i32_s(oi*(h5-dy&3))) != 0 {
		ah = h5
		goto d
	}
	goto g
aI:
	hH = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[83])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[95])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dv, n3)
	a = m.M
	if br == 0 {
		goto dx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hI {
		ax = br
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hI + 1
	ax = br
a8:
	n7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[96])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hM == 0 {
		goto dy
	}
	n9 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ax, hL)
	a = m.M
	ay = n9
dz:
	hN = 495
	if ay != 0 {
		goto dA
	}
	jQ = ax
	jR = k
	jS = hN
	jT = n
	jU = au
	goto aP
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dB:
	gE = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	A = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if A != 0 {
		goto dC
	}
	bz = k
	bA = 514
	bB = n
	bC = au
	goto j
c2:
	ne = m.G12
	if gA == ne {
		pK = *(*float64)(unsafe.Add(a, uint32(c)+8))
		du = base.F64_eq(pK, float64(0))
		goto aJ
	}
	gB = 0
	nf = m.Env.PyObject_RichCompare(m, c, gz, int32(2))
	a = m.M
	gC = Fn2252(m, nf)
	a = m.M
	if gB <= gC {
		du = gC
		goto aJ
	}
	b8 = gB
	b9 = 493
	goto s
dC:
	if o == 0 {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gH {
		goto W
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	if gI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ni = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[80])))
	if A == gJ {
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nj = m.G11
	if gK != nj {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dj = nk & 1
bb:
	if dj != 0 {
		goto ba
	}
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[99])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[80])))
	gP = Fn2271(m, A, nq)
	a = m.M
	if gN <= gP {
		goto dE
	}
	b0 = gN
	b1 = gO
X:
	hC = b0
	hD = b1
	hE = e
dF:
	hF = 0
	do = hF
	dp = hC
	dq = k
	dr = hD
	ds = hE
	dt = hF
bd:
	K = d
	L = do
	N = c
	O = dp
	P = dq
	Q = 0
	D = h
	R = dr
	S = A
	T = ds
	U = n
	V = j
	W = l
	X = dt
	goto b
be:
	do = 0
	dp = hz
	dq = hA
	dr = hB
	ds = e
	dt = au
	goto bd
v:
	hz = 0
	hA = bY
	hB = bZ
	goto be
bf:
	bY = k
	bZ = 520
	goto v
bg:
	hC = bW
	hD = hd
	hE = aK
	goto dF
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if dn == 0 {
		goto bh
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if nS == 0 {
		goto bh
	}
	hr = m.G5
	bo = m.Env.PySlice_New(m, hr, A, hr)
	a = m.M
	if bo == 0 {
		goto bi
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bp = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	if bp == 0 {
		goto bi
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hu {
		goto bk
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	if hv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	bq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bq != 0 {
		goto dG
	}
	bY = bp
	bZ = 526
	goto v
dE:
	if gP != 0 {
		goto bc
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[100])))
	hp = 0
	nQ = m.G42
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	Fn2175(m, nR, nP, hp)
	a = m.M
	b0 = hp
	b1 = gO
	goto X
ba:
	gQ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[83])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[84])))
	ns = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dk, ns)
	a = m.M
	if bm == 0 {
		goto dH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gR {
		av = bm
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gR + 1
	av = bm
bl:
	nw = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[101])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gV == 0 {
		goto dI
	}
	ny = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, av, gU)
	a = m.M
	aw = ny
dJ:
	gW = 520
	if aw != 0 {
		goto dK
	}
	hz = av
	hA = k
	hB = gW
	goto be
dD:
	nl = m.G12
	if gK == nl {
		pL = *(*float64)(unsafe.Add(a, uint32(A)+8))
		dj = base.F64_eq(pL, float64(0))
		goto bb
	}
	gL = 0
	nm = m.Env.PyObject_RichCompare(m, A, gJ, int32(2))
	a = m.M
	gM = Fn2252(m, nm)
	a = m.M
	if gL <= gM {
		dj = gM
		goto bb
	}
	b0 = gL
	b1 = 519
	goto X
dH:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dL
	}
	nt = m.G8
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gS, nu)
	a = m.M
	if nv == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gT = Fn2144(m, dk)
	a = m.M
	if gT == 0 {
		goto bf
	}
	av = gT
	goto bl
dI:
	nz = m.Env.PyObject_GetAttr(m, av, gU)
	a = m.M
	aw = nz
	goto dJ
dK:
	gX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nB = m.G32
	if nA == nB {
		goto dM
	}
	bn = aw
	a1 = 0
	g3 = -2147483647
	g4 = bP
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	aK = Fn2133(m, bn, g4, g3)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto bn
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	bW = 0
	if aK == bW {
		b0 = bW
		b1 = gW
		goto X
	}
	if e == 0 {
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	nE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[88])))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if hc == 0 {
		goto dO
	}
	nG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, i, hb)
	a = m.M
	F = nG
dP:
	hd = 521
	if F == 0 {
		goto bg
	}
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = he + 1
dQ:
	nI = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[86])))
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if hg == 0 {
		goto dR
	}
	nK = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, i, hf)
	a = m.M
	a2 = nK
dS:
	if a2 != 0 {
		goto dT
	}
	do = F
	dp = bW
	dq = k
	dr = hd
	ds = aK
	dt = F
	goto bd
dM:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gZ {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gZ + 1
dU:
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g0 + 1
dV:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		goto bo
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	bn = dl
	a1 = dm
	g3 = 2
	g4 = b + 96
	goto dN
dO:
	nH = m.Env.PyObject_GetAttr(m, i, hb)
	a = m.M
	F = nH
	goto dP
dR:
	nL = m.Env.PyObject_GetAttr(m, i, hf)
	a = m.M
	a2 = nL
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	bX = m.Env.PyObject_VectorcallMethod(m, nN, b+96, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto bp
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hj {
		goto bq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hk
	if hk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		goto br
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	if bX == 0 {
		goto bg
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hn {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ho
	if ho != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	jc = A
	jd = aK
	goto a7
bi:
	bY = k
	bZ = 525
	goto v
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	nW = m.G1
	nX = m.G26
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_Format(m, nY, nW+62991, b)
	a = m.M
	bY = k
	bZ = 525
	goto v
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dW:
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = d
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dO = bp
	dP = bq
	dQ = A
	dR = e
	goto O
dx:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto dX
	}
	n4 = m.G8
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hJ, n5)
	a = m.M
	if n6 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hK = Fn2144(m, dv)
	a = m.M
	if hK == 0 {
		goto a0
	}
	ax = hK
	goto a8
dy:
	oa = m.Env.PyObject_GetAttr(m, ax, hL)
	a = m.M
	ay = oa
	goto dz
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	ob = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oc = m.G32
	if ob == oc {
		goto dY
	}
	a3 = 0
	bs = ay
	hU = -2147483647
	hV = bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	x = Fn2133(m, bs, hV, hU)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hW {
		goto aa
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hX
	if hX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hY {
		goto bt
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ
	if hZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bt:
	a4 = 0
	if x == a4 {
		b8 = a4
		b9 = hN
		goto s
	}
	if l == 0 {
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h0 {
		goto ab
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h1
	if h1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	od = m.G33
	if x == od {
		goto bu
	}
	oe = m.G34
	if x == oe {
		goto bu
	}
	of = m.G5
	if x != of {
		goto d0
	}
bu:
	og = m.G33
	je = base.B2i32(x == og)
	goto a4
dY:
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ + 1
d1:
	hR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hR + 1
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hS {
		goto bv
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	if hT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	a3 = dx
	bs = dw
	hU = 2
	hV = b + 96
	goto dZ
d0:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if h2 <= h3 {
		je = h3
		goto a4
	}
	cg = d
	ch = h2
	ci = c
	cj = 0
	ck = k
	cl = h
	cm = 496
	cn = e
	co = n
	cp = j
	cq = x
	goto p
dv:
	oo = m.G11
	if h4 != oo {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b4 != dz {
		goto d3
	}
	bt = int32(uint32(b4) >> 3)
d4:
	if bt == 0 {
		ah = 1
		goto d
	}
	if bt == 1 {
		goto du
	}
	ig = bt << 2
	ih = 8
	dA = c + ig + ih
	dB = bt
	dC = B + ig + ih
d5:
	op = *(*int32)(unsafe.Add(a, uint32(dA)))
	oq = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = op - oq
	if uint32(dB) < 2 {
		goto d6
	}
	ij = -4
	if ii == 0 {
		dA = dA + ij
		dB = dB + -1
		dC = dC + ij
		goto d5
	}
d6:
	ah = base.B2i32(ii == 0)
	goto d
dw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bI)<<1) {
		goto g
	}
	h6 = dy & 3
	if base.F64_ge(bI, float64(0)) == 0 {
		goto d7
	}
	if 1 < uint32(h6) {
		goto g
	}
	if base.F64_lt(bI, float64(1.073741824e+09)) != 0 {
		goto g
	}
d8:
	az = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	if az != 0 {
		goto d9
	}
	h7 = 0
	K = d
	L = h7
	N = c
	O = h7
	P = k
	Q = B
	D = h
	R = b2
	S = o
	T = e
	U = n
	V = j
	W = l
	X = au
	goto b
d7:
	if h6 == 0 {
		goto g
	}
	if base.F64_gt(bI, float64(-1.073741824e+09)) != 0 {
		goto g
	}
	goto d8
d9:
	oj = m.G33
	if az == oj {
		goto bw
	}
	ok = m.G34
	if az == ok {
		goto bw
	}
	ol = m.G5
	if az != ol {
		goto ea
	}
bw:
	om = m.G33
	b3 = base.B2i32(az == om)
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		bu = b3
		goto u
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		bu = b3
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bu = b3
	goto u
ea:
	on = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	b3 = on
	goto eb
d3:
	ia = 3
	ib = b4 & ia
	if ib != dz&ia {
		ah = 0
		goto d
	}
	ic = 0
	id = 3
	ie = int32(uint32(b4) >> (uint(id) % 32))
	if base.B2i32(ie-int32(uint32(dz)>>(uint(id)%32)) != ic)&base.B2i32(ib != 1) != 0 {
		ah = ic
		goto d
	}
	bt = ie
	goto d4
c4:
	iD = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[83])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[84])))
	oH = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oG, dF, oH)
	a = m.M
	if bv == 0 {
		goto ec
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iE {
		aA = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE + 1
	aA = bv
bx:
	oL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[104])))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iI == 0 {
		goto ed
	}
	oN = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aA, iH)
	a = m.M
	aB = oN
ee:
	iJ = 508
	if aB != 0 {
		goto ef
	}
	kB = aA
	kC = k
	kD = iJ
	kE = n
	kF = au
	goto cn
c5:
	oy = m.Env.PyObject_GetAttr(m, i, in)
	a = m.M
	ac = oy
	goto c6
ec:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto eg
	}
	oI = m.G8
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, iF, oJ)
	a = m.M
	if oK == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iG = Fn2144(m, dF)
	a = m.M
	if iG == 0 {
		goto a5
	}
	aA = iG
	goto bx
ed:
	oO = m.Env.PyObject_GetAttr(m, aA, iH)
	a = m.M
	aB = oO
	goto ee
ef:
	iK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iK {
		goto by
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iL
	if iL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	oP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oQ = m.G32
	if oP == oQ {
		goto eh
	}
	bw = aB
	a5 = 0
	iQ = -2147483647
	iR = bP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	aL = Fn2133(m, bw, iR, iQ)
	a = m.M
	if a5 == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iS {
		goto ac
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iT
	if iT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ac:
	iU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iU {
		goto bz
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iV
	if iV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bz:
	b6 = 0
	if aL == b6 {
		b8 = b6
		b9 = iJ
		goto s
	}
	if e == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	oR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[88])))
	oS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iZ == 0 {
		goto ej
	}
	oT = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, i, iY)
	a = m.M
	G = oT
ek:
	i0 = 509
	if G == 0 {
		goto a6
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i1 + 1
el:
	oV = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[86])))
	oW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i3 == 0 {
		goto em
	}
	oX = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i, i2)
	a = m.M
	a6 = oX
en:
	if a6 != 0 {
		goto eo
	}
	K = d
	L = G
	N = c
	O = b6
	P = k
	Q = 0
	D = h
	R = i0
	S = o
	T = aL
	U = n
	V = j
	W = l
	X = G
	goto b
eh:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iN + 1
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	bw = dG
	a5 = dH
	iQ = 2
	iR = b + 96
	goto ei
ej:
	oU = m.Env.PyObject_GetAttr(m, i, iY)
	a = m.M
	G = oU
	goto ek
em:
	oY = m.Env.PyObject_GetAttr(m, i, i2)
	a = m.M
	a6 = oY
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	b7 = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483645), int32(0))
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		goto bB
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i6 {
		goto bC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i7
	if i7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bC:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	if b7 == 0 {
		goto a6
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	jc = o
	jd = aL
	goto a7
dp:
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
er:
	jg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a7 = m.Env.PyObject_VectorcallMethod(m, o2, b+96, int32(-2147483646), int32(0))
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jh {
		goto bE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ji
	if ji != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bE:
	dI = 497
	if a7 == 0 {
		goto t
	}
	jj = m.Env.PyObject_Size(m, a7)
	a = m.M
	if jj == -1 {
		jL = a4
		jM = a7
		jN = dI
		jO = x
		goto aY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jk {
		goto bF
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jl
	if jl != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jm)+56))
	if dJ == 0 {
		goto a2
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if o3 == 0 {
		goto a2
	}
	jn = 0
	bx = m.Env.PyLong_FromSsize_t(m, jn-jj)
	a = m.M
	if bx == jn {
		goto t
	}
	jo = m.G5
	by = m.Env.PySlice_New(m, jo, bx, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jp {
		goto bG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jq
	if jq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	if by == 0 {
		goto t
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ca = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jr {
		goto bH
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = js
	if js != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	if ca == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		aF = ca
		goto U
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		aF = ca
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = ca
	goto U
dq:
	o8 = m.Env.PyObject_GetAttr(m, i, jv)
	a = m.M
	ad = o8
	goto dr
ch:
	kw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kw <= cf {
		goto aE
	}
	if cf <= kw>>1 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kx {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kx + 1
es:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+cf<<2))) = d
	dO = f
	dP = g
	dQ = o
	dR = e
	goto O
ci:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto et
	}
	pi = m.G8
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, jZ, pj)
	a = m.M
	if pk == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	j0 = Fn2144(m, dL)
	a = m.M
	if j0 == 0 {
		goto au
	}
	aC = j0
	goto ar
cj:
	po = m.Env.PyObject_GetAttr(m, aC, j1)
	a = m.M
	aD = po
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j4 {
		goto bI
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j5
	if j5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bI:
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G32
	if pp == pq {
		goto eu
	}
	a8 = 0
	bE = aD
	ka = -2147483647
	kb = bP
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	aM = Fn2133(m, bE, kb, ka)
	a = m.M
	if a8 == 0 {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kc {
		goto ae
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kd
	if kd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ae:
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ke {
		goto bJ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kf
	if kf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bJ:
	cd = 0
	if aM == cd {
		ba = cd
		bb = j3
		goto e
	}
	if e == 0 {
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto af
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kh
	if kh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	pr = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[88])))
	ps = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if kj == 0 {
		goto ew
	}
	pt = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, i, ki)
	a = m.M
	H = pt
ex:
	kk = 484
	if H == 0 {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kl {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kl + 1
ey:
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[86])))
	pw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto ez
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, i, km)
	a = m.M
	a9 = px
eA:
	if a9 != 0 {
		goto eB
	}
	K = d
	L = H
	N = c
	O = cd
	P = f
	Q = H
	D = h
	R = kk
	S = o
	T = aM
	U = g
	V = j
	W = l
	X = 0
	goto b
eu:
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < j6 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = j6 + 1
eC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = j7 + 1
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	a8 = dN
	bE = dM
	ka = 2
	kb = b + 96
	goto ev
ew:
	pu = m.Env.PyObject_GetAttr(m, i, ki)
	a = m.M
	H = pu
	goto ex
ez:
	py = m.Env.PyObject_GetAttr(m, i, km)
	a = m.M
	a9 = py
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	ce = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483645), int32(0))
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ko {
		goto bL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kp
	if kp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bM
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bM:
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ks {
		goto bN
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kt
	if kt != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bN:
	if ce == 0 {
		goto av
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ku {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kv
	if kv != 0 {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	dO = f
	dP = g
	dQ = o
	dR = aM
	goto O
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m1
	qm = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 41801
	ne = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bW
	}
	fG = aE + 7019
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
	fI = aE + 26280
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fI
	nf = m.G26
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, aE+98397, b)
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
	Fn7935(m, fL+41791, 783, fL+1860)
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
	Fn7935(m, mx+41791, J, mx+1860)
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
	dX = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[108])))
	fT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fT {
		aF = dX
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fT + 1
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[108])))
	aF = nl
b3:
	nm = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[109])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[110])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[111])))
	if fD < 1 {
		goto ar
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if nc != 12 {
		goto ar
	}
	fE = m.G1
	fF = fD + -1
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[111]))) = fF
	bh = *(*int32)(unsafe.Add(a, uint32(fE+944148+fF<<2)+2760))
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
	m3 = Fn8095(m, l3, l1+l2<<2, b+112, dT, b+104, l2, dQ, m2+41801, dT)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM + 41801
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM + 99017
	m7 = m.G26
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, cM+98397, b+80)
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
	fG = aE + 7679
	goto bX
bY:
	fH = 1
	goto bZ
b0:
	fI = aE + 99017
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
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	u = Fn7923(m, nr, b+116, -2147483647)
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
	ns = m.G22
	if f0 == ns {
		goto ci
	}
	nt = m.G16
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
	nx = m.G22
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
	nF = m.G11
	nG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[113])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[114])))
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
	om = m.G33
	if l == om {
		goto aC
	}
	on = m.G34
	if l == on {
		goto aC
	}
	oo = m.G5
	if l != oo {
		goto cw
	}
aC:
	op = m.G33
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
	gA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[109])))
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
	nX = m.G11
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
	d7 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[108])))
	ge = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ge {
		gf = d7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ge + 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[108])))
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
	nz = m.G37
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = Fn7959(m, gb, nA)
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
	nM = m.G12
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
	nI = m.G11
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
	n8 = m.G43
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	if n8 != gP {
		v = gP
		goto b
	}
	n9 = m.G43
	gQ = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < gQ {
		goto n
	}
	oa = m.G43
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = gR
	if gR != 0 {
		goto n
	}
	ob = m.G43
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
	oh = m.G26
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, og+98797, b+64)
	a = m.M
	bx = i
	by = bk
	bz = aJ
	goto l
cD:
	n4 = m.G12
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
	n2 = m.G11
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
	g5 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[109])))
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
	ox = m.G22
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
	oY = m.G22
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
	oU = m.G26
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, oT+62991, b+48)
	a = m.M
	eZ = 809
	e0 = 0
	goto N
aM:
	oN = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oN
	oO = m.G1
	oP = m.G26
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+62991, b+32)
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
	hi = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[109])))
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
	oH = m.G22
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
	oK = m.G22
	if hv == oK {
		goto c5
	}
	oL = m.G16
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
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[115])))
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
	o0 = m.G37
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = Fn7959(m, hF, o1)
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
	pc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[116])))
	et = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[117])))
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
	pi = m.G32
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
	ak = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[118])))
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
	pe = m.G8
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_GivenExceptionMatches(m, h7, pf)
	a = m.M
	if pg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	h8 = Fn7933(m, et)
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
	po = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[116])))
	ez = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[117])))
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
	pu = m.G32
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
	ao = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[118])))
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
	pq = m.G8
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, iH, pr)
	a = m.M
	if ps == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iI = Fn7933(m, ez)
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
	pA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[116])))
	eF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[117])))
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
	pG = m.G32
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
	as = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[118])))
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
	pK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[116])))
	eK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[119])))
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
	pC = m.G8
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_GivenExceptionMatches(m, jg, pD)
	a = m.M
	if pE == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	jh = Fn7933(m, eF)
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
	pM = m.G8
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, jH, pN)
	a = m.M
	if pO == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	jI = Fn7933(m, eK)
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
	pV = m.G32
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
	ko = Fn7923(m, bs, kn, km)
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
	kR = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[109])))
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
	de = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[120])))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[121])))
	if kU < 1 {
		goto bN
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if p0 != 20 {
		goto bN
	}
	kV = m.G1
	kW = kU + -1
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[121]))) = kW
	aV = *(*int32)(unsafe.Add(a, uint32(kV+944148+kW<<2)+2796))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[122])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[123])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[124])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[126])))
	V = Fn8168(m, p4, p3+4295, p5, ab, p6, p7, p8)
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
	qc = m.G39
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	m.Env.PyErr_SetString(m, qd, qb+51096)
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
	qg = m.G33
	if B == qg {
		goto bR
	}
	qh = m.G34
	if B == qh {
		goto bR
	}
	qi = m.G5
	if B != qi {
		goto et
	}
bR:
	qj = m.G33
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
	qf = Fn7953(m, V, qe, b+112)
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
	Fn7935(m, k8+32705, df, k8+1860)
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
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, ln, b, c, lo, lp, d6, lq, lr, ls, d7, d8, lt, cQ, aG, lu int32
	var d9, cR, ea, cS, eb, lv, f, g, h, lw, bK, lx, ec, ed, ly, bL int32
	var cT, aH, lz, lA, ee, lB, lC, ef, eg, lD, eh, ei, ej, ek, el, lE int32
	var em, lF, lG, lH, en, eo, ep, cU, eq, er, es, et, eu, ev, lI, ew int32
	var lJ, lK, lL, ex, ey, ez, bM, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, bN int32
	var eY, lM, eZ, lN, lO, e0, e1, lP, cV, lQ, bl, e2, e3, lR, lS, lT int32
	var e4, T, lU, e5, lV, e6, lW, lX, aI, bO, e7, e8, lY, e9, lZ, l3 int32
	var cW, l4, l5, fa, l6, fb, l7, l8, l9, ma, bP, fc, fd, fe, mb, mc int32
	var at, ff, cX, md, fg, me, fh, mf, mg, bQ, fi, fj, cY, cZ, fk, fl int32
	var fm, mh, c0, mi, bm, fn, fo, mj, mk, ml, fp, c1, c2, fq, mm, fr int32
	var aJ, mn, fs, mo, ft, mp, mq, U, bn, c3, fu, fv, fw, mr, c4, ms int32
	var bo, fx, fy, mt, mu, mv, fz, c5, bp, mw, mx, bR, c6, fA, fB, fC int32
	var fD, aK, fE, bq, fF, my, mz, mA, aL, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, c7, ad, fQ, c8, fR, fS, fT, fU, fV, mB, mC, mD, fW int32
	var mE, c9, mF, br, fX, fY, mG, mH, mI, da, aM, mJ, fZ, mK, f0, mL int32
	var mM, bS, f1, f2, db, f3, f4, f5, f6, mN, dc, mO, bs, f7, f8, mP int32
	var mQ, mR, dd, aN, mS, f9, mT, ga, mU, mV, ae, gb, gc, gd, mW, mX int32
	var a3, bt, ge, gf, de, gg, gh, aO, bT, bU, bV, mY, mZ, bW, gi, gj int32
	var gk, gl, au, m0, gm, gn, aP, m1, gp, gq, df, bX, gr, m2, gs, gt int32
	var aQ, gu, gv, gw, bY, m3, aR, gx, m4, bZ, b0, gy, gz, gA, gB, bu int32
	var a4, gC, gD, gE, aS, gF, gG, gH, gI, gJ, gK, gL, m5, dg, aT, m6 int32
	var gM, dh, gN, di, gO, m7, gP, b1, gQ, m8, m9, gR, gS, dj, na, gT int32
	var nb, nc, gU, gV, nd, ne, gW, gX, dk, A, V, W, X, dl, dm, a5 int32
	var dn, do, dp, b2, av, y, aw, B, a6, Y, nf, ng, gY, nh, dq, gZ int32
	var dr, g0, g1, ds, dt, du, g2, bv, b3, g3, g4, ni, dv, aU, nj, g5 int32
	var dw, g6, nk, nl, nm, g7, dx, g8, nn, bw, bx, by, bz, no, np, nq int32
	var nr, g9, ha, a7, hb, hc, ns, nt, Z, hd, he, hf, nu, nv, nw, nx int32
	var hg, hh, hi, hj, hk, hl, hm, b4, ny, hn, nz, af, nA, ho, dy, nB int32
	var hp, nC, nD, a8, nE, nF, a9, bA, hq, hr, dz, hs, ht, b5, aV, b6 int32
	var ax, dA, hu, hv, hw, hx, hy, hz, nG, bB, bC, hA, hB, nH, nI, nJ int32
	var hC, b7, hD, hE, dB, nK, nL, hF, dC, nM, hG, nN, nO, dD, nP, nQ int32
	var nR, b8, hH, hI, hJ, hK, hL, hM, hN, hO, aW, ay, nS, hP, nT, nU int32
	var nV, nW, nX, dE, hQ, hR, dF, nY, hS, dG, hT, nZ, n0, dH, hU, hV int32
	var b9, hW, hX, hY, ca, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var cb, ia, ib, ic, cc, id, ie, az, ig, cd, ih, ii, ij, ik, il, im int32
	var ag, ah, aa, ai, aj, ak, al, am, an, ce, in, io, F, Q, e, G int32
	var H, I, J, K, bD, cf, ip, iq, cg, ir, is, it, ba, bb, bc, bd int32
	var be, n1, iu, n2, n3, n4, iv, n5, n6, n7, n8, R, iw, ix, iy, iz int32
	var n9, oa, ob, oc, od, dI, iA, iB, oe, dJ, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, ch, of, iL, ci, iM, iN, iO, iP, iQ, iR, S, aA, i int32
	var aX, C, D, E, aY, og, iS, oh, iT, oi, oj, ok, iU, ol, om, on int32
	var oo, bf, iV, iW, iX, iY, iZ, op, oq, i0, i1, or, dK, os, bE, i2 int32
	var i3, ot, ou, ov, dL, aZ, ow, i4, ox, i5, oy, oz, ao, i6, i7, i8 int32
	var i9, oA, oB, cj, dM, ja, jb, jc, jd, je, jf, bF, jg, oC, oD, ck int32
	var jh, ji, jj, jk, jl, cl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, cm, oE, cn, jy, jz, jA, jB, jC, jD, t, d, u, v, w int32
	var x, aB, co, cp, jE, jF, jG, cq, jH, jI, jJ, cr, jK, jL, jM, ap int32
	var dN, oF, jN, jO, jP, dO, jQ, bG, jR, dP, jS, aq, ar, dQ, oG, oH int32
	var jT, oI, dR, oJ, bH, jU, jV, oK, oL, oM, dS, a0, oN, jW, oO, jX int32
	var oP, oQ, ab, jY, jZ, j0, oR, oS, cs, dT, j1, j2, j3, j4, bg, bI int32
	var j5, j6, oT, bJ, j7, j8, j9, ka, kb, kc, kd, ke, ct, kf, kg, kh int32
	var ki, kj, kk, bh, cu, cv, oU, oV, cw, kl, km, kn, ko, kp, kq, cx int32
	var kr, cy, ks, kt, ku, kv, kw, kx, cz, ky, kz, kA, cA, kB, kC, kD int32
	var cB, kE, kF, kG, k, l, j, n, o, p, q, r, cC, kH, kI, kJ int32
	var kK, kL, dU, dV, cD, dW, dX, dY, dZ, L, z, s, aC, bi, N, O int32
	var cE, kM, kN, kO, cF, kP, kQ, kR, d0, oW, a1, aD, oX, kS, oY, oZ int32
	var o0, o1, o2, d1, kT, d2, kU, o3, kV, d3, kW, o4, o5, d4, kX, kY int32
	var cG, kZ, k0, o6, k1, o7, k2, cH, k3, k4, k5, k6, o8, k7, o9, k8 int32
	var pa, pb, k9, cI, la, lb, lc, ld, le, lf, a2, bj, ac, bk, cJ, lg int32
	var lh, cK, li, lj, cL, lk, ll, d5, pc, lm, as, aE, aF, cM, cN int32
	var cO, cP int64
	_ = oV
	P = 0
	ln = m.G0
	b = ln - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lo {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	default:
		cM = b
		cN = P
	}
s:
	m.G0 = cM + 48
	return cN
c:
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = -1
	Fn8289(m, as)
	a = m.M
	cM = aE
	cN = aF
	goto s
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if cJ == 0 {
		goto t
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lg {
		goto t
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lh
	if lh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
t:
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if cK == 0 {
		goto u
	}
	li = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < li {
		goto u
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lj
	if lj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cL == 0 {
		goto v
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lk {
		goto v
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ll
	if ll != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
v:
	d5 = 0
	pc = *(*int32)(unsafe.Add(a, uint32(bj)+88))
	if pc == d5 {
		as = a2
		aE = ac
		aF = d5
		goto c
	}
	lm = m.G1
	Fn8445(m)
	a = m.M
	Fn8278(m, lm+36838, bk, lm+3209)
	a = m.M
	as = a2
	aE = ac
	aF = d5
	goto c
i:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if cE == 0 {
		goto w
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kM {
		goto w
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kN
	if kN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = kO
	cF = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if cF == kO {
		goto x
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kP {
		goto x
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kQ
	if kQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = kR
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+88))
	oW = m.G74
	if d0 == kR {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(oW)))
	if a1 != aD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	cG = d0
bL:
	kZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kZ {
		goto y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k0
	if k0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	o6 = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < k1 {
		goto bM
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = k1 + 1
bM:
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = bi
	if cH == 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k3 {
		goto z
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k4
	if k4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k5 {
		goto A
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k6
	if k6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	o8 = m.G5
	if O == 0 {
		as = L
		aE = s
		aF = o8
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(O)))
	o9 = m.G5
	if 1073741823 < k7 {
		as = L
		aE = s
		aF = o9
		goto c
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k8
	pa = m.G5
	if k8 != 0 {
		as = L
		aE = s
		aF = pa
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	pb = m.G5
	as = L
	aE = s
	aF = pb
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(cD)+44)) = 0
	L = dU
	z = dV
	s = cD
	aC = dW
	bi = dX
	N = dY
	O = dZ
	goto i
aG:
	dU = l0
	dV = l1
	cD = b
	dW = 174
	dX = f
	dY = g
	dZ = h
	goto B
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if cC == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = kJ
	if n == kJ {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kK {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kL
	if kL != 0 {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = k
	z = l
	s = j
	aC = o
	bi = p
	N = q
	O = r
	goto i
b:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cp == co {
		goto D
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		goto D
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jF
	if jF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
D:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jG
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cq == jG {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jJ
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cr == jJ {
		goto F
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jK {
		goto F
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jL
	if jL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	jM = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(jM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(jM))) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dN
	if ap == dN {
		goto bN
	}
	oF = m.G5
	if ap != oF {
		goto bO
	}
bN:
	jN = 0
	if ap == jN {
		goto G
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto G
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	jS = 0
	aq = jS
	ar = jS
	dQ = jN
bP:
	Fn8451(m, aB, d+32, d+24, d+28)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	oH = m.G5
	if oG == oH {
		goto bQ
	}
	jT = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[127])))
	dR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[128])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dR, oJ)
	a = m.M
	if bH == 0 {
		goto bR
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jU + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	a0 = bH
bT:
	oN = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[129])))
	oO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if jX == 0 {
		goto bU
	}
	oP = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, a0, jW)
	a = m.M
	ab = oP
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	if ab == 0 {
		goto m
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jY {
		goto aH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jZ
	if jZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j0
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oS = m.G32
	if oR == oS {
		goto bW
	}
	bg = j0
	bI = ab
	j5 = -2147483647
	j6 = d + 4
bX:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	oT = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oT
	bJ = Fn8271(m, bI, j6, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bJ
	if bg == 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j7 {
		goto H
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j8
	if j8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	j9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j9 {
		goto aI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ka
	if ka != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = kb
	if bJ == kb {
		goto m
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kc {
		goto aJ
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kd
	if kd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
bQ:
	ke = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = dQ
	if ct == 0 {
		goto I
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kf {
		goto I
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kg
	if kg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	if ar == 0 {
		goto J
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kh {
		goto J
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki
	if ki != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kj {
		goto K
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk
	if kk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cv == 0 {
		goto aK
	}
	oU = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if oU == bh {
		goto aK
	}
	oV = m.Env.PyException_SetTraceback(m, cv, bh)
	a = m.M
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = cv
	if cw == 0 {
		goto L
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kl {
		goto L
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = km
	if km != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kn {
		goto M
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ko
	if ko != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kp {
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kq
	if kq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cx
	k = t
	l = aB
	j = d
	n = cx
	o = 182
	p = v
	q = w
	r = x
	goto a
n:
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(jx)))
	oE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jx))) = oE
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cm == 0 {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
O:
	if H == 0 {
		goto P
	}
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jA {
		goto P
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	if jB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if cn == 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jC {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jD
	if jD != 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	t = F
	d = e
	u = G
	v = I
	w = J
	x = K
	goto b
j:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aY == 0 {
		goto bY
	}
	og = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[130])))
	oh = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(oh)+64))
	if iT != 0 {
		goto bZ
	}
	oi = m.Env.PyObject_Call(m, aY, iS, int32(0))
	a = m.M
	bf = oi
aL:
	iV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iV {
		goto aM
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iW
	if iW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = iX
	if bf == iX {
		t = S
		d = i
		u = aX
		v = C
		w = D
		x = E
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iY {
		goto aN
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iZ
	if iZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
bY:
	op = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	oq = m.G5
	if op == oq {
		goto aO
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i0
	i1 = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[127])))
	dK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[128])))
	os = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, or, dK, os)
	a = m.M
	if bE == i0 {
		goto b0
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bE
	aZ = bE
b2:
	ow = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[129])))
	ox = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if i5 == 0 {
		goto b3
	}
	oy = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, aZ, i4)
	a = m.M
	ao = oy
b4:
	i6 = 194
	if ao != 0 {
		goto b5
	}
	k = S
	l = aA
	j = i
	n = 0
	o = i6
	p = C
	q = D
	r = E
	goto a
k:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cf == 0 {
		goto Q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ip {
		goto Q
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iq
	if iq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cg == 0 {
		goto R
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ir {
		goto R
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = is
	if is != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
R:
	it = m.G1
	Fn8278(m, it+36833, bD, it+3209)
	a = m.M
	Fn8451(m, Q, e+44, e+40, e+36)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	bd = m.Env.PyTuple_FromArray(m, e, int32(3))
	a = m.M
	if bd == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(n1)+64))
	if iu != 0 {
		goto b6
	}
	n2 = m.Env.PyObject_Call(m, be, bd, int32(0))
	a = m.M
	R = n2
aP:
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aR:
	if R == 0 {
		goto n
	}
	n9 = m.G33
	if R == n9 {
		goto aS
	}
	oa = m.G34
	if R == oa {
		goto aS
	}
	ob = m.G5
	if R != ob {
		goto b7
	}
aS:
	oc = m.G33
	dI = base.B2i32(R == oc)
b8:
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		goto aT
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if dI < 0 {
		goto n
	}
	if dI != 0 {
		goto b9
	}
	oe = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8303(m, oe, ba, bb, bc)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dJ
	goto n
g:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if ce == 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	in = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < in {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = io
	if io != 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	F = ag
	Q = ah
	e = aa
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	bD = an
	goto k
S:
	b2 = dk
	av = dl
	y = dm
	aw = dn
	B = do
	a6 = dp
T:
	switch b2 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	}
	if y == 0 {
		goto U
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto U
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if av == 0 {
		goto V
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hL {
		goto V
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hM
	if hM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	if B == 0 {
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hN {
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hO
	if hO != 0 {
		goto h
	}
cc:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	b2 = 0
	goto T
e:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5
	f6 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[127])))
	dc = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[128])))
	mO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mN, dc, mO)
	a = m.M
	if bs == f5 {
		goto cd
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = f7 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	aN = bs
cf:
	mS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[131])))
	mT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ga == 0 {
		goto cg
	}
	mU = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aN, f9)
	a = m.M
	ae = mU
ch:
	if ae == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gb {
		goto aU
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gc
	if gc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aU:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gd
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G32
	if mW == mX {
		goto ci
	}
	aO = ae
	bT = gd
	bU = d8
	bV = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	mY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mY
	mZ = Fn8271(m, aO, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bW == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gi {
		goto X
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gj
	if gj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[132])))
	aP = m.Env.X_PyType_Lookup(m, gm, gn)
	a = m.M
	if aP == 0 {
		goto cj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(m1)+136))
	if gp != 0 {
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	bX = aP
cm:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
	m2 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[133])))
	aQ = m.Env.X_PyType_Lookup(m, gs, gt)
	a = m.M
	if aQ == gr {
		goto cn
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+136))
	if gv != 0 {
		goto co
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	aR = aQ
	gx = gu
cq:
	m4 = m.G32
	if gx == m4 {
		goto cr
	}
	bu = aR
	a4 = 0
	gC = -2147483648
	gD = d8
cs:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	aS = Fn8271(m, bu, gD, gC)
	a = m.M
	if a4 == gE {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto aW
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	if aS == gJ {
		goto Z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gK {
		goto aX
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gL
	if gL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = m5
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if aT == 0 {
		goto cu
	}
	m6 = m.G5
	if aT != m6 {
		goto cv
	}
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gM != 0 {
		dg = gM
		goto ct
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dh
	gP = dh
	b1 = dh
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m8 = m.G22
	if gQ == m8 {
		goto cx
	}
	m9 = m.G16
	if gQ != m9 {
		goto cy
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	gR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gR {
		gS = 0
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gR + 1
	gS = 0
cz:
	gW = gS
	gX = 0
cA:
	dk = 0
	A = b1
	V = f
	W = g
	X = h
	dl = P
	dm = P
	a5 = gW
	dn = gX
	do = P
	dp = P
	goto S
aY:
	if fl == 0 {
		goto cB
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[127])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[128])))
	mi = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mh, c0, mi)
	a = m.M
	if bm == 0 {
		goto cC
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	aJ = bm
cE:
	mn = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[134])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if ft == 0 {
		goto cF
	}
	mp = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aJ, fs)
	a = m.M
	U = mp
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	bn = 170
	c3 = 0
	if U == c3 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto aZ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	fw = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[127])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[135])))
	ms = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mr, c4, ms)
	a = m.M
	if bo == 0 {
		goto cH
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = bo
cJ:
	mw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mx = m.G32
	if mw == mx {
		goto cK
	}
	aK = 0
	fE = b | d7
	bq = U
	fF = -2147483646
cL:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mz
	mA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[136])))
	if aL == 0 {
		k = l0
		l = l1
		j = b
		n = aK
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fG + 1
cM:
	fH = m.Env.PyObject_Vectorcall(m, bq, fE, fF, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fH
	if aK == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aa:
	fK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	fO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fO {
		goto a2
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fP
	if fP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	if fH == c7 {
		k = l0
		l = l1
		j = b
		n = c7
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fQ + 1
cN:
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	fR = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fR {
		goto a3
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = fS
	if fS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fT {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fT + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	fU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+87)))
	if mD&8 == 0 {
		goto e
	}
	fW = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[127])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[128])))
	mF = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mE, c9, mF)
	a = m.M
	if br == 0 {
		goto cP
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fX + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	aM = br
cR:
	mJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[137])))
	mK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if f0 == 0 {
		goto cS
	}
	mL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aM, fZ)
	a = m.M
	bS = mL
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	if bS != 0 {
		goto cU
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 174
	p = f
	q = g
	r = h
	goto a
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eX == 0 {
		goto cV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		eZ = bN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
	lM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = lM
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eZ
	goto e
a5:
	dk = 1
	A = eN
	V = eO
	W = eP
	X = eQ
	dl = eR
	dm = eS
	a5 = eT
	dn = eU
	do = eV
	dp = eW
	goto S
a6:
	dk = 2
	A = eD
	V = eE
	W = eF
	X = eG
	dl = eH
	dm = eI
	a5 = eJ
	dn = eK
	do = eL
	dp = eM
	goto S
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cP
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cP
	ew = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cP
	lK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lK
	ex = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bM
	eA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bM
	eB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bM
	eC = 189
	if l2 == bM {
		eN = ew
		eO = et
		eP = eu
		eQ = ev
		eR = eA
		eS = ex
		eT = ey
		eU = ez
		eV = eB
		eW = eC
		goto a5
	}
	eD = ew
	eE = et
	eF = eu
	eG = ev
	eH = eA
	eI = ex
	eJ = ey
	eK = ez
	eL = eB
	eM = eC
	goto a6
bI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cO
	el = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cO
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cO
	lG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lG
	en = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cU
	eq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cU
	er = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cU
	es = 187
	if l2 != 0 {
		eD = em
		eE = ej
		eF = ek
		eG = el
		eH = eq
		eI = en
		eJ = eo
		eK = ep
		eL = er
		eM = es
		goto a6
	}
	eN = em
	eO = ej
	eP = ek
	eQ = el
	eR = eq
	eS = en
	eT = eo
	eU = ep
	eV = er
	eW = es
	goto a5
bH:
	lp = m.G5
	if l2 == lp {
		goto cX
	}
	d6 = 164
	if l2 == 0 {
		a2 = l0
		bj = l1
		ac = b
		bk = d6
		goto f
	}
	lq = m.G1
	lr = m.G26
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	m.Env.PyErr_SetString(m, ls, lq+35711)
	a = m.M
	a2 = l0
	bj = l1
	ac = b
	bk = d6
	goto f
cX:
	d7 = 4
	d8 = b + d7
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cQ = lt
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aG == 0 {
		goto cZ
	}
	lu = m.G5
	if aG != lu {
		goto c0
	}
cZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if d9 != 0 {
		cQ = d9
		goto cY
	}
	cR = 0
	f = cR
	g = cR
	h = cR
c1:
	lw = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(lw)))
	if bK < 1073741824 {
		goto c2
	}
	lx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lx
	bL = c + 28
a7:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cT
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lz = m.G34
	lA = m.G33
	ee = base.B2i32(aH == lA) | (base.B2i32(aH == lz) | base.B2i32(aH == cT))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cT == lB {
		goto c3
	}
	if ee == 0 {
		goto c4
	}
	lC = m.G33
	fl = base.B2i32(aH == lC)
	goto aY
c0:
	ea = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ea {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea + 1
c5:
	cS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
c6:
	lv = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	f = aG
	g = cS
	h = lv
	goto c1
c2:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = bK + 1
	ed = c + 28
	if bK == 1073741823 {
		bL = ed
		goto a7
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = bK + 2
	bL = ed
	goto a7
c3:
	if ee == 0 {
		goto c7
	}
	lD = m.G33
	eX = base.B2i32(aH == lD)
	goto a4
c4:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if ef <= eg {
		fl = eg
		goto aY
	}
	k = l0
	l = l1
	j = b
	n = ef
	o = 169
	p = f
	q = g
	r = h
	goto a
c7:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if eh <= ei {
		eX = ei
		goto a4
	}
	k = l0
	l = l1
	j = b
	n = eh
	o = 175
	p = f
	q = g
	r = h
	goto a
cV:
	lN = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+87)))
	if lO&8 == 0 {
		goto c8
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[127])))
	cV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[128])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cV, lQ)
	a = m.M
	if bl == e0 {
		goto c9
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e2 {
		T = bl
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2 + 1
	T = bl
a8:
	lU = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[138])))
	lV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if e6 == 0 {
		goto da
	}
	lW = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, T, e5)
	a = m.M
	aI = lW
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI == 0 {
		goto dc
	}
	if 1073741823 < bO {
		goto a9
	}
	e7 = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e8 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lY
	e9 = b + 4
	lZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[140])))
	l3 = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lZ != cW {
		goto dd
	}
	fa = 24
de:
	l6 = m.G17
	fb = *(*int32)(unsafe.Add(a, uint32(l6+fa)))
	if fb == 0 {
		goto ba
	}
	l7 = m.G17
	l8 = m.T0[fb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l7, e9, -2147483646, 0)
	a = m.M
	bP = l8
df:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fd {
		goto bb
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	if fe != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bP != 0 {
		goto dg
	}
	k = l0
	l = l1
	j = b
	n = fc
	o = 178
	p = f
	q = g
	r = h
	goto a
bc:
	k = l0
	l = l1
	j = b
	n = 0
	o = 178
	p = f
	q = g
	r = h
	goto a
dc:
	cY = 178
	cZ = 0
	if 1073741823 < bO {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	fk = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fk
	if fk != 0 {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = l0
	l = l1
	j = b
	n = cZ
	o = cY
	p = f
	q = g
	r = h
	goto a
c8:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[128])))
	at = Fn8270(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	ff = 180
	cX = 0
	if at == cX {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	md = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[138])))
	me = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fh == 0 {
		goto dh
	}
	mf = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, at, fg)
	a = m.M
	bQ = mf
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	if bQ == 0 {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fi {
		goto bd
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fj
	if fj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto e
c9:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto dj
	}
	lR = m.G8
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, e3, lS)
	a = m.M
	if lT == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	e4 = Fn8285(m, cV)
	a = m.M
	if e4 == 0 {
		goto bc
	}
	T = e4
	goto a8
da:
	lX = m.Env.PyObject_GetAttr(m, T, e5)
	a = m.M
	aI = lX
	goto db
ba:
	l9 = m.G17
	ma = m.Env.PyObject_VectorcallDict(m, l9, e9, int32(-2147483646), int32(0))
	a = m.M
	bP = ma
	goto df
dd:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+85)))
	if l4&8 == 0 {
		goto ba
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cW)+28))
	fa = l5
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	goto e
dh:
	mg = m.Env.PyObject_GetAttr(m, at, fg)
	a = m.M
	bQ = mg
	goto di
cB:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fq {
		fr = c2
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fq + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = mm
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fr
	goto ab
cC:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto be
	}
	mj = m.G8
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml != 0 {
		goto dl
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	k = l0
	l = l1
	j = b
	n = fp
	o = 170
	p = f
	q = g
	r = h
	goto a
be:
	c1 = Fn8285(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	if c1 != 0 {
		aJ = c1
		goto cE
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 170
	p = f
	q = g
	r = h
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
cF:
	mq = m.Env.PyObject_GetAttr(m, aJ, fs)
	a = m.M
	U = mq
	goto cG
cH:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bf
	}
	mt = m.G8
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, fy, mu)
	a = m.M
	if mv != 0 {
		goto dm
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	k = l0
	l = l1
	j = b
	n = fz
	o = bn
	p = f
	q = g
	r = h
	goto a
bf:
	c5 = Fn8285(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	if c5 == 0 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	bp = c5
	goto cJ
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
cK:
	bR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fA + 1
dn:
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto bg
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bg:
	aK = c6
	fE = b
	bq = bR
	fF = 3
	goto cL
cP:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto dp
	}
	mG = m.G8
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, fY, mH)
	a = m.M
	if mI == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	da = Fn8285(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	if da == 0 {
		goto aG
	}
	aM = da
	goto cR
cS:
	mM = m.Env.PyObject_GetAttr(m, aM, fZ)
	a = m.M
	bS = mM
	goto cT
cU:
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto bh
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto e
cd:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto bi
	}
	mP = m.G8
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, f8, mQ)
	a = m.M
	if mR != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
bi:
	dd = Fn8285(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	if dd == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	aN = dd
	goto cf
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
cg:
	mV = m.Env.PyObject_GetAttr(m, aN, f9)
	a = m.M
	ae = mV
	goto ch
ci:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ge + 1
dr:
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gf {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gf + 1
ds:
	de = 2
	gg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gg {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gh
	if gh != 0 {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = bt
	bT = a3
	bU = b
	bV = de
	goto W
cj:
	nd = m.G4
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetObject(m, ne, gn)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
ck:
	df = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, aP, au, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	if df == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	bX = df
	goto cm
Z:
	gU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gU {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gV
	if gV != 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
cn:
	nb = m.G4
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetObject(m, nc, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto Z
co:
	bY = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, aQ, au, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		goto Z
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aR = bY
	gx = m3
	goto cq
cr:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gy {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gy + 1
dt:
	gz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gz {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gz + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto bj
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	bu = b0
	a4 = bZ
	gC = 1
	gD = b
	goto cs
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gN + 1
dv:
	di = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gO {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gO + 1
dw:
	m7 = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	gP = m7
	b1 = di
	goto cw
cy:
	dj = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	if dj == 0 {
		F = l0
		Q = l1
		e = b
		G = c
		H = b1
		I = f
		J = g
		K = h
		bD = 183
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if gT != 0 {
		gW = gT
		gX = -1
		goto cA
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = b1
	ak = f
	al = g
	am = h
	an = 183
	goto g
o:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = av
	if cd == 0 {
		goto ac
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ih {
		goto ac
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ii
	if ii != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ac:
	if y == 0 {
		goto ad
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ad
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	if B == 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = a6
	goto g
dx:
	b2 = 2
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = hj
	goto T
d:
	b2 = 1
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = az
	goto T
p:
	h5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h5 {
		goto bk
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h6
	if h6 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bk:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h7
	if A == h7 {
		goto ae
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h8 {
		goto ae
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h9
	if h9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb == 0 {
		goto af
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ia {
		goto af
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ib
	if ib != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
af:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc == ic {
		goto ag
	}
	id = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < id {
		goto ag
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ie
	if ie != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = l0
	aA = l1
	i = b
	aX = c
	C = V
	D = W
	E = X
	goto j
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dz:
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(nK)))
	if aW != ay {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	b9 = dB
dB:
	hW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hW {
		goto ah
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hX
	if hX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ah:
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = av
	if ca == 0 {
		goto ai
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hZ {
		goto ai
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h0
	if h0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ai:
	if y == 0 {
		goto aj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h1 {
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h2
	if h2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	if B == 0 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h3 {
		goto h
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h4
	if h4 != 0 {
		goto h
	}
	goto cc
dC:
	nL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[141])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nM = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hG == 0 {
		goto dD
	}
	nN = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, dC, hF)
	a = m.M
	dD = nN
dE:
	if dD == 0 {
		az = 189
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	nP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hH {
		goto ak
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hI
	if hI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cM = b
	cN = dD
	goto s
cb:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hC
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b7 == hC {
		goto al
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hD {
		goto al
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hE
	if hE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nK = m.G74
	if dB != 0 {
		goto dz
	}
	goto o
ca:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 != 0 {
		goto dF
	}
	nf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ng = m.G22
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if nf != ng {
		goto dG
	}
	if gY <= aw {
		goto p
	}
	nh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(nh+aw<<2)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if gZ < 1073741824 {
		g1 = gZ
		ds = dq
		goto bl
	}
	dt = dq
bm:
	g2 = dt
	bv = aw + 1
dH:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2
	if b3 == 0 {
		goto am
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g3 {
		goto am
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = g4
	if g4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = ni
dI:
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if aU == 0 {
		goto dJ
	}
	nj = m.G5
	if aU != nj {
		goto dK
	}
dJ:
	g5 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if g5 != 0 {
		dv = g5
		goto dI
	}
	dw = 0
	bw = dw
	bx = dw
	by = dw
dL:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	no = m.G33
	if bz == no {
		goto bn
	}
	np = m.G34
	if bz == np {
		goto bn
	}
	nq = m.G5
	if bz != nq {
		goto dM
	}
bn:
	nr = m.G33
	ha = base.B2i32(bz == nr)
dN:
	if ha == 0 {
		goto dO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hb + 1
dP:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hc
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Z = m.Env.PyObject_VectorcallMethod(m, nt, b, int32(-2147483647), hc)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto bo
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	hf = 185
	if Z == 0 {
		az = hf
		goto d
	}
	nu = m.G33
	if Z == nu {
		goto bp
	}
	nv = m.G34
	if Z == nv {
		goto bp
	}
	nw = m.G5
	if Z != nw {
		goto dQ
	}
bp:
	nx = m.G33
	hi = base.B2i32(Z == nx)
	hj = hf
dR:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto bq
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	if hi == hm {
		goto dx
	}
dO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ny = m.G5
	if b4 == ny {
		goto dC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hn {
		af = b4
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hn + 1
	nz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = nz
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	nA = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[141])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nB = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hp == 0 {
		goto dT
	}
	nC = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, dy, ho)
	a = m.M
	a8 = nC
dU:
	if a8 == 0 {
		az = 187
		goto d
	}
	nE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nF = m.G32
	if nE == nF {
		goto dV
	}
	b5 = b + 4
	aV = af
	b6 = -2147483647
	ax = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	dA = Fn8271(m, aV, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	if ax == 0 {
		goto ao
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hu {
		goto ao
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hv
	if hv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto br
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	hy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hy {
		goto bs
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hz
	if hz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if dA != 0 {
		goto dW
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = nG
	bC = 187
dX:
	if bB == 0 {
		az = bC
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		az = bC
		goto d
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hB
	if hB != 0 {
		az = bC
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	az = bC
	goto d
dK:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = g7 + 1
dY:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = g8 + 1
dZ:
	nn = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	bw = aU
	bx = dx
	by = nn
	goto dL
d0:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto p
	}
	nk = m.G37
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn8302(m, g6, nl)
	a = m.M
	if nm != 0 {
		goto dy
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = 183
	goto g
dF:
	du = m.T0[a5].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du == 0 {
		goto d0
	}
	g2 = du
	bv = aw
	goto dH
bl:
	*(*int32)(unsafe.Add(a, uint32(ds))) = g1 + 1
	dt = ds
	goto bm
dG:
	if gY <= aw {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y+aw<<2+16)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < g0 {
		dt = dr
		goto bm
	}
	g1 = g0
	ds = dr
	goto bl
dM:
	g9 = m.Env.PyObject_IsTrue(m, bz)
	a = m.M
	if g9 < 0 {
		az = 185
		goto d
	}
	ha = g9
	goto dN
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nI
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nJ
	Fn8300(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cM = b
	cN = dA
	goto s
dQ:
	hg = 185
	hh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hh < 0 {
		bB = Z
		bC = hg
		goto dX
	}
	hi = hh
	hj = hg
	goto dR
dT:
	nD = m.Env.PyObject_GetAttr(m, dy, ho)
	a = m.M
	a8 = nD
	goto dU
dV:
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
d1:
	hr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hr {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hr + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	dz = 2
	hs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hs {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ht
	if ht != 0 {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	b5 = b
	aV = a9
	b6 = dz
	ax = bA
	goto an
dD:
	nO = m.Env.PyObject_GetAttr(m, dC, hF)
	a = m.M
	dD = nO
	goto dE
dA:
	nS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nS)+84))
	if hP&67108864 == 0 {
		goto d3
	}
	nT = Fn8437(m, aW, ay)
	a = m.M
	dH = nT
bt:
	if dH == 0 {
		goto o
	}
bu:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hV
	if hU == hV {
		goto ah
	}
	b9 = hU
	goto dB
d3:
	nU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+84))
	if -1 < nV {
		goto q
	}
	if -1 < hP {
		goto q
	}
	nW = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if nW&1073741824 == 0 {
		goto q
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if nX&64 == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if dE == 0 {
		goto d4
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if hQ < 1 {
		goto o
	}
	hR = hQ
	dF = dE + 16
d5:
	nY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if nY == ay {
		goto bu
	}
	hS = hR + -1
	if hS == 0 {
		goto o
	}
	hR = hS
	dF = dF + 4
	goto d5
q:
	n0 = m.Env.PyErr_GivenExceptionMatches(m, aW, ay)
	a = m.M
	dH = n0
	goto bt
d4:
	dG = aW
d6:
	if dG == 0 {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dG)+128))
	if hT != ay {
		dG = hT
		goto d6
	}
	goto bu
d7:
	nZ = m.G30
	dH = base.B2i32(ay == nZ)
	goto bt
b6:
	n3 = m.G1
	n4 = m.Env.Py_EnterRecursiveCall(m, n3+12836)
	a = m.M
	if n4 != 0 {
		goto bv
	}
	iv = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, be, bd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iv != 0 {
		R = iv
		goto aP
	}
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 != 0 {
		goto bv
	}
	n6 = m.G1
	n7 = m.G28
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	m.Env.PyErr_SetString(m, n8, n6+47128)
	a = m.M
bv:
	R = 0
	goto aP
b7:
	od = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dI = od
	goto b8
b9:
	if ba == 0 {
		goto ap
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iE
	if bb == iE {
		goto aq
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iF {
		goto aq
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iG
	if iG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aq:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = iH
	if bc == iH {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ar:
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(iK)))
	of = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(iK))) = of
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ch == iL {
		goto as
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iM {
		goto as
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iN
	if iN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
as:
	if H == 0 {
		goto at
	}
	iO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iO {
		goto at
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iP
	if iP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if ci == 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	S = F
	aA = Q
	i = e
	aX = G
	C = I
	D = J
	E = K
	goto j
bZ:
	oj = m.G1
	ok = m.Env.Py_EnterRecursiveCall(m, oj+12836)
	a = m.M
	if ok != 0 {
		goto bw
	}
	iU = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, aY, iS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iU != 0 {
		bf = iU
		goto aL
	}
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol != 0 {
		goto bw
	}
	om = m.G1
	on = m.G28
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+47128)
	a = m.M
bw:
	bf = 0
	goto aL
aO:
	if D == 0 {
		goto au
	}
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jo {
		goto au
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jp
	if jp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	if C == 0 {
		goto av
	}
	jq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jq {
		goto av
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jr
	if jr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if E == 0 {
		goto aw
	}
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < js {
		goto aw
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jt
	if jt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	ju = m.G5
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < jv {
		as = S
		aE = i
		aF = ju
		goto c
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = jv + 1
	as = S
	aE = i
	aF = jw
	goto c
b0:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto bx
	}
	ot = m.G8
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, i3, ou)
	a = m.M
	if ov != 0 {
		goto d8
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
bx:
	dL = Fn8285(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = dL
	if dL != 0 {
		aZ = dL
		goto b2
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
b3:
	oz = m.Env.PyObject_GetAttr(m, aZ, i4)
	a = m.M
	ao = oz
	goto b4
b5:
	i7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i7 {
		goto by
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i8
	if i8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
by:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = i9
	oA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oB = m.G32
	if oA == oB {
		goto d9
	}
	je = i + 4
	jf = i9
	bF = ao
	jg = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	oC = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = oC
	oD = Fn8271(m, bF, je, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = oD
	ck = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ck == 0 {
		goto ax
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ax:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jk {
		goto bz
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jl
	if jl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cl == 0 {
		k = S
		l = aA
		j = i
		n = jj
		o = i6
		p = C
		q = D
		r = E
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jm {
		goto bA
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jn
	if jn != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	goto aO
d9:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cj
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ja {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja + 1
eb:
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jb + 1
ec:
	jc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jc {
		goto bB
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jd
	if jd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bB:
	je = i
	jf = cj
	bF = dM
	jg = 2
	goto ea
bO:
	dO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jQ {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jQ + 1
ed:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bG != 0 {
		goto ee
	}
	dP = 0
bC:
	aq = dP
	ar = dO
	dQ = ap
	goto bP
ee:
	jR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jR {
		dP = bG
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = jR + 1
	dP = bG
	goto bC
m:
	kr = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = dQ
	if cy == 0 {
		goto ay
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ks {
		goto ay
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kt
	if kt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ay:
	if ar == 0 {
		goto az
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ku {
		goto az
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kv
	if kv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	if aq == 0 {
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kw {
		goto aA
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kx
	if kx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cz == 0 {
		goto aB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ky {
		goto aB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kz
	if kz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aB:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kA
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cA == kA {
		goto aC
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kB {
		goto aC
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kC
	if kC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aC:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kD
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cB == kD {
		goto aD
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kE {
		goto aD
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kF
	if kF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aD:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = kG
	k = t
	l = aB
	j = d
	n = kG
	o = 194
	p = v
	q = w
	r = x
	goto a
bR:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto bD
	}
	oK = m.G8
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, jV, oL)
	a = m.M
	if oM != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto m
bD:
	dS = Fn8285(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dS
	if dS == 0 {
		goto m
	}
	a0 = dS
	goto bT
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
bU:
	oQ = m.Env.PyObject_GetAttr(m, a0, jW)
	a = m.M
	ab = oQ
	goto bV
bW:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j1 + 1
eg:
	j2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2 + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cs
	j3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j3 {
		goto bE
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = j4
	if j4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bE:
	bg = dT
	bI = cs
	j5 = 2
	j6 = d
	goto bX
l:
	k9 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = bi
	if cI == 0 {
		goto aE
	}
	la = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < la {
		goto aE
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb
	if lb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aE:
	if N == 0 {
		goto aF
	}
	lc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lc {
		goto aF
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ld
	if ld != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	if O == 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < le {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lf
	if lf != 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a2 = L
	bj = z
	ac = s
	bk = aC
	goto f
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if kS&67108864 == 0 {
		goto ei
	}
	oY = Fn8437(m, a1, aD)
	a = m.M
	d4 = oY
bF:
	if d4 == 0 {
		goto l
	}
bG:
	kX = *(*int32)(unsafe.Add(a, uint32(z)+88))
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = kY
	if kX == kY {
		goto y
	}
	cG = kX
	goto bL
ei:
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+84))
	if -1 < o0 {
		goto r
	}
	if -1 < kS {
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if o1&1073741824 == 0 {
		goto r
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if o2&64 == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if d1 == 0 {
		goto ej
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if kT < 1 {
		goto l
	}
	d2 = d1 + 16
	kU = kT
ek:
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if o3 == aD {
		goto bG
	}
	kV = kU + -1
	if kV == 0 {
		goto l
	}
	d2 = d2 + 4
	kU = kV
	goto ek
r:
	o5 = m.Env.PyErr_GivenExceptionMatches(m, a1, aD)
	a = m.M
	d4 = o5
	goto bF
ej:
	d3 = a1
el:
	if d3 == 0 {
		goto em
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if kW != aD {
		d3 = kW
		goto el
	}
	goto bG
em:
	o4 = m.G30
	d4 = base.B2i32(aD == o4)
	goto bF
}
func Fn9320(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, k8, b, eB, k9, da, la, bl, eC, eD, lb, lc, ld, eE, ae, le int32
	var eF, lf, eG, lg, lh, P, eH, eI, eJ, li, eK, lj, eL, lk, ll, aS int32
	var lm, ln, cb, cc, eM, eN, eO, eP, bm, eQ, eR, aT, eS, Q, eT, eU int32
	var eV, eW, eX, eY, eZ, lo, lp, lq, lr, e0, e1, cd, e2, e3, e4, e5 int32
	var ls, e6, lt, e7, lu, lv, ap, db, ce, lw, bn, e8, lx, ly, lz, dc int32
	var dd, de, df, bo, e9, lA, fa, lB, fb, lC, lD, N, fc, fd, fe, lE int32
	var lF, aU, ff, dg, fg, fh, fi, O, lG, lH, cf, fj, fk, fl, fm, B int32
	var lI, fn, lJ, fo, lK, lL, cg, fp, lM, fq, lN, fr, lO, lP, K, fs int32
	var ft, fu, lQ, lR, dh, di, fv, dj, fw, fx, fy, dk, dl, bp, af, ch int32
	var fz, lS, lT, e, fA, fB, fC, fD, d, fE, lU, fF, lV, fG, lW, fH int32
	var lX, lY, w, bq, ci, lZ, fI, l1, l2, l3, fJ, l4, l5, fK, l6, fL int32
	var fM, fN, fO, aC, fP, fQ, l7, l8, dm, dn, fR, fS, l9, cj, ck, br int32
	var do, dp, C, fT, fU, fV, fW, dq, aD, f, l, r, x, cl, ma, y int32
	var fX, fY, z, fZ, f0, f1, f2, mb, mc, A, f3, f4, cm, f5, f6, md int32
	var me, f7, dr, f8, f9, ga, mf, mg, mh, gb, mi, mj, aV, gc, mk, ml int32
	var ds, cn, gd, ge, gf, gg, gh, gi, gj, gk, mm, gl, mn, gm, mo, mp int32
	var aE, gn, mq, gp, mr, gq, ms, mt, aF, mu, aG, gr, mv, mw, j, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, mx, my, h, gB, gC, mz, mA, gD int32
	var gE, co, gF, mB, dt, cp, gG, mC, gH, du, gI, gJ, bs, mD, mE, mF int32
	var mG, dv, gK, gL, mH, mI, mJ, cq, gM, cr, gN, dw, gO, gP, gQ, gR int32
	var dx, bt, bu, bv, gS, gT, E, gU, gV, mK, mL, cs, dy, gW, mM, ct int32
	var dz, mN, gX, mO, mP, gY, gZ, i, c, g, bw, bx, mQ, mR, R, mS int32
	var g0, mT, g1, mU, mV, aH, mW, g2, mX, g3, mY, mZ, aI, m0, m1, aW int32
	var by, g4, g5, dA, dB, g6, g7, cu, cv, aJ, bz, g8, aK, g9, ha, hb int32
	var hc, hd, he, hf, m2, hg, m3, hh, m4, m5, hi, hj, hk, hl, m6, hm int32
	var m7, hn, m8, m9, aL, ho, hp, na, nb, hq, hr, hs, nc, ht, nd, hu int32
	var ne, nf, F, cw, cx, hv, ng, nh, hw, hx, hy, cy, ni, hz, nj, dC int32
	var cz, cA, cB, hA, G, bA, cC, aq, ag, nk, nl, hB, nm, dD, hC, dE int32
	var hD, hE, dF, dG, hF, hG, nn, no, np, hH, hI, ah, cD, hJ, nq, dH int32
	var bB, nr, ns, bC, hK, hL, nt, nu, hM, cE, hN, hO, hP, hQ, k, cF int32
	var cG, nv, nw, ar, nx, hR, ny, hS, nz, nA, ai, hT, hU, nB, hV, nC int32
	var hW, nD, nE, aM, hX, hY, hZ, h0, h1, h2, h3, bD, nF, nG, cH, h4 int32
	var h5, dI, nH, h6, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cI int32
	var h7, bE, nT, nU, cJ, h8, h9, ia, ib, ic, id, L, nV, ie, nW, ig int32
	var nX, nY, aN, as, cK, H, ih, ii, dJ, nZ, dK, ij, ik, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, bF, ob, cL, dL, il, im, oc, od int32
	var in, oe, of, io, ip, iq, ir, is, it, iu, iv, dM, iw, ix, cM, cN int32
	var og, oh, bG, iy, iz, iA, aX, iB, iC, dN, dO, dP, dQ, at, au, av int32
	var iD, dR, dS, dT, iE, dU, dV, cO, iF, iG, dW, oi, oj, ok, ol, om int32
	var dX, dY, bH, bI, iH, iI, iJ, dZ, s, t, u, n, o, p, q, v int32
	var bJ, aw, on, oo, iK, bK, op, oq, cP, iL, iM, or, os, ot, ou, ov int32
	var ow, aO, ox, oy, oz, oA, aY, oB, oC, iN, iO, iP, iQ, iR, bL, D int32
	var iS, iT, iU, iV, d0, iW, oD, d1, oE, bM, iX, iY, oF, oG, oH, iZ int32
	var aj, oI, oJ, cQ, d2, i0, i1, i2, i3, bN, i4, i5, i6, i7, oK, cR int32
	var i8, i9, ja, jb, cS, ak, jc, oL, oM, oN, oO, jd, je, jf, jg, jh int32
	var ji, oP, bO, jj, oQ, oR, oS, d3, jk, oT, d4, oU, bP, jl, jm, oV int32
	var oW, oX, jn, al, oY, oZ, d5, d6, jo, jp, jq, jr, bQ, aZ, js, jt int32
	var ju, o0, jv, jw, jx, jy, bR, am, jz, o1, o2, o3, o4, jA, jB, jC int32
	var jD, jE, jF, jG, o5, aP, cT, o6, o7, o8, jH, a0, o9, pa, a1, d7 int32
	var jI, jJ, d8, pb, pc, a2, jK, jL, jM, a3, jN, jO, ax, jP, jQ, pd int32
	var pe, an, jR, jS, jT, cU, jU, pf, pg, jV, jW, d9, ea, eb, ec, ed int32
	var ee, ef, ao, eg, bS, eh, ei, ej, ek, el, em, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, cV, j7, j8, j9, ka, bT, bU, ph, pi, bV, kb int32
	var kc, cW, pj, pk, a4, kd, ke, a5, kf, kg, bW, a6, bX, bY, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, a7, a8, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, en, bZ, ku, kv, b0, pl, pm, b1, kw int32
	var kx, a9, pn, po, b2, ky, kz, kA, ba, kB, kC, aQ, aR, kD, ay, az int32
	var aA, aB, c7, b3, b4, b5, b6, b7, b8, b9, ca, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, kE, I, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, J, c8, kF, kG, kH, kI, c9, kJ, kK, kL, kM, kN int32
	var eA, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	_, _, _, _ = l3, mG, mJ, om
	ad = 0
	k8 = m.G0
	b = k8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	eB = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[143])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[144])))
	la = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, k9, da, la)
	a = m.M
	if bl == ad {
		goto bx
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eC {
		ae = bl
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eC + 1
	ae = bl
Y:
	le = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[145])))
	lf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eG == 0 {
		goto by
	}
	lg = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ae, eF)
	a = m.M
	P = lg
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	eH = 1006
	if P != 0 {
		goto bA
	}
	dd = ae
	de = eH
	df = 0
Z:
	bo = 0
	jZ = dd
	j0 = bo
	j1 = de
	j2 = df
	j3 = bo
	j4 = bo
	j5 = bo
	j6 = bo
bB:
	kh = jZ
	ki = j0
	kj = j1
	kk = j2
	kl = j3
	km = j4
	kn = j5
	ko = j6
	kp = 0
bC:
	cX = kh
	cY = ki
	cZ = kj
	c0 = kk
	c1 = kl
	c2 = km
	c3 = 0
	c4 = kn
	c5 = ko
	c6 = kp
n:
	en = 0
	I = cX
	S = cY
	T = cZ
	U = c0
	V = c1
	W = c2
	X = c3
	Y = c4
	Z = c5
	aa = c6
	ab = en
	ac = en
	J = en
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c8 == 0 {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kF {
		goto o
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kG
	if kG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	kH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kH {
		goto p
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kI
	if kI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c9 == 0 {
		goto q
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kJ {
		goto q
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kK
	if kK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
q:
	if J == 0 {
		goto r
	}
	kL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kL {
		goto r
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kM
	if kM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	kN = m.G1
	Fn9099(m, kN+47299, T, kN+1117)
	a = m.M
	eA = 0
	bb = S
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
aa:
	if bc == 0 {
		goto s
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kO {
		goto s
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kP
	if kP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if bb == 0 {
		goto t
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto t
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	if bd == 0 {
		goto u
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kS {
		goto u
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kT
	if kT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto v
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	if bg == 0 {
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kW {
		goto w
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kX
	if kX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kY {
		goto x
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kZ
	if kZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bi == 0 {
		goto y
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k0 {
		goto y
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k1
	if k1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
y:
	if bf == 0 {
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < k2 {
		goto z
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k3
	if k3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	if bj == 0 {
		goto A
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k4 {
		goto A
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k5
	if k5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto B
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	m.G0 = b + 128
	return eA
C:
	kE = 0
	I = kE
	S = ep
	T = eq
	U = er
	V = es
	W = et
	X = eu
	Y = ev
	Z = ew
	aa = ex
	ab = ey
	ac = ez
	J = kE
	goto b
g:
	eo = 0
	ep = b3
	eq = b4
	er = b5
	es = b6
	et = b7
	eu = eo
	ev = b8
	ew = b9
	ex = ca
	ey = eo
	ez = eo
	goto C
c:
	c7 = 0
	b3 = ay
	b4 = az
	b5 = aA
	b6 = aB
	b7 = c7
	b8 = c7
	b9 = c7
	ca = c7
	goto g
e:
	kD = 0
	ay = kD
	az = aQ
	aA = aR
	aB = kD
	goto c
ab:
	aQ = 1006
	aR = 0
	goto e
bx:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bD
	}
	lb = m.G8
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, eD, lc)
	a = m.M
	if ld == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eE = Fn9102(m, da)
	a = m.M
	if eE == 0 {
		goto ab
	}
	ae = eE
	goto Y
by:
	lh = m.Env.PyObject_GetAttr(m, ae, eF)
	a = m.M
	P = lh
	goto bz
ac:
	aQ = eH
	aR = 0
	goto e
ad:
	ku = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ku {
		goto ae
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kv
	if kv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	b0 = 1007
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[146])))
	b1 = m.Env.PyUnicode_Concat(m, pm, bZ)
	a = m.M
	if b1 == 0 {
		aQ = b0
		aR = ce
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
af:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	pn = m.G39
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	b2 = Fn9083(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn9066(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ky = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ky {
		goto ag
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kz
	if kz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	if b2 != 0 {
		goto bE
	}
	kA = 0
	ay = kA
	az = b0
	aA = kA
	aB = a9
	goto c
f:
	cX = C
	cY = d
	cZ = a7
	c0 = e
	c1 = y
	c2 = D
	c3 = a8
	c4 = A
	c5 = z
	c6 = 0
	goto n
ah:
	a7 = 1017
	a8 = cm
	goto f
ai:
	kt = 0
	I = C
	S = d
	T = 1017
	U = e
	V = y
	W = D
	X = kq
	Y = A
	Z = z
	aa = kr
	ab = ks
	ac = kt
	J = kt
	goto b
h:
	kh = C
	ki = d
	kj = bX
	kk = e
	kl = y
	km = D
	kn = A
	ko = z
	kp = bY
	goto bC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	bX = bW
	bY = a6
	goto h
aj:
	bU = 1018
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[147])))
	bV = m.Env.PyUnicode_Concat(m, pi, bT)
	a = m.M
	if bV == 0 {
		a7 = bU
		a8 = cS
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kb {
		goto ak
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kc
	if kc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ak:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	pj = m.G39
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	a4 = Fn9083(m, pk, b+100, -2147483647, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	kd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kd {
		goto al
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ke
	if ke != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
al:
	if a4 == 0 {
		bX = bU
		bY = cW
		goto h
	}
	a5 = 0
	Fn9136(m, a4, a5, a5, a5)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kf {
		bW = bU
		a6 = a5
		goto i
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kg
	if kg != 0 {
		bW = bU
		a6 = a5
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bW = bU
	a6 = a5
	goto i
am:
	a7 = 1019
	a8 = cS
	goto f
an:
	ka = 0
	I = C
	S = d
	T = 1019
	U = e
	V = y
	W = D
	X = j7
	Y = A
	Z = z
	aa = j8
	ab = j9
	ac = ka
	J = ka
	goto b
D:
	cV = 0
	I = C
	S = d
	T = 1021
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = cV
	ab = cV
	ac = cV
	J = cV
	goto b
E:
	jX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jX {
		goto ao
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jY
	if jY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	jZ = eg
	j0 = 0
	j1 = eh
	j2 = ei
	j3 = ej
	j4 = ek
	j5 = el
	j6 = em
	goto bB
ap:
	ao = 0
	if d9 == ao {
		I = ao
		S = ao
		T = ea
		U = eb
		V = ec
		W = ed
		X = ao
		Y = ee
		Z = ef
		aa = ao
		ab = ao
		ac = ao
		J = ao
		goto b
	}
	eg = ao
	bS = d9
	eh = ea
	ei = eb
	ej = ec
	ek = ed
	el = ee
	em = ef
	goto E
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9 + 1
bG:
	lA = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[148])))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fb == 0 {
		goto bH
	}
	lC = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l0, fa)
	a = m.M
	N = lC
bI:
	fc = 1010
	if N == 0 {
		goto bJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fd + 1
bK:
	fe = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	aU = m.Env.PyObject_VectorcallMethod(m, lF, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if ff < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
F:
	if aU != 0 {
		goto bM
	}
bJ:
	O = 0
	I = l0
	S = O
	T = fc
	U = O
	V = O
	W = O
	X = O
	Y = O
	Z = O
	aa = O
	ab = O
	ac = O
	J = O
	goto b
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto aq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eJ
	if eJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	li = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[148])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eL == 0 {
		goto bN
	}
	lk = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	aS = lk
bO:
	if aS == 0 {
		goto ac
	}
	lm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ln = m.G32
	if lm == ln {
		goto bP
	}
	bm = P
	eQ = b + 100
	eR = -2147483647
	aT = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	eS = 0
	Q = Fn9083(m, bm, eQ, eR, eS)
	a = m.M
	if aT == eS {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		goto ar
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eW
	if eW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ar:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eX {
		goto as
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY
	if eY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	if Q == eZ {
		goto ac
	}
	lo = m.G33
	if Q == lo {
		goto at
	}
	lp = m.G34
	if Q == lp {
		goto at
	}
	lq = m.G5
	if Q != lq {
		goto bR
	}
at:
	lr = m.G33
	e2 = base.B2i32(Q == lr)
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto au
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	if e2 == 0 {
		goto bF
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e5
	ls = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[148])))
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if e7 == e5 {
		goto bT
	}
	lu = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, l0, e6)
	a = m.M
	ap = lu
bU:
	db = 1008
	ce = 0
	if ap == ce {
		aQ = db
		aR = ce
		goto e
	}
	lw = m.G1
	bn = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if bn != 0 {
		goto bV
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	dd = ap
	de = db
	df = e8
	goto Z
bN:
	ll = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	aS = ll
	goto bO
bP:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eN + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto av
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	bm = cc
	eQ = b + 96
	eR = 2
	aT = cb
	goto bQ
bR:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto bS
	}
	cd = 0
	d9 = Q
	ea = 1006
	eb = cd
	ec = cd
	ed = e0
	ee = cd
	ef = cd
	goto ap
bT:
	lv = m.Env.PyObject_GetAttr(m, l0, e6)
	a = m.M
	ap = lv
	goto bU
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[151])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G15
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn9201(m, bn, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dc
	if dc != 0 {
		bZ = dc
		goto ad
	}
	dd = ap
	de = db
	df = ce
	goto Z
bH:
	lD = m.Env.PyObject_GetAttr(m, l0, fa)
	a = m.M
	N = lD
	goto bI
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cf = m.Env.PyObject_VectorcallMethod(m, lH, b+96, int32(-2147483646), int32(0))
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto ax
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ax:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	if cf == B {
		I = B
		S = B
		T = fc
		U = B
		V = B
		W = B
		X = B
		Y = B
		Z = B
		aa = B
		ab = B
		ac = B
		J = B
		goto b
	}
	lI = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[153])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if fo == 0 {
		goto bY
	}
	lK = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	cg = lK
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	fp = 0
	if cg != 0 {
		goto b0
	}
	dk = 1011
	dl = fp
ay:
	bp = 0
	eg = bp
	bS = cf
	eh = dk
	ei = dl
	ej = bp
	ek = bp
	el = bp
	em = bp
	goto E
bL:
	dg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fh = dg
b2:
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fi
	if fi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto F
b1:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto F
	}
	fh = fg
	goto b2
bY:
	lL = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	cg = lL
	goto bZ
b3:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af != 0 {
		goto b4
	}
	ch = 0
	eg = di
	bS = cf
	eh = 1010
	ei = dh
	ej = ch
	ek = ch
	el = ch
	em = ch
	goto E
b0:
	lM = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[154])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fr == 0 {
		goto b5
	}
	lO = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, l0, fq)
	a = m.M
	K = lO
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	fs = 1012
	if K == 0 {
		dk = fs
		dl = fp
		goto ay
	}
	ft = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ft {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ft + 1
b7:
	fu = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	dh = 0
	di = m.Env.PyObject_VectorcallMethod(m, lR, b+96, int32(-2147483646), dh)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fv {
		goto H
	}
	dj = fv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		fx = dj
		goto b8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto H
	}
	fx = fw
b8:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if di != 0 {
		goto b3
	}
	dk = fs
	dl = dh
	goto ay
b5:
	lP = m.Env.PyObject_GetAttr(m, l0, fq)
	a = m.M
	K = lP
	goto b6
b4:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cf
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fz
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[156])))
	e = m.Env.PyNumber_Remainder(m, lT, af)
	a = m.M
	if e == 0 {
		fA = 0
		ay = fz
		az = 1009
		aA = fA
		aB = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto az
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		ay = 0
		az = 1013
		aA = e
		aB = fD
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
b9:
	lU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lU))) = e
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fF
	lV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[157])))
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fH == fF {
		goto ca
	}
	lX = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	w = lX
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	bq = 1014
	ci = 0
	if w == ci {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	lZ = m.G5
	if w != lZ {
		goto cc
	}
	fI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 19215
	l1 = m.G4
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = m.Env.PyErr_Format(m, l2, fI+98657, b)
	a = m.M
	ay = d
	az = bq
	aA = e
	aB = ci
	goto c
ca:
	lY = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	w = lY
	goto cb
cc:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l4 = m.G23
	l5 = m.G1
	if fJ == l4 {
		goto cd
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[158])))
	l6 = m.G18
	if fJ != l6 {
		goto ce
	}
cd:
	fL = m.Env.PyDict_Size(m, w)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(w)))
	if fM <= 1073741823 {
		goto cf
	}
	br = w
	do = fL
	dp = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	C = br
	fT = do
	fU = dp
cg:
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fV {
		goto aB
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fW
	if fW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	dq = b + 100
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	f = aD
	l = aD
	r = aD
	x = aD
ch:
	cl = 0
	ma = Fn9082(m, C, fT, b+116, b+120, b+124, fU)
	a = m.M
	switch ma + 1 {
	case 0:
		I = C
		S = d
		T = bq
		U = e
		V = f
		W = l
		X = cl
		Y = r
		Z = x
		aa = aD
		ab = cl
		ac = cl
		J = cl
		goto b
	case 1:
		goto ci
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto I
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto I
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fZ {
		goto J
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f0
	if f0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	f1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f1 + 1
cj:
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	A = m.Env.PyObject_VectorcallMethod(m, mc, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	f3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f3 {
		goto aC
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f4
	if f4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if A != 0 {
		goto ck
	}
	cX = C
	cY = d
	cZ = 1015
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = r
	c5 = z
	c6 = 0
	goto n
aD:
	C = aC
	fT = 0
	fU = fO
	goto cg
ce:
	if fK == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fO = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fK, b+96, int32(-2147483647), fO)
	a = m.M
	if aC != 0 {
		goto cm
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	ay = d
	az = bq
	aA = e
	aB = fP
	goto c
cf:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM + fN
	br = w
	do = fL
	dp = fN
	goto aA
j:
	br = cj
	do = ck
	dp = 0
	goto aA
cl:
	l9 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	cj = l9
	ck = 0
	goto j
cm:
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	l7 = m.G16
	if fQ == l7 {
		goto aD
	}
	l8 = m.G22
	if fQ == l8 {
		goto aD
	}
	dm = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	dn = 0
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		cj = dm
		ck = dn
		goto j
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		cj = dm
		ck = dn
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cj = dm
	ck = dn
	goto j
K:
	oI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oJ = m.G32
	if oI == oJ {
		goto cn
	}
	bN = aj
	i4 = 0
	i5 = -2147483647
	i6 = dq
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i4
	i7 = 0
	oK = Fn9083(m, bN, i6, i5, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oK
	cR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cR == i7 {
		goto L
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < i8 {
		goto L
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = i9
	if i9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ja {
		goto aE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jb
	if jb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aE:
	cS = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		goto cp
	}
	jc = 0
	kq = cS
	kr = jc
	ks = jc
	goto ai
cq:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto cr
	}
	oF = m.G8
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iY, oG)
	a = m.M
	if oH == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	iZ = Fn9102(m, d1)
	a = m.M
	if iZ == 0 {
		goto ah
	}
	aj = iZ
	goto K
aF:
	cX = C
	cY = d
	cZ = 1016
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = A
	c5 = z
	c6 = 0
	goto n
aG:
	D = m.Env.PyUnicode_AsLatin1String(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto aF
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	if l == 0 {
		goto M
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iU {
		goto M
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iV
	if iV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	iW = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[143])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[160])))
	oE = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, oD, d1, oE)
	a = m.M
	if bM == d0 {
		goto cq
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iX {
		aj = bM
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = iX + 1
	aj = bM
	goto K
ci:
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ga = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[161])))
	mh = Fn9217(m, d, mg)
	a = m.M
	if mh != -1 {
		goto cs
	}
	b3 = d
	b4 = 1022
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = ga
	goto g
ck:
	if r == 0 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	md = *(*int32)(unsafe.Add(a, uint32(z)+4))
	me = m.G15
	if md != me {
		goto ct
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	bL = z
	goto aG
ct:
	dr = m.Env.PyObject_Str(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dr
	if dr != 0 {
		bL = dr
		goto aG
	}
	goto aF
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gb {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb + 1
cv:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[162])))
	aV = m.Env.PyBytes_Join(m, mj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	gc = 1026
	if aV == 0 {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ga
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn9066(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	gd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	if cn == gf {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ds
		goto g
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aK:
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gk + 1
cw:
	mm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[164])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gm == 0 {
		goto cx
	}
	mo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l0, gl)
	a = m.M
	aE = mo
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	gn = 0
	if aE == gn {
		goto aM
	}
	mq = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[165])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gq == 0 {
		goto cz
	}
	ms = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l0, gp)
	a = m.M
	aF = ms
cA:
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mu = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[166])))
	if aG == 0 {
		gy = aF
		goto cB
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gr + 1
cC:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[167])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn9066(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aP:
	if j != 0 {
		goto cD
	}
	gy = 0
cB:
	d9 = gy
	ea = 1029
	eb = e
	ec = f
	ed = l
	ee = r
	ef = x
	goto ap
cx:
	mp = m.Env.PyObject_GetAttr(m, l0, gl)
	a = m.M
	aE = mp
	goto cy
aM:
	b3 = gn
	b4 = 1029
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = 0
	goto g
cz:
	mt = m.Env.PyObject_GetAttr(m, l0, gp)
	a = m.M
	aF = mt
	goto cA
cD:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gz {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gz + 1
cE:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[168])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn9066(m, j)
	a = m.M
	if h != 0 {
		goto cF
	}
	gB = 0
	bH = gB
	bI = gB
k:
	iH = bH
	iI = 0
	iJ = bI
cG:
	dZ = 0
	s = iH
	t = iI
	u = 1031
	n = f
	o = dZ
	p = dZ
	q = dZ
	v = iJ
a:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn9066(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9066(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn9066(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9066(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9066(m, v)
	a = m.M
	Fn9209(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn9200(m, bJ, b+92, b+88, b+84)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iK {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iK + 1
cH:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[169])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn9066(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if cP == bK {
		goto cI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iL {
		goto aQ
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iM
	if iM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aQ:
	or = *(*int32)(unsafe.Add(a, uint32(b)+80))
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9098(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9112(m, bJ, ou, ov, ow)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ep = aO
	eq = u
	er = e
	es = n
	et = l
	eu = o
	ev = r
	ew = x
	ex = j
	ey = p
	ez = q
	goto C
aR:
	ep = iN
	eq = 1044
	er = e
	es = iO
	et = l
	eu = iP
	ev = r
	ew = x
	ex = j
	ey = iQ
	ez = iR
	goto C
cF:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mz = m.G16
	if gC == mz {
		goto cJ
	}
	mA = m.G22
	if gC != mA {
		goto cK
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gD != 3 {
		bs = gD
		goto aS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gF {
		dt = gE
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gF + 1
	mB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = mB
cL:
	cp = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		gH = dt
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gG + 1
	mC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gH = mC
cM:
	du = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(du)))
	if gI <= 1073741823 {
		gP = gI
		gQ = co
		gR = cp
		dx = du
		goto aT
	}
	bt = co
	bu = cp
	bv = du
aU:
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		i = bt
		c = bu
		g = bv
		goto O
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		i = bt
		c = bu
		g = bv
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = bt
	c = bu
	g = bv
O:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	bx = 1033
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[170])))
	R = Fn9080(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[171])))
	mT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g1 == 0 {
		goto cN
	}
	mU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, j, g0)
	a = m.M
	aH = mU
cO:
	if aH != 0 {
		goto cP
	}
	s = bw
	t = R
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = 0
	goto a
Q:
	iH = dX
	iI = dY
	iJ = dy
	goto cG
R:
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		goto aV
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	oi = Fn9103(m)
	a = m.M
	if oi != 0 {
		dX = dW
		dY = cO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	oj = m.G1
	ok = m.G39
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+49410, b+48)
	a = m.M
	dX = dW
	dY = cO
	goto Q
cK:
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E != 0 {
		goto cQ
	}
	bH = h
	bI = 0
	goto k
aT:
	*(*int32)(unsafe.Add(a, uint32(dx))) = gP + 1
	bt = gQ
	bu = gR
	bv = dx
	goto aU
cR:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gM {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM + 1
cS:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gN + 1
cT:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= gO {
		bt = cq
		bu = cr
		bv = dw
		goto aU
	}
	gP = gO
	gQ = cq
	gR = cr
	dx = dw
	goto aT
aS:
	if bs < 4 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	mD = m.G1
	mE = m.G39
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+98481, b+16)
	a = m.M
	bH = h
	bI = 0
	goto k
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gJ == 3 {
		goto cR
	}
	bs = gJ
	goto aS
cU:
	dv = 0
	if bs < dv {
		bH = h
		bI = dv
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	gK = m.G1
	if bs == 1 {
		goto cV
	}
	gL = 26280
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK + gL
	mH = m.G39
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gK+49410, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 99017
	goto cW
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gU {
		goto aW
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gV
	if gV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	dy = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if dy == 0 {
		gW = 0
		dU = mK + 26280
		dV = gW
		cO = gW
		goto R
	}
	mM = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ct == 0 {
		dU = mM + 99017
		dV = 1
		cO = 0
		goto R
	}
	dz = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	mN = m.G1
	if dz == 0 {
		dU = mN + 26280
		dV = 2
		cO = ct
		goto R
	}
	gX = 0
	mO = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mP = Fn9197(m, mO, 3)
	a = m.M
	if mP < gX {
		dX = gX
		dY = ct
		goto Q
	}
	gY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i = dy
	c = ct
	g = dz
	goto O
P:
	iE = 0
	s = dR
	t = iE
	u = dS
	n = dT
	o = i
	p = c
	q = g
	v = iE
	goto a
cN:
	mV = m.Env.PyObject_GetAttr(m, j, g0)
	a = m.M
	aH = mV
	goto cO
cP:
	mW = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[172])))
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if g3 == 0 {
		goto cX
	}
	mY = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, l0, g2)
	a = m.M
	aI = mY
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	if aI == 0 {
		s = bw
		t = R
		u = bx
		n = f
		o = i
		p = c
		q = g
		v = aH
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cZ
	}
	cu = -2147483646
	cv = dq
	aJ = R
	bz = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	g8 = 0
	aK = Fn9083(m, aJ, cv, cu, g8)
	a = m.M
	Fn9066(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto aY
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hb {
		goto aZ
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hc
	if hc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aZ:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		goto a0
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hf
	if hf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	if aK == 0 {
		at = bx
		au = f
		av = hd
		goto d
	}
	m2 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[173])))
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(m3)+76))
	if hh == 0 {
		goto c0
	}
	m4 = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l0, hg, aK)
	a = m.M
	hi = m4
c1:
	hj = 0
	if hj <= hi {
		goto c2
	}
	s = aK
	t = 0
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = hj
	goto a
cX:
	mZ = m.Env.PyObject_GetAttr(m, l0, g2)
	a = m.M
	aI = mZ
	goto cY
cZ:
	aW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	by = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < g4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = g4 + 1
c3:
	g5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g5 + 1
c4:
	dA = 3
	dB = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	cu = dA
	cv = dB
	aJ = by
	bz = aW
	goto S
d:
	iD = 0
	s = iD
	t = iD
	u = at
	n = au
	o = i
	p = c
	q = g
	v = av
	goto a
c0:
	m5 = m.Env.PyObject_SetAttr(m, l0, hg, aK)
	a = m.M
	hi = m5
	goto c1
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hk {
		goto a1
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hl
	if hl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	m6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[174])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hn == 0 {
		goto c5
	}
	m8 = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l0, hm)
	a = m.M
	aL = m8
c6:
	ho = 1035
	if aL != 0 {
		goto c7
	}
	at = ho
	au = f
	av = 0
	goto d
c5:
	m9 = m.Env.PyObject_GetAttr(m, l0, hm)
	a = m.M
	aL = m9
	goto c6
c7:
	hp = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[175])))
	hq = Fn9228(m, aL, nb)
	a = m.M
	if !(hp <= hq) {
		s = aL
		t = 0
		u = ho
		n = f
		o = i
		p = c
		q = g
		v = hp
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto a2
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	if hq == 0 {
		k = f
		goto l
	}
	nc = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[173])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if hu == 0 {
		goto c8
	}
	ne = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, l0, ht)
	a = m.M
	F = ne
c9:
	cw = 0
	cx = 1036
	if F == cw {
		at = cx
		au = f
		av = cw
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ng = m.G22
	if hv == ng {
		goto da
	}
	nh = m.G16
	if hv != nh {
		goto db
	}
da:
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if hw <= 1073741823 {
		goto dc
	}
	G = F
	bA = 0
	cC = 0
T:
	aq = f
	ag = cC
U:
	if bA != 0 {
		goto dd
	}
	nk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nl = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if nk != nl {
		goto de
	}
	if hB <= ag {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(nm+ag<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hC < 1073741824 {
		hE = hC
		dF = dD
		goto a3
	}
	dG = dD
a4:
	ah = dG
	cD = ag + 1
df:
	Fn9066(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hJ {
		dH = ah
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ + 1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = nq
dg:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[176])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn9066(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn9083(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn9066(m, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto a6
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a6:
	if cE == 0 {
		goto a5
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hP {
		aq = ah
		ag = cD
		goto U
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hQ
	if hQ != 0 {
		aq = ah
		ag = cD
		goto U
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	aq = ah
	ag = cD
	goto U
a5:
	s = 0
	t = G
	u = 1037
	n = ah
	o = i
	p = c
	q = g
	v = bB
	goto a
V:
	s = 0
	t = dN
	u = dO
	n = dP
	o = i
	p = c
	q = g
	v = dQ
	goto a
l:
	cF = 0
	cG = 1039
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[179])))
	ar = Fn9080(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[180])))
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hS == 0 {
		goto dh
	}
	nz = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ar, hR)
	a = m.M
	ai = nz
di:
	if ai == 0 {
		dN = ar
		dO = cG
		dP = k
		dQ = cF
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	nB = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[181])))
	nC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hW == 0 {
		goto dj
	}
	nD = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ai, hV)
	a = m.M
	aM = nD
dk:
	if aM != 0 {
		goto dl
	}
	s = ai
	t = 0
	u = cG
	n = k
	o = i
	p = c
	q = g
	v = cF
	goto a
c8:
	nf = m.Env.PyObject_GetAttr(m, l0, ht)
	a = m.M
	F = nf
	goto c9
a8:
	if 1073741823 < dC {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	hA = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hA
	if hA != 0 {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = cz
	bA = cA
	cC = cB
	goto T
db:
	cy = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if cy != 0 {
		goto dm
	}
	s = F
	t = 0
	u = cx
	n = f
	o = i
	p = c
	q = g
	v = cw
	goto a
dc:
	hx = hw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	hy = 0
	dC = hx
	cz = F
	cA = hy
	cB = hy
	goto a8
dm:
	ni = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ni)+112))
	if hz == 0 {
		s = F
		t = cy
		u = cx
		n = f
		o = i
		p = c
		q = g
		v = cw
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(F)))
	dC = nj
	cz = cy
	cA = hz
	cB = -1
	goto a8
m:
	hH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hH {
		k = aq
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hI
	if hI != 0 {
		k = aq
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = aq
	goto l
dd:
	hF = m.T0[bA].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if hF != 0 {
		ah = hF
		cD = ag
		goto df
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto m
	}
	nn = m.G37
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn9127(m, hG, no)
	a = m.M
	if np != 0 {
		goto dn
	}
	dN = G
	dO = cx
	dP = aq
	dQ = 0
	goto V
a3:
	*(*int32)(unsafe.Add(a, uint32(dF))) = hE + 1
	dG = dF
	goto a4
de:
	if hB <= ag {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(G+16+ag<<2)))
	hD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hD {
		dG = dE
		goto a4
	}
	hE = hD
	dF = dE
	goto a3
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
dh:
	nA = m.Env.PyObject_GetAttr(m, ar, hR)
	a = m.M
	ai = nA
	goto di
dj:
	nE = m.Env.PyObject_GetAttr(m, ai, hV)
	a = m.M
	aM = nE
	goto dk
dl:
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a9:
	hZ = 0
	h0 = Fn9235(m, c, aM)
	a = m.M
	if h0 < hZ {
		dN = aM
		dO = cG
		dP = k
		dQ = hZ
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ba:
	if h0 == 0 {
		goto do
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
dp:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[169])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn9066(m, l0)
	a = m.M
	if cH != 0 {
		goto dq
	}
	dR = bD
	dS = 1040
	dT = k
	goto P
W:
	nV = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[182])))
	nW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if ig == 0 {
		goto dr
	}
	nX = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, g, ie)
	a = m.M
	aN = nX
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	as = 1041
	if aN != 0 {
		goto dt
	}
	s = bD
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
do:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h7 + 1
du:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[169])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn9066(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	if cJ == bE {
		iN = bE
		iO = k
		iP = i
		iQ = c
		iR = g
		goto aR
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < h8 {
		goto bb
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = h9
	if h9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	ia = 0
	ib = m.G5
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < ic {
		eA = ib
		bb = ia
		bc = e
		bd = k
		be = l
		bf = i
		bg = r
		bh = x
		bi = j
		bj = c
		bk = g
		goto aa
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = ic + 1
	eA = id
	bb = ia
	bc = e
	bd = k
	be = l
	bf = i
	bg = r
	bh = x
	bi = j
	bj = c
	bk = g
	goto aa
dq:
	h4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < h4 {
		goto bc
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = h5
	if h5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bc:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nH = m.G15
	if dI != nH {
		goto dv
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		L = c
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
	L = c
	goto W
dv:
	nI = m.G11
	if dI != nI {
		goto dw
	}
	nJ = m.G11
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+44))
	nL = m.T0[nK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cI = nL
bd:
	if cI != 0 {
		L = cI
		goto W
	}
	dR = bD
	dS = 1041
	dT = k
	goto P
dw:
	nM = m.G12
	if dI == nM {
		nN = m.G12
		nO = *(*int32)(unsafe.Add(a, uint32(nN)+44))
		nP = m.T0[nO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		cI = nP
		goto bd
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[151])))
	nS = m.Env.PyObject_Format(m, c, nR)
	a = m.M
	cI = nS
	goto bd
dr:
	nY = m.Env.PyObject_GetAttr(m, g, ie)
	a = m.M
	aN = nY
	goto ds
dt:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	cK = 0
	H = Fn9083(m, aN, b+96|4, -2147483648, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	if H == 0 {
		s = cK
		t = 0
		u = as
		n = k
		o = i
		p = c
		q = g
		v = L
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
be:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nZ = m.G15
	if dJ != nZ {
		goto dx
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		ik = dK
		goto dy
	}
	ij = dK + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ij
	ik = ij
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	cL = H
	dL = ik
dz:
	if 1073741823 < dL {
		goto bf
	}
	il = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = il
	if il != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	im = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	in = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	oe = *(*int32)(unsafe.Add(a, uint32(L)+8))
	of = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	io = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	ip = 25
	iq = 31
	ir = 2
	is = 7
	it = Fn9202(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = it
	if it != 0 {
		goto dA
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dx:
	n0 = m.G11
	if dJ != n0 {
		goto dB
	}
	n1 = m.G11
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+44))
	n3 = m.T0[n2].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bF = n3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	if bF != 0 {
		goto dC
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dB:
	n4 = m.G12
	if dJ == n4 {
		n5 = m.G12
		n6 = *(*int32)(unsafe.Add(a, uint32(n5)+44))
		n7 = m.T0[n6].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		bF = n7
		goto bg
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[151])))
	oa = m.Env.PyObject_Format(m, H, n9)
	a = m.M
	bF = oa
	goto bg
dC:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	cL = bF
	dL = ob
	goto dz
dA:
	iu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iu {
		goto bh
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iv
	if iv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iw = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iw {
		goto bi
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ix
	if ix != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	og = m.G74
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	bG = Fn9083(m, oh, b+68, -2147483647, cM)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iy {
		goto bj
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iz
	if iz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bj:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iA
	if bG == iA {
		at = as
		au = k
		av = cM
		goto d
	}
	aX = 0
	Fn9136(m, bG, aX, aX, aX)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iB {
		at = as
		au = k
		av = aX
		goto d
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iC
	if iC != 0 {
		at = as
		au = k
		av = aX
		goto d
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	at = as
	au = k
	av = aX
	goto d
cI:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9098(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9066(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9066(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9066(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	iN = bK
	iO = n
	iP = o
	iQ = p
	iR = q
	goto aR
cn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i0 + 1
dD:
	i1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < i1 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = i1 + 1
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bk
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	bN = d2
	i4 = cQ
	i5 = 2
	i6 = b + 96
	goto co
cp:
	oL = m.G33
	if ak == oL {
		goto bl
	}
	oM = m.G34
	if ak == oM {
		goto bl
	}
	oN = m.G5
	if ak != oN {
		goto dF
	}
bl:
	oO = m.G33
	jg = base.B2i32(ak == oO)
dG:
	jh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jh {
		goto bm
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ji
	if ji != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if jg != 0 {
		goto dH
	}
	oP = m.G1
	bO = m.Env.PyObject_Repr(m, A)
	a = m.M
	if bO != 0 {
		goto dI
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jj
	bX = 1018
	bY = jj
	goto h
dF:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if jd <= je {
		jg = je
		goto dG
	}
	jf = 0
	kq = jf
	kr = jf
	ks = jd
	goto ai
dH:
	jk = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[143])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[185])))
	oU = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oT, d4, oU)
	a = m.M
	if bP == 0 {
		goto dJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jl {
		al = bP
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jl + 1
	al = bP
bn:
	oY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oZ = m.G32
	if oY == oZ {
		goto dK
	}
	bQ = al
	aZ = 0
	js = -2147483647
	jt = dq
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ju = 0
	o0 = Fn9083(m, bQ, jt, js, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o0
	if aZ == ju {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jv {
		goto X
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jw
	if jw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	jx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jx {
		goto bo
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jy
	if jy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bo:
	bR = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		goto dM
	}
	jz = 0
	j7 = bR
	j8 = jz
	j9 = jz
	goto an
dI:
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[151])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G15
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn9201(m, bO, oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if d3 != 0 {
		bT = d3
		goto aj
	}
	a7 = 1018
	a8 = cS
	goto f
dJ:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto dN
	}
	oV = m.G8
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, jm, oW)
	a = m.M
	if oX == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	jn = Fn9102(m, d4)
	a = m.M
	if jn == 0 {
		goto am
	}
	al = jn
	goto bn
dK:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jo {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jo + 1
dO:
	jp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = jp + 1
dP:
	jq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jq {
		goto bp
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jr
	if jr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	bQ = d5
	aZ = d6
	js = 2
	jt = b + 96
	goto dL
dM:
	o1 = m.G33
	if am == o1 {
		goto bq
	}
	o2 = m.G34
	if am == o2 {
		goto bq
	}
	o3 = m.G5
	if am != o3 {
		goto dQ
	}
bq:
	o4 = m.G33
	jD = base.B2i32(am == o4)
dR:
	jE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jE {
		goto br
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jF
	if jF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
br:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jG
	if jD == jG {
		goto dS
	}
	o5 = m.G1
	aP = 1020
	cT = m.Env.PyObject_Repr(m, D)
	a = m.M
	if cT == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[151])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G15
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn9201(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[186])))
	a1 = m.Env.PyUnicode_Concat(m, pa, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto dU
	}
	d7 = 0
	I = C
	S = d
	T = aP
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = d7
	ab = d7
	ac = d7
	J = a0
	goto b
dQ:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if jA <= jB {
		jD = jB
		goto dR
	}
	jC = 0
	j7 = jC
	j8 = jC
	j9 = jA
	goto an
dS:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jP {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jP + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = A
	jQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jQ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jQ + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = D
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[187])))
	an = m.Env.PyNumber_Remainder(m, pe, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an == 0 {
		goto D
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jR {
		goto bs
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jS
	if jS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT <= cU {
		goto bt
	}
	if cU <= jT>>1 {
		goto bt
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = jU + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cU + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cU<<2))) = an
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bu
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = y
	l = D
	r = A
	x = z
	goto ch
dU:
	jI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jI {
		goto bv
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jJ
	if jJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	pb = m.G39
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	a2 = Fn9083(m, pc, b+100, -2147483647, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	jK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jK {
		goto bw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jL
	if jL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jM
	if a2 == jM {
		bX = aP
		bY = d8
		goto h
	}
	a3 = 0
	Fn9136(m, a2, a3, a3, a3)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jN {
		bW = aP
		a6 = a3
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jO
	if jO != 0 {
		bW = aP
		a6 = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bX = aP
	bY = a3
	goto h
bt:
	pg = m.Env.PyList_Append(m, d, an)
	a = m.M
	if pg == -1 {
		goto D
	}
	goto dY
bE:
	ba = 0
	Fn9136(m, b2, ba, ba, ba)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kB {
		aQ = b0
		aR = ba
		goto e
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kC
	if kC != 0 {
		aQ = b0
		aR = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aQ = b0
	aR = ba
	goto e
}
