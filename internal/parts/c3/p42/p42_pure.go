//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p41"
	"unsafe"
)

func Fn4663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, ke, b, au, co, cp, dJ, cq, dK, cr, dL, cs, dM, ct, dN, cu int32
	var dO, cv, dP, cw, dQ, cx, dR, kf, dS, kg, kh, ki, cy, dT, kj, kk int32
	var cz, dU, dV, kl, bu, dW, bv, dX, km, dY, kn, dZ, bw, d0, ko, d1 int32
	var kp, d2, bx, d3, kq, d4, kr, d5, by, d6, ks, d7, kt, d8, bz, ku int32
	var cA, kv, cB, d9, cC, ea, cD, eb, cE, ec, cF, ed, cG, ee, cH, ef int32
	var cI, eg, cJ, eh, kw, kx, cK, ei, ky, kz, cL, ej, ek, kA, bA, el int32
	var cM, em, kB, en, kC, eo, cN, ep, kD, eq, kE, er, cO, es, kF, et int32
	var kG, eu, cP, ev, kH, ew, kI, ex, av, kJ, ey, ez, kK, kL, kM, aa int32
	var ab, B, x, ac, i, d, kN, aj, eA, bB, eB, kO, eC, eD, ak, kP int32
	var kQ, eE, eF, eG, eH, eI, eJ, c, eK, eL, eM, kR, eN, cQ, eO, eP int32
	var kS, cR, kT, aw, eQ, eR, kU, kV, kW, eS, D, kX, kY, kZ, k0, eT int32
	var eU, eV, eW, eX, k1, ax, k2, cS, k3, k4, k5, k6, eY, O, k7, k8 int32
	var k9, la, lb, cT, eZ, e0, e1, e2, e3, cU, e4, e5, lc, cV, ld, ay int32
	var e6, e7, le, lf, lg, e8, E, lh, li, lj, lk, e9, fa, fb, fc, fd int32
	var ll, az, lm, cW, ln, lo, lp, lq, fe, P, lr, ls, lt, lu, lv, cX int32
	var ff, fg, fh, fi, fj, cY, fk, fl, lw, cZ, lx, aA, fm, fn, ly, lz int32
	var lA, fo, F, lB, lC, lD, lE, fp, fq, fr, fs, ft, lF, ad, lG, c0 int32
	var lH, lI, lJ, lK, fu, Q, lL, lM, lN, lO, lP, c1, fv, fw, fx, fy int32
	var lQ, lR, aB, lS, fz, fA, lT, c2, lU, aC, fB, fC, lV, lW, lX, fD int32
	var G, lY, lZ, l4, l5, fE, fF, fG, fH, fI, l6, ae, l7, c3, l8, l9 int32
	var ma, mb, fJ, R, mc, md, me, mf, mg, c4, fK, fL, fM, fN, mh, mi int32
	var aD, mj, fO, mk, al, fP, ml, mm, fQ, Y, fR, fS, fT, mn, mo, fU int32
	var mp, mq, mr, ms, aE, c5, mt, mu, aF, fV, fW, bC, am, fX, fY, bD int32
	var bE, bF, fZ, bG, y, z, A, af, aG, aH, aI, mv, f, aJ, mw, mx int32
	var e, an, my, mz, mA, mB, f0, f1, f2, mC, mD, f3, f4, f5, f6, bH int32
	var mE, c6, f7, mF, mG, j, mH, mI, ao, bI, h, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, mJ, c7, mK, aK, gh, gi, mL, mM, mN, gj, L, mO int32
	var gk, mP, gl, mQ, mR, H, bJ, gm, gn, mS, mT, aL, g, gp, c8, gq int32
	var gr, gs, mU, mV, mW, mX, gt, gu, c9, da, gv, gw, gx, mY, db, mZ int32
	var aM, gy, gz, m0, m1, m2, gA, S, m3, gB, m4, gC, m5, m6, I, gD int32
	var gE, gF, gG, gH, gI, gJ, dc, gK, gL, gM, m7, m8, dd, N, gN, de int32
	var gO, gP, gQ, m9, na, nb, nc, gR, gS, gT, gU, nd, gV, gW, ne, nf int32
	var gX, bK, gY, gZ, g0, g1, ng, nh, ni, nj, g2, g3, g4, g5, nk, df int32
	var nl, aN, g6, g7, nm, nn, no, g8, T, np, g9, nq, ha, nr, ns, U int32
	var dg, hb, hc, nt, nu, dh, di, hd, he, hf, hg, aO, ap, hh, hi, hj int32
	var bL, hk, hl, hm, hn, dj, ho, hp, nv, hq, hr, nw, nx, hs, bM, ht int32
	var hu, hv, hw, hx, ny, dk, nz, aP, hy, hz, nA, nB, nC, hA, V, nD int32
	var nE, dl, dm, hB, hC, hD, hE, aQ, aq, hF, hG, nF, hH, hI, hJ, hK int32
	var hL, hM, bN, hN, nG, dn, nH, aR, hO, hP, nI, nJ, nK, hQ, W, nL int32
	var nM, do, dp, hR, hS, hT, hU, aS, ar, hV, hW, nN, hX, hY, hZ, h0 int32
	var h1, h2, dq, aT, nO, nP, nQ, nR, C, h3, nS, nT, nU, nV, h4, h5 int32
	var h6, h7, h8, nW, nX, aU, h9, nY, nZ, k, ia, ib, ic, id, ie, n0 int32
	var n1, n2, Z, n3, ig, n4, ih, n5, n6, J, ii, ij, ik, n7, n8, bO int32
	var il, dr, im, in, io, ip, iq, ag, ir, n9, ah, is, oa, ob, bP, it int32
	var iu, iv, iw, ix, aV, iy, iz, oc, od, bQ, iA, iB, iC, iD, oe, of int32
	var og, oh, oi, oj, as, iE, iF, iG, iH, ok, ol, bR, iI, iJ, iK, iL int32
	var bS, bT, bU, om, iM, on, ds, oo, aW, iN, iO, op, oq, or, iP, os int32
	var ot, ou, ov, at, ow, ox, X, oy, iQ, oz, iR, oA, oB, K, iS, iT int32
	var iU, oC, oD, bV, iV, dt, iW, iX, iY, iZ, i0, ai, i1, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, i2, i3, du, i4, dv, i5, bW, bX, bY int32
	var bZ, b0, b1, i6, i7, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dw int32
	var dx, i8, i9, ja, dy, dz, jb, bh, bi, dA, b2, dB, dC, dD, dE, dF int32
	var dG, jc, jd, je, jf, jg, l, n, o, p, q, r, s, t, u, v int32
	var w, jh, bj, bk, bl, b3, bm, bn, bo, bp, bq, br, bs, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b4, jC, jD, b5, jE, jF, b6, jG, jH, b7, jI, jJ, b8, jK, jL int32
	var b9, jM, jN, ca, jO, jP, cb, jQ, jR, cc, jS, jT, jU, cd, oE, oF int32
	var oG, ce, jV, jW, cf, jX, jY, cg, jZ, j0, ch, j1, j2, ci, j3, j4 int32
	var cj, j5, j6, ck, j7, j8, cl, j9, ka, cm, kb, kc, kd, bt int32
	var cn, oH, oI, oJ, oK, oL, dH int64
	_, _, _, _, _ = kJ, kM, kP, ms, oG
	dI = 0
	ke = m.G0
	b = ke - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	au = m.G1
	oH = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oL
	if l3 == dI {
		goto aj
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto t
	}
	if co == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8:
		goto as
	case 9:
		goto bZ
	default:
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 42516
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 21592
	kJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto b1
	}
	ey = av + 4913
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	if l2 < 2 {
		goto b3
	}
	ez = 9
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	kK = m.G15
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, av+102398, b)
	a = m.M
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cf == 0 {
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jX {
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jY
	if jY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto v
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j0
	if j0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ci == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cj == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cl == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
B:
	kd = m.G1
	Fn4423(m, kd+42509, 1003, kd+2220)
	a = m.M
	bt = 0
i:
	m.G0 = b + 192
	return bt
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ce == 0 {
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jV {
		goto h
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jW
	if jW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd + 42516
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd + 21592
	oE = m.G15
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cd+102398, b+48)
	a = m.M
	goto t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	eA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[7])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[8])))
	if eB < 1 {
		goto au
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if kO != 24 {
		goto au
	}
	eC = m.G1
	eD = eB + -1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[8]))) = eD
	ak = *(*int32)(unsafe.Add(a, uint32(eC+901380+eD<<2)+3180))
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak))) = dH
	kP = m.Env.PyObject_Init(m, ak, bB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
b7:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
b8:
	kR = m.G5
	if i != kR {
		goto b9
	}
	eN = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[12])))
	eO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= eO {
		f = cQ
		goto e
	}
	aG = eO
	aH = cQ
	aI = eN + 901968
j:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	mv = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = mv
e:
	aJ = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[13])))
	e = Fn4420(m, mx, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto ca
	}
	an = 0
	l = d
	n = an
	o = f
	p = c
	q = aJ
	r = an
	s = an
	t = 1033
	u = an
	v = an
	w = an
a:
	jh = m.G1
	Fn4423(m, jh+42509, t, jh+2220)
	a = m.M
	bj = l
	bk = n
	bl = o
	b3 = p
	bm = q
	bn = r
	bo = 0
	bp = s
	bq = u
	br = v
	bs = w
cb:
	if bl == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ji {
		goto C
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jj
	if jj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	if br == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jk {
		goto D
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jl
	if jl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	if bq == 0 {
		goto E
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jm {
		goto E
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jn
	if jn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jo {
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jp
	if jp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bk == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < js {
		goto H
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jt
	if jt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if bn == 0 {
		goto I
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ju {
		goto I
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jv
	if jv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bm == 0 {
		goto J
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jw {
		goto J
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jx
	if jx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jy {
		goto K
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jz
	if jz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 == 0 {
		goto L
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jC {
		goto L
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jD
	if jD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b5 == 0 {
		goto M
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jE {
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF
	if jF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b6 == 0 {
		goto N
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jG {
		goto N
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jH
	if jH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b7 == 0 {
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto O
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jJ
	if jJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto P
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jM {
		goto Q
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jN
	if jN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto R
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jO {
		goto R
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jP
	if jP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto S
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jQ {
		goto S
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jR
	if jR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bt = bo
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		bt = bo
		goto i
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		bt = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bt = bo
	goto i
aj:
	switch l2 + -2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto cc
	default:
		goto b0
	}
ak:
	kf = m.G1
	dS = 0
	kg = Fn4566(m, l3, l1+l2<<2, b+80, b+128, l2, co, kf+42516, dS)
	a = m.M
	if kg < dS {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kh != 0 {
		goto cd
	}
	ki = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[5])))
	dT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dT {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dT + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
cd:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if kj != 0 {
		goto cf
	}
	kk = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[6])))
	dU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dU + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
cf:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dV != 0 {
		bv = dV
		goto ch
	}
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[6])))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dW {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = bu
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX != 0 {
		bw = dX
		goto cj
	}
	km = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dY {
		goto ck
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = dY + 1
ck:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	bw = dZ
cj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d0 != 0 {
		bx = d0
		goto cl
	}
	ko = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < d1 {
		goto cm
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = d1 + 1
cm:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	bx = d2
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d3 != 0 {
		by = d3
		goto cn
	}
	kq = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < d4 {
		goto co
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = d4 + 1
co:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d5
	by = d5
cn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d6 != 0 {
		bz = d6
		goto cp
	}
	ks = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < d7 {
		goto cq
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = d7 + 1
cq:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	bz = d8
cp:
	if 1 < uint32(l2) {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ku == 0 {
		jU = l2
		goto at
	}
	cA = l2 + 1
	if cA == 2 {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+128+cA<<2)))
	if kv == 0 {
		jU = cA
		goto at
	}
	aa = bw
	ab = bx
	B = bv
	x = by
	ac = bz
	goto d
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dR + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	goto al
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dP {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dP + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	goto an
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dN {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dN + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	goto ao
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dM + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dL {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dL + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	goto ar
bZ:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	goto as
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eh {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eh + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	kw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kw != 0 {
		goto cC
	}
	kx = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[5])))
	ei = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ei {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ei + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
cC:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ky != 0 {
		goto cE
	}
	kz = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[6])))
	ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ej {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ej + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
cE:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ek != 0 {
		cM = ek
		goto cG
	}
	kA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[6])))
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	cM = bA
cG:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		cN = em
		goto cI
	}
	kB = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < en {
		goto cJ
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = en + 1
cJ:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	cN = eo
cI:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		cO = ep
		goto cK
	}
	kD = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < eq {
		goto cL
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = eq + 1
cL:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	cO = er
cK:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		cP = es
		goto cM
	}
	kF = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < et {
		goto cN
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = et + 1
cN:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	cP = eu
cM:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		aa = cN
		ab = cO
		B = cM
		x = cP
		ac = ev
		goto d
	}
	kH = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < ew {
		goto cO
	}
	kI = m.G5
	*(*int32)(unsafe.Add(a, uint32(kI))) = ew + 1
cO:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	aa = cN
	ab = cO
	B = cM
	x = cP
	ac = ex
	goto d
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ef {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ef + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cH
	goto aw
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ee {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ee + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	goto ax
az:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ed {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ed + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	goto ay
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ec {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ec + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	goto az
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eb + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	goto aA
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	goto aB
cc:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	goto aC
b1:
	ey = av + 5666
	goto b2
b3:
	ez = 2
	goto b4
aD:
	jc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	jf = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jf
	s = dD
	t = dE
	u = dF
	v = dG
	w = jf
	goto a
f:
	dA = 0
	l = d
	n = dA
	o = f
	p = c
	q = bh
	r = dA
	s = h
	t = bi
	u = j
	v = e
	w = dA
	goto a
aF:
	bh = 0
	bi = 1037
	goto f
T:
	jb = 0
	l = d
	n = g
	o = f
	p = c
	q = jb
	r = dy
	s = h
	t = dz
	u = j
	v = e
	w = jb
	goto a
aG:
	dy = ja
	dz = 1039
	goto T
aH:
	i9 = 0
	l = d
	n = g
	o = f
	p = c
	q = aL
	r = i9
	s = h
	t = 1039
	u = j
	v = e
	w = i9
	goto a
U:
	i8 = 0
	l = d
	n = g
	o = f
	p = c
	q = i8
	r = i8
	s = h
	t = dw
	u = j
	v = e
	w = dx
	goto a
aI:
	dy = dd
	dz = 1043
	goto T
g:
	l = bb
	n = a7
	o = a8
	p = c
	q = a9
	r = ba
	s = bc
	t = bd
	u = be
	v = bf
	w = bg
	goto a
aJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	a7 = g
	a8 = f
	a9 = bW
	ba = bX
	bb = bY
	bc = h
	bd = bZ
	be = j
	bf = e
	bg = b0
	goto g
V:
	i5 = 0
	l = d
	n = g
	o = f
	p = c
	q = dv
	r = i5
	s = h
	t = 1049
	u = j
	v = e
	w = i5
	goto a
W:
	i4 = 0
	l = d
	n = g
	o = f
	p = c
	q = du
	r = i4
	s = h
	t = 1050
	u = j
	v = e
	w = i4
	goto a
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i2 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i3
	if i3 != 0 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	l = d
	n = aY
	o = aZ
	p = c
	q = a0
	r = a1
	s = a2
	t = a3
	u = a4
	v = a5
	w = a6
	goto a
c:
	nv = m.G5
	if x == nv {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hq + 1
cW:
	hr = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	hs = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nx, b+80, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	if bM != 0 {
		goto cX
	}
	dy = hs
	dz = 1047
	goto T
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gK {
		goto aL
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gL
	if gL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gM + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, m8, b+80, int32(-2147483646), dd)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gN {
		goto Y
	}
	de = gN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		gP = de
		goto c0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO
c0:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gQ
	if gQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if N == 0 {
		ja = dd
		goto aG
	}
	m9 = m.G23
	if N == m9 {
		goto aM
	}
	na = m.G24
	if N == na {
		goto aM
	}
	nb = m.G5
	if N != nb {
		goto c1
	}
aM:
	nc = m.G23
	gS = base.B2i32(N == nc)
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	if gS != 0 {
		goto c
	}
	nd = m.G5
	if x == nd {
		goto l
	}
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	gW = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	gX = 0
	bK = m.Env.PyObject_VectorcallMethod(m, nf, b+80, int32(-2147483645), gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto aO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if bK != 0 {
		goto c4
	}
	dw = 1041
	dx = gX
	goto U
aP:
	dc = 0
	aX = gD
	aY = gE
	aZ = gF
	a0 = dc
	a1 = dc
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = dc
	goto X
c5:
	ge = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	gg = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[9])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[18])))
	mK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c7, mK)
	a = m.M
	if aK == 0 {
		goto c6
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		L = aK
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	L = aK
aR:
	mO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[19])))
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gl == 0 {
		goto c7
	}
	mQ = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, L, gk)
	a = m.M
	H = mQ
c8:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if H == 0 {
		goto c9
	}
	if 1073741823 < bJ {
		goto aS
	}
	gm = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gm
	if gm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	gn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gn {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gn + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, mT, b+80, int32(-2147483646), aL)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gp {
		goto Z
	}
	c8 = gp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		gr = c8
		goto db
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto Z
	}
	gr = gq
db:
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if g != 0 {
		goto dc
	}
	bh = aL
	bi = 1037
	goto f
aT:
	gd = 0
	gD = f8
	gE = gd
	gF = f9
	gG = gd
	gH = ga
	gI = gb
	gJ = gc
	goto aP
b:
	af = 0
	l = d
	n = af
	o = af
	p = y
	q = z
	r = af
	s = af
	t = A
	u = af
	v = af
	w = af
	goto a
au:
	kQ = *(*int32)(unsafe.Add(a, uint32(bB)+152))
	eE = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, bB, 0)
	a = m.M
	if eE != 0 {
		c = eE
		goto b5
	}
	eF = 1003
	eG = 0
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		y = eH
		z = eG
		A = eF
		goto b
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	y = eJ
	z = eG
	A = eF
	goto b
b9:
	eP = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[9])))
	cR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[10])))
	kT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cR, kT)
	a = m.M
	if aw == 0 {
		goto dd
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eQ {
		D = aw
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ + 1
	D = aw
aU:
	kX = m.G23
	if D == kX {
		goto aV
	}
	kY = m.G24
	if D == kY {
		goto aV
	}
	kZ = m.G5
	if D != kZ {
		goto de
	}
aV:
	k0 = m.G23
	eV = base.B2i32(D == k0)
df:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	if eV == 0 {
		goto aX
	}
	k1 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[5])))
	k2 = m.G5
	if ax == k2 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k3 = m.G22
	if cS == k3 {
		goto m
	}
	k4 = m.G25
	if cS != k4 {
		goto dg
	}
	if i != ax {
		goto m
	}
aY:
	e3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741824 <= e4 {
		f = cU
		goto e
	}
	aG = e4
	aH = cU
	aI = e3 + 903348
	goto j
aZ:
	y = c
	z = 0
	A = 1021
	goto b
dd:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dh
	}
	kU = m.G17
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eR, kV)
	a = m.M
	if kW == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eS = Fn4447(m, cR)
	a = m.M
	if eS == 0 {
		goto aZ
	}
	D = eS
	goto aU
n:
	y = c
	z = 0
	A = bG
	goto b
o:
	fZ = 0
	f8 = bD
	f9 = bE
	ga = bF
	gb = fZ
	gc = fZ
	goto aT
de:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		eV = eU
		goto df
	}
	bD = D
	bE = eT
	bF = 1021
	goto o
aX:
	e5 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[9])))
	cV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[11])))
	ld = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cV, ld)
	a = m.M
	if ay == 0 {
		goto di
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e6 {
		E = ay
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e6 + 1
	E = ay
a0:
	lh = m.G23
	if E == lh {
		goto a1
	}
	li = m.G24
	if E == li {
		goto a1
	}
	lj = m.G5
	if E != lj {
		goto dj
	}
a1:
	lk = m.G23
	fb = base.B2i32(E == lk)
dk:
	fc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	if fb == 0 {
		goto a3
	}
	ll = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[22])))
	lm = m.G5
	if az == lm {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G22
	if cW == ln {
		goto p
	}
	lo = m.G25
	if cW != lo {
		goto dl
	}
	if i != az {
		goto p
	}
a4:
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[23])))
	fk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741824 <= fk {
		f = cY
		goto e
	}
	aG = fk
	aH = cY
	aI = fj + 902876
	goto j
a5:
	if e2 == 0 {
		goto aX
	}
	goto aY
m:
	eY = 1021
	O = m.Env.PyObject_RichCompare(m, i, ax, int32(2))
	a = m.M
	if O == 0 {
		bG = eY
		goto n
	}
	k7 = m.G23
	if O == k7 {
		goto a6
	}
	k8 = m.G24
	if O == k8 {
		goto a6
	}
	k9 = m.G5
	if O != k9 {
		goto dm
	}
a6:
	la = m.G23
	cT = base.B2i32(O == la)
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto a7
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e1 = 0
	if cT < e1 {
		y = c
		z = e1
		A = eY
		goto b
	}
	e2 = cT
	goto a5
dg:
	k5 = m.G11
	if cS != k5 {
		goto m
	}
	if i == ax {
		goto aY
	}
	k6 = m.Env.PyUnicode_Equal(m, i, ax)
	a = m.M
	e2 = base.B2i32(k6 != 0)
	goto a5
dm:
	lb = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cT = lb
	goto dn
a8:
	y = c
	z = 0
	A = 1023
	goto b
di:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto do
	}
	le = m.G17
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, e7, lf)
	a = m.M
	if lg == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	e8 = Fn4447(m, cV)
	a = m.M
	if e8 == 0 {
		goto a8
	}
	E = e8
	goto a0
dj:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto dk
	}
	bD = E
	bE = e9
	bF = 1023
	goto o
a3:
	fl = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[9])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[24])))
	lx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cZ, lx)
	a = m.M
	if aA == 0 {
		goto dp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fm {
		F = aA
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fm + 1
	F = aA
a9:
	lB = m.G23
	if F == lB {
		goto ba
	}
	lC = m.G24
	if F == lC {
		goto ba
	}
	lD = m.G5
	if F != lD {
		goto dq
	}
ba:
	lE = m.G23
	fr = base.B2i32(F == lE)
dr:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		goto bb
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bb:
	if fr == 0 {
		goto bc
	}
	lF = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[25])))
	lG = m.G5
	if ad == lG {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = m.G22
	if c0 == lH {
		goto q
	}
	lI = m.G25
	if c0 != lI {
		goto ds
	}
	if i != ad {
		goto q
	}
	aB = ad
bd:
	lS = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= fz {
		f = aB
		goto e
	}
	aG = fz
	aH = aB
	aI = lS + 904060
	goto j
be:
	if fi == 0 {
		goto a3
	}
	goto a4
p:
	fe = 1023
	P = m.Env.PyObject_RichCompare(m, i, az, int32(2))
	a = m.M
	if P == 0 {
		bG = fe
		goto n
	}
	lr = m.G23
	if P == lr {
		goto bf
	}
	ls = m.G24
	if P == ls {
		goto bf
	}
	lt = m.G5
	if P != lt {
		goto dt
	}
bf:
	lu = m.G23
	cX = base.B2i32(P == lu)
du:
	ff = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ff {
		goto bg
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fg
	if fg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fh = 0
	if cX < fh {
		y = c
		z = fh
		A = fe
		goto b
	}
	fi = cX
	goto be
dl:
	lp = m.G11
	if cW != lp {
		goto p
	}
	if i == az {
		goto a4
	}
	lq = m.Env.PyUnicode_Equal(m, i, az)
	a = m.M
	fi = base.B2i32(lq != 0)
	goto be
dt:
	lv = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	cX = lv
	goto du
bh:
	y = c
	z = 0
	A = 1025
	goto b
dp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto dv
	}
	ly = m.G17
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fn, lz)
	a = m.M
	if lA == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	fo = Fn4447(m, cZ)
	a = m.M
	if fo == 0 {
		goto bh
	}
	F = fo
	goto a9
dq:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fp <= fq {
		fr = fq
		goto dr
	}
	bD = F
	bE = fp
	bF = 1025
	goto o
bc:
	fA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[9])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[26])))
	lU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lT, c2, lU)
	a = m.M
	if aC == 0 {
		goto dw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		G = aC
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	G = aC
bi:
	lY = m.G23
	if G == lY {
		goto bj
	}
	lZ = m.G24
	if G == lZ {
		goto bj
	}
	l4 = m.G5
	if G != l4 {
		goto dx
	}
bj:
	l5 = m.G23
	fG = base.B2i32(G == l5)
dy:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	if fG == 0 {
		goto bl
	}
	l6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[27])))
	l7 = m.G5
	if ae == l7 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l8 = m.G22
	if c3 == l8 {
		goto r
	}
	l9 = m.G25
	if c3 != l9 {
		goto dz
	}
	if i != ae {
		goto r
	}
	aD = ae
bm:
	mj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= fO {
		f = aD
		goto e
	}
	aG = fO
	aH = aD
	aI = mj + 904088
	goto j
bn:
	if fy == 0 {
		goto bc
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[25])))
	aB = lR
	goto bd
q:
	fu = 1025
	Q = m.Env.PyObject_RichCompare(m, i, ad, int32(2))
	a = m.M
	if Q == 0 {
		bG = fu
		goto n
	}
	lL = m.G23
	if Q == lL {
		goto bo
	}
	lM = m.G24
	if Q == lM {
		goto bo
	}
	lN = m.G5
	if Q != lN {
		goto dA
	}
bo:
	lO = m.G23
	c1 = base.B2i32(Q == lO)
dB:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto bp
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	fx = 0
	if c1 < fx {
		y = c
		z = fx
		A = fu
		goto b
	}
	fy = c1
	goto bn
ds:
	lJ = m.G11
	if c0 != lJ {
		goto q
	}
	if i == ad {
		aB = ad
		goto bd
	}
	lK = m.Env.PyUnicode_Equal(m, i, ad)
	a = m.M
	fy = base.B2i32(lK != 0)
	goto bn
dA:
	lP = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	c1 = lP
	goto dB
bq:
	y = c
	z = 0
	A = 1027
	goto b
dw:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dC
	}
	lV = m.G17
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_GivenExceptionMatches(m, fC, lW)
	a = m.M
	if lX == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	fD = Fn4447(m, c2)
	a = m.M
	if fD == 0 {
		goto bq
	}
	G = fD
	goto bi
dx:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fE <= fF {
		fG = fF
		goto dy
	}
	bD = G
	bE = fE
	bF = 1027
	goto o
bl:
	mk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[28])))
	fP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fP + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fQ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483646), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto br
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	if Y != 0 {
		goto dE
	}
	y = c
	z = fQ
	A = 1031
	goto b
bs:
	if fN == 0 {
		goto bl
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[27])))
	aD = mi
	goto bm
r:
	fJ = 1027
	R = m.Env.PyObject_RichCompare(m, i, ae, int32(2))
	a = m.M
	if R == 0 {
		bG = fJ
		goto n
	}
	mc = m.G23
	if R == mc {
		goto bt
	}
	md = m.G24
	if R == md {
		goto bt
	}
	me = m.G5
	if R != me {
		goto dF
	}
bt:
	mf = m.G23
	c4 = base.B2i32(R == mf)
dG:
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto bu
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	fM = 0
	if c4 < fM {
		y = c
		z = fM
		A = fJ
		goto b
	}
	fN = c4
	goto bs
dz:
	ma = m.G11
	if c3 != ma {
		goto r
	}
	if i == ae {
		aD = ae
		goto bm
	}
	mb = m.Env.PyUnicode_Equal(m, i, ae)
	a = m.M
	fN = base.B2i32(mb != 0)
	goto bs
dF:
	mg = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	c4 = mg
	goto dG
dE:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mn = m.G11
	if fT == mn {
		goto dH
	}
	mo = m.G5
	if Y != mo {
		fU = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fU + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = mp
		mq = m.G15
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, fU+21363, b+32)
		a = m.M
		aE = 0
		b2 = Y
		dB = aE
		dC = aE
		dD = aE
		dE = 1031
		dF = aE
		dG = aE
		goto aD
	}
dH:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	mt = m.G35
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	aF = Fn4448(m, mu, b+84, -2147483647, c5)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto bv
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bv:
	bC = 1030
	if aF == 0 {
		y = c
		z = c5
		A = bC
		goto b
	}
	am = 0
	Fn4477(m, aF, am, am, am)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		y = c
		z = am
		A = bC
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY
	if fY != 0 {
		y = c
		z = am
		A = bC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	y = c
	z = am
	A = bC
	goto b
ca:
	my = m.G23
	if i == my {
		goto bw
	}
	mz = m.G5
	if i == mz {
		goto bw
	}
	mA = m.G24
	if i != mA {
		goto dI
	}
bw:
	mB = m.G23
	f2 = base.B2i32(i == mB)
dJ:
	if f2 == 0 {
		goto dK
	}
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[30])))
	f3 = m.Env.PyUnicode_Concat(m, mD, f)
	a = m.M
	if f3 != 0 {
		j = f3
		goto aa
	}
	f4 = aJ
	f5 = 0
	f6 = 1035
dL:
	bH = 0
	l = d
	n = bH
	o = f
	p = c
	q = f4
	r = f5
	s = bH
	t = f6
	u = bH
	v = e
	w = bH
	goto a
aa:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[31])))
	ao = m.Env.PyNumber_Add(m, kN, mI)
	a = m.M
	if ao != 0 {
		goto dM
	}
	bI = 0
	l = d
	n = bI
	o = f
	p = c
	q = aJ
	r = bI
	s = bI
	t = 1036
	u = j
	v = e
	w = bI
	goto a
dK:
	mE = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[12])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f7 {
		j = c6
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f7 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[12])))
	j = mG
	goto aa
dI:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dJ
	}
	f4 = 0
	f5 = f0
	f6 = 1035
	goto dL
dM:
	h = m.Env.PyNumber_Add(m, ao, j)
	a = m.M
	if h != 0 {
		goto c5
	}
	f8 = ao
	f9 = f
	ga = 1036
	gb = j
	gc = e
	goto aT
c6:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto dN
	}
	mL = m.G17
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gi, mM)
	a = m.M
	if mN == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gj = Fn4447(m, c7)
	a = m.M
	if gj == 0 {
		goto aF
	}
	L = gj
	goto aR
c7:
	mR = m.Env.PyObject_GetAttr(m, L, gk)
	a = m.M
	H = mR
	goto c8
bx:
	if gw == 0 {
		goto c
	}
	gx = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[9])))
	db = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[18])))
	mZ = *(*int32)(unsafe.Add(a, uint32(db)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mY, db, mZ)
	a = m.M
	if aM == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gy {
		S = aM
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gy + 1
	S = aM
by:
	m3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[19])))
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if gC == 0 {
		goto dP
	}
	m5 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, S, gB)
	a = m.M
	I = m5
dQ:
	if I != 0 {
		goto cY
	}
	gD = S
	gE = g
	gF = f
	gG = h
	gH = 1039
	gI = j
	gJ = e
	goto aP
c9:
	c9 = 1037
	da = 0
	if 1073741823 < bJ {
		bh = da
		bi = c9
		goto f
	}
	gv = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		bh = da
		bi = c9
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bh = da
	bi = c9
	goto f
dc:
	mU = m.G23
	if g == mU {
		goto bz
	}
	mV = m.G24
	if g == mV {
		goto bz
	}
	mW = m.G5
	if g != mW {
		goto dR
	}
bz:
	mX = m.G23
	gw = base.B2i32(g == mX)
	goto bx
dR:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gt <= gu {
		gw = gu
		goto bx
	}
	ja = gt
	goto aG
dO:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto dS
	}
	m0 = m.G17
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, gz, m1)
	a = m.M
	if m2 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gA = Fn4447(m, db)
	a = m.M
	if gA == 0 {
		goto aH
	}
	S = gA
	goto by
dP:
	m6 = m.Env.PyObject_GetAttr(m, S, gB)
	a = m.M
	I = m6
	goto dQ
c1:
	gR = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= gR {
		gS = gR
		goto c2
	}
	b2 = N
	dB = g
	dC = f
	dD = h
	dE = 1039
	dF = j
	dG = e
	goto aD
l:
	ng = m.G23
	if B == ng {
		goto bA
	}
	nh = m.G24
	if B == nh {
		goto bA
	}
	ni = m.G5
	if B != ni {
		goto dT
	}
bA:
	nj = m.G23
	g4 = base.B2i32(B == nj)
dU:
	if g4 != 0 {
		goto c
	}
	g5 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[9])))
	df = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[18])))
	nl = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, df, nl)
	a = m.M
	if aN == 0 {
		goto dV
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		T = aN
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	T = aN
bB:
	np = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[32])))
	nq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ha == 0 {
		goto dW
	}
	nr = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, T, g9)
	a = m.M
	U = nr
dX:
	if U != 0 {
		goto dY
	}
	dg = 0
	bW = dg
	bX = dg
	bY = d
	bZ = 1043
	b0 = dg
	b1 = T
	goto aJ
c4:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		goto l
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
dT:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dU
	}
	dw = 1042
	dx = g2
	goto U
dV:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto dZ
	}
	nm = m.G17
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, g7, nn)
	a = m.M
	if no == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	g8 = Fn4447(m, df)
	a = m.M
	if g8 == 0 {
		goto aI
	}
	T = g8
	goto bB
dW:
	ns = m.Env.PyObject_GetAttr(m, T, g9)
	a = m.M
	U = ns
	goto dX
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto bC
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nu = m.G28
	if nt == nu {
		goto d0
	}
	aO = U
	ap = 0
	hh = -2147483647
	hi = b + 84
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	hj = 0
	bL = Fn4448(m, aO, hi, hh, hj)
	a = m.M
	if ap == hj {
		goto ab
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto ab
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	hm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hm {
		goto bD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hn
	if hn != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	if bL != 0 {
		goto d2
	}
	dj = 0
	l = d
	n = g
	o = f
	p = c
	q = dj
	r = dj
	s = h
	t = 1043
	u = j
	v = e
	w = dj
	goto a
d0:
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hd + 1
d3:
	he = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < he {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = he + 1
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto bE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hg
	if hg != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bE:
	aO = dh
	ap = di
	hh = 2
	hi = b + 80
	goto d1
d2:
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto c
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto c
k:
	hx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[9])))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[33])))
	nz = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dk, nz)
	a = m.M
	if aP == 0 {
		goto d5
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hy {
		V = aP
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy + 1
	V = aP
bF:
	nD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nE = m.G28
	if nD == nE {
		goto d6
	}
	aQ = V
	aq = 0
	hF = b + 84
	hG = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	hH = 0
	hI = Fn4448(m, aQ, hF, hG, hH)
	a = m.M
	if aq == hH {
		goto ac
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hJ {
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hK
	if hK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hL {
		goto bG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hM
	if hM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	bN = 0
	if hI == bN {
		dv = bN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	hN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[9])))
	dn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[34])))
	nH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dn, nH)
	a = m.M
	if aR == 0 {
		goto d8
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hO {
		W = aR
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hO + 1
	W = aR
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nM = m.G28
	if nL == nM {
		goto d9
	}
	aS = W
	ar = 0
	hV = b + 84
	hW = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	hX = 0
	hY = Fn4448(m, aS, hV, hW, hX)
	a = m.M
	if ar == hX {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h1 {
		goto bI
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h2
	if h2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	dq = 0
	if hY == dq {
		du = dq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hY
	aT = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	nP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[9])))
	nR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	C = Fn4435(m, aT+740024, nO, c, nP, nQ, nR)
	a = m.M
	if C != 0 {
		goto eb
	}
	h3 = 0
	l = d
	n = g
	o = f
	p = c
	q = dq
	r = h3
	s = h
	t = 1052
	u = j
	v = e
	w = h3
	goto a
cX:
	hv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hv {
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hw
	if hw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto k
d5:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto ec
	}
	nA = m.G17
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, hz, nB)
	a = m.M
	if nC == 0 {
		dv = aL
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hA = Fn4447(m, dk)
	a = m.M
	if hA == 0 {
		dv = aL
		goto V
	}
	V = hA
	goto bF
d6:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
ed:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
ee:
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bJ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bJ:
	aQ = dl
	aq = dm
	hF = b + 80
	hG = 2
	goto d7
d8:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto ef
	}
	nI = m.G17
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, hP, nJ)
	a = m.M
	if nK == 0 {
		du = bN
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	hQ = Fn4447(m, dn)
	a = m.M
	if hQ == 0 {
		du = bN
		goto W
	}
	W = hQ
	goto bH
d9:
	do = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR + 1
eg:
	hS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hS {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hS + 1
eh:
	hT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hT {
		goto bK
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hU
	if hU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bK:
	aS = do
	ar = dp
	hV = b + 80
	hW = 2
	goto ea
eb:
	nS = m.G23
	if B == nS {
		goto bL
	}
	nT = m.G24
	if B == nT {
		goto bL
	}
	nU = m.G5
	if B != nU {
		goto ei
	}
bL:
	nV = m.G23
	h6 = base.B2i32(B == nV)
ej:
	h7 = 0
	if h6 == h7 {
		goto ek
	}
	bS = d
	bT = h7
	bU = 0
el:
	om = m.G5
	if ac != om {
		goto em
	}
	ai = h
ae:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i1 + 1
en:
	bj = bS
	bk = g
	bl = f
	b3 = c
	bm = bT
	bn = bU
	bo = ai
	bp = ai
	bq = j
	br = e
	bs = C
	goto cb
ei:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto ej
	}
	l = d
	n = g
	o = f
	p = c
	q = h4
	r = 0
	s = h
	t = 1061
	u = j
	v = e
	w = C
	goto a
bM:
	l = d
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1065
	u = j
	v = e
	w = C
	goto a
bN:
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1069
	u = j
	v = e
	w = C
	goto a
af:
	l = bS
	n = g
	o = f
	p = c
	q = bT
	r = bU
	s = h
	t = 1072
	u = j
	v = e
	w = C
	goto a
ag:
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[19])))
	oz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto eo
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, X, iQ)
	a = m.M
	K = oA
ep:
	if K != 0 {
		goto eq
	}
	bW = bT
	bX = bU
	bY = bS
	bZ = 1072
	b0 = C
	b1 = X
	goto aJ
er:
	os = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4425(m, aV, os, ot, ou)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn4405(m, ov)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	ow = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4405(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	ox = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4405(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	goto bN
ek:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h8 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h8 + 1
es:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[38])))
	aU = m.Env.PyUnicode_Format(m, nX, f)
	a = m.M
	if aU == 0 {
		h9 = 0
		aX = e
		aY = g
		aZ = f
		a0 = h9
		a1 = h9
		a2 = h
		a3 = 1062
		a4 = j
		a5 = e
		a6 = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	k = m.Env.PyObject_VectorcallMethod(m, nZ, b+80, int32(-2147483645), int32(0))
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto bO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ib
	if ib != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ic {
		goto bP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = id
	if id != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bP:
	if k == 0 {
		dw = 1062
		dx = C
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
et:
	n0 = m.G5
	if ac == n0 {
		ag = d
		goto s
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[18])))
	Z = Fn4427(m, n2)
	a = m.M
	if Z == 0 {
		goto bM
	}
	n3 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[19])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if ih == 0 {
		goto eu
	}
	n5 = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, Z, ig)
	a = m.M
	J = n5
ev:
	if J != 0 {
		goto ew
	}
	aX = Z
	aY = g
	aZ = f
	a0 = d
	a1 = k
	a2 = h
	a3 = 1065
	a4 = j
	a5 = e
	a6 = C
	goto X
s:
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	n9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[40])))
	if ah == 0 {
		ix = k
		goto ey
	}
	is = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < is {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = is + 1
ez:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[41])))
	bP = m.Env.PyObject_VectorcallMethod(m, ob, b+80, int32(-2147483645), ah)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < it {
		goto bQ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bQ:
	iv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iv {
		goto bR
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iw
	if iw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	if bP != 0 {
		goto eA
	}
	ix = 0
ey:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn4405(m, ix)
	a = m.M
	Fn4572(m, aV, b+176, b+172, b+168)
	a = m.M
	Fn4424(m, aV, b+188, b+184, b+180)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
eB:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bQ = m.Env.PyObject_VectorcallMethod(m, od, b+80, int32(-2147483647), iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iA {
		goto bS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iB
	if iB != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bS:
	if bQ == 0 {
		goto er
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iC {
		goto bT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iD
	if iD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bT:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+176))
	of = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4425(m, aV, oe, of, og)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4468(m, aV, oh, oi, oj)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1067
	u = j
	v = e
	w = C
	goto a
eu:
	n6 = m.Env.PyObject_GetAttr(m, Z, ig)
	a = m.M
	J = n6
	goto ev
ew:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ik {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ik + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bO = m.Env.PyObject_VectorcallMethod(m, n8, b+80, int32(-2147483645), int32(0))
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < il {
		goto ah
	}
	dr = il + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		in = dr
		goto eD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < im {
		goto ah
	}
	in = im
eD:
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = io
	if io != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if bO == 0 {
		goto bM
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ip {
		ag = bO
		goto s
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	if iq != 0 {
		ag = bO
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = bO
	goto s
eA:
	iE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iE {
		goto bV
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iF
	if iF != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bV:
	iG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iG {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iG + 1
eE:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iH
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bR = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		goto bW
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iJ
	if iJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bW:
	if bR == 0 {
		goto bN
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bX
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bX:
	bS = ag
	bT = d
	bU = k
	goto el
em:
	iM = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[9])))
	ds = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[18])))
	oo = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, on, ds, oo)
	a = m.M
	if aW == 0 {
		goto eF
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		X = aW
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iN + 1
	X = aW
	goto ag
eF:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto eG
	}
	op = m.G17
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_GivenExceptionMatches(m, iO, oq)
	a = m.M
	if or == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	iP = Fn4447(m, ds)
	a = m.M
	if iP != 0 {
		X = iP
		goto ag
	}
	goto af
eo:
	oB = m.Env.PyObject_GetAttr(m, X, iQ)
	a = m.M
	K = oB
	goto ep
eq:
	iS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iS {
		goto bY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iT
	if iT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iU + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bV = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483646), int32(0))
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iV {
		goto ai
	}
	dt = iV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		iX = dt
		goto eI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iW {
		goto ai
	}
	iX = iW
eI:
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	if bV == 0 {
		goto af
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iZ {
		ai = bV
		goto ae
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i0
	if i0 != 0 {
		ai = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = bV
	goto ae
aE:
	jg = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jg
	s = dD
	t = dE
	u = dF
	v = dG
	w = jg
	goto a
}
func Fn6989(m *base.Module, l0 int32) int32 {
	a := m.M
	var kl, e, km, dZ, kn, ko, kp, d0, d1, b4, c0, d2, d3, d4, d5, d6 int32
	var d7, c1, kq, kr, ks, kt, c2, d8, c3, d9, ku, ea, c4, kv, eb, kw int32
	var ec, ed, ee, ef, eg, eh, ei, c5, s, bb, ej, ek, c6, kx, ky, aM int32
	var b5, ay, kz, kA, el, em, kB, en, eo, c7, bc, kC, kD, c8, b6, c9 int32
	var da, b7, b8, db, dc, b9, dd, kE, kF, ep, eq, ca, kG, cb, er, es int32
	var kH, et, eu, de, cc, ev, kI, ew, ex, df, dg, ey, ez, eA, eB, eC int32
	var dh, az, aA, kJ, kK, kL, eD, kM, eE, kN, eF, kO, eG, kP, eH, kQ int32
	var eI, kR, eJ, kS, kT, eK, bd, eL, eM, eN, eO, kU, kV, di, kW, kX int32
	var kY, eP, eQ, eR, eS, eT, eU, eV, kZ, k0, k1, dj, k2, eW, k3, k4 int32
	var k5, dk, k6, k7, k8, k9, dl, la, lb, eX, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, aN, lp, cd, lq, lr, aO, eY, ls, lt int32
	var lu, eZ, e0, e1, lv, lw, aB, e2, lx, e3, aP, e4, ly, lz, lA, e5 int32
	var e6, e7, e8, dm, lB, lC, aQ, e9, lD, lE, lF, fa, fb, ce, lG, lH int32
	var aR, fc, lI, lJ, lK, fd, fe, dn, lL, lM, lN, O, ff, fg, cf, fh int32
	var aS, fi, lO, lP, lQ, fj, fk, aT, fl, lR, lS, lT, fm, fn, fo, fp int32
	var be, lU, lV, lW, lX, i, bf, fq, fr, fs, ft, P, fu, aU, fv, lY int32
	var lZ, l1, fw, fx, aV, fy, l2, l3, l4, fz, fA, aW, fB, l5, l6, l7 int32
	var fC, fD, aX, fE, l8, l9, ma, fF, fG, aY, fH, mb, mc, md, fI, fJ int32
	var fK, fL, do, me, mf, mg, mh, mi, mj, ah, mk, fM, ml, fN, mm, mn int32
	var J, bg, fO, fP, fQ, fR, mo, mp, aZ, fS, dp, fT, fU, fV, fW, fX int32
	var mq, mr, ms, fY, fZ, R, f0, f1, f2, mt, mu, mv, f3, bh, mw, mx int32
	var my, mz, ai, mA, bi, f4, f5, mB, mC, mD, f6, f7, f8, dq, mE, f9 int32
	var mF, f, h, ga, aj, gb, mG, mH, mI, gc, gd, mJ, mK, mL, ge, gf int32
	var mM, mN, mO, gg, gh, mP, mQ, mR, gi, gj, mS, mT, mU, gk, gl, mV int32
	var mW, mX, dr, bj, mY, mZ, m0, m1, t, m2, cg, m3, m4, gm, m5, m6 int32
	var gn, m7, m8, bk, m9, na, nb, gp, nc, nd, gq, gr, gs, gt, n, gu int32
	var bl, gv, ne, nf, ng, gw, gx, nh, ni, nj, gy, gz, nk, nl, nm, ds int32
	var gA, nn, no, np, bm, nq, nr, ns, nt, S, nu, bn, nv, nw, nx, gB int32
	var ny, nz, gC, gD, gE, gF, gG, nA, nB, nC, aC, nD, gH, gI, nE, nF int32
	var nG, gJ, gK, gL, gM, gN, dt, nH, gO, nI, b, T, gP, gQ, gR, nJ int32
	var nK, nL, nM, nN, nO, gS, nP, nQ, gT, gU, gV, gW, j, gX, a0, gY int32
	var nR, nS, nT, gZ, g0, nU, nV, nW, g1, g2, nX, nY, nZ, g3, g4, n0 int32
	var n1, n2, du, bo, n3, n4, n5, n6, u, n7, ch, n8, n9, g5, oa, ob int32
	var g6, oc, od, bp, oe, of, og, g7, oh, oi, g8, g9, ha, hb, o, hc int32
	var bq, hd, oj, ok, ol, he, hf, om, on, oo, hg, hh, op, oq, or, dv int32
	var hi, os, ot, ou, br, ov, ow, ox, oy, U, oz, bs, oA, oB, oC, hj int32
	var oD, oE, hk, hl, hm, hn, K, ho, dw, hp, oF, oG, oH, dx, hq, oI int32
	var oJ, oK, bt, oL, oM, oN, oO, V, oP, bu, oQ, oR, oS, hr, oT, oU int32
	var hs, ht, hu, hv, B, hw, ci, hx, oV, oW, oX, hy, hz, oY, oZ, o0 int32
	var dy, hA, o1, o2, o3, bv, o4, o5, o6, o7, W, o8, bw, o9, pa, pb int32
	var hB, pc, pd, hC, hD, hE, hF, hG, pe, pf, pg, aD, ph, hH, hI, pi int32
	var pj, pk, hJ, hK, hL, hM, pl, pm, a1, k, hN, hO, hP, cj, l, ck int32
	var hQ, hR, hS, C, cl, cm, cn, co, hT, hU, pn, g, hV, po, pp, hW int32
	var hX, hY, D, pq, pr, hZ, h0, h1, ps, pt, h2, dz, cp, v, h3, h4 int32
	var pu, pv, pw, h5, h6, px, py, pz, h7, h8, pA, pB, pC, h9, ia, pD int32
	var pE, pF, ib, ic, pG, pH, pI, id, ie, pJ, pK, pL, dA, bx, pM, pN int32
	var pO, pP, w, pQ, pR, dB, pS, pT, ig, pU, pV, ih, ii, pW, pX, by int32
	var pY, pZ, p0, ij, p1, p2, ik, il, im, in, bz, X, io, ip, p3, p4 int32
	var p5, dC, bA, p6, p7, p8, p9, aE, qa, bB, iq, qb, qc, aF, ir, is int32
	var it, iu, iv, qd, qe, qf, iw, qg, qh, ix, iy, iz, iA, a2, E, iB int32
	var iC, qi, qj, qk, iD, iE, ql, qm, qn, dD, iF, qo, qp, qq, bC, qr int32
	var qs, qt, qu, Y, qv, bD, qw, qx, qy, iG, qz, qA, iH, iI, iJ, iK int32
	var dE, Q, iL, iM, qB, qC, qD, iN, iO, qE, qF, qG, iP, iQ, qH, qI int32
	var qJ, dF, bE, qK, qL, qM, qN, Z, qO, bF, qP, qQ, qR, iR, qS, qT int32
	var iS, iT, iU, iV, qU, qV, ak, qW, iW, iX, iY, iZ, qX, qY, qZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, L, i8, dG, i9, q0, q1, q2, dH, ja int32
	var q3, q4, q5, bG, q6, q7, q8, q9, al, ra, bH, jb, jc, rb, rc, rd int32
	var jd, je, N, jf, dI, jg, re, rf, rg, jh, ji, rh, ri, rj, dJ, bI int32
	var rk, rl, rm, rn, am, ro, bJ, jj, jk, rp, rq, rr, jl, jm, a3, jn int32
	var jo, rs, rt, ru, jp, jq, p, q, r, dK, bK, bL, bM, jr, cq, aa int32
	var ab, ac, js, dL, aG, jt, cr, cs, ct, cu, cv, cw, ju, ad, ae, af int32
	var x, y, z, A, a4, a5, a6, a7, a8, jv, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, cx, cy, cz, cA, cB, cC, dM, F, G, H, I int32
	var jH, jI, jJ, jK, jL, jM, a9, ba, bN, bO, bP, bQ, jN, jO, jP, jQ int32
	var jR, cD, an, ao, ap, jS, jT, jU, jV, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, jW, ag, aq, ar, as, at, au, av, aw, ax, jX, jY, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, jZ, j0, bR, bS, bT, bU, bV, bW, bX, cM, cN int32
	var cO, cP, cQ, cR, cS, j1, j2, bY, bZ, b0, b1, b2, b3, cT, cU, cV int32
	var cW, cX, cY, j3, j4, aH, aI, aJ, aK, aL, j5, j6, j7, j8, j9, ka int32
	var kb, kc, kd, rv, rw, rx, dV, dW, ke, kf, c, d, ry, kg, rz, rA int32
	var dX, kh, cZ, rB, ki, kj, rC, rD, rE, rF, rG, rH, kk, dY int32
	var rI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ku, mA, m2, nu, nD, n7, oz, oP, o8, ph, pQ, pR, qa, qv, qO, qW
	_, _ = ra, ro
	kl = m.G0
	e = kl - 256
	m.G0 = e
	km = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[45])))
	if dZ == 0 {
		goto aU
	}
	if dZ != l0 {
		goto aV
	}
	dY = 0
P:
	m.G0 = e + 256
	return dY
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
aW:
	d1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[45]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[46]))) = b4
	c0 = 0
	if b4 != 0 {
		goto aX
	}
	c = c0
	d = 1
a:
	ry = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[45])))
	if kg == 0 {
		goto aY
	}
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[46])))
	if c^1|base.B2i32(rA == 0) != 0 {
		cZ = kg
		goto aZ
	}
	dX = m.G1
	Fn7016(m, dX+34757, d, dX+1873)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[45])))
	if kh == 0 {
		goto h
	}
	cZ = kh
aZ:
	rB = m.G1
	*(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[45]))) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ki {
		goto h
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kj
	if kj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
h:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[45])))
	if rH != 0 {
		goto a0
	}
	kk = -1
a1:
	dY = kk
	goto P
aV:
	kn = m.G1
	ko = m.G6
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+99432)
	a = m.M
	dY = -1
	goto P
aX:
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d2 + 1
a2:
	d3 = m.G1
	d4 = m.Env.PyImport_AddModuleRef(m, d3+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[47]))) = d4
	if d4 == 0 {
		c = c0
		d = 1
		goto a
	}
	d5 = m.G1
	d6 = m.Env.PyImport_AddModuleRef(m, d5+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[48]))) = d6
	if d6 == 0 {
		c = c0
		d = 1
		goto a
	}
	d7 = 0
	c1 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[45])))
	kr = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[47])))
	ks = m.Env.PyObject_SetAttrString(m, kq, c1+82552, kr)
	a = m.M
	if !(d7 <= ks) {
		c = d7
		d = 1
		goto a
	}
	kt = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if c2&-65536 == 51314688 {
		goto a3
	}
	d8 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(c2)>>(uint(d8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c3 + 34762
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c3 + 45249
	d9 = e + 48
	ku = m.Env.PyOS_snprintf(m, d9, int32(200), c3+66868, e+d8)
	a = m.M
	ea = 1
	c4 = 0
	kv = m.Env.PyErr_WarnEx(m, c4, d9, ea)
	a = m.M
	if kv < c4 {
		c = c4
		d = ea
		goto a
	}
a3:
	eb = 0
	kw = m.G1
	ec = m.Env.PyTuple_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[49]))) = ec
	if ec == 0 {
		c = eb
		d = 1
		goto a
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, ee+102944, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[50]))) = ef
	if ef == 0 {
		c = ed
		d = 1
		goto a
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyUnicode_FromStringAndSize(m, eh+102944, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[51]))) = ei
	if ei == 0 {
		c = eg
		d = 1
		goto a
	}
	c5 = 0
	s = m.Env.PyBytes_FromStringAndSize(m, c5, int32(2453))
	a = m.M
	if s == c5 {
		c = c5
		d = 1
		goto a
	}
	bb = s + 16
	ej = 0
	ek = ej
	c6 = ej
a4:
	kx = m.G1
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx+452192+c6))))
	aM = ek
	b5 = ky | 65280
	ay = c6 + 1
a5:
	if b5&1 == 0 {
		goto a6
	}
	kz = m.G1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+452192+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aM))) = uint8(kA)
	el = 1
	b7 = aM + el
	b8 = ay + el
a7:
	if 2453 <= uint32(b7) {
		goto a8
	}
	if b5&512 == 0 {
		ek = b7
		c6 = b8
		goto a4
	}
	aM = b7
	b5 = int32(uint32(b5) >> 1)
	ay = b8
	goto a5
a8:
	if b8 != 1628 {
		goto a9
	}
	db = 0
	dc = db
	b9 = db
	dd = db
ba:
	kE = m.G1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE+451456+b9))))
	ep = kF & 63
	eq = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dc, ep, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	if ca == eq {
		cb = ca
		goto Q
	}
	if uint32(dd) < 40 {
		cb = ca
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cb = kG
Q:
	if cb != 0 {
		goto bb
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	c = 0
	d = 1
	goto a
a6:
	em = ay + 2
	kB = m.G1
	en = kB + 452192 + ay
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	c7 = eo & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(en+1))))
	if eo <= -1 {
		goto bc
	}
	c8 = em
	b6 = bc
	c9 = c7
S:
	da = b6 + 3
	if da == 0 {
		goto bd
	}
	base.MemoryCopy(m, bb+aM, bb+(aM-(c9+b6))+-3, da)
bd:
	b7 = da + aM
	b8 = c8
	goto a7
bc:
	if !(base.I32_extend8_s(bc) < 0) {
		c8 = em
		b6 = bc & 31
		c9 = bc<<2&384 + c7
		goto S
	}
	kC = m.G1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC+452192+ay+2))))
	c8 = ay + 3
	b6 = kD
	c9 = bc<<7&16256 + c7
	goto S
a9:
	rv = m.G1
	rw = m.G6
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	m.Env.PyErr_SetString(m, rx, rv+66037)
	a = m.M
	dV = 0
	dW = 1
	ke = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ke {
		c = dV
		d = dW
		goto a
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kf
	if kf != 0 {
		c = dV
		d = dW
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = dV
	d = dW
	goto a
be:
	de = et
	cc = -52
bf:
	ev = m.G1
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ev+452128+cc+52))))
	ew = kI & 127
	ex = m.Env.PyBytes_FromStringAndSize(m, bb+de, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev+921924+cc+1000))) = ex
	if ex != 0 {
		goto bg
	}
	df = 0
	dg = 1
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ey {
		c = df
		d = dg
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ez
	if ez != 0 {
		c = df
		d = dg
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = df
	d = dg
	goto a
bb:
	kH = m.G1
	*(*int32)(unsafe.Add(a, uint32(kH+921924+b9+280))) = cb
	et = dc + ep
	eu = dd + 1
	if eu != 167 {
		dc = et
		b9 = b9 + 4
		dd = eu
		goto ba
	}
	goto be
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto T
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dh = 280
bi:
	az = 0
	aA = 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ+921924+dh)))
	kL = m.Env.PyObject_Hash(m, kK)
	a = m.M
	if kL == -1 {
		c = az
		d = aA
		goto a
	}
	eD = dh + 4
	if eD != 1000 {
		dh = eD
		goto bi
	}
	kM = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[52]))) = eE
	if eE == 0 {
		c = az
		d = aA
		goto a
	}
	kN = m.G1
	eF = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[53]))) = eF
	if eF == 0 {
		c = az
		d = aA
		goto a
	}
	kO = m.G1
	eG = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[54]))) = eG
	if eG == 0 {
		c = az
		d = aA
		goto a
	}
	kP = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(206))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[55]))) = eH
	if eH == 0 {
		c = az
		d = aA
		goto a
	}
	kQ = m.G1
	eI = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[56]))) = eI
	if eI == 0 {
		c = az
		d = aA
		goto a
	}
	kR = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(131072))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[57]))) = eJ
	if eJ == 0 {
		c = az
		d = aA
		goto a
	}
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS != 0 {
		goto b
	}
	kT = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = kT
	eK = 1
	bd = m.Env.PyTuple_Pack(m, eK, e)
	a = m.M
	if bd == 0 {
		goto bj
	}
	eL = m.G1
	eM = Fn6990(m, 0, eL+775456, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[58]))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		di = eM
		goto bk
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eO
	if eO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bl:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[58])))
	di = kV
bk:
	if di != 0 {
		eP = di
		goto U
	}
bj:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bm
	}
	c = 1
	d = eK
	goto a
bg:
	eA = cc + 4
	if eA != 0 {
		de = de + ew
		cc = eA
		goto bf
	}
	goto bh
b:
	kd = 1
	c = kd
	d = kd
	goto a
U:
	eQ = m.G1
	eR = 0
	eS = Fn6990(m, eP, eQ+775544, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[59]))) = eS
	if eS == eR {
		goto bn
	}
	eT = m.G1
	eU = 0
	eV = Fn6990(m, eU, eT+775564, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[60]))) = eV
	if eV != 0 {
		goto bo
	}
bn:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto b
	}
bo:
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		goto b
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 != 0 {
		goto b
	}
	dj = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	eW = Fn6990(m, k2, dj+776128, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[61]))) = eW
	if eW != 0 {
		goto bp
	}
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		goto b
	}
bp:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[62])))
	if k5 == 0 {
		goto bq
	}
	dk = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	k7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[63])))
	k8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[64])))
	k9 = m.Env.PyObject_SetAttr(m, k6, k7, k8)
	a = m.M
	if k9 < 0 {
		goto b
	}
bq:
	dl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dl == 0 {
		goto b
	}
	la = m.G1
	lb = m.Env.PyDict_GetItemString(m, dl, la+34762)
	a = m.M
	if lb != 0 {
		goto br
	}
	eX = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[45])))
	ld = m.Env.PyDict_SetItemString(m, dl, eX+34762, lc)
	a = m.M
	if ld < 0 {
		goto b
	}
br:
	le = Fn6991(m)
	a = m.M
	if le < 0 {
		goto b
	}
	lf = Fn6992(m)
	a = m.M
	if lf < 0 {
		goto b
	}
	lg = Fn6993(m)
	a = m.M
	if lg < 0 {
		goto b
	}
	lh = Fn6994(m)
	a = m.M
	if lh < 0 {
		goto b
	}
	li = Fn6995(m)
	a = m.M
	if li < 0 {
		goto b
	}
	lj = Fn6996(m)
	a = m.M
	if lj < 0 {
		goto b
	}
	lk = Fn6997(m)
	a = m.M
	if lk < 0 {
		goto b
	}
	ll = Fn6998(m)
	a = m.M
	if ll < 0 {
		goto b
	}
	lm = Fn6999(m)
	a = m.M
	if lm < 0 {
		goto b
	}
	ln = Fn7000(m)
	a = m.M
	if ln < 0 {
		goto b
	}
	lo = Fn7001(m)
	a = m.M
	if lo < 0 {
		goto b
	}
	aN = 1
	lp = Fn7002(m)
	a = m.M
	if 0 <= lp {
		goto bs
	}
	c = aN
	d = 1
	goto a
bm:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[58])))
	eP = kY
	goto U
bs:
	cd = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[65])))
	aO = Fn7003(m, lr, cd, cd)
	a = m.M
	if aO == 0 {
		c = aN
		d = 3
		goto a
	}
	eY = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[46])))
	lt = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[65])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aO)
	a = m.M
	if 0 <= lu {
		goto bt
	}
	an = aO
	ao = 3
	ap = cd
i:
	jS = an
	jT = ao
	jU = ap
	jV = 0
bu:
	dN = 0
	dO = jS
	dP = jT
	dQ = dN
	dR = dN
	dS = jU
	dT = jV
	dU = dN
V:
	jW = 0
	ag = dO
	aq = dP
	ar = dQ
	as = jW
	at = dR
	au = dS
	av = dT
	aw = jW
	ax = dU
k:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto W
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	if as == 0 {
		bR = aq
		bS = ar
		bT = at
		bU = au
		bV = av
		bW = aw
		bX = ax
		goto u
	}
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = au
	cJ = av
	cK = aw
	cL = ax
bv:
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j0
	if j0 != 0 {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	bR = cE
	bS = cF
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	bX = cL
u:
	if bW == 0 {
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bU
		b2 = bV
		b3 = bX
		goto v
	}
	cM = bR
	cN = bS
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
bw:
	j1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j1 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j2
	if j2 != 0 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bY = cM
	bZ = cN
	b0 = cO
	b1 = cP
	b2 = cQ
	b3 = cS
v:
	if b0 == 0 {
		aH = bY
		aI = bZ
		aJ = b1
		aK = b2
		aL = b3
		goto w
	}
	cT = bY
	cU = bZ
	cV = b0
	cW = b1
	cX = b2
	cY = b3
bx:
	j3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j3 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j4
	if j4 != 0 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cT
	aI = cU
	aJ = cW
	aK = cX
	aL = cY
w:
	if aI == 0 {
		goto x
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j5 {
		goto x
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = j6
	if j6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j7 {
		goto y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j8
	if j8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j9 {
		goto z
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ka
	if ka != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aJ == 0 {
		c = aN
		d = aH
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kb {
		c = aN
		d = aH
		goto a
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kc
	if kc != 0 {
		c = aN
		d = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	c = aN
	d = aH
	goto a
bt:
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
X:
	e1 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[67])))
	aB = Fn7003(m, lw, e+48, 1)
	a = m.M
	if aB == 0 {
		c = 1
		d = 4
		goto a
	}
	e2 = 4
	lx = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[66])))
	aP = Fn7004(m, aB, e3)
	a = m.M
	if aP == 0 {
		an = aB
		ao = e2
		ap = cd
		goto i
	}
	e4 = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[46])))
	lA = m.Env.PyDict_SetItem(m, lz, e3, aP)
	a = m.M
	if lA < e4 {
		cl = aB
		cm = e2
		cn = aP
		co = e4
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e7 {
		goto Z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e8
	if e8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	dm = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[68])))
	aQ = Fn7003(m, lC, dm, dm)
	a = m.M
	if aQ != 0 {
		goto by
	}
	c = 1
	d = 6
	goto a
aa:
	cD = 0
	ag = jN
	aq = jO
	ar = cD
	as = jP
	at = cD
	au = jQ
	av = jR
	aw = cD
	ax = cD
	goto k
n:
	jN = bN
	jO = bO
	jP = bP
	jQ = bQ
	jR = 0
	goto aa
l:
	an = a9
	ao = ba
	ap = 0
	goto i
ab:
	c = 1
	d = 30
	goto a
ac:
	jM = 0
	dO = jH
	dP = jI
	dQ = jM
	dR = jJ
	dS = jK
	dT = jL
	dU = jM
	goto V
e:
	jH = F
	jI = G
	jJ = H
	jK = I
	jL = 0
	goto ac
q:
	dM = 0
	ag = cx
	aq = cy
	ar = dM
	as = cz
	at = cA
	au = cB
	av = cC
	aw = dM
	ax = dM
	goto k
ad:
	cx = jC
	cy = jD
	cz = jE
	cA = jF
	cB = jG
	cC = 0
	goto q
ae:
	jB = 0
	cE = jv
	cF = jw
	cG = jx
	cH = jy
	cI = jB
	cJ = jB
	cK = jz
	cL = jA
	goto bv
m:
	jv = a4
	jw = a5
	jx = a6
	jy = a7
	jz = a8
	jA = 0
	goto ae
d:
	a4 = x
	a5 = 0
	a6 = y
	a7 = z
	a8 = A
	goto m
f:
	jH = ad
	jI = ae
	jJ = b
	jK = 0
	jL = af
	goto ac
r:
	ju = 0
	ag = ct
	aq = cu
	ar = ju
	as = l
	at = C
	au = cv
	av = cw
	aw = g
	ax = ju
	goto k
s:
	ct = D
	cu = cr
	cv = cs
	cw = 0
	goto r
j:
	jt = 0
	ag = D
	aq = cp
	ar = v
	as = l
	at = C
	au = jt
	av = aG
	aw = g
	ax = jt
	goto k
A:
	cr = dL
	cs = 0
	goto s
g:
	js = 0
	ag = D
	aq = aa
	ar = js
	as = l
	at = C
	au = js
	av = ab
	aw = g
	ax = ac
	goto k
t:
	ct = D
	cu = dE
	cv = Q
	cw = cq
	goto r
o:
	jr = 0
	a4 = bK
	a5 = jr
	a6 = bL
	a7 = jr
	a8 = bM
	goto m
c:
	dK = 0
	cT = p
	cU = q
	cV = r
	cW = dK
	cX = dK
	cY = dK
	goto bx
bz:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[69])))
	pn = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[70])))
	g = Fn7007(m, C, l, hU, hU, pn)
	a = m.M
	if g != 0 {
		goto bA
	}
	cx = k
	cy = cj
	cz = l
	cA = C
	cB = 0
	cC = hS
	goto q
p:
	jN = cl
	jO = cm
	jP = cn
	jQ = 0
	jR = co
	goto aa
by:
	e9 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[46])))
	lE = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[71])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, aQ)
	a = m.M
	if !(0 <= lF) {
		an = aQ
		ao = 6
		ap = dm
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto af
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	ce = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[72])))
	aR = Fn7003(m, lH, ce, ce)
	a = m.M
	if aR == 0 {
		c = 1
		d = 7
		goto a
	}
	fc = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[46])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[71])))
	lK = m.Env.PyDict_SetItem(m, lI, lJ, aR)
	a = m.M
	if !(0 <= lK) {
		an = aR
		ao = 7
		ap = ce
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ag:
	dn = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[75])))
	O = Fn7003(m, lN, e+48, 2)
	a = m.M
	if O == 0 {
		c = 1
		d = 9
		goto a
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[74])))
	cf = 9
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[73])))
	aS = Fn7004(m, O, fh)
	a = m.M
	if aS == 0 {
		an = O
		ao = cf
		ap = ce
		goto i
	}
	fi = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[46])))
	lQ = m.Env.PyDict_SetItem(m, lP, fh, aS)
	a = m.M
	if lQ < fi {
		bN = O
		bO = cf
		bP = aS
		bQ = fi
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fj {
		goto ah
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk
	if fk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	aT = Fn7004(m, O, fg)
	a = m.M
	if aT == 0 {
		a9 = O
		ba = cf
		goto l
	}
	fl = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[46])))
	lT = m.Env.PyDict_SetItem(m, lS, fg, aT)
	a = m.M
	if lT < fl {
		cl = O
		cm = cf
		cn = aT
		co = fl
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	be = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = lW
	rI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = rI
	lX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	i = Fn7003(m, lX, e+48, 5)
	a = m.M
	if i == 0 {
		c = 1
		d = 10
		goto a
	}
	bf = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[81])))
	fr = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[79])))
	fs = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	ft = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	P = 10
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
	aU = Fn7004(m, i, fu)
	a = m.M
	if aU == 0 {
		a9 = i
		ba = P
		goto l
	}
	fv = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[46])))
	l1 = m.Env.PyDict_SetItem(m, lZ, fu, aU)
	a = m.M
	if l1 < fv {
		bN = i
		bO = P
		bP = aU
		bQ = fv
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fw {
		goto ak
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fx
	if fx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	aV = Fn7004(m, i, ft)
	a = m.M
	if aV == 0 {
		a9 = i
		ba = P
		goto l
	}
	fy = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	l4 = m.Env.PyDict_SetItem(m, l3, ft, aV)
	a = m.M
	if l4 < fy {
		bN = i
		bO = P
		bP = aV
		bQ = fy
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fz {
		goto al
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fA
	if fA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	aW = Fn7004(m, i, fs)
	a = m.M
	if aW == 0 {
		a9 = i
		ba = P
		goto l
	}
	fB = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[46])))
	l7 = m.Env.PyDict_SetItem(m, l6, fs, aW)
	a = m.M
	if l7 < fB {
		bN = i
		bO = P
		bP = aW
		bQ = fB
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	aX = Fn7004(m, i, fr)
	a = m.M
	if aX == 0 {
		a9 = i
		ba = P
		goto l
	}
	fE = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[46])))
	ma = m.Env.PyDict_SetItem(m, l9, fr, aX)
	a = m.M
	if ma < fE {
		bN = i
		bO = P
		bP = aX
		bQ = fE
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fF {
		goto an
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG
	if fG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	aY = Fn7004(m, i, fq)
	a = m.M
	if aY == 0 {
		a9 = i
		ba = P
		goto l
	}
	fH = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[46])))
	md = m.Env.PyDict_SetItem(m, mc, fq, aY)
	a = m.M
	if md < fH {
		cl = i
		cm = P
		cn = aY
		co = fH
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ap
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	do = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[46])))
	mf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	mg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[83])))
	mh = m.Env.PyDict_SetItem(m, me, mf, mg)
	a = m.M
	if !(0 <= mh) {
		c = 1
		d = 13
		goto a
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[71])))
	ah = Fn7005(m, mj)
	a = m.M
	if ah == 0 {
		goto ab
	}
	mk = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[84])))
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fN == 0 {
		goto bB
	}
	mm = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, ah, fM)
	a = m.M
	J = mm
bC:
	if J != 0 {
		goto bD
	}
	bg = 0
	cM = 30
	cN = bg
	cO = bg
	cP = bg
	cQ = bg
	cR = ah
	cS = bg
	goto bw
bB:
	mn = m.Env.PyObject_GetAttr(m, ah, fM)
	a = m.M
	J = mn
	goto bC
bD:
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ + 1
bE:
	fR = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = J
	aZ = m.Env.PyObject_VectorcallMethod(m, mp, e+48, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto B
	}
	dp = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		fU = dp
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto B
	}
	fU = fT
bF:
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fV
	if fV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	if aZ == 0 {
		goto ab
	}
	fW = 0
	fX = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[46])))
	mr = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[85])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, aZ)
	a = m.M
	if !(fW <= ms) {
		an = aZ
		ao = 30
		ap = fW
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fZ
	if fZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		c = 1
		d = 33
		goto a
	}
	f0 = 0
	f1 = 33
	f2 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[87])))
	mu = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[88])))
	mv = m.Env.PyDict_SetItem(m, R, mt, mu)
	a = m.M
	if mv < f0 {
		an = R
		ao = f1
		ap = f0
		goto i
	}
	f3 = 0
	bh = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	mx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	my = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[46])))
	mz = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	ai = Fn7006(m, bh+775248, f3, mw, mx, my, mz)
	a = m.M
	if ai == 0 {
		jS = R
		jT = f1
		jU = 0
		jV = f3
		goto bu
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = R
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	if bi == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	f4 = 0
	f5 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[46])))
	mC = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[89])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, ai)
	a = m.M
	if !(f4 <= mD) {
		p = 33
		q = f4
		r = ai
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f6 {
		goto as
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f7
	if f7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	f8 = 0
	dq = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[49])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[91])))
	mF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	f = Fn7007(m, f8, mE, f9, f9, mF)
	a = m.M
	if f == 0 {
		c = 1
		d = 45
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		p = 46
		q = f8
		r = f
		goto c
	}
	ga = 0
	aj = 46
	gb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[92])))
	mH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[76])))
	mI = m.Env.PyDict_SetItem(m, h, mG, mH)
	a = m.M
	if mI < ga {
		F = h
		G = aj
		H = f
		I = ga
		goto e
	}
	gc = 0
	gd = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[93])))
	mK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[94])))
	mL = m.Env.PyDict_SetItem(m, h, mJ, mK)
	a = m.M
	if mL < gc {
		F = h
		G = aj
		H = f
		I = gc
		goto e
	}
	ge = 0
	gf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[95])))
	mN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[94])))
	mO = m.Env.PyDict_SetItem(m, h, mM, mN)
	a = m.M
	if mO < ge {
		F = h
		G = aj
		H = f
		I = ge
		goto e
	}
	gg = 0
	gh = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[96])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	mR = m.Env.PyDict_SetItem(m, h, mP, mQ)
	a = m.M
	if mR < gg {
		F = h
		G = aj
		H = f
		I = gg
		goto e
	}
	gi = 0
	gj = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[97])))
	mT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[98])))
	mU = m.Env.PyDict_SetItem(m, h, mS, mT)
	a = m.M
	if mU < gi {
		F = h
		G = aj
		H = f
		I = gi
		goto e
	}
	gk = 0
	gl = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[87])))
	mW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[99])))
	mX = m.Env.PyDict_SetItem(m, h, mV, mW)
	a = m.M
	if mX < gk {
		F = h
		G = aj
		H = f
		I = gk
		goto e
	}
	dr = 0
	bj = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[100])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[101])))
	t = Fn7006(m, bj+775264, dr, mY, mZ, m0, m1)
	a = m.M
	if t == dr {
		F = h
		G = aj
		H = f
		I = dr
		goto e
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cg = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[102])))
	gm = m.Env.PyObject_CallObject(m, m4, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = gm
	if gm == cg {
		jC = h
		jD = aj
		jE = t
		jF = f
		jG = cg
		goto ad
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[82])))
	gn = Fn7005(m, m6)
	a = m.M
	if gn == 0 {
		cx = h
		cy = 53
		cz = t
		cA = f
		cB = cg
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	m7 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(m7)+8)) = gn
	m8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = m8 + 3788
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
	if bk == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = m.G9
	nb = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[103])))
	if m9 != na {
		goto bG
	}
	nc = m.Env.PyDict_SetItem(m, f, gp, t)
	a = m.M
	gq = nc
bH:
	gr = 0
	if gr <= gq {
		goto bI
	}
	a4 = 46
	a5 = 0
	a6 = t
	a7 = f
	a8 = gr
	goto m
bG:
	nd = m.Env.PyObject_SetItem(m, f, gp, t)
	a = m.M
	gq = nd
	goto bH
bI:
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto at
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		p = 61
		q = 0
		r = f
		goto c
	}
	gu = 0
	bl = 61
	gv = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[104])))
	nf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[79])))
	ng = m.Env.PyDict_SetItem(m, n, ne, nf)
	a = m.M
	if ng < gu {
		x = bl
		y = n
		z = f
		A = gu
		goto d
	}
	gw = 0
	gx = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[105])))
	ni = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[78])))
	nj = m.Env.PyDict_SetItem(m, n, nh, ni)
	a = m.M
	if nj < gw {
		x = bl
		y = n
		z = f
		A = gw
		goto d
	}
	gy = 0
	gz = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[106])))
	nl = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[81])))
	nm = m.Env.PyDict_SetItem(m, n, nk, nl)
	a = m.M
	if nm < gy {
		x = bl
		y = n
		z = f
		A = gy
		goto d
	}
	ds = 0
	gA = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[87])))
	no = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[99])))
	np = m.Env.PyDict_SetItem(m, n, nn, no)
	a = m.M
	if np < ds {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	bm = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[107])))
	nr = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[70])))
	ns = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[46])))
	nt = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[108])))
	S = Fn7006(m, bm+775280, 8, nq, nr, ns, nt)
	a = m.M
	if S == 0 {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = n
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn + 1
	if bn == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	nv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nw = m.G9
	nx = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[109])))
	if nv != nw {
		goto bJ
	}
	ny = m.Env.PyDict_SetItem(m, f, gB, S)
	a = m.M
	gC = ny
bK:
	gD = 0
	if gD <= gC {
		goto bL
	}
	F = S
	G = 61
	H = f
	I = gD
	goto e
bJ:
	nz = m.Env.PyObject_SetItem(m, f, gB, S)
	a = m.M
	gC = nz
	goto bK
bL:
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	gG = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[49])))
	nB = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[91])))
	nC = m.G8
	aC = Fn7009(m, nC, nB, nA, f)
	a = m.M
	if aC == 0 {
		p = 45
		q = 0
		r = f
		goto c
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gH = 0
	gI = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[46])))
	nF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[91])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aC)
	a = m.M
	if !(gH <= nG) {
		F = aC
		G = 45
		H = f
		I = gH
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto aw
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	gN = 0
	dt = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[49])))
	gO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[110])))
	nI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[70])))
	b = Fn7007(m, gN, nH, gO, gO, nI)
	a = m.M
	if b == 0 {
		c = 1
		d = 82
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		p = 82
		q = gN
		r = b
		goto c
	}
	gP = 0
	gQ = 82
	gR = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[111])))
	nK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[112])))
	nL = m.Env.PyDict_SetItem(m, T, nJ, nK)
	a = m.M
	if nL < gP {
		F = T
		G = gQ
		H = b
		I = gP
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	nO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[113])))
	if nM != nN {
		goto bM
	}
	nP = m.Env.PyDict_SetItem(m, b, gS, T)
	a = m.M
	gT = nP
bN:
	gU = 0
	if gT < gU {
		ad = T
		ae = gQ
		af = gU
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto ax
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto bO
	}
	p = 85
	q = 0
	r = b
	goto c
bM:
	nQ = m.Env.PyObject_SetItem(m, b, gS, T)
	a = m.M
	gT = nQ
	goto bN
bO:
	gX = 0
	a0 = 85
	gY = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[92])))
	nS = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[76])))
	nT = m.Env.PyDict_SetItem(m, j, nR, nS)
	a = m.M
	if nT < gX {
		ad = j
		ae = a0
		af = gX
		goto f
	}
	gZ = 0
	g0 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[93])))
	nV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[94])))
	nW = m.Env.PyDict_SetItem(m, j, nU, nV)
	a = m.M
	if nW < gZ {
		ad = j
		ae = a0
		af = gZ
		goto f
	}
	g1 = 0
	g2 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[97])))
	nY = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[98])))
	nZ = m.Env.PyDict_SetItem(m, j, nX, nY)
	a = m.M
	if nZ < g1 {
		ad = j
		ae = a0
		af = g1
		goto f
	}
	g3 = 0
	g4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[87])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[99])))
	n2 = m.Env.PyDict_SetItem(m, j, n0, n1)
	a = m.M
	if n2 < g3 {
		ad = j
		ae = a0
		af = g3
		goto f
	}
	du = 0
	bo = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[70])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[46])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	u = Fn7006(m, bo+775296, du, n3, n4, n5, n6)
	a = m.M
	if u == du {
		ad = j
		ae = a0
		af = du
		goto f
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ch = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[102])))
	g5 = m.Env.PyObject_CallObject(m, n9, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = g5
	if g5 == ch {
		jC = j
		jD = a0
		jE = u
		jF = b
		jG = ch
		goto ad
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[82])))
	g6 = Fn7005(m, ob)
	a = m.M
	if g6 == 0 {
		cx = j
		cy = 90
		cz = u
		cA = b
		cB = ch
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	oc = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(oc)+8)) = g6
	od = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = od + 3789
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
	if bp == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	of = m.G9
	og = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[103])))
	if oe != of {
		goto bP
	}
	oh = m.Env.PyDict_SetItem(m, b, g7, u)
	a = m.M
	g8 = oh
bQ:
	g9 = 0
	if g9 <= g8 {
		goto bR
	}
	a4 = 85
	a5 = 0
	a6 = u
	a7 = b
	a8 = g9
	goto m
bP:
	oi = m.Env.PyObject_SetItem(m, b, g7, u)
	a = m.M
	g8 = oi
	goto bQ
bR:
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto ay
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		p = 102
		q = 0
		r = b
		goto c
	}
	hc = 0
	bq = 102
	hd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[104])))
	ok = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[79])))
	ol = m.Env.PyDict_SetItem(m, o, oj, ok)
	a = m.M
	if ol < hc {
		x = bq
		y = o
		z = b
		A = hc
		goto d
	}
	he = 0
	hf = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[105])))
	on = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[78])))
	oo = m.Env.PyDict_SetItem(m, o, om, on)
	a = m.M
	if oo < he {
		x = bq
		y = o
		z = b
		A = he
		goto d
	}
	hg = 0
	hh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[106])))
	oq = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[81])))
	or = m.Env.PyDict_SetItem(m, o, op, oq)
	a = m.M
	if or < hg {
		x = bq
		y = o
		z = b
		A = hg
		goto d
	}
	dv = 0
	hi = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[87])))
	ot = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[99])))
	ou = m.Env.PyDict_SetItem(m, o, os, ot)
	a = m.M
	if ou < dv {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	br = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116])))
	ow = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[70])))
	ox = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	oy = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	U = Fn7006(m, br+775312, 8, ov, ow, ox, oy)
	a = m.M
	if U == 0 {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = o
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
	if bs == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G9
	oC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[109])))
	if oA != oB {
		goto bS
	}
	oD = m.Env.PyDict_SetItem(m, b, hj, U)
	a = m.M
	hk = oD
bT:
	hl = 0
	if hl <= hk {
		goto bU
	}
	F = U
	G = 102
	H = b
	I = hl
	goto e
bS:
	oE = m.Env.PyObject_SetItem(m, b, hj, U)
	a = m.M
	hk = oE
	goto bT
bU:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto az
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		p = 106
		q = 0
		r = b
		goto c
	}
	ho = 0
	dw = 106
	hp = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[118])))
	oG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[77])))
	oH = m.Env.PyDict_SetItem(m, K, oF, oG)
	a = m.M
	if oH < ho {
		ad = K
		ae = dw
		af = ho
		goto f
	}
	dx = 0
	hq = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[87])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[99])))
	oK = m.Env.PyDict_SetItem(m, K, oI, oJ)
	a = m.M
	if oK < dx {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	bt = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[119])))
	oM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	oN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46])))
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	V = Fn7006(m, bt+775328, 8, oL, oM, oN, oO)
	a = m.M
	if V == 0 {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = K
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu + 1
	if bu == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oR = m.G9
	oS = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[121])))
	if oQ != oR {
		goto bV
	}
	oT = m.Env.PyDict_SetItem(m, b, hr, V)
	a = m.M
	hs = oT
bW:
	ht = 0
	if ht <= hs {
		goto bX
	}
	a4 = 106
	a5 = 0
	a6 = V
	a7 = b
	a8 = ht
	goto m
bV:
	oU = m.Env.PyObject_SetItem(m, b, hr, V)
	a = m.M
	hs = oU
	goto bW
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hu {
		goto aA
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hv
	if hv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = 179
		q = 0
		r = b
		goto c
	}
	hw = 0
	ci = 179
	hx = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[122])))
	oW = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[123])))
	oX = m.Env.PyDict_SetItem(m, B, oV, oW)
	a = m.M
	if oX < hw {
		x = ci
		y = B
		z = b
		A = hw
		goto d
	}
	hy = 0
	hz = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[124])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[125])))
	o0 = m.Env.PyDict_SetItem(m, B, oY, oZ)
	a = m.M
	if o0 < hy {
		x = ci
		y = B
		z = b
		A = hy
		goto d
	}
	dy = 0
	hA = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[87])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[123])))
	o3 = m.Env.PyDict_SetItem(m, B, o1, o2)
	a = m.M
	if o3 < dy {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	bv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[126])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[127])))
	W = Fn7006(m, bv+775344, 8, o4, o5, o6, o7)
	a = m.M
	if W == 0 {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	o8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
	if bw == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pa = m.G9
	pb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[128])))
	if o9 != pa {
		goto bY
	}
	pc = m.Env.PyDict_SetItem(m, b, hB, W)
	a = m.M
	hC = pc
bZ:
	hD = 0
	if hD <= hC {
		goto b0
	}
	F = W
	G = 179
	H = b
	I = hD
	goto e
bY:
	pd = m.Env.PyObject_SetItem(m, b, hB, W)
	a = m.M
	hC = pd
	goto bZ
b0:
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto aB
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	hG = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[49])))
	pf = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[110])))
	pg = m.G8
	aD = Fn7009(m, pg, pf, pe, b)
	a = m.M
	if aD == 0 {
		p = 82
		q = 0
		r = b
		goto c
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	hH = 0
	hI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[46])))
	pj = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[110])))
	pk = m.Env.PyDict_SetItem(m, pi, pj, aD)
	a = m.M
	if !(hH <= pk) {
		F = aD
		G = 82
		H = b
		I = hH
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hJ {
		goto aC
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hK
	if hK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hL {
		goto aD
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	if hM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[110])))
	a1 = Fn7005(m, pm)
	a = m.M
	if a1 == 0 {
		c = 1
		d = 188
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a1
	k = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if k == 0 {
		p = 188
		q = 0
		r = a1
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto aE
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aE:
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
b1:
	cj = 188
	l = Fn7011(m, k)
	a = m.M
	if l == 0 {
		ck = 0
		dO = k
		dP = cj
		dQ = ck
		dR = k
		dS = ck
		dT = ck
		dU = ck
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hQ {
		goto aF
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hR
	if hR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	hS = 0
	C = Fn7012(m, l)
	a = m.M
	if C != 0 {
		goto bz
	}
	cl = k
	cm = cj
	cn = l
	co = hS
	goto p
bA:
	if l == k {
		goto b2
	}
	hV = 0
	po = m.G1
	pp = m.Env.PyDict_SetItemString(m, g, po+83084, k)
	a = m.M
	if pp < hV {
		it = k
		iu = cj
		iv = hV
		goto aG
	}
b2:
	hW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hW {
		goto aH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hX
	if hX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	hY = 0
	D = m.Env.PyList_New(m, hY)
	a = m.M
	if D != 0 {
		goto b3
	}
	a4 = 188
	a5 = hY
	a6 = l
	a7 = C
	a8 = g
	goto m
b4:
	qd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qe = m.G9
	qf = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[129])))
	if qd != qe {
		goto b5
	}
	qg = m.Env.PyDict_SetItem(m, g, iw, aF)
	a = m.M
	ix = qg
b6:
	iy = 0
	if ix < iy {
		aa = bz
		ab = iy
		ac = aF
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aI
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	a2 = 212
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		dL = a2
		goto A
	}
	iB = 0
	iC = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[122])))
	qj = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[123])))
	qk = m.Env.PyDict_SetItem(m, E, qi, qj)
	a = m.M
	if qk < iB {
		aa = a2
		ab = iB
		ac = E
		goto g
	}
	iD = 0
	iE = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[124])))
	qm = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[125])))
	qn = m.Env.PyDict_SetItem(m, E, ql, qm)
	a = m.M
	if qn < iD {
		aa = a2
		ab = iD
		ac = E
		goto g
	}
	dD = 0
	iF = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[87])))
	qp = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[123])))
	qq = m.Env.PyDict_SetItem(m, E, qo, qp)
	a = m.M
	if qq < dD {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	bC = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	qs = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[70])))
	qt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	qu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	Y = Fn7006(m, bC+775392, 8, qr, qs, qt, qu)
	a = m.M
	if Y == 0 {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	qv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	if bD == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	qw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qx = m.G9
	qy = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[128])))
	if qw != qx {
		goto b7
	}
	qz = m.Env.PyDict_SetItem(m, g, iG, Y)
	a = m.M
	iH = qz
b8:
	iI = 0
	if iI <= iH {
		goto b9
	}
	ct = D
	cu = a2
	cv = Y
	cw = iI
	goto r
aG:
	ct = it
	cu = iu
	cv = 0
	cw = iv
	goto r
b3:
	pq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pr = m.G9
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[132])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[111])))
	if pq != pr {
		goto ca
	}
	ps = m.Env.PyDict_SetItem(m, g, h1, h0)
	a = m.M
	h2 = ps
cb:
	dz = 0
	if dz <= h2 {
		goto cc
	}
	cr = 189
	cs = dz
	goto s
ca:
	pt = m.Env.PyObject_SetItem(m, g, h1, h0)
	a = m.M
	h2 = pt
	goto cb
cc:
	cp = 191
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		cr = cp
		cs = dz
		goto s
	}
	h3 = 0
	h4 = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[92])))
	pv = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[76])))
	pw = m.Env.PyDict_SetItem(m, v, pu, pv)
	a = m.M
	if pw < h3 {
		aG = h3
		goto j
	}
	h5 = 0
	h6 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[93])))
	py = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[94])))
	pz = m.Env.PyDict_SetItem(m, v, px, py)
	a = m.M
	if pz < h5 {
		aG = h5
		goto j
	}
	h7 = 0
	h8 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[95])))
	pB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[94])))
	pC = m.Env.PyDict_SetItem(m, v, pA, pB)
	a = m.M
	if pC < h7 {
		aG = h7
		goto j
	}
	h9 = 0
	ia = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[96])))
	pE = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[94])))
	pF = m.Env.PyDict_SetItem(m, v, pD, pE)
	a = m.M
	if pF < h9 {
		aG = h9
		goto j
	}
	ib = 0
	ic = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[97])))
	pH = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[98])))
	pI = m.Env.PyDict_SetItem(m, v, pG, pH)
	a = m.M
	if pI < ib {
		aG = ib
		goto j
	}
	id = 0
	ie = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[87])))
	pK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[99])))
	pL = m.Env.PyDict_SetItem(m, v, pJ, pK)
	a = m.M
	if pL < id {
		aG = id
		goto j
	}
	dA = 0
	bx = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[133])))
	pN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[70])))
	pO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[46])))
	pP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[134])))
	w = Fn7006(m, bx+775360, dA, pM, pN, pO, pP)
	a = m.M
	if w == dA {
		aG = dA
		goto j
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	pR = m.Env.PyList_Append(m, D, w)
	a = m.M
	dB = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[102])))
	ig = m.Env.PyObject_CallObject(m, pT, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = ig
	if ig == dB {
		ii = cp
		goto cd
	}
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[82])))
	ih = Fn7005(m, pV)
	a = m.M
	if ih != 0 {
		goto ce
	}
	ii = 198
cd:
	ag = D
	aq = ii
	ar = v
	as = l
	at = C
	au = dB
	av = 0
	aw = g
	ax = w
	goto k
ce:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	pW = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(pW)+8)) = ih
	pX = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = pX + 3790
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	if by == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	pY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pZ = m.G9
	p0 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[103])))
	if pY != pZ {
		goto cf
	}
	p1 = m.Env.PyDict_SetItem(m, g, ij, w)
	a = m.M
	ik = p1
cg:
	il = 0
	if ik < il {
		aa = cp
		ab = il
		ac = w
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aJ:
	bz = 206
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		dL = bz
		goto A
	}
	io = 0
	ip = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[87])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[135])))
	p5 = m.Env.PyDict_SetItem(m, X, p3, p4)
	a = m.M
	if p5 < io {
		aa = bz
		ab = X
		ac = io
		goto g
	}
	dC = 0
	bA = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[136])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[137])))
	aE = Fn7006(m, bA+775376, dC, p6, p7, p8, p9)
	a = m.M
	if aE == dC {
		aa = bz
		ab = X
		ac = dC
		goto g
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	if bB == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iq
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aE
	aF = Fn7014(m, qc, e+52, -2147483647)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	if aF != 0 {
		goto b4
	}
	it = D
	iu = bz
	iv = iq
	goto aG
cf:
	p2 = m.Env.PyObject_SetItem(m, g, ij, w)
	a = m.M
	ik = p2
	goto cg
b5:
	qh = m.Env.PyObject_SetItem(m, g, iw, aF)
	a = m.M
	ix = qh
	goto b6
b7:
	qA = m.Env.PyObject_SetItem(m, g, iG, Y)
	a = m.M
	iH = qA
	goto b8
b9:
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iJ {
		goto aL
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iK
	if iK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	dE = 219
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		dL = dE
		goto A
	}
	iL = 0
	iM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[122])))
	qC = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[123])))
	qD = m.Env.PyDict_SetItem(m, Q, qB, qC)
	a = m.M
	if qD < iL {
		cq = iL
		goto t
	}
	iN = 0
	iO = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[124])))
	qF = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[125])))
	qG = m.Env.PyDict_SetItem(m, Q, qE, qF)
	a = m.M
	if qG < iN {
		cq = iN
		goto t
	}
	iP = 0
	iQ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[87])))
	qI = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[123])))
	qJ = m.Env.PyDict_SetItem(m, Q, qH, qI)
	a = m.M
	if qJ < iP {
		cq = iP
		goto t
	}
	dF = 0
	bE = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[139])))
	qL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[70])))
	qM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[46])))
	qN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[140])))
	Z = Fn7006(m, bE+775408, dF, qK, qL, qM, qN)
	a = m.M
	if Z == dF {
		cq = dF
		goto t
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Q
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF + 1
	if bF == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	qP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qQ = m.G9
	qR = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[141])))
	if qP != qQ {
		goto ch
	}
	qS = m.Env.PyDict_SetItem(m, g, iR, Z)
	a = m.M
	iS = qS
ci:
	iT = 0
	if iS < iT {
		aa = dE
		ab = iT
		ac = Z
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iU {
		goto aM
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iV
	if iV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[69])))
	ak = Fn7009(m, C, qV, l, g)
	a = m.M
	if ak != 0 {
		goto cj
	}
	cr = 188
	cs = 0
	goto s
ch:
	qT = m.Env.PyObject_SetItem(m, g, iR, Z)
	a = m.M
	iS = qT
	goto ci
cj:
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	Fn7015(m, D, ak)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iW {
		goto aN
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iX
	if iX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iY = 0
	iZ = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[46])))
	qY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[69])))
	qZ = m.Env.PyDict_SetItem(m, qX, qY, ak)
	a = m.M
	if !(iY <= qZ) {
		jv = 188
		jw = iY
		jx = l
		jy = C
		jz = g
		jA = ak
		goto ae
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i0 {
		goto aO
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i1
	if i1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aO:
	i2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i2 {
		goto aP
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i3
	if i3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto aQ
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i6 {
		goto aR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i7
	if i7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = 1
		d = 225
		goto a
	}
	i8 = 0
	dG = 225
	i9 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[118])))
	q1 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[77])))
	q2 = m.Env.PyDict_SetItem(m, L, q0, q1)
	a = m.M
	if q2 < i8 {
		bK = dG
		bL = L
		bM = i8
		goto o
	}
	dH = 0
	ja = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[87])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[66])))
	q5 = m.Env.PyDict_SetItem(m, L, q3, q4)
	a = m.M
	if q5 < dH {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	bG = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[142])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[143])))
	al = Fn7006(m, bG+775424, 8, q6, q7, q8, q9)
	a = m.M
	if al == 0 {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = L
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH + 1
	if bH == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	jb = 0
	jc = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[46])))
	rc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[142])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, al)
	a = m.M
	if !(jb <= rd) {
		p = 225
		q = jb
		r = al
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = 1
		d = 229
		goto a
	}
	jf = 0
	dI = 229
	jg = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[144])))
	rf = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[98])))
	rg = m.Env.PyDict_SetItem(m, N, re, rf)
	a = m.M
	if rg < jf {
		p = dI
		q = jf
		r = N
		goto c
	}
	jh = 0
	ji = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[87])))
	ri = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[98])))
	rj = m.Env.PyDict_SetItem(m, N, rh, ri)
	a = m.M
	if rj < jh {
		p = dI
		q = jh
		r = N
		goto c
	}
	dJ = 0
	bI = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145])))
	rl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[70])))
	rm = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[46])))
	rn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	am = Fn7006(m, bI+775440, dJ, rk, rl, rm, rn)
	a = m.M
	if am == dJ {
		p = dI
		q = dJ
		r = N
		goto c
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = N
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	if bJ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	jj = 0
	jk = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[46])))
	rq = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[145])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, am)
	a = m.M
	if !(jj <= rr) {
		bK = 229
		bL = am
		bM = jj
		goto o
	}
	jl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jl {
		goto aT
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jm
	if jm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto b
	}
	jn = 0
	jo = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[46])))
	rt = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[147])))
	ru = m.Env.PyDict_SetItem(m, rs, rt, a3)
	a = m.M
	if !(jn <= ru) {
		bK = 1
		bL = a3
		bM = jn
		goto o
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jp {
		goto h
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jq
	if jq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aY:
	rC = m.Env.PyErr_Occurred(m)
	a = m.M
	if rC != 0 {
		goto h
	}
	rD = m.G1
	rE = m.G3
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+34757)
	a = m.M
	goto h
a0:
	kk = 0
	goto a1
}
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, kc, b, dV, bA, dW, cr, dX, cs, dY, ct, dZ, kd, ke, cu, d0 int32
	var cv, d1, cw, d2, bB, kf, kg, kh, ki, kj, d3, d4, cx, cy, kk, cz int32
	var cA, aw, ax, kl, km, kn, ko, d5, aM, aN, c, bC, d6, kp, cB, kq int32
	var aO, d7, d8, kr, ks, kt, d9, cC, U, ku, kv, bD, bE, ea, eb, ec int32
	var ed, aP, ee, ay, ef, kw, eg, eh, ei, ej, ek, e, cD, aQ, kx, ky int32
	var kz, kA, el, em, en, eo, ep, kB, cE, kC, aR, eq, er, kD, kE, kF int32
	var es, cF, ae, kG, et, kH, eu, kI, kJ, w, cG, ev, ew, ex, kK, kL int32
	var bF, bG, ey, ez, eA, eB, eC, az, aS, eD, x, eE, eF, eG, eH, eI int32
	var eJ, kM, kN, kO, kP, eK, eL, eM, eN, eO, eP, kQ, eQ, kR, eR, kS int32
	var kT, H, eS, kU, eT, kV, eU, kW, kX, n, kY, kZ, k0, eV, eW, cH int32
	var k1, cI, bH, eX, I, cJ, eY, k2, cK, k3, aT, eZ, e0, k4, k5, k6 int32
	var e1, cL, e2, e3, k7, cM, k8, aU, e4, e5, k9, la, lb, e6, cN, af int32
	var lc, e7, ld, e8, le, lf, y, cO, e9, fa, fb, lg, lh, bI, bJ, fc int32
	var fd, fe, ff, fg, fh, aA, fi, z, fj, fk, cP, cQ, fl, fm, bK, li int32
	var lj, lk, ll, fn, fo, fp, fq, fr, aB, lm, cR, ag, ln, fs, cS, ft int32
	var cT, fu, lo, bL, A, B, lp, fv, lq, fw, lr, ls, aV, aW, lt, lu int32
	var lv, cU, fx, lw, cV, lx, aX, fy, fz, ly, lz, lA, fA, cW, cX, fB int32
	var lB, fC, lC, lD, lE, lF, bM, fD, fE, lG, cY, lH, aY, fF, fG, lI int32
	var lJ, lK, fH, cZ, lL, fI, lM, lN, ah, lO, fJ, lP, fK, lQ, lR, C int32
	var c0, fL, fM, fN, lS, lT, bN, bO, fO, fP, fQ, fR, fS, fT, aC, fU int32
	var D, fV, fW, fX, c1, fY, fZ, f0, lU, lV, lW, lX, f1, f2, f3, f4 int32
	var f5, f6, aD, lY, c2, ai, lZ, f7, c3, f8, c4, f9, l4, bP, aj, ak int32
	var l5, ga, l6, gb, l7, l8, v, aZ, l9, ma, mb, aE, mc, c5, al, md int32
	var gc, c6, gd, c7, ge, me, am, an, ao, mf, gf, mg, gg, mh, mi, J int32
	var gh, gi, gj, gk, mj, mk, ml, mm, bQ, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, aF, mn, mo, mp, bR, gx, gy, gz, i, c8, mq, mr int32
	var K, V, ms, mt, bS, bT, gA, gB, gC, gD, gE, a0, c9, gF, mu, mv int32
	var W, gG, f, gH, gI, gJ, gK, gL, gM, mw, mx, gN, gO, a1, gP, my int32
	var gQ, da, gR, gS, a2, mz, mA, mB, mC, db, gT, gU, mD, mE, mF, a3 int32
	var gV, dc, gW, gX, dd, gY, a4, a5, gZ, o, g0, g1, de, mG, df, aG int32
	var a6, g2, g3, g4, dg, mH, g5, g6, mI, mJ, mK, g7, mL, mM, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, p, d, a7, dh, mN, mO, mP, mQ, hh int32
	var di, hi, mR, hj, mS, mT, mU, mV, a8, mW, hk, mX, mY, bU, dj, hl int32
	var a9, hm, aH, hn, dk, ho, mZ, dl, hp, m0, dm, dn, hq, ba, hr, hs int32
	var ht, hu, q, r, s, bb, bc, bd, be, hv, bV, hw, hx, hy, hz, hA int32
	var hB, hC, X, m1, m2, bW, bX, hD, hE, hF, hG, bf, aI, hH, hI, m3 int32
	var m4, Y, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, j, hS, m5, m6, hT int32
	var hU, bg, hV, m7, hW, do, hX, hY, bh, m8, m9, na, nb, dp, hZ, h0 int32
	var h1, nc, nd, ne, bi, h2, dq, h3, dr, h4, h5, bj, bk, h6, t, bY int32
	var h7, h8, ds, nf, dt, aJ, bl, h9, ia, ib, du, ng, ic, id, nh, ni int32
	var nj, dv, nk, nl, ie, ig, ih, ii, ij, ik, il, im, in, k, bm, L int32
	var dw, nm, nn, no, np, io, ip, bn, iq, ir, is, dx, it, bo, iu, bZ int32
	var iv, iw, ix, iy, b0, iz, iA, iB, iC, iD, iE, iF, dy, dz, dA, dB int32
	var dC, E, F, dD, dE, dF, iG, b1, iH, iI, iJ, iK, iL, iM, Z, nq int32
	var nr, b2, b3, iN, iO, iP, iQ, bp, aK, iR, iS, ns, nt, aa, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, l, i2, nu, nv, i3, i4, b4, i5, nw int32
	var i6, b5, i7, i8, bq, nx, ny, nz, nA, dG, i9, ja, jb, nB, nC, nD int32
	var br, jc, bs, jd, bt, bu, je, u, b6, jf, jg, dH, nE, dI, aL, bv int32
	var jh, ji, jj, b7, nF, jk, nG, nH, jl, jm, jn, jo, jp, nI, nJ, nK int32
	var jq, jr, js, jt, ju, jv, ab, G, bw, dJ, jw, jx, jy, ap, jz, jA int32
	var bx, jB, jC, dK, ac, ad, jD, dL, dM, g, h, b8, N, O, P, Q int32
	var R, S, T, b9, jE, jF, ca, jG, jH, cb, jI, jJ, cc, jK, jL, jM int32
	var dN, dO, dP, dQ, dR, dS, dT, cd, ce, cf, cg, ch, ci, cj, jN, jO int32
	var aq, ar, as, at, au, av, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var ck, jZ, j0, cl, j1, j2, cm, j3, j4, by, cn, nL, nM, nN, co, j5 int32
	var j6, cp, j7, j8, cq, j9, ka, kb, bz int32
	var nO, nP int64
	_, _, _, _, _, _, _, _, _, _, _ = kh, mC, mF, mK, nb, ne, nj, nA, nD, nK, nN
	dU = 0
	kc = m.G0
	b = kc - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	dV = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nP
	if l3 == dU {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto h
	}
	if bA == 0 {
		goto ad
	}
	dW = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB + 32153
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB + 21592
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bB+102398, b+144)
	a = m.M
i:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cp == 0 {
		goto q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j7 {
		goto q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j8
	if j8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cq == 0 {
		goto r
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j9 {
		goto r
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ka
	if ka != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
r:
	kb = m.G1
	Fn10078(m, kb+32121, 528, kb+1982)
	a = m.M
	bz = 0
j:
	m.G0 = b + 256
	return bz
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if co == 0 {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = j6
	if j6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn + 32153
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn + 21592
	nL = m.G15
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, cn+102398, b+176)
	a = m.M
	goto h
bt:
	by = ax + 2
	goto f
bu:
	by = ax + 3
	goto f
bv:
	by = l2 + cy
	goto f
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	d6 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[150])))
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[151])))
	kq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cB, kq)
	a = m.M
	if aO == bC {
		goto bw
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	U = aO
by:
	ku = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kv = m.G28
	if ku == kv {
		goto bz
	}
	aP = U
	ee = b + 228
	ay = 0
	ef = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ay
	kw = Fn10073(m, aP, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kw
	if ay == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if e != 0 {
		goto bB
	}
	cD = ei
ah:
	aQ = 0
	N = aQ
	O = aQ
	P = cD
	Q = aQ
	R = aQ
	S = aQ
	T = 531
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b9 == 0 {
		goto t
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == 0 {
		goto u
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jG {
		goto u
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jH
	if jH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cb == 0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jI {
		goto v
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jJ
	if jJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cc == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jM = m.G1
	Fn10078(m, jM+32121, T, jM+1982)
	a = m.M
	dN = N
	dO = O
	dP = P
	dQ = Q
	dR = R
	dS = S
	dT = 0
bC:
	if dO == 0 {
		aq = dN
		ar = dP
		as = dQ
		at = dR
		au = dS
		av = dT
		goto x
	}
	cd = dN
	ce = dO
	cf = dP
	cg = dQ
	ch = dR
	ci = dS
	cj = dT
bD:
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aq = cd
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
x:
	if aq == 0 {
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jP {
		goto y
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jQ
	if jQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jR {
		goto z
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jS
	if jS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	jT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jT {
		goto A
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jU
	if jU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if au == 0 {
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jV {
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jW
	if jW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	if ar == 0 {
		goto C
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jX {
		goto C
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY
	if jY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ck == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jZ {
		goto D
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j0
	if j0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cl == 0 {
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j1 {
		goto E
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j2
	if j2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cm == 0 {
		bz = av
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j3 {
		bz = av
		goto j
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j4
	if j4 != 0 {
		bz = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bz = av
	goto j
ai:
	d3 = 3
	d4 = l2 & d3
	if d4 == d3 {
		cA = l2
		goto bE
	}
	cx = b + 208 + l2<<2
	cy = 0
bF:
	kk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if kk == 0 {
		goto bv
	}
	cz = cy + 1
	if d4^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bF
	}
	cA = l2 + cz
bE:
	if uint32(l2) < 3 {
		goto k
	}
	aw = b + 208 + cA<<2
	ax = cA
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if kl == 0 {
		by = ax
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if km != 0 {
		goto bH
	}
	by = ax + 1
	goto f
bq:
	ki = m.G1
	kj = Fn10180(m, l3, dW, b+224, b+208, l2, bA, ki+32153)
	a = m.M
	if kj < 0 {
		goto h
	}
	goto ai
ad:
	if l2 != 3 {
		goto bs
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d2 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	goto k
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ct
	kd = m.G1
	ke = Fn10180(m, l3, dW, b+224, b+208, l2, bA, kd+32153)
	a = m.M
	if ke < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ai
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cs
	goto ae
br:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cr
	goto af
bH:
	kn = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if kn == 0 {
		goto bt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if ko == 0 {
		goto bu
	}
	d5 = ax + 4
	if d5 != 3 {
		aw = aw + 16
		ax = d5
		goto bG
	}
	goto k
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kx = m.G23
	if aM == kx {
		goto aj
	}
	ky = m.G24
	if aM == ky {
		goto aj
	}
	kz = m.G5
	if aM != kz {
		goto bO
	}
aj:
	kA = m.G23
	en = base.B2i32(aM == kA)
bP:
	if en == 0 {
		goto ak
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	ep = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[150])))
	cE = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[152])))
	kC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kB, cE, kC)
	a = m.M
	if aR == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aR
	ae = aR
bS:
	kG = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[153])))
	kH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eu == 0 {
		goto bT
	}
	kI = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, ae, et)
	a = m.M
	w = kI
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	cG = 532
	if w == 0 {
		dM = cG
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ex
	kK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kL = m.G28
	if kK == kL {
		goto bV
	}
	eC = b + 228
	az = ex
	aS = w
	eD = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = az
	x = Fn10073(m, aS, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	if az == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto am
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
am:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eJ
	if x == eJ {
		g = eG
		h = cG
		goto a
	}
	kM = m.G23
	if x == kM {
		goto an
	}
	kN = m.G24
	if x == kN {
		goto an
	}
	kO = m.G5
	if x != kO {
		goto bX
	}
an:
	kP = m.G23
	eM = base.B2i32(x == kP)
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto ao
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	if eM == eP {
		goto ak
	}
	kQ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[154])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if eR == 0 {
		goto bZ
	}
	kS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	H = kS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	eS = 0
	if H != 0 {
		goto b1
	}
	g = eS
	h = 533
a:
	b8 = 0
	N = b8
	O = e
	P = g
	Q = b8
	R = b8
	S = b8
	T = h
	goto d
bw:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ap
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, d8, ks)
	a = m.M
	if kt != 0 {
		goto b2
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d9
	cD = d9
	goto ah
ap:
	cC = Fn10081(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	if cC != 0 {
		U = cC
		goto by
	}
	cD = 0
	goto ah
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bz:
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eb + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bE
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aP = bE
	ee = b + 224
	ay = bD
	ef = 2
	goto bA
bO:
	el = 0
	em = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if el <= em {
		en = em
		goto bP
	}
	g = el
	h = 532
	goto a
F:
	g = 0
	h = dM
	goto a
ar:
	dL = 0
	N = H
	O = e
	P = eS
	Q = dL
	R = dL
	S = dL
	T = 534
	goto d
e:
	jD = 0
	N = H
	O = e
	P = ac
	Q = I
	R = jD
	S = jD
	T = ad
	goto d
l:
	ac = 0
	ad = 539
	goto e
as:
	nq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nr = m.G28
	if nq == nr {
		goto b5
	}
	bp = Z
	aK = 0
	iR = b + 224 | 4
	iS = -2147483647
b6:
	ns = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aK
	nt = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	if aa == 0 {
		goto l
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = iT + 1
b7:
	iU = m.Env.PyObject_Vectorcall(m, bp, iR, iS, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iU
	if aK == 0 {
		goto H
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iV {
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iW
	if iW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iX {
		goto at
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iY
	if iY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
au:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	if iU == i1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nu = m.G29
	if i2 == nu {
		goto b8
	}
	nv = m.G12
	if i2 != nv {
		goto b9
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i3 != 2 {
		bq = i3
		goto av
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		i6 = i4
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i5 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i6 = nw
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b5
	bt = b5
	bu = b4
aw:
	je = *(*int32)(unsafe.Add(a, uint32(l)))
	if je <= 1073741823 {
		goto cc
	}
	ab = bt
	G = bu
	bw = b + 240
m:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = dJ
	jw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jy
	ap = m.Env.PyNumber_Add(m, ab, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
	if ap != 0 {
		goto cd
	}
	N = G
	O = e
	P = dJ
	Q = I
	R = ab
	S = 0
	T = 542
	goto d
ak:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[150])))
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[152])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cM, k8)
	a = m.M
	if aU == e2 {
		goto ce
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aU
	af = aU
cg:
	lc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[156])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if e8 == 0 {
		goto ch
	}
	le = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, af, e7)
	a = m.M
	y = le
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	cO = 544
	if y == 0 {
		dM = cO
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto ay
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fb
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lh = m.G28
	if lg == lh {
		goto cj
	}
	fg = b + 228
	fh = y
	aA = fb
	fi = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	z = Fn10073(m, fh, fg, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	if aA == 0 {
		goto I
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if z != 0 {
		goto cl
	}
	bK = 0
	N = bK
	O = e
	P = bK
	Q = bK
	R = cP
	S = bK
	T = cO
	goto d
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aA
	}
	kD = m.G17
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, er, kE)
	a = m.M
	if kF != 0 {
		goto cm
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	g = es
	h = 532
	goto a
aA:
	cF = Fn10081(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	if cF != 0 {
		ae = cF
		goto bS
	}
	g = 0
	h = 532
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bT:
	kJ = m.Env.PyObject_GetAttr(m, ae, et)
	a = m.M
	w = kJ
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ez {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ez + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eC = b + 224
	az = bF
	aS = bG
	eD = 2
	goto bW
bX:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eL < eK {
		g = eK
		h = cG
		goto a
	}
	eM = eL
	goto bY
bZ:
	kT = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	H = kT
	goto b0
b1:
	kU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[157])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if eU == 0 {
		goto cp
	}
	kW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	n = kW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	if n == 0 {
		goto ar
	}
	kY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kZ = m.G12
	if kY != kZ {
		goto aC
	}
	k0 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if k0 == 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if eV <= 1073741823 {
		goto cr
	}
	I = n
J:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cJ
	eY = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[150])))
	cK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[158])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cK, k3)
	a = m.M
	if aT == cJ {
		goto cs
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aT
	Z = aT
	goto as
cp:
	kX = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	n = kX
	goto cq
aD:
	if 1073741823 < cI {
		I = bH
		goto J
	}
	eX = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		I = bH
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	I = bH
	goto J
aC:
	cH = m.Env.PySequence_List(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	if cH == 0 {
		goto ar
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = k1
	bH = cH
	goto aD
cr:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eW
	cI = eW
	bH = n
	goto aD
cs:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	k4 = m.G17
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, e0, k5)
	a = m.M
	if k6 != 0 {
		goto cu
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	ac = e1
	ad = 539
	goto e
aE:
	cL = Fn10081(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	if cL != 0 {
		Z = cL
		goto as
	}
	goto l
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ce:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, e5, la)
	a = m.M
	if lb != 0 {
		goto cv
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	g = e6
	h = 544
	goto a
aF:
	cN = Fn10081(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	if cN != 0 {
		af = cN
		goto cg
	}
	g = 0
	h = 544
	goto a
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ch:
	lf = m.Env.PyObject_GetAttr(m, af, e7)
	a = m.M
	y = lf
	goto ci
cj:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fc + 1
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	fg = b + 224
	fh = bJ
	aA = bI
	fi = 2
	goto ck
cl:
	li = m.G23
	if z == li {
		goto aH
	}
	lj = m.G24
	if z == lj {
		goto aH
	}
	lk = m.G5
	if z != lk {
		goto cy
	}
aH:
	ll = m.G23
	fp = base.B2i32(z == ll)
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if fp == 0 {
		goto cA
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cR = lm
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ag == 0 {
		goto cC
	}
	ln = m.G5
	if ag != ln {
		goto cD
	}
cC:
	fs = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if fs != 0 {
		cR = fs
		goto cB
	}
	cS = 0
	bL = cS
	A = cS
	B = cS
cE:
	lp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[159])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fw == 0 {
		goto cF
	}
	lr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	aV = lr
cG:
	if aV != 0 {
		goto cH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	lt = m.G18
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = Fn10190(m, aB, lu)
	a = m.M
	if lv != 0 {
		goto cI
	}
	E = aW
	F = 546
c:
	dD = E
	dE = 0
	dF = F
aJ:
	iG = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bL
	if b1 == 0 {
		goto K
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iH {
		goto K
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iI
	if iI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iJ {
		goto L
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		goto M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto M
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	N = 0
	O = e
	P = dD
	Q = dE
	R = cP
	S = aV
	T = dF
	goto d
cy:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fo < fn {
		g = fn
		h = cO
		goto a
	}
	fp = fo
	goto cz
n:
	E = 0
	F = 551
	goto c
N:
	dN = 0
	dO = e
	dP = dy
	dQ = dz
	dR = dA
	dS = dB
	dT = dC
	goto bC
aK:
	m1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m2 = m.G28
	if m1 == m2 {
		goto cJ
	}
	bf = X
	aI = 0
	hH = b + 224 | 4
	hI = -2147483647
cK:
	m3 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aI
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Y
	if Y == 0 {
		goto n
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ + 1
cL:
	hK = m.Env.PyObject_Vectorcall(m, bf, hH, hI, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hK
	if aI == 0 {
		goto O
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto O
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto aL
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hP {
		goto aM
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hQ
	if hQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hR
	if hK == hR {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m5 = m.G29
	if hS == m5 {
		goto cM
	}
	m6 = m.G12
	if hS != m6 {
		goto cN
	}
	hT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hT != 2 {
		bh = hT
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hV {
		hW = hU
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hV + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hW = m7
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(do)))
	if hX <= 1073741823 {
		dr = do
		h4 = hX
		h5 = bg
		goto aO
	}
	bj = do
	bk = bg
aP:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h6 <= 1073741823 {
		goto cP
	}
	k = bj
	bm = b + 240
	L = bk
o:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dw
	nm = m.G23
	if k == nm {
		goto aQ
	}
	nn = m.G24
	if k == nn {
		goto aQ
	}
	no = m.G5
	if k != no {
		goto cQ
	}
aQ:
	np = m.G23
	ip = base.B2i32(k == np)
cR:
	if ip == 0 {
		goto cS
	}
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	if bn != 0 {
		goto cT
	}
	bZ = 558
P:
	dD = L
	dE = k
	dF = bZ
	goto aJ
g:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bP
	if bV == 0 {
		goto Q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hw {
		goto Q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hx
	if hx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	if ak == 0 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hy {
		goto R
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz
	if hz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	hA = 0
	if aj == hA {
		goto S
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto S
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	N = 0
	O = e
	P = be
	Q = bb
	R = hA
	S = bc
	T = bd
	goto d
b:
	bb = 0
	bc = q
	bd = r
	be = s
	goto g
T:
	q = i
	r = V
	s = 0
	goto b
aR:
	if hn == 0 {
		goto cU
	}
	dk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	if dk != 0 {
		goto cV
	}
	bb = d
	bc = i
	bd = 588
	be = p
	goto g
U:
	bU = 0
	dj = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	hl = 591
	if dj == bU {
		g = bU
		h = hl
		goto a
	}
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	if a9 == 0 {
		g = bU
		h = hl
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aH
	dy = aH
	dz = aH
	dA = aH
	dB = aH
	dC = a9
	goto N
aS:
	lO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[156])))
	lP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fK == 0 {
		goto cX
	}
	lQ = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, ah, fJ)
	a = m.M
	C = lQ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = C
	c0 = 560
	if C == 0 {
		dM = c0
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fN
	lS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lT = m.G28
	if lS == lT {
		goto cZ
	}
	fS = b + 228
	fT = C
	aC = fN
	fU = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aC
	D = Fn10073(m, fT, fS, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
	if aC == 0 {
		goto V
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fV {
		goto V
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fW
	if fW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fX
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fY {
		goto aU
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = fZ
	if fZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f0
	if D == f0 {
		g = fX
		h = c0
		goto a
	}
	lU = m.G23
	if D == lU {
		goto aV
	}
	lV = m.G24
	if D == lV {
		goto aV
	}
	lW = m.G5
	if D != lW {
		goto c1
	}
aV:
	lX = m.G23
	f3 = base.B2i32(D == lX)
c2:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aW
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f6
	if f3 == f6 {
		goto U
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	c2 = lY
c3:
	ai = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ai == 0 {
		goto c4
	}
	lZ = m.G5
	if ai != lZ {
		goto c5
	}
c4:
	f7 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if f7 != 0 {
		c2 = f7
		goto c3
	}
	c3 = 0
	bP = c3
	aj = c3
	ak = c3
c6:
	l5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[159])))
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gb == 0 {
		goto c7
	}
	l7 = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, e, ga)
	a = m.M
	v = l7
c8:
	if v != 0 {
		goto c9
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
	l9 = m.G18
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn10190(m, aD, ma)
	a = m.M
	if mb != 0 {
		goto da
	}
	q = 0
	r = 565
	s = aZ
	goto b
db:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn10055(m, lL)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fI
	lM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn10055(m, lM)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn10055(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fI
	Fn10195(m, aB, A, bL, B)
	a = m.M
	goto U
cA:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fD
	fE = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[150])))
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[152])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cY, lH)
	a = m.M
	if aY == fD {
		goto dc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	ah = aY
	goto aS
cD:
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ft + 1
de:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fu + 1
df:
	lo = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	bL = ag
	A = cT
	B = lo
	goto cE
cF:
	ls = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	aV = ls
	goto cG
cI:
	cX = m.G1
	Fn10078(m, cX+32121, 546, cX+1982)
	a = m.M
	Fn10191(m, aB, b+244, b+240, b+248)
	a = m.M
	fB = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[160])))
	fC = Fn10197(m, aN, lB)
	a = m.M
	if fB <= fC {
		goto dg
	}
	E = fB
	F = 548
	goto c
cH:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	fx = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[150])))
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[158])))
	lx = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cV, lx)
	a = m.M
	if aX == cU {
		goto dh
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	X = aX
	goto aK
dh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto aX
	}
	ly = m.G17
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fz, lz)
	a = m.M
	if lA != 0 {
		goto dj
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	E = fA
	F = 551
	goto c
aX:
	cW = Fn10081(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cW
	if cW != 0 {
		X = cW
		goto aK
	}
	goto n
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dg:
	if fC == 0 {
		goto db
	}
	lC = m.Env.PyThreadState_Get(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn10105(m, lC, lD, lE, lF)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	E = bM
	F = 549
	goto c
dc:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto aY
	}
	lI = m.G17
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fG, lJ)
	a = m.M
	if lK != 0 {
		goto dk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fH
	g = fH
	h = 560
	goto a
aY:
	cZ = Fn10081(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	if cZ != 0 {
		ah = cZ
		goto aS
	}
	g = 0
	h = 560
	goto a
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	lR = m.Env.PyObject_GetAttr(m, ah, fJ)
	a = m.M
	C = lR
	goto cY
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fO + 1
dl:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fP {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fP + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bO
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	fS = b + 224
	fT = bO
	aC = bN
	fU = 2
	goto c0
c1:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f2 < f1 {
		g = f1
		h = c0
		goto a
	}
	f3 = f2
	goto c2
c5:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f8 + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f9 + 1
do:
	l4 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	bP = ai
	aj = l4
	ak = c4
	goto c6
c7:
	l8 = m.Env.PyObject_GetAttr(m, e, ga)
	a = m.M
	v = l8
	goto c8
dp:
	Fn10195(m, aE, an, am, ao)
	a = m.M
	q = v
	r = 579
	s = aF
	goto b
da:
	di = m.G1
	Fn10078(m, di+32121, 565, di+1982)
	a = m.M
	Fn10191(m, aD, b+244, b+252, b+240)
	a = m.M
	hi = 0
	mR = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[160])))
	hj = Fn10197(m, aN, mR)
	a = m.M
	if hi <= hj {
		goto dq
	}
	q = 0
	r = 567
	s = hi
	goto b
c9:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	c5 = mc
dr:
	al = *(*int32)(unsafe.Add(a, uint32(c5)))
	if al == 0 {
		goto ds
	}
	md = m.G5
	if al != md {
		goto dt
	}
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if gc != 0 {
		c5 = gc
		goto dr
	}
	c6 = 0
	am = c6
	an = c6
	ao = c6
du:
	mf = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[161])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gg == 0 {
		goto dv
	}
	mh = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, c, gf)
	a = m.M
	J = mh
dw:
	if J == 0 {
		goto a0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(gh)+56))
	if gj == 0 {
		goto a1
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto a1
	}
	mj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	bQ = mj
a2:
	if bQ == 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if an == gq {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	if ao == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	i = bQ
dx:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[158])))
	K = Fn10068(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K
	V = 584
	if K == c8 {
		q = i
		r = V
		s = c8
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mt = m.G28
	if ms == mt {
		goto dy
	}
	gE = -2147483647
	a0 = K
	c9 = 0
	gF = b + 224 | 4
dz:
	mu = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = W
	if W == 0 {
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gG + 1
dA:
	f = m.Env.PyObject_Vectorcall(m, a0, gF, gE, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn10055(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto a5
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a6:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	if f == gL {
		goto T
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mw = m.G29
	if gM == mw {
		goto dB
	}
	mx = m.G12
	if gM != mx {
		goto dC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gN != 2 {
		a2 = gN
		goto a7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gP {
		gQ = gO
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP + 1
	my = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gQ = my
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a1
	da = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(da)))
	if gR <= 1073741823 {
		gX = a1
		dd = da
		gY = gR
		goto a8
	}
	a4 = a1
	a5 = da
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if gZ <= 1073741823 {
		goto dE
	}
	p = a4
	d = a5
	a7 = b + 252
p:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dh
	mN = m.G23
	if d == mN {
		goto ba
	}
	mO = m.G24
	if d == mO {
		goto ba
	}
	mP = m.G5
	if d != mP {
		goto dF
	}
ba:
	mQ = m.G23
	hn = base.B2i32(d == mQ)
	goto aR
dt:
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gd + 1
dG:
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ge {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ge + 1
dH:
	me = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	an = c7
	ao = me
	goto du
dv:
	mi = m.Env.PyObject_GetAttr(m, c, gf)
	a = m.M
	J = mi
	goto dw
a0:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aF
	Fn10055(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aF
	mn = m.G15
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = Fn10190(m, aE, mo)
	a = m.M
	if mp == aF {
		goto dp
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = gx
	if bR == gx {
		goto Z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gy {
		goto Z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gz
	if gz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	Fn10195(m, aE, an, am, ao)
	a = m.M
	i = v
	goto dx
a1:
	if gi == 0 {
		goto dI
	}
	mk = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if mk != 0 {
		ml = Fn10086(m, v, J)
		a = m.M
		bQ = ml
		goto a2
	}
dI:
	mm = Fn10087(m, v, J)
	a = m.M
	bQ = mm
	goto a2
dy:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gA + 1
dJ:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gB {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	gE = 2
	a0 = bT
	c9 = bS
	gF = b + 224
	goto dz
bc:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	p = he
	d = hf
	a7 = hg
	goto p
dE:
	hb = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	hc = b + 252
	if hb != 0 {
		p = a4
		d = a5
		a7 = hc
		goto p
	}
	hd = f
	he = a4
	hf = a5
	hg = hc
	goto bc
dC:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o
	if o == 0 {
		goto T
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	mG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	df = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aG = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aG
	if aG == de {
		g2 = de
		goto dL
	}
	a6 = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	if a6 != 0 {
		goto dM
	}
	g2 = 1
dL:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
be:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	mH = Fn10202(m)
	a = m.M
	if mH != 0 {
		q = i
		r = V
		s = dg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g5 = m.G1
	if aG != 0 {
		goto dN
	}
	g6 = 21592
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	mI = m.G35
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, g5+44210, b+32)
	a = m.M
	q = i
	r = V
	s = dg
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gY + 1
	a4 = gX
	a5 = dd
	goto a9
dP:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	gV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gV + 1
dQ:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gW {
		a4 = a3
		a5 = dc
		goto a9
	}
	gX = a3
	dd = dc
	gY = gW
	goto a8
a7:
	if a2 < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mz = m.G1
	mA = m.G35
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+102482, b)
	a = m.M
	q = i
	r = V
	s = 0
	goto b
dB:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gS == 2 {
		goto dP
	}
	a2 = gS
	goto a7
dR:
	db = 0
	if a2 < db {
		q = i
		r = V
		s = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	gT = m.G1
	if a2 != 0 {
		goto dS
	}
	gU = 21592
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mD = m.G35
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gT+44210, b+16)
	a = m.M
	q = i
	r = V
	s = db
	goto b
dS:
	gU = 102944
	goto dT
dM:
	g7 = 0
	mL = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	mM = Fn10201(m, mL)
	a = m.M
	if mM < g7 {
		q = i
		r = V
		s = g7
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dU
	}
	p = aG
	d = a6
	a7 = b + 248
	goto p
dN:
	g6 = 102944
	goto dO
dU:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	ha = b + 248
	if g9 == 0 {
		hd = o
		he = aG
		hf = a6
		hg = ha
		goto bc
	}
	p = aG
	d = a6
	a7 = ha
	goto p
dF:
	hh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= hh {
		hn = hh
		goto aR
	}
	bb = d
	bc = i
	bd = 587
	be = p
	goto g
dq:
	if hj != 0 {
		mS = m.Env.PyThreadState_Get(m)
		a = m.M
		mT = *(*int32)(unsafe.Add(a, uint32(b)+244))
		mU = *(*int32)(unsafe.Add(a, uint32(b)+252))
		mV = *(*int32)(unsafe.Add(a, uint32(b)+240))
		Fn10105(m, mS, mT, mU, mV)
		a = m.M
		a8 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
		q = a8
		r = 568
		s = a8
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn10055(m, mW)
	a = m.M
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	mX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn10055(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hk
	mY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn10055(m, mY)
	a = m.M
	Fn10195(m, aD, ak, bP, aj)
	a = m.M
	goto U
bf:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu
	Fn10195(m, aD, ak, bP, aj)
	a = m.M
	dy = p
	dz = d
	dA = hu
	dB = i
	dC = ht
	goto N
cU:
	dn = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	hq = 589
	if dn != 0 {
		goto dV
	}
	bb = d
	bc = i
	bd = hq
	be = p
	goto g
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		dl = dk
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ho + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dl = mZ
dW:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = p
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hp {
		dm = dl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hp + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dm = m0
dX:
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = d
	hs = b + 252
	ht = dm
	goto bf
dV:
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ba
	if ba == 0 {
		bb = d
		bc = i
		bd = hq
		be = p
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hr + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hs = b + 244
	ht = ba
	goto bf
cJ:
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hE + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bX
	hF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bg:
	bf = bX
	aI = bW
	hH = b + 224
	hI = 2
	goto cK
bh:
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	k = ik
	bm = im
	L = in
	goto o
cP:
	ii = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	ij = b + 240
	if ii != 0 {
		k = bj
		bm = ij
		L = bk
		goto o
	}
	ik = bj
	il = j
	im = ij
	in = bk
	goto bh
cN:
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = t
	bY = 551
	if t != 0 {
		goto d1
	}
	E = 0
	F = bY
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h4 + 1
	bj = dr
	bk = h5
	goto aP
d2:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	h2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = h2 + 1
d3:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= h3 {
		bj = dq
		bk = bi
		goto aP
	}
	dr = dq
	h4 = h3
	h5 = bi
	goto aO
aN:
	if bh < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G35
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+102482, b+48)
	a = m.M
	goto n
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hY == 2 {
		goto d2
	}
	bh = hY
	goto aN
d4:
	dp = 0
	hZ = 551
	if bh < dp {
		E = dp
		F = hZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	h0 = m.G1
	if bh != 0 {
		goto d5
	}
	h1 = 21592
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	nc = m.G35
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, h0+44210, b+64)
	a = m.M
	E = dp
	F = hZ
	goto c
d5:
	h1 = 102944
	goto d6
d1:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto bi
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h8
	if h8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bi:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	nf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	aJ = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	if aJ == ds {
		h9 = ds
		goto d7
	}
	bl = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	if bl != 0 {
		goto d8
	}
	h9 = 1
d7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto bj
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	ng = Fn10202(m)
	a = m.M
	if ng != 0 {
		E = du
		F = bY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ic = m.G1
	if aJ != 0 {
		goto d9
	}
	id = 21592
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ic + id
	nh = m.G35
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ic+44210, b+80)
	a = m.M
	E = du
	F = bY
	goto c
d8:
	dv = 0
	nk = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	nl = Fn10201(m, nk)
	a = m.M
	if nl < dv {
		dD = dv
		dE = dv
		dF = bY
		goto aJ
	}
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if ie <= 1073741823 {
		goto eb
	}
	k = bl
	bm = b + 252
	L = aJ
	goto o
d9:
	id = 102944
	goto ea
eb:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	ih = b + 252
	if ig == 0 {
		ik = bl
		il = t
		im = ih
		in = aJ
		goto bh
	}
	k = bl
	bm = ih
	L = aJ
	goto o
bk:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bL
	if b0 == ix {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aa:
	if A == 0 {
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iB {
		goto ab
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iC
	if iC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	iD = 0
	if B == iD {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iE {
		goto ac
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iF
	if iF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	dy = L
	dz = k
	dA = iD
	dB = aV
	dC = iw
	goto N
cQ:
	io = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= io {
		ip = io
		goto cR
	}
	bZ = 554
	goto P
cS:
	is = 0
	dx = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dx
	it = 559
	if dx == is {
		bZ = it
		goto P
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	if bo == 0 {
		bZ = it
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	iv = b + 244
	iw = bo
	goto bk
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iq + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = L
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = k
	iv = b + 240
	iw = bn
	goto bk
b5:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN + 1
ef:
	iO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bl
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bp = b3
	aK = b2
	iR = b + 224
	iS = 2
	goto b6
bm:
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	ab = jt
	G = ju
	bw = jv
	goto m
cc:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jq
	jr = b + 240
	if jq != 0 {
		ab = bt
		G = bu
		bw = jr
		goto m
	}
	js = l
	jt = bt
	ju = bu
	jv = jr
	goto bm
b9:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	b6 = 539
	if u != 0 {
		goto eh
	}
	ac = 0
	ad = b6
	goto e
ei:
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	jc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jc {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jc + 1
ej:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bs
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jd {
		bt = bs
		bu = br
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jd + 1
	bt = bs
	bu = br
	goto aw
av:
	if bq < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	nx = m.G1
	ny = m.G35
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_Format(m, nz, nx+102482, b+96)
	a = m.M
	goto l
b8:
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i8 == 2 {
		goto ei
	}
	bq = i8
	goto av
ek:
	dG = 0
	i9 = 539
	if bq < dG {
		ac = dG
		ad = i9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	ja = m.G1
	if bq != 0 {
		goto el
	}
	jb = 21592
em:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ja + jb
	nB = m.G35
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_Format(m, nC, ja+44210, b+112)
	a = m.M
	ac = dG
	ad = i9
	goto e
el:
	jb = 102944
	goto em
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jf {
		goto bn
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jg
	if jg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dH
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(nE)+112))
	aL = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL
	if aL == dH {
		jh = dH
		goto en
	}
	bv = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bv
	if bv != 0 {
		goto eo
	}
	jh = 1
en:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b7
	nF = Fn10202(m)
	a = m.M
	if nF != b7 {
		ac = b7
		ad = b6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jh
	jo = m.G1
	if aL != 0 {
		goto ep
	}
	jp = 21592
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	nI = m.G35
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, jo+44210, b+128)
	a = m.M
	ac = b7
	ad = b6
	goto e
eo:
	jk = 0
	nG = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nH = Fn10201(m, nG)
	a = m.M
	if nH < jk {
		ac = jk
		ad = b6
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jl <= 1073741823) {
		ab = bv
		G = aL
		bw = b + 252
		goto m
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	jn = b + 252
	if jm == 0 {
		js = u
		jt = bv
		ju = aL
		jv = jn
		goto bm
	}
	ab = bv
	G = aL
	bw = jn
	goto m
ep:
	jp = 102944
	goto eq
cd:
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bp:
	bx = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bx
	if bx == 0 {
		N = G
		O = e
		P = dJ
		Q = ap
		R = ab
		S = 0
		T = 543
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jB {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jB + 1
er:
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = G
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jC + 1
es:
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = ap
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dK
	cd = G
	ce = e
	cf = dK
	cg = ap
	ch = ab
	ci = dK
	cj = bx
	goto bD
}
func Fn10593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, ks, b, eg, bm, kt, ku, kv, eh, cH, kw, kx, cI, ei, ej, ek int32
	var el, bQ, ky, cJ, aq, kz, em, cK, en, cL, eo, kA, aH, aI, aJ, ep int32
	var kB, cM, bn, kC, kD, eq, er, kE, kF, cN, bR, aK, kG, kH, kI, es int32
	var aL, et, cO, kJ, kK, kL, kM, bo, eu, ev, ew, bS, bp, ex, ey, kN int32
	var kO, kP, kQ, kR, kS, aM, ez, eA, eB, eC, eD, eE, eF, F, eG, c int32
	var bq, kT, kU, kV, kW, eH, eI, eJ, bT, kX, kY, eK, eL, eM, cP, cQ int32
	var eN, kZ, eO, bU, cR, eP, eQ, eR, q, r, ar, ab, k0, k1, eS, k2 int32
	var cS, eT, cT, eU, eV, cU, bV, cV, eW, k3, k4, k5, eX, eY, cW, s int32
	var eZ, e0, k6, k7, e1, e2, cX, e3, k8, e4, cY, e5, e6, br, k9, la int32
	var lb, lc, cZ, e7, e8, e9, ld, le, lf, c0, fa, c1, fb, fc, fd, lg int32
	var G, bW, fe, ff, c2, lh, c3, bX, fg, fh, fi, fj, bY, li, fk, lj int32
	var lk, fl, fm, t, fn, fo, fp, u, fq, fr, fs, ll, ft, lm, ln, aN int32
	var aO, fu, fv, c4, c5, fw, fx, bZ, ac, as, b0, bs, fy, fz, fA, fB int32
	var fC, fD, fE, fF, lo, fG, lp, fH, c6, fI, fJ, lq, lr, ls, bt, lt int32
	var lu, aP, aQ, fK, fL, c7, c8, fM, fN, b1, ad, b2, b3, bu, fO, fP int32
	var fQ, fR, c9, fS, fT, fU, fV, fW, fX, I, fY, fZ, lv, f0, lw, lx int32
	var aR, aS, f1, f2, da, db, f3, f4, at, b4, b5, ae, bv, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, ly, gd, lz, ge, dc, bw, lA, lB, aT, aU, gf int32
	var gg, dd, de, gh, gi, au, b6, b7, af, bx, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, R, lC, lD, aV, b8, df, S, gu, gv, gw, b9, gx int32
	var lE, lF, gy, gz, lG, lH, gA, gB, gC, dg, dh, gD, lI, gE, di, ca int32
	var dj, cb, dk, g, f, h, y, ag, lJ, lK, gF, lL, dl, gG, dm, gH int32
	var gI, dn, cc, do, gJ, lM, lN, lO, gK, gL, v, ah, gM, lP, lQ, gN int32
	var gO, dp, gP, lR, gQ, dq, gR, gS, by, lS, lT, lU, lV, dr, gT, gU int32
	var gV, lW, lX, lY, ds, gW, dt, gX, gY, gZ, lZ, H, cd, g0, g1, g2 int32
	var du, l6, dv, ce, g3, g4, g5, g6, cf, l7, g7, l8, l9, g8, g9, w int32
	var ha, hb, hc, d, hd, he, hf, ma, hg, mb, mc, aW, aX, hh, hi, dw int32
	var dx, hj, hk, av, cg, ai, ch, bz, hl, hm, hn, ho, hp, hq, hr, hs int32
	var md, ht, me, hu, dy, hv, hw, mf, mg, mh, bA, mi, mj, aY, aZ, hx int32
	var hy, dz, dA, hz, hA, aw, aj, ci, cj, bB, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, e, hL, mk, hM, hN, ml, mm, a0, a1, hO, hP, dB int32
	var dC, hQ, hR, ak, ax, ck, cl, ay, hS, hT, hU, hV, bC, hW, hX, mn int32
	var mo, a2, dD, T, hY, hZ, h0, cm, h1, mp, mq, h2, h3, h4, mr, ms int32
	var a3, a4, h5, h6, dE, dF, h7, h8, al, az, cn, co, aA, h9, ia, ib int32
	var ic, bD, id, ie, mt, mu, a5, dG, U, ig, ih, ii, cp, ij, mv, mw int32
	var ik, il, bE, mx, dH, aB, my, im, dI, in, dJ, io, mz, aC, J, K int32
	var mA, am, mB, mC, mD, mE, mF, ip, mG, mH, iq, ir, is, dK, it, iu int32
	var mI, iv, iw, ix, mJ, mK, iy, iz, a6, mL, mM, a7, bF, iA, iB, dL int32
	var dM, iC, iD, aD, bG, cq, cr, a8, iE, iF, iG, iH, dN, iI, iJ, dO int32
	var mN, mO, a9, ba, iK, iL, mP, iM, iN, mQ, dP, mR, mS, dQ, cs, aE int32
	var L, an, mT, mU, iO, mV, dR, iP, dS, iQ, iR, dT, ct, dU, iS, mW int32
	var mX, mY, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, x, i4, i5 int32
	var i6, i7, mZ, i8, m0, m1, bb, bc, i9, ja, dV, dW, jb, jc, ao, aF int32
	var cu, cv, bH, jd, je, jf, jg, jh, ji, jj, jk, m2, jl, m3, jm, jn int32
	var bd, m4, m5, m6, m7, be, bf, jo, jp, dX, dY, jq, jr, ap, aG, cw int32
	var cx, bI, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, V, m8, m9, bg int32
	var dZ, d0, W, jC, jD, jE, cy, jF, na, nb, jG, jH, jI, jJ, jK, jL int32
	var bh, bi, bj, nc, nd, d1, jM, d2, d3, jN, jO, z, A, B, C, D int32
	var jP, cz, jQ, jR, jS, jT, jU, jV, d4, d5, X, Y, Z, aa, jW, bJ int32
	var bK, cA, d6, d7, jX, d8, d9, jY, N, O, P, Q, jZ, i, j, k int32
	var l, n, o, p, j0, j1, bL, ea, bk, eb, ec, bl, ed, ee, ef, cB int32
	var j2, j3, cC, j4, j5, cD, j6, j7, cE, j8, j9, cF, ka, kb, kc, kd int32
	var ke, kf, kg, cG, kh, bM, bN, bO, bP, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr int32
	_, _, _, _, _, _ = lc, lf, ls, lV, lY, mh
	E = 0
	ks = m.G0
	b = ks - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bB:
	bm = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[162])))
	kv = m.Env.PyObject_HasAttrWithError(m, l0, ku)
	a = m.M
	switch kv + 1 {
	case 0:
		ea = l0
		bk = E
		eb = bm
		ec = 1140
		bl = bm
		ed = bm
		ee = bm
		ef = bm
		goto am
	case 1:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bD:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, kx, b+96, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if cI != 0 {
		goto bE
	}
	j0 = cH
	j1 = 1141
bF:
	bL = 0
	ea = l0
	bk = j0
	eb = bL
	ec = j1
	bl = bL
	ed = bL
	ee = bL
	ef = bL
am:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cD == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cE == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
r:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cF == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bk == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	kg = m.G1
	Fn10340(m, kg+61507, ec, kg+2409)
	a = m.M
	cG = ea
	kh = 0
	bM = eb
	bN = ed
	bO = ee
	bP = ef
bG:
	if bP == 0 {
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ki {
		goto v
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kj
	if kj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if bO == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bN == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kq {
		goto ao
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kr
	if kr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ao:
	m.G0 = b + 160
	return kh
ap:
	eG = 0
	c = m.Env.PyList_New(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if c != 0 {
		goto bH
	}
	bq = 0
	i = eG
	j = bq
	k = 1158
	l = bq
	n = bq
	o = bq
	p = bq
a:
	ea = F
	bk = i
	eb = j
	ec = k
	bl = l
	ed = n
	ee = o
	ef = p
	goto am
bC:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cJ = ky
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if aq == 0 {
		goto bJ
	}
	kz = m.G5
	if aq != kz {
		goto bK
	}
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if em != 0 {
		cJ = em
		goto bI
	}
	cK = 0
	aH = cK
	aI = cK
	aJ = cK
bL:
	ep = 1148
	kB = m.Env.PyObject_Size(m, l0)
	a = m.M
	switch kB + 1 {
	case 0:
		bR = ep
		goto aq
	case 1:
		goto ar
	default:
	}
	cM = 0
	bn = Fn10494(m, l0, cM, cM)
	a = m.M
	if bn == cM {
		bR = ep
		goto aq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if kD&67108864 != 0 {
		goto ar
	}
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	cN = 0
	Fn10373(m, kF, cN, cN, cN)
	a = m.M
	bR = 1149
aq:
	aK = 0
	Fn10302(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	Fn10302(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn10489(m, bQ, kH)
	a = m.M
	if kI == aK {
		ez = bR
		goto bM
	}
	es = m.G1
	Fn10340(m, es+61507, bR, es+2409)
	a = m.M
	Fn10481(m, bQ, b+156, b+152, b+148)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = et + 1
bN:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kK
	kL = m.G15
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bo = Fn10330(m, kM, b+100, -2147483647)
	a = m.M
	Fn10302(m, cO)
	a = m.M
	if bo == cO {
		goto z
	}
	eu = 0
	Fn10373(m, bo, eu, eu, aL)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn10302(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn10302(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	Fn10594(m, bS, b+124, b+120, b+116)
	a = m.M
	Fn10481(m, bS, b+136, b+132, b+128)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto at
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10490(m, bS, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10363(m, bS, kQ, kR, kS)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ez = 1155
bM:
	Fn10490(m, bQ, aH, aJ, aI)
	a = m.M
	j0 = aK
	j1 = ez
	goto bF
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	F = cI
	goto ap
bK:
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = en + 1
bO:
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eo {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eo + 1
bP:
	kA = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aH = cL
	aI = kA
	aJ = aq
	goto bL
ar:
	if aH == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aJ == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	if aI == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	F = l0
	goto ap
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kT = m.G23
	if l1 == kT {
		goto av
	}
	kU = m.G24
	if l1 == kU {
		goto av
	}
	kV = m.G5
	if l1 != kV {
		goto bQ
	}
av:
	kW = m.G23
	eJ = base.B2i32(l1 == kW)
bR:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eJ != 0 {
		goto bS
	}
	kX = m.G12
	if bT == kX {
		goto bT
	}
	kY = m.G29
	if bT != kY {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		bU = eK
		cR = eK
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eL + 1
	eM = 0
	bU = eM
	cR = eM
aw:
	eP = b + 100
	eQ = b + 96 | 4
	eR = 0
	q = eR
	r = eR
	ar = cR
bV:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		goto bW
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k1 = m.G12
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if k0 != k1 {
		goto bX
	}
	if eS <= ar {
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k2+ar<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eT < 1073741824 {
		eV = eT
		cU = cS
		goto ax
	}
	bV = cS
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	s = bV
	eZ = ar + 1
bY:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k6 = m.G29
	if e0 == k6 {
		goto bZ
	}
	k7 = m.G12
	if e0 != k7 {
		goto b0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e1 != 2 {
		br = e1
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e3 {
		e4 = e2
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e4 = k8
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e5 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto aB
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = lg
b3:
	if r == 0 {
		goto D
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto D
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == fp {
		goto E
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto E
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+87)))
	if ll&8 == 0 {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ft {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ft + 1
b5:
	lm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ln = m.G28
	if lm == ln {
		goto b6
	}
	bZ = eP
	ac = 0
	as = l5
	b0 = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bs = Fn10330(m, as, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if ac == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fC
	if bs != 0 {
		goto b7
	}
	d8 = fC
	d9 = 1162
aD:
	jY = 0
	i = d8
	j = u
	k = d9
	l = jY
	n = jY
	o = t
	p = c
	goto a
c:
	jZ = 0
	i = N
	j = O
	k = P
	l = jZ
	n = jZ
	o = Q
	p = c
	goto a
aE:
	N = 0
	O = q
	P = 1160
	Q = r
	goto c
H:
	jX = 0
	i = d6
	j = u
	k = d7
	l = jX
	n = jX
	o = I
	p = c
	goto a
f:
	cA = 0
	i = bJ
	j = cA
	k = bK
	l = cA
	n = cA
	o = cA
	p = c
	goto a
bQ:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bR
	}
	bJ = eH
	bK = 1159
	goto f
aF:
	jW = 0
	i = jW
	j = g
	k = 1172
	l = jW
	n = f
	o = h
	p = c
	goto a
d:
	i = X
	j = Y
	k = Z
	l = 0
	n = f
	o = aa
	p = c
	goto a
I:
	i = d4
	j = d
	k = d5
	l = 0
	n = f
	o = w
	p = c
	goto a
b:
	jP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
	if cz == 0 {
		goto J
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jQ {
		goto J
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jR
	if jR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto K
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jU {
		goto L
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jV
	if jV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
aG:
	z = 0
	A = jN
	B = jO
	C = f
	D = d
	goto b
M:
	z = d2
	A = d3
	B = 0
	C = x
	D = d
	goto b
g:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[164])))
	d1 = m.Env.PyUnicode_Join(m, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	if d1 != 0 {
		goto b8
	}
	jM = 0
	i = jM
	j = bh
	k = 1200
	l = jM
	n = bi
	o = bj
	p = c
	goto a
aH:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bh = jJ
	bi = jK
	bj = jL
	goto g
bS:
	lG = m.G12
	if bT == lG {
		goto b9
	}
	lH = m.G29
	if bT != lH {
		goto ca
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		di = gA
		ca = gA
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gB + 1
	gC = 0
	di = gC
	ca = gC
aI:
	dj = b + 100
	cb = b + 96 | 4
	dk = 0
	g = dk
	f = dk
	h = dk
	y = di
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ca != 0 {
		goto cb
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lK = m.G12
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if lJ != lK {
		goto cc
	}
	if gF <= y {
		goto m
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(lL+y<<2)))
	gG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if gG < 1073741824 {
		gI = gG
		dn = dl
		goto aJ
	}
	cc = dl
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	v = cc
	ah = y + 1
cd:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G29
	if gM == lP {
		goto ce
	}
	lQ = m.G12
	if gM != lQ {
		goto cf
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gN != 2 {
		by = gN
		goto aL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gP {
		gQ = gO
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gP + 1
	lR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gQ = lR
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gR + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = lZ
ci:
	if h == 0 {
		goto N
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hc
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == hc {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	hf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if ma&8 == 0 {
		goto cj
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hg {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hg + 1
ck:
	mb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mc = m.G28
	if mb == mc {
		goto cl
	}
	av = l5
	cg = dj
	ai = 0
	ch = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	bz = Fn10330(m, av, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	if ai == 0 {
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto Q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hn {
		goto aO
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ho
	if ho != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aO:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hp
	if bz != 0 {
		goto cm
	}
	d4 = hp
	d5 = 1174
	goto I
bU:
	cP = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cP
	cQ = 0
	eN = 1160
	if cP == cQ {
		bJ = cQ
		bK = eN
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kZ)+112))
	if eO == 0 {
		bJ = cQ
		bK = eN
		goto f
	}
	bU = eO
	cR = -1
	goto aw
l:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		bh = q
		bi = 0
		bj = r
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	cW = 0
	if eY == cW {
		jI = ab
		jJ = q
		jK = cW
		jL = r
		goto aH
	}
	bh = q
	bi = cW
	bj = r
	goto g
bW:
	cV = m.T0[bU].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	if cV != 0 {
		s = cV
		eZ = ar
		goto bY
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	k3 = m.G30
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn10362(m, eW, k4)
	a = m.M
	if k5 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eV + 1
	bV = cU
	goto ay
bX:
	if eS <= ar {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab+ar<<2+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eU {
		bV = cT
		goto ay
	}
	eV = eU
	cU = cT
	goto ax
h:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if lv&8 == fY {
		goto cn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f0 + 1
co:
	lw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lx = m.G28
	if lw == lx {
		goto cp
	}
	at = l5
	b4 = eP
	b5 = -2147483646
	ae = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	bv = Fn10330(m, at, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	if ae == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aP
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	if bv != 0 {
		goto cq
	}
	d6 = f9
	d7 = 1167
	goto H
aQ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = fX
	goto h
aR:
	lt = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lu = m.G28
	if lt == lu {
		goto cr
	}
	b1 = -2147483644
	ad = 0
	b2 = eQ
	b3 = l5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	bu = Fn10330(m, b3, b2, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	if ad == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fU
	if bu != 0 {
		goto cs
	}
	d8 = fU
	d9 = 1164
	goto aD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fI = m.G1
	if bX != 0 {
		goto cu
	}
	fJ = 21592
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI + fJ
	lq = m.G35
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fI+44210, b+32)
	a = m.M
	N = bY
	O = q
	P = bW
	Q = r
	goto c
b0:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	bW = 1160
	if G != 0 {
		goto cw
	}
	N = 0
	O = q
	P = bW
	Q = r
	goto c
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	fa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fa + 1
cy:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fb + 1
	goto aA
az:
	if br < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	k9 = m.G1
	la = m.G35
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+102482, b)
	a = m.M
	goto aE
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e6 == 2 {
		goto cx
	}
	br = e6
	goto az
cz:
	cZ = 0
	e7 = 1160
	if br < cZ {
		N = cZ
		O = q
		P = e7
		Q = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	e8 = m.G1
	if br == 1 {
		goto cA
	}
	e9 = 21592
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e8 + e9
	ld = m.G35
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, e8+44210, b+16)
	a = m.M
	N = cZ
	O = q
	P = e7
	Q = r
	goto c
cA:
	e9 = 102944
	goto cB
cw:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	lh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	bX = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == c2 {
		fh = c2
		goto cC
	}
	fg = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	if fg != 0 {
		goto cD
	}
	fh = 1
cC:
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	li = Fn10502(m)
	a = m.M
	if li == bY {
		goto ct
	}
	N = bY
	O = q
	P = bW
	Q = r
	goto c
cD:
	fk = 0
	lj = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	lk = Fn10500(m, lj, 2)
	a = m.M
	if lk < fk {
		N = fk
		O = q
		P = bW
		Q = r
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	t = bX
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fF {
		fG = fs
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fF + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fG = lo
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lp = m.G11
	if fG != lp {
		goto cF
	}
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fH + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	bt = t
	goto aR
b6:
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	c4 = 3
	c5 = b + 96
	fw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fw {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fx
	if fx != 0 {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	bZ = c5
	ac = aN
	as = aO
	b0 = c4
	goto F
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fD {
		I = bs
		goto h
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fE
	if fE == 0 {
		fX = bs
		goto aQ
	}
	I = bs
	goto h
cF:
	c6 = m.Env.PyObject_Str(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	if c6 != 0 {
		bt = c6
		goto aR
	}
	d8 = 0
	d9 = 1164
	goto aD
cu:
	fJ = 102944
	goto cv
cr:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	c7 = 5
	c8 = b + 96
	fM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fM {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fN
	if fN != 0 {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	b1 = c7
	ad = aP
	b2 = c8
	b3 = aQ
	goto T
cs:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		I = bu
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		I = bu
		goto h
	}
	fX = bu
	goto aQ
i:
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[165])))
	aV = m.Env.PyNumber_Add(m, I, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	b8 = 0
	df = 1170
	if aV == b8 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	S = Fn10501(m, aV, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gu {
		goto aX
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gv
	if gv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw <= b9 {
		goto aY
	}
	if b9 <= gw>>1 {
		goto aY
	}
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gx + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+b9<<2))) = S
cM:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	q = R
	r = I
	ar = eZ
	goto bV
a0:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	R = gt
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gc {
		gd = fZ
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gc + 1
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gd = ly
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lz = m.G11
	if gd != lz {
		goto cO
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ge + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	bw = u
cQ:
	lA = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lB = m.G28
	if lA == lB {
		goto cR
	}
	au = l5
	b6 = -2147483644
	b7 = eQ
	af = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	bx = Fn10330(m, au, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	if af == 0 {
		goto W
	}
	gj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gj {
		goto W
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gk
	if gk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gq
	if bx != 0 {
		goto cS
	}
	d6 = gq
	d7 = 1169
	goto H
cp:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1 + 1
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = f2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	da = 3
	db = b + 96
	f3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f3 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = f4
	if f4 != 0 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	at = aS
	b4 = db
	b5 = da
	ae = aR
	goto R
cq:
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		R = bv
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gb
	if gb == 0 {
		gt = bv
		goto a0
	}
	R = bv
	goto i
cO:
	dc = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	if dc != 0 {
		bw = dc
		goto cQ
	}
	d6 = 0
	d7 = 1169
	goto H
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gf + 1
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gg {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	dd = 5
	de = b + 96
	gh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gh {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gi
	if gi != 0 {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	au = aU
	b6 = dd
	b7 = de
	af = aT
	goto V
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		R = bx
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		R = bx
		goto i
	}
	gt = bx
	goto a0
aY:
	lF = m.Env.PyList_Append(m, c, S)
	a = m.M
	if lF == -1 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	goto cM
ca:
	dg = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = 0
	gD = 1172
	if dg == dh {
		bJ = dh
		bK = gD
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lI)+112))
	if gE == 0 {
		bJ = dh
		bK = gD
		goto f
	}
	di = -1
	ca = gE
	goto aI
m:
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gK {
		bh = g
		bi = f
		bj = h
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gL
	if gL != 0 {
		bh = g
		bi = f
		bj = h
		goto g
	}
	jI = ag
	jJ = g
	jK = f
	jL = h
	goto aH
cb:
	do = m.T0[ca].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	if do != 0 {
		v = do
		ah = y
		goto cd
	}
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto m
	}
	lM = m.G30
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = Fn10362(m, gJ, lN)
	a = m.M
	if lO == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gI + 1
	cc = dn
	goto aK
cc:
	if gF <= y {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag+y<<2+16)))
	gH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gH {
		cc = dm
		goto aK
	}
	gI = gH
	dn = dm
	goto aJ
j:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hL
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if hM&134217728 == hL {
		goto cX
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hN + 1
cY:
	ml = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mm = m.G28
	if ml == mm {
		goto cZ
	}
	ak = 0
	ax = l5
	ck = dj
	cl = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	ay = Fn10330(m, ax, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	if ak == 0 {
		goto Y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto Y
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if ay != 0 {
		goto c0
	}
	i = bC
	j = d
	k = 1179
	l = 0
	n = f
	o = e
	p = c
	goto a
a4:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = hK
	goto j
a5:
	mi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mj = m.G28
	if mi == mj {
		goto c1
	}
	aw = l5
	aj = 0
	ci = cb
	cj = -2147483644
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	bB = Fn10330(m, aw, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	if aj == 0 {
		goto aa
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	if bB != 0 {
		goto c2
	}
	d4 = hH
	d5 = 1176
	goto I
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
	hv = m.G1
	if ce != 0 {
		goto c4
	}
	hw = 21592
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv + hw
	mf = m.G35
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, hv+44210, b+80)
	a = m.M
	i = cf
	j = g
	k = cd
	l = 0
	n = f
	o = h
	p = c
	goto a
cf:
	H = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	cd = 1172
	if H != 0 {
		goto c6
	}
	g0 = 0
	i = g0
	j = g
	k = cd
	l = g0
	n = f
	o = h
	p = c
	goto a
c7:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	gW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gW {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW + 1
c8:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gX + 1
	goto aM
aL:
	if by < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lS = m.G1
	lT = m.G35
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, lS+102482, b+48)
	a = m.M
	goto aF
ce:
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gS == 2 {
		goto c7
	}
	by = gS
	goto aL
c9:
	dr = 0
	gT = 1172
	if by < dr {
		X = dr
		Y = g
		Z = gT
		aa = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	gU = m.G1
	if by == 1 {
		goto da
	}
	gV = 21592
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU + gV
	lW = m.G35
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, gU+44210, b+64)
	a = m.M
	i = dr
	j = g
	k = gT
	l = 0
	n = f
	o = h
	p = c
	goto a
da:
	gV = 102944
	goto db
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto a8
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l6)+112))
	ce = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	if ce == du {
		g4 = du
		goto dc
	}
	g3 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g3
	if g3 != 0 {
		goto dd
	}
	g4 = 1
dc:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto a9
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
	l7 = Fn10502(m)
	a = m.M
	if l7 == cf {
		goto c3
	}
	X = cf
	Y = g
	Z = cd
	aa = h
	goto d
dd:
	g7 = 0
	l8 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	l9 = Fn10500(m, l8, 2)
	a = m.M
	if l9 < g7 {
		X = g7
		Y = g
		Z = cd
		aa = h
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = ce
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hs {
		ht = hf
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hs + 1
	md = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = md
de:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l5
	me = m.G11
	if ht != me {
		goto df
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hu {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hu + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	bA = w
	goto a5
cl:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hh {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh + 1
dh:
	hi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hi {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hi + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	dw = 3
	dx = b + 96
	hj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hj {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hk
	if hk != 0 {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	av = aX
	cg = dx
	ai = aW
	ch = dw
	goto P
cm:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		e = bz
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr == 0 {
		hK = bz
		goto a4
	}
	e = bz
	goto j
df:
	dy = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dy
	if dy != 0 {
		bA = dy
		goto a5
	}
	d4 = 0
	d5 = 1176
	goto I
c4:
	hw = 102944
	goto c5
c1:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx + 1
dj:
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	dz = 5
	dA = b + 96
	hz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hz {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	if hA != 0 {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aw = aZ
	aj = aY
	ci = dA
	cj = dz
	goto Z
c2:
	hI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hI {
		e = bB
		goto j
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hJ
	if hJ != 0 {
		e = bB
		goto j
	}
	hK = bB
	goto a4
cX:
	if hM&268435456 == 0 {
		goto dl
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4 + 1
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ms = m.G28
	if mr == ms {
		goto dn
	}
	al = 0
	az = l5
	cn = cb
	co = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	aA = Fn10330(m, az, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if al == 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	if aA != 0 {
		goto do
	}
	i = bD
	j = d
	k = 1182
	l = 0
	n = f
	o = e
	p = c
	goto a
cZ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hO {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hO + 1
dp:
	hP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	dB = 3
	dC = b + 96
	hQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hQ {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hR
	if hR != 0 {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ak = a0
	ax = a1
	ck = dC
	cl = dB
	goto X
c0:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[165])))
	a2 = m.Env.PyNumber_Add(m, e, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	dD = 1180
	if a2 == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	T = Fn10501(m, a2, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	if T == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hY {
		goto bd
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hZ
	if hZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h0 <= cm {
		goto be
	}
	if cm <= h0>>1 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm + 1
	mp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mp+cm<<2))) = T
ds:
	h2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h2 {
		goto bf
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h3
	if h3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = ay
	h = e
	y = ah
	goto e
be:
	mq = m.Env.PyList_Append(m, c, T)
	a = m.M
	if mq == -1 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	goto ds
dl:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	dH = mx
dt:
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aB == 0 {
		goto du
	}
	my = m.G5
	if aB != my {
		goto dv
	}
du:
	im = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if im != 0 {
		dH = im
		goto dt
	}
	dI = 0
	aC = dI
	J = dI
	K = dI
dw:
	mA = m.Env.PyObject_Size(m, d)
	a = m.M
	if mA != -1 {
		goto dx
	}
	am = 0
	Fn10302(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10302(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	Fn10302(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	mC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10302(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn10489(m, bE, mE)
	a = m.M
	if mF != 0 {
		goto dy
	}
	jN = 1187
	jO = am
	goto aG
dn:
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5 + 1
dz:
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = h6 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	dE = 5
	dF = b + 96
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h7 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = h8
	if h8 != 0 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	al = a3
	az = a4
	cn = dF
	co = dE
	goto ab
do:
	id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < id {
		goto bg
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	if ie != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[165])))
	a5 = m.Env.PyNumber_Add(m, e, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	dG = 1183
	if a5 == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	U = Fn10501(m, a5, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	if U == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii <= cp {
		goto bi
	}
	if cp <= ii>>1 {
		goto bi
	}
	ij = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ij {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ij + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+cp<<2))) = U
dC:
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = aA
	h = e
	y = ah
	goto e
bi:
	mw = m.Env.PyList_Append(m, c, U)
	a = m.M
	if mw == -1 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	goto dC
dv:
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = in + 1
dD:
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < io {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = io + 1
dE:
	mz = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aC = aB
	J = dJ
	K = mz
	goto dw
ad:
	aE = dQ
	L = f
dF:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto dG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = m.G12
	iO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if mT != mU {
		goto dH
	}
	if iO <= aE {
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mV+aE<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iP < 1073741824 {
		iR = iP
		dT = dR
		goto bk
	}
	ct = dR
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	i3 = aE + 1
	x = ct
dI:
	if L == 0 {
		goto ae
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto ae
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if mZ&8 == i6 {
		goto dJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < i8 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i8 + 1
dK:
	m0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m1 = m.G28
	if m0 == m1 {
		goto dL
	}
	ao = 0
	aF = l5
	cu = dj
	cv = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	bH = Fn10330(m, aF, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if ao == 0 {
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jd {
		goto ag
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = je
	if je != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jf {
		goto bm
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jg
	if jg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jh
	if bH != 0 {
		goto dM
	}
	d2 = jh
	d3 = 1196
	goto M
dy:
	iw = m.G1
	Fn10340(m, iw+61507, 1187, iw+2409)
	a = m.M
	Fn10481(m, bE, b+156, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ix {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ix + 1
dN:
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mK = m.G11
	if mJ != mK {
		goto dO
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iy {
		a6 = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iy + 1
	a6 = d
bn:
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mM = m.G28
	if mL == mM {
		goto dP
	}
	aD = l5
	bG = 0
	cq = -2147483644
	cr = cb
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a8 = Fn10330(m, aD, cr, cq)
	a = m.M
	Fn10302(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bo:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto bp
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	dN = 0
	if a8 != 0 {
		goto dQ
	}
	jN = 1190
	jO = dN
	goto aG
dx:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mG = m.G12
	if ip == mG {
		goto dR
	}
	mH = m.G29
	if ip != mH {
		goto dS
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	iq = 0
	ir = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ir {
		dQ = iq
		cs = iq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ir + 1
	is = 0
	dQ = is
	cs = is
	goto ad
dS:
	dK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	it = 0
	iu = 1194
	if dK == 0 {
		z = it
		A = iu
		B = 0
		C = f
		D = d
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if iv != 0 {
		dQ = -1
		cs = iv
		goto ad
	}
	z = it
	A = iu
	B = 0
	C = f
	D = d
	goto b
dO:
	iz = m.Env.PyObject_Str(m, d)
	a = m.M
	if iz != 0 {
		a6 = iz
		goto bn
	}
	z = l5
	A = 1190
	B = am
	C = f
	D = d
	goto b
dP:
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iB + 1
dU:
	dL = 5
	dM = b + 96
	iC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iC {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iD
	if iD != 0 {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aD = bF
	bG = a7
	cq = dL
	cr = dM
	goto ah
dQ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	dO = 1191
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[165])))
	a9 = m.Env.PyNumber_Add(m, e, mO)
	a = m.M
	if a9 == 0 {
		z = 0
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	ba = Fn10501(m, a9, a8)
	a = m.M
	if ba == 0 {
		z = 0
		A = dO
		B = a9
		C = f
		D = a8
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	mP = Fn10555(m, c, ba)
	a = m.M
	if mP == -1 {
		z = ba
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iM {
		goto bs
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iN
	if iN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10302(m, mQ)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn10302(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10302(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	Fn10490(m, bE, J, aC, K)
	a = m.M
	g = a8
	h = e
	y = ah
	goto e
n:
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iU {
		goto bt
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iV
	if iV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bt:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iW
	if J == iW {
		goto ai
	}
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto ai
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aC == 0 {
		goto aj
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iZ {
		goto aj
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i0
	if i0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	if K == 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = d
	f = L
	h = e
	y = ah
	goto e
dG:
	dU = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	if dU != 0 {
		i3 = aE
		x = dU
		goto dI
	}
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto n
	}
	mW = m.G30
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = Fn10362(m, iS, mX)
	a = m.M
	if mY != 0 {
		goto dV
	}
	iT = 0
	z = iT
	A = 1194
	B = iT
	C = L
	D = d
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(dT))) = iR + 1
	ct = dT
	goto bl
dH:
	if iO <= aE {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an+aE<<2+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iQ {
		ct = dS
		goto bl
	}
	iR = iQ
	dT = dS
	goto bk
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
k:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[165])))
	bg = m.Env.PyNumber_Add(m, e, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	dZ = 0
	d0 = 1199
	if bg != 0 {
		goto dW
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
bu:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = jB
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		jl = i7
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jl = m2
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	m3 = m.G11
	if jl != m3 {
		goto dY
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		bd = x
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jm + 1
	bd = x
bv:
	m4 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m5 = m.G28
	if m4 == m5 {
		goto dZ
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ap = m7
	aG = m6
	cw = cb
	cx = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	bI = Fn10330(m, aG, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	if ap == 0 {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bx:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jy
	if bI != 0 {
		goto d0
	}
	d2 = jy
	d3 = 1198
	goto M
dL:
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i9 + 1
d1:
	ja = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ja {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ja + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	dV = 3
	dW = b + 96
	jb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jb {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jc
	if jc != 0 {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ao = bb
	aF = bc
	cu = dW
	cv = dV
	goto af
dM:
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		V = bH
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj == 0 {
		jB = bH
		goto bu
	}
	V = bH
	goto k
dY:
	jn = m.Env.PyObject_Str(m, x)
	a = m.M
	if jn != 0 {
		bd = jn
		goto bv
	}
	d2 = 0
	d3 = 1198
	goto M
dZ:
	be = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jo {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jo + 1
d3:
	jp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = jp + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	dX = 5
	dY = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jq {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jr
	if jr != 0 {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ap = be
	aG = bf
	cw = dY
	cx = dX
	goto ak
d0:
	jz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jz {
		V = bI
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jA
	if jA != 0 {
		V = bI
		goto k
	}
	jB = bI
	goto bu
dW:
	W = Fn10501(m, bg, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	if W == 0 {
		z = dZ
		A = d0
		B = 0
		C = V
		D = d
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jC {
		goto by
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jD
	if jD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= cy {
		goto bz
	}
	if cy <= jE>>1 {
		goto bz
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jF + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy + 1
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(na+cy<<2))) = W
d6:
	jG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jG {
		goto bA
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	if jH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aE = i3
	L = V
	goto dF
bz:
	nb = m.Env.PyList_Append(m, c, W)
	a = m.M
	if nb != -1 {
		goto d6
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cG = F
	kh = d1
	bM = bh
	bN = bi
	bO = bj
	bP = c
	goto bG
L:
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
}
func Fn10864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j7, b, d9, j8, cS, cT, ea, cU, eb, j9, ka, aK, kb, ec, kc, ed int32
	var bR, ee, kd, ef, ke, bS, eg, cV, bh, eh, kf, ei, kg, ej, cW, kh int32
	var ek, ki, bi, kj, el, em, kk, kl, km, en, eo, bT, ep, eq, er, bU int32
	var es, f, E, et, eu, ev, ew, kn, cX, ko, bj, ex, ey, ez, kp, kq int32
	var kr, eA, bV, ks, aL, cY, eB, bW, kt, ku, kv, eC, eD, kw, cZ, kx int32
	var bk, eE, eF, ky, kz, kA, eG, kB, c0, kC, eH, kD, c1, kE, bl, eI int32
	var eJ, kF, kG, kH, eK, P, kI, eL, kJ, eM, kK, kL, G, eN, eO, eP int32
	var kM, kN, bX, bY, eQ, eR, eS, eT, aM, bm, eU, eV, eW, e, eX, eY int32
	var c2, eZ, e0, e1, kO, kP, kQ, e2, c3, e3, e4, e5, kR, kS, kT, kU int32
	var kV, kW, e6, c4, e7, e8, kX, aN, bn, kY, kZ, F, e9, fa, fb, fc int32
	var k0, c5, k1, bo, fd, k2, ad, fe, ff, k3, k4, k5, bZ, k6, bp, c6 int32
	var fg, k7, k8, fh, k9, c7, la, bq, fi, fj, lb, lc, ld, c8, br, fk int32
	var fl, fm, fn, fo, le, c9, lf, bs, fp, fq, lg, lh, li, fr, da, B int32
	var fs, lj, lk, aO, db, ft, fu, fv, ll, lm, ln, lo, lp, lq, lr, ls int32
	var fw, fx, lt, al, dc, fy, fz, fA, fB, c, fC, fD, lu, lv, lw, fE int32
	var lx, ly, lz, lA, dd, H, fF, fG, lB, lC, fH, de, fI, fJ, lD, Q int32
	var lE, fK, lF, fL, lG, d, y, lH, lI, g, aP, lJ, lK, lL, fM, b0 int32
	var fN, fO, fP, lM, fQ, fR, lN, lO, lP, lQ, lR, lS, I, lT, lU, lV int32
	var am, df, fS, fT, fU, lW, lX, lY, lZ, fV, b1, l4, b2, b3, fW, fX int32
	var h, fY, l5, l6, l7, fZ, b4, f0, f1, f2, l8, f3, f4, l9, ma, mb int32
	var mc, md, me, J, mf, mg, mh, an, dg, f5, f6, f7, mi, mj, mk, ml int32
	var f8, b5, mm, b6, b7, f9, ga, j, mn, mo, dh, gb, mp, mq, gc, gd int32
	var mr, ms, mt, mu, bt, b8, mv, mw, mx, ge, my, bu, b9, ao, gf, gg int32
	var gh, mz, gi, di, dj, dk, mA, mB, mC, mD, mE, mF, K, aQ, mG, mH int32
	var mI, dl, ap, ca, gj, mJ, gk, gl, mK, mL, mM, mN, cb, gm, dm, cc int32
	var cd, ce, gn, gp, z, A, mO, gq, gr, mP, dn, mQ, bv, gs, gt, mR int32
	var mS, mT, gu, mU, do, mV, gv, gw, ae, mW, mX, cf, cg, gx, gy, gz int32
	var gA, aR, gB, bw, gC, gD, dp, gE, gF, gG, gH, gI, mY, ch, mZ, gJ int32
	var m0, gK, m1, R, gL, gM, m2, dq, m3, ci, gN, gO, m4, m5, m6, gP int32
	var gQ, gR, dr, ds, C, gS, gT, gU, gV, gW, gX, aq, m7, m8, m9, cj int32
	var ck, gY, gZ, g0, g1, g2, aS, bx, g3, g4, na, ar, g5, dt, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, du, he, dv, by, aT, hf, hg, hh, as, hi int32
	var dw, dx, dy, at, bz, bA, S, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, dz, af, nb, nc, cl, cm, hj, hk, hl, hm, hn, bB int32
	var aU, ho, hp, i, hq, hr, cn, hs, ht, hu, nd, ag, hv, ne, nf, hw int32
	var hx, co, hy, ng, hz, cp, hA, hB, bC, nh, ni, nj, nk, nl, dA, nm int32
	var hC, hD, nn, no, np, nq, bD, hE, bE, hF, dB, dC, hG, hH, nr, D int32
	var hI, hJ, dD, ns, dE, aV, bF, hK, hL, hM, nt, hN, nu, hO, hP, nv int32
	var nw, nx, ny, hQ, nz, nA, nB, hR, hS, au, av, hT, bG, nC, dF, aw int32
	var nD, hU, dG, hV, dH, hW, nE, ax, L, T, hX, hY, nF, dI, nG, bH int32
	var hZ, h0, nH, nI, nJ, dJ, ah, nK, nL, cq, cr, h1, h2, h3, h4, aW int32
	var bI, h5, h6, aX, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, cs int32
	var ij, ik, ay, ct, il, im, dK, in, nM, cu, az, ai, nN, io, nO, nP int32
	var nQ, nR, nS, dL, ip, iq, dM, nT, ir, dN, is, nU, nV, dO, cv, nW int32
	var dP, nX, bJ, it, iu, nY, nZ, n0, iv, U, n1, iw, n2, ix, n3, n4 int32
	var aY, iy, iz, cw, iA, iB, iC, cx, iD, iE, iF, cy, iG, iH, iI, cz int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, V, iR, iS, n5, dQ, n6, bK, iT int32
	var iU, n7, n8, n9, iV, oa, dR, ob, aj, oc, od, cA, cB, iW, iX, iY int32
	var iZ, aZ, bL, i0, i1, oe, aA, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var of, og, ak, jb, jc, jd, dS, W, a0, a1, N, je, X, Y, Z, jf int32
	var jg, dT, jh, ji, jj, O, aa, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var ab, bb, bc, bd, be, bf, cC, jk, jl, cD, jm, jn, cE, jo, jp, jq int32
	var jr, js, jt, ju, dU, dV, dW, dX, dY, dZ, d0, d1, bM, d2, d3, d4 int32
	var bN, bO, jv, jw, jx, jy, jz, jA, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, jB, jC, aB, bg, ac, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, cQ, jV, jW, cR, jX, jY, bP, bQ int32
	var oh, oi, oj, jZ, d5, j0, j1, ok, ol, j2, j3, om, on, j4, d6, oo int64
	var op, j5, d7, oq, or, j6, d8 int64
	var os float64
	_, _, _, _, _ = kj, km, nk, np, nx
	j7 = m.G0
	b = j7 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d9 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j8
	oh = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oh
	if l3 == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS <= -1 {
		goto f
	}
	if cS == 0 {
		goto am
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 95363
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 21592
	kj = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bs
	}
	el = bi + 4913
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	if l2 < 0 {
		goto bu
	}
	em = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bi+102398, b)
	a = m.M
f:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bT == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
r:
	er = m.G1
	Fn10645(m, er+95358, 726, er+2510)
	a = m.M
	bP = b
	bQ = 0
j:
	m.G0 = bP + 112
	return bQ
s:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eu + 1
bw:
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ev + 1
bx:
	ew = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	cX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	ko = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cX, ko)
	a = m.M
	if bj == 0 {
		goto by
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ex {
		bW = bj
		goto t
	}
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ey
	aL = bj
	cY = ey
bz:
	if 1073741823 < cY {
		bW = aL
		goto t
	}
	eB = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eB
	if eB != 0 {
		bW = aL
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bW = aL
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kt = m.G5
	if E != kt {
		goto u
	}
	ku = m.G5
	if f != ku {
		goto u
	}
	kv = m.G5
	if bW == kv {
		goto u
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	eD = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[168])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[169])))
	kx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cZ, kx)
	a = m.M
	if bk == eC {
		goto bA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	af = bk
bC:
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nc = m.G28
	if nb == nc {
		goto bD
	}
	hn = b + 92
	bB = af
	aU = 0
	ho = -2147483648
bE:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	i = Fn10635(m, bB, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if aU == hp {
		goto v
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hq {
		goto v
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hr
	if hr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto ap
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht
	if ht != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ap:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hu
	nd = m.G5
	ag = 735
	if i == hu {
		X = cn
		Y = nd
		Z = ag
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ne = m.G29
	if hv == ne {
		goto bF
	}
	nf = m.G12
	if hv != nf {
		goto bG
	}
	hw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hw != 2 {
		bC = hw
		goto aq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hy {
		hz = hx
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hy + 1
	ng = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hz = ng
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hA + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	dB = cp
	dC = co
ar:
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hG {
		goto as
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hH
	if hH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	au = dB
	av = dC
w:
	hT = b + 92
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	dF = nC
bJ:
	aw = *(*int32)(unsafe.Add(a, uint32(dF)))
	if aw == 0 {
		goto bK
	}
	nD = m.G5
	if aw != nD {
		goto bL
	}
bK:
	hU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if hU != 0 {
		dF = hU
		goto bJ
	}
	dG = 0
	ax = dG
	L = dG
	T = dG
bM:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hX
	hY = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[168])))
	dI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[170])))
	nG = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nF, dI, nG)
	a = m.M
	if bH == hX {
		goto bN
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hZ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hZ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ah = bH
bP:
	nK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nL = m.G28
	if nK == nL {
		goto bQ
	}
	aW = 0
	bI = ah
	h5 = hT
	h6 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = Fn10635(m, bI, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if aW == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h9 {
		goto at
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ia
	if ia != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	if aX == 0 {
		goto bS
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ib
	if L == ib {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if ax == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if T == 0 {
		V = aX
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ih {
		V = aX
		goto c
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ii
	if ii == 0 {
		iQ = aX
		goto au
	}
	V = aX
c:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iR
	iS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[168])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[171])))
	n6 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, n5, dQ, n6)
	a = m.M
	if bK == iR {
		goto bT
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iT + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	aj = bK
bV:
	oc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	od = m.G28
	if oc == od {
		goto bW
	}
	aZ = 0
	bL = aj
	i0 = -2147483648
	i1 = hT
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	oe = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[172])))
	if aA == 0 {
		goto bY
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i2 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = i2 + 1
bZ:
	i3 = m.Env.PyObject_Vectorcall(m, bL, i1, i0, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i3
	if aZ == 0 {
		goto A
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i4 {
		goto A
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i5
	if i5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i6 {
		goto av
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	i8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i8 {
		goto aw
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i9
	if i9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aw:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ja
	if i3 != 0 {
		goto b0
	}
bY:
	of = m.G5
	jc = of
b1:
	jd = 0
	dS = jc
b2:
	W = 0
	aa = jd
	a2 = dS
	a3 = dS
	a4 = W
	a5 = W
	a6 = W
	a7 = 741
	a8 = W
	a9 = W
	ba = au
	ab = W
	bb = W
	bc = W
	bd = W
	be = V
	bf = av
g:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cC == 0 {
		goto B
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jk {
		goto B
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jl
	if jl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
B:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cD == 0 {
		goto C
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jm {
		goto C
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jn
	if jn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
C:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cE == 0 {
		goto D
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jo {
		goto D
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jp
	if jp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
D:
	if ab == 0 {
		goto E
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jq {
		goto E
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jr
	if jr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < js {
		goto F
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jt
	if jt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	ju = m.G1
	Fn10645(m, ju+95358, a7, ju+2510)
	a = m.M
	dU = a2
	dV = a3
	dW = a4
	dX = a5
	dY = a6
	dZ = 0
	d0 = a8
	d1 = a9
	bM = ba
	d2 = bb
	d3 = bc
	d4 = bd
	bN = be
	bO = bf
b3:
	if bO == 0 {
		goto G
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jv {
		goto G
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jw
	if jw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
G:
	if bM == 0 {
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	if bN == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	if dX == 0 {
		aB = dU
		bg = dV
		ac = b
		aC = dW
		aD = dY
		aE = dZ
		aF = d0
		aG = d1
		aH = d2
		aI = d3
		aJ = d4
		goto J
	}
	cF = dU
	cG = dV
	cH = dW
	cI = dX
	cJ = dY
	cK = dZ
	cL = d0
	cM = d1
	cN = d2
	cO = d3
	cP = d4
b4:
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		aB = cF
		bg = cG
		ac = b
		aC = cH
		aD = cJ
		aE = cK
		aF = cL
		aG = cM
		aH = cN
		aI = cO
		aJ = cP
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		aB = cF
		bg = cG
		ac = b
		aC = cH
		aD = cJ
		aE = cK
		aF = cL
		aG = cM
		aH = cN
		aI = cO
		aJ = cP
		goto J
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	aB = cF
	bg = cG
	ac = b
	aC = cH
	aD = cJ
	aE = cK
	aF = cL
	aG = cM
	aH = cN
	aI = cO
	aJ = cP
J:
	if aC == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aI == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	if aF == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	if aG == 0 {
		goto O
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jL {
		goto O
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jM
	if jM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
O:
	if aH == 0 {
		goto P
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jN {
		goto P
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jO
	if jO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if aD == 0 {
		goto Q
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jP {
		goto Q
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jQ
	if jQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if aB == 0 {
		goto R
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jR {
		goto R
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jS
	if jS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	jT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jT {
		goto ax
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jU
	if jU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if cQ == 0 {
		goto S
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jV {
		goto S
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jW
	if jW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if cR == 0 {
		bP = ac
		bQ = aE
		goto j
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jX {
		bP = ac
		bQ = aE
		goto j
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jY
	if jY != 0 {
		bP = ac
		bQ = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bP = ac
	bQ = aE
	goto j
k:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	f = bU
	E = es
	goto s
b5:
	if aK == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eo
	if eo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto f
am:
	switch l2 {
	case 0:
		goto b6
	case 1:
		cV = 0
		goto ay
	case 2:
		goto b7
	default:
		goto br
	}
an:
	j9 = m.G1
	ka = Fn10745(m, l3, l1+l2<<2, b+88, b+80, l2, cS, j9+95363)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ka < 0 {
		goto b5
	}
	if aK != 0 {
		bR = aK
		goto b8
	}
	kb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < ec {
		goto b9
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = ec + 1
b9:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ed
	bR = ed
b8:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ee != 0 {
		f = bR
		E = ee
		goto s
	}
	kd = m.G5
	ef = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < ef {
		bU = bR
		goto k
	}
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(ke))) = ef + 1
	bU = bR
	goto k
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	goto an
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ea {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ea + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	goto ao
az:
	kh = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ek {
		bU = cW
		goto k
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = ek + 1
	bU = cW
	goto k
b6:
	kf = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ei {
		goto cc
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = ei + 1
cc:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ej
	cW = ej
	goto az
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	if cV != 0 {
		f = bh
		E = cV
		goto s
	}
	cW = bh
	goto az
b7:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eg + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	cV = bS
	goto ay
bs:
	el = bi + 5666
	goto bt
bu:
	em = 0
	goto bv
aA:
	O = 0
	aa = jg
	a2 = dT
	a3 = dT
	a4 = O
	a5 = O
	a6 = jh
	a7 = ji
	a8 = O
	a9 = O
	ba = O
	ab = jj
	bb = O
	bc = O
	bd = O
	be = O
	bf = O
	goto g
b:
	jf = 0
	jg = X
	dT = Y
	jh = jf
	ji = Z
	jj = jf
	goto aA
a:
	dz = 0
	aa = k
	a2 = l
	a3 = n
	a4 = o
	a5 = p
	a6 = q
	a7 = r
	a8 = s
	a9 = t
	ba = dz
	ab = u
	bb = v
	bc = w
	bd = x
	be = dz
	bf = dz
	goto g
h:
	S = 0
	k = bz
	l = f
	n = E
	o = S
	p = S
	q = S
	r = bA
	s = S
	t = S
	u = S
	v = S
	w = S
	x = S
	goto a
by:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto aB
	}
	kp = m.G17
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, ez, kq)
	a = m.M
	if kr != 0 {
		goto cf
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eA
	bz = eA
	bA = 734
	goto h
aB:
	bV = Fn10651(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	if bV != 0 {
		goto cg
	}
	bz = 0
	bA = 734
	goto h
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cg:
	ks = *(*int32)(unsafe.Add(a, uint32(bV)))
	aL = bV
	cY = ks
	goto bz
u:
	eH = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[168])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[173])))
	kE = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kD, c1, kE)
	a = m.M
	if bl == 0 {
		goto ch
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		P = bl
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	P = bl
aC:
	kI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[174])))
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eM == 0 {
		goto ci
	}
	kK = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, P, eL)
	a = m.M
	G = kK
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	eN = 744
	if G == 0 {
		bz = P
		bA = eN
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	kM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kN = m.G28
	if kM == kN {
		goto ck
	}
	aM = 0
	bm = G
	eU = b + 92
	eV = -2147483648
cl:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	e = Fn10635(m, bm, eU, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if aM == eW {
		goto T
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eZ {
		goto aE
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e0
	if e0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aE:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e == e1 {
		bz = c2
		bA = eN
		goto h
	}
	kO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kP = m.G25
	kQ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[175])))
	if kO != kP {
		goto cm
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c3&1 == 0 {
		goto cn
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bn = e
cp:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[176])))
	F = Fn10865(m, bn, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if F == 0 {
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aG:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	fc = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[168])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[177])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, k0, c5, k1)
	a = m.M
	if bo == fb {
		goto cq
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fd < 1073741824 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k2 = m.G5
	if bo != k2 {
		goto U
	}
	c = F
l:
	fC = 0
	fD = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[168])))
	lv = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[177])))
	lw = m.Env.PyDict_SetItem(m, lu, lv, c)
	a = m.M
	if fC <= lw {
		goto cs
	}
	hf = fC
	hg = E
	hh = 750
ct:
	as = 0
	k = hf
	l = f
	n = hg
	o = c
	p = e
	q = as
	r = hh
	s = as
	t = as
	u = as
	v = as
	w = as
	x = as
	goto a
bA:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aH
	}
	ky = m.G17
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, eF, kz)
	a = m.M
	if kA != 0 {
		goto cu
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	kB = m.G5
	X = eG
	Y = kB
	Z = 735
	goto b
aH:
	c0 = Fn10651(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	kC = m.G5
	if c0 != 0 {
		af = c0
		goto bC
	}
	X = 0
	Y = kC
	Z = 735
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
aI:
	bz = 0
	bA = 744
	goto h
ch:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cv
	}
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eJ, kG)
	a = m.M
	if kH == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eK = Fn10651(m, c1)
	a = m.M
	if eK == 0 {
		goto aI
	}
	P = eK
	goto aC
ci:
	kL = m.Env.PyObject_GetAttr(m, P, eL)
	a = m.M
	G = kL
	goto cj
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eQ + 1
cw:
	eR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eR {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eR + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	aM = bX
	bm = bY
	eU = b + 88
	eV = 1
	goto cl
V:
	at = 0
	k = dx
	l = f
	n = E
	o = F
	p = e
	q = at
	r = dy
	s = at
	t = at
	u = at
	v = at
	w = at
	x = at
	goto a
W:
	dx = dw
	dy = 748
	goto V
aK:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hi
	dw = hi
	goto W
aL:
	dw = 0
	goto W
aM:
	dx = 0
	dy = 749
	goto V
U:
	fh = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[177])))
	la = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, k9, c7, la)
	a = m.M
	if bq == 0 {
		goto cy
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fi {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = bq
cA:
	fk = 0
	fl = Fn10760(m, F, br)
	a = m.M
	if fl < fk {
		dw = fk
		goto W
	}
	fm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fm {
		goto aN
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fn
	if fn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if fl != 0 {
		goto cB
	}
	c = F
	goto l
aO:
	if 1073741823 < c6 {
		goto aP
	}
	fg = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fg
	if fg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k7 = m.G5
	if bp != k7 {
		goto U
	}
	c = F
	goto l
cq:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cC
	}
	k3 = m.G17
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ff, k4)
	a = m.M
	if k5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	bZ = Fn10651(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	if bZ == 0 {
		goto aL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	bp = bZ
	c6 = k6
	goto aO
cr:
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fe
	bp = bo
	c6 = fe
	goto aO
aF:
	ad = 0
	k = c2
	l = f
	n = E
	o = ad
	p = e
	q = ad
	r = 747
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN == 0 {
		goto aF
	}
	bn = aN
	goto cp
cD:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e4 != 0 {
		goto cE
	}
	c4 = e6
cF:
	e7 = 100
	e8 = base.I32_div_s(c4, e7)
	kX = m.Env.PyLong_FromLong(m, e8-base.B2i32(c4 < e8*e7))
	a = m.M
	aN = kX
	goto m
cm:
	kW = m.Env.PyNumber_FloorDivide(m, e, e2)
	a = m.M
	aN = kW
	goto m
cn:
	e4 = c3 & 2
	e5 = int32(uint32(c3) >> 3)
	if e5 == 1 {
		goto cD
	}
	if e5 != 2 {
		goto cG
	}
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	jZ = oi<<30 | oj
	if e4 != 0 {
		goto cH
	}
	d5 = jZ
cI:
	j0 = 100
	j1 = base.I64_div_s(d5, j0)
	kR = m.Env.PyLong_FromLongLong(m, j1-base.I64_extend_i32_u(base.B2i32(d5 < j1*j0)))
	a = m.M
	aN = kR
	goto m
cG:
	kS = m.G25
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+48))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+116))
	kV = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, e, e2)
	a = m.M
	aN = kV
	goto m
cH:
	d5 = 0 - jZ
	goto cI
cE:
	c4 = 0 - e6
	goto cF
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k8 = m.G5
	if bp != k8 {
		goto U
	}
	c = F
	goto l
cy:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cJ
	}
	lb = m.G17
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fj, lc)
	a = m.M
	if ld == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	c8 = Fn10651(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	if c8 == 0 {
		goto aL
	}
	br = c8
	goto cA
cB:
	fo = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[168])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[177])))
	lf = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, le, c9, lf)
	a = m.M
	if bs == 0 {
		goto cK
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fp {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	B = bs
cM:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lj = m.G25
	lk = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[178])))
	if fs != lj {
		goto cN
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if db&1 == 0 {
		goto cO
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ft {
		dc = aO
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft + 1
	dc = aO
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c = dc
	goto l
cK:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aT
	}
	lg = m.G17
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fq, lh)
	a = m.M
	if li != 0 {
		goto cP
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fr
	dx = fr
	dy = 749
	goto V
aT:
	da = Fn10651(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	if da == 0 {
		goto aM
	}
	B = da
	goto cM
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al == 0 {
		goto aM
	}
	dc = al
	goto aQ
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if fu != 0 {
		goto cR
	}
	fx = fw
cS:
	lt = m.Env.PyLong_FromLong(m, fx+1)
	a = m.M
	al = lt
	goto i
cN:
	lq = m.G22
	if fs != lq {
		goto cT
	}
	os = *(*float64)(unsafe.Add(a, uint32(B)+8))
	lr = m.Env.PyFloat_FromDouble(m, base.F64_add(os, float64(1)))
	a = m.M
	al = lr
	goto i
cO:
	fu = db & 2
	fv = int32(uint32(db) >> 3)
	if fv == 1 {
		goto cQ
	}
	if fv != 2 {
		goto cU
	}
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	j2 = ok<<30 | ol
	if fu != 0 {
		goto cV
	}
	j3 = j2
cW:
	ll = m.Env.PyLong_FromLongLong(m, j3+1)
	a = m.M
	al = ll
	goto i
cU:
	lm = m.G25
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+48))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, B, aO)
	a = m.M
	al = lp
	goto i
cV:
	j3 = 0 - j2
	goto cW
cT:
	ls = m.Env.PyNumber_Add(m, B, aO)
	a = m.M
	al = ls
	goto i
cR:
	fx = 0 - fw
	goto cS
cs:
	fE = 0
	lx = m.G5
	if E != lx {
		d = E
		y = fE
		goto aU
	}
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[179])))
	lA = m.G5
	dd = 0
	H = Fn10631(m, lz, dd, dd)
	a = m.M
	if H != 0 {
		goto cX
	}
	hf = dd
	hg = lA
	hh = 752
	goto ct
aU:
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[180])))
	g = Fn10831(m, c, lI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		goto cY
	}
	aP = 0
	k = aP
	l = f
	n = d
	o = c
	p = e
	q = aP
	r = 754
	s = aP
	t = aP
	u = fE
	v = aP
	w = aP
	x = y
	goto a
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	fF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fF + 1
cZ:
	fG = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	fH = 0
	de = m.Env.PyObject_VectorcallMethod(m, lC, b+88, int32(-2147483646), fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	fI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fI {
		goto aV
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fJ
	if fJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	lD = m.G5
	if de == 0 {
		Q = 0
		aa = fH
		a2 = f
		a3 = lD
		a4 = c
		a5 = e
		a6 = Q
		a7 = 753
		a8 = Q
		a9 = Q
		ba = Q
		ab = Q
		bb = Q
		bc = Q
		bd = H
		be = Q
		bf = Q
		goto g
	}
	lE = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fK {
		goto aW
	}
	lF = m.G5
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = fL
	if fL != 0 {
		goto aW
	}
	lG = m.G5
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = de
	y = H
	goto aU
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = m.G25
	lL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[183])))
	if lJ != lK {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0&1 == 0 {
		goto c0
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	am = c
	df = b0
c2:
	if df&1 == 0 {
		goto c3
	}
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if fS <= 1073741823 {
		goto c4
	}
	h = am
Y:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l6 = m.G25
	l7 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[184])))
	if l5 != l6 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4&1 == 0 {
		goto c5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f0 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	an = c
	dg = b4
c7:
	if dg&1 == 0 {
		goto c8
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if f5 <= 1073741823 {
		goto c9
	}
	j = an
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	mn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mo = m.G25
	if mn != mo {
		goto da
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dh&1 == 0 {
		goto db
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
dc:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[185])))
	bu = dh
	b9 = mq
	ao = d
dd:
	if bu&1 == 0 {
		goto de
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	dl = bu
	ap = d
	ca = ao
dg:
	if dl&1 == 0 {
		goto dh
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		z = ap
		A = ca
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = ap
	cd = mJ
	ce = ca
di:
	gn = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gn {
		z = cc
		A = ce
		goto ab
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gp
	if gp != 0 {
		z = cc
		A = ce
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	z = cc
	A = ce
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	mO = m.G5
	if f != mO {
		R = f
		goto aX
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[168])))
	dn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[186])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mP, dn, mQ)
	a = m.M
	if bv == gq {
		goto dj
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gs {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gs + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	ae = bv
dl:
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G28
	if mW == mX {
		goto dm
	}
	aR = 0
	gB = b + 92
	bw = ae
	gC = -2147483648
dn:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	dp = Fn10635(m, bw, gB, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	if aR == gD {
		goto ac
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gE {
		goto ac
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gF
	if gF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		goto aY
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mY = m.G5
	if dp != 0 {
		goto do
	}
	ch = 0
	aa = gG
	a2 = mY
	a3 = d
	a4 = c
	a5 = e
	a6 = z
	a7 = 760
	a8 = h
	a9 = j
	ba = ch
	ab = ch
	bb = A
	bc = g
	bd = y
	be = ch
	bf = ch
	goto g
aZ:
	aT = 0
	k = aT
	l = f
	n = d
	o = c
	p = e
	q = aT
	r = 755
	s = aT
	t = aT
	u = aT
	v = aT
	w = g
	x = y
	goto a
a0:
	fW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fW {
		h = b3
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fX
	if fX != 0 {
		h = b3
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	h = b3
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(am))) = fS + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = l4
	b3 = am
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	if b1 == 0 {
		goto aZ
	}
	b2 = fV
	b3 = b1
	goto a0
dp:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[187])))
	lZ = m.Env.PyNumber_And(m, I, lY)
	a = m.M
	fV = I
	b1 = lZ
	goto a1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	if I == 0 {
		goto aZ
	}
	lT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lU = m.G25
	if lT != lU {
		goto dp
	}
	lV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	am = I
	df = lV
	goto c2
dq:
	lS = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	I = lS
	goto n
dr:
	lO = m.G25
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+48))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+48))
	lR = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	I = lR
	goto n
X:
	lN = m.Env.PyNumber_Rshift(m, c, fM)
	a = m.M
	I = lN
	goto n
c0:
	fO = b0 & 2
	fP = int32(uint32(b0) >> 3)
	if fP == 1 {
		goto ds
	}
	if fP != 2 {
		goto dr
	}
	om = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	on = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	j4 = om<<30 | on
	if fO != 0 {
		goto dt
	}
	d6 = j4
du:
	if d6 < 0 {
		goto X
	}
	lM = m.Env.PyLong_FromLongLong(m, int64(uint64(d6)>>32))
	a = m.M
	I = lM
	goto n
ds:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fO != 0 {
		goto dv
	}
	fR = fQ
dw:
	if 0 <= fR {
		goto dq
	}
	goto X
dt:
	d6 = 0 - j4
	goto du
dv:
	fR = 0 - fQ
	goto dw
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if df&2 == 0 {
		fU = fT
		goto dx
	}
	fU = 1073741824 - fT
dx:
	lW = m.Env.PyLong_FromLong(m, fU&65535)
	a = m.M
	fV = am
	b1 = lW
	goto a1
a2:
	by = 0
	k = by
	l = f
	n = d
	o = c
	p = e
	q = by
	r = 756
	s = h
	t = by
	u = by
	v = by
	w = g
	x = y
	goto a
a3:
	f9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < f9 {
		j = b7
		goto aa
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ga
	if ga != 0 {
		j = b7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	j = b7
	goto aa
c9:
	*(*int32)(unsafe.Add(a, uint32(an))) = f5 + 1
	mm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = mm
	b7 = an
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	if b5 == 0 {
		goto a2
	}
	b6 = f8
	b7 = b5
	goto a3
dy:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[188])))
	ml = m.Env.PyNumber_And(m, J, mk)
	a = m.M
	f8 = J
	b5 = ml
	goto a4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if J == 0 {
		goto a2
	}
	mf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mg = m.G25
	if mf != mg {
		goto dy
	}
	mh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = J
	dg = mh
	goto c7
dz:
	me = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	J = me
	goto o
dA:
	ma = m.G25
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+48))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+48))
	md = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	J = md
	goto o
Z:
	l9 = m.Env.PyNumber_Rshift(m, c, fZ)
	a = m.M
	J = l9
	goto o
c5:
	f1 = b4 & 2
	f2 = int32(uint32(b4) >> 3)
	if f2 == 1 {
		goto dB
	}
	if f2 != 2 {
		goto dA
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	j5 = oo<<30 | op
	if f1 != 0 {
		goto dC
	}
	d7 = j5
dD:
	if d7 < 0 {
		goto Z
	}
	l8 = m.Env.PyLong_FromLongLong(m, int64(uint64(d7)>>48))
	a = m.M
	J = l8
	goto o
dB:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f1 != 0 {
		goto dE
	}
	f4 = f3
dF:
	if 0 <= f4 {
		goto dz
	}
	goto Z
dC:
	d7 = 0 - j5
	goto dD
dE:
	f4 = 0 - f3
	goto dF
c8:
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if dg&2 == 0 {
		f7 = f6
		goto dG
	}
	f7 = 1073741824 - f6
dG:
	mi = m.Env.PyLong_FromLong(m, f7&4095)
	a = m.M
	f8 = an
	b5 = mi
	goto a4
a5:
	dv = 0
	k = dv
	l = f
	n = d
	o = c
	p = e
	q = dv
	r = 758
	s = h
	t = j
	u = dv
	v = he
	w = g
	x = y
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	if cb == 0 {
		he = dm
		goto a5
	}
	cc = cb
	cd = gm
	ce = dm
	goto di
dH:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[189])))
	mN = m.Env.PyNumber_And(m, K, mM)
	a = m.M
	cb = mN
	gm = K
	dm = aQ
	goto a6
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		he = aQ
		goto a5
	}
	mG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mH = m.G25
	if mG != mH {
		goto dH
	}
	mI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dl = mI
	ap = K
	ca = aQ
	goto dg
dI:
	mF = m.Env.PyLong_FromLong(m, int32(uint32(di)>>8))
	a = m.M
	K = mF
	aQ = ao
	goto p
dJ:
	mB = m.G25
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+48))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+48))
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	K = mE
	aQ = ao
	goto p
ad:
	mA = m.Env.PyNumber_Rshift(m, d, dj)
	a = m.M
	K = mA
	aQ = dk
	goto p
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt != 0 {
		goto dK
	}
	b8 = 0
	k = b8
	l = f
	n = d
	o = c
	p = e
	q = b8
	r = 757
	s = h
	t = j
	u = b8
	v = b8
	w = g
	x = y
	goto a
da:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[190])))
	mu = m.Env.PyNumber_And(m, d, mt)
	a = m.M
	bt = mu
	goto a7
db:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh&2 == 0 {
		gd = gc
		goto dL
	}
	gd = 1073741824 - gc
dL:
	mr = m.Env.PyLong_FromLong(m, gd&255)
	a = m.M
	bt = mr
	goto a7
dK:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G25
	mx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[185])))
	if mv != mw {
		dj = ge
		dk = bt
		goto ad
	}
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = my
	b9 = ge
	ao = bt
	goto dd
de:
	gg = bu & 2
	gh = int32(uint32(bu) >> 3)
	if gh == 1 {
		goto dM
	}
	if gh != 2 {
		goto dJ
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	j6 = oq<<30 | or
	if gg != 0 {
		goto dN
	}
	d8 = j6
dO:
	if d8 < 0 {
		dj = b9
		dk = ao
		goto ad
	}
	mz = m.Env.PyLong_FromLongLong(m, int64(uint64(d8)>>8))
	a = m.M
	K = mz
	aQ = ao
	goto p
dM:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gg != 0 {
		goto dP
	}
	di = gi
dQ:
	if 0 <= di {
		goto dI
	}
	dj = b9
	dk = ao
	goto ad
dN:
	d8 = 0 - j6
	goto dO
dP:
	di = 0 - gi
	goto dQ
dh:
	gk = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dl&2 == 0 {
		gl = gk
		goto dR
	}
	gl = 1073741824 - gk
dR:
	mK = m.Env.PyLong_FromLong(m, gl&63)
	a = m.M
	cb = mK
	gm = ap
	dm = ca
	goto a6
aX:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gL
	gM = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[168])))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[171])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dq, m3)
	a = m.M
	if ci == gL {
		goto dS
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gN {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gN + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
dU:
	dr = 0
	ds = 761
	C = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if C != 0 {
		goto dV
	}
	k = 0
	l = R
	n = d
	o = c
	p = e
	q = z
	r = ds
	s = h
	t = j
	u = dr
	v = A
	w = g
	x = y
	goto a
dj:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto a8
	}
	mR = m.G17
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, gt, mS)
	a = m.M
	if mT != 0 {
		goto dW
	}
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu
	mU = m.G5
	gv = gu
	gw = mU
dX:
	k = gv
	l = gw
	n = d
	o = c
	p = e
	q = z
	r = 760
	s = h
	t = j
	u = 0
	v = A
	w = g
	x = y
	goto a
a8:
	do = Fn10651(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = do
	mV = m.G5
	if do != 0 {
		ae = do
		goto dl
	}
	gv = 0
	gw = mV
	goto dX
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dm:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gx {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gx + 1
dY:
	gy = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gy {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gy + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto a9
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	aR = cf
	gB = b + 88
	bw = cg
	gC = 1
	goto dn
do:
	mZ = m.G5
	gJ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < gJ {
		goto ba
	}
	m0 = m.G5
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = gK
	if gK != 0 {
		goto ba
	}
	m1 = m.G5
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	R = dp
	goto aX
dS:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto bb
	}
	m4 = m.G17
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, gO, m5)
	a = m.M
	if m6 != 0 {
		goto d0
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gP
	gR = gP
d1:
	k = gR
	l = R
	n = d
	o = c
	p = e
	q = z
	r = 761
	s = h
	t = j
	u = 0
	v = A
	w = g
	x = y
	goto a
bb:
	gQ = Fn10651(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gQ
	if gQ != 0 {
		goto dU
	}
	gR = 0
	goto d1
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dV:
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gS + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	gT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gT {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gT + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = h
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j
	gV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gV {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gV + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = z
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gW + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = A
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gX + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m8 = m.G28
	if m7 == m8 {
		goto d8
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g2 = b + 92
	aS = m9
	bx = aq
	g3 = -2147483648
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	g4 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = na
	ar = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[191])))
	if ar == 0 {
		k = C
		l = R
		n = d
		o = c
		p = e
		q = z
		r = ds
		s = h
		t = j
		u = dr
		v = A
		w = g
		x = y
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5 + 1
ea:
	dt = m.Env.PyObject_Vectorcall(m, bx, g2, g3, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	if aS == 0 {
		goto ae
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto ae
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g8 {
		goto bc
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g9
	if g9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ha {
		goto bd
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hb
	if hb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto be
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = du
	if dt == du {
		k = du
		l = R
		n = d
		o = c
		p = e
		q = z
		r = ds
		s = h
		t = j
		u = dr
		v = A
		w = g
		x = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cF = R
	cG = d
	cH = c
	cI = e
	cJ = z
	cK = dt
	cL = h
	cM = j
	cN = A
	cO = g
	cP = y
	goto b4
d8:
	cj = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gY + 1
eb:
	gZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gZ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gZ + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g0 {
		goto bf
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g1
	if g1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	g2 = b + 88
	aS = cj
	bx = ck
	g3 = 1
	goto d9
bD:
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
ed:
	hk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hk {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hk + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	hl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hl {
		goto bg
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hm
	if hm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	hn = b + 88
	bB = cm
	aU = cl
	ho = 1
	goto bE
bG:
	nr = m.G5
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D == 0 {
		X = cn
		Y = nr
		Z = ag
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hI {
		goto bh
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hJ
	if hJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bh:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ns = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ns)+112))
	aV = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if aV == dD {
		hK = dD
		goto ef
	}
	bF = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bF != 0 {
		goto eg
	}
	hK = 1
ef:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hL {
		goto bi
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hM
	if hM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	nt = m.G5
	hN = 0
	nu = Fn10754(m)
	a = m.M
	if nu != 0 {
		X = hN
		Y = nt
		Z = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	hO = m.G1
	if aV != 0 {
		goto eh
	}
	hP = 21592
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO + hP
	nv = m.G35
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, hO+44210, b+64)
	a = m.M
	ny = m.G5
	X = hN
	Y = ny
	Z = ag
	goto b
ej:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	hE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hE {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hE + 1
ek:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	hF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hF {
		dB = bE
		dC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF + 1
	dB = bE
	dC = bD
	goto ar
aq:
	if bC < 3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	nh = m.G1
	ni = m.G35
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+102482, b+32)
	a = m.M
	nl = m.G5
	X = cn
	Y = nl
	Z = ag
	goto b
bF:
	hB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hB == 2 {
		goto ej
	}
	bC = hB
	goto aq
el:
	dA = 0
	nm = m.G5
	if bC < dA {
		X = dA
		Y = nm
		Z = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hC = m.G1
	if bC == 1 {
		goto em
	}
	hD = 21592
en:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC + hD
	nn = m.G35
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, hC+44210, b+48)
	a = m.M
	nq = m.G5
	X = dA
	Y = nq
	Z = ag
	goto b
em:
	hD = 102944
	goto en
eg:
	hQ = 0
	nz = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	nA = Fn10753(m, nz, 2)
	a = m.M
	nB = m.G5
	if hQ <= nA {
		goto eo
	}
	jg = 0
	dT = nB
	jh = hQ
	ji = ag
	jj = D
	goto aA
eh:
	hP = 102944
	goto ei
eo:
	hR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hR {
		au = bF
		av = aV
		goto w
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hS
	if hS != 0 {
		au = bF
		av = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	au = bF
	av = aV
	goto w
bL:
	hV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hV {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hV + 1
ep:
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hW {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hW + 1
eq:
	nE = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = aw
	L = dH
	T = nE
	goto bM
d:
	Fn10647(m, bG, L, ax, T)
	a = m.M
	N = 0
	je = m.G5
	aa = N
	a2 = je
	a3 = je
	a4 = N
	a5 = N
	a6 = N
	a7 = a0
	a8 = N
	a9 = N
	ba = au
	ab = a1
	bb = N
	bc = N
	bd = N
	be = N
	bf = av
	goto g
bj:
	a0 = 739
	a1 = ay
	goto d
au:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = iQ
	goto c
e:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ct == ay {
		goto af
	}
	il = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < il {
		goto af
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = im
	if im != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
af:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	in = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	nM = m.G35
	cu = 737
	if in == dK {
		a0 = cu
		a1 = ay
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(in)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nM)))
	if az == ai {
		goto ag
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nN)+84))
	if io&67108864 == 0 {
		goto er
	}
	nO = Fn10656(m, az, ai)
	a = m.M
	dO = nO
bk:
	if dO == 0 {
		a0 = cu
		a1 = ay
		goto d
	}
ag:
	cv = m.G1
	Fn10645(m, cv+95358, 737, cv+2510)
	a = m.M
	Fn10646(m, bG, b+108, b+100, b+104)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[168])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[170])))
	nX = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dP, nX)
	a = m.M
	if bJ == 0 {
		goto es
	}
	it = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < it {
		U = bJ
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = it + 1
	U = bJ
bl:
	n1 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[192])))
	n2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if ix == 0 {
		goto et
	}
	n3 = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, U, iw)
	a = m.M
	aY = n3
eu:
	if aY != 0 {
		goto ev
	}
	a0 = 739
	a1 = U
	goto d
bN:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto ew
	}
	nH = m.G17
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_GivenExceptionMatches(m, h0, nI)
	a = m.M
	if nJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	dJ = Fn10651(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	if dJ == 0 {
		goto e
	}
	ah = dJ
	goto bP
bQ:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < h1 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = h1 + 1
ex:
	h2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < h2 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = h2 + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	aW = cq
	bI = cr
	h5 = b + 88
	h6 = 2
	goto bR
bS:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ij {
		goto e
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ik
	if ik != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto e
er:
	nP = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+84))
	if -1 < nQ {
		goto q
	}
	if -1 < io {
		goto q
	}
	nR = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if nR&1073741824 == 0 {
		goto q
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if nS&64 == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if dL == 0 {
		goto ez
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if ip < 1 {
		a0 = cu
		a1 = ay
		goto d
	}
	iq = ip
	dM = dL + 16
eA:
	nT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if nT == ai {
		goto ag
	}
	ir = iq + -1
	if ir == 0 {
		a0 = cu
		a1 = ay
		goto d
	}
	iq = ir
	dM = dM + 4
	goto eA
q:
	nV = m.Env.PyErr_GivenExceptionMatches(m, az, ai)
	a = m.M
	dO = nV
	goto bk
ez:
	dN = az
eB:
	if dN == 0 {
		goto eC
	}
	is = *(*int32)(unsafe.Add(a, uint32(dN)+128))
	if is != ai {
		dN = is
		goto eB
	}
	goto ag
eC:
	nU = m.G20
	dO = base.B2i32(ai == nU)
	goto bk
es:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto eD
	}
	nY = m.G17
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, iu, nZ)
	a = m.M
	if n0 == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	iv = Fn10651(m, dP)
	a = m.M
	if iv == 0 {
		goto bj
	}
	U = iv
	goto bl
et:
	n4 = m.Env.PyObject_GetAttr(m, U, iw)
	a = m.M
	aY = n4
	goto eu
ev:
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw == 0 {
		goto ah
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iA {
		goto ah
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iB
	if iB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ah:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iC
	cx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cx == iC {
		goto ai
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iD {
		goto ai
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iE
	if iE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iF
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cy == iF {
		goto aj
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iG {
		goto aj
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iH
	if iH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aj:
	iI = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = ax
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iJ
	if cz == iJ {
		goto ak
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iK {
		goto ak
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iL
	if iL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iM {
		goto al
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iN
	if iN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if T == 0 {
		V = aY
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iO {
		V = aY
		goto c
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iP
	if iP != 0 {
		V = aY
		goto c
	}
	iQ = aY
	goto au
bT:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto bo
	}
	n7 = m.G17
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, iU, n8)
	a = m.M
	if n9 != 0 {
		goto eE
	}
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	oa = m.G5
	jd = iV
	dS = oa
	goto b2
bo:
	dR = Fn10651(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	ob = m.G5
	if dR == 0 {
		jc = ob
		goto b1
	}
	aj = dR
	goto bV
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bW:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iW {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = iW + 1
eF:
	iX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iX {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iX + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	iY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iY {
		goto bp
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iZ
	if iZ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	aZ = cA
	bL = cB
	i0 = 1
	i1 = b + 88
	goto bX
b0:
	og = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	jb = m.G5
	dU = jb
	dV = jb
	dW = ak
	dX = ak
	dY = ja
	dZ = og
	d0 = ak
	d1 = ak
	bM = au
	d2 = ak
	d3 = ak
	d4 = ak
	bN = V
	bO = av
	goto b3
}
func Fn10878(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn10879(m)
	return a
}
