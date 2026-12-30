//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p29"
	"unsafe"
)

func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kU, b, eo, kV, cl, ep, dj, eq, dk, er, kW, kX, dl, es, dm, et int32
	var cm, kY, kZ, k0, k1, k2, eu, dn, do, ev, k3, ew, ex, dp, aM, aN int32
	var k4, k5, k6, k7, ey, k8, k, aO, k9, ez, la, eA, lb, lc, D, eB int32
	var eC, eD, ld, le, cn, eE, dq, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var lf, dr, lg, bu, eO, eP, lh, li, lj, eQ, N, lk, eR, ll, eS, lm int32
	var ln, O, co, eT, eU, lo, lp, ds, dt, eV, eW, eX, eY, eZ, e0, aP int32
	var bv, e1, l, e2, e3, e4, e5, e6, lq, lr, e7, e8, cp, e9, ls, du int32
	var cq, fa, lt, fb, dv, fc, fd, bw, lu, lv, lw, lx, dw, fe, ff, fg int32
	var ly, lz, lA, cr, fh, cs, fi, dx, fj, fk, dy, fl, fm, bx, by, bz int32
	var fn, fo, x, fp, fq, lB, lC, ct, aQ, fr, lD, aR, lE, bA, fs, lF int32
	var lG, ft, fu, fv, fw, fx, fy, bB, fz, fA, fB, fC, fD, fE, c, h int32
	var g, lH, lI, lJ, lK, fF, fG, fH, fI, lL, dz, lM, bC, fJ, fK, lN int32
	var lO, lP, fL, P, lQ, fM, lR, fN, lS, lT, w, fO, fP, fQ, lU, lV int32
	var aS, dA, fR, fS, fT, lW, lX, lY, lZ, l4, l5, l6, l7, fU, fV, fW int32
	var fX, fY, l8, aT, aU, I, fZ, dB, l9, bD, ma, bE, f0, f1, mb, bF int32
	var f2, f3, f4, f5, mc, md, dC, dD, f6, f7, f8, f9, aV, ga, bG, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, d, gk, me, mf, aW, dE, gl, gm int32
	var gn, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, gp, gq int32
	var mt, aX, cu, ah, gr, dF, mu, gs, gt, bH, mv, e, gu, gv, gw, gx int32
	var dG, mw, mx, gy, gz, my, dH, mz, bI, gA, gB, mA, mB, mC, gC, Q int32
	var mD, mE, dI, dJ, gD, gE, gF, gG, bJ, aY, gH, gI, dK, i, gJ, gK int32
	var gL, gM, mF, gN, mG, gO, mH, mI, an, mJ, gP, gQ, gR, gS, bK, mK int32
	var gT, mL, gU, mM, mN, p, gV, gW, C, gX, gY, gZ, mO, mP, mQ, dL int32
	var mR, mS, mT, g0, mU, mV, g1, mW, mX, mY, ao, g2, mZ, m0, m1, g3 int32
	var g4, m2, m3, cv, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, m4, m5 int32
	var ai, m6, hf, m7, hg, m8, m9, R, cw, hh, hi, na, nb, dM, dN, hj int32
	var hk, hl, hm, bL, dO, hn, ho, hp, E, hq, hr, hs, ht, nc, nd, hu int32
	var bM, hv, hw, ne, nf, n, hx, hy, hz, hA, hB, hC, dP, ng, hD, nh int32
	var hE, ni, nj, F, hF, hG, nk, nl, hH, cx, hI, dQ, hJ, hK, hL, hM int32
	var hN, hO, nm, hP, nn, hQ, no, np, S, hR, hS, hT, nq, hU, nr, hV int32
	var ns, nt, aZ, hW, hX, nu, nv, cy, hY, hZ, h0, h1, h2, h3, dR, cz int32
	var nw, nx, h4, h5, ny, dS, nz, bN, h6, h7, nA, nB, nC, h8, T, nD int32
	var h9, nE, ia, nF, nG, U, bO, ib, ic, nH, nI, dT, dU, id, ie, ig int32
	var ih, a0, ii, bP, ij, nJ, ik, j, il, im, in, io, ip, iq, ir, dV int32
	var nK, nL, J, is, it, nM, nN, nO, nP, iu, iv, iw, dW, bQ, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, ix, iy, iz, nQ, iA, nR, iB, nS, nT int32
	var G, iC, iD, nU, nV, iE, f, iF, d6, iG, iH, iI, bR, iJ, iK, iL int32
	var iM, iN, iO, cA, nW, nX, iP, nY, cB, nZ, iQ, n0, n1, o, iR, d7 int32
	var K, iS, iT, n2, n3, n4, d8, n5, n6, n7, iU, n8, n9, iV, oa, ob int32
	var oc, ap, iW, od, oe, of, iX, iY, og, oh, cC, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, bS, oi, i7, oj, ok, H, i8, i9, cD, ol, om, cE, ja int32
	var d9, jb, jc, jd, je, jf, on, jg, oo, jh, op, oq, y, ji, aq, ea int32
	var jj, jk, or, os, ot, ou, ov, cF, jl, jm, jn, jo, jp, jq, jr, js int32
	var cG, ow, ox, oy, oz, oA, jt, ju, jv, jw, jx, eb, jy, jz, jA, jB int32
	var jC, ar, jD, jE, jF, oB, oC, cH, jG, jH, jI, jJ, jK, jL, jM, cI int32
	var cJ, cK, cL, cM, jN, z, A, B, jO, jP, jQ, jR, jS, jT, ec, jU int32
	var ed, cN, cO, aj, ak, jV, bT, bU, bV, jW, cP, q, r, s, t, u int32
	var v, jX, ee, ef, eg, jY, jZ, oD, oE, oF, oG, oH, al, eh, ei, ej int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, cQ int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ek, kf, kg, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, kh, ki, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, el, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, kj, kk, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, kl, km, bd, be, bf, ci, bg int32
	var bh, bi, bj, bk, am, kn, ko, kp, em, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, kq, kr, aE, aF, aG, aH, aI, aJ, aK, aL, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, en, kG, L, de, kH, kI int32
	var df, kJ, kK, cj, dg, oI, oJ, oK, dh, kL, kM, di, kN, kO, kP, ck int32
	var oL, oM, oN, kQ, kR, oO, oP, kS, kT int64
	var oQ, oR float64
	_, _, _, _, _, _, _ = k0, lx, lA, ms, oA, oH, oK
	kU = m.G0
	b = kU - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	eo = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kV
	oL = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oL
	if l3 == 0 {
		goto aa
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto k
	}
	if cl == 0 {
		goto aa
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bt
	case 1:
		goto ab
	case 2:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 56885
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 24961
	kY = m.G10
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, cm+94797, b+80)
	a = m.M
l:
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if di == 0 {
		goto t
	}
	kN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kN {
		goto t
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kO
	if kO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
t:
	kP = m.G1
	Fn4470(m, kP+56862, 111, kP+1187)
	a = m.M
	ck = 0
m:
	m.G0 = b + 160
	return ck
k:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dh == 0 {
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kL {
		goto l
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kM
	if kM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg + 56885
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg + 24961
	oI = m.G10
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, dg+94797, b+112)
	a = m.M
	goto k
bw:
	cj = aM + 2
	goto f
bx:
	cj = aM + 3
	goto f
n:
	k8 = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if k8 != aO {
		goto by
	}
	k9 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[2])))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if eA == 0 {
		goto bz
	}
	lb = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, k, ez)
	a = m.M
	D = lb
bA:
	eB = 113
	if D == 0 {
		en = eB
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
bB:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	cn = m.Env.PyObject_VectorcallMethod(m, le, b+144, int32(-2147483647), eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto v
	}
	dq = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		eG = dq
		goto bC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF
bC:
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if cn == 0 {
		en = eB
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ
	if eJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ac:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		L = eK
		goto e
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	L = eM
e:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de == 0 {
		goto w
	}
	kH = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kH {
		goto w
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kI
	if kI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df == 0 {
		ck = L
		goto m
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kJ {
		ck = L
		goto m
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kK
	if kK != 0 {
		ck = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	ck = L
	goto m
ad:
	eu = (2 - l2) & 3
	if eu == 0 {
		dp = l2
		goto bD
	}
	dn = l2
	do = b + 136 + l2<<2
	ev = eu
bE:
	k3 = *(*int32)(unsafe.Add(a, uint32(do)))
	if k3 == 0 {
		cj = dn
		goto f
	}
	ew = dn + 1
	ex = ev + -1
	if ex != 0 {
		dn = ew
		do = do + 4
		ev = ex
		goto bE
	}
	dp = ew
bD:
	if uint32(l2+1) < 3 {
		goto n
	}
	aM = dp
	aN = b + 136 + dp<<2
bF:
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if k4 == 0 {
		cj = aM
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if k5 != 0 {
		goto bG
	}
	cj = aM + 1
	goto f
bt:
	k1 = m.G1
	k2 = Fn4623(m, l3, ep, b+144, b+136, l2, cl, k1+56885)
	a = m.M
	if k2 < 0 {
		goto k
	}
	goto ad
aa:
	if l2 != 2 {
		goto bv
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = et + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	goto n
ab:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = er + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	kW = m.G1
	kX = Fn4623(m, l3, ep, b+144, b+136, l2, cl, kW+56885)
	a = m.M
	if kX < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ad
bu:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < eq {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = eq + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	goto ab
bG:
	k6 = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if k6 == 0 {
		goto bw
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if k7 == 0 {
		goto bx
	}
	ey = aM + 4
	if ey != 2 {
		aM = ey
		aN = aN + 16
		goto bF
	}
	goto n
u:
	kG = m.G1
	Fn4470(m, kG+56862, en, kG+1187)
	a = m.M
	L = 0
	goto e
by:
	eN = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[5])))
	lg = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, lf, dr, lg)
	a = m.M
	if bu == 0 {
		goto bL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eO {
		N = bu
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eO + 1
	N = bu
ae:
	lk = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[6])))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if eS == 0 {
		goto bM
	}
	lm = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, N, eR)
	a = m.M
	O = lm
bN:
	if O != 0 {
		goto bO
	}
	co = 0
	ft = co
	fu = N
	fv = co
	fw = 115
	fx = co
	fy = co
bP:
	bB = 0
	dW = ft
	bQ = fu
	dX = bB
	dY = bB
	dZ = fv
	d0 = fw
	d1 = fx
	d2 = fy
	d3 = bB
	d4 = bB
	d5 = bB
af:
	ix = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ix {
		goto ag
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iy
	if iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ag:
	iz = 0
	a1 = dW
	a2 = iz
	a3 = dX
	a4 = dY
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d4
	bb = d5
	bc = iz
o:
	if a7 == 0 {
		bW = a1
		bX = a2
		bY = a3
		bZ = a4
		b0 = a5
		b1 = a6
		b2 = a8
		b3 = a9
		b4 = ba
		b5 = bb
		b6 = bc
		goto x
	}
	cR = a1
	cS = a2
	cT = a3
	cU = a4
	cV = a5
	cW = a6
	cX = a7
	cY = a8
	cZ = a9
	c0 = ba
	c1 = bb
	c2 = bc
bQ:
	kh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kh {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ki
	if ki != 0 {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bW = cR
	bX = cS
	bY = cT
	bZ = cU
	b0 = cV
	b1 = cW
	b2 = cY
	b3 = cZ
	b4 = c0
	b5 = c1
	b6 = c2
x:
	el = 0
	if bW == el {
		b7 = bX
		b8 = bY
		b9 = bZ
		ca = b0
		cb = b1
		cc = el
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b6
		goto y
	}
	as = bW
	at = bX
	au = bY
	av = bZ
	aw = b0
	ax = b1
	ay = el
	az = b2
	aA = b3
	aB = b4
	aC = b5
	aD = b6
p:
	kj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kj {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kk
	if kk != 0 {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	b7 = at
	b8 = au
	b9 = av
	ca = aw
	cb = ax
	cc = ay
	cd = az
	ce = aA
	cf = aB
	cg = aC
	ch = aD
y:
	if ca == 0 {
		bd = b7
		be = b8
		bf = b9
		ci = cb
		bg = cc
		bh = cd
		bi = ce
		bj = cf
		bk = cg
		am = ch
		goto q
	}
	c3 = b7
	c4 = b8
	c5 = b9
	c6 = ca
	c7 = cb
	c8 = cc
	c9 = cd
	da = ce
	db = cf
	dc = cg
	dd = ch
bR:
	kl = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kl {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = km
	if km != 0 {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bd = c3
	be = c4
	bf = c5
	ci = c7
	bg = c8
	bh = c9
	bi = da
	bj = db
	bk = dc
	am = dd
q:
	if am == 0 {
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kn {
		goto z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ko
	if ko != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	kp = m.G1
	Fn4470(m, kp+56862, ci, kp+1187)
	a = m.M
	em = 0
	if bi == em {
		aE = em
		aF = bd
		aG = be
		aH = bf
		aI = bg
		aJ = bh
		aK = bj
		aL = bk
		goto A
	}
	bl = em
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
B:
	kq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kq {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kr
	if kr != 0 {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aE = bl
	aF = bm
	aG = bn
	aH = bo
	aI = bp
	aJ = bq
	aK = bs
	aL = bt
A:
	if aK == 0 {
		goto C
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ks {
		goto C
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kt
	if kt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if aG == 0 {
		goto D
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto D
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
D:
	if aL == 0 {
		goto E
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kw {
		goto E
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kx
	if kx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ky {
		goto F
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kz
	if kz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	if aF == 0 {
		goto G
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kA {
		goto G
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kB
	if kB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kC {
		goto H
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kD
	if kD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if aJ == 0 {
		L = aE
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kE {
		L = aE
		goto e
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kF
	if kF != 0 {
		L = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	L = aE
	goto e
bz:
	lc = m.Env.PyObject_GetAttr(m, k, ez)
	a = m.M
	D = lc
	goto bA
I:
	en = 115
	goto u
bL:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto bS
	}
	lh = m.G15
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eP, li)
	a = m.M
	if lj == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eQ = Fn4473(m, dr)
	a = m.M
	if eQ == 0 {
		goto I
	}
	N = eQ
	goto ae
bM:
	ln = m.Env.PyObject_GetAttr(m, N, eR)
	a = m.M
	O = ln
	goto bN
d:
	ek = 0
	kf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kf {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kg
	if kg != 0 {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a1 = W
	a2 = X
	a3 = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ek
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	goto o
ah:
	cQ = 0
	V = j7
	W = cQ
	X = j8
	Y = j9
	Z = ka
	aa = cQ
	ab = kb
	ac = cQ
	ad = kc
	ae = kd
	af = ke
	ag = cQ
	goto d
ai:
	j6 = 0
	j7 = j0
	j8 = j6
	j9 = j1
	ka = j6
	kb = j2
	kc = j3
	kd = j4
	ke = j5
	goto ah
J:
	ej = 0
	j0 = l
	j1 = ej
	j2 = eh
	j3 = ei
	j4 = ej
	j5 = ej
	goto ai
K:
	jY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jY {
		goto aj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jZ
	if jZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	oD = Fn4656(m)
	a = m.M
	if oD != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	oE = m.G1
	oF = m.G24
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+48057, b+64)
	a = m.M
bT:
	al = 0
	a1 = aQ
	a2 = al
	a3 = al
	a4 = al
	a5 = al
	a6 = 115
	a7 = eg
	a8 = al
	a9 = al
	ba = al
	bb = al
	bc = 0
	goto o
a:
	jX = m.G1
	Fn4470(m, jX+56862, q, jX+1187)
	a = m.M
	bl = 0
	bm = r
	bn = c
	bo = s
	bp = t
	bq = u
	br = h
	bs = g
	bt = v
	goto B
ak:
	cP = 0
	q = 116
	r = cP
	s = cP
	t = cP
	u = jW
	v = cP
	goto a
L:
	jW = 0
	goto ak
g:
	bV = 0
	as = bT
	at = bV
	au = c
	av = bV
	aw = bU
	ax = 116
	ay = bV
	az = bV
	aA = h
	aB = g
	aC = bV
	aD = 0
	goto p
al:
	j7 = ah
	j8 = gs
	j9 = c
	ka = 0
	kb = 117
	kc = h
	kd = g
	ke = d
	goto ah
c:
	jV = 0
	q = aj
	r = jV
	s = e
	t = jV
	u = ak
	v = d
	goto a
am:
	aj = 119
	ak = dG
	goto c
r:
	V = p
	W = 0
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = cN
	ad = h
	ae = g
	af = d
	ag = cO
	goto d
M:
	q = 121
	r = i
	s = e
	t = 0
	u = ed
	v = d
	goto a
an:
	jU = 0
	V = ec
	W = jU
	X = jR
	Y = c
	Z = e
	aa = jU
	ab = jS
	ac = jT
	ad = h
	ae = g
	af = d
	ag = ec
	goto d
ao:
	aj = 125
	ak = cz
	goto c
b:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		bl = jO
		bm = z
		bn = c
		bo = e
		bp = A
		bq = B
		br = h
		bs = g
		bt = d
		goto B
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	bl = jQ
	bm = z
	bn = c
	bo = e
	bp = A
	bq = B
	br = h
	bs = g
	bt = d
	goto B
ap:
	jN = 0
	z = jN
	A = jN
	B = j
	goto b
s:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	z = cK
	A = cL
	B = cM
	goto b
aq:
	jA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jA {
		goto ar
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	if jz != 0 {
		goto ap
	}
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jC + 1
bU:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar != 0 {
		goto bV
	}
	jD = 0
	bd = jD
	be = c
	bf = e
	ci = 127
	bg = jD
	bh = j
	bi = h
	bj = g
	bk = d
	am = j
	goto q
as:
	q = 130
	r = f
	s = e
	t = 0
	u = jy
	v = d
	goto a
N:
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = 0
	ab = d7
	ac = eb
	ad = h
	ae = g
	af = d
	ag = o
	goto d
at:
	jx = 0
	z = f
	A = jx
	B = jx
	goto b
au:
	q = 133
	r = f
	s = e
	t = 0
	u = jw
	v = d
	goto a
av:
	V = y
	W = y
	X = f
	Y = c
	Z = e
	aa = jt
	ab = 133
	ac = ju
	ad = h
	ae = g
	af = d
	ag = jv
	goto d
aw:
	ow = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ow
	ox = m.G1
	oy = m.G10
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_Format(m, oz, ox+58379, b)
	a = m.M
	j0 = ah
	j1 = c
	j2 = 117
	j3 = h
	j4 = g
	j5 = d
	goto ai
bW:
	nQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[7])))
	nR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if iB == 0 {
		goto bX
	}
	nS = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, k, iA)
	a = m.M
	G = nS
bY:
	iC = 128
	if G == 0 {
		aj = iC
		ak = cz
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iD {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iD + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	iE = 0
	f = m.Env.PyObject_VectorcallMethod(m, nV, b+144, int32(-2147483646), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iF {
		goto O
	}
	d6 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d6
	if d6 != 0 {
		iH = d6
		goto b0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG
b0:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iI
	if iI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if f == 0 {
		aj = iC
		ak = iE
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR < 1073741824 {
		goto b1
	}
	iJ = m.G5
	if f != iJ {
		goto P
	}
	iK = 0
	z = iJ
	A = iK
	B = iK
	goto b
h:
	lH = m.G12
	if c == lH {
		goto ax
	}
	lI = m.G11
	if c == lI {
		goto ax
	}
	lJ = m.G5
	if c != lJ {
		goto b2
	}
ax:
	lK = m.G12
	fH = base.B2i32(c == lK)
b3:
	if fH == 0 {
		goto b4
	}
	fI = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[4])))
	dz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[9])))
	lM = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dz, lM)
	a = m.M
	if bC == 0 {
		goto b5
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		P = bC
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fJ + 1
	P = bC
ay:
	lQ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[10])))
	lR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fN == 0 {
		goto b6
	}
	lS = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, P, fM)
	a = m.M
	w = lS
b7:
	if w != 0 {
		goto b8
	}
	bT = P
	bU = 0
	goto g
az:
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	c = fC
	h = fD
	g = fE
	goto h
b9:
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fB = x
	fC = bA
	fD = aQ
	fE = aR
	goto az
bO:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto aA
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	lo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lp = m.G21
	if lo == lp {
		goto ca
	}
	eZ = b + 148
	e0 = -2147483647
	aP = 0
	bv = O
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	e1 = 0
	l = Fn4463(m, bv, eZ, e0, e1)
	a = m.M
	if aP == e1 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	e4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if l == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lq = m.G31
	if e6 == lq {
		goto cc
	}
	lr = m.G30
	if e6 != lr {
		goto cd
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e7 != 3 {
		bw = e7
		goto aC
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e9 {
		du = e8
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e9 + 1
	ls = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = ls
ce:
	cq = *(*int32)(unsafe.Add(a, uint32(du)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fa {
		fb = du
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	lt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fb = lt
cf:
	dv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fc <= 1073741823 {
		fk = fc
		dy = dv
		fl = cp
		fm = cq
		goto aD
	}
	bx = dv
	by = cp
	bz = cq
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fn {
		c = bx
		h = by
		g = bz
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	if fo == 0 {
		fB = l
		fC = bx
		fD = by
		fE = bz
		goto az
	}
	c = bx
	h = by
	g = bz
	goto h
ca:
	ds = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eV + 1
cg:
	eW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eW + 1
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eZ = b + 144
	e0 = 2
	aP = dt
	bv = ds
	goto cb
ci:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(lC)+112))
	aQ = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aQ != 0 {
		goto cj
	}
	fr = 0
	ee = lB + 24961
	ef = fr
	eg = fr
	goto K
aH:
	eh = 115
	ei = 0
	goto J
cd:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto ci
	}
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(dy))) = fk + 1
	bx = dy
	by = fl
	bz = fm
	goto aE
ck:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fh + 1
cl:
	cs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fi + 1
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741824 <= fj {
		bx = dx
		by = cr
		bz = cs
		goto aE
	}
	fk = fj
	dy = dx
	fl = cr
	fm = cs
	goto aD
aC:
	if bw < 4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	lu = m.G1
	lv = m.G24
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, lu+94881, b+32)
	a = m.M
	goto aH
cc:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fd == 3 {
		goto ck
	}
	bw = fd
	goto aC
cn:
	dw = 0
	fe = 115
	if bw < dw {
		eh = fe
		ei = dw
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	ff = m.G1
	if bw == 1 {
		goto co
	}
	fg = 24961
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff + fg
	ly = m.G24
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, ff+48057, b+48)
	a = m.M
	eh = fe
	ei = dw
	goto J
co:
	fg = 95378
	goto cp
cj:
	lD = m.G1
	aR = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aR == 0 {
		ee = lD + 95378
		ef = 1
		eg = 0
		goto K
	}
	lE = m.G1
	bA = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bA == 0 {
		ee = lE + 24961
		ef = 2
		eg = aR
		goto K
	}
	fs = 0
	lF = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lG = Fn4653(m, lF, 3)
	a = m.M
	if fs <= lG {
		goto b9
	}
	ft = aQ
	fu = bA
	fv = x
	fw = 115
	fx = aR
	fy = fs
	goto bP
b2:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fG < fF {
		jW = fF
		goto ak
	}
	fH = fG
	goto b3
R:
	gr = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gr)+56))
	if dF == 0 {
		goto aw
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mu == 0 {
		goto aw
	}
	gs = 0
	gt = m.G5
	bH = m.Env.PySlice_New(m, ah, gt, gt)
	a = m.M
	if bH == gs {
		goto al
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	e = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, aO, bH)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aI:
	if e == 0 {
		goto al
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto aJ
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gx
	if gx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	dG = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[11])))
	gy = Fn4654(m, h, mx)
	a = m.M
	if dG <= gy {
		goto cq
	}
	aj = 118
	ak = dG
	goto c
i:
	if aX != 0 {
		ah = aX
		goto R
	}
	cu = 0
	q = 117
	r = cu
	s = cu
	t = cu
	u = cu
	v = d
	goto a
cr:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gm != 0 {
		goto cs
	}
	gq = gp
ct:
	mt = m.Env.PyLong_FromLong(m, gq+9)
	a = m.M
	aX = mt
	goto i
aK:
	mo = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mo
	mp = m.G1
	mq = m.G10
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, mp+58379, b+16)
	a = m.M
	bT = I
	bU = w
	goto g
S:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	me = m.G34
	mf = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[12])))
	if gk != me {
		goto cu
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE&1 == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gl {
		ah = aW
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gl + 1
	ah = aW
	goto R
T:
	fZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+56))
	if dB == 0 {
		goto aK
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if l9 == 0 {
		goto aK
	}
	bD = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bD == 0 {
		bT = I
		bU = w
		goto g
	}
	ma = m.G5
	bE = m.Env.PySlice_New(m, bD, I, ma)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	if bE == 0 {
		bT = I
		bU = w
		goto g
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bF = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, aO, bE)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f2 {
		goto aM
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f3
	if f3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	if bF == 0 {
		bT = I
		bU = w
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto aN
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aN:
	mc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	md = m.G21
	if mc == md {
		goto cw
	}
	aV = 0
	ga = b + 148
	bG = w
	gb = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	gc = 0
	gd = Fn4463(m, bG, ga, gb, gc)
	a = m.M
	if aV == gc {
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ge {
		goto U
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf
	if gf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto aO
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aP:
	if gd == 0 {
		goto L
	}
	d = gd
	goto S
j:
	if aT != 0 {
		I = aT
		goto T
	}
	aU = 0
	c3 = aU
	c4 = c
	c5 = aU
	c6 = w
	c7 = 116
	c8 = aU
	c9 = aU
	da = h
	db = g
	dc = aU
	dd = aU
	goto bR
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fS != 0 {
		goto cz
	}
	fY = fX
cA:
	l8 = m.Env.PyLong_FromLong(m, fY+9)
	a = m.M
	aT = l8
	goto j
b4:
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		d = fU
		goto S
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	d = fW
	goto S
b5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cB
	}
	lN = m.G15
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fK, lO)
	a = m.M
	if lP == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fL = Fn4473(m, dz)
	a = m.M
	if fL == 0 {
		goto L
	}
	P = fL
	goto ay
b6:
	lT = m.Env.PyObject_GetAttr(m, P, fM)
	a = m.M
	w = lT
	goto b7
b8:
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aQ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G34
	lV = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[12])))
	if fQ != lU {
		goto cC
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dA&1 == 0 {
		goto cD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fR {
		I = aS
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR + 1
	I = aS
	goto T
cC:
	l5 = m.G33
	if fQ != l5 {
		goto cE
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(oQ, float64(9)))
	a = m.M
	aT = l6
	goto j
cD:
	fS = dA & 2
	fT = int32(uint32(dA) >> 3)
	if fT == 1 {
		goto cy
	}
	if fT != 2 {
		goto cF
	}
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kQ = oM<<30 | oN
	if fS != 0 {
		goto cG
	}
	kR = kQ
cH:
	lW = m.Env.PyLong_FromLongLong(m, kR+9)
	a = m.M
	aT = lW
	goto j
cF:
	lX = m.G34
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, aS, c)
	a = m.M
	aT = l4
	goto j
cG:
	kR = 0 - kQ
	goto cH
cE:
	l7 = m.Env.PyNumber_Add(m, aS, c)
	a = m.M
	aT = l7
	goto j
cz:
	fY = 0 - fX
	goto cA
cw:
	dC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < f6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = f6 + 1
cI:
	f7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	aV = dD
	ga = b + 144
	bG = dC
	gb = 2
	goto cx
cu:
	ml = m.G33
	if gk != ml {
		goto cK
	}
	oR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oR, float64(9)))
	a = m.M
	aX = mm
	goto i
cv:
	gm = dE & 2
	gn = int32(uint32(dE) >> 3)
	if gn == 1 {
		goto cr
	}
	if gn != 2 {
		goto cL
	}
	oO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kS = oO<<30 | oP
	if gm != 0 {
		goto cM
	}
	kT = kS
cN:
	mg = m.Env.PyLong_FromLongLong(m, kT+9)
	a = m.M
	aX = mg
	goto i
cL:
	mh = m.G34
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, aW, c)
	a = m.M
	aX = mk
	goto i
cM:
	kT = 0 - kS
	goto cN
cK:
	mn = m.Env.PyNumber_Add(m, aW, c)
	a = m.M
	aX = mn
	goto i
cs:
	gq = 0 - gp
	goto ct
cq:
	if gy == 0 {
		goto cO
	}
	gz = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[4])))
	dH = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[13])))
	mz = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, my, dH, mz)
	a = m.M
	if bI == 0 {
		goto cP
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gA {
		Q = bI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gA + 1
	Q = bI
aS:
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mE = m.G21
	if mD == mE {
		goto cQ
	}
	bJ = Q
	aY = 0
	gH = b + 148
	gI = -2147483648
cR:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	i = Fn4463(m, bJ, gH, gI, dK)
	a = m.M
	if aY == dK {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aT:
	if i != 0 {
		goto cS
	}
	aj = 119
	ak = 0
	goto c
cO:
	cz = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[14])))
	h4 = Fn4654(m, h, nx)
	a = m.M
	if cz <= h4 {
		goto cT
	}
	aj = 124
	ak = cz
	goto c
cP:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto cU
	}
	mA = m.G15
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gB, mB)
	a = m.M
	if mC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	gC = Fn4473(m, dH)
	a = m.M
	if gC == 0 {
		goto am
	}
	Q = gC
	goto aS
cQ:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
cV:
	gE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gE {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gE + 1
cW:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto aU
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	bJ = dI
	aY = dJ
	gH = b + 144
	gI = 1
	goto cR
cS:
	mF = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[7])))
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gO == 0 {
		goto cX
	}
	mH = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, k, gN)
	a = m.M
	an = mH
cY:
	if an != 0 {
		goto cZ
	}
	gP = 0
c0:
	gQ = 0
	dW = 0
	bQ = i
	dX = c
	dY = e
	dZ = gP
	d0 = 119
	d1 = gQ
	d2 = gQ
	d3 = h
	d4 = g
	d5 = d
	goto af
cX:
	mI = m.Env.PyObject_GetAttr(m, k, gN)
	a = m.M
	an = mI
	goto cY
c1:
	gR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
	if bK == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	mK = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[15])))
	mL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if gU == 0 {
		goto c2
	}
	mM = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, i, gT)
	a = m.M
	p = mM
c3:
	if p != 0 {
		goto c4
	}
	hc = 0
c5:
	q = 120
	r = i
	s = e
	t = 0
	u = hc
	v = d
	goto a
cZ:
	mJ = m.Env.PyObject_SetItem(m, an, g, i)
	a = m.M
	if 0 <= mJ {
		goto c1
	}
	gP = an
	goto c0
c2:
	mN = m.Env.PyObject_GetAttr(m, i, gT)
	a = m.M
	p = mN
	goto c3
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hd {
		goto aW
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = he
	if he != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[16])))
	ai = Fn4462(m, m5)
	a = m.M
	if ai == 0 {
		ed = hb
		goto M
	}
	m6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[17])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hg == 0 {
		goto c7
	}
	m8 = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ai, hf)
	a = m.M
	R = m8
c8:
	if R != 0 {
		goto c9
	}
	cw = 0
	cR = cw
	cS = i
	cT = c
	cU = e
	cV = cw
	cW = 121
	cX = ai
	cY = cw
	cZ = h
	c0 = g
	c1 = d
	c2 = cw
	goto bQ
c4:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gV + 1
da:
	gW = 120
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		gX = 0
		cN = gX
		cO = gX
		goto r
	}
	gY = 0
	gZ = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[18])))
	mP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[19])))
	mQ = m.Env.PyDict_SetItem(m, C, mO, mP)
	a = m.M
	if mQ < gY {
		cN = gY
		cO = C
		goto r
	}
	dL = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[20])))
	mT = m.Env.PyDict_SetItem(m, C, mS, e)
	a = m.M
	if mT < dL {
		cN = dL
		cO = C
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mU = m.G9
	mV = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[21])))
	if g0 == mU {
		goto db
	}
	mW = m.G32
	if g0 != mW {
		goto dc
	}
db:
	mX = Fn4655(m, d, g1)
	a = m.M
	ao = mX
dd:
	if ao == 0 {
		cN = dL
		cO = C
		goto r
	}
	g2 = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[22])))
	m1 = m.Env.PyDict_SetItem(m, C, m0, ao)
	a = m.M
	if g2 <= m1 {
		goto de
	}
	V = p
	W = g2
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = ao
	ad = h
	ae = g
	af = d
	ag = C
	goto d
dc:
	mY = m.Env.PyObject_GetItem(m, d, g1)
	a = m.M
	ao = mY
	goto dd
de:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cv = m.Env.PyObject_VectorcallMethod(m, m3, b+144, int32(-2147483646), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g9 {
		goto a0
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ha
	if ha != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	hb = 0
	if cv != 0 {
		goto c6
	}
	hc = hb
	goto c5
c7:
	m9 = m.Env.PyObject_GetAttr(m, ai, hf)
	a = m.M
	R = m9
	goto c8
c9:
	hh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hh {
		goto a1
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hi
	if hi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	na = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nb = m.G21
	if na == nb {
		goto df
	}
	bL = R
	dO = 0
	hn = b + 148
	ho = -2147483648
dg:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	E = Fn4463(m, bL, hn, ho, hp)
	a = m.M
	Fn4440(m, dO)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a2:
	if E != 0 {
		goto dh
	}
	ed = 0
	goto M
df:
	dM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hj + 1
di:
	hk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hk {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hk + 1
dj:
	hl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hl {
		goto a3
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hm
	if hm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	bL = dM
	dO = dN
	hn = b + 144
	ho = 1
	goto dg
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hs {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hs + 1
dk:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ht + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	hu = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nd, b+144, int32(-2147483644), hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto a4
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	if bM == 0 {
		jR = i
		jS = 121
		jT = hu
		ec = E
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	n = m.Env.PyObject_VectorcallMethod(m, nf, b+144, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto a5
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	hz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hz {
		goto a6
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hA
	if hA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a6:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	dP = 0
	if n == dP {
		ed = dP
		goto M
	}
	ng = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[26])))
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if hE == 0 {
		goto dm
	}
	ni = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, k, hD)
	a = m.M
	F = ni
dn:
	hF = 122
	if F == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = dP
		v = d
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	hH = 0
	cx = m.Env.PyObject_VectorcallMethod(m, nl, b+144, int32(-2147483646), hH)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hI {
		goto X
	}
	dQ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		hK = dQ
		goto dp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto X
	}
	hK = hJ
dp:
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hL
	if hL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if cx == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = hH
		v = d
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hM {
		goto a8
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hN
	if hN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a8:
	hO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hO + 1
dq:
	nm = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[26])))
	nn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if hQ == 0 {
		goto dr
	}
	no = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	S = no
ds:
	hR = 123
	hS = 0
	if S != 0 {
		goto dt
	}
	hT = 0
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = hT
	aA = h
	aB = g
	aC = d
	aD = hT
	goto p
dm:
	nj = m.Env.PyObject_GetAttr(m, k, hD)
	a = m.M
	F = nj
	goto dn
dr:
	np = m.Env.PyObject_GetAttr(m, k, hP)
	a = m.M
	S = np
	goto ds
dt:
	nq = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[28])))
	nr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if hV == 0 {
		goto du
	}
	ns = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, S, hU)
	a = m.M
	aZ = ns
dv:
	if aZ != 0 {
		goto dw
	}
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = 0
	aA = h
	aB = g
	aC = d
	aD = S
	goto p
du:
	nt = m.Env.PyObject_GetAttr(m, S, hU)
	a = m.M
	aZ = nt
	goto dv
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hW {
		goto a9
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hX
	if hX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cy = m.Env.PyObject_VectorcallMethod(m, nv, b+144, int32(-2147483646), int32(0))
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hY {
		goto ba
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ
	if hZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto bb
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h1
	if h1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bb:
	if cy == 0 {
		q = 123
		r = i
		s = e
		t = n
		u = 0
		v = d
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if !(h2 <= 1073741823) {
		z = i
		A = n
		B = 0
		goto b
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = h3
	dR = 0
	if h3 == dR {
		cJ = cy
		cK = i
		cL = n
		cM = dR
		goto s
	}
	z = i
	A = n
	B = dR
	goto b
cT:
	if h4 == 0 {
		goto bW
	}
	h5 = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[4])))
	dS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[30])))
	nz = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dS, nz)
	a = m.M
	if bN == 0 {
		goto dx
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h6 {
		T = bN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6 + 1
	T = bN
bc:
	nD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[31])))
	nE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ia == 0 {
		goto dy
	}
	nF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	U = nF
dz:
	if U != 0 {
		goto dA
	}
	bO = 0
	as = T
	at = bO
	au = c
	av = e
	aw = bO
	ax = 125
	ay = bO
	az = bO
	aA = h
	aB = g
	aC = d
	aD = bO
	goto p
dx:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto dB
	}
	nA = m.G15
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, h7, nB)
	a = m.M
	if nC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	h8 = Fn4473(m, dS)
	a = m.M
	if h8 == 0 {
		goto ao
	}
	T = h8
	goto bc
dy:
	nG = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	U = nG
	goto dz
dA:
	ib = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ib {
		goto bd
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	if ic != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nI = m.G21
	if nH == nI {
		goto dC
	}
	a0 = 0
	ii = b + 148
	bP = U
	ij = -2147483646
dD:
	nJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ik = 0
	j = Fn4463(m, bP, ii, ij, ik)
	a = m.M
	if a0 == ik {
		goto Y
	}
	il = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < il {
		goto Y
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = im
	if im != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	in = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
be:
	if j != 0 {
		goto dE
	}
	aj = 125
	ak = 0
	goto c
dC:
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < id {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = id + 1
dF:
	ie = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ie {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ie + 1
dG:
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ig {
		goto bf
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ih
	if ih != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	a0 = dU
	ii = b + 144
	bP = dT
	ij = 3
	goto dD
dE:
	ip = m.G5
	if j == ip {
		iq = 0
		z = iq
		A = iq
		B = ip
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ir + 1
dH:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	J = m.Env.PyObject_VectorcallMethod(m, nL, b+144, int32(-2147483647), dV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	if J == 0 {
		q = 126
		r = 0
		s = e
		t = dV
		u = j
		v = d
		goto a
	}
	nM = m.G12
	if J == nM {
		goto bh
	}
	nN = m.G11
	if J == nN {
		goto bh
	}
	nO = m.G5
	if J != nO {
		goto dI
	}
bh:
	nP = m.G12
	jz = base.B2i32(J == nP)
	goto aq
dI:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if iu <= iv {
		jz = iv
		goto aq
	}
	iw = 0
	dW = iu
	bQ = J
	dX = c
	dY = e
	dZ = iw
	d0 = 126
	d1 = iw
	d2 = j
	d3 = h
	d4 = g
	d5 = d
	goto af
bX:
	nT = m.Env.PyObject_GetAttr(m, k, iA)
	a = m.M
	G = nT
	goto bY
P:
	cA = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[33])))
	iP = Fn4654(m, h, nX)
	a = m.M
	if cA <= iP {
		goto dJ
	}
	q = 129
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	if bR == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	iL = m.G5
	if f != iL {
		goto P
	}
	iM = 0
	z = iL
	A = iM
	B = iM
	goto b
bi:
	iN = m.G5
	if f != iN {
		goto P
	}
	iO = 0
	z = iN
	A = iO
	B = iO
	goto b
dJ:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iP == 0 {
		goto dK
	}
	nZ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[15])))
	if cB == 0 {
		goto dL
	}
	n0 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, iQ)
	a = m.M
	o = n0
dM:
	if o == 0 {
		jy = cA
		goto as
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iR + 1
dN:
	d7 = 130
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto dO
	}
	jR = f
	jS = d7
	jT = 0
	ec = o
	goto an
dK:
	oi = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[34])))
	if cB == 0 {
		goto dP
	}
	oj = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, i7)
	a = m.M
	H = oj
dQ:
	i8 = 132
	if H != 0 {
		goto dR
	}
	q = i8
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
dL:
	n1 = m.Env.PyObject_GetAttr(m, f, iQ)
	a = m.M
	o = n1
	goto dM
dO:
	iS = 0
	iT = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[18])))
	n3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[19])))
	n4 = m.Env.PyDict_SetItem(m, K, n2, n3)
	a = m.M
	if n4 < iS {
		eb = iS
		goto N
	}
	d8 = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[20])))
	n7 = m.Env.PyDict_SetItem(m, K, n6, e)
	a = m.M
	if n7 < d8 {
		eb = d8
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n8 = m.G9
	n9 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[21])))
	if iU == n8 {
		goto dS
	}
	oa = m.G32
	if iU != oa {
		goto dT
	}
dS:
	ob = Fn4655(m, d, iV)
	a = m.M
	ap = ob
dU:
	if ap == 0 {
		eb = d8
		goto N
	}
	iW = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[22])))
	of = m.Env.PyDict_SetItem(m, K, oe, ap)
	a = m.M
	if iW <= of {
		goto dV
	}
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = ap
	ab = d7
	ac = iW
	ad = h
	ae = g
	af = d
	ag = o
	goto d
dT:
	oc = m.Env.PyObject_GetItem(m, d, iV)
	a = m.M
	ap = oc
	goto dU
dV:
	iX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iX {
		goto bj
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iY
	if iY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	cC = m.Env.PyObject_VectorcallMethod(m, oh, b+144, int32(-2147483646), int32(0))
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		goto bl
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	if cC == 0 {
		jy = 0
		goto as
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto at
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	bS = 0
	if i6 == bS {
		cJ = cC
		cK = f
		cL = bS
		cM = bS
		goto s
	}
	z = f
	A = bS
	B = bS
	goto b
dP:
	ok = m.Env.PyObject_GetAttr(m, f, i7)
	a = m.M
	H = ok
	goto dQ
dR:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i9 + 1
dW:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cD
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	cE = m.Env.PyObject_VectorcallMethod(m, om, b+144, int32(-2147483647), cD)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ja {
		goto Z
	}
	d9 = ja + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if d9 != 0 {
		jc = d9
		goto dX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jb {
		goto Z
	}
	jc = jb
dX:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jd
	if jd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if cE == 0 {
		q = i8
		r = f
		s = e
		t = 0
		u = cD
		v = d
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < je {
		goto bn
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jf
	if jf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	on = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[15])))
	oo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if jh == 0 {
		goto dY
	}
	op = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, f, jg)
	a = m.M
	y = op
dZ:
	if y == 0 {
		jw = cD
		goto au
	}
	ji = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ji {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ji + 1
d0:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq != 0 {
		goto d1
	}
	ea = 0
	jt = ea
	ju = ea
	jv = ea
	goto av
dY:
	oq = m.Env.PyObject_GetAttr(m, f, jg)
	a = m.M
	y = oq
	goto dZ
d1:
	jj = 0
	jk = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[18])))
	os = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[35])))
	ot = m.Env.PyDict_SetItem(m, aq, or, os)
	a = m.M
	if !(jj <= ot) {
		jt = 0
		ju = jj
		jv = aq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	cF = m.Env.PyObject_VectorcallMethod(m, ov, b+144, int32(-2147483646), int32(0))
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jl {
		goto bo
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jm
	if jm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	jn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jn {
		goto bp
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jo
	if jo != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bp:
	jp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jp {
		goto bq
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jq
	if jq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	if cF == 0 {
		jw = 0
		goto au
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jr {
		goto at
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = js
	cG = 0
	if js != 0 {
		z = f
		A = cG
		B = cG
		goto b
	}
	cJ = cF
	cK = f
	cL = cG
	cM = cG
	goto s
bV:
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jF {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jF + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	cH = m.Env.PyObject_VectorcallMethod(m, oC, b+144, int32(-2147483646), int32(0))
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jG {
		goto br
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jH
	if jH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	jI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	if cH == 0 {
		jK = 0
		q = 127
		r = jK
		s = e
		t = jK
		u = j
		v = d
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jL {
		goto ap
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jM
	cI = 0
	if jM != 0 {
		z = cI
		A = cI
		B = j
		goto b
	}
	cJ = cH
	cK = cI
	cL = cI
	cM = j
	goto s
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, lt, b, ez, c7, c8, eA, c9, eB, da, eC, lu, lv, eD, lw, bQ int32
	var eE, db, eF, lx, eG, ly, eH, dc, lz, bR, lA, lB, lC, bS, eI, eJ int32
	var bT, eK, eL, bU, eM, dd, de, df, eN, lD, bV, eO, dg, lE, eP, lF int32
	var eQ, d, g, eR, eS, eT, eU, lG, dh, lH, bv, eV, aQ, lI, eW, eX int32
	var eY, lJ, lK, lL, bW, eZ, e0, bX, e1, e2, e3, e4, lM, lN, lO, e5 int32
	var aR, e6, e7, bY, di, lP, lQ, lR, e8, e9, lS, lT, T, fa, fb, fc int32
	var lU, lV, e, fd, dj, fe, ff, fg, lW, bZ, lX, lY, fh, lZ, fi, l4 int32
	var l5, fj, fk, l6, fl, fm, fn, l7, fo, l8, l9, fp, fq, ma, fr, fs int32
	var mb, mc, md, me, mf, ft, mg, fu, mh, mi, mj, mk, b0, fv, dk, ml int32
	var mm, s, fw, fx, mn, fy, mo, mp, fz, fA, b1, fB, mq, fC, dl, fD int32
	var fE, bw, mr, ms, mt, mu, mv, dm, fF, mw, fG, fH, mx, my, mz, mA int32
	var b2, fI, dn, fJ, fK, do, fL, bx, by, fM, fN, mB, S, fO, fP, mC int32
	var dp, au, bz, fQ, mD, mE, mF, fR, fS, fT, fU, fV, U, V, mG, fW int32
	var mH, fX, mI, mJ, fY, fZ, mK, f0, f1, f2, mL, f3, mM, f4, mN, mO int32
	var f5, f6, mP, f7, f8, f9, ga, gb, mQ, mR, mS, mT, gc, gd, mU, dq int32
	var mV, bA, ge, gf, mW, mX, mY, mZ, m0, gg, X, m1, gh, m2, gi, m3 int32
	var m4, Y, m5, bB, gj, gk, m6, m7, dr, ds, gl, gm, gn, gp, gq, bC int32
	var aS, gr, c, gs, gt, gu, gv, gw, m8, m9, na, dt, nb, gx, nc, nd int32
	var ne, nf, aT, ng, gy, nh, ni, bD, gz, gA, nj, du, gB, nk, gC, gD int32
	var aj, b3, gE, gF, nl, nm, gG, x, gH, gI, nn, no, np, nq, nr, gJ int32
	var gK, ns, dv, nt, nu, nv, ak, gL, nw, gM, nx, gN, ny, nz, av, nA int32
	var gO, gP, gQ, nB, gR, gS, nC, gT, nD, gU, nE, nF, al, nG, gV, nH int32
	var gW, nI, gX, nJ, nK, gY, gZ, nL, g0, g1, nM, g2, nN, g3, nO, nP int32
	var am, nQ, g4, nR, g5, nS, g6, nT, nU, g7, g8, nV, g9, ha, hb, hc int32
	var nW, nX, dw, nY, nZ, n0, n1, bE, hd, n2, dx, he, n3, hf, hg, W int32
	var hh, n4, n5, n6, b4, hi, n7, dy, n8, bF, hj, hk, n9, oa, ob, hl int32
	var Z, oc, hm, od, hn, oe, of, aw, ho, hp, hq, hr, hs, ht, hu, og int32
	var dz, oh, bG, hv, hw, oi, oj, ok, hx, aa, ol, hy, om, hz, on, oo int32
	var ax, hA, hB, hC, hD, hE, op, hF, oq, hG, or, os, an, hH, ot, hI int32
	var ou, hJ, ov, ow, ay, hK, dA, dB, hL, aU, b5, hM, hN, hO, hP, ox int32
	var hQ, oy, hR, oz, oA, ao, oB, hS, oC, hT, oD, oE, az, hU, b6, hV int32
	var b7, dC, hW, hX, hY, hZ, h0, h1, h2, b8, dD, oF, oG, h3, oH, oI int32
	var bH, dE, h4, h5, h6, ab, h7, ap, h8, b9, ca, cb, h9, dF, dG, dH int32
	var dI, dJ, ia, aV, aW, cc, ib, aA, ic, oJ, dK, id, oK, oL, C, oM int32
	var oN, ie, ig, oO, ih, oP, dL, cd, ii, q, ij, ik, il, im, oQ, oR int32
	var dM, f, in, io, oS, dN, oT, oU, oV, oW, ip, iq, oX, ir, is, oY int32
	var oZ, it, o0, iu, iv, o1, dO, iw, o2, o3, D, o4, ix, o5, iy, o6 int32
	var iz, iA, o7, o8, dP, A, iB, iC, iD, o9, pa, pb, pc, iE, iF, iG int32
	var pd, iH, pe, iI, pf, pg, aB, ph, pi, E, dQ, iJ, iK, iL, iM, iN int32
	var aX, iO, dR, aC, iP, iQ, pj, pk, iR, iS, dS, aD, ce, iT, iU, iV int32
	var iW, iX, iY, aY, iZ, i0, i1, i2, i3, u, y, v, i4, i5, pl, pm int32
	var dT, w, i6, i7, pn, po, pp, pq, i8, i9, pr, ps, ja, jb, jc, pt int32
	var jd, dU, je, B, cf, pu, pv, jf, pw, px, py, aZ, cg, jg, jh, ji int32
	var jj, a0, pz, pA, pB, a1, jk, jl, ch, jm, jn, jo, jp, jq, jr, js int32
	var jt, bI, pC, ju, jv, jw, ci, dV, dW, dX, dY, dZ, F, P, Q, R int32
	var jx, jy, pD, pE, jz, z, jA, jB, pF, jC, pG, pH, pI, pJ, bJ, d0 int32
	var jD, jE, pK, jF, pL, pM, pN, pO, pP, jG, pQ, jH, pR, bK, jI, pS int32
	var jJ, cj, jK, jL, ck, jM, jN, jO, jP, jQ, jR, jS, jT, jU, G, H int32
	var I, J, r, t, pT, jV, jW, pU, pV, pW, jX, pX, jY, d1, pY, d2 int32
	var pZ, jZ, p0, p1, p2, p3, a2, d3, j0, p4, p5, bL, j1, j2, cl, j3 int32
	var j4, j5, j6, p6, d4, p7, bM, j7, j8, p8, p9, qa, j9, ac, qb, ka int32
	var qc, kb, qd, qe, ad, kc, kd, ke, qf, qg, d5, d6, kf, kg, kh, ki int32
	var kj, kk, bN, a3, aq, kl, km, kn, ko, qh, qi, kp, cm, kq, kr, ae int32
	var aE, ks, kt, a4, ku, kv, kw, kx, qj, ky, qk, kz, ql, qm, kA, qn int32
	var kB, qo, kC, qp, qq, kD, kE, aF, aG, cn, co, cp, cq, cr, cs, ct int32
	var cu, kF, cv, d7, kG, kH, K, L, N, O, d8, h, i, j, k, l int32
	var n, o, p, kI, d9, ea, eb, ec, ed, ee, ef, kJ, kK, kL, qr, qs int32
	var kM, kN, qt, qu, qv, qw, kO, cw, af, ag, ah, ai, eg, cx, cy, cz int32
	var cA, cB, cC, cD, cE, kP, cF, a5, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var kQ, kR, eh, ei, ej, ek, el, em, en, eo, ep, a6, a7, a8, ar, a9 int32
	var ba, bb, bc, bd, be, kS, kT, eq, er, es, et, eu, ev, ew, ex, ey int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, kU, kV, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, bf, bg, bh, bi, bj, bk, bl, bm, kW, kX, cX, cY, cZ int32
	var c0, c1, c2, c3, kY, kZ, k0, k1, k2, k3, k4, k5, bn, bo, bp, bq int32
	var br, bs, bt, bu, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var as, aP, at, li, lj, lk, ll, c4, lm, ln, c5, lo, lp, c6, lq, lr int32
	var bO int32
	var qx, qy int64
	var ls, qz float64
	_, _, _, _, _, _ = lC, lI, lL, mu, mz, qv
	bP = 0
	lt = m.G0
	b = lt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ez = m.G1
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qy
	if l3 == bP {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto x
	}
	if c7 == 0 {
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
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 68530
	lI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bF
	}
	eW = aQ + 7248
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	if l2 < 1 {
		goto bH
	}
	eX = 3
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eX
	if l2 < 1 {
		goto bJ
	}
	eY = aQ + 24961
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	lJ = m.G10
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, aQ+94797, b)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eZ {
		goto y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = e0
	if e0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	e3 = m.G1
	Fn4859(m, e3+68371, 206, e3+1878)
	a = m.M
	bO = 0
m:
	m.G0 = b + 144
	return bO
j:
	li = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < li {
		goto Y
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lj
	if lj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	if at == 0 {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lk {
		goto A
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ll
	if ll != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c4 == 0 {
		goto B
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto B
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c5 == 0 {
		goto C
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto C
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c6 == 0 {
		bO = as
		goto m
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		bO = as
		goto m
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		bO = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bO = as
	goto m
D:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto Z
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k7
	if k7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if bq == 0 {
		goto E
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k8 {
		goto E
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k9
	if k9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < la {
		goto F
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lb
	if lb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bu == 0 {
		goto G
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lc {
		goto G
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ld
	if ld != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	le = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < le {
		goto H
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lf
	if lf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if br == 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lg {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lh
	if lh != 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	as = bn
	aP = bo
	at = bp
	goto j
aa:
	bn = 0
	bo = kZ
	bp = k0
	bq = k1
	br = k2
	bs = k3
	bt = k4
	bu = k5
	goto D
n:
	kY = m.G1
	Fn4859(m, kY+68371, c3, kY+1878)
	a = m.M
	kZ = cX
	k0 = cY
	k1 = cZ
	k2 = 0
	k3 = c0
	k4 = c1
	k5 = c2
	goto aa
o:
	kW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kW {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kX
	if kX != 0 {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	cX = bg
	cY = bh
	cZ = bi
	c0 = bj
	c1 = bk
	c2 = bl
	c3 = bm
	goto n
f:
	if aH == 0 {
		cX = aI
		cY = aJ
		cZ = aK
		c0 = aL
		c1 = aM
		c2 = aN
		c3 = aO
		goto n
	}
	bf = aH
	bg = aI
	bh = aJ
	bi = aK
	bj = aL
	bk = aM
	bl = aN
	bm = aO
	goto o
ab:
	kU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kU {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kV
	if kV != 0 {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cO
	aI = cP
	aJ = cQ
	aK = cR
	aL = cS
	aM = cT
	aN = cU
	aO = cW
	goto f
ac:
	if ex == 0 {
		aH = eq
		aI = er
		aJ = es
		aK = et
		aL = eu
		aM = ev
		aN = ew
		aO = ey
		goto f
	}
	cO = eq
	cP = er
	cQ = es
	cR = et
	cS = eu
	cT = ev
	cU = ew
	cV = ex
	cW = ey
	goto ab
g:
	kS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kS {
		goto ad
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kT
	if kT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	eq = a6
	er = a7
	es = be
	et = a8
	eu = a9
	ev = ba
	ew = bb
	ex = bc
	ey = bd
	goto ac
ae:
	if ei != 0 {
		goto bL
	}
	aH = eh
	aI = ej
	aJ = ep
	aK = ek
	aL = el
	aM = em
	aN = en
	aO = eo
	goto f
p:
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kQ {
		goto af
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kR
	if kR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	eh = cF
	ei = cN
	ej = cG
	ek = cH
	el = cI
	em = cJ
	en = cK
	eo = cL
	ep = cM
	goto ae
q:
	kP = 0
	cF = kP
	a5 = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
	cM = cE
	cN = kP
	goto p
c:
	eg = 0
	cx = af
	cy = d
	cz = ag
	cA = eg
	cB = eg
	cC = eg
	cD = ah
	cE = ai
	goto q
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kK {
		goto ah
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kL
	if kL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	qr = m.G5
	qs = Fn4858(m)
	a = m.M
	if qs != 0 {
		kO = qr
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	kM = m.G1
	if au != 0 {
		goto bN
	}
	kN = 24961
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kM + kN
	qt = m.G24
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, kM+48057, b+64)
	a = m.M
	qw = m.G5
	kO = qw
bM:
	cw = 0
	eq = 0
	er = d
	es = kO
	et = cw
	eu = cw
	ev = cw
	ew = cw
	ex = au
	ey = 249
	goto ac
I:
	ef = 0
	a6 = d9
	a7 = d
	a8 = ef
	ar = ea
	a9 = eb
	ba = ef
	bb = ef
	bc = ec
	bd = ed
	be = ee
	goto g
a:
	kI = m.G1
	Fn4859(m, kI+68371, h, kI+1878)
	a = m.M
	kZ = i
	k0 = j
	k1 = k
	k2 = l
	k3 = n
	k4 = o
	k5 = p
	goto aa
b:
	d8 = 0
	h = K
	i = d
	j = L
	k = N
	l = d8
	n = d8
	o = O
	p = d8
	goto a
ai:
	kH = 0
	K = 254
	L = kG
	N = kH
	O = kH
	goto b
J:
	K = 256
	L = cv
	N = cv
	O = d7
	goto b
aj:
	h = kF
	i = F
	j = R
	k = c
	l = jz
	n = P
	o = f
	p = Q
	goto a
r:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	h = co
	i = cp
	j = cq
	k = cr
	l = 0
	n = cs
	o = ct
	p = cu
	goto a
d:
	pT = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[39])))
	if r == jV {
		goto bP
	}
	jW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pU = m.G34
	if jW != pU {
		goto bQ
	}
	pV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = pV & 1
ak:
	if d1 == 0 {
		goto bR
	}
bP:
	pY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[44])))
	pZ = m.G5
	if d2 == pZ {
		goto bS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(jZ)+84))
	p1 = m.G20
	if jZ == p1 {
		goto al
	}
	if p0&268435456 == 0 {
		goto al
	}
bS:
	p2 = m.Env.PyNumber_Remainder(m, d2, t)
	a = m.M
	a2 = p2
bT:
	d3 = 303
	if a2 != 0 {
		goto bU
	}
	aF = d3
	aG = 0
h:
	h = aF
	i = t
	j = r
	k = G
	l = aG
	n = H
	o = I
	p = J
	goto a
am:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	G = jP
	H = jQ
	I = jR
	J = jS
	r = jT
	t = jU
	goto d
an:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if ib != 0 {
		goto bV
	}
	if 1073741823 < aA {
		goto ao
	}
	ic = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	oJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[45])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[45])))
	C = oL
k:
	oM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oN = m.G34
	if oM != oN {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	if ie <= 1073741823 {
		goto bX
	}
	q = C
K:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto ap
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
bY:
	im = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dM = 0
	f = m.Env.PyObject_VectorcallMethod(m, oR, b+112, int32(-2147483646), dM)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		goto aq
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	if io != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	oS = m.G5
	if f != 0 {
		goto bZ
	}
	dN = 0
	h = 259
	i = q
	j = oS
	k = c
	l = dN
	n = dN
	o = dN
	p = dM
	goto a
i:
	cc = 0
	bn = e
	bo = d
	bp = aV
	bq = aW
	br = cc
	bs = cc
	bt = cc
	bu = cc
	goto D
ar:
	ia = 0
	K = 292
	L = g
	N = ia
	O = ia
	goto b
L:
	dJ = 0
	bf = dF
	bg = d
	bh = dG
	bi = dJ
	bj = dH
	bk = dJ
	bl = dJ
	bm = dI
	goto o
as:
	h9 = 0
	K = 293
	L = g
	N = h9
	O = h9
	goto b
s:
	K = b9
	L = ca
	N = cb
	O = 0
	goto b
t:
	h8 = m.G1
	Fn4859(m, h8+68371, 237, h8+1878)
	a = m.M
	as = 0
	aP = d
	at = g
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e6 = b + 116
	e7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[42])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[43])))
	if di != lP {
		goto b0
	}
	e8 = 24
b1:
	e9 = *(*int32)(unsafe.Add(a, uint32(bY+e8)))
	if e9 == 0 {
		goto at
	}
	lS = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bY, e6, -2147483646, 0)
	a = m.M
	T = lS
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto au
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	if T == 0 {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eR
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.Env.PyObject_VectorcallMethod(m, lV, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto N
	}
	dj = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		ff = dj
		goto b4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe
b4:
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	if e == 0 {
		goto t
	}
	lW = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != lW {
		goto b5
	}
	lX = m.G34
	if bZ != lX {
		goto b6
	}
	lY = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[49])))
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lZ)+76))
	if fi == 0 {
		goto b7
	}
	l4 = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, d)
	a = m.M
	fj = l4
b8:
	fk = 0
	l6 = m.G5
	if fk <= fj {
		goto b9
	}
	K = 241
	L = l6
	N = fk
	O = 0
	goto b
ca:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto cb
	}
	lM = m.G15
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, e4, lN)
	a = m.M
	if lO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e5 = Fn4855(m, dh)
	a = m.M
	if e5 == 0 {
		goto t
	}
	aR = e5
	goto M
u:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
cd:
	eU = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[40])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[41])))
	lH = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lG, dh, lH)
	a = m.M
	if bv == 0 {
		goto ca
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eV {
		aR = bv
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eV + 1
	aR = bv
	goto M
U:
	switch l2 + -1 {
	case 0:
		dd = 0
		de = bP
		goto av
	case 1:
		eL = bP
		goto aw
	case 2:
		goto ce
	default:
		goto bE
	}
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto l
V:
	lu = m.G1
	lv = Fn4959(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+68530)
	a = m.M
	if lv < 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eD != 0 {
		db = eD
		goto cf
	}
	lw = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[39])))
	eE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eE {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eE + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	db = bQ
cf:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eF != 0 {
		dc = eF
		goto ch
	}
	lx = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < eG {
		goto ci
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = eG + 1
ci:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	dc = eH
ch:
	if l2 != 0 {
		d = db
		g = dc
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lz != 0 {
		d = db
		g = dc
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 95378
	lA = m.G10
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+94797, b+80)
	a = m.M
	goto x
W:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	goto V
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eB + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	goto W
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eA + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	goto X
av:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eN {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eN + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	if dd != 0 {
		dg = dd
		goto cn
	}
	lD = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[39])))
	eO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	dg = bV
cn:
	if de != 0 {
		d = dg
		g = de
		goto u
	}
	lE = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < eP {
		goto cp
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = eP + 1
cp:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	d = dg
	g = eQ
	goto u
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	dd = bU
	de = eL
	goto av
ce:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eK + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	eL = bT
	goto aw
bF:
	eW = aQ + 7675
	goto bG
bH:
	eX = 1
	goto bI
bJ:
	eY = aQ + 95378
	goto bK
at:
	lT = m.Env.PyObject_VectorcallDict(m, bY, e6, int32(-2147483646), int32(0))
	a = m.M
	T = lT
	goto b2
b0:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(di)+85)))
	if lQ&8 == 0 {
		goto at
	}
	lR = *(*int32)(unsafe.Add(a, uint32(di)+28))
	e8 = lR
	goto b1
b5:
	n4 = m.G34
	if bZ != n4 {
		goto ax
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n6 = m.G34
	if n5 != n6 {
		goto ax
	}
	b4 = 0
	G = b4
	H = b4
	I = b4
	J = b4
	r = g
	t = d
	goto d
b6:
	md = m.G33
	if bZ == md {
		goto ay
	}
	me = m.G33
	mf = m.Env.PyType_IsSubtype(m, bZ, me)
	a = m.M
	if mf != 0 {
		goto ay
	}
	ft = 0
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mg)+84))
	if fu < ft {
		gc = fu
		goto az
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[50])))
	mj = m.Env.PyObject_HasAttrWithError(m, d, mi)
	a = m.M
	mk = m.G5
	b0 = 0
	switch mj + 1 {
	case 0:
		h = 247
		i = d
		j = mk
		k = ft
		l = b0
		n = b0
		o = b0
		p = b0
		goto a
	case 1:
		goto cs
	default:
	}
ay:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fv + 1
ct:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	s = m.Env.PyObject_VectorcallMethod(m, mm, b+112, int32(-2147483647), dk)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	mn = m.G5
	if s != 0 {
		goto cu
	}
	K = 249
	L = mn
	N = dk
	O = 0
	goto b
b7:
	l5 = m.Env.PyObject_SetAttr(m, e, fh, d)
	a = m.M
	fj = l5
	goto b8
b9:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[51])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[52])))
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l7)+76))
	if fo == 0 {
		goto cv
	}
	l8 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, e, fn, fm)
	a = m.M
	fp = l8
cw:
	fq = 0
	ma = m.G5
	if fq <= fp {
		goto cx
	}
	K = 242
	L = ma
	N = fq
	O = 0
	goto b
cv:
	l9 = m.Env.PyObject_SetAttr(m, e, fn, fm)
	a = m.M
	fp = l9
	goto cw
cx:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	fs = 0
	mb = m.G5
	if 1073741823 < fr {
		aV = mb
		aW = fs
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
	mc = m.G5
	aV = mc
	aW = fs
	goto i
az:
	if gc&268435456 == 0 {
		goto cy
	}
	gd = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[40])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[53])))
	mV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, mU, dq, mV)
	a = m.M
	if bA == 0 {
		goto cz
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		X = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge + 1
	X = bA
aB:
	m1 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[54])))
	m2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gi == 0 {
		goto cA
	}
	m3 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, X, gh)
	a = m.M
	Y = m3
cB:
	m5 = m.G5
	if Y != 0 {
		goto cC
	}
	bB = 0
	cO = bB
	cP = d
	cQ = m5
	cR = bB
	cS = bB
	cT = bB
	cU = bB
	cV = X
	cW = 254
	goto ab
cs:
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	gc = mT
	goto az
cu:
	fy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mo = m.G31
	if fy == mo {
		goto cD
	}
	mp = m.G30
	if fy != mp {
		goto cE
	}
	fz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fz != 2 {
		bw = fz
		goto aC
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fB {
		fC = fA
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fB + 1
	mq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fC = mq
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if fD <= 1073741823 {
		fK = fD
		do = dl
		fL = b1
		goto aD
	}
	bx = dl
	by = b1
aE:
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		U = bx
		V = by
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN == 0 {
		fT = s
		fU = bx
		fV = by
		goto aF
	}
	U = bx
	V = by
v:
	mG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[49])))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if fX == 0 {
		goto cG
	}
	mI = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, e, fW, V)
	a = m.M
	fY = mI
cH:
	fZ = 0
	mK = m.G5
	f0 = 249
	if fZ <= fY {
		goto cI
	}
	d9 = fZ
	ea = U
	eb = 0
	ec = V
	ed = f0
	ee = mK
	goto I
aF:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	U = fU
	V = fV
	goto v
cE:
	mB = m.G5
	S = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if S != 0 {
		goto cJ
	}
	af = s
	ag = 0
	ah = 249
	ai = mB
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(do))) = fK + 1
	bx = do
	by = fL
	goto aE
cK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fI + 1
cL:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741824 <= fJ {
		bx = dn
		by = b2
		goto aE
	}
	fK = fJ
	do = dn
	fL = b2
	goto aD
aC:
	if bw < 3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mr = m.G1
	ms = m.G24
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, mr+94881, b+32)
	a = m.M
	mv = m.G5
	af = s
	ag = 0
	ah = 249
	ai = mv
	goto c
cD:
	fE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fE == 2 {
		goto cK
	}
	bw = fE
	goto aC
cM:
	dm = 0
	fF = 249
	mw = m.G5
	if bw < dm {
		af = s
		ag = dm
		ah = fF
		ai = mw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	fG = m.G1
	if bw == 1 {
		goto cN
	}
	fH = 24961
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	mx = m.G24
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, fG+48057, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 95378
	goto cO
cJ:
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fO {
		goto aG
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fP
	if fP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	mC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	au = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if au == 0 {
		kJ = 0
		goto ag
	}
	bz = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bz == 0 {
		kJ = 1
		goto ag
	}
	fQ = 0
	mD = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	mE = Fn4853(m, mD, 2)
	a = m.M
	mF = m.G5
	if !(fQ <= mE) {
		d9 = S
		ea = bz
		eb = fQ
		ec = au
		ed = 249
		ee = mF
		goto I
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		U = bz
		V = au
		goto v
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		U = bz
		V = au
		goto v
	}
	fT = S
	fU = bz
	fV = au
	goto aF
cG:
	mJ = m.Env.PyObject_SetAttr(m, e, fW, V)
	a = m.M
	fY = mJ
	goto cH
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	mL = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[52])))
	mM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(mM)+76))
	if f4 == 0 {
		goto cP
	}
	mN = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, e, f3, U)
	a = m.M
	f5 = mN
cQ:
	f6 = 0
	mP = m.G5
	if f6 <= f5 {
		goto cR
	}
	f7 = 0
	d9 = f6
	ea = U
	eb = f7
	ec = f7
	ed = f0
	ee = mP
	goto I
cP:
	mO = m.Env.PyObject_SetAttr(m, e, f3, U)
	a = m.M
	f5 = mO
	goto cQ
cR:
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	gb = 0
	mQ = m.G5
	if 1073741823 < ga {
		aV = mQ
		aW = gb
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ga + 1
	mR = m.G5
	aV = mR
	aW = gb
	goto i
cy:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[55])))
	nv = m.G5
	ak = Fn4843(m, nu)
	a = m.M
	if ak != 0 {
		goto cS
	}
	gL = 0
	K = 280
	L = nv
	N = gL
	O = gL
	goto b
cz:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cT
	}
	mW = m.G15
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.G5
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gf, mX)
	a = m.M
	if mZ == 0 {
		kG = mY
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	m0 = m.G5
	gg = Fn4855(m, dq)
	a = m.M
	if gg == 0 {
		kG = m0
		goto ai
	}
	X = gg
	goto aB
cA:
	m4 = m.Env.PyObject_GetAttr(m, X, gh)
	a = m.M
	Y = m4
	goto cB
cC:
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	m6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m7 = m.G21
	if m6 == m7 {
		goto cU
	}
	gq = b + 116
	bC = Y
	aS = 0
	gr = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	c = Fn4845(m, bC, gq, gr)
	a = m.M
	if aS == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gs {
		goto O
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gt
	if gt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	gu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gu {
		goto aK
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gv
	if gv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	gw = 0
	m8 = m.G5
	if c != 0 {
		goto cW
	}
	K = 254
	L = m8
	N = 0
	O = gw
	goto b
cU:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gl {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gl + 1
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gm {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gm + 1
cY:
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto aL
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	gq = b + 112
	bC = dr
	aS = ds
	gr = 2
	goto cV
cW:
	m9 = m.G5
	if c != m9 {
		goto cZ
	}
	na = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[56])))
	nb = m.G5
	if dt == nb {
		goto c0
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(gx)+84))
	nd = m.G20
	if gx == nd {
		goto aM
	}
	if nc&268435456 == 0 {
		goto aM
	}
c0:
	ne = m.Env.PyNumber_Remainder(m, dt, d)
	a = m.M
	aT = ne
c1:
	ng = m.G5
	if aT == 0 {
		cv = ng
		d7 = gw
		goto J
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	nh = m.G24
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	bD = Fn4845(m, ni, b+116, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aN:
	nj = m.G5
	if bD == 0 {
		cv = nj
		d7 = gy
		goto J
	}
	du = 0
	Fn4891(m, bD, du, du)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(bD)))
	nk = m.G5
	if 1073741823 < gB {
		cv = nk
		d7 = du
		goto J
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gC
	gD = 256
	aj = 0
	b3 = m.G5
	if gC == aj {
		cn = bD
		co = gD
		cp = d
		cq = b3
		cr = b3
		cs = aj
		ct = aj
		cu = aj
		goto r
	}
	h = gD
	i = d
	j = b3
	k = b3
	l = aj
	n = aj
	o = aj
	p = aj
	goto a
cZ:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gE + 1
c2:
	gF = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gG = 0
	x = m.Env.PyObject_VectorcallMethod(m, nm, b+112, int32(-2147483646), gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gH {
		goto aO
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gI
	if gI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	nn = m.G5
	if x != 0 {
		goto c3
	}
	K = 258
	L = nn
	N = c
	O = gG
	goto b
aM:
	nf = m.Env.PyUnicode_Format(m, dt, d)
	a = m.M
	aT = nf
	goto c1
c3:
	no = m.G12
	if x == no {
		goto aP
	}
	np = m.G11
	if x == np {
		goto aP
	}
	nq = m.G5
	if x != nq {
		goto c4
	}
aP:
	nr = m.G12
	ib = base.B2i32(x == nr)
	goto an
c4:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ns = m.G5
	if gJ <= gK {
		ib = gK
		goto an
	}
	dv = 0
	eh = dv
	ei = x
	ej = d
	ek = c
	el = dv
	em = gJ
	en = dv
	eo = 258
	ep = ns
	goto ae
cS:
	nw = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[58])))
	nx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gN == 0 {
		goto c5
	}
	ny = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ak, gM)
	a = m.M
	av = ny
c6:
	nA = m.G5
	if av != 0 {
		goto c7
	}
	dF = ak
	dG = nA
	dH = 0
	dI = 280
	goto L
c5:
	nz = m.Env.PyObject_GetAttr(m, ak, gM)
	a = m.M
	av = nz
	goto c6
c7:
	gO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	gQ = m.Env.PyObject_IsInstance(m, d, av)
	a = m.M
	nB = m.G5
	if gQ == -1 {
		af = av
		ag = 0
		ah = 280
		ai = nB
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gR {
		goto aR
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gS
	if gS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	if gQ == 0 {
		goto c8
	}
	nC = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[59])))
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if gU == 0 {
		goto c9
	}
	nE = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	al = nE
da:
	nG = m.G5
	if al != 0 {
		goto db
	}
	gV = 0
	K = 281
	L = nG
	N = gV
	O = gV
	goto b
c8:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G10
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn4845(m, n1, b+116, -2147483647)
	a = m.M
	hd = 286
	n2 = m.G5
	if bE == dw {
		b9 = hd
		ca = n2
		cb = dw
		goto s
	}
	dx = 0
	Fn4891(m, bE, dx, dx)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bE)))
	n3 = m.G5
	if 1073741823 < he {
		b9 = hd
		ca = n3
		cb = dx
		goto s
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hf
	hg = 286
	W = 0
	hh = m.G5
	if hf == W {
		cn = bE
		co = hg
		cp = d
		cq = hh
		cr = W
		cs = W
		ct = W
		cu = W
		goto r
	}
	h = hg
	i = d
	j = hh
	k = W
	l = W
	n = W
	o = W
	p = W
	goto a
c9:
	nF = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	al = nF
	goto da
db:
	nH = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[49])))
	nI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gX == 0 {
		goto dc
	}
	nJ = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, e, gW, al)
	a = m.M
	gY = nJ
dd:
	gZ = 0
	nL = m.G5
	if gZ <= gY {
		goto de
	}
	af = al
	ag = gZ
	ah = 281
	ai = nL
	goto c
dc:
	nK = m.Env.PyObject_SetAttr(m, e, gW, al)
	a = m.M
	gY = nK
	goto dd
de:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		goto aS
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	nM = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[61])))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if g3 == 0 {
		goto df
	}
	nO = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, d, g2)
	a = m.M
	am = nO
dg:
	nQ = m.G5
	if am != 0 {
		goto dh
	}
	g4 = 0
	K = 282
	L = nQ
	N = g4
	O = g4
	goto b
df:
	nP = m.Env.PyObject_GetAttr(m, d, g2)
	a = m.M
	am = nP
	goto dg
dh:
	nR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[52])))
	nS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+76))
	if g6 == 0 {
		goto di
	}
	nT = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, e, g5, am)
	a = m.M
	g7 = nT
dj:
	g8 = 0
	nV = m.G5
	if g8 <= g7 {
		goto dk
	}
	af = am
	ag = g8
	ah = 282
	ai = nV
	goto c
di:
	nU = m.Env.PyObject_SetAttr(m, e, g5, am)
	a = m.M
	g7 = nU
	goto dj
dk:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aT
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	hc = 0
	nW = m.G5
	if 1073741823 < hb {
		aV = nW
		aW = hc
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hb + 1
	nX = m.G5
	aV = nX
	aW = hc
	goto i
ax:
	hi = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[40])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[55])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, n7, dy, n8)
	a = m.M
	if bF == 0 {
		goto dl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hj {
		Z = bF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hj + 1
	Z = bF
aU:
	oc = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[58])))
	od = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if hn == 0 {
		goto dm
	}
	oe = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, Z, hm)
	a = m.M
	aw = oe
dn:
	if aw != 0 {
		goto do
	}
	dA = Z
	dB = 292
aV:
	af = dA
	ag = 0
	ah = dB
	ai = g
	goto c
dl:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dp
	}
	n9 = m.G15
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, hk, oa)
	a = m.M
	if ob == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hl = Fn4855(m, dy)
	a = m.M
	if hl == 0 {
		goto ar
	}
	Z = hl
	goto aU
dm:
	of = m.Env.PyObject_GetAttr(m, Z, hm)
	a = m.M
	aw = of
	goto dn
dq:
	h7 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h7
	ap = 0
	if h7 != 0 {
		G = ap
		H = ap
		I = ap
		J = ap
		r = b7
		t = aU
		goto d
	}
	jO = g
	jP = ap
	jQ = ap
	jR = ap
	jS = ap
	jT = b7
	jU = aU
	goto am
aW:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G10
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn4845(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn4891(m, bH, dE, dE)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h4 {
		b9 = h3
		ca = g
		cb = dE
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h5
	h6 = 299
	ab = 0
	if h5 != 0 {
		h = h6
		i = d
		j = g
		k = ab
		l = ab
		n = ab
		o = ab
		p = ab
		goto a
	}
	cn = bH
	co = h6
	cp = d
	cq = g
	cr = ab
	cs = ab
	ct = ab
	cu = ab
	goto r
dr:
	hL = 0
	aU = Fn4975(m, an, ay, hL)
	a = m.M
	if aU != 0 {
		goto ds
	}
	b5 = 0
	cF = ay
	a5 = an
	cG = d
	cH = hL
	cI = b5
	cJ = b5
	cK = b5
	cL = hK
	cM = g
	cN = b5
	goto p
do:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ho {
		goto aX
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hp
	if hp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	hq = 0
	hr = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if hr == -1 {
		dF = aw
		dG = g
		dH = hq
		dI = 292
		goto L
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hs {
		goto aY
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ht
	if ht != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	if hr == 0 {
		goto aW
	}
	hu = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[40])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[55])))
	oh = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, og, dz, oh)
	a = m.M
	if bG == 0 {
		goto dt
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hv {
		aa = bG
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hv + 1
	aa = bG
aZ:
	ol = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[58])))
	om = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hz == 0 {
		goto du
	}
	on = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	ax = on
dv:
	if ax != 0 {
		goto dw
	}
	dF = aa
	dG = g
	dH = hq
	dI = 293
	goto L
dt:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	oi = m.G15
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hw, oj)
	a = m.M
	if ok == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn4855(m, dz)
	a = m.M
	if hx == 0 {
		goto as
	}
	aa = hx
	goto aZ
du:
	oo = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	ax = oo
	goto dv
dw:
	hA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	hC = m.Env.PyObject_IsInstance(m, g, ax)
	a = m.M
	if hC == -1 {
		dA = ax
		dB = 293
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto a1
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if hC == 0 {
		goto aW
	}
	op = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[59])))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if hG == 0 {
		goto dy
	}
	or = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, d, hF)
	a = m.M
	an = or
dz:
	if an != 0 {
		goto dA
	}
	hH = 0
	K = 295
	L = g
	N = hH
	O = hH
	goto b
dy:
	os = m.Env.PyObject_GetAttr(m, d, hF)
	a = m.M
	an = os
	goto dz
dA:
	ot = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[61])))
	ou = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hJ == 0 {
		goto dB
	}
	ov = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, g, hI)
	a = m.M
	ay = ov
dC:
	hK = 295
	if ay != 0 {
		goto dr
	}
	dA = an
	dB = hK
	goto aV
dB:
	ow = m.Env.PyObject_GetAttr(m, g, hI)
	a = m.M
	ay = ow
	goto dC
ds:
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	hO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	ox = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[59])))
	oy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hR == 0 {
		goto dD
	}
	oz = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, g, hQ)
	a = m.M
	ao = oz
dE:
	if ao != 0 {
		goto dF
	}
	hU = 0
dG:
	b6 = 0
	a6 = hU
	a7 = d
	a8 = b6
	ar = aU
	a9 = b6
	ba = b6
	bb = b6
	bc = 0
	bd = 296
	be = g
	goto g
dD:
	oA = m.Env.PyObject_GetAttr(m, g, hQ)
	a = m.M
	ao = oA
	goto dE
dH:
	hV = 0
	b7 = Fn4975(m, ao, az, hV)
	a = m.M
	if b7 != 0 {
		goto dI
	}
	dC = 0
	cF = ao
	a5 = az
	cG = d
	cH = hV
	cI = dC
	cJ = dC
	cK = dC
	cL = 296
	cM = g
	cN = aU
	goto p
dF:
	oB = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[61])))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hT == 0 {
		goto dJ
	}
	oD = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, d, hS)
	a = m.M
	az = oD
dK:
	if az != 0 {
		goto dH
	}
	hU = ao
	goto dG
dJ:
	oE = m.Env.PyObject_GetAttr(m, d, hS)
	a = m.M
	az = oE
	goto dK
dI:
	hW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hW {
		goto a4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto a5
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if h2 <= 1073741823 {
		goto dq
	}
	b8 = 0
	G = b8
	H = b8
	I = b8
	J = b8
	r = b7
	t = aU
	goto d
bV:
	if 1073741823 < aA {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	if aA == 1073741823 {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		C = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = x
	goto k
a7:
	if 1073741823 < dL {
		q = cd
		goto K
	}
	ii = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ii
	if ii != 0 {
		q = cd
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = cd
	goto K
bW:
	oO = m.G5
	ih = m.Env.PyNumber_Long(m, C)
	a = m.M
	if ih != 0 {
		goto dL
	}
	af = C
	ag = c
	ah = 258
	ai = oO
	goto c
bX:
	ig = ie + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ig
	dL = ig
	cd = C
	goto a7
dL:
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	dL = oP
	cd = ih
	goto a7
bZ:
	oT = m.G12
	if f == oT {
		goto a8
	}
	oU = m.G11
	if f == oU {
		goto a8
	}
	oV = m.G5
	if f != oV {
		goto dM
	}
a8:
	oW = m.G12
	is = base.B2i32(f == oW)
dN:
	if is == 0 {
		goto dO
	}
	oY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oZ = m.G34
	if oY != oZ {
		goto dP
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		bI = f
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = it + 1
	bI = f
a9:
	pC = m.G5
	ju = *(*int32)(unsafe.Add(a, uint32(pC)))
	if ju <= 1073741823 {
		goto dQ
	}
	F = q
	P = 0
	Q = 0
	R = bI
e:
	jx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jx {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jx + 1
dR:
	jy = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	jz = 0
	z = m.Env.PyObject_VectorcallMethod(m, pE, b+112, int32(-2147483646), jz)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jA {
		goto ba
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jB
	if jB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if z != 0 {
		goto dS
	}
	kF = 277
	goto aj
dM:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	oX = m.G5
	if ip <= iq {
		is = iq
		goto dN
	}
	ir = 0
	h = 260
	i = q
	j = oX
	k = c
	l = ir
	n = ip
	o = f
	p = ir
	goto a
P:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	F = dW
	P = dX
	Q = dY
	R = dZ
	goto e
dO:
	o1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[51])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[51])))
	D = o3
dT:
	o4 = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < ix {
		goto bb
	}
	o5 = m.G5
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = iy
	if iy != 0 {
		goto bb
	}
	o6 = m.G5
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
bb:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iz {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iz + 1
dU:
	iA = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dP = 0
	A = m.Env.PyObject_VectorcallMethod(m, o8, b+112, int32(-2147483646), dP)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bc
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	if A != 0 {
		goto dV
	}
	iD = 0
	h = 264
	i = q
	j = D
	k = c
	l = iD
	n = dP
	o = f
	p = iD
	goto a
dP:
	o0 = m.G5
	iu = m.Env.PyNumber_Long(m, f)
	a = m.M
	if iu != 0 {
		bI = iu
		goto a9
	}
	iv = 0
	h = 261
	i = q
	j = o0
	k = c
	l = iv
	n = iv
	o = f
	p = dM
	goto a
dV:
	o9 = m.G12
	if A == o9 {
		goto bd
	}
	pa = m.G11
	if A == pa {
		goto bd
	}
	pb = m.G5
	if A != pb {
		goto dW
	}
bd:
	pc = m.G12
	iG = base.B2i32(A == pc)
dX:
	if iG != 0 {
		goto dY
	}
	u = q
	y = A
	v = D
dZ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i4 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
d0:
	i5 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dT = 0
	w = m.Env.PyObject_VectorcallMethod(m, pm, b+112, int32(-2147483646), dT)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto be
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i7
	if i7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
be:
	if w != 0 {
		goto d1
	}
	h = 270
	i = u
	j = v
	k = c
	l = dT
	n = 0
	o = f
	p = y
	goto a
dW:
	iE = 0
	iF = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if iE <= iF {
		iG = iF
		goto dX
	}
	h = 265
	i = q
	j = D
	k = c
	l = iE
	n = 0
	o = f
	p = A
	goto a
bf:
	h = jr
	i = js
	j = D
	k = c
	l = 0
	n = jt
	o = f
	p = E
	goto a
bg:
	jr = jq
	js = q
	jt = 0
	goto bf
dY:
	pd = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[66])))
	pe = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if iI == 0 {
		goto d2
	}
	pf = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, A, iH)
	a = m.M
	aB = pf
d3:
	if aB != 0 {
		goto d4
	}
	h = 266
	i = q
	j = D
	k = c
	l = 0
	n = dP
	o = f
	p = A
	goto a
d2:
	pg = m.Env.PyObject_GetAttr(m, A, iH)
	a = m.M
	aB = pg
	goto d3
d4:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[67])))
	E = Fn4852(m, aB, pi)
	a = m.M
	if E == 0 {
		dQ = 0
		a6 = dQ
		a7 = q
		a8 = c
		ar = aB
		a9 = dQ
		ba = f
		bb = A
		bc = dQ
		bd = 266
		be = D
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iJ {
		goto bh
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iK
	if iK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bh:
	iL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iL {
		goto bi
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iM
	if iM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bi:
	iN = m.Env.PyObject_Size(m, E)
	a = m.M
	if iN == -1 {
		jq = 267
		goto bg
	}
	ls = m.Env.Pow(m, float64(10), base.F64_convert_i32_s(iN))
	a = m.M
	aX = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aX == 0 {
		jq = 268
		goto bg
	}
	iO = 268
	dR = 0
	aC = Fn4986(m, q, aX, dR)
	a = m.M
	if aC == 0 {
		cx = aX
		cy = q
		cz = c
		cA = dR
		cB = f
		cC = E
		cD = iO
		cE = D
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bj:
	pj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pk = m.G34
	if pj != pk {
		goto d5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iR {
		aD = E
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iR + 1
	aD = E
bk:
	ce = Fn4987(m, aC, aD)
	a = m.M
	if ce != 0 {
		goto d6
	}
	cF = 0
	a5 = aD
	cG = q
	cH = c
	cI = dR
	cJ = f
	cK = E
	cL = iO
	cM = D
	cN = aC
	goto p
d5:
	iS = m.Env.PyNumber_Long(m, E)
	a = m.M
	if iS != 0 {
		aD = iS
		goto bk
	}
	dS = 0
	a6 = dS
	a7 = q
	a8 = c
	ar = aC
	a9 = dS
	ba = f
	bb = E
	bc = dS
	bd = 268
	be = D
	goto g
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iT {
		goto bl
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iU
	if iU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bl:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bm
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bm:
	iX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iX {
		goto bn
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iY
	if iY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	aY = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aY == 0 {
		jr = 269
		js = ce
		jt = 0
		goto bf
	}
	iZ = Fn4986(m, D, aY, 1)
	a = m.M
	if iZ == 0 {
		bf = aY
		bg = ce
		bh = D
		bi = c
		bj = 0
		bk = f
		bl = E
		bm = 269
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i0 {
		goto bo
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i1
	if i1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bo:
	i2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i2 {
		goto bp
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i3
	if i3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	u = ce
	y = E
	v = iZ
	goto dZ
d1:
	pn = m.G12
	if w == pn {
		goto bq
	}
	po = m.G11
	if w == po {
		goto bq
	}
	pp = m.G5
	if w != pp {
		goto d7
	}
bq:
	pq = m.G12
	i9 = base.B2i32(w == pq)
d8:
	if i9 != 0 {
		goto d9
	}
	F = u
	P = w
	Q = y
	R = v
	goto e
d7:
	i8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= i8 {
		i9 = i8
		goto d8
	}
	h = 271
	i = u
	j = v
	k = c
	l = 0
	n = w
	o = f
	p = y
	goto a
d9:
	pr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ps = m.G34
	if pr != ps {
		goto ea
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		B = w
		goto eb
	}
	jb = ja + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	jd = w
	dU = jb
ec:
	if 1073741823 < dU {
		goto br
	}
	je = dU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = je
	if je != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	B = jd
eb:
	cf = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[39])))
	jf = Fn4965(m, B, pv)
	a = m.M
	if cf <= jf {
		goto ed
	}
	h = 273
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ea:
	jc = m.Env.PyNumber_Long(m, w)
	a = m.M
	if jc == 0 {
		h = 272
		i = u
		j = v
		k = c
		l = dT
		n = w
		o = f
		p = y
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(w)))
	jd = jc
	dU = pt
	goto ec
ed:
	if jf == 0 {
		goto ee
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[68])))
	py = m.G5
	aZ = m.Env.PyNumber_Power(m, px, B, py)
	a = m.M
	if aZ != 0 {
		goto ef
	}
	h = 274
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ee:
	a0 = m.Env.PyNumber_Negative(m, B)
	a = m.M
	if a0 != 0 {
		goto eg
	}
	h = 276
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ef:
	cg = Fn4975(m, u, aZ, 1)
	a = m.M
	if cg == 0 {
		cx = aZ
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 274
		cE = v
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jg {
		goto bs
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jh
	if jh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		F = cg
		P = B
		Q = y
		R = v
		goto e
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj == 0 {
		dV = u
		dW = cg
		dX = B
		dY = y
		dZ = v
		goto P
	}
	F = cg
	P = B
	Q = y
	R = v
	goto e
eg:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[68])))
	pB = m.G5
	a1 = m.Env.PyNumber_Power(m, pA, a0, pB)
	a = m.M
	if a1 == 0 {
		bf = a0
		bg = u
		bh = v
		bi = c
		bj = B
		bk = f
		bl = y
		bm = 276
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bt:
	ch = Fn4975(m, v, a1, 1)
	a = m.M
	if ch == 0 {
		cx = a1
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 276
		cE = v
		goto q
	}
	jm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	jo = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(jo <= 1073741823) {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jp
	if jp != 0 {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	dV = v
	dW = u
	dX = B
	dY = y
	dZ = ch
	goto P
dQ:
	jv = m.G5
	jw = ju + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	ci = 0
	if jw != 0 {
		F = q
		P = ci
		Q = ci
		R = bI
		goto e
	}
	dV = jv
	dW = q
	dX = ci
	dY = ci
	dZ = bI
	goto P
dS:
	pF = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[69])))
	if z != jC {
		goto eh
	}
	cj = 1
Q:
	jK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jK {
		goto bv
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jL
	if jL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bv:
	if cj != 0 {
		goto ei
	}
	G = c
	H = P
	I = f
	J = Q
	r = R
	t = F
	goto d
eh:
	pG = m.G5
	if z == pG {
		cj = 0
		goto Q
	}
	pH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pI = m.G20
	if pH != pI {
		goto ej
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if pJ != 1 {
		goto ek
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d0 = bJ & 32
	jD = int32(uint32(bJ)>>2) & 7
	if jD == 1 {
		goto el
	}
	if jD != 2 {
		goto em
	}
	if d0 == 0 {
		goto en
	}
	if bJ&64 != 0 {
		goto eo
	}
	jE = 28
ep:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(z+jE))))
	bK = pK
w:
	if bK == 45 {
		jI = 1
		goto eq
	}
ek:
	jI = 0
eq:
	cj = jI
	goto Q
ej:
	pS = m.Env.PyObject_RichCompare(m, z, jC, int32(2))
	a = m.M
	jJ = Fn4966(m, pS)
	a = m.M
	if 0 <= jJ {
		cj = jJ
		goto Q
	}
	aH = z
	aI = F
	aJ = R
	aK = c
	aL = P
	aM = f
	aN = Q
	aO = 277
	goto f
em:
	if d0 == 0 {
		goto er
	}
	if bJ&64 != 0 {
		goto es
	}
	jG = 28
et:
	jH = z + jG
eu:
	pR = *(*int32)(unsafe.Add(a, uint32(jH)))
	bK = pR
	goto w
en:
	pO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO))))
	bK = pP
	goto w
el:
	if d0 == 0 {
		goto ev
	}
	if bJ&64 != 0 {
		goto ew
	}
	jF = 28
ex:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(z+jF))))
	bK = pL
	goto w
eo:
	jE = 20
	goto ep
ev:
	pM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	bK = pN
	goto w
ew:
	jF = 20
	goto ex
er:
	pQ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	jH = pQ
	goto eu
es:
	jG = 20
	goto et
ei:
	ck = m.Env.PyNumber_Negative(m, F)
	a = m.M
	if ck == 0 {
		kF = 278
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jM {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	if jN != 0 {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jO = F
	jP = c
	jQ = P
	jR = f
	jS = Q
	jT = R
	jU = ck
	goto am
bR:
	j6 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[40])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[70])))
	p7 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, p6, d4, p7)
	a = m.M
	if bM == 0 {
		goto ey
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j7 {
		ac = bM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = j7 + 1
	ac = bM
bw:
	qb = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[71])))
	qc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if kb == 0 {
		goto ez
	}
	qd = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, ac, ka)
	a = m.M
	ad = qd
eA:
	if ad != 0 {
		goto eB
	}
	kc = 0
	a6 = kc
	a7 = t
	a8 = G
	ar = ac
	a9 = H
	ba = I
	bb = J
	bc = kc
	bd = 304
	be = r
	goto g
bQ:
	pW = m.G33
	if jW == pW {
		qz = *(*float64)(unsafe.Add(a, uint32(r)+8))
		d1 = base.F64_eq(qz, float64(0))
		goto ak
	}
	jX = 0
	pX = m.Env.PyObject_RichCompare(m, r, jV, int32(2))
	a = m.M
	jY = Fn4966(m, pX)
	a = m.M
	if jX <= jY {
		d1 = jY
		goto ak
	}
	aF = 302
	aG = jX
	goto h
al:
	p3 = m.Env.PyUnicode_Format(m, d2, t)
	a = m.M
	a2 = p3
	goto bT
bU:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	p4 = m.G65
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	bL = Fn4845(m, p5, b+116, -2147483647)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j1 {
		goto bx
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j2
	if j2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	if bL == 0 {
		aF = d3
		aG = j0
		goto h
	}
	cl = 0
	Fn4891(m, bL, cl, cl)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j3 {
		aF = d3
		aG = cl
		goto h
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j4
	j5 = 303
	if j4 == 0 {
		cn = bL
		co = j5
		cp = t
		cq = r
		cr = G
		cs = H
		ct = I
		cu = J
		goto r
	}
	h = j5
	i = t
	j = r
	k = G
	l = cl
	n = H
	o = I
	p = J
	goto a
R:
	aF = 304
	aG = 0
	goto h
ey:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto eC
	}
	p8 = m.G15
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, j8, p9)
	a = m.M
	if qa == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	j9 = Fn4855(m, d4)
	a = m.M
	if j9 == 0 {
		goto R
	}
	ac = j9
	goto bw
ez:
	qe = m.Env.PyObject_GetAttr(m, ac, ka)
	a = m.M
	ad = qe
	goto eA
eB:
	kd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kd {
		goto by
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ke
	if ke != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
by:
	qf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qg = m.G21
	if qf == qg {
		goto eD
	}
	kj = -2147483646
	kk = b + 116
	bN = ad
	a3 = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	aq = Fn4845(m, bN, kk, kj)
	a = m.M
	if a3 == 0 {
		goto S
	}
	kl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kl {
		goto S
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = km
	if km != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	kn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bz:
	if aq == 0 {
		goto R
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[39])))
	kp = Fn4989(m, r, qi)
	a = m.M
	if 0 <= kp {
		goto eF
	}
	aF = 305
	aG = aq
	goto h
eD:
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kf {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kf + 1
eG:
	kg = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = kg + 1
eH:
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kh {
		goto bA
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ki
	if ki != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	kj = 3
	kk = b + 112
	bN = d5
	a3 = d6
	goto eE
eF:
	if kp != 0 {
		goto eI
	}
	ae = aq
T:
	aE = m.Env.PyNumber_InPlaceFloorDivide(m, t, ae)
	a = m.M
	if aE != 0 {
		goto eJ
	}
	ku = 307
	kv = t
eK:
	h = ku
	i = kv
	j = r
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eI:
	cm = m.Env.PyNumber_Negative(m, aq)
	a = m.M
	if cm == 0 {
		aF = 306
		aG = aq
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		ae = cm
		goto T
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		ae = cm
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ae = cm
	goto T
eL:
	kw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kw {
		goto bB
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kx
	if kx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	qj = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[49])))
	qk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qk)+76))
	if kz == 0 {
		goto eM
	}
	ql = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, e, ky, aE)
	a = m.M
	kA = ql
eN:
	if 0 <= kA {
		goto eO
	}
	h = 309
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eJ:
	ks = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ks {
		goto bC
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kt
	if kt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	a4 = m.Env.PyNumber_InPlaceFloorDivide(m, r, ae)
	a = m.M
	if a4 != 0 {
		goto eL
	}
	ku = 308
	kv = aE
	goto eK
eM:
	qm = m.Env.PyObject_SetAttr(m, e, ky, aE)
	a = m.M
	kA = qm
	goto eN
eO:
	qn = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[52])))
	qo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(qo)+76))
	if kC == 0 {
		goto eP
	}
	qp = m.T0[kC].(func(*base.Module, int32, int32, int32) int32)(m, e, kB, a4)
	a = m.M
	kD = qp
eQ:
	if 0 <= kD {
		goto eR
	}
	h = 310
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eP:
	qq = m.Env.PyObject_SetAttr(m, e, kB, a4)
	a = m.M
	kD = qq
	goto eQ
eR:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
eS:
	bn = e
	bo = aE
	bp = a4
	bq = G
	br = ae
	bs = H
	bt = I
	bu = J
	goto D
bN:
	kN = 95378
	goto bO
bL:
	a6 = eh
	a7 = ej
	a8 = ek
	ar = ei
	a9 = el
	ba = em
	bb = en
	bc = 0
	bd = eo
	be = ep
	goto g
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5488(m, as)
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
	Fn5644(m)
	a = m.M
	Fn5477(m, lm+33974, bk, lm+3391)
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
	oW = m.G67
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
	Fn5650(m, aB, d+32, d+24, d+28)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	oH = m.G5
	if oG == oH {
		goto bQ
	}
	jT = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[72])))
	dR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[73])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[74])))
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
	oS = m.G21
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
	bJ = Fn5470(m, bI, j6, j5)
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
	iS = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[75])))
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
	or = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[72])))
	dK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[73])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[74])))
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
	Fn5477(m, it+33969, bD, it+3391)
	a = m.M
	Fn5650(m, Q, e+44, e+40, e+36)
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
	n9 = m.G12
	if R == n9 {
		goto aS
	}
	oa = m.G11
	if R == oa {
		goto aS
	}
	ob = m.G5
	if R != ob {
		goto b7
	}
aS:
	oc = m.G12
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
	Fn5502(m, oe, ba, bb, bc)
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
	mN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[72])))
	dc = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[73])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[76])))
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
	mX = m.G21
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
	mZ = Fn5470(m, aO, bU, bV)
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
	gn = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[77])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[78])))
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
	m4 = m.G21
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
	aS = Fn5470(m, bu, gD, gC)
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
	m8 = m.G30
	if gQ == m8 {
		goto cx
	}
	m9 = m.G31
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
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[72])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[73])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[79])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[72])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[80])))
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
	mx = m.G21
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
	aL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[81])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[72])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[73])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[82])))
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
	lr = m.G10
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	m.Env.PyErr_SetString(m, ls, lq+32934)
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
	lz = m.G11
	lA = m.G12
	ee = base.B2i32(aH == lA) | (base.B2i32(aH == lz) | base.B2i32(aH == cT))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cT == lB {
		goto c3
	}
	if ee == 0 {
		goto c4
	}
	lC = m.G12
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
	lD = m.G12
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
	lP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[72])))
	cV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[73])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[83])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lY
	e9 = b + 4
	lZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[85])))
	l3 = m.G35
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lZ != cW {
		goto dd
	}
	fa = 24
de:
	l6 = m.G35
	fb = *(*int32)(unsafe.Add(a, uint32(l6+fa)))
	if fb == 0 {
		goto ba
	}
	l7 = m.G35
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[73])))
	at = Fn5469(m, mc)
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
	fg = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[83])))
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
	lR = m.G15
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, e3, lS)
	a = m.M
	if lT == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	e4 = Fn5484(m, cV)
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
	l9 = m.G35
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
	mj = m.G15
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
	c1 = Fn5484(m, c0)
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
	mt = m.G15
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
	c5 = Fn5484(m, c4)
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
	mG = m.G15
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, fY, mH)
	a = m.M
	if mI == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	da = Fn5484(m, c9)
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
	mP = m.G15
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
	dd = Fn5484(m, dc)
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
	hF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[86])))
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
	nK = m.G67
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
	ng = m.G30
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
	no = m.G12
	if bz == no {
		goto bn
	}
	np = m.G11
	if bz == np {
		goto bn
	}
	nq = m.G5
	if bz != nq {
		goto dM
	}
bn:
	nr = m.G12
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
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[87])))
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
	nu = m.G12
	if Z == nu {
		goto bp
	}
	nv = m.G11
	if Z == nv {
		goto bp
	}
	nw = m.G5
	if Z != nw {
		goto dQ
	}
bp:
	nx = m.G12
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
	ho = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[86])))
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
	nF = m.G21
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
	dA = Fn5470(m, aV, b5, b6)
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
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn5501(m, g6, nl)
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
	Fn5499(m, l0+16)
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
	nT = Fn5636(m, aW, ay)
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
	nZ = m.G18
	dH = base.B2i32(ay == nZ)
	goto bt
b6:
	n3 = m.G1
	n4 = m.Env.Py_EnterRecursiveCall(m, n3+12646)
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
	n7 = m.G14
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	m.Env.PyErr_SetString(m, n8, n6+45831)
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
	ok = m.Env.Py_EnterRecursiveCall(m, oj+12646)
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
	on = m.G14
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+45831)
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
	ot = m.G15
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
	dL = Fn5484(m, dK)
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
	oB = m.G21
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
	oD = Fn5470(m, bF, je, jg)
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
	oK = m.G15
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, jV, oL)
	a = m.M
	if oM != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto m
bD:
	dS = Fn5484(m, dR)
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
	oY = Fn5636(m, a1, aD)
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
	o4 = m.G18
	d4 = base.B2i32(aD == o4)
	goto bF
}
func Fn6433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, kB, b, kC, dD, kD, dE, kE, kF, an, dF, dG, kG, dH, dI, dJ int32
	var kH, dK, kI, dL, kJ, kK, dM, cw, dN, kL, cx, kM, bj, dO, dP, kN int32
	var kO, kP, dQ, cy, dR, bk, bl, kQ, aH, dS, dT, dU, bY, bm, kR, cz int32
	var dV, dW, cA, bZ, aI, aJ, I, bn, b0, f, cB, aK, cC, aL, cD, aM int32
	var cE, bo, cF, dX, dY, dZ, d0, kS, kT, g, d1, d2, bp, d3, kU, kV int32
	var d4, d5, cG, d6, kW, cH, cI, d7, kX, d8, cJ, d9, ea, bq, kY, kZ int32
	var k0, k1, cK, eb, ec, k2, k3, k4, b1, ed, cL, ee, cM, ef, cN, eg int32
	var eh, s, ei, ej, ek, k5, k6, b2, aN, el, k7, em, k8, en, k9, la int32
	var eo, ep, c, eq, er, d, es, et, eu, e, ev, ew, ex, ey, lb, cO int32
	var lc, br, ez, eA, ld, le, lf, cP, cQ, bs, b3, eB, eC, eD, eE, eF int32
	var lg, cR, lh, bt, eG, eH, eI, li, lj, lk, cS, cT, cU, eJ, eK, eL int32
	var ll, eM, lm, eN, ln, lo, eO, eP, eQ, lp, eR, lq, eS, lr, ls, eT int32
	var eU, eV, bu, lt, lu, ao, eW, lv, eX, lw, eY, lx, ly, eZ, e0, e1 int32
	var e2, b4, e3, e4, lz, lA, e5, ap, e6, lB, lC, e7, e8, e9, fa, lD int32
	var cV, fb, lE, b5, lF, J, fc, lG, lH, lI, lJ, fd, fe, ff, fg, fh int32
	var lK, fi, lL, lM, fj, fk, fl, fm, fn, fo, fp, cW, fq, fr, fs, lN int32
	var ft, lO, lP, fu, fv, fw, bv, lQ, lR, V, lS, lT, bw, bx, fx, fy int32
	var cX, cY, fz, fA, aq, by, b6, b7, fB, aO, fC, fD, aP, fE, fF, lU int32
	var lV, O, bz, lW, fG, lX, fH, lY, lZ, ar, l2, l3, b8, cZ, fI, fJ int32
	var fK, fL, b9, bA, fM, fN, l4, W, fO, P, fP, fQ, fR, fS, fT, fU int32
	var fV, bB, bC, l5, fW, l6, fX, l7, l8, fY, fZ, l9, f0, ma, f1, mb int32
	var mc, f2, c0, f3, f4, md, f5, me, f6, mf, mg, as, f7, f8, mh, mi int32
	var f9, ga, gb, ca, gc, mj, gd, mk, ge, ml, mm, X, cb, c1, mn, gf int32
	var mo, mp, mq, mr, ms, Y, gg, gh, K, gi, gj, gk, mt, aQ, bD, aR int32
	var mu, mv, bE, cc, gl, mw, mx, gm, bF, gn, gp, gq, gr, c2, c3, c4 int32
	var gs, c5, gt, c6, c7, bG, c8, bH, gu, c9, cd, at, bI, bJ, my, au int32
	var av, da, mz, mA, bK, ce, gv, mB, mC, bL, gw, gx, gy, gz, gA, gB int32
	var gC, gD, Z, aa, mD, gE, mE, gF, mF, mG, L, gG, gH, gI, mH, db int32
	var mI, i, gJ, gK, gL, mJ, mK, mL, mM, gM, gN, gO, gP, bM, mN, mO int32
	var aS, gQ, gR, mP, mQ, gS, gT, gU, gV, mR, gW, mS, gX, mT, mU, mV int32
	var mW, gY, gZ, mX, g0, mY, g1, mZ, m0, m1, m2, g2, g3, m3, g4, m4 int32
	var g5, m5, m6, m7, m8, g6, g7, g8, bN, m9, na, aw, g9, nb, ha, nc int32
	var hb, nd, ne, hc, hd, he, hf, hg, nf, hh, ng, hi, nh, ni, nj, nk int32
	var hj, dc, nl, hk, nm, hl, nn, no, N, hm, hn, ho, np, dd, nq, h int32
	var hp, hq, hr, nr, ns, nt, nu, hs, ht, hu, nv, hv, nw, hw, nx, ny int32
	var B, hx, nz, nA, nB, nC, hy, hz, hA, hB, hC, bO, nD, nE, hD, de int32
	var nF, hE, nG, hF, nH, nI, nJ, nK, hG, hH, ax, nL, hI, nM, hJ, nN int32
	var nO, hK, hL, hM, nP, hN, nQ, hO, nR, nS, ay, hP, nT, nU, hQ, hR int32
	var hS, hT, nV, hU, nW, hV, nX, nY, nZ, n0, hW, n1, df, n2, n3, hX int32
	var az, n4, n5, n6, n7, hY, dg, hZ, n8, h0, n9, oa, ob, oc, h1, bP int32
	var od, oe, of, og, h2, oh, oi, oj, ok, ol, om, on, aT, cf, h3, h4 int32
	var h5, h6, h7, oo, op, aU, h8, h9, ia, ib, dh, ic, oq, or, id, ie int32
	var os, ot, ig, ih, ou, ii, ov, ij, ow, ox, aA, ik, il, oy, oz, im int32
	var in, io, ip, iq, ir, is, oA, it, oB, oC, iu, iv, oD, iw, oE, ix int32
	var oF, oG, C, iy, oH, oI, oJ, oK, iz, iA, iB, iC, iD, di, oL, iE int32
	var oM, iF, oN, oO, D, iG, oP, oQ, oR, oS, iH, iI, iJ, iK, iL, oT int32
	var iM, oU, iN, oV, oW, aB, iO, iP, oX, oY, iQ, oZ, iR, o0, o1, o2 int32
	var o3, iS, iT, iU, iV, iW, cg, j, k, iX, E, F, dj, ch, ci, dk int32
	var dl, dm, dn, do, dp, dq, cj, ab, o4, iY, o5, iZ, o6, o7, aV, o8 int32
	var o9, ck, cl, i0, i1, i2, i3, bQ, aW, i4, i5, i6, aC, i7, i8, i9 int32
	var ja, jb, jc, cm, pa, jd, pb, je, pc, pd, aD, jf, pe, pf, jg, jh int32
	var ji, dr, pg, cn, ds, ph, pi, pj, jj, jk, pk, pl, aX, jl, jm, jn int32
	var jo, jp, jq, dt, jr, js, jt, bR, du, dv, dw, ju, jv, pm, pn, po int32
	var pp, pq, bS, jw, jx, jy, jz, jA, jB, jC, co, cp, Q, R, S, T int32
	var jD, pr, ps, pt, jE, jF, jG, jH, jI, jJ, jK, jL, aY, pu, pv, ac int32
	var bT, pw, px, t, dx, py, dy, jM, jN, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, bU, pK, aE, dz, jO, jP, pL, pM, pN, jQ, jR, jS int32
	var bV, jT, jU, pO, pP, pQ, pR, aZ, a0, jV, jW, dA, dB, jX, jY, aF int32
	var bW, cq, cr, jZ, a1, j0, j1, j2, j3, dC, a2, j4, j5, aG, a3, a4 int32
	var a5, a6, a7, l, n, o, p, q, r, u, v, w, x, y, z, A int32
	var bX, ad, G, H, ae, af, ag, ah, ai, aj, ak, al, am, cs, j6, j7 int32
	var j8, j9, ct, ka, kb, cu, kc, kd, cv, ke, kf, kg, kh, ki, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bi int32
	_, _, _, _ = k1, k4, mq, pq
	U = 0
	kB = m.G0
	b = kB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	kC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[88])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if dE == U {
		goto bm
	}
	kE = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	an = kE
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto bo
	}
	aI = 0
	aJ = 339
g:
	I = 0
	ad = I
	G = I
	H = aI
	ae = aJ
	af = I
	ag = I
	ah = I
	ai = I
	aj = I
	ak = I
	al = I
	am = I
e:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ct == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
s:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kg {
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kh
	if kh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	ki = m.G1
	Fn6298(m, ki+43376, ae, ki+1266)
	a = m.M
	a8 = 0
	a9 = ad
	ba = af
	bb = ag
	bc = ah
	bd = ai
	be = aj
	bf = ak
	bg = al
	bh = am
S:
	if bf == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bc == 0 {
		goto z
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kp {
		goto z
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kq
	if kq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kr {
		goto A
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ks
	if ks != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if bh == 0 {
		goto B
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kt {
		goto B
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ku
	if ku != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bb == 0 {
		goto C
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kv {
		goto C
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kw
	if kw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	if a9 == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if bg == 0 {
		bi = a8
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kz {
		bi = a8
		goto h
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kA
	if kA != 0 {
		bi = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = a8
h:
	m.G0 = b + 128
	return bi
bm:
	kF = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	an = kF
	goto bn
c:
	bX = 0
	ad = bX
	G = u
	H = v
	ae = w
	af = bX
	ag = bX
	ah = x
	ai = y
	aj = z
	ak = A
	al = bX
	am = bX
	goto e
T:
	u = 0
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
a:
	u = 0
	v = l
	w = n
	x = o
	y = p
	z = q
	A = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	u = 0
	v = aG
	w = a3
	x = a4
	y = a5
	z = a6
	A = a7
	goto c
U:
	jK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jK {
		goto V
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL
	if jL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[89])))
	ac = Fn6279(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	bT = 359
	if ac == aY {
		l = aY
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[90])))
	t = Fn6279(m, px)
	a = m.M
	if t == 0 {
		goto T
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	py = m.G20
	if dx != py {
		goto bp
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		jN = dy
		goto bq
	}
	jM = dy + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = jM
	jN = jM
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aE = t
	dz = jN
br:
	if 1073741823 < dz {
		goto W
	}
	jO = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jO
	if jO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	jP = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	pN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jQ = pN + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	jS = jR<<25>>31 + int32(uint32(jR)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jS
	bV = Fn6401(m, b+64, 3, jQ, jS)
	a = m.M
	if bV == 0 {
		goto T
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jT {
		goto X
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jU
	if jU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pP = m.G21
	if pO == pP {
		goto bs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aF = pQ
	bW = pR
	cq = b + 88
	cr = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	jZ = 0
	a1 = Fn6282(m, aF, cq, cr, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn6265(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j2 {
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j3
	if j3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	if a1 == dC {
		l = dC
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	a2 = 0
	Fn6335(m, a1, a2, a2, a2)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j4 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j5
	if j5 != 0 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aG = a2
	a3 = bT
	a4 = Q
	a5 = R
	a6 = S
	a7 = T
	goto f
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aa:
	jJ = 0
	u = jJ
	v = jJ
	w = jE
	x = jF
	y = jG
	z = jH
	A = jI
	goto c
ab:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto U
	}
	pr = m.G25
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = Fn6326(m, jD, ps)
	a = m.M
	if pt != 0 {
		goto bt
	}
	jE = bY
	jF = Q
	jG = R
	jH = S
	jI = T
	goto aa
bu:
	bn = b + 68
	b0 = 0
	cB = cA
	cC = b0
	cD = b0
	cE = b0
	cF = b0
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
bv:
	if bo == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dY
	if dY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bw:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, kT, b+64, int32(-2147483647), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	bp = 0
	if g == bp {
		bS = bp
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kU = m.G31
	if d3 == kU {
		goto bx
	}
	kV = m.G30
	if d3 != kV {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != 3 {
		bq = d4
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d6 {
		cH = d5
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d6 + 1
	kW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = kW
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d7 {
		d8 = cH
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d7 + 1
	kX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d8 = kX
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d9 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cN = cG
ae:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto af
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = cN
G:
	if aM == 0 {
		goto H
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == eu {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[94])))
	cO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[95])))
	lc = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cO, lc)
	a = m.M
	if br == ex {
		goto bC
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ez + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = br
bE:
	b3 = 0
	eB = Fn6434(m, d, bs)
	a = m.M
	if eB < b3 {
		eH = b3
		goto ag
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if eB != 0 {
		goto bF
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[94])))
	cR = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[96])))
	lh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cR, lh)
	a = m.M
	if bt == eE {
		goto bG
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ab = bt
bI:
	o4 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[97])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iZ == 0 {
		goto bJ
	}
	o6 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, l0, iY)
	a = m.M
	aV = o6
bK:
	if aV == 0 {
		du = b3
		goto K
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o9 = m.G21
	if o8 == o9 {
		goto bL
	}
	bQ = ab
	aW = 0
	i4 = -2147483646
	i5 = bn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	i6 = 0
	aC = Fn6282(m, bQ, i5, i4, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aW == i6 {
		goto L
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i7 {
		goto L
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i8
	if i8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i9 {
		goto ai
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ja
	if ja != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jb {
		goto aj
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jc
	if jc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if aC == cm {
		du = cm
		goto K
	}
	pa = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[98])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if je == 0 {
		goto bN
	}
	pc = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	aD = pc
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	if aD == 0 {
		jr = cm
		goto ak
	}
	jf = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[99])))
	jg = Fn6427(m, aD, pf)
	a = m.M
	if jg < jf {
		jr = jf
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jh {
		goto al
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ji
	if ji != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	if jg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	dr = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	cn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[101])))
	ds = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
	if ds != ph {
		goto bP
	}
	jj = 24
bQ:
	jk = *(*int32)(unsafe.Add(a, uint32(cn+jj)))
	if jk == 0 {
		goto am
	}
	pk = m.T0[jk].(func(*base.Module, int32, int32, int32, int32) int32)(m, cn, bn, -2147483646, 0)
	a = m.M
	aX = pk
bR:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	if aX != 0 {
		goto bS
	}
	js = jl
	jt = 356
bT:
	bR = 0
	ad = bR
	G = bR
	H = js
	ae = jt
	af = aC
	ag = bR
	ah = e
	ai = d
	aj = c
	ak = f
	al = bR
	am = bR
	goto e
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kG = m.G5
	if an == kG {
		goto bU
	}
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		bi = dH
		goto h
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	bi = dJ
	goto h
bU:
	kH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[103])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if dL == 0 {
		goto bV
	}
	kJ = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, l0, dK, l1)
	a = m.M
	dM = kJ
bW:
	cw = 0
	if cw <= dM {
		goto bX
	}
	aI = cw
	aJ = 346
	goto g
bV:
	kK = m.Env.PyObject_SetAttr(m, l0, dK, l1)
	a = m.M
	dM = kK
	goto bW
bX:
	dN = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[94])))
	cx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[90])))
	kM = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cx, kM)
	a = m.M
	if bj == 0 {
		goto bY
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = bj
b0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	kQ = m.G62
	aH = Fn6282(m, kQ, b+68, -2147483647, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ao:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	bY = 349
	if aH == dU {
		aI = bl
		aJ = bY
		goto g
	}
	bm = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(kR)+112))
	if cz == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	if cA != 0 {
		goto bu
	}
	bZ = 0
	cp = bm
	Q = bZ
	R = bZ
	S = bZ
	T = bZ
	goto ab
bY:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aq
	}
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, dP, kO)
	a = m.M
	if kP != 0 {
		goto b1
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = dQ
b2:
	aI = dR
	aJ = 349
	goto g
aq:
	cy = Fn6301(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	if cy != 0 {
		bk = cy
		goto b0
	}
	dR = cw
	goto b2
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	co = 0
	ad = co
	G = jz
	H = jA
	ae = jB
	af = co
	ag = co
	ah = aK
	ai = aL
	aj = aM
	ak = f
	al = jC
	am = co
	goto e
as:
	jz = jw
	jA = jx
	jB = jy
	jC = 0
	goto ar
i:
	jw = 0
	jx = bS
	jy = 350
	goto as
M:
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ju {
		goto at
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jv
	if jv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	pm = Fn6302(m)
	a = m.M
	if pm != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	pn = m.G1
	po = m.G24
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+48057, b+48)
	a = m.M
b3:
	jw = aN
	jx = 0
	jy = 350
	goto as
K:
	u = 0
	v = du
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
b4:
	js = jr
	jt = 355
	goto bT
by:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		bS = bp
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	aN = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aN != 0 {
		goto b5
	}
	dv = k5 + 24961
	dw = ek
	goto M
b6:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ed + 1
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		cN = b1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
	cN = b1
	goto ae
ad:
	if bq < 4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	kY = m.G1
	kZ = m.G24
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+94881, b+16)
	a = m.M
	bS = bp
	goto i
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea == 3 {
		goto b6
	}
	bq = ea
	goto ad
b9:
	cK = 0
	if bq < cK {
		bS = cK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	eb = m.G1
	if bq == 1 {
		goto ca
	}
	ec = 24961
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	k2 = m.G24
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eb+48057, b+32)
	a = m.M
	bS = cK
	goto i
ca:
	ec = 95378
	goto cb
b5:
	el = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	k7 = m.G1
	if el == 0 {
		dv = k7 + 95378
		dw = 1
		goto M
	}
	em = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	k8 = m.G1
	if em == 0 {
		dv = k8 + 24961
		dw = 2
		goto M
	}
	en = 0
	k9 = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	la = Fn6396(m, k9, 3)
	a = m.M
	if !(en <= la) {
		jz = aN
		jA = s
		jB = 350
		jC = en
		goto ar
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		c = aN
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		c = aN
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = aN
	goto G
bF:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	ll = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[104])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if eN == eL {
		goto cc
	}
	ln = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, l0, eM, d)
	a = m.M
	eO = ln
cd:
	eP = 0
	eQ = 362
	if eO < eP {
		l = eP
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[105])))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if eS == 0 {
		goto ce
	}
	lr = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, l0, eR, d)
	a = m.M
	eT = lr
cf:
	eU = 0
	if eT < eU {
		l = eU
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
cg:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[106])))
	ao = m.Env.PyObject_VectorcallMethod(m, lu, b+64, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn6265(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	eW = 363
	if ao == bu {
		l = bu
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lv = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[107])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if eY == 0 {
		goto ch
	}
	lx = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, ao)
	a = m.M
	eZ = lx
ci:
	e0 = 0
	if eZ < e0 {
		l = e0
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto aw
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e4 = 364
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[108])))
	e5 = Fn6435(m, c, lA)
	a = m.M
	if e5 < 0 {
		bB = b4
		bC = e4
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e5 != 0 {
		goto ck
	}
	e6 = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[109])))
	e7 = Fn6435(m, ap, lC)
	a = m.M
	if e7 < e6 {
		l = e6
		n = e4
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if e7 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		cV = c
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cV = lD
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	fb = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	b5 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[111])))
	J = m.Env.PyObject_VectorcallMethod(m, lF, b+64, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	Fn6265(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	fc = 367
	if J == b5 {
		l = b5
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lG = m.G12
	if J == lG {
		goto az
	}
	lH = m.G11
	if J == lH {
		goto az
	}
	lI = m.G5
	if J != lI {
		goto cm
	}
az:
	lJ = m.G12
	fn = base.B2i32(J == lJ)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if fn == cW {
		goto co
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[112])))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[113])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lN)+76))
	if ft == 0 {
		goto cp
	}
	lO = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l0, fs, fr)
	a = m.M
	fu = lO
cq:
	fv = 0
	if fv <= fu {
		goto aB
	}
	u = 0
	v = fv
	w = 368
	x = e
	y = d
	z = c
	A = f
	goto c
bG:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aC
	}
	li = m.G15
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eI, lj)
	a = m.M
	if lk != 0 {
		goto cr
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	u = cS
	v = cS
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
ag:
	u = 0
	v = eH
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
bC:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aD
	}
	ld = m.G15
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, eA, le)
	a = m.M
	if lf != 0 {
		goto cs
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	u = cP
	v = cP
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
aD:
	cQ = Fn6301(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cQ == 0 {
		eH = bp
		goto ag
	}
	bs = cQ
	goto bE
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aC:
	cT = Fn6301(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cT
	if cT != 0 {
		ab = cT
		goto bI
	}
	du = b3
	goto K
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cc:
	lo = m.Env.PyObject_SetAttr(m, l0, eM, d)
	a = m.M
	eO = lo
	goto cd
ce:
	ls = m.Env.PyObject_SetAttr(m, l0, eR, d)
	a = m.M
	eT = ls
	goto cf
ch:
	ly = m.Env.PyObject_SetAttr(m, l0, eX, ao)
	a = m.M
	eZ = ly
	goto ci
ct:
	l5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[88])))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(l6)+76))
	if fX == 0 {
		goto cu
	}
	l7 = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l0, fW, P)
	a = m.M
	fY = l7
cv:
	fZ = 0
	if fY < fZ {
		l = fZ
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	l9 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[114])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ma)+76))
	if f1 == 0 {
		goto cw
	}
	mb = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l0, f0, P)
	a = m.M
	f2 = mb
cx:
	c0 = 0
	if f2 < c0 {
		l = c0
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto aE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	md = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[98])))
	me = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if f6 == 0 {
		goto cy
	}
	mf = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	as = mf
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	f7 = 376
	if as == 0 {
		l = c0
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f8 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[99])))
	f9 = Fn6427(m, as, mi)
	a = m.M
	if f9 < f8 {
		l = f8
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		goto aF
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if f9 == ca {
		Z = ca
		aa = ca
		goto aG
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	mj = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[88])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if ge == gc {
		goto cA
	}
	ml = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, l0, gd)
	a = m.M
	X = ml
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	cb = 0
	c1 = 377
	if X == cb {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	mn = m.G5
	if X != mn {
		goto cC
	}
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gf + 18391
	mo = m.G4
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_Format(m, mp, gf+95018, b)
	a = m.M
	u = 0
	v = cb
	w = c1
	x = e
	y = d
	z = c
	A = f
	goto c
j:
	u = bB
	v = 0
	w = bC
	x = e
	y = d
	z = c
	A = f
	goto c
aB:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[115])))
	O = Fn6279(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bz = 372
	if O == 0 {
		bB = b4
		bC = bz
		goto j
	}
	lW = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[97])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if fH == 0 {
		goto cD
	}
	lY = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	ar = lY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar != 0 {
		goto cF
	}
	bB = b4
	bC = 373
	goto j
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fm < fl {
		l = fl
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	fn = fm
	goto cn
ay:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[116])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[113])))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if fi == 0 {
		goto cG
	}
	lL = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, l0, fh, fg)
	a = m.M
	fj = lL
cH:
	fk = 0
	if fk <= fj {
		goto aB
	}
	u = 0
	v = fk
	w = 366
	x = e
	y = d
	z = c
	A = f
	goto c
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
cG:
	lM = m.Env.PyObject_SetAttr(m, l0, fh, fg)
	a = m.M
	fj = lM
	goto cH
co:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	bv = 370
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[117])))
	V = Fn6279(m, lR)
	a = m.M
	if V == fw {
		l = cW
		n = bv
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lT = m.G21
	if lS == lT {
		goto cI
	}
	aq = V
	by = 0
	b6 = -2147483647
	b7 = bn
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	fB = 0
	aO = Fn6282(m, aq, b7, b6, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn6265(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	if aO == 0 {
		jE = bv
		jF = e
		jG = d
		jH = c
		jI = f
		goto aa
	}
	aP = 0
	Fn6335(m, aO, aP, aP, aP)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aG = aP
	a3 = bv
	a4 = e
	a5 = d
	a6 = c
	a7 = f
	goto f
cp:
	lP = m.Env.PyObject_SetAttr(m, l0, fs, fr)
	a = m.M
	fu = lP
	goto cq
cI:
	bw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx + 1
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy + 1
cK:
	cX = 2
	cY = b + 64
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = bw
	by = bx
	b6 = cX
	b7 = cY
	goto N
cD:
	lZ = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	ar = lZ
	goto cE
cF:
	l2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l3 = m.G21
	if l2 == l3 {
		goto cL
	}
	b9 = 0
	bA = O
	fM = bn
	fN = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	l4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		bB = b9
		bC = bz
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fO + 1
cN:
	P = m.Env.PyObject_Vectorcall(m, bA, fM, fN, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Fn6265(m, b9)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aL:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	if P != 0 {
		goto ct
	}
	bB = fV
	bC = bz
	goto j
cL:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	b9 = cZ
	bA = b8
	fM = b + 64
	fN = 2
	goto cM
cu:
	l8 = m.Env.PyObject_SetAttr(m, l0, fW, P)
	a = m.M
	fY = l8
	goto cv
cw:
	mc = m.Env.PyObject_SetAttr(m, l0, f0, P)
	a = m.M
	f2 = mc
	goto cx
cy:
	mg = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	as = mg
	goto cz
O:
	cj = 0
	ad = cj
	G = cj
	H = dn
	ae = do
	af = cj
	ag = dp
	ah = e
	ai = d
	aj = c
	ak = f
	al = cj
	am = dq
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = K
	do = dk
	dp = dl
	dq = dm
	goto O
l:
	dk = 378
	dl = ci
	dm = ch
	goto P
aG:
	mD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[88])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gF == 0 {
		goto cQ
	}
	mF = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l0, gE)
	a = m.M
	L = mF
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	gG = 381
	if L != 0 {
		goto cS
	}
	dn = 0
	do = gG
	dp = Z
	dq = aa
	goto O
cA:
	mm = m.Env.PyObject_GetAttr(m, l0, gd)
	a = m.M
	X = mm
	goto cB
cC:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[119])))
	Y = Fn6280(m, X, ms, b+84, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if Y == 0 {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aN
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn6265(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	gi = 377
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mt = Fn6281(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch mt + 1 {
	case 0:
		dk = gi
		dl = K
		dm = K
		goto P
	case 1:
		gA = K
		gB = K
		goto aO
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = 0
	Fn6265(m, bD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6265(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[120])))
	bE = m.Env.PyNumber_Add(m, aQ, mv)
	a = m.M
	if bE == bD {
		ch = aQ
		ci = aR
		goto l
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	gl = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gm = b + 64 | 4
	bF = Fn6282(m, mx, gm, -2147483645, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn6265(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aP:
	if bF == 0 {
		ch = aQ
		ci = aR
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto cT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto cU
	}
	c2 = aR
	c3 = aQ
	c4 = 0
aQ:
	c5 = bF
	c6 = aQ
	bG = c2
	bH = c3
	c9 = aR
	at = c4
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
Q:
	switch cd {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
	}
	bI = c7
	bJ = c8
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	my = Fn6281(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch my + 1 {
	case 0:
		dk = gi
		dl = bI
		dm = bJ
		goto P
	case 1:
		goto cX
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6265(m, bJ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6265(m, bI)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[120])))
	bK = m.Env.PyNumber_Add(m, au, mA)
	a = m.M
	if bK == da {
		ch = au
		ci = av
		goto l
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	gv = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = Fn6282(m, mC, gm, -2147483645, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn6265(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aS:
	if bL == 0 {
		ch = au
		ci = av
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gy {
		bI = av
		bJ = au
		goto aR
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gz
	if gz == 0 {
		goto cY
	}
	bI = av
	bJ = au
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Z = gA
	aa = gB
	goto aG
cT:
	c2 = K
	c3 = K
	c4 = 1
	goto aQ
cU:
	c2 = aR
	c3 = aQ
	c4 = 2
	goto aQ
cW:
	bG = gu
	bH = gt
	at = 2
	c7 = bG
	c8 = bH
	cd = at
	goto Q
cV:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	at = 1
	cd = at
	goto Q
cY:
	c5 = bL
	c6 = au
	bG = av
	bH = au
	c9 = av
	at = 0
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
	goto Q
cX:
	gA = bI
	gB = bJ
	goto aO
cQ:
	mG = m.Env.PyObject_GetAttr(m, l0, gE)
	a = m.M
	L = mG
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	db = 0
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[123])))
	i = m.Env.PyObject_VectorcallMethod(m, mI, b+64, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	Fn6265(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto aU
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	if i == gL {
		dn = db
		do = gG
		dp = Z
		dq = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mJ = m.G12
	if i == mJ {
		goto aV
	}
	mK = m.G11
	if i == mK {
		goto aV
	}
	mL = m.G5
	if i != mL {
		goto c0
	}
aV:
	mM = m.G12
	gO = base.B2i32(i == mM)
c1:
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
c2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[124])))
	aS = m.Env.PyObject_VectorcallMethod(m, mO, b+64, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn6265(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	gQ = 382
	if aS == bM {
		E = bM
		F = gQ
		goto d
	}
	gR = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[125])))
	gS = Fn6435(m, aS, mQ)
	a = m.M
	if gS < gR {
		E = gR
		F = gQ
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto aX
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gV
	if gS == gV {
		goto aW
	}
	mR = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[125])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mS)+76))
	if gX == 0 {
		goto c3
	}
	mT = m.G12
	mU = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l0, gW, mT)
	a = m.M
	gY = mU
c4:
	gZ = 0
	if gZ <= gY {
		goto c5
	}
	E = gZ
	F = 383
d:
	dj = 0
	ad = i
	G = dj
	H = E
	ae = F
	af = dj
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = dj
	am = aa
	goto e
c0:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gM <= gN {
		gO = gN
		goto c1
	}
	E = gM
	F = 382
	goto d
aY:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
c6:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[126])))
	aw = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn6265(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	g9 = 389
	if aw == bN {
		E = bN
		F = g9
		goto d
	}
	nb = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[127])))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if hb == 0 {
		goto c7
	}
	nd = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, aw)
	a = m.M
	hc = nd
c8:
	hd = 0
	if hc < hd {
		E = hd
		F = g9
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < he {
		goto aZ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hf
	if hf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aZ:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hg
	nf = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[128])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if hi == hg {
		goto c9
	}
	nh = m.G5
	ni = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, l0, hh, nh)
	a = m.M
	hj = ni
da:
	dc = 0
	if dc <= hj {
		goto db
	}
	E = dc
	F = 393
	goto d
aW:
	m3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[125])))
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if g5 == 0 {
		goto dc
	}
	m5 = m.G11
	m6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, l0, g4, m5)
	a = m.M
	g6 = m6
dd:
	g7 = 0
	if g7 <= g6 {
		goto aY
	}
	E = g7
	F = 386
	goto d
c3:
	mV = m.G12
	mW = m.Env.PyObject_SetAttr(m, l0, gW, mV)
	a = m.M
	gY = mW
	goto c4
c5:
	mX = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[129])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mY)+76))
	if g1 == 0 {
		goto de
	}
	mZ = m.G5
	m0 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, l0, g0, mZ)
	a = m.M
	g2 = m0
df:
	g3 = 0
	if g3 <= g2 {
		goto aY
	}
	E = g3
	F = 384
	goto d
de:
	m1 = m.G5
	m2 = m.Env.PyObject_SetAttr(m, l0, g0, m1)
	a = m.M
	g2 = m2
	goto df
dc:
	m7 = m.G11
	m8 = m.Env.PyObject_SetAttr(m, l0, g4, m7)
	a = m.M
	g6 = m8
	goto dd
c7:
	ne = m.Env.PyObject_SetAttr(m, l0, ha, aw)
	a = m.M
	hc = ne
	goto c8
c9:
	nj = m.G5
	nk = m.Env.PyObject_SetAttr(m, l0, hh, nj)
	a = m.M
	hj = nk
	goto da
db:
	nl = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[88])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hl == 0 {
		goto dg
	}
	nn = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	N = nn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	hm = 394
	if N == 0 {
		E = dc
		F = hm
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hn + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ho = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
	dd = 0
	nq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[123])))
	h = m.Env.PyObject_VectorcallMethod(m, nq, b+64, int32(-2147483646), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	Fn6265(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	hp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a0:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	if h == hr {
		E = dd
		F = hm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nr = m.G12
	if h == nr {
		goto a1
	}
	ns = m.G11
	if h == ns {
		goto a1
	}
	nt = m.G5
	if h != nt {
		goto dj
	}
a1:
	nu = m.G12
	hu = base.B2i32(h == nu)
dk:
	if hu == 0 {
		goto a2
	}
	nv = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[125])))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hw == 0 {
		goto dl
	}
	nx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	B = nx
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	hx = 395
	if B == 0 {
		cg = hx
		goto m
	}
	nz = m.G12
	if B == nz {
		goto a3
	}
	nA = m.G11
	if B == nA {
		goto a3
	}
	nB = m.G5
	if B != nB {
		goto dn
	}
a3:
	nC = m.G12
	hA = base.B2i32(B == nC)
do:
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hA != 0 {
		goto a2
	}
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6293(m, bO, b+100, b+96, b+92)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nE = m.G34
	if nD != nE {
		goto dp
	}
	hD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hD + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ax = h
dr:
	nL = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[128])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(nM)+76))
	if hJ == 0 {
		goto ds
	}
	nN = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, hI, ax)
	a = m.M
	hK = nN
dt:
	if hK < 0 {
		hX = ax
		goto a5
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	nP = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[128])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hO == 0 {
		goto du
	}
	nR = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l0, hN)
	a = m.M
	ay = nR
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	hP = 401
	if ay == 0 {
		bP = hP
		goto n
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[99])))
	hQ = Fn6429(m, ay, nU)
	a = m.M
	if hQ < 0 {
		bP = hP
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	if hQ == hT {
		goto a8
	}
	nV = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[128])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if hV == 0 {
		goto dw
	}
	nX = m.G5
	nY = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, nX)
	a = m.M
	hW = nY
dx:
	if 0 <= hW {
		goto a8
	}
	bP = 402
n:
	od = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+96))
	of = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6297(m, bO, od, oe, of)
	a = m.M
	j = 0
	k = bP
b:
	iX = 0
	ad = i
	G = iX
	H = j
	ae = k
	af = iX
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	N = no
	goto dh
dj:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dk
	}
	j = hs
	k = 395
	goto b
m:
	j = 0
	k = cg
	goto b
R:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[131])))
	aT = Fn6279(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	cf = 407
	if aT == 0 {
		cg = cf
		goto m
	}
	h3 = 0
	h4 = Fn6411(m, d, aT)
	a = m.M
	if h4 < h3 {
		j = h3
		k = cf
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a9
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h7
	if h4 != 0 {
		goto o
	}
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[132])))
	aU = Fn6279(m, op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if aU == 0 {
		j = h7
		k = cf
		goto b
	}
	h8 = 0
	h9 = Fn6411(m, d, aU)
	a = m.M
	if h9 < h8 {
		j = h8
		k = cf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if h9 != 0 {
		goto o
	}
	ic = 408
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[133])))
	id = Fn6436(m, or, d)
	a = m.M
	if id < 0 {
		j = dh
		k = ic
		goto b
	}
	if id == 0 {
		goto bb
	}
	ie = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[134])))
	ig = Fn6429(m, d, ot)
	a = m.M
	if ie <= ig {
		goto dy
	}
	ih = 0
	ad = i
	G = ie
	H = ih
	ae = ic
	af = ih
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dz:
	og = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6265(m, og)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6265(m, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	oi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6265(m, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6297(m, bO, oj, ok, ol)
	a = m.M
	goto R
a5:
	az = 0
	Fn6265(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	Fn6265(m, az)
	a = m.M
	Fn6265(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6265(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6265(m, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	Fn6265(m, az)
	a = m.M
	n6 = m.G24
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hY = Fn6296(m, bO, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	if hY != 0 {
		goto dA
	}
	bP = 397
	goto n
a2:
	nF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[128])))
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if hF == 0 {
		goto dB
	}
	nH = m.G5
	nI = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, l0, hE, nH)
	a = m.M
	hG = nI
dC:
	hH = 0
	if hH <= hG {
		goto R
	}
	j = hH
	k = 404
	goto b
dl:
	ny = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	B = ny
	goto dm
dn:
	hy = 0
	hz = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hz < hy {
		j = hy
		k = hx
		goto b
	}
	hA = hz
	goto do
dp:
	de = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	if de != 0 {
		ax = de
		goto dr
	}
	hX = 0
	goto a5
dB:
	nJ = m.G5
	nK = m.Env.PyObject_SetAttr(m, l0, hE, nJ)
	a = m.M
	hG = nK
	goto dC
ds:
	nO = m.Env.PyObject_SetAttr(m, l0, hI, ax)
	a = m.M
	hK = nO
	goto dt
du:
	nS = m.Env.PyObject_GetAttr(m, l0, hN)
	a = m.M
	ay = nS
	goto dv
a8:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6265(m, n1)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn6265(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6265(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	goto R
dw:
	nZ = m.G5
	n0 = m.Env.PyObject_SetAttr(m, l0, hU, nZ)
	a = m.M
	hW = n0
	goto dx
dA:
	dg = m.G1
	Fn6298(m, dg+43376, 397, dg+1266)
	a = m.M
	Fn6399(m, bO, b+120, b+116, b+124)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[128])))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(n8)+76))
	if h0 == 0 {
		goto dD
	}
	n9 = m.G5
	oa = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, n9)
	a = m.M
	h1 = oa
dE:
	if 0 <= h1 {
		goto dz
	}
	bP = 399
	goto n
dD:
	ob = m.G5
	oc = m.Env.PyObject_SetAttr(m, l0, hZ, ob)
	a = m.M
	h1 = oc
	goto dE
bc:
	oD = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[127])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if ix == 0 {
		goto dF
	}
	oF = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, iw)
	a = m.M
	C = oF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	iy = 415
	if C == 0 {
		cg = iy
		goto m
	}
	oH = m.G12
	if C == oH {
		goto bd
	}
	oI = m.G11
	if C == oI {
		goto bd
	}
	oJ = m.G5
	if C != oJ {
		goto dH
	}
bd:
	oK = m.G12
	iB = base.B2i32(C == oK)
dI:
	iC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iC {
		goto be
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iD
	if iD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if iB != 0 {
		goto p
	}
	oL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[125])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iF == 0 {
		goto dJ
	}
	oN = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	D = oN
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	iG = 416
	if D == 0 {
		cg = iG
		goto m
	}
	oP = m.G12
	if D == oP {
		goto bf
	}
	oQ = m.G11
	if D == oQ {
		goto bf
	}
	oR = m.G5
	if D != oR {
		goto dL
	}
bf:
	oS = m.G12
	iJ = base.B2i32(D == oS)
dM:
	iK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iK {
		goto bg
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iL
	if iL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if iJ != 0 {
		goto p
	}
	oT = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[128])))
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if iN == 0 {
		goto dN
	}
	oV = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aB = oV
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		goto dP
	}
	j = 0
	k = 417
	goto b
o:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[99])))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[128])))
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(oA)+76))
	if it == 0 {
		goto dQ
	}
	oB = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, l0, is, ir)
	a = m.M
	iu = oB
dR:
	iv = 0
	if iv <= iu {
		goto bc
	}
	j = iv
	k = 410
	goto b
bb:
	ou = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[135])))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if ij == 0 {
		goto dS
	}
	ow = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	aA = ow
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	ik = 409
	if aA == 0 {
		j = dh
		k = ik
		goto b
	}
	il = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[136])))
	im = Fn6435(m, aA, oz)
	a = m.M
	if im < il {
		j = il
		k = ik
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < in {
		goto bh
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = io
	if io != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto bc
	}
	goto o
dy:
	if ig != 0 {
		goto o
	}
	goto bb
dS:
	ox = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	aA = ox
	goto dT
dQ:
	oC = m.Env.PyObject_SetAttr(m, l0, is, ir)
	a = m.M
	iu = oC
	goto dR
dF:
	oG = m.Env.PyObject_GetAttr(m, l0, iw)
	a = m.M
	C = oG
	goto dG
dH:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if iA < iz {
		j = iz
		k = iy
		goto b
	}
	iB = iA
	goto dI
p:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < iV {
		a8 = iU
		a9 = i
		ba = di
		bb = Z
		bc = e
		bd = d
		be = c
		bf = f
		bg = h
		bh = aa
		goto S
	}
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV + 1
	a8 = iW
	a9 = i
	ba = di
	bb = Z
	bc = e
	bd = d
	be = c
	bf = f
	bg = h
	bh = aa
	goto S
dJ:
	oO = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	D = oO
	goto dK
dL:
	iH = 0
	iI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iI < iH {
		j = iH
		k = iG
		goto b
	}
	iJ = iI
	goto dM
dN:
	oW = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aB = oW
	goto dO
dP:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bi
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oX = m.G5
	if aB != oX {
		goto p
	}
	oY = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[127])))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oZ)+76))
	if iR == 0 {
		goto dU
	}
	o0 = m.G12
	o1 = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, l0, iQ, o0)
	a = m.M
	iS = o1
dV:
	iT = 0
	if iT <= iS {
		goto p
	}
	j = iT
	k = 418
	goto b
dU:
	o2 = m.G12
	o3 = m.Env.PyObject_SetAttr(m, l0, iQ, o2)
	a = m.M
	iS = o3
	goto dV
bJ:
	o7 = m.Env.PyObject_GetAttr(m, l0, iY)
	a = m.M
	aV = o7
	goto bK
bL:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0 + 1
dW:
	i1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = i1 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	i2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i2 {
		goto bj
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i3
	if i3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	bQ = cl
	aW = ck
	i4 = 3
	i5 = b + 64
	goto bM
bN:
	pd = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	aD = pd
	goto bO
ak:
	goto b4
k:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bk
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dt = m.T0[cz].(func(*base.Module, int32) int32)(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	if dt == 0 {
		cp = jq
		Q = e
		R = d
		S = c
		T = f
		goto ab
	}
	cB = dt
	cC = e
	cD = d
	cE = c
	cF = f
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
	goto bv
am:
	pl = m.Env.PyObject_VectorcallDict(m, cn, bn, int32(-2147483646), int32(0))
	a = m.M
	aX = pl
	goto bR
bP:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+85)))
	if pi&8 == 0 {
		goto am
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	jj = pj
	goto bQ
bS:
	jm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jm {
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jn
	if jn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto k
bp:
	pz = m.G34
	if dx != pz {
		goto dY
	}
	pA = m.G34
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+44))
	pC = m.T0[pB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bU = pC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if bU != 0 {
		goto dZ
	}
	u = t
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
dY:
	pD = m.G33
	if dx == pD {
		pE = m.G33
		pF = *(*int32)(unsafe.Add(a, uint32(pE)+44))
		pG = m.T0[pF].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bU = pG
		goto bl
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[137])))
	pJ = m.Env.PyObject_Format(m, t, pI)
	a = m.M
	bU = pJ
	goto bl
dZ:
	pK = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = bU
	dz = pK
	goto br
bs:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jV + 1
d0:
	jW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jW {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jW + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	dA = 2
	dB = b + 84
	jX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jX {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jY
	if jY != 0 {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aF = a0
	bW = aZ
	cq = dB
	cr = dA
	goto E
}
func Fn6519(m *base.Module, l0 int32) int32 {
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
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[94])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[138])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[139])))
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
	Fn6298(m, kN+45991, T, kN+1266)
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
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, eD, lc)
	a = m.M
	if ld == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eE = Fn6301(m, da)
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[140])))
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
	pn = m.G24
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	b2 = Fn6282(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn6265(m, a9)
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[141])))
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
	pj = m.G24
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	a4 = Fn6282(m, pk, b+100, -2147483647, cW)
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
	Fn6335(m, a4, a5, a5, a5)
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
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[142])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[144])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[142])))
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
	ln = m.G21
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
	Q = Fn6282(m, bm, eQ, eR, eS)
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
	lo = m.G12
	if Q == lo {
		goto at
	}
	lp = m.G11
	if Q == lp {
		goto at
	}
	lq = m.G5
	if Q != lq {
		goto bR
	}
at:
	lr = m.G12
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
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[142])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[137])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G20
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn6400(m, bn, lx)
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
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[145])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[146])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[147])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[144])))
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
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[149])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 18391
	l1 = m.G4
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = m.Env.PyErr_Format(m, l2, fI+95018, b)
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
	l4 = m.G9
	l5 = m.G1
	if fJ == l4 {
		goto cd
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[119])))
	l6 = m.G32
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
	ma = Fn6281(m, C, fT, b+116, b+120, b+124, fU)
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
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[144])))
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
	l7 = m.G31
	if fQ == l7 {
		goto aD
	}
	l8 = m.G30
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
	oJ = m.G21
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
	oK = Fn6282(m, bN, i6, i5, i7)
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
	oF = m.G15
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iY, oG)
	a = m.M
	if oH == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	iZ = Fn6301(m, d1)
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
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[94])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[152])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[153])))
	mh = Fn6416(m, d, mg)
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
	me = m.G20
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[154])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn6265(m, l0)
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
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[156])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[135])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[157])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[158])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn6265(m, l0)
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[93])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn6265(m, j)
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
	Fn6265(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6265(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn6265(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6265(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn6265(m, v)
	a = m.M
	Fn6408(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn6399(m, bJ, b+92, b+88, b+84)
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[159])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn6265(m, j)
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
	Fn6297(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6311(m, bJ, ou, ov, ow)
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
	mz = m.G31
	if gC == mz {
		goto cJ
	}
	mA = m.G30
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[96])))
	R = Fn6279(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[97])))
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
	oi = Fn6302(m)
	a = m.M
	if oi != 0 {
		dX = dW
		dY = cO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	oj = m.G1
	ok = m.G24
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+48057, b+48)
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
	mE = m.G24
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+94881, b+16)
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
	gL = 24961
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK + gL
	mH = m.G24
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gK+48057, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 95378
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
		dU = mK + 24961
		dV = gW
		cO = gW
		goto R
	}
	mM = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ct == 0 {
		dU = mM + 95378
		dV = 1
		cO = 0
		goto R
	}
	dz = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	mN = m.G1
	if dz == 0 {
		dU = mN + 24961
		dV = 2
		cO = ct
		goto R
	}
	gX = 0
	mO = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mP = Fn6396(m, mO, 3)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[160])))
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
	m1 = m.G21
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
	aK = Fn6282(m, aJ, cv, cu, g8)
	a = m.M
	Fn6265(m, bz)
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
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[161])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[98])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[99])))
	hq = Fn6427(m, aL, nb)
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
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[161])))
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
	ng = m.G30
	if hv == ng {
		goto da
	}
	nh = m.G31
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
	nl = m.G30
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
	Fn6265(m, aq)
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[162])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn6265(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn6282(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn6265(m, hK)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[163])))
	ar = Fn6279(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[164])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[165])))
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
	nn = m.G25
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn6326(m, hG, no)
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
	h0 = Fn6434(m, c, aM)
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[159])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn6265(m, l0)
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
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[106])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[159])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn6265(m, j)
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
	nH = m.G20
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
	nI = m.G34
	if dI != nI {
		goto dw
	}
	nJ = m.G34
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
	nM = m.G33
	if dI == nM {
		nN = m.G33
		nO = *(*int32)(unsafe.Add(a, uint32(nN)+44))
		nP = m.T0[nO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		cI = nP
		goto bd
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[137])))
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
	H = Fn6282(m, aN, b+96|4, -2147483648, cK)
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
	nZ = m.G20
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
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[167])))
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
	it = Fn6401(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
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
	n0 = m.G34
	if dJ != n0 {
		goto dB
	}
	n1 = m.G34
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
	n4 = m.G33
	if dJ == n4 {
		n5 = m.G33
		n6 = *(*int32)(unsafe.Add(a, uint32(n5)+44))
		n7 = m.T0[n6].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		bF = n7
		goto bg
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[137])))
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
	og = m.G67
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	bG = Fn6282(m, oh, b+68, -2147483647, cM)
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
	Fn6335(m, bG, aX, aX, aX)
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
	Fn6297(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6265(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6265(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6265(m, oC)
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
	oL = m.G12
	if ak == oL {
		goto bl
	}
	oM = m.G11
	if ak == oM {
		goto bl
	}
	oN = m.G5
	if ak != oN {
		goto dF
	}
bl:
	oO = m.G12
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
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[94])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[168])))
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
	oZ = m.G21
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
	o0 = Fn6282(m, bQ, jt, js, ju)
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[137])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G20
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn6400(m, bO, oQ)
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
	oV = m.G15
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, jm, oW)
	a = m.M
	if oX == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	jn = Fn6301(m, d4)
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
	o1 = m.G12
	if am == o1 {
		goto bq
	}
	o2 = m.G11
	if am == o2 {
		goto bq
	}
	o3 = m.G5
	if am != o3 {
		goto dQ
	}
bq:
	o4 = m.G12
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[137])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G20
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn6400(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[169])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[170])))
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
	pb = m.G24
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	a2 = Fn6282(m, pc, b+100, -2147483647, d8)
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
	Fn6335(m, a2, a3, a3, a3)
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
	Fn6335(m, b2, ba, ba, ba)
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
