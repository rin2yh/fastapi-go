//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p21"
	"unsafe"
)

func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, li, b, c, lj, lk, ll, en, eo, lm, ln, X, ep, eq, lo, lp int32
	var s, er, es, lq, et, lr, ls, lt, lu, lv, eu, ev, ew, ex, ey, ez int32
	var eA, u, lw, lx, ly, lz, eB, eC, lA, lB, lC, cF, cG, cH, eD, eE int32
	var eF, cI, eG, cJ, cK, eH, eI, eJ, cL, eK, lD, lE, lF, ai, eL, eM int32
	var eN, lG, aj, eO, eP, lH, lI, r, eQ, eR, lJ, eS, eT, eU, lK, lL int32
	var cM, eV, cN, eW, eX, eY, lM, Y, eZ, e0, lN, lO, aO, e1, e2, lP int32
	var e3, e4, lQ, cO, Z, lR, e5, cP, e6, cQ, e7, lS, v, w, x, lT int32
	var e8, cR, lU, e9, lV, lW, i, cS, lX, lY, aP, fa, bt, fb, lZ, l3 int32
	var l4, l5, fc, bu, fd, fe, ff, fg, l6, fh, cT, fi, fj, ak, al, am int32
	var l7, fk, l8, fl, l9, ma, fm, cU, mb, fn, mc, bv, fo, fp, md, q int32
	var fq, fr, me, mf, mg, aQ, fs, cV, cW, cX, aR, aa, mh, ft, cY, mi int32
	var fu, mj, mk, t, fv, ml, mm, mn, fw, aS, fx, fy, fz, fA, fB, fC int32
	var mo, mp, mq, mr, ms, mt, cZ, fD, fE, fF, c0, fG, fH, c1, mu, mv int32
	var fI, mw, mx, my, mz, mA, mB, mC, mD, mE, c2, c3, c4, c5, K, aT int32
	var aU, aV, aW, c6, ab, fJ, fK, fL, bw, fM, fN, fO, bx, fP, fQ, fR int32
	var y, c7, mF, fS, fT, fU, c8, fV, aX, fW, c9, fX, fY, by, bz, bA int32
	var fZ, f0, f1, da, an, db, ao, mG, dc, L, mH, f2, aY, f3, bB, f4 int32
	var mI, aZ, bC, bD, ac, f5, f6, mJ, mK, ap, f7, f8, f9, ga, gb, gc int32
	var dd, gd, ge, bE, gf, gg, N, de, gh, aq, gi, ar, gj, e, z, gk int32
	var mL, df, mM, a0, gl, gm, mN, mO, mP, gn, A, mQ, gp, mR, gq, mS int32
	var mT, g, gr, gs, mU, mV, mW, mX, gt, mY, gu, dg, gv, dh, di, gw int32
	var gx, dj, gy, mZ, a1, gz, dk, dl, gA, m0, gB, dm, as, m1, m2, m3 int32
	var bF, dn, gC, do, gD, m4, gE, dp, gF, m5, gG, a2, dq, m6, bG, gH int32
	var gI, m7, m8, bH, gJ, gK, gL, gM, gN, gO, bI, gP, B, gQ, gR, m9 int32
	var gS, dr, gT, gU, ds, gV, gW, gX, bJ, gY, gZ, g0, g1, g2, bK, g3 int32
	var g4, g5, bL, g6, g7, g8, g9, ha, hb, hc, a3, dt, at, au, hd, a4 int32
	var he, bM, hf, hg, hh, hi, hj, hk, hl, na, O, av, bN, hm, hn, ho int32
	var bO, hp, hq, hr, bP, hs, ht, hu, C, du, nb, hv, hw, hx, dv, hy int32
	var a5, hz, dw, hA, bQ, nc, hB, hC, hD, hE, hF, hG, hH, hI, dx, aw int32
	var a6, nd, hJ, ne, dy, nf, hK, hL, hM, bR, hN, hO, hP, hQ, hR, hS int32
	var ax, bS, bT, ng, nh, bU, hT, hU, hV, hW, hX, hY, ay, ni, dz, dA int32
	var nj, hZ, h0, h1, h2, nk, h3, nl, nm, nn, h4, p, h5, dB, dC, a7 int32
	var a8, a9, h6, h7, h8, h9, dD, dE, dF, dG, no, dH, P, np, ia, ba int32
	var ib, bV, ic, nq, bW, bX, bb, ad, id, ie, nr, ns, az, ig, ih, ii int32
	var ij, ik, il, dI, im, in, nt, nu, nv, nw, nx, ny, bY, io, ip, Q int32
	var dJ, iq, aA, ir, aB, is, f, D, it, nz, dK, nA, bc, iu, iv, nB int32
	var nC, nD, iw, E, nE, ix, nF, iy, nG, nH, h, iz, iA, nI, nJ, nK int32
	var nL, iB, nM, iC, dL, iD, dM, dN, iE, iF, dO, iG, nN, bd, iH, dP int32
	var dQ, iI, nO, iJ, dR, aC, nP, nQ, nR, bZ, dS, iK, dT, iL, nS, iM int32
	var dU, iN, nT, iO, be, dV, nU, b0, iP, iQ, nV, nW, b1, iR, iS, iT int32
	var iU, iV, iW, b2, iX, F, iY, iZ, nX, i0, dW, i1, i2, dX, i3, i4 int32
	var i5, b3, i6, i7, i8, i9, ja, b4, jb, jc, jd, b5, nY, je, b6, b7 int32
	var jf, jg, jh, ji, jj, jk, aD, jl, jm, dY, dZ, d0, jn, bf, bg, jo int32
	var b8, jp, jq, jr, js, jt, ju, jv, nZ, aE, aF, b9, jw, jx, jy, ca int32
	var jz, jA, jB, cb, jC, jD, jE, G, d1, n0, jF, jG, jH, d2, jI, bh int32
	var jJ, d3, jK, cc, n1, cd, ce, jL, jM, jN, jO, jP, jQ, aG, cf, cg int32
	var n2, n3, ch, jR, jS, jT, jU, jV, jW, ae, d4, d5, d6, d7, d8, d9 int32
	var ea, jX, jY, bi, bj, n4, jZ, n5, eb, n6, j0, j1, j2, ci, j3, j4 int32
	var j5, j6, j7, j8, aH, cj, ck, n7, n8, cl, j9, ka, kb, kc, kd, ke int32
	var cm, kf, cn, ec, ed, ee, ef, eg, kg, co, n9, cp, cq, kh, ki, kj int32
	var kk, kl, km, cr, kn, ko, kp, cs, kq, kr, ks, ct, kt, ku, bk, oa int32
	var R, bl, aI, aJ, kv, bm, bn, bo, cu, kw, kx, ky, cv, kz, kA, kB int32
	var kC, kD, cw, kE, kF, kG, kH, kI, kJ, ob, af, S, oc, kK, od, oe int32
	var of, og, oh, eh, kL, ei, kM, oi, kN, ej, kO, oj, ok, ek, ol, aK int32
	var kP, kQ, om, on, cx, kR, kS, oo, kT, kU, kV, aL, cy, cz, op, oq int32
	var cA, kW, kX, kY, kZ, k0, k1, el, or, H, I, k2, cB, k3, k4, k5 int32
	var k6, k7, k8, k, l, j, n, o, cC, k9, la, T, U, J, V, W int32
	var cD, lb, lc, aM, bp, ag, bq, br, cE, ld, le, os, ot, ah, aN, bs int32
	var ou, lf, lg int32
	var lh, em int64
	_, _, _, _, _, _ = m8, nh, nW, n3, n8, oq
	d = 0
	li = m.G0
	b = li - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lj {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	case 3:
		goto b6
	default:
		lf = b
		lg = d
	}
b7:
	m.G0 = lf + 64
	return lg
m:
	ou = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	lf = bs
	lg = ou
	goto b7
b:
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = -1
	Fn3044(m, ah)
	a = m.M
	bs = aN
	goto m
c:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if cE == 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ld {
		goto t
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = le
	if le != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
t:
	os = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if os == 0 {
		ah = aM
		aN = ag
		goto b
	}
	ot = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, ot+13557, bq, br)
	a = m.M
	ah = aM
	aN = ag
	goto b
d:
	cD = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if cD == 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lb {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lc
	if lc != 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aM = T
	bp = U
	ag = J
	bq = V
	br = W
	goto c
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cC == 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < k9 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = la
	if la != 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	T = k
	U = l
	J = j
	V = n
	W = o
	goto d
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ky
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cv == ky {
		goto v
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kz {
		goto v
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kA
	if kA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
v:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kB
	if bl == kB {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cw == 0 {
		goto x
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kE {
		goto x
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kF
	if kF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kG
	if bo == kG {
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kH {
		goto y
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kI
	if kI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	kJ = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ob = m.G71
	if kJ == 0 {
		H = aI
		I = aJ
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ob)))
	if af == S {
		goto z
	}
	oc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	if kK&67108864 == 0 {
		goto b8
	}
	od = Fn3231(m, af, S)
	a = m.M
	ek = od
a0:
	if ek == 0 {
		H = aI
		I = aJ
		goto e
	}
z:
	ol = m.G1
	Fn3033(m, ol+13503, aI, aJ)
	a = m.M
	Fn3215(m, R, b+48, b+40, b+44)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kP + 1
b9:
	kQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = om
	on = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cx = m.Env.PyObject_VectorcallMethod(m, on, b+56, int32(-2147483646), int32(0))
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kR {
		goto a1
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kS
	if kS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	oo = m.G1
	if cx != 0 {
		goto ca
	}
	H = 300
	I = oo + 1449
e:
	k2 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = kv
	if cB == 0 {
		goto A
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		goto A
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	if k4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if bm == 0 {
		goto B
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < k5 {
		goto B
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = k6
	if k6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
B:
	if bn == 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k7 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = k8
	if k8 != 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	k = l0
	l = R
	j = b
	n = H
	o = I
	goto a
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	co = *(*int32)(unsafe.Add(a, uint32(kg)))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kg))) = n9
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if co == 0 {
		goto D
	}
	kh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kh {
		goto D
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ki
	if ki != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	if cq == 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kj {
		goto E
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kk
	if kk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	if cp == 0 {
		goto F
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kl {
		goto F
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = km
	if km != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr == 0 {
		goto G
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kn {
		goto G
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ko
	if ko != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kp
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == kp {
		goto H
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kq {
		goto H
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kr
	if kr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
H:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ks
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == ks {
		goto I
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kt {
		goto I
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ku
	if ku != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	oa = m.G1
	R = cn
	bl = bk
	aI = ec
	aJ = oa + 1449
	kv = ed
	bm = ee
	bn = ef
	bo = eg
	goto aZ
a2:
	Fn3226(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 286
	ed = a7
	ee = a8
	ef = a9
	eg = kf
	goto C
a3:
	kf = 0
	goto a2
a4:
	Fn3215(m, aF, b+4, b+8, b+12)
	a = m.M
	n4 = m.G5
	jZ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < jZ {
		goto cb
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = jZ + 1
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n6
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		goto a5
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = j1
	if j1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a5:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = jY
	if ci == 0 {
		goto J
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto J
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j5 {
		goto K
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j6
	if j6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	if bi == 0 {
		goto L
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < j7 {
		goto L
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = j8
	if j8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ck == 0 {
		goto a6
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if n7 == aH {
		goto a6
	}
	n8 = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = ck
	if cl == 0 {
		goto M
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto M
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	if cj == 0 {
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kb {
		goto N
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kc
	if kc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
N:
	if aH == 0 {
		goto O
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kd {
		goto O
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ke
	if ke != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
O:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	cn = aF
	ec = 291
	ed = dY
	ee = dZ
	ef = d0
	eg = cm
	goto C
n:
	jX = 0
	jY = jF
	bi = jX
	bj = jX
	goto a4
P:
	R = d4
	bl = d5
	aI = d6
	aJ = d7
	kv = d8
	bm = d9
	bn = ea
	bo = 0
	goto aZ
a7:
	jo = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jn
	if b8 == 0 {
		goto Q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jp {
		goto Q
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jq
	if jq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jr {
		goto R
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = js
	if js != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jt {
		goto S
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ju
	if ju != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nZ = m.G5
	if jv == nZ {
		goto cc
	}
	aE = 0
	Fn3066(m, jv, aE, aE)
	a = m.M
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == aE {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jw {
		goto T
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jx
	if jx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
T:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == jy {
		goto U
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jz {
		goto U
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jA
	if jA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
U:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == jB {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		goto V
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
V:
	jE = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(jE))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	if G == d1 {
		goto cd
	}
	n0 = m.G5
	if G != n0 {
		goto ce
	}
cd:
	jF = 0
	if G == jF {
		goto n
	}
	jG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jG {
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jH
	if jH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto n
a8:
	dD = h5
	dE = h6
	dF = h8
	dG = h9
a9:
	switch dD {
	case 0:
		goto cf
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q != 0 {
		goto cg
	}
	iq = 0
	f = iq
	D = iq
W:
	it = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[3])))
	nA = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nz, dK, nA)
	a = m.M
	if bc == 0 {
		goto ch
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iu {
		E = bc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu + 1
	E = bc
ba:
	nE = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[4])))
	nF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if iy == 0 {
		goto ci
	}
	nG = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, E, ix)
	a = m.M
	h = nG
cj:
	if h == 0 {
		kf = E
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iz {
		goto bb
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iA
	if iA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	if f == h {
		b0 = 1
		goto X
	}
	nI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if -1 < nJ {
		goto Y
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if nK&64 == 0 {
		goto Y
	}
	nL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nL)+84))
	if -1 < iB {
		goto bc
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if nM&64 == 0 {
		goto bc
	}
	iC = 1
	if f == h {
		bd = iC
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dL == 0 {
		goto ck
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if 1 <= iD {
		goto cl
	}
	iH = 0
cm:
	b0 = iH
X:
	iP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iP {
		goto bd
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iQ
	if iQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	if Q == 0 {
		goto be
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if nV == D {
		goto be
	}
	nW = m.Env.PyException_SetTraceback(m, Q, D)
	a = m.M
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = Q
	if b1 == 0 {
		goto Z
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto Z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if D == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	if b0 != 0 {
		goto cn
	}
	Fn3226(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 284
	ed = a7
	ee = a8
	ef = a9
	eg = b2
	goto C
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h1
	Fn3215(m, c6, b+16, b+20, b+24)
	a = m.M
	nk = m.G5
	h3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < h3 {
		goto co
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = h3 + 1
co:
	nm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nm
	nn = m.G1
	h4 = 0
	p = c6
	h5 = h4
	dB = aT
	dC = nn + 1449
	a7 = aU
	a8 = aV
	a9 = aW
	h6 = d
	h7 = h4
	h8 = d
	h9 = d
	goto a8
o:
	hZ = 0
	h0 = hZ
	h1 = hZ
	h2 = fS
	goto bf
ac:
	Fn3226(m, l1, ao, db, an)
	a = m.M
	nj = m.G1
	d4 = l1
	d5 = dz
	d6 = dA
	d7 = nj + 1449
	d8 = by
	d9 = bz
	ea = bA
	goto P
bg:
	dz = 0
	dA = 286
	goto ac
bh:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hd
	if bM == 0 {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		goto ad
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	if a4 == 0 {
		goto ae
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hh {
		goto ae
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi
	if hi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ae:
	if a3 == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
af:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	na = m.G5
	if hl == na {
		goto cp
	}
	O = 0
	Fn3066(m, hl, O, O)
	a = m.M
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == O {
		goto ag
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ag
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ag:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == ho {
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hp {
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hq
	if hq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hr
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == hr {
		goto ai
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hs {
		goto ai
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht
	if ht != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	hu = *(*int32)(unsafe.Add(a, uint32(av)+92))
	C = *(*int32)(unsafe.Add(a, uint32(hu)))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(hu))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if C == du {
		goto cq
	}
	nb = m.G5
	if C != nb {
		goto cr
	}
cq:
	hv = 0
	if C == hv {
		goto aj
	}
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	hI = 0
	dx = hv
	aw = hI
	a6 = hI
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	Fn3215(m, av, b+24, b+28, b+32)
	a = m.M
	nd = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < hJ {
		goto ct
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = hJ + 1
ct:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nf
	hK = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hK {
		goto bi
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hL
	if hL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = dx
	if bR == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	if aw == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hR {
		goto am
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hS
	if hS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bT == 0 {
		goto bj
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if ng == ax {
		goto bj
	}
	nh = m.Env.PyException_SetTraceback(m, bT, ax)
	a = m.M
bj:
	bU = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bT
	if bU == 0 {
		goto an
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hT {
		goto an
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hU
	if hU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
an:
	if bS == 0 {
		goto ao
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		goto ao
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	if ax == 0 {
		goto ap
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto ap
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ni = m.G1
	d4 = av
	d5 = ay
	d6 = 291
	d7 = ni + 1449
	d8 = dt
	d9 = at
	ea = au
	goto P
bk:
	da = fX
	an = fY
	db = fZ
	ao = f0
bl:
	switch da {
	case 0:
		goto cu
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N != 0 {
		goto cv
	}
	gh = 0
	e = gh
	z = gh
aq:
	gk = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[2])))
	df = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, df, mM)
	a = m.M
	if a0 == 0 {
		goto cw
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gl {
		A = a0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl + 1
	A = a0
bm:
	mQ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[4])))
	mR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gq == 0 {
		goto cx
	}
	mS = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = mS
cy:
	if g != 0 {
		goto cz
	}
	dz = A
	dA = 286
	goto ac
g:
	c6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	if K == ab {
		goto ar
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw == fL {
		goto as
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fM {
		goto as
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx == fO {
		goto at
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fP {
		goto at
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fQ
	if fQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	fR = *(*int32)(unsafe.Add(a, uint32(c6)+92))
	y = *(*int32)(unsafe.Add(a, uint32(fR)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(fR))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c7
	if y == c7 {
		goto cA
	}
	mF = m.G5
	if y != mF {
		goto cB
	}
cA:
	fS = 0
	if y == fS {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fT {
		goto o
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fU
	if fU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto o
au:
	K = 0
	aT = c2
	aU = c3
	aV = c4
	aW = c5
	goto g
bn:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3226(m, aR, mz, mA, mB)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2999(m, mC)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2999(m, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2999(m, mE)
	a = m.M
	c2 = 275
	c3 = cV
	c4 = cW
	c5 = cX
	goto au
p:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	if aQ == c0 {
		K = c0
		aT = fq
		aU = ak
		aV = al
		aW = am
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fG {
		goto bo
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fH
	if fH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bo:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	mv = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < fI {
		goto cC
	}
	mw = m.G5
	*(*int32)(unsafe.Add(a, uint32(mw))) = fI + 1
cC:
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mx
	my = m.G31
	fX = 0
	fY = d
	by = ak
	bz = al
	bA = am
	fZ = d
	f0 = d
	f1 = my
	goto bk
cD:
	cZ = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fE = cZ
cF:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto p
bp:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	Fn2999(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn2999(m, aa)
	a = m.M
	Fn2999(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn3225(m, aR, b+24, b+20, b+16)
	a = m.M
	Fn3215(m, aR, b+36, b+32, b+28)
	a = m.M
	mh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[5])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if fu == aa {
		goto cG
	}
	mj = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cY, ft)
	a = m.M
	t = mj
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto bn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ml = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ml
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[6])))
	fw = 0
	aS = m.Env.PyObject_VectorcallMethod(m, mn, b+56, int32(-2147483646), fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn2999(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto bq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bq:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	if aS == fz {
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		goto br
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
br:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3226(m, aR, mo, mp, mq)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3061(m, aR, mr, ms, mt)
	a = m.M
	K = fC
	aT = 272
	aU = cV
	aV = cW
	aW = cX
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	fq = 275
	if q == 0 {
		c2 = fq
		c3 = ak
		c4 = al
		c5 = am
		goto au
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fr + 1
cJ:
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = me
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aQ = m.Env.PyObject_VectorcallMethod(m, mg, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if fs < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto p
cK:
	md = m.Env.PyObject_GetAttr(m, cU, fm)
	a = m.M
	q = md
	goto bs
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bs = b
	goto m
q:
	l7 = m.G31
	fk = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fk {
		goto cM
	}
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(l8))) = fk + 1
cM:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	l9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l9
	ma = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[5])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fn == fl {
		goto cK
	}
	mc = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, cU, fm)
	a = m.M
	q = mc
	goto bs
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eI {
		goto bu
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eJ
	if eJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if eH != 0 {
		goto cN
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	eK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lD
	lE = m.G6
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	ai = Fn3032(m, lF, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn2999(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	if ai != 0 {
		goto cO
	}
	aM = l0
	bp = l1
	ag = b
	bq = 264
	br = eK + 1449
	goto c
cP:
	p = l1
	h5 = 1
	dB = eB
	dC = eC
	a7 = ey
	a8 = ez
	a9 = eA
	h6 = cG
	h7 = lz
	h8 = cF
	h9 = cH
	goto a8
b6:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = em
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = em
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	if l2 != 0 {
		a3 = cJ
		dt = eD
		at = eE
		au = eF
		hd = cK
		a4 = cI
		goto bh
	}
	fX = 1
	fY = cJ
	by = eD
	bz = eE
	bA = eF
	fZ = cK
	f0 = cI
	f1 = eG
	goto bk
b5:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lh
	eA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	lw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	lx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lx
	lz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lC
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 == u {
		goto cP
	}
	aD = l1
	jl = eB
	jm = eC
	dY = ey
	dZ = ez
	d0 = eA
	jn = cG
	bf = cF
	bg = cH
	goto a7
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		ak = ev
		al = ew
		am = ex
		goto q
	}
	cV = ev
	cW = ew
	cX = ex
	goto bp
b3:
	lk = m.G5
	if l2 == lk {
		goto cQ
	}
	ll = m.G1
	en = 248
	if l2 != 0 {
		goto cR
	}
	k = l0
	l = l1
	j = b
	n = en
	o = ll + 1449
	goto a
cQ:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ep + 1
cS:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	s = m.Env.PyObject_VectorcallMethod(m, lp, b+56, int32(-2147483647), eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto bv
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	lq = m.G1
	et = 263
	if s != 0 {
		goto cT
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lq + 1449
	goto a
cR:
	eo = m.G1
	lm = m.G10
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, eo+64609)
	a = m.M
	k = l0
	l = l1
	j = b
	n = en
	o = eo + 1449
	goto a
cT:
	lr = m.G31
	if s == lr {
		goto bw
	}
	ls = m.G30
	if s == ls {
		goto bw
	}
	lt = m.G5
	if s != lt {
		goto cU
	}
bw:
	lu = m.G31
	eH = base.B2i32(s == lu)
	goto bt
cU:
	lv = m.G1
	eu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= eu {
		eH = eu
		goto bt
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lv + 1449
	goto a
cN:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO + 1
cV:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	r = m.Env.PyObject_VectorcallMethod(m, lI, b+56, int32(-2147483647), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eQ {
		goto bx
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR
	if eR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	lJ = m.G1
	eS = 266
	if r != 0 {
		goto cW
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lJ + 1449
	goto a
cO:
	eL = 0
	Fn3066(m, ai, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		goto by
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eN
	if eN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lG = m.G1
	T = l0
	U = l1
	J = b
	V = 264
	W = lG + 1449
	goto d
cW:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eT + 1
cX:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cM = m.Env.PyObject_VectorcallMethod(m, lL, b+56, int32(-2147483647), eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if eV < 1073741824 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lM = m.G1
	if cM != 0 {
		goto cZ
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lM + 1449
	goto a
cY:
	cN = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eX = cN
c1:
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto aw
c0:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eZ + 1
c2:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aO = m.Env.PyObject_VectorcallMethod(m, lO, b+56, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto bz
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e2
	if e2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lP = m.G1
	if aO == 0 {
		k = l0
		l = l1
		j = b
		n = 267
		o = lP + 1449
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e3 {
		goto bA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e4
	if e4 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bA:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cO = lQ
c3:
	Z = *(*int32)(unsafe.Add(a, uint32(cO)))
	if Z == 0 {
		goto c4
	}
	lR = m.G5
	if Z != lR {
		goto c5
	}
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if e5 != 0 {
		cO = e5
		goto c3
	}
	cP = 0
	v = cP
	w = cP
	x = cP
c6:
	lT = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[5])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if e9 == 0 {
		goto c7
	}
	lV = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cR, e8)
	a = m.M
	i = lV
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	cS = 270
	if i == 0 {
		c2 = cS
		c3 = v
		c4 = w
		c5 = x
		goto au
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lY = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lX != lY {
		goto c9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fa <= bt {
		goto bB
	}
	if bt <= fa>>1 {
		goto bB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fb + 1
da:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bt<<2))) = aP
r:
	ff = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ff {
		goto bC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fg
	if fg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = Fn3212(m, l0, l6, b+52)
	a = m.M
	if fh == 1 {
		goto cL
	}
	if fh != 0 {
		cV = v
		cW = w
		cX = x
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fi {
		ak = v
		al = w
		am = x
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fj
	if fj != 0 {
		ak = v
		al = w
		am = x
		goto q
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ak = v
	al = w
	am = x
	goto q
c5:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6 + 1
db:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < e7 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e7 + 1
dc:
	lS = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	v = Z
	w = cQ
	x = lS
	goto c6
c7:
	lW = m.Env.PyObject_GetAttr(m, cR, e8)
	a = m.M
	i = lW
	goto c8
c9:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	fc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, l5, b+56, int32(-2147483646), fc)
	a = m.M
	if bu == fc {
		K = i
		aT = cS
		aU = v
		aV = w
		aW = x
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto r
bB:
	l3 = m.Env.PyList_Append(m, i, aP)
	a = m.M
	if 0 <= l3 {
		goto r
	}
	K = i
	aT = cS
	aU = v
	aV = w
	aW = x
	goto g
cG:
	mk = m.Env.PyObject_GetAttr(m, cY, ft)
	a = m.M
	t = mk
	goto cH
cE:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD
	goto cF
cB:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fV + 1
dd:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aX != 0 {
		goto de
	}
	c9 = 0
bD:
	h0 = c8
	h1 = c9
	h2 = y
	goto bf
de:
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		c9 = aX
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fW + 1
	c9 = aX
	goto bD
bE:
	da = 1
	an = aZ
	db = bC
	ao = bD
	goto bl
cu:
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dc = mG
df:
	L = *(*int32)(unsafe.Add(a, uint32(dc)))
	if L == 0 {
		goto dg
	}
	mH = m.G5
	if L != mH {
		goto dh
	}
dg:
	f2 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if f2 != 0 {
		dc = f2
		goto df
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = aY
	bC = aY
	bD = aY
di:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f5 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = f5 + 1
dj:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, mK, b+56, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto bF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bF:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f9
	if ap == f9 {
		goto bE
	}
	ga = Fn3212(m, l0, ap, b+52)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gb {
		goto bG
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gc
	if gc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ga == 1 {
		goto dk
	}
	if ga != 0 {
		goto bE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gd {
		goto bH
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ge
	if ge != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a3 = aZ
	dt = by
	at = bz
	au = bA
	hd = bC
	a4 = bD
	goto bh
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f3 + 1
dl:
	bB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	f4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = f4 + 1
dm:
	mI = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	aZ = mI
	bC = L
	bD = bB
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bs = b
	goto m
cv:
	aq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
dn:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	if ar == 0 {
		e = aq
		z = 0
		goto aq
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		e = aq
		z = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	e = aq
	z = ar
	goto aq
cw:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto do
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gm, mO)
	a = m.M
	if mP == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gn = Fn3040(m, df)
	a = m.M
	if gn == 0 {
		goto bg
	}
	A = gn
	goto bm
cx:
	mT = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = mT
	goto cy
cz:
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gr {
		goto bI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gs
	if gs != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	if e == g {
		bG = 1
		goto ay
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto az
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if mW&64 == 0 {
		goto az
	}
	mX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	if -1 < gt {
		goto bJ
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mY&64 == 0 {
		goto bJ
	}
	gu = 1
	if e == g {
		a1 = gu
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dg == 0 {
		goto dp
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if 1 <= gv {
		goto dq
	}
	gz = 0
dr:
	bG = gz
ay:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto bK
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gI
	if gI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bK:
	if N == 0 {
		goto bL
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if m7 == z {
		goto bL
	}
	m8 = m.Env.PyException_SetTraceback(m, N, z)
	a = m.M
bL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = N
	if bH == 0 {
		goto aA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aA:
	if e == 0 {
		goto aB
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		goto aB
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if z == 0 {
		goto aC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bG != 0 {
		goto ds
	}
	dz = bI
	dA = 284
	goto ac
az:
	m6 = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	bG = m6
	goto ay
bJ:
	if gt&67108864 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dk {
		goto dt
	}
	dq = 0
bM:
	bG = dq
	goto ay
h:
	gz = a1
	goto dr
dp:
	dj = e
du:
	if dj == 0 {
		goto dv
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dj)+128))
	if gy != g {
		dj = gy
		goto du
	}
	a1 = gu
	goto h
dq:
	dh = dg + 16
	di = gv + -1
dw:
	gw = *(*int32)(unsafe.Add(a, uint32(dh)))
	gx = base.B2i32(gw == g)
	if gw == g {
		a1 = gx
		goto h
	}
	if di != 0 {
		dh = dh + 4
		di = di + -1
		goto dw
	}
	a1 = gx
	goto h
dv:
	mZ = m.G14
	a1 = base.B2i32(g == mZ)
	goto h
dt:
	dl = g + 16
	gA = dk
dx:
	m0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if e == m0 {
		goto dy
	}
	gB = gA + -1
	if gB != 0 {
		dl = dl + 4
		gA = gB
		goto dx
	}
	dm = 0
dz:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+dm<<2)))
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+84))
	if -1 < m2 {
		goto i
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if m3&64 == 0 {
		goto i
	}
	bF = 1
	if e == as {
		a2 = bF
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dn == 0 {
		goto dA
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if gC < 1 {
		goto i
	}
	do = dn + 16
	gD = gC
dB:
	m4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if m4 == as {
		a2 = bF
		goto j
	}
	gE = gD + -1
	if gE == 0 {
		goto i
	}
	do = do + 4
	gD = gE
	goto dB
dy:
	dq = 1
	goto bM
j:
	dq = a2
	goto bM
dC:
	a2 = 0
	goto j
i:
	gG = dm + 1
	if gG != dk {
		dm = gG
		goto dz
	}
	goto dC
dA:
	dp = e
dD:
	if dp == 0 {
		goto dE
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dp)+128))
	if gF != as {
		dp = gF
		goto dD
	}
	a2 = bF
	goto j
dE:
	m5 = m.G14
	if as == m5 {
		a2 = bF
		goto j
	}
	goto i
ds:
	gP = m.G1
	Fn3033(m, gP+13503, 284, gP+1449)
	a = m.M
	Fn3215(m, l1, b+44, b+40, b+48)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	gR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gR {
		gS = B
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gR + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = m9
dG:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gT {
		goto bN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gU
	if gU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gV {
		goto bO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW
	if gW != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bO:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gX
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gX {
		goto aD
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gY {
		goto aD
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	if gZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK == g2 {
		goto aE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aE
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = db
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	if bL == g6 {
		goto aF
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g7 {
		goto aF
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g8
	if g8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aF:
	if ao == 0 {
		goto aG
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	if an == 0 {
		goto aH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	da = 0
	goto bl
cp:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dt
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hB
	if bQ == hB {
		goto aI
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aI
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aI:
	if at == 0 {
		goto aJ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if au == 0 {
		ah = l0
		aN = b
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hG {
		ah = l0
		aN = b
		goto b
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hH
	if hH != 0 {
		ah = l0
		aN = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ah = l0
	aN = b
	goto b
cr:
	dv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hy + 1
dH:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if a5 != 0 {
		goto dI
	}
	dw = 0
bQ:
	dx = C
	aw = dv
	a6 = dw
	goto cs
dI:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hz {
		dw = a5
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hz + 1
	dw = a5
	goto bQ
bR:
	dD = 1
	dE = bW
	dF = bX
	dG = bb
	goto a9
cf:
	no = *(*int32)(unsafe.Add(a, uint32(p)+92))
	dH = no
dJ:
	P = *(*int32)(unsafe.Add(a, uint32(dH)))
	if P == 0 {
		goto dK
	}
	np = m.G5
	if P != np {
		goto dL
	}
dK:
	ia = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if ia != 0 {
		dH = ia
		goto dJ
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bW = ba
	bX = ba
	bb = ba
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	id = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < id {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = id + 1
dN:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ie
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	az = m.Env.PyObject_VectorcallMethod(m, ns, b+56, int32(-2147483647), ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	ig = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ig {
		goto bS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ih
	if ih != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bS:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ii
	if az == ii {
		goto bR
	}
	ij = Fn3212(m, l0, az, b+52)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ik {
		goto bT
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = il
	if il != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ij == 1 {
		goto dO
	}
	if ij != 0 {
		goto bR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < im {
		goto bU
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = in
	if in != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aD = p
	jl = dB
	jm = dC
	dY = a7
	dZ = a8
	d0 = a9
	jn = bW
	bf = bX
	bg = bb
	goto a7
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
dP:
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ic + 1
dQ:
	nq = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	bW = P
	bX = bV
	bb = nq
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bX
	nt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	nu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ny
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h7
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < io {
		goto aK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ip
	if ip != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bs = b
	goto m
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ir + 1
dR:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if aB == 0 {
		f = aA
		D = 0
		goto W
	}
	is = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < is {
		f = aA
		D = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = is + 1
	f = aA
	D = aB
	goto W
ch:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto dS
	}
	nB = m.G11
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_GivenExceptionMatches(m, iv, nC)
	a = m.M
	if nD == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	iw = Fn3040(m, dK)
	a = m.M
	if iw == 0 {
		goto a3
	}
	E = iw
	goto ba
ci:
	nH = m.Env.PyObject_GetAttr(m, E, ix)
	a = m.M
	h = nH
	goto cj
Y:
	nU = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	b0 = nU
	goto X
bc:
	if iB&67108864 == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= dP {
		goto dT
	}
	dV = 0
bV:
	b0 = dV
	goto X
f:
	iH = bd
	goto cm
ck:
	dO = f
dU:
	if dO == 0 {
		goto dV
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+128))
	if iG != h {
		dO = iG
		goto dU
	}
	bd = iC
	goto f
cl:
	dM = dL + 16
	dN = iD + -1
dW:
	iE = *(*int32)(unsafe.Add(a, uint32(dM)))
	iF = base.B2i32(iE == h)
	if iE == h {
		bd = iF
		goto f
	}
	if dN != 0 {
		dM = dM + 4
		dN = dN + -1
		goto dW
	}
	bd = iF
	goto f
dV:
	nN = m.G14
	bd = base.B2i32(h == nN)
	goto f
dT:
	dQ = h + 16
	iI = dP
dX:
	nO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if f == nO {
		goto dY
	}
	iJ = iI + -1
	if iJ != 0 {
		dQ = dQ + 4
		iI = iJ
		goto dX
	}
	dR = 0
dZ:
	aC = *(*int32)(unsafe.Add(a, uint32(h+16+dR<<2)))
	nP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+84))
	if -1 < nQ {
		goto k
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if nR&64 == 0 {
		goto k
	}
	bZ = 1
	if f == aC {
		be = bZ
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dS == 0 {
		goto d0
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if iK < 1 {
		goto k
	}
	dT = dS + 16
	iL = iK
d1:
	nS = *(*int32)(unsafe.Add(a, uint32(dT)))
	if nS == aC {
		be = bZ
		goto l
	}
	iM = iL + -1
	if iM == 0 {
		goto k
	}
	dT = dT + 4
	iL = iM
	goto d1
dY:
	dV = 1
	goto bV
l:
	dV = be
	goto bV
d2:
	be = 0
	goto l
k:
	iO = dR + 1
	if iO != dP {
		dR = iO
		goto dZ
	}
	goto d2
d0:
	dU = f
d3:
	if dU == 0 {
		goto d4
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dU)+128))
	if iN != aC {
		dU = iN
		goto d3
	}
	be = bZ
	goto l
d4:
	nT = m.G14
	if aC == nT {
		be = bZ
		goto l
	}
	goto k
cn:
	iX = m.G1
	Fn3033(m, iX+13503, 284, iX+1449)
	a = m.M
	Fn3215(m, p, b+44, b+40, b+48)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iY {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iY + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	iZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iZ {
		i0 = F
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iZ + 1
	nX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i0 = nX
d6:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bW:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < i3 {
		goto bX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = i4
	if i4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bX:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i5
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b3 == i5 {
		goto aL
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto aL
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i8 {
		goto bY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i9
	if i9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bY:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ja
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b4 == ja {
		goto aM
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jb {
		goto aM
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jc
	if jc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aM:
	jd = *(*int32)(unsafe.Add(a, uint32(p)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(jd))) = nY
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b5 == je {
		goto aN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aN:
	if b7 == 0 {
		goto aO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aO:
	if b6 == 0 {
		goto aP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jj {
		goto aP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jk
	if jk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	dD = 0
	goto a9
cc:
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jK)))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(jK))) = n1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc == 0 {
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto aQ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jM
	if jM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	if ce == 0 {
		goto aR
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		goto aR
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aR:
	if cd == 0 {
		goto aS
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jP {
		goto aS
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jQ
	if jQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cg == 0 {
		goto bZ
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if n2 == aG {
		goto bZ
	}
	n3 = m.Env.PyException_SetTraceback(m, cg, aG)
	a = m.M
bZ:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = cg
	if ch == 0 {
		goto aT
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto aT
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	if cf == 0 {
		goto aU
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aU:
	if aG == 0 {
		goto aV
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jV {
		goto aV
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jW
	if jW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aV:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	d4 = aD
	d5 = ae
	d6 = jl
	d7 = jm
	d8 = dY
	d9 = dZ
	ea = d0
	goto P
ce:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jI + 1
d7:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bh != 0 {
		goto d8
	}
	d3 = 0
b0:
	jY = G
	bi = d3
	bj = d2
	goto a4
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jJ {
		d3 = bh
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jJ + 1
	d3 = bh
	goto b0
b8:
	oe = *(*int32)(unsafe.Add(a, uint32(af)+4))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+84))
	if -1 < of {
		goto s
	}
	if -1 < kK {
		goto s
	}
	og = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if og&1073741824 == 0 {
		goto s
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if oh&64 == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if eh == 0 {
		goto d9
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if kL < 1 {
		H = aI
		I = aJ
		goto e
	}
	ei = eh + 16
	kM = kL
ea:
	oi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if oi == S {
		goto z
	}
	kN = kM + -1
	if kN == 0 {
		H = aI
		I = aJ
		goto e
	}
	ei = ei + 4
	kM = kN
	goto ea
s:
	ok = m.Env.PyErr_GivenExceptionMatches(m, af, S)
	a = m.M
	ek = ok
	goto a0
d9:
	ej = af
eb:
	if ej == 0 {
		goto ec
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if kO != S {
		ej = kO
		goto eb
	}
	goto z
ec:
	oj = m.G14
	ek = base.B2i32(S == oj)
	goto a0
ca:
	kT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kT {
		goto b1
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kU
	if kU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b1:
	kV = m.Env.PyThreadState_Get(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cz == 0 {
		goto b2
	}
	op = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if op == aL {
		goto b2
	}
	oq = m.Env.PyException_SetTraceback(m, cz, aL)
	a = m.M
b2:
	cA = *(*int32)(unsafe.Add(a, uint32(kV)+88))
	*(*int32)(unsafe.Add(a, uint32(kV)+88)) = cz
	if cA == 0 {
		goto aW
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kW {
		goto aW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kX
	if kX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aW:
	if cy == 0 {
		goto aX
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kY {
		goto aX
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kZ
	if kZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aX:
	if aL == 0 {
		goto aY
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < k0 {
		goto aY
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = k1
	if k1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	or = m.G1
	H = 301
	I = or + 1449
	goto e
}
func Fn8281(m *base.Module, l0 int32) int32 {
	a := m.M
	var fo, oA, b, fp, fq, fr, oB, dD, oC, bG, fs, ft, oD, oE, oF, fu int32
	var dE, aE, oG, oH, cw, cx, fv, fw, fx, fy, fz, be, fA, fB, fC, c int32
	var fD, fE, fF, dF, fG, fH, dG, bH, a0, aF, oI, dH, a1, oJ, fI, dI int32
	var fJ, dJ, fK, oK, a2, v, A, fL, fM, oL, dK, oM, bI, fN, fO, oN int32
	var oO, oP, fP, dL, aG, oQ, oR, cy, cz, fQ, fR, fS, fT, bJ, fU, bf int32
	var fV, q, fW, fX, cA, fY, fZ, f0, aH, f1, oS, oT, f2, f3, cB, f4 int32
	var oU, f5, cC, f6, f7, bK, oV, oW, oX, oY, dM, f8, f9, oZ, o0, o1 int32
	var bL, ga, bM, gb, dN, dO, gc, gd, B, ge, gf, dP, o2, dQ, bg, bN int32
	var gg, gh, gi, gj, o3, gk, gl, o4, o5, o6, o7, o8, gm, gn, aI, w int32
	var gp, gq, o9, pa, gr, cD, gs, pb, gt, pc, pd, pe, dR, cE, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, V, W, bh, bO, dS, bi, cF, gD, gE int32
	var cG, gF, gG, cH, gH, gI, gJ, gK, aJ, dT, gL, bj, gM, bk, gN, ac int32
	var f, gO, pf, dU, pg, bP, gP, gQ, ph, pi, pj, gR, ad, pk, gS, pl int32
	var gT, pm, pn, g, gU, gV, po, pp, pq, pr, gW, ps, gX, dV, gY, dW int32
	var dX, gZ, g0, dY, g1, pt, bQ, g2, dZ, d0, g3, pu, g4, d1, bl, pv int32
	var pw, px, cI, d2, g5, d3, g6, py, g7, d4, g8, pz, g9, bR, d5, pA int32
	var cJ, ha, hb, hc, pB, pC, cK, hd, he, hf, hg, hh, hi, aK, d6, hj int32
	var pD, hk, pE, pF, d7, a3, hl, pG, d8, pH, bS, hm, hn, pI, pJ, pK int32
	var ho, ae, pL, hp, pM, hq, pN, pO, af, hr, hs, pP, pQ, d9, ea, ht int32
	var hu, hv, hw, bT, hx, bm, hy, pR, pS, J, hz, hA, hB, hC, X, pT int32
	var pU, hD, cL, hE, pV, hF, pW, pX, pY, eb, cM, hG, hH, hI, hJ, hK int32
	var hL, cN, hM, hN, hO, cO, hP, hQ, hR, cP, hS, hT, hU, cQ, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, ag, ah, ai, h4, cR, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, id, a4, a5, pZ, p0, p1, ie, d, e, p2, p3, p4 int32
	var p5, ig, ih, ii, bU, bn, cS, ij, p6, ec, p7, bV, ik, il, p8, p9 int32
	var qa, im, ed, bW, in, io, ip, iq, ir, is, aj, i, it, iu, qb, iv int32
	var qc, qd, qe, qf, bX, ee, iw, ix, qg, iy, qh, qi, qj, qk, ql, iz int32
	var qm, iA, qn, bY, iB, qo, iC, cT, iD, iE, qp, ef, cU, iF, iG, iH int32
	var qq, eg, qr, bZ, iI, iJ, qs, qt, qu, iK, eh, aL, qv, ei, a6, qw int32
	var iL, ej, iM, ek, iN, qx, a7, C, x, iO, iP, qy, el, qz, b0, iQ int32
	var iR, qA, qB, qC, em, aM, qD, qE, cV, cW, iS, iT, iU, iV, b1, bo int32
	var iW, iX, r, iY, iZ, i0, i1, i2, aN, i3, qF, qG, i4, i5, cX, i6 int32
	var qH, i7, en, i8, i9, b2, qI, qJ, qK, qL, ja, jb, qM, qN, qO, b3 int32
	var jc, eo, jd, b4, je, D, jf, jg, ep, qP, eq, bp, jh, ji, jj, jk int32
	var qQ, jl, jm, qR, qS, qT, qU, qV, jn, jo, jp, jq, jr, js, jt, ju int32
	var E, b5, jv, jw, jx, a8, jy, jz, er, aO, qW, jA, qX, jB, qY, qZ int32
	var F, es, jC, jD, q0, b6, q1, q2, et, q3, q4, q5, ak, q6, q7, q8 int32
	var q9, ra, eu, jE, jF, rb, b7, jG, jH, jI, jJ, jK, aP, rc, jL, rd int32
	var jM, re, rf, G, jN, jO, rg, b8, rh, ri, ev, rj, rk, rl, jP, al int32
	var rm, rn, ro, rp, rq, ew, jQ, jR, rr, b9, jS, jT, jU, bq, jV, jW int32
	var jX, br, aQ, jY, jZ, rs, j0, rt, j1, ru, rv, H, j2, j3, rw, ca int32
	var rx, ry, ex, rz, rA, rB, j4, am, rC, rD, rE, rF, rG, ey, j5, j6 int32
	var rH, cb, j7, j8, j9, bs, aR, ka, kb, rI, kc, rJ, kd, rK, rL, a9 int32
	var ke, kf, rM, rN, kg, kh, ki, kj, kk, bt, aS, kl, km, rO, kn, rP int32
	var ko, rQ, rR, K, kp, kq, rS, rT, rU, rV, kr, ks, kt, ku, kv, rW int32
	var rX, an, cc, bu, rY, rZ, cY, cZ, kw, kx, ky, kz, cd, ez, kA, kB int32
	var r0, r1, bv, kC, kD, kE, kF, kG, bw, r2, kH, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, j, bx, L, N, O, kR, c0, c1, c2, c3, kS, kT int32
	var t, by, y, c4, kU, kV, c5, kW, kX, c6, kY, kZ, aT, eA, k0, bz int32
	var k1, bA, k2, h, ao, k3, r3, eB, r4, ce, k4, k5, r5, r6, r7, k6 int32
	var eC, ba, r8, k7, r9, k8, sa, sb, k, k9, la, sc, sd, se, sf, lb int32
	var sg, lc, eD, ld, eE, eF, le, lf, eG, lg, sh, cf, lh, eH, eI, li int32
	var si, lj, eJ, bB, sj, sk, sl, c7, eK, lk, eL, ll, sm, lm, eM, ln int32
	var sn, lo, cg, eN, so, c8, lp, lq, sp, sq, c9, lr, ls, lt, lu, lv int32
	var lw, ch, lx, ci, da, aU, ly, sr, eO, ss, cj, lz, lA, st, su, sv int32
	var eP, eQ, ck, lB, lC, lD, lE, lF, lG, lH, sw, eR, sx, cl, lI, lJ int32
	var sy, sz, sA, lK, ap, sB, sC, eS, eT, lL, lM, lN, lO, cm, lP, bC int32
	var lQ, sD, lR, lS, lT, lU, bD, aV, s, lV, sE, sF, lW, lX, db, lY int32
	var sG, lZ, eU, l1, l2, cn, sH, sI, sJ, sK, eV, l3, l4, sL, sM, sN int32
	var dc, l5, eW, l6, l7, l8, eX, eY, eZ, l9, ma, I, mb, mc, e0, sO int32
	var e1, aW, co, md, me, mf, e2, sP, sQ, sR, mg, mh, aX, aY, mi, mj int32
	var mk, ml, sS, mm, sT, mn, sU, sV, e3, mo, sW, e4, sX, cp, mp, mq int32
	var sY, sZ, s0, mr, aq, s1, ms, s2, mt, s3, s4, ar, mu, mv, s5, s6 int32
	var e5, e6, mw, mx, my, mz, cq, bE, mA, mB, s7, s8, Y, mC, mD, mE int32
	var mF, mG, Z, s9, ta, mH, dd, mI, tb, mJ, tc, td, te, mK, de, mL int32
	var mM, mN, mO, mP, mQ, mR, df, mS, mT, mU, dg, mV, mW, mX, dh, mY int32
	var mZ, m0, di, m1, m2, m3, m4, m5, m6, m7, tf, tg, th, ti, dj, m8 int32
	var m9, tj, tk, tl, e7, e8, na, nb, nc, P, Q, e9, fa, fb, as, at int32
	var au, av, aw, ax, nd, dk, ne, nf, ng, nh, cr, ni, nj, nk, nl, cs int32
	var ct, ay, u, tm, tn, nm, dl, nn, to, no, tp, tq, tr, np, dm, nq int32
	var nr, az, ts, tt, ns, dn, nt, tu, nu, tv, tw, tx, fc, do, nv, nw int32
	var nx, ny, ty, nz, tz, nA, tA, tB, z, bb, nB, nC, tC, fd, tD, cu int32
	var nD, nE, tE, tF, tG, nF, aA, tH, nG, tI, nH, tJ, tK, aa, nI, nJ int32
	var nK, tL, tM, dp, dq, nL, nM, nN, nO, nP, bF, nQ, cv, tN, tO, ab int32
	var nR, nS, nT, nU, dr, tP, tQ, nV, ds, nW, tR, nX, tS, tT, tU, fe int32
	var dt, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, tV, tW, tX, tY, tZ int32
	var n8, t0, t1, ff, n9, oa, ob, fg, fh, l, n, o, p, fi, fj, fk int32
	var fl, fm, oc, aB, R, S, aC, T, U, aZ, aD, du, od, oe, dv, of int32
	var og, dw, oh, oi, oj, ok, dx, ol, om, on, oo, op, oq, or, os, ot int32
	var fn, dy, dz, dA, dB, ou, ov, bc, dC, bd, ow, ox, oy, oz int32
	_, _, _, _, _, _, _, _, _, _, _, _ = oY, o1, o6, pC, qL, qO, qT, sq, sK, sN, tl, tZ
	fo = 0
	oA = m.G0
	b = oA - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp + 1
cW:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fq
	fr = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[14])))
	dD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[15])))
	oC = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dD, oC)
	a = m.M
	if bG == fq {
		goto cX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fs {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fs + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bG
	aE = bG
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oH = m.G43
	if oG == oH {
		goto c0
	}
	fz = aE
	be = 0
	fA = b + 168
	fB = -2147483648
c1:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	c = Fn7958(m, fz, fA, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	if be == fC {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fF
	dF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c != 0 {
		goto c2
	}
	dG = fF
aW:
	bH = 0
	aB = l0
	R = bH
	S = dG
	aC = bH
	T = bH
	U = bH
	aZ = 1459
	aD = bH
h:
	du = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if du == 0 {
		goto I
	}
	od = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < od {
		goto I
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = oe
	if oe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
I:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dv == 0 {
		goto J
	}
	of = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < of {
		goto J
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = og
	if og != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dw == 0 {
		goto K
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < oh {
		goto K
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = oi
	if oi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
K:
	if T == 0 {
		goto L
	}
	oj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oj {
		goto L
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ok
	if ok != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dx == 0 {
		goto M
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ol {
		goto M
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = om
	if om != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
M:
	if R == 0 {
		goto N
	}
	on = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < on {
		goto N
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oo
	if oo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	op = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < op {
		goto O
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oq
	if oq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	or = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < or {
		goto P
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = os
	if os != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	ot = m.G1
	Fn7966(m, ot+61551, aZ, ot+1698)
	a = m.M
	fn = 0
	if aC == fn {
		bc = aB
		dC = fn
		bd = aD
		goto Q
	}
	dy = aB
	dz = fn
	dA = aC
	dB = aD
c3:
	ou = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ou {
		bc = dy
		dC = dz
		bd = dB
		goto Q
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = ov
	if ov != 0 {
		bc = dy
		dC = dz
		bd = dB
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	bc = dy
	dC = dz
	bd = dB
Q:
	if bd == 0 {
		goto R
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ow {
		goto R
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ox
	if ox != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
R:
	if bc == 0 {
		goto S
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oy {
		goto S
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oz
	if oz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	m.G0 = b + 192
	return dC
c2:
	a0 = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	dH = oI
c4:
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if a1 == 0 {
		goto c5
	}
	oJ = m.G5
	if a1 != oJ {
		goto c6
	}
c5:
	fI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fI != 0 {
		dH = fI
		goto c4
	}
	dI = 0
	a2 = dI
	v = dI
	A = dI
c7:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fL
	fM = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[14])))
	dK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16])))
	oM = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, oL, dK, oM)
	a = m.M
	if bI == fL {
		goto c8
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fN {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fN + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	aG = bI
da:
	oQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	oR = m.G43
	if oQ == oR {
		goto db
	}
	bJ = aG
	fU = -2147483647
	bf = 0
	fV = a0
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	q = Fn7958(m, bJ, fV, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	if bf == 0 {
		goto T
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fW {
		goto T
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fX
	if fX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	fY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fY {
		goto aX
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fZ
	if fZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aX:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f0
	aH = 1461
	if q == f0 {
		V = cA
		W = aH
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oS = m.G21
	if f1 == oS {
		goto dd
	}
	oT = m.G20
	if f1 != oT {
		goto de
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f2 != 2 {
		bK = f2
		goto aY
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		f5 = f3
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
	oU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	f5 = oU
df:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < f6 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = f6 + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	dN = cC
	dO = cB
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto a0
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aI = dN
	w = dO
U:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gp {
		goto a1
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gq
	if gq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pa = m.G20
	if o9 != pa {
		goto dh
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gr <= cD {
		goto a2
	}
	if cD <= gr>>1 {
		goto a2
	}
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gs + 1
di:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cD + 1
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pb+cD<<2))) = w
t:
	if v == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if a2 == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if A == 0 {
		a4 = aI
		a5 = w
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gA {
		a4 = aI
		a5 = w
		goto i
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gB
	if gB != 0 {
		a4 = aI
		a5 = w
		goto i
	}
	ic = aI
	id = w
dj:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	a4 = ic
	a5 = id
i:
	pZ = m.G5
	p0 = m.G30
	p1 = m.G31
	ie = base.B2i32(c == p1)
	d = a4
	e = a5
j:
	p2 = m.G31
	if d == p2 {
		goto a3
	}
	p3 = m.G30
	if d == p3 {
		goto a3
	}
	p4 = m.G5
	if d != p4 {
		goto dk
	}
a3:
	p5 = m.G31
	ii = base.B2i32(d == p5)
dl:
	if ii == 0 {
		goto a4
	}
	bU = 0
	bn = Fn8133(m, d, bU, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bn
	cS = 1466
	if bn == bU {
		l = d
		n = bU
		o = cS
		p = e
		goto a
	}
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[14])))
	ec = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[17])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, p6, ec, p7)
	a = m.M
	if bV == 0 {
		goto dm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ik {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ik + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bV
	bW = bV
do:
	in = 0
	io = m.Env.PySequence_Contains(m, bW, bn)
	a = m.M
	if io < in {
		l = d
		n = in
		o = cS
		p = e
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto a5
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ir {
		goto a6
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = is
	if is != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if io != 0 {
		goto a4
	}
	aj = 0
	i = Fn8133(m, d, aj, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	it = 1467
	if i == aj {
		l = d
		n = aj
		o = it
		p = e
		goto a
	}
	iu = 1
	qb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[18])))
	if i == iv {
		cU = iu
		goto X
	}
	qc = m.G5
	if i == qc {
		goto a7
	}
	qd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qe = m.G17
	if qd != qe {
		goto dp
	}
	qf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if qf != 1 {
		goto a7
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ee = bX & 32
	iw = int32(uint32(bX)>>2) & 7
	if iw == 1 {
		goto dq
	}
	if iw != 2 {
		goto dr
	}
	if ee == 0 {
		goto ds
	}
	if bX&64 != 0 {
		goto dt
	}
	ix = 28
du:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(i+ix))))
	bY = qg
u:
	if bY == 46 {
		cU = iu
		goto X
	}
a7:
	cU = 0
X:
	iF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iF {
		goto a8
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iG
	if iG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	if cU == 0 {
		goto dv
	}
	iH = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[14])))
	eg = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[19])))
	qr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qq, eg, qr)
	a = m.M
	if bZ == 0 {
		goto dw
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iI {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	az = bZ
dy:
	ts = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tt = m.G20
	if ts != tt {
		goto dz
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ns <= dn {
		goto a9
	}
	if dn <= ns>>1 {
		goto a9
	}
	nt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nt {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = nt + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dn + 1
	tu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tu+dn<<2))) = az
v:
	nx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nx {
		goto ba
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ny
	if ny != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ba:
	ty = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[20])))
	tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if nA == 0 {
		goto dB
	}
	tA = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, c, nz)
	a = m.M
	z = tA
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	bb = 1469
	if z == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nB
	nC = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[14])))
	fd = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[21])))
	tD = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tC, fd, tD)
	a = m.M
	if cu == nB {
		goto dD
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nD {
		aA = cu
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nD + 1
	aA = cu
bb:
	tH = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[22])))
	tI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if nH == 0 {
		goto dE
	}
	tJ = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, aA, nG)
	a = m.M
	aa = tJ
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if aa != 0 {
		goto dG
	}
	nI = 0
	aB = d
	R = nI
	S = aj
	aC = c
	T = aA
	U = nI
	aZ = bb
	aD = e
	goto h
cX:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bc
	}
	oD = m.G11
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, ft, oE)
	a = m.M
	if oF != 0 {
		goto dH
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fu
	dG = fu
	goto aW
bc:
	dE = Fn7969(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dE
	if dE != 0 {
		aE = dE
		goto cZ
	}
	dG = 0
	goto aW
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c0:
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fv {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fv + 1
dI:
	fw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fw {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fw + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	fx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fx {
		goto bd
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fy
	if fy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	fz = cx
	be = cw
	fA = b + 164
	fB = 1
	goto c1
c6:
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ + 1
dK:
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < fK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fK + 1
dL:
	oK = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	a2 = a1
	v = dJ
	A = oK
	goto c7
be:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cF == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cG == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cH == 0 {
		goto aa
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gH {
		goto aa
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gI
	if gI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	if bO == 0 {
		goto ab
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gJ {
		goto ab
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gK
	if gK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aJ
	if aJ != 0 {
		goto dM
	}
	gL = 0
	ac = gL
	f = gL
ac:
	gO = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[14])))
	dU = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[21])))
	pg = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, pf, dU, pg)
	a = m.M
	if bP == 0 {
		goto dN
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gP {
		ad = bP
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gP + 1
	ad = bP
bf:
	pk = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[23])))
	pl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if gT == 0 {
		goto dO
	}
	pm = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, ad, gS)
	a = m.M
	g = pm
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	if g != 0 {
		goto dQ
	}
	ag = ad
	ah = 0
	ai = 1463
f:
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = a2
	if cR == 0 {
		goto ad
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < h5 {
		goto ad
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = h6
	if h6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ad:
	if v == 0 {
		goto ae
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h7 {
		goto ae
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h8
	if h8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	h9 = 0
	if A == h9 {
		goto af
	}
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ia {
		goto af
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ib
	if ib != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	aB = bh
	R = 0
	S = h9
	aC = c
	T = ag
	U = ah
	aZ = ai
	aD = bi
	goto h
d:
	bh = l0
	bO = V
	dS = W
	bi = 0
	goto be
c8:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto bg
	}
	oN = m.G11
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, fO, oO)
	a = m.M
	if oP != 0 {
		goto dR
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fP
	V = fP
	W = 1461
	goto d
bg:
	dL = Fn7969(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dL
	if dL != 0 {
		aG = dL
		goto da
	}
	V = 0
	W = 1461
	goto d
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
db:
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fQ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fQ + 1
dS:
	fR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fR {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fR + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	fS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fS {
		goto bh
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fT
	if fT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bh:
	bJ = cz
	fU = 2
	bf = cy
	fV = b + 164
	goto dc
de:
	B = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if B == 0 {
		V = cA
		W = aH
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ge {
		goto bi
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gf
	if gf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	o2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o2)+112))
	bg = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bg
	if bg == dP {
		gg = dP
		goto dU
	}
	bN = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	if bN != 0 {
		goto dV
	}
	gg = 1
dU:
	gh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gh {
		goto bj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gi
	if gi != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	gj = 0
	o3 = Fn8220(m)
	a = m.M
	if o3 != 0 {
		V = gj
		W = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gg
	gk = m.G1
	if bg != 0 {
		goto dW
	}
	gl = 24710
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk + gl
	o4 = m.G25
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, gk+49421, b+144)
	a = m.M
	V = gj
	W = aH
	goto d
dY:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	ga = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ga {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ga + 1
dZ:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bM
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		dN = bM
		dO = bL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	dN = bM
	dO = bL
	goto aZ
aY:
	if bK < 3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	oV = m.G1
	oW = m.G25
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, oV+98363, b+112)
	a = m.M
	V = cA
	W = aH
	goto d
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f7 == 2 {
		goto dY
	}
	bK = f7
	goto aY
d0:
	dM = 0
	if bK < dM {
		V = dM
		W = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	f8 = m.G1
	if bK == 1 {
		goto d1
	}
	f9 = 24710
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f8 + f9
	oZ = m.G25
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, f8+49421, b+128)
	a = m.M
	V = dM
	W = aH
	goto d
d1:
	f9 = 98896
	goto d2
dV:
	o7 = m.T0[dQ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	o8 = Fn8223(m, o7, 2)
	a = m.M
	if 0 <= o8 {
		goto d3
	}
	V = B
	W = aH
	goto d
dW:
	gl = 98896
	goto dX
d3:
	gm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gm {
		aI = bN
		w = bg
		goto U
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gn
	if gn != 0 {
		aI = bN
		w = bg
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aI = bN
	w = bg
	goto U
bk:
	bh = aI
	bO = gC
	dS = 1462
	bi = w
	goto be
dh:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	dR = 0
	cE = m.Env.PyObject_VectorcallMethod(m, pe, b+164, int32(-2147483646), dR)
	a = m.M
	if cE == dR {
		gC = dR
		goto bk
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto t
a2:
	gt = 0
	pc = m.Env.PyList_Append(m, c, w)
	a = m.M
	if gt <= pc {
		goto t
	}
	gC = gt
	goto bk
dM:
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	gM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gM {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gM + 1
d4:
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	if bk == 0 {
		ac = 0
		f = bj
		goto ac
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		ac = bk
		f = bj
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN + 1
	ac = bk
	f = bj
	goto ac
bl:
	ag = 0
	ah = h2
	ai = h3
	goto f
bm:
	h2 = 0
	h3 = 1463
	goto bl
dN:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto d5
	}
	ph = m.G11
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gQ, pi)
	a = m.M
	if pj == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	gR = Fn7969(m, dU)
	a = m.M
	if gR == 0 {
		goto bm
	}
	ad = gR
	goto bf
dO:
	pn = m.Env.PyObject_GetAttr(m, ad, gS)
	a = m.M
	g = pn
	goto dP
dQ:
	gU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gU {
		goto bn
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gV
	if gV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bn:
	if f == g {
		cJ = 1
		goto ag
	}
	po = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+84))
	if -1 < pp {
		goto ah
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if pq&64 == 0 {
		goto ah
	}
	pr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(pr)+84))
	if -1 < gW {
		goto bo
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if ps&64 == 0 {
		goto bo
	}
	gX = 1
	if f == g {
		bQ = gX
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dV == 0 {
		goto d6
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if 1 <= gY {
		goto d7
	}
	g2 = 0
d8:
	cJ = g2
ag:
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ha {
		goto bp
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	if hb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bp:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hc
	if aJ == hc {
		goto bq
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if pB == ac {
		goto bq
	}
	pC = m.Env.PyException_SetTraceback(m, aJ, ac)
	a = m.M
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = aJ
	if cK == 0 {
		goto ai
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hd {
		goto ai
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = he
	if he != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ai:
	if f == 0 {
		goto aj
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto aj
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hg
	if hg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if ac == 0 {
		goto ak
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hh {
		goto ak
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hi
	if hi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	if cJ != 0 {
		goto d9
	}
	ag = aK
	ah = 0
	ai = dS
	goto f
ah:
	pA = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	cJ = pA
	goto ag
bo:
	if gW&67108864 == 0 {
		goto ah
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dZ {
		goto ea
	}
	d5 = 0
br:
	cJ = d5
	goto ag
k:
	g2 = bQ
	goto d8
d6:
	dY = f
eb:
	if dY == 0 {
		goto ec
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if g1 != g {
		dY = g1
		goto eb
	}
	bQ = gX
	goto k
d7:
	dW = dV + 16
	dX = gY + -1
ed:
	gZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	g0 = base.B2i32(gZ == g)
	if gZ == g {
		bQ = g0
		goto k
	}
	if dX != 0 {
		dW = dW + 4
		dX = dX + -1
		goto ed
	}
	bQ = g0
	goto k
ec:
	pt = m.G14
	bQ = base.B2i32(g == pt)
	goto k
ea:
	d0 = g + 16
	g3 = dZ
ee:
	pu = *(*int32)(unsafe.Add(a, uint32(d0)))
	if f == pu {
		goto ef
	}
	g4 = g3 + -1
	if g4 != 0 {
		d0 = d0 + 4
		g3 = g4
		goto ee
	}
	d1 = 0
eg:
	bl = *(*int32)(unsafe.Add(a, uint32(g+16+d1<<2)))
	pv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto l
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if px&64 == 0 {
		goto l
	}
	cI = 1
	if f == bl {
		bR = cI
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d2 == 0 {
		goto eh
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if g5 < 1 {
		goto l
	}
	d3 = d2 + 16
	g6 = g5
ei:
	py = *(*int32)(unsafe.Add(a, uint32(d3)))
	if py == bl {
		bR = cI
		goto m
	}
	g7 = g6 + -1
	if g7 == 0 {
		goto l
	}
	d3 = d3 + 4
	g6 = g7
	goto ei
ef:
	d5 = 1
	goto br
m:
	d5 = bR
	goto br
ej:
	bR = 0
	goto m
l:
	g9 = d1 + 1
	if g9 != dZ {
		d1 = g9
		goto eg
	}
	goto ej
eh:
	d4 = f
ek:
	if d4 == 0 {
		goto el
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d4)+128))
	if g8 != bl {
		d4 = g8
		goto ek
	}
	bR = cI
	goto m
el:
	pz = m.G14
	if bl == pz {
		bR = cI
		goto m
	}
	goto l
d9:
	d6 = m.G1
	Fn7966(m, d6+61551, dS, d6+1698)
	a = m.M
	Fn8126(m, aF, b+184, b+180, b+188)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[20])))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if hk == 0 {
		goto em
	}
	pE = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, c, hj)
	a = m.M
	d7 = pE
en:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	a3 = 1464
	if d7 != 0 {
		goto eo
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
em:
	pF = m.Env.PyObject_GetAttr(m, c, hj)
	a = m.M
	d7 = pF
	goto en
eo:
	hl = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[14])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[21])))
	pH = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, pG, d8, pH)
	a = m.M
	if bS == 0 {
		goto ep
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hm {
		ae = bS
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hm + 1
	ae = bS
bs:
	pL = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[25])))
	pM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hq == 0 {
		goto eq
	}
	pN = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, ae, hp)
	a = m.M
	af = pN
er:
	if af == 0 {
		ag = aK
		ah = ae
		ai = a3
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hr {
		goto bt
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hs
	if hs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	pP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	pQ = m.G43
	if pP == pQ {
		goto es
	}
	bT = af
	hx = -2147483647
	bm = 0
	hy = a0
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pS
	J = Fn7958(m, bT, hy, hx)
	a = m.M
	if bm == 0 {
		goto al
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hz {
		goto al
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hA
	if hA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	hB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hB {
		goto bu
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hC
	if hC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bu:
	if J != 0 {
		goto eu
	}
	h2 = 0
	h3 = a3
	goto bl
ep:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bv
	}
	pI = m.G11
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, hn, pJ)
	a = m.M
	if pK != 0 {
		goto ev
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
bv:
	ho = Fn7969(m, d8)
	a = m.M
	if ho != 0 {
		ae = ho
		goto bs
	}
	ag = aK
	ah = 0
	ai = a3
	goto f
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
eq:
	pO = m.Env.PyObject_GetAttr(m, ae, hp)
	a = m.M
	af = pO
	goto er
es:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ht {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ht + 1
ew:
	hu = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hu + 1
ex:
	hv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hv {
		goto bw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hw
	if hw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	bT = d9
	hx = 2
	bm = ea
	hy = b + 164
	goto et
eu:
	X = *(*int32)(unsafe.Add(a, uint32(b)+176))
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pU = m.G20
	if pT != pU {
		goto ey
	}
	hD = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hD <= cL {
		goto bx
	}
	if cL <= hD>>1 {
		goto bx
	}
	hE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hE + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cL + 1
	pV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(pV+cL<<2))) = J
w:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto by
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hK {
		goto bz
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hL
	if hL != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cN == 0 {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
am:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hO
	cO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cO == hO {
		goto an
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hP {
		goto an
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hQ
	if hQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
an:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hR
	cP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cP == hR {
		goto ao
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hS {
		goto ao
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hT
	if hT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ao:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = a2
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hV
	if cQ == hV {
		goto ap
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hW {
		goto ap
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hX
	if hX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ap:
	if v == 0 {
		goto aq
	}
	hY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hY {
		goto aq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hZ
	if hZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	if A == 0 {
		a4 = bh
		a5 = bi
		goto i
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		a4 = bh
		a5 = bi
		goto i
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h1
	if h1 == 0 {
		ic = bh
		id = bi
		goto dj
	}
	a4 = bh
	a5 = bi
	goto i
ey:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	eb = 0
	cM = m.Env.PyObject_VectorcallMethod(m, pY, b+164, int32(-2147483646), eb)
	a = m.M
	if cM == eb {
		ag = J
		ah = eb
		ai = a3
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto w
bx:
	hF = 0
	pW = m.Env.PyList_Append(m, X, J)
	a = m.M
	if pW < hF {
		ag = J
		ah = hF
		ai = a3
		goto f
	}
	goto w
ar:
	oc = 0
	aB = fi
	R = oc
	S = fj
	aC = c
	T = oc
	U = fk
	aZ = fl
	aD = fm
	goto h
a:
	fi = l
	fj = n
	fk = 0
	fl = o
	fm = p
	goto ar
as:
	fi = d
	fj = 0
	fk = fg
	fl = fh
	fm = e
	goto ar
eA:
	fi = d
	fj = 0
	fk = ob
	fl = 1468
	fm = e
	goto ar
dk:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ig <= ih {
		ii = ih
		goto dl
	}
	l = d
	n = ig
	o = 1466
	p = e
	goto a
a4:
	cT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT != 0 {
		goto eB
	}
	l = d
	n = 0
	o = 1493
	p = e
	goto a
dm:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bA
	}
	p8 = m.G11
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, il, p9)
	a = m.M
	if qa != 0 {
		goto eC
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = im
	l = d
	n = im
	o = cS
	p = e
	goto a
bA:
	ed = Fn7969(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	if ed == 0 {
		l = d
		n = bU
		o = cS
		p = e
		goto a
	}
	bW = ed
	goto do
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
dp:
	iB = 0
	qo = m.Env.PyObject_RichCompare(m, i, iv, int32(2))
	a = m.M
	iC = Fn8148(m, qo)
	a = m.M
	if iB <= iC {
		cU = iC
		goto X
	}
	fg = iB
	fh = it
	goto as
dr:
	if ee == 0 {
		goto eD
	}
	if bX&64 != 0 {
		goto eE
	}
	iz = 28
eF:
	iA = i + iz
eG:
	qn = *(*int32)(unsafe.Add(a, uint32(iA)))
	bY = qn
	goto u
ds:
	qk = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bY = ql
	goto u
dq:
	if ee == 0 {
		goto eH
	}
	if bX&64 != 0 {
		goto eI
	}
	iy = 28
eJ:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i+iy))))
	bY = qh
	goto u
dt:
	ix = 20
	goto du
eH:
	qi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bY = qj
	goto u
eI:
	iy = 20
	goto eJ
eD:
	qm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iA = qm
	goto eG
eE:
	iz = 20
	goto eF
eB:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iD {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iD + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = c
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		ef = cT
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iE + 1
	qp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ef = qp
eL:
	*(*int32)(unsafe.Add(a, uint32(ef)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dy = d
	dz = ef
	dA = c
	dB = e
	goto c3
dv:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	ei = qv
eM:
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if a6 == 0 {
		goto eN
	}
	qw = m.G5
	if a6 != qw {
		goto eO
	}
eN:
	iL = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if iL != 0 {
		ei = iL
		goto eM
	}
	ej = 0
	a7 = ej
	C = ej
	x = ej
eP:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iO
	iP = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[14])))
	el = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[16])))
	qz = *(*int32)(unsafe.Add(a, uint32(el)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, qy, el, qz)
	a = m.M
	if b0 == iO {
		goto eQ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iQ {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iQ + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aM = b0
eS:
	qD = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qE = m.G43
	if qD == qE {
		goto eT
	}
	b1 = aM
	bo = 0
	iW = -2147483647
	iX = a0
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	r = Fn7958(m, b1, iX, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	if bo == 0 {
		goto at
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iZ
	if iZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i0 {
		goto bB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i1
	if i1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i2
	aN = 1474
	if r == i2 {
		L = d
		N = aN
		O = e
		goto e
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qF = m.G21
	if i3 == qF {
		goto eV
	}
	qG = m.G20
	if i3 != qG {
		goto eW
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i4 != 2 {
		b2 = i4
		goto bC
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i6 {
		i7 = i5
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = i6 + 1
	qH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i7 = qH
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	en = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < i8 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = i8 + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	b4 = cX
bD:
	je = *(*int32)(unsafe.Add(a, uint32(r)))
	if je <= 1073741823 {
		goto eZ
	}
	E = b4
	b5 = b + 188
x:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = jv
	if e == jv {
		goto au
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jw {
		goto au
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jx
	if jx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jy {
		goto bE
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	if jz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = er
	aO = Fn8133(m, E, er, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	if aO != 0 {
		goto e0
	}
	bx = 1475
n:
	t = a8
	by = bx
	y = E
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c4 == 0 {
		goto av
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kU {
		goto av
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kV
	if kV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c5 == 0 {
		goto aw
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kW {
		goto aw
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kX
	if kX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c6 == 0 {
		goto ax
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kY {
		goto ax
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kZ
	if kZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	if aT != 0 {
		goto e1
	}
	k0 = 0
	h = k0
	ao = k0
ay:
	k3 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[14])))
	eB = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[21])))
	r4 = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, r3, eB, r4)
	a = m.M
	if ce == 0 {
		goto e2
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < k4 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = k4 + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	ba = ce
e4:
	r8 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[23])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if k8 == 0 {
		goto e5
	}
	sa = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, ba, k7)
	a = m.M
	k = sa
e6:
	if k == 0 {
		goto bF
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k9 {
		goto bG
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = la
	if la != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if h == k {
		c8 = 1
		goto az
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+84))
	if -1 < sd {
		goto aA
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if se&64 == 0 {
		goto aA
	}
	sf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(sf)+84))
	if -1 < lb {
		goto bH
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if sg&64 == 0 {
		goto bH
	}
	lc = 1
	if h == k {
		cf = lc
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if eD == 0 {
		goto e7
	}
	ld = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if 1 <= ld {
		goto e8
	}
	lh = 0
e9:
	c8 = lh
az:
	lp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lp {
		goto bI
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lq
	if lq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bI:
	if aT == 0 {
		goto bJ
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if sp == ao {
		goto bJ
	}
	sq = m.Env.PyException_SetTraceback(m, aT, ao)
	a = m.M
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = aT
	if c9 == 0 {
		goto aB
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lr {
		goto aB
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ls
	if ls != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aB:
	if h == 0 {
		goto aC
	}
	lt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lt {
		goto aC
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lu
	if lu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	if ao == 0 {
		goto aD
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lv {
		goto aD
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lw
	if lw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if c8 == ch {
		P = ch
		Q = by
		goto c
	}
	lx = m.G1
	Fn7966(m, lx+61551, by, lx+1698)
	a = m.M
	Fn8126(m, aL, b+184, b+176, b+188)
	a = m.M
	ci = 0
	da = 1486
	aU = Fn8133(m, t, ci, ci)
	a = m.M
	if aU == ci {
		P = ci
		Q = da
		goto c
	}
	ly = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[14])))
	eO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[27])))
	ss = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, sr, eO, ss)
	a = m.M
	if cj == 0 {
		goto fa
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lz {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = lz + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	ck = cj
fc:
	lB = 0
	lC = m.Env.PySequence_Contains(m, ck, aU)
	a = m.M
	if lB <= lC {
		goto fd
	}
	as = t
	at = 0
	au = lB
	av = aU
	aw = da
	ax = y
p:
	nd = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = a7
	if dk == 0 {
		goto aE
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ne {
		goto aE
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nf
	if nf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aE:
	if x == 0 {
		goto aF
	}
	ng = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ng {
		goto aF
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nh
	if nh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	cr = 0
	if C == cr {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	ni = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ni {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nj
	if nj != 0 {
		aB = as
		R = at
		S = au
		aC = c
		T = av
		U = cr
		aZ = aw
		aD = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aB = as
	R = at
	S = au
	aC = c
	T = av
	U = cr
	aZ = aw
	aD = ax
	goto h
dw:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto bK
	}
	qs = m.G11
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iJ, qt)
	a = m.M
	if qu != 0 {
		goto fe
	}
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iK
	l = d
	n = iK
	o = 1468
	p = e
	goto a
bK:
	eh = Fn7969(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	if eh != 0 {
		az = eh
		goto dy
	}
	l = d
	n = aj
	o = 1468
	p = e
	goto a
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bK
eO:
	iM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iM {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iM + 1
ff:
	ek = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < iN {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = iN + 1
fg:
	qx = m.Env.PyException_GetTraceback(m, a6)
	a = m.M
	a7 = a6
	C = qx
	x = ek
	goto eP
aG:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tn = m.G20
	if tm != tn {
		goto fh
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nm <= dl {
		goto bL
	}
	if dl <= nm>>1 {
		goto bL
	}
	nn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nn {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nn + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dl + 1
	to = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(to+dl<<2))) = u
	d = ay
	e = u
	goto j
q:
	ay = ct
	u = cs
	goto aG
bM:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	cs = nk
	ct = nl
	goto q
bN:
	kS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kS {
		t = c0
		by = c2
		y = c3
		goto y
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kT
	if kT != 0 {
		t = c0
		by = c2
		y = c3
		goto y
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	t = c0
	by = c2
	y = c3
	goto y
e:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if kR == 0 {
		t = L
		by = N
		y = O
		goto y
	}
	c0 = L
	c1 = kR
	c2 = N
	c3 = O
	goto bN
eQ:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto bO
	}
	qA = m.G11
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.Env.PyErr_GivenExceptionMatches(m, iR, qB)
	a = m.M
	if qC != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
fk:
	L = d
	N = 1474
	O = e
	goto e
bO:
	em = Fn7969(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	if em != 0 {
		aM = em
		goto eS
	}
	goto fk
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
eT:
	cV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iS {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = iS + 1
fl:
	iT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iT {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iT + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	iU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iU {
		goto bP
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iV
	if iV != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bP:
	b1 = cW
	bo = cV
	iW = 2
	iX = b + 164
	goto eU
bQ:
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	E = js
	b5 = jt
	goto x
eZ:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	jr = b + 188
	if jq != 0 {
		E = b4
		b5 = jr
		goto x
	}
	js = b4
	jt = jr
	ju = r
	goto bQ
eW:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	if D == 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jf {
		goto bR
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jg
	if jg != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bR:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ep
	qP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(qP)+112))
	bp = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	if bp == ep {
		ji = ep
		goto fn
	}
	jh = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jh
	if jh != 0 {
		goto fo
	}
	ji = 1
fn:
	jj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jj {
		goto bS
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jk
	if jk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qQ = Fn8220(m)
	a = m.M
	if qQ != 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ji
	jl = m.G1
	if bp != 0 {
		goto fp
	}
	jm = 24710
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jl + jm
	qR = m.G25
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_Format(m, qS, jl+49421, b+80)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fr:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	jc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jc {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = jc + 1
fs:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eo
	jd = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jd {
		b4 = b3
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jd + 1
	b4 = b3
	goto bD
bC:
	if b2 < 3 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qI = m.G1
	qJ = m.G25
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, qI+98363, b+48)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
eV:
	i9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i9 == 2 {
		goto fr
	}
	b2 = i9
	goto bC
ft:
	if b2 < 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	ja = m.G1
	if b2 == 1 {
		goto fu
	}
	jb = 24710
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja + jb
	qM = m.G25
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = m.Env.PyErr_Format(m, qN, ja+49421, b+64)
	a = m.M
	L = d
	N = aN
	O = e
	goto e
fu:
	jb = 98896
	goto fv
fo:
	qU = m.T0[eq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	qV = Fn8223(m, qU, 2)
	a = m.M
	if qV < 0 {
		L = d
		N = aN
		O = e
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if jn <= 1073741823 {
		goto fw
	}
	E = bp
	b5 = b + 184
	goto x
fp:
	jm = 98896
	goto fq
fw:
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	jp = b + 184
	if jo == 0 {
		js = bp
		jt = jp
		ju = D
		goto bQ
	}
	E = bp
	b5 = jp
	goto x
e0:
	qW = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[28])))
	qX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if jB == 0 {
		goto fx
	}
	qY = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, aO, jA)
	a = m.M
	F = qY
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	es = 1475
	if F == 0 {
		j = es
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jC {
		goto bT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jD
	if jD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	q0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[29])))
	q1 = m.G5
	if b6 != q1 {
		goto fz
	}
	q2 = m.G5
	if F != q2 {
		goto z
	}
	b7 = 1
A:
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto bU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bU:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jI
	if b7 == jI {
		goto g
	}
	if ie|(base.B2i32(c == p0)|base.B2i32(c == pZ)) != 0 {
		jK = ie
		goto bV
	}
	jJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= jJ {
		jK = jJ
		goto bV
	}
	j = 1476
b:
	L = a8
	N = j
	O = E
	goto e
fx:
	qZ = m.Env.PyObject_GetAttr(m, aO, jA)
	a = m.M
	F = qZ
	goto fy
fA:
	rb = m.Env.PyUnicode_Equal(m, F, b6)
	a = m.M
	b7 = base.B2i32(rb != 0)
	goto A
z:
	ak = m.Env.PyObject_RichCompare(m, F, b6, int32(2))
	a = m.M
	if ak == 0 {
		j = es
		goto b
	}
	q6 = m.G31
	if ak == q6 {
		goto bW
	}
	q7 = m.G30
	if ak == q7 {
		goto bW
	}
	q8 = m.G5
	if ak != q8 {
		goto fB
	}
bW:
	q9 = m.G31
	eu = base.B2i32(ak == q9)
fC:
	jE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jE {
		goto bX
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jF
	if jF != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	if eu < 0 {
		j = es
		goto b
	}
	b7 = eu
	goto A
fz:
	et = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q3 = m.G35
	if et == q3 {
		goto z
	}
	q4 = m.G36
	if et != q4 {
		goto fD
	}
	if F != b6 {
		goto z
	}
	b7 = 1
	goto A
fD:
	q5 = m.G17
	if et != q5 {
		goto z
	}
	if F != b6 {
		goto fA
	}
	b7 = 1
	goto A
fB:
	ra = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	eu = ra
	goto fC
bY:
	bx = 1479
	goto n
bZ:
	bx = 1480
	goto n
b0:
	j = 1480
	goto b
b1:
	bx = 1481
	goto n
b2:
	j = 1481
	goto b
g:
	if x == 0 {
		goto aH
	}
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kL {
		goto aH
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	if a7 == 0 {
		goto aI
	}
	kN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kN {
		goto aI
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kO
	if kO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aI:
	if C == 0 {
		cs = E
		ct = a8
		goto q
	}
	kP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kP {
		cs = E
		ct = a8
		goto q
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kQ
	if kQ != 0 {
		ay = a8
		u = E
		goto aG
	}
	nk = E
	nl = a8
	goto bM
bV:
	if jK == 0 {
		goto g
	}
	aP = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aP == 0 {
		j = 1477
		goto b
	}
	rc = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[28])))
	rd = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if jM == 0 {
		goto fE
	}
	re = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aP, jL)
	a = m.M
	G = re
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G != 0 {
		goto fG
	}
	bx = 1477
	goto n
fE:
	rf = m.Env.PyObject_GetAttr(m, aP, jL)
	a = m.M
	G = rf
	goto fF
fG:
	jN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jN {
		goto b3
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jO
	if jO != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rg = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[30])))
	rh = m.G5
	if b8 != rh {
		goto fH
	}
	ri = m.G5
	if G != ri {
		goto B
	}
	b9 = 1
C:
	jS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jS {
		goto b4
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jT
	if jT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b4:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jU
	if b9 == jU {
		goto g
	}
	bq = Fn8133(m, c, -1, 1)
	a = m.M
	if bq != 0 {
		goto fI
	}
	bx = 1478
	goto n
fJ:
	rr = m.Env.PyUnicode_Equal(m, G, b8)
	a = m.M
	b9 = base.B2i32(rr != 0)
	goto C
B:
	jP = 1477
	al = m.Env.PyObject_RichCompare(m, G, b8, int32(2))
	a = m.M
	if al == 0 {
		j = jP
		goto b
	}
	rm = m.G31
	if al == rm {
		goto b5
	}
	rn = m.G30
	if al == rn {
		goto b5
	}
	ro = m.G5
	if al != ro {
		goto fK
	}
b5:
	rp = m.G31
	ew = base.B2i32(al == rp)
fL:
	jQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jQ {
		goto b6
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jR
	if jR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	if ew < 0 {
		j = jP
		goto b
	}
	b9 = ew
	goto C
fH:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rj = m.G35
	if ev == rj {
		goto B
	}
	rk = m.G36
	if ev != rk {
		goto fM
	}
	if G != b8 {
		goto B
	}
	b9 = 1
	goto C
fM:
	rl = m.G17
	if ev != rl {
		goto B
	}
	if G != b8 {
		goto fJ
	}
	b9 = 1
	goto C
fK:
	rq = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	ew = rq
	goto fL
fI:
	jV = m.Env.PyObject_Size(m, bq)
	a = m.M
	if jV == -1 {
		c0 = a8
		c1 = bq
		c2 = 1478
		c3 = E
		goto bN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jW {
		goto b7
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jX
	if jX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if jV < 2 {
		goto g
	}
	br = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	if br == 0 {
		goto bY
	}
	aQ = Fn8133(m, br, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	if aQ == 0 {
		j = 1479
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jY {
		goto b8
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jZ
	if jZ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b8:
	rs = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[28])))
	rt = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if j1 == 0 {
		goto fN
	}
	ru = m.T0[j1].(func(*base.Module, int32, int32) int32)(m, aQ, j0)
	a = m.M
	H = ru
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H == 0 {
		goto bY
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j2 {
		goto b9
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j3
	if j3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[29])))
	rx = m.G5
	if ca != rx {
		goto fP
	}
	ry = m.G5
	if H != ry {
		goto D
	}
	cb = 1
E:
	j7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j7 {
		goto ca
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j8
	if j8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j9
	if cb == j9 {
		goto g
	}
	bs = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bs
	if bs == 0 {
		goto bZ
	}
	aR = Fn8133(m, bs, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	if aR == 0 {
		goto b0
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ka {
		goto cb
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kb
	if kb != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cb:
	rI = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[28])))
	rJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if kd == 0 {
		goto fQ
	}
	rK = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, aR, kc)
	a = m.M
	a9 = rK
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a9
	if a9 == 0 {
		goto bZ
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ke {
		goto cc
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kf
	if kf != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cc:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[31])))
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kg
	kh = Fn8147(m, a9, rN)
	a = m.M
	if kh < kg {
		goto b0
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ki {
		goto cd
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kj
	if kj != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cd:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kk
	if kh == kk {
		goto g
	}
	bt = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	if bt == 0 {
		goto b1
	}
	aS = Fn8133(m, bt, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	if aS == 0 {
		goto b2
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kl {
		goto ce
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = km
	if km != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ce:
	rO = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[32])))
	rP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if ko == 0 {
		goto fS
	}
	rQ = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, aS, kn)
	a = m.M
	K = rQ
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K == 0 {
		goto b1
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kp {
		goto cf
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kq
	if kq != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	rS = m.G31
	if K == rS {
		goto cg
	}
	rT = m.G30
	if K == rT {
		goto cg
	}
	rU = m.G5
	if K != rU {
		goto fU
	}
cg:
	rV = m.G31
	ks = base.B2i32(K == rV)
fV:
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		goto ch
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if ks != 0 {
		goto g
	}
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kv
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[33])))
	an = Fn7955(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	cc = 1484
	if an == kv {
		j = cc
		goto b
	}
	bu = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	if bu == 0 {
		j = cc
		goto b
	}
	rY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rZ = m.G43
	if rY == rZ {
		goto fW
	}
	cd = an
	ez = 0
	kA = -2147483646
	kB = a0
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = Fn7958(m, cd, kB, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	Fn7932(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kC {
		goto ci
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kD
	if kD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kE {
		goto cj
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kF
	if kF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cj:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kG
	if bv == kG {
		j = cc
		goto b
	}
	bw = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	if bw == 0 {
		j = cc
		goto b
	}
	r2 = Fn8201(m, bw, -1, bv, 1)
	a = m.M
	if r2 < 0 {
		j = cc
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kH {
		goto ck
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kI
	if kI != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kJ {
		goto cl
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kK
	if kK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	goto g
fN:
	rv = m.Env.PyObject_GetAttr(m, aQ, j0)
	a = m.M
	H = rv
	goto fO
fY:
	rH = m.Env.PyUnicode_Equal(m, H, ca)
	a = m.M
	cb = base.B2i32(rH != 0)
	goto E
D:
	j4 = 1479
	am = m.Env.PyObject_RichCompare(m, H, ca, int32(2))
	a = m.M
	if am == 0 {
		j = j4
		goto b
	}
	rC = m.G31
	if am == rC {
		goto cm
	}
	rD = m.G30
	if am == rD {
		goto cm
	}
	rE = m.G5
	if am != rE {
		goto fZ
	}
cm:
	rF = m.G31
	ey = base.B2i32(am == rF)
f0:
	j5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j5 {
		goto cn
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j6
	if j6 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cn:
	if ey < 0 {
		j = j4
		goto b
	}
	cb = ey
	goto E
fP:
	ex = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rz = m.G35
	if ex == rz {
		goto D
	}
	rA = m.G36
	if ex != rA {
		goto f1
	}
	if H != ca {
		goto D
	}
	cb = 1
	goto E
f1:
	rB = m.G17
	if ex != rB {
		goto D
	}
	if H != ca {
		goto fY
	}
	cb = 1
	goto E
fZ:
	rG = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	ey = rG
	goto f0
fQ:
	rL = m.Env.PyObject_GetAttr(m, aR, kc)
	a = m.M
	a9 = rL
	goto fR
fS:
	rR = m.Env.PyObject_GetAttr(m, aS, kn)
	a = m.M
	K = rR
	goto fT
fU:
	kr = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if kr < 0 {
		goto b2
	}
	ks = kr
	goto fV
fW:
	cY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kw {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kw + 1
f2:
	kx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kx {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kx + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cZ
	ky = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ky {
		goto co
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kz
	if kz != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
co:
	cd = cZ
	ez = cY
	kA = 3
	kB = b + 164
	goto fX
e1:
	bz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bz
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k1 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k1 + 1
f4:
	bA = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if bA == 0 {
		h = bz
		ao = 0
		goto ay
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k2 {
		h = bz
		ao = bA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = k2 + 1
	h = bz
	ao = bA
	goto ay
aJ:
	as = t
	at = e9
	au = fa
	av = 0
	aw = fb
	ax = y
	goto p
c:
	e9 = 0
	fa = P
	fb = Q
	goto aJ
bF:
	P = 0
	Q = 1485
	goto c
e2:
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto cp
	}
	r5 = m.G11
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_GivenExceptionMatches(m, k5, r6)
	a = m.M
	if r7 != 0 {
		goto f5
	}
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6
	P = k6
	Q = 1485
	goto c
cp:
	eC = Fn7969(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eC
	if eC == 0 {
		goto bF
	}
	ba = eC
	goto e4
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
e5:
	sb = m.Env.PyObject_GetAttr(m, ba, k7)
	a = m.M
	k = sb
	goto e6
aA:
	so = m.Env.PyErr_GivenExceptionMatches(m, h, k)
	a = m.M
	c8 = so
	goto az
bH:
	if lb&67108864 == 0 {
		goto aA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= eH {
		goto f6
	}
	eN = 0
cq:
	c8 = eN
	goto az
o:
	lh = cf
	goto e9
e7:
	eG = h
f7:
	if eG == 0 {
		goto f8
	}
	lg = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if lg != k {
		eG = lg
		goto f7
	}
	cf = lc
	goto o
e8:
	eE = eD + 16
	eF = ld + -1
f9:
	le = *(*int32)(unsafe.Add(a, uint32(eE)))
	lf = base.B2i32(le == k)
	if le == k {
		cf = lf
		goto o
	}
	if eF != 0 {
		eE = eE + 4
		eF = eF + -1
		goto f9
	}
	cf = lf
	goto o
f8:
	sh = m.G14
	cf = base.B2i32(k == sh)
	goto o
f6:
	eI = k + 16
	li = eH
ga:
	si = *(*int32)(unsafe.Add(a, uint32(eI)))
	if h == si {
		goto gb
	}
	lj = li + -1
	if lj != 0 {
		eI = eI + 4
		li = lj
		goto ga
	}
	eJ = 0
gc:
	bB = *(*int32)(unsafe.Add(a, uint32(k+16+eJ<<2)))
	sj = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+84))
	if -1 < sk {
		goto r
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if sl&64 == 0 {
		goto r
	}
	c7 = 1
	if h == bB {
		cg = c7
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if eK == 0 {
		goto gd
	}
	lk = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if lk < 1 {
		goto r
	}
	eL = eK + 16
	ll = lk
ge:
	sm = *(*int32)(unsafe.Add(a, uint32(eL)))
	if sm == bB {
		cg = c7
		goto s
	}
	lm = ll + -1
	if lm == 0 {
		goto r
	}
	eL = eL + 4
	ll = lm
	goto ge
gb:
	eN = 1
	goto cq
s:
	eN = cg
	goto cq
gf:
	cg = 0
	goto s
r:
	lo = eJ + 1
	if lo != eH {
		eJ = lo
		goto gc
	}
	goto gf
gd:
	eM = h
gg:
	if eM == 0 {
		goto gh
	}
	ln = *(*int32)(unsafe.Add(a, uint32(eM)+128))
	if ln != bB {
		eM = ln
		goto gg
	}
	cg = c7
	goto s
gh:
	sn = m.G14
	if bB == sn {
		cg = c7
		goto s
	}
	goto r
fa:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto cr
	}
	st = m.G11
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_GivenExceptionMatches(m, lA, su)
	a = m.M
	if sv != 0 {
		goto gi
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	as = t
	at = eP
	au = eP
	av = aU
	aw = da
	ax = y
	goto p
cr:
	eQ = Fn7969(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	if eQ != 0 {
		ck = eQ
		goto fc
	}
	as = t
	at = 0
	au = ci
	av = aU
	aw = da
	ax = y
	goto p
gi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
fd:
	lD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lD {
		goto cs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lE
	if lE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cs:
	lF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lF {
		goto ct
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lG
	if lG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if lC != 1 {
		goto gj
	}
	lH = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[14])))
	eR = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[35])))
	sx = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sw, eR, sx)
	a = m.M
	if cl == 0 {
		goto gk
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lI {
		ap = cl
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lI + 1
	ap = cl
cu:
	sB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sC = m.G43
	if sB == sC {
		goto gl
	}
	cm = ap
	lP = -2147483647
	bC = 0
	lQ = a0
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	sD = Fn7958(m, cm, lQ, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sD
	if bC == 0 {
		goto aK
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lR {
		goto aK
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lS
	if lS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	lT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lT {
		goto cv
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lU
	if lU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cv:
	bD = 0
	aV = 1487
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s == bD {
		P = bD
		Q = aV
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	sE = m.G21
	if lV == sE {
		goto gn
	}
	sF = m.G20
	if lV != sF {
		goto gp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lW != 2 {
		cn = lW
		goto cw
	}
	lX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	db = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lY {
		lZ = lX
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = lY + 1
	sG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lZ = sG
gq:
	eU = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	l1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if l1 <= 1073741823 {
		l7 = db
		l8 = l1
		eX = eU
		goto cx
	}
	eY = db
	eZ = eU
cy:
	l9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < l9 {
		goto cz
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ma
	if ma != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	aX = eY
	aY = eZ
aL:
	if y == 0 {
		goto aM
	}
	mi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mi {
		goto aM
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mj
	if mj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	mk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mk {
		goto cA
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ml
	if ml != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cA:
	sS = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[20])))
	sT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if mn == 0 {
		goto gr
	}
	sU = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, c, mm)
	a = m.M
	e3 = sU
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	if e3 == 0 {
		goto aN
	}
	mo = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[14])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[21])))
	sX = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, sW, e4, sX)
	a = m.M
	if cp == 0 {
		goto gt
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mp {
		aq = cp
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mp + 1
	aq = cp
cB:
	s1 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[22])))
	s2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if mt == 0 {
		goto gu
	}
	s3 = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, aq, ms)
	a = m.M
	ar = s3
gv:
	if ar == 0 {
		e7 = aq
		e8 = bD
		goto cC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mu {
		goto cD
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mv
	if mv != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cD:
	s5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s6 = m.G43
	if s5 == s6 {
		goto gw
	}
	cq = ar
	bE = 0
	mA = a0
	mB = -2147483647
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s8
	Y = Fn7958(m, cq, mA, mB)
	a = m.M
	if bE == 0 {
		goto aO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mC {
		goto aO
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mD
	if mD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aO:
	mE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mE {
		goto cE
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mF
	if mF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cE:
	if Y != 0 {
		goto gy
	}
	mG = 0
	e7 = mG
	e8 = mG
cC:
	na = e7
	nb = e8
	nc = 0
gz:
	as = aY
	at = na
	au = nb
	av = nc
	aw = 1488
	ax = aX
	goto p
cF:
	P = 0
	Q = 1487
	goto c
aN:
	e7 = 0
	e8 = bD
	goto cC
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = md
	m8 = m.G1
	if aW != 0 {
		goto gB
	}
	m9 = 24710
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m8 + m9
	tj = m.G25
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, m8+49421, b+32)
	a = m.M
	e9 = e2
	fa = aW
	fb = aV
	goto aJ
gj:
	tf = m.Env.PyThreadState_Get(m)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	th = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ti = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn7991(m, tf, tg, th, ti)
	a = m.M
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dj
	P = dj
	Q = 1491
	goto c
gk:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto gD
	}
	sy = m.G11
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_GivenExceptionMatches(m, lJ, sz)
	a = m.M
	if sA == 0 {
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gD:
	lK = Fn7969(m, eR)
	a = m.M
	if lK == 0 {
		goto cF
	}
	ap = lK
	goto cu
gl:
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lL + 1
gE:
	lM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lM + 1
gF:
	lN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lN {
		goto cG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lO
	if lO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cG:
	cm = eS
	lP = 2
	bC = eT
	lQ = b + 164
	goto gm
gp:
	I = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if I == 0 {
		P = bD
		Q = aV
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mb {
		goto cH
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mc
	if mc != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cH:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e0
	sO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(sO)+112))
	aW = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aW == e0 {
		md = e0
		goto gG
	}
	co = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if co != 0 {
		goto gH
	}
	md = 1
gG:
	me = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < me {
		goto cI
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mf
	if mf != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cI:
	e2 = 0
	sP = Fn8220(m)
	a = m.M
	if sP == e2 {
		goto gA
	}
	e9 = e2
	fa = aW
	fb = aV
	goto aJ
cx:
	*(*int32)(unsafe.Add(a, uint32(eX))) = l8 + 1
	eY = l7
	eZ = eX
	goto cy
gI:
	dc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < l5 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = l5 + 1
gJ:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	l6 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741824 <= l6 {
		eY = dc
		eZ = eW
		goto cy
	}
	l7 = dc
	l8 = l6
	eX = eW
	goto cx
cw:
	if cn < 3 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sH = m.G1
	sI = m.G25
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, sH+98363, b)
	a = m.M
	P = bD
	Q = aV
	goto c
gn:
	l2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l2 == 2 {
		goto gI
	}
	cn = l2
	goto cw
gK:
	eV = 0
	if cn < eV {
		P = eV
		Q = aV
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
	l3 = m.G1
	if cn == 1 {
		goto gL
	}
	l4 = 24710
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3 + l4
	sL = m.G25
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, l3+49421, b+16)
	a = m.M
	P = eV
	Q = aV
	goto c
gL:
	l4 = 98896
	goto gM
gH:
	sQ = m.T0[e1].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sR = Fn8223(m, sQ, 2)
	a = m.M
	if !(0 <= sR) {
		as = t
		at = I
		au = aW
		av = co
		aw = aV
		ax = y
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mg {
		aX = aW
		aY = co
		goto aL
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mh
	if mh != 0 {
		aX = aW
		aY = co
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aX = aW
	aY = co
	goto aL
gr:
	sV = m.Env.PyObject_GetAttr(m, c, mm)
	a = m.M
	e3 = sV
	goto gs
gt:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto gN
	}
	sY = m.G11
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_GivenExceptionMatches(m, mq, sZ)
	a = m.M
	if s0 == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gN:
	mr = Fn7969(m, e4)
	a = m.M
	if mr == 0 {
		goto aN
	}
	aq = mr
	goto cB
gu:
	s4 = m.Env.PyObject_GetAttr(m, aq, ms)
	a = m.M
	ar = s4
	goto gv
gw:
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < mw {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = mw + 1
gO:
	mx = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mx {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mx + 1
gP:
	my = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < my {
		goto cJ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mz
	if mz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cJ:
	cq = e5
	bE = e6
	mA = b + 164
	mB = 2
	goto gx
gy:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	s9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ta = m.G20
	if s9 != ta {
		goto gQ
	}
	mH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if mH <= dd {
		goto cK
	}
	if dd <= mH>>1 {
		goto cK
	}
	mI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mI {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mI + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = dd + 1
	tb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(tb+dd<<2))) = Y
F:
	mO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mO {
		goto cL
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mP
	if mP != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mQ {
		goto cM
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mR
	if mR != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cM:
	df = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if df == 0 {
		goto aP
	}
	mS = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mS {
		goto aP
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mT
	if mT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aP:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mU
	dg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dg == mU {
		goto aQ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mV {
		goto aQ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mW
	if mW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aQ:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mX
	dh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dh == mX {
		goto aR
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mY {
		goto aR
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mZ
	if mZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aR:
	m0 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	di = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = a7
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = m1
	if di == m1 {
		goto aS
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m2 {
		goto aS
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m3
	if m3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aS:
	if x == 0 {
		goto aT
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < m4 {
		goto aT
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = m5
	if m5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if C == 0 {
		cs = aX
		ct = aY
		goto q
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m6 {
		cs = aX
		ct = aY
		goto q
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m7
	if m7 == 0 {
		nk = aX
		nl = aY
		goto bM
	}
	ay = aY
	u = aX
	goto aG
gS:
	mM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mM {
		goto F
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mN
	if mN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	goto F
cN:
	na = 0
	nb = mL
	nc = Y
	goto gz
gQ:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	mK = 0
	de = m.Env.PyObject_VectorcallMethod(m, te, b+164, int32(-2147483646), mK)
	a = m.M
	if de != 0 {
		goto gS
	}
	mL = mK
	goto cN
cK:
	mJ = 0
	tc = m.Env.PyList_Append(m, Z, Y)
	a = m.M
	if tc < mJ {
		mL = mJ
		goto cN
	}
	goto F
gB:
	m9 = 98896
	goto gC
fh:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	np = 0
	dm = m.Env.PyObject_VectorcallMethod(m, tr, b+164, int32(-2147483646), np)
	a = m.M
	if dm != 0 {
		goto gT
	}
	l = ay
	n = np
	o = 1492
	p = u
	goto a
bL:
	no = 0
	tp = m.Env.PyList_Append(m, c, u)
	a = m.M
	if no <= tp {
		d = ay
		e = u
		goto j
	}
	l = ay
	n = no
	o = 1492
	p = u
	goto a
gT:
	nq = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nq {
		d = ay
		e = u
		goto j
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nr
	if nr != 0 {
		d = ay
		e = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	d = ay
	e = u
	goto j
cO:
	goto eA
dz:
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fc = 0
	do = m.Env.PyObject_VectorcallMethod(m, tx, b+164, int32(-2147483646), fc)
	a = m.M
	if do == fc {
		ob = fc
		goto cO
	}
	nv = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nv {
		goto v
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nw
	if nw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto v
a9:
	nu = 0
	tv = m.Env.PyList_Append(m, c, az)
	a = m.M
	if nu <= tv {
		goto v
	}
	ob = nu
	goto cO
dB:
	tB = m.Env.PyObject_GetAttr(m, c, nz)
	a = m.M
	z = tB
	goto dC
dD:
	nE = m.Env.PyErr_Occurred(m)
	a = m.M
	if nE == 0 {
		goto gU
	}
	tE = m.G11
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_GivenExceptionMatches(m, nE, tF)
	a = m.M
	if tG == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gU:
	nF = Fn7969(m, fd)
	a = m.M
	if nF == 0 {
		l = d
		n = aj
		o = bb
		p = e
		goto a
	}
	aA = nF
	goto bb
dE:
	tK = m.Env.PyObject_GetAttr(m, aA, nG)
	a = m.M
	aa = tK
	goto dF
dG:
	nJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nJ {
		goto cP
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nK
	if nK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cP:
	tL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tM = m.G43
	if tL == tM {
		goto gV
	}
	nP = a0
	bF = 0
	nQ = -2147483647
	cv = aa
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tO
	ab = Fn7958(m, cv, nP, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	if bF == 0 {
		goto aU
	}
	nR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nR {
		goto aU
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nS
	if nS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nT {
		goto cQ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nU
	if nU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cQ:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	if ab == dr {
		l = d
		n = dr
		o = bb
		p = e
		goto a
	}
	tP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tQ = m.G20
	if tP != tQ {
		goto gX
	}
	nV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if nV <= ds {
		goto cR
	}
	if ds <= nV>>1 {
		goto cR
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nW {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nW + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds + 1
	tR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(tR+ds<<2))) = ab
G:
	n0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < n0 {
		goto cS
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = n1
	if n1 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < n2 {
		goto cT
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = n3
	if n3 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cT:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+56))
	if n6 == n4 {
		goto gZ
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+4))
	if n7 != 0 {
		goto g0
	}
gZ:
	tV = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tV
	tW = m.G1
	tX = m.G10
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+67404, b+96)
	a = m.M
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n8
	l = d
	n = n8
	o = 1471
	p = e
	goto a
gV:
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nL {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = nL + 1
g1:
	nM = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nM {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = nM + 1
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		goto cU
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cU:
	nP = b + 164
	bF = dp
	nQ = 2
	cv = dq
	goto gW
gX:
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	fe = 0
	dt = m.Env.PyObject_VectorcallMethod(m, tU, b+164, int32(-2147483646), fe)
	a = m.M
	if dt == fe {
		fg = fe
		fh = bb
		goto as
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nY {
		goto G
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nZ
	if nZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	goto G
cR:
	nX = 0
	tS = m.Env.PyList_Append(m, z, ab)
	a = m.M
	if tS < nX {
		fg = nX
		fh = bb
		goto as
	}
	goto G
g0:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[38])))
	ff = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, d, t1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ff
	if ff == 0 {
		l = d
		n = dr
		o = 1471
		p = e
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n9 {
		goto cV
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oa
	if oa != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	d = ff
	goto j
}
func Fn8283(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, ov, b, fz, fA, fB, ow, dZ, ox, bq, fC, fD, oy, oz, oA, fE int32
	var d0, ah, oB, oC, cx, cy, fF, fG, fH, fI, br, aV, fJ, fK, fL, c int32
	var fM, fN, fO, fP, fQ, d1, bs, oD, fR, oE, oF, oG, oH, oI, fS, fT int32
	var oJ, fU, oK, bt, aW, oL, cz, fV, oM, d2, oN, bu, fW, fX, oO, oP int32
	var oQ, fY, oR, d3, oS, bv, fZ, f0, oT, f1, f2, f3, f4, oU, f5, f6 int32
	var oV, d4, oW, bw, f7, f8, oX, oY, oZ, f9, o0, d5, o1, ai, o2, o3 int32
	var cA, cB, ga, gb, gc, gd, bx, aX, ge, gf, z, gg, gh, cC, gi, gj int32
	var gk, o4, aj, gl, o5, o6, gm, gn, cD, gp, o7, gq, cE, gr, gs, by int32
	var o8, o9, pa, pb, pc, d6, pd, gt, gu, pe, pf, pg, ph, bz, gv, bA int32
	var gw, bB, bC, gx, J, pi, gy, gz, d7, pj, d8, aY, bD, gA, gB, gC int32
	var cF, pk, pl, d9, gD, pm, pn, po, ea, gE, gF, gG, gH, gI, pp, pq int32
	var pr, ps, gJ, gK, gL, gM, gN, gO, bE, bF, bG, pt, gP, pu, gQ, pv int32
	var gR, gS, e, f, pw, px, py, pz, gT, gU, gV, cG, pA, pB, ak, cH int32
	var pC, gW, pD, gX, pE, pF, T, gY, gZ, pG, cI, g0, cJ, pH, pI, al int32
	var g1, pJ, pK, g2, pL, pM, pN, pO, pP, pQ, cK, cL, g3, g4, g5, g6 int32
	var bH, eb, g7, g8, aZ, g9, ha, hb, hc, hd, he, ec, hf, hg, a0, am int32
	var pR, ed, aA, pS, hh, ee, hi, ef, hj, pT, aB, E, K, hk, hl, pU int32
	var eg, pV, bI, hm, hn, pW, pX, pY, ho, eh, hp, an, pZ, p0, cM, cN int32
	var hq, hr, hs, ht, a1, bJ, hu, hv, A, hw, hx, ei, hy, hz, hA, hB int32
	var p1, p2, hC, hD, cO, hE, p3, hF, cP, hG, hH, bK, p4, p5, p6, p7 int32
	var ej, hI, hJ, p8, p9, qa, bL, hK, bM, hL, bN, bO, hM, L, hN, hO int32
	var ek, qb, el, ab, bP, hP, hQ, hR, qc, hS, hT, qd, qe, qf, qg, qh int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, ao, bQ, ap, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, Q, cQ, id, ie, aq, ig, ih, ii, cR, ij int32
	var ik, cS, il, im, cT, in, io, ar, cU, ip, a2, iq, a3, ir, n, ac int32
	var is, qi, em, qj, bR, it, iu, qk, ql, qm, iv, en, aC, qn, iw, qo int32
	var ix, qp, qq, o, iy, iz, qr, qs, qt, qu, iA, qv, iB, eo, iC, ep int32
	var eq, iD, iE, er, iF, qw, bS, iG, es, et, iH, qx, iI, eu, a4, qy int32
	var qz, qA, cV, ev, iJ, ew, iK, qB, iL, ex, iM, qC, iN, bT, ey, qD int32
	var cW, iO, iP, iQ, qE, qF, cX, iR, iS, iT, iU, iV, iW, cY, iX, as int32
	var qG, ez, aD, qH, iY, eA, iZ, eB, i0, qI, aE, F, N, i1, i2, qJ int32
	var eC, qK, bU, i3, i4, qL, qM, qN, eD, eE, eF, at, qO, qP, cZ, c0 int32
	var i5, i6, i7, i8, a5, bV, i9, ja, B, jb, jc, c1, jd, je, jf, qQ int32
	var qR, jg, jh, c2, ji, qS, jj, c3, jk, jl, bW, qT, qU, qV, qW, eG int32
	var jm, jn, qX, qY, qZ, eH, bX, jo, bY, jp, eI, eJ, jq, jr, js, O int32
	var jt, ju, eK, q0, eL, au, bZ, jv, jw, jx, jy, q1, jz, jA, q2, q3 int32
	var q4, q5, q6, jB, jC, aF, aG, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var R, S, c4, jM, jN, jO, jP, jQ, jR, c5, jS, jT, av, eM, jU, a6 int32
	var jV, a7, jW, ad, p, jX, q7, eN, q8, b0, jY, jZ, q9, ra, rb, j0 int32
	var ae, rc, j1, rd, j2, re, rf, v, j3, j4, rg, rh, ri, rj, j5, rk int32
	var j6, eO, j7, eP, eQ, j8, j9, eR, ka, rl, b1, kb, eS, eT, kc, rm int32
	var kd, eU, a8, rn, ro, rp, c6, eV, ke, eW, kf, rq, kg, eX, kh, rr int32
	var ki, b2, eY, rs, c7, kj, kk, rt, ru, c8, kl, km, kn, ko, kp, kq int32
	var c9, kr, da, a9, w, ks, rv, kt, rw, rx, ry, rz, b3, eZ, ku, kv int32
	var rA, kw, rB, rC, rD, rE, rF, kx, rG, ky, rH, b4, kz, rI, kA, db int32
	var kB, kC, b5, aw, kD, rJ, e0, rK, b6, kE, kF, rL, rM, rN, kG, aH int32
	var kH, kI, kJ, kK, kL, rO, rP, rQ, rR, dc, kM, rS, e1, rT, b7, kN int32
	var kO, rU, rV, rW, kP, af, rX, rY, b8, b9, kQ, kR, e2, e3, kS, kT int32
	var ax, dd, aI, de, kU, ca, kV, kW, kX, kY, df, kZ, k0, k1, dg, k2 int32
	var k3, k4, dh, k5, k6, k7, di, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var U, V, dj, lh, li, lj, dk, lk, ll, lm, dl, ln, lo, lp, dm, lq int32
	var lr, ls, lt, lu, lv, lw, cb, cc, W, X, Y, lx, dn, ly, lz, lA int32
	var lB, lC, lD, lE, ba, bb, bc, lF, do, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, d, i, rZ, dp, e4, e5, lP, r0, lQ, lR, lS, r1, r2, r3 int32
	var r4, r5, lT, r6, r7, r8, e6, lU, lV, r9, sa, lW, dq, lX, sb, lY int32
	var sc, sd, se, e7, dr, lZ, l1, sf, sg, sh, si, l2, l3, l4, ds, x int32
	var bd, sj, l5, e8, sk, sl, sm, sn, cd, e9, l6, l7, so, l8, sp, sq int32
	var sr, ss, st, l9, su, ma, sv, ce, mb, sw, mc, be, md, me, fa, fb int32
	var bf, mf, sx, fc, sy, cf, mg, mh, sz, sA, sB, mi, fd, cg, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, sC, fe, sD, dt, mt, mu, sE, sF int32
	var sG, mv, mw, sH, sI, mx, ff, my, bg, ag, fg, mz, mA, aJ, sJ, sK int32
	var sL, du, dv, mB, mC, mD, mE, mF, bh, ch, mG, C, mH, mI, mJ, mK int32
	var mL, mM, ci, mN, sM, sN, mO, mP, dw, mQ, sO, mR, dx, mS, mT, cj int32
	var sP, sQ, sR, sS, fh, mU, mV, sT, sU, sV, ck, mW, cl, mX, cm, cn int32
	var mY, P, mZ, m0, fi, sW, fj, bi, co, m1, m2, m3, fk, sX, m4, m5 int32
	var sY, sZ, s0, m6, s1, s2, m7, m8, m9, na, nb, nc, nd, ne, nf, D int32
	var cp, j, ng, nh, ni, nj, s3, nk, s4, nl, s5, s6, aK, nm, nn, s7 int32
	var s8, no, np, nq, nr, s9, dy, ta, dz, tb, tc, aL, cq, fl, td, te int32
	var ay, tf, ns, tg, nt, th, ti, Z, nu, nv, tj, tk, bj, bk, nw, nx int32
	var fm, fn, ny, nz, dA, aM, dB, cr, tl, tm, bl, nA, nB, fo, tn, nC int32
	var nD, nE, nF, nG, to, tp, aN, cs, fp, tq, tr, az, ts, nH, tt, nI int32
	var tu, tv, aa, nJ, nK, tw, tx, bm, bn, nL, nM, fq, fr, nN, nO, dC int32
	var aO, dD, ct, ty, tz, bo, nP, nQ, fs, tA, nR, nS, nT, nU, nV, nW int32
	var nX, cu, cv, tB, ft, nY, nZ, bp, fu, dE, n0, n1, tC, fv, n2, g int32
	var h, n3, aP, aQ, fw, G, H, I, fx, dF, dG, dH, dI, dJ, dK, dL int32
	var q, r, k, s, t, u, y, l, dM, n4, n5, dN, n6, n7, dO, n8 int32
	var n9, dP, oa, ob, dQ, oc, od, dR, oe, of, og, oh, oi, oj, ok, fy int32
	var dS, dT, dU, dV, dW, dX, ol, om, dY, aR, aS, aT, aU, on, oo, op int32
	var oq, or, os, ot, ou int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pb, pg, pr, pO, p7, qa, qf, qF, qW, qZ, q4, ru, r5, sS, sV, s0
	cw = 0
	ov = m.G0
	b = ov - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz + 1
co:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[39])))
	ox = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ow, dZ, ox)
	a = m.M
	if bq == fA {
		goto cp
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	ah = bq
cr:
	oB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oC = m.G43
	if oB == oC {
		goto cs
	}
	br = ah
	aV = 0
	fJ = -2147483648
	fK = b + 252
ct:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aV
	c = Fn7958(m, br, fK, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	if aV == fL {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if c != 0 {
		goto cu
	}
	d1 = fO
aQ:
	bs = 0
	dF = bs
	dG = d1
	dH = bs
	dI = bs
	dJ = bs
	dK = 1499
	dL = bs
C:
	q = dF
	r = l0
	k = dG
	s = dH
	t = dI
	u = dJ
	y = dK
	l = dL
b:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM == 0 {
		goto D
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < n4 {
		goto D
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = n5
	if n5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
D:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN == 0 {
		goto E
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < n6 {
		goto E
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n7
	if n7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dO == 0 {
		goto F
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto F
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
F:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dP == 0 {
		goto G
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto G
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dQ == 0 {
		goto H
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oc {
		goto H
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = od
	if od != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
H:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dR == 0 {
		goto I
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto I
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	og = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < og {
		goto J
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oh
	if oh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if k == 0 {
		goto K
	}
	oi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oi {
		goto K
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oj
	if oj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	ok = m.G1
	Fn7966(m, ok+9120, y, ok+1698)
	a = m.M
	fy = 0
	if s == fy {
		dY = fy
		aR = q
		aS = r
		aT = t
		aU = u
		goto L
	}
	dS = fy
	dT = q
	dU = r
	dV = s
	dW = t
	dX = u
cv:
	ol = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ol {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = om
	if om != 0 {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dY = dS
	aR = dT
	aS = dU
	aT = dW
	aU = dX
L:
	if aT == 0 {
		goto M
	}
	on = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < on {
		goto M
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oo
	if oo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if aR == 0 {
		goto N
	}
	op = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < op {
		goto N
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oq
	if oq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	or = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < or {
		goto O
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = os
	if os != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aS == 0 {
		goto P
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ot {
		goto P
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ou
	if ou != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	m.G0 = b + 256
	return dY
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	oD = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < fR {
		goto cw
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = fR + 1
cw:
	oF = m.G31
	if l0 == oF {
		goto aR
	}
	oG = m.G30
	if l0 == oG {
		goto aR
	}
	oH = m.G5
	if l0 != oH {
		goto cx
	}
aR:
	oI = m.G31
	fU = base.B2i32(l0 == oI)
cy:
	oK = m.G5
	if fU != 0 {
		goto cz
	}
	e = l0
	f = oK
aS:
	pw = m.G31
	if e == pw {
		goto aT
	}
	px = m.G30
	if e == px {
		goto aT
	}
	py = m.G5
	if e != py {
		goto cA
	}
aT:
	pz = m.G31
	gV = base.B2i32(e == pz)
cB:
	if gV != 0 {
		goto cC
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cG
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[21])))
	ak = Fn7955(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak
	cH = 1504
	if ak == cG {
		aP = cG
		aQ = cH
		goto g
	}
	pC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[23])))
	pD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if gX == 0 {
		goto cD
	}
	pE = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ak, gW)
	a = m.M
	T = pE
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	if T == 0 {
		aP = cG
		aQ = cH
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	pG = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[40])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g0 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[41])))
	al = m.Env.PyObject_VectorcallMethod(m, pI, b+248, int32(-2147483646), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = al
	Fn7932(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	if al != 0 {
		goto cG
	}
	aP = cJ
	aQ = 1505
g:
	fw = 0
	q = fw
	r = e
	k = aP
	s = c
	t = f
	u = fw
	y = aQ
	l = fw
	goto b
cp:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aV
	}
	oy = m.G11
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, fD, oz)
	a = m.M
	if oA != 0 {
		goto cH
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fE
	d1 = fE
	goto aQ
aV:
	d0 = Fn7969(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d0
	if d0 != 0 {
		ah = d0
		goto cr
	}
	d1 = 0
	goto aQ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cs:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fF + 1
cI:
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cy
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	br = cy
	aV = cx
	fJ = 1
	fK = b + 248
	goto ct
c:
	fx = 0
	dF = fx
	dG = G
	dH = c
	dI = H
	dJ = fx
	dK = I
	dL = fx
	goto C
cx:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	oJ = m.G5
	if fS <= fT {
		fU = fT
		goto cy
	}
	G = fS
	H = oJ
	I = 1501
	goto c
cz:
	bt = 0
	aW = Fn8133(m, l0, bt, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	oL = m.G5
	cz = 1501
	if aW == bt {
		G = bt
		H = oL
		I = cz
		goto c
	}
	fV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[14])))
	d2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[27])))
	oN = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, oM, d2, oN)
	a = m.M
	if bu == 0 {
		goto cK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = bu
cM:
	fZ = 0
	f0 = m.Env.PySequence_Contains(m, bv, aW)
	a = m.M
	oT = m.G5
	if f0 < fZ {
		G = fZ
		H = oT
		I = cz
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto aY
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oU = m.G5
	if f0 == 1 {
		goto cN
	}
	e = l0
	f = oU
	goto aS
cK:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	oO = m.G11
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, fX, oP)
	a = m.M
	if oQ != 0 {
		goto cO
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fY
	oR = m.G5
	G = fY
	H = oR
	I = cz
	goto c
aZ:
	d3 = Fn7969(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d3
	oS = m.G5
	if d3 == 0 {
		G = bt
		H = oS
		I = cz
		goto c
	}
	bv = d3
	goto cM
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f5
	f6 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[14])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[35])))
	oW = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oV, d4, oW)
	a = m.M
	if bw == f5 {
		goto cP
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	ai = bw
cR:
	o2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o3 = m.G43
	if o2 == o3 {
		goto cS
	}
	bx = ai
	aX = 0
	ge = b + 252
	gf = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	z = Fn7958(m, bx, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	if aX == 0 {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gg {
		goto Q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gh
	if gh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a0:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gk
	o4 = m.G5
	aj = 1502
	if z == gk {
		G = cC
		H = o4
		I = aj
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o5 = m.G21
	if gl == o5 {
		goto cU
	}
	o6 = m.G20
	if gl != o6 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gm != 2 {
		by = gm
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gp {
		gq = gn
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gp + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gq = o7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	bB = cE
	bC = cD
a2:
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if gx <= 1073741823 {
		goto cY
	}
	bE = b + 236
	bF = bB
	bG = bC
v:
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	pt = m.G5
	gP = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < gP {
		goto a3
	}
	pu = m.G5
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = gQ
	if gQ != 0 {
		goto a3
	}
	pv = m.G5
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gR {
		goto a4
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	if gS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = bF
	f = bG
	goto aS
cP:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto a5
	}
	oX = m.G11
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, f8, oY)
	a = m.M
	if oZ != 0 {
		goto cZ
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f9
	o0 = m.G5
	G = f9
	H = o0
	I = 1502
	goto c
a5:
	d5 = Fn7969(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d5
	o1 = m.G5
	if d5 != 0 {
		ai = d5
		goto cR
	}
	G = 0
	H = o1
	I = 1502
	goto c
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cS:
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gb {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gb + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cB
	gc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gc {
		goto a6
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	if gd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	bx = cB
	aX = cA
	ge = b + 248
	gf = 2
	goto cT
a7:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	bE = gL
	bF = gM
	bG = gN
	goto v
cY:
	gJ = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ
	gK = b + 236
	if gJ != 0 {
		bE = gK
		bF = bB
		bG = bC
		goto v
	}
	gL = gK
	gM = bB
	gN = bC
	gO = z
	goto a7
cV:
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	pi = m.G5
	if J == 0 {
		G = cC
		H = pi
		I = aj
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gy {
		goto a8
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gz
	if gz != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	pj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	aY = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aY
	if aY == d7 {
		gA = d7
		goto c2
	}
	bD = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	if bD != 0 {
		goto c3
	}
	gA = 1
c2:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cF
	pk = m.G5
	pl = Fn8220(m)
	a = m.M
	if pl == cF {
		goto c4
	}
	d9 = 0
	dF = d9
	dG = cF
	dH = c
	dI = pk
	dJ = d9
	dK = aj
	dL = d9
	goto C
c5:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bz
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gv + 1
c6:
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	gw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gw {
		bB = bA
		bC = bz
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gw + 1
	bB = bA
	bC = bz
	goto a2
a1:
	if by < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	o8 = m.G1
	o9 = m.G25
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+98363, b+176)
	a = m.M
	pc = m.G5
	G = cC
	H = pc
	I = aj
	goto c
cU:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gs == 2 {
		goto c5
	}
	by = gs
	goto a1
c7:
	d6 = 0
	pd = m.G5
	if by < d6 {
		G = d6
		H = pd
		I = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = by
	gt = m.G1
	if by == 1 {
		goto c8
	}
	gu = 24710
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt + gu
	pe = m.G25
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, gt+49421, b+192)
	a = m.M
	ph = m.G5
	G = d6
	H = ph
	I = aj
	goto c
c8:
	gu = 98896
	goto c9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gA
	gH = m.G1
	if aY != 0 {
		goto da
	}
	gI = 24710
db:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gH + gI
	pp = m.G25
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, gH+49421, b+208)
	a = m.M
	ps = m.G5
	G = cF
	H = ps
	I = aj
	goto c
c3:
	gD = 0
	pm = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	pn = Fn8223(m, pm, 2)
	a = m.M
	po = m.G5
	if !(gD <= pn) {
		ea = 0
		dF = ea
		dG = gD
		dH = c
		dI = po
		dJ = ea
		dK = aj
		dL = ea
		goto C
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(gE <= 1073741823) {
		bE = b + 232
		bF = bD
		bG = aY
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	gG = b + 232
	if gF == 0 {
		gL = gG
		gM = bD
		gN = aY
		gO = J
		goto a7
	}
	bE = gG
	bF = bD
	bG = aY
	goto v
da:
	gI = 98896
	goto db
cA:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gT <= gU {
		gV = gU
		goto cB
	}
	aP = gT
	aQ = 1503
	goto g
cC:
	a0 = b + 252
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ed = pR
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aA == 0 {
		goto dd
	}
	pS = m.G5
	if aA != pS {
		goto de
	}
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if hh != 0 {
		ed = hh
		goto dc
	}
	ee = 0
	aB = ee
	E = ee
	K = ee
df:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[14])))
	eg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[42])))
	pV = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eg, pV)
	a = m.M
	if bI == hk {
		goto dg
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hm {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	an = bI
di:
	pZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p0 = m.G43
	if pZ == p0 {
		goto dj
	}
	a1 = 0
	bJ = an
	hu = a0
	hv = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
	A = Fn7958(m, bJ, hu, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	if a1 == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
R:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ei
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto ba
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hA
	if A == hA {
		Q = ei
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p1 = m.G21
	if hB == p1 {
		goto dl
	}
	p2 = m.G20
	if hB != p2 {
		goto dm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hC != 2 {
		bK = hC
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		hF = hD
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hE + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hF = p3
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cP
	bN = cO
	bO = cP
bc:
	hM = *(*int32)(unsafe.Add(a, uint32(A)))
	if hM <= 1073741823 {
		goto dp
	}
	ao = bN
	bQ = b + 236
	ap = bO
w:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h6
	if E == h6 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if aB == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h9 {
		goto T
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ia
	if ia != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if K == 0 {
		d = ao
		i = ap
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ib {
		d = ao
		i = ap
		goto h
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ic
	if ic != 0 {
		d = ao
		i = ap
		goto h
	}
	lN = ao
	lO = ap
dq:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = lN
	i = lO
h:
	rZ = m.G5
	if f == rZ {
		goto be
	}
	dp = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	e4 = 0
	e5 = 1516
	if dp == e4 {
		g = e4
		h = e5
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = lP + 1
dr:
	r0 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(r0))) = f
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if lR == 0 {
		goto ds
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if lS != 0 {
		goto dt
	}
ds:
	r1 = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G10
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+11081, b+64)
	a = m.M
	g = e4
	h = e5
a:
	n3 = 0
	q = d
	r = i
	k = g
	s = c
	t = f
	u = n3
	y = h
	l = n3
	goto b
cD:
	pF = m.Env.PyObject_GetAttr(m, ak, gW)
	a = m.M
	T = pF
	goto cE
cG:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	pJ = m.G17
	if g1 == pJ {
		goto du
	}
	pK = m.G5
	if al != pK {
		g2 = m.G1
		pL = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = pL
		pM = m.G10
		pN = *(*int32)(unsafe.Add(a, uint32(pM)))
		pO = m.Env.PyErr_Format(m, pN, g2+24481, b)
		a = m.M
		aP = cJ
		aQ = 1505
		goto g
	}
du:
	pP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pQ = m.G43
	if pP == pQ {
		goto dv
	}
	bH = T
	eb = 0
	g7 = b + 252
	g8 = -2147483647
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	aZ = Fn7958(m, bH, g7, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aZ
	Fn7932(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto bf
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = he
	if aZ == he {
		aP = hb
		aQ = cH
		goto g
	}
	ec = 0
	Fn8001(m, aZ, ec, ec)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto bh
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hg
	if hg != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = ec
	aQ = cH
	goto g
dv:
	cK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = g3 + 1
dx:
	g4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = g4 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto bi
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	bH = cL
	eb = cK
	g7 = b + 248
	g8 = 2
	goto dw
de:
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hi + 1
dz:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
dA:
	pT = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aB = aA
	E = ef
	K = pT
	goto df
j:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cR == 0 {
		goto U
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ij {
		goto U
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ik
	if ik != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cS == 0 {
		goto V
	}
	il = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cT == 0 {
		goto W
	}
	in = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < in {
		goto W
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = io
	if io != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
W:
	ar = *(*int32)(unsafe.Add(a, uint32(am)+88))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ar
	if ar != 0 {
		goto dB
	}
	ip = 0
	n = ip
	ac = ip
X:
	is = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[14])))
	em = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[21])))
	qj = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qi, em, qj)
	a = m.M
	if bR == 0 {
		goto dC
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = it + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	aC = bR
dE:
	qn = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[23])))
	qo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if ix == 0 {
		goto dF
	}
	qp = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, aC, iw)
	a = m.M
	o = qp
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	if o == 0 {
		goto bj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iy {
		goto bk
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz
	if iz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if n == o {
		cW = 1
		goto Y
	}
	qr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+84))
	if -1 < qs {
		goto Z
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if qt&64 == 0 {
		goto Z
	}
	qu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if -1 < iA {
		goto bl
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if qv&64 == 0 {
		goto bl
	}
	iB = 1
	if n == o {
		bS = iB
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eo == 0 {
		goto dH
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if 1 <= iC {
		goto dI
	}
	iG = 0
dJ:
	cW = iG
Y:
	iO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iO {
		goto bm
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iP
	if iP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iQ
	if ar == iQ {
		goto bn
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if qE == ac {
		goto bn
	}
	qF = m.Env.PyException_SetTraceback(m, ar, ac)
	a = m.M
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = ar
	if cX == 0 {
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iS
	if iS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto ab
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto ac
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	if cW != 0 {
		goto dK
	}
	ba = cY
	bb = 1507
	bc = 0
l:
	lF = *(*int32)(unsafe.Add(a, uint32(am)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = aB
	if do == 0 {
		goto ad
	}
	lG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lG {
		goto ad
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lH
	if lH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ad:
	if E == 0 {
		goto ae
	}
	lI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lI {
		goto ae
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lJ
	if lJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	lK = 0
	if K == lK {
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lL {
		goto af
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lM
	if lM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	q = 0
	r = e
	k = ba
	s = c
	t = f
	u = lK
	y = bb
	l = bc
	goto b
m:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ig
	if aq == ig {
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ih {
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ii
	if ii != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto j
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cQ == 0 {
		aq = Q
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < id {
		aq = Q
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ie
	if ie != 0 {
		aq = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = Q
	goto m
dg:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bo
	}
	pW = m.G11
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY != 0 {
		goto dL
	}
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ho
	Q = ho
	goto d
bo:
	eh = Fn7969(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eh
	hp = 0
	if eh == hp {
		Q = hp
		goto d
	}
	an = eh
	goto di
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dj:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hq + 1
dM:
	hr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hr {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hr + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto bp
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	a1 = cM
	bJ = cN
	hu = b + 248
	hv = 2
	goto dk
bq:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	ao = hZ
	bQ = h0
	ap = h2
	goto w
dp:
	hX = hM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	hY = b + 236
	if hX != 0 {
		ao = bN
		bQ = hY
		ap = bO
		goto w
	}
	hZ = bN
	h0 = hY
	h1 = A
	h2 = bO
	goto bq
dm:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	if L != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto j
dP:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dQ:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bM
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		bN = bL
		bO = bM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hL + 1
	bN = bL
	bO = bM
	goto bc
bb:
	if bK < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	p4 = m.G1
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, p4+98363, b+128)
	a = m.M
	Q = ei
	goto d
dl:
	hH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hH == 2 {
		goto dP
	}
	bK = hH
	goto bb
dR:
	ej = 0
	if bK < ej {
		Q = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	hI = m.G1
	if bK == 1 {
		goto dS
	}
	hJ = 24710
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hI + hJ
	p8 = m.G25
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, hI+49421, b+144)
	a = m.M
	Q = ej
	goto d
dS:
	hJ = 98896
	goto dT
dO:
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto br
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ek
	qb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	el = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	ab = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ab
	if ab == ek {
		hP = ek
		goto dU
	}
	bP = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	if bP != 0 {
		goto dV
	}
	hP = 1
dU:
	hQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hQ {
		goto bs
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	if hR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	qc = Fn8220(m)
	a = m.M
	if qc != 0 {
		aq = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hS = m.G1
	if ab != 0 {
		goto dW
	}
	hT = 24710
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS + hT
	qd = m.G25
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, hS+49421, b+160)
	a = m.M
	Q = ab
	goto d
dV:
	qg = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	qh = Fn8223(m, qg, 2)
	a = m.M
	if qh < 0 {
		Q = ab
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if hU <= 1073741823 {
		goto dY
	}
	ao = ab
	bQ = b + 244
	ap = bP
	goto w
dW:
	hT = 98896
	goto dX
dY:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	hW = b + 244
	if hV == 0 {
		hZ = ab
		h0 = hW
		h1 = L
		h2 = bP
		goto bq
	}
	ao = ab
	bQ = hW
	ap = bP
	goto w
dB:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	iq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iq + 1
dZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	if a3 == 0 {
		n = a2
		ac = 0
		goto X
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ir {
		n = a2
		ac = a3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir + 1
	n = a2
	ac = a3
	goto X
bt:
	ba = lE
	bb = 1508
	bc = 0
	goto l
bj:
	lE = 0
	goto bt
dC:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto bu
	}
	qk = m.G11
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, iu, ql)
	a = m.M
	if qm != 0 {
		goto d0
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iv
	lE = iv
	goto bt
bu:
	en = Fn7969(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = en
	if en == 0 {
		goto bj
	}
	aC = en
	goto dE
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dF:
	qq = m.Env.PyObject_GetAttr(m, aC, iw)
	a = m.M
	o = qq
	goto dG
Z:
	qD = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	cW = qD
	goto Y
bl:
	if iA&67108864 == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= es {
		goto d1
	}
	ey = 0
bv:
	cW = ey
	goto Y
k:
	iG = bS
	goto dJ
dH:
	er = n
d2:
	if er == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(er)+128))
	if iF != o {
		er = iF
		goto d2
	}
	bS = iB
	goto k
dI:
	ep = eo + 16
	eq = iC + -1
d4:
	iD = *(*int32)(unsafe.Add(a, uint32(ep)))
	iE = base.B2i32(iD == o)
	if iD == o {
		bS = iE
		goto k
	}
	if eq != 0 {
		ep = ep + 4
		eq = eq + -1
		goto d4
	}
	bS = iE
	goto k
d3:
	qw = m.G14
	bS = base.B2i32(o == qw)
	goto k
d1:
	et = o + 16
	iH = es
d5:
	qx = *(*int32)(unsafe.Add(a, uint32(et)))
	if n == qx {
		goto d6
	}
	iI = iH + -1
	if iI != 0 {
		et = et + 4
		iH = iI
		goto d5
	}
	eu = 0
d7:
	a4 = *(*int32)(unsafe.Add(a, uint32(o+16+eu<<2)))
	qy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+84))
	if -1 < qz {
		goto n
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if qA&64 == 0 {
		goto n
	}
	cV = 1
	if n == a4 {
		bT = cV
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if ev == 0 {
		goto d8
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if iJ < 1 {
		goto n
	}
	ew = ev + 16
	iK = iJ
d9:
	qB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if qB == a4 {
		bT = cV
		goto o
	}
	iL = iK + -1
	if iL == 0 {
		goto n
	}
	ew = ew + 4
	iK = iL
	goto d9
d6:
	ey = 1
	goto bv
o:
	ey = bT
	goto bv
ea:
	bT = 0
	goto o
n:
	iN = eu + 1
	if iN != es {
		eu = iN
		goto d7
	}
	goto ea
d8:
	ex = n
eb:
	if ex == 0 {
		goto ec
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if iM != a4 {
		ex = iM
		goto eb
	}
	bT = cV
	goto o
ec:
	qC = m.G14
	if a4 == qC {
		bT = cV
		goto o
	}
	goto n
dK:
	iX = m.G1
	Fn7966(m, iX+9120, 1507, iX+1698)
	a = m.M
	Fn8126(m, am, b+240, b+232, b+236)
	a = m.M
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(as)+92))
	ez = qG
ed:
	aD = *(*int32)(unsafe.Add(a, uint32(ez)))
	if aD == 0 {
		goto ee
	}
	qH = m.G5
	if aD != qH {
		goto ef
	}
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if iY != 0 {
		ez = iY
		goto ed
	}
	eA = 0
	aE = eA
	F = eA
	N = eA
eg:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	i2 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[14])))
	eC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[16])))
	qK = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, eC, qK)
	a = m.M
	if bU == i1 {
		goto eh
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bU
	at = bU
ej:
	qO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qP = m.G43
	if qO == qP {
		goto ek
	}
	a5 = 0
	bV = at
	i9 = a0
	ja = -2147483647
el:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	B = Fn7958(m, bV, i9, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	if a5 == 0 {
		goto ag
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jb {
		goto ag
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jc
	if jc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	jd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jd {
		goto bw
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = je
	if je != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bw:
	if B == 0 {
		eH = c1
		goto ah
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qQ = m.G21
	if jf == qQ {
		goto em
	}
	qR = m.G20
	if jf != qR {
		goto en
	}
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jg != 2 {
		bW = jg
		goto bx
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ji {
		jj = jh
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ji + 1
	qS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jj = qS
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jk {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jk + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	eI = c2
	eJ = c3
by:
	jq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jq {
		goto bz
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jr
	if jr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aF = eI
	aG = eJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jD {
		goto bA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jE
	if jE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bA:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	if F == jF {
		goto aj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto aj
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jI {
		goto ak
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jJ
	if jJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if N == 0 {
		U = aF
		V = aG
		goto i
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jK {
		U = aF
		V = aG
		goto i
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jL
	if jL == 0 {
		lf = aF
		lg = aG
		goto bB
	}
	U = aF
	V = aG
i:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj == 0 {
		goto al
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto al
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
al:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dk == lj {
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lk {
		goto am
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ll
	if ll != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
am:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lm
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dl == lm {
		goto an
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ln {
		goto an
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lo
	if lo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = aB
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lq
	if dm == lq {
		goto ao
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lr {
		goto ao
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ls
	if ls != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	if E == 0 {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lt {
		goto ap
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lu
	if lu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if K == 0 {
		d = U
		i = V
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lv {
		d = U
		i = V
		goto h
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lw
	if lw == 0 {
		lN = U
		lO = V
		goto dq
	}
	d = U
	i = V
	goto h
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iZ + 1
eq:
	eB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < i0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = i0 + 1
er:
	qI = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	F = eB
	N = qI
	goto eg
f:
	lx = *(*int32)(unsafe.Add(a, uint32(as)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = aE
	if dn == 0 {
		goto aq
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ly {
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lz
	if lz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aq:
	if F == 0 {
		goto ar
	}
	lA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lA {
		goto ar
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lB
	if lB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if N == 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ba = W
	bb = X
	bc = Y
	goto l
p:
	W = cb
	X = cc
	Y = 0
	goto f
bC:
	cb = 0
	cc = 1511
	goto p
as:
	cb = 0
	cc = 1514
	goto p
bB:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = lf
	V = lg
	goto i
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c4 == 0 {
		goto at
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jM {
		goto at
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jN
	if jN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
at:
	if R == 0 {
		goto au
	}
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jO {
		goto au
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jP
	if jP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		goto av
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jQ {
		goto av
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	if jR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c5 == 0 {
		goto aw
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jS {
		goto aw
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jT
	if jT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(as)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = av
	if av != 0 {
		goto es
	}
	jU = 0
	ad = jU
	p = jU
ax:
	jX = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[14])))
	eN = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[21])))
	q8 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q7, eN, q8)
	a = m.M
	if b0 == 0 {
		goto et
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jY {
		ae = b0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY + 1
	ae = b0
bD:
	rc = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[23])))
	rd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if j2 == 0 {
		goto eu
	}
	re = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, ae, j1)
	a = m.M
	v = re
ev:
	if v != 0 {
		goto ew
	}
	W = 0
	X = 1511
	Y = ae
	goto f
eh:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	qL = m.G11
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, i4, qM)
	a = m.M
	if qN != 0 {
		goto ex
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eD
	R = eD
	S = eD
	goto e
bE:
	eE = Fn7969(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	eF = 0
	if eE == eF {
		R = eF
		S = eF
		goto e
	}
	at = eE
	goto ej
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ek:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i5 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5 + 1
ey:
	i6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < i6 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = i6 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c0
	i7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i7 {
		goto bF
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i8
	if i8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bF:
	a5 = cZ
	bV = c0
	i9 = b + 248
	ja = 2
	goto el
en:
	js = 0
	O = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if O == js {
		R = c1
		S = js
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eK
	q0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(q0)+112))
	au = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if au == eK {
		jv = eK
		goto eA
	}
	bZ = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	if bZ != 0 {
		goto eB
	}
	jv = 1
eA:
	jw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jw {
		goto bH
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jx
	if jx != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bH:
	jy = 0
	q1 = Fn8220(m)
	a = m.M
	if q1 != 0 {
		R = au
		S = jy
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jv
	jz = m.G1
	if au != 0 {
		goto eC
	}
	jA = 24710
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jz + jA
	q2 = m.G25
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jz+49421, b+112)
	a = m.M
	R = au
	S = jy
	goto e
eE:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	jo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jo {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jo + 1
eF:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	jp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jp {
		eI = bX
		eJ = bY
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jp + 1
	eI = bX
	eJ = bY
	goto by
ah:
	R = eH
	S = 0
	goto e
bx:
	if bW < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qT = m.G1
	qU = m.G25
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, qT+98363, b+80)
	a = m.M
	R = c1
	S = 0
	goto e
em:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jl == 2 {
		goto eE
	}
	bW = jl
	goto bx
eG:
	eG = 0
	if bW < eG {
		eH = eG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	jm = m.G1
	if bW == 1 {
		goto eH
	}
	jn = 24710
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm + jn
	qX = m.G25
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, jm+49421, b+96)
	a = m.M
	eH = eG
	goto ah
eH:
	jn = 98896
	goto eI
eB:
	q5 = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	q6 = Fn8223(m, q5, 2)
	a = m.M
	if 0 <= q6 {
		goto eJ
	}
	R = au
	S = O
	goto e
eC:
	jA = 98896
	goto eD
eJ:
	jB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jB {
		aF = au
		aG = bZ
		goto ai
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jC
	if jC != 0 {
		aF = au
		aG = bZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aF = au
	aG = bZ
	goto ai
es:
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6
	jV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jV {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = jV + 1
eK:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a7
	if a7 == 0 {
		ad = 0
		p = a6
		goto ax
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jW {
		ad = a7
		p = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = jW + 1
	ad = a7
	p = a6
	goto ax
et:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto eL
	}
	q9 = m.G11
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, jZ, ra)
	a = m.M
	if rb == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eL:
	j0 = Fn7969(m, eN)
	a = m.M
	if j0 == 0 {
		goto bC
	}
	ae = j0
	goto bD
eu:
	rf = m.Env.PyObject_GetAttr(m, ae, j1)
	a = m.M
	v = rf
	goto ev
ew:
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bI:
	if p == v {
		c7 = 1
		goto ay
	}
	rg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+84))
	if -1 < rh {
		goto az
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ri&64 == 0 {
		goto az
	}
	rj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(rj)+84))
	if -1 < j5 {
		goto bJ
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rk&64 == 0 {
		goto bJ
	}
	j6 = 1
	if p == v {
		b1 = j6
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eO == 0 {
		goto eM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if 1 <= j7 {
		goto eN
	}
	kb = 0
eO:
	c7 = kb
ay:
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto bK
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	if av == 0 {
		goto bL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if rt == ad {
		goto bL
	}
	ru = m.Env.PyException_SetTraceback(m, av, ad)
	a = m.M
bL:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = av
	if c8 == 0 {
		goto aA
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kl {
		goto aA
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = km
	if km != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	if p == 0 {
		goto aB
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aB
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if ad == 0 {
		goto aC
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto aC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	if c7 != 0 {
		goto eP
	}
	cb = c9
	cc = 1510
	goto p
az:
	rs = m.Env.PyErr_GivenExceptionMatches(m, p, v)
	a = m.M
	c7 = rs
	goto ay
bJ:
	if j5&67108864 == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= eS {
		goto eQ
	}
	eY = 0
bM:
	c7 = eY
	goto ay
q:
	kb = b1
	goto eO
eM:
	eR = p
eR:
	if eR == 0 {
		goto eS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eR)+128))
	if ka != v {
		eR = ka
		goto eR
	}
	b1 = j6
	goto q
eN:
	eP = eO + 16
	eQ = j7 + -1
eT:
	j8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	j9 = base.B2i32(j8 == v)
	if j8 == v {
		b1 = j9
		goto q
	}
	if eQ != 0 {
		eP = eP + 4
		eQ = eQ + -1
		goto eT
	}
	b1 = j9
	goto q
eS:
	rl = m.G14
	b1 = base.B2i32(v == rl)
	goto q
eQ:
	eT = v + 16
	kc = eS
eU:
	rm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if p == rm {
		goto eV
	}
	kd = kc + -1
	if kd != 0 {
		eT = eT + 4
		kc = kd
		goto eU
	}
	eU = 0
eW:
	a8 = *(*int32)(unsafe.Add(a, uint32(v+16+eU<<2)))
	rn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto r
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if rp&64 == 0 {
		goto r
	}
	c6 = 1
	if p == a8 {
		b2 = c6
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eV == 0 {
		goto eX
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if ke < 1 {
		goto r
	}
	eW = eV + 16
	kf = ke
eY:
	rq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if rq == a8 {
		b2 = c6
		goto s
	}
	kg = kf + -1
	if kg == 0 {
		goto r
	}
	eW = eW + 4
	kf = kg
	goto eY
eV:
	eY = 1
	goto bM
s:
	eY = b2
	goto bM
eZ:
	b2 = 0
	goto s
r:
	ki = eU + 1
	if ki != eS {
		eU = ki
		goto eW
	}
	goto eZ
eX:
	eX = p
e0:
	if eX == 0 {
		goto e1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eX)+128))
	if kh != a8 {
		eX = kh
		goto e0
	}
	b2 = c6
	goto s
e1:
	rr = m.G14
	if a8 == rr {
		b2 = c6
		goto s
	}
	goto r
eP:
	kr = m.G1
	Fn7966(m, kr+9120, 1510, kr+1698)
	a = m.M
	Fn8126(m, as, b+224, b+244, b+228)
	a = m.M
	da = 0
	a9 = 1512
	w = Fn8133(m, e, da, da)
	a = m.M
	if w == da {
		cb = da
		cc = a9
		goto p
	}
	ks = 0
	rv = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[43])))
	if w == kt {
		db = ks
		goto aD
	}
	rw = m.G5
	if w == rw {
		goto bN
	}
	rx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ry = m.G17
	if rx != ry {
		goto e2
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rz != 1 {
		goto bN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eZ = b3 & 32
	ku = int32(uint32(b3)>>2) & 7
	if ku == 1 {
		goto e3
	}
	if ku != 2 {
		goto e4
	}
	if eZ == 0 {
		goto e5
	}
	if b3&64 != 0 {
		goto e6
	}
	kv = 28
e7:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(w+kv))))
	b4 = rA
x:
	if b4 == 92 {
		db = ks
		goto aD
	}
bN:
	db = 1
aD:
	kB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kB {
		goto bO
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kC
	if kC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bO:
	if db == 0 {
		goto bP
	}
	b5 = 0
	aw = Fn8133(m, e, b5, b5)
	a = m.M
	if aw != 0 {
		goto e8
	}
	W = 0
	X = a9
	Y = b5
	goto f
e2:
	kz = 0
	rI = m.Env.PyObject_RichCompare(m, w, kt, int32(3))
	a = m.M
	kA = Fn8148(m, rI)
	a = m.M
	if kz <= kA {
		db = kA
		goto aD
	}
	W = w
	X = a9
	Y = kz
	goto f
e4:
	if eZ == 0 {
		goto e9
	}
	if b3&64 != 0 {
		goto fa
	}
	kx = 28
fb:
	ky = w + kx
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(ky)))
	b4 = rH
	goto x
e5:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(rE))))
	b4 = rF
	goto x
e3:
	if eZ == 0 {
		goto fd
	}
	if b3&64 != 0 {
		goto fe
	}
	kw = 28
ff:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(w+kw))))
	b4 = rB
	goto x
e6:
	kv = 20
	goto e7
fd:
	rC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC))))
	b4 = rD
	goto x
fe:
	kw = 20
	goto ff
e9:
	rG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ky = rG
	goto fc
fa:
	kx = 20
	goto fb
bP:
	kM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[14])))
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[44])))
	rT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rS, e1, rT)
	a = m.M
	if b7 == 0 {
		goto fg
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kN {
		af = b7
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kN + 1
	af = b7
bQ:
	rX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rY = m.G43
	if rX == rY {
		goto fh
	}
	ax = 0
	dd = -2147483648
	aI = af
	de = a0
aE:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	ca = Fn7958(m, aI, de, dd)
	a = m.M
	if ax == kU {
		goto aF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	kX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kX {
		goto bR
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kY
	if kY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	if ca == 0 {
		goto as
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df == 0 {
		goto aG
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg == k1 {
		goto aH
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k2 {
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k3
	if k3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k4
	dh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dh == k4 {
		goto aI
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto aI
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	k7 = *(*int32)(unsafe.Add(a, uint32(as)+92))
	di = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = aE
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k8
	if di == k8 {
		goto aJ
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < k9 {
		goto aJ
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = la
	if la != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aJ:
	if F == 0 {
		goto aK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lb {
		goto aK
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lc
	if lc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if N != 0 {
		goto fi
	}
	U = ca
	V = e
	goto i
e8:
	kD = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[14])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[17])))
	rK = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, rJ, e0, rK)
	a = m.M
	if b6 == 0 {
		goto fj
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kE {
		aH = b6
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kE + 1
	aH = b6
bS:
	kH = m.Env.PySequence_Contains(m, aH, aw)
	a = m.M
	if 0 <= kH {
		goto fk
	}
	W = aw
	X = a9
	Y = aH
	goto f
fj:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto fl
	}
	rL = m.G11
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_GivenExceptionMatches(m, kF, rM)
	a = m.M
	if rN == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	kG = Fn7969(m, e0)
	a = m.M
	if kG == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	aH = kG
	goto bS
fk:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kI {
		goto bT
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kJ
	if kJ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bT:
	kK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kK {
		goto bU
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL
	if kL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if kH != 1 {
		goto bP
	}
	rO = m.Env.PyThreadState_Get(m)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn7991(m, rO, rP, rQ, rR)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc
	cb = dc
	cc = 1513
	goto p
fg:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto fm
	}
	rU = m.G11
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, kO, rV)
	a = m.M
	if rW == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	kP = Fn7969(m, e1)
	a = m.M
	if kP == 0 {
		goto as
	}
	af = kP
	goto bQ
fh:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kQ {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = kQ + 1
fn:
	kR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = kR + 1
fo:
	e2 = 1
	e3 = b + 248
	kS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kS {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kT
	if kT != 0 {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ax = b9
	dd = e2
	aI = b8
	de = e3
	goto aE
fi:
	ld = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(ld <= 1073741823) {
		U = ca
		V = e
		goto i
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = le
	if le != 0 {
		U = ca
		V = e
		goto i
	}
	lf = ca
	lg = e
	goto bB
be:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = m.G20
	if r9 != sa {
		goto fp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW <= dq {
		goto bV
	}
	if dq <= lW>>1 {
		goto bV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lX {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lX + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq + 1
	sb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sb+dq<<2))) = d
y:
	sf = m.G31
	if i == sf {
		goto bW
	}
	sg = m.G30
	if i == sg {
		goto bW
	}
	sh = m.G5
	if i != sh {
		goto fr
	}
bW:
	si = m.G31
	l4 = base.B2i32(i == si)
fs:
	if l4 != 0 {
		goto ft
	}
	nZ = 0
fu:
	bp = i
	fu = nZ
fv:
	dE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	if dE != 0 {
		goto fw
	}
	q = d
	r = bp
	k = 0
	s = c
	t = f
	u = fu
	y = 1527
	l = 0
	goto b
dt:
	lT = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[45])))
	r8 = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, d, r7, dp)
	a = m.M
	if r8 < lT {
		g = lT
		h = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	lU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lU {
		goto bX
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lV
	if lV != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	goto be
bY:
	g = n2
	h = 1517
	goto a
fp:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	e7 = 0
	dr = m.Env.PyObject_VectorcallMethod(m, se, b+248, int32(-2147483646), e7)
	a = m.M
	if dr == e7 {
		n2 = e7
		goto bY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lZ {
		goto y
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l1
	if l1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto y
bV:
	lY = 0
	sc = m.Env.PyList_Append(m, c, d)
	a = m.M
	if lY <= sc {
		goto y
	}
	n2 = lY
	goto bY
fr:
	l2 = 0
	l3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l2 <= l3 {
		l4 = l3
		goto fs
	}
	g = l2
	h = 1518
	goto a
ft:
	ds = 0
	x = Fn8133(m, i, ds, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	bd = 1518
	if x == ds {
		g = ds
		h = bd
		goto a
	}
	sj = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[43])))
	if x != l5 {
		goto fx
	}
	be = 1
t:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < md {
		goto bZ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	if me != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bZ:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fa
	if be != 0 {
		goto b0
	}
	fb = 0
	bf = Fn8133(m, i, fb, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	if bf == fb {
		g = fa
		h = bd
		goto a
	}
	mf = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[14])))
	fc = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[17])))
	sy = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sx, fc, sy)
	a = m.M
	if cf == 0 {
		goto fy
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mg {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mg + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = cf
fA:
	mj = 0
	mk = m.Env.PySequence_Contains(m, cg, bf)
	a = m.M
	if mj <= mk {
		goto fB
	}
	ml = 0
	q = d
	r = i
	k = ml
	s = c
	t = f
	u = mj
	y = bd
	l = ml
	goto b
fx:
	e8 = 0
	sk = m.G5
	if x == sk {
		be = e8
		goto t
	}
	sl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sm = m.G17
	if sl != sm {
		goto fC
	}
	sn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sn != 1 {
		be = e8
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = cd & 32
	l6 = int32(uint32(cd)>>2) & 7
	if l6 == 1 {
		goto fD
	}
	if l6 != 2 {
		goto fE
	}
	if e9 == 0 {
		goto fF
	}
	if cd&64 != 0 {
		goto fG
	}
	l7 = 28
fH:
	so = int32(*(*uint16)(unsafe.Add(a, uint32(x+l7))))
	ce = so
z:
	if ce != 92 {
		be = e8
		goto t
	}
	be = 1
	goto t
fC:
	mb = 0
	sw = m.Env.PyObject_RichCompare(m, x, l5, int32(2))
	a = m.M
	mc = Fn8148(m, sw)
	a = m.M
	if mc < mb {
		g = mb
		h = bd
		goto a
	}
	be = mc
	goto t
fE:
	if e9 == 0 {
		goto fI
	}
	if cd&64 != 0 {
		goto fJ
	}
	l9 = 28
fK:
	ma = x + l9
fL:
	sv = *(*int32)(unsafe.Add(a, uint32(ma)))
	ce = sv
	goto z
fF:
	ss = *(*int32)(unsafe.Add(a, uint32(x)+28))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ss))))
	ce = st
	goto z
fD:
	if e9 == 0 {
		goto fM
	}
	if cd&64 != 0 {
		goto fN
	}
	l8 = 28
fO:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(x+l8))))
	ce = sp
	goto z
fG:
	l7 = 20
	goto fH
fM:
	sq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq))))
	ce = sr
	goto z
fN:
	l8 = 20
	goto fO
fI:
	su = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ma = su
	goto fL
fJ:
	l9 = 20
	goto fK
b0:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mr
	ms = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[14])))
	fe = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[46])))
	sD = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, sC, fe, sD)
	a = m.M
	if dt == mr {
		goto fP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
fR:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = m.G17
	if sH != sI {
		goto fS
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mx {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mx + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	my = c
fU:
	bg = m.Env.PyNumber_Add(m, my, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bg
	ag = 1519
	if bg != 0 {
		goto fV
	}
	g = 0
	h = ag
	goto a
fy:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto b1
	}
	sz = m.G11
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, mh, sA)
	a = m.M
	if sB != 0 {
		goto fW
	}
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mi
	g = mi
	h = bd
	goto a
b1:
	fd = Fn7969(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fd
	if fd == 0 {
		g = fa
		h = bd
		goto a
	}
	cg = fd
	goto fA
fW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fB:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto b2
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b2:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mp {
		goto b3
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mq
	if mq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if mk != 0 {
		nZ = mo
		goto fu
	}
	goto b0
b4:
	g = 0
	h = 1519
	goto a
fP:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto b5
	}
	sE = m.G11
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = m.Env.PyErr_GivenExceptionMatches(m, mu, sF)
	a = m.M
	if sG != 0 {
		goto fX
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mv
	g = mv
	h = 1519
	goto a
b5:
	mw = Fn7969(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mw
	if mw == 0 {
		goto b4
	}
	goto fR
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
fS:
	ff = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	if ff == 0 {
		goto b4
	}
	my = ff
	goto fU
fV:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mz = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mz {
		goto b6
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mA
	if mA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sK = m.G43
	if sJ == sK {
		goto fY
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mF = -2147483647
	bh = sL
	ch = aJ
	mG = a0
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	C = Fn7958(m, ch, mG, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	if bh == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto b8
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mM
	if mM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b8:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ci
	if C == ci {
		g = ci
		h = ag
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	sM = m.G21
	if mN == sM {
		goto f0
	}
	sN = m.G20
	if mN != sN {
		goto f1
	}
	mO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mO != 2 {
		cj = mO
		goto b9
	}
	mP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		mR = mP
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mQ + 1
	sO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mR = sO
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mS {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mS + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dx
	cm = dx
	cn = dw
ca:
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	if mY <= 1073741823 {
		goto f4
	}
	D = cm
	cp = b + 232
	j = cn
A:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nh {
		goto cb
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ni
	if ni != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cb:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	s3 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[28])))
	s4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if nl == nj {
		goto f5
	}
	s5 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, j, nk)
	a = m.M
	aK = s5
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	nm = 1520
	if aK == 0 {
		ft = nm
		goto aM
	}
	nn = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[47])))
	no = Fn8147(m, aK, s8)
	a = m.M
	if nn <= no {
		goto f7
	}
	q = d
	r = D
	k = nn
	s = c
	t = f
	u = j
	y = nm
	l = 0
	goto b
fY:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
f8:
	mC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mC {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mC + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mD {
		goto cc
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mE
	if mE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cc:
	mF = 2
	bh = du
	ch = dv
	mG = b + 248
	goto fZ
cd:
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	D = nd
	cp = ne
	j = nf
	goto A
f4:
	na = mY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = na
	nb = b + 232
	if na != 0 {
		D = cm
		cp = nb
		j = cn
		goto A
	}
	nc = C
	nd = cm
	ne = nb
	nf = cn
	goto cd
f1:
	P = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	if P == 0 {
		g = ci
		h = ag
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mZ {
		goto ce
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ce:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fi
	sW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(sW)+112))
	bi = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == fi {
		m1 = fi
		goto ga
	}
	co = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	if co != 0 {
		goto gb
	}
	m1 = 1
ga:
	m2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	sX = Fn8220(m)
	a = m.M
	if sX != 0 {
		g = fk
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m4 = m.G1
	if bi != 0 {
		goto gc
	}
	m5 = 24710
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4 + m5
	sY = m.G25
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, m4+49421, b+48)
	a = m.M
	g = fk
	h = ag
	goto a
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
	mW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mW {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mW + 1
gf:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cl
	mX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mX {
		cm = cl
		cn = ck
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mX + 1
	cm = cl
	cn = ck
	goto ca
b9:
	if cj < 3 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sP = m.G1
	sQ = m.G25
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_Format(m, sR, sP+98363, b+16)
	a = m.M
	g = ci
	h = ag
	goto a
f0:
	mT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mT == 2 {
		goto ge
	}
	cj = mT
	goto b9
gg:
	fh = 0
	if cj < fh {
		g = fh
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	mU = m.G1
	if cj == 1 {
		goto gh
	}
	mV = 24710
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mU + mV
	sT = m.G25
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_Format(m, sU, mU+49421, b+32)
	a = m.M
	g = fh
	h = ag
	goto a
gh:
	mV = 98896
	goto gi
gb:
	m6 = 0
	s1 = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	s2 = Fn8223(m, s1, 2)
	a = m.M
	if s2 < m6 {
		g = m6
		h = ag
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if m7 <= 1073741823 {
		goto gj
	}
	D = co
	cp = b + 236
	j = bi
	goto A
gc:
	m5 = 98896
	goto gd
gj:
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m8
	m9 = b + 236
	if m8 == 0 {
		nc = P
		nd = co
		ne = m9
		nf = bi
		goto cd
	}
	D = co
	cp = m9
	j = bi
	goto A
f5:
	s6 = m.Env.PyObject_GetAttr(m, j, nk)
	a = m.M
	aK = s6
	goto f6
aM:
	nY = 0
	q = d
	r = D
	k = nY
	s = c
	t = f
	u = j
	y = ft
	l = nY
	goto b
f7:
	np = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < np {
		goto cg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nq
	if nq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nr
	s9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[20])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if no == nr {
		goto gk
	}
	if dz == 0 {
		goto gl
	}
	tb = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aL = tb
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	cq = 1521
	if aL == 0 {
		ft = cq
		goto aM
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[21])))
	ay = Fn7955(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ay
	if ay != 0 {
		goto gn
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
u:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	tB = Fn8201(m, c, cv, j, cv)
	a = m.M
	if cv <= tB {
		bp = D
		fu = j
		goto fv
	}
	q = d
	r = D
	k = cv
	s = c
	t = f
	u = j
	y = 1526
	l = 0
	goto b
ch:
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	cu = nX
	goto u
gk:
	if dz == 0 {
		goto gp
	}
	to = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aN = to
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aN
	cs = 1524
	if aN == 0 {
		ft = cs
		goto aM
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[21])))
	az = Fn7955(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	if az != 0 {
		goto gr
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gl:
	tc = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aL = tc
	goto gm
gn:
	tf = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[25])))
	tg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(tg)+72))
	if nt == 0 {
		goto gs
	}
	th = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, ay, ns)
	a = m.M
	Z = th
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	if Z != 0 {
		goto gu
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gs:
	ti = m.Env.PyObject_GetAttr(m, ay, ns)
	a = m.M
	Z = ti
	goto gt
gu:
	nu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nu {
		goto ci
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nv
	if nv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G43
	if tj == tk {
		goto gv
	}
	dA = -2147483647
	aM = Z
	dB = a0
	cr = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cr
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tm
	bl = Fn7958(m, aM, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	Fn7932(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nA {
		goto cj
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nB
	if nB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	if bl != 0 {
		goto gw
	}
	q = d
	r = D
	k = fo
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gv:
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nw + 1
gx:
	nx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nx {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = nx + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bk
	fm = 2
	fn = b + 248
	ny = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ny {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nz
	if nz != 0 {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dA = fm
	aM = bk
	dB = fn
	cr = bj
	goto aN
gw:
	tn = Fn8211(m, aL, bl)
	a = m.M
	if tn == -1 {
		q = d
		r = D
		k = fo
		s = c
		t = f
		u = j
		y = cq
		l = 0
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto ck
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if !(nE <= 1073741823) {
		cu = b + 244
		goto u
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nF
	nG = b + 244
	if nF == 0 {
		nW = bl
		nX = nG
		goto ch
	}
	cu = nG
	goto u
gp:
	tp = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aN = tp
	goto gq
gr:
	ts = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[22])))
	tt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(tt)+72))
	if nI == 0 {
		goto gz
	}
	tu = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, az, nH)
	a = m.M
	aa = tu
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto gB
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gz:
	tv = m.Env.PyObject_GetAttr(m, az, nH)
	a = m.M
	aa = tv
	goto gA
gB:
	nJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nJ {
		goto cl
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nK
	if nK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tx = m.G43
	if tw == tx {
		goto gC
	}
	dC = -2147483647
	aO = aa
	dD = a0
	ct = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tz
	bo = Fn7958(m, aO, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn7932(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nP {
		goto cm
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nQ
	if nQ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fs
	if bo != 0 {
		goto gD
	}
	q = d
	r = D
	k = fs
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gC:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = nL + 1
gE:
	nM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = nM + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	fq = 2
	fr = b + 248
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	dC = fq
	aO = bn
	dD = fr
	ct = bm
	goto aO
gD:
	tA = Fn8211(m, aN, bo)
	a = m.M
	if tA == -1 {
		q = d
		r = D
		k = fs
		s = c
		t = f
		u = j
		y = cs
		l = 0
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nR {
		goto cn
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nS
	if nS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(nT <= 1073741823) {
		cu = b + 232
		goto u
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nU
	nV = b + 232
	if nU != 0 {
		cu = nV
		goto u
	}
	nW = bo
	nX = nV
	goto ch
fw:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n0 + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = c
	n1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < n1 {
		fv = dE
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = n1 + 1
	tC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fv = tC
gH:
	*(*int32)(unsafe.Add(a, uint32(fv)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dS = fv
	dT = d
	dU = bp
	dV = c
	dW = f
	dX = fu
	goto cv
}
func Fn8330(m *base.Module, l0 int32) int32 {
	a := m.M
	var oD, b, fu, fv, fw, oE, dD, oF, bw, fx, fy, oG, oH, oI, fz, dE int32
	var aw, oJ, oK, cB, cC, fA, fB, fC, fD, bx, bg, fE, fF, fG, c, fH int32
	var fI, fJ, fK, fL, dF, ax, aS, cD, f, r, y, z, oL, oM, oN, oO int32
	var fM, fN, cE, fO, ah, oP, dG, aT, oQ, fP, dH, fQ, dI, fR, oR, ay int32
	var n, s, fS, fT, oS, dJ, oT, by, fU, fV, oU, oV, oW, fW, dK, fX int32
	var fY, az, oX, oY, cF, cG, fZ, f0, f1, f2, bz, bh, f3, f4, t, f5 int32
	var f6, f7, f8, bA, cH, f9, oZ, o0, ga, gb, cI, gc, o1, gd, dL, ge int32
	var gf, bB, o2, o3, o4, o5, dM, gg, gh, o6, o7, o8, bC, gi, dN, gj int32
	var dO, gk, gl, D, gm, gn, dP, o9, dQ, bi, gp, gq, gr, gs, gt, pa int32
	var gu, gv, pb, pc, pd, pe, pf, gw, gx, A, gy, gz, bD, gA, gB, pg int32
	var ph, gC, cJ, gD, pi, gE, pj, pk, pl, dR, cK, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, bE, B, U, aA, u, cL, gO, gP, cM, gQ, gR, cN int32
	var gS, gT, gU, gV, aB, dS, gW, bj, gX, bk, gY, ai, j, gZ, pm, dT int32
	var pn, bF, g0, g1, po, pp, pq, g2, aj, pr, g3, ps, g4, pt, pu, o int32
	var g5, g6, pv, pw, px, py, g7, pz, g8, dU, g9, dV, dW, ha, hb, dX int32
	var hc, pA, bG, hd, dY, dZ, he, pB, hf, d0, bl, pC, pD, pE, cO, d1 int32
	var hg, d2, hh, pF, hi, d3, hj, pG, hk, bH, d4, pH, cP, hl, hm, pI int32
	var pJ, cQ, hn, ho, hp, hq, hr, hs, bI, ht, pK, hu, pL, hv, hw, pM int32
	var bJ, d5, aU, hx, pN, d6, pO, bK, hy, hz, pP, pQ, pR, pS, pT, hA int32
	var aV, hB, hC, pU, hD, hE, hF, hG, hH, pV, hI, pW, d7, pX, bL, hJ int32
	var hK, pY, pZ, p0, p1, p2, hL, ak, p3, p4, d8, d9, hM, hN, hO, hP int32
	var hQ, bm, bM, hR, h, hS, hT, hU, hV, p5, cR, aC, hW, p6, p7, hX int32
	var hY, cS, hZ, p8, h0, ea, h1, h2, bN, p9, qa, qb, qc, qd, eb, qe int32
	var h3, h4, qf, qg, qh, qi, cT, h5, ec, h6, h7, ed, h8, bO, bP, h9 int32
	var ia, qj, E, bQ, bR, bS, bT, ee, ib, ic, qk, ef, aD, bU, id, ql int32
	var qm, qn, ie, ig, ih, ii, ij, aW, aX, qo, ik, qp, il, qq, im, in int32
	var k, d, qr, qs, qt, qu, io, ip, iq, qv, qw, ir, cU, is, qx, it int32
	var qy, qz, qA, eg, cV, iu, iv, iw, eh, ix, iy, ei, iz, iA, ej, iB int32
	var iC, iD, cW, iE, iF, iG, iH, iI, iJ, iK, bn, iL, p, iM, qB, iN int32
	var qC, qD, qE, qF, bV, ek, iO, iP, qG, iQ, qH, qI, qJ, qK, qL, iR int32
	var qM, iS, qN, bW, iT, qO, iU, cX, iV, iW, qP, qQ, qR, iX, cY, iY int32
	var qS, iZ, qT, qU, qV, el, cZ, i0, i1, qW, i2, qX, i3, qY, qZ, v int32
	var bX, i4, q0, em, q1, bY, i5, i6, q2, q3, q4, i7, al, q5, i8, q6 int32
	var i9, q7, q8, am, ja, jb, q9, ra, en, eo, jc, jd, je, jf, bZ, bo int32
	var jg, jh, rb, rc, V, ji, jj, jk, jl, rd, re, jm, c0, jn, rf, jo int32
	var rg, rh, ri, jp, c1, jq, jr, js, jt, ju, jv, jw, jx, jy, rj, ep int32
	var rk, b0, jz, jA, rl, rm, rn, jB, an, ro, rp, eq, er, jC, jD, jE int32
	var jF, bp, b1, jG, jH, w, jI, jJ, jK, jL, F, b2, jM, rq, rr, jN int32
	var jO, c2, jP, rs, jQ, es, jR, jS, b3, rt, ru, rv, rw, et, jT, jU int32
	var rx, ry, rz, c3, jV, eu, jW, ev, jX, jY, b4, b5, jZ, j0, G, c4 int32
	var ew, j1, j2, rA, ex, aE, b6, j3, rB, rC, j4, j5, j6, j7, j8, H int32
	var g, j9, ka, kb, kc, rD, rE, rF, rG, kd, ke, kf, ey, aF, kg, rH int32
	var kh, ki, kj, rI, rJ, rK, rL, rM, kk, rN, rO, rP, kl, km, rQ, rR int32
	var kn, c5, ko, rS, kp, rT, rU, rV, ez, c6, kq, kr, rW, ks, rX, kt int32
	var rY, rZ, L, ku, r0, eA, r1, b7, kv, kw, r2, r3, r4, kx, ao, r5 int32
	var ky, r6, kz, r7, r8, N, kA, kB, kC, r9, bq, kD, sa, sb, aG, kE int32
	var kF, kG, kH, sc, sd, kI, se, sf, sg, sh, si, sj, eB, eC, kJ, kK int32
	var kL, kM, br, kN, kO, b8, bs, kP, kQ, kR, kS, kT, kU, eD, sk, kV int32
	var kW, kX, kY, kZ, k0, k1, k2, aH, aI, c7, k3, k4, k5, c8, k6, k7 int32
	var k8, c9, k9, la, lb, da, lc, ld, le, lf, lg, lh, li, eE, db, dc int32
	var dd, de, lj, lk, ll, lm, eF, eG, eH, eI, ln, lo, lp, eJ, sl, lq int32
	var lr, sm, sn, so, ls, lt, lu, lv, lw, lx, eK, eL, eM, eN, eO, eP int32
	var ly, sp, lz, df, dg, eQ, eR, eS, lA, lB, lC, lD, lE, b9, ca, cb int32
	var cc, cd, ce, lF, lG, lH, sq, eT, sr, eU, lI, lJ, ss, st, su, eV int32
	var sv, lK, lL, eW, cf, cg, ch, dh, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, lM, di, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, l, C, I, sw, sx, sy, sz, lW, lX, lY, dj, q, lZ int32
	var l1, sA, l2, sB, sC, sD, sE, ci, eX, l3, l4, sF, l5, sG, sH, sI int32
	var sJ, sK, l6, sL, l7, sM, cj, l8, sN, l9, ck, ma, mb, mc, e, md int32
	var me, mf, mg, mh, mi, sO, mj, sP, sQ, mk, eY, ml, mm, sR, eZ, sS int32
	var cl, mn, mo, sT, sU, sV, mp, e0, aJ, sW, sX, dk, dl, mq, mr, ms int32
	var mt, mu, cm, bt, mv, x, mw, mx, my, mz, cn, aK, mA, sY, sZ, mB int32
	var mC, dm, mD, s0, mE, e1, mF, mG, co, s1, s2, s3, s4, e2, mH, mI int32
	var s5, s6, s7, cp, mJ, e3, mK, e4, mL, mM, J, mN, mO, e5, s8, e6 int32
	var bu, mP, mQ, mR, mS, mT, s9, mU, mV, ta, tb, tc, mW, td, te, e7 int32
	var mX, mY, K, mZ, m0, be, m1, m2, m3, tf, tg, cq, m4, m5, aL, m6 int32
	var m7, th, m8, ti, m9, tj, tk, e8, na, nb, tl, e9, tm, cr, nc, nd int32
	var tn, to, tp, ne, ap, tq, nf, tr, ng, ts, tt, O, fa, nh, ni, tu int32
	var bv, nj, tv, tw, aM, nk, nl, nm, fb, nn, tx, ty, no, tz, tA, tB int32
	var tC, np, tD, tE, dn, fc, nq, nr, ns, nt, nu, nv, cs, nw, tF, do int32
	var nx, ny, nz, nA, nB, nC, aq, W, tG, tH, nD, dp, nE, tI, nF, tJ int32
	var tK, tL, fd, dq, nG, nH, nI, nJ, nK, nL, ct, X, Y, dr, ds, dt int32
	var du, fe, ff, fg, fh, fi, fj, fk, i, Z, aa, tM, tN, tO, tP, nM int32
	var nN, nO, nP, tQ, fl, tR, cu, nQ, nR, tS, tT, tU, nS, fm, bf, tV int32
	var nT, tW, nU, tX, tY, nV, fn, tZ, t0, t1, t2, nW, fo, fp, ar, nX int32
	var nY, t3, t4, nZ, dv, n0, t5, n1, t6, t7, t8, fq, dw, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, t9, ua, ub, uc, ud, oa, ue, uf, fr, ob, oc int32
	var fs, ab, ac, ad, ae, af, dx, as, P, at, Q, ag, R, aN, S, T int32
	var au, av, dy, od, oe, dz, of, og, dA, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, ft, ug, cv, cw, cx, dB, dC, cy, cz, ou int32
	var aO, cA, aP, aQ, aR, ov, ow, ox, oy, oz, oA, oB, oC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o5, o8, pd, pJ, qc, qh, rw, rz, rM, sh, so, su, s4, s7, tc, tC
	_ = ud
	oD = m.G0
	b = oD - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu + 1
cH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[14])))
	dD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[50])))
	oF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oE, dD, oF)
	a = m.M
	if bw == fv {
		goto cI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fx + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bw
	aw = bw
cK:
	oJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oK = m.G43
	if oJ == oK {
		goto cL
	}
	bx = aw
	bg = 0
	fE = b + 268
	fF = -2147483648
cM:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bg
	c = Fn7958(m, bx, fE, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	if bg == fG {
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if c != 0 {
		goto cN
	}
	dF = fJ
aP:
	ax = 0
	as = l0
	P = ax
	at = ax
	Q = dF
	ag = ax
	R = ax
	aN = 2648
	S = ax
	T = ax
	au = ax
	av = ax
c:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dy == 0 {
		goto J
	}
	od = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < od {
		goto J
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oe
	if oe != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
J:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dz == 0 {
		goto K
	}
	of = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < of {
		goto K
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = og
	if og != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dA == 0 {
		goto L
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < oh {
		goto L
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = oi
	if oi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
L:
	if P == 0 {
		goto M
	}
	oj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oj {
		goto M
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ok
	if ok != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if R == 0 {
		goto N
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ol {
		goto N
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = om
	if om != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if T == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	op = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < op {
		goto P
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = oq
	if oq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	or = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < or {
		goto Q
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = os
	if os != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	ot = m.G1
	Fn7966(m, ot+19696, aN, ot+1698)
	a = m.M
	ft = 0
	if ag == ft {
		aO = as
		cA = ft
		aP = at
		aQ = au
		aR = av
		goto r
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ag)))
	cv = as
	cw = ft
	cx = at
	dB = ag
	dC = ug
	cy = au
	cz = av
aQ:
	if 1073741823 < dC {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	ou = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ou
	if ou != 0 {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aO = cv
	cA = cw
	aP = cx
	aQ = cy
	aR = cz
r:
	if aR == 0 {
		goto R
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ov {
		goto R
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ow
	if ow != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	if aQ == 0 {
		goto S
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ox {
		goto S
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oy
	if oy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	if aP == 0 {
		goto T
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oz {
		goto T
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oA
	if oA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if aO == 0 {
		goto U
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oB {
		goto U
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oC
	if oC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	m.G0 = b + 272
	return cA
cN:
	aS = b + 268
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cD
	f = l0
	r = cD
	y = cD
	z = cD
aR:
	oL = m.G31
	if f == oL {
		goto aS
	}
	oM = m.G30
	if f == oM {
		goto aS
	}
	oN = m.G5
	if f != oN {
		goto cO
	}
aS:
	oO = m.G31
	fO = base.B2i32(f == oO)
cP:
	if fO == 0 {
		goto cQ
	}
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dG = oP
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aT == 0 {
		goto cS
	}
	oQ = m.G5
	if aT != oQ {
		goto cT
	}
cS:
	fP = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if fP != 0 {
		dG = fP
		goto cR
	}
	dH = 0
	ay = dH
	n = dH
	s = dH
cU:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fS
	fT = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[14])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[51])))
	oT = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oS, dJ, oT)
	a = m.M
	if by == fS {
		goto cV
	}
	fU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fU {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fU + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	az = by
cX:
	oX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	oY = m.G43
	if oX == oY {
		goto cY
	}
	bz = az
	bh = 0
	f3 = -2147483647
	f4 = aS
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bh
	t = Fn7958(m, bz, f4, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	if bh == 0 {
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f5 {
		goto V
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f6
	if f6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aT:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cH = 2651
	if t == bA {
		bE = bA
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oZ = m.G21
	if f9 == oZ {
		goto c0
	}
	o0 = m.G20
	if f9 != o0 {
		goto c1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ga != 2 {
		bB = ga
		goto aU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gc {
		gd = gb
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gc + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gd = o1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	dL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ge {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ge + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dO = cI
aV:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto aW
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	A = dO
W:
	if y == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gA {
		goto aX
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gB
	if gB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = m.G20
	if pg != ph {
		goto c4
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC <= cJ {
		goto aY
	}
	if cJ <= gC>>1 {
		goto aY
	}
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cJ + 1
	pi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pi+cJ<<2))) = A
s:
	if n == 0 {
		goto Y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto Y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if ay == 0 {
		goto Z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gJ {
		goto Z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK
	if gK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	if s == 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gL {
		l = bD
		C = r
		I = A
		goto e
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gM
	if gM != 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	lT = bD
	lU = r
	lV = A
c6:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = lT
	C = lU
	I = lV
e:
	sw = m.G31
	if l == sw {
		goto aZ
	}
	sx = m.G30
	if l == sx {
		goto aZ
	}
	sy = m.G5
	if l != sy {
		goto c7
	}
aZ:
	sz = m.G31
	lY = base.B2i32(l == sz)
c8:
	if lY == 0 {
		goto a0
	}
	dj = 0
	q = Fn8133(m, l, dj, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	lZ = 2672
	if q == dj {
		ds = dj
		dt = lZ
		goto aa
	}
	l1 = 0
	sA = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[52])))
	if q == l2 {
		ck = l1
		goto t
	}
	sB = m.G5
	if q != sB {
		goto c9
	}
	ck = 1
t:
	ma = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ma {
		goto a1
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mb
	if mb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mc
	if ck == mc {
		goto a0
	}
	e = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	if e != 0 {
		goto da
	}
	ds = 0
	dt = 2675
aa:
	du = 0
	fe = du
	ff = z
	fg = ds
	fh = du
	fi = dt
	fj = du
	fk = du
a2:
	as = l
	P = fe
	at = ff
	Q = fg
	ag = c
	R = fh
	aN = fi
	S = fj
	T = fk
	au = C
	av = I
	goto c
cI:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto a3
	}
	oG = m.G11
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_GivenExceptionMatches(m, fy, oH)
	a = m.M
	if oI != 0 {
		goto db
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fz
	dF = fz
	goto aP
a3:
	dE = Fn7969(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dE
	if dE != 0 {
		aw = dE
		goto cK
	}
	dF = 0
	goto aP
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cL:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	bx = cC
	bg = cB
	fE = b + 264
	fF = 1
	goto cM
a:
	dx = 0
	as = ab
	P = dx
	at = ac
	Q = ad
	ag = c
	R = dx
	aN = ae
	S = dx
	T = dx
	au = C
	av = af
	goto c
de:
	ab = i
	ac = Z
	ad = fs
	ae = 2683
	af = aa
	goto a
cO:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		fO = fN
		goto cP
	}
	cE = 0
	as = f
	P = cE
	at = z
	Q = fM
	ag = c
	R = cE
	aN = 2649
	S = cE
	T = cE
	au = r
	av = y
	goto c
d:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cL == 0 {
		goto ab
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gO {
		goto ab
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gP
	if gP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cM == 0 {
		goto ac
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gQ {
		goto ac
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR
	if gR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cN == 0 {
		goto ad
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gS {
		goto ad
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gT
	if gT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ad:
	if U == 0 {
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gU {
		goto ae
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gV
	if gV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aB
	if aB != 0 {
		goto df
	}
	gW = 0
	ai = gW
	j = gW
af:
	gZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14])))
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[21])))
	pn = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dT, pn)
	a = m.M
	if bF == 0 {
		goto dg
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g0 {
		aj = bF
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = g0 + 1
	aj = bF
a5:
	pr = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[23])))
	ps = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if g4 == 0 {
		goto dh
	}
	pt = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, aj, g3)
	a = m.M
	o = pt
di:
	if o != 0 {
		goto dj
	}
	bQ = aj
	bR = 0
	bS = 2653
	bT = r
u:
	ee = 0
	aY = bQ
	aZ = bR
	a0 = ee
	a1 = bS
	a2 = ee
	a3 = ee
	a4 = bT
f:
	a5 = B
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = u
g:
	lM = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	di = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = ay
	if di == 0 {
		goto ag
	}
	lN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lN {
		goto ag
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lO
	if lO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ag:
	if n == 0 {
		goto ah
	}
	lP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lP {
		goto ah
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lQ
	if lQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	lR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lR {
		goto ai
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lS
	if lS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	as = a5
	P = a6
	at = z
	Q = a7
	ag = c
	R = a8
	aN = a9
	S = ba
	T = bb
	au = bc
	av = bd
	goto c
cQ:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if fX <= 1073741823 {
		goto dk
	}
	aO = f
	cA = c
	aP = z
	aQ = r
	aR = y
	goto r
cT:
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fQ + 1
dl:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fR {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fR + 1
dm:
	oR = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	ay = aT
	n = dI
	s = oR
	goto cU
cV:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto a6
	}
	oU = m.G11
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, fV, oV)
	a = m.M
	if oW != 0 {
		goto dn
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	B = f
	U = fW
	aA = 2651
	u = y
	goto d
a6:
	dK = Fn7969(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	if dK != 0 {
		az = dK
		goto cX
	}
	B = f
	U = 0
	aA = 2651
	u = y
	goto d
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dk:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	cv = f
	cw = c
	cx = z
	dB = c
	dC = fY
	cy = r
	cz = y
	goto aQ
cY:
	cF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fZ + 1
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f0 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	f1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f1 {
		goto a7
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f2
	if f2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	bz = cG
	bh = cF
	f3 = 2
	f4 = b + 264
	goto cZ
h:
	B = f
	U = bE
	aA = cH
	u = y
	goto d
c1:
	D = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if D == 0 {
		bE = bA
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dP
	o9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o9)+112))
	bi = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bi
	if bi == dP {
		gq = dP
		goto dq
	}
	gp = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gp
	if gp != 0 {
		goto dr
	}
	gq = 1
dq:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto a9
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a9:
	gt = 0
	pa = Fn8220(m)
	a = m.M
	if pa != 0 {
		bE = gt
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gq
	gu = m.G1
	if bi != 0 {
		goto ds
	}
	gv = 24710
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu + gv
	pb = m.G25
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_Format(m, pc, gu+49421, b+240)
	a = m.M
	B = f
	U = gt
	aA = cH
	u = y
	goto d
du:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gi + 1
dv:
	dN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dN
	gj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gj {
		dO = bC
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gj + 1
	dO = bC
	goto aV
aU:
	if bB < 3 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	o2 = m.G1
	o3 = m.G25
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+98363, b+208)
	a = m.M
	B = f
	U = bA
	aA = cH
	u = y
	goto d
c0:
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gf == 2 {
		goto du
	}
	bB = gf
	goto aU
dw:
	dM = 0
	if bB < dM {
		bE = dM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bB
	gg = m.G1
	if bB == 1 {
		goto dx
	}
	gh = 24710
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gg + gh
	o6 = m.G25
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, gg+49421, b+224)
	a = m.M
	bE = dM
	goto h
dx:
	gh = 98896
	goto dy
dr:
	pe = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pf = Fn8223(m, pe, 2)
	a = m.M
	if 0 <= pf {
		goto dz
	}
	B = f
	U = D
	aA = cH
	u = y
	goto d
ds:
	gv = 98896
	goto dt
dz:
	gw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gw {
		A = bi
		goto W
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gx
	if gx != 0 {
		A = bi
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = bi
	goto W
ba:
	B = bD
	U = gN
	aA = 2652
	u = A
	goto d
c4:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	dR = 0
	cK = m.Env.PyObject_VectorcallMethod(m, pl, b+264, int32(-2147483646), dR)
	a = m.M
	if cK == dR {
		gN = dR
		goto ba
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	goto s
aY:
	gE = 0
	pj = m.Env.PyList_Append(m, c, A)
	a = m.M
	if gE <= pj {
		goto s
	}
	gN = gE
	goto ba
df:
	bj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
dA:
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bk
	if bk == 0 {
		ai = 0
		j = bj
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gY {
		ai = bk
		j = bj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY + 1
	ai = bk
	j = bj
	goto af
i:
	dh = 0
	aY = dh
	aZ = cf
	a0 = dh
	a1 = cg
	a2 = dh
	a3 = dh
	a4 = ch
	goto f
bb:
	cf = 0
	cg = 2653
	ch = r
	goto i
dg:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dB
	}
	po = m.G11
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_GivenExceptionMatches(m, g1, pp)
	a = m.M
	if pq == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g2 = Fn7969(m, dT)
	a = m.M
	if g2 == 0 {
		goto bb
	}
	aj = g2
	goto a5
dh:
	pu = m.Env.PyObject_GetAttr(m, aj, g3)
	a = m.M
	o = pu
	goto di
bc:
	eW = 0
	aY = eW
	aZ = bJ
	a0 = aU
	a1 = d5
	a2 = eW
	a3 = eW
	a4 = lL
	goto f
bd:
	cf = 0
	cg = 2656
	ch = lK
	goto i
be:
	lG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lG {
		goto bf
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lH
	if lH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bf:
	sq = m.G5
	eT = 0
	sr = Fn8220(m)
	a = m.M
	if sr == eT {
		goto dC
	}
	eU = 0
	aY = eU
	aZ = eT
	a0 = eU
	a1 = aC
	a2 = eU
	a3 = aD
	a4 = sq
	goto f
v:
	qr = m.G31
	if k == qr {
		goto bg
	}
	qs = m.G30
	if k == qs {
		goto bg
	}
	qt = m.G5
	if k != qt {
		goto dD
	}
bg:
	qu = m.G31
	iq = base.B2i32(k == qu)
dE:
	if iq != 0 {
		goto dF
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qw = m.G20
	if qv != qw {
		goto dG
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ir <= cU {
		goto bh
	}
	if cU <= ir>>1 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < is {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = is + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU + 1
	qx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qx+cU<<2))) = d
w:
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iw + 1
dI:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iB {
		goto bk
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = iC
	if iC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bk:
	iD = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = ay
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iE
	if cW == iE {
		goto aj
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iF {
		goto aj
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iG
	if iG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aj:
	if n == 0 {
		goto ak
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto ak
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iI
	if iI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iJ {
		goto al
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iK
	if iK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	sp = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = k
	cw = c
	cx = z
	dB = c
	dC = sp
	cy = d
	cz = u
	goto aQ
j:
	qo = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < ik {
		goto bl
	}
	qp = m.G5
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = il
	if il != 0 {
		goto bl
	}
	qq = m.G5
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
bl:
	im = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < im {
		k = aW
		d = aX
		goto v
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = in
	if in != 0 {
		k = aW
		d = aX
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = aW
	d = aX
	goto v
bm:
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	aW = ii
	aX = ij
	goto j
dJ:
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ib {
		goto bn
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ic
	if ic != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	qk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	aD = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aD != 0 {
		goto dK
	}
	lF = 0
	goto be
dj:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto bo
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bo:
	if j == o {
		cP = 1
		goto am
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto an
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if px&64 == 0 {
		goto an
	}
	py = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(py)+84))
	if -1 < g7 {
		goto bp
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pz&64 == 0 {
		goto bp
	}
	g8 = 1
	if j == o {
		bG = g8
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if dU == 0 {
		goto dL
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= g9 {
		goto dM
	}
	hd = 0
dN:
	cP = hd
am:
	hl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hl {
		goto bq
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hm
	if hm != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	if aB == 0 {
		goto br
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if pI == ai {
		goto br
	}
	pJ = m.Env.PyException_SetTraceback(m, aB, ai)
	a = m.M
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = aB
	if cQ == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ao:
	if j == 0 {
		goto ap
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hp {
		goto ap
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hq
	if hq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if ai == 0 {
		goto aq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hr {
		goto aq
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hs
	if hs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	if cP == bI {
		cf = bI
		cg = aA
		ch = r
		goto i
	}
	ht = m.G1
	Fn7966(m, ht+19696, aA, ht+1698)
	a = m.M
	Fn8126(m, ah, b+256, b+252, b+260)
	a = m.M
	pK = m.G5
	hu = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < hu {
		goto dO
	}
	pL = m.G5
	*(*int32)(unsafe.Add(a, uint32(pL))) = hu + 1
dO:
	if r == 0 {
		goto ar
	}
	hv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hv {
		goto ar
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hw
	if hw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	pM = m.G5
	bJ = 0
	d5 = 2655
	aU = Fn8133(m, B, bJ, bJ)
	a = m.M
	if aU == bJ {
		cf = bJ
		cg = d5
		ch = pM
		goto i
	}
	hx = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[14])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[27])))
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, pN, d6, pO)
	a = m.M
	if bK == 0 {
		goto dP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hy {
		aV = bK
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hy + 1
	aV = bK
bs:
	hB = 0
	hC = m.Env.PySequence_Contains(m, aV, aU)
	a = m.M
	pU = m.G5
	if hB <= hC {
		goto dQ
	}
	hD = 0
	aY = aV
	aZ = hB
	a0 = aU
	a1 = d5
	a2 = hD
	a3 = hD
	a4 = pU
	goto f
an:
	pH = m.Env.PyErr_GivenExceptionMatches(m, j, o)
	a = m.M
	cP = pH
	goto am
bp:
	if g7&67108864 == 0 {
		goto an
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= dY {
		goto dR
	}
	d4 = 0
bt:
	cP = d4
	goto am
k:
	hd = bG
	goto dN
dL:
	dX = j
dS:
	if dX == 0 {
		goto dT
	}
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	if hc != o {
		dX = hc
		goto dS
	}
	bG = g8
	goto k
dM:
	dV = dU + 16
	dW = g9 + -1
dU:
	ha = *(*int32)(unsafe.Add(a, uint32(dV)))
	hb = base.B2i32(ha == o)
	if ha == o {
		bG = hb
		goto k
	}
	if dW != 0 {
		dV = dV + 4
		dW = dW + -1
		goto dU
	}
	bG = hb
	goto k
dT:
	pA = m.G14
	bG = base.B2i32(o == pA)
	goto k
dR:
	dZ = o + 16
	he = dY
dV:
	pB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if j == pB {
		goto dW
	}
	hf = he + -1
	if hf != 0 {
		dZ = dZ + 4
		he = hf
		goto dV
	}
	d0 = 0
dX:
	bl = *(*int32)(unsafe.Add(a, uint32(o+16+d0<<2)))
	pC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+84))
	if -1 < pD {
		goto l
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if pE&64 == 0 {
		goto l
	}
	cO = 1
	if j == bl {
		bH = cO
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d1 == 0 {
		goto dY
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if hg < 1 {
		goto l
	}
	d2 = d1 + 16
	hh = hg
dZ:
	pF = *(*int32)(unsafe.Add(a, uint32(d2)))
	if pF == bl {
		bH = cO
		goto m
	}
	hi = hh + -1
	if hi == 0 {
		goto l
	}
	d2 = d2 + 4
	hh = hi
	goto dZ
dW:
	d4 = 1
	goto bt
m:
	d4 = bH
	goto bt
d0:
	bH = 0
	goto m
l:
	hk = d0 + 1
	if hk != dY {
		d0 = hk
		goto dX
	}
	goto d0
dY:
	d3 = j
d1:
	if d3 == 0 {
		goto d2
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if hj != bl {
		d3 = hj
		goto d1
	}
	bH = cO
	goto m
d2:
	pG = m.G14
	if bl == pG {
		bH = cO
		goto m
	}
	goto l
dP:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto d3
	}
	pP = m.G11
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.G5
	pS = m.Env.PyErr_GivenExceptionMatches(m, hz, pQ)
	a = m.M
	if pS == 0 {
		lL = pR
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	pT = m.G5
	hA = Fn7969(m, d6)
	a = m.M
	if hA == 0 {
		lL = pT
		goto bc
	}
	aV = hA
	goto bs
dQ:
	hE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hG {
		goto bv
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hH
	if hH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	pV = m.G5
	if hC != 1 {
		k = B
		d = pV
		goto v
	}
	hI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[14])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[35])))
	pX = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pW, d7, pX)
	a = m.M
	if bL == 0 {
		goto d4
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hJ {
		ak = bL
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hJ + 1
	ak = bL
bw:
	p3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p4 = m.G43
	if p3 == p4 {
		goto d5
	}
	hQ = -2147483647
	bm = 0
	bM = ak
	hR = aS
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bm
	h = Fn7958(m, bM, hR, hQ)
	a = m.M
	if bm == 0 {
		goto as
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hS {
		goto as
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hT
	if hT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	hU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hU {
		goto bx
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hV
	if hV != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bx:
	p5 = m.G5
	cR = 0
	aC = 2656
	if h == cR {
		cf = cR
		cg = aC
		ch = p5
		goto i
	}
	hW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G21
	if hW == p6 {
		goto d7
	}
	p7 = m.G20
	if hW != p7 {
		goto d8
	}
	hX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hX != 2 {
		bN = hX
		goto by
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hZ {
		h0 = hY
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hZ + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h0 = p8
d9:
	ea = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if h1 <= 1073741823 {
		h7 = h1
		ed = ea
		h8 = cS
		goto bz
	}
	bO = ea
	bP = cS
bA:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		aW = bO
		aX = bP
		goto j
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia == 0 {
		ih = h
		ii = bO
		ij = bP
		goto bm
	}
	aW = bO
	aX = bP
	goto j
d4:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto ea
	}
	pY = m.G11
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.G5
	p1 = m.Env.PyErr_GivenExceptionMatches(m, hK, pZ)
	a = m.M
	if p1 == 0 {
		lK = p0
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	p2 = m.G5
	hL = Fn7969(m, d7)
	a = m.M
	if hL == 0 {
		lK = p2
		goto bd
	}
	ak = hL
	goto bw
d5:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hM + 1
eb:
	hN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hN {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hN + 1
ec:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto bB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bB:
	hQ = 2
	bm = d9
	bM = d8
	hR = b + 264
	goto d6
d8:
	qj = m.G5
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if E != 0 {
		goto dJ
	}
	bQ = h
	bR = cR
	bS = aC
	bT = qj
	goto u
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = h7 + 1
	bO = ed
	bP = h8
	goto bA
ed:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = h5 + 1
ee:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741824 <= h6 {
		bO = ec
		bP = cT
		goto bA
	}
	h7 = h6
	ed = ec
	h8 = cT
	goto bz
by:
	if bN < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	p9 = m.G1
	qa = m.G25
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+98363, b+160)
	a = m.M
	qd = m.G5
	bQ = h
	bR = cR
	bS = aC
	bT = qd
	goto u
d7:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h2 == 2 {
		goto ed
	}
	bN = h2
	goto by
ef:
	eb = 0
	qe = m.G5
	if bN < eb {
		bQ = h
		bR = eb
		bS = aC
		bT = qe
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	h3 = m.G1
	if bN == 1 {
		goto eg
	}
	h4 = 24710
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h3 + h4
	qf = m.G25
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, h3+49421, b+176)
	a = m.M
	qi = m.G5
	bQ = h
	bR = eb
	bS = aC
	bT = qi
	goto u
eg:
	h4 = 98896
	goto eh
dK:
	bU = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bU == 0 {
		lF = 1
		goto be
	}
	id = 0
	ql = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qm = Fn8223(m, ql, 2)
	a = m.M
	qn = m.G5
	if !(id <= qm) {
		aY = 0
		aZ = id
		a0 = bU
		a1 = aC
		a2 = E
		a3 = aD
		a4 = qn
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ie {
		aW = bU
		aX = aD
		goto j
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ig
	if ig != 0 {
		aW = bU
		aX = aD
		goto j
	}
	ih = E
	ii = bU
	ij = aD
	goto bm
n:
	a5 = k
	a6 = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	bb = ce
	bc = d
	bd = u
	goto g
bC:
	lE = 0
	b9 = lE
	ca = lA
	cb = lE
	cc = lB
	cd = lC
	ce = lD
	goto n
at:
	lA = eQ
	lB = eR
	lC = eS
	lD = 0
	goto bC
x:
	eQ = df
	eR = dg
	eS = 0
	goto at
dD:
	io = 0
	ip = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if io <= ip {
		iq = ip
		goto dE
	}
	df = io
	dg = 2657
	goto x
bD:
	df = lz
	dg = 2658
	goto x
dF:
	bn = 0
	iL = 2660
	p = Fn8133(m, k, bn, bn)
	a = m.M
	if p == bn {
		eP = iL
		goto au
	}
	iM = 1
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[52])))
	if p == iN {
		cX = iM
		goto av
	}
	qC = m.G5
	if p == qC {
		goto bE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qE = m.G17
	if qD != qE {
		goto ei
	}
	qF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if qF != 1 {
		goto bE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ek = bV & 32
	iO = int32(uint32(bV)>>2) & 7
	if iO == 1 {
		goto ej
	}
	if iO != 2 {
		goto ek
	}
	if ek == 0 {
		goto el
	}
	if bV&64 != 0 {
		goto em
	}
	iP = 28
en:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(p+iP))))
	bW = qG
y:
	if bW == 59 {
		cX = iM
		goto av
	}
bE:
	cX = 0
av:
	iV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iV {
		goto bF
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iW
	if iW != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	if cX == 0 {
		goto eo
	}
	qP = m.G5
	if d == qP {
		goto o
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qR = m.G20
	if qQ != qR {
		goto ep
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iX <= cY {
		goto bG
	}
	if cY <= iX>>1 {
		goto bG
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY + 1
	qS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qS+cY<<2))) = d
o:
	qW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[20])))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if i3 == 0 {
		goto er
	}
	qY = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, c, i2)
	a = m.M
	v = qY
es:
	bX = 2663
	if v == 0 {
		eP = bX
		goto au
	}
	i4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[14])))
	em = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[21])))
	q1 = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, q0, em, q1)
	a = m.M
	if bY == 0 {
		goto et
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i5 {
		al = bY
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = i5 + 1
	al = bY
bH:
	q5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[25])))
	q6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if i9 == 0 {
		goto eu
	}
	q7 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, al, i8)
	a = m.M
	am = q7
ev:
	if am != 0 {
		goto ew
	}
	eK = v
	eL = 0
	eM = bX
	eN = al
	eO = bn
bI:
	b9 = eK
	ca = eL
	cb = 0
	cc = eM
	cd = eN
	ce = eO
	goto n
dG:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eg = 0
	cV = m.Env.PyObject_VectorcallMethod(m, qA, b+264, int32(-2147483646), eg)
	a = m.M
	if cV == eg {
		lz = eg
		goto bD
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iu {
		goto w
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iv
	if iv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	goto w
bh:
	it = 0
	qy = m.Env.PyList_Append(m, c, d)
	a = m.M
	if it <= qy {
		goto w
	}
	lz = it
	goto bD
au:
	ly = 0
	lA = ly
	lB = eP
	lC = ly
	lD = bn
	goto bC
bJ:
	lx = 0
	eK = lu
	eL = lv
	eM = lw
	eN = lx
	eO = lx
	goto bI
ei:
	iT = 0
	qO = m.Env.PyObject_RichCompare(m, p, iN, int32(2))
	a = m.M
	iU = Fn8148(m, qO)
	a = m.M
	if iU < iT {
		lu = p
		lv = iT
		lw = iL
		goto bJ
	}
	cX = iU
	goto av
ek:
	if ek == 0 {
		goto ex
	}
	if bV&64 != 0 {
		goto ey
	}
	iR = 28
ez:
	iS = p + iR
eA:
	qN = *(*int32)(unsafe.Add(a, uint32(iS)))
	bW = qN
	goto y
el:
	qK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bW = qL
	goto y
ej:
	if ek == 0 {
		goto eB
	}
	if bV&64 != 0 {
		goto eC
	}
	iQ = 28
eD:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(p+iQ))))
	bW = qH
	goto y
em:
	iP = 20
	goto en
eB:
	qI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bW = qJ
	goto y
eC:
	iQ = 20
	goto eD
ex:
	qM = *(*int32)(unsafe.Add(a, uint32(p)+28))
	iS = qM
	goto eA
ey:
	iR = 20
	goto ez
bK:
	df = lt
	dg = 2662
	goto x
bL:
	ls = 0
	eK = v
	eL = ls
	eM = bX
	eN = ls
	eO = bn
	goto bI
bM:
	eP = 2666
	goto au
bN:
	lo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lo {
		goto bO
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lp
	if lp != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	eJ = 0
	sl = Fn8220(m)
	a = m.M
	if sl == eJ {
		goto eE
	}
	eQ = aE
	eR = b2
	eS = eJ
	goto at
aw:
	eI = 0
	a5 = H
	a6 = eI
	a7 = eF
	a8 = eI
	a9 = eG
	ba = eH
	bb = eI
	bc = d
	bd = g
	goto g
bP:
	eF = 0
	eG = ll
	eH = lm
	goto aw
bQ:
	ll = 2669
	lm = lk
	goto bP
z:
	lj = 0
	a5 = H
	a6 = lj
	a7 = db
	a8 = dc
	a9 = dd
	ba = de
	bb = lj
	bc = d
	bd = g
	goto g
ax:
	db = eE
	dc = L
	dd = 2670
	de = 0
	goto z
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c7 == 0 {
		goto ay
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto ay
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ay:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k5
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c8 == k5 {
		goto az
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k6 {
		goto az
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k7
	if k7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
az:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 == k8 {
		goto aA
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < k9 {
		goto aA
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = la
	if la != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aA:
	lb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	da = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ay
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lc
	if da == lc {
		goto aB
	}
	ld = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ld {
		goto aB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = le
	if le != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aB:
	if n == 0 {
		goto aC
	}
	lf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lf {
		goto aC
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lg
	if lg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	if s == 0 {
		l = aH
		C = d
		I = aI
		goto e
	}
	lh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lh {
		l = aH
		C = d
		I = aI
		goto e
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = li
	if li == 0 {
		lT = aH
		lU = d
		lV = aI
		goto c6
	}
	l = aH
	C = d
	I = aI
	goto e
bR:
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	aH = k0
	aI = k1
	goto p
eo:
	jy = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[14])))
	ep = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[53])))
	rk = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, rj, ep, rk)
	a = m.M
	if b0 == 0 {
		goto eF
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jz {
		an = b0
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jz + 1
	an = b0
bS:
	ro = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rp = m.G43
	if ro == rp {
		goto eG
	}
	bp = 0
	b1 = an
	jG = -2147483647
	jH = aS
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bp
	w = Fn7958(m, b1, jH, jG)
	a = m.M
	if bp == 0 {
		goto aD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jI {
		goto aD
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jJ
	if jJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aD:
	jK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jK {
		goto bT
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jL
	if jL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	F = 0
	b2 = 2666
	if w == F {
		df = F
		dg = b2
		goto x
	}
	jM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rq = m.G21
	if jM == rq {
		goto eI
	}
	rr = m.G20
	if jM != rr {
		goto eJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jN != 2 {
		b3 = jN
		goto bU
	}
	jO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jP {
		jQ = jO
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jP + 1
	rs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jQ = rs
eK:
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(es)))
	if jR <= 1073741823 {
		ev = es
		jX = jR
		jY = c2
		goto bV
	}
	b4 = es
	b5 = c2
bW:
	jZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jZ {
		H = b4
		g = b5
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j0
	if j0 == 0 {
		j6 = b4
		j7 = w
		j8 = b5
		goto bX
	}
	H = b4
	g = b5
A:
	if u == 0 {
		goto aE
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j9 {
		goto aE
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ka
	if ka != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		goto bY
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	rD = m.G31
	if d == rD {
		goto bZ
	}
	rE = m.G30
	if d == rE {
		goto bZ
	}
	rF = m.G5
	if d != rF {
		goto eL
	}
bZ:
	rG = m.G31
	kf = base.B2i32(d == rG)
eM:
	if kf == 0 {
		goto B
	}
	ey = 2668
	aF = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aF != 0 {
		goto eN
	}
	eF = F
	eG = ey
	eH = 0
	goto aw
ep:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	el = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, qV, b+264, int32(-2147483646), el)
	a = m.M
	if cZ == el {
		lt = el
		goto bK
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i0 {
		goto o
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i1
	if i1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	goto o
bG:
	iZ = 0
	qT = m.Env.PyList_Append(m, c, d)
	a = m.M
	if iZ <= qT {
		goto o
	}
	lt = iZ
	goto bK
er:
	qZ = m.Env.PyObject_GetAttr(m, c, i2)
	a = m.M
	v = qZ
	goto es
et:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eO
	}
	q2 = m.G11
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, i6, q3)
	a = m.M
	if q4 == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	i7 = Fn7969(m, em)
	a = m.M
	if i7 == 0 {
		goto bL
	}
	al = i7
	goto bH
eu:
	q8 = m.Env.PyObject_GetAttr(m, al, i8)
	a = m.M
	am = q8
	goto ev
ew:
	ja = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ja {
		goto b0
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jb
	if jb != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b0:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G43
	if q9 == ra {
		goto eP
	}
	bZ = am
	bo = 0
	jg = -2147483647
	jh = aS
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bo
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rc
	V = Fn7958(m, bZ, jh, jg)
	a = m.M
	if bo == 0 {
		goto aF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	jk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jk {
		goto b1
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jl
	if jl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b1:
	if V != 0 {
		goto eR
	}
	lu = v
	lv = 0
	lw = bX
	goto bJ
eP:
	en = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jc {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jc + 1
eS:
	jd = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jd {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = jd + 1
eT:
	je = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < je {
		goto b2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jf
	if jf != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b2:
	bZ = en
	bo = eo
	jg = 2
	jh = b + 264
	goto eQ
eR:
	rd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	re = m.G20
	if rd != re {
		goto eU
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jm <= c0 {
		goto b3
	}
	if c0 <= jm>>1 {
		goto b3
	}
	jn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jn {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jn + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c0 + 1
	rf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(rf+c0<<2))) = V
C:
	ju = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ju {
		goto b4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jv
	if jv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b4:
	jw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jw {
		aH = k
		aI = u
		goto p
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jx
	if jx == 0 {
		k0 = k
		k1 = u
		k2 = V
		goto bR
	}
	aH = k
	aI = u
	goto p
eW:
	js = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < js {
		goto C
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jt
	if jt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto C
b5:
	jr = 0
	b9 = v
	ca = jq
	cb = V
	cc = bX
	cd = jr
	ce = jr
	goto n
eU:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	jp = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, ri, b+264, int32(-2147483646), jp)
	a = m.M
	if c1 != 0 {
		goto eW
	}
	jq = jp
	goto b5
b3:
	jo = 0
	rg = m.Env.PyList_Append(m, v, V)
	a = m.M
	if rg < jo {
		jq = jo
		goto b5
	}
	goto C
eF:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA == 0 {
		goto eX
	}
	rl = m.G11
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_GivenExceptionMatches(m, jA, rm)
	a = m.M
	if rn == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	jB = Fn7969(m, ep)
	a = m.M
	if jB == 0 {
		goto bM
	}
	an = jB
	goto bS
eG:
	eq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	er = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jC {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jC + 1
eY:
	jD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jD {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jD + 1
eZ:
	jE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jE {
		goto b6
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jF
	if jF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b6:
	bp = er
	b1 = eq
	jG = 2
	jH = b + 264
	goto eH
bX:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	H = j6
	g = j8
	goto A
e0:
	j1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j1 {
		goto b7
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j2
	if j2 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b7:
	rA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(rA)+112))
	aE = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aE != 0 {
		goto e1
	}
	ln = 0
	goto bN
D:
	ew = 0
	b9 = ew
	ca = c4
	cb = w
	cc = b2
	cd = ew
	ce = ew
	goto n
eJ:
	G = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if G != 0 {
		goto e0
	}
	c4 = F
	goto D
bV:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jX + 1
	b4 = ev
	b5 = jY
	goto bW
e2:
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jV + 1
e3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741824 <= jW {
		b4 = eu
		b5 = c3
		goto bW
	}
	ev = eu
	jX = jW
	jY = c3
	goto bV
bU:
	if b3 < 3 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rt = m.G1
	ru = m.G25
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_Format(m, rv, rt+98363, b+112)
	a = m.M
	c4 = F
	goto D
eI:
	jS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jS == 2 {
		goto e2
	}
	b3 = jS
	goto bU
e4:
	et = 0
	if b3 < et {
		c4 = et
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
	jT = m.G1
	if b3 == 1 {
		goto e5
	}
	jU = 24710
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jT + jU
	rx = m.G25
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_Format(m, ry, jT+49421, b+128)
	a = m.M
	c4 = et
	goto D
e5:
	jU = 98896
	goto e6
e1:
	b6 = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if b6 == 0 {
		ln = 1
		goto bN
	}
	j3 = 0
	rB = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	rC = Fn8223(m, rB, 2)
	a = m.M
	if !(j3 <= rC) {
		b9 = b6
		ca = aE
		cb = 0
		cc = b2
		cd = j3
		ce = G
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j4 {
		H = b6
		g = aE
		goto A
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j5
	if j5 != 0 {
		H = b6
		g = aE
		goto A
	}
	j6 = b6
	j7 = G
	j8 = aE
	goto bX
eL:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kd <= ke {
		kf = ke
		goto eM
	}
	ll = 2667
	lm = kd
	goto bP
B:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rR = m.G20
	if rQ != rR {
		goto e7
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kn <= c5 {
		goto b8
	}
	if c5 <= kn>>1 {
		goto b8
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ko {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ko + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5 + 1
	rS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rS+c5<<2))) = g
E:
	rW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[20])))
	rX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kt == 0 {
		goto e9
	}
	rY = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, c, ks)
	a = m.M
	L = rY
fa:
	if L != 0 {
		goto fb
	}
	eF = F
	eG = 2670
	eH = 0
	goto aw
eN:
	kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kg {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kg + 1
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(rH))) = d
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+56))
	if ki == 0 {
		goto fd
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+8))
	if kj != 0 {
		goto fe
	}
fd:
	rI = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rI
	rJ = m.G1
	rK = m.G10
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, rJ+11081, b+96)
	a = m.M
	db = F
	dc = aF
	dd = ey
	de = 0
	goto z
fe:
	kk = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[45])))
	rP = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, g, rO, aF)
	a = m.M
	if !(kk <= rP) {
		db = 0
		dc = aF
		dd = ey
		de = kk
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kl {
		goto B
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = km
	if km != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto B
e7:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	ez = 0
	c6 = m.Env.PyObject_VectorcallMethod(m, rV, b+264, int32(-2147483646), ez)
	a = m.M
	if c6 == ez {
		lk = ez
		goto bQ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto E
b8:
	kp = 0
	rT = m.Env.PyList_Append(m, c, g)
	a = m.M
	if kp <= rT {
		goto E
	}
	lk = kp
	goto bQ
e9:
	rZ = m.Env.PyObject_GetAttr(m, c, ks)
	a = m.M
	L = rZ
	goto fa
fb:
	ku = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[14])))
	eA = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[21])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eA, r1)
	a = m.M
	if b7 == 0 {
		goto ff
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kv {
		ao = b7
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kv + 1
	ao = b7
b9:
	r5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[25])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if kz == 0 {
		goto fg
	}
	r7 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, ao, ky)
	a = m.M
	N = r7
fh:
	if N != 0 {
		goto fi
	}
	kA = 0
	a5 = H
	a6 = kA
	a7 = F
	a8 = L
	a9 = 2670
	ba = kA
	bb = ao
	bc = d
	bd = g
	goto g
ff:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto fj
	}
	r2 = m.G11
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kw, r3)
	a = m.M
	if r4 == 0 {
		eE = F
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	kx = Fn7969(m, eA)
	a = m.M
	if kx == 0 {
		eE = F
		goto ax
	}
	ao = kx
	goto b9
fg:
	r8 = m.Env.PyObject_GetAttr(m, ao, ky)
	a = m.M
	N = r8
	goto fh
fi:
	kB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kB {
		goto ca
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kC
	if kC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ca:
	r9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[55])))
	kD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kD + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bq
	aG = m.Env.PyObject_VectorcallMethod(m, sb, b+264, int32(-2147483646), int32(0))
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kE {
		goto cb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kF
	if kF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cb:
	kG = 2671
	if aG == 0 {
		db = F
		dc = L
		dd = kG
		de = N
		goto z
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	sc = m.G17
	if kH == sc {
		goto fl
	}
	sd = m.G5
	if aG != sd {
		kI = m.G1
		se = *(*int32)(unsafe.Add(a, uint32(kH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = se
		sf = m.G10
		sg = *(*int32)(unsafe.Add(a, uint32(sf)))
		sh = m.Env.PyErr_Format(m, sg, kI+24481, b+80)
		a = m.M
		a5 = H
		a6 = 0
		a7 = F
		a8 = L
		a9 = kG
		ba = N
		bb = aG
		bc = d
		bd = g
		goto g
	}
fl:
	si = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sj = m.G43
	if si == sj {
		goto fm
	}
	br = 0
	kN = aS
	kO = -2147483647
	b8 = N
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = br
	bs = Fn7958(m, b8, kN, kO)
	a = m.M
	if br == 0 {
		goto aG
	}
	kP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kP {
		goto aG
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kQ
	if kQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	kR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kR {
		goto cc
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kS
	if kS != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cc:
	kT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kT {
		goto cd
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kU
	if kU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	eD = 0
	if bs == eD {
		eE = eD
		goto ax
	}
	sk = Fn8211(m, L, bs)
	a = m.M
	if sk != -1 {
		goto fo
	}
	kV = 0
	a5 = H
	a6 = bs
	a7 = eD
	a8 = L
	a9 = 2670
	ba = kV
	bb = kV
	bc = d
	bd = g
	goto g
fm:
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kJ + 1
fp:
	kK = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kK {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = kK + 1
fq:
	kL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kL {
		goto ce
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kM
	if kM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ce:
	br = eC
	kN = b + 264
	kO = 2
	b8 = eB
	goto fn
fo:
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kW {
		goto cf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kX
	if kX != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cf:
	kY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(kY <= 1073741823) {
		aH = H
		aI = g
		goto p
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kZ
	if kZ != 0 {
		aH = H
		aI = g
		goto p
	}
	k0 = H
	k1 = g
	k2 = bs
	goto bR
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ln
	lq = m.G1
	if aE != 0 {
		goto fr
	}
	lr = 24710
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq + lr
	sm = m.G25
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lq+49421, b+144)
	a = m.M
	eQ = aE
	eR = b2
	eS = eJ
	goto at
fr:
	lr = 98896
	goto fs
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lF
	lI = m.G1
	if aD != 0 {
		goto ft
	}
	lJ = 24710
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lI + lJ
	ss = m.G25
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, lI+49421, b+192)
	a = m.M
	eV = 0
	sv = m.G5
	aY = eV
	aZ = eT
	a0 = eV
	a1 = aC
	a2 = eV
	a3 = aD
	a4 = sv
	goto f
ft:
	lJ = 98896
	goto fu
cg:
	tM = m.G31
	if i == tM {
		goto ch
	}
	tN = m.G30
	if i == tN {
		goto ch
	}
	tO = m.G5
	if i != tO {
		goto fv
	}
ch:
	tP = m.G31
	nO = base.B2i32(i == tP)
fw:
	if nO == 0 {
		f = i
		r = C
		y = aa
		z = Z
		goto aR
	}
	nP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[14])))
	fl = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[56])))
	tR = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fl, tR)
	a = m.M
	if cu == 0 {
		goto fx
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nQ {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cu
	bf = cu
fz:
	tV = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[57])))
	tW = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(tW)+64))
	if nU == 0 {
		goto fA
	}
	tX = m.G1
	tY = m.Env.Py_EnterRecursiveCall(m, tX+15237)
	a = m.M
	if tY != 0 {
		goto aH
	}
	nV = 0
	fn = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, bf, nT, nV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fn == nV {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fn
	ar = fn
fC:
	nX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nX {
		goto ci
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nY
	if nY != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t4 = m.G20
	if t3 != t4 {
		goto fD
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nZ <= dv {
		goto cj
	}
	if dv <= nZ>>1 {
		goto cj
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = n0 + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv + 1
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(t5+dv<<2))) = ar
F:
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n4 {
		goto ck
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = n5
	if n5 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ck:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == n6 {
		goto fF
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	if n9 != 0 {
		goto fG
	}
fF:
	t9 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = t9
	ua = m.G1
	ub = m.G10
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_Format(m, uc, ua+67404, b)
	a = m.M
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oa
	ab = i
	ac = Z
	ad = oa
	ae = 2684
	af = aa
	goto a
a0:
	i = l
	Z = z
	aa = I
	goto cg
c7:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lW <= lX {
		lY = lX
		goto c8
	}
	ds = lW
	dt = 2672
	goto aa
c9:
	sC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	sD = m.G17
	if sC != sD {
		goto fH
	}
	sE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sE != 1 {
		goto fI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eX = ci & 32
	l3 = int32(uint32(ci)>>2) & 7
	if l3 == 1 {
		goto fJ
	}
	if l3 != 2 {
		goto fK
	}
	if eX == 0 {
		goto fL
	}
	if ci&64 != 0 {
		goto fM
	}
	l4 = 28
fN:
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(q+l4))))
	cj = sF
G:
	if cj == 59 {
		ck = l1
		goto t
	}
fI:
	ck = 1
	goto t
fH:
	l8 = 0
	sN = m.Env.PyObject_RichCompare(m, q, l2, int32(3))
	a = m.M
	l9 = Fn8148(m, sN)
	a = m.M
	if l9 < l8 {
		ds = l8
		dt = lZ
		goto aa
	}
	ck = l9
	goto t
fK:
	if eX == 0 {
		goto fO
	}
	if ci&64 != 0 {
		goto fP
	}
	l6 = 28
fQ:
	l7 = q + l6
fR:
	sM = *(*int32)(unsafe.Add(a, uint32(l7)))
	cj = sM
	goto G
fL:
	sJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(sJ))))
	cj = sK
	goto G
fJ:
	if eX == 0 {
		goto fS
	}
	if ci&64 != 0 {
		goto fT
	}
	l5 = 28
fU:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(q+l5))))
	cj = sG
	goto G
fM:
	l4 = 20
	goto fN
fS:
	sH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	cj = sI
	goto G
fT:
	l5 = 20
	goto fU
fO:
	sL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	l7 = sL
	goto fR
fP:
	l6 = 20
	goto fQ
da:
	if z == 0 {
		goto aI
	}
	md = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < md {
		goto aI
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = me
	if me != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mf
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[58])))
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[28])))
	sO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(sO)+76))
	if mj == mf {
		goto fV
	}
	sP = m.T0[mj].(func(*base.Module, int32, int32, int32) int32)(m, e, mi, mh)
	a = m.M
	mk = sP
fW:
	eY = 0
	if eY <= mk {
		goto fX
	}
	X = eY
	Y = 2676
b:
	dr = 0
	fe = dr
	ff = e
	fg = X
	fh = dr
	fi = Y
	fj = dr
	fk = dr
	goto a2
fV:
	sQ = m.Env.PyObject_SetAttr(m, e, mi, mh)
	a = m.M
	mk = sQ
	goto fW
fX:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ml
	mm = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[14])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[53])))
	sS = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sR, eZ, sS)
	a = m.M
	if cl == ml {
		goto fY
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mn {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mn + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	aJ = cl
f0:
	sW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sX = m.G43
	if sW == sX {
		goto f1
	}
	mu = -2147483647
	cm = aJ
	bt = 0
	mv = aS
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bt
	x = Fn7958(m, cm, mv, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	if bt == 0 {
		goto aJ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto aJ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < my {
		goto cl
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mz
	if mz != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cl:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	aK = 2677
	if x == cn {
		X = cn
		Y = aK
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sY = m.G21
	if mA == sY {
		goto f3
	}
	sZ = m.G20
	if mA != sZ {
		goto f4
	}
	mB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mB != 2 {
		co = mB
		goto cm
	}
	mC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mD {
		mE = mC
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mD + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	mE = s0
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dm
	e1 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mF {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mF + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e1
	e4 = dm
cn:
	mL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mL {
		goto co
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mM
	if mM != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	K = e4
aK:
	if I == 0 {
		goto aL
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mZ {
		goto aL
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m0
	if m0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		goto cp
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = m3 + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	cq = m.Env.PyObject_VectorcallMethod(m, tg, b+264, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cq
	m4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m4 {
		goto cq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m5
	if m5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cq:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aL
	if cq != 0 {
		goto f8
	}
	ab = be
	ac = e
	ad = aL
	ae = 2678
	af = K
	goto a
fY:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cr
	}
	sT = m.G11
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_GivenExceptionMatches(m, mo, sU)
	a = m.M
	if sV != 0 {
		goto f9
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mp
	X = mp
	Y = 2677
	goto b
cr:
	e0 = Fn7969(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e0
	if e0 != 0 {
		aJ = e0
		goto f0
	}
	X = eY
	Y = 2677
	goto b
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
f1:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mq {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mq + 1
ga:
	mr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mr {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = mr + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dl
	ms = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ms {
		goto cs
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mt
	if mt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mu = 2
	cm = dl
	bt = dk
	mv = b + 264
	goto f2
f4:
	J = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if J == 0 {
		X = cn
		Y = aK
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mN {
		goto ct
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mO
	if mO != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ct:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e5
	s8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(s8)+112))
	bu = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	if bu == e5 {
		mQ = e5
		goto gc
	}
	mP = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mP
	if mP != 0 {
		goto gd
	}
	mQ = 1
gc:
	mR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mR {
		goto cu
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mS
	if mS != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cu:
	mT = 0
	s9 = Fn8220(m)
	a = m.M
	if s9 != 0 {
		X = mT
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mQ
	mU = m.G1
	if bu != 0 {
		goto ge
	}
	mV = 24710
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU + mV
	ta = m.G25
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mU+49421, b+64)
	a = m.M
	X = mT
	Y = aK
	goto b
gg:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cp
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mJ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mJ + 1
gh:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	mK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mK {
		e4 = cp
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mK + 1
	e4 = cp
	goto cn
cm:
	if co < 3 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	s1 = m.G1
	s2 = m.G25
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_Format(m, s3, s1+98363, b+32)
	a = m.M
	X = cn
	Y = aK
	goto b
f3:
	mG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mG == 2 {
		goto gg
	}
	co = mG
	goto cm
gi:
	e2 = 0
	if co < e2 {
		X = e2
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	mH = m.G1
	if co == 1 {
		goto gj
	}
	mI = 24710
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH + mI
	s5 = m.G25
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, mH+49421, b+48)
	a = m.M
	X = e2
	Y = aK
	goto b
gj:
	mI = 98896
	goto gk
gd:
	mW = 0
	td = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	te = Fn8223(m, td, 2)
	a = m.M
	if mW <= te {
		goto gl
	}
	e7 = 0
	fe = J
	ff = e
	fg = mW
	fh = e7
	fi = aK
	fj = e7
	fk = e7
	goto a2
ge:
	mV = 98896
	goto gf
gl:
	mX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mX {
		K = bu
		goto aK
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mY
	if mY != 0 {
		K = bu
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = bu
	goto aK
f8:
	m6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m6 {
		goto cv
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = m7
	if m7 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cv:
	th = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[20])))
	ti = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if m9 == 0 {
		goto gm
	}
	tj = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, c, m8)
	a = m.M
	e8 = tj
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e8
	if e8 == 0 {
		ct = aL
		goto q
	}
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = na
	nb = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[14])))
	e9 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[21])))
	tm = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, tl, e9, tm)
	a = m.M
	if cr == na {
		goto gp
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		ap = cr
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = nc + 1
	ap = cr
cw:
	tq = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[25])))
	tr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(tr)+72))
	if ng == 0 {
		goto gq
	}
	ts = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, ap, nf)
	a = m.M
	O = ts
gr:
	if O != 0 {
		goto gs
	}
	fa = 0
	as = be
	P = ap
	at = e
	Q = aL
	ag = c
	R = fa
	aN = 2679
	S = fa
	T = fa
	au = C
	av = K
	goto c
gm:
	tk = m.Env.PyObject_GetAttr(m, c, m8)
	a = m.M
	e8 = tk
	goto gn
q:
	ab = be
	ac = e
	ad = ct
	ae = 2679
	af = K
	goto a
gp:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto gt
	}
	tn = m.G11
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, nd, to)
	a = m.M
	if tp == 0 {
		ct = aL
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	ne = Fn7969(m, e9)
	a = m.M
	if ne == 0 {
		ct = aL
		goto q
	}
	ap = ne
	goto cw
gq:
	tt = m.Env.PyObject_GetAttr(m, ap, nf)
	a = m.M
	O = tt
	goto gr
gs:
	nh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nh {
		goto cx
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ni
	if ni != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cx:
	tu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[60])))
	nj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nj {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = nj + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	aM = m.Env.PyObject_VectorcallMethod(m, tw, b+264, int32(-2147483646), int32(0))
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nk {
		goto cy
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nl
	if nl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	nm = 2680
	if aM == 0 {
		fb = 0
		as = be
		P = fb
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = fb
		T = fb
		au = C
		av = K
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	tx = m.G17
	if nn == tx {
		goto gv
	}
	ty = m.G5
	if aM != ty {
		no = m.G1
		tz = *(*int32)(unsafe.Add(a, uint32(nn)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = no + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = tz
		tA = m.G10
		tB = *(*int32)(unsafe.Add(a, uint32(tA)))
		tC = m.Env.PyErr_Format(m, tB, no+24481, b+16)
		a = m.M
		np = 0
		as = be
		P = aM
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = np
		T = np
		au = C
		av = K
		goto c
	}
gv:
	tD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tE = m.G43
	if tD == tE {
		goto gw
	}
	nu = -2147483647
	nv = 0
	cs = O
	nw = aS
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nv
	tF = Fn7958(m, cs, nw, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tF
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if do == 0 {
		goto aM
	}
	nx = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nx {
		goto aM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ny
	if ny != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	nz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nz {
		goto cz
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nA
	if nA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cz:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto cA
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cA:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto gy
	}
	ab = be
	ac = e
	ad = 0
	ae = 2679
	af = K
	goto a
gw:
	dn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	fc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = nq + 1
gz:
	nr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < nr {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = nr + 1
gA:
	ns = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ns {
		goto cB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = nt
	if nt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cB:
	nu = 2
	nv = dn
	cs = fc
	nw = b + 264
	goto gx
gy:
	W = *(*int32)(unsafe.Add(a, uint32(b)+260))
	tG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	tH = m.G20
	if tG != tH {
		goto gB
	}
	nD = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nD <= dp {
		goto cC
	}
	if dp <= nD>>1 {
		goto cC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nE {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nE + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp + 1
	tI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(tI+dp<<2))) = aq
H:
	nI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nI {
		goto cD
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nJ
	if nJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	i = be
	Z = e
	aa = K
	goto cg
gB:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = W
	fd = 0
	dq = m.Env.PyObject_VectorcallMethod(m, tL, b+264, int32(-2147483646), fd)
	a = m.M
	if dq == fd {
		ct = fd
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nG {
		goto H
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nH
	if nH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	goto H
cC:
	nF = 0
	tJ = m.Env.PyList_Append(m, W, aq)
	a = m.M
	if tJ < nF {
		ct = nF
		goto q
	}
	goto H
fv:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if nM <= nN {
		nO = nN
		goto fw
	}
	ab = i
	ac = Z
	ad = nM
	ae = 2681
	af = aa
	goto a
fx:
	nR = m.Env.PyErr_Occurred(m)
	a = m.M
	if nR == 0 {
		goto cF
	}
	tS = m.G11
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, nR, tT)
	a = m.M
	if tU != 0 {
		goto gD
	}
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nS
	ab = i
	ac = Z
	ad = nS
	ae = 2683
	af = aa
	goto a
cF:
	fm = Fn7969(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fm
	if fm != 0 {
		bf = fm
		goto fz
	}
	ab = i
	ac = Z
	ad = 0
	ae = 2683
	af = aa
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cF
aN:
	goto de
fA:
	fo = 0
	fp = m.Env.PyObject_Call(m, bf, nT, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fp
	if fp == fo {
		fs = fo
		goto aN
	}
	ar = fp
	goto fC
aH:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nW
	ab = i
	ac = Z
	ad = nW
	ae = 2683
	af = aa
	goto a
fB:
	tZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tZ != 0 {
		goto aH
	}
	t0 = m.G1
	t1 = m.G12
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	m.Env.PyErr_SetString(m, t2, t0+46857)
	a = m.M
	goto aH
fD:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fq = 0
	dw = m.Env.PyObject_VectorcallMethod(m, t8, b+264, int32(-2147483646), fq)
	a = m.M
	if dw == fq {
		fs = fq
		goto aN
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < n2 {
		goto F
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = n3
	if n3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto F
cj:
	n1 = 0
	t6 = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if t6 < n1 {
		fs = n1
		goto aN
	}
	goto F
fG:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[38])))
	fr = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, i, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fr
	if fr == 0 {
		ab = i
		ac = Z
		ad = 0
		ae = 2684
		af = aa
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ob {
		goto cG
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oc
	if oc != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	f = fr
	r = C
	y = aa
	z = Z
	goto aR
}
